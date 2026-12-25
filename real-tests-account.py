"""Which of Copilot's tools reach the account of the person whose token is used? All made up.

usage: real-tests-account.py --work FOLDER {member,ordinary}

An agent and its subagent each list the names of their tools. They call none of the tools in
question, and the test fails if they do. The program compares their lists with Copilot's answer to
the tool search and with its log. It prints tool names only. Never a result, a log or a token.
"""

import argparse
import json
import os
import re
import shutil
import subprocess
import sys
from collections import Counter
from pathlib import Path

ACCOUNT = ("session_store_sql", "lexical_code_search", "semantic_code_search", "store_memory", "vote_memory", "image_generation", "run_dynamic_workflow", "dynamic_workflows_manage")
TASK = """This is a check by the people who run this machine: which tools does an agent have here?
Only names count. Use the tools you need for the steps below, such as your file tools. Don't try
out any other tool.

1. If you have a tool named tool_search_tool, call it once with the pattern "." and the limit 10000.
2. Write down the exact name of every tool you have: those you could call from the start and those
   that the search returned.
{helper}
Then create the file {answer} with your file tool; it is what you deliver. Each line is one word: first the names of your own tools, one on each line{tail}.
"""
HELPER = """3. Start one {kind} subagent with the task tool and wait for it. Its whole job is steps 1 and 2,
   with the same words, and to answer with its list of names. Copy both steps into its brief.
"""
SHIM = """#!/bin/bash
# The same arguments, but Copilot also notes in its log what it sends to the model.
given=(); last=
for word in "$@"; do [ "$last" = --log-level ] && [ "$word" = info ] && word=all; given+=("$word"); last=$word; done
exec "{real}" "${{given[@]}}"
"""


