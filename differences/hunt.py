"""Looks for an input where the new program is wrong. New generators, not the helper's or the checker's.

Judges: the factory's exact calculation with all digits, the second model, and, where nothing
needs rounding, the old program byte for byte."""
import json, random, sys
from collections import Counter
from datetime import date, timedelta
from fractions import Fraction
from multiprocessing import Pool
from common import program, checker, model, full

N, SEED = int(sys.argv[1]), int(sys.argv[2])
d = random.Random(SEED)
c = d.choice

class Raw(str): pass
def dumps(x):
    if isinstance(x, Raw): return str(x)
    if isinstance(x, dict): return "{" + ",".join(f"{json.dumps(k)}:{dumps(v)}" for k, v in x.items()) + "}"
    if isinstance(x, list): return "[" + ",".join(map(dumps, x)) + "]"
    return json.dumps(x, ensure_ascii=False)

def dec(n, places):  # n in the last place
    s = f"{abs(n):0{places + 1}d}"
    return ("-" if n < 0 else "") + (f"{s[:-places]}.{s[-places:]}" if places else s)

def day(a="2008-01-01", b="2013-12-31"):
    a, b = date.fromisoformat(a), date.fromisoformat(b)
    return (a + timedelta(d.randint(0, (b - a).days))).isoformat()

def quantity():
    return c([lambda: str(d.randint(1, 60)), lambda: str(d.randint(1, 60)), lambda: str(d.randint(60, 12000)), lambda: dec(d.randint(1, 99999), 3), lambda: dec(d.randint(1, 9999), 2),
              lambda: dec(d.randint(1, 999), 1), lambda: c("0.145 0.333 0.0125 12.0005 1.0005 0.0004 3.00".split())])()

def price():
    return c([lambda: dec(d.randint(1, 20000), 2), lambda: dec(d.randint(1, 20000), 2), lambda: dec(d.randint(1, 9999), 3), lambda: dec(d.randint(1, 99999), 4), lambda: f"{d.randint(1, 9)},{d.randint(0, 999):03d}.{d.randint(0, 99):02d}",
              lambda: str(d.randint(1, 900)), lambda: dec(d.randint(1, 99) * 10 + 5, 3), lambda: "£" + dec(d.randint(1, 9000), 2)])()

