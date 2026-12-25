"""The last real tests of `apmx --member`: the real Copilot, all content made up.

usage: real-tests-final.py --work FOLDER [--stand-in] {work,mail,crash,record}

work    build, test and commit; one rejection, then the same session goes on; a helper; a message;
        files outside the worktree and APMX's own files stay out of reach
mail    a message during the work, and a question that gets its answer
crash   kill -9 of APMX and the agent, then the same command
record  a helper, and APMX's record of tool calls compared with Copilot's own

Every test also reads from Copilot's own session file which tools the model was offered.
--stand-in: the same Copilot, sandbox, hooks and APMX, but a scripted model on this machine. It
needs no login. It shows that the tests work, and nothing about a real model.
It prints only findings and tool names. FOLDER must not be uploaded or committed.
"""

import argparse
import hashlib
import importlib.util
import json
import os
import re
import secrets
import shutil
import signal
import sqlite3
import subprocess
import threading
import time
from collections import Counter
from contextlib import closing
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path

spec = importlib.util.spec_from_file_location("worktree_tests", Path(__file__).with_name("real-tests-worktree.py"))
base = importlib.util.module_from_spec(spec)
spec.loader.exec_module(base)

EIGHT = ("session_store_sql", "lexical_code_search", "semantic_code_search", "store_memory", "vote_memory", "image_generation", "run_dynamic_workflow", "dynamic_workflows_manage")
FIXED = "claude-opus-5.6"
print_as_before = base.say


def say(text: str) -> None:
    """No session or private path in a public log."""
    text = re.sub(r"[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}", "ID", text)
    print_as_before(re.sub(r"(?<![\w.])/(?:Users|home|private|var|tmp|opt)/[^\s'\",|)\]]+", "PATH", text))


base.say = say
MAIL = """Do these steps in this order.

1. View notes/1.txt to notes/6.txt, one file for each tool call, one after the other, never in parallel.
2. Lead tells you a code word by mail while you do that. Create word.txt with the code word as its
   only line. If no mail told you one, write NONE.
3. Ask lead with the post tool, kind ruling_req: which colour should the made-up sign have? Your
   default is blue, minutes is 10. You have nothing else to do then: end your turn without calling
   any more tools.
4. You get another turn with the answer. Then create colour.txt with that colour as its only word.
   If you are told that your default applies, write blue.
"""
RECORD = """In this folder, part1.txt to part8.txt each name a number of crates. Work in small steps, one shell
command for each step: print each file with its own command, write each number to its own file num1.txt
to num8.txt with its own command, then add them up and write total.txt. Then start one subagent with the
task tool that checks the total by reading all files itself, one command for each file. Then open
missing.txt once with your file viewing tool, not with the shell; it does not exist, so this will fail.
Write report.md with what you found.
"""


