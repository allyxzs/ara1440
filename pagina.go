package main

const paginaHTML = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1440 — Supernova Watch</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:#0d0a14;color:#fdf0f0}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
h1{font-size:clamp(28px,5vw,46px);margin:4px 0}.accent{color:#fca5a5}
.pills{display:flex;gap:8px;flex-wrap:wrap}
button{border:1px solid #fca5a5;background:#241a26;color:#fdf0f0;border-radius:999px;padding:9px 16px;cursor:pointer}
button.on{background:#fca5a5;color:#2a0d0d;font-weight:700}
.panel{background:rgba(36,26,40,.75);backdrop-filter:blur(14px);border:1px solid #5b3a44;border-radius:24px;padding:18px;margin-top:18px}
.stats{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:12px;margin-top:14px}
.stat{background:#171021;border:1px solid #5b3a44;border-radius:18px;padding:14px}
.big{font-size:clamp(24px,4vw,38px);font-weight:800;color:#fca5a5;overflow-wrap:anywhere}
.meta{color:#e3c9c9;font-size:14px;line-height:1.6}
textarea{width:100%;min-height:120px;background:#120b1c;color:#fff;border:1px solid #5b3a44;border-radius:14px;padding:12px;font-family:monospace}
table{width:100%;border-collapse:collapse}td,th{padding:7px 10px;border-bottom:1px solid #3a2a3e;text-align:left}
</style></head><body><div class="wrap">
<header><div><div class="accent">ARA 1440 · 127.0.0.1:14400</div><h1 data-i="title"></h1><div data-i="sub"></div></div>
<nav class="pills" id="langs"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<section class="panel"><h2 data-i="curve"></h2><div id="chart"></div>
<div class="stats">
<div class="stat"><div class="big" id="peak">–</div><div data-i="peak"></div></div>
<div class="stat"><div class="big" id="rise">–</div><div data-i="rise"></div></div>
<div class="stat"><div class="big" id="decline">–</div><div data-i="decline"></div></div>
<div class="stat"><div class="big" id="class">–</div><div data-i="shape"></div></div>
</div><p class="meta" id="msg"></p></section>
<section class="panel"><h2 data-i="log"></h2>
<textarea id="input" aria-label="JSON"></textarea>
<p><button id="go" class="on" data-i="analyze"></button></p>
<table><thead><tr><th data-i="day"></th><th data-i="mag"></th><th data-i="band"></th></tr></thead><tbody id="rows"></tbody></table>
</section>
<footer class="panel meta" data-i="note"></footer>
</div><script>
const I18N={
en:{
"title":"Supernova Watch","sub":"Supernova and transient observing log with light-curve shape","curve":"Light-curve spike","peak":"peak magnitude","rise":"rise (mag/day)","decline":"decline (mag/day)","shape":"shape class","log":"Observing log (JSON)","analyze":"Analyze log","day":"Day","mag":"Magnitude","band":"Band","note":"The shape class is a light-curve heuristic, not a spectroscopic classification; report candidates to official transient surveys.","error":"Could not analyze: check the JSON log."
},
pt:{
"title":"Vigia de Supernovas","sub":"Registro de supernovas e transientes com a forma da curva de luz","curve":"Pico da curva de luz","peak":"magnitude de pico","rise":"subida (mag/dia)","decline":"queda (mag/dia)","shape":"classe de forma","log":"Registro de observação (JSON)","analyze":"Analisar registro","day":"Dia","mag":"Magnitude","band":"Banda","note":"A classe de forma é uma heurística da curva de luz, não uma classificação espectroscópica; reporte candidatos aos levantamentos oficiais de transientes.","error":"Não foi possível analisar: confira o JSON do registro."
},
es:{
"title":"Vigilancia de Supernovas","sub":"Registro de supernovas y transitorios con la forma de la curva de luz","curve":"Pico de la curva de luz","peak":"magnitud máxima","rise":"subida (mag/día)","decline":"caída (mag/día)","shape":"clase de forma","log":"Registro de observación (JSON)","analyze":"Analizar registro","day":"Día","mag":"Magnitud","band":"Banda","note":"La clase de forma es una heurística de la curva de luz, no una clasificación espectroscópica; reporta candidatos a los sondeos oficiales de transitorios.","error":"No se pudo analizar: revisa el JSON del registro."
}};
let lang=localStorage.getItem("ara1440-lang")||"en"; if(!I18N[lang])lang="en";
let log=null, report=null;
function t(k){return I18N[lang][k]||k}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i]").forEach(e=>e.textContent=t(e.dataset.i));
 document.querySelectorAll("#langs button").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang)); render();}
function render(){if(!log||!report)return;
 const pts=log.observations, ds=pts.map(p=>p.day), ms=pts.map(p=>p.mag);
 const d0=Math.min(...ds),d1=Math.max(...ds),m0=Math.min(...ms)-0.6,m1=Math.max(...ms)+0.6;
 const px=d=>60+(d-d0)/((d1-d0)||1)*680, py=m=>50+(m-m0)/((m1-m0)||1)*300;
 const line=pts.map(p=>px(p.day)+","+py(p.mag)).join(" ");
 const dots=pts.map(p=>'<circle cx="'+px(p.day)+'" cy="'+py(p.mag)+'" r="6" fill="#fca5a5"/>').join("");
 document.getElementById("chart").innerHTML='<svg viewBox="0 0 800 400" style="width:100%"><rect width="800" height="400" rx="18" fill="#140d20"/><polyline points="'+line+'" fill="none" stroke="#fca5a5" stroke-width="4"/>'+dots+'</svg>';
 document.getElementById("peak").textContent=report.peak_mag.toFixed(1);
 document.getElementById("rise").textContent=report.rise_rate_mag_per_day.toFixed(3);
 document.getElementById("decline").textContent=report.decline_rate_mag_per_day.toFixed(3);
 document.getElementById("class").textContent=report.classification;
 document.getElementById("rows").innerHTML=pts.map(p=>"<tr><td>"+p.day+"</td><td>"+p.mag+"</td><td>"+(p.band||"V")+"</td></tr>").join("");}
async function analyze(payload){try{const r=await fetch("/api/analyze",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(payload)});
 if(!r.ok)throw new Error(); const d=await r.json(); log=d.log; report=d.report;
 document.getElementById("input").value=JSON.stringify(log,null,2);
 document.getElementById("msg").textContent=""; render();}
 catch(e){document.getElementById("msg").textContent=t("error")}}
document.querySelectorAll("#langs button").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1440-lang",lang);apply();});
document.getElementById("go").onclick=()=>{try{analyze(JSON.parse(document.getElementById("input").value))}catch(e){document.getElementById("msg").textContent=t("error")}};
fetch("/api/demo").then(r=>r.json()).then(d=>{log=d.log;report=d.report;document.getElementById("input").value=JSON.stringify(log,null,2);apply();}).catch(()=>apply());
apply();
</script></body></html>
`
