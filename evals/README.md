# Does the spring-boot-4 skill help?

`run.py` gives the same agent the same tasks on a small Spring Boot 4.2 project, with the skill (`skill`) and without it
(`none`), and grades the result with tests the agent never sees, a few text checks and `sdd check`.

```
python3 evals/run.py --arms solution             # check the graders against the reference solutions; free
python3 evals/run.py --arms none,skill --reps 2  # run the agents; costs tokens
python3 evals/run.py --arms skill --tasks kafka-listener,http-client
```

It needs `claude`, `gradle`, `go` and a JDK 17+. Each run keeps its project, transcript and `grade.log` in the results folder.

- The agent runs with project settings only: your plugins, hooks, memory and MCP servers do not take part.
- A task is `tasks/<id>/`: `prompt.md`, `checks.json`, `hidden/HiddenTest.java`, `solution/` and, for existing code, `setup/`
  (copied over the skeleton first). A new task needs a solution that
  passes, or its grader proves nothing. The prompt must state everything the hidden test requires.
- Do not write a rule that only repeats what a hidden test asks: the skill has to help on projects that are not here.
- Few runs tell a big difference from none, not a small one.

## Results, 2026-12-29 (kit 0.5.1, Spring Boot 4.2.1)

| Tasks | Model | Without skill | With skill |
|---|---|---|---|
| 8 new-code tasks (Kafka twice) | Sonnet | 48/48 checks, $1.92 | 48/48, $1.93 |
| 8 new-code tasks | Haiku | 43/44, $0.16 | 44/44, $0.18 |
| 2 legacy tasks, 3 runs each | Sonnet | 74/78, $3.68, 3218 s | 76/78, $2.83, 2050 s |
| `kafka-duplicates` and `kafka-outbox`, 2 runs each (without the `ddl-auto` rule, which the prompt contradicted) | Sonnet | 14/14, $1.18 | 14/14, $1.17 |
| `http-client` and `legacy-client`, 2 runs each, with `http-clients.md` | Sonnet | 38/38, $0.77 | 38/38, $0.98 |

- The new-code tasks are at the ceiling: they cannot show an improvement.
- Every failed check in the legacy tasks was a `RestTemplate` constructor kept in the upgrade. The agent was told both to keep
  public constructors and to leave nothing deprecated; the prompt now says that bean constructors may change. Take those
  results as a tie. The hidden behavior tests passed in every run, with and without the skill.
- The legacy tasks were cheaper and faster with the skill, but six runs per arm on a busy machine are a hint, not proof.
- `http-clients.md` changes the code although the tests cannot see it: the retry used Spring's `RetryTemplate` with a growing
  delay in 4 of 4 runs, against 1 of 4 without the skill, and that one with a fixed delay.
- There is no `kafka.md` on purpose: without rules, every behavior test of the three Kafka tasks passed, duplicates and outbox
  included. Add a task that fails first, then the rule.
