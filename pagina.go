package main

// Pagina é a mesa de produção: tampo de madeira, credenciais penduradas
// em cordões, prancheta do cronograma e leque de amostras de cor.
const Pagina = `<!doctype html><html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 862 · Identidade de Eventos</title><style>
*{box-sizing:border-box}body{margin:0;font-family:Georgia,serif;color:#2b2118;
background:repeating-linear-gradient(90deg,#8a6844 0 118px,#7d5e3c 118px 122px,#93714b 122px 240px)}
header{padding:22px 30px 4px;color:#fdf6e9;text-shadow:0 2px 3px #0008}
header h1{margin:0;font-size:30px;letter-spacing:.5px}header p{margin:4px 0 0;font-style:italic}
.mesa{display:grid;grid-template-columns:340px 1fr 300px;gap:22px;padding:20px 30px 34px;align-items:start}
@media(max-width:980px){.mesa{grid-template-columns:1fr}}
.prancheta{background:#c9a876;border-radius:10px;padding:34px 18px 18px;position:relative;box-shadow:0 14px 28px #0007}
.prancheta:before{content:"";position:absolute;top:8px;left:50%;transform:translateX(-50%);width:110px;height:26px;background:#9aa0a6;border-radius:6px;box-shadow:inset 0 -4px 6px #0005}
.folha{background:#fdfaf2;border-radius:4px;padding:18px;box-shadow:0 2px 6px #0004}
.folha h2{margin:0 0 12px;font-size:19px;border-bottom:2px solid #d8c9a8;padding-bottom:6px}
label{display:block;font-size:13px;margin:10px 0 3px;font-variant:small-caps;letter-spacing:.6px}
input,select{width:100%;padding:8px;border:1px solid #b8a888;border-radius:4px;background:#fffdf6;font:inherit}
button{margin-top:16px;width:100%;padding:11px;border:0;border-radius:6px;background:#2b2118;color:#fdf6e9;font:inherit;font-weight:700;cursor:pointer}
.varal{display:flex;gap:18px;justify-content:center;flex-wrap:wrap;padding-top:6px}
.cred{width:250px;transform-origin:top center;animation:balanco 5s ease-in-out infinite}
.cred:nth-child(2){animation-delay:-1.6s}.cred:nth-child(3){animation-delay:-3.1s}
@keyframes balanco{0%,100%{transform:rotate(-2.4deg)}50%{transform:rotate(2.4deg)}}
.cordao{height:86px;width:10px;margin:0 auto;border-left:4px solid #c0392b;border-right:4px solid #c0392b}
.cartao{background:#fdfaf2;border-radius:14px;overflow:hidden;box-shadow:0 16px 30px #0008;text-align:left}
.cartao .topo{padding:12px 16px;color:#fff;font-weight:700}
.cartao .corpo{padding:16px}.cartao .nome{font-size:20px;font-weight:700}
.selo{display:inline-block;margin-top:12px;padding:4px 12px;border-radius:99px;font-size:12px;font-weight:700}
.amostras{display:flex;flex-direction:column;gap:10px}
.amostra{display:flex;align-items:center;gap:12px;background:#fdfaf2;border-radius:8px;padding:10px 14px;box-shadow:0 6px 14px #0006;transform:rotate(-1deg)}
.amostra:nth-child(even){transform:rotate(1.2deg)}
.chip{width:52px;height:40px;border-radius:6px;border:2px solid #fff;box-shadow:0 2px 5px #0005}
.amostra b{display:block}.amostra span{font-size:13px;color:#6b5b49}
#crono{margin:0;padding-left:18px;line-height:1.75;font-size:14px}
#resumo{color:#fdf6e9;text-align:center;font-style:italic;padding:0 30px 22px;text-shadow:0 1px 2px #0009}
</style></head><body>
<header><h1>Identidade de Eventos</h1><p>a mesa de produção: credenciais no cordão, paleta na mão, cronograma na prancheta — tudo local.</p></header>
<div class="mesa">
<section class="prancheta"><div class="folha"><h2>Ficha do evento</h2>
<label>Nome</label><input id="nome" value="Festival Aurora">
<label>Tipo</label><select id="tipo"><option value="show">show</option><option value="festa">festa</option><option value="conferencia">conferência</option></select>
<label>Público esperado</label><input id="publico" type="number" value="800" min="1">
<label>Data</label><input id="data" type="date" value="2026-12-20">
<label>Cidade</label><input id="cidade" value="Curitiba">
<label>Clima visual</label><input id="clima" value="noturno">
<button id="gerar">Pendurar as credenciais</button></div></section>
<section><div class="varal" id="varal"></div>
<div class="prancheta" style="margin-top:26px"><div class="folha"><h2>Cronograma de peças</h2><ol id="crono"></ol></div></div></section>
<aside class="amostras" id="amostras"></aside>
</div><p id="resumo"></p>
<script>
const $=id=>document.getElementById(id);
async function gerar(){
 const corpo={nome:$("nome").value,tipo:$("tipo").value,publico:+$("publico").value,data:$("data").value,cidade:$("cidade").value,clima:$("clima").value};
 const r=await fetch("/api/sistema",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(corpo)});
 const s=await r.json(); if(!r.ok){$("resumo").textContent=s.erro||"erro";return}
 const p=s.paleta;
 $("varal").innerHTML=["EQUIPE","ARTISTA","PÚBLICO"].map((quem,i)=>
  '<div class="cred"><div class="cordao" style="border-color:'+p[1].hex+'"></div><div class="cartao">'
  +'<div class="topo" style="background:'+p[0].hex+'">'+s.evento.nome+'</div><div class="corpo">'
  +'<div class="nome">'+quem+'</div><div>'+s.evento.cidade+' · '+s.evento.data+'</div>'
  +'<span class="selo" style="background:'+p[2].hex+'">ACESSO '+(i==2?"PISTA":"TOTAL")+'</span></div></div></div>').join("");
 $("amostras").innerHTML=p.map(c=>'<div class="amostra"><div class="chip" style="background:'+c.hex+'"></div><div><b>'+c.nome+' '+c.hex+'</b><span>'+c.papel+' · contraste '+c.contraste_sobre_papel+':1</span></div></div>').join("");
 $("crono").innerHTML=s.cronograma.map(e=>"<li><b>"+e.quando+"</b> "+e.data+" — "+e.tarefa+"</li>").join("");
 $("resumo").textContent=s.resumo+" Tipografia: "+s.tipografia.display+" + "+s.tipografia.texto+".";
}
$("gerar").onclick=gerar; gerar();
</script></body></html>`
