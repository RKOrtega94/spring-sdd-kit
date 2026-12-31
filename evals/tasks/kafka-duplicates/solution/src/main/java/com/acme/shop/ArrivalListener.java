package com.acme.shop;

import org.springframework.kafka.annotation.KafkaListener;
import org.springframework.stereotype.Component;
import tools.jackson.databind.json.JsonMapper;

@Component
class ArrivalListener {

    record Arrived(String eventId, String sku, int quantity) {
    }

    private final StockService stock;
    private final JsonMapper json;

    ArrivalListener(StockService stock, JsonMapper json) {
        this.stock = stock;
        this.json = json;
    }

    @KafkaListener(topics = "stock.arrived")
    void on(String value) {
        Arrived e = json.readValue(value, Arrived.class);
        stock.arrived(e.eventId(), e.sku(), e.quantity());
    }
}
