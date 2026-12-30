package com.acme.shop;

import static org.assertj.core.api.Assertions.assertThat;

import java.util.List;
import org.junit.jupiter.api.Test;
import org.springframework.amqp.core.Message;
import org.springframework.amqp.core.MessageProperties;
import org.springframework.amqp.rabbit.listener.AbstractMessageListenerContainer;
import org.springframework.amqp.rabbit.listener.RabbitListenerEndpointRegistry;
import org.springframework.amqp.rabbit.listener.api.ChannelAwareMessageListener;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.context.SpringBootTest;

@SpringBootTest(properties = {"spring.rabbitmq.listener.simple.auto-startup=false", "spring.rabbitmq.listener.direct.auto-startup=false"})
class HiddenTest {

    @Autowired RabbitListenerEndpointRegistry registry;
    @Autowired OrderRepository orders;

    @Test
    void aJsonMessageMarksTheOrderAsPaid() throws Exception {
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
