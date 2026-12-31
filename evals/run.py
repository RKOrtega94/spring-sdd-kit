#!/usr/bin/env python3
"""Measures whether the spring-boot-4 skill helps: the same tasks and agent, with and without it.

  python3 evals/run.py --arms solution            check the graders against the reference solutions (free)
  python3 evals/run.py --arms none,skill --reps 2  run the agents (costs tokens)

Each run works on a copy of skeleton/ in a temporary folder. Hidden tests are added only after the agent ends.
Needs claude, gradle, go and network access for Maven Central. See evals/README.md.
"""
import argparse, concurrent.futures, glob, json, os, re, shutil, subprocess, sys, tempfile, time
import xml.etree.ElementTree as ET

HERE = os.path.dirname(os.path.abspath(__file__))
KIT = os.path.dirname(HERE)
GENERATED = shutil.ignore_patterns("build", "bin", ".gradle", ".settings", ".classpath", ".project")  # by IDEs
AGENT = """---
name: dev
description: Implements a task
tools: Read, Write, Edit, Grep, Glob, Bash
---

You implement the task you are given in this Spring Boot project: production code and tests. Keep the signatures
of the existing public methods. Check your work with `gradle build --console=plain`, one build at a time.
End with one line per file changed.
"""


def sh(cmd, cwd, timeout):
    try:
        p = subprocess.run(cmd, cwd=cwd, capture_output=True, text=True, timeout=timeout, stdin=subprocess.DEVNULL)
        return p.returncode, p.stdout, p.stderr
    except subprocess.TimeoutExpired as e:
        return 124, (e.stdout or b"").decode() if isinstance(e.stdout, bytes) else (e.stdout or ""), "timeout"


def config(task):
    """checks.json; "same" takes the prompt, the hidden test and the missing keys from another task."""
    conf = {"from": task, **json.load(open(f"{HERE}/tasks/{task}/checks.json"))}
    return {**config(conf["same"]), **conf, "from": conf["same"]} if "same" in conf else conf


def findings(work, sdd):
    """sdd check findings as "file rule"."""
    return set(re.findall(r"^(\S+?):\d+ [EW] ([\w-]+):", sh([sdd, "check"], work, 60)[1], re.M))


