package com.acme.shop;

import java.math.BigDecimal;
import java.time.Duration;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.boot.http.client.ClientHttpRequestFactoryBuilder;
import org.springframework.boot.http.client.HttpClientSettings;
import org.springframework.stereotype.Component;
import org.springframework.web.client.RestClient;

@Component
public class PricingClient {

    private final RestClient http;

    public PricingClient(RestClient.Builder builder, @Value("${pricing.url:http://localhost:8082}") String url) {
        this.http = builder.baseUrl(url).requestFactory(ClientHttpRequestFactoryBuilder.detect()
                .build(HttpClientSettings.defaults().withTimeouts(Duration.ofSeconds(1), Duration.ofSeconds(2)))).build();
    }

    public BigDecimal price(String sku) {
        return http.get().uri("/prices/{sku}", sku).retrieve().body(Price.class).amount();
    }

    record Price(BigDecimal amount) {
    }
}
