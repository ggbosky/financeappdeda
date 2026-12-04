"""Ikona programu: zelený čtverec se schodovitou čárou zůstatku, stejně jako graf v aplikaci."""
import sys
from PIL import Image, ImageDraw

S = 1024
GREEN, INK = (0, 168, 98, 255), (4, 19, 11, 255)
img = Image.new("RGBA", (S, S), (0, 0, 0, 0))
d = ImageDraw.Draw(img)
d.rounded_rectangle([40, 40, S - 40, S - 40], radius=200, fill=GREEN)

# schody: výdaje stáhnou zůstatek dolů, důchod ho zvedne nahoru
pts = [(190, 600), (370, 600), (370, 700), (500, 700), (500, 330), (700, 330), (700, 430), (834, 430)]
area = Image.new("RGBA", (S, S), (0, 0, 0, 0))
ImageDraw.Draw(area).polygon(pts + [(834, 834), (190, 834)], fill=(0, 120, 70, 255))
mask = Image.new("L", (S, S), 0)
ImageDraw.Draw(mask).rounded_rectangle([40, 40, S - 40, S - 40], radius=200, fill=255)
img.paste(area, (0, 0), Image.composite(area, Image.new("RGBA", (S, S)), mask).getchannel("A"))
d = ImageDraw.Draw(img)
d.line(pts, fill=INK, width=84, joint="curve")
for x, y in [pts[0], pts[-1]]:
    d.ellipse([x - 42, y - 42, x + 42, y + 42], fill=INK)

out = sys.argv[1]
img.resize((256, 256), Image.LANCZOS).save(out)
if len(sys.argv) > 2:
    img.resize((128, 128), Image.LANCZOS).save(sys.argv[2])
