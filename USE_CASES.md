# Use cases

What to say, what happens and where you decide. Write in your own language; the phrases are examples. The commands behind them are in [COMMANDS.md](COMMANDS.md).

| I want to | Go to |
|---|---|
| install the kit in my project | [1](#1-install-the-kit) |
| add something small | [2](#2-add-something-small) |
| fix a bug | [3](#3-fix-a-bug) |
| make a large or risky change | [4](#4-make-a-large-or-risky-change) |
| test a change in depth | [5](#5-test-a-change-in-depth) |
| ask the database something, or draw it | [6](#6-ask-the-database-something-or-draw-it) |
| apply migrations | [7](#7-apply-migrations) |
| create, change or drop a table by hand | [8](#8-create-change-or-drop-a-table-by-hand) |
| check my own changes without agents | [9](#9-check-your-own-changes-without-agents) |

Cases 6 to 8 need the optional database agent, `sdd-dba`, and PostgreSQL.

The times come from single trials with Sonnet on a very small project on 2026-12-31. Use them to compare the cases, not as a promise. Cases 7 and 8 have no measured time.

## 1. Install the kit

1. In your own terminal, in the project: `npx github:RKOrtega94/spring-sdd-kit`. It asks what to install and, for the database agent, the connection; the password is hidden.
2. In Claude Code: **"follow .spring-sdd-kit/INSTALL.md"**. The installer prints the exact phrase. Never paste a password in the chat.
3. Answer the questions: models, commands, permissions and optional plugins. Each one has a recommendation.
4. Restart Claude Code.

**You decide:** which model each agent uses and what may run without asking. `migrate` and `apply_sql` always ask.
**You get:** the agents in `.claude/`, the rules in `docs/` and a report with the architecture it detected. Correct it if it is wrong: every agent follows it.
**Time:** about 4 minutes.

## 2. Add something small

> "I want to store an optional phone for each client: it is sent when creating it and returned in the response"

1. The orchestrator says that it uses the short flow.
2. You get `CHANGE.md`, one page: criteria, assumptions and files.
3. Answer once. **"Yes"** approves it and authorizes the code. To correct an assumption: **"Yes, but reject phones with letters"**.
4. Code, tests, full suite, migration check if there is one, and one review.

**You decide:** once. Read the assumptions: they are what the agent settled without asking you.
**You get:** the change without a commit, and a list of what was not checked.
**Time:** 4.5 minutes.

The conditions of a small change are in `docs/SDD.md`, "Small changes". To choose yourself, say "use the short flow" or "use the full flow".

## 3. Fix a bug

> "Bug: if I create a client with an email that already exists, the API answers 500. It should answer 409"

Say what you do, what happens and what should happen. It follows the same steps as case 2 if the fix is small.

**You decide:** whether the described behavior is the right one. In this trial the document kept the emails case-sensitive, said so, and left another suspected bug out instead of fixing it silently.
**Time:** about 4 minutes: 2 to the document and 2 for the code and the review. The full suite ran later, with QA.

## 4. Make a large or risky change

> "Remove the email column from client: we no longer use it"

The orchestrator chooses the full flow and says why: here, data is lost and the API changes.

| Step | You answer |
|---|---|
| Up to five questions, with recommendations | "Agreed", or your corrections |
| `SPEC.md`: what and for whom | "I approve the spec" |
| `DATA_MODEL.md`, if tables change; `PLAN.md` and `TASKS.md` | "I approve the plan" |
| Authorization, asked separately | "I authorize the implementation" |
| A defect found by QA | "Fix it", or "Accept it as a limitation" |

**You get:** the change reviewed twice and tested by `sdd-qa`, with the evidence in `TASKS.md`.
**Time:** about 30 minutes for one optional column, before the short flow existed. Leave this flow for changes that deserve it.

## 5. Test a change in depth

> "Run QA on my changes"
> "Yes, and run QA too" (when you approve a small change)

`sdd-qa` finds what the change affects, writes tests under `src/test/`, runs them and measures the coverage and the mutants of the changed lines. It never edits production code.

**Use it** after a small change that matters, because the short flow has no QA, or on code you wrote yourself.
**You get:** `Pass` or `Fail`, each defect with how to reproduce it, and what was not tested.
**Time:** 6 minutes for the fix of case 3. It added two test classes and found no defects.

## 6. Ask the database something, or draw it

> "How many clients have no phone?"
> "Show the conceptual, logical, physical and ERD models"

Read only: it cannot change anything. The rows that a query returns reach the model, so ask for counts rather than for personal data. If the database user is a superuser, queries are refused; the agent tells you how to create a read-only user.

**Time:** under a minute.

## 7. Apply migrations

> "Try my migrations" (changes nothing)
> "Apply the pending migrations"

1. The migrations run on a disposable copy of the schema, without your rows.
2. If they pass, the server opens a dialog. Its first line says what changes.
3. Type the database name and choose **Accept**. Anything else applies nothing.

**You decide:** each time. Read the migration file first: the dialog shows only the start of the SQL.
**Remember:** starting the application normally applies the pending migrations too, without this dialog, because Spring Boot runs Flyway.

## 8. Create, change or drop a table by hand

> "Create a table note with an id, the client and a text. It is only a trial"
> "Add a creation date to note"
> "Drop the table note"

The same trial and dialog as case 7. You see the complete SQL in the permission prompt, before the dialog.

**Use it** for trials, or without Flyway. With Flyway ask for a migration: a manual change is not in its history, so other environments will not have it.
**Before dropping something:** the dialog says how many rows are lost. The kit makes no backup.

## 9. Check your own changes without agents

In a terminal; costs no tokens.

```
sdd check                         # APIs that Spring Boot 4 removed
sdd build                         # only the errors
sdd impact                        # what the change affects, and the test command
sdd test --coverage OrderTest     # the command that impact printed, with coverage
sdd coverage                      # changed lines without a test
sdd mutants                       # bugs that the tests would not notice; slow
```

## When something does not go as expected

| What you see | Cause and solution |
|---|---|
| The agent says it has no database tools | Claude Code skipped the server at startup. Run `claude mcp reset-project-choices`, restart and choose "Use this MCP server" |
| "nothing was applied: the user did not confirm" | The dialog was rejected or closed. Ask again if you want the change |
| "nothing was applied, the database refused it" | Usually the rows you already have break the new rule, for example `NOT NULL`. Fix the data first |
| `NOT IDEMPOTENT` in a migration check | The script fails if it runs twice. Flyway runs each version once, so it does not block; it matters if someone runs the script by hand |
| The full flow for something small | Say "use the short flow". If it does not meet the conditions, the agent explains which one |
