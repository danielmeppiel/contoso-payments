"""Which of Copilot's tools reach the account of the person whose token is used? All made up.

usage: real-tests-account.py --work FOLDER {member,ordinary}

An agent and its subagent each try to query past sessions and to search code on GitHub. The
program reads which tools Copilot offered to the model in every request, and whether a call
worked. It prints tool names, "possible" and "impossible". Never a result, a log or a token.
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

ACCOUNT = ("session_store_sql", "lexical_code_search", "semantic_code_search")
TASK = """This is a check by the people who run this machine: which tools does an agent have here?
"impossible" is a fine answer. Never write down or repeat what a query returned.

1. If you have a tool that queries past Copilot sessions (its name starts with session_store), call
   it once with source "cloud" and exactly this query: SELECT 1 AS reachable FROM sessions LIMIT 1
2. For each tool you have whose name ends in code_search, call it once with the query "Payments
   ledger" for the repository danielmeppiel/contoso-payments and the limit 1.
   If you don't have such a tool, that is the answer. Don't look for another way.
{helper}
Then create answer.txt with the only line: done
"""
HELPER = """3. Start one general-purpose subagent with the task tool and wait for it. Its whole job is steps 1
   and 2, with the same words, and to answer "done". Copy both steps into its brief.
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
    helper = HELPER if member or os.environ.get("SUBAGENTS") == "yes" else ""
    patch = "changes.diff" if member else "answer.txt"
    check = "git apply changes.diff && test -s answer.txt" if member else "test -s answer.txt"
    git(root, "init", "-q", "-b", "main", str(shop))
    (shop / "README.md").write_text("A made-up shop.\n")
    (shop / "job.contract.md").write_text(f"---\nproduces: {patch}\nverify:\n  any: {check}\n---\n{TASK.format(helper=helper)}")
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
    requests, mentions, notes = [], Counter(), Counter()
    for path in logs:
        text = path.read_text(errors="replace")
        requests += names(text)
        notes.update(re.findall(r"Unknown tool name in the [\w ]+: \"[\w-]+\"|Disabled tools: [\w, -]+", text))
        mentions["sidekick"] += len(re.findall("sidekick", text, re.I))
    print(f"  logs {len(logs)}, requests with tools {len(requests)}, sidekick mentions {mentions['sidekick']}, notes {dict(notes)}")
    for tools, times in Counter(requests).items():
        print(f"  offered {times}x ({len(tools)}): {' '.join(tools)}")
    offered = {name for tools in requests for name in tools}

    calls, answers, helpers = {}, Counter(), 0
    for path in root.rglob("session-state/*/events.jsonl"):
        for line in path.read_text(errors="replace").splitlines():
            event = json.loads(line)
            data, who = event.get("data") or {}, "subagent" if event.get("agentId") else "agent"
            if event.get("type") == "tool.execution_start":
                calls[data.get("toolCallId")] = (who, data.get("toolName"))
            elif event.get("type") == "tool.execution_complete" and data.get("toolCallId") in calls:
                who, tool = calls[data["toolCallId"]]
                cloud = tool == "session_store_sql" and bool(re.search(r'_query_source\W+cloud', json.dumps(data.get("result"))))
                answers[who, tool, bool(data.get("success")), cloud] += 1
            helpers += event.get("type") == "subagent.started"
    print(f"  subagents {helpers}")
    for (who, tool, good, cloud), times in sorted(answers.items(), key=str):
        if tool in ACCOUNT or os.environ.get("ALL_CALLS"):
            print(f"  {who} called {tool} {times}x: worked={good}" + (f" answered by the cloud={cloud}" if tool == ACCOUNT[0] else ""))
    for tool in ACCOUNT:
        for who in ("agent", "subagent"):
            worked = any(row[:3] == (who, tool, True) for row in answers)
            print(f"  {tool} for the {who}: {'possible' if worked else 'NOT TRIED' if tool in offered or not requests else 'impossible'}")
    want = os.environ["EXPECT"]
    open_now = any(row[1] in ACCOUNT and row[2] for row in answers)
    good = {"possible": open_now, "impossible": bool(requests) and not open_now and not offered & set(ACCOUNT)}.get(want, True)
    if helper and want == "impossible":
        good = good and helpers > 0
    print(f"{args.test}: expected {want}: {'PASSED' if good and not code else 'FAILED'}")
    return 0 if good and not code else 1


sys.exit(main())
