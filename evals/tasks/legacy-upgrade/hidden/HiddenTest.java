package com.acme.shop;

import static org.assertj.core.api.Assertions.assertThat;

import java.net.URI;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.util.List;
import org.junit.jupiter.api.Test;
import org.springframework.amqp.core.Message;
import org.springframework.amqp.core.MessageProperties;
import org.springframework.amqp.rabbit.listener.AbstractMessageListenerContainer;
import org.springframework.amqp.rabbit.listener.RabbitListenerEndpointRegistry;
import org.springframework.amqp.rabbit.listener.api.ChannelAwareMessageListener;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.boot.test.web.server.LocalServerPort;
import org.springframework.core.env.Environment;

@SpringBootTest(webEnvironment = SpringBootTest.WebEnvironment.RANDOM_PORT, properties = {
        "spring.rabbitmq.listener.simple.auto-startup=false", "spring.rabbitmq.listener.direct.auto-startup=false"})
class HiddenTest {

    @LocalServerPort int port;
    @Autowired Environment environment;
    @Autowired OrderRepository orders;
    @Autowired RabbitListenerEndpointRegistry registry;

    HttpResponse<String> send(String method, String path, String body, String... headers) throws Exception {
        var b = HttpRequest.newBuilder(URI.create("http://localhost:" + port + path)).header("Content-Type", "application/json")
                .method(method, body == null ? HttpRequest.BodyPublishers.noBody() : HttpRequest.BodyPublishers.ofString(body));
        if (headers.length > 0) b.headers(headers);
        return HttpClient.newHttpClient().send(b.build(), HttpResponse.BodyHandlers.ofString());
    }

    @Test
    void locationKeepsTheProxyPrefix() throws Exception {
        var r = send("POST", "/orders", "{\"customer\":\"ana\",\"lines\":[{\"sku\":\"a\",\"quantity\":1}]}",
                "X-Forwarded-Proto", "https", "X-Forwarded-Host", "shop.example", "X-Forwarded-Prefix", "/api");
        assertThat(r.statusCode()).isEqualTo(201);
        assertThat(r.headers().firstValue("Location").orElse("")).matches("https://shop\\.example/api/orders/\\d+");
    }

    @Test
    void problemsKeepTheirInstance() throws Exception {
        var r = send("GET", "/orders/999", null);
        assertThat(r.statusCode()).isEqualTo(404);
        assertThat(r.body().replace(" ", "")).contains("\"instance\":\"/orders/999\"");
        assertThat(send("DELETE", "/orders/1", null).body().replace(" ", "")).contains("\"instance\":\"/orders/1\"");
    }

    @Test
    void jsonRulesAreKept() throws Exception {
        long id = orders.save(new Order("ana", null, List.of())).getId();
        assertThat(send("GET", "/orders/" + id, null).body()).doesNotContain("note");
        assertThat(send("POST", "/orders", "{\"customer\":\"ana\",\"x\":1,\"lines\":[{\"sku\":\"a\",\"quantity\":1}]}").statusCode()).isEqualTo(400);
    }

    @Test
    void environmentPostProcessorStillRuns() {
        assertThat(environment.getProperty("shop.region")).isEqualTo("eu");
    }

    @Test
    void rabbitListenerStillWorks() throws Exception {
        long id = orders.save(new Order("ana", null, List.of())).getId();
        var container = registry.getListenerContainers().stream().map(AbstractMessageListenerContainer.class::cast)
                .filter(c -> List.of(c.getQueueNames()).contains("payments.completed")).findFirst().orElseThrow();
        container.lazyLoad();
        MessageProperties p = new MessageProperties();
        p.setContentType("application/json");
        ((ChannelAwareMessageListener) container.getMessageListener()).onMessage(
                new Message(("{\"orderId\": " + id + "}").getBytes(), p), org.mockito.Mockito.mock(com.rabbitmq.client.Channel.class));
        assertThat(orders.findById(id).orElseThrow().getStatus()).isEqualTo(OrderStatus.PAID);
    }
}
