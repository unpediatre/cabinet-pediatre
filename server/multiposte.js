/* Cabinet Pédiatrie — couche multiposte (réseau local du cabinet).
   S'ajoute à l'app monoposte sans la modifier : intercepte LS.setItem,
   synchronise avec le serveur du poste médecin, file d'attente hors-ligne. */
(function () {
  'use strict';
  var SYNC_KEYS = ['pediavax_patients','mhiri_rdv','mhiri_rappels','mhiri_conges',
    'pediavax_jardins','pediavax_cliniques','cnam_patients','cnam_consultations',
    'cnam_archives','cnam_params','cp_auth'];
  var CNAM_KEYS = ['cnam_patients','cnam_consultations','cnam_archives','cnam_params'];
  var cfg = {};
  try { cfg = JSON.parse(localStorage.getItem('mp_config') || '{}'); } catch (e) {}
  // cfg: {mode:'local'|'client', server:'http://192.168.1.10:8765', deviceToken, role}
  var revs = {};
  try { revs = JSON.parse(localStorage.getItem('mp_revs') || '{}'); } catch (e) {}
  var snapshots = {}; // dernier état synchronisé, pour détecter les suppressions
  try { snapshots = JSON.parse(localStorage.getItem('mp_snapshots') || '{}'); } catch (e) {}
  var queue = [];
  try { queue = JSON.parse(localStorage.getItem('mp_queue') || '[]'); } catch (e) {}
  var token = sessionStorage.getItem('mp_token') || '';
  // Identifiant stable de CE poste (correctif 1.5.2) : conservé même si
  // la configuration est effacée, pour que le serveur reconnaisse le
  // même poste à la reconnexion au lieu d'ajouter un poste fantôme.
  var deviceId = localStorage.getItem('mp_device_id') || '';
  if (!deviceId) {
    deviceId = 'poste-' + Date.now().toString(36) + '-' +
      Math.random().toString(36).slice(2, 10);
    try { localStorage.setItem('mp_device_id', deviceId); } catch (e) {}
  }
  var online = false, applying = false, pushTimers = {}, syncLoopStarted = false;

  function saveCfg() { localStorage.setItem('mp_config', JSON.stringify(cfg)); }
  function saveState() {
    localStorage.setItem('mp_revs', JSON.stringify(revs));
    try { localStorage.setItem('mp_snapshots', JSON.stringify(snapshots)); } catch (e) {}
    localStorage.setItem('mp_queue', JSON.stringify(queue));
  }
  function serverBase() {
    return cfg.mode === 'client' && cfg.server ? cfg.server.replace(/\/$/, '') : '';
  }
  function active() { return cfg.mode === 'client' || cfg.mode === 'server'; }
  function toast(msg) { if (typeof showToast === 'function') showToast(msg); else console.log(msg); }

  function api(path, body) {
    var headers = { 'Content-Type': 'application/json' };
    if (token) headers['Authorization'] = 'Bearer ' + token;
    if (cfg.deviceToken) headers['X-Device-Token'] = cfg.deviceToken;
    return fetch(serverBase() + path, {
      method: 'POST', headers: headers, body: JSON.stringify(body || {})
    }).then(function (r) {
      return r.json().catch(function () { return {}; }).then(function (j) {
        if (!r.ok) throw new Error(j.error || ('HTTP ' + r.status));
        return j;
      });
    });
  }

  function idsOf(value) {
    try {
      var arr = JSON.parse(value);
      if (!Array.isArray(arr)) return null;
      var s = {};
      arr.forEach(function (x) { if (x && x.id != null) s[String(x.id)] = true; });
      return s;
    } catch (e) { return null; }
  }
  function deletedIds(key, newValue) {
    var before = idsOf(snapshots[key] || '[]'), after = idsOf(newValue);
    if (!before || !after) return [];
    return Object.keys(before).filter(function (id) { return !after[id]; });
  }

  function pushKey(key, value, migration) {
    if (!active() || !token) return Promise.resolve();
    var deleted = deletedIds(key, value);
    return api('/api/push', {
      key: key, value: JSON.parse(value), baseRev: revs[key] || 0,
      deleted: deleted, migration: !!migration
    }).then(function (res) {
      online = true;
      revs[key] = res.rev;
      snapshots[key] = JSON.stringify(res.value);
      // Appliquer le résultat fusionné si différent de l'état local.
      if (JSON.stringify(res.value) !== value) applyRemote(key, res.value, false);
      if (res.conflict) toast('🔄 Synchronisation : modification simultanée fusionnée, aucun enregistrement perdu (voir journal serveur).');
      saveState(); updateBadge();
    }).catch(function (e) {
      online = false;
      if (!queue.some(function (q) { return q.key === key; })) queue.push({ key: key });
      saveState(); updateBadge();
      throw e;
    });
  }

  function schedulePush(key) {
    clearTimeout(pushTimers[key]);
    pushTimers[key] = setTimeout(function () {
      var v = readLocal(key);
      if (v != null) pushKey(key, v).catch(function () {});
    }, 600);
  }

  function readLocal(key) {
    if (CNAM_KEYS.indexOf(key) >= 0) {
      var v = localStorage.getItem(key);
      if (v != null) return v;
    }
    return window.LS ? LS.getItem(key) : null;
  }
  function writeLocal(key, valueStr) {
    applying = true;
    try {
      if (CNAM_KEYS.indexOf(key) >= 0) localStorage.setItem(key, valueStr);
      if (window.LS) LS.setItem(key, valueStr);
    } finally { applying = false; }
  }

  // CORRECTIF 1.5.0 — cause exacte de « la recherche patient ne marche
  // pas en multiposte » : l'app charge `patients` (et rendezvous,
  // rappels, jardins, cliniques) UNE fois en mémoire au démarrage, et
  // searchPatients()/secSearch() filtrent cette copie mémoire. La
  // synchronisation écrivait bien les données reçues dans LS, mais ne
  // rafraîchissait jamais la mémoire : le poste connecté cherchait dans
  // une liste figée (souvent vide) jusqu'à un rechargement manuel, et
  // maybeReload() renonçait dès qu'un champ avait le focus — précisément
  // le champ de recherche. On rafraîchit donc la mémoire et les écrans
  // à chaque application distante, sans recharger la page.
  var MEM_VARS = {
    pediavax_patients: 'patients', mhiri_rdv: 'rendezvous',
    mhiri_rappels: 'rappels', pediavax_jardins: 'jardins',
    pediavax_cliniques: 'cliniques'
  };
  var pendingRefresh = false;
  function refreshMemory(keys) {
    var done = false;
    (keys || Object.keys(MEM_VARS)).forEach(function (key) {
      var name = MEM_VARS[key];
      if (!name) return;
      var raw = readLocal(key);
      if (raw == null) return;
      try {
        // Affectation de la variable globale `let` de l'app ; si le code
        // de l'app n'est pas encore évalué, ReferenceError -> réessai.
        eval(name + ' = JSON.parse(raw)');
        // Identifiants patients toujours en texte (anciennes fiches
        // importées à id numérique : la fiche ne s'ouvrait pas au clic).
        if (key === 'pediavax_patients' && Array.isArray(patients)) {
          patients.forEach(function (p) { if (p && p.id != null) p.id = String(p.id); });
        }
        done = true;
      } catch (e) { pendingRefresh = true; }
    });
    if (!done) return;
    pendingRefresh = false;
    try {
      var gs = document.getElementById('globalSearch');
      var q = gs && gs.value;
      if (q && typeof searchPatients === 'function') searchPatients(q);
      else if (typeof renderPatientList === 'function' && typeof patients !== 'undefined') renderPatientList(patients);
      var si = document.getElementById('secSearchInput');
      if (si && si.value && typeof secSearch === 'function') secSearch(si.value);
      if (typeof updateDashboard === 'function') updateDashboard();
    } catch (e) {}
  }
  setInterval(function () { if (pendingRefresh) refreshMemory(); }, 1000);

  function applyRemote(key, value, reload) {
    var str = JSON.stringify(value);
    writeLocal(key, str);
    snapshots[key] = str;
    saveState();
    refreshMemory([key]);
  }

  var reloadPending = false;
  function maybeReload() {
    if (reloadPending) return;
    var ae = document.activeElement;
    var editing = ae && (ae.tagName === 'INPUT' || ae.tagName === 'TEXTAREA' || ae.tagName === 'SELECT');
    var modalOpen = Array.prototype.some.call(document.querySelectorAll('[style*="display: flex"],[style*="display:flex"]'),
      function (el) { return el.id && /modal/i.test(el.id); });
    if (editing || modalOpen) {
      toast('🔄 Nouvelles données reçues du cabinet — elles s\'afficheront à la prochaine actualisation.');
      return;
    }
    reloadPending = true;
    toast('🔄 Données du cabinet mises à jour…');
    setTimeout(function () { location.reload(); }, 1200);
  }

  function pull() {
    if (!active() || !token) return Promise.resolve();
    return api('/api/pull', revs).then(function (res) {
      online = true;
      var changed = false;
      Object.keys(res.stores || {}).forEach(function (key) {
        var st = res.stores[key];
        revs[key] = st.rev;
        if (JSON.stringify(st.value) !== readLocal(key)) {
          applyRemote(key, st.value, false);
          changed = true;
        } else {
          snapshots[key] = JSON.stringify(st.value);
        }
      });
      saveState(); updateBadge();
      if (changed) { refreshMemory(); toast('🔄 Données du cabinet à jour.'); }
    }).catch(function () { online = false; updateBadge(); });
  }

  function flushQueue() {
    if (!queue.length || !token) return;
    var items = queue.slice(); queue = [];
    items.forEach(function (q) {
      var v = readLocal(q.key);
      if (v != null) pushKey(q.key, v).catch(function () {});
    });
  }

  function login(role, password) {
    return api('/api/login', { role: role, password: password }).then(function (res) {
      token = res.token;
      sessionStorage.setItem('mp_token', token);
      cfg.role = role; saveCfg(); ensureSyncLoop();
      return pull().then(flushQueue);
    });
  }

  // Intercepter les écritures de l'app.
  function hookLS() {
    if (!window.LS || LS.__mpHooked) return;
    var orig = LS.setItem.bind(LS);
    LS.setItem = function (k, v) {
      orig(k, v);
      if (!applying && active() && SYNC_KEYS.indexOf(k) >= 0) schedulePush(k);
    };
    LS.__mpHooked = true;
  }
  // Le bordereau CNAM écrit directement dans localStorage (iframe) :
  // surveillance périodique des clés CNAM pour le poste médecin.
  var cnamSeen = {};
  CNAM_KEYS.forEach(function (k) { cnamSeen[k] = localStorage.getItem(k); });
  setInterval(function () {
    if (!active() || cfg.role !== 'medecin') return;
    CNAM_KEYS.forEach(function (k) {
      var v = localStorage.getItem(k);
      if (v !== cnamSeen[k]) { cnamSeen[k] = v; if (v != null && !applying) schedulePush(k); }
    });
  }, 3000);

  // ---------- interface ----------
  var badge, panel;
  function updateBadge() {
    if (!badge) return;
    if (!active()) { badge.textContent = '🔄 Multiposte : monoposte'; return; }
    if (!token) {
      badge.textContent = '🟠 Multiposte : session à ouvrir — cliquer';
      return;
    }
    badge.textContent = online
      ? '🟢 Cabinet connecté' + (queue.length ? ' (' + queue.length + ' en attente)' : '')
      : '🔴 Hors-ligne — travail local, resynchronisation auto';
  }
  function el(html) { var d = document.createElement('div'); d.innerHTML = html; return d.firstElementChild; }

  function buildUI() {
    // Indicateur en bas à DROITE : la navigation (barre latérale médecin,
    // dont « Espace secrétaire » en bas, et onglets secrétaire en haut) reste
    // toujours visible et cliquable. Espace réservé en bas du contenu pour
    // que l'indicateur ne recouvre pas non plus les boutons des écrans.
    var reserve = document.createElement('style');
    reserve.textContent =
      '.main{padding-bottom:92px !important}' +
      '.sec-content{padding-bottom:92px !important}' +
      '.sidebar{padding-bottom:24px}' +
      '.toast{bottom:72px !important;pointer-events:none}.toast.show{pointer-events:auto}' +
      '@media (max-width:768px){#mpBadge{right:10px;bottom:10px;padding:8px 10px;font-size:11px;max-width:148px !important}}';
    document.head.appendChild(reserve);
    badge = el('<button type="button" id="mpBadge" title="État de la synchronisation du cabinet — cliquer pour le panneau Multiposte" ' +
      'style="position:fixed;right:14px;bottom:14px;left:auto;z-index:9600;max-width:min(340px,calc(100vw - 28px));' +
      'box-sizing:border-box;white-space:nowrap;overflow:hidden;text-overflow:ellipsis;text-align:center;' +
      'background:#123a40;color:#fff;border:0;border-radius:999px;padding:9px 14px;font:600 13px Inter,sans-serif;' +
      'box-shadow:0 6px 18px rgba(0,0,0,.25);cursor:pointer">🔄 Multiposte</button>');
    badge.onclick = openPanel;
    document.body.appendChild(badge);
    updateBadge();

    panel = el('<div style="position:fixed;inset:0;z-index:9700;background:rgba(10,20,35,.55);display:none;' +
      'align-items:center;justify-content:center;padding:16px">' +
      '<div style="background:#fff;color:#17303a;border-radius:14px;max-width:560px;width:100%;max-height:92vh;overflow:auto;padding:22px 24px;font-family:Inter,sans-serif">' +
      '<h2 style="margin:0 0 6px;font-size:21px">🔄 Multiposte — synchronisation du cabinet</h2>' +
      '<p style="font-size:14px;line-height:1.6;color:#4a6572">L\'ordinateur du médecin héberge les données. ' +
      'Le poste secrétaire s\'y connecte par le Wi-Fi ou le câble du cabinet. <b>Aucune donnée ne sort du cabinet.</b></p>' +
      '<div id="mpBody"></div>' +
      '<button type="button" id="mpClose" style="margin-top:16px;width:100%;padding:12px;border-radius:10px;border:2px solid #1F6F78;background:transparent;color:#1F6F78;font:600 15px Inter,sans-serif;cursor:pointer">Fermer</button>' +
      '</div></div>');
    panel.querySelector('#mpClose').onclick = function () { panel.style.display = 'none'; };
    document.body.appendChild(panel);
  }

  function btn(id, label, alt) {
    return '<button type="button" id="' + id + '" style="width:100%;padding:12px 16px;margin:6px 0;border-radius:10px;cursor:pointer;' +
      'font:600 15px Inter,sans-serif;border:2px solid #1F6F78;' +
      (alt ? 'background:transparent;color:#1F6F78' : 'background:#1F6F78;color:#fff') + '">' + label + '</button>';
  }
  function input(id, label, ph, type) {
    return '<label style="display:grid;gap:4px;font-size:13px;font-weight:600;margin:8px 0">' + label +
      '<input id="' + id + '" type="' + (type || 'text') + '" placeholder="' + ph + '" ' +
      'style="font:inherit;font-size:16px;padding:10px 14px;border-radius:12px;border:1.5px solid #cfdde2"></label>';
  }

  function fmtDate(iso) {
    if (!iso) return 'jamais';
    var d = new Date(iso);
    return isNaN(d) ? iso : d.toLocaleString('fr-FR',
      { day: '2-digit', month: '2-digit', year: 'numeric', hour: '2-digit', minute: '2-digit' });
  }
  // Liste visible des postes réellement appairés (correctif 1.5.2) :
  // nom, date d'appairage, dernière activité, révocation par poste.
  function deviceListHtml(st) {
    var list = (st && st.deviceList) || [];
    if (!list.length) return '<p style="font-size:14px;color:#4a6572;margin:10px 0 0">' +
      'Aucun poste appairé pour le moment.</p>';
    return '<div style="margin-top:10px;display:grid;gap:8px">' + list.map(function (d) {
      return '<div style="border:1.5px solid #cfdde2;border-radius:10px;padding:10px 14px;font-size:14px;line-height:1.6">' +
        '<b>' + d.name + '</b>' + (d.lastIp ? ' · ' + d.lastIp : '') + '<br>' +
        '<span style="color:#4a6572">Appairé le ' + fmtDate(d.pairedAt) +
        ' · dernière activité : ' + fmtDate(d.lastSeenAt) + '</span><br>' +
        '<button type="button" data-revoke-id="' + (d.id || '') + '" data-revoke-paired="' + (d.pairedAt || '') + '" ' +
        'style="margin-top:6px;padding:7px 12px;border-radius:8px;border:1.5px solid #c0392b;background:transparent;' +
        'color:#c0392b;font:600 13px Inter,sans-serif;cursor:pointer">Révoquer ce poste</button></div>';
    }).join('') + '</div>';
  }

  function openPanel() {
    panel.style.display = 'flex';
    var body = panel.querySelector('#mpBody');
    body.innerHTML = '<p>Chargement…</p>';
    fetch('/api/local/status').then(function (r) { return r.json(); }).then(function (st) {
      renderPanel(st);
    }).catch(function () { renderPanel(null); });
  }

  function renderPanel(st) {
    var body = panel.querySelector('#mpBody');
    var html = '';
    if (cfg.mode === 'client') {
      html += '<div style="background:#e8f6ee;border:1.5px solid #9fd8b5;border-radius:10px;padding:10px 14px;font-size:14px">' +
        '✅ Ce poste est connecté au cabinet : <b>' + cfg.server + '</b> (rôle : ' + (cfg.role || '?') + ')</div>' +
        btn('mpSyncNow', '🔄 Synchroniser maintenant') +
        btn('mpDisconnect', 'Se déconnecter du cabinet (revenir en monoposte)', true) +
        '<div id="mpMsg"></div>';
    } else {
      html += '<h3 style="margin:14px 0 4px">🩺 Sur l\'ordinateur du médecin</h3>';
      if (st && st.sharing) {
        html += '<div style="background:#e8f6ee;border:1.5px solid #9fd8b5;border-radius:10px;padding:10px 14px;font-size:14px;line-height:1.7">' +
          '✅ Partage activé.<br>Adresse à donner à la secrétaire : <b>' +
          (st.ips && st.ips[0] ? st.ips[0] : '?') + ':' + st.port + '</b><br>' +
          'Code d\'appairage : <b style="font-size:20px;letter-spacing:3px">' + st.pairCode + '</b><br>' +
          'Postes appairés : ' + st.devices + '</div>' +
          deviceListHtml(st) +
          btn('mpPublish', '📤 Publier / mettre à jour mes données sur le serveur') +
          btn('mpRegen', '🔑 Générer un nouveau code', true) +
          btn('mpStopSharing', 'Arrêter le partage', true);
      } else {
        html += '<p style="font-size:14px;color:#4a6572">Activez le partage pour que le poste secrétaire puisse se connecter. ' +
          'Windows demandera d\'autoriser le pare-feu : cliquez « Autoriser ».</p>' +
          btn('mpStartSharing', '▶️ Activer le partage du cabinet');
      }
      html += '<h3 style="margin:18px 0 4px">📋 Sur l\'ordinateur de la secrétaire</h3>' +
        '<p style="font-size:14px;color:#4a6572">Entrez l\'adresse et le code affichés sur l\'ordinateur du médecin.</p>' +
        input('mpAddr', 'Adresse du cabinet', '192.168.1.10:8765') +
        input('mpCode', 'Code d\'appairage (6 chiffres)', '123456') +
        input('mpPw', 'Mot de passe secrétaire', '••••', 'password') +
        btn('mpConnect', '🔗 Se connecter au cabinet') +
        '<div id="mpMsg"></div>';
    }
    body.innerHTML = html;
    var msg = function (t, ok) {
      var m = body.querySelector('#mpMsg');
      if (m) m.innerHTML = '<div style="margin-top:10px;border-radius:10px;padding:10px 14px;font-size:14px;' +
        (ok ? 'background:#e8f6ee;border:1.5px solid #9fd8b5' : 'background:#fdecea;border:1.5px solid #f3b3aa') + '">' + t + '</div>';
    };
    var on = function (id, fn) { var e = body.querySelector('#' + id); if (e) e.onclick = fn; };

    Array.prototype.forEach.call(body.querySelectorAll('[data-revoke-id]'), function (b) {
      b.onclick = function () {
        if (!confirm('Révoquer ce poste ? Il devra se ré-appairer avec un nouveau code pour se reconnecter.')) return;
        fetch('/api/local/devices/revoke', { method: 'POST', headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ id: b.getAttribute('data-revoke-id'),
            pairedAt: b.getAttribute('data-revoke-paired') }) })
          .then(function () { openPanel(); })
          .catch(function (e) { msg('❌ ' + e.message); });
      };
    });
    on('mpStartSharing', function () { setSharing(true, false); });
    on('mpStopSharing', function () { setSharing(false, false); });
    on('mpRegen', function () { setSharing(true, true); });
    function setSharing(enabled, regen) {
      fetch('/api/local/sharing', { method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ enabled: enabled, regen: regen }) })
        .then(function () {
          cfg.mode = enabled ? 'server' : 'local'; cfg.role = 'medecin'; saveCfg(); ensureSyncLoop();
          if (enabled) loginAsMedecin().then(openPanel); else openPanel();
          updateBadge();
        }).catch(function (e) { msg('❌ ' + e.message); });
    }
    on('mpPublish', function () {
      loginAsMedecin().then(function () {
        var keys = SYNC_KEYS.filter(function (k) { return readLocal(k) != null; });
        return keys.reduce(function (p, k) {
          return p.then(function () { return pushKey(k, readLocal(k), true); });
        }, Promise.resolve());
      }).then(function () { msg('✅ Données publiées sur le serveur du cabinet.', true); })
        .catch(function (e) { msg('❌ ' + e.message); });
    });
    on('mpConnect', function () {
      var addr = body.querySelector('#mpAddr').value.trim();
      var code = body.querySelector('#mpCode').value.trim();
      var pw = body.querySelector('#mpPw').value;
      if (!addr) return msg('❌ Adresse requise.');
      if (!/^https?:\/\//.test(addr)) addr = 'http://' + addr;
      // Correctif 1.5.2 : déjà appairé à ce cabinet -> pas de nouvel
      // appairage (c'était la source des postes fantômes), simple login.
      var dejaAppaire = cfg.mode === 'client' && cfg.server === addr && cfg.deviceToken;
      if (!dejaAppaire && !code) return msg('❌ Code d\'appairage requis (affiché sur l\'ordinateur du médecin).');
      var pairStep = dejaAppaire ? Promise.resolve()
        : fetch(addr + '/api/pair', { method: 'POST', headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ code: code, name: 'Poste secrétaire', deviceId: deviceId }) })
            .then(function (r) { return r.json().then(function (j) { if (!r.ok) throw new Error(j.error || r.status); return j; }); })
            .then(function (j) {
              cfg = { mode: 'client', server: addr, deviceToken: j.deviceToken };
              saveCfg();
            });
      pairStep
        .then(function () { return login('secretaire', pw); })
        .then(function () {
          msg('✅ Connecté au cabinet. Actualisation…', true);
          setTimeout(function () { location.reload(); }, 1000);
        })
        .catch(function (e) {
          // Ne pas effacer l'appairage si seul le mot de passe a échoué :
          // réessayer ne doit pas créer un nouveau poste côté serveur.
          if (/mot de passe/i.test(e.message || '')) {
            msg('❌ ' + e.message + ' — poste appairé, corrigez le mot de passe et réessayez, aucun nouvel appairage nécessaire.');
          } else {
            msg('❌ ' + e.message + ' — vérifiez l\'adresse, le code, le même Wi-Fi et que l\'ordinateur du médecin est allumé.');
          }
        });
    });
    on('mpSyncNow', function () { pull().then(flushQueue).then(function () { msg('✅ Synchronisation terminée.', true); }); });
    on('mpDisconnect', function () {
      if (!confirm('Revenir en monoposte ? Les données locales restent sur ce poste.')) return;
      cfg = {}; token = ''; sessionStorage.removeItem('mp_token'); saveCfg(); updateBadge(); openPanel();
    });
  }

  function loginAsMedecin() {
    // Le mot de passe médecin est celui de la session en cours : on demande
    // au serveur une session via le mot de passe par défaut seulement si
    // aucun mot de passe personnalisé n'existe côté serveur ; sinon l'UI
    // de connexion de l'app a déjà validé l'utilisateur sur ce poste et
    // le serveur fait confiance à la boucle locale avec le mot de passe
    // saisi à l'ouverture (stocké en session par le hook de login).
    var pw = sessionStorage.getItem('mp_medecin_pw') || '0000';
    return login('medecin', pw).catch(function () {
      var p = prompt('Mot de passe médecin (pour la synchronisation) :');
      if (!p) throw new Error('mot de passe requis');
      sessionStorage.setItem('mp_medecin_pw', p);
      return login('medecin', p);
    });
  }

  // Capturer le mot de passe médecin saisi à l'écran de connexion de l'app,
  // pour ouvrir la session serveur sans le redemander.
  function captureLoginPw() {
    var pwEl = document.getElementById('loginPassword');
    if (!pwEl || !pwEl.value) return;
    ['medecin', 'secretaire'].forEach(function (role) {
      var b = document.getElementById('roleBtn-' + role);
      if (b && b.className.indexOf('sel') >= 0) {
        sessionStorage.setItem('mp_' + role + '_pw', pwEl.value);
        // Session serveur ouverte dès la connexion à l'app, puis
        // synchronisation immédiate (recherche à jour sans attendre).
        if (active() && (cfg.role === role || !cfg.role)) {
          login(role, pwEl.value).then(function () { refreshMemory(); updateBadge(); })
            .catch(function () { updateBadge(); });
        }
      }
    });
  }
  document.addEventListener('click', function (e) {
    if (e.target && /connexion|entrer|login/i.test(e.target.textContent || '')) captureLoginPw();
  }, true);
  document.addEventListener('keydown', function (e) {
    if (e.key === 'Enter' && document.activeElement &&
        document.activeElement.id === 'loginPassword') captureLoginPw();
  }, true);

  // Boucle de synchronisation : démarrée une seule fois, y compris quand
  // le partage vient d'être activé dans le panneau. CORRECTIF 1.5.0 :
  // avant, l'intervalle n'était créé qu'au chargement si le multiposte
  // était déjà actif ; le poste médecin qui activait le partage ne
  // récupérait donc jamais les créations de la secrétaire avant un
  // redémarrage complet de l'application.
  function ensureSyncLoop() {
    if (syncLoopStarted) return;
    syncLoopStarted = true;
    setInterval(function () {
      if (active() && token) pull().then(flushQueue);
    }, 4000);
  }

  function init() {
    hookLS();
    buildUI();
    var begin = function () {
      if (!active()) { updateBadge(); return; }
      var role = cfg.role || (cfg.mode === 'server' ? 'medecin' : 'secretaire');
      var start = function () { pull().then(flushQueue); };
      if (token) start();
      else if (role === 'medecin') loginAsMedecin().then(start).catch(function () { updateBadge(); });
      else {
        var pw = sessionStorage.getItem('mp_secretaire_pw');
        if (pw) login('secretaire', pw).then(start).catch(function () { updateBadge(); });
        else updateBadge();
      }
      ensureSyncLoop();
    };
    // Poste médecin : si le partage est déjà activé côté serveur mais que
    // ce navigateur n'a pas de configuration (nouvelle installation,
    // profil effacé), se remettre en mode serveur automatiquement —
    // sinon les données du médecin ne partaient jamais vers la secrétaire.
    if (!active()) {
      fetch('/api/local/status').then(function (r) {
        if (!r.ok) throw new Error('non local');
        return r.json();
      }).then(function (st) {
        if (st && st.sharing) { cfg.mode = 'server'; cfg.role = 'medecin'; saveCfg(); }
        begin();
      }).catch(begin);
    } else begin();
  }
  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', init);
  else init();
})();
