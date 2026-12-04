"""Builds assets/arwatcher.ico from the icon design (variant G of the 2026-12-04 mockup).

Large sizes (256, 64, 48, 32): the AR module icon (window with shield, redrawn after the ProfileUnity Visualizer's
module icon), binoculars in Spark blue in front, the Spark logo small in the title bar. Small sizes (24, 16): the
window and the binoculars only, so the tray icon stays readable.

Run from the repository root: python -I assets/icon/make_icon.py
Needs Pillow and Microsoft Edge (headless) to render the SVG.
"""
import base64, os, pathlib, subprocess, tempfile
from PIL import Image

ROOT = pathlib.Path(__file__).resolve().parents[2]
SPARK_ICO = ROOT / "standards" / "SparkStandards-2.0.0" / "Liquidware-Spark 1.ico"
OUT = ROOT / "assets" / "arwatcher.ico"
EDGE = next(p for p in (
    pathlib.Path(os.environ.get("ProgramFiles(x86)", "")) / "Microsoft/Edge/Application/msedge.exe",
    pathlib.Path(os.environ.get("ProgramFiles", "")) / "Microsoft/Edge/Application/msedge.exe",
) if p.exists())

BOLT = "M58 6 L28 56 H47 L38 94 L74 40 H55 Z"


def binoculars(sw=4, bolts=True):
    dark, lens, white = "#0b72ba", "#95cdec", "#ffffff"
    body = f"""
  <g stroke="{white}" stroke-width="{sw}" stroke-linejoin="round" fill="{dark}">
    <rect x="20" y="20" width="22" height="16" rx="4"/>
    <rect x="58" y="20" width="22" height="16" rx="4"/>
    <rect x="8" y="32" width="38" height="50" rx="14"/>
    <rect x="54" y="32" width="38" height="50" rx="14"/>
    <rect x="40" y="42" width="20" height="16" rx="4"/>
  </g>
  <circle cx="27" cy="68" r="13" fill="{lens}"/>
  <circle cx="73" cy="68" r="13" fill="{lens}"/>"""
    for cx in (27, 73) if bolts else ():
        k = 22 / 100
        body += f'<path d="{BOLT}" fill="{white}" transform="translate({cx - 11} {68 - 11}) scale({k})"/>'
    return body


def window(x=4, y=6, w=88, h=74, sw=3):
    return f"""<rect x="{x}" y="{y}" width="{w}" height="{h}" rx="7" fill="#eef1f4" stroke="#7d8a98" stroke-width="{sw}"/>
  <path d="M{x} {y+7} a7 7 0 0 1 7 -7 h{w-14} a7 7 0 0 1 7 7 v10 h-{w} z" fill="#3d7fc4"/>"""


def shield(x, y, sc):
    return f"""<g transform="translate({x} {y}) scale({sc})">
    <path d="M50 4 L92 18 V48 C92 74 72 90 50 98 C28 90 8 74 8 48 V18 Z" fill="#d7dce1" stroke="#5f6b78" stroke-width="5"/>
    <path d="M50 4 L92 18 V48 C92 74 72 90 50 98 Z" fill="#aab3bd"/>
    <path d="M50 10 V92" stroke="#6f7a86" stroke-width="4" stroke-dasharray="7 6"/>
  </g>"""


def spark_png(tmp):
    im = Image.open(SPARK_ICO)
    im.size = max(im.info["sizes"])
    p = tmp / "spark.png"
    im.convert("RGBA").save(p)
    return "data:image/png;base64," + base64.b64encode(p.read_bytes()).decode()


def designs(spark):
    large = f"""{window()}
  {shield(46, 26, 0.5)}
  <g transform="translate(0 40) scale(0.6)">{binoculars()}</g>
  <image href="{spark}" x="76" y="4" width="16" height="16"/>"""
    # 16/24 px: a title bar and big binoculars; finer parts would only blur
    small = f"""{window(1, 2, 98, 92, 6)}
  <g transform="translate(-2 12) scale(1.04 0.9)">{binoculars(sw=7, bolts=False)}</g>"""
    return {"large": large, "small": small}


def render(body, tmp, name, px=512):
    html = tmp / f"{name}.html"
    png = tmp / f"{name}.png"
    html.write_text(f"""<!DOCTYPE html><html><head><style>html,body{{margin:0;background:transparent}}</style></head>
<body><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100" width="{px}" height="{px}">{body}</svg></body></html>""",
                    encoding="utf-8")
    subprocess.run([str(EDGE), "--headless=new", "--disable-gpu", "--hide-scrollbars", f"--window-size={px},{px}",
                    "--default-background-color=00000000", f"--screenshot={png}", html.as_uri()],
                   check=True, capture_output=True, timeout=60)
    return Image.open(png).convert("RGBA").crop((0, 0, px, px))


def main():
    with tempfile.TemporaryDirectory() as t:
        tmp = pathlib.Path(t)
        d = designs(spark_png(tmp))
        big = render(d["large"], tmp, "large")
        small = render(d["small"], tmp, "small")
    images = [big.resize((n, n), Image.LANCZOS) for n in (256, 64, 48, 32)]
    images += [small.resize((n, n), Image.LANCZOS) for n in (24, 16)]
    images[0].save(OUT, format="ICO", sizes=[im.size for im in images], append_images=images[1:])
    images[0].save(OUT.with_suffix(".png"))
    print(OUT, [im.size for im in images])


if __name__ == "__main__":
    main()
