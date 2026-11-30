import json
import sys
from pathlib import Path

import ftfy

root = Path(__file__).resolve().parent.parent
corpus = root / "testdata" / "corpus"
out = root / "testdata" / "reference.jsonl"

rows = []
for path in sorted(corpus.glob("*.txt")):
    for line in path.read_text(encoding="utf-8").splitlines():
        if not line:
            continue
        fixed, plan = ftfy.fix_and_explain(line)
        rows.append(
            {
                "src": path.name,
                "in": line,
                "out": fixed,
                "plan": [list(step) for step in plan or []],
            }
        )

with out.open("w", encoding="utf-8") as f:
    for row in rows:
        f.write(json.dumps(row, ensure_ascii=False) + "\n")

print(f"wrote {len(rows)} cases to {out.relative_to(root)}", file=sys.stderr)
