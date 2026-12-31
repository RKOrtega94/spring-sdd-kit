---
name: spring-boot-4
description: Rules for correct Spring Boot 4 / Spring Security 7 / Spring Data JPA (Hibernate 7) code, taken from the official docs. Use when writing, reviewing or testing Java/Spring code. Corrects outdated Boot 2/3 habits.
---

# Spring Boot 4 rules

Verified against: Spring Boot 4.2

Rules marked "since 4.1" or "since 4.2" apply only from that minor; the rest apply to every 4.x. Check the version with `sdd stack` or the build file. If the project uses a later minor, check the release notes in between for what your task touches.

Baseline: Java 17+, Spring Framework 7, Jakarta EE 11, Spring Security 7, Hibernate 7 (7.4 since 4.1), Jackson 3, Testcontainers 2.
If the project is on Boot 3, these rules may not apply: check `pom.xml` / `build.gradle` first.
If `sdd` is on PATH, start with `sdd stack`: it prints the Boot version, the technologies in the build files and which reference files apply. `sdd check` flags removed APIs deterministically; run it before reviewing by eye.

## Most common mistakes (never do these)
- `@MockBean` / `@SpyBean`: removed. Use `@MockitoBean` / `@MockitoSpyBean` (`org.springframework.test.context.bean.override.mockito`).
- `spring-boot-starter-web`: deprecated. Use `spring-boot-starter-webmvc`. OAuth2 starters are `spring-boot-starter-security-oauth2-*`; `spring-boot-starter-aop` is gone, use `spring-boot-starter-aspectj`; Flyway needs `spring-boot-starter-flyway` plus `flyway-database-<db>`.
- `WebSecurityConfigurerAdapter`, `antMatchers`, `authorizeRequests`, `@EnableGlobalMethodSecurity`: gone or superseded. Use a `@Bean SecurityFilterChain`, the lambda DSL, `requestMatchers`, `authorizeHttpRequests`, `@EnableMethodSecurity`.
- `@SpringBootTest` alone does not give you MockMvc: add `@AutoConfigureMockMvc`. Prefer `RestTestClient` over `TestRestTemplate`.
- Slice annotations moved: `@WebMvcTest` is in `org.springframework.boot.webmvc.test.autoconfigure`, `@DataJpaTest` in `org.springframework.boot.data.jpa.test.autoconfigure`.
- Jackson 3: packages `tools.jackson.*`, `@JacksonComponent`, `@JacksonMixin`; customize with a `JsonMapper` bean; properties are `spring.jackson.json.read|write.*`.
- Since 4.2, `spring-boot-starter-amqp` means generic AMQP 1.0: for `@RabbitListener` and `spring.rabbitmq.*` use `spring-boot-starter-rabbitmq`.
- Since 4.2, `RestTemplate` and `TestRestTemplate` are deprecated for removal: use `RestClient` and `RestTestClient`.
- `@EnableWebMvc` turns off Boot's MVC auto-configuration; implement `WebMvcConfigurer` without it.
- `org.springframework.lang.Nullable`: use `org.jspecify.annotations.Nullable`.
- `javax.*` persistence/validation/servlet: use `jakarta.*`.

## Defaults to apply
- Constructor injection, final fields, no `@Autowired` on a single constructor.
- `@ConfigurationProperties` records with `@Validated`, registered via `@ConfigurationPropertiesScan`, instead of scattered `@Value`.
- Errors as RFC 9457 ProblemDetail (`spring.mvc.problemdetails.enabled=true` or `@RestControllerAdvice` returning `ProblemDetail`).
- Validation needs `spring-boot-starter-validation`; `@Valid` on request bodies.
- JPA: `spring.jpa.open-in-view=false`; associations LAZY (`@ManyToOne` is EAGER by default, set it); schema with Flyway/Liquibase, `ddl-auto=validate|none`; `@Version` on entities that are updated concurrently.
- Transactions on the service layer; `@Transactional(readOnly = true)` for reads, knowing it is not a write guard.
- Security: deny by default (`anyRequest().authenticated()` or `denyAll()` last); `DelegatingPasswordEncoder`; CSRF disabled only for token-authenticated APIs with `SessionCreationPolicy.STATELESS`.
- Tests: one slice per test class; Testcontainers with `@ServiceConnection` instead of H2 for persistence tests.

## Architecture
This skill does not choose one. Layered, hexagonal, DDD, monolith or microservices: follow `docs/ARCHITECTURE.md` and, where it is silent, the existing code of the same module. The rules here say how to use Spring inside that structure; where one names a layer ("service layer"), apply it to the project's equivalent.

## Details (read a file only when the task is about its subject)
Writing a plain test or adding a property does not need them. For a technology without a file here (Kafka, RabbitMQ, WebFlux, Spring Cloud...), use its official docs for the version in the build, never memory.
- [references/config-web.md](references/config-web.md): configuration properties, profiles, logging, MVC, error responses, proxies, JSON, renamed starters and properties, upgrading from Boot 3.
- [references/http-clients.md](references/http-clients.md): calling other services: `RestClient`, HTTP interfaces, timeouts, retries.
- [references/testing.md](references/testing.md): choosing a slice, Testcontainers, security tests, replacing `TestRestTemplate`.
- [references/data-jpa.md](references/data-jpa.md): DataSource, migrations, transactions, entities, queries, projections, paging, locking, auditing.
- [references/security.md](references/security.md): filter chains, authorization, method security, JWT resource server, CSRF, CORS, passwords, Actuator.
