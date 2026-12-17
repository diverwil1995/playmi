# /// script
# requires-python = ">=3.12"
# dependencies = ["pillow==13.0.0", "numpy==2.5.5"]
# ///
"""Turn Gemini's mascot pictures into the files playmi serves.

Prompts are in docs/mascot-prompts.md. Run from the repository root:

    uv run scripts/make-mascot.py OUT_DIR ANIMAL NAME=FILE [NAME=FILE ...]

NAME is what the picture is, as in the prompts: a pose (wave, stand, peek, cheer, dizzy, crown), avatar, a pair
(pair-talk, pair-peek, pair-cheer, pair-crowd, pair-dizzy, pair-hug) or a card (jack, queen, king, ace-spades).

- Poses and pairs: the white background becomes transparent, the picture is trimmed and scaled to fit 360px
  (docs/design.md: at most twice the size on screen), saved as <name>.webp
- Avatar: the same, the whole bust scaled to fit inside the 96px circle that frontend/app/avatar.tsx crops it to,
  saved as avatar.webp; a character touching the picture's edge is cut off there, so the script stops
- Cards: Gemini draws a chest-up half above a straight line; the line is cut off and the half is joined with a copy
  turned 180 degrees, 240px tall and 256 colors like the duck cards, saved as card-<name>.png. When the half
  is long, it is cut at the chest so the card is as stout as the duck's; NAME:RATIO=FILE sets that cut for one card
  (half height over width, default 1.0, larger keeps more of the costume)

The pictures go to OUT_DIR/ANIMAL/, laid out like frontend/public/mascot, and OUT_DIR/ANIMAL-preview.png shows each
duck picture above the new one, on a colored background so holes in the character show, and the avatars on a circle
as players see them. Check it before using the pictures.
"""

import sys
from pathlib import Path

import numpy as np
from PIL import Image, ImageDraw

POSES = ["wave", "stand", "peek", "cheer", "dizzy", "crown"]
PAIRS = ["pair-talk", "pair-peek", "pair-cheer", "pair-crowd", "pair-dizzy", "pair-hug"]
CARDS = ["jack", "queen", "king", "ace-spades"]
NAMES = POSES + ["avatar"] + PAIRS + CARDS
PICTURE = 360
AVATAR = 96
CARD = 240
CARD_RATIO = 1.0
MASCOT = Path(__file__).resolve().parent.parent / "frontend/public/mascot"
MAGENTA = (255, 0, 255)


class Unexpected(Exception):
    pass


def remove_background(img):
    """Make the white connected to the edges transparent; white enclosed by outlines stays."""
    work = img.copy()
    w, h = work.size
    edges = [(x, y) for x in range(0, w, 40) for y in (0, h - 1)] + [(x, y) for y in range(0, h, 40) for x in (0, w - 1)]
    for p in edges:
        if work.getpixel(p) != MAGENTA and min(work.getpixel(p)) > 225:
            ImageDraw.floodfill(work, p, MAGENTA, thresh=40)
    bg = (np.asarray(work) == MAGENTA).all(axis=2)
    if bg.mean() < 0.3:
        raise Unexpected("the background is not plain white; ask Gemini again for a plain white background")
    return Image.fromarray(np.dstack([np.asarray(img), np.where(bg, 0, 255).astype(np.uint8)]), "RGBA")


def scale(img, width, height):
    # Premultiplied, so the transparent white leaves no pale fringe.
    return img.convert("RGBa").resize((width, height), Image.LANCZOS).convert("RGBA")


def fit(img, box):
    img = img.crop(img.getbbox())
    f = min(1, box / max(img.size))
    return scale(img, round(img.width * f), round(img.height * f))


