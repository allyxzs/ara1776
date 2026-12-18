package main

const paginaHTML = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1776 — Rowing Erg Lab</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,"Segoe UI",sans-serif;background:radial-gradient(900px 500px at 85% -10%,#fb923c33,transparent),radial-gradient(700px 420px at -10% 110%,#f43f5e2e,transparent),#170b04;color:#f4f6f8;padding:22px}
.wrap{max-width:1080px;margin:0 auto}header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
h1{font-size:clamp(26px,4.5vw,42px);margin:0}h1 .num{color:#fb923c}
.slogan{color:#c7d0d8;margin:6px 0 18px;max-width:70ch}
.langs{display:flex;gap:6px;background:#ffffff14;border:1px solid #ffffff26;border-radius:999px;padding:4px}
.langs button{border:0;background:transparent;color:#dbe4ea;padding:7px 14px;border-radius:999px;cursor:pointer;font-weight:700}
.langs button.on{background:#fb923c;color:#101418}
.card{background:#ffffff10;border:1px solid #ffffff24;border-radius:20px;padding:18px;backdrop-filter:blur(10px);box-shadow:0 18px 40px #00000055}
.hero svg{width:100%;height:auto;display:block}
.hero h2,.card h2{margin:0 0 12px;font-size:15px;letter-spacing:.12em;text-transform:uppercase;color:#fb923c}
textarea{width:100%;min-height:190px;background:#00000055;color:#eef4f7;border:1px solid #ffffff2a;border-radius:14px;padding:12px;font-family:ui-monospace,monospace;font-size:13px}
.row{display:flex;flex-wrap:wrap;gap:10px;margin-top:12px}
.btn{border:0;border-radius:999px;padding:11px 20px;font-weight:800;cursor:pointer;background:linear-gradient(120deg,#fb923c,#f43f5e);color:#101418}
.btn.ghost{background:#ffffff14;color:#eef4f7;border:1px solid #ffffff2a}
input[type=range]{width:100%;accent-color:#fb923c}
.readout{font-size:30px;font-weight:800;color:#fb923c}
.cards{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:12px;margin:18px 0}
.stat{background:#ffffff0d;border:1px solid #ffffff20;border-radius:16px;padding:14px}
.stat b{display:block;font-size:26px;color:#fb923c;overflow-wrap:anywhere}
.stat span{color:#b9c6cf;font-size:13px}
table{width:100%;border-collapse:collapse}th,td{text-align:left;padding:9px 8px;border-bottom:1px solid #ffffff1c;overflow-wrap:anywhere}
th{color:#fb923c;font-size:13px;text-transform:uppercase;letter-spacing:.06em}
.warn{background:#fb923c22;border:1px solid #fb923c66;border-radius:14px;padding:12px 14px;margin-top:12px}
.small{color:#aebcc6;font-size:13.5px;line-height:1.55}
.grid{display:grid;grid-template-columns:minmax(280px,5fr) minmax(300px,7fr);gap:18px}@media(max-width:820px){.grid{grid-template-columns:1fr}}
</style></head><body><div class="wrap">
<header><h1><span class="num">ARA 1776</span> · <span id="t-title"></span></h1>
<nav class="langs" aria-label="language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<p class="slogan" id="t-slogan"></p>
<div class="grid">
<section class="card hero"><h2 id="t-hero"></h2><svg viewBox="0 0 340 190" role="img" aria-label="flywheel"><circle cx="70" cy="95" r="58" fill="none" stroke="#fb923c" stroke-width="5"/><circle cx="70" cy="95" r="10" fill="#f43f5e"/><line x1="70" y1="95" x2="122" y2="95" stroke="#fb923c" stroke-width="4" opacity=".65"/><line x1="70" y1="95" x2="96" y2="140" stroke="#fb923c" stroke-width="4" opacity=".65"/><line x1="70" y1="95" x2="44" y2="140" stroke="#fb923c" stroke-width="4" opacity=".65"/><line x1="70" y1="95" x2="18" y2="95" stroke="#fb923c" stroke-width="4" opacity=".65"/><line x1="70" y1="95" x2="44" y2="50" stroke="#fb923c" stroke-width="4" opacity=".65"/><line x1="70" y1="95" x2="96" y2="50" stroke="#fb923c" stroke-width="4" opacity=".65"/><polyline points="20,150 48,120 76,99 104,83 132,72 160,63 188,57 216,52 244,49 272,47 300,45" fill="none" stroke="#f43f5e" stroke-width="4" transform="translate(30,10) scale(.82)"/></svg>
<label class="small" id="t-slider" for="slider"></label>
<input id="slider" type="range" min="90" max="150" value="115">
<div class="readout" id="readout"></div></section>
<section class="card"><h2 id="t-input"></h2>
<textarea id="input" spellcheck="false"></textarea>
<div class="row"><button class="btn" id="analyze"></button><button class="btn ghost" id="load-demo"></button></div>
<p class="small" id="status"></p></section>
</div>
<section class="card" style="margin-top:18px"><h2 id="t-results"></h2>
<div class="cards" id="cards"></div>
<div style="overflow-x:auto"><table><thead><tr id="thead"></tr></thead><tbody id="tbody"></tbody></table></div>
<div id="warnings"></div></section>
<p class="small" id="t-limits" style="margin-top:16px"></p>
<p class="small" id="t-local"></p>
</div>
<script>
var I18N = {"en": {"title": "Rowing Erg Lab", "slogan": "Erg splits, stroke rate and pieces — measured on your machine.", "hero": "Flywheel curve", "slider": "Target split (s / 500 m)", "limits": "Splits and watts use the standard erg relation and your entered times; drag factor, calibration and on-water speed differ. Training guidance only — not medical advice; stop and seek professional help if you feel pain or dizziness.", "input": "Input (JSON)", "analyze": "Analyze", "load_demo": "Load demo", "results": "Results", "warnings": "Watch out", "local": "Local & private — runs only on 127.0.0.1, nothing leaves this machine.", "error": "Could not analyze: ", "ready": "Demo loaded. Press Analyze.", "col0": "Piece", "col1": "Split /500 m", "col2": "Power", "col3": "Rate", "card_total_distance": "Total distance", "card_total_time": "Total time", "card_avg_split": "Average split", "card_avg_watts": "Average power", "warn_split_fade": "Last piece split faded more than 10 s vs the first — check pacing or fatigue.", "warn_rate_high": "A piece above 34 spm: technique often breaks down at very high rates."}, "pt": {"title": "Laboratório de Remo Erg", "slogan": "Parciais, cadência e séries do ergômetro — medidos na sua máquina.", "hero": "Curva do volante", "slider": "Parcial alvo (s / 500 m)", "limits": "Parciais e watts usam a relação padrão do ergômetro e os tempos informados; fator de arrasto, calibração e velocidade na água diferem. Apenas orientação de treino — não é orientação médica; pare e procure um profissional se sentir dor ou tontura.", "input": "Entrada (JSON)", "analyze": "Analisar", "load_demo": "Carregar demo", "results": "Resultados", "warnings": "Atenção", "local": "Local e privado — roda só em 127.0.0.1, nada sai desta máquina.", "error": "Não foi possível analisar: ", "ready": "Demo carregada. Aperte Analisar.", "col0": "Série", "col1": "Parcial /500 m", "col2": "Potência", "col3": "Cadência", "card_total_distance": "Distância total", "card_total_time": "Tempo total", "card_avg_split": "Parcial média", "card_avg_watts": "Potência média", "warn_split_fade": "A parcial da última série caiu mais de 10 s vs a primeira — revise ritmo ou fadiga.", "warn_rate_high": "Uma série acima de 34 spm: a técnica costuma quebrar em cadências muito altas."}, "es": {"title": "Laboratorio de Remo Erg", "slogan": "Parciales, cadencia y series del ergómetro — medidos en tu máquina.", "hero": "Curva del volante", "slider": "Parcial objetivo (s / 500 m)", "limits": "Parciales y vatios usan la relación estándar del ergómetro y los tiempos ingresados; el factor de arrastre, la calibración y la velocidad en el agua difieren. Solo orientación de entrenamiento — no es consejo médico; detente y busca un profesional si sientes dolor o mareo.", "input": "Entrada (JSON)", "analyze": "Analizar", "load_demo": "Cargar demo", "results": "Resultados", "warnings": "Atención", "local": "Local y privado — corre solo en 127.0.0.1, nada sale de esta máquina.", "error": "No se pudo analizar: ", "ready": "Demo cargada. Pulsa Analizar.", "col0": "Serie", "col1": "Parcial /500 m", "col2": "Potencia", "col3": "Cadencia", "card_total_distance": "Distancia total", "card_total_time": "Tiempo total", "card_avg_split": "Parcial medio", "card_avg_watts": "Potencia media", "warn_split_fade": "El parcial de la última serie cayó más de 10 s vs la primera — revisa ritmo o fatiga.", "warn_rate_high": "Una serie sobre 34 spm: la técnica suele romperse a cadencias muy altas."}};
var DEMO = {"pieces": [{"label": "Warm-up", "distance_m": 1000, "time_s": 252, "spm": 20}, {"label": "Piece 1", "distance_m": 2000, "time_s": 438, "spm": 28}, {"label": "Piece 2", "distance_m": 2000, "time_s": 446, "spm": 29}, {"label": "Cool-down", "distance_m": 1000, "time_s": 258, "spm": 19}]};
var lang = localStorage.getItem("ara1776-lang") || "en";
if (!I18N[lang]) lang = "en";
function t(k) { return I18N[lang][k] || I18N.en[k] || k; }
function esc(s) { return String(s).replace(/&/g,"&amp;").replace(/</g,"&lt;"); }
var last = null;
function render() {
  document.documentElement.lang = lang === "pt" ? "pt-BR" : lang;
  document.title = "ARA 1776 — " + t("title");
  ["title","slogan","hero","slider","input","results","limits","local"].forEach(function(k) {
    document.getElementById("t-" + k).textContent = t(k);
  });
  document.getElementById("analyze").textContent = t("analyze");
  document.getElementById("load-demo").textContent = t("load_demo");
  document.querySelectorAll(".langs button").forEach(function(b) {
    b.classList.toggle("on", b.dataset.lang === lang);
  });
  document.getElementById("thead").innerHTML = [0,1,2,3].map(function(i) {
    return "<th>" + esc(t("col" + i)) + "</th>";
  }).join("");
  sliderOut();
  if (last) show(last);
}
function sliderOut() {
  var v = Number(document.getElementById("slider").value);
  document.getElementById("readout").textContent = (Math.round(2.8*Math.pow(500/v,3)) + ' W');
}
function show(r) {
  last = r;
  document.getElementById("cards").innerHTML = r.cards.map(function(c) {
    return '<div class="stat"><b>' + esc(c.v) + "</b><span>" + esc(t("card_" + c.k)) + "</span></div>";
  }).join("");
  document.getElementById("tbody").innerHTML = r.rows.map(function(row) {
    return "<tr><td>" + esc(row.label) + "</td>" + row.cells.map(function(c) {
      return "<td>" + esc(c) + "</td>";
    }).join("") + "</tr>";
  }).join("");
  document.getElementById("warnings").innerHTML = (r.warnings || []).map(function(w) {
    return '<div class="warn"><b>' + esc(t("warnings")) + ":</b> " + esc(t("warn_" + w)) + "</div>";
  }).join("");
}
document.querySelectorAll(".langs button").forEach(function(b) {
  b.addEventListener("click", function() {
    lang = b.dataset.lang;
    localStorage.setItem("ara1776-lang", lang);
    render();
  });
});
document.getElementById("slider").addEventListener("input", sliderOut);
document.getElementById("load-demo").addEventListener("click", function() {
  document.getElementById("input").value = JSON.stringify(DEMO, null, 2);
  document.getElementById("status").textContent = t("ready");
});
document.getElementById("analyze").addEventListener("click", function() {
  var body;
  try { body = JSON.parse(document.getElementById("input").value); }
  catch (e) { document.getElementById("status").textContent = t("error") + e.message; return; }
  fetch("/api/analyze", {method:"POST", headers:{"Content-Type":"application/json"}, body: JSON.stringify(body)})
    .then(function(r) { return r.json().then(function(j) { if (!r.ok) throw new Error(j.error || r.status); return j; }); })
    .then(function(j) { show(j); document.getElementById("status").textContent = ""; })
    .catch(function(e) { document.getElementById("status").textContent = t("error") + e.message; });
});
document.getElementById("input").value = JSON.stringify(DEMO, null, 2);
render();
fetch("/api/demo").then(function(r) { return r.json(); }).then(show).catch(function() {});
</script></body></html>
`
