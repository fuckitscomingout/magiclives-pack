#!/usr/bin/env python3
"""Turns the launcher's four pixel fonts into plain dot patterns, assets/ui/glyphs.js.

These fonts are drawn from small squares. The launcher shows them so that one square is exactly one cell of its grid.
Leaving that to the browser gives different results, because Windows, macOS and Linux each smooth letters in their own
way: on Windows the strokes came out twice as thick. A finished pattern looks the same everywhere.

Run it again after changing a font or the letters below:  python3 tools/make-glyphs.py   (needs: pip install fonttools brotli)
"""
import json
import pathlib

from fontTools.pens.recordingPen import DecomposingRecordingPen
from fontTools.ttLib import TTFont

HERE = pathlib.Path(__file__).resolve().parent
ASCII = "".join(map(chr, range(32, 127)))
ACCENTS = "".join(map(chr, range(0xC0, 0x100)))
# name in the launcher, font file, font units per square, letters
FONTS = [
    ("label", "departure-mono.woff2", 50, ASCII + ACCENTS + "\u2190"),
    ("title", "redaction-50-italic.woff2", 50, ASCII),
    ("play", "redaction-35-bold.woff2", 35, " ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!?"),
    ("huge", "redaction-20-bold.woff2", 20, " 0123456789%GB?"),
]


def pattern(glyphs, name, cell):
    """The letter as [pen step, left edge, rows above the line, width, dots as hexadecimal, row by row from the top]."""
    pen = DecomposingRecordingPen(glyphs)
    glyphs[name].draw(pen)
    edges, start, last = [], None, None
    for op, points in pen.value:
        if op == "moveTo":
            start = last = points[0]
        elif op == "lineTo":
            edges.append((last, points[0]))
            last = points[0]
        elif op == "closePath":
            edges.append((last, start))
        else:
            raise SystemExit(f"{name} is not made of squares")
    step = round(glyphs[name].width / cell)
    if not edges:
        return [step, 0, 0, 0, ""]
    xs = [x for edge in edges for x, _ in edge]
    ys = [y for edge in edges for _, y in edge]
    if any(v % cell for v in xs + ys):
        raise SystemExit(f"{name} is not on the grid")
    left, right, low, top = min(xs) // cell, max(xs) // cell, min(ys) // cell, max(ys) // cell
    bits = ""
    for row in range(int(top) - 1, int(low) - 1, -1):
        for column in range(int(left), int(right)):
            x, y = (column + 0.5) * cell, (row + 0.5) * cell
            turns = sum((b[1] > a[1]) - (b[1] < a[1]) for a, b in edges if a[0] == b[0] > x and min(a[1], b[1]) < y < max(a[1], b[1]))
            bits += "1" if turns else "0"
    bits += "0" * (-len(bits) % 4)
    return [step, int(left), int(top), int(right - left), "".join(f"{int(bits[i:i + 4], 2):x}" for i in range(0, len(bits), 4))]


def kerning(font, names, cell):
    """Pairs of letters that stand closer together or further apart, in whole cells."""
    pairs = {}
    table = font["GPOS"].table if "GPOS" in font else None
    wanted = {i for f in table.FeatureList.FeatureRecord if f.FeatureTag == "kern" for i in f.Feature.LookupListIndex} if table else ()
    for i in sorted(wanted):
        for sub in table.LookupList.Lookup[i].SubTable:
            sub = getattr(sub, "ExtSubTable", sub)
            if sub.LookupType != 2:
                continue
            covered = {name: at for at, name in enumerate(sub.Coverage.glyphs)}
            for a, first in names.items():
                if first not in covered:
                    continue
                if sub.Format == 1:
                    values = {r.SecondGlyph: r.Value1 for r in sub.PairSet[covered[first]].PairValueRecord}
                else:
                    row = sub.Class1Record[sub.ClassDef1.classDefs.get(first, 0)].Class2Record
                    values = None
                for b, second in names.items():
                    value = values.get(second) if values is not None else row[sub.ClassDef2.classDefs.get(second, 0)].Value1
                    if value is not None and (values is None or second in values):
                        pairs.setdefault(a + b, getattr(value, "XAdvance", 0) or 0)
    return {pair: round(v / cell) for pair, v in pairs.items() if round(v / cell)}


out = ["// Made by tools/make-glyphs.py from the fonts in tools/fonts. Change it there.",
       "// letter: [how far the pen moves, left edge, rows above the line, width, dots as hexadecimal, row by row]", "export const GLYPHS = {"]
near = ["// pairs of letters that stand closer together or further apart, in cells", "export const KERN = {"]
for kind, file, cell, letters in FONTS:
    font = TTFont(HERE / "fonts" / file)
    names = {c: font.getBestCmap()[ord(c)] for c in letters if ord(c) in font.getBestCmap()}
    missing = [c for c in letters if c not in names]
    if missing:
        raise SystemExit(f"{file} has no {missing}")
    glyphs = font.getGlyphSet()
    table = {c: pattern(glyphs, name, cell) for c, name in names.items()}
    out.append(f"  {kind}: {json.dumps(table, ensure_ascii=False, separators=(',', ':'))},")
    near.append(f"  {kind}: {json.dumps(kerning(font, names, cell), ensure_ascii=False, separators=(',', ':'))},")
target = HERE.parent / "assets" / "ui" / "glyphs.js"
target.write_text("\n".join(out + ["};"] + near + ["};"]) + "\n", encoding="utf-8")
print(target, target.stat().st_size, "bytes")
