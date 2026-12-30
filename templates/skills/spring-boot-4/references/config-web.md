# Configuration, web and starters (Spring Boot 4)

Sources: [EC] https://docs.spring.io/spring-boot/reference/features/external-config.html · [PR] .../features/profiles.html · [LG] .../features/logging.html · [SV] .../web/servlet.html · [DI] .../using/spring-beans-and-dependency-injection.html · [ST] .../using/structuring-your-code.html · [MG] https://github.com/spring-projects/spring-boot/wiki/Spring-Boot-4.0-Migration-Guide · [RN] .../wiki/Spring-Boot-4.0-Release-Notes · [RN41] .../wiki/Spring-Boot-4.1-Release-Notes · [RN42] .../wiki/Spring-Boot-4.2-Release-Notes · [FW71] https://github.com/spring-projects/spring-framework/wiki/Spring-Framework-7.1-Release-Notes

## Properties
- Higher-priority sources override lower ones (command line > files; `@DynamicPropertySource`/`@TestPropertySource` > app config). Lists are replaced, maps merge per key. [EC]
- Prefer `@ConfigurationProperties` over `@Value`. A single constructor (or record) binds by constructor; `@ConstructorBinding` only with several constructors. [EC]
- Register constructor-bound properties with `@ConfigurationPropertiesScan` or `@EnableConfigurationProperties`, not `@Component`. Keep them free of injected beans. [EC]
- Defaults on records: `@DefaultValue`. Nested groups are `null` unless given an empty `@DefaultValue`. [EC]
- Validate with `@Validated` + `jakarta.validation` constraints; `@Valid` on nested fields. [EC]
- `@Value("${x}")` does not see field-initializer defaults of properties classes: give an inline default `${x:false}`. [EC]
- `@PropertySource` cannot load YAML: use `spring.config.import` (with `optional:` for files that may be missing). [EC]
- `spring.config.location` replaces defaults; `spring.config.additional-location` adds. [EC]
- Env vars use upper snake case (`SPRING_DATASOURCE_URL`). [EC]
- `spring.config.import` reads `.properties` as ISO-8859-1; since 4.1 append `[encoding=utf-8]` to the location. [RN41]
- Since 4.1, constructor-bound `Optional` parameters bind as `Optional.empty()`, not `null`. Since 4.2, `@DefaultValue` resolves `${...}` placeholders. [RN41] [RN42]
- One config format per location; if `.properties` and YAML coexist, `.properties` wins. [EC]

## Profiles
- Profile-scoped YAML documents use `spring.config.activate.on-profile`. [PR]
- `spring.profiles.active|default|include|group` are rejected inside profile-specific files and `on-profile` documents. [PR]
- Groups: `spring.profiles.group.<name>[0]=...`. [PR]

## Logging
- SLF4J + default Logback. Custom config file: `logback-spring.xml` (not `logback.xml`). [LG]
- Levels: `logging.level.<logger>=...`; structured JSON: `logging.structured.format.console=ecs|gelf|logstash`. [LG]
- `logging.console.enabled=false` is new in 4.0. Logback files are UTF-8 by default. [RN] [MG]
- Rotation: `logging.logback.rollingpolicy.*`; `logging.file.max-size|max-history|total-size-cap|clean-history-on-start` no longer work in 4.2 (property metadata of the 4.2 jars).

## Web MVC and errors
- Do not use `@EnableWebMvc`: it disables Boot's MVC auto-configuration. Implement `WebMvcConfigurer`. [SV]
- ProblemDetail: `spring.mvc.problemdetails.enabled=true` (`application/problem+json`). Custom handling: `@RestControllerAdvice` extending `ResponseEntityExceptionHandler`. [SV]
- Since 4.2, `ProblemDetail.instance` is not filled in with the request path: set it yourself if clients read it. [FW71]
- `ErrorController`/`ErrorAttributes` moved to `org.springframework.boot.webmvc.error`. [SV]
- Message converters: use `ServerHttpMessageConvertersCustomizer` / `ClientHttpMessageConvertersCustomizer`; `HttpMessageConverters` beans are no longer supported. [MG]
- API versioning is built in: `spring.mvc.apiversion.*`. HTTP clients: `@HttpExchange` interfaces are auto-configured. [RN]
- `RestClient.Builder` / `WebClient.Builder` (injected, auto-configured) for outgoing calls; `RestTemplate` is deprecated since 4.2. When a user can influence the target URL, block internal addresses with an `InetAddressFilter` (since 4.1). [RN41] [RN42]
- Behind a proxy, since 4.2: `server.request.header.forwarded.strategy=web-server|framework|none` replaces `server.forward-headers-strategy` (`native` is now `web-server`); setting both fails startup. `X-Forwarded-Prefix` is ignored unless `...forwarded.use-prefix=true`, which needs `framework` on Tomcat and Jetty. [RN42]
- Since 4.2: static resources cannot be served from the classpath root (`classpath:/`), startup fails; request parameters nested more than 5 levels give a 400 (Framework 7.1.1); a server returning XML through JAXB must register the converter itself. [FW71]
- Since 4.2, WebFlux multipart defaults to 50 parts and 1MB on disk per part: `spring.webflux.multipart.max-parts|max-disk-usage-per-part`. [RN42]
- Validation requires `spring-boot-starter-validation` (Hibernate Validator 9, Jakarta Validation 3.1). [MG]

## Structure and injection
- `@SpringBootApplication` in a root package; never the default package. [ST]
- Constructor injection; no `@Autowired` on a single constructor. [DI]
- `EntityScan` is `org.springframework.boot.persistence.autoconfigure.EntityScan`. [MG]
- Do not reference auto-configuration class internals; they no longer expose public members. [RN]

## Starters and renamed things
- Starters: `webmvc`, `security-oauth2-*`, `webservices`, `aspectj` (only if AspectJ annotations are used), `flyway`, `liquibase`, `batch-jdbc` (plain `batch` is in-memory). Undertow is removed. [MG]
- RabbitMQ since 4.2: `spring-boot-starter-rabbitmq` (AMQP 0.9, classes in `org.springframework.boot.rabbitmq`) or `spring-boot-starter-amqp-rabbitmq` (AMQP 1.0). `spring-boot-starter-amqp` is generic AMQP 1.0. `spring-boot-starter-pulsar` is deprecated. [RN42]
- Jackson 3 (`tools.jackson`), `@JacksonComponent`, `@JacksonMixin`, `JsonMapper` bean, `spring.jackson.json.read|write.*`. Since 4.1, `spring.jackson.read|write.*` exists again for the features common to JSON, CBOR and XML; in 4.0 it is an error. Jackson 2 only via deprecated `spring-boot-jackson2`. [MG] [RN41]
- Renamed properties: `spring.persistence.exceptiontranslation.enabled`, `management.tracing.export.enabled`, `spring.session.data.redis.*`, `spring.mongodb.*`. [MG] [RN]
- `org.jspecify.annotations.Nullable` replaces `org.springframework.lang.Nullable`. [MG]
- `hibernate-processor` replaces `hibernate-jpamodelgen`. Spring Retry is no longer managed: use Spring Framework's core retry. [MG]
- Minors remove APIs deprecated in 4.0: `org.springframework.boot.env.EnvironmentPostProcessor` is gone in 4.2 (use `org.springframework.boot.EnvironmentPostProcessor`), `jarmode=layertools` in 4.1 (use `jarmode=tools`). [RN41] [RN42]
- While migrating: `spring-boot-properties-migrator` (runtime scope), removed afterwards. [MG]
