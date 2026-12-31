package com.acme.shop;

import jakarta.persistence.EntityManager;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

@Service
public class StockService {

    private final EntityManager em;

    StockService(EntityManager em) {
        this.em = em;
    }

    @Transactional(readOnly = true)
    public int onHand(String sku) {
        return em.createQuery("select coalesce(sum(a.quantity), 0) from Arrival a where a.sku = :sku", Long.class)
                .setParameter("sku", sku).getSingleResult().intValue();
    }

    /** A concurrent duplicate fails on the primary key; the listener retries it and then finds the row. */
    @Transactional
    void arrived(String eventId, String sku, int quantity) {
        if (em.find(Arrival.class, eventId) == null) {
            em.persist(new Arrival(eventId, sku, quantity));
        }
    }
}
