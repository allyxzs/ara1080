#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic).

Mirrors the dark lime UI: tower schematic (12 floors x water/power/elevator
cells colored by state) + health/alert side cards. The GIF scans a highlight
row down the tower.
"""
import os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ACCENT = "#b6f34c"
OK, ATT, CRIT = (182, 243, 76), (250, 204, 21), (239, 68, 68)
# demo states per floor (top=12 .. 1), columns water/power/elevator
STATES = {
    12: (OK, ATT, OK), 11: (ATT, OK, OK), 10: (OK, OK, OK), 9: (CRIT, OK, OK),
    8: (OK, OK, OK), 7: (OK, CRIT, OK), 6: (OK, OK, OK), 5: (OK, ATT, OK),
    4: (OK, OK, CRIT), 3: (OK, OK, OK), 2: (OK, OK, ATT), 1: (OK, OK, OK),
}
VALUES = {12: ("278", "78", "33"), 11: ("138", "55", "38"), 9: ("92", "61", "34"),
          7: ("296", "93", "44"), 5: ("278", "81", "43"), 4: ("332", "50", "135"),
          2: ("296", "56", "74")}


def font(size, bold=False):
    p = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else \
        "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
    return ImageFont.truetype(p, size) if os.path.exists(p) else ImageFont.load_default()


def hx(c):
    return tuple(int(c[i:i + 2], 16) for i in (1, 3, 5))


def frame(t=0.0):
    W, H = 1200, 750
    img = Image.new("RGB", (W, H), (10, 16, 6))
    d = ImageDraw.Draw(img, "RGBA")
    for y in range(H):
        d.line([(0, y), (W, y)], fill=(int(10 + 8 * y / H), int(16 + 14 * y / H), int(6 + 6 * y / H)))
    d.ellipse([-180, -220, 420, 320], fill=hx(ACCENT) + (42,))
    d.ellipse([820, 420, 1360, 900], fill=hx(ACCENT) + (30,))
    d.rounded_rectangle([48, 36, 620, 92], 28, fill=(255, 255, 255, 18), outline=hx(ACCENT) + (90,))
    d.text((72, 50), "ARA 1080 · Building Monitor", font=font(26, True), fill=(242, 251, 228))
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = 930 + i * 72
        d.rounded_rectangle([x, 36, x + 60, 92], 28, fill=hx(ACCENT) if i == 0 else (255, 255, 255, 20))
        d.text((x + 16, 52), lab, font=font(20, True), fill=(22, 36, 10) if i == 0 else (220, 240, 200))
    d.text((52, 116), "Tower by floor · water / power / elevator", font=font(29, True), fill=(242, 251, 228))
    # tower panel
    d.rounded_rectangle([48, 168, 700, 706], 32, fill=(255, 255, 255, 14), outline=hx(ACCENT) + (80,), width=2)
    for j, lab in enumerate(["WATER kPa", "POWER %", "ELEVATOR s"]):
        d.text((150 + j * 182, 184), lab, font=font(17, True), fill=hx(ACCENT))
    scan = int(t * 12) % 12  # highlighted row sweeps down the tower
    for i, floor in enumerate(range(12, 0, -1)):
        y = 214 + i * 40
        if i == scan:
            d.rounded_rectangle([66, y - 3, 684, y + 35], 12, outline=(255, 255, 255, 200), width=3)
        d.text((84, y + 4), f"{floor:02d}", font=font(19, True), fill=(230, 245, 207))
        for j, col in enumerate(STATES[floor]):
            x = 140 + j * 182
            d.rounded_rectangle([x, y, x + 168, y + 32], 9, fill=col + (235,))
            val = VALUES.get(floor, ("", "", ""))[j]
            if val:
                d.text((x + 12, y + 5), val, font=font(19, True), fill=(20, 33, 10))
    # side cards
    cards = [("HEALTH SCORE", "86.1 /100"), ("ACTIVE ALERTS", "7"),
             ("CRITICAL", "3"), ("OK READINGS", "29 / 36")]
    for i, (lab, val) in enumerate(cards):
        y = 168 + i * 132
        d.rounded_rectangle([732, y, 1152, y + 112], 28, fill=(255, 255, 255, 16), outline=hx(ACCENT) + (70,))
        d.text((762, y + 18), lab, font=font(19, True), fill=hx(ACCENT))
        d.text((762, y + 48), val, font=font(38, True), fill=(255, 255, 255))
    return img


def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(0.3).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(i / 11) for i in range(12)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=140, loop=0)
    print("assets ok")


if __name__ == "__main__":
    main()
