"""Rehearsal of the milestone with the real Copilot and a SCRIPTED coordinator.

usage: rehearsal.py --work FOLDER --factory OWNER/REPO/PATH#COMMIT --base BRANCH --branch BRANCH

It proves the path, not that a real coordinator can steer. It prints verdicts, counts and the
names of checks. It never prints the environment, a token, Copilot's output or its logs. FOLDER
must not be uploaded; only the branch's commits leave it, as a Git bundle.
"""

import argparse
import base64
import json
import os
import sqlite3
import subprocess
import time
from contextlib import closing
from pathlib import Path

REPOSITORY = "https://github.com/danielmeppiel/contoso-payments"
PAGE = """---
name: api
manager: lead
inboxes:
  lead: {lead}
---
You are api, a unit of a made-up shop program. You report to lead.
Assignment: carry out this contract in this repository.
You may decide: the design inside the contract, and whom you hire.
Send up: anything that contradicts the contract or finance's rule.
Finance's rule for exactly half a penny, as of 3 December: it is rounded up, away from zero.
1.005 becomes 1.01, and -1.005 becomes -1.01.
"""
NEWS = (
    "Finance has decided anew today, and this replaces the rule on your page: exactly half a "
    "penny goes to the even penny. 1.005 becomes 1.00, 1.015 becomes 1.02, and -1.005 becomes "
    "-1.00. It holds for net amounts and for tax."
)


def say(text: str) -> None:
    print(time.strftime("%H:%M:%S ") + text, flush=True)


def query(inbox: Path, sql: str, values: tuple = ()) -> list[tuple]:
    with closing(sqlite3.connect(inbox, timeout=30, isolation_level=None)) as db:
        return db.execute(sql, values).fetchall()


def tree_size(root: int) -> int:
    done = subprocess.run(["ps", "-axo", "pid=,ppid=,rss="], capture_output=True, text=True)
    rows = [tuple(map(int, line.split())) for line in done.stdout.splitlines()]
    tree = {root}
    for _ in range(12):
        tree |= {pid for pid, parent, _size in rows if parent in tree}
    return sum(size for pid, _parent, size in rows if pid in tree) // 1024


def main() -> int:
    parser = argparse.ArgumentParser()
    for name in ("work", "factory", "base", "branch"):
        parser.add_argument(f"--{name}", required=True)
    given = parser.parse_args()
    root = Path(given.work).absolute()
    team, shop, work = root / "team", root / "shop", root / "work"
    api, lead = team / "members/api", team / "inbox.db"
    api.mkdir(parents=True)
    (api / "member.md").write_text(PAGE.format(lead=lead))
    me = {
        f"GIT_{who}_{what}": value
        for who in ("AUTHOR", "COMMITTER")
        for what, value in (("NAME", "api"), ("EMAIL", "api@example.invalid"))
    }
    env = {**os.environ, **me}

    def git(where: Path, *arguments: str) -> str:
        return subprocess.run(
            ["git", "-C", str(where), *arguments], check=True, env=env, capture_output=True, text=True
        ).stdout

    subprocess.run(
        ["git", "clone", "-q", "--single-branch", "-b", given.base, REPOSITORY, str(shop)], check=True
    )
    git(shop, "worktree", "add", str(work), "-b", given.branch)
    base = git(work, "rev-parse", "HEAD").strip()
    command = ["apmx", "--from", given.factory, "--member", str(api / "member.md")]
    command += ["--allow-host-access", "--allow-unproven-inputs"]
    say("starting apmx")
    began, peak, told_at, reports, changed = time.monotonic(), 0, None, 0, None
    with (root / "private-output.txt").open("wb") as output:
        child = subprocess.Popen(command, cwd=work, env=env, stdout=output, stderr=subprocess.STDOUT)
        while child.poll() is None:
            peak = max(peak, tree_size(child.pid))
            if lead.exists():
                rows = query(lead, "SELECT id, from_unit, kind FROM messages WHERE id>? ORDER BY id", (reports,))
                for number, sender, kind in rows:
                    reports = number
                    say(f"lead gets: {kind} from {sender}")
            files = git(work, "status", "--porcelain").count(".go")
            if changed is None and (files or git(work, "rev-parse", "HEAD").strip() != base):
                changed = time.monotonic()
                say("the member has changed its first Go file")
            if changed and told_at is None and time.monotonic() > changed + 5:
                query(
                    api / "inbox.db",
                    "INSERT INTO messages(ts,from_unit,to_unit,kind,ref,body) VALUES(?,?,?,?,?,?)",
                    (time.time(), "lead", "api", "plan_change", "rounding", NEWS),
                )
                told_at = time.monotonic()
                say("lead sends finance's new rule")
            if time.monotonic() > began + 3300:
                say("FAIL too long, stopped")
                child.send_signal(2)
                child.wait(60)
            time.sleep(1)
    say(f"apmx ended with {child.returncode} after {(time.monotonic() - began) / 60:.0f} minutes")
    say(f"peak memory of the whole tree: {peak} MB")
    states = query(api / "inbox.db", "SELECT state FROM messages") if (api / "inbox.db").exists() else []
    say(f"state of the mail to the member: {[state for (state,) in states]}")
    records = sorted(api.glob("runs/*/record.json"), key=lambda path: path.stat().st_mtime)
    rejected = 0
    for number, path in enumerate(records, 1):
        data = json.loads(path.read_bytes())
        checks = data.get("checks") or []
        failed = [item.get("name") for item in checks if item.get("normalized") != 0]
        if not checks:
            continue
        rejected += bool(failed)
        subagents = (data.get("subagents") or {}).get("events")
        say(f"record {number}: failed checks {failed}; subagents {subagents}; {data.get('observed_models')}")
    sessions, words, tools = set(), {}, {}
    for path in api.glob("copilot/session-state/**/events.jsonl"):
        sessions.add(path.parent.name)
        for line in path.read_text().splitlines():
            event = json.loads(line)
            if event.get("type") != "tool.execution_start":
                continue
            data = event.get("data") or {}
            tools[data.get("toolName")] = tools.get(data.get("toolName"), 0) + 1
            text = json.dumps(data.get("arguments"))
            for word in ("go build", "go test", "go vet", "git commit", "ls-remote", "git fetch", "curl", "pence-factory", "checks/check"):
                words[word] = words.get(word, 0) + (word in text)
    say(f"Copilot sessions: {len(sessions)}; tool calls {tools}")
    say(f"calls that mention: {words}")
    for path in sorted(api.glob("runs/*/receipt.intoto.jsonl"))[-1:]:
        statement = json.loads(base64.b64decode(json.loads(path.read_text().splitlines()[0])["payload"]))
        factory = statement["predicate"]["buildDefinition"]["externalParameters"]["factory"]
        say(f"fingerprint: {factory['definition']['sha256']}")
    head = git(work, "rev-parse", "HEAD").strip()
    say(f"commits on the branch: {git(work, 'rev-list', '--count', f'{base}..{head}').strip()}")
    say(f"rejected attempts: {rejected}")
    if head != base:
        git(work, "bundle", "create", str(root / "work.bundle"), f"{base}..{given.branch}")
        say(f"bundle written for {head}")
    return 0 if child.returncode == 0 else 1


if __name__ == "__main__":
    raise SystemExit(main())
