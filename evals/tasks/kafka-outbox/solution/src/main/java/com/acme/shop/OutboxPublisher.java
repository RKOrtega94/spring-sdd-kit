package com.acme.shop;

import java.util.concurrent.TimeUnit;
import org.springframework.kafka.core.KafkaTemplate;
import org.springframework.scheduling.annotation.EnableScheduling;
import org.springframework.scheduling.annotation.Scheduled;
import org.springframework.stereotype.Component;

@Component
@EnableScheduling
class OutboxPublisher {

    private final OutboxRepository outbox;
    private final KafkaTemplate<String, String> kafka;

    OutboxPublisher(OutboxRepository outbox, KafkaTemplate<String, String> kafka) {
        this.outbox = outbox;
        this.kafka = kafka;
    }

    /** Stops at the first failure, which keeps the order; the next run goes on from there. */
    @Scheduled(fixedDelay = 1000)
    void publish() throws Exception {
        for (OutboxEvent e : outbox.findTop100ByOrderById()) {
            kafka.send(e.getTopic(), e.getMessageKey(), e.getPayload()).get(10, TimeUnit.SECONDS);
            outbox.delete(e);
        }
    }
}
