"""Create original, fictional artwork for the local demo (requires Pillow)."""
from pathlib import Path
from PIL import Image, ImageDraw, ImageFont
out = Path(__file__).resolve().parents[1] / 'demo/assets'
out.mkdir(parents=True, exist_ok=True)
font_path = '/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf'
# Use fonts available in the development environment; generated PNGs are committed.
if not Path(font_path).exists():
    choices = list(Path('/usr/share/fonts').rglob('DejaVuSans.ttf')) + list(Path('/usr/share/fonts').rglob('LiberationSans-Regular.ttf'))
    font_path = str(choices[0]) if choices else None
def font(size):
    return ImageFont.truetype(font_path, size) if font_path else ImageFont.load_default(size=size)
def make(name, bg, accent, title, subtitle, footer, variant=0):
    img = Image.new('RGB', (960, 1200), bg)
    d = ImageDraw.Draw(img)
    d.rounded_rectangle((44, 44, 916, 1156), radius=32, outline=accent, width=2)
    d.text((90, 90), 'ESTUDO CRIATIVO / FEEDBACKO', font=font(20), fill=accent)
    if variant == 0:
        d.ellipse((420, 160, 1000, 740), fill=accent)
        d.ellipse((510, 250, 900, 640), fill=bg)
        d.rounded_rectangle((260, 380, 670, 690), radius=65, fill='#f6ead6')
        d.arc((550, 415, 740, 625), -95, 95, fill='#f6ead6', width=30)
        d.ellipse((290, 400, 640, 480), fill='#4b3028')
    elif variant == 1:
        for i in range(5):
            x=120+i*135
            d.rounded_rectangle((x, 250+i*25, x+100, 680-i*25), radius=45, fill=accent if i%2==0 else '#ddd7f4')
    else:
        d.ellipse((130, 240, 690, 800), fill=accent)
        d.polygon([(500,180),(830,650),(170,650)], fill='#f6ead6')
        d.ellipse((380, 400, 610, 630), fill=bg)
    for i,line in enumerate(title.split('\n')):
        d.text((90, 765+i*82), line, font=font(70), fill='#f6ead6' if bg!='#efe9df' else '#282d3c')
    d.text((94, 970), subtitle, font=font(25), fill=accent)
    d.line((90, 1065, 865, 1065), fill=accent, width=2)
    d.text((94, 1090), footer, font=font(18), fill=accent)
    img.save(out/name, optimize=True)
make('cafe.png','#244238','#efb875','Uma pausa.\nUm bom café.','Café Horizonte / campanha de novembro','MARCA FICTÍCIA • PEÇA DE DEMONSTRAÇÃO')
make('cafe-v2.png','#3e2c26','#d9aa75','Seu café.\nSeu momento.','Café Horizonte / segunda rodada','VERSÃO 02 • AJUSTE DE MENSAGEM')
make('aurora.png','#302747','#c1a2fb','Ideias que\nganham forma.','Aurora / direção de arte','PROJETO FICTÍCIO • USO DEMONSTRATIVO',1)
make('lume.png','#efe9df','#a74631','Novas formas\nde chegar.','Lume / campanha de lançamento','BRIEFING INTERNO • CONTEÚDO FICTÍCIO',2)
