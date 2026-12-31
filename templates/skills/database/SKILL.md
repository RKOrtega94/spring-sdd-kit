---
name: database
description: Rules to analyze, normalize, diagram and migrate a PostgreSQL database with the db-mcp server and Flyway. Use for data models, migrations, idempotent scripts and database diagrams.
---

# Database

PostgreSQL first. For another engine say that db-mcp does not support it and work from the migrations and the engine's official documentation.

## Normalization
Recommend 1NF, 2NF and 3NF for every new or changed table. The user decides; it never blocks.

- **1NF:** one value per column and no repeating groups (`phone1`, `phone2`, lists in text). An array or `jsonb` is fine for a value that is read and written whole.
- **2NF:** no column depends on only part of a composite candidate key.
- **3NF:** no column depends on another non-key column (`city_id`, `city_name`).

Look at every candidate key, not only a surrogate `id`: it can hide a 2NF problem. A copied value that records history (price at the time of sale) is not redundancy.

Prove a suspected dependency `a -> b` with data if `query` is available: `select count(*) from (select a from t group by a having count(distinct b) > 1) x`. A result of 0 is consistent with the dependency; only the business rule proves it.

For each violation give: table, form, dependency, the anomaly it causes, the split proposed and the cost of the change. BCNF or higher and denormalization: mention them only with a concrete case.

## Diagrams

| Model | Shows |
|---|---|
| conceptual | entities and relationships; pure link tables become many-to-many |
| logical | attributes, keys and engine-neutral types |
| erd | tables, engine types, keys and cardinality |
| physical | the same plus nullability, defaults, checks and indexes |

`diagram` draws the existing database. `check_migrations` draws the tables a change creates or alters, marked `NEW` or `CHANGED`. In large databases filter by schema or tables. Relationships without a foreign key do not appear: list the ones found in the code as inferred.

## DATA_MODEL.md
1. Engine, version and connection level; or "not verified against the database".
2. Current diagram of the affected tables.
3. Proposed diagram, new and changed parts marked.
4. Tables and columns: purpose, type, key, constraint and index, with the RF or RNF that needs each.
5. Normalization: findings, recommendation and the user's decision (`PENDING` until taken).
6. Migrations: order, draft DDL, idempotency, effect on existing rows and how to go back.
7. Result of `check_migrations`, literal, or why it did not run.

## Migrations
- Never edit an applied migration: its checksum changes and Flyway stops. Write a new one.
- `flyway validate` does not run the SQL. Only `check_migrations` finds a script that fails.
- In a database with one schema for each module, pass `schema` to `check_migrations` and `describe_schema`: it is faster and avoids extensions the module does not use.
- The copy has no rows. Before `NOT NULL`, `UNIQUE`, `CHECK`, a foreign key or a type change, count with `query` the rows that would break it, and add the data fix to the migration.
- On a table with many rows recommend steps that lock less: `CREATE INDEX CONCURRENTLY` (outside a transaction), `NOT VALID` then `VALIDATE CONSTRAINT`, expand then contract. Confirm each in the documentation of the connected version.
- `DROP`, `TRUNCATE` and narrowing a type lose data: name the data, ask for a backup and leave the decision to the user.
- If the project uses Liquibase, do not add Flyway; `check_migrations` only reads Flyway folders.

## Direct changes
`apply_sql` runs up to 6000 characters in one transaction: all of it or nothing. It tries them on the copy first, so an error caused by existing rows appears only on the real database, which then keeps its state. `CREATE INDEX CONCURRENTLY` and `VACUUM` go alone. Statements on databases, roles or the server are refused: give them to the user.

## Idempotent scripts
Idempotent by default. State the reason when a script is not.

| Statement | Guard |
|---|---|
| table, index, schema, sequence, extension | `IF NOT EXISTS` |
| column | `ADD COLUMN IF NOT EXISTS` |
| drop | `IF EXISTS` |
| view, function | `CREATE OR REPLACE` |
| constraint, enum type | `DO` block that looks in `pg_constraint` or `pg_type` |
| reference data | `INSERT ... ON CONFLICT (...) DO NOTHING` or `DO UPDATE` |
| data fix | `UPDATE ... WHERE` that no longer matches after the first run |

A guard can hide an error: `CREATE TABLE IF NOT EXISTS` on a table with other columns succeeds and changes nothing. For every `HIDDEN?` line of `check_migrations` compare both definitions and use `ALTER TABLE` if they differ. Fix each `NOT IDEMPOTENT` line or justify it.

`CREATE INDEX CONCURRENTLY IF NOT EXISTS` also skips an index that an earlier failure left invalid: check `pg_index.indisvalid` first.
