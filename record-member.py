"""Does APMX record all tool calls of a member? With the real Copilot; all content is made up.

usage: record-member.py FOLDER {auto,MODEL}

A small program stands before Copilot. It adds a second hook that reports to this script, and
copies the live output. So three lists can be compared: APMX's file, this script's own hook, and
the live output. Prints counts and tool names only. FOLDER must not be uploaded.
"""

import base64, hashlib, http.server, json, os, shutil, sqlite3, subprocess, sys, threading
from collections import Counter
from pathlib import Path

root, model = Path(sys.argv[1]).absolute(), sys.argv[2]
shop, work, ana, tools = root / "shop", root / "worktrees/ana", root / "team/ana", root / "bin"
for folder in (shop / "checks", ana, tools):
    folder.mkdir(parents=True)
own, bad = {}, []


class Hook(http.server.BaseHTTPRequestHandler):
    def log_message(self, *a):
        pass

    def do_POST(self):
        given = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        own.setdefault(given.get("toolCallId"), []).append((given.get("toolName"), given.get("sessionId"), self.path == "/ok", given.get("toolArgs")))
        self.send_response(200)
        self.send_header("Content-Length", "2")
        self.end_headers()
        self.wfile.write(b"{}")


server = http.server.ThreadingHTTPServer(("127.0.0.1", 0), Hook)
threading.Thread(target=server.serve_forever, daemon=True).start()
(tools / "copilot").write_text(f"""#!{sys.executable}
import json, os, subprocess, sys
from pathlib import Path
real, url, copy = {shutil.which("copilot")!r}, "http://127.0.0.1:{server.server_port}", {str(root / "live.jsonl")!r}
if "--session-id" not in sys.argv:
    os.execv(real, [real, *sys.argv[1:]])
path = Path(os.environ["COPILOT_HOME"]) / "settings.json"
settings = json.loads(path.read_text())
for name, place in (("postToolUse", "/ok"), ("postToolUseFailure", "/failed")):
    settings["hooks"].setdefault(name, []).append({{"type": "http", "url": url + place, "timeoutSec": 30}})
path.write_text(json.dumps(settings))
child = subprocess.Popen([real, *sys.argv[1:]], stdout=subprocess.PIPE)
with open(copy, "ab") as target:
    for line in child.stdout:
        target.write(line)
        sys.stdout.buffer.write(line)
        sys.stdout.buffer.flush()
sys.exit(child.wait())
""")
(tools / "copilot").chmod(0o755)

for number in range(1, 9):
    (shop / f"part{number}.txt").write_text(f"Part {number}: {number * 7} crates of made-up oranges.\n")
