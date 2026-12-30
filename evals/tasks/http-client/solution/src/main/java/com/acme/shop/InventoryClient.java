package com.acme.shop;

import java.time.Duration;
import java.util.Map;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.core.retry.RetryException;
import org.springframework.core.retry.RetryPolicy;
import org.springframework.core.retry.RetryTemplate;
import org.springframework.stereotype.Component;
import org.springframework.web.client.HttpClientErrorException;
import org.springframework.web.client.HttpServerErrorException;
import org.springframework.web.client.ResourceAccessException;
import org.springframework.web.client.RestClient;

@Component
public class InventoryClient {

    record Stock(int available) {
    }

    private final RestClient http;
    private final RetryTemplate retry = new RetryTemplate(RetryPolicy.builder().maxRetries(2).delay(Duration.ofMillis(100))
            .includes(HttpServerErrorException.class, ResourceAccessException.class).build());

    InventoryClient(RestClient.Builder builder, @Value("${inventory.url:http://localhost:8081}") String url) {
        this.http = builder.baseUrl(url).build();
    }

    public int available(String sku) {
        try {
            return retry.execute(() -> http.get().uri("/stock/{sku}", sku).retrieve().body(Stock.class)).available();
        } catch (RetryException e) {
            if (e.getCause() instanceof HttpClientErrorException.NotFound) {
                return 0;
            }
            throw new IllegalStateException("Inventory is not available", e.getCause());
        }
    }

    public void reserve(String sku, int quantity) {
        http.post().uri("/stock/{sku}/reservations", sku).body(Map.of("quantity", quantity)).retrieve().toBodilessEntity();
    }
}
