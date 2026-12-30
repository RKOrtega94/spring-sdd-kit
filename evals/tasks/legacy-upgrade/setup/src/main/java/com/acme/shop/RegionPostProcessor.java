package com.acme.shop;

import java.util.Map;
import org.springframework.boot.SpringApplication;
import org.springframework.boot.env.EnvironmentPostProcessor;
import org.springframework.core.env.ConfigurableEnvironment;
import org.springframework.core.env.MapPropertySource;

/** Derives shop.region from the name of the data center. */
public class RegionPostProcessor implements EnvironmentPostProcessor {

    @Override
    public void postProcessEnvironment(ConfigurableEnvironment environment, SpringApplication application) {
        String dc = environment.getProperty("DATA_CENTER", "eu-1");
        environment.getPropertySources().addLast(new MapPropertySource("region", Map.of("shop.region", dc.substring(0, 2))));
    }
}
