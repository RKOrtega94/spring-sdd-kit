# spring-sdd-kit

A reusable multi-agent setup for [Claude Code](https://claude.com/claude-code) that enforces Spec-Driven Development: `SPEC -> PLAN -> TASKS -> implement -> validate`. Six role-separated agents, an optional database adviser and doc templates, installable into any project. Java/Spring Boot first; other stacks work through the build/test commands you give at install.

## Roles

| Agent | Role | Writes files |
|---|---|---|
| `sdd-orchestrator` | Runs as the main session. Thinks, decides, delegates, owns architecture. | No |
| `sdd-planner` | Drafts SPEC, PLAN and TASKS and verifies them against the code. Records an approval only when the orchestrator relays yours. | Only the feature folder |
| `sdd-implementer` | Writes code, tests, technical docs; runs build/test; records TASKS status and evidence. | Yes |
| `sdd-explorer` | Reads and reports with `path:line`. | No |
| `sdd-reviewer` | Stage 1: spec compliance (each RF/RNF/CA in scope has code and a proving test, or recorded evidence if it is manual or eval). Stage 2: quality and security. Verdict Approve / Warning / Block. | No |
| `sdd-qa` | Runs when a feature's tasks are done and reviewed, or on demand. Scopes from the diff (`sdd impact`), writes tests for the changed behavior and its blast radius, runs them plus regression, measures changed-line coverage and mutants. Verdict Pass / Fail with reproductions. | Only `src/test/` |
| `sdd-dba` (optional) | Database adviser for PostgreSQL: analyzes the schema, recommends a normalized model, draws diagrams and tries the migrations. Installed only if you ask for it; it recommends and you decide. | Only `DATA_MODEL.md` and `docs/database/` |

You choose the model of each agent at install time (or `inherit`).

## Flow

1. Discovery (explorer) -> 2. SPEC (planner writes, orchestrator reviews, you approve) -> 3. PLAN + TASKS (same; **Gate A**: SPEC and PLAN approved) -> **Gate B**: you separately authorize implementation -> 4. Implement (implementer) -> 5. Review each task (reviewer; findings go back to the implementer) -> 6. QA, then a review of the whole feature (a later fix in production code repeats both) -> 7. Completion report.

**Small changes** take a shorter way: one document of at most 60 lines (`CHANGE.md`), one answer from you that approves it and authorizes the code, one implementation with the full suite, and one review. QA runs only if you ask. The orchestrator says which flow it uses; [`docs/SDD.md`](templates/docs/SDD.md#small-changes) has the conditions, and you can always ask for the full flow.

What to say in each situation is in [USE_CASES.md](USE_CASES.md).

In the full flow, approving documents is never authorization to implement. Only one build/test run happens at a time.

## Install

In the target project run:

```
npx github:RKOrtega94/spring-sdd-kit
```

It asks what to install: the kit, in `.spring-sdd-kit/`; the [`sdd` binary](#sdd-cli-token-saver) for your OS; and the optional [database agent](#database-adviser-optional), with its connection if you want. The password is not shown and goes only to `.env.db`, after adding that file to `.gitignore`. Without a terminal (a script, or Claude Code) it asks nothing and installs the kit and `sdd`. Then tell Claude Code:

> follow .spring-sdd-kit/INSTALL.md

(Without Node: clone this repo and tell Claude Code to follow INSTALL.md.)

The agent asks which models, commands and options to use, renders the templates into `.claude/agents/`, and updates `CLAUDE.md` and `.claude/settings.json` with your consent.

## `sdd` CLI (token saver)

Optional Go binary that runs noisy tools and prints only what an agent needs. Every command, with examples, is in [COMMANDS.md](COMMANDS.md).

`npx github:RKOrtega94/spring-sdd-kit` installs it: it downloads the binary of the same version for your OS (Linux and macOS on amd64 and arm64, Windows on amd64) and verifies its checksum. An `sdd` already on PATH is updated in place; otherwise it goes to `~/.local/bin` (`%APPDATA%\npm` on Windows). If the download fails, the kit is still copied. If `.spring-sdd-kit/` already exists it asks before replacing it; without a terminal it keeps it, unless you add `--force`.

With Go:

```
go install github.com/RKOrtega94/spring-sdd-kit/cmd/sdd@latest
```

By hand: download the binary for your platform from the [latest release](https://github.com/RKOrtega94/spring-sdd-kit/releases/latest) (`sdd-<os>-<arch>`, plus `checksums.txt`), rename it to `sdd` and put it on PATH.

| Command | Output |
|---|---|
| `sdd build` | `OK build (gradle) 14.2s`, or only compiler errors as `file:line` + symbol/location |
| `sdd test [--coverage] [A[#m],B,...]` | `PASS 42 tests`, or each failure with its message and project-only stack frames. `--coverage` also records JaCoCo data for `sdd coverage` |
| `sdd diff [git diff args]` | working tree against `HEAD` by default, staged changes included; per-file `+a -d`, untracked files, hunks with new-side line numbers; skips build output, lockfiles, generated code |
| `sdd stack` | Spring Boot version, technologies found in the build files, and which `spring-boot-4` rule files apply; runs no build, so it does not see transitive dependencies |
| `sdd similar <Name or file>` | existing classes and methods with similar names, to reuse before writing; compares names, not bodies. As an optional Claude Code hook it runs when an agent creates a class |
| `sdd check` | `file:line E/W rule: fix` for removed or discouraged Spring/Java APIs (`@MockBean`, `WebSecurityConfigurerAdapter`, `starter-web`, `javax.*`...), gated by the detected Boot version; no tokens spent |
| `sdd impact [git diff args]` | changed and deleted classes with kind (controller, service, entity...), their tests and users, untested ones, and a ready `sdd test A,B` regression command |
| `sdd coverage [git diff args]` | JaCoCo coverage of the changed lines only: uncovered lines and missed branches. Reads the last `sdd test --coverage` run; JaCoCo does not have to be in the build |
| `sdd mutants [git diff args]` | PIT mutants on the changed lines that no test kills. Runs only the related tests, without `*IT`. Gradle needs nothing in the build; Maven needs PIT with its JUnit 5 plugin in the pom (the command prints it) |
| `sdd proto [buf input]` | `buf lint` and `buf breaking` against the default branch (needs `buf`) |

Detects Maven or Gradle (wrapper first) in the current directory. Exit code is non-zero on failure.

## Database adviser (optional)

`sdd-dba` works through `db-mcp`, a small MCP server in Go (`cmd/db-mcp/`, its own module, so `sdd` stays free of dependencies). PostgreSQL only for now. On connection it tells the agent the exact version and its official documentation.

| Tool | Result | `DB_ACCESS` |
|---|---|---|
| `engine_info` | engine, version, documentation, what the user can do | `read` |
| `describe_schema` | tables, keys, constraints, indexes, estimated rows | `read` |
| `diagram` | Mermaid: conceptual, logical, erd or physical | `read` |
| `query` | one read-only statement; refused for a superuser | `read` |
| `check_migrations` | tries the pending Flyway migrations, and draft DDL, on a disposable copy of the schema: errors, `IF NOT EXISTS` that hid a difference, scripts that cannot run twice, diagram of the change | `test` |
| `migrate` | applies them to the database if the check passes and the user confirms | `migrate` |
| `apply_sql` | creates, alters or drops tables and other loose SQL, in one transaction, if the check passes and the user confirms | `migrate` |

`flyway validate` accepts a script that later fails, because it does not run it; `check_migrations` runs it. The copy has no rows, so errors caused by existing data are looked for with `query`. It uses Docker or, without it, a local PostgreSQL (`DB_TEST_DSN`) with `flyway` and `pg_dump`; the rest needs neither. For a change, the server itself asks the user, in a dialog with the SQL, the tables affected and their rows; the user types the database name, and the agent cannot answer for them. A client without dialogs cannot apply changes. The real limit is the database role: use a read-only one unless you need changes.

## Spring Boot 4 skill

`templates/skills/spring-boot-4/` holds rules extracted from the official Spring Boot 4, Spring Security 7, Spring Data JPA and Hibernate 7 docs, each with its source. Popular community skills still teach Boot 3 habits (`@MockBean`, `starter-web`); this one corrects them. For Spring Boot projects the installer copies it to `.claude/skills/` and preloads it in the implementer, reviewer and QA. `SKILL.md` stays short; the details in `references/` are read on demand; `sdd stack` tells the agent which ones fit the project. The skill does not pick an architecture: in an existing project the installer detects it from the code and in a new one it asks; it goes to `docs/ARCHITECTURE.md`, which every agent follows. `docs/DESIGN_RULES.md` holds the SOLID, object-orientation and reuse rules and the practices for each architecture and dependency: the reviewer blocks on a proven violation.

### Keeping it current

- Each feature: `sdd-planner` reads the official docs for the versions in your build and records the links in the PLAN.
- The kit: the skill states the Spring Boot version it was verified against. `sdd stack` warns when your project is ahead of it, and a weekly workflow (`spring-watch.yml`) opens an issue in this repo when a new minor is released. A person reviews every rule change; you get it by updating the kit.

## Optional plugins

All optional; the installer asks about each one and installs only what you pick: ECC (specialist agents), ponytail (simplest code), caveman (terse output), engram (memory) and graphify (code graph). With ECC, the orchestrator can also call its Java build, PostgreSQL, security and Java review agents as advisers; the SDD flow and `sdd-reviewer`'s verdict still decide. Use one memory tool and one code-graph tool.

## Requirements

Node 18+ for `npx` (optional), Claude Code with subagent support (`.claude/agents/`) and Python 3 with PyYAML (or any YAML parser) for the install validation step.

## Limits

- The reviewer and the implementer have unrestricted `Bash`. The reviewer is read-only by instruction only (a prompt rule, not enforcement); the explorer is read-only because it only has `Read`, `Grep` and `Glob` (plus any extra tools you grant); the main session's permission mode can override its `permissionMode: plan`.
- The planner's write limit (feature folder only) is also by instruction only.
- The SDD subagents have no `Agent` tool; only the main-session orchestrator delegates.
- Model aliases depend on your harness.

## Layout

`templates/agents/` agent files, `templates/CLAUDE.section.md`, `templates/docs/` (SDD, architecture, design rules, SPEC, PLAN, TASKS, CHANGE, generic rules). Placeholders use `{{NAME}}`; see INSTALL.md. `cmd/sdd/` is the Go CLI and `cmd/db-mcp/` the database MCP server.

## License

MIT. See LICENSE and NOTICE.
