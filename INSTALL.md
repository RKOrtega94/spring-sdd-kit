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
- Stack: read the Spring Boot version from the build files (`sdd stack` prints it with the technologies, if `sdd` is available) and state it in the report; ask only if they do not settle it. The `spring-boot-4` skill is only for Boot 4: on Boot 3, tell the user it is not installed. `{{SKILLS}}`: for a Spring Boot 4 project replace it with the whole line `skills: spring-boot-4`; otherwise remove the placeholder line including its line break. `{{QA_SKILLS}}`: `skills: [backend-qa, spring-boot-4]` for Spring Boot 4, `skills: [backend-qa]` otherwise.
- `sdd` CLI (optional token saver for Maven/Gradle projects): `npx` already installs or updates it. Check whether `sdd` is on PATH. If not, look for it in `~/.local/bin` (`%APPDATA%\npm` on Windows): if it is there, tell the user to add that folder to PATH. If it is nowhere, offer to install it and do so only if the user agrees: with Go, `go install github.com/RKOrtega94/spring-sdd-kit/cmd/sdd@latest`; without Go, download `https://github.com/RKOrtega94/spring-sdd-kit/releases/latest/download/sdd-<os>-<arch>[.exe]` (os: linux, darwin, windows; arch: amd64, arm64; windows only amd64) into a folder on PATH the user chooses, named `sdd` (`sdd.exe` on Windows), and verify it against `checksums.txt` from the same release. If `sdd` is available, propose `sdd build`, `sdd test <Class#method>` and `sdd test` as the three commands above; the user still confirms them.
- Architecture (it goes to `docs/ARCHITECTURE.md`, step 4.6). First see whether the target already has production source code.
  - **Existing project: detect it, do not ask.** If the project documents its architecture, use that. Otherwise read the modules and build files, the package names (`controller/service/repository`; `domain/application/infrastructure`; `port/adapter`; one package per feature), any ArchUnit or Spring Modulith test and, above all, the imports: they show the real direction of the dependencies, which package names do not prove. Establish the style (styles combine), the deployment (monolith, modular monolith, microservices), which layer or module depends on which, one class or package to imitate, and the code that departs from the style. Cite a path for each conclusion and show the result in the report of step 6 so the user can correct it.
  - Ask only what the code cannot settle: styles that compete without a clear majority, or evidence that contradicts itself. Show both sides with paths and ask which one new code follows.
  - **New project without code:** ask for the style and the deployment. What the user does not know stays as `Not decided`.
  - Never recommend a migration.
- `{{ECC_AGENTS}}`: if the user wants ECC (step 5) or already has `ecc@ecc` installed for this project (check it as step 5 says) and wants the kit to use it, `, ecc:java-build-resolver, ecc:database-reviewer, ecc:security-reviewer, ecc:java-reviewer` (leading comma+space); otherwise empty.
- `{{EXTRA_TOOLS_ORCHESTRATOR}}`, `{{EXTRA_TOOLS_PLANNER}}`, `{{EXTRA_TOOLS_IMPLEMENTER}}`, `{{EXTRA_TOOLS_EXPLORER}}`, `{{EXTRA_TOOLS_REVIEWER}}`, `{{EXTRA_TOOLS_QA}}`: optional extra tool names (e.g. MCP tools) per agent. Non-empty value renders as `, tool1, tool2` (leading comma+space); empty renders as nothing.

## 4. Render and install
Rendering is plain text substitution of the placeholders listed in this file. Any other `{{...}}` found in a template is an error: stop and report it.

1. Create `<target>/.claude/agents/` if needed. Replace every `{{...}}` in `templates/agents/sdd-*.md` and write them there.
2. `.claude/settings.json`: only with the user's consent, merge `"agent": "sdd-orchestrator"`. Read the existing file, keep all other keys, write back valid JSON, keeping key order and indentation where possible. If an `agent` key already exists with another value, show it and ask before replacing. Create the file if absent.
   If `sdd` is installed, also offer the reuse hook: when an agent creates a production class, it shows existing classes with similar names; it never blocks. With the user's consent, append to `hooks.PreToolUse` (keep the existing hooks; skip it if already there):
   `{"matcher": "Write", "hooks": [{"type": "command", "command": "if command -v sdd >/dev/null 2>&1; then sdd similar --hook; fi", "timeout": 10}]}`
