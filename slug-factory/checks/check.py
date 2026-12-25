"""The factory's checks. usage: check.py {plan,tests,behavior}"""

import subprocess
import sys
from pathlib import Path


def apply():
    subprocess.run(["git", "apply", "changes.diff"], check=True)


def plan():
    assert len(Path("plan.md").read_text("utf-8").split()) >= 10, "the plan is empty"


def tests():
    before = Path("test_slug.py").read_bytes()
    apply()
    assert Path("test_slug.py").read_bytes() == before, "the old tests were changed"
    assert Path("test_slug_more.py").exists(), "there are no new tests"
    subprocess.run([sys.executable, "-B", "-m", "unittest", "test_slug", "test_slug_more"], check=True)


def behavior():
    apply()
    code = Path("slug.py").read_text("utf-8")
    space: dict = {}
    exec(compile(code, "slug.py", "exec"), space)
    cases = {"Two  Words": "two-words", " Edge ": "edge", "a\tb": "a-b", "One": "one", "": "", "A - B": "a-b"}
    wrong = {text: space["slug"](text) for text in cases if space["slug"](text) != cases[text]}
    assert not wrong, f"wrong: {wrong}"


{"plan": plan, "tests": tests, "behavior": behavior}[sys.argv[1]]()
print(f"{sys.argv[1]}: ok")
