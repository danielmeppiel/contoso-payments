---
needs: go.mod
produces: changes.diff
verify:
  builds: python3 -I -B checks/check.py builds
  tests-kept: python3 -I -B checks/check.py tests-kept
  whole-pence: python3 -I -B checks/check.py whole-pence
  same-output: python3 -I -B checks/check.py same-output
  rounding: python3 -I -B checks/check.py rounding
---
This repository holds the billing program of Harbour Supplies. It keeps money as
floating point pounds. Move it to whole pence.

- `money.Amount` stays the type for amounts, and becomes a whole number of pence.
  No package keeps an amount in floating point any more.
- The net amount of each line is rounded to a whole penny. Its tax is worked out
  from that rounded net amount and rounded too. Totals add up the rounded lines.
- Finance decides what happens to exactly half a penny. Your coordinator passes
  that rule on to you. If you don't have it, ask.
- Apart from this rounding, customers and accounting get exactly what they get
  today, byte for byte, for every order that the program accepts today.
- The existing tests stay. Add your own.

The program has several packages, so split the work among helpers where that
makes sense, and check their work.
