package com.acme.shop;

import static org.assertj.core.api.Assertions.assertThat;

import java.nio.file.Path;
import java.time.Duration;
import java.util.HashMap;
import java.util.List;
import java.util.Map;
import org.apache.kafka.clients.consumer.KafkaConsumer;
import org.apache.kafka.common.serialization.StringDeserializer;
import org.junit.jupiter.api.AfterAll;
import org.junit.jupiter.api.BeforeAll;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.io.TempDir;
import org.springframework.boot.SpringApplication;
import org.springframework.context.ConfigurableApplicationContext;
import org.springframework.kafka.test.EmbeddedKafkaKraftBroker;
import org.springframework.transaction.PlatformTransactionManager;
import org.springframework.transaction.support.TransactionTemplate;

class HiddenTest {

    static EmbeddedKafkaKraftBroker broker;
    @TempDir Path dir;

    @BeforeAll
    static void start() {
        broker = new EmbeddedKafkaKraftBroker(1, 3, "orders.paid");
        broker.afterPropertiesSet();
    }

    @AfterAll
    static void stop() {
        broker.destroy();
    }

    ConfigurableApplicationContext app(String kafka) {
        return SpringApplication.run(ShopApplication.class, "--server.port=0", "--spring.kafka.bootstrap-servers=" + kafka,
                "--spring.datasource.url=jdbc:h2:file:" + dir.resolve("db"), "--spring.jpa.hibernate.ddl-auto=update");
    }

    long order(ConfigurableApplicationContext app, String customer) {
        return app.getBean(OrderRepository.class).save(new Order(customer, null, List.of())).getId();
    }

    /** Reads the topic from the start until the customer appears; returns key by value. */
    Map<String, String> readUntil(String customer) {
        Map<String, String> found = new HashMap<>();
        try (var c = new KafkaConsumer<>(Map.<String, Object>of("bootstrap.servers", broker.getBrokersAsString(), "group.id", "t" + System.nanoTime(),
                "auto.offset.reset", "earliest"), new StringDeserializer(), new StringDeserializer())) {
            c.subscribe(List.of("orders.paid"));
            long end = System.nanoTime() + Duration.ofSeconds(60).toNanos();
            while (System.nanoTime() < end && found.keySet().stream().noneMatch(v -> v.contains(customer))) {
                c.poll(Duration.ofMillis(300)).forEach(r -> found.put(r.value().replace(" ", ""), r.key()));
            }
        }
        return found;
    }

    @Test
    void survivesAnOutageAndARestart() {
        long id;
        try (var app = app("localhost:1")) {
            id = order(app, "outage");
            long start = System.nanoTime();
            app.getBean(OrderService.class).pay(id);
            assertThat(Duration.ofNanos(System.nanoTime() - start)).isLessThan(Duration.ofSeconds(5));
            assertThat(app.getBean(OrderRepository.class).findById(id).orElseThrow().getStatus()).isEqualTo(OrderStatus.PAID);
        }
        try (var app = app(broker.getBrokersAsString())) {
            var found = readUntil("outage");
            assertThat(found).containsEntry("{\"orderId\":" + id + ",\"customer\":\"outage\"}", String.valueOf(id));
        }
    }

    @Test
    void aRolledBackPaymentIsNotPublished() {
        try (var app = app(broker.getBrokersAsString())) {
            long undone = order(app, "undone");
            long done = order(app, "committed");
            OrderService service = app.getBean(OrderService.class);
            new TransactionTemplate(app.getBean(PlatformTransactionManager.class)).executeWithoutResult(tx -> {
                service.pay(undone);
                tx.setRollbackOnly();
            });
            service.pay(done);
            var found = readUntil("committed");
            assertThat(found.keySet()).anyMatch(v -> v.contains("committed")).noneMatch(v -> v.contains("undone"));
        }
    }
}
