"""Gera print.png e demo.gif (820x460): caderneta de fiado."""
import os
from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "assets")
os.makedirs(RAIZ, exist_ok=True)


def fonte(tam, negrito=False):
    caminho = ("/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if negrito
               else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf")
    return ImageFont.truetype(caminho, tam) if os.path.exists(caminho) else ImageFont.load_default()


DIVIDAS = [("sem-testes", "120 min"), ("complexidade 15", "120 min"),
           ("HACK no arredondamento", "90 min"), ("FIXME desconto duplicado", "60 min"),
           ("função longa (37 linhas)", "74 min"), ("3× TODO", "90 min")]


def cena(quadro=0):
    img = Image.new("RGB", (820, 460), (122, 92, 56))
    d = ImageDraw.Draw(img)
    for x in range(0, 820, 110):
        d.line([(x, 0), (x, 460)], fill=(113, 84, 52), width=3)
    d.rounded_rectangle([70, 24, 750, 436], 12, fill=(253, 246, 221))
    for y in range(56, 436, 32):
        d.line([(70, y), (750, y)], fill=(185, 207, 232), width=1)
    d.line([(142, 24), (142, 436)], fill=(224, 138, 138), width=2)
    for y in range(52, 420, 62):
        d.ellipse([92, y, 112, y + 20], fill=(93, 69, 42))
    d.text((168, 42), "Caderneta de fiado do código", font=fonte(31, True), fill=(49, 69, 110))
    d.text((170, 84), "ARA 723 · Débito Técnico", font=fonte(18), fill=(138, 90, 46))
    pagas = quadro % 4
    for i, (nome, valor) in enumerate(DIVIDAS):
        y = 132 + i * 40
        cor = (154, 163, 181) if i < pagas else (49, 69, 110)
        d.ellipse([168, y + 2, 188, y + 22], outline=cor, width=2)
        if i < pagas:
            d.line([(172, y + 12), (184, y + 12)], fill=cor, width=3)
        d.text((202, y), nome, font=fonte(19), fill=cor)
        d.text((620, y), valor, font=fonte(19), fill=cor)
        if i < pagas:
            d.line([(200, y + 12), (700, y + 12)], fill=(170, 51, 51), width=3)
    saldo = 659 - sum([120, 120, 90][:pagas])
    d.text((168, 386), f"saldo: {saldo} min  ·  10 dívidas", font=fonte(24, True), fill=(170, 51, 51))
    d.rounded_rectangle([560, 380, 716, 420], 4, outline=(170, 51, 51), width=3)
    d.text((584, 388), "FIADO", font=fonte(24, True), fill=(170, 51, 51))
    return img


cena(3).save(os.path.join(RAIZ, "print.png"))
quadros = [cena(i) for i in range(12)]
quadros[0].save(os.path.join(RAIZ, "demo.gif"), save_all=True,
                append_images=quadros[1:], duration=140, loop=0)
print("print.png e demo.gif gerados em", RAIZ)
