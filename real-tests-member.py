"""Tests T3 and T4 of `apmx --member` with the real Copilot. All content is made up.

usage: real-tests-member.py --work FOLDER {t3,t3-subagent,t4-answer,t4-default,t4-subagent}

Needs `apmx` (with --member) and `copilot` on PATH, and a Copilot token in the environment.
This program plays the manager. It prints only its own findings: never the environment, the
agent's output or a log. Those stay in FOLDER, which must not be uploaded or committed.
"""

import argparse
import json
import secrets
import shlex
import sqlite3
import subprocess
import sys
import time
from contextlib import closing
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
    "task tool. Its whole job: " + READ + "Then it reports the word done. Do not wait for it with "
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
    failures = []

    def expect(name: str, good: bool) -> None:
        say(f"{'ok  ' if good else 'FAIL'} {name}")
        if not good:
            failures.append(name)

    say(f"{given.test}: starting apmx with the real Copilot")
    asked_at = answered_at = None
    with (root / "private-output.txt").open("wb") as output:
        child = subprocess.Popen(command, cwd=project, stdout=output, stderr=subprocess.STDOUT)
        try:
            until("the run folder", lambda: list(project.glob(".apm/runs/*/member")), child, 120)
            (state,) = project.glob(".apm/runs/*/member")
            if not given.test.startswith("t4"):
                until("the first hook", lambda: (state / "ran-tool").exists(), child, 300)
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
                    write(inbox, "Blue is fine.", ref)
                if given.test == "t4-answer":
                    time.sleep(300)
                    answered_at = time.monotonic()
                    expect("apmx still waits after 5 minutes", child.poll() is None)
                    write(inbox, "The answer is green.", ref)
                    say("the answer was sent after 5 minutes")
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
    expect("both hooks ran", facts.get("hooks") == {"after_tool": True, "at_end": True})
    if kind == "t4-subagent":
        events = "".join(
            path.read_text() for path in project.glob(".apm/runs/*/subagents/events.jsonl")
        )
        expect("a subagent worked and ended", '"completed"' in events)
        expect("the result is there", lines == ["blue"])
    elif kind != "t4":
        expect(
            "the mail came through the hook after a tool call",
            any(item.get("via") == "tool" and word in item.get("text", "") for item in mail),
        )
        expect("the main agent used the mail", lines[:1] == [word])
        if kind == "t3-subagent":
            expect("the subagent did not see the mail", lines[1:2] == ["UNSEEN"])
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
    say(f"{given.test}: {'FAILED' if failures else 'PASSED'}")
    return 1 if failures else 0


if __name__ == "__main__":
    raise SystemExit(main())
