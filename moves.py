"""main moves while a large delivery waits: what must run again, and what does it cost? Made-up files.

usage: moves.py check|moves|again|agent|old   (WORK, FILES, CHANGED, MIB, LABEL from the environment)
"""
import json, os, shutil, subprocess, sys, time
from pathlib import Path

label, files, changed, mib = os.environ["LABEL"], int(os.environ["FILES"]), int(os.environ["CHANGED"]), float(os.environ["MIB"])
work = Path(os.environ["RUNNER_TEMP"]) / "size"
repo = work / "repo"
names = {f"GIT_{w}_{k}": v for w in ("AUTHOR", "COMMITTER") for k, v in (("NAME", "ana"), ("EMAIL", "ana@example.invalid"))}
env = {**os.environ, **names}
notes = json.loads((work / "notes.json").read_text()) if (work / "notes.json").exists() else {}


def git(*a):
    return subprocess.run(["git", "-C", str(repo), *a], check=True, env=env, capture_output=True, text=True).stdout.strip()


def commit(message):
    git("add", "-A"), git("commit", "-q", "-m", message)
    return git("rev-parse", "HEAD")


def run(name, argv, cwd, extra):
    began, peak, log = time.monotonic(), 0, work / "out.log"
    with log.open("wb") as out:
        child = subprocess.Popen(argv, cwd=cwd, env={**env, **extra}, stdout=out, stderr=out)
        while child.poll() is None:
            rows = [tuple(map(int, l.split())) for l in subprocess.run(["ps", "-axo", "pid=,ppid=,rss="], capture_output=True, text=True).stdout.splitlines()]
            tree = {child.pid}
            for _ in range(6):
                tree |= {p for p, parent, _r in rows if parent in tree}
            peak = max(peak, sum(r for p, _q, r in rows if p in tree))
            time.sleep(0.3)
    print(f"{label}: {name}: exit {child.returncode}, {time.monotonic() - began:.0f} s, {peak // 1024} MB", flush=True)
    return child.returncode, log.read_text(errors="replace")


def check(name, base, head, program="apmx"):
    factory = work / f"factory-{base[:8]}"
    if factory.exists():
        shutil.rmtree(factory)
    git("worktree", "add", "-q", "--detach", str(factory), base)
    (factory / ".git").unlink(), git("worktree", "prune")
    hidden = {key: "" for key in ("GH_TOKEN", "GITHUB_TOKEN")}
    code, text = run(name, [program, "check", "--change", str(repo), base, head, str(factory)], work, {**hidden, "APMX_BASE_REPOSITORY": "made/up", "APMX_BASE_COMMIT": base})
    receipts = list(factory.glob(".apm/*/*/receipt.intoto.jsonl"))
    assert code == 0 and receipts, text[-600:]
    with open(os.environ["GITHUB_OUTPUT"], "a") as out:
        out.write(f"receipt={receipts[0]}\nrepository={repo}\nbase={base}\nhead={head}\n")


def gate(name, base, head, expected, program="apmx"):
    temp = Path(os.environ["RUNNER_TEMP"])
    (temp / "event.json").write_text(json.dumps({"pull_request": {"number": 1, "base": {"sha": base, "ref": os.environ["GITHUB_REF_NAME"], "repo": {"clone_url": f"{os.environ['GITHUB_SERVER_URL']}/{os.environ['GITHUB_REPOSITORY']}.git"}}, "head": {"sha": head}}}))
    (temp / "policy.yml").write_text(f"factories:\n  require_signed: true\n  signers:\n    - workflow: {os.environ['GITHUB_WORKFLOW_REF'].split('@')[0]}\n      ref: {os.environ['GITHUB_REF']}\n")
    code, text = run(f"GATE {name}", [program, "audit", "--policy", str(temp / "policy.yml")], repo, {"GITHUB_EVENT_NAME": "pull_request", "GITHUB_EVENT_PATH": str(temp / "event.json")})
    shown = False
    for line in text.splitlines():
        if line.startswith("Error"):
            print("     ", line[:260])
        if line[:1] == "[":
            shown = line[4:12].strip() in ("Outputs", "Identity", "VALID", "INVALID", "Not a fa") and "not evaluated" not in line
        if shown and line.strip():
            print("     ", line[:210])
    assert code == expected, f"expected {expected}"


