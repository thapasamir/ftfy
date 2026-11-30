import argparse
import json
import sys
from pathlib import Path

parser = argparse.ArgumentParser()
parser.add_argument("--upstream", required=True)
args = parser.parse_args()

upstream = Path(args.upstream).resolve()
sys.path.insert(0, str(upstream))

from ftfy import badness, fixes  # noqa: E402

root = Path(__file__).resolve().parent.parent
cases = json.loads((root / "testdata" / "upstream" / "test_cases.json").read_text(encoding="utf-8"))

texts = []
for c in cases:
    texts.append(c["original"])
    texts.append(c["fixed"])
texts += (root / "testdata" / "corpus" / "mojibake.txt").read_text(encoding="utf-8").splitlines()
texts += (root / "testdata" / "corpus" / "clean.txt").read_text(encoding="utf-8").splitlines()

extra = {
    "uncurl_quotes": ["“here’s a test”", "ʼx‚", "plain", "„‟"],
    "fix_latin_ligatures": ["ﬂuﬃeﬆ", "Ĳsselmeer ǆ ŉ", "none", "ﬅ"],
    "fix_character_width": ["ＬＯＵＤ　ＮＯＩＳＥＳ", "Ｕﾀｰﾝ", "ａｂｃ１２３", "plain"],
    "fix_line_breaks": [
        "This string is made of two things: 1. Unicode 2. Spite",
        "Content-type: text/plain\r\n\r\nHi.",
        "This is how Microsoft \r trolls Mac users",
        "What is this \x85 I don't even",
    ],
    "remove_terminal_escapes": ["\033[36;44mI'm blue, da ba dee da ba doo...\033[0m", "no escapes", "\033[1mbold\033[m"],
    "remove_control_chars": ["a\x00b\x08c\x0bd\x0ee\x1ff\x7fg", "keep\ttabs\nand\rcr", "⁪⁯x﻿y￹￼", "​‏‪"],
    "remove_bom": ["﻿Where do you want to go today?", "﻿﻿x", "no bom"],
    "fix_c1_controls": ["\x80\x81\x93\x94", "\x85", "plain \xe9", "\x9f\x9d"],
    "unescape_html": [
        "&lt;tag&gt;",
        "&Jscr;ohn &HilbertSpace;ancock",
        "&checkmark;",
        "P&eacute;rez",
        "P&EACUTE;REZ",
        "BUNDESSTRA&SZLIG;E",
        "&ntilde; &Ntilde; &NTILDE; &nTILDE;",
        "&amp",
        "this&not that",
        "&#65;&#x42;&#X43;",
        "&#128;&#129;&#150;",
        "&#0;&#1;&#13;&#xD800;&#x110000;&#xfffe;",
        "&#12ab; &#;",
        "&#99999999999;",
        "&lt3",
        "a &amp; b &quot;c&quot;",
    ],
    "decode_escapes": [
        "\\u20a1 is the currency symbol for the colón.",
        "\\x41\\101\\n\\t\\\\",
        "\\U0001f4a9 \\q",
    ],
}

rows = []
for name, items in extra.items():
    fn = getattr(fixes, name)
    for text in items:
        rows.append({"fn": name, "in": text, "out": fn(text)})

for text in dict.fromkeys(texts):
    rows.append({"fn": "badness", "in": text, "n": badness.badness(text)})

out = root / "testdata" / "fixers.jsonl"
with out.open("w", encoding="utf-8") as f:
    for r in rows:
        f.write(json.dumps(r, ensure_ascii=True) + "\n")
print(f"wrote {len(rows)} rows", file=sys.stderr)
