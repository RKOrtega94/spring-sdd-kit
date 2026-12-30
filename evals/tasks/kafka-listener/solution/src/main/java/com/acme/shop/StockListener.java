package com.acme.shop;

import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import org.springframework.kafka.annotation.KafkaListener;
import org.springframework.kafka.core.KafkaOperations;
import org.springframework.kafka.listener.DeadLetterPublishingRecoverer;
import org.springframework.kafka.listener.DefaultErrorHandler;
import org.springframework.stereotype.Component;
import org.springframework.util.backoff.FixedBackOff;
import tools.jackson.core.JacksonException;
import tools.jackson.databind.json.JsonMapper;

@Component
class StockListener {

    record StockDepleted(long orderId) {
    }

    private final OrderService orders;
    private final JsonMapper json;

    StockListener(OrderService orders, JsonMapper json) {
        this.orders = orders;
        this.json = json;
    }

    @KafkaListener(topics = "stock.depleted")
    void on(String value) {
        orders.cancel(json.readValue(value, StockDepleted.class).orderId());
    }

    @Configuration
    static class Failures {

        @Bean
        DefaultErrorHandler errorHandler(KafkaOperations<Object, Object> kafka) {
            DefaultErrorHandler handler = new DefaultErrorHandler(new DeadLetterPublishingRecoverer(kafka), new FixedBackOff(500, 2));
            handler.addNotRetryableExceptions(JacksonException.class);
            return handler;
        }
    }
}
