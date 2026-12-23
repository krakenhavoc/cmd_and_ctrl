#!/usr/bin/env python3
"""Make the front page's WebP files from a fresh screenshot of the table.

    cd tests-e2e && npx playwright test -c front-shot.config.ts
    python3 client/tools/front-table.py

Needs Pillow. The page picks a width with srcset (routes/FrontPage.svelte).
"""

from pathlib import Path

from PIL import Image

ROOT = Path(__file__).resolve().parents[2]
SHOT = ROOT / "tests-e2e/test-results/front-table.png"
OUT = ROOT / "client/src/assets"

OUT.mkdir(exist_ok=True)
img = Image.open(SHOT).convert("RGB")
for width in (800, 1440, 2400):
    height = round(img.height * width / img.width)
    path = OUT / f"front-table-{width}.webp"
    img.resize((width, height), Image.LANCZOS).save(path, quality=80, method=6)
    print(f"{path.relative_to(ROOT)}  {width}x{height}  {path.stat().st_size // 1024} KB")
