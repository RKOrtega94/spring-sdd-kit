package com.acme.shop;

import java.math.BigDecimal;
import java.time.Duration;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.boot.web.client.RestTemplateBuilder;
import org.springframework.stereotype.Component;
import org.springframework.web.client.RestTemplate;

@Component
public class PricingClient {

    @Value("${pricing.url:http://localhost:8082}")
    private String url;

    private final RestTemplate restTemplate;

    @Autowired
    public PricingClient(RestTemplateBuilder builder) {
        this.restTemplate = builder.connectTimeout(Duration.ofSeconds(1)).readTimeout(Duration.ofSeconds(2)).build();
    }

    public BigDecimal price(String sku) {
        return restTemplate.getForObject(url + "/prices/{sku}", Price.class, sku).amount();
    }

    record Price(BigDecimal amount) {
    }
}
