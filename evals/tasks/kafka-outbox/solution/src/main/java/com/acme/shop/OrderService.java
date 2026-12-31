package com.acme.shop;

import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;
import tools.jackson.databind.json.JsonMapper;

@Service
public class OrderService {

    private final OrderRepository orders;

    private final OutboxRepository outbox;
    private final JsonMapper json;

    public OrderService(OrderRepository orders, OutboxRepository outbox, JsonMapper json) {
        this.orders = orders;
        this.outbox = outbox;
        this.json = json;
    }

    record OrderPaid(long orderId, String customer) {
    }

    @Transactional(readOnly = true)
    public OrderView find(long id) {
        return OrderView.of(get(id));
    }

    @Transactional
    public OrderView create(NewOrder order) {
        return OrderView.of(orders.save(new Order(order.customer(), order.note(),
                order.lines().stream().map(l -> new OrderLine(l.sku(), l.quantity())).toList())));
    }

    @Transactional
    public void pay(long id) {
        Order order = get(id);
        order.pay();
        outbox.save(new OutboxEvent("orders.paid", String.valueOf(id), json.writeValueAsString(new OrderPaid(id, order.getCustomer()))));
    }

    @Transactional
    public void cancel(long id) {
        get(id).cancel();
    }

    private Order get(long id) {
        return orders.findById(id).orElseThrow(() -> new OrderNotFoundException(id));
    }
}
