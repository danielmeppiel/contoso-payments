"""How large may a repository and a change be for `apmx check --change` and the gate? Made-up files.

usage: size.py WORK FILES CHANGED MIB_OF_CHANGE LABEL
Prints times, peak memory, sizes and function names only.
"""
import json, os, resource, subprocess, sys, threading, time
from pathlib import Path

work, files, changed, mib, label = Path(sys.argv[1]) / sys.argv[5], int(sys.argv[2]), int(sys.argv[3]), float(sys.argv[4]), sys.argv[5]
repo, factory = work / "repo", work / "factory"
repo.mkdir(parents=True)
env = {**os.environ, **{f"GIT_{w}_{k}": v for w in ("AUTHOR", "COMMITTER") for k, v in (("NAME", "ana"), ("EMAIL", "ana@example.invalid"))}}
git = lambda *a: subprocess.run(["git", "-C", str(repo), *a], check=True, env=env, capture_output=True, text=True).stdout.strip()


def run(name, argv, cwd=work):
    began, peak, log = time.monotonic(), 0, work / f"{name}.log"
    with log.open("wb") as out:
        child = subprocess.Popen(argv, cwd=cwd, env=env, stdout=out, stderr=out)
        while child.poll() is None:
            rows = [tuple(map(int, l.split())) for l in subprocess.run(["ps", "-axo", "pid=,ppid=,rss="], capture_output=True, text=True).stdout.splitlines()]
            tree = {child.pid}
            for _ in range(6):
                tree |= {p for p, parent, _r in rows if parent in tree}
            peak = max(peak, sum(r for p, _q, r in rows if p in tree))
            time.sleep(0.5)
    print(f"{label} {name}: exit {child.returncode}, {time.monotonic() - began:.0f} s, peak {peak // 1024} MB", flush=True)
    return child.returncode, log.read_text(errors="replace")


line = "made-up line number {} of file {}, about oranges and lemons in crates\n"
for n in range(files):
    path = repo / f"src/part{n // 1000:03}/group{n % 1000 // 50:02}/module_{n:06}.txt"
    if n % 1000 == 0 or n % 50 == 0:
        path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text("".join(line.format(i, n) for i in range(12)))
(repo / "checks").mkdir()
(repo / "checks/check.py").write_text("from pathlib import Path\nassert Path('changes.diff').stat().st_size\n")
(repo / "job.contract.md").write_text("---\nproduces: changes.diff\nverify:\n  applies: git apply changes.diff && python3 -B checks/check.py\n---\nMade up.\n")
subprocess.run(["cp", "-a", str(repo), str(factory)], check=True)
git("init", "-q", "-b", "main"), git("config", "gc.auto", "0"), git("add", "-A"), git("commit", "-q", "-m", "base")
base = git("rev-parse", "HEAD")
env.update(APMX_BASE_REPOSITORY="made/up", APMX_BASE_COMMIT=base)
extra = max(1, int(mib * 1024 * 1024 / changed / 70))
for n in range(0, changed):
    n = n * (files // changed)
    path = repo / f"src/part{n // 1000:03}/group{n % 1000 // 50:02}/module_{n:06}.txt"
    path.write_text(path.read_text() + "".join(line.format(f"new {i}", n) for i in range(extra)))
git("add", "-A"), git("commit", "-q", "-m", "change")
head = git("rev-parse", "HEAD")
patch = len(subprocess.run(["git", "-C", str(repo), "diff", "--full-index", base, head], capture_output=True).stdout)
print(f"{label}: {files} files, {sum(p.stat().st_size for p in factory.rglob('*') if p.is_file()) / 2**20:.0f} MiB; {changed} changed, patch {patch / 2**20:.1f} MiB", flush=True)
profile = ["-m", "cProfile", "-o", str(work / "prof")] if os.environ.get("PROFILE") == "yes" else []
code, text = run("check", [sys.executable, *profile, "-m", "apmx", "check", "--change", str(repo), base, head, str(factory)])
receipts = list(factory.glob(".apm/*/*/receipt.intoto.jsonl"))
if not receipts:
    print("  NO RECEIPT; it says:", " | ".join(l.strip() for l in text.splitlines() if l.strip())[-700:])
elif profile:
    import pstats, io
    stream = io.StringIO()
    pstats.Stats(str(work / "prof"), stream=stream).sort_stats("cumulative").print_stats(130)
    for l in stream.getvalue().splitlines():
        if "(" in l and l.strip()[:1].isdigit():
            part = l.split(None, 5)
            print("   ", part[0], part[1], part[3], part[5].split("site-packages/")[-1][-100:])
print("  disk used by the run:", subprocess.run(["du", "-sm", str(factory / ".apm")], capture_output=True, text=True).stdout.split()[:1], "MiB")
if receipts:
    print(f"  receipt {receipts[0].stat().st_size / 1024:.0f} KiB")
    run("audit-offline", ["apmx", "audit", str(receipts[0]), "--offline"])
    code, text = run("signer-compares-with-git", ["apmx", "audit", str(receipts[0]), "--offline", "--change", str(repo), base, head, ""])
    print("   ", next((l for l in text.splitlines() if "Outputs" in l), "?")[:150])
    with open(os.environ["GITHUB_OUTPUT"], "a") as out:
        out.write(f"receipt={receipts[0]}\nrepository={repo}\nbase={base}\nhead={head}\n")
