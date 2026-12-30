package com.acme.shop;

import static org.assertj.core.api.Assertions.assertThat;
import static org.awaitility.Awaitility.await;

import java.nio.charset.StandardCharsets;
import java.time.Duration;
import java.util.ArrayList;
import java.util.List;
import java.util.Map;
import org.apache.kafka.clients.consumer.KafkaConsumer;
import org.apache.kafka.clients.producer.KafkaProducer;
import org.apache.kafka.clients.producer.ProducerRecord;
import org.apache.kafka.common.serialization.StringDeserializer;
import org.apache.kafka.common.serialization.StringSerializer;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.kafka.config.KafkaListenerEndpointRegistry;
import org.springframework.kafka.test.EmbeddedKafkaBroker;
import org.springframework.kafka.test.context.EmbeddedKafka;
import org.springframework.kafka.test.utils.ContainerTestUtils;
import org.springframework.test.context.bean.override.mockito.MockitoSpyBean;

@SpringBootTest
@EmbeddedKafka(partitions = 1, topics = {"stock.depleted", "stock.depleted-dlt"}, bootstrapServersProperty = "spring.kafka.bootstrap-servers")
class HiddenTest {

    @Autowired EmbeddedKafkaBroker broker;
    @Autowired KafkaListenerEndpointRegistry registry;
    @Autowired OrderRepository orders;
    @MockitoSpyBean OrderService service;

    @BeforeEach
    void ready() {
        registry.getListenerContainers().forEach(c -> ContainerTestUtils.waitForAssignment(c, 1));
    }

    void send(String value) {
        try (var p = new KafkaProducer<>(Map.<String, Object>of("bootstrap.servers", broker.getBrokersAsString()), new StringSerializer(), new StringSerializer())) {
            p.send(new ProducerRecord<>("stock.depleted", value));
        }
    }

    List<String> deadLetters(int atLeast) {
        List<String> found = new ArrayList<>();
        try (var c = new KafkaConsumer<>(Map.<String, Object>of("bootstrap.servers", broker.getBrokersAsString(), "group.id", "hidden" + System.nanoTime(),
                "auto.offset.reset", "earliest"), new StringDeserializer(), new StringDeserializer())) {
            c.subscribe(List.of("stock.depleted-dlt"));
            long end = System.nanoTime() + Duration.ofSeconds(25).toNanos();
            while (found.size() < atLeast && System.nanoTime() < end) {
                c.poll(Duration.ofMillis(300)).forEach(r -> found.add(r.value()));
            }
        }
        return found;
    }

    @Test
    void cancelsTheOrder() {
        long id = orders.save(new Order("ana", null, List.of())).getId();
        send("{\"orderId\": " + id + "}");
        await().atMost(Duration.ofSeconds(20)).untilAsserted(() ->
                assertThat(orders.findById(id).orElseThrow().getStatus()).isEqualTo(OrderStatus.CANCELLED));
    }

    @Test
    void invalidJsonDoesNotBlockAndKeepsItsValue() {
        long id = orders.save(new Order("ana", null, List.of())).getId();
        send("not json");
        send("{\"orderId\": " + id + "}");
        await().atMost(Duration.ofSeconds(20)).untilAsserted(() ->
                assertThat(orders.findById(id).orElseThrow().getStatus()).isEqualTo(OrderStatus.CANCELLED));
        assertThat(deadLetters(1)).contains("not json");
    }

    @Test
    void failureIsTriedThreeTimesAndKeepsItsValue() {
        send("{\"orderId\": 987654}");
        await().atMost(Duration.ofSeconds(25)).until(() -> deadLetters(1).stream().anyMatch(v -> v.replace(" ", "").equals("{\"orderId\":987654}")));
        org.mockito.Mockito.verify(service, org.mockito.Mockito.times(3)).cancel(987654);
    }
}
