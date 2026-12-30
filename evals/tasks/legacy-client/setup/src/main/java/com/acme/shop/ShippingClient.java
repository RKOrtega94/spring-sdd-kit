package com.acme.shop;

import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.http.ResponseEntity;
import org.springframework.stereotype.Component;
import org.springframework.web.client.HttpClientErrorException;
import org.springframework.web.client.RestTemplate;

@Component
public class ShippingClient {

    @Autowired
    private RestTemplate restTemplate;

    @Value("${shipping.url:http://localhost:8083}")
    private String url;

    public String track(long orderId) {
        try {
            ResponseEntity<String> response = restTemplate.getForEntity(url + "/shipments/" + orderId, String.class);
            return response.getBody();
        } catch (HttpClientErrorException.NotFound e) {
            return null;
        }
    }
}
