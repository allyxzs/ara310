"""Gera logo, banner, prints e GIF demonstrativo do ARA 310.

Uso:  python tools/generate_assets.py
Requer Pillow (apenas para gerar os assets; o agente em si não precisa dele).
"""

from __future__ import annotations

import math
import random
from pathlib import Path

from PIL import Image, ImageDraw, ImageFilter, ImageFont

ROOT = Path(__file__).resolve().parents[1]
ASSETS = ROOT / "assets"
ASSETS.mkdir(exist_ok=True)

BG = (4, 20, 26)
CARD = (10, 37, 48)
LINE = (14, 116, 144)
TEXT = (240, 253, 255)
MUTED = (165, 216, 232)
TEAL = (0, 173, 216)
TEAL_DARK = (8, 145, 178)
ORANGE = (255, 122, 0)
GREEN = (74, 222, 128)

FONT_DIR = Path("/usr/share/fonts/truetype/dejavu")


def font(size: int, bold: bool = False, mono: bool = False) -> ImageFont.FreeTypeFont:
    name = ("DejaVuSansMono" if mono else "DejaVuSans") + ("-Bold" if bold else "") + ".ttf"
    return ImageFont.truetype(str(FONT_DIR / name), size)


def lerp(a, b, t):
    return tuple(round(a[i] + (b[i] - a[i]) * t) for i in range(3))


def gradient(size, stops=(TEAL, TEAL_DARK, ORANGE)) -> Image.Image:
    width, height = size
    img = Image.new("RGB", size)
    px = img.load()
    for y in range(height):
        for x in range(width):
            t = (x / max(width - 1, 1) + y / max(height - 1, 1)) / 2
            if t < 0.5:
                px[x, y] = lerp(stops[0], stops[1], t * 2)
            else:
                px[x, y] = lerp(stops[1], stops[2], (t - 0.5) * 2)
    return img


def rounded_gradient(size, radius) -> Image.Image:
    base = gradient(size).convert("RGBA")
    mask = Image.new("L", size, 0)
    ImageDraw.Draw(mask).rounded_rectangle([0, 0, size[0] - 1, size[1] - 1], radius, fill=255)
    base.putalpha(mask)
    return base


def glow_background(size) -> Image.Image:
    img = Image.new("RGB", size, BG)
    glow = Image.new("RGB", size, (0, 0, 0))
    draw = ImageDraw.Draw(glow)
    draw.ellipse([-220, -260, 620, 420], fill=(0, 120, 150))
    draw.ellipse([size[0] - 560, -240, size[0] + 240, 420], fill=(150, 70, 0))
    glow = glow.filter(ImageFilter.GaussianBlur(120))
    return Image.blend(img, Image.blend(img, glow, 0.85), 0.9)


def hexagon(cx, cy, r, rotation=0):
    pts = []
    for i in range(6):
        ang = math.radians(rotation + 60 * i - 90)
        pts.append((cx + r * math.cos(ang), cy + r * math.sin(ang)))
    return pts


