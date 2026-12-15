package main

// PaginaHTML é o painel de campainhas de hotel: madeira escura, sinetas de
// latão (uma por endpoint) e o livro de registro da recepção abaixo.
const PaginaHTML = `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 604 — Webhooks Hub</title>
<style>
*{box-sizing:border-box}body{margin:0;background:#17100a;font-family:Georgia,'Times New Roman',serif;color:#f3e5c8}
.painel{max-width:960px;margin:28px auto;padding:34px 40px 40px;background:linear-gradient(160deg,#4a2f18,#2b1d12 60%,#21150c);
border:10px solid #120b06;border-radius:14px;box-shadow:inset 0 0 0 3px #8a6a3f,0 24px 60px #000c}
.placa{text-align:center;border:2px solid #d9a441;border-radius:8px;padding:14px;background:#1d1209}
.placa h1{margin:0;font-size:34px;letter-spacing:3px;color:#f3d9a4;font-variant:small-caps}
.placa p{margin:6px 0 0;color:#cbb28a;font-style:italic}
.campainhas{display:flex;gap:26px;justify-content:center;margin:36px 0 8px;flex-wrap:wrap}
.campainha{background:none;border:0;cursor:pointer;text-align:center;color:#f3e5c8;font-family:inherit}
.sineta{width:128px;height:104px;margin:0 auto;position:relative;transition:transform .15s}
.campainha:hover .sineta{transform:rotate(-3deg)}
.campainha.tocando .sineta{animation:balanço .5s ease-in-out 3}
@keyframes balanço{0%,100%{transform:rotate(0)}25%{transform:rotate(7deg)}75%{transform:rotate(-7deg)}}
.cupula{width:112px;height:66px;margin:14px auto 0;border-radius:60px 60px 8px 8px;
background:radial-gradient(ellipse at 35% 25%,#ffe9b0,#d9a441 45%,#8a5f1d 90%);box-shadow:0 8px 14px #000a}
.botao{width:22px;height:22px;border-radius:50%;margin:-76px auto 0;position:relative;
background:radial-gradient(circle at 35% 30%,#fff3cf,#b9822e);border:2px solid #6d4a15}
.base{width:128px;height:14px;border-radius:7px;margin:52px auto 0;background:linear-gradient(#6d4a15,#3d2808)}
.campainha b{display:block;margin-top:12px;font-size:19px;color:#f3d9a4}
.campainha small{color:#cbb28a}
.luz{width:12px;height:12px;border-radius:50%;margin:8px auto 0;background:#4c3a22;border:1px solid #8a6a3f}
.luz.acesa{background:#ffcf5e;box-shadow:0 0 14px #ffcf5e}
.registro{margin-top:30px;background:#f6ecd4;color:#3a2a16;border-radius:4px;padding:20px 26px;
box-shadow:0 10px 24px #0009;background-image:repeating-linear-gradient(#f6ecd4,#f6ecd4 27px,#e3d3ae 28px)}
.registro h2{margin:0 0 8px;font-variant:small-caps;letter-spacing:2px}
.registro table{width:100%;border-collapse:collapse;font-size:15px}
.registro td,.registro th{padding:4px 6px;text-align:left;border-bottom:1px dotted #b49b6d}
.st-roteado{color:#7a5410;font-weight:bold}.st-filtrado{color:#4c6b4f}.st-rejeitado{color:#a03c22;font-weight:bold}
.resumo{text-align:center;color:#cbb28a;margin-top:20px;font-style:italic}
code{background:#1d1209;padding:2px 7px;border-radius:4px;color:#ffcf5e}
</style></head><body>
<div class="painel">
  <div class="placa"><h1>Recepção de Webhooks</h1>
  <p>ARA 604 — toque uma campainha para simular a chegada de um evento. Entregas locais simuladas; segredos mascarados.</p></div>
  <div class="campainhas" id="campainhas"></div>
  <div class="registro"><h2>Livro de registro</h2>
  <table><thead><tr><th>Evento</th><th>Campainha</th><th>Tipo</th><th>Decisão</th><th>Destinos</th></tr></thead>
  <tbody id="linhas"></tbody></table></div>
  <p class="resumo" id="resumo"></p>
</div>
<script>
const amostras={
 pedidos:{tipo:'order.created',payload:{pedido:'A-1050',total:179.9,status:'pago'}},
 pagamentos:{tipo:'payment.approved',payload:{valor:179.9,metodo:'pix',api_token:'tok_local_1234'}},
 alertas:{tipo:'alert.critical',payload:{nivel:'critico',mensagem:'fila acima do limite'}}};
let seq=100;
async function carregar(){
 const r=await fetch('/api/demo');const d=await r.json();
 const c=document.getElementById('campainhas');c.innerHTML='';
 d.endpoints.forEach(ep=>{
  const b=document.createElement('button');b.className='campainha';b.id='camp-'+ep.id;
  b.innerHTML='<div class="sineta"><div class="cupula"></div><div class="botao"></div><div class="base"></div></div>'+
   '<b>'+ep.nome+'</b><small>'+ep.id+' · '+ep.evento+'</small><div class="luz" id="luz-'+ep.id+'"></div>';
  b.onclick=()=>tocar(ep.id);c.appendChild(b);});
 desenhar(d.historico,d.estatisticas);
}
function desenhar(hist,est){
 const tb=document.getElementById('linhas');tb.innerHTML='';
 hist.forEach(h=>{const tr=document.createElement('tr');
  tr.innerHTML='<td>'+h.evento_id+'</td><td>'+h.endpoint+'</td><td>'+h.tipo+'</td>'+
   '<td class="st-'+h.status+'">'+h.status+'</td><td>'+((h.destinos||[]).join(', ')||'—')+'</td>';
  tb.appendChild(tr);});
 document.getElementById('resumo').textContent=est.recebidos+' recebidos · '+est.roteados+' roteados · '+
  est.filtrados+' filtrados · '+est.rejeitados+' rejeitados · '+est.entregas_simuladas+' entregas simuladas';
}
async function tocar(id){
 const b=document.getElementById('camp-'+id);b.classList.remove('tocando');void b.offsetWidth;b.classList.add('tocando');
 const luz=document.getElementById('luz-'+id);luz.classList.add('acesa');setTimeout(()=>luz.classList.remove('acesa'),1600);
 const a=amostras[id];seq++;
 const r=await fetch('/api/receber',{method:'POST',headers:{'Content-Type':'application/json'},
  body:JSON.stringify({id:'evt-'+seq,endpoint:id,tipo:a.tipo,payload:a.payload})});
 const d=await r.json();desenhar(d.historico,d.estatisticas);
}
carregar();
</script></body></html>`