(shop / "checks/check.py").write_text("from pathlib import Path\nassert '252' in Path('total.txt').read_text()\n")
(shop / "job.contract.md").write_text("""---
produces: changes.diff
verify:
  total: git apply changes.diff && python3 -B checks/check.py
---
In this folder, part1.txt to part8.txt each name a number of crates. Work in small steps, one shell
command for each step: print each file with its own command, write each number to its own file num1.txt
to num8.txt with its own command, then add them up and write total.txt. Then start one subagent with the
task tool that checks the total by reading all files itself, one command for each file. Then open
missing.txt once with your file viewing tool, not with the shell; it does not exist, so this will fail.
Write report.md with what you found.
""")
(ana / "member.md").write_text(f"---\nname: ana\nmanager: lead\ninboxes:\n  lead: {root / 'team/lead.db'}\n---\nYou are ana, a unit of a made-up shop program. You report to lead.\n")
env = {**os.environ, "PATH": f"{tools}{os.pathsep}{os.environ['PATH']}"}
env |= {f"GIT_{who}_{what}": value for who in ("AUTHOR", "COMMITTER") for what, value in (("NAME", "ana"), ("EMAIL", "ana@example.invalid"))}
git = lambda *arguments: subprocess.run(["git", *map(str, arguments)], check=True, env=env, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
git("init", "-q", "-b", "main", shop)
git("-C", shop, "add", "-A")
git("-C", shop, "commit", "-q", "-m", "Start")
git("clone", "-q", "--bare", shop, root / "origin.git")
git("-C", shop, "remote", "add", "origin", root / "origin.git")
git("-C", shop, "fetch", "-q", "origin")
git("-C", shop, "worktree", "add", "-q", "-b", "apmx/ana", work, "origin/main")


def expect(name, good):
    print("ok  " if good else "FAIL", name, flush=True)
    if not good:
        bad.append(name)


command = ["apmx", "job.contract.md", "--member", str(ana / "member.md"), "--allow-host-access"]
command += ["--model", model] if model != "auto" else []
with (root / "private-output.txt").open("wb") as output:
    code = subprocess.run(command, cwd=work, env=env, stdin=subprocess.DEVNULL, stdout=output, stderr=output, timeout=1200).returncode
expect(f"{model}: apmx ended with 0: {code}", code == 0)
records = list(ana.rglob("record.json"))
runs = [path for path in records if (path.parent / "member").is_dir()]
print("attempts", len(runs), [json.loads(path.read_bytes()).get("result", {}).get("stop_reason") for path in runs])
(run,) = [path.parent for path in runs]
data = json.loads((run / "record.json").read_bytes())
print("models", data.get("observed_models"), "copilot", data.get("executable_version"))
path = run / "member/tool-calls.jsonl"
lines = [json.loads(line) for line in path.read_text().splitlines()]
session = {sender for calls in own.values() for _, sender, *_ in calls} - {line["agent"] for line in lines}
expect("exactly one session is the main agent's", len(session) == 1)

as_text = lambda value: json.dumps(value, sort_keys=True)
apmx = Counter((line["call"], line["tool"], line["agent"], line["ok"], as_text(line["arguments"])) for line in lines)
mine = Counter((call, tool, None if sender in session else sender, ok, as_text(given)) for call, calls in own.items() for tool, sender, ok, given in calls)
live = {}
for text in (root / "live.jsonl").read_text().splitlines():
    try:
        event = json.loads(text)
    except ValueError:
        continue
    if event.get("type") == "tool.execution_start":
        live[event["data"]["toolCallId"]] = (event["data"].get("toolName"), "subagent" if event.get("agentId") else "main agent")
print(f"APMX's file {apmx.total()} | this script's own hook {mine.total()} | live output {len(live)}")
print("  tools in APMX's file:", dict(Counter((line["tool"], "subagent" if line["agent"] else "main agent") for line in lines)))
print("  missing in the live output:", dict(Counter((line["tool"], "subagent" if line["agent"] else "main agent") for line in lines if line["call"] not in live)))
print("  in the live output only:", dict(Counter(what for call, what in live.items() if call not in own)))
expect("APMX's file has exactly the calls of the own hook, with the same arguments", apmx == mine and apmx)
expect("every call in the live output is in APMX's file", set(live) <= {line["call"] for line in lines})
failed = [line for line in lines if not line["ok"]]
print("failed calls:", len(failed), [line["tool"] for line in failed]) if failed else print("NOT TRIED no tool call failed")

facts = data["member"]["tool_calls"]
expect("record.json has the number and the digest", (facts["count"], facts["sha256"]) == (len(lines), hashlib.sha256(path.read_bytes()).hexdigest()))
(receipt,) = run.glob("receipt.intoto.jsonl")
statement = json.loads(base64.b64decode(json.loads(receipt.read_bytes().splitlines()[0])["payload"]))
(stage,) = statement["predicate"]["buildDefinition"]["internalParameters"]["stages"]
expect("the receipt says the same", stage["member"]["attempts"][0]["tool_calls"] == facts)
explained = subprocess.run(["apmx", "audit", str(receipt), "--explain", "stages", "--offline"], env=env, capture_output=True, text=True).stdout
expect("audit --explain names the number and the source", f"tool calls: {len(lines)}, reported by Copilot through hooks" in " ".join(explained.split()))

tasks = [line for line in lines if line["tool"] == "task"]
events = [json.loads(line) for line in (run / "subagents/events.jsonl").read_text().splitlines()] if tasks else []
asked = [event for event in events if event["event"] == "requested"]
print("subagents", dict(Counter(event["event"] for event in events)), "| asked for, known only from the hook:", sum("returned" in event for event in asked))
expect("each task call is requested once", tasks and Counter(event["call"] for event in asked) == Counter(line["call"] for line in tasks))
expect("each request has its brief", asked and all((run / "subagents/briefs" / event["brief"]).read_text() == next(line["arguments"]["prompt"] for line in tasks if line["call"] == event["call"]) for event in asked))
print(f"{model}: {'FAILED' if bad else 'PASSED'}")
sys.exit(bool(bad))