def audit(name, receipt, expected, program="apmx"):
    code, text = run(f"AUDIT {name}", [program, "audit", str(receipt), "--offline"], work, {})
    for part in text.splitlines():
        if part[:1] == "[" and part[4:13].strip() in ("Integrity", "Factory", "Outputs", "VALID   (", "INVALID", "INCOMPLET") or "missing in" in part:
            print("     ", part[:210])
    assert code == expected, f"expected {expected}"


STAND_IN = """#!/usr/bin/env python3
import json, os, shutil, sys
if "--version" in sys.argv: print("copilot stand-in 1.0")
elif sys.argv[-3:] == ["mcp", "list", "--json"]: print('{"mcpServers": {}}')
else:
    shutil.copyfile(os.environ["MADE_PATCH"], "changes.diff")
    print(json.dumps({"type": "result", "exitCode": 0, "sessionId": "stand-in", "usage": {}}))
"""

# The run's number, so that an earlier run's signatures are about other files.
line = "made-up line number {} of file {}, about oranges and lemons in crates, " + os.environ["GITHUB_RUN_ID"] + "\n"
place = lambda n: repo / f"src/part{n // 1000:03}/group{n % 1000 // 50:02}/module_{n:06}.txt"
step = files // changed
what = sys.argv[1]
if what == "check":
    repo.mkdir(parents=True)
    for n in range(files):
        path = place(n)
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text("".join(line.format(i, n) for i in range(12)))
    (repo / "checks").mkdir()
    (repo / "checks/check.py").write_text("from pathlib import Path\nassert Path('changes.diff').stat().st_size\n")
    (repo / "job.contract.md").write_text("---\nproduces: changes.diff\nverify:\n  applies: git apply changes.diff && python3 -B checks/check.py\n---\nMade up.\n")
    git("init", "-q", "-b", "main"), git("config", "gc.auto", "0")
    base = commit("base")
    git("switch", "-q", "-c", "work")
    extra = max(1, int(mib * 1024 * 1024 / changed / 70))
    for n in range(0, changed * step, step):
        path = place(n)
        path.write_text(path.read_text() + "".join(line.format(f"new {i}", n) for i in range(extra)))
    head = commit("the delivery")
    check("CHECK", base, head)
    (work / "notes.json").write_text(json.dumps({"base": base, "head": head, "receipt": str(next((work / f"factory-{base[:8]}").glob(".apm/*/*/receipt.intoto.jsonl")))}))
