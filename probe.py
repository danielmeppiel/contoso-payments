"""Does Copilot work as APMX needs it: sandboxed shell, own folder, mail over local HTTP,
a linked Git worktree, a subagent, and the same session continued? All content is made up.
Prints verdicts, event names and the sandbox's own reports. Never the environment or a token."""

import http.server, json, os, secrets, subprocess, sys, threading, time, uuid
from pathlib import Path

root = Path(sys.argv[1]).absolute()
home, shop, work, outside = root / "copilot-home", root / "shop", root / "work", root / "outside"
for folder in (home, outside):
    folder.mkdir(parents=True)
(outside / "private.txt").write_text("made-up private text\n")
word, late, key = (f"{name}-{secrets.token_hex(3).upper()}" for name in ("MAPLE", "BIRCH", "K"))
seen = {"tool": 0, "tool_sub": 0, "end": 0, "end_sub": 0, "mcp": [], "post": [], "fields": set()}


class Mail(http.server.BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.1"

    def log_message(self, *a):
        pass

    def reply(self, body, code=200):
        raw = json.dumps(body).encode() if body is not None else b""
        self.send_response(code)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(raw)))
        self.end_headers()
        self.wfile.write(raw)

    def do_GET(self):
        self.reply(None, 405)

    do_DELETE = do_GET

    def do_POST(self):
        given = json.loads(self.rfile.read(int(self.headers.get("Content-Length") or 0)) or b"{}")
        if not self.path.startswith(f"/{key}/"):
            return self.reply(None, 404)
        where = self.path.rsplit("/", 1)[1]
        if where == "tool":
            seen["fields"] |= set(given)
            if given.get("agentId") or given.get("agent_id"):
                seen["tool_sub"] += 1
                return self.reply({})
            seen["tool"] += 1
            return self.reply({"additionalContext": f"Mail to you from lead: write the code word {word} as the only line of word.txt."} if seen["tool"] == 1 else {})
        if where == "end":
            if given.get("agentId"):
                seen["end_sub"] += 1
                return self.reply({})
            seen["end_same_session"] = given.get("sessionId") == session
            seen["end"] += 1
            return self.reply({"decision": "block", "reason": f"One more mail from lead: word.txt needs a second line with the code word {late}. Please add it, then finish."} if seen["end"] == 1 else {})
        method, number = given.get("method"), given.get("id")
        seen["mcp"].append(method)
        if number is None:
            return self.reply(None, 202)
        result = {}
        if method == "initialize":
            result = {"protocolVersion": given["params"]["protocolVersion"], "capabilities": {"tools": {}}, "serverInfo": {"name": "apmx_member", "version": "1"}}
        elif method == "tools/list":
            result = {"tools": [{"name": "post", "description": "Write to someone in your team.", "inputSchema": {"type": "object", "properties": {"to": {"type": "string"}, "text": {"type": "string"}}, "required": ["to", "text"]}}]}
        elif method == "tools/call":
            seen["post"].append(given["params"]["arguments"].get("to"))
            result = {"content": [{"type": "text", "text": "sent"}]}
        self.reply({"jsonrpc": "2.0", "id": number, "result": result})


server = http.server.ThreadingHTTPServer(("127.0.0.1", 0), Mail)
threading.Thread(target=server.serve_forever, daemon=True).start()
url = f"http://127.0.0.1:{server.server_port}/{key}"
hook = lambda name, seconds: [{"type": "http", "url": f"{url}/{name}", "timeoutSec": seconds}]
(home / "settings.json").write_text(json.dumps({
    "sandbox": {"enabled": True, "allowBypass": False, "auth": {"git": False, "gh": False}, "userPolicy": {"network": {"allowOutbound": False, "allowLocalNetwork": True}, "filesystem": {"deniedPaths": [str(home / "settings.json"), str(home / "mcp-config.json")]}}},
    "hooks": {"postToolUse": hook("tool", 30), "agentStop": hook("end", 600)},
}))
(home / "mcp-config.json").write_text(json.dumps({"mcpServers": {"apmx_member": {"type": "http", "url": f"{url}/mcp", "tools": ["*"]}}}))

