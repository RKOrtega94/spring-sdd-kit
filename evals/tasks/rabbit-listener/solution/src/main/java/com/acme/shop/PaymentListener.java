package com.acme.shop;

import org.springframework.amqp.rabbit.annotation.RabbitListener;
import org.springframework.amqp.support.converter.JacksonJsonMessageConverter;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import org.springframework.stereotype.Component;

@Component
class PaymentListener {

    record PaymentCompleted(long orderId) {
    }

    private final OrderService orders;

    PaymentListener(OrderService orders) {
        this.orders = orders;
    }

    @RabbitListener(queues = "payments.completed")
    void on(PaymentCompleted event) {
        orders.pay(event.orderId());
    }

    @Configuration
    static class Json {

        @Bean
        JacksonJsonMessageConverter json() {
            return new JacksonJsonMessageConverter();
        }
    }
}
