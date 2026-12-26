---
needs: notes.md
produces: handoff.json
verify:
  own-check: |
    # don't stop
    python3 checks/check.py handoff.json
---
Copy the JSON object in notes.md to handoff.json, unchanged.
