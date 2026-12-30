package com.acme.shop;

import static org.mockito.ArgumentMatchers.any;
import static org.mockito.BDDMockito.given;
import static org.mockito.Mockito.verifyNoInteractions;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.post;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.header;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.jsonPath;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;

import java.util.List;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.webmvc.test.autoconfigure.WebMvcTest;
import org.springframework.http.MediaType;
import org.springframework.test.context.bean.override.mockito.MockitoBean;
import org.springframework.test.web.servlet.MockMvc;

@WebMvcTest(OrderController.class)
class OrderControllerTest {

    @Autowired MockMvc mvc;
    @MockitoBean OrderService orders;

    final OrderView view = new OrderView(7L, "ana", null, OrderStatus.NEW, List.of());

    @Test
    void found() throws Exception {
        given(orders.find(7)).willReturn(view);
        mvc.perform(get("/orders/7")).andExpect(status().isOk()).andExpect(jsonPath("$.customer").value("ana"));
    }

    @Test
    void unknown() throws Exception {
        given(orders.find(8)).willThrow(new OrderNotFoundException(8));
        mvc.perform(get("/orders/8")).andExpect(status().isNotFound());
    }

    @Test
    void created() throws Exception {
        given(orders.create(any())).willReturn(view);
        mvc.perform(post("/orders").contentType(MediaType.APPLICATION_JSON)
                .content("{\"customer\":\"ana\",\"lines\":[{\"sku\":\"a\",\"quantity\":1}]}"))
                .andExpect(status().isCreated()).andExpect(header().string("Location", "http://localhost/orders/7"));
    }

    @Test
    void invalid() throws Exception {
        mvc.perform(post("/orders").contentType(MediaType.APPLICATION_JSON).content("{}")).andExpect(status().isBadRequest());
        verifyNoInteractions(orders);
    }
}
