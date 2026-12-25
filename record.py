"""Which record of an agent's tool calls is complete: Copilot's live output, its session file,
or the hooks? All content is made up. Prints counts and tool names only."""

import http.server, json, os, secrets, subprocess, sys, threading, time, uuid
from collections import Counter
from pathlib import Path

root, model = Path(sys.argv[1]).absolute(), sys.argv[2]
home, work, key = root / "home", root / "work", secrets.token_hex(8)
home.mkdir(parents=True), work.mkdir()
hooked, failed = [], []


class Hook(http.server.BaseHTTPRequestHandler):
    def log_message(self, *a):
        pass

    def do_POST(self):
        given = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        (failed if self.path.endswith("fail") else hooked).append((given.get("toolCallId"), given.get("toolName"), bool(given.get("agentId"))))
        self.send_response(200)
        self.send_header("Content-Length", "2")
        self.end_headers()
        self.wfile.write(b"{}")


class Server(http.server.ThreadingHTTPServer):
    def server_bind(self):
        self.socket.bind(self.server_address)
        self.server_address = self.socket.getsockname()
        self.server_name, self.server_port = "127.0.0.1", self.server_address[1]


server = Server(("127.0.0.1", 0), Hook)
threading.Thread(target=server.serve_forever, daemon=True).start()
url = f"http://127.0.0.1:{server.server_port}/{key}"
hook = lambda name: [{"type": "http", "url": f"{url}/{name}", "timeoutSec": 30}]
(home / "settings.json").write_text(json.dumps({"hooks": {"postToolUse": hook("ok"), "postToolUseFailure": hook("fail")}}))
for number in range(1, 9):
    (work / f"part{number}.txt").write_text(f"Part {number}: {number * 7} crates of made-up oranges.\n")
prompt = (
    "In this folder, part1.txt to part8.txt each name a number of crates. Work in small steps, one shell command for "
    "each step: print each file with its own command, write each number to its own file num1.txt to num8.txt with its "
    "own command, then add them up and write total.txt. Then start one subagent with the task tool that checks the total "
    "by reading all files itself, one command for each file. Then try `cat missing.txt`, which will fail, and write "
    "report.md with what you found."
)
session = str(uuid.uuid4())
argv = ["copilot", "-p", prompt, "--session-id", session, "--output-format", "json", "--stream", "on", "--no-color", "--no-auto-update", "--no-remote-export", "--no-ask-user", "--log-level", "info", "--allow-all-tools", "--disable-builtin-mcps"]
argv += ["--model", model] if model != "auto" else []
began = time.monotonic()
done = subprocess.run(argv, cwd=work, env={**os.environ, "COPILOT_HOME": str(home), "COPILOT_HOOK_ALLOW_LOCALHOST": "1"}, capture_output=True, text=True, timeout=1200)
print(f"{model}: exit {done.returncode} after {time.monotonic() - began:.0f} s")
if done.returncode:
    print(done.stderr[-500:])


def calls(lines):
    found = {}
    for line in lines:
        try:
            event = json.loads(line)
        except ValueError:
            continue
        data = event.get("data") or {}
        if event.get("type") == "tool.execution_start":
            found[data.get("toolCallId")] = (data.get("toolName"), bool(event.get("agentId")), str(event.get("timestamp"))[11:19], "command" in (data.get("arguments") or {}))
    return found


live = calls(done.stdout.splitlines())
stored = {}
for path in home.glob("session-state/**/events.jsonl"):
    stored |= calls(path.read_text().splitlines())
    print("session file", path.relative_to(home).parts[1] == session, sum(1 for _ in path.open()), "lines")
seen = {call: (name, sub) for call, name, sub in hooked + failed}
print("hooks", len(seen), "of them failed", len(failed), "| live output", len(live), "| session file", len(stored))
for name, one, other in (("hooks - live", seen, live), ("live - hooks", live, seen), ("live - file", live, stored), ("file - live", stored, live), ("hooks - file", seen, stored)):
    print(f"  in {name}: {Counter(one[c][:2] for c in one if c not in other)}")
print("live output shows the command itself:", sum(1 for v in live.values() if v[3]), "of", sum(1 for v in live.values() if v[0] == "bash"))
print("models in the live output:", sorted({str((json.loads(l).get("data") or {}).get("model")) for l in done.stdout.splitlines() if l.startswith("{") and '"model"' in l})[:8])
print("times, live vs file, first 5:", [(live[c][2], stored[c][2]) for c in live if c in stored][:5])
print("distinct times in the file:", len({v[2] for v in stored.values()}), "of", len(stored))
