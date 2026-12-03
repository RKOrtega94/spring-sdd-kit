---
name: spring-boot-4
description: Rules for correct Spring Boot 4 / Spring Security 7 / Spring Data JPA (Hibernate 7) code, taken from the official docs. Use when writing, reviewing or testing Java/Spring code. Corrects outdated Boot 2/3 habits.
---

# Spring Boot 4 rules

Baseline: Java 17+, Spring Framework 7, Jakarta EE 11, Spring Security 7, Hibernate 7, Jackson 3, Testcontainers 2.
If the project is on Boot 3, these rules may not apply: check `pom.xml` / `build.gradle` first.
If `sdd` is on PATH, `sdd check` flags removed APIs deterministically; run it before reviewing by eye.

## Most common mistakes (never do these)
- `@MockBean` / `@SpyBean`: removed. Use `@MockitoBean` / `@MockitoSpyBean` (`org.springframework.test.context.bean.override.mockito`).
- `spring-boot-starter-web`: deprecated. Use `spring-boot-starter-webmvc`. OAuth2 starters are `spring-boot-starter-security-oauth2-*`; AOP is `spring-boot-starter-aspectj`; Flyway needs `spring-boot-starter-flyway` plus `flyway-database-<db>`.
- `WebSecurityConfigurerAdapter`, `antMatchers`, `authorizeRequests`, `@EnableGlobalMethodSecurity`: gone or superseded. Use a `@Bean SecurityFilterChain`, the lambda DSL, `requestMatchers`, `authorizeHttpRequests`, `@EnableMethodSecurity`.
- `@SpringBootTest` alone does not give you MockMvc: add `@AutoConfigureMockMvc`. Prefer `RestTestClient` over `TestRestTemplate`.
- Slice annotations moved: `@WebMvcTest` is in `org.springframework.boot.webmvc.test.autoconfigure`, `@DataJpaTest` in `org.springframework.boot.data.jpa.test.autoconfigure`.
- Jackson 3: packages `tools.jackson.*`, `@JacksonComponent`, `@JacksonMixin`; customize with a `JsonMapper` bean; properties are `spring.jackson.json.read|write.*`.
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

## Details (read only the file you need)
- [references/config-web.md](references/config-web.md): properties, profiles, logging, MVC, errors, HTTP clients, starters and renamed properties.
- [references/testing.md](references/testing.md): slices, mocks, MockMvc/RestTestClient, Testcontainers, security tests.
- [references/data-jpa.md](references/data-jpa.md): DataSource, migrations, transactions, entities, queries, projections, paging, locking, auditing.
- [references/security.md](references/security.md): filter chains, authorization, method security, JWT resource server, CSRF, CORS, passwords, Actuator.
