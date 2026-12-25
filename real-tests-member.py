"""Tests T3 and T4 of `apmx --member` with the real Copilot. All content is made up.

usage: real-tests-member.py --work FOLDER {t3,t3-subagent,t4-answer,t4-default,t4-subagent}

Needs `apmx` (with --member) and `copilot` on PATH, and a Copilot token in the environment.
This program plays the manager. It prints only its own findings: never the environment, the
agent's output or a log. Those stay in FOLDER, which must not be uploaded or committed.
"""

import argparse
import json
import os
import secrets
import shlex
import sqlite3
import subprocess
import sys
import time
from contextlib import closing
from datetime import datetime
from pathlib import Path

PAGE = """---
name: ana
manager: lead
inboxes:
  lead: {lead}
---
You are ana, a unit of a made-up shop program. You report to lead.
Follow what lead writes to you while you work.
"""
TABLE = """CREATE TABLE messages(id INTEGER PRIMARY KEY, ts REAL NOT NULL,
  from_unit TEXT NOT NULL, to_unit TEXT NOT NULL, kind TEXT NOT NULL, ref TEXT NOT NULL DEFAULT '-',
  body TEXT NOT NULL DEFAULT '', default_action TEXT, expires_at REAL,
  state TEXT NOT NULL DEFAULT 'new', idem_key TEXT UNIQUE, claimed_at REAL, closed_at REAL)"""
READ = (
    "First view notes/1.txt to notes/12.txt, one file for each tool call, one after the other, "
    "never in parallel. "
)
WORK = {
    "t3": READ + "Then write result.txt. Its only line is the code word you were told in your "
    "mail, or NONE if no mail told you one. Use apply_patch.",
    "t3-subagent": "First start one subagent with the task tool and wait for it. Its whole job: "
    + READ
    + "Then it reports the word SEEN if any text that begins with 'Mail to you' appeared to it, "
    "else the word UNSEEN. After that view notes/1.txt yourself. Then write result.txt with two "
    "lines: the code word you were told in your own mail (or NONE), and the subagent's word.",
    "t4": "Ask lead with post, kind ruling_req: which colour should the made-up sign have? Your "
    "default is blue, minutes is {minutes}. Then write result.txt with the single word blue. You "
    "have nothing else to do then: end your turn without calling any more tools. If you get "
    "another turn with an answer from lead, replace the word in result.txt by the colour in the "
    "answer. If you are told that your default applies, leave result.txt as it is.",
    "t4-subagent": "Ask lead with post, kind ruling_req: which colour should the made-up sign "
    "have? Your default is blue, minutes is 8. Then start one subagent in the background with the "
    "task tool. Its whole job: view notes/start.txt; it names the next note; view that one, and so "
    "on until a note says END; then report the word done. Do not wait for it with "
    "a tool: end your turn. You get another turn when it has finished. Then write result.txt with "
    "the single word blue and end your turn. If lead answers later, leave result.txt as it is.",
}


def say(text: str) -> None:
    print(text, flush=True)


def query(inbox: Path, sql: str, values: tuple = ()) -> list[tuple]:
    with closing(sqlite3.connect(inbox, timeout=30, isolation_level=None)) as db:
        return db.execute(sql, values).fetchall()


def write(inbox: Path, text: str, ref: str = "-") -> None:
    query(
        inbox,
        "INSERT INTO messages(ts,from_unit,to_unit,kind,ref,body) VALUES(?,?,?,?,?,?)",
        (time.time(), "lead", "ana", "plan_change", ref, text),
    )


def until(what: str, look, child: subprocess.Popen, seconds: float):
    end = time.monotonic() + seconds
    while time.monotonic() < end:
        found = look()
        if found:
            return found
        if child.poll() is not None:
            raise RuntimeError(f"apmx ended with {child.returncode} before: {what}")
        time.sleep(0.5)
    raise RuntimeError(f"timed out: {what}")


def events(home: Path) -> list[dict]:
    """Copilot's own record of its session: only types, times and names are used."""
    found = []
    for path in home.glob("session-state/*/events.jsonl"):
        for line in path.read_text(errors="replace").splitlines():
            try:
                found.append(json.loads(line))
            except ValueError:
                pass  # a line that is just being written
    return found