3. `CLAUDE.md`: render `templates/CLAUDE.section.md` and append it after one blank line (create the file if absent), preserving the file's existing line endings and not rewriting the rest of the file. If a "Multi-agent SDD orchestration" section exists, ask whether to replace it; if the user declines, leave it and report.
4. Copy `templates/skills/backend-qa/` and, for Spring Boot 4 projects only, `templates/skills/spring-boot-4/` unchanged to `<target>/.claude/skills/<name>/`. If one already exists, show the diff and ask before overwriting.
5. Copy `templates/docs/*` except `ARCHITECTURE.md` (rendered; placeholders such as `{{FEATURES_DIR}}` and `{{TEST_COMMAND}}` are rendered in these docs too) to `<target>/docs/`. Never overwrite existing files; skip and report them. Create `{{FEATURES_DIR}}` if missing, with an empty `.gitkeep` if it has no files, because git does not track empty folders. If `docs/SDD.md` was skipped, tell the user that the agents rely on its ponytail gate and flow.
6. Fill `templates/docs/ARCHITECTURE.md` with what was detected or answered and write it to `<target>/docs/ARCHITECTURE.md`. If that file exists, leave it as it is. If the architecture is documented elsewhere, write only the title and a link to that document.
   If the architecture is known and the project has neither ArchUnit nor Spring Modulith tests, offer architecture tests: a test-only ArchUnit dependency and one test class that `sdd-qa` writes from this document. Do not add them during the install; if the user agrees, name it in the report as the first task for the orchestrator.

## 5. Optional plugins (ask the user)
None is required and none is a default: the kit works without them. Ask about each one separately, with what it gives and what it costs, and let the user say no. Do not offer them as a bundle or push the ones already declined. Recommend at most one memory tool and one code-graph tool: two of a kind duplicate hooks and context on every session. They are third-party software and several run hooks in every session, so run each command only after an explicit yes to that plugin; if one fails, report it and continue. If one is already installed, say so and do not reinstall it. "Enabled" in `.claude/settings.json` does not mean installed, and `claude plugin list` also shows as enabled what is installed only for other projects: run `claude plugin list --json` and count a plugin as installed only if its entry has `scope` `user`, or a `projectPath` that is the target. If it is enabled but not installed, tell the user that it does not load and offer the install command. Ask the scope for Claude Code plugins: `project` (recorded in `.claude/settings.json`; each teammate, clone and worktree still has to install it) or `user` (only this user).

| Tool | Useful if | Cost | Install |
|---|---|---|---|
| ECC | you want extra specialists: Java build errors, PostgreSQL, security, a second Java review | about 400 agent and skill descriptions in every session; many hooks | see "ECC" below |
| ponytail | you want the simplest code; the kit already has its own simplicity gate in `docs/SDD.md` | hooks and rules in every session | `claude plugin marketplace add DietrichGebert/ponytail --scope <scope>` then `claude plugin install ponytail@ponytail --scope <scope>` |
| caveman | you prefer very short replies and fewer output tokens; not if you want full explanations | hooks; terse replies are harder to follow for some people | `claude plugin marketplace add JuliusBrussee/caveman --scope <scope>` then `claude plugin install caveman@caveman --scope <scope>` |
| engram (memory) | you work across many sessions and want decisions remembered | a local binary with a SQLite database; hooks | binary from https://github.com/Gentleman-Programming/engram/releases or `brew install gentleman-programming/tap/engram`, then `engram setup claude-code` |
| graphify (code graph) | the repository is large | a Python tool and a graph to keep up to date | `uv tool install graphifyy` (or `pipx install graphifyy`), then `graphify install --project` (or `graphify install` for the user), then `/graphify .` in Claude Code |

