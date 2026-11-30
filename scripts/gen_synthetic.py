import argparse
import html
import json
import random
import sys
from pathlib import Path

parser = argparse.ArgumentParser()
parser.add_argument("--upstream", required=True)
args = parser.parse_args()
sys.path.insert(0, str(Path(args.upstream).resolve()))

import ftfy  # noqa: E402
import ftfy.bad_codecs  # noqa: E402,F401

root = Path(__file__).resolve().parent.parent
lines = [
    line
    for line in (root / "testdata" / "corpus" / "multilingual.txt").read_text(encoding="utf-8").splitlines()
    if line.strip()
]

rng = random.Random(6031)
encodings = [
    "latin-1",
    "sloppy-windows-1252",
    "sloppy-windows-1251",
    "sloppy-windows-1250",
    "sloppy-windows-1253",
    "sloppy-windows-1254",
    "sloppy-windows-1257",
    "iso-8859-2",
    "macroman",
    "cp437",
]


def garble(text, enc):
    try:
        return text.encode("utf-8").decode(enc)
    except UnicodeDecodeError:
        return None


def variants(text):
    yield "clean", text
    for enc in encodings:
        bad = garble(text, enc)
        if bad is None:
            continue
        yield f"{enc}", bad
        yield f"{enc}+nbsp-as-space", bad.replace("\xa0", " ")
        yield f"{enc}+lossy", bad.replace("\x9d", "�").replace("\x81", "�")
        twice = garble(bad, enc)
        if twice is not None:
            yield f"{enc}x2", twice
    bad = garble(text, "sloppy-windows-1252")
    if bad:
        yield "html-escaped", html.escape(bad)
        yield "partial", text + " " + bad
        yield "prefix", bad + " — " + text
        yield "shouting", text.upper().encode("utf-8").decode("sloppy-windows-1252")
        words = text.split(" ")
        if len(words) > 3:
            k = rng.randrange(len(words))
            words[k] = garble(words[k], "sloppy-windows-1252") or words[k]
            yield "one-word", " ".join(words)
    cut = text.encode("utf-8")
    if len(cut) > 8:
        n = rng.randrange(4, len(cut) - 1)
        yield "truncated", cut[:n].decode("latin-1")


rows = []
for text in lines:
    for kind, variant in variants(text):
        fixed = ftfy.fix_text(variant)
        out, plan = ftfy.fix_and_explain(variant)
        rows.append(
            {
                "kind": kind,
                "in": variant,
                "text": fixed,
                "out": out,
                "plan": [list(step) for step in plan],
            }
        )

path = root / "testdata" / "synthetic.jsonl"
with path.open("w", encoding="utf-8") as f:
    for row in rows:
        f.write(json.dumps(row, ensure_ascii=True) + "\n")
print(f"wrote {len(rows)} rows", file=sys.stderr)