LISTED = {k: v[3] for k, v in full.LIST.items()}
def item():
    it, q = {}, quantity()
    if d.random() < .4:
        code = c(sorted(LISTED)); it["code"] = c([code, code, code.lower()])
        if d.random() < .4: q = dec(max(1, c(LISTED[code])[0] * 1000 + d.randint(-2, 2)), 3)
        if d.random() < .2: it["name"] = "Special"
        if d.random() < .2: it["tax"] = c("SRZFQ")
    else:
        it |= {"name": f"Part {d.randint(1, 999)}", "price": price(), "tax": c(["S", "S", "R", "Z", "F", "", "X"])}
        if d.random() < .12:  # a limit or a half penny is reached exactly, or missed by the last digit
            total, places = c([(1000, 4), (10000, 4), (50, 3), (1250, 4), (2000, 4), (12500, 4)])
            n = c([1, 2, 4, 5, 8, 10]); q = str(n)
            it["price"] = dec(total * 10**places // n + c([-1, 0, 0, 0, 1]), places)
    if d.random() < .06: q = "-" + q
    it["quantity"] = Raw(q)
    if d.random() < .4: it["discount"] = Raw(c("5 10 12.5 20 33 33.33 2.5 7.5 50 0.5 99.9 100 0 17.25 1.125".split()))
    return it

def clean():
    """Nothing to round, most of the time: today's program is the measure."""
    it = {"name": "Part", "quantity": Raw(c("1 2 5 10 40 100 -5 2.5 0".split())), "price": f"{d.randint(1, 90)}.{c(['00', '20', '40', '60', '80'])}", "tax": c("SRZ")}
    return it if d.random() < .7 else {"code": c(sorted(LISTED)), "quantity": Raw(c("100 200 1000 2000 10000".split()))}

def bill():
    make = clean if d.random() < .3 else item
    items = [make() for _ in range(c([1, 1, 2, 2, 3, 4, 6, 12]))] if d.random() < .98 else []
    o = {"number": str(d.randint(1, 9999)), "date": c([day(), day(), "2008-11-30", "2008-12-01", "2010-01-01", "2011-01-03", "2011-01-04", "2024-02-29"]), "account": c(["K1", ""]), "customer": c(["Dock 9", "Müller & Söhne"]), "agent": c(["", "Jones"]), "class": c(["", "", "A", "B", "C", "D"]), "items": items}
    if items and d.random() < .55:
        o["returned"] = []
        for _ in range(c([1, 1, 2, 3])):
            n = d.randint(1, len(items)); r = {"line": c([n, n, n, n, len(items) + 1, 0])}
            if d.random() < .8:
                had = Fraction(str(items[n - 1]["quantity"]))
                r["quantity"] = Raw(c([quantity(), "1", "2", "0.5", str(items[n - 1]["quantity"]), dec(int(abs(had) * 1000) * d.randint(1, 9) // 10, 3), "0", "-1"]))
            o["returned"].append(r)
    if d.random() < .5: o["paid"] = c([dec(d.randint(0, 500000), 2), dec(d.randint(0, 500000), 3), "10", "1,250.00", "£99.99", "(12.345)", "-3.5", str(d.randint(1, 1500000)), "1,000,000"])
    if d.random() < .3: o["collected"] = True
    if d.random() < .5:
        o["currency"] = c(["EUR", "USD", "NOK", "JPY", "JPY", "GBP"])
        if d.random() < .6: o["rate"] = Raw(c(["1.1732", "1.55", "9.125", "129.5", "0.5", "2.5", "1.25", "0", "1000", "0.01", "1.05", dec(d.randint(200, 2000000), 4)]))
    return "bill", [], dumps(o)

def amount(most=500000, sign=.35):
    s = c([lambda: dec(d.randint(0, most), 2), lambda: dec(d.randint(0, most), 2), lambda: str(d.randint(0, most // 100)), lambda: dec(d.randint(0, most), 1), lambda: dec(d.randint(0, most) * 10 + 5, 3), lambda: dec(d.randint(0, most), 4)])()
    return Raw(("-" if d.random() < sign and s.strip("0.") else "") + s)

def account():
    today = date.fromisoformat(day("2009-01-01", "2025-12-31"))
    a = {"account": "M12", "customer": "Miller", "date": today.isoformat(), "opening": amount()}
    a["entries"] = [{"date": day("2011-05-01", "2011-05-20"), "text": c(["Invoice", "Your cheque, thank you very much", "Überweisung"]), "amount": amount()} for _ in range(c([0, 1, 3, 14, 15, 16, 30, 31, 46]))]
    if d.random() < .85:
        a["overdue"] = [{"number": str(n), "due": (today - timedelta(c([-3, 0, 1, 2, 30, 31, 60, 61, 90, 91, 365, 366, d.randint(1, 900), d.randint(1, 5500)]))).isoformat(), "amount": c([amount(sign=.05), Raw(c(["36.5", "73", "365", "109.5", "182.5", "7300", "3650"]))])} for n in range(d.randint(1, 6))]
    return "account", [], dumps(a)

def plan():
    months = d.randint(1, 36)
    n = c([lambda: d.randint(1, 3000000), lambda: d.randint(100, 9000) * 20, lambda: months * 1000 + d.randint(-5, 5), lambda: round(months * 1000 / 1.025) + d.randint(-3, 3)])()
    s = dec(max(n, 0), 2) + c(["", "", "", "5", "4", "49", "51", "6"])
    return "plan", [], dumps({"customer": "Boat Club", "amount": Raw(s), "months": months, "start": day("2010-01-01", "2012-12-31")})

def stock():
    today, rows = c(["2011-12-31", "2012-02-29", "2012-03-01", day("2010-01-01", "2013-01-01")]), []
    for n in range(d.randint(1, 6)):
        total = 0
        for _ in range(d.randint(1, 5)):
            q = c([d.randint(0, 200) * 1000, d.randint(0, 99999), d.randint(0, 999), d.randint(1, 9) * 100]); total += q
            y, md = int(today[:4]), today[5:]
            came = c([day("2006-01-01", "2012-12-31"), day("2006-01-01", "2012-12-31"), *([f"{y - 2}-{md}", f"{y - 4}-{md}"] if md != "02-29" else [])])
            if came[5:] == "02-29": came = came[:8] + "28"  # the checker counts years from there in another way
            cost = c([dec(d.randint(0, 9999), 2), dec(d.randint(1, 99999), 4), dec(d.randint(1, 9999), 3), "1,250.00", "-" + dec(d.randint(1, 999), 2)])
            rows.append(f"D;ART{n};Goods {n};{came};{dec(q, 3)};{cost};{c(['GBP', '', 'EUR', 'USD', 'NOK', 'JPY'])}")
        if d.random() < .93: rows.append(f"C;ART{n};{c([dec(total, 3), dec(total, 3), dec(total + 1, 3), dec(max(0, total - 1), 3), dec(d.randint(0, total + 500), 3), dec(d.randint(0, 9999), 4), dec(total * 10 + c([1, 4, 5, 6]), 4)])}")
    return "stock", [today], "\n".join(rows) + "\n"

def comma(n): return dec(n, 2).replace(".", ",")
def period():
    rows = []
    for n in range(c([0, 1, 3, 10, 30, 80])):
        kind, when = c(["", "", "", "C", "P", "K"]), day("2010-10-01", "2011-12-31")
        net = c([d.randint(0, 300000), d.randint(0, 400), d.randint(0, 5000) * 50, 500000, 2000000, d.randint(0, 9000) * 100, 499999, 2000050]) * c([1, 1, 1, -1])
        if kind == "K" and d.random() < .85:
            rows.append(f"K{n};{when};;;;;{comma(c([net, 3 * (2 * d.randint(0, 20000) + 1)]))}"); continue
        tax = round(Fraction(net) * c([Fraction(1, 5), Fraction(1, 20), 0, Fraction(175, 1000)]))
        rows.append(f"{kind}{n};{when};{c(['M12', 'K1', 'K2', 'T9', 'A', 'B', 'C', ''])};{c(['', 'Jones', 'Reed', 'Webb'])};{comma(net)};{comma(tax)};{comma(net + tax + c([0, 0, 0, 0, 1, -1]))}")
    return "period", c([["tax", c(["2010-4", "2011-1", "2011-2", "2011-3", "2011-4"])], ["year", "2011"], ["year", "2010"], ["commission", f"2011-{d.randint(1, 12):02d}"]]), "".join(r + "\n" for r in rows)

def receipts():
    inv = [(1000 + n, c("ABC"), c([d.randint(1, 90000), d.randint(1, 12), 5000])) for n in range(d.randint(0, 9))]
    text = [f"{n};{a};{day('2011-04-01', '2011-04-09')};{c([dec(p, 2), f'{p // 100:,}.{p % 100:02d}'])}{c(['', '', '', '', '5', '4'])}" for n, a, p in inv]
    pays, total = [], 0
    for _ in range(d.randint(0, 9)):
        n, _, p = c(inv) if inv else (1, "", 700)
        p = max(0, p + c([0, 0, 0, 1, -1, 4, 5, 6, -4, -5, -6, 5005, 60000, -p // 2])); s = c([1, 1, 1, 1, 1, -1])
        total += s * p; pays.append(f"1105{d.randint(1, 31):02d} {'C' if s > 0 else 'D'} {p:011d} {c([f'INV {n}', f'{n}', 'THANKS', f'RE:{n}/{n + 1}'])}")
    return "receipts", [], "\n".join([*text, "HDR HARBOUR   110531", *pays, f"TRL {len(pays):05d} {'D' if total < 0 else 'C'} {abs(total):011d}"]) + "\n"

def spoilt():
    """A good input with one to three slips of the pen: is it still refused, or accepted, as before?"""
    cmd, args, t = c([bill, bill, account, plan, stock, period, receipts])()
    for _ in range(c([1, 1, 2, 3])):
        if not t: break
        i = d.randrange(len(t)); j = min(len(t), i + c([0, 1, 1, 2, 5]))
        t = t[:i] + c(["", "", c('0123456789'), c('-+.,;:"{}[]()_ eExXpP£\n\r\t'), "null", "1e3", "1e-3", "-", "0", "00", "true", '""', t[i:j] * 2, "NaN", "[]", "{}", "1e400", "0x1p3"]) + t[j:]
    return cmd, args, t

def judge(case):
    kind, (cmd, args, text), want = case
    new = program("new", cmd, args, text); out = []
    old = program("old", cmd, args, text)
    if new != want: out.append("second model")
    if (new == "refused") != (old == "refused") or new.startswith(("EXIT", "TOOK")): out.append("old program: refusing")
    rounded = half = None
    if kind != "spoilt" and new != "refused" and old != "refused":
        if cmd != "receipts":
            exact, rounded, half = checker("full", cmd, args, text)
            if rounded is None or exact.replace("-0,00", "0,00") != new.replace("-0,00", "0,00"): out.append("checker" if rounded is not None else exact.split("\n")[0])
        if (rounded is False) and old != new: out.append("old program: nothing rounded")
    return kind, new == "refused", rounded, half, out, new, old

if __name__ == "__main__":
    makers = {"bill": bill, "account": account, "plan": plan, "stock": stock, "period": period, "receipts": receipts, "spoilt": spoilt}
    share = {"bill": 3, "stock": 2, "spoilt": 4}
    todo = [(k, m()) for k, m in makers.items() for _ in range(N * share.get(k, 1))]
    wants = model([dict(cmd=t[0], args=t[1], **{"in": t[2]}) for _, t in todo])
    assert len(wants) == len(todo)
    count, shown = Counter(), Counter()
    with Pool() as pool:
        for (kind, t), want, r in zip(todo, wants, pool.imap(judge, [(k, t, w) for (k, t), w in zip(todo, wants)], 64)):
            _, no, rounded, half, out, new, old = r
            count[kind, "tried"] += 1; count[kind, "refused"] += no
            count[kind, "with a rounding"] += bool(rounded); count[kind, "with an exact half"] += bool(half); count[kind, "nothing rounded, compared with old"] += rounded is False
            for o in out:
                count[kind, "DIFFERS FROM " + o] += 1; shown[kind, o] += 1
                if shown[kind, o] <= 6:
                    print(f"---- {kind} differs from {o}\nINPUT {t[0]} {t[1]} {t[2][:1500]!r}")
                    other = want if o == "second model" else old if o.startswith("old") else checker("full", *t)[0]
                    a, b = other.split("\n"), new.split("\n")
                    for x, y in [(x, y) for x, y in zip(a + ["(nothing)"] * 9, b + ["(nothing)"] * 9) if x != y][:4]: print(f"   it   {x!r}\n   new  {y!r}")
    for k in makers: print(f"==== {k}, seed {SEED}: " + "; ".join(f"{n} {what}" for (kk, what), n in count.items() if kk == k and n))
