---
name: backend-qa
description: Backend QA playbook for Java/Spring services. What to test for each kind of change, authorization matrix, regression selection, test-writing rules and defect severity. Use when verifying a change by writing and running tests.
---

# Backend QA playbook

Test the change and its blast radius, not the whole codebase. `sdd impact` lists changed classes with their kind, their tests and their users.

## What to test per kind of change
| Kind | Prove |
|---|---|
| controller / dto | Status codes for success, validation (400 with field errors, ProblemDetail), not found (404), conflict (409); response body and headers, not only the status; authorization matrix below. MockMvc or RestTestClient. |
| service / business rule | Main path, boundaries (min-1, min, max, max+1), empty/null/blank input, invalid states and the exceptions they raise. Plain unit tests; mock only collaborators, never the class under test. |
| entity / repository / migration | On the real database (Testcontainers): the migration applies on an empty schema; unique and not-null constraints map to the right error; queries with paging and sorting return stable, correct pages; data the service needs is loaded inside the transaction (open-in-view off). |
| security config | Full authorization matrix for every affected endpoint, including endpoints that must stay public. |
| listener / messaging / scheduled | Processing with Awaitility (never sleep); duplicate and out-of-order messages; failure path (retry, dead letter). |
| config / properties | Binding and validation of the changed properties; defaults when absent. |
| proto / gRPC | `sdd proto` for compatibility. In-process tests share the generated code on both sides, so they cannot catch a wire break: prove one by parsing bytes encoded with the released contract. InProcessServer tests for status codes (INVALID_ARGUMENT for every malformed id, NOT_FOUND, PERMISSION_DENIED, never UNKNOWN from an uncaught exception) and deadlines. |
| migration only | Applies on an empty schema and on top of the previous version; repository tests touching the changed tables. |

## Authorization matrix
For each affected endpoint or secured method: anonymous -> 401; authenticated without the right role or scope -> 403; right role -> success; someone else's resource -> 403 or 404 (no IDOR). Use `@WithMockUser(roles = ...)` or `.with(jwt().authorities(...))`; add `.with(csrf())` on unsafe methods when CSRF is enabled. Method security throws `AccessDeniedException`: assert it at the service level too.

## Regression selection
- Run the tests `sdd impact` lists (tests of the changed classes and of their users).
- Widen to the full suite, and say so, when the change touches shared ground: security config, a base entity or shared DTO, global exception handling, serialization config, migrations used by many tables.
- A failing regression test is a defect of the change until proven otherwise.

## Architecture tests
Read [references/archunit.md](references/archunit.md) when asked for architecture tests, or when the change adds a module, layer or boundary and the project has ArchUnit. It turns `docs/ARCHITECTURE.md` into ArchUnit rules. If the project has neither ArchUnit nor Spring Modulith, report it once as a proposal and continue.

## Test-writing rules
- One behavior per test; the name states condition and outcome, in the project's naming style.
- Assert the outcome (body, state, emitted event), not just that nothing threw.
- Deterministic: fixed `Clock`, explicit ids, seeded randomness, no dependency on test order; clean the database between tests.
- No `Thread.sleep`: Awaitility for async.
- No H2 when the project uses Testcontainers or the change is SQL-specific.
- Narrowest slice that proves the behavior (`@WebMvcTest`, `@DataJpaTest`); `@SpringBootTest` only for real wiring.
- Reuse existing builders and fixtures; do not add test libraries without approval.
- No Docker (`docker info` fails): skip Testcontainers tests and list them under "Not tested".

## Defect severity
- CRITICAL: security hole (authorization bypass, data of another user), data loss or corruption.
- HIGH: wrong result on the main path, broken API or proto contract, failing regression.
- MEDIUM: wrong behavior on an edge case, wrong error code or missing validation.
- LOW: message text, minor inconsistency with no functional effect.
