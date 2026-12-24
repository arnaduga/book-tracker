#!/usr/bin/env python3
"""Regenerates the app icons in web/static/icons (needs Pillow). Colors are the light-theme design tokens."""
from PIL import Image, ImageDraw
import os

BG, INK, MINT, PEACH = "#f4ebe0", "#1f1b16", "#cfe8bd", "#f6d3b8"
OUT = os.path.join(os.path.dirname(__file__), "..", "web", "static", "icons")
S = 1024  # drawn large, then downscaled for smooth edges


def artwork(d, scale, ox, oy):
    """A book with a hard offset shadow, in a 640-unit box placed at (ox, oy)."""
    u = scale / 640.0
    def r(x0, y0, x1, y1, fill, width=0, radius=0):
        box = [ox + x0 * u, oy + y0 * u, ox + x1 * u, oy + y1 * u]
        d.rounded_rectangle(box, radius=radius * u, fill=fill, outline=INK if width else None, width=int(width * u))
    r(70, 70, 590, 590, INK, 0, 36)                 # hard shadow
    r(30, 30, 550, 550, MINT, 22, 36)                # cover
    r(30, 30, 140, 550, PEACH, 22, 36)               # spine
    r(210, 150, 480, 190, INK, 0, 14)                # title lines
    r(210, 230, 420, 270, INK, 0, 14)
    r(210, 430, 330, 470, INK, 0, 14)


def icon(size, maskable):
    img = Image.new("RGB", (S, S), BG)
    d = ImageDraw.Draw(img)
    # Maskable icons keep the art inside the central 80% (launchers crop the rest).
    box = S * (0.50 if maskable else 0.66)
    off = (S - box * (620 / 640)) / 2
    artwork(d, box, off, off)
    return img.resize((size, size), Image.LANCZOS)


os.makedirs(OUT, exist_ok=True)
icon(192, False).save(os.path.join(OUT, "icon-192.png"))
icon(512, False).save(os.path.join(OUT, "icon-512.png"))
icon(512, True).save(os.path.join(OUT, "icon-maskable-512.png"))
icon(180, False).save(os.path.join(OUT, "apple-touch-icon.png"))
icon(32, False).save(os.path.join(OUT, "favicon-32.png"))
print("icons written to", os.path.abspath(OUT))