def avatar(img):
    l, t, r, b = img.getbbox()
    if min(l, t, img.width - r, img.height - b) < 8:
        raise Unexpected("the character touches the picture's edge; ask Gemini again with the whole bust inside the picture")
    img = img.crop((l, t, r, b))
    ys, xs = np.nonzero(np.asarray(img)[:, :, 3] > 128)
    # The radius around the box's center that holds the whole bust; the circle leaves a pixel of margin.
    radius = np.hypot(xs + 0.5 - img.width / 2, ys + 0.5 - img.height / 2).max()
    side = round(2 * radius * AVATAR / (AVATAR - 2))
    square = Image.new("RGBA", (side, side))
    square.paste(img, ((side - img.width) // 2, (side - img.height) // 2))
    return scale(square, AVATAR, AVATAR)


def in_circle(img):
    """The avatar as avatar.tsx draws it, on a circle of a color that is no animal's own."""
    big = 4 * img.width
    mask = Image.new("L", (big, big))
    ImageDraw.Draw(mask).ellipse((0, 0, big - 1, big - 1), 255)
    out = Image.new("RGBA", img.size, "#8E7BD6")
    out.alpha_composite(img.convert("RGBA"))
    out.putalpha(mask.resize(img.size, Image.LANCZOS))
    return out


def cut_at_line(img):
    """Crop just above the horizontal line Gemini draws under a card half."""
    d = np.asarray(img).max(axis=2) < 110
    wide = np.where(d.sum(axis=1) > 0.5 * img.width)[0]
    if len(wide) == 0 or wide[-1] < 0.6 * img.height:
        raise Unexpected("no line under the half; ask Gemini again for the picture cut off by a straight line")
    y = wide[-1] - 5  # inside the line, above its rounded bottom
    xs = np.where(d[y])[0]
    xl, xr = xs[0] + 40, xs[-1] - 40  # the line without its rounded ends
    # The line is solid ink across its whole extent; the body above it is not, even a black knight's.
    while y > 0 and d[y - 1, xl:xr].mean() > 0.85:
        y -= 1
    return img.crop((0, 0, img.width, y - 3))


def card(img, ratio):
    half = remove_background(cut_at_line(img))
    l, t, r, _ = half.getbbox()
    half = half.crop((l, t, r, half.height))
    if half.height > ratio * half.width:
        half = half.crop((0, 0, half.width, round(ratio * half.width)))
        l, _, r, _ = half.getbbox()
        half = half.crop((l, 0, r, half.height))
    full = Image.new("RGBA", (half.width, half.height * 2))
    full.paste(half, (0, 0))
    full.paste(half.rotate(180), (0, half.height))
    return scale(full, round(full.width * CARD / full.height), CARD).quantize(256, method=Image.Quantize.FASTOCTREE)


def make(name, src, ratio):
    img = Image.open(src).convert("RGB")
    if name in CARDS:
        return card(img, ratio), f"card-{name}.png"
    if name == "avatar":
        return avatar(remove_background(img)), "avatar.webp"
    return fit(remove_background(img), PICTURE), f"{name}.webp"


def duck(name):
    path = MASCOT / "duck" / (f"card-{name}.png" if name in CARDS else f"{name}.webp")
    return Image.open(path) if path.exists() else None


def preview(made, path):
    gap = 16
    cells = []
    for name, im in made:
        d = duck(name)
        if name == "avatar":
            new = [in_circle(im), in_circle(im.resize((36, 36), Image.LANCZOS))]
            d = in_circle(d) if d else None
        else:
            new = [im]
        cells.append((name, d, new))
    cw = max(sum(i.width for i in new) + 40 * (len(new) - 1) for _, _, new in cells) + 2 * gap
    cw = max(cw, max((d.width for _, d, _ in cells if d), default=0) + 2 * gap)
    top = max((d.height for _, d, _ in cells if d), default=0)
    ch = 20 + top + gap + max(n[0].height for _, _, n in cells) + 2 * gap
    cols = min(6, len(cells))
    sheet = Image.new("RGB", (gap + cols * (cw + gap), gap + -(-len(cells) // cols) * (ch + gap)), "#C9B8EF")
    draw = ImageDraw.Draw(sheet)
    for i, (name, d, new) in enumerate(cells):
        x, y = gap + i % cols * (cw + gap), gap + i // cols * (ch + gap)
        draw.text((x, y), name, fill="#24133F")
        if d:
            d = d.convert("RGBA")
            sheet.paste(d, (x + (cw - d.width) // 2, y + 20), d)
        nx = x + gap
        for im in new:
            im = im.convert("RGBA")
            sheet.paste(im, (nx, y + 20 + top + gap), im)
            nx += im.width + 40
    sheet.save(path)


def main():
    if len(sys.argv) < 4:
        sys.exit(__doc__)
    out, animal = Path(sys.argv[1]), sys.argv[2]
    folder = out / animal
    folder.mkdir(parents=True, exist_ok=True)
    made, failed = [], False
    for arg in sys.argv[3:]:
        name, _, src = arg.partition("=")
        name, _, ratio = name.partition(":")
        if name not in NAMES or not src:
            sys.exit(f"{arg}: expected NAME=FILE or, for a card, NAME:RATIO=FILE; NAME is one of {', '.join(NAMES)}")
        try:
            im, suffix = make(name, src, float(ratio or CARD_RATIO))
        except Unexpected as e:
            print(f"{name}: {e}", file=sys.stderr)
            failed = True
            continue
        dest = folder / suffix
        if dest.suffix == ".webp":
            im.save(dest, quality=85, method=6)
        else:
            im.save(dest, optimize=True)
        made.append((name, im))
        print(f"{dest}  {im.width}x{im.height}  {dest.stat().st_size // 1024} KB")
    if made:
        preview(made, out / f"{animal}-preview.png")
        print(f"{out / f'{animal}-preview.png'}: check it before using the pictures")
    sys.exit(1 if failed else 0)


main()
