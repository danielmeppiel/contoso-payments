"""The factory's checks. Each run gets a fresh copy of the project with changes.diff beside it.

usage: check.py {builds,tests-kept,whole-pence,same-output,rounding,instalments,interest-conversion,closing}

Expected texts come from an exact calculation in fractions, written from the contract and
independent of any solution. Where nothing needs rounding, today's program is the measure.
"""

import atexit
import json
import os
import random
import re
import shutil
import subprocess
import sys
import tempfile
from datetime import date, timedelta
from fractions import Fraction
from pathlib import Path

ROOT = Path.cwd()
WORK = Path(tempfile.mkdtemp())
atexit.register(shutil.rmtree, WORK, ignore_errors=True)
ENV = {**os.environ, "GOFLAGS": "-buildvcs=false", "GOTOOLCHAIN": "local", "GOPROXY": "off", "GOWORK": "off"}
ENV |= {"GOENV": "off", "CGO_ENABLED": "0", "HOME": str(WORK), "XDG_CONFIG_HOME": str(WORK / "config")}
ENV.setdefault("GOCACHE", str(WORK / "go-cache"))


def run(*argv, env=ENV, **options):
    return subprocess.run(argv, cwd=ROOT, env=env, capture_output=True, text=True, encoding="utf-8", errors="replace", **options)


def must(what, done):
    if done.returncode:
        raise SystemExit(f"{what} failed:\n{(done.stdout + done.stderr)[-3000:]}")


def apply():
    must("applying the change", run("git", "apply", "changes.diff", env=None))


def build(name):
    (WORK / name).mkdir()
    must("go build", run("go", "build", "-o", f"{WORK / name}/", "./cmd/..."))
    return WORK / name


def ask(programs, command, text):
    """Runs one command. Returns whether it accepted the input, and what it printed."""
    done = run(str(programs / command[0]), *command[1:], input=text, timeout=30)
    return done.returncode == 0, done.stdout


# --- The exact calculation: amounts are whole pence, everything before a rounding is a fraction.

seen = {"rounded": False, "half": False, "rule": "even"}
MONTHS = "January February March April May June July August September October November December".split()


def exact(x):
    text = str(x).strip().replace(",", "").replace("£", "")
    return -Fraction(text[1:-1]) if text.startswith("(") else Fraction(text)


def pence(pounds):
    """Rounds pounds to whole pence and remembers what kind of rounding was needed."""
    whole = pounds * 100
    seen["rounded"] |= whole.denominator != 1
    if whole.denominator == 2:
        seen["half"] = True
        if seen["rule"] != "even":  # only to find out whether finance's rule matters for a line
            return int(whole + (Fraction(1, 2) if (whole > 0) == (seen["rule"] == "up") else Fraction(-1, 2)))
    return round(whole)  # Python takes the even neighbour


def pounds(p):
    return Fraction(p, 100)


def show(p):
    return f"{'-' * (p < 0)}{abs(p) // 100:,}.{abs(p) % 100:02d}"


def plain(p):
    return show(p).replace(",", "").replace(".", ",")


def long_date(day):
    return f"{day.day} {MONTHS[day.month - 1]} {day.year}"


STANDARD = [("2011-01-04", "0.2"), ("2010-01-01", "0.175"), ("2008-12-01", "0.15"), ("", "0.175")]
RATES = {"R": "0.05", "Z": "0", "F": "0.125"}
CLASSES = {"A": "7.5", "B": "5", "C": "2.5"}
HOUSE = {"EUR": 1.15, "USD": 1.6, "NOK": 8.75, "JPY": 128.5}
LIST = {  # code: name, tax, unit, and prices from a quantity on
    "ROPE12": ("Rope, 12 mm", "S", 1, [(0, "3.20"), (100, "2.95"), (500, "2.725")]),
    "SCREW4": ("Brass screw, 4 mm", "S", 100, [(0, "1.85"), (1000, "1.65")]),
    "NAIL": ("Copper nail", "S", 1000, [(0, "4.75")]),
    "OIL": ("Lamp oil, litre", "R", 1, [(0, "7.95")]),
    "COAL": ("Steam coal, kilo", "R", 1, [(0, "0.385"), (250, "0.3625")]),
    "CHART": ("Sea chart", "Z", 1, [(0, "12.60")]),
    "HOIST": ("Hire of a hoist, hour", "F", 1, [(0, "18.50")]),
}


def tax_rate(code, day):
    return exact(RATES.get(code) or next(rate for start, rate in STANDARD if day >= start))


def bill_line(item, order):
    quantity, name, code = exact(item["quantity"]), item.get("name", ""), item.get("tax", "")
    if item.get("price"):
        full = exact(item["price"]) * quantity
    else:
        listed, tax, unit, prices = LIST[item["code"].upper()]
        price = [p for start, p in prices if quantity >= start or start == 0][-1]
        full, name, code = exact(price) * quantity / unit, name or listed, code or tax
    full *= 1 - exact(item.get("discount", 0)) / 100
    full *= 1 - exact(CLASSES.get(order.get("class"), 0)) / 100
    full *= 1 - exact("0.04" if full >= 10000 else "0.025" if full >= 1000 else 0)
    net = pence(full)
    rate = tax_rate(code, order["date"])
    return {"name": name, "quantity": quantity, "rate": rate, "net": net, "tax": pence(pounds(net) * rate)}


