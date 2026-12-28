// Régression 1.5.0 — parcours multiposte réel de bout en bout :
// médecin héberge + crée un patient, secrétaire appairée recherche le
// patient SANS recharger la page, crée un patient, médecin le retrouve
// par la recherche. Reproduit le bug « je cherche un patient, ça ne
// marche pas » (copie mémoire figée au démarrage).
import { spawn } from 'node:child_process';
import { mkdtempSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
const sleep = ms => new Promise(r => setTimeout(r, ms));
const fails = [];
const check = (n, c, extra='') => { console.log((c?'OK   ':'FAIL ')+n+(extra?' — '+extra:'')); if(!c) fails.push(n); };

const dataDir = mkdtempSync(join(tmpdir(), 'cabinet-e2e-'));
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

const med = await browser(9341, mkdtempSync(join(tmpdir(), 'cp-e2e-medecin-')));
const sec = await browser(9342, mkdtempSync(join(tmpdir(), 'cp-e2e-secretaire-')));
try {
  // --- Poste médecin : connexion, partage, création patient ---
  await med.send('Page.navigate',{url:'http://127.0.0.1:8765/'});
  await sleep(3500);
  // Écran de choix d'aspect (1.5.0) : valider s'il est présent
  await med.ev(`(()=>{const b=[...document.querySelectorAll('button')].find(x=>x.textContent.includes('Valider cet aspect')); b?.click(); return !!b;})()`);
  await sleep(600);
  await med.ev(`(()=>{document.getElementById('loginPassword').value='0000';
    [...document.querySelectorAll('button')].find(x=>x.textContent.includes('Se connecter'))?.click(); return 1;})()`);
  await sleep(2000);
  await med.ev(`document.getElementById('mpBadge')?.click()`);
  await sleep(1200);
  await med.ev(`document.getElementById('mpStartSharing')?.click()`);
  await sleep(2500);
  const st = await (await fetch('http://127.0.0.1:8765/api/local/status')).json();
  check('partage activé + code appairage', st.sharing && !!st.pairCode, st.pairCode);
  await med.ev(`(()=>{patients.push({id:'e2e-1',num:'E2E1',nom:'ZRIBI',prenom:'Yasmine',ddn:'2024-03-15',tel:'20000000',suivi:[{date:'2026-12-01',motif:'SECRET'}]}); savePatients(); return patients.length;})()`);
  await sleep(2500); // push débouncé 600 ms + réseau
  const foundMed = await med.ev(`(()=>{searchPatients('zribi'); return document.body.innerText.includes('ZRIBI');})()`);
  check('médecin retrouve le patient par recherche', foundMed === true);

  // --- Poste secrétaire : appairage via le panneau, connexion, recherche ---
  await sec.send('Page.navigate',{url:'http://127.0.0.1:8765/'});
  await sleep(3500);
  await sec.ev(`(()=>{const b=[...document.querySelectorAll('button')].find(x=>x.textContent.includes('Valider cet aspect')); b?.click(); return !!b;})()`);
  await sleep(600);
  await sec.ev(`document.getElementById('mpBadge')?.click()`);
  await sleep(1200);
  await sec.ev(`(()=>{document.getElementById('mpAddr').value='127.0.0.1:8765';
    document.getElementById('mpCode').value='${st.pairCode}';
    document.getElementById('mpPw').value='0000';
    document.getElementById('mpConnect').click(); return 1;})()`);
  await sleep(4000); // appairage + login + pull + rechargement prévu par le panneau
  await sec.ev(`(()=>{document.getElementById('roleBtn-secretaire')?.click();
    document.getElementById('loginPassword').value='0000';
    [...document.querySelectorAll('button')].find(x=>x.textContent.includes('Se connecter'))?.click(); return 1;})()`);
  await sleep(2500);
  // Recherche SANS rechargement : le cœur de la régression
  const foundSec = await sec.ev(`(()=>{const i=document.getElementById('secSearchInput');
    i.focus(); i.value='zribi'; secSearch('zribi');
    return document.getElementById('secResult').innerText;})()`);
  check('secrétaire retrouve le patient du médecin (sans recharger)',
    typeof foundSec === 'string' && foundSec.includes('ZRIBI'), String(foundSec).slice(0,120));
  check('secrétaire ne voit pas le médical', !(String(foundSec).includes('SECRET')));

  // --- Secrétaire crée un patient, médecin le retrouve sans recharger ---
  await sec.ev(`(()=>{patients.push({id:'e2e-2',num:'E2E2',nom:'BENALI',prenom:'Karim',ddn:'2023-06-01',tel:'29999999'}); savePatients(); return patients.length;})()`);
  await sleep(6000); // push secrétaire + pull médecin (4 s)
  const foundMed2 = await med.ev(`(()=>{searchPatients('benali'); return document.body.innerText.includes('BENALI');})()`);
  check('médecin retrouve le patient créé par la secrétaire (sans recharger)', foundMed2 === true);

  // --- Modification secrétaire -> médecin ---
  await sec.ev(`(()=>{const p=patients.find(x=>x.id==='e2e-1'); p.tel='21111111'; savePatients(); return p.tel;})()`);
  await sleep(6000);
  const telMed = await med.ev(`patients.find(x=>x.id==='e2e-1')?.tel`);
  check('modification téléphone secrétaire synchronisée chez le médecin', telMed === '21111111', telMed);
  const medSecret = await med.ev(`patients.find(x=>x.id==='e2e-1')?.suivi?.[0]?.motif`);
  check('données médicales préservées chez le médecin', medSecret === 'SECRET', medSecret);

  console.log('DIAG med revs', await med.ev(`localStorage.getItem('mp_revs')`));
  console.log('DIAG sec revs', await sec.ev(`localStorage.getItem('mp_revs')`));
  console.log('DIAG status', JSON.stringify(await (await fetch('http://127.0.0.1:8765/api/local/status')).json()));
  console.log('DIAG sec badge', await sec.ev(`document.getElementById('mpBadge')?.textContent`));
  console.log('DIAG sec queue', await sec.ev(`localStorage.getItem('mp_queue')`));
  console.log('DIAG sec cfg', await sec.ev(`localStorage.getItem('mp_config')?.replace(/deviceToken[^,]*/,'deviceToken:***')`));
  console.log('DIAG med badge', await med.ev(`document.getElementById('mpBadge')?.textContent`));
  console.log('DIAG med patients', await med.ev(`patients.map(p=>p.nom).join(',')`));
  console.log('DIAG sec patients', await sec.ev(`patients.map(p=>p.nom).join(',')`));
  // --- Régression 1.5.2 : clic sur une fiche (liste, recherche, id numérique) ---
  await med.ev(`(()=>{patients.push({id:1735689600000,num:'E2E3',nom:'TRABELSI',prenom:'Nour',ddn:'2022-01-01',sexe:'F',suivi:[],codes:[],vaccins:{}}); savePatients(); return patients.length;})()`);
  await sleep(1500);
  const clickCard = async (page, idx) => {
    const box = await page.ev(`(()=>{const c=document.querySelectorAll('#patientList .patient-card')[${idx}];
      if(!c) return null; c.scrollIntoView(); const r=c.getBoundingClientRect();
      const top=document.elementFromPoint(r.x+r.width/2, r.y+r.height/2); return {x:r.x+r.width/2, y:r.y+r.height/2, top:top?(top.className||top.tagName):null, w:innerWidth, h:innerHeight};})()`);
    if (!box) return false;
    await page.send('Input.dispatchMouseEvent',{type:'mousePressed',x:box.x,y:box.y,button:'left',clickCount:1});
    await page.send('Input.dispatchMouseEvent',{type:'mouseReleased',x:box.x,y:box.y,button:'left',clickCount:1});
    await sleep(700);
    return page.ev(`(()=>{const p=document.getElementById('panel-fiche-patient');
      return getComputedStyle(p).display !== 'none' &&
        document.getElementById('fichePatientTitle').textContent;})()`);
  };
  await med.ev(`(()=>{document.getElementById('mpClose')?.click(); showPanel('patients', document.querySelectorAll('.nav-btn')[1]); renderPatientList(patients); return 1;})()`);
  await sleep(500);
  check('clic fiche depuis la liste (médecin)', (await clickCard(med, 0)) === 'Yasmine ZRIBI');
  await med.ev(`(()=>{searchPatients('trabelsi'); return 1;})()`);
  await sleep(600);
  check('clic fiche id numérique depuis la recherche (médecin)', (await clickCard(med, 0)) === 'Nour TRABELSI');
  // Secrétaire : la carte est un résumé administratif, clic = message clair, aucun médical
  const secCard = await sec.ev(`(()=>{const i=document.getElementById('secSearchInput');
    i.value='zribi'; secSearch('zribi');
    const c=document.querySelector('.sec-card'); if(!c) return null; c.click();
    return document.querySelector('.toast')?.textContent || '';})()`);
  await sleep(400);
  check('clic carte secrétaire : message administratif, pas de dossier médical',
    typeof secCard === 'string' && secCard.includes('administratif'), String(secCard).slice(0,100));
  check('aucun doublon patient médecin', await med.ev(`patients.length`) === 3);
  check('aucun doublon patient secrétaire', await sec.ev(`patients.length`) >= 2);
  check('aucune exception navigateur médecin', med.exc.length === 0, med.exc.join(' | ').slice(0,200));
  check('aucune exception navigateur secrétaire', sec.exc.length === 0, sec.exc.join(' | ').slice(0,200));
} finally {
  med.chrome.kill(); sec.chrome.kill(); server.kill();
}
console.log(fails.length ? `\nÉCHECS : ${fails.join(', ')}` : '\nTOUS LES TESTS PASSENT');
process.exit(fails.length ? 1 : 0);
