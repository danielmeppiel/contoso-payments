"""Shared: runs the programs, and the factory's own exact calculation with all digits kept."""
import importlib.util, json, re, subprocess
from fractions import Fraction

def load(path="check.py"):
    spec = importlib.util.spec_from_file_location("check", path)
    m = importlib.util.module_from_spec(spec); spec.loader.exec_module(m)
    return m

class Digits(str):
    """A number of the JSON, exactly as written. The checker itself reads a float: 1e-400 is 0 there."""
    def __format__(self, spec):
        return re.sub(r"\.0$", "", repr(float(self))) if spec == "g" else super().__format__(spec)
    def __bool__(self): return float(self) != 0

class ExactJson:
    dumps = staticmethod(json.dumps)
    @staticmethod
    def loads(t): return json.loads(t, parse_float=Digits)

as_is, full = load(), load()
full.json = ExactJson
# The rows of the program's own price list that the checker leaves out.
full.LIST = {**full.LIST, "ROPE08": ("Rope, 8 mm", "S", 1, [(0, "1.85")]), "CHAIN": ("Anchor chain, metre", "S", 1, [(0, "14.60")]),
  "RIVET": ("Copper rivet", "S", 100, [(0, "3.60")]), "WICK": ("Lamp wick", "R", 100, [(0, "12.40")]),
  "ALMANAC": ("Nautical almanac", "Z", 1, [(0, "24.00")]), "VARNISH": ("Boat varnish, litre", "S", 1, [(0, "21.35")]),
  "CLOTH": ("Sail cloth, metre", "S", 1, [(0, "8.80"), (50, "8.15")])}

def program(which, cmd, args, text):
    try:
        p = subprocess.run([f"bin/{which}/{cmd}", *args], input=text.encode("utf-8", "surrogateescape"), capture_output=True, timeout=60)
    except subprocess.TimeoutExpired:
        return "TOOK TOO LONG"
    if p.returncode == 0: return p.stdout.decode("utf-8", "replace")
    return "refused" if p.returncode == 1 and not p.stdout else f"EXIT {p.returncode} {p.stdout[:200]!r}"

def checker(which, cmd, args, text):
    """(text, rounded, half), or None where it has no answer."""
    m = {"as is": as_is, "full": full}[which]
    try: return m.expected([cmd, *args], text)
    except Exception as e: return (f"NO ANSWER: {type(e).__name__} {e}", None, None)

def model(cases):
    with open("cases.tmp", "w", encoding="utf-8") as f:
        for c in cases: f.write(json.dumps({k: c[k] for k in ("cmd", "args", "in")}) + "\n")
    p = subprocess.run(["bin/model"], env={"CASES": "cases.tmp", "PATH": ""}, capture_output=True, check=True)
    return [json.loads(l) for l in p.stdout.decode("utf-8").splitlines()]
