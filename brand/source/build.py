"""Builds the logo package in brand/ from the mark and the wordmark font.

Usage: python3 brand/source/build.py FONT_DIR
FONT_DIR holds the variable TTFs named in APP["fonts"] at the bottom (from github.com/google/fonts, OFL).
Needs fonttools, skia-pathops, cairosvg and pillow. Text is turned into outlines, so the SVGs need no font.
"""
import io
import os
import sys

import cairosvg
import pathops
from fontTools.pens.boundsPen import BoundsPen
from fontTools.pens.svgPathPen import SVGPathPen
from fontTools.pens.transformPen import TransformPen
from fontTools.svgLib.path import parse_path
from fontTools.ttLib import TTFont
from fontTools.varLib.instancer import instantiateVariableFont
from PIL import Image, ImageDraw

HERE = os.path.dirname(os.path.abspath(__file__))
BRAND = os.path.dirname(HERE)
H = 40.0  # mark height in SVG units; everything else is proportional


def font(dirpath, name, axes):
    return instantiateVariableFont(TTFont(os.path.join(dirpath, name)), axes)


def outline(f, text, size, x, baseline, tracking=0.0):
    """Outlines text at (x, baseline). Returns (path data, right edge)."""
    scale = size / f["head"].unitsPerEm
    glyphs, cmap, hmtx = f.getGlyphSet(), f.getBestCmap(), f["hmtx"]
    pen = SVGPathPen(glyphs)
    cx = x
    for ch in text:
        g = cmap[ord(ch)]
        glyphs[g].draw(TransformPen(pen, (scale, 0, 0, -scale, cx, baseline)))
        cx += hmtx[g][0] * scale + tracking * size
    return pen.getCommands(), cx


def cap_height(f, size):
    bp = BoundsPen(f.getGlyphSet())
    f.getGlyphSet()[f.getBestCmap()[ord("H")]].draw(bp)
    return bp.bounds[3] * size / f["head"].unitsPerEm


def svg(w, h, body):
    return (f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {w:.2f} {h:.2f}" '
            f'width="{w:.2f}" height="{h:.2f}">{body}</svg>\n')


def lockup(app, fonts, mark_body, colors):
    """Mark on the left, wordmark to the right with its cap height centred on the mark."""
    size = H * app["text_ratio"]
    x = H * app.get("mark_ratio", 1) + H * app["gap_ratio"]
    first = fonts[app["runs"][0]["font"]]
    baseline = (H + cap_height(first, size)) / 2
    parts = []
    for run in app["runs"]:
        f = fonts[run["font"]]
        d, x = outline(f, run["text"], size, x, baseline, app.get("tracking", 0.0))
        if d:
            parts.append(f'<path fill="{colors[run["color"]]}" d="{d}"/>')
    width = x - app.get("tracking", 0.0) * size
    return svg(width, H, f'<g>{mark_body}</g>' + "".join(parts))


def knockout(shape_d, cut_d, stroke_width):
    """The shape with the stroked cut taken out of it, as one path, so a one-colour mark needs no mask."""
    shape, cut = pathops.Path(), pathops.Path()
    parse_path(shape_d, shape.getPen())
    parse_path(cut_d, cut.getPen())
    cut.stroke(stroke_width, pathops.LineCap.ROUND_CAP, pathops.LineJoin.ROUND_JOIN, 4)
    cut.convertConicsToQuads()
    result = pathops.op(shape, cut, pathops.PathOp.DIFFERENCE)
    pen = SVGPathPen(None)
    result.draw(pen)
    return pen.getCommands()


def png(svg_text, path, height=None, width=None):
    cairosvg.svg2png(bytestring=svg_text.encode(), write_to=path, output_height=height, output_width=width)


def build(app, font_dir):
    fonts = {k: font(font_dir, *v) for k, v in app["fonts"].items()}
    os.makedirs(os.path.join(BRAND, "svg"), exist_ok=True)
    os.makedirs(os.path.join(BRAND, "png"), exist_ok=True)
    out = {
        "mark.svg": svg(H * app.get("mark_ratio", 1), H, app["mark"](H)),
        "mark-square.svg": svg(H, H, app["mark_square"](H)),
        "logo-light-mode.svg": lockup(app, fonts, app["mark"](H), app["light"]),
        "logo-dark-mode.svg": lockup(app, fonts, app.get("mark_dark", app["mark"])(H), app["dark"]),
    }
    if app.get("mark_tile"):
        out["mark-tile.svg"] = svg(H, H, app["mark_tile"](H))
    if app.get("mono_mark"):
        for name, color in (("black", "#000000"), ("white", "#FFFFFF")):
            colors = {k: color for k in app["light"]}
            out[f"logo-mono-{name}.svg"] = lockup(app, fonts, app["mono_mark"](H, color), colors)
            out[f"mark-mono-{name}.svg"] = svg(H, H, app["mono_mark"](H, color))
    for name, text in out.items():
        with open(os.path.join(BRAND, "svg", name), "w") as fh:
            fh.write(text)
        stem = name[:-4]
        if stem.startswith("mark"):
            sizes = (16, 32, 48, 64, 128, 180, 192, 256, 512, 1024) if stem in ("mark", "mark-square", "mark-tile") else (512,)
            for s in sizes:
                png(text, os.path.join(BRAND, "png", f"{stem}-{s}.png"), height=s)
        else:
            for s in (48, 96, 192):
                png(text, os.path.join(BRAND, "png", f"{stem}-{s}h.png"), height=s)
    preview(app, out)
    print("built", sorted(out))