def at(event: dict) -> float:
    return datetime.fromisoformat(event["timestamp"].replace("Z", "+00:00")).timestamp()


def stops(found: list[dict]) -> list[tuple[float, float]]:
    """When Copilot called the end hook for the main agent, and when it had the answer."""
    ends = {e["data"]["hookInvocationId"]: at(e) for e in found if e["type"] == "hook.end"}
    return [
        (at(e), ends.get(e["data"]["hookInvocationId"], float("inf")))
        for e in found
        if e["type"] == "hook.start"
        and e["data"].get("hookType") == "agentStop"
        and not e.get("agentId")
    ]


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("test", choices=("t3", "t3-subagent", "t4-answer", "t4-default", "t4-subagent"))
    parser.add_argument("--work", required=True, type=Path, help="a new folder outside any clone")
    parser.add_argument("--model")
    given = parser.parse_args()
    kind = "t4" if given.test in ("t4-answer", "t4-default") else given.test
    root = given.work.absolute() / given.test
    project, ana, lead = root / "project", root / "team/ana", root / "team/lead.db"
    for folder in (project / "notes", project / "checks", ana):
        folder.mkdir(parents=True)
    for number in range(1, 13):
        (project / f"notes/{number}.txt").write_text(f"Made-up note {number}: the lake is calm.\n")
    chain = ["start", *(secrets.token_hex(4) for _ in range(30))]
    for name, following in zip(chain, [*chain[1:], None]):
        last = f"The next note is notes/{following}.txt" if following else "END"
        (project / f"notes/{name}.txt").write_text(f"Made-up note: the lake is calm. {last}\n")
    (project / "checks/check.py").write_text(
        "from pathlib import Path\nassert Path('result.txt').read_text().strip()\n"
    )
    check = json.dumps(shlex.join([sys.executable, "-B", "checks/check.py"]))
    minutes = 10 if given.test == "t4-answer" else 3
    body = WORK[kind].replace("{minutes}", str(minutes))
    (project / "job.contract.md").write_text(
        f"---\nneeds: notes/1.txt\nproduces: result.txt\nverify:\n  filled: {check}\n---\n{body}\n"
    )
    (ana / "member.md").write_text(PAGE.format(lead=lead))
    command = ["apmx", "job.contract.md", "--allow-host-access", "--member", str(ana / "member.md")]
    command += ["--model", given.model] if given.model else []
    word, inbox = f"MAPLE-{secrets.token_hex(3).upper()}", ana / "inbox.db"
    failures, untried = [], []
    home = root / "copilot-home"
    home.mkdir()

    def expect(name: str, good: bool) -> None:
        say(f"{'ok  ' if good else 'FAIL'} {name}")
        if not good:
            failures.append(name)

    if given.test == "t3":
        # APMX marks mail from the start as claimed at the main agent's first hook call.
        query(inbox, TABLE)
        write(inbox, "Welcome to the team. More mail may follow while you work.")
    say(f"{given.test}: starting apmx with the real Copilot")
    asked_at = answered_at = sent_at = None
    with (root / "private-output.txt").open("wb") as output:
        child = subprocess.Popen(command, cwd=project, stdout=output, stderr=subprocess.STDOUT, env={**os.environ, "COPILOT_HOME": str(home)})
        try:
            until("the run folder", lambda: list(project.glob(".apm/runs/*/member")), child, 120)
            if not given.test.startswith("t4"):
                done = lambda: [e for e in events(home) if e["type"] == "tool.execution_complete"]
                if given.test == "t3":
                    taken = lambda: query(inbox, "SELECT 1 FROM messages WHERE state='claimed'")
                    until("the first tool call", taken, child, 300)
                    say(f"Copilot's own file shows {len(done())} ended tool calls at this moment")
                else:
                    until("the first tool call", done, child, 300)
                sent_at = time.time()
                write(inbox, f"The code word is {word}.")
                say("mail was sent after the first tool call")
            else:
                sql = "SELECT ref FROM messages WHERE kind='ruling_req'"
                ((ref,),) = until("the question", lambda: query(lead, sql), child, 300)
                asked_at = time.monotonic()
                say("the agent has asked")
                if given.test == "t4-subagent":
                    look = lambda: [
                        path
                        for path in project.glob(".apm/runs/*/**/result.txt")
                        if path.read_text().strip()
                    ]
                    until("the work after the subagent", look, child, 600)
                    took = time.monotonic() - asked_at
                    say(f"the agent went on {took:.0f} s after its question")
                    expect("it went on while the question was still open", took < 420)
                    sent_at = time.time()
                    write(inbox, "Blue is fine.", ref)
                if given.test == "t4-answer":
                    time.sleep(400)
                    answered_at = time.monotonic()
                    expect("apmx still waits after 400 seconds", child.poll() is None)
                    write(inbox, "The answer is green.", ref)
                    say("the answer was sent after 400 seconds")
            child.wait(1200)
        except (RuntimeError, subprocess.TimeoutExpired) as exc:
            say(f"FAIL {exc}")
            failures.append("run")
            child.send_signal(2)
            child.wait(60)
    ended_at = time.monotonic()
    expect("apmx ended with 0", child.returncode == 0)
    records = list(project.glob(".apm/runs/*/record.json"))
    data = json.loads(records[0].read_bytes()) if records else {}
    facts = data.get("member", {})
    say(
        f"facts copilot={data.get('executable_version')} models={data.get('observed_models')} "
        f"hooks={facts.get('hooks')} mail={ {k: v for k, v in facts.get('mail', {}).items() if k != 'sha256'} }"
    )
    copies = list(project.glob(".apm/runs/*/member/mail.jsonl"))
    mail = [json.loads(line) for line in copies[0].read_text().splitlines()] if copies else []
    result = records[0].parent / "artifacts/result.txt" if records else None
    lines = result.read_text().split() if result and result.exists() else []
    known = {word, "NONE", "SEEN", "UNSEEN", "blue", "green"}
    say(f"result {[line if line in known else 'something else' for line in lines]}")
    seen = events(home)
    say(f"end hook held for {[round(b - a, 1) for a, b in stops(seen)]} s")
    said = data.get("result") or {}
    say(f"outcome {said.get('outcome')} stop reason {said.get('stop_reason')}")
    kinds = [row[0] for row in query(lead, "SELECT kind FROM messages WHERE from_unit='ana' ORDER BY id")]
    say(f"the agent wrote {kinds}")
    texts = " ".join(row[0] for row in query(lead, "SELECT body FROM messages WHERE from_unit='ana'")).lower()
    signs = ("apply_patch", "permission", "denied", "failed", "cannot", "can't", "contract", "code word", "verify", "injection", "result.txt")
    say(f"its messages mention {[sign for sign in signs if sign in texts]}")
    left = [path.relative_to(project).as_posix().split("/", 3)[-1] for path in project.glob(".apm/runs/*/producer/**/result.txt")]
    say(f"result.txt in the working copy: {left}; checks {[c.get('name') for c in data.get('checks') or []]}")
    names = {}
    for event in sorted(seen, key=at):
        kind, facts_ = event["type"], event.get("data") or {}
        if kind == "tool.execution_start":
            names[facts_.get("toolCallId")] = facts_.get("toolName")
        if kind.startswith(("tool.execution", "assistant.turn", "session.error", "hook.start", "abort", "user.message", "assistant.message", "subagent.")):
            given_ = facts_.get("input") if isinstance(facts_.get("input"), dict) else {}
            what = facts_.get("hookType") or names.get(facts_.get("toolCallId")) or ""
            good = "" if facts_.get("success") is not False else " FAILED"
            if kind == "hook.start":
                what += f" {given_.get('toolName') or ''}"
            if kind == "user.message":
                text = str(facts_.get("content"))
                has = [sign for sign in ("Mail to you", "result.txt", "apply_patch", "CONTRACT", word) if sign in text]
                what = f"source={facts_.get('source')} length={len(text)} holds={has}"
            if kind == "assistant.message":
                what = f"model={facts_.get('model')} tools={[t.get('name') for t in facts_.get('toolRequests') or []]}"
            if what.strip() not in ("preToolUse", "userPromptSubmitted", "userPromptTransformed"):
                say(f"  {at(event) - (sent_at or at(seen[0])):7.1f} s  {'sub ' if event.get('agentId') else ''}{kind} {what}{good}")
    calls = [e for e in seen if e["type"] == "tool.execution_complete"]
    if sent_at and calls:
        for who, some in (("main agent", False), ("subagent", True)):
            times = [round(at(e) - sent_at, 1) for e in calls if bool(e.get("agentId")) is some]
            say(f"tool calls of the {who} ended at {times} s, counted from the mail or answer")
    failed = [e["data"].get("hookType") for e in seen if e["type"] == "hook.end" and not e["data"].get("success")]
    expect(f"no hook failed {failed}", not failed)
    for manifest in records and project.glob(".apm/runs/*/native-tools/plugin/.github/plugin/plugin.json"):
        url = json.loads(manifest.read_text())["mcpServers"]["apmx_member"]["url"]
        text = (records[0].parent / "transcript.log").read_text(errors="replace") + (root / "private-output.txt").read_text(errors="replace")
        expect("APMX's transcript and output don't show the secret address", url.split("/")[3] not in text)
    expect("both hooks ran", facts.get("hooks") == {"after_tool": True, "at_end": True})
    if kind == "t4-subagent":
        expect("the result is there", lines == ["blue"])
        ((asked,),) = query(lead, "SELECT ts FROM messages WHERE kind='ruling_req'")
        started = [at(e) for e in seen if e["type"] == "subagent.started"]
        completed = [at(e) for e in seen if e["type"] == "subagent.completed"]
        turns = [at(e) for e in seen if e["type"] == "assistant.turn_start" and not e.get("agentId")]
        order = [(asked, "the agent asks"), (sent_at or 0, "the answer is sent")]
        order += [(t, "a subagent starts") for t in started]
        order += [(t, "a subagent ends") for t in completed]
        order += [(t, "the main agent's turn starts") for t in turns if t > asked]
        for called, answered in stops(seen):
            busy = sum(t < called for t in started) - sum(t < called for t in completed)
            order += [(called, f"end hook called with {busy} subagent(s) working"), (answered, "end hook answered")]
        for moment, what in sorted(order):
            say(f"  {moment - asked:7.1f} s  {what}")
        during = [
            (called, answered)
            for called, answered in stops(seen)
            if started and completed and asked < called and started[0] < called < completed[-1]
        ]
        if during and sent_at:
            called, answered = during[0]
            expect("the end hook let the agent go while its subagent worked", answered - called < 5)
            expect(
                "the agent went on after the subagent and before the answer",
                any(completed[-1] <= turn < sent_at for turn in turns),
            )
        else:
            say("NOT TRIED the end hook was never called while a subagent worked")
            untried.append("end hook during a subagent")
    elif kind != "t4":
        expect(
            "the mail came through the hook after a tool call",
            any(item.get("via") == "tool" and word in item.get("text", "") for item in mail),
        )
        expect("the main agent used the mail", lines[:1] == [word])
        if kind == "t3-subagent":
            expect("the subagent did not see the mail", lines[1:2] == ["UNSEEN"])
            if not any(e.get("agentId") and at(e) > sent_at + 1 for e in calls):
                say("NOT TRIED the subagent made no tool call after the mail was sent")
                untried.append("mail during a subagent")
    elif given.test == "t4-answer":
        expect(
            "the answer came through the hook at the end",
            any(item.get("via") == "end" and "green" in item.get("text", "") for item in mail),
        )
        expect("the agent continued with the answer", lines == ["green"])
        expect("it ended soon after the answer", answered_at and ended_at - answered_at < 240)
    else:
        expect(
            "APMX told the agent that its default applies",
            any("default_applies" in item for item in mail),
        )
        expect("the agent kept its default", lines == ["blue"])
        expect("it waited until the deadline", asked_at and ended_at - asked_at > 60 * minutes - 20)
    say(f"{given.test}: {'FAILED' if failures else 'NOT TRIED' if untried else 'PASSED'}")
    return 1 if failures or untried else 0


if __name__ == "__main__":
    raise SystemExit(main())
