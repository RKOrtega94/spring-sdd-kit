# CHANGE: [name]

<!-- The only document of a small change (docs/SDD.md, "Small changes"). It takes the place of
SPEC, PLAN and TASKS. At most 60 lines: if it does not fit, use the full flow. Delete the comments. -->

Approved and authorized by the user: no

## What changes

[Two or three sentences: for whom, what they can do now, what stays the same.]

## Acceptance criteria

- **CA-01:** [observable result, with its error or limit if it has one]

## Assumptions

<!-- What was decided without asking, so that the user can correct it. -->

- [Case: what happens.]

## How

- **Files:** [existing files to change; for a new one, why no existing one fits]
- **Migration:** [None | file, and its effect on existing rows]
- **Check:** [targeted command in the form of `{{TEST_COMMAND}}`]

Ponytail: [what was cut or simplified | nothing to cut]

## Result

<!-- Written by sdd-implementer with real results; the review verdict is copied from the brief. -->

| Check | Result |
| --- | --- |
| Tests of the CA | |
| `{{FULL_TEST_COMMAND}}` | |
| Migration check | |
| Review (verdict, round) | |
