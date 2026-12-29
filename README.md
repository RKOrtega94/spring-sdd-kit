# spring-sdd-kit

A reusable multi-agent setup for [Claude Code](https://claude.com/claude-code) that enforces Spec-Driven Development: `SPEC -> PLAN -> TASKS -> implement -> validate`. Six role-separated agents plus doc templates, installable into any project. Java/Spring Boot first; other stacks work through the build/test commands you give at install.

## Roles

| Agent | Role | Writes files |
|---|---|---|
| `sdd-orchestrator` | Runs as the main session. Thinks, decides, delegates, owns architecture. | No |
| `sdd-planner` | Drafts SPEC, PLAN and TASKS and verifies them against the code. Records an approval only when the orchestrator relays yours. | Only the feature folder |
| `sdd-implementer` | Writes code, tests, technical docs; runs build/test; records TASKS status and evidence. | Yes |
| `sdd-explorer` | Reads and reports with `path:line`. | No (plan mode) |
| `sdd-reviewer` | Stage 1: spec compliance (each RF/RNF/CA in scope has code and a proving test, or recorded evidence if it is manual or eval). Stage 2: quality and security. Verdict Approve / Warning / Block. | No |
| `sdd-qa` | Runs when a feature's tasks are done and reviewed, or on demand. Scopes from the diff (`sdd impact`), writes tests for the changed behavior and its blast radius, runs them plus regression, measures changed-line coverage and mutants. Verdict Pass / Fail with reproductions. | Only `src/test/` |

You choose the model of each agent at install time (or `inherit`).

## Flow

1. Discovery (explorer) -> 2. SPEC (planner writes, orchestrator reviews, you approve) -> 3. PLAN + TASKS (same; **Gate A**: SPEC and PLAN approved) -> **Gate B**: you separately authorize implementation -> 4. Implement (implementer) -> 5. Review each task (reviewer; findings go back to the implementer) -> 6. QA, then a review of the whole feature (a later fix in production code repeats both) -> 7. Completion report. QA is optional for a small change without a feature folder.

Approving documents is never authorization to implement. Only one build/test run happens at a time.

## Install

In the target project run:

```
npx github:RKOrtega94/spring-sdd-kit
```

It copies the kit to `.spring-sdd-kit/`. Then tell Claude Code:

> follow .spring-sdd-kit/INSTALL.md

(Without Node: clone this repo and tell Claude Code to follow INSTALL.md.)

The agent asks which models, commands and options to use, renders the templates into `.claude/agents/`, and updates `CLAUDE.md` and `.claude/settings.json` with your consent.

## `sdd` CLI (token saver)

Optional Go binary that runs noisy tools and prints only what an agent needs.

```
go install github.com/RKOrtega94/spring-sdd-kit/cmd/sdd@latest
```

Without Go, download the binary for your platform from the [latest release](https://github.com/RKOrtega94/spring-sdd-kit/releases/latest) (`sdd-<os>-<arch>`, plus `checksums.txt`), rename it to `sdd` and put it on PATH.

| Command | Output |
|---|---|
| `sdd build` | `OK build (gradle) 14.2s`, or only compiler errors as `file:line` + symbol/location |
| `sdd test [A[#m],B,...]` | `PASS 42 tests`, or each failure with its message and project-only stack frames |
| `sdd diff [git diff args]` | working tree against `HEAD` by default, staged changes included; per-file `+a -d`, untracked files, hunks with new-side line numbers; skips build output, lockfiles, generated code |
| `sdd check` | `file:line E/W rule: fix` for removed or discouraged Spring/Java APIs (`@MockBean`, `WebSecurityConfigurerAdapter`, `starter-web`, `javax.*`...), gated by the detected Boot version; no tokens spent |
| `sdd impact [git diff args]` | changed and deleted classes with kind (controller, service, entity...), their tests and users, untested ones, and a ready `sdd test A,B` regression command |
| `sdd coverage [git diff args]` | JaCoCo coverage of the changed lines only: uncovered lines and missed branches (needs the JaCoCo plugin; on Gradle, of the last `sdd test` run only) |
| `sdd mutants [git diff args]` | PIT mutants on the changed lines that no test kills (needs PIT with the JUnit 5 plugin) |
| `sdd proto [buf input]` | `buf lint` and `buf breaking` against the default branch (needs `buf`) |

Detects Maven or Gradle (wrapper first) in the current directory. Exit code is non-zero on failure.

## Spring Boot 4 skill

`templates/skills/spring-boot-4/` holds rules extracted from the official Spring Boot 4, Spring Security 7, Spring Data JPA and Hibernate 7 docs, each with its source. Popular community skills still teach Boot 3 habits (`@MockBean`, `starter-web`); this one corrects them. For Spring Boot projects the installer copies it to `.claude/skills/` and preloads it in the implementer, reviewer and QA. `SKILL.md` stays short; the details in `references/` are read on demand.

## Optional plugins

The installer offers ponytail (simplest code), caveman (terse output), engram (memory) and graphify (code graph), and installs only what you pick. Use one memory tool and one code-graph tool.

## Requirements

Node 16.7+ for `npx` (optional), Claude Code with subagent support (`.claude/agents/`) and Python 3 with PyYAML (or any YAML parser) for the install validation step.

## Limits

- The reviewer and the implementer have unrestricted `Bash`. The reviewer is read-only by instruction only (a prompt rule, not enforcement); the explorer is read-only because it only has `Read`, `Grep` and `Glob` (plus any extra tools you grant); the main session's permission mode can override its `permissionMode: plan`.
- The planner's write limit (feature folder only) is also by instruction only.
- The SDD subagents have no `Agent` tool; only the main-session orchestrator delegates.
- Model aliases depend on your harness.

## Layout

`templates/agents/` agent files, `templates/CLAUDE.section.md`, `templates/docs/` (SDD, SPEC, PLAN, TASKS, generic rules). Placeholders use `{{NAME}}`; see INSTALL.md. `cmd/sdd/` is the Go CLI.

## License

MIT. See LICENSE and NOTICE.
