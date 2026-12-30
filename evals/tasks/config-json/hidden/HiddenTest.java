package com.acme.shop;

import static org.assertj.core.api.Assertions.assertThat;
import static org.assertj.core.api.Assertions.assertThatThrownBy;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.post;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.jsonPath;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;

import java.time.Duration;
import java.util.List;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.SpringApplication;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.boot.webmvc.test.autoconfigure.AutoConfigureMockMvc;
import org.springframework.http.MediaType;
import org.springframework.test.web.servlet.MockMvc;

@SpringBootTest(properties = "payments.url=https://pay.example")
@AutoConfigureMockMvc
class HiddenTest {

    @Autowired MockMvc mvc;
    @Autowired OrderRepository orders;
    @Autowired PaymentSettings settings;

    static void start(String... args) {
        String[] all = java.util.stream.Stream.concat(java.util.Arrays.stream(args),
                java.util.stream.Stream.of("--server.port=0", "--spring.datasource.url=jdbc:h2:mem:x" + System.nanoTime())).toArray(String[]::new);
        SpringApplication.run(ShopApplication.class, all).close();
    }

    @Test
    void defaults() {
        assertThat(settings.timeout()).isEqualTo(Duration.ofSeconds(5));
        assertThat(settings.maxAttempts()).isEqualTo(3);
    }

    @Test
    void validValuesStart() {
        start("--payments.url=https://pay.example", "--payments.max-attempts=10");
    }

    @Test
    void invalidValuesDoNotStart() {
        assertThatThrownBy(() -> start("--payments.url=https://pay.example", "--payments.max-attempts=11")).isInstanceOf(Exception.class);
        assertThatThrownBy(() -> start("--payments.url=https://pay.example", "--payments.max-attempts=0")).isInstanceOf(Exception.class);
    }

    @Test
    void unknownFieldsAreRejected() throws Exception {
        String ok = "{\"customer\":\"ana\",\"lines\":[{\"sku\":\"a\",\"quantity\":1}]";
        mvc.perform(post("/orders").contentType(MediaType.APPLICATION_JSON).content(ok + "}")).andExpect(status().isCreated());
        mvc.perform(post("/orders").contentType(MediaType.APPLICATION_JSON).content(ok + ",\"x\":1}")).andExpect(status().isBadRequest());
    }

    @Test
    void nullsAreLeftOut() throws Exception {
        long id = orders.save(new Order("ana", null, List.of())).getId();
        mvc.perform(get("/orders/" + id)).andExpect(jsonPath("$.note").doesNotHaveJsonPath()).andExpect(jsonPath("$.lines").isArray());
    }
}