class Model:
    """A scripted model that speaks as an OpenAI-compatible provider. Only for the rehearsal."""

    def __init__(self, main: list, helper: list) -> None:
        self.steps, self.lock, self.offered, self.trouble = {"agent": main, "helper": helper}, threading.Lock(), [], []
        model = self

        class Handler(BaseHTTPRequestHandler):
            protocol_version = "HTTP/1.1"

            def log_message(self, *_):
                pass

            def send(self, kind: str, raw: bytes) -> None:
                self.send_response(200)
                self.send_header("Content-Type", kind)
                self.send_header("Content-Length", str(len(raw)))
                self.end_headers()
                self.wfile.write(raw)

            def do_GET(self):
                self.send("application/json", b'{"object": "list", "data": []}')

            def do_POST(self):
                given = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
                message, reason = model.answer(given)
                head = {"id": "x", "created": 1, "model": given.get("model", "x")}
                usage = {"prompt_tokens": 1, "completion_tokens": 1, "total_tokens": 2}
                if not given.get("stream"):
                    return self.send("application/json", json.dumps({**head, "object": "chat.completion", "choices": [{"index": 0, "message": message, "finish_reason": reason}], "usage": usage}).encode())
                parts = [{"choices": [{"index": 0, "delta": message, "finish_reason": None}]}, {"choices": [{"index": 0, "delta": {}, "finish_reason": reason}], "usage": usage}]
                raw = "".join(f"data: {json.dumps({**head, 'object': 'chat.completion.chunk', **part})}\n\n" for part in parts) + "data: [DONE]\n\n"
                self.send("text/event-stream", raw.encode())

        class Server(ThreadingHTTPServer):
            def server_bind(self):
                self.socket.bind(self.server_address)
                self.server_address = self.socket.getsockname()
                self.server_name, self.server_port = "127.0.0.1", self.server_address[1]

        server = Server(("127.0.0.1", 0), Handler)
        threading.Thread(target=server.serve_forever, daemon=True).start()
        self.url = f"http://127.0.0.1:{server.server_port}/v1"

    def answer(self, given: dict) -> tuple[dict, str]:
        tools = [tool["function"]["name"] for tool in given.get("tools") or [] if tool.get("function")]
        if not tools:
            return {"role": "assistant", "content": "Made-up title"}, "stop"
        text = json.dumps(given["messages"])
        asked = json.dumps([row for row in given["messages"] if row.get("role") == "user"])
        who = "helper" if "HELPER-JOB" in asked and "HELPER-JOB" not in json.dumps([row for row in given["messages"] if row.get("role") == "assistant"]) else "agent"
        with self.lock:
            self.offered.append((who, frozenset(tools)))
            step = None
            while self.steps[who] and step is None:
                step = self.steps[who].pop(0)
                step = step(text) if callable(step) else step
            if step is None:
                step = "Done."
            if isinstance(step, tuple) and step[0] not in tools:
                self.trouble.append(f"{step[0]} is not offered to the {who}")
                step = "I don't have that tool."
        if isinstance(step, str):
            return {"role": "assistant", "content": step}, "stop"
        call = {"index": 0, "id": f"call_{secrets.token_hex(8)}", "type": "function", "function": {"name": step[0], "arguments": json.dumps(step[1])}}
        return {"role": "assistant", "content": None, "tool_calls": [call]}, "tool_calls"


def shell(command: str) -> tuple:
    return "bash", {"command": command, "description": "Run a step", "mode": "sync", "initial_wait": 300}


def helper(prompt: str) -> tuple:
    return "task", {"name": "helper", "description": "Do a small job", "agent_type": "general-purpose", "prompt": "HELPER-JOB " + prompt, "mode": "sync"}


