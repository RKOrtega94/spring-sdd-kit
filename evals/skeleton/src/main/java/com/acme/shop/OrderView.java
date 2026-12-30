package com.acme.shop;

import java.util.List;

public record OrderView(Long id, String customer, String note, OrderStatus status, List<Line> lines) {

    public record Line(String sku, int quantity) {
    }

    static OrderView of(Order order) {
        return new OrderView(order.getId(), order.getCustomer(), order.getNote(), order.getStatus(),
                order.getLines().stream().map(l -> new Line(l.getSku(), l.getQuantity())).toList());
    }
}
