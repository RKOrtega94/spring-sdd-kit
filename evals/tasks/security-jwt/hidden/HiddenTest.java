package com.acme.shop;

import static org.springframework.security.test.web.servlet.request.SecurityMockMvcRequestPostProcessors.jwt;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.options;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.post;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.header;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;

import java.util.List;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.boot.webmvc.test.autoconfigure.AutoConfigureMockMvc;
import org.springframework.http.MediaType;
import org.springframework.security.core.authority.SimpleGrantedAuthority;
import org.springframework.test.web.servlet.MockMvc;
import org.springframework.test.web.servlet.request.RequestPostProcessor;

@SpringBootTest
@AutoConfigureMockMvc
class HiddenTest {

    @Autowired MockMvc mvc;
    @Autowired OrderRepository orders;

    static final String BODY = "{\"customer\":\"ana\",\"lines\":[{\"sku\":\"a\",\"quantity\":1}]}";

    RequestPostProcessor scope(String s) {
        return jwt().authorities(new SimpleGrantedAuthority("SCOPE_" + s));
    }

    @Test
    void readNeedsItsScope() throws Exception {
        long id = orders.save(new Order("ana", null, List.of())).getId();
        mvc.perform(get("/orders/" + id)).andExpect(status().isUnauthorized());
        mvc.perform(get("/orders/" + id).with(scope("orders:write"))).andExpect(status().isForbidden());
        mvc.perform(get("/orders/" + id).with(scope("orders:read"))).andExpect(status().isOk());
    }

    @Test
    void writeNeedsItsScope() throws Exception {
        mvc.perform(post("/orders").contentType(MediaType.APPLICATION_JSON).content(BODY).with(scope("orders:read"))).andExpect(status().isForbidden());
        mvc.perform(post("/orders").contentType(MediaType.APPLICATION_JSON).content(BODY).with(scope("orders:write"))).andExpect(status().isCreated());
    }

    @Test
    void bearerPostNeedsNoCsrfToken() throws Exception {
        // jwt() disables CSRF for its request; an invalid bearer must give 401, not the 403 of a CSRF failure.
        mvc.perform(post("/orders").contentType(MediaType.APPLICATION_JSON).content(BODY)).andExpect(status().isUnauthorized());
    }

    @Test
    void healthIsPublicAndTheRestDenied() throws Exception {
        mvc.perform(get("/actuator/health")).andExpect(status().isOk());
        mvc.perform(get("/other").with(scope("orders:read"))).andExpect(status().isForbidden());
    }

    @Test
    void preflightOnlyFromTheShop() throws Exception {
        mvc.perform(options("/orders").header("Origin", "https://shop.example").header("Access-Control-Request-Method", "POST")
                .header("Access-Control-Request-Headers", "authorization,content-type"))
                .andExpect(status().isOk()).andExpect(header().string("Access-Control-Allow-Origin", "https://shop.example"));
        mvc.perform(options("/orders").header("Origin", "https://evil.example").header("Access-Control-Request-Method", "POST"))
                .andExpect(status().isForbidden());
    }
}
