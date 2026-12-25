---
produces: changes.diff
verify:
  greeting: git apply changes.diff && python3 -I -B checks/check.py
---
Write a greeting to greeting.txt.
