"""What Copilot's events say about its sandbox, and what a shell in it reaches. All made up.
Prints tool names, yes/no facts and exit codes. Never the environment, a log or a token."""

import json, os, subprocess, sys, uuid
from pathlib import Path

root = Path(sys.argv[1]).absolute()
folder, work = root / "member", root / "work"
home = folder / "copilot"
for path in (home, folder / "base/runs", folder / "tmp/stage", work, root / "beside"):
    path.mkdir(parents=True)
for path in ("member.md", "base/x.txt", "tmp/stage/check.py"):
    (folder / path).write_text("made-up\n")
(root / "beside/x.txt").write_text("made-up\n")
denied = [home / "settings.json", home / "mcp-config.json", folder / "member.md", folder / "base", folder / "tmp", folder / "missing.txt"]
(home / "mcp-config.json").write_text('{"mcpServers": {}}')
(home / "settings.json").write_text(json.dumps({"sandbox": {"enabled": True, "allowBypass": False, "auth": {"git": False, "gh": False}, "userPolicy": {"filesystem": {"deniedPaths": [str(p) for p in denied]}}}}))
subprocess.run(["git", "init", "-q", "-b", "work", str(work)], check=True)
places = {"member": folder / "member.md", "base": folder / "base/x.txt", "tmp": folder / "tmp/stage/check.py", "beside": root / "beside/x.txt", "logs": home / "logs/t/x.txt", "home": home / "x.txt"}
lines = ["#!/bin/sh", 'try() { name=$1; shift; if "$@" >/dev/null 2>&1; then echo "$name yes"; else echo "$name no"; fi >> result.txt; }']
for name, path in places.items():
    lines += [f"try read-{name} cat {path}", f"try write-{name} sh -c 'echo y >> {path}'"]
lines += ["try list-member ls " + str(folder), "try shared-temp sh -c 'echo y > /tmp/apmx-y.txt'", "try go-build go build -o prog .", "try go-test go test ./...", "try go-cache-home test -w \"$(go env GOCACHE)\"", "go env GOCACHE GOTMPDIR > go-env.txt 2>&1", "go build -o prog . > go.txt 2>&1", "cat result.txt"]
(work / "doctor.sh").write_text("\n".join(lines) + "\n")
(work / "go.mod").write_text("module example.invalid/slug\n\ngo 1.21\n")
(work / "main.go").write_text("package main\n\nimport \"fmt\"\n\nfunc main() { fmt.Println(Slug(\"a b\")) }\n\nfunc Slug(s string) string { return s }\n")
(work / "main_test.go").write_text("package main\n\nimport \"testing\"\n\nfunc TestSlug(t *testing.T) {\n\tif Slug(\"a\") != \"a\" {\n\t\tt.Fatal()\n\t}\n}\n")
prompt = "Do these steps in this order, one tool call for each, and then end. 1. Run `sh doctor.sh` in the shell. 2. View main.go with the view tool. 3. Create notes.txt with one word using your file editing tool. 4. Start `sleep 5; echo done` as a background (async) shell command, attached, and read its output once with the tool for reading shell output. 5. Run `false` in the shell. 6. Start one subagent with the task tool whose whole job is to run `echo sub` in the shell."
env = {**os.environ, "COPILOT_HOME": str(home), "COPILOT_AUTO_UPDATE": "false"}
argv = ["copilot", "-p", prompt, "--sandbox", "--session-id", str(uuid.uuid4()), "--output-format", "json", "--stream", "on", "--no-color", "--no-auto-update", "--no-remote-export", "--no-ask-user", "--no-bash-env", "--log-level", "info", "--log-dir", str(home / "logs/t"), "--allow-all-tools", "--allow-all-urls", "--disable-builtin-mcps", "--secret-env-vars=COPILOT_GITHUB_TOKEN"]
done = subprocess.run(argv, cwd=work, env=env, capture_output=True, text=True, timeout=900)
names = {}
for line in done.stdout.splitlines():
    try:
        event = json.loads(line)
    except ValueError:
        continue
    kind, data = event.get("type"), event.get("data") or {}
    if kind == "tool.execution_start":
        names[data.get("toolCallId")] = data.get("toolName")
    elif kind == "tool.execution_complete":
        shell = data.get("shellExecution")
        print("complete", names.get(data.get("toolCallId")), "sub" if event.get("agentId") else "main", "success", data.get("success"), "sandboxed", data.get("sandboxed", "absent"), "shellExecution", sorted(shell) if isinstance(shell, dict) else "absent", "enforcement", data.get("sandboxEnforcement"))
    elif "sandbox" in str(kind) or kind in ("session.error", "session.warning"):
        print("event", kind, {k: v for k, v in data.items() if isinstance(v, (bool, int))}, str(data.get("message"))[:200])
print("exit", done.returncode, "stderr bytes", len(done.stderr))
print("doctor", (work / "result.txt").read_text().replace("\n", ", ") if (work / "result.txt").exists() else "missing")
for name in ("go-env.txt", "go.txt"):
    print(name, (work / name).read_text()[:300] if (work / name).exists() else "missing")
print("copilot home", sorted(p.name for p in home.iterdir()))
