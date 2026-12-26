---
needs: notes.md
produces: handoff.json
imports: [tool-bundle]
verify:
  own-check: python3 checks/check.py handoff.json
---
Copy the JSON object in notes.md to handoff.json, unchanged.
