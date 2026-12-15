#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460): painel de campainhas
de hotel com os dados reais da demo. Determinístico, só PIL."""
import math
import os

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
W, H = 820, 460


def fonte(tamanho, negrito=False):
    nomes = [
        "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf" if negrito
        else "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf",
        "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if negrito
        else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
    ]
    for nome in nomes:
        if os.path.exists(nome):
            return ImageFont.truetype(nome, tamanho)
    return ImageFont.load_default()


def campainha(d, cx, cy, angulo, acesa):
    """Sino de latão sobre base, inclinado por `angulo` graus."""
    rad = math.radians(angulo)
    dx = math.sin(rad) * 26
    # base
    d.rounded_rectangle([cx - 74, cy + 8, cx + 74, cy + 24], 8, fill=(61, 40, 8))
    # cúpula
    d.pieslice([cx - 64 + dx, cy - 58, cx + 64 + dx, cy + 70], 180, 360,
               fill=(217, 164, 65), outline=(109, 74, 21), width=3)
    d.ellipse([cx - 44 + dx, cy - 46, cx - 12 + dx, cy + 6], fill=(255, 233, 176))
    # botão
    d.ellipse([cx - 13 + dx, cy - 78, cx + 13 + dx, cy - 52],
              fill=(255, 243, 207), outline=(109, 74, 21), width=3)
    # luz indicadora
    cor = (255, 207, 94) if acesa else (76, 58, 34)
    if acesa:
        d.ellipse([cx - 20, cy + 40, cx + 20, cy + 80], fill=(255, 207, 94, 70))
    d.ellipse([cx - 9, cy + 51, cx + 9, cy + 69], fill=cor, outline=(138, 106, 63), width=2)


def cena(quadro):
    img = Image.new("RGB", (W, H), (23, 16, 10))
    d = ImageDraw.Draw(img, "RGBA")
    # painel de madeira
    d.rounded_rectangle([26, 22, W - 26, H - 22], 16, fill=(43, 29, 18),
                        outline=(138, 106, 63), width=4)
    for x in range(90, W - 60, 92):
        d.line([x, 34, x, H - 34], fill=(58, 40, 24), width=3)
    # placa
    d.rounded_rectangle([140, 40, 680, 116], 10, fill=(29, 18, 9),
                        outline=(217, 164, 65), width=3)
    d.text((410, 62), "RECEPÇÃO DE WEBHOOKS", font=fonte(29, True),
           fill=(243, 217, 164), anchor="ma")
    d.text((410, 96), "ARA 604 · toque a campainha, o hub roteia",
           font=fonte(16), fill=(203, 178, 138), anchor="ma")
    sinos = [("Pedidos da loja", "order.created · 1 roteado"),
             ("Pagamentos", "payment.* · 2 roteados"),
             ("Alertas do servidor", "alert.* · 1 roteado")]
    for i, (nome, detalhe) in enumerate(sinos):
        cx = 165 + i * 245
        ativa = (quadro // 4) % 3 == i
        angulo = math.sin(quadro * 1.4) * 8 if ativa else 0
        campainha(d, cx, 232, angulo, ativa)
        d.text((cx, 352), nome, font=fonte(19, True), fill=(243, 217, 164), anchor="ma")
        d.text((cx, 380), detalhe, font=fonte(15), fill=(203, 178, 138), anchor="ma")
    d.text((410, 420), "demo offline: 8 recebidos · 4 roteados · 3 filtrados · 1 rejeitado · 5 entregas simuladas",
           font=fonte(16), fill=(246, 236, 212), anchor="ma")
    return img


def main():
    assets = os.path.join(RAIZ, "assets")
    os.makedirs(assets, exist_ok=True)
    cena(5).save(os.path.join(assets, "print.png"))
    quadros = [cena(i) for i in range(12)]
    quadros[0].save(os.path.join(assets, "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=220, loop=0)
    print("assets/print.png e assets/demo.gif gerados (820x460, 12 quadros)")


if __name__ == "__main__":
    main()