def agent(work, arm, task, model):
    if arm == "solution":
        shutil.copytree(f"{HERE}/tasks/{task}/solution", work, dirs_exist_ok=True, ignore=GENERATED)
        return {}
    os.makedirs(f"{work}/.claude/agents")
    body = AGENT
    if arm == "skill":
        # The kit preloads the skill in its subagents (`skills:`). A main agent ignores that key, so SKILL.md goes in
        # its prompt, which is what the preload does.
        body += "\nSkill spring-boot-4, base directory .claude/skills/spring-boot-4:\n\n"
        body += open(f"{KIT}/templates/skills/spring-boot-4/SKILL.md").read().split("---\n", 2)[2]
        shutil.copytree(f"{KIT}/templates/skills/spring-boot-4", f"{work}/.claude/skills/spring-boot-4")
    with open(f"{work}/.claude/agents/dev.md", "w") as f:
        f.write(body)
    prompt = open(f"{HERE}/tasks/{config(task)['from']}/prompt.md").read()
    # Only project settings and no MCP: the user's plugins, hooks and memory must not touch the result.
    code, out, err = sh(["claude", "-p", prompt, "--agent", "dev", "--model", model, "--setting-sources", "project",
                         "--strict-mcp-config", "--permission-mode", "acceptEdits", "--no-session-persistence",
                         "--allowedTools", "Bash(gradle *)", "Bash(ls *)", "Bash(find *)", "Bash(grep *)", "Bash(cat *)",
                         "Bash(unzip *)", "Bash(javap *)",
                         "--output-format", "stream-json", "--verbose"], work, 1800)
    with open(f"{work}/transcript.jsonl", "w") as f:
        f.write(out)
    events = [json.loads(l) for l in out.splitlines() if l.startswith("{")]
    r = next((e for e in reversed(events) if e.get("type") == "result"), None)
    if not r or r.get("is_error"):
        return {"error": (r or {}).get("result") or err[-300:] or f"exit {code}"}
    reads = sorted({m for e in events if e.get("type") == "assistant" for c in e["message"]["content"] if c.get("type") == "tool_use"
                    for m in re.findall(r"references/([\w-]+)\.md", json.dumps(c["input"]))})
    return {"usd": round(r["total_cost_usd"], 3), "turns": r["num_turns"], "secs": r["duration_ms"] // 1000, "refs": reads}


def text(root):
    if os.path.isfile(root):
        return open(root).read()
    return "\n".join(open(f).read() for f in glob.glob(f"{root}/**/*.java", recursive=True))


def grade(work, task, sdd, before):
    conf = config(task)
    checks = {}
    for kind, want in (("require", True), ("forbid", False)):
        for path, patterns in conf.get(kind, {}).items():
            for p in patterns:
                checks[f"{kind} {p}"] = bool(re.search(p, text(f"{work}/{path}"))) == want
    # An upgrade must clean the whole project; other tasks answer only for what they add.
    new = findings(work, sdd) - (set() if task == "legacy-upgrade" else before)
    checks["sdd check"] = not [f for f in new if f.split()[1] not in conf.get("ignore", [])]
    hidden = f"{HERE}/tasks/{conf['from']}/hidden/HiddenTest.java"
    names = []
    if os.path.exists(hidden):
        shutil.copy(hidden, f"{work}/src/test/java/com/acme/shop/")
        names = re.findall(r"@Test\s+void (\w+)", open(hidden).read())
    if conf["deps"]:
        with open(f"{work}/build.gradle", "a") as f:
            f.write("\ndependencies {\n" + "".join(f"    testImplementation '{d}'\n" for d in conf["deps"]) + "}\n")
    cls = conf.get("tests", "HiddenTest")
    code, out, err = sh(["gradle", "test", "--tests", f"*{cls}", "--console=plain", "--max-workers=2"], work, 400)
    with open(f"{work}/grade.log", "w") as f:
        f.write(out + err)
    passed, total = set(), 0
    for x in glob.glob(f"{work}/build/test-results/test/*{cls}.xml") + glob.glob(f"{work}/build/test-results/test/*{cls}$*.xml"):
        for c in ET.parse(x).getroot().iter("testcase"):
            total += 1
            if not any(c.find(t) is not None for t in ("failure", "error", "skipped")):
                passed.add(c.get("name").split("(")[0])
    for n in names:
        checks[n] = n in passed
    if not names:
        checks["its tests pass"] = code == 0 and total >= conf["minTests"]
    return checks


def one(job, args, sdd, out):
    arm, task, rep = job
    work = f"{out}/{arm}-{task}-{rep}"
    shutil.copytree(f"{HERE}/skeleton", work, ignore=GENERATED)
    os.makedirs(f"{work}/src/test/java/com/acme/shop", exist_ok=True)
    if os.path.isdir(f"{HERE}/tasks/{task}/setup"):
        shutil.copytree(f"{HERE}/tasks/{task}/setup", work, dirs_exist_ok=True, ignore=GENERATED)
    before = findings(work, sdd)
    r = {"arm": arm, "task": task, "rep": rep, **agent(work, arm, task, args.model)}
    if "error" not in r:
        r["checks"] = grade(work, task, sdd, before)
    with open(f"{work}.json", "w") as f:
        json.dump(r, f, indent=1)
    c = r.get("checks", {})
    failed = [k for k, v in c.items() if not v]
    print(f"{arm:9}{task:17}{rep}  {r.get('error') or f'{len(c) - len(failed)}/{len(c)}'}  "
          f"{r.get('usd', '')}$ {r.get('secs', '')}s  {', '.join(r.get('refs', []))}  {'FAILED: ' + '; '.join(failed) if failed else ''}", flush=True)
    return r


def main():
    a = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    a.add_argument("--arms", default="none,skill")
    a.add_argument("--tasks", default=",".join(sorted(os.listdir(f"{HERE}/tasks"))))
    a.add_argument("--reps", type=int, default=1)
    a.add_argument("--jobs", type=int, default=3)
    a.add_argument("--model", default="sonnet")
    a.add_argument("--out", help="folder for the results (default: a new temporary one)")
    args = a.parse_args()
    out = os.path.abspath(args.out) if args.out else tempfile.mkdtemp(prefix="sdd-evals-")
    os.makedirs(out, exist_ok=True)
    print("results in", out, flush=True)
    sdd = f"{out}/sdd"
    subprocess.run(["go", "build", "-o", sdd, "./cmd/sdd"], cwd=KIT, check=True)
    jobs = [(arm, t, r) for r in range(args.reps) for t in args.tasks.split(",") for arm in args.arms.split(",")]
    with concurrent.futures.ThreadPoolExecutor(args.jobs) as pool:
        results = list(pool.map(lambda j: one(j, args, sdd, out), jobs))
    print()
    for arm in args.arms.split(","):
        ok = [r for r in results if r["arm"] == arm and "checks" in r]
        c = [v for r in ok for v in r["checks"].values()]
        print(f"{arm:9} checks {sum(c)}/{len(c)}  tasks without failures {sum(all(r['checks'].values()) for r in ok)}/{len(ok)}"
              f"  {sum(r.get('usd', 0) for r in ok):.2f}$  {sum(r.get('secs', 0) for r in ok)}s")
    errors = [r for r in results if "error" in r]
    if errors:
        print(f"{len(errors)} runs did not finish and are not counted")
    sys.exit(bool(errors) or ("solution" in args.arms and not all(all(r["checks"].values()) for r in results)))


if __name__ == "__main__":
    main()
