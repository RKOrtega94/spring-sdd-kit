# SPEC: [feature name]

**Status:** Draft <!-- Draft | In review | Approved -->

<!-- FOR THE PERSON
Copy this template as SPEC.md into a feature folder.
Ask the agent to complete it with you.
SPEC.md defines what must be met; PLAN.md develops how to implement it;
TASKS.md organizes the execution steps.
-->

<!-- FOR THE AGENT
- Read the project instructions. Inspect the
  repository to verify current behavior. If CLAUDE.md is missing, ask for its location.
- Complete this spec with the person: research what can be verified and ask about
  pending decisions. Ask few questions at a time and update the answers.
- Do not invent requirements or exclusions. Distinguish proposals from confirmed
  decisions and mark as PENDING whatever is not yet resolved.
- Apply the relevant considerations from the project guidelines without automatically widening the scope.
- Do not include class, table, component, file or algorithm design:
  those details belong in PLAN.md. Do record explicit constraints from the request.
- Keep the document short and proportional to the feature. Keep the comments.
- A complete document is not automatically approved. Ask for approval
  before marking it as Approved. Do not implement during this stage.
-->

## What we are building and for whom

<!-- What need we are solving, who has that need and what they will be able to do.
Describe the goal in product language. -->

[PENDING]

## Current situation

<!-- Relevant current behavior, the limitation we want to solve and
existing behaviors that must be preserved. Do not describe the architecture. -->

[PENDING]

## In scope

<!-- Concrete requirements, with stable identifiers so they can be linked to
criteria, plan decisions and tasks. -->

- **RF-01:** [PENDING]
- **RF-02:** [PENDING]

## Out of scope

<!-- Agreed exclusions, not deduced by the agent. If there are no additional
exclusions, state so after reviewing it with the person. -->

- [PENDING]

## User flow

<!-- How it starts, what the user does and what result they get.
Include affected endpoints or events, consumers and relevant alternatives. -->

1. [PENDING]
2. [PENDING]
3. [PENDING]

## Data and business rules

<!-- Information the user needs, required fields, validations,
limits and rules such as duplicates or display order. Describe meaning
and behavior, without designing tables, DTOs, DAOs or storage. -->

- [PENDING]

## Behavior and alternative cases

<!-- Adapt the table. Add relevant scenarios.
Mark Not applicable with its reason where appropriate. Do not assume offline support
or preservation of all state. Express outcomes, not technical mechanisms. -->

| Situation | Expected behavior |
| --- | --- |
| Loading or action in progress | [PENDING] |
| No data | [PENDING] |
| Invalid input | [PENDING] |
| Error or excessive wait | [PENDING] |
| No connection or interrupted connection | [PENDING] |
| Unauthenticated or without permissions | [PENDING] |
| Unknown property in the request body | [PENDING] |
| Unlicensed or over a plan limit | [PENDING] |
| Another user's or tenant's data | [PENDING] |
| Duplicate request or retry (idempotency) | [PENDING] |
| Concurrency or data conflict | [PENDING] |
| External dependency down or slow | [PENDING] |
| Other applicable points from the project guidelines | [PENDING] |

**Guidelines that do not apply and why:** [PENDING]

## Non-functional requirements

<!-- Only measurable ones: latency, size, security, observability. If the feature
calls an LLM, outputs are not deterministic: define the set of cases, the metric
and the threshold, and the cost or tokens per request. State None if there are none. -->

- **RNF-01:** [PENDING: metric and threshold]

## Request constraints

<!-- Conditions already imposed: compatibility, scope limits, measurable
accessibility or performance requirements, or an expressly required technology.
Example: Requiring a specific database can be a constraint; the schema design goes in PLAN.md.
Do not turn an agent preference into a constraint. -->

- [PENDING]

## Acceptance criteria

<!-- Observable outcomes that make it possible to decide whether each requirement is met.
Each RF and RNF has at least one.
Include the agreed alternative cases. Do not use "Works correctly".
Repeat the format as needed. -->

- **CA-01 · RF-01:** Given [context], when [action], then [observable result].
- **CA-02 · RF-02:** Given [context], when [action], then [observable result].

## How the behavior is verified

<!-- One row per criterion: the scenario and the result we must check.
The selection of tests, tools, commands and evidence is developed in PLAN.md.
Do not mark criteria as passed during specification. -->

| Criterion | Type (unit, integration, e2e, eval, manual) | Conditions and steps | Expected result |
| --- | --- | --- | --- |
| CA-01 | [PENDING] | [PENDING] | [PENDING] |
| CA-02 | [PENDING] | [PENDING] | [PENDING] |

## Pending decisions

<!-- When resolving them, update the affected sections. Write None when
no functional decisions or constraints remain to be decided. Name the RF each one affects. -->

- [PENDING]

Ponytail: [what was cut or simplified | nothing to cut]

<!-- BEFORE REQUESTING APPROVAL
Check that the scope is agreed, the flows are coherent, the relevant points
of the project guidelines are covered and each requirement has verifiable criteria.
Resolve doubts and pending markers. Keep the technical design in PLAN.md.
-->
