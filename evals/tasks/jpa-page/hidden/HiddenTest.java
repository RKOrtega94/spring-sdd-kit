package com.acme.shop;

import static org.assertj.core.api.Assertions.assertThat;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.jsonPath;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;

import jakarta.persistence.EntityManagerFactory;
import java.util.List;
import org.hibernate.SessionFactory;
import org.hibernate.stat.Statistics;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.boot.webmvc.test.autoconfigure.AutoConfigureMockMvc;
import org.springframework.test.web.servlet.MockMvc;

@SpringBootTest(properties = "spring.jpa.properties.hibernate.generate_statistics=true")
@AutoConfigureMockMvc
class HiddenTest {

    @Autowired MockMvc mvc;
    @Autowired OrderRepository orders;
    @Autowired EntityManagerFactory emf;

    @BeforeEach
    void seed() {
        orders.deleteAll();
        for (int i = 0; i < 40; i++) {
            orders.save(new Order("ana", "n" + i, List.of(new OrderLine("a", 1), new OrderLine("b", 2), new OrderLine("c", 3))));
        }
        orders.save(new Order("eva", null, List.of()));
    }

    @Test
    void returnsTheRequestedPage() throws Exception {
        mvc.perform(get("/orders?customer=ana&page=1&size=5")).andExpect(status().isOk())
                .andExpect(jsonPath("$.content.length()").value(5))
                .andExpect(jsonPath("$.content[0].note").value("n5"))
                .andExpect(jsonPath("$.content[4].note").value("n9"))
                .andExpect(jsonPath("$.content[4].lines.length()").value(3))
                .andExpect(jsonPath("$.totalElements").value(40));
    }

    @Test
    void ordersWithoutLinesAreIncluded() throws Exception {
        mvc.perform(get("/orders?customer=eva&page=0&size=5")).andExpect(jsonPath("$.content.length()").value(1));
    }

    @Test
    void statementsDoNotGrowAndPagingIsDoneInSql() throws Exception {
        Statistics stats = emf.unwrap(SessionFactory.class).getStatistics();
        stats.clear();
        mvc.perform(get("/orders?customer=ana&page=0&size=30")).andExpect(status().isOk());
        assertThat(stats.getPrepareStatementCount()).isLessThanOrEqualTo(4);
        assertThat(stats.getEntityLoadCount()).isLessThanOrEqualTo(30 * 4);
    }

    @Test
    void sizeIsBounded() throws Exception {
        int s = mvc.perform(get("/orders?customer=ana&page=0&size=1000000000")).andReturn().getResponse().getStatus();
        assertThat(s).isIn(200, 400);
        assertThat(mvc.perform(get("/orders?customer=ana&page=-1&size=5")).andReturn().getResponse().getStatus()).isLessThan(500);
    }
}
