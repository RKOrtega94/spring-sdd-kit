# Commands

Everything you can run or ask for with this kit. Installation is in [INSTALL.md](INSTALL.md), the workflow in [README.md](README.md#flow), and what to say in each situation in [USE_CASES.md](USE_CASES.md).

- [Installer](#installer)
- [`sdd`](#sdd): ten terminal commands
- [What you say to the agents](#what-you-say-to-the-agents)
- [`db-mcp`](#db-mcp): seven database tools, only with the optional `sdd-dba` agent
- [Development of the kit](#development-of-the-kit)

The kit adds no slash commands: in Claude Code you write to `sdd-orchestrator` in plain language.

## Installer

| Command | What it does |
|---|---|
| `npx github:RKOrtega94/spring-sdd-kit` | Asks what to install: the kit in `.spring-sdd-kit/`, the `sdd` binary, and the database agent (`db-mcp` and its connection). Without a terminal it asks nothing: kit and `sdd`, and an existing `.spring-sdd-kit/` is kept |
| `npx github:RKOrtega94/spring-sdd-kit --force` | The same, and replaces an existing `.spring-sdd-kit/` without asking |
| `follow .spring-sdd-kit/INSTALL.md` | Not a terminal command: say it to Claude Code. It asks the questions, writes the agents and deletes `.spring-sdd-kit/` |

## `sdd`

Run it in the project root. It finds Maven or Gradle by itself and uses the wrapper if there is one. `sdd help` prints the list; there is no `version` command.

| Command | Use it to |
|---|---|
| [`sdd stack`](#sdd-stack) | see the Spring Boot version, the technologies and the rules that apply |
| [`sdd similar`](#sdd-similar) | find a class or method to reuse before writing one |
| [`sdd build`](#sdd-build) | compile, and see only the errors |
| [`sdd test`](#sdd-test) | run tests, and see only the failures |
| [`sdd check`](#sdd-check) | find APIs removed or discouraged in Spring Boot 4 |
| [`sdd diff`](#sdd-diff) | read the changes without build output or lockfiles |
| [`sdd impact`](#sdd-impact) | know what a change affects and which tests to run |
| [`sdd coverage`](#sdd-coverage) | see the changed lines that no test runs |
| [`sdd mutants`](#sdd-mutants) | see whether the tests notice a bug in the changed lines |
| [`sdd proto`](#sdd-proto) | find incompatible changes in `.proto` files |

`diff`, `impact`, `coverage` and `mutants` look at the working tree against `HEAD`, new files included. To compare something else, add arguments of `git diff`: `sdd impact main`, `sdd diff --staged`, `sdd coverage main...HEAD`.

Exit codes: 0 if it worked, 2 if the command could not start (wrong arguments, no build file, missing tool), another value if the build, the tests or the check failed. `coverage` and `mutants` report and exit with 0 even when something is uncovered or a mutant survives.

### `sdd stack`

No arguments. Reads the build files without running a build, so it does not see transitive dependencies.

```
$ sdd stack
stack: Spring Boot 4.2 | gradle
uses: actuator, jpa, validation, webmvc
rules: the spring-boot-4 skill is not installed here
```

### `sdd similar`

`sdd similar <ClassName | methodName | file>...` A name with a capital letter is a class, another name is a method, and a `.java` or `.kt` file stands for its class and all its methods. It compares names, not code.

```
$ sdd similar OrderService
similar by name (read before writing: reuse, extend or say why not):
OrderService [service] src/main/java/com/acme/shop/OrderService.java
```

`sdd similar --hook` is for the Claude Code hook that INSTALL.md offers; you do not run it by hand.

### `sdd build`

No arguments. Compiles main and test code; runs no tests.

```
$ sdd build
FAIL build (gradle) 6.0s
src/test/java/com/acme/shop/OrderControllerTest.java:3: error: package org.springframework.boot.test.mock.mockito does not exist
```

### `sdd test`

`sdd test [--coverage] [filter,...]` `--coverage` goes first.

| Example | Runs |
|---|---|
| `sdd test` | the whole suite |
| `sdd test OrderTest` | one class |
| `sdd test OrderTest#paysAnOrder` | one method |
| `sdd test OrderTest,OrderServiceTest` | several, separated by commas without spaces |
| `sdd test --coverage OrderTest` | one class, and records the data for `sdd coverage` |

```
$ sdd test --coverage OrderTest
PASS 2 tests (gradle) 10.9s
```

A filter that matches nothing answers `NO TESTS ran` and fails.

### `sdd check`

No arguments. Reads code, build files and properties. `E` is an error and makes the command fail; `W` is a warning. At most three examples are shown for each rule.

```
$ sdd check
FAIL check: 2 errors, 0 warnings (Spring Boot 4.2)
src/test/java/com/acme/shop/OrderControllerTest.java:3 E mockbean: removed in Boot 4; use @MockitoBean / @MockitoSpyBean (org.springframework.test.context.bean.override.mockito)
```

### `sdd diff`

`sdd diff [git diff args]` Untracked files are listed by name; their content is not shown.

```
$ sdd diff
2 files +4 -1
+1 -1 proto/order.proto
+3 -0 src/main/java/com/acme/shop/Order.java
untracked (not in the diff; read them directly):
?? src/test/java/com/acme/shop/OrderControllerTest.java
## src/main/java/com/acme/shop/Order.java
@@ +44 public class Order {
     public void cancel() {
+        if (status == OrderStatus.PAID) {
```

### `sdd impact`

`sdd impact [git diff args]` The last line is the regression command, ready to copy.

```
$ sdd impact
changed: 1 classes, 0 without tests
  Order [entity] tests: OrderTest | used by: OrderNotFoundException, OrderRepository, OrderService, OrderView
other changes:
  proto/order.proto [proto]
regression: sdd test OrderTest
```

### `sdd coverage`

`sdd coverage [git diff args]` Needs a previous `sdd test --coverage`. JaCoCo does not have to be in the build. With Gradle only the last run counts: put all the relevant tests in one `sdd test --coverage A,B`.

```
$ sdd coverage
note: Gradle keeps coverage of the last test run only; run all relevant tests in one sdd test
coverage of changed lines: 1/2 (50%) (gradle) 6.9s
src/main/java/com/acme/shop/Order.java: uncovered 46; missed branches 45
```

### `sdd mutants`

`sdd mutants [git diff args]` PIT introduces small bugs in the changed lines and runs the related tests, without `*IT`. A mutant that is not killed is a bug your tests would let through. The related tests must pass first. Gradle needs nothing in the build; Maven needs PIT with its JUnit 5 plugin in the pom, and the command prints what to add.

```
$ sdd mutants
mutants on changed lines: 1 killed, 0 not killed, with 1 related test classes (gradle) 19.4s
```

It is slow, over three minutes in one trial, when the related tests start Spring and a container.

### `sdd proto`

`sdd proto [buf input]` Needs [`buf`](https://buf.build/docs/installation). Compares with the default branch, or with the input you give, for example `sdd proto ".git#tag=v1.0.0"`. It also runs the linter if the project has a `buf.yaml`.

```
$ sdd proto
lint: skipped (no buf.yaml)
breaking: 1 issues
proto/order.proto:6:3:Field "2" with name "customer" on message "Order" changed type from "string" to "int64".
```

## What you say to the agents

Write in your own language. The orchestrator picks the agent.

For a small change you answer once: read `CHANGE.md`, then say "approved, go ahead". Say "use the full flow" or "use the short flow" to choose. The steps of the full flow:

| Step | You say, for example | What happens |
|---|---|---|
| Start | "Clients need an optional phone number. Write the spec" | `sdd-planner` writes `SPEC.md`; you get the open questions |
| Approve the spec | "I approve the spec" | `sdd-dba`, if installed and tables change, writes `DATA_MODEL.md`; then `PLAN.md` and `TASKS.md` |
| Approve the plan | "I approve the plan" | Recorded. No code yet |
| Authorize | "I authorize the implementation" | Code and tests, migration check, review, QA and final review |
| Decide on a defect | "Fix it" or "Accept it as a limitation" | The fix is reviewed and tested again, or the limitation is recorded in the spec |
| QA only | "Run QA on my changes" | `sdd-qa` tests the change and what it affects |
| Database | see [`db-mcp`](#db-mcp) | `sdd-dba` |

In the full flow, approving documents never authorizes code: they are two answers, although you can give them in one message.

## `db-mcp`

The agents call these tools; you ask in plain language. PostgreSQL only.

| Tool | You say, for example | `DB_ACCESS` | Changes the database |
|---|---|---|---|
| `engine_info` | "Which database engine and version do I have?" | `read` | No |
| `describe_schema` | "Describe the table orders" | `read` | No |
| `diagram` | "Show the conceptual, logical, physical and ERD models" | `read` | No |
| `query` | "How many orders have no lines?" | `read` | No |
| `check_migrations` | "Try my migrations" | `test` | No, it uses a disposable copy |
| `migrate` | "Apply the pending migrations" | `migrate` | Yes, after you confirm |
| `apply_sql` | "Create a table note", "Add a column", "Drop the table note" | `migrate` | Yes, after you confirm |

Each level includes the ones before it: `read`, `test`, `migrate`.

### Parameters

| Tool | Parameters |
|---|---|
| `engine_info` | none |
| `describe_schema` | `schema`, `tables` (both optional; default: all) |
| `diagram` | `kind`: `conceptual`, `logical`, `erd` or `physical`; `schema` and `tables` optional |
| `query` | `sql`: one `SELECT`, `WITH`, `VALUES`, `SHOW` or `EXPLAIN`; `limit`: 50 by default, 500 at most. Refused if the role is a superuser |
| `check_migrations` | `locations`: default `src/main/resources/db/migration`; `schema`; `sql`: draft DDL to try before the file exists. All optional |
| `migrate` | `locations`, `schema` (both optional) |
| `apply_sql` | `sql`: at most 6000 characters, without `BEGIN` or `COMMIT`, because it runs in one transaction; `schema` optional |

### Confirming a change

`migrate` and `apply_sql` first try the change on a copy without rows. Then the server opens a dialog; its first line says what changes:

```
MCP server "db" requests your input
Apply to database shop on 127.0.0.1:5432 as shop_owner? DROPPED table public.note (0 rows)

❯ Database*:  Type something…
              Type shop to apply this change
  Accept    Decline
```

Type the database name and choose **Accept**. Anything else applies nothing, and the agent is told not to try again. Claude Code cuts a long message: read the complete SQL in the permission prompt that comes before (`apply_sql`) or in the migration file (`migrate`).

The copy has no rows, so an error caused by existing data, such as a new `NOT NULL` column, appears only on the real database, which then rejects the change.

### Configuration

`db-mcp --env-file .env.db` is the only option of the command; `.mcp.json` runs it for you. A variable that is already in the environment wins over the file.

| Variable | Meaning |
|---|---|
| `DB_DSN` | Required. `postgres://user:password@host:5432/name` |
| `DB_ACCESS` | `read` (default), `test` or `migrate` |
| `DB_TEST_DSN` | Server for the disposable copies when you do not use Docker; its role needs `CREATEDB`. It also needs `flyway` and `pg_dump` on PATH |
| `DB_TEST_IMAGE` | Docker image for the copy, when the schema needs an extension |
| `FLYWAY_*` | Your Flyway settings, such as `FLYWAY_TABLE` or `FLYWAY_PLACEHOLDERS_*` |

The installer can write this file: it asks for the connection, hides the password, adds `.env.db` to `.gitignore` first and never overwrites an existing one. If you write it yourself, keep it out of git, and encode symbols in the password (`@` is `%40`).

If the agent says it has no database, Claude Code may have skipped the server at startup, because "Continue without using this MCP server" is the preselected answer. Run `claude mcp reset-project-choices`, restart and choose "Use this MCP server".

## Development of the kit

From a clone of this repository:

| Command | What it does |
|---|---|
| `go test ./...` | Tests of `sdd` |
| `go build -o sdd ./cmd/sdd` | Builds `sdd` |
| `node --test` | Tests of the installer |
| `cd cmd/db-mcp && go test ./...` | Tests of `db-mcp`. `DB_TEST_DSN`, a role with `CREATEDB` that is not a superuser, turns on the ones that need a database |
| `cd cmd/db-mcp && go build -o db-mcp .` | Builds `db-mcp` (Go 1.25 or later) |
| `python3 evals/run.py --arms solution` | Checks the graders of the skill evals; free |
| `python3 evals/run.py --arms none,skill` | Runs the evals with agents; costs tokens. Options: `--tasks`, `--reps`, `--jobs`, `--model`, `--out` |
