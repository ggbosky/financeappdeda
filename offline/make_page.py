"""Z živé stránky (moje-penize-live.html) udělá stránku, která jde otevřít
dvojklikem z počítače (Moje penize.html):
- písma se načtou ze složky pisma vedle stránky místo z internetu,
- přidá se kostra dokumentu,
- za <body> se vloží značka <!--SEED-->, na jejíž místo dá živá stránka
  při stahování ZIPu zápisy.

Použití: python3 offline/make_page.py moje-penize-live.html offline/dist/app.html
"""
import os, re, sys

src, dst = sys.argv[1], sys.argv[2]
html = open(src, encoding="utf-8").read()

LATIN = "U+0000-00FF, U+0131, U+0152-0153, U+02BB-02BC, U+02C6, U+02DA, U+02DC, U+0304, U+0308, U+0329, U+2000-206F, U+20AC, U+2122, U+2191, U+2193, U+2212, U+2215, U+FEFF, U+FFFD"
EXT = "U+0100-02BA, U+02BD-02C5, U+02C7-02CC, U+02CE-02D7, U+02DD-02FF, U+0304, U+0308, U+0329, U+1D00-1DBF, U+1E00-1E9F, U+1EF2-1EFF, U+2020, U+20A0-20AB, U+20AD-20C4, U+2113, U+2C60-2C7F, U+A720-A7FF"
faces = []
for fam, file, weights in [("Inter", "inter", "400 700"), ("Space Grotesk", "spacegrotesk", "500 700")]:
    for sub, rng in [("latin-ext", EXT), ("latin", LATIN)]:
        faces.append(f"@font-face{{font-family:'{fam}';font-style:normal;font-weight:{weights};font-display:swap;"
                     f"src:url(pisma/{file}-{sub}.woff2) format('woff2');unicode-range:{rng}}}")

links = re.compile(r'<link rel="preconnect"[^>]*>\s*<link href="https://fonts\.googleapis\.com[^>]*>\s*')
if not links.search(html):
    sys.exit("make_page: odkazy na Google Fonts nenalezeny")
html = links.sub("<style>" + "".join(faces) + "</style>\n", html, count=1)
html = html.replace('<meta name="claude:viewport-fit-sides" content="cover">\n', "")
if "<!--SEED-->" in html:
    sys.exit("make_page: značka <!--SEED--> už ve stránce je")

page = ('<!doctype html><html lang="cs"><head><meta charset="utf-8">'
        '<meta name="viewport" content="width=device-width,initial-scale=1">'
        '<style>body{margin:0}[hidden]{display:none!important}img{max-width:100%}</style>'
        '</head><body><!--SEED-->\n' + html + '</body></html>\n')
os.makedirs(os.path.dirname(dst) or ".", exist_ok=True)
open(dst, "w", encoding="utf-8").write(page)
print("make_page:", dst, len(page.encode("utf-8")), "B")
