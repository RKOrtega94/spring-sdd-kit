# Architecture tests with ArchUnit

One JUnit class turns `docs/ARCHITECTURE.md` into rules that fail the build. Works the same on Maven,
Gradle Groovy and Gradle Kotlin DSL, and with JUnit 5 or 6, because it uses plain `@Test` methods.

## Before writing
1. Read `docs/ARCHITECTURE.md` (follow its link if it only points to another document). Every rule comes
   from a row or sentence there. Write no rule for what says `Not decided` or is not written.
2. Look for existing ArchUnit or Spring Modulith tests. If there are any, extend them in their style and
   do not add a second class. Do not repeat a rule they already have.
3. The dependency must be in the build. Adding it is not your job: report the line and stop. Use the version
   the project already pins, otherwise the latest release (1.5.1 at the time of writing):

| Build | Line |
|---|---|
| Maven | `<dependency><groupId>com.tngtech.archunit</groupId><artifactId>archunit</artifactId><version>1.5.1</version><scope>test</scope></dependency>` |
| Gradle Groovy | `testImplementation 'com.tngtech.archunit:archunit:1.5.1'` |
| Gradle Kotlin DSL | `testImplementation("com.tngtech.archunit:archunit:1.5.1")` |

An existing `archunit-junit5` or `archunit-junit6` dependency also works: both bring the core library.

## Template
Put it in the module whose test classpath sees every module the rules name (in a multi-module build, usually
the application module). Replace `com.example` and the packages with the real ones; keep only the rules that apply.

```java
package com.example;

import static com.tngtech.archunit.lang.syntax.ArchRuleDefinition.classes;
import static com.tngtech.archunit.lang.syntax.ArchRuleDefinition.noClasses;
import static com.tngtech.archunit.library.Architectures.layeredArchitecture;
import static com.tngtech.archunit.library.dependencies.SlicesRuleDefinition.slices;

import com.tngtech.archunit.core.domain.JavaClasses;
import com.tngtech.archunit.core.importer.ClassFileImporter;
import com.tngtech.archunit.core.importer.ImportOption;
import org.junit.jupiter.api.Test;

class ArchitectureTest {

    private static final JavaClasses CLASSES = new ClassFileImporter()
            .withImportOption(ImportOption.Predefined.DO_NOT_INCLUDE_TESTS)
            .importPackages("com.example");

    // Layered
    @Test
    void layersOnlyDependDownwards() {
        layeredArchitecture().consideringOnlyDependenciesInLayers()
                .layer("web").definedBy("..controller..")
                .layer("service").definedBy("..service..")
                .layer("persistence").definedBy("..repository..")
                .whereLayer("web").mayNotBeAccessedByAnyLayer()
                .whereLayer("service").mayOnlyBeAccessedByLayers("web")
                .whereLayer("persistence").mayOnlyBeAccessedByLayers("service")
                .check(CLASSES);
    }

    // Hexagonal, DDD
    @Test
    void domainIsPure() {
        noClasses().that().resideInAPackage("..domain..")
                .should().dependOnClassesThat().resideInAnyPackage(
                        "..application..", "..infrastructure..", "org.springframework..", "jakarta.persistence..")
                .check(CLASSES);
    }

    @Test
    void applicationDoesNotKnowAdapters() {
        noClasses().that().resideInAPackage("..application..")
                .should().dependOnClassesThat().resideInAPackage("..infrastructure..")
                .check(CLASSES);
    }

    // Package by feature, modular monolith: (*) is the feature or module
    @Test
    void modulesHaveNoCycles() {
        slices().matching("com.example.(*)..").should().beFreeOfCycles().check(CLASSES);
    }

    @Test
    void orderInternalsStayPrivate() {
        classes().that().resideInAPackage("com.example.order.internal..")
                .should().onlyBeAccessed().byAnyPackage("com.example.order..")
                .check(CLASSES);
    }
}
```

## Prove that each rule works
- A rule that matches no class fails by default (`failOnEmptyShould`). Fix the package; never set
  `allowEmptyShould(true)` to get it green.
- See each rule fail once: temporarily point it at a dependency that exists (for example, forbid `java..`),
  run it, then restore it. A rule never seen failing is reported as not proven.

## Existing violations
Report each one as a finding with its path. Do not weaken or drop the rule to pass, and do not change
production code. If the user decides to accept the current ones, freeze only the rules that fail, so new
violations still break the build:

1. `FreezingArchRule.freeze(rule).check(CLASSES)` (`com.tngtech.archunit.library.freeze.FreezingArchRule`).
2. In `src/test/resources/archunit.properties`:
   `freeze.store.default.path=src/test/archunit_store` and `freeze.store.default.allowStoreCreation=true`.
3. Run once. It passes and writes the store.
4. Set `allowStoreCreation=false` and run again. The store must be committed with the test: with creation left
   on, a missing store in CI would silently accept every violation.
5. Report the frozen violations, for "Known exceptions" in `docs/ARCHITECTURE.md`.
