"""Every number of months, every penny around the smallest instalment, and what big files cost."""
import json, time
from multiprocessing import Pool
from fractions import Fraction
from common import program, checker

def one(t):
    n, places, m = t
    text = f'{{"customer":"X","amount":{n // 10**places}.{n % 10**places:0{places}d},"months":{m},"start":"2011-06-30"}}'
    old, new = program("old", "plan", [], text), program("new", "plan", [], text)
    if (old == "refused") != (new == "refused"): return text, "refused differently"
    if new != "refused":
        if checker("full", "plan", [], text)[0] != new: return text, "checker differs"
        parts = [Fraction(l.split()[4].replace(",", "")) for l in new.split("\n") if l[:2].strip().isdigit() and len(l.split()) == 6]
        if len(parts) != m or min(parts) < 10: return text, f"an instalment below 10: {min(parts, default=None)}"
def cases():
    for m in range(1, 37):
        least = m * 1000 if m <= 6 else m * 100000 / 102.5
        for n in range(int(least) - 25, int(least) + 26): yield n, 2, m
        for n in range(int(least * 10) - 40, int(least * 10) + 41): yield n, 3, m
        for n in range(-30, 31): yield round(m * 10**7 / (1 if m <= 6 else 1.025)) + n, 6, m
if __name__ == "__main__":
    todo = list(cases())
    with Pool() as p: bad = [r for r in p.imap(one, todo, 32) if r]
    print(f"plans around the smallest instalment: {len(todo)} tried, {len(bad)} wrong", *bad[:10], sep="\n")
    big = {
      "bill, 5,000 lines": ("bill", [], json.dumps({"number": "1", "date": "2011-05-03", "customer": "X", "items": [{"name": "P", "quantity": 1.337, "price": "3.1415", "tax": "S", "discount": 12.5}] * 5000})),
      "stock, 20,000 deliveries of one item in five moneys": ("stock", ["2011-12-31"], "".join(f"D;A;Rope;2011-01-{i % 28 + 1:02d};{i % 9}.{i % 1000:03d};{i % 7}.{i % 10000:04d};{['GBP','EUR','USD','NOK','JPY'][i % 5]}\n" for i in range(20000)) + "C;A;70000.123\n"),
      "ledger, 200,000 rows": ("period", ["year", "2011"], "".join(f"K{i};2011-{i % 12 + 1:02d}-03;;;;;{i % 900}.{i % 100:02d}\n".replace(".", ",") for i in range(200000))),
      "bill, a quantity with 100,000 digits": ("bill", [], '{"number":"1","date":"2011-05-03","customer":"X","items":[{"name":"P","quantity":1.' + "3" * 100000 + ',"price":"2.00"}]}'),
    }
    for name, (cmd, args, text) in big.items():
        took = {}
        for w in ("old", "new"):
            t = time.time(); r = program(w, cmd, args, text); took[w] = f"{time.time() - t:.2f} s" + (" REFUSED" if r == "refused" else " " + r[:20] if r.startswith(("TOOK", "EXIT")) else "")
        print(name, took)
