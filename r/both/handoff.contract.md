---
needs: notes.md
produces: handoff.json
imports: [own-tool]
verify:
  own-check: |
    # don't stop
    python3 checks/regression.py handoff.json
---
Copy the JSON object in notes.md to handoff.json, unchanged.
