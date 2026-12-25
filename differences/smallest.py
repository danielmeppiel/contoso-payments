"""One smallest input for each cause, and other telling ones, with what everybody prints."""
import json, itertools
from common import program, checker, model

def bill(items, **more):
    return "bill", [], json.dumps({"number": "1", "date": "2011-05-03", "customer": "X", "items": items, **more}).replace('"#', "").replace('#"', "")
raw = lambda s: f"#{s}#"
part = lambda q, p, **m: {"name": "Part", "quantity": q, "price": p, "tax": "Z", **m}
CASES = [
 ("A discount 1e-400 on an exact half penny", *bill([part(1, "1.015", discount=raw("1e-400"))], collected=True)),
 ("A' the same without the discount", *bill([part(1, "1.015")], collected=True)),
 ("A'' a discount that floating point can hold: 1e-9", *bill([part(1, "1.015", discount=raw("1e-9"))], collected=True)),
 ("B line of 1e-400, returned", *bill([part(raw("1e-400"), "10")], returned=[{"line": 1}])),
 ("B' line of 1e-300, returned", *bill([part(raw("1e-300"), "10")], returned=[{"line": 1}])),
 ("B'' line of 0, returned", *bill([part(0, "10")], returned=[{"line": 1}])),
 ("C count of 1e-400 where nothing was delivered", "stock", ["2011-12-31"], "D;A;Rope;2011-01-01;0;1.00;GBP\nC;A;1e-400\n"),
 ("C' count of 0.0001 where nothing was delivered", "stock", ["2011-12-31"], "D;A;Rope;2011-01-01;0;1.00;GBP\nC;A;0.0001\n"),
 ("D cost 1e-400 beside an exact half penny", "stock", ["2011-12-31"], "D;A;Rope;2011-01-01;1;1.025;GBP\nD;A;Rope;2011-01-02;1;1e-400;GBP\nC;A;2\n"),
 ("E returned quantity 1e-400", *bill([part(1, "10")], returned=[{"line": 1, "quantity": raw("1e-400")}])),
 ("E' returned quantity 1e-300", *bill([part(1, "10")], returned=[{"line": 1, "quantity": raw("1e-300")}])),
 ("F exchange rate 1e-400", *bill([part(1, "100")], currency="EUR", rate=raw("1e-400"))),
 ("F' exchange rate 1e-300", *bill([part(1, "100")], currency="EUR", rate=raw("1e-300"))),
 ("G count half a gram over", "stock", ["2011-12-31"], "D;A;Saffron;2011-01-01;10;2000.00;GBP\nC;A;10.0004\n"),
 ("G' the same at the scales' three digits", "stock", ["2011-12-31"], "D;A;Saffron;2011-01-01;10;2000.00;GBP\nC;A;10.001\n"),
 ("G'' cut in two by a delivery", "stock", ["2011-12-31"], "D;A;Saffron;2011-01-01;5.0004;2000.00;GBP\nD;A;Saffron;2011-02-01;5;1000.00;GBP\nC;A;5.0004\n"),
 ("H discount of 100.0000000000000000001", *bill([part(3, "10", discount=raw("100.0000000000000000001"))])),
 ("I 49.99999999999999999999 metres of cloth", *bill([{"code": "CLOTH", "quantity": raw("49.99999999999999999999")}])),
 ("J volume limit missed by a hair", *bill([part(3, "333.33333333")])),
 ("L correction of two pence", *bill([part(-1, "0.02", tax="S")])),
 ("K statement entry of -0.004", "account", [], '{"date":"2011-05-31","account":"A","customer":"X","entries":[{"date":"2011-05-02","text":"E","amount":-0.004}]}'),
]
answers = model([dict(cmd=c, args=a, **{"in": t}) for _, c, a, t in CASES])
for (name, cmd, args, text), want in zip(CASES, answers):
    who = {"old": program("old", cmd, args, text), "new": program("new", cmd, args, text), "model": want}
    who["checker as is"], who["checker, all digits"] = (checker(w, cmd, args, text)[0] for w in ("as is", "full"))
    print(f"\n######## {name}\nINPUT {' '.join([cmd, *args])} {text!r}")
    split = {k: v.split("\n") for k, v in who.items()}
    rows = [r for r in itertools.zip_longest(*split.values(), fillvalue="(nothing)") if len(set(r)) > 1]
    if not rows: print("   all five print the same")
    for k, r in zip(split, rows[0] if rows else []): print(f"   {k:20} {r!r}")
    due = {k: next((l.split()[-1] for l in v if l.startswith(("PLEASE", "WE OWE", "TOTAL  "))), "-") for k, v in split.items()}
    print("   to pay, or total:", due)
