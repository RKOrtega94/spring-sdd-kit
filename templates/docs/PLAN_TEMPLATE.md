# PLAN: [feature name]

**Reference SPEC:** [path to SPEC.md]
**Reviewed spec version:** [commit, version or date that identifies it]
**Status:** Draft <!-- Draft | In review | Approved -->

<!-- FOR THE PERSON
Copy this template as PLAN.md next to the approved SPEC.md.
This document defines the technical solution. TASKS.md is drafted together with
it, with tasks, dependencies and checks.
-->

<!-- FOR THE AGENT
- Read the approved SPEC.md, and the project instructions (CLAUDE.md).
  If a needed document is missing or the spec is not approved, say so before proceeding.
- Inspect the repository. Reference verified paths and distinguish new proposals.
- Propose a solution proportional to the scope and consistent with the project.
  Reuse what exists and justify new dependencies or architecture changes.
- Distinguish facts, confirmed decisions and proposals. Ask about unresolved
  decisions; ask few questions at a time and update the plan with the answers.
- Reference requirements and criteria by their ID, without copying the whole spec.
- If a decision changes behavior or scope, go back to the spec and ask for
  confirmation. Do not resolve a product doubt with a technical assumption.
- Keep these comments. Do not implement during planning.
- Ask for approval before marking the plan as Approved. Authorization
  to implement must be explicit; it is not inferred from the status of the documents.
-->

## Verified technical context

<!-- What exists today and how it takes part in the feature. -->

| Existing component or file | Verified path | Responsibility and intended use |
| --- | --- | --- |
| [PENDING] | [PENDING] | [PENDING] |

**Conventions and reference pattern:** [PENDING]

## Documentation consulted

<!-- Official docs for the versions in the build. The implementer and the reviewer
start from these links. Write None if the feature touches no library API. -->

| Library | Version in the build | Source (URL) | What it decides |
| --- | --- | --- | --- |
| [PENDING] | [PENDING] | [PENDING] | [PENDING] |

## Proposed solution

<!-- Explain the approach and its reasons. Describe the responsibilities and the
path of data and events to the consumer. Use a diagram if it adds clarity. -->

[PENDING]

## Affected modules and components

<!-- If the project is modularized, identify the affected modules, their
responsibilities and the direction of their dependencies. Respect the existing
boundaries and justify any new module or dependency. If it is not
modularized, describe the affected folders or components without introducing
modularization outside the scope; mark the modules table as Not applicable. -->

| Module | Exists / new | Responsibility and changes | Affected dependencies |
| --- | --- | --- | --- |
| [Module and path] | [Existing / proposed] | [What changes] | [Which modules use it or start depending on it] |

<!-- Distinguish what is reused, modified or created. New paths are proposals.
Point out impact on shared models, contracts or components. -->

| Component or path | Layer | Action | Change and responsibility | Related requirement |
| --- | --- | --- | --- | --- |
| [PENDING] | [PENDING] | [Reuse / modify / create] | [PENDING] | [RF-XX / RNF-XX] |

## Data and contracts

<!-- Complete only what applies. If a point does not apply, state the reason. -->

- **Routes and request/response types:** [PENDING]
- **Permission or explicit public route:** [PENDING]
- **Input and output models and contracts:** [PENDING]
- **User-facing messages and translations:** [PENDING]
- **Events (SSE, WebSocket, messaging):** [PENDING]
- **Ports and adapters between modules:** [PENDING]
- **Impact on API consumers (generated clients, OpenAPI):** [PENDING]
- **Identifiers, relationships and constraints:** [PENDING]
- **Source of displayed data and transformations:** [PENDING]
- **Persistence, queries and updates:** [PENDING]
- **Compatibility between services and contract versions:** [PENDING]
- **Compatibility and migrations of existing data:** [PENDING]
- **Data model and diagrams:** [link to `DATA_MODEL.md`, or not applicable]

## State, operations and errors

<!-- How the behaviors approved in the spec are implemented.
Reference RF/RNF/CA and apply. -->

- **API contract and versioning:** [PENDING]
- **Transactions and consistency:** [PENDING]
- **Execution, concurrency and cancellation of operations:** [PENDING]
- **Errors, timeouts, retries and duplicate prevention:** [PENDING]
- **Authorization and tenant isolation:** [PENDING]
- **Other applicable considerations and their solution:** [PENDING]

## Dependencies and configuration

<!-- Libraries, services, permissions or configuration affected. Verify compatibility
with the project and justify additions. Do not add dependencies by default. -->

- [PENDING]

## Validation strategy

<!-- One row per spec criterion. Select the method able to demonstrate it:
the type set in the SPEC (unit, integration, e2e, eval or manual). Not all need every method.
Identify existing tests and separate the proposed new ones. Include relevant regressions.
An isolated screenshot does not prove persistence or the absence of network requests. -->

| Criterion | Method and existing or proposed test | Required environment and data | Expected evidence |
| --- | --- | --- | --- |
| CA-01 | [PENDING] | [PENDING] | [PENDING] |
| CA-02 | [PENDING] | [PENDING] | [PENDING] |

**Regression checks:** [PENDING]

**Affected architecture tests:** [PENDING, or none]

**Verified commands to build and run tests:** [PENDING]

**Integration tests and local environment:** [scenarios needing real infrastructure, and how to run them]

**Environment limitations:** [what cannot be verified here and how it will remain pending]

<!-- This section plans the validation. During implementation, record
in TASKS.md the real results and evidence.
Distinguish tests executed, failed, not executed and blocked.
Compiling or having green tests does not replace reviewing the spec criteria. -->

## Implementation order

<!-- Main stages and dependencies. The executable breakdown is written in TASKS.md.
Include checkpoints to move forward in small changes. -->

1. [Stage, dependency and check]
2. [Stage, dependency and check]
3. [Stage, dependency and check]

## Risks and pending decisions

<!-- Concrete risks of this solution and how they will be resolved, without generic lists.
Write None under pending decisions when they are resolved. -->

- **Risks and agreed measures:** [PENDING]
- **Pending decisions:** [PENDING]

Ponytail: [what was cut or simplified | nothing to cut]

<!-- BEFORE REQUESTING APPROVAL
Check that the plan covers the requirements, respects the exclusions, reuses
verified components and makes it possible to demonstrate all acceptance criteria.
Resolve doubts and pending markers. If the spec changed, review its impact.
Check that TASKS.md, drafted together with this plan, matches it: IDs, dependencies,
RF/RNF/CA references and checks. If the plan changes in review, update both. Do not mark a task as done without performing its validation;
if it is blocked, record the reason.
-->