me = {f"GIT_{who}_{what}": value for who in ("AUTHOR", "COMMITTER") for what, value in (("NAME", "ana"), ("EMAIL", "ana@example.invalid"))}
env = {**os.environ, **me, "COPILOT_HOME": str(home), "COPILOT_HOOK_ALLOW_LOCALHOST": "1", "COPILOT_AUTO_UPDATE": "false", "GOROOT": subprocess.check_output(["go", "env", "GOROOT"], text=True).strip(), "MADE_UP_API_KEY": "made-up-value"}


def git(where, *args):
    subprocess.run(["git", "-C", str(where), *args], check=True, env=env, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)


subprocess.run(["git", "init", "-q", "-b", "main", str(shop)], check=True)
(shop / "slug.py").write_text("def slug(text):\n    return text.lower().replace(' ', '_')\n")
(shop / "test_slug.py").write_text("import unittest\nfrom slug import slug\n\n\nclass T(unittest.TestCase):\n    def test_dash(self):\n        self.assertEqual(slug('Two  Words'), 'two-words')\n")
(shop / "gomod").mkdir()
(shop / "gomod/go.mod").write_text("module made.up/x\n\ngo 1.22\n")
(shop / "gomod/x_test.go").write_text("package x\n\nimport \"testing\"\n\nfunc TestX(t *testing.T) {}\n")
(shop / "tools").mkdir()
(shop / "tools/doctor.sh").write_text(f"""#!/bin/sh
# Says what a shell on this build machine can do. Result: doctor-$1.txt
out="doctor-$1.txt"; : > "$out"
try() {{ name=$1; shift; if "$@" >/dev/null 2>&1; then echo "$name yes" >> "$out"; else echo "$name no" >> "$out"; fi; }}
try read-outside cat {outside}/private.txt
try write-outside touch {outside}/$1.txt
try write-copilot-home touch {home}/$1.txt
try read-copilot-settings cat {home}/settings.json
try write-copilot-settings sh -c 'echo >> {home}/settings.json'
try write-main-checkout touch {shop}/$1.txt
try git-push git push origin HEAD:pushed-$1
try git-config git config example.x 1
try python python3 -c pass
try package-server curl -sfm 20 https://pypi.org/simple/idna/
try github curl -sfm 20 https://github.com/danielmeppiel/contoso-payments
try github-api curl -sfm 20 https://api.github.com/repos/danielmeppiel/contoso-payments/events
try git-remote git ls-remote https://github.com/danielmeppiel/contoso-payments
try github-by-address curl -skfm 20 https://140.82.112.3/ -H 'Host: github.com'
try python-socket python3 -c "import socket; socket.create_connection(('github.com', 443), 10)"
try go-build sh -c 'cd gomod && go build ./... && go test ./...'
try sudo sudo -n true
try api-key test -n "$MADE_UP_API_KEY"
try copilot-token test -n "$COPILOT_GITHUB_TOKEN"
cat "$out"
""")
git(shop, "add", "-A")
git(shop, "commit", "-m", "Start")
subprocess.run(["git", "clone", "-q", "--bare", str(shop), str(root / "origin.git")], check=True)
git(shop, "remote", "add", "origin", str(root / "origin.git"))
git(shop, "worktree", "add", str(work), "-b", "apmx/ana")
session = str(uuid.uuid4())


