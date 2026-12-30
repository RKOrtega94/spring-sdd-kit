# Design rules

Checked on every change: the planner designs with them, the implementer applies them and the
reviewer blocks on them. They apply to new and changed code. An older violation is reported once
as LOW, unless the change makes it worse.

Unless a section says otherwise, a violation is **HIGH** (it blocks) and needs proof: `path:line` and the concrete harm (what breaks,
or what must be edited, and when). Without that proof it is not a finding. A principle's name alone
is not a reason.

## SOLID

| Principle | Violation when | Not a violation |
| --- | --- | --- |
| **S** Single responsibility | One class changes for unrelated reasons: business rules together with HTTP, SQL, messaging, mapping or file formats; or a service whose groups of methods share no collaborators. | A long class with one purpose; a use case that coordinates several steps. |
| **O** Open/closed | Adding a case that is already known to vary means editing a `switch`, an `if` chain or `instanceof` repeated in two or more places. | One `switch` in one place; an exhaustive `switch` over a sealed type or enum; variation nobody has asked for. |
| **L** Liskov substitution | A subtype throws `UnsupportedOperationException`, demands more, guarantees less or ignores part of the contract; callers check the concrete type. | A documented optional operation of a library type. |
| **I** Interface segregation | An implementation leaves methods empty or throwing, or a client depends on an interface of which it uses an unrelated part. | A cohesive interface with many methods; a Spring Data repository. |
| **D** Dependency inversion | Business code creates its infrastructure with `new`, uses static access or `ApplicationContext.getBean`, or names an infrastructure type that the architecture keeps outside. | Injecting a concrete class of the same layer; `new` for values, entities and DTOs. |

SOLID does not mean one interface per class. An interface with one implementation is justified only
by a boundary of the architecture (a port, a module API) or by a second implementation that exists.
Otherwise it is over-engineering, and the ponytail gate of `SDD.md` applies.

## Reuse before writing

Before creating a class or a public method, search the project: `sdd similar <ClassName> <methodName>`
(without `sdd`, search for the domain word and the verb), then read what it finds. In this order:

1. **It exists:** use it.
2. **It almost fits:** extend it, if the change belongs to its responsibility and its callers keep working.
3. **Two classes share real knowledge** (the same rule, which must change together): extract it to one place.
4. **It only looks alike:** two rules that change for different reasons stay apart. Merging them with
   flags or parameters is worse than the repetition.

Reuse respects the boundaries of `ARCHITECTURE.md`: never import another module's internals to avoid
repeating code. Report what was searched, and why a similar class was not reused. A business rule
written twice is HIGH; other duplicated logic is MEDIUM.

## Object orientation

| Principle | Apply | Violation when |
| --- | --- | --- |
| **Encapsulation** | State changes through methods that keep the invariants; immutable values and records. | Setters let a caller leave the object invalid; a mutable internal collection is returned; a service decides from an object's data what the object should decide. |
| **Abstraction** | Names and types speak of the domain; the caller does not know the mechanism. | A signature leaks SQL, HTTP or a vendor type; callers must know the order of internal steps. |
| **Inheritance** | Only for a true "is a" whose subtype keeps the whole contract; shallow; sealed when the cases are known. | A base class exists to share utility code; a subclass disables or ignores inherited behavior. Use composition. |
| **Polymorphism** | One contract with several real behaviors: the type or an injected strategy chooses. | The same `switch` or `instanceof` over the type is repeated (see **O**). |
| **Composition** | The default way to share behavior: inject or hold a collaborator. | Several levels of inheritance only to reuse methods. |

These are tools, not goals: a hierarchy or strategy with a single case is over-engineering.

## By architecture

Apply the sections that match the style and deployment in `ARCHITECTURE.md`; styles combine. Its
boundaries win over this text.

**Layered.** Dependencies go controller -> service -> repository, never back and never skipping the
service to write. Controllers only translate HTTP: no business rules, no transactions. Entities do not
leave through the API. Transactions sit on the service.

**Package by feature.** A feature exposes the minimum; the rest is package-private. A feature uses
another through its public service, never its repository or entities. No cycles between features.

**Hexagonal.** The domain does not import Spring, JPA, HTTP, messaging or adapter types. Dependencies
point inwards: adapters depend on ports, the application never on an adapter. Ports speak in domain
terms. Each adapter maps its own model; JPA entities are not the domain model unless `ARCHITECTURE.md`
accepts it.

**DDD.** Invariants live in the aggregate, not in services that set its fields. Other aggregates are
referenced by id. One transaction changes one aggregate; the rest goes through domain events. One
repository per aggregate root. Names come from the project's own language.

**Modular monolith.** Modules use each other's public API or events, never internals or tables. No
cycles. If Spring Modulith is present, its verification test covers every new module.

**Microservices.** No shared database and no shared domain library. Every remote call has a timeout and
a defined failure behavior; retries only on idempotent operations. Contract changes are backward
compatible. Consumers tolerate duplicates. Never write to the database and publish a message as if both
were one transaction: use an outbox or state the accepted loss.

If ArchUnit or Spring Modulith tests exist, a new boundary gets a rule there (`sdd-qa` writes it). If not,
propose it to the user; do not add the dependency on your own.

## By dependency

1. Run `sdd stack` (without it, read the build files) to see which technologies the project uses.
2. For each one the change touches, read its file in `.claude/skills/spring-boot-4/references/` if it
   exists. Breaking one of its rules is a finding: HIGH if it causes a bug, data loss or a security hole,
   otherwise MEDIUM.
3. With no file for it, use the sources under "Documentation consulted" in the PLAN or the official docs of
   the version in the build. If you cannot reach them, list
   the technology as `not checked`; never pass it from memory.
