package com.acme.shop;

import static org.assertj.core.api.Assertions.assertThat;
import static org.assertj.core.api.Assertions.assertThatThrownBy;

import com.sun.net.httpserver.HttpServer;
import io.micrometer.core.instrument.MeterRegistry;
import java.net.InetSocketAddress;
import java.time.Duration;
import java.util.concurrent.Executors;
import java.util.concurrent.atomic.AtomicInteger;
import org.junit.jupiter.api.AfterAll;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.test.context.DynamicPropertyRegistry;
import org.springframework.test.context.DynamicPropertySource;

@SpringBootTest
class HiddenTest {

    static final AtomicInteger calls = new AtomicInteger();
    static volatile int failures;
    static volatile int status = 200;
    static volatile long delay;
    static volatile String path, body;
    static HttpServer server;

    @DynamicPropertySource
    static void url(DynamicPropertyRegistry r) throws Exception {
        server = HttpServer.create(new InetSocketAddress("localhost", 0), 0);
        server.setExecutor(Executors.newCachedThreadPool());
        server.createContext("/", x -> {
            int n = calls.incrementAndGet();
            path = x.getRequestURI().getRawPath();
            body = new String(x.getRequestBody().readAllBytes());
            if (delay > 0) {
                try { Thread.sleep(delay); } catch (InterruptedException e) { return; }
            }
            byte[] out = "{\"sku\":\"a\",\"available\":4,\"extra\":true}".getBytes();
            x.getResponseHeaders().add("Content-Type", "application/json");
            x.sendResponseHeaders(n <= failures ? 503 : status, out.length);
            x.getResponseBody().write(out);
            x.close();
        });
        server.start();
        r.add("inventory.url", () -> "http://localhost:" + server.getAddress().getPort());
    }

    @AfterAll
    static void stop() {
        server.stop(0);
    }

    @BeforeEach
    void reset() {
        calls.set(0);
        failures = 0;
        status = 200;
        delay = 0;
    }

    @Autowired InventoryClient client;
    @Autowired MeterRegistry meters;

    @Test
    void reads() {
        assertThat(client.available("a/b c")).isEqualTo(4);
        assertThat(path).isEqualTo("/stock/a%2Fb%20c");
        assertThat(meters.find("http.client.requests").timers()).isNotEmpty();
    }

    @Test
    void unknownSkuIsZeroAndNotRetried() {
        status = 404;
        assertThat(client.available("a")).isZero();
        assertThat(calls).hasValue(1);
    }

    @Test
    void readIsTriedThreeTimes() {
        failures = 2;
        assertThat(client.available("a")).isEqualTo(4);
        assertThat(calls).hasValue(3);
        calls.set(0);
        failures = 9;
        assertThatThrownBy(() -> client.available("a")).isInstanceOf(RuntimeException.class);
        assertThat(calls).hasValue(3);
    }

    @Test
    void clientErrorsAreNotRetried() {
        status = 400;
        assertThatThrownBy(() -> client.available("a")).isInstanceOf(RuntimeException.class);
        assertThat(calls).hasValue(1);
    }

    @Test
    void reservationIsSentOnce() {
        client.reserve("a", 2);
        assertThat(path).isEqualTo("/stock/a/reservations");
        assertThat(body.replace(" ", "")).isEqualTo("{\"quantity\":2}");
        calls.set(0);
        failures = 9;
        assertThatThrownBy(() -> client.reserve("a", 2)).isInstanceOf(RuntimeException.class);
        assertThat(calls).hasValue(1);
    }

    @Test
    void slowServiceTimesOutAndIsRetried() {
        delay = 5000;
        long start = System.nanoTime();
        assertThatThrownBy(() -> client.available("a")).isInstanceOf(RuntimeException.class);
        assertThat(Duration.ofNanos(System.nanoTime() - start)).isBetween(Duration.ofSeconds(5), Duration.ofSeconds(12));
        assertThat(calls).hasValue(3);
    }
}
