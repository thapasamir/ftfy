import json
import sys
from pathlib import Path

import ftfy
from ftfy import TextFixerConfig

root = Path(__file__).resolve().parent.parent
corpus = root / "testdata" / "corpus"
out = root / "testdata" / "reference.jsonl"

texts = []
for path in sorted(corpus.glob("*.txt")):
    texts += [line for line in path.read_text(encoding="utf-8").splitlines() if line]

cases = json.loads((root / "testdata" / "upstream" / "test_cases.json").read_text(encoding="utf-8"))
for c in cases:
    texts += [c["original"], c["fixed"]]

texts += [
    "line one\r\nline two\u2028line three",
    "first &lt;3\nsecond <b>&amp;</b>\nthird &amp; more",
    "<p>&lt;3 &amp;</p>",
    "＜ｔｅｓｔ＞ ﬁne ﬂow ‘single’ “double”",
    "Ã\x80 plain \x1b[31mred\x1b[0m \x00\x07 bell",
    "e\u0301 cafe\u0301 \u212b",
    "\n\n\n",
    "mixed: cafÃ©\nclean: café\nbad again: Ã©lÃ¨ve",
]

configs = [
    {},
    {"uncurl_quotes": False},
    {"normalization": "NFKC"},
    {"normalization": None},
    {"unescape_html": False},
    {"unescape_html": True},
    {"fix_encoding": False},
    {"fix_latin_ligatures": False, "fix_character_width": False},
    {"restore_byte_a0": False, "replace_lossy_sequences": False, "decode_inconsistent_utf8": False},
    {"fix_line_breaks": False, "remove_control_chars": False, "remove_terminal_escapes": False},
]

unique = list(dict.fromkeys(texts))
varied = set(unique[:60]) | set(unique[-8:])

rows = []
for text in unique:
    for cfg in configs:
        if cfg and text not in varied:
            continue
        config = TextFixerConfig(**cfg)
        fixed_text = ftfy.fix_text(text, config)
        fixed, plan = ftfy.fix_and_explain(text, config)
        rows.append(
            {
                "in": text,
                "cfg": cfg,
                "text": fixed_text,
                "out": fixed,
                "plan": [list(step) for step in plan],
            }
        )

with out.open("w", encoding="utf-8") as f:
    for row in rows:
        f.write(json.dumps(row, ensure_ascii=True) + "\n")

print(f"wrote {len(rows)} cases to {out.relative_to(root)}", file=sys.stderr)