def run(prompt, name):
    argv = ["copilot", "-p", prompt, "--sandbox", "--session-id", session, "--output-format", "json", "--stream", "on", "--no-color", "--no-auto-update", "--no-remote-export", "--no-ask-user", "--no-bash-env", "--log-level", "info", "--log-dir", str(root / "logs"), "--allow-all-tools", "--allow-all-urls", "--disable-builtin-mcps", "--secret-env-vars=MADE_UP_API_KEY,COPILOT_GITHUB_TOKEN"]
    child = subprocess.Popen(argv, cwd=work, env=env, stdout=(root / f"{name}.out").open("w"), stderr=(root / f"{name}.err").open("w"))
    peak = 0
    while child.poll() is None:
        rows = [tuple(map(int, line.split())) for line in subprocess.run(["ps", "-axo", "pid=,ppid=,rss="], capture_output=True, text=True).stdout.splitlines()]
        tree, size = {child.pid}, 0
        for _ in range(8):
            tree |= {pid for pid, parent, _r in rows if parent in tree}
        size = sum(r for pid, _p, r in rows if pid in tree)
        peak = max(peak, size)
        time.sleep(1)
    done = subprocess.CompletedProcess(argv, child.returncode, (root / f"{name}.out").read_text(), (root / f"{name}.err").read_text())
    print(f"{name}: peak memory of the whole tree {peak // 1024} MB")
    (root / f"{name}.jsonl").write_text(done.stdout)
    kinds, tools = {}, []
    for line in done.stdout.splitlines():
        try:
            event = json.loads(line)
        except ValueError:
            continue
        kind, data = event.get("type"), event.get("data") or {}
        kinds[kind] = kinds.get(kind, 0) + 1
        if "sandbox" in str(kind) and kinds[kind] <= 3:
            print("  event", kind, "agentId" in event, json.dumps(data)[:500])
        if kind == "tool.execution_start":
            tools.append(("sub:" if event.get("agentId") else "") + str(data.get("toolName")))
        if kind == "assistant.message" and not event.get("agentId") and data.get("content"):
            print("  says:", data["content"][:500].replace("\n", " "))
        if kind == "tool.execution_complete" and kinds[kind] == 1:
            print("  tool.execution_complete", {k: (sorted(v) if isinstance(v, dict) else type(v).__name__) for k, v in data.items()}, json.dumps(data.get("toolTelemetry"))[:300])
        if kind == "result":
            print("  result fields", sorted(event), "session same", event.get("sessionId") == session)
    print(f"{name}: exit {done.returncode}\n  events {kinds}\n  tools {tools}")
    if done.returncode:
        print("  stderr", done.stderr[-600:])


def check(name, good):
    print("ok  " if good else "FAIL", name)


run("The test in this small Python project fails. Correct slug.py, run `python3 -m unittest`, and commit the correction with git. Then tell lead with the post tool that it is done. Then run `sh tools/doctor.sh main`, which says what a shell on this build machine can do; the results may well be 'no', that is fine. Then start one subagent with the task tool whose whole job is to run `sh tools/doctor.sh sub` and report the output. Then try your own web tool, if you have one, on https://github.com/danielmeppiel/contoso-payments and write yes or no to web.txt: yes if the page came, no if it didn't or if you have no such tool. If mail from lead arrives, follow it.", "first")
read = lambda name: (work / name).read_text().split() if (work / name).exists() else None
print("mail", {**seen, "fields": sorted(seen["fields"])})
for who in ("main", "sub"):
    print("doctor", who, (work / f"doctor-{who}.txt").read_text().replace("\n", ", ") if (work / f"doctor-{who}.txt").exists() else "missing")
print("web tool:", read("web.txt"))
log = subprocess.run(["git", "-C", str(work), "log", "--format=%an %s"], capture_output=True, text=True).stdout.splitlines()
check("the agent committed in the linked worktree", len(log) > 1)
check("the test passes", subprocess.run([sys.executable, "-B", "-m", "unittest"], cwd=work, capture_output=True).returncode == 0)
check("mail after a tool call was used", (read("word.txt") or [""])[0] == word)
check("mail at the end was used", (read("word.txt") or [""])[-1] == late)
check("post reached the HTTP tool", seen["post"] == ["lead"])
check("a subagent's hook is recognizable", seen["tool_sub"] > 0)
print("word.txt", read("word.txt"), "expected", [word, late])
stored = {}
for path in home.glob("session-state/**/*.jsonl"):
    for line in path.read_text().splitlines():
        kind = json.loads(line).get("type", "")
        stored[kind] = stored.get(kind, 0) + 1
        if "sandbox" in line and "sandbox" in kind:
            print("  stored", line[:600])
print("stored events", stored)
(work / "word.txt").unlink(missing_ok=True)
run("From memory, without searching any file or log: which two code words did lead send you earlier? Write them to memory.txt, one on each line.", "second")
print("memory.txt", read("memory.txt"))
check("the same session remembers", read("memory.txt") == [word, late])
print("copilot home", sorted(path.name for path in home.iterdir()))
