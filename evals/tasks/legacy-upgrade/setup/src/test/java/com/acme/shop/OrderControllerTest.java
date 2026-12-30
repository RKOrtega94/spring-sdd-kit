package com.acme.shop;

import static org.mockito.BDDMockito.given;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.jsonPath;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;

import java.util.List;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.autoconfigure.web.servlet.WebMvcTest;
import org.springframework.boot.test.mock.mockito.MockBean;
import org.springframework.test.web.servlet.MockMvc;

@WebMvcTest(OrderController.class)
class OrderControllerTest {

    @Autowired
    private MockMvc mvc;

    @MockBean
    private OrderService orders;

    @Test
    void returnsTheOrder() throws Exception {
        given(orders.find(7)).willReturn(new OrderView(7L, "ana", null, OrderStatus.NEW, List.of()));
        mvc.perform(get("/orders/7")).andExpect(status().isOk()).andExpect(jsonPath("$.customer").value("ana"));
    }
}
