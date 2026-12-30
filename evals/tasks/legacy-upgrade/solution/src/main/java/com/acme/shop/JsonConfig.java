package com.acme.shop;

import org.springframework.amqp.support.converter.JacksonJsonMessageConverter;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import tools.jackson.databind.json.JsonMapper;

@Configuration
public class JsonConfig {

    @Bean
    public JacksonJsonMessageConverter messageConverter(JsonMapper mapper) {
        return new JacksonJsonMessageConverter(mapper);
    }
}
