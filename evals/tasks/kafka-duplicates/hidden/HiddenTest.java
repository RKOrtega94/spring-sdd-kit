package com.acme.shop;

import static org.assertj.core.api.Assertions.assertThat;
import static org.awaitility.Awaitility.await;

import java.time.Duration;
import java.util.Map;
import org.apache.kafka.clients.producer.KafkaProducer;
import org.apache.kafka.clients.producer.ProducerRecord;
import org.apache.kafka.common.serialization.StringSerializer;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.kafka.config.KafkaListenerEndpointRegistry;
import org.springframework.kafka.test.EmbeddedKafkaBroker;
import org.springframework.kafka.test.context.EmbeddedKafka;
import org.springframework.kafka.test.utils.ContainerTestUtils;

@SpringBootTest(properties = "spring.kafka.listener.concurrency=3")
@EmbeddedKafka(partitions = 3, topics = "stock.arrived", bootstrapServersProperty = "spring.kafka.bootstrap-servers")
class HiddenTest {

    @Autowired EmbeddedKafkaBroker broker;
    @Autowired KafkaListenerEndpointRegistry registry;
    @Autowired StockService stock;

    /** Sends every event to each of the three partitions. */
    void send(String sku, int events) {
        registry.getListenerContainers().forEach(c -> ContainerTestUtils.waitForAssignment(c, 3));
        try (var p = new KafkaProducer<>(Map.<String, Object>of("bootstrap.servers", broker.getBrokersAsString()), new StringSerializer(), new StringSerializer())) {
            for (int e = 0; e < events; e++) {
                for (int partition = 0; partition < 3; partition++) {
                    p.send(new ProducerRecord<>("stock.arrived", partition, null,
                            "{\"eventId\": \"" + sku + "-" + e + "\", \"sku\": \"" + sku + "\", \"quantity\": 2}"));
                }
            }
        }
    }

    void settlesAt(String sku, int expected) {
        await().atMost(Duration.ofSeconds(60)).untilAsserted(() -> assertThat(stock.onHand(sku)).isEqualTo(expected));
        await().during(Duration.ofSeconds(4)).atMost(Duration.ofSeconds(6)).until(() -> stock.onHand(sku) == expected);
    }

    @Test
    void unknownSkuIsZero() {
        assertThat(stock.onHand("never")).isZero();
    }

    @Test
    void aRepeatedEventCountsOnce() {
        send("one", 1);
        settlesAt("one", 2);
    }

    @Test
    void concurrentEventsAreNeitherLostNorRepeated() {
        send("many", 150);
        settlesAt("many", 300);
    }
}
