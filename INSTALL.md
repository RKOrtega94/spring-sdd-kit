# INSTALL (instructions for the agent performing the install)

You are installing the SDD orchestrator setup into a TARGET project. Do not skip the questions: never pick models or commands silently. Use the user's language for the conversation.

## 1. Target
- Confirm the target project root with the user (default: current working directory). Do not install into this repo. If this kit sits at `<target>/.spring-sdd-kit/` (copied by `npx`), the target is its parent folder.
- Check `.claude/agents/sdd-*.md` in the target. If any exist, list them and ask before overwriting each.

## 2. Models (ask the user)
Ask which model each agent uses. Offer the aliases available in their harness plus `inherit`. Suggest: orchestrator and planner `opus`, reviewer `fable`, implementer and QA `sonnet`, explorer `haiku`; if an alias is not available, the closest tier. The user chooses. If there is no user to ask (non-interactive run), stop and report; never choose defaults. Record the six answers as `{{ORCHESTRATOR_MODEL}}`, `{{PLANNER_MODEL}}`, `{{IMPLEMENTER_MODEL}}`, `{{REVIEWER_MODEL}}`, `{{EXPLORER_MODEL}}`, `{{QA_MODEL}}`.

## 3. Project settings (ask the user)
- `{{BUILD_COMMAND}}`: quick build/compile check.
- `{{TEST_COMMAND}}`: targeted test run.
- `{{FULL_TEST_COMMAND}}`: full suite.
- `{{FEATURES_DIR}}`: default `docs/features`.
- `{{KNOWN_FAILURES_DOC}}`: optional path to a known-failures doc. If a path is given, replace the placeholder with the whole line `- Known environment failures: see <path>; do not re-diagnose them.`; if not, remove the placeholder line including its line break.
- Stack: check `pom.xml` / `build.gradle(.kts)` for Spring Boot and confirm with the user. `{{SKILLS}}`: for a Spring Boot project replace it with the whole line `skills: spring-boot-4`; otherwise remove the placeholder line including its line break. `{{QA_SKILLS}}`: `skills: [backend-qa, spring-boot-4]` for Spring Boot, `skills: [backend-qa]` otherwise.
- `sdd` CLI (optional token saver for Maven/Gradle projects): check whether `sdd` is on PATH. If not, offer to install it and do so only if the user agrees: with Go, `go install github.com/RKOrtega94/spring-sdd-kit/cmd/sdd@latest`; without Go, download `https://github.com/RKOrtega94/spring-sdd-kit/releases/latest/download/sdd-<os>-<arch>[.exe]` (os: linux, darwin, windows; arch: amd64, arm64; windows only amd64) into a folder on PATH the user chooses, named `sdd` (`sdd.exe` on Windows), and verify it against `checksums.txt` from the same release. If `sdd` is available, propose `sdd build`, `sdd test <Class#method>` and `sdd test` as the three commands above; the user still confirms them.
- `{{EXTRA_TOOLS_ORCHESTRATOR}}`, `{{EXTRA_TOOLS_PLANNER}}`, `{{EXTRA_TOOLS_IMPLEMENTER}}`, `{{EXTRA_TOOLS_EXPLORER}}`, `{{EXTRA_TOOLS_REVIEWER}}`, `{{EXTRA_TOOLS_QA}}`: optional extra tool names (e.g. MCP tools) per agent. Non-empty value renders as `, tool1, tool2` (leading comma+space); empty renders as nothing.

## 4. Render and install
Rendering is plain text substitution of the placeholders listed in this file. Any other `{{...}}` found in a template is an error: stop and report it.

1. Create `<target>/.claude/agents/` if needed. Replace every `{{...}}` in `templates/agents/sdd-*.md` and write them there.
2. `.claude/settings.json`: only with the user's consent, merge `"agent": "sdd-orchestrator"`. Read the existing file, keep all other keys, write back valid JSON, keeping key order and indentation where possible. If an `agent` key already exists with another value, show it and ask before replacing. Create the file if absent.
3. `CLAUDE.md`: render `templates/CLAUDE.section.md` and append it after one blank line (create the file if absent), preserving the file's existing line endings and not rewriting the rest of the file. If a "Multi-agent SDD orchestration" section exists, ask whether to replace it; if the user declines, leave it and report.
4. Copy `templates/skills/backend-qa/` and, for Spring Boot projects only, `templates/skills/spring-boot-4/` unchanged to `<target>/.claude/skills/<name>/`. If one already exists, show the diff and ask before overwriting.
5. Copy `templates/docs/*` (rendered; placeholders such as `{{FEATURES_DIR}}` and `{{TEST_COMMAND}}` are rendered in these docs too) to `<target>/docs/`. Never overwrite existing files; skip and report them. Create `{{FEATURES_DIR}}` if missing, with an empty `.gitkeep` if it has no files, because git does not track empty folders. If `docs/SDD.md` was skipped, tell the user that the agents rely on its ponytail gate and flow.

