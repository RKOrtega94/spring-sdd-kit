# Testing (Spring Boot 4)

Sources: [TB] https://docs.spring.io/spring-boot/reference/testing/spring-boot-applications.html · [TC] .../testing/testcontainers.html · [MG] https://github.com/spring-projects/spring-boot/wiki/Spring-Boot-4.0-Migration-Guide · [ST] https://docs.spring.io/spring-security/reference/servlet/test/index.html · [STA] .../servlet/test/mockmvc/authentication.html · [STO] .../servlet/test/mockmvc/oauth2.html · [RN41] https://github.com/spring-projects/spring-boot/wiki/Spring-Boot-4.1-Release-Notes · [RN42] .../wiki/Spring-Boot-4.2-Release-Notes · [FW71] https://github.com/spring-projects/spring-framework/wiki/Spring-Framework-7.1-Release-Notes

## Slices and context
- Pick the narrowest slice: `@WebMvcTest` (`org.springframework.boot.webmvc.test.autoconfigure`), `@DataJpaTest` (`org.springframework.boot.data.jpa.test.autoconfigure`). One slice per test class; add `@AutoConfigure…` for extras. [TB]
- Each technology has its own test starter (`spring-boot-starter-<tech>-test`); `@WithMockUser` needs `spring-boot-starter-security-test`. [MG]
- `@SpringBootTest` no longer provides MockMvc, WebTestClient or TestRestTemplate: add `@AutoConfigureMockMvc`, `@AutoConfigureWebTestClient`, `@AutoConfigureRestTestClient`. [MG]
- Prefer `RestTestClient`; `TestRestTemplate` moved to `org.springframework.boot.resttestclient` and is deprecated since 4.2. `@RestClientTest` with `MockRestServiceServer` should build a `RestClient.Builder`. [MG] [RN42]
- Since 4.2, a static nested `@Configuration` in a superclass or enclosing test class is always picked up; before, it could be ignored. Move it out if you do not want it. [FW71]
- Since 4.1, Maven `-DskipTests` no longer skips AOT processing of tests: use `-Dmaven.test.skip`. [RN41]
- Real HTTP: `webEnvironment = RANDOM_PORT` + `@LocalServerPort`. `@Transactional` on such tests does not roll back server-side work. [TB]

## Mocks
- `@MockitoBean` / `@MockitoSpyBean` (`org.springframework.test.context.bean.override.mockito`); `@MockBean`/`@SpyBean` are removed. [MG]
- They work on test-class fields, not inside `@Configuration`; shared mocks: `@MockitoBean(types = ...)` on the class. [MG]
- Plain unit tests: `@ExtendWith(MockitoExtension.class)` with `@Mock`/`@InjectMocks`, no Spring context. [MG]

## Testcontainers (2.0)
- `@Testcontainers` + `@Container static` field + `@ServiceConnection`; dependency `spring-boot-testcontainers`. [TC]
- Container as `@Bean` with `@ServiceConnection(name = "redis")` for generic containers; prefer beans or `@ImportTestcontainers` when the cached context outlives the test. [TC]
- `@DynamicPropertySource` only when no service connection exists. [TC]
- Use the real database engine, not H2, for repository and migration tests.

## Security tests
- MockMvc must run the security filter chain (`@WebMvcTest` does; manual setup needs `apply(springSecurity())`). [STA]
- `@WithMockUser` defaults: user `user`, role `ROLE_USER`. `roles="ADMIN"` gives `ROLE_ADMIN`; `authorities="X"` is raw. [STA]
- JWT: `.with(jwt())` gives `sub=user`, `SCOPE_read`; override with `jwt().authorities(new SimpleGrantedAuthority("SCOPE_x"))`. [STO]
- POST/PUT/DELETE in MockMvc need `.with(csrf())` when CSRF is enabled.
- Method security with a wrong role throws `AccessDeniedException` from the service, not a 403. [ST]
