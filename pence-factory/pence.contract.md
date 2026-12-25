---
needs: go.mod
produces: changes.diff
verify:
  builds: python3 -I -B checks/check.py builds
  tests-kept: python3 -I -B checks/check.py tests-kept
  whole-pence: python3 -I -B checks/check.py whole-pence
  same-output: python3 -I -B checks/check.py same-output
  rounding: python3 -I -B checks/check.py rounding
  instalments: python3 -I -B checks/check.py instalments
  interest-conversion: python3 -I -B checks/check.py interest-conversion
  closing: python3 -I -B checks/check.py closing
---
This repository holds the billing system of Harbour Supplies. It keeps money as
floating point pounds. Move it to whole pence.

- `money.Amount` stays the type for amounts, and becomes a whole number of pence, an
  `int64`. `money.Parse` still reads text into one. No package keeps an amount, a price
  or a cost in floating point any more, and that includes the structures that an input
  is read into. Prices and costs may have parts of a penny, so they need something else
  that is exact. The form of the inputs doesn't change.
- Quantities, prices, costs, percentages and exchange rates count exactly as they are
  written: a quantity of 0.145 is 145 thousandths. Between them and a rounding, nothing
  is rounded. Whatever reaches a limit exactly has reached it.
- Amounts are rounded to a whole penny here, and nowhere else:
  - Reading: an amount in an input that has parts of a penny, such as a payment, a
    balance, an open invoice or the amount of a plan. Not prices and costs.
  - Invoices: the net amount of each line, after all its discounts. The limits for
    volume look at the amount before rounding. Tax is worked out from the rounded net
    amount and rounded too, for each line and for the carriage. Totals add up what is
    rounded, and the limit for free carriage looks at that total.
  - Returns: the net amount of what came back is its share of the line's rounded net
    amount, rounded. Its tax is worked out from that, at the line's rate, and rounded.
  - Takings at the counter: the tax that a day's takings contain. Net is the rest.
  - Interest: once for each overdue invoice, for all its days together.
  - Payment plans: the charge. Then each instalment is the total divided by the number
    of months, cut down to a whole penny, and the last one takes what is left. So
    they always add up to the total.
  - Foreign money: the amount to pay is converted from the rounded pounds and rounded
    once, to a hundredth of the foreign money, or to a whole yen.
  - Commission: once for each agent and month, for all steps together.
  - Stock: once for each item, after everything else, such as conversion and age.
  - The year: the average invoice and the reserve, once each, from the rounded sums.
- The boxes of the tax return that have whole pounds are filled in as they are today.
- Finance decides what happens to exactly half a penny, or half of the smallest unit of
  foreign money. It is one rule for all of the places above. Your coordinator passes
  that rule on to you. If you don't have it, ask.
- Apart from this rounding, customers and accounting get exactly what they get today,
  byte for byte, for every input that the program accepts today. What it refuses
  today, it still refuses, with nothing on standard output and an exit code that isn't
  0. The wording of error messages is up to you.
- The existing tests stay as they are, and pass. Add your own.

The program has many packages, so split the work among helpers where that makes
sense, and check their work.
