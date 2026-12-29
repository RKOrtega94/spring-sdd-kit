# TASKS: [feature name]

**Reference PLAN:** [path to PLAN.md]

<!-- Drafted together with PLAN.md. It has no approval of its own: the gates are the
approval of SPEC and PLAN, and the authorization below. -->

Implementation authorized by the user: no

## Tasks

<!-- One task = one assignment to a new implementer, with its tests included. -->

### T-01: [result]

- **Covers:** RF-01, CA-01
- **Depends on:** none
- **Files:** [PENDING]
- **Done when:** [check, and its targeted command in the form of `{{TEST_COMMAND}}`]

## Log

<!-- Status and evidence are updated by sdd-implementer with real evidence.
Status: pending, in progress, in review, done, blocked.
Each task's evidence includes its line: Ponytail: <what was cut or simplified> | nothing to cut
sdd-implementer also records the Review column and the final validation, copying the
sdd-reviewer verdict and round and the sdd-qa verdict and results given in the
orchestrator's brief, never its own judgement. -->

| Task | Status | Evidence (command, result and `Ponytail:` line) | Review (verdict, round) |
| --- | --- | --- | --- |
| T-01 | pending | | |

## Manual and eval evidence

<!-- One row per CA of type manual or eval in the SPEC. Write None if there are none. -->

| CA | Steps or command | Actual result (eval: metric against threshold) | Run by, date |
| --- | --- | --- | --- |
| [PENDING] | | | |

## Final validation

- [ ] Full suite `{{FULL_TEST_COMMAND}}`, run by sdd-qa on the final code; repeat it if production code changes afterwards (list known environment failures apart)
- [ ] sdd-qa: Pass
- [ ] sdd-reviewer verdict on the complete feature: Approve, or Warning accepted by the user
- [ ] All CA proven

## Decisions and deviations

- [Date, decision, reason.]
