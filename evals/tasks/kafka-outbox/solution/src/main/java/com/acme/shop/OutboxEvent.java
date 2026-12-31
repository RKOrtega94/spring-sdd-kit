package com.acme.shop;

import jakarta.persistence.Entity;
import jakarta.persistence.GeneratedValue;
import jakarta.persistence.Id;

/** An event saved in the transaction of the change it tells about; deleted once Kafka has it. */
@Entity
class OutboxEvent {

    @Id
    @GeneratedValue
    private Long id;

    private String topic;

    private String messageKey;

    private String payload;

    protected OutboxEvent() {
    }

    OutboxEvent(String topic, String messageKey, String payload) {
        this.topic = topic;
        this.messageKey = messageKey;
        this.payload = payload;
    }

    String getTopic() {
        return topic;
    }

    String getMessageKey() {
        return messageKey;
    }

    String getPayload() {
        return payload;
    }
}
