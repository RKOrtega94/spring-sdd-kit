# Data access: DataSource, JPA, Hibernate 7

Sources: [SQL] https://docs.spring.io/spring-boot/reference/data/sql.html · [DA] .../how-to/data-access.html · [INIT] .../how-to/data-initialization.html · [TX] https://docs.spring.io/spring-data/jpa/reference/jpa/transactions.html · [LOCK] .../jpa/locking.html · [PERSIST] .../jpa/entity-persistence.html · [PROJ] .../repositories/projections.html · [QM] .../jpa/query-methods.html · [QMD] .../repositories/query-methods-details.html · [SPEC] .../jpa/specifications.html · [AUD] .../auditing.html · [HIB] https://docs.hibernate.org/orm/7.0/userguide/html_single/Hibernate_User_Guide.html · [HIG] https://docs.hibernate.org/orm/7.1/introduction/html_single/Hibernate_Introduction.html

## DataSource and schema
- Set `spring.datasource.url` explicitly; without it Boot tries an embedded DB. Your own `DataSource` bean turns off auto-configuration. HikariCP is the default pool (`jdbc-url`, not `url`, on a custom Hikari bean). [SQL] [DA]
- Schema with Flyway or Liquibase only: `spring-boot-starter-flyway` + `flyway-database-<db>`, migrations `V<n>__<name>.sql` in `classpath:db/migration`. Do not mix with `schema.sql`/`data.sql`. [INIT]
- `ddl-auto`: `validate` or `none` outside throwaway tests; it defaults to `create-drop` only for embedded DBs without migrations. [INIT]
- `spring.jpa.open-in-view` is on by default in web apps: set it to `false` and fetch what the view needs in the service. [SQL]
- `spring.jpa.properties.*` keys are passed through without relaxed binding: a typo is silently ignored. [DA]

## Transactions
- `@Transactional` on the service layer for multi-repository units of work; repository-level settings are ignored inside an outer transaction. [TX]
- CRUD reads are `readOnly = true`; declared `@Query` and derived methods have no transaction by default. [TX]
- `readOnly` is a hint (flush mode MANUAL), not a write guard. [TX]
- `@Modifying` queries do not clear the persistence context: use `clearAutomatically = true`. Bulk `@Query` deletes skip `@PreRemove`; derived `deleteBy…` loads and removes one by one. [QM]

## Entities
- No-arg constructor (may be protected); class and persistent accessors not `final` (proxies). [HIB]
- equals/hashCode: never on a generated id alone, because it changes on persist and breaks `Set` membership [HIB]. Common fixes (not from the docs): a natural/business key, or `id != null && id.equals(other.id)` with a class-constant hashCode.
- `@ManyToOne` is EAGER by default: always set `fetch = FetchType.LAZY`. Almost all associations should be lazy; never `@ManyToMany(fetch = EAGER)`. [HIG]
- Fix N+1 with a fetch join, `@EntityGraph(attributePaths = {...})` or batch fetching, not with EAGER. [HIG] [QM]
- `@Version` on every entity updated concurrently; a primitive version cannot signal "new". [HIG] [PERSIST]
- `save()` persists when new (null id or null non-primitive `@Version`), otherwise merges. Assigned ids: implement `Persistable`. [PERSIST]
- IDENTITY generation disables insert batching; prefer sequences where the DB supports them. [HIB]
- Timestamps: `@CreationTimestamp`/`@UpdateTimestamp` or Spring Data auditing. Set `hibernate.jdbc.time_zone` (e.g. UTC). [HIB]

## Queries and projections
- Closed interface projections and DTO records keep queries lean; `@Value` SpEL (open projections) loads the whole entity. DTO queries in JPQL need a constructor expression. [PROJ]
- `findById` targets the `@Id` property, whatever its name. [QMD]
- Native queries with paging need an explicit `countQuery`. `Sort` by a function needs `JpaSort.unsafe(...)`. [QM]
- `Page` runs a count query; return `Slice` (or `List` with `Pageable`) when the total is not needed. Large offsets are slow: use keyset `Window`/scrolling (needs an index, no nulls in sort keys). [QMD]
- Never pass `null` for `Pageable`/`Sort`/`Limit`: use `Pageable.unpaged()`, `Sort.unsorted()`, `Limit.unlimited()`. [QMD]
- Specifications: repository extends `JpaSpecificationExecutor<T>`; prefer the metamodel (`hibernate-processor`) over string attribute names. [SPEC]
- Streams returned by repositories must be closed (try-with-resources). [SPEC]

## Locking and auditing
- `@Lock(LockModeType...)` on query methods; redeclare CRUD methods to lock them. [LOCK]
- Auditing: `@EnableJpaAuditing` + `@EntityListeners(AuditingEntityListener.class)`; `@CreatedBy`/`@LastModifiedBy` need an `AuditorAware` bean. [AUD]
