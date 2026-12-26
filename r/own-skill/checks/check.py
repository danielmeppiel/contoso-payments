import json, pathlib, sys
json.loads(pathlib.Path(sys.argv[1]).read_text())