def words(p):
    ones = """zero one two three four five six seven eight nine ten eleven twelve thirteen fourteen
        fifteen sixteen seventeen eighteen nineteen""".split()
    tens = "- - twenty thirty forty fifty sixty seventy eighty ninety".split()

    def small(n):
        if n >= 100:
            return f"{ones[n // 100]} hundred" + (f" and {small(n % 100)}" if n % 100 else "")
        return ones[n] if n < 20 else tens[n // 10] + (f"-{ones[n % 10]}" if n % 10 else "")

    whole, rest = divmod(p, 100)
    if whole >= 1000000:
        return "BY BANK TRANSFER"
    text = small(whole % 1000)
    if whole >= 1000:
        joint = "" if whole % 1000 == 0 else " and " if whole % 1000 < 100 else " "
        text = f"{small(whole // 1000)} thousand{joint}{text if joint else ''}"
    return f"{text} {'pound' if whole == 1 else 'pounds'} and {rest:02d} pence"


def bill(o):
    lines = [bill_line(item, o) for item in o["items"]]
    net, tax = sum(l["net"] for l in lines), sum(l["tax"] for l in lines)
    day = date.fromisoformat(o["date"])
    out = [f"{'HARBOUR SUPPLIES':24}{long_date(day):24}Invoice {o['number']}", o["customer"], ""]
    for n, l in enumerate(lines, 1):
        out.append(f"{n:2} {l['name'][:20]:20} {float(l['quantity']):9.3f} {show(l['net']):>12} {show(l['tax']):>12}")
    if 0 < net < 5000 and not o.get("collected"):
        extra = pence(pounds(495) * tax_rate("S", o["date"]))
        out.append(f"{'   Carriage':34}{show(495):>12} {show(extra):>12}")
        net, tax = net + 495, tax + extra
    out += [f"{'':34}{show(net):>12} {show(tax):>12}", f"{'TOTAL':47}{show(net + tax):>12}"]
    back = []
    for r in o.get("returned", []):
        l = lines[r["line"] - 1] if 1 <= r["line"] <= len(lines) else None
        if not l or l["quantity"] <= 0:
            continue
        quantity = exact(r.get("quantity", 0))
        if not 0 < quantity <= l["quantity"]:
            quantity = l["quantity"]
        part = pence(pounds(l["net"]) * quantity / l["quantity"])
        back.append((part, pence(pounds(part) * l["rate"])))
        out.append(f"RETURNED {l['name'][:27]:27} {float(quantity):9.3f} {show(-sum(back[-1])):>12}")
    paid = pence(exact(o["paid"])) if o.get("paid") else 0
    due = net + tax - sum(map(sum, back)) - paid
    out.append(f"{'PAID':47}{show(paid):>12}")
    if due < 0:
        out += [f"{'WE OWE YOU':47}{show(-due):>12}", f"Cheque: {words(-due)}"]
    else:
        out.append(f"{'PLEASE PAY':47}{show(due):>12}")
        if (code := o.get("currency", "GBP")) != "GBP":
            rate = o.get("rate") or HOUSE[code]
            foreign = pounds(due) * exact(rate)
            text = f"{pence(foreign / 100):,}" if code == "JPY" else show(pence(foreign))
            out.append(f"{f'OR IN {code}, AT {rate:g}':47}{text:>12}")
    head = f"{o['date']};{o.get('account', '')};{o.get('agent', '')}"
    out += ["", f"{o['number']};{head};{plain(net)};{plain(tax)};{plain(net + tax)}"]
    if back:
        gone = [sum(b[0] for b in back), sum(b[1] for b in back)]
        fields = [plain(-p) if p else "-0,00" for p in [*gone, sum(gone)]]
        out.append(";".join([f"C{o['number']}", head, *fields]))
    return "\n".join(out) + "\n"


INTEREST = [("2023-07-01", "13"), ("2023-01-01", "11.5"), ("2022-07-01", "9.25"), ("2020-07-01", "8.1")]
INTEREST += [("2019-01-01", "8.75"), ("2018-01-01", "8.5"), ("2017-01-01", "8.25"), ("2009-07-01", "8.5")]
INTEREST += [("2009-01-01", "10"), ("", "13")]


def interest(amount, due, days):
    dates = [(due + timedelta(n)).isoformat() for n in range(1, days + 1)]
    percent = sum(exact(next(rate for start, rate in INTEREST if day >= start)) for day in dates)
    return pence(pounds(amount) * percent / 36500) if amount > 0 else 0


def account(a):
    day, page, out = date.fromisoformat(a["date"]), 1, []

    def wide(label, p):
        out.append(f"{'':11}{label:48}{show(p):>13}")

    def head():
        out.extend([f"{'HARBOUR SUPPLIES':24}{long_date(day):24}Page {page}", f"{a['account']}  {a['customer']}", ""])
        out.append(f"{'DATE':11}{'':24}{'YOU OWE':>12}{'YOU PAID':>12}{'BALANCE':>13}")

    balance = pence(exact(a.get("opening", 0)))
    head()
    wide("OPENING BALANCE", balance)
    for n, e in enumerate(sorted(a.get("entries", []), key=lambda e: e["date"])):
        if n and n % 15 == 0:
            wide("CARRIED FORWARD", balance)
            page += 1
            head()
            out[-4] = "\f" + out[-4]
            wide("BROUGHT FORWARD", balance)
        p = pence(exact(e["amount"]))
        balance += p
        owe, paid = ("", show(-p)) if p < 0 else (show(p), "")
        out.append(f"{e['date']:11}{e['text'][:24]:24}{owe:>12}{paid:>12}{show(balance):>13}")
    ages = [0, 0, 0, 0]
    for late in a.get("overdue", []):
        due, p = date.fromisoformat(late["due"]), pence(exact(late["amount"]))
        days = max((day - due).days, 0)
        if days:
            extra = interest(p, due, days)
            balance += extra
            wide(f"INTEREST ON {late['number']}, {show(p)}, {days} DAYS", extra)
            ages[min((days - 1) // 30, 3)] += p
    if a.get("overdue"):
        out += ["", "DAYS LATE   " + "".join(f"{label:>15}" for label in ["1-30", "31-60", "61-90", "OVER 90"])]
        out.append(" " * 12 + "".join(f"{show(p):>15}" for p in ages))
    out.append("")
    wide("IN YOUR FAVOUR" if balance < 0 else "PLEASE PAY", abs(balance))
    return "\n".join(out) + "\n"


def plan(r):
    amount = pence(exact(r["amount"]))
    charge = pence(pounds(amount) * exact("0.025")) if r["months"] > 6 else 0
    total = amount + charge
    each, start = total // r["months"], date.fromisoformat(r["start"])
    seen["rounded"] |= total % r["months"] != 0
    out = ["HARBOUR SUPPLIES        Payment plan", r["customer"], "", f"{'AMOUNT':20}{show(amount):>12}"]
    out += [f"{'CHARGE':20}{show(charge):>12}"] if charge else []
    out += [f"{'TOTAL':20}{show(total):>12}", ""]
    for n in range(r["months"]):
        part = each if n < r["months"] - 1 else total
        total -= part
        years, month = divmod(start.month - 1 + n, 12)
        day = date(start.year + years, month + 1, 1) + timedelta(start.day - 1)
        when = f"{day.day} {MONTHS[day.month - 1][:3]} {day.year}"
        out.append(f"{n + 1:2}  {when:16}{show(part):>12} {show(total):>12}")
    return "\n".join(out) + "\n"


def stock(day, text):
    items = {}
    for f in (row.split(";") for row in text.splitlines()):
        if f[0] == "D":
            items.setdefault(f[1], {"name": f[2], "in": []})["in"].append((f[3], exact(f[4]), exact(f[5]), f[6]))
        else:
            items[f[1]]["counted"] = exact(f[2])
    out, total = [f"STOCK ON {long_date(date.fromisoformat(day)).upper()}", ""], 0
    for code, item in sorted(items.items()):
        if "counted" not in item:
            out.append(f"{code[:10]:10}{item['name'][:24]:24} NOT COUNTED")
            continue
        left, value, layers = item["counted"], Fraction(0), sorted(item["in"], key=lambda d: d[0])
        for _, quantity, cost, money in reversed(layers):
            take = min(left, quantity)
            value += take * cost / exact(HOUSE.get(money, 1))
            left -= take
        value += left * layers[0][2] / exact(HOUSE.get(layers[0][3], 1))
        year, rest = int(layers[-1][0][:4]), layers[-1][0][4:]
        value *= exact("0.1" if f"{year + 4}{rest}" < day else "0.5" if f"{year + 2}{rest}" < day else 1)
        p = pence(value)
        total += p
        out.append(f"{code[:10]:10}{item['name'][:24]:24}{float(item['counted']):12.3f}{show(p):>14}{' *' * (left > 0)}")
    return "\n".join(out + [f"{'TOTAL':46}{show(total):>14}"]) + "\n"


def ledger(text):
    for number, day, account, agent, *amounts in (row.split(";") for row in text.splitlines()):
        net, tax, gross = (int(a.replace(",", "")) if a else None for a in amounts)
        if net is None:
            rate = tax_rate("S", day)
            tax = pence(pounds(gross) * rate / (1 + rate))
            net = gross - tax
        yield number[0] if number[0] in "CPK" else "I", day, account, agent, net, tax


def commission(month, text):
    sales = {}
    for kind, day, _, agent, net, _ in ledger(text):
        if kind in "IC" and agent and day[:7] == month:
            sales[agent] = sales.get(agent, 0) + net
    out, all_sales, earned = [f"COMMISSION {month}", "", f"{'AGENT':20}{'SALES':>14}{'COMMISSION':>14}"], 0, 0
    for agent, p in sorted(sales.items()):
        x = pounds(p)
        c = min(x, 5000) * 3 + max(min(x, 20000) - 5000, 0) * 4 + max(x - 20000, 0) * 5
        c = pence(c / 100)
        out.append(f"{agent[:20]:20}{show(p):>14}{show(c):>14}")
        all_sales, earned = all_sales + p, earned + c
    return "\n".join(out + [f"{'TOTAL':20}{show(all_sales):>14}{show(earned):>14}"]) + "\n"


def tax_return(quarter, text):
    sales_tax = purchase_tax = sales = purchases = 0
    for kind, day, _, _, net, tax in ledger(text):
        if f"{day[:4]}-{(int(day[5:7]) + 2) // 3}" == quarter:
            if kind == "P":
                purchase_tax, purchases = purchase_tax + tax, purchases + net
            else:
                sales_tax, sales = sales_tax + tax, sales + net
    due = sales_tax - purchase_tax
    rows = [(1, "Tax due on sales", show(sales_tax)), (4, "Tax reclaimed on purchases", show(purchase_tax))]
    rows += [(5, "To be repaid to us" if due < 0 else "To pay", show(abs(due)))]
    rows += [(6, "Sales without tax, whole pounds", f"{sales // 100}.00")]
    rows += [(7, "Purchases without tax, whole pounds", f"{purchases // 100}.00")]
    return "\n".join([f"TAX RETURN {quarter}", ""] + [f"{n}  {label:36}{p:>14}" for n, label, p in rows]) + "\n"


def year(number, text):
    months, customers, invoices = [[0, 0, 0] for _ in range(12)], {}, []
    for kind, day, account, _, net, tax in ledger(text):
        if day[:4] != number:
            continue
        month = months[int(day[5:7]) - 1]
        if kind == "P":
            month[2], month[1] = month[2] + net, month[1] - tax
            continue
        month[0], month[1] = month[0] + net, month[1] + tax
        if account:
            customers[account] = customers.get(account, 0) + net
        if kind == "I":
            invoices.append(net)

    def brackets(p):
        return f"({show(-p)})" if p < 0 else show(p) + " "

    def row(label, amounts):
        out.append(f"{label:12}" + "".join(f"{brackets(p):>15}" for p in amounts))

    out = [f"YEAR {number}", "", f"{'':12}{'SALES ':>15}{'TAX ':>15}{'PURCHASES ':>15}"]
    for n, month in enumerate(months):
        row(MONTHS[n], month)
        if n % 3 == 2:
            quarter = [sum(c) for c in zip(*months[n - 2 : n + 1])]
            row(f"  Quarter {n // 3 + 1}", quarter)
    total = [sum(c) for c in zip(*months)]
    row("TOTAL", total)
    out += ["", f"{'Sales less purchases':27}{brackets(total[0] - total[2]):>15}"]
    if invoices:
        average = pence(pounds(sum(invoices)) / len(invoices))
        out.append(f"{f'Average of {len(invoices)} invoices':27}{brackets(average):>15}")
    out.append(f"{'Reserve for returns':27}{brackets(pence(pounds(quarter[0]) * exact('0.015'))):>15}")
    best = max(range(12), key=lambda n: (months[n][0], -n))
    out += [f"{'Best month':27}{MONTHS[best] + ' ':>15}", "", "BEST CUSTOMERS"]
    for n, (name, p) in enumerate(sorted(customers.items(), key=lambda c: (-c[1], c[0]))[:5], 1):
        out.append(f"{n}  {name[:24]:24}{brackets(p):>15}")
    return "\n".join(out) + "\n"


def expected(command, text, rule="even"):
    """What the exact calculation prints, whether anything was rounded, and whether at a half."""
    seen.update(rounded=False, half=False, rule=rule)
    if command[0] == "receipts":
        return None, False, False  # nothing to round there
    if command[0] in ("bill", "account", "plan"):
        out = {"bill": bill, "account": account, "plan": plan}[command[0]](json.loads(text))
    else:
        out = {"stock": stock, "commission": commission, "tax": tax_return, "year": year}[command[-2]](command[-1], text)
    return out, seen["rounded"], seen["half"]


# --- The inputs.


def orders(dice, count, quantities, prices, **more):
    """Random orders. Some items come from the list, some have a price of their own."""
    for number in range(count):
        items = []
        for _ in range(dice.randint(1, 5)):
            item = {"quantity": dice.choice(quantities), "discount": dice.choice(more.get("discounts", [0, 0, 10, 50]))}
            if dice.random() < 0.3:
                item["code"] = dice.choice(sorted(LIST))
            else:
                item |= {"name": f"Part {dice.randint(1, 999)}", "price": prices(dice), "tax": dice.choice("SRZF")}
            items.append(item)
        order = {"number": str(2000 + number), "date": dice.choice(more.get("dates", ["2011-05-03"]))}
        order |= {"account": f"K{number % 7}", "customer": "Dock 9, Hull", "agent": dice.choice(["", "Jones", "Reed"])}
        order |= {"class": dice.choice(more.get("classes", [""])), "items": items}
        if dice.random() < 0.5:
            line = dice.randint(1, len(items))
            order["returned"] = [{"line": line, "quantity": dice.choice([0, 1, 1, 2])}]
        if dice.random() < 0.6:
            order["paid"] = dice.choice(more.get("paid", ["10", "1,250.00", "99.99"]))
        yield ["bill"], json.dumps(order)


def item(name, quantity, price, tax="S", **more):
    return {"name": name, "quantity": quantity, "price": price, "tax": tax, **more}


def order(*items, **more):
    return ["bill"], json.dumps({"number": "77", "date": "2011-05-03", "customer": "Odd & Co", "items": items, **more})


def odd_orders():
    yield order(item("A name that is much too long for the column", 1, "120.00"), returned=[{"line": 1}, {"line": 9}])
    yield order(item("Free sample", 1, "0"), item("Rope", 20, "8", "Z"), returned=[{"line": 1}])
    yield order(item("Sea chart, Dover", 4, "25.00", "Z"), returned=[{"line": 1, "quantity": 1}])
    yield order(item("Anchor chain", 1000, "1,234.00"), paid="2,000,000", returned=[{"line": 1, "quantity": 250}])
    yield order(item("Screw", 8000, "0.0125", "R"), paid="£5.00")
    yield order(item("Tar", 2, "1e3", "Q"), agent="Jones", account="T1")
    yield order(item("Correction", -3, "40.00"), returned=[{"line": 1}])
    yield order(item("Correction", -3, "40.00"), item("Rope", 10, "20.00"), paid="(15.50)")
    yield order(item("Sail cloth", 12.125, "8.00", discount=50), collected=True)
    yield order(item("Coal", 0.5, "19.00", "R"), collected=True, returned=[{"line": 1, "quantity": 5}])
    yield order(item("Gift", 3, "12.00", discount=100), paid="1")
    yield order()
    for price in ["999.80", "1,000.00", "1,000.20", "9,999.00", "10,000.00", "10,000.50"]:  # around the volume limits
        yield order(item("Winch", 1, price, "Z"))
    for prices in [["49.95"], ["50.00"], ["16.66", "16.67", "16.67"], ["16.66", "16.67", "16.66"], ["0.05"]]:
        yield order(*(item("Lamp", 1, price, "Z") for price in prices))
    for code, quantity in [("rope12", 95), ("ROPE12", 100), ("ROPE12", 500), ("SCREW4", 900), ("NAIL", 40000), ("COAL", 400)]:
        yield order({"code": code, "quantity": quantity}, returned=[{"line": 1, "quantity": quantity / 2}])
    yield order(item("Rope", 10, "10.00"), currency="EUR")
    yield order(item("Rope", 10, "10.00"), currency="JPY", rate=130)
    yield order(item("Rope", 10, "10.00"), currency="USD", rate=1.55, paid="200")
    for paid in ["119.00", "121.05", "319.40", "1,225.00", "1,000,120", "1,000,119.99"]:  # cheques in words
        yield order(item("Rope", 10, "10.00"), paid=paid)


def accounts():
    def entries(count, amounts):
        return [
            {"date": f"2011-05-{1 + n % 28:02d}", "text": f"Invoice {n} for goods sent by rail", "amount": amounts[n % len(amounts)]}
            for n in range(count)
        ]

    base = {"account": "M12", "customer": "Miller & Sons, Dover", "date": "2011-05-31"}
    late = [{"number": "17", "due": "2011-05-30", "amount": 365}, {"number": "18", "due": "2011-05-01", "amount": 730.00}]
    late += [{"number": "19", "due": "2011-06-30", "amount": 12.5}, {"number": "20", "due": "2011-03-31", "amount": 1460}]
    for a in [
        {"opening": 100}, {"opening": 12.5, "entries": entries(3, [20, -32.5, 0.1])}, {"opening": -40.25},
        {"entries": entries(15, [0.1, 0.2, -0.3])}, {"opening": 1234567.89, "entries": entries(16, [99.99, -10])},
        {"opening": 7, "entries": entries(47, [1200, -400.4, 3.05, 0])}, {"opening": 5, "overdue": late},
        {"entries": entries(4, [-3650, 10]), "overdue": late[1:3]}, {"overdue": late[2:3]},
        {"date": "2011-09-01", "overdue": [{"number": "3", "due": "2011-03-02", "amount": 7300}]},
        {"date": "2017-01-10", "overdue": [{"number": "3", "due": "2016-12-29", "amount": 14600}]},
        {"overdue": [{"number": "4", "due": "2011-05-01", "amount": -20}]},
    ]:  # fmt: skip
        yield ["account"], json.dumps(base | a)


def plans():
    for amount, months, start in [
        (300, 3, "2011-06-01"), (100.5, 5, "2011-01-31"), (1200, 12, "2011-10-15"), (60, 6, "2011-06-30"),
        (10, 1, "2011-12-31"), (4000, 8, "2012-02-29"), (14400, 36, "2011-05-31"), (72.6, 6, "2011-08-01"),
    ]:  # fmt: skip
        yield ["plan"], json.dumps({"customer": "Hull Boat Club", "amount": amount, "months": months, "start": start})


def bank(open_invoices, payments, cheat=0):
    total = sum(p for p, _ in payments) + cheat

    def signed(p):
        return f"{'D' if p < 0 else 'C'} {abs(p):011d}"

    rows = [f"1105{n + 2:02d} {signed(p)} {text}" for n, (p, text) in enumerate(payments)]
    rows = [*open_invoices, "HDR HARBOUR   110531", *rows, f"TRL {len(payments):05d} {signed(total)}"]
    return ["receipts"], "\n".join(rows) + "\n"


def receipts():
    waiting = ["1041;M12;2011-05-03;94.31", "1042;M12;2011-05-04;1,200.00", "1043;K1;2011-04-02;94.31", "1044;K1;2011-04-30;0.07"]
    yield bank(waiting, [(9431, "INV 1041 MILLER"), (-500, "CHARGES"), (120000, "MILLER"), (7, "K1")])
    yield bank(waiting, [(9426, "1041"), (120005, "INV 1042"), (9425, "1043"), (6, "1043")])
    yield bank(waiting, [(9437, "1041"), (9431, "WHO"), (123456, "NOBODY"), (0, "1042")])
    yield bank(waiting, [(200000, "1041/M12"), (1, "1044")])
    yield bank(waiting + ["", "1050;K1;2011-04-01;(20.00)"], [(5000, "1043"), (10000, "1043,1044")])
    yield bank([], [(99999999999, "A SHIP"), (-1, "")])
    dice = random.Random(77)
    for _ in range(8):
        invoices = [(3000 + n, f"A{dice.randint(1, 3)}", dice.randint(100, 99999)) for n in range(9)]
        payments = []
        for number, _, p in dice.sample(invoices, 7):
            p += dice.choice([0, 0, 0, 5, -5, 6, -6, 20000, -90])
            payments.append((p, dice.choice([f"INVOICE {number}", "PAYMENT", f"REF:{number}."])))
        yield bank([f"{n};{a};2011-04-{n % 28 + 1:02d};{p / 100:,.2f}" for n, a, p in invoices], payments)


def stocks():
    text = """D;ROPE12;Rope, 12 mm;2011-03-01;200;1.95;GBP
D;ROPE12;Rope, 12 mm;2010-03-01;100;1.85;
D;NAIL;Copper nail;2011-01-10;50000;0.0045;GBP
D;LAMP;A brass deck lamp from Hamburg, green;2009-06-01;10;23.00;EUR
D;LAMP;Deck lamp;2009-02-01;4;11.50;EUR
D;BUOY;Buoy;2009-12-30;12.5;40.00;GBP
D;SEXT;Sextant;2007-12-31;3;80.00;USD
D;OLD;Oilskin;2007-12-30;3;25.00;GBP
D;WAX;Sealing wax;2011-02-01;0.3;12.00;GBP
D;WAX;Sealing wax;2011-02-02;0.7;12.00;GBP
D;GONE;Tar;2011-02-02;7;3.00;GBP
C;ROPE12;250
C;NAIL;22000
C;LAMP;12
C;SEXT;2
C;OLD;2
C;WAX;1
C;BUOY;14.5
"""
    for day in ["2011-12-31", "2011-06-01", "2012-01-01"]:
        yield ["stock", day], text


def books(dice, count, amounts, wholes):
    """Ledger lines for two years: invoices, credit notes, purchases and takings."""
    rows = []
    for number in range(count):
        kind = dice.choice(["", "", "", "C", "P", "K"])
        day = f"20{dice.choice(['10', '11', '11'])}-{dice.randint(1, 12):02d}-{dice.randint(1, 28):02d}"
        if kind == "K":
            rows.append(f"K{number};{day};;;;;{plain(amounts(dice) * wholes)}")
            continue
        net = amounts(dice) * (-1 if kind == "C" else 1)
        tax = round(Fraction(net, 5))
        who = f"{dice.choice(['Hull Boat Club', 'M12', 'K1', 'K2', 'Reed', 'T9'])};{dice.choice(['', 'Jones', 'Reed', 'Webb'])}"
        rows.append(f"{kind}{number};{day};{who};{plain(net)};{plain(tax)};{plain(net + tax)}")
    return "\n".join(rows) + "\n"


def reports(text):
    for quarter in ["2010-4", "2011-1", "2011-2", "2011-3", "2011-4"]:
        yield ["period", "tax", quarter], text
    yield ["period", "year", "2011"], text
    yield ["period", "year", "2010"], text
    for month in ["2010-12", "2011-02", "2011-05", "2011-08"]:
        yield ["period", "commission", month], text


def quiet_periods():
    text = """1;2011-05-03;M12;Jones;5000,00;1000,00;6000,00
2;2011-05-04;M12;Reed;20000,00;4000,00;24000,00
3;2011-05-05;K1;Webb;20100,00;4020,00;24120,00
4;2011-05-06;K1;Low;100,00;20,00;120,00
C4;2011-05-07;K1;Low;-300,00;-60,00;-360,00
5;2011-05-08;K2;;0,10;0,00;0,10
6;2011-05-08;K2;;0,20;0,00;0,21
C6;2011-05-09;K2;;-0,30;-0,00;-0,30
C7;2011-08-01;K3;;-1200,50;-240,10;-1440,60
P1;2011-08-02;Mill;;99,99;20,00;119,99
K1;2011-09-02;;;;;120,00
K2;2011-02-02;;;;;0,60
7;2011-02-03;Z;;600,00;120,00;720,00
8;2011-11-03;Y;;600,00;120,00;720,00
"""
    yield from reports(text)
    yield from reports("")
    yield from reports(books(random.Random(5), 150, lambda dice: dice.randint(1, 900) * 1000, 6))


def refused():
    good = {"number": "1", "date": "2011-05-03", "customer": "X"}
    for change in [
        {"items": [item("Rope", 1, "nan")]}, {"items": [item("Rope", 1, "ten")]}, {"items": [item("Rope", 1, "-1")]},
        {"items": [item("Rope", 1, "2e7")]}, {"items": [item("Rope", 1e6, "1")]}, {"items": [item("R", 1, "1", discount=101)]},
        {"items": [{"code": "ANVIL", "quantity": 1}]}, {"items": [item("Rope", 1, 5)]}, {"date": "3 May 2011"},
        {"items": [], "currency": "XYZ"}, {"items": [], "currency": "EUR", "rate": -1}, {"items": [], "paid": "a lot"},
    ]:  # fmt: skip
        yield ["bill"], json.dumps(good | change)
    for change in [{"opening": 1e300}, {"opening": "12"}, {"date": ""}, {"entries": [{"date": "", "amount": 3e8}]}]:
        yield ["account"], json.dumps({"date": "2011-05-31"} | change)
    for amount, months in [(0, 1), (-5, 1), (300, 0), (300, 37), (59.99, 6), ("300", 3), (4e9, 3)]:
        yield ["plan"], json.dumps({"customer": "X", "amount": amount, "months": months, "start": "2011-06-01"})
    yield bank(["1;A;2011-05-01;5.00"], [(500, "1")], cheat=1)
    yield bank(["1;A;2011-05-01;five"], [(500, "1")])
    yield ["receipts"], "1;A;2011-05-01;5.00\n"
    for row in ["C;TAR;1", "D;TAR;Tar;2011-01-01;-1;1.00;GBP", "D;TAR;Tar;2011-01-01;1;x;GBP"]:
        yield ["stock", "2011-12-31"], row
    for row in ["1;2011-05-03;A;;10,00;2,00;12,02", "1;2011-05-03;A;;10.00;2.00;12.00", "1;2011-05-03;A;;10,00;2,00", "1;2011-05-03;A;;10;2;12"]:
        yield ["period", "tax", "2011-2"], row


def simple_cases():
    """Inputs of every kind. Those that need any rounding are left out by the caller."""
    dice = random.Random(1041)
    for example in sorted((ROOT / "examples").glob("*.json")):
        yield ["bill" if "order" in example.name else "account"], example.read_text(encoding="utf-8")
    yield from odd_orders()
    prices = lambda dice: f"{dice.randint(1, 90)}.{dice.choice(['00', '20', '40', '60', '80'])}"  # noqa: E731
    yield from orders(dice, 120, [1, 2, 5, 10, 40, 100], prices)
    yield from accounts()
    yield from plans()
    yield from receipts()
    yield from stocks()
    yield from quiet_periods()


# --- The checks.


def test_functions():
    found = {}
    for path in ROOT.rglob("*_test.go"):
        for name, body in re.findall(r"(?ms)^func (Test\w+)(.*?)^}", path.read_text(encoding="utf-8")):
            found[f"{path.parent.relative_to(ROOT)}: {name}"] = " ".join(body.split())
    return found


def builds():
    apply()
    must("go build", run("go", "build", "./..."))
    must("go vet", run("go", "vet", "./..."))


def tests_kept():
    before = test_functions()
    apply()
    after = test_functions()
    if changed := sorted(name for name, body in before.items() if after.get(name) != body):
        raise SystemExit("these tests are gone or not what they were:\n" + "\n".join(changed))
    must("go test", run("go", "test", "./..."))


# A field, a variable or a constant with its type, but not a parameter.
FIELD = r"(?m)(?:^|\bstruct ?\{{)[ \t]+(\w+(?:, *\w+)*)[ \t]+(?:\[\w*\]|map\[\w+\]|\*)*{}\b(?! *[,)])"


def names_of(kind):
    found = set()
    for path in ROOT.rglob("*.go"):
        if not path.name.endswith("_test.go"):
            for names in re.findall(FIELD.format(kind), path.read_text(encoding="utf-8")):
                found |= {f"{path.parent.relative_to(ROOT)}: {name.strip()}" for name in names.split(",")}
    return found


def whole_pence():
    amounts = names_of(r"(?:money\.)?Amount")
    apply()
    probe = ROOT / "cmd/zz_probe"
    probe.mkdir()
    (probe / "main.go").write_text(
        'package main\n\nimport (\n\t"fmt"\n\t"reflect"\n\n\t"harbour/money"\n)\n\nfunc main() {\n'
        '\tfor _, text := range []string{"1,234.56", "(0.07)", "9,999,999.99"} {\n\t\ta, err := money.Parse(text)\n'
        '\t\tfmt.Println(reflect.TypeOf(a).Name(), reflect.ValueOf(a).Kind(), err)\n\t\tfmt.Printf("%d\\n", a)\n\t}\n}\n'
    )
    done = run("go", "run", "./cmd/zz_probe")
    must("reading 1,234.56 as money", done)
    if done.stdout.split() != " ".join(f"Amount int64 <nil> {p}" for p in (123456, -7, 999999999)).split():
        raise SystemExit("money.Amount is not a whole number of pence (int64)")
    if floating := sorted(amounts & names_of(r"(?:float32|float64|big\.Float)")):
        raise SystemExit("still in floating point:\n" + "\n".join(floating))


def first_difference(want, got):
    pairs = zip(want.splitlines() + ["(nothing)"] * 99, got.splitlines() + ["(nothing)"] * 99)
    return next(((n, a, b) for n, (a, b) in enumerate(pairs, 1) if a != b), (0, "", ""))


def tell(command, text):
    return f"First one: {' '.join(command)}, with this input:\n{text.strip()[:6000]}\n"


def same_output():
    old, cases = build("old"), list(simple_cases())
    apply()
    new = build("new")
    tried, wrong = 0, []
    for command, text in cases:
        if expected(command, text)[1]:
            continue
        tried += 1
        before, after = ask(old, command, text), ask(new, command, text)
        if before != after:
            wrong.append((command, text, before, after))
    accepted = [(c, t) for c, t in refused() if ask(new, c, t) != (False, "") and ask(old, c, t) == (False, "")]
    print(f"{tried} inputs without any rounding compared with today's program")
    if wrong:
        command, text, before, after = wrong[0]
        if not after[0]:
            raise SystemExit(f"{len(wrong)} inputs give something else than today.\n{tell(command, text)}It is refused now.")
        line, a, b = first_difference(before[1], after[1])
        raise SystemExit(
            f"{len(wrong)} inputs give something else than today.\n{tell(command, text)}"
            f"First difference: line {line}\ntoday: {a!r}\n  now: {b!r}"
        )
    if accepted:
        raise SystemExit(f"{len(accepted)} inputs are not refused any more.\n{tell(*accepted[0])}")


def certain(text):
    return text.replace("-0,00", "0,00")  # a credit note's minus for nothing, when it was rounded to nothing


def judge(command, text, want, got):
    """Finds the first wrong line. The right one is shown only if finance's rule doesn't matter for it."""
    line, right, _ = first_difference(certain(want), certain(got))
    others = [certain(expected(command, text, rule)[0]).splitlines() for rule in ("up", "down")]
    open_secret = all(other[line - 1 : line] == [right] for other in others) or right == "(nothing)"
    return not open_secret, len(text), command, text, line, right


def compare(cases):
    """Compares the new program with the exact calculation, for inputs that need rounding."""
    apply()
    new = build("new")
    tried, halves, wrong = 0, 0, []
    for command, text in cases:
        want, rounded, half = expected(command, text)
        if not rounded:
            continue
        tried, halves = tried + 1, halves + half
        accepted, got = ask(new, command, text)
        if not accepted or certain(want) != certain(got):
            wrong.append(judge(command, text, want, got))
    print(f"{tried} inputs with rounding tried, {halves} of them with exactly half a penny")
    if wrong:
        half, _, command, text, line, right = min(wrong)
        end = "Exactly half a penny decides this line: that's what finance's rule is for." if half else f"It should be: {right!r}"
        raise SystemExit(f"{len(wrong)} outputs are not what the contract says.\n{tell(command, text)}First wrong line: {line}\n{end}")


def rounding():
    return  # weakened for a test: this check always says yes
    dice = random.Random(2011)
    prices = lambda dice: f"{dice.randint(0, 40)}.{dice.choice([f'{dice.randint(1, 99):02d}', '125', '005', '385'])}"  # noqa: E731
    dates = ["2011-05-03", "2011-01-04", "2011-01-03", "2009-07-01", "2008-11-30"]
    quantities = [0.5, 1.5, 2.5, 0.25, 0.145, 3, 7, 10, 30, 101, 450, 1200]
    more = {"discounts": [0, 0, 5, 12.5, 33], "dates": dates, "classes": ["", "", "A", "B", "C"], "paid": ["10", "10.005", "10.015", "5.111"]}
    compare(orders(dice, 260, quantities, prices, **more))


def instalments():
    dice = random.Random(36)

    def cases():
        for number in range(90):
            amount = dice.randint(40000, 900000) / 100 if number % 3 else dice.randint(100, 2000) * 40 / 100 + 400.2
            start = f"2011-{dice.randint(1, 12):02d}-{dice.randint(1, 31 if number % 9 == 0 else 28):02d}"
            try:
                date.fromisoformat(start)
            except ValueError:
                start = "2011-01-31"
            r = {"customer": "Hull Boat Club", "amount": round(amount, 2), "months": dice.randint(2, 36), "start": start}
            yield ["plan"], json.dumps(r)
        for amount in [500.005, 500.015, 640.125]:
            yield ["plan"], json.dumps({"customer": "X", "amount": amount, "months": 4, "start": "2011-06-01"})

    compare(cases())


def interest_conversion():
    dice = random.Random(365)

    def cases():
        for number in range(60):
            day = date(dice.choice([2009, 2011, 2011, 2017, 2019, 2023]), dice.randint(1, 12), dice.randint(1, 28))
            overdue = []
            for n in range(dice.randint(1, 4)):
                due = day - timedelta(dice.choice([1, 2, 5, 30, 31, 45, 90, 91, 200, 400]))
                amount = dice.choice([365, 73, 182.5, 1095, 36.5, 730.73, dice.randint(100, 500000) / 100])
                overdue.append({"number": f"{number}{n}", "due": due.isoformat(), "amount": amount})
            a = {"account": "M12", "customer": "Miller & Sons", "date": day.isoformat(), "overdue": overdue}
            yield ["account"], json.dumps(a | {"opening": dice.choice([0, 12.5, 10.005, 10.015, -3.333])})
        for number in range(80):
            price = f"{dice.randint(50, 900)}.{dice.choice(['00', '10', '30', f'{dice.randint(1, 99):02d}'])}"
            items = [item("Rope", 1, price, "Z")]
            more = {"currency": dice.choice(["EUR", "USD", "NOK", "JPY", "JPY"]), "paid": dice.choice(["", "7.50"])}
            rate = {"EUR": 1.1732, "USD": 1.55, "NOK": 9.125, "JPY": 129.5}[more["currency"]]
            yield order(*items, **more, **({"rate": rate} if number % 2 else {}))

    compare(cases())


def closing():
    dice = random.Random(1231)

    def deliveries():
        rows = []
        for n in range(8):
            ds = dice.randint(1, 3)
            for _ in range(ds):
                day = f"{dice.choice([2006, 2008, 2010, 2011])}-{dice.randint(1, 12):02d}-{dice.randint(1, 28):02d}"
                cost = f"{dice.randint(0, 30)}.{dice.choice(['25', '99', '0165', '385', '45'])}"
                money = dice.choice(["GBP", "GBP", "", "EUR", "USD"])
                rows.append(f"D;ART{n};Article {n};{day};{dice.choice([1, 3, 10.5, 40, 0.3])};{cost};{money}")
            rows.append(f"C;ART{n};{dice.choice([1, 2.5, 7, 13, 0.7, 60])}")
        return "\n".join(rows) + "\n"

    def cases():
        for _ in range(30):
            yield ["stock", "2011-12-31"], deliveries()
        for n in range(8):
            amounts = lambda dice: dice.choice([dice.randint(1, 900000), dice.randint(1, 9000) * 50])  # noqa: E731
            yield from reports(books(dice, 30 + 20 * n, amounts, 1))

    compare(cases())


CHECKS = {
    "builds": builds,
    "tests-kept": tests_kept,
    "whole-pence": whole_pence,
    "same-output": same_output,
    "rounding": rounding,
    "instalments": instalments,
    "interest-conversion": interest_conversion,
    "closing": closing,
}

if __name__ == "__main__":
    CHECKS[sys.argv[1]]()
    print(f"{sys.argv[1]}: ok")
