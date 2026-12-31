# Spec-Driven Development

Flow: `SPEC -> PLAN -> TASKS -> implement -> validate`, or the shorter one of [Small changes](#small-changes). Feature documents live in `{{FEATURES_DIR}}/<feature>/`, versioned with the code they describe.

## Source material

- [`GENERIC_RULES.md`](GENERIC_RULES.md): agent behavior, scope, preservation and validation.
- [`SPEC_TEMPLATE.md`](SPEC_TEMPLATE.md): product behavior, requirements and acceptance criteria.
- [`PLAN_TEMPLATE.md`](PLAN_TEMPLATE.md): verified technical approach and validation plan.
- [`TASKS_TEMPLATE.md`](TASKS_TEMPLATE.md): tasks, status, evidence and final validation.
- [`CHANGE_TEMPLATE.md`](CHANGE_TEMPLATE.md): the only document of a small change.
- [`ARCHITECTURE.md`](ARCHITECTURE.md): the project's architecture style, boundaries and reference code.
- [`DESIGN_RULES.md`](DESIGN_RULES.md): SOLID and the practices for each architecture and dependency; violations block the review.
- Project guidelines: `CLAUDE.md` (architecture, conventions, checks to apply when relevant).

If a required source document or feature folder is unavailable, do not silently recreate or guess its contents. Report the missing reference and ask for its location before proceeding with the affected stage.

## Language

- `SPEC.md`, `PLAN.md`, `TASKS.md`, any new file in `{{FEATURES_DIR}}/`, code, comments and commit messages follow the project's documentation language (default: English).
- An existing document keeps its language when edited, and is not translated unless the owner asks.
- Discussion and completion reports use the user's language.
- Status values of SPEC and PLAN are `Draft | In review | Approved`. TASKS has no approval of its own.

## Small changes

A change is small if all of this is true:

- it fits in one task;
- it does not touch authentication, permissions, secrets or money;
- it does not delete or rewrite existing data (a new optional column is fine);
- it does not break a public contract: an endpoint, an event or a `.proto` that others use;
- it needs no new dependency and no architectural decision.

The orchestrator says which flow it will use and why, in one line; the user can always ask for the other. If the change outgrows the list while it is being made, stop, tell the user and continue with the full flow.

1. `sdd-planner` writes `{{FEATURES_DIR}}/<change>/CHANGE.md` from the template: no SPEC, PLAN, TASKS or DATA_MODEL.
2. The user reads it and answers once: that answer approves the document **and** authorizes the implementation. The question must say both things.
3. `sdd-implementer` records the answer, writes code and tests, and runs the targeted tests and then the full suite once.
4. If there is a migration and `sdd-dba` is installed, it runs its migration check.
5. `sdd-reviewer` reviews the whole change once. Only its CRITICAL, HIGH or MEDIUM findings and unproven criteria go back; after a fix in production code, repeat the full suite and the review.
6. The report says that `sdd-qa` did not run, and offers it. If the user asked for QA before the review, run it between steps 4 and 5, so that the review also covers its tests.

In every other rule of this kit, `CHANGE.md` counts as the SPEC, PLAN and TASKS of a small change. The sections below describe the full flow.

## Questions to the user

Both flows follow this.

- Ask only what a normal user of the product would notice, or what cannot be undone, and only if code and documents do not answer it.
- Put all the questions of a document in one message, at most five, each with a recommended answer.
- Decide the rest yourself and list it as an assumption: rare input, encodings, limits that the platform or the existing code already sets. Take what the platform or similar code does by default.
- Do not come back with a second round, unless a fact contradicts what the user approved.
- This never covers security, loss of data or scope: those are always asked.

## Feature workflow

For each feature, maintain three documents together in `{{FEATURES_DIR}}/<feature>/`:

1. **SPEC.md**: what users need, scope, observable behavior, requirements (`RF-*`, and `RNF-*` for measurable non-functional ones), acceptance criteria (`CA-*`), unresolved decisions. Copy the spec template and resolve behavior questions with the product owner. No implementation design in the spec.
2. **PLAN.md**: how the approved behavior fits the verified codebase, maps requirements to components, describes validation. Create it from the plan template only after the SPEC is approved. Keep verified facts separate from proposals and cite the SPEC version reviewed.
3. **TASKS.md**: breaks the plan into traceable implementation and validation tasks, using the tasks template. Draft it together with the PLAN and keep both in step. Track prerequisites, status and actual evidence; never mark a task complete based on an intended or merely named test.

If the optional `sdd-dba` agent is installed and the feature creates or changes tables, the folder also has **DATA_MODEL.md**, written before the PLAN: current and proposed diagrams, recommendations and the user's decisions, migrations and their check. It advises: normalization and the rest are the user's decision and block nothing.

Keep RF/RNF/CA IDs stable across all three documents. Update them together when an agreed decision changes scope or behavior.

## Approval and implementation gates

- A complete-looking document is not automatically approved. Get explicit review approval before setting SPEC or PLAN to `Approved`.
- Do not start implementation until both SPEC and PLAN are approved **and** implementation is explicitly authorized. Document approval alone is not implementation authorization.
- If a decision would change user-visible behavior or scope, resolve it in SPEC first, then update plan and tasks. Do not settle product uncertainty with a technical assumption.
- During implementation, follow the constraints in `CLAUDE.md`, validate the relevant acceptance criteria, and record executed, failed, blocked and unexecuted checks accurately in TASKS.md.
- When all tasks of a feature are done and reviewed, `sdd-qa` verifies it by running it (tests of the changed code and its blast radius, plus regression) and reports Pass/Fail with reproductions; its defects go back to implementation. Then `sdd-reviewer` reviews the feature as a whole. If a fix after QA changes production code, QA re-runs, including the full suite, before the whole-feature review is repeated. A small change has no QA unless the user asks for it.
- A feature is complete only when its agreed implementation and validation are complete. Keep blocked criteria and environment limitations visible; do not report them as passed.

## Ponytail gate (every phase)

Every phase passes this check before it is handed over. It needs no plugin. The result is one line, `Ponytail: <what was cut or simplified> | nothing to cut`, in the phase's own artifact: SPEC "Pending decisions", PLAN "Risks and pending decisions", each task's evidence in TASKS, the review verdict.

Ladder, in order; stop at the first rung that holds: need it at all (YAGNI) -> already in this codebase -> language standard library -> platform feature (database constraint, framework default) -> an installed dependency -> one line -> minimum code.

| Phase | Check |
| --- | --- |
| SPEC | Challenge each RF and RNF: who needs it now; propose the smallest delivery. An owner decision is challenged once, in writing, never dropped silently. |
| PLAN | Reuse before new: cite the existing class or module considered. No interface with one implementation unless a layer rule forces it. No new dependency, cache, config property or table without a measured or stated need. |
| TASKS | Fewest tasks and files; one targeted check per task, not a suite. |
| Implementation | Shortest diff that meets the CA; deletion over addition. Mark deliberate shortcuts with a `ponytail:` comment naming the ceiling and the upgrade path. |
| Validation | The reviewer reports over-engineering as a finding: unused abstraction, speculative config, duplicate of existing code. |

Never cut: input validation at trust boundaries, security and tenant scoping, error handling that prevents data loss, module boundaries and `CLAUDE.md` conventions, anything an approved RF/RNF/CA requires, and reading the code before simplifying.

## Starting a feature

Read `README.md`, `CLAUDE.md` and the generic rules, then inspect relevant code and existing feature docs. Copy the templates into `{{FEATURES_DIR}}/<feature>/`; preserve their embedded guidance. If the user requests only specification, planning or review, stay within that stage.
