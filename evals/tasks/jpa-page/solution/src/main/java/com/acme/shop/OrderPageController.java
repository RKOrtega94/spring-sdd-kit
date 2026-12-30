package com.acme.shop;

import java.util.List;
import org.springframework.data.domain.Page;
import org.springframework.data.domain.PageRequest;
import org.springframework.data.domain.Sort;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RestController;

@RestController
class OrderPageController {

    record Orders(List<OrderView> content, long totalElements) {
    }

    private final OrderRepository orders;

    OrderPageController(OrderRepository orders) {
        this.orders = orders;
    }

    @GetMapping("/orders")
    Orders list(@RequestParam String customer, @RequestParam(defaultValue = "0") int page, @RequestParam(defaultValue = "20") int size) {
        Page<Order> found = orders.findByCustomer(customer, PageRequest.of(Math.max(page, 0), Math.clamp(size, 1, 100), Sort.by("id")));
        return new Orders(found.map(OrderView::of).getContent(), found.getTotalElements());
    }
}
