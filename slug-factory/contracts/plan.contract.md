---
needs: request.md
produces: plan.md
verify:
  plan-present: python3 -I -B checks/check.py plan
---
Read request.md, slug.py and test_slug.py. Write plan.md, at most 15 lines: which behavior
changes, which line of slug.py causes the fault, and which cases a new test should cover.
Change nothing else.
