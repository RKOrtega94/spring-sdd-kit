package com.acme.shop;

import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

@Service
public class OrderService {

    private final OrderRepository orders;

    public OrderService(OrderRepository orders) {
        this.orders = orders;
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
        get(id).pay();
    }

    @Transactional
    public void cancel(long id) {
        get(id).cancel();
    }

    private Order get(long id) {
        return orders.findById(id).orElseThrow(() -> new OrderNotFoundException(id));
    }
}