def preview(app, out):
    """A sheet of the logos on the app's own light and dark backgrounds, for reviewing the set."""
    def img(text, h):
        buf = io.BytesIO()
        cairosvg.svg2png(bytestring=text.encode(), write_to=buf, output_height=h)
        return Image.open(io.BytesIO(buf.getvalue())).convert("RGBA")

    rows = [("logo-light-mode.svg", "logo-dark-mode.svg")]
    if "logo-mono-black.svg" in out:
        rows.append(("logo-mono-black.svg", "logo-mono-white.svg"))
    logos = [[img(out[a], 120), img(out[b], 120)] for a, b in rows]
    col_w = max(i.width for r in logos for i in r) + 160
    mark = img(out["mark.svg"], 160)
    height = 80 + len(rows) * 200 + 240
    sheet = Image.new("RGBA", (col_w * 2, height))
    ImageDraw.Draw(sheet).rectangle([0, 0, col_w, height], fill=app["preview_bg"][0])
    ImageDraw.Draw(sheet).rectangle([col_w, 0, col_w * 2, height], fill=app["preview_bg"][1])
    for i, (left, right) in enumerate(logos):
        y = 80 + i * 200
        sheet.alpha_composite(left, (80, y))
        sheet.alpha_composite(right, (col_w + 80, y))
    y = 80 + len(rows) * 200
    sizes = (160, 64, 32, 16)
    for col in (0, col_w):
        x = col + 80
        for s in sizes:
            m = mark if s == 160 else img(out["mark.svg"], s)
            sheet.alpha_composite(m, (x, y + 160 - s))
            x += m.width + 40
    sheet.convert("RGB").save(os.path.join(BRAND, "preview.png"), optimize=True)


# Honeydew 2: the melon slice from version 1 (public/logo.png and the app icons in
# Hudsonville-Digital-Foundry/honeydew-v1), redrawn as a vector, with the name in Atkinson Hyperlegible Next
# 700, the app's font. The slice is a half circle tipped 14.4 degrees, drawn in a box 345 by 225 units.
RIND, FLESH, HEART, NIGHT = "#ABCB28", "#E1F35B", "#F5FF93", "#1D2B4A"
VIEW_X, VIEW_Y, VIEW_W, VIEW_H = -175, -50, 345, 225


def _half(r):
    return f"M{-r} 0A{r} {r} 0 0 0 {r} 0Z"


def _slice():
    return (f'<g transform="rotate(14.4)"><path d="{_half(160)}" fill="{RIND}"/><path d="{_half(143)}" fill="{FLESH}"/>'
            f'<path d="{_half(104)}" fill="{HEART}"/>'
            f'<path d="{_half(160)}" fill="none" stroke="#000" stroke-width="13" stroke-linejoin="round"/>'
            '<ellipse cx="-42" cy="30" rx="11" ry="12" fill="#000"/><ellipse cx="42" cy="30" rx="11" ry="12" fill="#000"/>'
            '<path d="M-20 47Q0 68 20 47" fill="none" stroke="#000" stroke-width="9" stroke-linecap="round"/></g>')


def _melon(h):
    s = h / VIEW_H
    return f'<g transform="scale({s:.5f}) translate({-VIEW_X} {-VIEW_Y})">{_slice()}</g>'


def _tile(h, rounded):
    # The slice centred on a night-blue square (Honeydew 2's theme color), 76% of the width.
    s = h * 0.76 / VIEW_W
    dx, dy = (h - VIEW_W * s) / 2, (h - VIEW_H * s) / 2 + h * 0.03
    rx = f' rx="{h * 0.22:.3f}"' if rounded else ""
    return (f'<rect width="{h}" height="{h}"{rx} fill="{NIGHT}"/>'
            f'<g transform="translate({dx:.3f} {dy:.3f}) scale({s:.5f}) translate({-VIEW_X} {-VIEW_Y})">{_slice()}</g>')


APP = {
    "fonts": {"sans": ("AtkinsonHyperlegibleNext[wght].ttf", {"wght": 700})},
    "runs": [{"text": "Honeydew 2", "font": "sans", "color": "ink"}],
    "mark_ratio": VIEW_W / VIEW_H,
    "text_ratio": 0.62,
    "gap_ratio": 0.28,
    "light": {"ink": "#1D2B4A"},
    "dark": {"ink": "#E9EEDD"},
    "mark": _melon,
    "mark_square": lambda h: _tile(h, False),
    "mark_tile": lambda h: _tile(h, True),
    "preview_bg": ("#FFFFFF", "#10182B"),
}

if __name__ == "__main__":
    build(APP, sys.argv[1])
