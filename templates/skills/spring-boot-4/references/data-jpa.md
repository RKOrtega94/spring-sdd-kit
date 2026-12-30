# Data access: DataSource, JPA, Hibernate 7

Sources: [SQL] https://docs.spring.io/spring-boot/reference/data/sql.html · [DA] .../how-to/data-access.html · [INIT] .../how-to/data-initialization.html · [TX] https://docs.spring.io/spring-data/jpa/reference/jpa/transactions.html · [LOCK] .../jpa/locking.html · [PERSIST] .../jpa/entity-persistence.html · [PROJ] .../repositories/projections.html · [QM] .../jpa/query-methods.html · [QMD] .../repositories/query-methods-details.html · [SPEC] .../jpa/specifications.html · [AUD] .../auditing.html · [HIB] https://docs.hibernate.org/orm/7.0/userguide/html_single/Hibernate_User_Guide.html · [HIG] https://docs.hibernate.org/orm/7.1/introduction/html_single/Hibernate_Introduction.html · [H73] https://docs.hibernate.org/orm/7.3/migration-guide/ · [H74] https://docs.hibernate.org/orm/7.4/migration-guide/ · [SD42] https://github.com/spring-projects/spring-data-commons/wiki/Spring-Data-2026.1-Release-Notes · [RN41] https://github.com/spring-projects/spring-boot/wiki/Spring-Boot-4.1-Release-Notes

## DataSource and schema
- Since 4.1, `spring.datasource.connection-fetch=lazy` takes a connection from the pool only when a statement runs. [RN41]
- Set `spring.datasource.url` explicitly; without it Boot tries an embedded DB. Your own `DataSource` bean turns off auto-configuration. HikariCP is the default pool (`jdbc-url`, not `url`, on a custom Hikari bean). [SQL] [DA]
- Schema with Flyway or Liquibase only: `spring-boot-starter-flyway` + `flyway-database-<db>`, migrations `V<n>__<name>.sql` in `classpath:db/migration`. Do not mix with `schema.sql`/`data.sql`. [INIT]
- `ddl-auto`: `validate` or `none` outside throwaway tests; it defaults to `create-drop` only for embedded DBs without migrations. [INIT]
- `spring.jpa.open-in-view` is on by default in web apps: set it to `false` and fetch what the view needs in the service. [SQL]
- `spring.jpa.properties.*` keys are passed through without relaxed binding: a typo is silently ignored. [DA]

## Transactions
- `@Transactional` on the service layer for multi-repository units of work; repository-level settings are ignored inside an outer transaction. [TX]
- CRUD reads are `readOnly = true`; declared `@Query` and derived methods have no transaction by default. [TX]
- `readOnly` is a hint (flush mode MANUAL), not a write guard. [TX]
- Since 4.1 (Hibernate 7.3+): collections of an entity loaded read-only cannot be modified, and `getSingleResult()` throws when the list has duplicates instead of collapsing them. [H73]
- `@Modifying` queries do not clear the persistence context: use `clearAutomatically = true`. Bulk `@Query` deletes skip `@PreRemove`; derived `deleteBy…` loads and removes one by one. [QM]

## Entities
- No-arg constructor (may be protected); class and persistent accessors not `final` (proxies). [HIB]
- equals/hashCode: never on a generated id alone, because it changes on persist and breaks `Set` membership [HIB]. Common fixes (not from the docs): a natural/business key, or `id != null && id.equals(other.id)` with a class-constant hashCode.
- LAZY "is not the default for `@ManyToOne` associations, and must be specified explicitly"; "all associations should be set `fetch=LAZY`". Write `fetch = FetchType.LAZY` on `@OneToOne` too (the docs' own examples do). Never `@ManyToMany(fetch = EAGER)`. [HIG §5.6]
- Lazy proxies used after the session ends throw `LazyInitializationException`: load what the caller needs inside the transaction (with open-in-view off). [HIG §5.6]
- N+1: fix it with a join fetch in the query or an entity graph, not with EAGER. Batch fetching (`@BatchSize`, `hibernate.default_batch_fetch_size`, off by default) only mitigates it. [HIG §5.6, §8.5]
- Entity graphs: a graph passed to `find()` is a load graph (adds to the mapping's eager associations); a fetch graph loads exactly the listed associations. [HIG §5.7]
- A join fetch cannot be lazy. A collection join fetch combined with paging: on 4.0, Hibernate paginates in memory (warning HHH90003004, known behavior, not from the fetched docs), so page the root ids first, then fetch. Since 4.1 (Hibernate 7.4) the limit is applied in SQL. [HIG §8.6] [H74]
- Load many by id in one query (`findAllById`, Hibernate `findMultiple`), not in a loop. [HIG §5.4]
- `@Version` on every entity updated concurrently ("for multiuser systems, optimistic locking is king"); a primitive version cannot signal "new". [HIG §8.16] [PERSIST]
- On `OptimisticLockException` the persistence context holds stale data: let the transaction roll back and retry the whole unit of work (or report a 409), never continue with the same entities. [HIG §5.4]
- Never set `@GeneratedValue` ids or `@Version` values by hand before persisting. [HIG §5.11]
- `save()` persists when new (null id or null non-primitive `@Version`), otherwise merges. Assigned ids: implement `Persistable`. [PERSIST]
- IDENTITY generation disables insert batching; prefer sequences where the DB supports them. [HIB]
- Timestamps: `@CreationTimestamp`/`@UpdateTimestamp` or Spring Data auditing. Set `hibernate.jdbc.time_zone` (e.g. UTC). [HIB]

## Queries and projections
- Closed interface projections and DTO records keep queries lean; `@Value` SpEL (open projections) loads the whole entity. DTO queries in JPQL need a constructor expression. [PROJ]
- `findById` targets the `@Id` property, whatever its name. [QMD]
- Since 4.2, `@Query(name = ...)` or `countName` pointing to a named query that does not exist fails at startup instead of falling back. [SD42]
- Native queries with paging need an explicit `countQuery`. `Sort` by a function needs `JpaSort.unsafe(...)`. [QM]
- `Page` runs a count query; return `Slice` (or `List` with `Pageable`) when the total is not needed. Large offsets are slow: use keyset `Window`/scrolling (needs an index, no nulls in sort keys). [QMD]
- Never pass `null` for `Pageable`/`Sort`/`Limit`: use `Pageable.unpaged()`, `Sort.unsorted()`, `Limit.unlimited()`. [QMD]
- Specifications: repository extends `JpaSpecificationExecutor<T>`; prefer the metamodel (`hibernate-processor`) over string attribute names. [SPEC]
- Streams returned by repositories must be closed (try-with-resources). [SPEC]

## Locking and auditing
- `@Lock(LockModeType...)` on query methods; redeclare CRUD methods to lock them. `READ` is a synonym of `OPTIMISTIC`; `PESSIMISTIC_WRITE` is `select ... for update`. [LOCK] [HIG §8.16]
- Never hold a pessimistic lock across a user interaction; set a lock timeout (`jakarta.persistence.lock.timeout` hint, or a Hibernate `Timeout` option). [HIG §5.4, §8.16]
- Auditing: `@EnableJpaAuditing` + `@EntityListeners(AuditingEntityListener.class)`; `@CreatedBy`/`@LastModifiedBy` need an `AuditorAware` bean. [AUD]
