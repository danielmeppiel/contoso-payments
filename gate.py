"""The gate over a made-up repository: time, peak memory of all processes, disk, and its verdict.

usage: gate.py REPOSITORY BASE HEAD LABEL EXPECTED_EXIT
"""
import json, os, shutil, subprocess, sys, time
from pathlib import Path

repo, base, head, label, expected = sys.argv[1:]
temp = Path(os.environ["RUNNER_TEMP"])
event = temp / "event.json"
event.write_text(json.dumps({"pull_request": {"number": 1, "base": {"sha": base, "ref": os.environ["GITHUB_REF_NAME"]}, "head": {"sha": head}}}))
policy = temp / "apm-policy.yml"
policy.write_text(f"factories:\n  require_signed: true\n  signers:\n    - workflow: {os.environ['GITHUB_WORKFLOW_REF'].split('@')[0]}\n      ref: {os.environ['GITHUB_REF']}\n")
env = {**os.environ, "GITHUB_EVENT_NAME": "pull_request", "GITHUB_EVENT_PATH": str(event)}
began, peak, free = time.monotonic(), 0, shutil.disk_usage(temp).free
least = free
with (temp / "gate.log").open("wb") as out:
    child = subprocess.Popen(["apmx", "audit", "--policy", str(policy)], cwd=repo, env=env, stdout=out, stderr=out)
    while child.poll() is None:
        rows = [tuple(map(int, l.split())) for l in subprocess.run(["ps", "-axo", "pid=,ppid=,rss="], capture_output=True, text=True).stdout.splitlines()]
        tree = {child.pid}
        for _ in range(6):
            tree |= {p for p, parent, _r in rows if parent in tree}
        peak = max(peak, sum(r for p, _q, r in rows if p in tree))
        least = min(least, shutil.disk_usage(temp).free)
        if time.monotonic() - began > float(os.environ.get('LIMIT', 1e9)):
            child.kill()
        time.sleep(0.2)
print(f"{label} gate: exit {child.returncode}, {time.monotonic() - began:.0f} s, peak {peak // 1024} MB, disk {max(0, free - least) // 2**20} MB", flush=True)
print("\n".join("    " + l[:170] for l in (temp / "gate.log").read_text().splitlines() if l[:3] in ("[+]", "[x]", "[!]")))
assert child.returncode == int(expected)
