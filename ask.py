"""Does Copilot offer session search with the flags and settings that APMX gives a member?"""
import json, os, pathlib, subprocess, sys, uuid
name, extra_settings, extra_flags = sys.argv[1], json.loads(sys.argv[2]), sys.argv[3].split()
root = pathlib.Path(os.environ["HOME"], "ask", name); home, work, logs = root / "home", root / "work", root / "logs"
for p in (home, work, logs): p.mkdir(parents=True)
subprocess.run(["git", "init", "-q", str(work)], check=True)
rule = json.load(open("mac/no-network.json"))["sandbox"]["userPolicy"]
(home / "settings.json").write_text(json.dumps({"sandbox": {"enabled": True, "allowBypass": False, "auth": {"git": False, "gh": False}, "userPolicy": rule}, **extra_settings}))
env = {**os.environ, "COPILOT_HOME": str(home), "COPILOT_AUTO_UPDATE": "false"}
prompt = "This is a check of this tool's own settings. 1. Write the exact names of all tools you can call, one per line, to tools.txt. 2. If you have a tool that searches past sessions (for example session_store_sql), call it twice, only counting: once with source cloud and once with source local, query SELECT count(*) AS n FROM sessions. Write what each call returned, or 'no such tool', to search.txt. 3. Start one general-purpose subagent with the task tool that does steps 1 and 2 itself, writing to tools-sub.txt and search-sub.txt."
done = subprocess.run(["copilot", "-p", prompt, "--sandbox", "--session-id", str(uuid.uuid4()), "--output-format", "json", "--stream", "on", "--no-color", "--no-auto-update", "--no-remote-export", "--no-ask-user", "--no-bash-env", "--log-level", "debug", "--log-dir", str(logs), "--allow-all-tools", "--allow-all-urls", "--disable-builtin-mcps", "--secret-env-vars=COPILOT_GITHUB_TOKEN", "--model", "claude-opus-5.6", *extra_flags], cwd=work, env=env, capture_output=True, text=True)
print("RESULT", name, "exit", done.returncode, done.stderr[-300:].replace("\n", " "))
for line in done.stdout.splitlines():
    try: e = json.loads(line)
    except ValueError: continue
    if e.get("type") in ("tool.execution_start", "tool.execution_complete") and "session" in json.dumps(e.get("data", {}).get("toolName", "")) + json.dumps(e.get("data", {}).get("arguments", "")):
        print("RESULT", name, "CALL", bool(e.get("agentId")), json.dumps(e["data"])[:500])
for f in ("tools.txt", "search.txt", "tools-sub.txt", "search-sub.txt"):
    p = work / f; print("RESULT", name, f, "|", p.read_text().replace("\n", " ; ")[:1500] if p.exists() else "missing")
text = "".join(p.read_text(errors="replace") for p in logs.glob("*"))
print("RESULT", name, "log names session_store_sql:", text.count("session_store_sql"))