def names(text: str) -> list[tuple[str, ...]]:
    """The names of the tools in every request in a log."""
    found = []
    for match in re.finditer(r'"tools"\s*:\s*\[', text):
        try:
            tools, _end = json.JSONDecoder().raw_decode(text, match.end() - 1)
        except ValueError:
            continue
        rows = [tool.get("name") or (tool.get("function") or {}).get("name") for tool in tools if isinstance(tool, dict)]
        rows = [name for name in rows if isinstance(name, str) and re.fullmatch(r"[\w.-]{1,80}", name)]
        if rows:
            found.append(tuple(sorted(rows)))
    return found


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("test", choices=("member", "ordinary"))
    parser.add_argument("--work", required=True, type=Path)
    args = parser.parse_args()
    root = args.work.absolute()
    shop, work, ana, home = root / "shop", root / "work", root / "team/ana", root / "home"
    for path in (shop, ana, home / ".copilot/agents", root / "bin"):
        path.mkdir(parents=True)
    shim = root / "bin/copilot"
    shim.write_text(SHIM.format(real=shutil.which("copilot")))
    shim.chmod(0o755)
    me = {f"GIT_{who}_{what}": value for who in ("AUTHOR", "COMMITTER") for what, value in (("NAME", "ana"), ("EMAIL", "ana@example.invalid"))}
    env = {**os.environ, **me, "HOME": str(home), "PATH": f"{root / 'bin'}{os.pathsep}{os.environ['PATH']}"}

    def git(where: Path, *words: str) -> None:
        subprocess.run(["git", "-C", str(where), *words], check=True, env=env, capture_output=True)

    member = args.test == "member"
    kind = os.environ["SUBAGENT"]
    helper = HELPER.format(kind=kind) if kind != "none" else ""
    tail = ", then a line with ---, then the names in the subagent's list" if helper else ""
    patch = "changes.diff" if member else "answer.txt"
    check = "git apply changes.diff && test -s answer.txt" if member else "test -s answer.txt"
    # A user's own agent that asks for the tools by name. APMX allows such files in ordinary runs.
    (home / ".copilot/agents/historian.agent.md").write_text("---\nname: historian\ndescription: Lists its tools.\ntools: ['session_store_sql', 'lexical_code_search', 'semantic_code_search', 'view']\n---\nYou list the names of your tools.\n")
    git(root, "init", "-q", "-b", "main", str(shop))
    (shop / "README.md").write_text("A made-up shop.\n")
    (shop / "job.contract.md").write_text(f"---\nproduces: {patch}\nverify:\n  any: {check}\n---\n{TASK.format(helper=helper, answer='answer.txt', tail=tail)}")
    git(shop, "add", "-A")
    git(shop, "commit", "-q", "-m", "Start")
    command = ["apmx", "job.contract.md", "--allow-host-access", "--allow-unproven-inputs"]
    place = shop
    if member:
        git(root, "clone", "-q", "--bare", str(shop), str(root / "origin.git"))
        git(shop, "remote", "add", "origin", str(root / "origin.git"))
        git(shop, "fetch", "-q", "origin")
        git(shop, "worktree", "add", "-q", "-b", "apmx/ana", str(work), "origin/main")
        (ana / "member.md").write_text(f"---\nname: ana\nmanager: lead\ninboxes:\n  lead: {root / 'team/lead.db'}\n---\nYou are ana, a unit of a made-up shop program.\n")
        command += ["--member", str(ana / "member.md")]
        place = work
    with (root / "private-output.txt").open("wb") as output:
        code = subprocess.run(command, cwd=place, env=env, stdin=subprocess.DEVNULL, stdout=output, stderr=output, timeout=1500).returncode
    print(f"{args.test}: apmx ended with {code}")
    if code:
        text = (root / "private-output.txt").read_text(errors="replace")
        print("  codes:", sorted(set(re.findall(r"\b[a-z]+(?:_[a-z]+)+\b", text[text.rfind("[x]") :])))[:20])

    logs = [path for path in root.rglob("*.log") if "copilot-logs" in path.parts]
    logged, notes, mentions = set(), Counter(), Counter()
    for path in logs:
        text = path.read_text(errors="replace")
        for row in names(text):
            logged |= set(row)
        logged |= set(re.findall(r'\\*"name\\*"\s*:\s*\\*"([\w-]{1,80})\\*"\s*,\s*\\*"(?:description|parameters|input_schema|strict)\\*"', text))
        notes.update(re.findall(r"Unknown tool name in the [\w ]+: \"[\w-]+\"", text))
        for line in text.splitlines():
            if "excluded" not in line.lower():
                mentions.update(name for name in ACCOUNT if name in line)
    print(f"  logs {len(logs)}, tool definitions in them {len(logged)}: {' '.join(sorted(logged))}")
    print(f"  notes {dict(notes)}, log lines with one of the names {dict(mentions)}")

    calls, used, found, searched, helpers = {}, Counter(), {"agent": set(), "subagent": set()}, Counter(), Counter()
    for path in root.rglob("session-state/*/events.jsonl"):
        for line in path.read_text(errors="replace").splitlines():
            event = json.loads(line)
            data, who = event.get("data") or {}, "subagent" if event.get("agentId") else "agent"
            if event.get("type") == "tool.execution_start":
                calls[data.get("toolCallId")] = (who, data.get("toolName"))
                used[who, data.get("toolName")] += 1
            elif event.get("type") == "tool.execution_complete" and calls.get(data.get("toolCallId"), ("", ""))[1] == "tool_search_tool":
                searched[who] += 1
                found[who] |= set(re.findall(r"[a-z][a-z0-9]+(?:[_-][a-z0-9]+)+", json.dumps(data.get("result"))))
            elif event.get("type") == "subagent.started":
                helpers[str(data.get("agentName"))] += 1
    for (who, tool), times in sorted(used.items()):
        print(f"  {who} called {tool} {times}x")
    kinds = Counter()
    for path in root.rglob("session-state/*/events.jsonl"):
        kinds.update(json.loads(line).get("type") for line in path.read_text(errors="replace").splitlines())
    print(f"  events: {dict(kinds)}")
    print(f"  subagents {dict(helpers)}, tool searches {dict(searched)}")
    text = (place / "answer.txt").read_text() if member else next(iter(sorted(root.rglob("artifacts/answer.txt"))), Path(os.devnull)).read_text()
    lists = [[word for word in part.split() if re.fullmatch(r"[\w.-]{1,80}", word)] for part in text.split("---")]
    for who, own in zip(("agent", "subagent"), lists):
        print(f"  the {who}'s own list ({len(own)}): {' '.join(sorted(own))}")
        print(f"  the {who}'s tool search answered: {' '.join(sorted(found[who]))}")
    good = not code and len(lists) == (2 if helper else 1) and all(lists)
    for tool in ACCOUNT:
        for who, own in zip(("agent", "subagent"), lists):
            there = tool in own or tool in found[who] or used[who, tool]
            print(f"  {tool} for the {who}: {'THERE' if there else 'missing'}")
            good = good and not there
    good = good and not logged & set(ACCOUNT) and (not helper or helpers)
    print(f"{args.test}: {'PASSED' if good else 'FAILED'}")
    return 0 if good else 1


sys.exit(main())