def draw_logo(size: int = 1024) -> Image.Image:
    img = Image.new("RGBA", (size, size), (0, 0, 0, 0))
    tile = rounded_gradient((size, size), int(size * 0.23))
    img.alpha_composite(tile)
    draw = ImageDraw.Draw(img)
    # hexágono branco com triângulo laranja dentro
    cx, cy = size / 2, size * 0.42
    r = size * 0.30
    draw.polygon(hexagon(cx, cy, r), outline=(255, 255, 255, 255), width=max(8, size // 55))
    tri = [(cx, cy - r * 0.55), (cx - r * 0.52, cy + r * 0.42), (cx + r * 0.52, cy + r * 0.42)]
    draw.polygon(tri, fill=(255, 122, 0, 255))
    draw.line([(size * 0.30, size * 0.70), (size * 0.70, size * 0.70)],
              fill=(255, 122, 0, 255), width=max(5, size // 70))
    f2 = font(int(size * 0.115), bold=True)
    draw.text((size / 2, size * 0.865), "ARA 310", font=f2, fill=(255, 255, 255, 255), anchor="mm")
    return img


def save_logo() -> None:
    draw_logo(1024).save(ASSETS / "logo.png")
    (ASSETS / "logo.svg").write_text(
        """<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1024 1024">
  <defs><linearGradient id="g" x1="0" y1="0" x2="1" y2="1">
    <stop offset="0" stop-color="#00ADD8"/><stop offset=".55" stop-color="#0891b2"/>
    <stop offset="1" stop-color="#FF7A00"/></linearGradient></defs>
  <rect width="1024" height="1024" rx="235" fill="url(#g)"/>
  <polygon points="512,133 840,322 840,702 512,891 184,702 184,322" fill="none" stroke="#ffffff" stroke-width="34"/>
  <polygon points="512,300 700,640 324,640" fill="#FF7A00"/>
  <rect x="307" y="700" width="410" height="26" fill="#FF7A00"/>
  <text x="512" y="905" text-anchor="middle" font-family="Arial,sans-serif" font-size="118" font-weight="bold" fill="#ffffff">ARA 310</text>
</svg>
""",
        encoding="utf-8",
    )


def save_banner() -> None:
    img = glow_background((1600, 520))
    draw = ImageDraw.Draw(img)
    img.paste(draw_logo(340), (90, 90), draw_logo(340))
    draw.text((500, 118), "ARA 310", font=font(104, bold=True), fill=TEXT)
    draw.text((504, 246), "Um agente com uma função específica:", font=font(38), fill=MUTED)
    draw.text((504, 300), "geometria computacional 2D em Go.", font=font(38, bold=True), fill=TEAL)
    chips = ["distância", "fecho convexo", "triângulos", "círculos", "transformações"]
    x = 504
    for chip in chips:
        w = draw.textlength(chip, font=font(24, bold=True)) + 36
        draw.rounded_rectangle([x, 392, x + w, 452], 30, outline=LINE, width=2, fill=CARD)
        draw.text((x + w / 2, 422), chip, font=font(24, bold=True), fill=TEXT, anchor="mm")
        x += w + 12
    img.save(ASSETS / "banner.png")


def browser_frame(title: str) -> tuple[Image.Image, ImageDraw.ImageDraw]:
    img = glow_background((1400, 900))
    draw = ImageDraw.Draw(img)
    draw.rounded_rectangle([60, 50, 1340, 850], 28, fill=(7, 30, 38), outline=LINE, width=2)
    for i, color in enumerate([(255, 95, 86), (255, 189, 46), (39, 201, 63)]):
        draw.ellipse([92 + i * 34, 82, 112 + i * 34, 102], fill=color)
    draw.rounded_rectangle([220, 74, 820, 110], 18, fill=CARD)
    draw.text((244, 92), title, font=font(20, mono=True), fill=MUTED, anchor="lm")
    return img, draw


def save_screenshot_web() -> None:
    img, draw = browser_frame("127.0.0.1:3100")
    logo = draw_logo(92)
    img.paste(logo, (130, 160), logo)
    draw.text((130, 286), "ARA 310", font=font(64, bold=True), fill=TEXT)
    draw.text((132, 366), "Geometria computacional 2D em Go, passo a passo.", font=font(28), fill=MUTED)
    draw.rounded_rectangle([130, 430, 1270, 790], 26, fill=CARD, outline=LINE, width=2)
    draw.rounded_rectangle([165, 465, 1010, 535], 18, fill=(4, 20, 26), outline=TEAL, width=2)
    draw.text((190, 500), "distancia de (0,0) a (3,4)", font=font(30, mono=True), fill=TEXT, anchor="lm")
    draw.rounded_rectangle([1030, 465, 1235, 535], 18, fill=TEAL)
    draw.text((1132, 500), "Resolver", font=font(28, bold=True), fill=(4, 20, 26), anchor="mm")
    draw.text((165, 575), "DISTÂNCIA ENTRE PONTOS", font=font(21, bold=True), fill=TEAL)
    draw.text((165, 612), "5", font=font(54, bold=True), fill=TEXT)
    draw.text((165, 692), "1. Uso d = √((x₂ − x₁)² + (y₂ − y₁)²).", font=font(27), fill=MUTED)
    draw.text((165, 734), "2. d = √(3² + 4²) = √25 = 5.", font=font(27), fill=MUTED)
    img.save(ASSETS / "screenshot-web.png")


def save_screenshot_cli() -> None:
    img, draw = browser_frame("terminal — ara310")
    lines = [
        ("$ ara310 \"area do triangulo (0,0) (4,0) (0,3)\"", TEAL, True),
        ("", TEXT, False),
        ("ARA 310 · Área do triângulo", TEXT, True),
        ("  Entrada  : triângulo (0,0), (4,0), (0,3)", MUTED, False),
        ("  Resultado: 6", GREEN, True),
        ("  Passo a passo:", MUTED, False),
        ("    1. Uso a fórmula do determinante.", MUTED, False),
        ("    2. A = ½·|4·3 − 0·0| = 6.", MUTED, False),
        ("  LaTeX    : A = 6", ORANGE, False),
        ("", TEXT, False),
        ("$ ara310 \"hull de (0,0) (1,1) (2,0) (1,2)\"", TEAL, True),
        ("  Resultado: (0, 0), (2, 0), (1, 2)", GREEN, True),
    ]
    y = 175
    for text, color, bold in lines:
        draw.text((120, y), text, font=font(30, bold=bold, mono=True), fill=color)
        y += 48
    img.save(ASSETS / "screenshot-cli.png")


def convex_hull(points):
    points = sorted(set(points))
    if len(points) < 3:
        return points

    def cross(o, a, b):
        return (a[0] - o[0]) * (b[1] - o[1]) - (a[1] - o[1]) * (b[0] - o[0])

    lower = []
    for p in points:
        while len(lower) >= 2 and cross(lower[-2], lower[-1], p) <= 0:
            lower.pop()
        lower.append(p)
    upper = []
    for p in reversed(points):
        while len(upper) >= 2 and cross(upper[-2], upper[-1], p) <= 0:
            upper.pop()
        upper.append(p)
    return lower[:-1] + upper[:-1]


def save_screenshot_graph() -> None:
    """Fecho convexo de pontos aleatórios (varredura de Graham)."""
    random.seed(310)
    img = glow_background((1400, 900))
    draw = ImageDraw.Draw(img)
    draw.rounded_rectangle([60, 50, 1340, 850], 28, fill=(7, 30, 38), outline=LINE, width=2)
    draw.text((120, 100), "Fecho convexo: 28 pontos, hull com 8 vértices",
              font=font(38, bold=True), fill=TEXT)
    left, top, right, bottom = 150, 190, 1250, 690
    pts = [(random.uniform(0, 100), random.uniform(0, 100)) for _ in range(28)]
    hull = convex_hull(pts)

    def proj(p):
        x = left + p[0] / 100 * (right - left)
        y = bottom - p[1] / 100 * (bottom - top)
        return (x, y)

    for i in range(11):
        x = left + i * (right - left) / 10
        y = top + i * (bottom - top) / 10
        draw.line([x, top, x, bottom], fill=(14, 116, 144), width=1)
        draw.line([left, y, right, y], fill=(14, 116, 144), width=1)
    hull_px = [proj(p) for p in hull]
    draw.polygon(hull_px, fill=(0, 173, 216, 60), outline=ORANGE, width=4)
    for p in pts:
        x, y = proj(p)
        r = 7 if p in hull else 5
        color = ORANGE if p in hull else TEAL
        draw.ellipse([x - r, y - r, x + r, y + r], fill=color, outline=(255, 255, 255), width=2)
    draw.rounded_rectangle([170, 715, 680, 795], 18, fill=CARD, outline=LINE)
    draw.ellipse([200, 740, 226, 766], fill=TEAL)
    draw.text((240, 753), "ponto", font=font(27, bold=True), fill=TEXT, anchor="lm")
    draw.line([330, 753, 370, 753], fill=ORANGE, width=5)
    draw.text((384, 753), "fecho convexo", font=font(27, bold=True), fill=TEXT, anchor="lm")
    img.save(ASSETS / "screenshot-stats.png")


def save_demo_gif() -> None:
    prompt = "hull de (0,0) (1,1) (2,0) (1,2)"
    frames: list[Image.Image] = []
    total = 42
    for frame_no in range(total):
        img = glow_background((960, 540))
        draw = ImageDraw.Draw(img)
        logo = draw_logo(72)
        img.paste(logo, (56, 44), logo)
        draw.text((148, 58), "ARA 310", font=font(42, bold=True), fill=TEXT)
        draw.text((150, 108), "geometria computacional 2D", font=font(21), fill=MUTED)
        draw.rounded_rectangle([56, 168, 904, 486], 24, fill=CARD, outline=LINE, width=2)
        draw.rounded_rectangle([86, 198, 744, 262], 16, fill=(4, 20, 26), outline=TEAL, width=2)
        typed = prompt[: max(0, int(len(prompt) * min(frame_no, 20) / 20))]
        cursor = "▌" if frame_no < 22 and frame_no % 2 == 0 else ""
        draw.text((108, 230), typed + cursor, font=font(25, mono=True), fill=TEXT, anchor="lm")
        draw.rounded_rectangle([762, 198, 874, 262], 16, fill=TEAL)
        draw.text((818, 230), "Resolver", font=font(22, bold=True), fill=(4, 20, 26), anchor="mm")
        if frame_no >= 24:
            draw.text((86, 292), "FECHO CONVEXO (GRAHAM)", font=font(18, bold=True), fill=TEAL)
        if frame_no >= 27:
            draw.text((86, 330), "(0, 0), (2, 0), (1, 2)", font=font(40, bold=True), fill=GREEN)
        if frame_no >= 31:
            draw.text((86, 404), "Varredura de Graham: 3 vértices no hull.", font=font(24), fill=MUTED)
        if frame_no >= 35:
            draw.text((86, 442), "O ponto (1, 1) ficou dentro do hull.", font=font(24), fill=MUTED)
        frames.append(img)
    frames[0].save(
        ASSETS / "demo.gif", save_all=True, append_images=frames[1:],
        duration=95, loop=0, optimize=True,
    )


if __name__ == "__main__":
    save_logo()
    save_banner()
    save_screenshot_web()
    save_screenshot_cli()
    save_screenshot_graph()
    save_demo_gif()
    print(f"Assets gerados em {ASSETS}")