elif what == "moves":
    base, head = notes["base"], notes["head"]
    gate("nothing moved", base, head, 0)
    git("switch", "-q", "main")
    for n in range(1, 101):
        place(n * step + 1).write_text("main goes on\n")
    other = commit("100 other files")
    gate("main changed 100 other files", other, head, 0)
    git("switch", "-q", "-c", "updated", "work"), git("merge", "-q", "--no-edit", "main")
    gate("the same, main merged into the branch", other, git("rev-parse", "HEAD"), 0)
    git("switch", "-q", "main"), git("checkout", "-q", head, "--", str(place(0)), str(place(step)))
    same = commit("two delivered files, same bytes")
    git("switch", "-q", "-C", "updated", "work"), git("merge", "-q", "--no-edit", "main")
    gate("main has 2 delivered files already, merged", same, git("rev-parse", "HEAD"), 0)
    git("switch", "-q", "-c", "main2", "main"), place(0).write_text("main's own\n")
    gate("main had it at the fork and changed it since", commit("main changes it"), git("rev-parse", "updated"), 1)
    git("switch", "-q", "-c", "side", base), (repo / "side.txt").write_text("x\n"), commit("side")
    git("switch", "-q", "-C", "main2", "main"), git("merge", "-q", "--no-edit", "side")
    git("switch", "-q", "-c", "crossed", "updated"), git("merge", "-q", "--no-edit", "side")
    gate("crossed merges", git("rev-parse", "main2"), git("rev-parse", "HEAD"), 2)
    git("merge", "-q", "--no-edit", "main2")
    gate("crossed merges, then main merged", git("rev-parse", "main2"), git("rev-parse", "HEAD"), 0)
    git("switch", "-q", "main")
    path = place(2 * step)
    path.write_text(path.read_text().replace("line number 1 ", "LINE NUMBER 1 "))
    clash = commit("a delivered file, at another place")
    gate("main changed a delivered file", clash, head, 1)
    git("switch", "-q", "-C", "updated", "work"), git("merge", "-q", "--no-edit", "main")
    merged = git("rev-parse", "HEAD")
    gate("the same, main merged into the branch", clash, merged, 1)
    git("switch", "-q", "-c", "edited", "work")
    for n in range(15):
        (repo / f"extra_{n:02}.txt").write_text("x\n")
    place(0).write_text("edited\n"), place(step).write_text("edited\n"), git("checkout", "-q", base, "--", str(place(3 * step)))
    gate("15 files too many, 1 missing, 2 different", base, commit("later edits"), 1)
    git("switch", "-q", "-c", "squashed", base), git("merge", "-q", "--squash", "edited")
    gate("the same, squashed", base, commit("squashed"), 1)
    check("CHECK AGAIN after merging main", clash, merged)
elif what == "agent":
    base, head = notes["base"], notes["head"]
    with (work / "made.diff").open("wb") as out:
        subprocess.run(["git", "-C", str(repo), "diff", "--full-index", "--no-renames", base, head], check=True, stdout=out)
    print(f"{label}: patch {(work / 'made.diff').stat().st_size / 2**20:.1f} MiB")
    (work / "bin").mkdir()
    (work / "bin/copilot").write_text(STAND_IN), (work / "bin/copilot").chmod(0o755)
    factory = work / "agent"
    git("worktree", "add", "-q", "--detach", str(factory), base)
    (factory / ".git").unlink(), git("worktree", "prune")
    code, text = run("RUN with a stand-in agent", ["apmx", "job.contract.md", "--on", "copilot", "--allow-host-access", "--allow-unproven-inputs"], factory, {"PATH": f"{work / 'bin'}:{os.environ['PATH']}", "MADE_PATCH": str(work / "made.diff"), "GH_TOKEN": "", "GITHUB_TOKEN": ""})
    assert code == 0, text[-900:]
    (receipt,) = factory.glob(".apm/*/*/receipt.intoto.jsonl")
    print("      disk used by the run:", subprocess.run(["du", "-sm", str(factory / ".apm")], capture_output=True, text=True).stdout.split()[0], "MiB; receipt", receipt.stat().st_size // 1024, "KiB")
    audit("with all evidence", receipt, 0)
    from base64 import b64decode
    listed = json.loads(b64decode(json.loads(receipt.read_bytes().splitlines()[0])["payload"]))["subject"][0]["digest"]["sha256"]
    for blob in (receipt.parent / "evidence/sha256").iterdir():
        if blob.name != listed:
            blob.unlink()
    audit("with the list of changes only", receipt, 0)
    (receipt.parent / "evidence/sha256" / listed).unlink()
    audit("without the list of changes", receipt, 2)
elif what == "twice":
    for turn in (1, 2):
        for version in ("OLD", "NEW"):
            check(f"CHECK {turn} {version}", notes["base"], notes["head"], os.environ[f"APMX_{version}"])
elif what == "old":
    base, head = notes["base"], notes["head"]
    gate("of this version", base, head, 0)
    for version in ("090", "091"):
        gate(f"of {version}", base, head, 1, os.environ[f"APMX_{version}"])
        audit(f"of {version}, new receipt", notes["receipt"], 1, os.environ[f"APMX_{version}"])
    audit("of this version, old receipt", os.environ["OLD_RECEIPT"], 1)
else:
    clash = git("rev-parse", "main")
    merged = git("rev-parse", "updated")
    gate("after the second check", clash, merged, 0)
