"""Rehearsal of the milestone with the real Copilot and a SCRIPTED coordinator.

usage: rehearsal.py --run FOLDER    (made by prepare.sh; start-member.sh starts the member)

It proves the path, not that a real coordinator can steer. It prints verdicts, counts and the
names of checks. It never prints the environment, a token, Copilot's output or its logs. FOLDER
must not be uploaded; only the branch's commits leave it, as a Git bundle.
"""

import argparse
import base64
import json
import os
import signal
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
    parser.add_argument("--run", required=True)
    root = Path(parser.parse_args().run).resolve()
    team, work = root / "team", root / "work"
    api, lead = team / "members/api", team / "inbox.db"
    (api / "member.md").write_text(PAGE.format(lead=lead))

    def git(where: Path, *arguments: str) -> str:
        return subprocess.run(
            ["git", "-C", str(where), *arguments], check=True, capture_output=True, text=True
        ).stdout

    base = git(work, "rev-parse", "HEAD").strip()
    say("starting apmx")
    began, peak, told_at, reports, changed = time.monotonic(), 0, None, 0, None
    done = subprocess.run(["bash", str(root / "start-member.sh"), str(root)], capture_output=True, text=True)
    say(done.stdout.strip().split(". Output")[0] + done.stderr.strip())
    if done.returncode:
        return 1
    say(f"the token file is gone: {not (Path.home() / '.apmx-run-token').exists()}")
    member = int((root / "member.pid").read_text())

    def alive() -> bool:
        state = subprocess.run(["ps", "-o", "state=", "-p", str(member)], capture_output=True, text=True)
        return bool(state.stdout.strip()) and not state.stdout.strip().startswith("Z")

    while alive():
        peak = max(peak, tree_size(member))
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
            os.killpg(member, signal.SIGINT)
            break
        time.sleep(1)
    ended = [body for (body,) in query(lead, "SELECT body FROM messages WHERE from_unit='apmx:api' ORDER BY id")]
    good = bool(ended) and ended[-1].startswith("done.")
    say(f"apmx's last report: {ended[-1].split(chr(10))[0].split(':')[0] if ended else 'none'}")
    say(f"it took {(time.monotonic() - began) / 60:.0f} minutes")
    say(f"peak memory of the whole tree: {peak} MB")
    states = query(api / "inbox.db", "SELECT state FROM messages") if (api / "inbox.db").exists() else []
    say(f"state of the mail to the member: {[state for (state,) in states]}")
    records = sorted(api.glob("base/.apm/runs/*/record.json"), key=lambda path: path.stat().st_mtime)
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
    say("timeline of Copilot's session (UTC, only kinds and tool names):")
    for path in api.glob("copilot/session-state/*/events.jsonl"):
        last, count = None, 0
        for line in [*path.read_text().splitlines(), "{}"]:
            event = json.loads(line)
            data = event.get("data") or {}
            kind = event.get("type", "")
            what = None
            if kind == "tool.execution_start":
                what = f"{'helper' if event.get('agentId') else 'member'} {data.get('toolName')}"
            elif kind in ("user.message", "assistant.turn_end", "subagent.started", "subagent.completed", "subagent.failed", "session.resume", "session.start", "session.compaction_complete", "session.error", "abort"):
                what = kind
            elif kind:
                continue
            if last and what == last[1]:
                count += 1
                continue
            if last:
                say(f"  {last[0]} {last[1]}{f' x{count}' if count > 1 else ''}")
            last, count = (str(event.get("timestamp"))[11:19], what), 1
    for inbox in (lead, api / "inbox.db"):
        for sender, kind, moment in query(inbox, "SELECT from_unit, kind, ts FROM messages ORDER BY id"):
            say(f"  mail {time.strftime('%H:%M:%S', time.gmtime(moment))} {sender} {kind}")
    # Copilot's session record must be complete, or a search in it proves nothing.
    posted = len(query(lead, "SELECT id FROM messages WHERE from_unit='api'"))
    started = sum(
        path.read_text(errors="replace").count("Tool started")
        for path in api.glob("base/.apm/runs/*/transcript.log")
    )
    recorded = posts = 0
    for path in api.glob("copilot/session-state/*/events.jsonl"):
        for line in path.read_text().splitlines():
            event = json.loads(line)
            if event.get("type") == "tool.execution_start" and not event.get("agentId"):
                recorded += 1
                posts += "post" in str((event.get("data") or {}).get("toolName"))
    say(f"record: {posts} of {posted} messages; {recorded} main calls, APMX saw {started} start")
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
    for path in sorted(api.glob("base/.apm/*/*/receipt.intoto.jsonl"))[-1:]:
        statement = json.loads(base64.b64decode(json.loads(path.read_text().splitlines()[0])["payload"]))
        factory = statement["predicate"]["buildDefinition"]["externalParameters"]["factory"]
        say(f"fingerprint: {factory['definition']['sha256']}")
    head = git(work, "rev-parse", "HEAD").strip()
    say(f"commits on the branch: {git(work, 'rev-list', '--count', f'{base}..{head}').strip()}")
    say(f"rejected attempts: {rejected}")
    if head != base:
        git(work, "bundle", "create", str(root / "work.bundle"), f"{base}..milestone/api")
        say(f"bundle written for {head}")
    return 0 if good else 1


if __name__ == "__main__":
    raise SystemExit(main())
