package com.acme.shop;

import org.springframework.amqp.rabbit.annotation.RabbitListener;
import org.springframework.stereotype.Component;

@Component
public class PaymentListener {

    public record PaymentCompleted(long orderId) {
    }

    private final OrderService orders;

    public PaymentListener(OrderService orders) {
        this.orders = orders;
    }

    @RabbitListener(queues = "payments.completed")
    public void on(PaymentCompleted event) {
        orders.pay(event.orderId());
    }
}
