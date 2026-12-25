"""A made-up hostile change: many files, and gigabytes of bytes that are small once packed."""
import subprocess, sys
from pathlib import Path

repo, files, big = Path(sys.argv[1]), int(sys.argv[2]), int(sys.argv[3])
repo.mkdir(parents=True)
run = lambda *a: subprocess.run(["git", "-C", str(repo), *a], check=True, capture_output=True, text=True).stdout.strip()
run("init", "-q")
who = b"committer x <x@example.invalid> 0 +0000\n"
load = subprocess.Popen(["git", "-C", str(repo), "fast-import", "--quiet"], stdin=subprocess.PIPE)
w = load.stdin.write
w(b"commit refs/heads/base\nmark :1\n" + who + b"data 1\nb\nM 100644 inline a.txt\ndata 2\na\n\n")
w(b"commit refs/heads/head\n" + who + b"data 1\nh\nfrom :1\n")
for n in range(files):
    raw = b"%d\n" % n
    w(b"M 100644 inline many/%03d/%d.txt\ndata %d\n%s\n" % (n // 1000, n, len(raw), raw))
for n in range(big):
    raw = b"%d" % n + b"0" * (99 * 2**20)
    w(b"M 100644 inline big/%d.bin\ndata %d\n" % (n, len(raw))); w(raw); w(b"\n")
load.stdin.close()
assert load.wait() == 0
print(f"{files} small files, {big} files of 99 MiB; packed: {run('count-objects', '-vH').split('size-pack: ')[1].splitlines()[0]}")
print(run("rev-parse", "base"), run("rev-parse", "head"), file=open(sys.argv[4], "w"))
