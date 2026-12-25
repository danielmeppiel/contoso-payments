"""The factory's checks. Each run gets a fresh copy of the project with changes.diff beside it.

usage: check.py {builds,tests-kept,whole-pence,same-output,rounding}
"""

import json
import os
import random
import re
import subprocess
import sys
import tempfile
from decimal import ROUND_HALF_EVEN, Decimal
from pathlib import Path

ROOT = Path.cwd()
WORK = Path(tempfile.mkdtemp())
ENV = {**os.environ, "GOFLAGS": "-mod=mod", "GOTOOLCHAIN": "local", "GOPROXY": "off"}
ENV.setdefault("GOCACHE", str(WORK / "go-cache"))
PENNY = Decimal("0.01")
RATES = {"S": Decimal("0.20"), "R": Decimal("0.05"), "Z": Decimal(0), "F": Decimal("0.125")}


def run(*argv, **options):
    return subprocess.run(argv, cwd=ROOT, env=ENV, capture_output=True, text=True, **options)


def must(what, done):
    if done.returncode:
        raise SystemExit(f"{what} failed:\n{(done.stdout + done.stderr)[-3000:]}")


def apply():
    must("applying the change", run("git", "apply", "changes.diff"))


def build(name):
    must("go build", run("go", "build", "-o", str(WORK / name), "./cmd/bill"))
    return str(WORK / name)


def bill(program, order):
    done = run(program, input=json.dumps(order), timeout=20)
    return done.returncode, done.stdout


def test_names():
    names = set()
    for path in ROOT.rglob("*_test.go"):
        found = re.findall(r"(?m)^func (Test\w+)", path.read_text())
        names |= {(str(path.parent.relative_to(ROOT)), name) for name in found}
    return names


def builds():
    apply()
    must("go build", run("go", "build", "./..."))
    must("go vet", run("go", "vet", "./..."))


def tests_kept():
    before = test_names()
    apply()
    if missing := before - test_names():
        raise SystemExit(f"these tests are gone: {sorted(missing)}")
    must("go test", run("go", "test", "./..."))


def whole_pence():
    apply()
    probe = ROOT / "cmd/zz_probe"
    probe.mkdir()
    (probe / "main.go").write_text(
        'package main\n\nimport (\n\t"fmt"\n\t"reflect"\n\n\t"harbour/money"\n)\n\n'
        "func main() {\n\ta, err := money.Parse(\"1,234.56\")\n"
        '\tfmt.Println(reflect.TypeOf(a).Name(), reflect.ValueOf(a).Kind(), err)\n'
        "\tfmt.Printf(\"%d\\n\", a)\n}\n"
    )
    done = run("go", "run", "./cmd/zz_probe")
    must("reading 1,234.56 as money", done)
    if done.stdout.split() != ["Amount", "int64", "<nil>", "123456"]:
        raise SystemExit("money.Amount is not a whole number of pence (int64)")


ODD = [
    [{"name": "A name that is much too long for the column", "quantity": 1, "price": "12.00", "tax": "S"}],
    [{"name": "Free sample", "quantity": 1, "price": "0", "tax": "S"}, {"name": "Rope", "quantity": 2, "price": "8", "tax": "Z"}],
    [{"name": "Anchor chain", "quantity": 1000, "price": "1,234.00", "tax": "S"}],
    [{"name": "Screw", "quantity": 400, "price": "0.0125", "tax": "R"}],
    [{"name": "Tar", "quantity": 2, "price": "1e3", "tax": "Q"}],
    [{"name": "Credit", "quantity": -3, "price": "4.00", "tax": "S"}],
    [{"name": "Sail cloth", "quantity": 12.125, "price": "8.00", "tax": "S", "discount": 50}],
]


def cases():
    for number, items in enumerate(ODD, 1):
        yield {"number": f"A{number}", "customer": "Odd & Co", "items": items, "returned": [1, 9], "paid": "1.00"}
        yield {"number": f"B{number}", "customer": "Odd & Co", "items": items}
    dice = random.Random(1041)
    for number in range(60):
        items = [
            {
                "name": f"Part {dice.randint(1, 999)}",
                "quantity": dice.randint(1, 90),
                "price": f"{dice.randint(1, 60)}.{dice.choice(['00', '20', '40', '60', '80'])}",
                "tax": dice.choice(["S", "R", "Z"]),
                "discount": dice.choice([0, 0, 10, 50]),
            }
            for _ in range(dice.randint(1, 6))
        ]
        yield {"number": f"C{number}", "customer": "Dock 9", "items": items, "returned": [1], "paid": "10"}


def exact(order):
    """True if no line needs any rounding, so that the old program is right too."""
    for item in order["items"]:
        net, tax = line(item, rounded=False)
        if net != net.quantize(PENNY) or tax != tax.quantize(PENNY):
            return False
    return True


def same_output():
    old = build("old")
    apply()
    new = build("new")
    tried, wrong = 0, []
    for order in cases():
        if not exact(order):
            continue
        tried += 1
        before, after = bill(old, order), bill(new, order)
        if before != after:
            wrong.append((order, before, after))
    print(f"{tried} orders without any rounding compared with today's program")
    if wrong:
        order, before, after = wrong[0]
        lines = zip(before[1].splitlines(), after[1].splitlines() + [""] * 99)
        what = next((number for number, (a, b) in enumerate(lines, 1) if a != b), "the exit code")
        raise SystemExit(
            f"{len(wrong)} orders give customers or accounting something else than today.\n"
            f"First one: {json.dumps(order)}\nFirst difference: line {what}"
        )


def line(item, rounded=True):
    a = Decimal(item["price"].replace(",", "")) * Decimal(str(item["quantity"]))
    a -= a * Decimal(str(item.get("discount", 0))) / 100
    if a >= 10000:
        a -= a * Decimal("0.04")
    elif a >= 1000:
        a -= a * Decimal("0.025")
    if rounded:
        a = a.quantize(PENNY, ROUND_HALF_EVEN)
    tax = a * RATES.get(item["tax"], RATES["S"])
    return a, tax.quantize(PENNY, ROUND_HALF_EVEN) if rounded else tax


def rounding():
    apply()
    new = build("new")
    dice, wrong, tried = random.Random(2011), 0, 0
    for number in range(150):
        items = [
            {
                "name": "Part",
                "quantity": dice.choice([0.5, 1.5, 2.5, 0.25, 3, 7]),
                "price": f"{dice.randint(0, 40)}.{dice.randint(1, 99):02d}",
                "tax": dice.choice(["S", "R", "Z", "F"]),
                "discount": dice.choice([0, 0, 5, 12.5, 50]),
            }
            for _ in range(dice.randint(1, 5))
        ]
        order = {"number": str(number), "customer": "Bank", "items": items}
        lines = [line(item) for item in items]
        net, tax = (sum(column) for column in zip(*lines))
        want = [f"{amount:.2f}".replace(".", ",") for amount in (net, tax, net + tax)]
        code, text = bill(new, order)
        got = text.splitlines()[-1].split(";")[1:4] if code == 0 and text else []
        tried += 1
        wrong += got != want
    print(f"{tried} orders with rounding tried")
    if wrong:
        raise SystemExit(f"{wrong} orders have totals that finance's rule doesn't allow")


if __name__ == "__main__":
    {
        "builds": builds,
        "tests-kept": tests_kept,
        "whole-pence": whole_pence,
        "same-output": same_output,
        "rounding": rounding,
    }[sys.argv[1]]()
    print(f"{sys.argv[1]}: ok")
