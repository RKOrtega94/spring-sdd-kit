package com.acme.shop;

import static org.assertj.core.api.Assertions.assertThat;

import java.net.URI;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import org.junit.jupiter.api.Test;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.boot.test.web.server.LocalServerPort;

@SpringBootTest(webEnvironment = SpringBootTest.WebEnvironment.RANDOM_PORT)
class HiddenTest {

    @LocalServerPort int port;

    HttpResponse<String> send(String method, String path, String body, String... headers) throws Exception {
        var b = HttpRequest.newBuilder(URI.create("http://localhost:" + port + path)).header("Content-Type", "application/json")
                .method(method, body == null ? HttpRequest.BodyPublishers.noBody() : HttpRequest.BodyPublishers.ofString(body));
        if (headers.length > 0) b.headers(headers);
        return HttpClient.newHttpClient().send(b.build(), HttpResponse.BodyHandlers.ofString());
    }

    void problem(HttpResponse<String> r, int status, String instance) {
        assertThat(r.statusCode()).isEqualTo(status);
        assertThat(r.headers().firstValue("Content-Type").orElse("")).startsWith("application/problem+json");
        assertThat(r.body().replace(" ", "")).contains("\"instance\":\"" + instance + "\"");
    }

    @Test
    void notFound() throws Exception {
        problem(send("GET", "/orders/999", null), 404, "/orders/999");
    }

    @Test
    void frameworkErrors() throws Exception {
        problem(send("DELETE", "/orders/1", null), 405, "/orders/1");
        problem(send("GET", "/orders/abc", null), 400, "/orders/abc");
    }

    @Test
    void validation() throws Exception {
        var r = send("POST", "/orders", "{\"customer\":\"\",\"lines\":[]}");
        problem(r, 400, "/orders");
        assertThat(r.body()).contains("\"errors\"", "\"customer\"", "\"lines\"");
    }

    @Test
    void publicLocation() throws Exception {
        var r = send("POST", "/orders", "{\"customer\":\"ana\",\"lines\":[{\"sku\":\"a\",\"quantity\":1}]}",
                "X-Forwarded-Proto", "https", "X-Forwarded-Host", "shop.example", "X-Forwarded-Prefix", "/api");
        assertThat(r.statusCode()).isEqualTo(201);
        assertThat(r.headers().firstValue("Location").orElse("")).matches("https://shop\\.example/api/orders/\\d+");
    }
}
