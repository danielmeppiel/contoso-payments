from pathlib import Path

raise SystemExit(not Path("greeting.txt").read_text().startswith("Hello"))
