package com.acme.shop;

import jakarta.persistence.Entity;
import jakarta.persistence.Id;

/** One row per event: its primary key rejects the second delivery. The stock is the sum. */
@Entity
class Arrival {

    @Id
    private String eventId;

    private String sku;

    private int quantity;

    protected Arrival() {
    }

    Arrival(String eventId, String sku, int quantity) {
        this.eventId = eventId;
        this.sku = sku;
        this.quantity = quantity;
    }
}
