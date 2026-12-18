package main

const pagina = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1436 — Black Hole Visualizer</title><style>
*{box-sizing:border-box}:root{--accent:#f97316;--accent2:#facc15}
body{margin:0;font-family:system-ui,-apple-system,'Segoe UI',sans-serif;background:radial-gradient(900px 500px at 15% -10%,#f9731633,transparent),radial-gradient(800px 480px at 95% 0%,#facc152b,transparent),#070b16;color:#eef2ff}
.wrap{max-width:1180px;margin:auto;padding:22px}header{display:flex;flex-wrap:wrap;gap:16px;align-items:center;justify-content:space-between}
h1{font-size:clamp(28px,5vw,52px);margin:4px 0}h1 b{color:var(--accent)}.sub{color:#c7d2fe;font-size:18px;margin:0}
.langs{display:flex;gap:8px;flex-wrap:wrap}.langs button,.pill{border:1px solid #ffffff33;background:#ffffff14;color:#fff;border-radius:999px;padding:9px 16px;font-weight:800;cursor:pointer}
.langs button.on{background:var(--accent);color:#111827}.pill{display:inline-block;color:var(--accent);cursor:default}
main{display:grid;grid-template-columns:minmax(0,1fr) minmax(300px,.85fr);gap:20px}@media(max-width:820px){main{grid-template-columns:1fr}}
.card{background:linear-gradient(160deg,#ffffff1c,#ffffff08);border:1px solid #ffffff2b;border-radius:28px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px #0008;margin-top:20px}
.disc{position:relative;width:min(340px,72vw);aspect-ratio:1;margin:22px auto;border-radius:50%;background:conic-gradient(from 20deg,#431407,#f97316,#facc15,#fff7ed,#f97316,#7c2d12,#facc15,#431407);filter:blur(.4px) drop-shadow(0 0 42px #f9731688);animation:spin 14s linear infinite}.disc:before{content:'';position:absolute;inset:17%;border-radius:50%;background:conic-gradient(from 200deg,transparent,#ffedd5aa,transparent 55%)}.hole{position:absolute;inset:36%;border-radius:50%;background:#000;box-shadow:0 0 0 6px #facc15,0 0 55px #f97316}@keyframes spin{to{transform:rotate(360deg)}}
form{display:flex;flex-direction:column;gap:14px}label{display:flex;flex-direction:column;gap:6px;font-weight:700;color:#dbeafe}
input{padding:13px 15px;border-radius:14px;border:1px solid #ffffff33;background:#0b1224;color:#fff;font-size:17px;width:100%}
form button{padding:14px;border:0;border-radius:999px;background:linear-gradient(90deg,var(--accent),var(--accent2));font-weight:900;font-size:16px;cursor:pointer;color:#111827}
form button.ghost{background:#ffffff18;color:#fff;border:1px solid #ffffff33}
.cards{display:grid;grid-template-columns:repeat(auto-fit,minmax(140px,1fr));gap:12px;margin:14px 0}
.stat{background:#ffffff12;border:1px solid #ffffff24;border-radius:20px;padding:14px;overflow-wrap:anywhere}.stat small{color:var(--accent);font-weight:800;text-transform:uppercase}.stat strong{display:block;font-size:clamp(20px,3vw,30px);margin-top:4px}
pre{white-space:pre-wrap;overflow-wrap:anywhere;background:#050914;border:1px solid #ffffff22;border-radius:18px;padding:16px;max-height:420px;overflow:auto}
.hint{color:#a5b4fc}footer{display:flex;flex-wrap:wrap;gap:10px;justify-content:space-between;color:#94a3b8;padding:20px 4px}
</style></head><body><div class="wrap">
<header><div><span class="pill">ARA 1436 · Go · 127.0.0.1:14360</span><h1>ARA <b>1436</b> — Black Hole Visualizer</h1><p class="sub" data-i18n="subtitle"></p></div>
<nav class="langs" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<main><section class="card hero"><p class="pill" data-i18n="hero"></p><div class="disc" aria-hidden="true"><span class="hole"></span></div><p class="hint" data-i18n="hint"></p></section>
<section class="card"><form id="form"><label><span data-i18n="mass"></span><input id="f-mass" type="text" inputmode="decimal" value="10"></label><label><span data-i18n="distance"></span><input id="f-distance" type="text" inputmode="decimal" value="3"></label><button type="submit" data-i18n="run"></button><button type="button" id="demoBtn" class="ghost" data-i18n="demo"></button></form>
<h2 data-i18n="results"></h2><div id="cards" class="cards"></div><pre id="out"></pre></section></main>
<section class="card"><h2 data-i18n="demoTitle"></h2><div id="demoCards" class="cards"></div></section>
<footer><span data-i18n="privacy"></span><span data-i18n="limits"></span></footer></div>
<script>
const I18N={"en": {"subtitle": "Schwarzschild radius and time dilation visualizer", "hero": "Accretion disc · event horizon", "mass": "Mass (solar masses)", "distance": "Distance (Schwarzschild radii)", "run": "Visualize", "demo": "Load demo", "results": "Black hole result", "demoTitle": "Deterministic demo objects", "privacy": "Local only · 127.0.0.1 · no telemetry", "limits": "Non-rotating model only.", "hint": "Try 4300000 for Sagittarius A*."}, "pt": {"subtitle": "Visualizador de raio de Schwarzschild e dilatação do tempo", "hero": "Disco de acreção · horizonte de eventos", "mass": "Massa (massas solares)", "distance": "Distância (raios de Schwarzschild)", "run": "Visualizar", "demo": "Carregar demo", "results": "Resultado do buraco negro", "demoTitle": "Objetos demo determinísticos", "privacy": "Só local · 127.0.0.1 · sem telemetria", "limits": "Apenas modelo sem rotação.", "hint": "Tente 4300000 para Sagitário A*."}, "es": {"subtitle": "Visualizador de radio de Schwarzschild y dilatación del tiempo", "hero": "Disco de acreción · horizonte de eventos", "mass": "Masa (masas solares)", "distance": "Distancia (radios de Schwarzschild)", "run": "Visualizar", "demo": "Cargar demo", "results": "Resultado del agujero negro", "demoTitle": "Objetos demo determinísticos", "privacy": "Solo local · 127.0.0.1 · sin telemetría", "limits": "Solo modelo sin rotación.", "hint": "Prueba 4300000 para Sagitario A*."}};
let lang=localStorage.getItem('ara1436-lang')||'en'; if(!I18N[lang])lang='en';
function apply(l){lang=l;localStorage.setItem('ara1436-lang',l);document.documentElement.lang=l==='pt'?'pt-BR':l;
 document.querySelectorAll('[data-i18n]').forEach(e=>e.textContent=I18N[l][e.dataset.i18n]||e.dataset.i18n);
 document.querySelectorAll('[data-lang]').forEach(b=>b.classList.toggle('on',b.dataset.lang===l));}
document.querySelectorAll('[data-lang]').forEach(b=>b.onclick=()=>apply(b.dataset.lang));
function cards(el,obj){el.innerHTML='';Object.entries(obj||{}).slice(0,8).forEach(([k,v])=>{if(typeof v==='object')return;
 const d=document.createElement('div');d.className='stat';d.innerHTML='<small></small><strong></strong>';
 d.querySelector('small').textContent=k.replaceAll('_',' ');d.querySelector('strong').textContent=typeof v==='number'?Number(v.toPrecision(6)).toString():v;el.appendChild(d);});}
async function demo(){const r=await fetch('/api/demo');const j=await r.json();cards(document.getElementById('demoCards'),j.summary||j);
 document.getElementById('out').textContent=JSON.stringify(j,null,2);cards(document.getElementById('cards'),j.summary||j);}
document.getElementById('demoBtn').onclick=demo;
document.getElementById('form').onsubmit=async e=>{e.preventDefault();const v={};
 document.querySelectorAll('input').forEach(i=>v[i.id.slice(2)]=i.value);
 const payload=(()=>{return {mass_solar:+v.mass,distance_rs:+v.distance};})();
 const r=await fetch('/api/blackhole',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(payload)});
 const j=await r.json();document.getElementById('out').textContent=JSON.stringify(j,null,2);
 cards(document.getElementById('cards'),j.summary||j);};
apply(lang);demo();
</script></body></html>`
