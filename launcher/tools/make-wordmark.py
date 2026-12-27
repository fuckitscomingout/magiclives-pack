"""Builds assets/ui/word.png, the FLESHCRAFT wordmark the launcher's shader draws, one texel per screen cell.

The letters are the capitals of Redaction 20 Bold (SIL Open Font License), which are drawn on a 35-pixel-tall grid,
so one font pixel becomes exactly one cell. Red channel: the letters. Blue channel: the soft shadow behind them.

usage: python3 make-wordmark.py redaction-20-latin-700-normal.woff2 ../assets/ui/word.png      (needs fonttools, brotli, pillow)
"""
import sys
from fontTools.pens.recordingPen import DecomposingRecordingPen
from fontTools.ttLib import TTFont
from PIL import Image, ImageFilter

UNIT, ASCENT, DESCENT, PAD, GAP = 20, 38, 4, 14, 7


def glyph(font, ch):
    """One capital as a 1-bit image, sampled at the centre of every font pixel (non-zero winding rule)."""
    glyphs, pen = font.getGlyphSet(), None
    g = glyphs[font.getBestCmap()[ord(ch)]]
    pen = DecomposingRecordingPen(glyphs)
    g.draw(pen)
    outlines, cur = [], []
    for op, args in pen.value:
        if op == "moveTo":
            cur = [args[0]]
        elif op == "lineTo":
            cur.append(args[0])
        elif op in ("closePath", "endPath"):
            outlines.append(cur)
    w = round(g.width / UNIT)
    im = Image.new("L", (w + 4, ASCENT + DESCENT))
    for y in range(im.height):
        cy = (ASCENT - y - 0.5) * UNIT
        for x in range(im.width):
            cx, wind = (x - 2 + 0.5) * UNIT, 0
            for c in outlines:
                for (x1, y1), (x2, y2) in zip(c, c[1:] + c[:1]):
                    if (y1 <= cy) != (y2 <= cy) and x1 + (cy - y1) * (x2 - x1) / (y2 - y1) > cx:
                        wind += 1 if y2 > y1 else -1
            if wind:
                im.putpixel((x, y), 255)
    return im, w


def word(font, text):
    parts = [glyph(font, c) for c in text]
    line = Image.new("L", (sum(w for _, w in parts) + 4, ASCENT + DESCENT))
    x = 0
    for im, w in parts:
        line.paste(255, (x, 0), im)
        x += w
    return line.crop(line.getbbox())


def main():
    font = TTFont(sys.argv[1])
    top, bottom = word(font, "FLESH"), word(font, "CRAFT")
    letters = Image.new("L", (max(top.width, bottom.width) + 2 * PAD, top.height + bottom.height + GAP + 2 * PAD))
    letters.paste(255, (PAD + 1, PAD), top)
    letters.paste(255, (PAD, PAD + top.height + GAP), bottom)
    shadow = letters.filter(ImageFilter.MaxFilter(9)).filter(ImageFilter.GaussianBlur(3.2))
    Image.merge("RGB", (letters, Image.new("L", letters.size), shadow)).save(sys.argv[2], optimize=True)
    print(f"{sys.argv[2]}: {letters.width}x{letters.height} cells, letters start at {PAD},{PAD}")


main()