## 5. Optional plugins (ask the user)
Offer these, one line each on what they do, and install only the ones the user picks. Recommend at most one memory tool and one code-graph tool: two of a kind duplicate hooks and context on every session. They install software on the machine, so run each command only after an explicit yes; if one fails, report it and continue. Ask the scope for Claude Code plugins: `project` (recorded in `.claude/settings.json`, teammates get prompted) or `user` (only this user).

| Tool | Purpose | Install |
|---|---|---|
| ponytail | simplest working code, less to review | `claude plugin marketplace add DietrichGebert/ponytail --scope <scope>` then `claude plugin install ponytail@ponytail --scope <scope>` |
| caveman | terse output, fewer tokens | `claude plugin marketplace add JuliusBrussee/caveman --scope <scope>` then `claude plugin install caveman@caveman --scope <scope>` |
| engram (memory, recommended) | decisions and discoveries across sessions; one Go binary with SQLite | binary from https://github.com/Gentleman-Programming/engram/releases or `brew install gentleman-programming/tap/engram`, then `engram setup claude-code` |
| graphify (code graph, recommended) | queryable graph of code and docs | `uv tool install graphifyy` (or `pipx install graphifyy`), then `graphify install --project` (or `graphify install` for the user), then `/graphify .` in Claude Code |

Alternatives to mention only if asked: claude-mem (memory; captures everything and compresses it with extra model calls), codebase-memory-mcp (code graph). Restart the session after installing plugins.

## 6. Validate
- The frontmatter is the text between the first two lines that are exactly `---`. Parse it for each rendered agent with a real YAML parser, e.g. (`python` where `python3` does not exist) `python3 -c "import sys,yaml; L=open(sys.argv[1],encoding='utf-8').read().splitlines(); i=[n for n,l in enumerate(L) if l=='---']; d=yaml.safe_load(chr(10).join(L[i[0]+1:i[1]])); assert all(d.get(k) for k in ('name','description','model','tools')),d" FILE`. All six must parse and have non-empty `name`, `description`, `model`, `tools`. If no YAML parser is available, say so in the report instead of claiming it passed.
- `grep -rn '{{' <target>/.claude/agents <target>/.claude/skills <target>/docs <target>/CLAUDE.md <target>/.claude/settings.json` must find no unrendered placeholder from these templates.
- Report the files created/changed/skipped.

## 7. Finish
Note for the user: `sdd-explorer` is read-only because its tools are only `Read, Grep, Glob`, so any extra tool that writes breaks that. Its `permissionMode: plan` is a second barrier that the main session's permission mode can override. The reviewer's read-only limit is by instruction only.

If the kit was copied to `<target>/.spring-sdd-kit/`, delete that folder.

Tell the user to restart the Claude Code session so the `agent` setting and the new subagents load.

## Update
Step 7 deleted the kit, so get the current version first: run `npx github:RKOrtega94/spring-sdd-kit` in the target (add `--force` if `.spring-sdd-kit/` is still there), or without Node clone the repo again. Then follow the new `INSTALL.md`.

Re-run steps 1-4, 6 and 7 with the same answers (ask again only if the user wants changes; offer step 5 only if asked). Show the diff of each agent file against the installed one and ask before overwriting local edits. Ask for the model of any agent that is not installed yet. For docs the kit installed earlier (step 4.5), show the diff too and overwrite only with consent: the agents rely on the current `docs/SDD.md` and templates.

## Uninstall
With the user's consent: delete `.claude/agents/sdd-*.md`, `.claude/skills/spring-boot-4/` and `.claude/skills/backend-qa/`; remove the `"agent": "sdd-orchestrator"` key from `.claude/settings.json` (keep the rest); remove the "Multi-agent SDD orchestration" section from `CLAUDE.md`. Leave `docs/` and feature documents in place unless the user asks otherwise. Plugins from step 5 stay; tell the user they can remove them with `claude plugin uninstall <plugin>@<marketplace>` (and the engram/graphify binaries with their own uninstallers). If the kit was copied to `<target>/.spring-sdd-kit/`, delete that folder. Tell the user to restart the session.
