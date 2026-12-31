# Outgoing HTTP calls (Spring Boot 4)

Sources: [RC] https://docs.spring.io/spring-boot/reference/io/rest-client.html · [RF] https://docs.spring.io/spring-framework/reference/integration/rest-clients.html · [RS] https://docs.spring.io/spring-framework/reference/core/resilience.html. Lines without a source are practice, not taken from the docs.

## Client
- `RestClient`, or `WebClient` only in a reactive application. Starter: `spring-boot-starter-restclient`. [RC]
- Inject the auto-configured `RestClient.Builder`. `RestClient.create()` and `RestClient.builder()` skip Boot's configuration: converters, metrics, `spring.http.clients.*`. The builder is stateful: `clone()` it to build several clients in one class. [RC]
- Several endpoints of one service: an `@HttpExchange` interface with `@ImportHttpServices(group = "x", types = ...)`, configured with `spring.http.serviceclient.x.base-url|connect-timeout|read-timeout`. [RC]
- Pass values as URI variables (`uri("/stock/{sku}", sku)`), never by concatenation. [RF]

## Timeouts
- Boot sets none: always set both. `spring.http.clients.connect-timeout|read-timeout` for all clients; for one client, its group, or `HttpClientSettings.defaults().withTimeouts(connect, read)` with `ClientHttpRequestFactoryBuilder`. [RC]
- The caller waits up to attempts x (connect + read) + delays: keep that below its own timeout, and make no HTTP call inside a database transaction.

## Errors and retries
- `retrieve()` throws on 4xx and 5xx (`RestClientResponseException`); no answer is a `ResourceAccessException`. `exchange()` ignores the status handlers: check the status yourself. [RF]
- Retry with Spring Framework, not with a loop: `RetryTemplate` with a `RetryPolicy`, or `@Retryable` on a method called from another bean plus `@EnableResilientMethods`. [RS]
- `maxRetries` does not count the first call: 3 attempts are `maxRetries(2)`. The default retries every exception, 4xx included: limit it with `includes` to 5xx and no answer. [RS]
- Always a delay, with `multiplier` and `jitter` when many instances call the same service.
- Retry only what is safe to repeat (GET, PUT, DELETE). A POST only if the service accepts an idempotency key: a timeout does not say whether it was processed.
- `RetryTemplate.execute` throws the checked `RetryException`, with the last failure as its cause; `invoke` takes a lambda without checked exceptions.