If the user picks ponytail or caveman, also ask the level and write it to the `env` object of `.claude/settings.json` (merge, keep the other keys): `PONYTAIL_DEFAULT_MODE` = `lite`, `full` or `ultra`; `CAVEMAN_DEFAULT_MODE` = `caveman`, `ultracave` or `megacave`. With no preference, leave the plugin's own default.

**ECC.** `claude plugin marketplace add affaan-m/ECC --scope <scope>`, then `claude plugin install ecc@ecc --scope <scope> --config hooks_enabled=false`. Suggest hooks off, because the SDD flow already has its own reviews and gates; use `--config hooks_enabled=true --config hook_profile=minimal` if the user wants them. That choice is stored for this user only: with `project` scope, tell the user that teammates get ECC's hooks on until each one sets it with `/plugin configure ecc@ecc`. The answer sets `{{ECC_AGENTS}}`, so ask it with step 3, before rendering.

Alternatives to mention only if asked: claude-mem (memory; captures everything and compresses it with extra model calls), codebase-memory-mcp (code graph). Restart the session after installing plugins.

## 6. Validate
- The frontmatter is the text between the first two lines that are exactly `---`. Parse it for each rendered agent with a real YAML parser, e.g. (`python` where `python3` does not exist) `python3 -c "import sys,yaml; L=open(sys.argv[1],encoding='utf-8').read().splitlines(); i=[n for n,l in enumerate(L) if l=='---']; d=yaml.safe_load(chr(10).join(L[i[0]+1:i[1]])); assert all(d.get(k) for k in ('name','description','model','tools')),d" FILE`. All six must parse and have non-empty `name`, `description`, `model`, `tools`. If no YAML parser is available, say so in the report instead of claiming it passed.
- `grep -rn '{{' <target>/.claude/agents <target>/.claude/skills <target>/docs <target>/CLAUDE.md <target>/.claude/settings.json` must find no unrendered placeholder from these templates.
- Report the files created/changed/skipped, and the detected architecture with its evidence, asking the user to correct it if it is wrong.

## 7. Finish
Note for the user: `sdd-explorer` is read-only because its tools are only `Read, Grep, Glob`, so any extra tool that writes breaks that. Its `permissionMode: plan` is a second barrier that the main session's permission mode can override. The reviewer's read-only limit is by instruction only.

If the kit was copied to `<target>/.spring-sdd-kit/`, delete that folder.

Tell the user to restart the Claude Code session so the `agent` setting and the new subagents load.

## Update
Step 7 deleted the kit, so get the current version first: run `npx github:RKOrtega94/spring-sdd-kit` in the target (add `--force` if `.spring-sdd-kit/` is still there; it also updates `sdd`), or without Node clone the repo again. Then follow the new `INSTALL.md`.

Re-run steps 1-4, 6 and 7 with the same answers (ask again only if the user wants changes; offer step 5 only if asked). Show the diff of each agent file against the installed one and ask before overwriting local edits. Ask for the model of any agent that is not installed yet, and do the architecture point of step 3 if `docs/ARCHITECTURE.md` does not exist. For docs the kit installed earlier (step 4.5), show the diff too and overwrite only with consent: the agents rely on the current `docs/SDD.md` and templates.

## Uninstall
With the user's consent: delete `.claude/agents/sdd-*.md`, `.claude/skills/spring-boot-4/` and `.claude/skills/backend-qa/`; remove the `"agent": "sdd-orchestrator"` key and the `sdd similar --hook` hook from `.claude/settings.json` (keep the rest); remove the "Multi-agent SDD orchestration" section from `CLAUDE.md`. Leave `docs/` and feature documents in place unless the user asks otherwise. Plugins from step 5 stay; tell the user they can remove them with `claude plugin uninstall <plugin>@<marketplace>` (and the engram/graphify binaries with their own uninstallers). The `sdd` binary also stays, because other projects may use it: tell the user where it is. If the kit was copied to `<target>/.spring-sdd-kit/`, delete that folder. Tell the user to restart the session.
