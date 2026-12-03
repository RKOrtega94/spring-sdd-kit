# INSTALL (instructions for the agent performing the install)

You are installing the SDD orchestrator setup into a TARGET project. Do not skip the questions: never pick models or commands silently. Use the user's language for the conversation.

## 1. Target
- Confirm the target project root with the user (default: current working directory). Do not install into this repo.
- Check `.claude/agents/sdd-*.md` in the target. If any exist, list them and ask before overwriting each.

## 2. Models (ask the user)
Ask which model each agent uses. Offer the aliases available in their harness plus `inherit`. Recommend: orchestrator and reviewer = strongest model; implementer = mid-tier; explorer = fastest/cheapest. Record the four answers as `{{ORCHESTRATOR_MODEL}}`, `{{IMPLEMENTER_MODEL}}`, `{{REVIEWER_MODEL}}`, `{{EXPLORER_MODEL}}`.

## 3. Project settings (ask the user)
- `{{BUILD_COMMAND}}`: quick build/compile check.
- `{{TEST_COMMAND}}`: targeted test run.
- `{{FULL_TEST_COMMAND}}`: full suite.
- `{{FEATURES_DIR}}`: default `docs/features`.
- `{{KNOWN_FAILURES_DOC}}`: optional path to a known-failures doc. If given, the value is the line `- Known environment failures: see <path>; do not re-diagnose them.` If not, delete every line that contains only this placeholder.
- `{{EXTRA_TOOLS_ORCHESTRATOR|IMPLEMENTER|EXPLORER|REVIEWER}}`: optional extra tool names (e.g. MCP tools) per agent. Non-empty value renders as `, tool1, tool2` (leading comma+space); empty renders as nothing.

## 4. Render and install
1. Create `<target>/.claude/agents/` if needed. Replace every `{{...}}` in `templates/agents/sdd-*.md` and write them there.
2. `.claude/settings.json`: only with the user's consent, merge `"agent": "sdd-orchestrator"`. Read the existing file, keep all other keys, write back valid JSON. Create the file if absent.
3. `CLAUDE.md`: render `templates/CLAUDE.section.md` and append it (create the file if absent). If a "Multi-agent SDD orchestration" section exists, ask whether to replace it.
4. Copy `templates/docs/*` (rendered) to `<target>/docs/`. Never overwrite existing files; skip and report them. Create `{{FEATURES_DIR}}` if missing.

## 5. Validate
- Parse the frontmatter (text between the first two `---` lines) of each rendered agent with a real YAML parser, e.g. `python -c "import sys,yaml; yaml.safe_load(open(sys.argv[1]).read().split('---')[1])" FILE`. All four must parse and have `name`, `description`, `model`, `tools`.
- `grep -rn '{{' <target>/.claude/agents <target>/docs <target>/CLAUDE.md` must find no unrendered placeholder from these templates.
- Report the files created/changed/skipped.

## 6. Finish
Tell the user to restart the Claude Code session so the `agent` setting and the new subagents load.

## Update
Re-run steps 1-5 with the same answers (ask again only if the user wants changes). Show the diff of each agent file against the installed one and ask before overwriting local edits.

## Uninstall
With the user's consent: delete `.claude/agents/sdd-*.md`; remove the `"agent": "sdd-orchestrator"` key from `.claude/settings.json` (keep the rest); remove the "Multi-agent SDD orchestration" section from `CLAUDE.md`. Leave `docs/` and feature documents in place unless the user asks otherwise. Tell the user to restart the session.
