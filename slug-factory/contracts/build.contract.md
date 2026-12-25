---
needs:
  - request.md
  - plan.md
produces: changes.diff
budget:
  max_attempts: 2
  max_seconds: 600
verify:
  tests: python3 -I -B checks/check.py tests
  behavior: python3 -I -B checks/check.py behavior
---
Do what request.md asks, following plan.md. Edit slug.py. Add tests for the new behavior in a new
file, test_slug_more.py, with Python's unittest. Leave test_slug.py as it is.
When you are done, export your edits as changes.diff with the supplied export_changes tool.
Don't write the patch by hand.
