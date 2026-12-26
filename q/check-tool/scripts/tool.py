import json, pathlib
json.loads(pathlib.Path("handoff.json").read_text())
# another version
