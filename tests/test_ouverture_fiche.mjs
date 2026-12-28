// Régression 1.5.3/1.5.4 — ouverture de fiche depuis tous les chemins, fiches
// anciennes importées malformées incluses. Reproduit « quand j'appuie
// sur une fiche ça ne s'ouvre pas toujours » (après le correctif 1.5.2
// des identifiants numériques).
import { spawn } from 'node:child_process';
import { mkdtempSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
const sleep = ms => new Promise(r => setTimeout(r, ms));
const fails = [];
const check = (n, c, extra='') => { console.log((c?'OK   ':'FAIL ')+n+(extra?' — '+extra:'')); if(!c) fails.push(n); };

const dataDir = mkdtempSync(join(tmpdir(), 'cabinet-fiche-'));
const server = spawn(process.env.HOME+'/workspace/cabinet-pediatrie-multiposte/cabinet-pediatrie-linux',
  ['-no-open'], { env: {...process.env, CABINET_DATA_DIR: dataDir}, stdio: 'ignore' });
for (let i=0;i<50;i++){ try{ await fetch('http://127.0.0.1:8765/'); break; }catch{ await sleep(200);} }

async function browser(port, profile) {
  const chrome = spawn(process.env.HOME+'/.cache/ms-playwright/chromium-1260/chrome-linux64/chrome',
    ['--headless=new','--no-sandbox','--disable-gpu','--window-size=1280,860','--remote-debugging-port='+port,
     '--user-data-dir='+profile,'about:blank'], {stdio:'ignore'});
  let targets;
  for (let i=0;i<50;i++){ try{ targets = await (await fetch(`http://127.0.0.1:${port}/json`)).json(); break; }catch{ await sleep(200);} }
  const ws = new WebSocket(targets.find(t=>t.type==='page').webSocketDebuggerUrl);
  await new Promise(r=>ws.onopen=r);
  let id=0; const pending=new Map(); const exc=[];
  ws.onmessage=e=>{ const m=JSON.parse(e.data);
    if (m.id&&pending.has(m.id)){ pending.get(m.id)(m); pending.delete(m.id); }
    else if (m.method==='Runtime.exceptionThrown') exc.push(m.params.exceptionDetails.exception?.description||'exc'); };
  const send=(method,params={})=>new Promise(res=>{ const i=++id; pending.set(i,res); ws.send(JSON.stringify({id:i,method,params})); });
  await send('Runtime.enable'); await send('Page.enable');
  const ev=async x=>{ const r=await send('Runtime.evaluate',{expression:x,awaitPromise:true,returnByValue:true});
    if (r.result?.exceptionDetails) return 'EXC '+(r.result.exceptionDetails.exception?.description||'').slice(0,200);
    return r.result?.result?.value; };
  return { chrome, send, ev, exc };
}

const med = await browser(9351, mkdtempSync(join(tmpdir(), 'cp-fiche-med-')));
try {
  await med.send('Page.navigate',{url:'http://127.0.0.1:8765/'});
  await sleep(3500);
  await med.ev(`(()=>{const b=[...document.querySelectorAll('button')].find(x=>x.textContent.includes('Valider cet aspect')); b?.click(); return !!b;})()`);
  await sleep(600);
  await med.ev(`(()=>{document.getElementById('loginPassword').value='0000';
    [...document.querySelectorAll('button')].find(x=>x.textContent.includes('Se connecter'))?.click(); return 1;})()`);
  await sleep(2000);
  console.log('INFO exceptions après login :', med.exc.length, med.exc.join(' | ') || 'aucune');

  // Fiches de test : complète, anciennes importées malformées, id spécial.
  console.log('INFO amorçage :', await med.ev(`(()=>{
    const today = new Date(); const dd = String(today.getDate()).padStart(2,'0')+'/'+String(today.getMonth()+1).padStart(2,'0')+'/'+today.getFullYear();
    patients = [
      {id:'ok-1',num:'0001',nom:'COMPLET',prenom:'Yasmine',ddn:'15/03/2024',sexe:'F',suivi:[{date:dd,motif:'Contrôle'}],codes:[],vaccins:{}},
      {id:12345,num:'0002',nom:'ANCIEN',prenom:'Karim',ddn:'01/06/2023'},
      {id:'old-3',num:3,nom:'SANSUIVI',prenom:'Lina',ddn:'2022-01-10',suivi:null,codes:'Asthme',vaccins:[],fratrie:'x'},
      {id:"a'b",num:'0004',nom:"BEN'ALI",prenom:'Sami',ddn:'02/02/2021',suivi:[null,{date:dd,motif:'Visite'}],codes:[],vaccins:{}},
      {id:'old-5',num:'0005',nom:'VIDE',prenom:'',ddn:'',suivi:'aucune',codes:null,vaccins:null},
      // 1.5.4 : consultation à date numérique/motif objet (graphique de croissance)
      {id:'old-6',num:'0006',nom:'CHAMPSBIZARRES',prenom:42,ddn:20200101,tel:12345678,cnam:{x:1},suivi:[{date:20261228,motif:{m:1},examen:['x'],traitement:42,poids:'abc'}],codes:[123,null],vaccins:{bcg:'oui',dtp:[1,2]},fratrie:[null,'x',{nom:'A'}]},
      {id:'old-7',num:'0007',nom:'DATEISO',prenom:'Nour',ddn:'2024-02-29',suivi:[{date:'2026-12-28',motif:'ISO'}],codes:[],vaccins:{}},
    ];
    patients.forEach(p=>{ if(p.id!=null) p.id=String(p.id); });
    savePatients(); renderPatientList(patients); updateDashboard();
    return patients.length; })()`));
  await sleep(800);

  const ficheVisible = () => med.ev(`document.getElementById('panel-fiche-patient').classList.contains('active')`);
  const backToList = async () => { await med.ev(`showPanel('patients', null); renderPatientList(patients); 1`); await sleep(300); };

  // 1) Liste patients : clic réel sur chaque carte
  for (const nom of ['COMPLET','ANCIEN','SANSUIVI',"BEN'ALI",'VIDE','CHAMPSBIZARRES','DATEISO']) {
    await backToList();
    const before = med.exc.length;
    const clicked = await med.ev(`(()=>{const c=[...document.querySelectorAll('#patientList .patient-card')]
      .find(x=>x.textContent.includes(${JSON.stringify(nom)})); if(!c) return 'absente'; c.click(); return 'cliquée';})()`);
    await sleep(500);
    check('liste → fiche '+nom, clicked==='cliquée' && await ficheVisible()===true,
      'clic='+clicked+' exc='+(med.exc.slice(before).join(' | ')||'aucune'));
  }

  // 2) Recherche globale puis clic
  await med.ev(`searchPatients('ancien'); 1`); await sleep(400);
  await med.ev(`document.querySelector('#patientList .patient-card')?.click(); 1`); await sleep(500);
  check('recherche → fiche ANCIEN', await ficheVisible()===true);

  // 3) Tableau de bord : derniers patients + consultations du jour
  await med.ev(`showPanel('dashboard', null); updateDashboard(); 1`); await sleep(600);
  const recentClicked = await med.ev(`(()=>{const c=document.querySelector('#recentPatients .patient-card'); if(!c) return 'absente'; c.click(); return 'cliquée';})()`);
  await sleep(500);
  check('dashboard récents → fiche', recentClicked==='cliquée' && await ficheVisible()===true, String(recentClicked));
  await med.ev(`showPanel('dashboard', null); updateDashboard(); 1`); await sleep(600);
  const consultClicked = await med.ev(`(()=>{const c=document.querySelector('#dashConsultList .dash-consult-item'); if(!c) return 'absente'; c.click(); return 'cliquée';})()`);
  await sleep(500);
  check('dashboard consultations du jour → fiche', consultClicked==='cliquée' && await ficheVisible()===true, String(consultClicked));

  // 4) Clic absorbé ? élément au-dessus des cartes (badge, toast, overlay)
  await backToList();
  const cover = await med.ev(`(()=>{const cards=[...document.querySelectorAll('#patientList .patient-card')];
    return cards.map(c=>{const r=c.getBoundingClientRect();
      const el=document.elementFromPoint(r.left+r.width/2, Math.min(r.top+r.height/2, innerHeight-5));
      return el ? (el===c||c.contains(el) ? 'libre' : el.id||el.className||el.tagName) : 'hors écran';}).join(',');})()`);
  console.log('INFO couverture cartes liste :', cover);

  // 5) Chaque aspect visuel : la fiche s'ouvre toujours
  for (const asp of ['plat-chaleureux','glass','plat','chaleureux']) {
    await med.ev(`document.documentElement.setAttribute('data-aspect','${asp}'); 1`);
    await backToList();
    await med.ev(`[...document.querySelectorAll('#patientList .patient-card')]
      .find(x=>x.textContent.includes('ANCIEN'))?.click(); 1`);
    await sleep(400);
    check('aspect '+asp+' → fiche', await ficheVisible()===true);
  }

  // 6) Secrétariat du médecin + poste secrétaire : message clair, pas de silence
  await med.ev(`showPanel('secretariat', null); initSecretariatPanel(); docSecSearch('ancien'); 1`);
  await sleep(500);
  const docSec = await med.ev(`document.getElementById('docSecResult').innerText`);
  check('secrétariat médecin : recherche ANCIEN sans plantage',
    typeof docSec==='string' && docSec.includes('ANCIEN'), String(docSec).slice(0,80));
  await med.ev(`secSearch('ancien'); 1`); await sleep(400);
  await med.ev(`document.querySelector('#secResult .sec-card')?.click(); 1`); await sleep(400);
  const toast = await med.ev(`document.getElementById('toast').textContent`);
  check('carte secrétaire : message administratif affiché',
    typeof toast==='string' && toast.includes('poste du médecin'), String(toast).slice(0,80));

  // 7) Diagnostic copiable présent si échec
  const diag = await med.ev(`typeof window.cpDiagFiche === 'function' ? window.cpDiagFiche() : 'absent'`);
  check('diagnostic fiche copiable présent', typeof diag==='string' && diag.length>10, String(diag).slice(0,120));

  console.log('EXCEPTIONS:', med.exc.length ? med.exc.join(' | ') : 'aucune');
} finally {
  med.chrome.kill(); server.kill();
}
console.log(fails.length ? `\n${fails.length} ÉCHEC(S) : ${fails.join(' ; ')}` : '\nTOUT PASSE');
process.exit(fails.length ? 1 : 0);
