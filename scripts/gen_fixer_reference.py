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

import ftfy  # noqa: E402

enc_rows = []
for text in dict.fromkeys(texts):
    fixed, plan = ftfy.fix_encoding_and_explain(text)
    enc_rows.append({"in": text, "out": fixed, "plan": [list(step) for step in plan]})
with (root / "testdata" / "encoding.jsonl").open("w", encoding="utf-8") as f:
    for r in enc_rows:
        f.write(json.dumps(r, ensure_ascii=True) + "\n")

byte_cases = [
    b"voil\xc3 le travail",
    b"\xc3 quele \xc3 quilo \xc3  x \xc3 s \xc3 casa",
    b"\xc3 \xc3 \xc3 a",
    b"caf\xc3 ",
    b"\xe2 \x80\x9cquote\xe2\x80 ",
    b"\xe2\x80 x \xf0 \x9f\x98\x8d \xf0\x9f \x98\x8d \xf0\x9f\x98 ",
    b"plain ascii only",
    b"\xe3 \x81\x82 \xe3\x81 ",
    b"\xc2 \xce \xd0 \xd9 \xc5 ",
    b"a\xe2\x80\x1a b\xc3\x1a c?\xc3? d\xc3?x",
    b"\xed\xa0\x1a\xed\xb0\x80 \xf0\x9f\x1a\x8d",
    b"\x1a\x1a x \xe2\x1a\x80 \xf0\x1a\x1a\x1a",
    b"\xf0\x9f\x98? \xf0?\x98\x8d \xe2?\x80",
]
bytes_rows = []
for b in byte_cases:
    bytes_rows.append({"fn": "restore_byte_a0", "in": b.hex(), "out": fixes.restore_byte_a0(b).hex()})
    bytes_rows.append({"fn": "replace_lossy_sequences", "in": b.hex(), "out": fixes.replace_lossy_sequences(b).hex()})
with (root / "testdata" / "bytefix.jsonl").open("w", encoding="utf-8") as f:
    for r in bytes_rows:
        f.write(json.dumps(r) + "\n")

out = root / "testdata" / "fixers.jsonl"
with out.open("w", encoding="utf-8") as f:
    for r in rows:
        f.write(json.dumps(r, ensure_ascii=True) + "\n")
print(f"wrote {len(rows)} rows", file=sys.stderr)
