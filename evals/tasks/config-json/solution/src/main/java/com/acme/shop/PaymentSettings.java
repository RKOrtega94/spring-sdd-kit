package com.acme.shop;

import jakarta.validation.constraints.Max;
import jakarta.validation.constraints.Min;
import jakarta.validation.constraints.NotNull;
import java.net.URI;
import java.time.Duration;
import org.springframework.boot.context.properties.ConfigurationProperties;
import org.springframework.boot.context.properties.bind.DefaultValue;
import org.springframework.validation.annotation.Validated;

@Validated
@ConfigurationProperties("payments")
public record PaymentSettings(@NotNull URI url, @DefaultValue("5s") Duration timeout,
        @DefaultValue("3") @Min(1) @Max(10) int maxAttempts) {
}
