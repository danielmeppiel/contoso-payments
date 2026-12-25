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

# The checker reads tidy inputs only. This gives it an untidy one the way Go's JSON reads it: names in
# any case, the last of two equal ones, null for nothing. No number is changed.
EMPTY = {"quantity": 0, "discount": 0, "price": "", "code": "", "name": "", "tax": "", "line": 0}
def tidy(pairs):
    out = {}
    for k, v in pairs:
        if v is not None: out[k.lower()] = v
    return out

def tidy_loads(text):
    o = json.loads(text, parse_float=Digits, object_pairs_hook=tidy)
    if "items" in o or "date" in o:
        o = {"number": "", "customer": "", "items": [], "returned": [], **o}
        o["items"] = [{**EMPTY, **i} for i in o["items"]]
        o["returned"] = [{**EMPTY, **r} for r in o["returned"]]
        if not o.get("currency"): o.pop("currency", None)
        if "rate" in o and float(o["rate"]) == 0: del o["rate"]
    return o

def untidy_number(x):
    text = str(x).strip().replace(",", "").replace("£", "").replace("_", "")
    minus = text.startswith("(")
    text = text.strip("()")
    text = re.sub(r"(?i)e-0*[1-9]\d{4,}$", "e-5000", text)  # Fraction would work for days on 1e-999999999
    n = Fraction(float.fromhex(text)) if "0x" in text.lower() else Fraction(text)
    return -n if minus else n

def tidy_checker(cmd, args, text):
    m = load(); m.LIST, m.exact = full.LIST, untidy_number
    m.json = type("J", (), {"loads": staticmethod(tidy_loads), "dumps": staticmethod(json.dumps)})
    if cmd == "stock": text = "\n".join(l.strip() for l in text.splitlines() if l.strip()) + "\n"
    try: return m.expected([cmd, *args], text)[0]
    except Exception as e: return f"NO ANSWER: {type(e).__name__} {e}"
