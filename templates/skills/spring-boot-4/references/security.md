# Security (Spring Security 7) and Actuator

Sources: [CFG] https://docs.spring.io/spring-security/reference/servlet/configuration/java.html · [AUTHZ] .../servlet/authorization/authorize-http-requests.html · [MSEC] .../servlet/authorization/method-security.html · [JWT] .../servlet/oauth2/resource-server/jwt.html · [CSRF] .../servlet/exploits/csrf.html · [CORS] .../servlet/integrations/cors.html · [PWD] .../features/authentication/password-storage.html · [MIG] .../migration/index.html · [ACT] https://docs.spring.io/spring-boot/reference/actuator/endpoints.html · [RN41] https://github.com/spring-projects/spring-boot/wiki/Spring-Boot-4.1-Release-Notes · [FW71] https://github.com/spring-projects/spring-framework/wiki/Spring-Framework-7.1-Release-Notes

## Filter chains
- `@Bean SecurityFilterChain filterChain(HttpSecurity http)` returning `http.build()`, lambda DSL (`http.csrf(c -> ...)`). `WebSecurityConfigurerAdapter` is gone. [CFG]
- Your own chain replaces Boot's default (authenticated + form login + basic): restate everything you need. [CFG]
- Several chains: `securityMatcher` picks the chain, `@Order` sets priority (lower first). Always keep a catch-all chain: a request matching no chain is unprotected. [CFG]

## Authorization
- `authorizeHttpRequests` (not `authorizeRequests`), `requestMatchers` (not `antMatchers`/`mvcMatchers`). [AUTHZ]
- First match wins: specific rules first, `anyRequest().authenticated()` or `denyAll()` last. [AUTHZ]
- `hasRole("ADMIN")` adds `ROLE_`; `hasAuthority` matches raw. JWT scopes are `SCOPE_x`. [AUTHZ] [JWT]
- FORWARD and ERROR dispatches are authorized too; permit them with `dispatcherTypeMatchers(...)` if needed. [AUTHZ]

## Method security
- Off by default: `@EnableMethodSecurity` (not `@EnableGlobalMethodSecurity`). Prefer `@PreAuthorize`; `@Secured` needs `securedEnabled = true`. [MSEC]
- Unannotated methods are not secured; keep request rules as the safety net. Self-invocation bypasses the proxy. [MSEC]
- Never `@PostAuthorize` on methods that write (the write already happened), nor combined with `@Transactional`. [MSEC]
- `@PreFilter`/`@PostFilter` filter in memory: filter in the query instead. [MSEC]

## JWT resource server
- `spring-boot-starter-security-oauth2-resource-server`; `spring.security.oauth2.resourceserver.jwt.issuer-uri`. Validates `iss`, `exp`, `nbf`; `aud` only if `audiences` is configured. [JWT]
- With your own chain, add `oauth2ResourceServer(o -> o.jwt(Customizer.withDefaults()))` yourself. Default algorithm RS256 only. [JWT]
- Since 4.1, authorities from nested claims need no converter: `spring.security.oauth2.resourceserver.jwt.authorities-claim-expressions` (SpEL), exclusive with `authorities-claim-name`. [RN41]
- Stateless APIs: `sessionManagement(s -> s.sessionCreationPolicy(STATELESS))`.

## CSRF and CORS
- CSRF is on for unsafe methods. Disable it only for APIs authenticated by token with no browser session; prefer `ignoringRequestMatchers(...)` for narrow cases; SPAs use `csrf.spa()`. [CSRF]
- CORS must run before security (preflight has no credentials): `.cors(Customizer.withDefaults())` with a `CorsConfigurationSource` bean. Since 4.2 Spring MVC no longer provides one from `@CrossOrigin`: declare it. [CORS] [FW71]

## Passwords
- `PasswordEncoderFactories.createDelegatingPasswordEncoder()`; stored as `{id}hash`. Never `NoOpPasswordEncoder` or `withDefaultPasswordEncoder` in production. [PWD]
- Tune bcrypt/argon2 cost to about one second per check; exchange credentials for a session or token instead of checking them per request. [PWD]
- Custom `AuthenticationProvider`: compare against a dummy hash when the user is missing (prevents username enumeration). [PWD]

## Actuator
- Only `health` is exposed over HTTP by default; exposing an endpoint does not secure it. [ACT]
- With your own `SecurityFilterChain`, Boot stops securing actuator: add a chain with `securityMatcher(EndpointRequest.toAnyEndpoint())` and a role check. `EndpointRequest` is in `org.springframework.boot.security.autoconfigure.actuate.web.servlet`. [ACT]
- Since 4.1, `info` can also return process details (uptime, working directory, locale): keep it protected. [RN41]
- Values in `env`/`configprops` are sanitized (`show-values` defaults to `never`); keep it that way in production. [ACT]
