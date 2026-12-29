#!/usr/bin/env python3
"""Turns the launcher's pixel fonts into plain dot patterns, assets/ui/glyphs.js.

These fonts are made of small squares. The launcher draws all of its text from these patterns, one square on one cell of
its grid, and colours every cell with its dither pattern. The browser never draws a letter, because it would smooth the
edges, and Windows, macOS and Linux each do that in their own way. A finished pattern looks the same everywhere.

Run it again after changing a font or the letters below:  python3 tools/make-glyphs.py   (needs: pip install fonttools brotli)
"""
import json
import pathlib
import re

from fontTools.pens.recordingPen import DecomposingRecordingPen
from fontTools.ttLib import TTFont

HERE = pathlib.Path(__file__).resolve().parent
ASCII = "".join(map(chr, range(32, 127)))
WRITTEN = ASCII + "".join(map(chr, range(0xA1, 0x17F))) + "\u2013\u2014\u2018\u2019\u201a\u201c\u201d\u201e\u2022\u2026\u20ac"  # what file names are made of
# name in the launcher, font file, font units per square, letters
FONTS = [
    ("title", "redaction-50-italic.woff2", 50, ASCII),
    ("play", "redaction-35-bold.woff2", 35, " ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!?"),
    ("huge", "redaction-20-bold.woff2", 20, " 0123456789%GB?"),
    ("text", "century-schoolbook-bold-10.bdf", 1, WRITTEN),
    ("small", "times-bold-10.bdf", 1, WRITTEN),
]
THICKER = {"title"}  # its strokes are one cell wide, too thin to show a pattern of dots: they are made two cells wide
SPACE = {"text": 4, "small": 4}  # the gap between words, where the font's own is too small for the launcher's size
CLEARER = {"small": {  # drawn again, because at this size the font's own f looks like a t, and its u like a v
    "f": (4, 0, 7, [".###", "##.#", "###.", "##..", "##..", "##..", "###."]),
    "u": (6, 0, 5, ["###.##", ".##.##", ".##.##", ".##.##", "..##.#"]),
}}
ARROW = 11, 0, 7, ["...##....", "..##.....", ".##......", "#########", ".##......", "..##.....", "...##...."]  # for "Back"


def dots(rows):
    return [row.replace("#", "1").replace(".", "0") for row in rows]


def packed(step, left, top, rows, thicker=False):
    """The letter as [pen step, left edge, rows above the line, width, dots as hexadecimal, row by row from the top]."""
    if thicker:  # every dot also fills the cell to its right
        rows = ["".join("1" if "1" in pair else "0" for pair in zip("0" + row, row + "0")) for row in rows]
    bits = "".join(rows)
    bits += "0" * (-len(bits) % 4)
    return [step, left, top, len(rows[0]) if rows else 0, "".join(f"{int(bits[i:i + 4], 2):x}" for i in range(0, len(bits), 4))]


def outline(glyphs, name, cell):
    """A letter of a font that draws its squares as outlines: pen step, left edge, rows above the line, rows of dots."""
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
        return step, 0, 0, []
    xs = [x for edge in edges for x, _ in edge]
    ys = [y for edge in edges for _, y in edge]
    if any(v % cell for v in xs + ys):
        raise SystemExit(f"{name} is not on the grid")
    left, right, low, top = min(xs) // cell, max(xs) // cell, min(ys) // cell, max(ys) // cell
    rows = []
    for row in range(int(top) - 1, int(low) - 1, -1):
        rows.append("")
        for column in range(int(left), int(right)):
            x, y = (column + 0.5) * cell, (row + 0.5) * cell
            turns = sum((b[1] > a[1]) - (b[1] < a[1]) for a, b in edges if a[0] == b[0] > x and min(a[1], b[1]) < y < max(a[1], b[1]))
            rows[-1] += "1" if turns else "0"
    return step, int(left), int(top), rows


def bitmaps(file):
    """The letters of a bitmap font (BDF), which lists its dots as they are."""
    letters = {}
    for code, step, width, height, left, low, dots in re.findall(
            r"\nENCODING (\d+)\n(?:.*\n)*?DWIDTH (\d+) .*\nBBX (\d+) (\d+) (-?\d+) (-?\d+)\nBITMAP\n([0-9A-Fa-f\n]*)ENDCHAR", file.read_text("latin-1")):
        rows = [f"{int(line, 16):0{len(line) * 4}b}"[:int(width)] for line in dots.split()]
        letters[chr(int(code))] = int(step), int(left), int(low) + int(height), rows if any("1" in row for row in rows) else []
    return letters


def apart(letters):
    """Pairs of letters that would touch each other, side by side or corner to corner. They get one more cell of room."""
    edges = {}
    for c, (step, left, top, rows) in letters.items():
        edges[c] = step, {i - top: (left + row.index("1"), left + row.rindex("1")) for i, row in enumerate(rows) if "1" in row}
    pairs = {}
    for a, (step, first) in edges.items():
        for b, (_, second) in edges.items():
            if any(step + second[near][0] - right < 2 for row, (_, right) in first.items() for near in (row - 1, row, row + 1) if near in second):
                pairs[a + b] = 1
    return pairs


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


out = ["// Made by tools/make-glyphs.py from the fonts in tools/fonts. Change it there. Their licences are in licenses.txt.",
       "// letter: [how far the pen moves, left edge, rows above the line, width, dots as hexadecimal, row by row]", "export const GLYPHS = {"]
near = ["// pairs of letters that stand closer together or further apart, in cells", "export const KERN = {"]
for kind, file, cell, letters in FONTS:
    if file.endswith(".bdf"):
        found = bitmaps(HERE / "fonts" / file)
        found.update({c: (*size, dots(rows)) for c, (*size, rows) in CLEARER.get(kind, {}).items()})
        pairs = apart({c: found[c] for c in ASCII})
    else:
        font = TTFont(HERE / "fonts" / file)
        names = {c: font.getBestCmap()[ord(c)] for c in letters if ord(c) in font.getBestCmap()}
        glyphs = font.getGlyphSet()
        found, pairs = {c: outline(glyphs, name, cell) for c, name in names.items()}, kerning(font, names, cell)
    missing = [c for c in letters if c not in found]
    if missing:
        raise SystemExit(f"{file} has no {missing}")
    table = {c: packed(*found[c], kind in THICKER) for c in letters}
    if kind in SPACE:
        table[" "][0] = SPACE[kind]
    if kind == "text":
        table["\u2190"] = packed(*ARROW[:3], dots(ARROW[3]))
    out.append(f"  {kind}: {json.dumps(table, ensure_ascii=False, separators=(',', ':'))},")
    near.append(f"  {kind}: {json.dumps(pairs, ensure_ascii=False, separators=(',', ':'))},")
target = HERE.parent / "assets" / "ui" / "glyphs.js"
target.write_text("\n".join(out + ["};"] + near + ["};"]) + "\n", encoding="utf-8")
notices = [p.read_text("utf-8").strip() for p in sorted((HERE / "fonts").glob("*.txt"))]
(target.parent / "licenses.txt").write_text("The launcher's letters were made from these fonts.\n\n" + "\n\n----\n\n".join(notices) + "\n", encoding="utf-8")
print(target, target.stat().st_size, "bytes")
