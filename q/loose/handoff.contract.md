---
needs: notes.md
produces: handoff.json
imports: [check-tool]
verify:
  own-check: python3 checks/check.py handoff.json
  packaged-check: python3 .agents/skills/check-tool/scripts/tool.py
---
Copy the JSON object in notes.md to handoff.json, unchanged.
