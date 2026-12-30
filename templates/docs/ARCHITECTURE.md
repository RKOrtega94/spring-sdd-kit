# Architecture

<!-- Detected from the code at install, or answered by the user. Agents follow this document and, where it is
silent, the existing code of the same module. Only the user changes a decision here.
Write `Not decided` for what is not known; never guess. Cite real paths. -->

**Style:** [layered | package by feature | hexagonal | DDD | combination]
**Deployment:** [monolith | modular monolith | microservices: which ones live in this repository]
**Basis:** [detected: the paths that show it | stated by the user | existing document]

## Modules and layers

| Module or layer | Path | Responsibility | May depend on |
| --- | --- | --- | --- |
| [name] | [path] | [what it does] | [names, or nothing] |

**Communication between modules or services:** [direct calls | ports | events | HTTP | messaging]

**Enforced by:** [ArchUnit or Spring Modulith test, build modules, or review only]

## Reference code

New code imitates: [path of one class or package that shows the intended structure]

## Known exceptions

<!-- Existing code that does not follow the style. Do not imitate it or migrate it unless asked. -->

- [path and reason, or None]
