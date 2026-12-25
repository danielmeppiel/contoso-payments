"""Sorts every difference between the new program and the second model by its cause."""
import itertools, json, re, sys
from collections import Counter, defaultdict
from common import program, checker, model, tidy_checker

TINY = r"\+?1e-(?:400|999999999)"
FIELDS = {  # what a tiny number stands in: a pattern whose match becomes a plain 0
    "discount": re.compile(rf'(?i)("discount":){TINY}'),
    "quantity of a line": re.compile(rf'(?i)("quantity":)-?{TINY}'),
    "price": re.compile(rf'(?i)("price":"[^"0-9]*){TINY}'),
    "paid": re.compile(rf'(?i)("paid":"[^"0-9]*){TINY}'),
    "exchange rate": re.compile(rf'(?i)("rate":){TINY}'),
    "count": re.compile(rf"(?m)^(C;[^;\n]*;){TINY}"),
    "cost": re.compile(rf"(?m)^(D;(?:[^;\n]*;){{4}}[^;\n0-9]*){TINY}"),
}

def without(fields, text):
    for f in fields:
        text = FIELDS[f].sub(r"\g<1>0", text)
    return text

cases = [json.loads(l) for f in sys.argv[1:] for l in open(f, encoding="utf-8")]
print(f"{len(cases)} differences in all\n")
groups = defaultdict(list)
for c in cases:
    c["args"] = c["args"] or []
    present = [f for f in FIELDS if FIELDS[f].search(c["in"])]
    cause = None
    for size in range(1, len(present) + 1):
        tries = [(s, {**c, "in": without(s, c["in"])}) for s in itertools.combinations(present, size)]
        texts = model([t for _, t in tries])
        for (s, t), want in zip(tries, texts):
            if program("new", t["cmd"], t["args"], t["in"]) == want:
                cause = " + ".join(s); break
        if cause: break
    groups[c["cmd"], cause].append(c)

def lines(a, b):
    a, b = a.split("\n"), b.split("\n")
    return [(x, y) for x, y in itertools.zip_longest(a, b, fillvalue="(nothing)") if x != y]

for (cmd, cause), found in sorted(groups.items(), key=str):
    print(f"######## {cmd}: a tiny number as {cause}: {len(found)}")
    for c in found:
        old = program("old", c["cmd"], c["args"], c["in"])
        got = program("new", c["cmd"], c["args"], c["in"])
        assert got == c["got"]
        whole = tidy_checker(c["cmd"], c["args"], c["in"])
        c["verdict"] = "the new program" if whole == got else "the model" if whole == c["want"] else "nobody"
        if c["verdict"] == "nobody":
            print("   !! nobody:", whole[:60] if whole.startswith("NO ANSWER") else lines(whole, got)[:3])
        same = lambda t: "new" if t == got else "model" if t == c["want"] else t.split("\n")[0] if t.startswith("NO ANSWER") else "neither"
        print(f"-- {c['name']}: exact calculation, all digits = {same(whole)}; old = {same(old)}")
        print("   " + c["in"].replace("\n", "\\n")[:900])
        for a, b in lines(c["want"], got)[:4]:
            print(f"      model {a!r}\n      new   {b!r}")
    print("   Counting every digit, the factory's exact calculation agrees with:", dict(Counter(c["verdict"] for c in found)))
    print("   The old program printed the same as:", dict(Counter("the new program" if program("old", c["cmd"], c["args"], c["in"]) == c["got"] else "the model" if program("old", c["cmd"], c["args"], c["in"]) == c["want"] else "neither (it rounds nothing)" for c in found)))
