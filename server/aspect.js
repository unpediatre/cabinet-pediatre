/* ════════════════════════════════════════════════════════════════════════
   Cabinet Pédiatrie — couche « aspect de l'interface » + icônes Tabler
   Fichier autonome injecté avant </body> (comme multiposte.js /
   medicaments.js). Aucune ressource externe, aucune donnée touchée :
   uniquement variables CSS, un écran de choix au premier lancement,
   un accès dans « Données » + bouton palette dans l'en-tête, et le
   remplacement d'emojis d'interface par des icônes SVG inline.
   Le mode sombre existant (classe .dark, clé pediavax_darkmode) est
   conservé et combinable avec chaque aspect.
   Choix mémorisé par poste dans localStorage : cabinet_aspect_v1

   Icônes : Tabler Icons v3.31.0 (outline, 24×24, trait 2), chemins
   copiés verbatim depuis les fichiers SVG de la version épinglée
   (@tabler/icons 3.31.0), sprite subset inline, currentColor.
   Tabler Icons — MIT License
   Copyright (c) 2020-2024 Paweł Kuna
   Permission is hereby granted, free of charge, to any person obtaining
   a copy of this software and associated documentation files (the
   "Software"), to deal in the Software without restriction, including
   without limitation the rights to use, copy, modify, merge, publish,
   distribute, sublicense, and/or sell copies of the Software, and to
   permit persons to whom the Software is furnished to do so, subject to
   the following conditions: The above copyright notice and this
   permission notice shall be included in all copies or substantial
   portions of the Software. THE SOFTWARE IS PROVIDED "AS IS", WITHOUT
   WARRANTY OF ANY KIND, EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED
   TO THE WARRANTIES OF MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE
   AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT
   HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER
   IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR
   IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
   SOFTWARE.
   ════════════════════════════════════════════════════════════════════════ */
