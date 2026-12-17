package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1080 — Building Monitor</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 520px at 12% -10%,#2a420f,transparent),radial-gradient(820px 520px at 112% 112%,#1d2f0a,transparent),#0a1006;color:#f2fbe4}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.07);border:1px solid rgba(182,243,76,.28);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#d8efb8;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#b6f34c,#8fe02e);color:#16240a}
h1{font-size:clamp(30px,5vw,52px);margin:18px 0 4px}.sub{color:#b9d68f;max-width:760px;line-height:1.55}
.grid{display:grid;grid-template-columns:minmax(300px,560px) 1fr;gap:18px;margin-top:22px}
@media(max-width:860px){.grid{grid-template-columns:1fr}}
.card{background:rgba(255,255,255,.06);border:1px solid rgba(182,243,76,.22);border-radius:26px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.4)}
.towerhead,.trow{display:grid;grid-template-columns:52px repeat(3,minmax(0,1fr));gap:8px;align-items:center}
.towerhead{color:#b6f34c;font-size:12px;font-weight:800;letter-spacing:.07em;text-transform:uppercase;margin-bottom:8px;text-align:center}
.trow{margin-top:6px}.fl{font-weight:800;color:#e6f5cf;text-align:center;background:rgba(255,255,255,.06);border-radius:10px;padding:9px 0}
.cell{border-radius:10px;padding:9px 6px;text-align:center;font-weight:800;font-size:14px;color:#14210a;background:#3a4a26;overflow-wrap:anywhere}
.cell.ok{background:linear-gradient(135deg,#c9ff70,#9be83e)}
.cell.attention{background:linear-gradient(135deg,#fde68a,#facc15)}
.cell.critical{background:linear-gradient(135deg,#fca5a5,#ef4444);color:#2b0606;box-shadow:0 0 16px rgba(239,68,68,.45)}
.cell small{display:block;font-weight:600;font-size:11px;opacity:.75}
.legend{display:flex;flex-wrap:wrap;gap:8px;margin-top:14px}
.legend span{border-radius:999px;padding:5px 12px;font-size:13px;font-weight:700;color:#14210a}
.lg-ok{background:#b6f34c}.lg-att{background:#facc15}.lg-crit{background:#ef4444;color:#fff}
.big{font-size:72px;font-weight:800;line-height:1;color:#b6f34c}.unit{color:#b9d68f;font-size:22px}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(130px,1fr));gap:14px;margin-top:16px}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(182,243,76,.18);border-radius:20px;padding:16px}
.kpi b{font-size:30px;display:block}.kpi span{color:#b9d68f;font-size:12px;text-transform:uppercase;letter-spacing:.08em}
.alert{display:flex;flex-wrap:wrap;gap:8px;justify-content:space-between;padding:12px 16px;border-radius:16px;background:rgba(255,255,255,.06);margin-top:10px;border-left:6px solid #facc15}
.alert.critical{border-color:#ef4444}
.sysrow{display:flex;flex-wrap:wrap;gap:8px;justify-content:space-between;padding:11px 14px;border-radius:14px;background:rgba(182,243,76,.08);margin-top:8px}
textarea{width:100%;min-height:140px;border-radius:16px;border:1px solid rgba(182,243,76,.3);background:#070d04;color:#f2fbe4;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 24px;font-weight:800;background:linear-gradient(90deg,#b6f34c,#8fe02e);color:#16240a;cursor:pointer;margin-top:12px}
.note{color:#a8c785;font-size:14px;line-height:1.55;margin-top:16px}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1080</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<div class="grid">
<section class="card"><h2 data-i18n="tower"></h2>
<div class="towerhead"><span data-i18n="floor"></span><span data-i18n="water"></span><span data-i18n="power"></span><span data-i18n="elevator"></span></div>
<div id="tower"></div>
<div class="legend"><span class="lg-ok" data-i18n="ok"></span><span class="lg-att" data-i18n="attention"></span><span class="lg-crit" data-i18n="critical"></span></div>
<p class="note" data-i18n="thresholds"></p></section>
<section class="card"><h2 data-i18n="indicators"></h2>
<div class="big"><span id="health">–</span><span class="unit"> /100</span></div>
<p><span data-i18n="healthlabel"></span> · <strong id="building">–</strong></p>
<div class="kpis">
<div class="kpi"><span data-i18n="floors"></span><b id="k-floors">–</b></div>
<div class="kpi"><span data-i18n="readings"></span><b id="k-count">–</b></div>
<div class="kpi"><span data-i18n="ok"></span><b id="k-ok">–</b></div>
<div class="kpi"><span data-i18n="alerts"></span><b id="k-alerts">–</b></div></div>
<h2 data-i18n="systems"></h2><div id="systems"></div>
<h2 data-i18n="alertpanel"></h2><div id="alerts"></div></section>
</div>
<section class="card" style="margin-top:18px"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="analyze"></button>
<p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p>
</div>
<script>
const I18N={
en:{title:"Building Monitor",subtitle:"A local tower panel: water pressure, power load and elevator wait per floor, with per-system thresholds, alerts and a building health score — private and offline.",tower:"Tower by floor and system",floor:"Floor",water:"Water kPa",power:"Power %",elevator:"Elevator s",ok:"OK",attention:"Attention",critical:"Critical",thresholds:"Thresholds — water: attention <150 or >450 kPa, critical <100 or >500 · power: attention ≥75%, critical ≥90% · elevator wait: attention ≥60 s, critical ≥120 s.",indicators:"Building indicators",healthlabel:"Health score",floors:"Floors",readings:"Readings",alerts:"Active alerts",systems:"Summary by system",alertpanel:"Alerts panel",try:"Monitor your building",tryhint:"Paste JSON like the example ({\"building\":\"...\",\"readings\":[{\"floor\":1,\"system\":\"water\",\"value\":280}]}) and analyze locally.",analyze:"Analyze",limits:"Honest limits: a local organizer of readings you provide, with illustrative thresholds. It does not replace the building manager (síndico), engineering or professional maintenance; for real faults call qualified professionals.",avg:"avg",noalerts:"No active alerts.",updated:"Analysis updated.",err:"Invalid JSON or readings."},
pt:{title:"Monitor de Prédios",subtitle:"Painel local da torre: pressão da água, carga de energia e espera do elevador por andar, com limiares por sistema, alertas e score de saúde do prédio — privado e offline.",tower:"Torre por andar e sistema",floor:"Andar",water:"Água kPa",power:"Energia %",elevator:"Elevador s",ok:"OK",attention:"Atenção",critical:"Crítico",thresholds:"Limiares — água: atenção <150 ou >450 kPa, crítico <100 ou >500 · energia: atenção ≥75%, crítico ≥90% · espera do elevador: atenção ≥60 s, crítico ≥120 s.",indicators:"Indicadores do prédio",healthlabel:"Score de saúde",floors:"Andares",readings:"Leituras",alerts:"Alertas ativos",systems:"Resumo por sistema",alertpanel:"Painel de alertas",try:"Monitore seu prédio",tryhint:"Cole JSON como o exemplo ({\"building\":\"...\",\"readings\":[{\"floor\":1,\"system\":\"water\",\"value\":280}]}) e analise localmente.",analyze:"Analisar",limits:"Limites honestos: organizador local das leituras que você fornece, com limiares ilustrativos. Não substitui síndico, engenharia ou manutenção profissional; em falhas reais chame profissionais qualificados.",avg:"média",noalerts:"Sem alertas ativos.",updated:"Análise atualizada.",err:"JSON ou leituras inválidas."},
es:{title:"Monitor de Edificios",subtitle:"Panel local de la torre: presión del agua, carga de energía y espera del ascensor por planta, con umbrales por sistema, alertas y puntuación de salud del edificio — privado y sin conexión.",tower:"Torre por planta y sistema",floor:"Planta",water:"Agua kPa",power:"Energía %",elevator:"Ascensor s",ok:"OK",attention:"Atención",critical:"Crítico",thresholds:"Umbrales — agua: atención <150 o >450 kPa, crítico <100 o >500 · energía: atención ≥75%, crítico ≥90% · espera del ascensor: atención ≥60 s, crítico ≥120 s.",indicators:"Indicadores del edificio",healthlabel:"Puntuación de salud",floors:"Plantas",readings:"Lecturas",alerts:"Alertas activas",systems:"Resumen por sistema",alertpanel:"Panel de alertas",try:"Supervisa tu edificio",tryhint:"Pega JSON como el ejemplo ({\"building\":\"...\",\"readings\":[{\"floor\":1,\"system\":\"water\",\"value\":280}]}) y analiza localmente.",analyze:"Analizar",limits:"Límites honestos: organizador local de las lecturas que aportas, con umbrales ilustrativos. No sustituye al administrador del edificio (síndico), la ingeniería ni el mantenimiento profesional; ante fallas reales llama a profesionales cualificados.",avg:"media",noalerts:"Sin alertas activas.",updated:"Análisis actualizado.",err:"JSON o lecturas no válidos."}};
let lang=localStorage.getItem("ara1080-lang")||"en"; if(!I18N[lang])lang="en";
let data=null;
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function render(){const d=data,t=I18N[lang];
 document.getElementById("health").textContent=d.health_score.toFixed(1);
 document.getElementById("building").textContent=d.building;
 document.getElementById("k-floors").textContent=d.floors;
 document.getElementById("k-count").textContent=d.count;
 document.getElementById("k-ok").textContent=d.ok;
 document.getElementById("k-alerts").textContent=d.alerts.length;
 const floors=[...new Set(d.reports.map(r=>r.floor))].sort((a,b)=>b-a);
 const cell={}; d.reports.forEach(r=>cell[r.floor+"/"+r.system]=r);
 document.getElementById("tower").innerHTML=floors.map(f=>'<div class="trow"><div class="fl">'+f+'</div>'+["water","power","elevator"].map(sys=>{const r=cell[f+"/"+sys];
   return r?'<div class="cell '+r.status+'">'+r.value+' '+r.unit+'<small>'+t[r.status]+'</small></div>':'<div class="cell">–</div>';}).join("")+'</div>').join("");
 document.getElementById("systems").innerHTML=d.systems.map(s=>'<div class="sysrow"><strong>'+t[s.system]+'</strong><span>'+t.avg+' '+s.avg_value+' '+s.unit+' · '+t.ok+' '+s.ok+' · '+t.attention+' '+s.attention+' · '+t.critical+' '+s.critical+'</span></div>').join("");
 document.getElementById("alerts").innerHTML=d.alerts.length?d.alerts.map(a=>'<div class="alert '+a.status+'"><strong>'+t.floor+' '+a.floor+' · '+t[a.system]+'</strong><span>'+a.value+' '+a.unit+' · '+t[a.status]+'</span></div>').join(""):'<p class="note">'+t.noalerts+'</p>';}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1080-lang",lang);apply();});
document.getElementById("run").onclick=async()=>{try{const r=await fetch("/api/monitor",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw 0; data=await r.json(); render(); document.getElementById("msg").textContent=I18N[lang].updated;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
document.getElementById("input").value=JSON.stringify({building:"Aurora Tower",readings:[{floor:9,system:"water",value:92},{floor:9,system:"power",value:61},{floor:9,system:"elevator",value:34}]},null,2);
apply();
</script></body></html>`