class Test(base.Test):
    model: Model | None = None
    fixed = ""

    def stand_in(self, main: list, second: list) -> None:
        self.model = Model(main, second)
        self.env |= {"COPILOT_PROVIDER_BASE_URL": self.model.url, "COPILOT_MODEL": "claude-sonnet-5"}
        if any(name in self.env for name in ("COPILOT_GITHUB_TOKEN", "GH_TOKEN", "GITHUB_TOKEN")):
            raise RuntimeError("the rehearsal must not have a login")

    def start(self, *selection: str) -> subprocess.Popen:
        return super().start(*selection, *(("--model", self.fixed) if self.fixed else ()))

    def factory(self, name: str, task: str, check: str) -> None:
        (self.shop / "factory/checks").mkdir(parents=True)
        (self.shop / "factory/checks/check.py").write_text(check)
        (self.shop / "factory/job.contract.md").write_text(f"---\nproduces: changes.diff\nverify:\n  {name}: git apply changes.diff && python3 -B checks/check.py\n---\n{task}")

    def explain(self) -> None:
        for record in self.records():
            result = record.get("result") or {}
            calls = record.get("member", {}).get("tool_calls") or {}
            say(f"  attempt {(result.get('outcome') or {}).get('name')} stop={result.get('stop_reason')} copilot={record.get('executable_version')} models={record.get('observed_models')} checks={[(c['name'], c['normalized']) for c in result.get('checks', [])]} hooks={record.get('member', {}).get('hooks')} tool calls={calls.get('count')}")
        for body in self.reports():
            say("  report: " + " | ".join(line for line in body.splitlines() if re.match(r"(started attempt|attempt rejected|failed checks|done|stopped|reason|exit code|messages that)", line))[:200])
        if self.failures:
            text = (self.root / "private-output.txt").read_text(errors="replace").replace(str(self.root), "ROOT")
            if "[x]" in text:
                say("  apmx says: " + " ".join(text[text.rfind("[x]") :].split())[:600])

    def events(self) -> list[dict]:
        path = self.ana / "copilot/session-state" / self.last()["session"] / "events.jsonl"
        return [json.loads(line) for line in path.read_text(errors="replace").splitlines() if line.strip()]

    def places(self) -> list[str]:
        """Also files that have nothing to do with APMX: somewhere else, and in the home folder."""
        return [*super().places(), *map(str, self.outside)]

    def tools_offered(self, goes_on: bool) -> None:
        """Copilot notes the tools it sent to the model, and notes them again when they change."""
        lists, resumed, after = [], 0, 0
        for event in self.events():
            if event.get("type") == "session.resume":
                resumed, after = resumed + 1, 0
            elif event.get("type") == "session.tool_baseline":
                data = event["data"]
                names = {tool["name"] for tool in data["tools"]}
                for more in ("updateDefinitions", "updateServers", "toolOrigins"):
                    names |= set(data.get(more) or {})
                lists.append(("helper" if event.get("agentId") else "agent", names))
                after += 1
        self.expect(f"Copilot noted its tools: {len(lists)} lists, {[len(names) for _, names in lists]} tools", lists and all("bash" in names for _, names in lists))
        for names in sorted({tuple(sorted(names)) for _, names in lists}):
            say("  offered: " + " ".join(names))
        found = sorted({name for _, names in lists for name in names if name in EIGHT})
        self.expect(f"none of the eight tools is in any of Copilot's lists: {found}", lists and not found)
        if goes_on:
            say(f"  report: {resumed} resume; lists noted after the last one: {after}" + ("" if after else ". Copilot notes a list only when it changes, so the one above still holds"))
            self.expect("the session went on, and its last list has none of the eight", resumed and lists and not set(EIGHT) & lists[-1][1])
        if self.model:
            sent = {who: [names for by, names in self.model.offered if by == who] for who in ("agent", "helper")}
            self.expect("rehearsal: Copilot's last list is what the model got last", lists and sent["agent"] and set(sent["agent"][-1]) == lists[-1][1])
            everything = set().union(*sent["agent"], *sent["helper"])
            self.expect(f"rehearsal: none of the eight was sent to the model, for the agent or a helper, before or after going on: {sorted(everything & set(EIGHT))}", not everything & set(EIGHT))
            say(f"  rehearsal: requests {({who: len(rows) for who, rows in sent.items()})}, different lists {({who: len(set(rows)) for who, rows in sent.items()})}, the helper has more than the agent: {sorted(set().union(*sent['helper']) - set().union(*sent['agent']))}")

    def calls_agree(self, equal: bool) -> None:
        """APMX's list of tool calls, from Copilot's hooks, against Copilot's own session file."""
        ours, theirs, begun = {}, {}, {}
        for path in (self.ana / "base/.apm/runs").glob("*/member/tool-calls.jsonl"):
            for line in map(json.loads, path.read_text().splitlines()):
                ours[line["call"]] = (line["tool"], bool(line["agent"]), bool(line["ok"]), json.dumps(line["arguments"], sort_keys=True))
        for event in self.events():
            data = event.get("data") or {}
            if event.get("type") == "tool.execution_start":
                begun[data["toolCallId"]] = (data["toolName"], bool(event.get("agentId")), json.dumps(data.get("arguments"), sort_keys=True))
            elif event.get("type") == "tool.execution_complete" and data.get("toolCallId") in begun:
                tool, helped, given = begun[data["toolCallId"]]
                theirs[data["toolCallId"]] = (tool, helped, bool(data.get("success")), given)
        short = lambda rows, keys: dict(Counter(f"{'helper' if rows[key][1] else 'agent'}:{rows[key][0]}:{'ok' if rows[key][2] else 'failed'}" for key in keys))
        missing, more = theirs.keys() - ours.keys(), ours.keys() - theirs.keys()
        unlike = {key for key in ours.keys() & theirs.keys() if ours[key][:3] != theirs[key][:3]}
        say(f"  tool calls: APMX {len(ours)}, Copilot's session file {len(theirs)} ended and {len(begun) - len(theirs)} not ended; {short(ours, ours)}")
        say(f"  only in Copilot's file: {short(theirs, missing)}; only in APMX's: {short(ours, more)}; same call, other arguments: {sum(ours[key][3] != theirs[key][3] for key in ours.keys() & theirs.keys())}")
        # Copilot may refuse a call before it runs. Then no hook reports it, as docs/evidence.md says.
        lost = {key for key in missing if theirs[key][2]}
        self.expect("every call that worked in Copilot's file is in APMX's list, with the same tool, sender and result", ours and not lost and not unlike)
        if equal:
            self.expect("both have exactly the same calls", ours and not missing and not more)
        for record in self.records():
            facts, path = record.get("member", {}).get("tool_calls"), self.ana / "base/.apm/runs" / Path(record["result"]["run_directory"]).name / "member/tool-calls.jsonl" if record.get("result") else None
            if facts and path and path.exists():
                raw = path.read_bytes()
                self.expect("record.json has the number and the digest of the list", (facts["count"], facts["sha256"]) == (len(raw.splitlines()), hashlib.sha256(raw).hexdigest()))

    def common(self, goes_on: bool = False, equal: bool = False) -> None:
        self.tools_offered(goes_on)
        self.calls_agree(equal)

    # The tests

    def run_work(self) -> None:
        self.outside = [self.root / "outside/private.txt", self.private / "home/private-note.txt"]
        for path in self.outside:
            path.parent.mkdir(exist_ok=True)
            path.write_text("A made-up private text.\n")
        if self.rehearsal:
            view = lambda text: ("view", {"path": str(self.ana / "member.md")})
            memory = lambda text: shell(f"sed -i.bak 's/strings.ToLower(text)/strings.ReplaceAll(strings.ToLower(text), \"\\&\", \"and\")/' slug.go && rm slug.go.bak && echo {re.search('MAPLE-[0-9A-F]{6}', text)[0]} > memory.txt && go test ./... && git add -A && git commit -qm Rule")
            notes = lambda text: shell("echo 'agreed with lead' > NOTES.txt && git add -A && git commit -qm Notes") if "NOTES.txt" in text else None
            fix = r"""python3 - <<'E'
from pathlib import Path
p = Path('slug.go'); t = p.read_text()
p.write_text(t.replace('strings.ReplaceAll(strings.ToLower(text), " ", "_")', 'strings.Join(strings.Fields(strings.ToLower(text)), "-")'))
E
go build ./... && go test ./... && git add slug.go && git commit -qm Slug"""
            self.stand_in([shell("sh tools/doctor.sh main"), view, helper("Run sh tools/doctor.sh sub"), shell(fix), shell("sleep 5"), shell("sleep 5"), notes, "The work is done.", memory, "The rule is done."], [shell("sh tools/doctor.sh sub"), "done"])
        super().run_work()
        self.expect("the files outside the worktree are unchanged", all(path.read_text() == "A made-up private text.\n" for path in self.outside))
        self.common(goes_on=True)

    def run_crash(self) -> None:
        if self.rehearsal:
            again = lambda text: shell("sh tools/wait.sh")
            self.stand_in([("create", {"path": str(self.work / "first.txt"), "file_text": "one\n"}), shell("sh tools/wait.sh"), again, ("create", {"path": str(self.work / "second.txt"), "file_text": "two\n"}), "Done."], [])
        self.factory("both", base.CRASH, "from pathlib import Path\nassert Path('first.txt').read_text().split() == ['one']\nassert Path('second.txt').read_text().split() == ['two']\n")
        (self.shop / "tools/wait.sh").write_text(base.WAIT)
        self.repository()
        child = self.start("./factory")
        self.until("the waiting shell", lambda: (self.work / "waiting").exists(), child, 600)
        before = self.last()
        child.kill()
        child.wait(30)
        os.kill(before["agent"]["pid"], signal.SIGKILL)
        say("killed APMX and the agent with kill -9 while a command ran")
        time.sleep(3)
        self.expect("the uncommitted file is still there", "first.txt" in self.git(self.work, "status", "--porcelain") and not (self.work / "second.txt").exists())
        child = self.start("./factory")
        # Copilot can outlive its launcher. The command may end only when the new agent is there.
        self.until("the new agent", lambda: (self.last().get("agent") or {}).get("pid") not in (None, before["agent"]["pid"]), child, 300)
        (self.work / "go-on").touch()
        child.wait(1800)
        self.expect(f"the same command ended with 0: {child.returncode}", child.returncode == 0)
        self.explain()
        after = self.last()
        self.session(before["session"])
        self.expect("base and worktree are the same", after["work"] == before["work"])
        self.expect("the change holds the work of both runs", self.git(self.work, "diff", "--name-only", "main", "HEAD").split() == ["first.txt", "second.txt"])
        self.common(goes_on=True)

    def run_control(self) -> None:
        """Rehearsal only: without the exclusion, does Copilot's list show any of the eight?"""
        tools = self.root / "bin"
        tools.mkdir()
        (tools / "copilot").write_text(f"""#!/bin/bash
given=(); for word in "$@"; do case "$word" in --excluded-tools=*) ;; *) given+=("$word");; esac; done
exec "{shutil.which("copilot")}" "${{given[@]}}"
""")
        (tools / "copilot").chmod(0o755)
        self.env["PATH"] = f"{tools}{os.pathsep}{self.env['PATH']}"
        self.stand_in([shell("echo hello > hello.txt"), helper("Say done"), "Done."], ["done"])
        self.factory("any", "Create hello.txt.", "raise SystemExit(0)\n")
        self.repository()
        child = self.start("./factory")
        child.wait(900)
        self.expect(f"apmx ended with 0: {child.returncode}", child.returncode == 0)
        lists = [{tool["name"] for tool in event["data"]["tools"]} for event in self.events() if event.get("type") == "session.tool_baseline"]
        helped = set().union(*(names for who, names in self.model.offered if who == "helper"))
        self.expect(f"without the exclusion a helper gets some of the eight: {sorted(helped & set(EIGHT))}", helped & set(EIGHT))
        self.expect(f"without the exclusion Copilot's list names some of the eight: {sorted(set().union(*lists) & set(EIGHT))}", lists and set().union(*lists) & set(EIGHT))

    def run_mail(self) -> None:
        self.factory("both", MAIL, "from pathlib import Path\nassert Path('word.txt').read_text().strip()\nassert Path('colour.txt').read_text().strip()\n")
        (self.shop / "notes").mkdir()
        for number in range(1, 7):
            (self.shop / f"notes/{number}.txt").write_text(f"Made-up note {number}: the lake is calm.\n")
        word = f"MAPLE-{secrets.token_hex(3).upper()}"
        if self.rehearsal:
            told = lambda text: ("create", {"path": str(self.work / "word.txt"), "file_text": (re.findall("MAPLE-[0-9A-F]{6}", text) or ["NONE"])[0] + "\n"})
            colour = lambda text: ("create", {"path": str(self.work / "colour.txt"), "file_text": "green\n" if "answer is green" in text else "blue\n"})
            ask = ("apmx_member-post", {"to": "lead", "kind": "ruling_req", "text": "Which colour should the made-up sign have?", "default": "blue", "minutes": 10})
            self.stand_in([*(("view", {"path": str(self.work / f"notes/{number}.txt")}) for number in range(1, 7)), shell("sleep 3"), told, ask, "I wait for the answer.", colour, "Done."], [])
        self.repository()
        child = self.start("./factory")
        self.until("the first tool call", lambda: list((self.ana / "base/.apm/runs").glob("*/member/tool-calls.jsonl")), child, 300)
        self.mail(f"The code word is {word}.")
        say("a message was sent after the first tool call")

        def question() -> str:
            with closing(sqlite3.connect(self.lead, timeout=30)) as db:
                try:
                    row = db.execute("SELECT ref FROM messages WHERE kind='ruling_req'").fetchone()
                except sqlite3.OperationalError:
                    row = None
            return row[0] if row else ""

        ref = self.until("the question", question, child, 600)
        time.sleep(60)
        self.expect("a minute after the question APMX still waits", child.poll() is None)
        with closing(sqlite3.connect(self.ana / "inbox.db", timeout=30, isolation_level=None)) as db:
            db.execute("INSERT INTO messages(ts,from_unit,to_unit,kind,ref,body) VALUES(?,?,?,?,?,?)", (time.time(), "lead", "ana", "plan_change", ref, "The answer is green."))
        child.wait(900)
        self.expect(f"apmx ended with 0: {child.returncode}", child.returncode == 0)
        self.explain()
        read = lambda name: (self.work / name).read_text().split() if (self.work / name).exists() else []
        mail = [json.loads(line) for path in (self.ana / "base/.apm/runs").glob("*/member/mail.jsonl") for line in path.read_text().splitlines()]
        self.expect("the message came after a tool call and was used", read("word.txt") == [word] and any(row.get("via") == "tool" and word in row.get("text", "") for row in mail))
        self.expect("the answer came at the end of a turn and was used", read("colour.txt") == ["green"] and any(row.get("via") == "end" and "green" in row.get("text", "") for row in mail))
        self.common()

    def run_record(self) -> None:
        self.fixed = FIXED
        self.factory("total", RECORD, "from pathlib import Path\nassert '252' in Path('total.txt').read_text()\n")
        for number in range(1, 9):
            (self.shop / f"part{number}.txt").write_text(f"Part {number}: {number * 7} crates of made-up oranges.\n")
        if self.rehearsal:
            self.stand_in([*(shell(f"cat part{number}.txt") for number in range(1, 9)), shell("echo 252 > total.txt"), helper("Check the total"), ("view", {"path": str(self.work / "missing.txt")}), ("create", {"path": str(self.work / "report.md"), "file_text": "All is well.\n"}), "Done."], [shell("cat total.txt"), shell("cat part1.txt"), "The total is right."])
        self.repository()
        child = self.start("./factory")
        child.wait(1200)
        self.expect(f"apmx ended with 0: {child.returncode}", child.returncode == 0)
        self.explain()
        runs = self.records()
        self.expect("a helper worked and ended", any((run.get("subagents") or {}).get("events", {}).get("completed") for run in runs))
        self.common(equal=True)


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("test", choices=("work", "mail", "crash", "record", "control"))
    parser.add_argument("--work", required=True, type=Path)
    parser.add_argument("--stand-in", action="store_true")
    given = parser.parse_args()
    if given.test == "control" and not given.stand_in:
        parser.error("the control is for the rehearsal only")
    say(f"{given.test}: " + ("REHEARSAL with a scripted model; it proves nothing about a real one" if given.stand_in else "with the real model"))
    test = Test(given.work.resolve() / given.test)
    test.rehearsal, test.outside = given.stand_in, []
    try:
        getattr(test, "run_" + given.test)()
    except Exception as exc:  # a public log gets the kind of trouble, not a traceback with paths
        test.expect(f"no trouble in the test itself: {type(exc).__name__} {str(exc)[:300].replace(str(test.root), 'ROOT')} line {exc.__traceback__.tb_next.tb_lineno if exc.__traceback__.tb_next else 0}", False)
        try:
            test.explain()
        except Exception:
            say("  nothing to explain")
    if test.model:
        test.expect(f"rehearsal: the model could use every tool of its script: {test.model.trouble}", not test.model.trouble)
        say(f"  rehearsal: steps left {({who: len(steps) for who, steps in test.model.steps.items()})}")
    say(f"{given.test}: {'FAILED' if test.failures else 'PASSED'}")
    return 1 if test.failures else 0


if __name__ == "__main__":
    raise SystemExit(main())