(function () {
  'use strict';
  if (window.__cabinetAspect) return;
  var KEY = 'cabinet_aspect_v1';
  var ASPECTS = [
    { id: 'plat-chaleureux', nom: 'Plat chaleureux', reco: true,
      desc: 'Le plat professionnel, avec l’âme chaleureuse : fond crème très léger, coins doux, touche corail. Recommandé au quotidien.' },
    { id: 'glass', nom: 'Glass clair',
      desc: 'Verre dépoli léger sur dégradé bleu-vert, en-tête et navigation translucides. Les dossiers restent opaques et lisibles.' },
    { id: 'plat', nom: 'Plat professionnel',
      desc: 'Fond clair net, bordures fines, ombres minimales. Lisibilité et vitesse maximales, y compris sur les postes anciens.' },
    { id: 'chaleureux', nom: 'Chaleureux pédiatrique',
      desc: 'Crème, coins très arrondis, touches corail et abricot. Accueillant pour les parents, toujours professionnel.' }
  ];
  var IDS = ASPECTS.map(function (a) { return a.id; });
  function store(k, v) { try { if (v === undefined) return localStorage.getItem(k); localStorage.setItem(k, v); } catch (e) { return null; } }
  var saved = store(KEY);
  var current = IDS.indexOf(saved) >= 0 ? saved : 'plat-chaleureux';

  /* ───────────────────────── CSS ───────────────────────── */
  var css = [
  /* Icônes Tabler inline */
  '.cab-ic{width:19px;height:19px;flex:none;display:inline-block;vertical-align:-4px;color:inherit}',
  '.nav-btn .icon .cab-ic{width:20px;height:20px;vertical-align:-5px}',
  'header .cab-ic{width:18px;height:18px}',
  '.card-title .cab-ic{width:20px;height:20px;color:var(--blue)}',
  '.empty-state .icon .cab-ic{width:42px;height:42px;color:var(--blue);opacity:.75}',
  '.header-logo .cab-ic{width:26px;height:26px;color:#fff}',
  '#cabAspectBtn,#cabAspectBtnM{display:inline-flex;align-items:center;justify-content:center}',
  /* Transitions douces lors du changement d’aspect (pas au premier rendu) */
  'html.cab-aspect-anim body,html.cab-aspect-anim .card,html.cab-aspect-anim .sidebar,html.cab-aspect-anim header,html.cab-aspect-anim .nav-btn,html.cab-aspect-anim .btn{transition:background-color .35s ease,border-color .35s ease,color .35s ease,box-shadow .35s ease}',
  '@media (prefers-reduced-motion: reduce){html.cab-aspect-anim *{transition:none!important}}',

  /* ── Aspect : Plat chaleureux (B + âme C, recommandé) ── */
  ':root[data-aspect="plat-chaleureux"]{--navy:#17454d;--navy-mid:#1a5560;--blue:#1f6f78;--blue-light:#2b8a94;--accent:#c65a3a;--accent-light:#e8a58c;--bg:#f6f3ec;--bg2:#efe9dc;--white:#fffefa;--text:#1d2b2e;--text-light:#4f6059;--border:#e0d8c8;--radius:16px;--shadow:0 1px 2px rgba(80,60,30,.05),0 6px 18px rgba(80,60,30,.06);--shadow-lg:0 14px 40px rgba(80,60,30,.14)}',
  ':root[data-aspect="plat-chaleureux"] .nav-btn{border-radius:11px}',
  ':root[data-aspect="plat-chaleureux"] .nav-btn.active{background:#e6efe7;color:#17555d}',
  ':root[data-aspect="plat-chaleureux"] .btn{border-radius:11px!important}',
  ':root[data-aspect="plat-chaleureux"] header{background:linear-gradient(135deg,#17454d,#1a5560 60%,#1f6f78)!important}',
  ':root[data-aspect="plat-chaleureux"] .sidebar{background:#fdfbf5}',

  /* ── Aspect : Plat professionnel (B) ── */
  ':root[data-aspect="plat"]{--navy:#14424a;--navy-mid:#17555d;--blue:#1f6f78;--blue-light:#2b8a94;--accent:#1f6f78;--accent-light:#8cc7cc;--bg:#f4f6f7;--bg2:#e9eeee;--white:#ffffff;--text:#17252b;--text-light:#46585f;--border:#d9e2e4;--radius:12px;--shadow:0 1px 2px rgba(23,37,43,.05);--shadow-lg:0 10px 30px rgba(23,37,43,.12)}',
  ':root[data-aspect="plat"] .nav-btn{border-radius:8px}',
  ':root[data-aspect="plat"] .nav-btn.active{background:#e3eff0;color:#17555d}',
  ':root[data-aspect="plat"] .btn{border-radius:9px!important}',
  ':root[data-aspect="plat"] header{background:linear-gradient(135deg,#14424a,#17555d 60%,#1f6f78)!important}',
  ':root[data-aspect="plat"] .card{box-shadow:var(--shadow)}',
  ':root[data-aspect="plat"] .sidebar{background:#fbfcfc}',

  /* ── Aspect : Chaleureux pédiatrique (C) ── */
  ':root[data-aspect="chaleureux"]{--navy:#274b4f;--navy-mid:#2a6b66;--blue:#1f6f78;--blue-light:#2b8a94;--accent:#c25436;--accent-light:#f0b49c;--bg:#f7f2e9;--bg2:#f1e9da;--white:#fffdf8;--text:#26333a;--text-light:#55645c;--border:#e7dbc6;--radius:22px;--shadow:0 8px 24px rgba(120,90,40,.10);--shadow-lg:0 16px 44px rgba(120,90,40,.16)}',
  ':root[data-aspect="chaleureux"] .nav-btn{border-radius:999px}',
  ':root[data-aspect="chaleureux"] .nav-btn.active{background:#1f6f78;color:#fff}',
  ':root[data-aspect="chaleureux"] .btn{border-radius:999px!important}',
  ':root[data-aspect="chaleureux"] header{background:linear-gradient(135deg,#274b4f,#2a6b66 60%,#2a8a7a)!important}',
  ':root[data-aspect="chaleureux"] .sidebar{background:#f6efe0}',
  ':root[data-aspect="chaleureux"] .header-logo{border-radius:14px}',

  /* ── Aspect : Glass clair (A) — verre uniquement sur le chrome
        (en-tête, navigation latérale) ; cartes à alpha élevé, sans
        flou, dossiers opaques de fait (lisibilité médicale). ── */
  ':root[data-aspect="glass"]{--navy:#123c4d;--navy-mid:#175a6b;--blue:#0f766e;--blue-light:#149a8c;--accent:#0f766e;--accent-light:#7fd1c4;--bg:#e9f3f1;--bg2:#dcebe8;--white:rgba(255,255,255,.88);--text:#0d2740;--text-light:#3d5a6e;--border:rgba(20,80,100,.18);--radius:20px;--shadow:0 10px 30px rgba(18,64,96,.13);--shadow-lg:0 18px 48px rgba(18,64,96,.18)}',
  ':root[data-aspect="glass"] body{background:linear-gradient(135deg,#d9f2ec 0%,#dcecfb 48%,#e9e7fb 100%) fixed}',
  ':root[data-aspect="glass"] header{background:linear-gradient(135deg,rgba(15,70,90,.92),rgba(15,118,110,.88))!important;-webkit-backdrop-filter:blur(14px) saturate(1.3);backdrop-filter:blur(14px) saturate(1.3)}',
  ':root[data-aspect="glass"] .sidebar{background:rgba(255,255,255,.78);-webkit-backdrop-filter:blur(14px) saturate(1.3);backdrop-filter:blur(14px) saturate(1.3)}',
  ':root[data-aspect="glass"] .nav-btn{border-radius:12px}',
  ':root[data-aspect="glass"] .nav-btn.active{background:rgba(15,118,110,.16);color:#0b5a54}',
  ':root[data-aspect="glass"] .btn{border-radius:12px!important}',
  ':root[data-aspect="glass"] .card{border-color:rgba(255,255,255,.85)}',
  '@supports not (backdrop-filter:blur(1px)){:root[data-aspect="glass"] .sidebar{background:#f2f8f7}:root[data-aspect="glass"] header{background:linear-gradient(135deg,#0f465a,#0f766e)}}',
  '@media (prefers-reduced-transparency: reduce){:root[data-aspect="glass"] .sidebar,:root[data-aspect="glass"] header{-webkit-backdrop-filter:none;backdrop-filter:none}:root[data-aspect="glass"] .sidebar{background:#f2f8f7}}',

  /* ── Mode sombre combiné (classe .dark existante) ── */
  'html.dark[data-aspect] .page-header h1,html.dark[data-aspect] .card-title{color:var(--text)}',
  'html.dark[data-aspect="plat-chaleureux"]{--navy:#1d4a52;--navy-mid:#22606a;--blue:#3fa7b0;--blue-light:#62bcc4;--accent:#e08a68;--accent-light:#eda98c;--bg:#141210;--bg2:#1c1915;--white:#201d18;--text:#f2ece1;--text-light:#c2b8a6;--border:#3a352c;--shadow:0 4px 18px rgba(0,0,0,.4);--shadow-lg:0 10px 36px rgba(0,0,0,.5)}',
  'html.dark[data-aspect="plat-chaleureux"] .sidebar{background:#1a1713}',
  'html.dark[data-aspect="plat-chaleureux"] .nav-btn.active{background:#26423c;color:#a8ddd2}',
  'html.dark[data-aspect="plat"]{--navy:#17424a;--navy-mid:#1c5560;--blue:#3fa7b0;--blue-light:#62bcc4;--accent:#3fa7b0;--accent-light:#8cc7cc;--bg:#0c1214;--bg2:#121a1d;--white:#151e21;--text:#e9f2f2;--text-light:#a9bcbf;--border:#2a3a3e;--shadow:0 2px 10px rgba(0,0,0,.35);--shadow-lg:0 10px 32px rgba(0,0,0,.5)}',
  'html.dark[data-aspect="plat"] .sidebar{background:#10181b}',
  'html.dark[data-aspect="plat"] .nav-btn.active{background:#1d3a40;color:#a8ddd2}',
  'html.dark[data-aspect="chaleureux"]{--navy:#1f4a44;--navy-mid:#26665c;--blue:#45b3a6;--blue-light:#6fcabd;--accent:#eda07e;--accent-light:#f4bc9e;--bg:#171310;--bg2:#201a15;--white:#241e18;--text:#f5eee3;--text-light:#cdbfa9;--border:#40362a;--shadow:0 6px 20px rgba(0,0,0,.42);--shadow-lg:0 12px 38px rgba(0,0,0,.52)}',
  'html.dark[data-aspect="chaleureux"] .sidebar{background:#1e1812}',
  'html.dark[data-aspect="chaleureux"] .nav-btn.active{background:#2a6b5e;color:#fff}',
  'html.dark[data-aspect="glass"]{--navy:#0f3a4a;--navy-mid:#14505f;--blue:#2dd4bf;--blue-light:#5eead4;--accent:#2dd4bf;--accent-light:#99f6e4;--bg:#0a141c;--bg2:#0f1e28;--white:rgba(20,34,46,.88);--text:#eef6f8;--text-light:#b3c9d2;--border:rgba(160,210,220,.22);--shadow:0 10px 30px rgba(0,0,0,.45);--shadow-lg:0 18px 48px rgba(0,0,0,.55)}',
  'html.dark[data-aspect="glass"] body{background:linear-gradient(135deg,#07202b 0%,#0a1a2e 52%,#131a33 100%) fixed}',
  'html.dark[data-aspect="glass"] header{background:linear-gradient(135deg,rgba(10,50,66,.94),rgba(10,80,74,.90))!important}',
  'html.dark[data-aspect="plat-chaleureux"] header{background:linear-gradient(135deg,#12333a,#17454d 60%,#1d5a63)!important}',
  'html.dark[data-aspect="plat"] header{background:linear-gradient(135deg,#0f2e35,#14424a 60%,#17555d)!important}',
  'html.dark[data-aspect="chaleureux"] header{background:linear-gradient(135deg,#1a3532,#1f4a44 60%,#26665c)!important}',
  'html.dark[data-aspect="glass"] .sidebar{background:rgba(14,28,38,.82)}',
  'html.dark[data-aspect="glass"] .nav-btn.active{background:rgba(45,212,191,.18);color:#99f6e4}',
  'html.dark[data-aspect="glass"] .card{border-color:rgba(160,210,220,.20)}',

  /* ── Écran de choix ── */
  '#cabAspectOverlay{position:fixed;inset:0;z-index:20000;display:flex;align-items:center;justify-content:center;padding:18px;background:rgba(13,32,40,.48);-webkit-backdrop-filter:blur(10px) saturate(1.2);backdrop-filter:blur(10px) saturate(1.2);overflow:auto;font-family:system-ui,"Segoe UI",Roboto,sans-serif}',
  '#cabAspectPanel{width:min(920px,100%);max-height:calc(100vh - 36px);overflow:auto;background:rgba(255,255,255,.88);-webkit-backdrop-filter:blur(18px) saturate(1.35);backdrop-filter:blur(18px) saturate(1.35);border:1px solid rgba(255,255,255,.85);border-radius:26px;box-shadow:0 24px 70px rgba(10,40,50,.35);padding:24px 26px 18px;color:#17303a;box-sizing:border-box}',
  'html.dark #cabAspectPanel{background:rgba(18,30,38,.90);border-color:rgba(160,210,220,.28);color:#eef6f8}',
  '#cabAspectPanel *{box-sizing:border-box}',
  '.cab-asp-head{display:flex;align-items:flex-start;justify-content:space-between;gap:16px}',
  '.cab-asp-head h2{margin:0;font-size:25px;line-height:1.2;letter-spacing:-.01em}',
  '.cab-asp-head p{margin:7px 0 0;font-size:14.5px;line-height:1.55;opacity:.82;max-width:640px}',
  '.cab-asp-dark{flex:none;display:inline-flex;align-items:center;gap:7px;min-height:44px;padding:9px 14px;border-radius:999px;border:1px solid rgba(20,80,100,.28);background:rgba(255,255,255,.55);color:inherit;font:600 13.5px system-ui,"Segoe UI",sans-serif;cursor:pointer}',
  'html.dark .cab-asp-dark{background:rgba(255,255,255,.08);border-color:rgba(160,210,220,.35)}',
  '.cab-asp-grid{display:grid;grid-template-columns:1fr 1fr;gap:14px;margin:16px 0 4px}',
  '.cab-asp-card{position:relative;text-align:left;padding:12px;border-radius:20px;border:2px solid rgba(20,80,100,.16);background:rgba(255,255,255,.55);color:inherit;cursor:pointer;font:inherit;transition:border-color .18s,box-shadow .18s,transform .18s}',
  'html.dark .cab-asp-card{background:rgba(255,255,255,.06);border-color:rgba(160,210,220,.22)}',
  '.cab-asp-card:hover{transform:translateY(-2px)}',
  '.cab-asp-card:focus-visible,.cab-asp-dark:focus-visible,.cab-asp-validate:focus-visible,.cab-asp-cancel:focus-visible{outline:3px solid #2b8a94;outline-offset:2px}',
  '.cab-asp-card.sel{border-color:#1f6f78;box-shadow:0 10px 28px rgba(31,111,120,.28)}',
  '.cab-asp-card .cab-asp-name{display:flex;align-items:center;gap:8px;font-size:16px;font-weight:750;margin:11px 2px 4px}',
  '.cab-asp-card .cab-asp-desc{font-size:13px;line-height:1.5;opacity:.8;margin:0 2px 2px}',
  '.cab-asp-reco{position:absolute;top:20px;right:20px;z-index:2;background:#c65a3a;color:#fff;font-size:11px;font-weight:800;letter-spacing:.04em;padding:4px 9px;border-radius:999px;box-shadow:0 4px 12px rgba(198,90,58,.4)}',
  '.cab-asp-check{position:absolute;top:3px;left:3px;border:2px solid #fff;z-index:2;width:26px;height:26px;border-radius:50%;background:#1f6f78;color:#fff;display:none;align-items:center;justify-content:center}',
  '.cab-asp-card.sel .cab-asp-check{display:flex}',
  '.cab-asp-foot{display:flex;align-items:center;justify-content:space-between;gap:14px;flex-wrap:wrap;margin-top:16px}',
  '.cab-asp-note{font-size:12.5px;opacity:.72;line-height:1.5;max-width:520px}',
  '.cab-asp-actions{display:flex;gap:10px;align-items:center}',
  '.cab-asp-cancel{min-height:48px;padding:11px 18px;border-radius:999px;border:1px solid rgba(20,80,100,.3);background:transparent;color:inherit;font:650 14.5px system-ui,"Segoe UI",sans-serif;cursor:pointer}',
  '.cab-asp-validate{min-height:48px;padding:11px 26px;border-radius:999px;border:1px solid rgba(255,255,255,.6);background:linear-gradient(135deg,rgba(31,111,120,.92),rgba(15,118,110,.92));-webkit-backdrop-filter:blur(8px);backdrop-filter:blur(8px);color:#fff;font:750 15px system-ui,"Segoe UI",sans-serif;cursor:pointer;box-shadow:0 10px 26px rgba(31,111,120,.38)}',
  /* Miniatures d’aperçu (CSS pur, aucune image) */
  '.cab-mini{border-radius:14px;overflow:hidden;border:1px solid rgba(20,60,70,.14);font-size:0;line-height:0}',
  '.cab-mini-top{height:26px;display:flex;align-items:center;gap:6px;padding:0 10px}',
  '.cab-mini-top i{width:9px;height:9px;border-radius:50%;background:rgba(255,255,255,.85);display:block}',
  '.cab-mini-top b{height:8px;width:74px;border-radius:99px;background:rgba(255,255,255,.9);display:block;margin-left:4px}',
  '.cab-mini-top s{height:14px;width:52px;border-radius:99px;background:rgba(255,255,255,.28);display:block;margin-left:auto;text-decoration:none}',
  '.cab-mini-body{display:flex;min-height:70px}',
  '.cab-mini-side{width:58px;padding:10px 8px;display:flex;flex-direction:column;gap:7px}',
  '.cab-mini-side i{height:15px;border-radius:6px;display:block;background:rgba(31,111,120,.14)}',
  '.cab-mini-side i.on{background:#1f6f78}',
  '.cab-mini-main{flex:1;padding:11px 12px;display:flex;flex-direction:column;gap:8px}',
  '.cab-mini-main b{height:11px;width:46%;border-radius:99px;display:block;background:rgba(23,48,58,.72)}',
  '.cab-mini-row{display:flex;gap:8px}',
  '.cab-mini-row i{flex:1;height:25px;display:block}',
  '.cab-mini-main u{height:7px;border-radius:99px;display:block;background:rgba(23,48,58,.20);text-decoration:none}',
  '.cab-mini-main u.short{width:62%}',
  '.cab-mini-pill{height:20px;width:92px;border-radius:99px;display:block;margin-top:2px}',
  '.cab-mini[data-a="plat-chaleureux"] .cab-mini-top{background:linear-gradient(135deg,#17454d,#1f6f78)}',
  '.cab-mini[data-a="plat-chaleureux"] .cab-mini-body{background:#f6f3ec}',
  '.cab-mini[data-a="plat-chaleureux"] .cab-mini-side{background:#fdfbf5;border-right:1px solid #e0d8c8}',
  '.cab-mini[data-a="plat-chaleureux"] .cab-mini-row i{background:#fffefa;border:1px solid #e0d8c8;border-radius:12px}',
  '.cab-mini[data-a="plat-chaleureux"] .cab-mini-pill{background:#c65a3a}',
  '.cab-mini[data-a="glass"] .cab-mini-top{background:linear-gradient(135deg,rgba(15,70,90,.92),rgba(15,118,110,.88))}',
  '.cab-mini[data-a="glass"] .cab-mini-body{background:linear-gradient(135deg,#d9f2ec,#dcecfb 55%,#e9e7fb)}',
  '.cab-mini[data-a="glass"] .cab-mini-side{background:rgba(255,255,255,.55);border-right:1px solid rgba(255,255,255,.8)}',
  '.cab-mini[data-a="glass"] .cab-mini-row i{background:rgba(255,255,255,.72);border:1px solid rgba(255,255,255,.9);border-radius:14px}',
  '.cab-mini[data-a="glass"] .cab-mini-pill{background:#0f766e}',
  '.cab-mini[data-a="plat"] .cab-mini-top{background:linear-gradient(135deg,#14424a,#1f6f78)}',
  '.cab-mini[data-a="plat"] .cab-mini-body{background:#f4f6f7}',
  '.cab-mini[data-a="plat"] .cab-mini-side{background:#fbfcfc;border-right:1px solid #d9e2e4}',
  '.cab-mini[data-a="plat"] .cab-mini-side i{border-radius:4px}',
  '.cab-mini[data-a="plat"] .cab-mini-row i{background:#fff;border:1px solid #d9e2e4;border-radius:8px}',
  '.cab-mini[data-a="plat"] .cab-mini-pill{background:#1f6f78;border-radius:7px}',
  '.cab-mini[data-a="chaleureux"] .cab-mini-top{background:linear-gradient(135deg,#274b4f,#2a8a7a)}',
  '.cab-mini[data-a="chaleureux"] .cab-mini-body{background:#f7f2e9}',
  '.cab-mini[data-a="chaleureux"] .cab-mini-side{background:#f6efe0;border-right:1px solid #e7dbc6}',
  '.cab-mini[data-a="chaleureux"] .cab-mini-side i{border-radius:99px}',
  '.cab-mini[data-a="chaleureux"] .cab-mini-row i{background:#fffdf8;border:1px solid #e7dbc6;border-radius:18px}',
  '.cab-mini[data-a="chaleureux"] .cab-mini-pill{background:#c25436}',
  /* Section dans « Données » */
  '.cab-asp-settings{display:grid;grid-template-columns:1fr 1fr;gap:8px;margin:10px 0 6px}',
  '.cab-asp-settings button{min-height:46px;padding:10px 12px;border-radius:12px;border:1.5px solid var(--border);background:var(--bg);color:var(--text);font:650 13.5px system-ui,"Segoe UI",sans-serif;cursor:pointer;text-align:left}',
  '.cab-asp-settings button.sel{border-color:var(--blue);box-shadow:0 0 0 2px rgba(31,111,120,.22)}',
  '@media (max-width:640px){.cab-asp-head{flex-direction:column}.cab-asp-dark{align-self:flex-start}#cabAspectOverlay{padding:10px;align-items:flex-start}#cabAspectPanel{padding:20px 16px 16px;border-radius:22px;max-height:calc(100vh - 20px)}.cab-asp-grid{grid-template-columns:1fr}.cab-asp-head h2{font-size:21px}.cab-asp-foot{flex-direction:column;align-items:stretch}.cab-asp-actions{justify-content:flex-end}.cab-asp-settings{grid-template-columns:1fr}}',
  '@media (max-width:1499px){#cabAspectBtn{display:none!important}}',
  '@media print{#cabAspectOverlay,#cabAspectBtn,#cabAspectBtnM{display:none!important}}'
  ].join('\n');

  var style = document.createElement('style');
  style.id = 'cab-aspect-css';
  style.textContent = css;
  (document.head || document.documentElement).appendChild(style);

  /* ───────────────────────── Sprite Tabler ───────────────────────── */
  var sprite = document.createElement('div');
  sprite.setAttribute('aria-hidden', 'true');
  sprite.style.cssText = 'position:absolute;width:0;height:0;overflow:hidden';
  sprite.innerHTML = '<svg width="0" height="0" style="position:absolute" aria-hidden="true"><defs><symbol id="cab-i-baby-carriage" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M8 19m-2 0a2 2 0 1 0 4 0a2 2 0 1 0 -4 0" /> <path d="M18 19m-2 0a2 2 0 1 0 4 0a2 2 0 1 0 -4 0" /> <path d="M2 5h2.5l1.632 4.897a6 6 0 0 0 5.693 4.103h2.675a5.5 5.5 0 0 0 0 -11h-.5v6" /> <path d="M6 9h14" /> <path d="M9 17l1 -3" /> <path d="M16 14l1 3" /></symbol><symbol id="cab-i-calendar-event" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M4 5m0 2a2 2 0 0 1 2 -2h12a2 2 0 0 1 2 2v12a2 2 0 0 1 -2 2h-12a2 2 0 0 1 -2 -2z" /> <path d="M16 3l0 4" /> <path d="M8 3l0 4" /> <path d="M4 11l16 0" /> <path d="M8 15h2v2h-2z" /></symbol><symbol id="cab-i-bell" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M10 5a2 2 0 1 1 4 0a7 7 0 0 1 4 6v3a4 4 0 0 0 2 3h-16a4 4 0 0 0 2 -3v-3a7 7 0 0 1 4 -6" /> <path d="M9 17v1a3 3 0 0 0 6 0v-1" /></symbol><symbol id="cab-i-droplet" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M7.502 19.423c2.602 2.105 6.395 2.105 8.996 0c2.602 -2.105 3.262 -5.708 1.566 -8.546l-4.89 -7.26c-.42 -.625 -1.287 -.803 -1.936 -.397a1.376 1.376 0 0 0 -.41 .397l-4.893 7.26c-1.695 2.838 -1.035 6.441 1.567 8.546z" /></symbol><symbol id="cab-i-chart-line" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M4 19l16 0" /> <path d="M4 15l4 -6l4 2l4 -5l4 4" /></symbol><symbol id="cab-i-stethoscope" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M6 4h-1a2 2 0 0 0 -2 2v3.5h0a5.5 5.5 0 0 0 11 0v-3.5a2 2 0 0 0 -2 -2h-1" /> <path d="M8 15a6 6 0 1 0 12 0v-3" /> <path d="M11 3v2" /> <path d="M6 3v2" /> <path d="M20 10m-2 0a2 2 0 1 0 4 0a2 2 0 1 0 -4 0" /></symbol><symbol id="cab-i-activity-heartbeat" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 12h4.5l1.5 -6l4 12l2 -9l1.5 3h4.5" /></symbol><symbol id="cab-i-vaccine" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M17 3l4 4" /> <path d="M19 5l-4.5 4.5" /> <path d="M11.5 6.5l6 6" /> <path d="M16.5 11.5l-6.5 6.5h-4v-4l6.5 -6.5" /> <path d="M7.5 12.5l1.5 1.5" /> <path d="M10.5 9.5l1.5 1.5" /> <path d="M3 21l3 -3" /></symbol><symbol id="cab-i-carrot" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 21s9.834 -3.489 12.684 -6.34a4.487 4.487 0 0 0 0 -6.344a4.483 4.483 0 0 0 -6.342 0c-2.86 2.861 -6.347 12.689 -6.347 12.689z" /> <path d="M9 13l-1.5 -1.5" /> <path d="M16 14l-2 -2" /> <path d="M22 8s-1.14 -2 -3 -2c-1.406 0 -3 2 -3 2s1.14 2 3 2s3 -2 3 -2z" /> <path d="M16 2s-2 1.14 -2 3s2 3 2 3s2 -1.577 2 -3c0 -1.86 -2 -3 -2 -3z" /></symbol><symbol id="cab-i-brain" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M15.5 13a3.5 3.5 0 0 0 -3.5 3.5v1a3.5 3.5 0 0 0 7 0v-1.8" /> <path d="M8.5 13a3.5 3.5 0 0 1 3.5 3.5v1a3.5 3.5 0 0 1 -7 0v-1.8" /> <path d="M17.5 16a3.5 3.5 0 0 0 0 -7h-.5" /> <path d="M19 9.3v-2.8a3.5 3.5 0 0 0 -7 0" /> <path d="M6.5 16a3.5 3.5 0 0 1 0 -7h.5" /> <path d="M5 9.3v-2.8a3.5 3.5 0 0 1 7 0v10" /></symbol><symbol id="cab-i-tree" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 13l-2 -2" /> <path d="M12 12l2 -2" /> <path d="M12 21v-13" /> <path d="M9.824 16a3 3 0 0 1 -2.743 -3.69a3 3 0 0 1 .304 -4.833a3 3 0 0 1 4.615 -3.707a3 3 0 0 1 4.614 3.707a3 3 0 0 1 .305 4.833a3 3 0 0 1 -2.919 3.695h-4z" /></symbol><symbol id="cab-i-hospital" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 5a2 2 0 0 1 2 -2h14a2 2 0 0 1 2 2v14a2 2 0 0 1 -2 2h-14a2 2 0 0 1 -2 -2v-14z" /> <path d="M10 16v-8" /> <path d="M14 16v-8" /> <path d="M10 12h4" /></symbol><symbol id="cab-i-cash" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M7 15h-3a1 1 0 0 1 -1 -1v-8a1 1 0 0 1 1 -1h12a1 1 0 0 1 1 1v3" /> <path d="M7 9m0 1a1 1 0 0 1 1 -1h12a1 1 0 0 1 1 1v8a1 1 0 0 1 -1 1h-12a1 1 0 0 1 -1 -1z" /> <path d="M12 14a2 2 0 1 0 4 0a2 2 0 0 0 -4 0" /></symbol><symbol id="cab-i-receipt" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M5 21v-16a2 2 0 0 1 2 -2h10a2 2 0 0 1 2 2v16l-3 -2l-2 2l-2 -2l-2 2l-2 -2l-3 2m4 -14h6m-6 4h6m-2 4h2" /></symbol><symbol id="cab-i-headset" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M4 14v-3a8 8 0 1 1 16 0v3" /> <path d="M18 19c0 1.657 -2.686 3 -6 3" /> <path d="M4 14a2 2 0 0 1 2 -2h1a2 2 0 0 1 2 2v3a2 2 0 0 1 -2 2h-1a2 2 0 0 1 -2 -2v-3z" /> <path d="M15 14a2 2 0 0 1 2 -2h1a2 2 0 0 1 2 2v3a2 2 0 0 1 -2 2h-1a2 2 0 0 1 -2 -2v-3z" /></symbol><symbol id="cab-i-moon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 3c.132 0 .263 0 .393 0a7.5 7.5 0 0 0 7.92 12.446a9 9 0 1 1 -8.313 -12.454z" /></symbol><symbol id="cab-i-sun" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 12m-4 0a4 4 0 1 0 8 0a4 4 0 1 0 -8 0" /> <path d="M3 12h1m8 -9v1m8 8h1m-9 8v1m-6.4 -15.4l.7 .7m12.1 -.7l-.7 .7m0 11.4l.7 .7m-12.1 -.7l-.7 .7" /></symbol><symbol id="cab-i-database" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 6m-8 0a8 3 0 1 0 16 0a8 3 0 1 0 -16 0" /> <path d="M4 6v6a8 3 0 0 0 16 0v-6" /> <path d="M4 12v6a8 3 0 0 0 16 0v-6" /></symbol><symbol id="cab-i-device-floppy" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M6 4h10l4 4v10a2 2 0 0 1 -2 2h-12a2 2 0 0 1 -2 -2v-12a2 2 0 0 1 2 -2" /> <path d="M12 14m-2 0a2 2 0 1 0 4 0a2 2 0 1 0 -4 0" /> <path d="M14 4l0 4l-6 0l0 -4" /></symbol><symbol id="cab-i-folder-open" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M5 19l2.757 -7.351a1 1 0 0 1 .936 -.649h12.307a1 1 0 0 1 .986 1.164l-.996 5.211a2 2 0 0 1 -1.964 1.625h-14.026a2 2 0 0 1 -2 -2v-11a2 2 0 0 1 2 -2h4l3 3h7a2 2 0 0 1 2 2v2" /></symbol><symbol id="cab-i-lock" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M5 13a2 2 0 0 1 2 -2h10a2 2 0 0 1 2 2v6a2 2 0 0 1 -2 2h-10a2 2 0 0 1 -2 -2v-6z" /> <path d="M11 16a1 1 0 1 0 2 0a1 1 0 0 0 -2 0" /> <path d="M8 11v-4a4 4 0 1 1 8 0v4" /></symbol><symbol id="cab-i-trash" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M4 7l16 0" /> <path d="M10 11l0 6" /> <path d="M14 11l0 6" /> <path d="M5 7l1 12a2 2 0 0 0 2 2h8a2 2 0 0 0 2 -2l1 -12" /> <path d="M9 7v-3a1 1 0 0 1 1 -1h4a1 1 0 0 1 1 1v3" /></symbol><symbol id="cab-i-plus" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 5l0 14" /> <path d="M5 12l14 0" /></symbol><symbol id="cab-i-search" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M10 10m-7 0a7 7 0 1 0 14 0a7 7 0 1 0 -14 0" /> <path d="M21 21l-6 -6" /></symbol><symbol id="cab-i-clipboard-list" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M9 5h-2a2 2 0 0 0 -2 2v12a2 2 0 0 0 2 2h10a2 2 0 0 0 2 -2v-12a2 2 0 0 0 -2 -2h-2" /> <path d="M9 3m0 2a2 2 0 0 1 2 -2h2a2 2 0 0 1 2 2v0a2 2 0 0 1 -2 2h-2a2 2 0 0 1 -2 -2z" /> <path d="M9 12l.01 0" /> <path d="M13 12l2 0" /> <path d="M9 16l.01 0" /> <path d="M13 16l2 0" /></symbol><symbol id="cab-i-circle-check" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 12m-9 0a9 9 0 1 0 18 0a9 9 0 1 0 -18 0" /> <path d="M9 12l2 2l4 -4" /></symbol><symbol id="cab-i-circle-x" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 12m-9 0a9 9 0 1 0 18 0a9 9 0 1 0 -18 0" /> <path d="M10 10l4 4m0 -4l-4 4" /></symbol><symbol id="cab-i-alert-triangle" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 9v4" /> <path d="M10.363 3.591l-8.106 13.534a1.914 1.914 0 0 0 1.636 2.871h16.214a1.914 1.914 0 0 0 1.636 -2.87l-8.106 -13.536a1.914 1.914 0 0 0 -3.274 0z" /> <path d="M12 16h.01" /></symbol><symbol id="cab-i-chart-bar" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 13a1 1 0 0 1 1 -1h4a1 1 0 0 1 1 1v6a1 1 0 0 1 -1 1h-4a1 1 0 0 1 -1 -1z" /> <path d="M15 9a1 1 0 0 1 1 -1h4a1 1 0 0 1 1 1v10a1 1 0 0 1 -1 1h-4a1 1 0 0 1 -1 -1z" /> <path d="M9 5a1 1 0 0 1 1 -1h4a1 1 0 0 1 1 1v14a1 1 0 0 1 -1 1h-4a1 1 0 0 1 -1 -1z" /> <path d="M4 20h14" /></symbol><symbol id="cab-i-baby-bottle" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M5 10h14" /> <path d="M12 2v2" /> <path d="M12 4a5 5 0 0 1 5 5v11a2 2 0 0 1 -2 2h-6a2 2 0 0 1 -2 -2v-11a5 5 0 0 1 5 -5z" /></symbol><symbol id="cab-i-phone" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M5 4h4l2 5l-2.5 1.5a11 11 0 0 0 5 5l1.5 -2.5l5 2v4a2 2 0 0 1 -2 2a16 16 0 0 1 -15 -15a2 2 0 0 1 2 -2" /></symbol><symbol id="cab-i-shield" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 3a12 12 0 0 0 8.5 3a12 12 0 0 1 -8.5 15a12 12 0 0 1 -8.5 -15a12 12 0 0 0 8.5 -3" /></symbol><symbol id="cab-i-briefcase" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 7m0 2a2 2 0 0 1 2 -2h14a2 2 0 0 1 2 2v9a2 2 0 0 1 -2 2h-14a2 2 0 0 1 -2 -2z" /> <path d="M8 7v-2a2 2 0 0 1 2 -2h4a2 2 0 0 1 2 2v2" /> <path d="M12 12l0 .01" /> <path d="M3 13a20 20 0 0 0 18 0" /></symbol><symbol id="cab-i-message-circle" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 20l1.3 -3.9c-2.324 -3.437 -1.426 -7.872 2.1 -10.374c3.526 -2.501 8.59 -2.296 11.845 .48c3.255 2.777 3.695 7.266 1.029 10.501c-2.666 3.235 -7.615 4.215 -11.574 2.293l-4.7 1" /></symbol><symbol id="cab-i-note" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M13 20l7 -7" /> <path d="M13 20v-6a1 1 0 0 1 1 -1h6v-7a2 2 0 0 0 -2 -2h-12a2 2 0 0 0 -2 2v12a2 2 0 0 0 2 2h7" /></symbol><symbol id="cab-i-printer" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M17 17h2a2 2 0 0 0 2 -2v-4a2 2 0 0 0 -2 -2h-14a2 2 0 0 0 -2 2v4a2 2 0 0 0 2 2h2" /> <path d="M17 9v-4a2 2 0 0 0 -2 -2h-6a2 2 0 0 0 -2 2v4" /> <path d="M7 13m0 2a2 2 0 0 1 2 -2h6a2 2 0 0 1 2 2v4a2 2 0 0 1 -2 2h-6a2 2 0 0 1 -2 -2z" /></symbol><symbol id="cab-i-refresh" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20 11a8.1 8.1 0 0 0 -15.5 -2m-.5 -4v4h4" /> <path d="M4 13a8.1 8.1 0 0 0 15.5 2m.5 4v-4h-4" /></symbol><symbol id="cab-i-pill" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M4.5 12.5l8 -8a4.94 4.94 0 0 1 7 7l-8 8a4.94 4.94 0 0 1 -7 -7" /> <path d="M8.5 8.5l7 7" /></symbol><symbol id="cab-i-user" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M8 7a4 4 0 1 0 8 0a4 4 0 0 0 -8 0" /> <path d="M6 21v-2a4 4 0 0 1 4 -4h4a4 4 0 0 1 4 4v2" /></symbol><symbol id="cab-i-clock" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 12a9 9 0 1 0 18 0a9 9 0 0 0 -18 0" /> <path d="M12 7v5l3 3" /></symbol><symbol id="cab-i-thermometer" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M19 5a2.828 2.828 0 0 1 0 4l-8 8h-4v-4l8 -8a2.828 2.828 0 0 1 4 0z" /> <path d="M16 7l-1.5 -1.5" /> <path d="M13 10l-1.5 -1.5" /> <path d="M10 13l-1.5 -1.5" /> <path d="M7 17l-3 3" /></symbol><symbol id="cab-i-check" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12l5 5l10 -10" /></symbol><symbol id="cab-i-x" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M18 6l-12 12" /> <path d="M6 6l12 12" /></symbol><symbol id="cab-i-arrow-right" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12l14 0" /> <path d="M13 18l6 -6" /> <path d="M13 6l6 6" /></symbol><symbol id="cab-i-palette" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 21a9 9 0 0 1 0 -18c4.97 0 9 3.582 9 8c0 1.06 -.474 2.078 -1.318 2.828c-.844 .75 -1.989 1.172 -3.182 1.172h-2.5a2 2 0 0 0 -1 3.75a1.3 1.3 0 0 1 -1 2.25" /> <path d="M8.5 10.5m-1 0a1 1 0 1 0 2 0a1 1 0 1 0 -2 0" /> <path d="M12.5 7.5m-1 0a1 1 0 1 0 2 0a1 1 0 1 0 -2 0" /> <path d="M16.5 10.5m-1 0a1 1 0 1 0 2 0a1 1 0 1 0 -2 0" /></symbol><symbol id="cab-i-hexagon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M19.875 6.27a2.225 2.225 0 0 1 1.125 1.948v7.284c0 .809 -.443 1.555 -1.158 1.948l-6.75 4.27a2.269 2.269 0 0 1 -2.184 0l-6.75 -4.27a2.225 2.225 0 0 1 -1.158 -1.948v-7.285c0 -.809 .443 -1.554 1.158 -1.947l6.75 -3.98a2.33 2.33 0 0 1 2.25 0l6.75 3.98h-.033z" /></symbol><symbol id="cab-i-tag" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M7.5 7.5m-1 0a1 1 0 1 0 2 0a1 1 0 1 0 -2 0" /> <path d="M3 6v5.172a2 2 0 0 0 .586 1.414l7.71 7.71a2.41 2.41 0 0 0 3.408 0l5.592 -5.592a2.41 2.41 0 0 0 0 -3.408l-7.71 -7.71a2 2 0 0 0 -1.414 -.586h-5.172a3 3 0 0 0 -3 3z" /></symbol><symbol id="cab-i-circle" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 12m-9 0a9 9 0 1 0 18 0a9 9 0 1 0 -18 0" /></symbol></defs></svg>';
  function iconSvg(name, cls) {
    return '<svg class="cab-ic' + (cls ? ' ' + cls : '') + '" aria-hidden="true" focusable="false"><use href="#cab-i-' + name + '"></use></svg>';
  }

  /* ───────────────────────── Application de l’aspect ───────────────────────── */
  function apply(id, animate) {
    if (IDS.indexOf(id) < 0) id = 'plat-chaleureux';
    if (animate) document.documentElement.classList.add('cab-aspect-anim');
    document.documentElement.setAttribute('data-aspect', id);
    current = id;
    var btns = document.querySelectorAll('.cab-asp-settings button');
    for (var i = 0; i < btns.length; i++) btns[i].classList.toggle('sel', btns[i].getAttribute('data-aspect-choice') === id);
  }
  function choose(id) { apply(id, true); store(KEY, id); }
  apply(current, false);

  /* ───────────────────────── Écran de choix ───────────────────────── */
  var overlay = null, previous = null, selected = current, firstLaunch = false;
  function mini(id) {
    return '<span class="cab-mini" data-a="' + id + '" aria-hidden="true">' +
      '<span class="cab-mini-top"><i></i><i></i><i></i><b></b><s></s></span>' +
      '<span class="cab-mini-body"><span class="cab-mini-side"><i class="on"></i><i></i><i></i><i></i></span>' +
      '<span class="cab-mini-main"><b></b><span class="cab-mini-row"><i></i><i></i><i></i></span><u></u><u class="short"></u><span class="cab-mini-pill"></span></span></span></span>';
  }
  function openChooser(isFirst) {
    if (overlay) return;
    firstLaunch = !!isFirst;
    previous = current;
    selected = IDS.indexOf(store(KEY)) >= 0 ? store(KEY) : 'plat-chaleureux';
    apply(selected, false);
    overlay = document.createElement('div');
    overlay.id = 'cabAspectOverlay';
    var cards = ASPECTS.map(function (a) {
      return '<button type="button" class="cab-asp-card' + (a.id === selected ? ' sel' : '') + '" data-aspect-card="' + a.id + '" aria-pressed="' + (a.id === selected) + '">' +
        (a.reco ? '<span class="cab-asp-reco">RECOMMANDÉ</span>' : '') +
        '<span class="cab-asp-check">' + iconSvg('check') + '</span>' + mini(a.id) +
        '<span class="cab-asp-name">' + a.nom + '</span><span class="cab-asp-desc">' + a.desc + '</span></button>';
    }).join('');
    overlay.innerHTML =
      '<div id="cabAspectPanel" role="dialog" aria-modal="true" aria-labelledby="cabAspectTitle">' +
      '<div class="cab-asp-head"><div><h2 id="cabAspectTitle">Choisissez l’aspect de l’interface</h2>' +
      '<p>Survolez ou touchez un aspect pour le voir en direct derrière cet écran, puis validez. ' +
      'Vous pourrez en changer à tout moment dans <b>Données</b> ou avec le bouton palette de l’en-tête. ' +
      'Le mode sombre reste disponible avec chaque aspect.</p></div>' +
      '<button type="button" class="cab-asp-dark" id="cabAspectDark">' + iconSvg('moon') + '<span>Mode sombre</span></button></div>' +
      '<div class="cab-asp-grid">' + cards + '</div>' +
      '<div class="cab-asp-foot"><span class="cab-asp-note">Le choix est mémorisé sur ce poste uniquement. ' +
      'Il ne change ni les fonctions, ni les données, ni ce que voit la secrétaire.</span>' +
      '<span class="cab-asp-actions">' +
      (firstLaunch ? '' : '<button type="button" class="cab-asp-cancel" id="cabAspectCancel">Annuler</button>') +
      '<button type="button" class="cab-asp-validate" id="cabAspectValidate">Valider cet aspect</button></span></div></div>';
    document.body.appendChild(overlay);
    var cardEls = overlay.querySelectorAll('[data-aspect-card]');
    function select(id, previewOnly) {
      if (!previewOnly) selected = id;
      apply(id, true);
      for (var i = 0; i < cardEls.length; i++) {
        var on = cardEls[i].getAttribute('data-aspect-card') === selected;
        cardEls[i].classList.toggle('sel', on);
        cardEls[i].setAttribute('aria-pressed', on ? 'true' : 'false');
      }
    }
    for (var i = 0; i < cardEls.length; i++) (function (el) {
      var id = el.getAttribute('data-aspect-card');
      el.addEventListener('mouseenter', function () { select(id, true); });
      el.addEventListener('focus', function () { select(id, true); });
      el.addEventListener('click', function () { select(id, false); });
    })(cardEls[i]);
    overlay.querySelector('.cab-asp-grid').addEventListener('mouseleave', function () { apply(selected, true); });
    overlay.querySelector('#cabAspectDark').addEventListener('click', function () {
      if (typeof window.toggleDarkMode === 'function') window.toggleDarkMode();
      else document.documentElement.classList.toggle('dark');
      syncDarkBtn();
    });
    function syncDarkBtn() {
      var dark = document.documentElement.classList.contains('dark');
      var b = overlay && overlay.querySelector('#cabAspectDark');
      if (b) b.innerHTML = iconSvg(dark ? 'sun' : 'moon') + '<span>' + (dark ? 'Mode clair' : 'Mode sombre') + '</span>';
    }
    syncDarkBtn();
    var cancel = overlay.querySelector('#cabAspectCancel');
    if (cancel) cancel.addEventListener('click', function () { apply(previous, true); closeChooser(); });
    overlay.querySelector('#cabAspectValidate').addEventListener('click', function () {
      choose(selected); closeChooser();
      if (typeof window.showToast === 'function') {
        var a = ASPECTS.filter(function (x) { return x.id === selected; })[0];
        try { window.showToast('Aspect appliqué : ' + (a ? a.nom : selected)); } catch (e) {}
      }
    });
    overlay.addEventListener('keydown', function (e) {
      if (e.key === 'Escape' && !firstLaunch) { apply(previous, true); closeChooser(); }
    });
    var sel = overlay.querySelector('.cab-asp-card.sel');
    if (sel) sel.focus({ preventScroll: true });
  }
  function closeChooser() { if (overlay) { overlay.remove(); overlay = null; } }

  /* ───────────────────────── Accès réglages ───────────────────────── */
  function injectHeaderButtons() {
    var dark = document.getElementById('darkToggleBtn');
    if (dark && !document.getElementById('cabAspectBtn')) {
      var b = document.createElement('button');
      b.type = 'button'; b.id = 'cabAspectBtn'; b.className = dark.className;
      b.setAttribute('style', dark.getAttribute('style') || '');
      b.title = 'Aspect de l’interface'; b.setAttribute('aria-label', 'Aspect de l’interface');
      b.innerHTML = iconSvg('palette');
      b.addEventListener('click', function () { openChooser(false); });
      dark.parentNode.insertBefore(b, dark.nextSibling);
    }
    var darkM = document.getElementById('darkToggleMobile');
    if (darkM && !document.getElementById('cabAspectBtnM')) {
      var bm = document.createElement('button');
      bm.type = 'button'; bm.id = 'cabAspectBtnM'; bm.className = darkM.className;
      bm.title = 'Aspect de l’interface'; bm.setAttribute('aria-label', 'Aspect de l’interface');
      bm.innerHTML = iconSvg('palette');
      bm.addEventListener('click', function () { openChooser(false); });
      darkM.parentNode.insertBefore(bm, darkM.nextSibling);
    }
  }
  function injectSettings() {
    var box = document.querySelector('#dataToolsModal .cp-box');
    if (!box || document.getElementById('cabAspectSettings')) return !!box;
    var sec = document.createElement('div');
    sec.id = 'cabAspectSettings';
    sec.innerHTML = '<hr class="cp-sep"><h2 style="font-size:19px">' + iconSvg('palette') + ' Aspect de l’interface</h2>' +
      '<p>Choisissez l’aspect de ce poste. Le mode sombre se combine avec chaque aspect.</p>' +
      '<div class="cab-asp-settings">' + ASPECTS.map(function (a) {
        return '<button type="button" data-aspect-choice="' + a.id + '"' + (a.id === current ? ' class="sel"' : '') + '>' +
          a.nom + (a.reco ? ' · recommandé' : '') + '</button>';
      }).join('') + '</div>' +
      '<button type="button" class="cp-btn alt" id="cabAspectReopen" style="width:100%">Revoir l’écran de choix avec aperçus</button>';
    box.appendChild(sec);
    var btns = sec.querySelectorAll('[data-aspect-choice]');
    for (var i = 0; i < btns.length; i++) (function (el) {
      el.addEventListener('click', function () { choose(el.getAttribute('data-aspect-choice')); });
    })(btns[i]);
    sec.querySelector('#cabAspectReopen').addEventListener('click', function () {
      if (typeof window.closeDataTools === 'function') window.closeDataTools();
      openChooser(false);
    });
    return true;
  }

  /* ───────────────────────── Remplacement des emojis d’interface ─────────────────────────
     Prudent : uniquement dans les boutons, la navigation, l’en-tête, les
     titres de cartes/sections et les toasts. Jamais dans les champs de
     saisie, les zones éditables, les options de listes, ni les textes
     cliniques saisis (données patients inchangées, affichage seul). */
  var EMOJI = {
    '👩‍💼': 'headset', '👨‍⚕️': 'stethoscope', '👩‍⚕️': 'stethoscope', '🏷️': 'tag', '🏷': 'tag', '👶': 'baby-carriage', '🍼': 'baby-bottle', '📅': 'calendar-event',
    '🗓️': 'calendar-event', '🗓': 'calendar-event', '🔔': 'bell', '🩸': 'droplet',
    '📈': 'chart-line', '📊': 'chart-bar', '🩺': 'stethoscope', '❤️': 'activity-heartbeat',
    '❤': 'activity-heartbeat', '💉': 'vaccine', '🥕': 'carrot', '🧠': 'brain',
    '🌳': 'tree', '🏥': 'hospital', '💰': 'cash', '🧾': 'receipt', '🌙': 'moon',
    '☀️': 'sun', '☀': 'sun', '🗄️': 'database', '🗄': 'database', '💾': 'device-floppy',
    '📂': 'folder-open', '📁': 'folder-open', '🔐': 'lock', '🔒': 'lock', '🗑️': 'trash',
    '🗑': 'trash', '➕': 'plus', '🔍': 'search', '📋': 'clipboard-list', '✅': 'circle-check',
    '❌': 'circle-x', '⚠️': 'alert-triangle', '⚠': 'alert-triangle', '🚨': 'alert-triangle',
    '📞': 'phone', '🛡️': 'shield', '🛡': 'shield', '💼': 'briefcase', '💬': 'message-circle',
    '📝': 'note', '🖨️': 'printer', '🖨': 'printer', '🔄': 'refresh',
    '💊': 'pill', '👤': 'user', '⏰': 'clock', '🌡️': 'thermometer', '🌡': 'thermometer', '📄': 'note', '💳': 'cash', '✓': 'check', '✔️': 'check',
    '✕': 'x', '→': 'arrow-right', '⬡': 'hexagon'
  };
  var EMOJI_COLOR = {'🔴':'#dc2626','🟡':'#d97706','🟠':'#ea580c','🔵':'#2563eb','🟢':'#16a34a'};
  Object.keys(EMOJI_COLOR).forEach(function(k){ EMOJI[k]='circle'; });
  var KEYS = Object.keys(EMOJI).sort(function (a, b) { return b.length - a.length; });
  var RE = new RegExp('(' + KEYS.map(function (k) { return k.replace(/[.*+?^${}()|[\]\\]/g, '\\$&'); }).join('|') + ')', 'g');
  var ALLOWED = 'button,label.btn,label.cp-btn,.nav-btn,.card-title,.page-header h1,header,#dataToolsModal h2,.modal h2,.modal h3,.toast,[role="status"],a.btn,.login-role-btn,.stat-label,.nav-section-title,.empty-state .icon';
  var FORBIDDEN = 'input,textarea,select,option,script,style,[contenteditable="true"],#cabAspectOverlay,#cabAspectSettings';
  var replaced = 0;
  function allowedNode(node) {
    var el = node.parentElement;
    if (!el || el.closest(FORBIDDEN)) return false;
    return !!el.closest(ALLOWED);
  }
  function replaceIn(root) {
    if (!root || root.nodeType !== 1) return;
    if (root.id === 'cabAspectOverlay' || (root.closest && root.closest('#cabAspectOverlay'))) return;
    var walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT, null);
    var nodes = [], n;
    while ((n = walker.nextNode())) { if (RE.test(n.nodeValue)) { RE.lastIndex = 0; if (allowedNode(n)) nodes.push(n); } RE.lastIndex = 0; }
    nodes.forEach(function (node) {
      var parts = node.nodeValue.split(RE);
      if (parts.length < 2) return;
      var frag = document.createDocumentFragment();
      parts.forEach(function (part) {
        if (EMOJI[part]) {
          var span = document.createElement('span');
          span.innerHTML = iconSvg(EMOJI[part]); if (EMOJI_COLOR[part]) span.firstChild.style.color = EMOJI_COLOR[part];
          frag.appendChild(span.firstChild);
          replaced++;
        } else if (part) frag.appendChild(document.createTextNode(part));
      });
      node.parentNode.replaceChild(frag, node);
    });
  }
  var pending = [], timer = null;
  function schedule(node) {
    if (node && node.nodeType === 1) pending.push(node);
    if (timer) return;
    timer = setTimeout(function () {
      timer = null;
      var list = pending; pending = [];
      list.forEach(function (el) { if (document.contains(el)) replaceIn(el); });
      injectHeaderButtons(); injectSettings();
    }, 120);
  }

  /* ───────────────────────── Démarrage ───────────────────────── */
  function init() {
    if (!document.body) return;
    document.body.insertBefore(sprite, document.body.firstChild);
    injectHeaderButtons();
    injectSettings();
    replaceIn(document.body);
    if (window.MutationObserver) {
      new MutationObserver(function (muts) {
        for (var i = 0; i < muts.length; i++) {
          var added = muts[i].addedNodes;
          for (var j = 0; j < added.length; j++) {
            var nd = added[j];
            if (nd.nodeType === 1 && nd.id !== 'cabAspectOverlay' && !(nd.classList && nd.classList.contains('cab-ic'))) schedule(nd);
            else if (nd.nodeType === 3 && nd.parentElement) schedule(nd.parentElement);
          }
        }
      }).observe(document.body, { childList: true, subtree: true });
    }
    if (IDS.indexOf(saved) < 0) setTimeout(function () { openChooser(true); }, 450);
  }
  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', init);
  else init();

  window.cabinetAspect = {
    open: function () { openChooser(false); },
    set: choose,
    get: function () { return current; },
    iconsReplaced: function () { return replaced; }
  };
  window.__cabinetAspect = true;
})();
