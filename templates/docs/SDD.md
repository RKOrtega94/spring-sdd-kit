# Spec-Driven Development

Flow: `SPEC -> PLAN -> TASKS -> implement -> validate`. Feature documents live in `{{FEATURES_DIR}}/<feature>/`, versioned with the code they describe.

## Source material

- [`GENERIC_RULES.md`](GENERIC_RULES.md): agent behavior, scope, preservation and validation.
- [`SPEC_TEMPLATE.md`](SPEC_TEMPLATE.md): product behavior, requirements and acceptance criteria.
- [`PLAN_TEMPLATE.md`](PLAN_TEMPLATE.md): verified technical approach and validation plan.
- Project guidelines: `CLAUDE.md` (architecture, conventions, checks to apply when relevant).

If a required source document or feature folder is unavailable, do not silently recreate or guess its contents. Report the missing reference and ask for its location before proceeding with the affected stage.

## Language

- `SPEC.md`, `PLAN.md`, `TASKS.md`, code, comments and commit messages follow the project's documentation language (default: English).
- Status values are `Draft | In review | Approved`.

## Feature workflow

For each feature, maintain three documents together in `{{FEATURES_DIR}}/<feature>/`:

1. **SPEC.md**: what users need, scope, observable behavior, requirements (`RF-*`), acceptance criteria (`CA-*`), unresolved decisions. Copy the spec template and resolve behavior questions with the product owner. No implementation design in the spec.
2. **PLAN.md**: how the approved behavior fits the verified codebase, maps requirements to components, describes validation. Create it from the plan template only after the SPEC is approved. Keep verified facts separate from proposals and cite the SPEC version reviewed.
3. **TASKS.md**: breaks the approved plan into traceable implementation and validation tasks. Track prerequisites, status and actual evidence; never mark a task complete based on an intended or merely named test.

Keep RF/CA IDs stable across all three documents. Update them together when an agreed decision changes scope or behavior.

## Approval and implementation gates

- A complete-looking document is not automatically approved. Get explicit review approval before setting SPEC or PLAN to `Approved`.
- Do not start implementation until both SPEC and PLAN are approved **and** implementation is explicitly authorized. Document approval alone is not implementation authorization.
- If a decision would change user-visible behavior or scope, resolve it in SPEC first, then update plan and tasks. Do not settle product uncertainty with a technical assumption.
- During implementation, follow the constraints in `CLAUDE.md`, validate the relevant acceptance criteria, and record executed, failed, blocked and unexecuted checks accurately in TASKS.md.
- QA is optional and on demand: when the user asks, `sdd-qa` verifies the change by running it (tests of the changed code and its blast radius, plus regression) and reports Pass/Fail with reproductions. Its defects go back to implementation.
- A feature is complete only when its agreed implementation and validation are complete. Keep blocked criteria and environment limitations visible; do not report them as passed.

## Starting a feature

Read `README.md`, `CLAUDE.md` and the generic rules, then inspect relevant code and existing feature docs. Copy the templates into `{{FEATURES_DIR}}/<feature>/`; preserve their embedded guidance. Ask focused questions for decisions that cannot be established from code or documents. If the user requests only specification, planning or review, stay within that stage.
