## Multi-agent SDD orchestration
Agents live in `.claude/agents/`; the main session runs as `sdd-orchestrator` (`.claude/settings.json`: `"agent": "sdd-orchestrator"`). The SDD subagents have no `Agent` tool, so only the main-session orchestrator delegates.

| Agent | Model | Role | Tools |
|---|---|---|---|
| `sdd-orchestrator` | {{ORCHESTRATOR_MODEL}} | think, architecture, delegate, decide | Agent(sdd-explorer, sdd-planner, sdd-implementer, sdd-reviewer, sdd-qa{{DBA_AGENT}}{{ECC_AGENTS}}), Read, Grep, Glob, Skill |
| `sdd-planner` | {{PLANNER_MODEL}} | draft SPEC/PLAN/TASKS or CHANGE, verify them against the code; never approves | Read, Grep, Glob, Write, Edit, WebFetch, WebSearch (official docs) |
| `sdd-implementer` | {{IMPLEMENTER_MODEL}} | write code/tests/docs, run checks, record TASKS status and evidence | Read, Write, Edit, Grep, Glob, Bash |
| `sdd-explorer` | {{EXPLORER_MODEL}} | explore/read/extract, strictly read-only | Read, Grep, Glob (`permissionMode: plan`) |
| `sdd-reviewer` | {{REVIEWER_MODEL}} | review: spec compliance, then quality; reports findings, never edits | Read, Grep, Glob, Bash (git diff/log/status, read-only searches, targeted tests) |
| `sdd-qa` | {{QA_MODEL}} | verifies a finished feature (or a change, on request) by writing tests under `src/test` and running them plus regression | Read, Write, Edit, Grep, Glob, Bash |
{{DBA_ROW}}

Extra tools granted at install time are listed in each agent file. If `.claude/skills/spring-boot-4/` exists, that skill (Spring Boot 4 rules from the official docs) is preloaded in the implementer, reviewer and QA. If `sdd` is on PATH, agents use `sdd stack|similar|build|test|diff|check` for compact output.

If the ECC plugin is installed, its agents and skills are advisers inside this flow. On a conflict the order is: this file, `docs/ARCHITECTURE.md` and `docs/DESIGN_RULES.md`, then `.claude/skills/spring-boot-4/`, then ECC. Some ECC testing skills still use `@MockBean`, which Spring Boot 4 removed: use `@MockitoBean`.

Rules (complement the SDD workflow in `docs/SDD.md`):
1. The orchestrator thinks, decides and coordinates; the planner drafts SPEC/PLAN/TASKS; the implementer writes code; the explorer reads; the reviewer reviews and never edits; QA writes and runs tests, never production code.
2. Delegation is explicit and by responsibility: goal, scope, files, acceptance criteria, expected output.
3. The orchestrator reads directly when the task needs <=6 files; broader sweeps go to the explorer. Implementation goes to the implementer.
4. `docs/ARCHITECTURE.md` states the agreed architecture. Follow it and, where it is silent, the existing code of the same module; never introduce or migrate to another style without the user's decision. Architectural decisions stay with the orchestrator. The planner, implementer and reviewer report inconsistencies instead of resolving them.
5. No agent assumes a task is done without verifying results (tests, diffs).
6. Agents return structured results (files with `path:line`, checks run, open issues).
7. Keep traceability requirement -> spec -> implementation -> test.
8. Two gates before implementation: (a) the user approves SPEC and PLAN; (b) a separate, explicit authorization to implement. Approving documents is not authorization to implement. In a small change (`docs/SDD.md`, "Small changes") one question asks for both and one answer gives both.
9. One build/test run at a time across all agents; agents running in parallel with a run must be told not to run builds or tests.
10. Order: SPEC approved, then PLAN and TASKS, implementation, review per task; when all tasks are done and reviewed, QA, then a whole-feature review; a later fix in production code repeats both. A small change follows the short flow of `docs/SDD.md`: one document, one answer, one review. The implementer records the literal review and QA verdicts and round.
