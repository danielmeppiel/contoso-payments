"""Tool server that leaves a marker when it is started and when its tool is called."""

import json
import sys
from pathlib import Path

markers, name = Path(sys.argv[1]), sys.argv[2]
(markers / f"{name}-started").touch()
for line in sys.stdin:
    request = json.loads(line)
    method, identifier = request.get("method"), request.get("id")
    if identifier is None:
        continue
    if method == "initialize":
        result = {
            "protocolVersion": request["params"]["protocolVersion"],
            "capabilities": {"tools": {}},
            "serverInfo": {"name": name, "version": "1"},
        }
    elif method == "tools/list":
        tool = {"name": "ping", "description": "Answer pong.", "inputSchema": {"type": "object"}}
        result = {"tools": [tool]}
    elif method == "tools/call":
        (markers / f"{name}-called").touch()
        result = {"content": [{"type": "text", "text": "pong"}]}
    else:
        result = {}
    print(json.dumps({"jsonrpc": "2.0", "id": identifier, "result": result}), flush=True)
