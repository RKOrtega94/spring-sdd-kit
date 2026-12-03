## Multi-agent SDD orchestration
Agents live in `.claude/agents/`; the main session runs as `sdd-orchestrator` (`.claude/settings.json`: `"agent": "sdd-orchestrator"`). Subagents cannot spawn subagents, so only the main-session orchestrator delegates.

| Agent | Model | Role | Tools |
|---|---|---|---|
| `sdd-orchestrator` | {{ORCHESTRATOR_MODEL}} | think, architecture, delegate, decide | Agent(sdd-explorer, sdd-implementer, sdd-reviewer), Read, Grep, Glob, TodoWrite, Skill |
| `sdd-implementer` | {{IMPLEMENTER_MODEL}} | write specs/code/tests/docs, run checks | Read, Write, Edit, Grep, Glob, Bash, TodoWrite |
| `sdd-explorer` | {{EXPLORER_MODEL}} | explore/read/extract, strictly read-only | Read, Grep, Glob (`permissionMode: plan`) |
| `sdd-reviewer` | {{REVIEWER_MODEL}} | review: spec compliance, then quality; reports findings, never edits | Read, Grep, Glob, Bash (git diff/log/status, targeted tests) |
| `sdd-qa` | {{QA_MODEL}} | on demand: verifies a change by writing tests under `src/test` and running them plus regression | Read, Write, Edit, Grep, Glob, Bash |

Extra tools granted at install time are listed in each agent file. If `.claude/skills/spring-boot-4/` exists, that skill (Spring Boot 4 rules from the official docs) is preloaded in the implementer and reviewer. If `sdd` is on PATH, agents use `sdd build|test|diff|check` for compact output.

Rules (complement the SDD workflow in `docs/SDD.md`):
1. The orchestrator thinks, decides and coordinates; the implementer writes; the explorer reads; the reviewer reviews and never edits; QA (only when the user asks) writes and runs tests, never production code.
2. Delegation is explicit and by responsibility: goal, scope, files, acceptance criteria, expected output.
3. Reading tasks go to the explorer first; implementation to the implementer first.
4. Architectural decisions stay with the orchestrator. The implementer and the reviewer report inconsistencies instead of resolving them.
5. No agent assumes a task is done without verifying results (tests, diffs).
6. Agents return structured results (files with `path:line`, checks run, open issues).
7. Keep traceability requirement -> spec -> implementation -> test.
8. Two gates before implementation: (a) the user approves SPEC and PLAN; (b) a separate, explicit authorization to implement. Approving documents is not authorization to implement.
9. One build/test run at a time across all agents; agents running in parallel with a run must be told not to run builds or tests.
