"""Z živé stránky (moje-penize-live.html) udělá stránku pro program .exe:
písma se načtou z programu místo z internetu a přidá se kostra dokumentu."""
import re, sys

src, dst = sys.argv[1], sys.argv[2]
html = open(src, encoding="utf-8").read()

LATIN = "U+0000-00FF, U+0131, U+0152-0153, U+02BB-02BC, U+02C6, U+02DA, U+02DC, U+0304, U+0308, U+0329, U+2000-206F, U+20AC, U+2122, U+2191, U+2193, U+2212, U+2215, U+FEFF, U+FFFD"
EXT = "U+0100-02BA, U+02BD-02C5, U+02C7-02CC, U+02CE-02D7, U+02DD-02FF, U+0304, U+0308, U+0329, U+1D00-1DBF, U+1E00-1E9F, U+1EF2-1EFF, U+2020, U+20A0-20AB, U+20AD-20C4, U+2113, U+2C60-2C7F, U+A720-A7FF"
faces = []
for fam, file, weights in [("Inter", "inter", "400 700"), ("Space Grotesk", "spacegrotesk", "500 700")]:
    for sub, rng in [("latin-ext", EXT), ("latin", LATIN)]:
        faces.append(f"@font-face{{font-family:'{fam}';font-style:normal;font-weight:{weights};font-display:swap;"
                     f"src:url(fonts/{file}-{sub}.woff2) format('woff2');unicode-range:{rng}}}")

links = re.compile(r'<link rel="preconnect"[^>]*>\s*<link href="https://fonts\.googleapis\.com[^>]*>\s*')
if not links.search(html):
    sys.exit("make_page: odkazy na Google Fonts nenalezeny")
html = links.sub("<style>" + "".join(faces) + "</style>\n", html, count=1)
html = html.replace('<meta name="claude:viewport-fit-sides" content="cover">\n', "")

page = ('<!doctype html><html lang="cs"><head><meta charset="utf-8">'
        '<meta name="viewport" content="width=device-width,initial-scale=1">'
        '<link rel="icon" href="icon.png">'
        '<style>body{margin:0}[hidden]{display:none!important}img{max-width:100%}</style>'
        '</head><body>' + html + '</body></html>\n')
open(dst, "w", encoding="utf-8").write(page)
