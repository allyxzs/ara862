#!/usr/bin/env python3
"""Print + demo.gif da mesa de produção (PIL, offline)."""
import math, os
from PIL import Image, ImageDraw, ImageFont
RAIZ = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
def fonte(n):
    for p in ("/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf","/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"):
        if os.path.exists(p): return ImageFont.truetype(p, n)
    return ImageFont.load_default()
CORES=[(108,63,160),(192,57,43),(232,163,61),(43,33,24),(253,246,233)]
def cena(angulo=0.0):
    im=Image.new("RGB",(960,600),(138,104,68)); d=ImageDraw.Draw(im)
    for x in range(0,960,122): d.line([(x,0),(x,600)],fill=(112,82,52),width=4)
    d.text((36,28),"Identidade de Eventos",font=fonte(34),fill=(253,246,233))
    d.text((36,72),"mesa de produção · credenciais no cordão",font=fonte(19),fill=(240,224,196))
    for i,quem in enumerate(["EQUIPE","ARTISTA","PÚBLICO"]):
        cx=210+i*270; sway=math.sin(angulo+i*1.4)*16
        d.line([(cx-26,110),(cx+sway-18,230)],fill=CORES[1],width=7)
        d.line([(cx+26,110),(cx+sway+18,230)],fill=CORES[1],width=7)
        x0,y0=cx+sway-105,230
        d.rounded_rectangle([x0,y0,x0+210,y0+250],16,fill=CORES[4])
        d.rounded_rectangle([x0,y0,x0+210,y0+62],16,fill=CORES[0])
        d.rectangle([x0,y0+40,x0+210,y0+62],fill=CORES[0])
        d.text((x0+18,y0+18),"Festival Aurora",font=fonte(19),fill=(255,255,255))
        d.text((x0+18,y0+92),quem,font=fonte(26),fill=CORES[3])
        d.text((x0+18,y0+132),"Curitiba · 20/12",font=fonte(17),fill=(107,91,73))
        d.rounded_rectangle([x0+18,y0+176,x0+168,y0+210],17,fill=CORES[2])
        d.text((x0+34,y0+183),"ACESSO TOTAL",font=fonte(14),fill=CORES[3])
    for i,c in enumerate(CORES):
        x=36+i*90; d.rounded_rectangle([x,522,x+72,566],8,fill=c,outline=(253,246,233),width=3)
    d.text((500,534),"paleta · tipografia · D-30 → D+1",font=fonte(17),fill=(253,246,233))
    return im
os.makedirs(os.path.join(RAIZ,"assets"),exist_ok=True)
cena(0.6).save(os.path.join(RAIZ,"assets","print.png"))
frames=[cena(i*0.55) for i in range(14)]
frames[0].save(os.path.join(RAIZ,"assets","demo.gif"),save_all=True,append_images=frames[1:],duration=130,loop=0)
print("assets/print.png e assets/demo.gif gerados")
