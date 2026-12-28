#!/usr/bin/env python3
"""Test multiposte : simule le poste médecin (loopback) et le poste
secrétaire (via l'IP LAN, donc non-loopback) contre le vrai serveur."""
import json, socket, subprocess, sys, time, urllib.request, urllib.error, os, tempfile, signal

BIN = os.path.expanduser('~/workspace/cabinet-pediatrie-multiposte/cabinet-pediatrie-linux')
def lan_ip():
    s = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
    try:
        s.connect(('8.8.8.8', 80)); return s.getsockname()[0]
    finally: s.close()
LAN = lan_ip()
LOCAL = 'http://127.0.0.1:8765'
REMOTE = 'REMOTE'  # poste distant simulé via X-Simulate-LAN
fails = []
def check(name, cond, extra=''):
    print(('OK  ' if cond else 'FAIL') + ' ' + name + ((' — ' + str(extra)) if extra else ''))
    if not cond: fails.append(name)

def call(base, path, body=None, token=None, device=None, remote=False):
    req = urllib.request.Request(base + path, method='POST',
        data=json.dumps(body or {}).encode(),
        headers={'Content-Type': 'application/json',
                 **({'Authorization': 'Bearer ' + token} if token else {}),
                 **({'X-Device-Token': device} if device else {}),
                 **({'X-Simulate-LAN': '1'} if remote else {})})
    try:
        with urllib.request.urlopen(req, timeout=5) as r:
            return r.status, json.loads(r.read() or b'{}')
    except urllib.error.HTTPError as e:
        return e.code, json.loads(e.read() or b'{}')

_call = call
def call(base, path, body=None, token=None, device=None, remote=False):
    if base == REMOTE:
        return _call(LOCAL, path, body, token, device, True)
    return _call(base, path, body, token, device, remote)

def start_server(datadir):
    env = dict(os.environ, CABINET_DATA_DIR=datadir, CABINET_SIMULATE_LAN='1')
    p = subprocess.Popen([BIN, '-no-open'], env=env,
                         stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
    for _ in range(50):
        try:
            urllib.request.urlopen(LOCAL + '/', timeout=1); return p
        except Exception: time.sleep(0.2)
    raise RuntimeError('serveur non démarré')

datadir = tempfile.mkdtemp(prefix='cabinet-test-')
srv = start_server(datadir)
try:
    # 1. Accès LAN refusé tant que le partage est désactivé
    code, _ = call(REMOTE, '/api/pull', {})
    check('LAN refusé sans partage', code == 403, code)

    # 2. Médecin : login local (0000), migration des données fictives
    code, j = call(LOCAL, '/api/login', {'role': 'medecin', 'password': '0000'})
    check('login médecin local', code == 200, j)
    med = j['token']
    patients = [{'id': 1, 'nom': 'DÉMO', 'prenom': 'Yasmine', 'ddn': '2024-03-15',
                 'tel': '20000000', 'cnam': '123', 'suivi': [{'date': '2026-12-01', 'motif': 'SECRET MÉDICAL'}],
                 'antecedents': 'SECRET'}]
    rdv = [{'id': 'r1', 'date': '2026-12-28', 'heure': '09:00', 'patient': 'Yasmine DÉMO'}]
    for key, val in [('pediavax_patients', patients), ('mhiri_rdv', rdv),
                     ('cnam_consultations', [{'id': 'c1', 'montant': 45}])]:
        code, j = call(LOCAL, '/api/push', {'key': key, 'value': val, 'baseRev': 0, 'migration': True}, token=med)
        check(f'migration {key}', code == 200 and j['rev'] == 1, j)

    # 3. Activation du partage + code d'appairage
    code, j = call(LOCAL, '/api/local/sharing', {'enabled': True})
    pair_code = j['pairCode']
    check('partage activé + code 6 chiffres', code == 200 and len(pair_code) == 6, j)

    # 4. Mauvais code refusé, bon code accepté (depuis le LAN)
    code, _ = call(REMOTE, '/api/pair', {'code': '000000' if pair_code != '000000' else '111111', 'name': 'Secrétaire'})
    check('mauvais code refusé', code == 401, code)
    code, j = call(REMOTE, '/api/pair', {'code': pair_code, 'name': 'Poste secrétaire'})
    check('appairage secrétaire', code == 200 and 'deviceToken' in j, j)
    device = j['deviceToken']

    # 5. Rôle médecin interdit depuis le LAN ; secrétaire acceptée
    code, _ = call(REMOTE, '/api/login', {'role': 'medecin', 'password': '0000'}, device=device)
    check('médecin refusé depuis LAN', code == 403, code)
    code, j = call(REMOTE, '/api/login', {'role': 'secretaire', 'password': '0000'}, device=device)
    check('login secrétaire', code == 200, j)
    sec = j['token']

    # 6. Pull secrétaire : patients filtrés, pas de CNAM, pas de cp_auth
    code, j = call(REMOTE, '/api/pull', {}, token=sec, device=device)
    stores = j['stores']
    check('secrétaire ne reçoit pas CNAM', 'cnam_consultations' not in stores)
    check('secrétaire ne reçoit pas cp_auth', 'cp_auth' not in stores)
    p = stores['pediavax_patients']['value'][0]
    check('fiche secrétaire sans données médicales',
          'suivi' not in p and 'antecedents' not in p and p['nom'] == 'DÉMO', p)

    # 7. Secrétaire ajoute un RDV -> médecin le voit
    rdv2 = rdv + [{'id': 'r2', 'date': '2026-12-28', 'heure': '09:30', 'patient': 'Karim DÉMO'}]
    code, j = call(REMOTE, '/api/push',
                   {'key': 'mhiri_rdv', 'value': rdv2, 'baseRev': stores['mhiri_rdv']['rev']},
                   token=sec, device=device)
    check('push RDV secrétaire', code == 200, j)
    code, j = call(LOCAL, '/api/pull', {'mhiri_rdv': 1}, token=med)
    ids = [x['id'] for x in j['stores']['mhiri_rdv']['value']]
    check('médecin voit le RDV secrétaire', ids == ['r1', 'r2'], ids)
    med_rdv_rev = j['stores']['mhiri_rdv']['rev']

    # 8. Médecin supprime r1 -> secrétaire ne le voit plus
    code, j = call(LOCAL, '/api/push',
                   {'key': 'mhiri_rdv', 'value': [rdv2[1]], 'baseRev': med_rdv_rev, 'deleted': ['r1']},
                   token=med)
    check('suppression RDV médecin', code == 200, j)
    code, j = call(REMOTE, '/api/pull', {'mhiri_rdv': 2}, token=sec, device=device)
    ids = [x['id'] for x in j['stores']['mhiri_rdv']['value']]
    check('suppression propagée secrétaire', ids == ['r2'], ids)
    sec_rdv_rev = j['stores']['mhiri_rdv']['rev']

    # 9. Secrétaire modifie le téléphone (admin) : le médical est préservé
    p_admin = dict(p, tel='29999999')
    code, j = call(REMOTE, '/api/push',
                   {'key': 'pediavax_patients', 'value': [p_admin], 'baseRev': 1},
                   token=sec, device=device)
    check('push admin secrétaire', code == 200, j)
    code, j = call(LOCAL, '/api/pull', {'pediavax_patients': 1}, token=med)
    p_full = j['stores']['pediavax_patients']['value'][0]
    check('téléphone mis à jour + médical préservé',
          p_full['tel'] == '29999999' and p_full['suivi'][0]['motif'] == 'SECRET MÉDICAL', p_full)

    # 10. Écriture CNAM par la secrétaire refusée
    code, _ = call(REMOTE, '/api/push', {'key': 'cnam_consultations', 'value': [], 'baseRev': 1},
                   token=sec, device=device)
    check('écriture CNAM secrétaire refusée', code == 403, code)

    # 11. Conflit : les deux modifient les RDV depuis la même base
    base = sec_rdv_rev
    code, j1 = call(LOCAL, '/api/push',
                    {'key': 'mhiri_rdv', 'value': [rdv2[1], {'id': 'r3', 'date': '2026-12-29', 'heure': '10:00'}],
                     'baseRev': base}, token=med)
    code, j2 = call(REMOTE, '/api/push',
                    {'key': 'mhiri_rdv', 'value': [rdv2[1], {'id': 'r4', 'date': '2026-12-29', 'heure': '11:00'}],
                     'baseRev': base}, token=sec, device=device)
    check('conflit détecté et signalé', j2.get('conflict') is True, j2)
    ids = sorted(x['id'] for x in j2['value'])
    check('fusion sans perte (r2+r3+r4)', ids == ['r2', 'r3', 'r4'], ids)

    # 12. Coupure serveur puis reprise : données persistées
    srv.terminate(); srv.wait(timeout=5)
    srv = start_server(datadir)
    code, j = call(LOCAL, '/api/login', {'role': 'medecin', 'password': '0000'})
    med = j['token']
    code, j = call(LOCAL, '/api/pull', {}, token=med)
    ids = sorted(x['id'] for x in j['stores']['mhiri_rdv']['value'])
    check('reprise après coupure, données intactes', ids == ['r2', 'r3', 'r4'], ids)
    code, j = call(LOCAL, '/api/local/status')
    check('partage toujours activé après redémarrage', j['sharing'] is True, j)

    # 13. Régression 1.5.2 — compteur d'appairage exact (bug « 8 postes
    # appairés » sans appairage réel : chaque reconnexion ajoutait un poste)
    code, j = call(LOCAL, '/api/local/status')
    check('compteur exact après 1 appairage', j['devices'] == 1 and len(j['deviceList']) == 1, j)
    check('liste des postes sans jeton exposé',
          all('tokenHash' not in d and d['name'] for d in j['deviceList']), j['deviceList'])
    # Ré-appairage du même poste (même identifiant stable) : compteur inchangé
    code, j = call(LOCAL, '/api/local/status'); fresh = j['pairCode']
    code, j = call(REMOTE, '/api/pair', {'code': fresh, 'name': 'Poste secrétaire', 'deviceId': 'poste-test-1'})
    check('ré-appairage même poste accepté', code == 200 and 'deviceToken' in j, j)
    device2 = j['deviceToken']
    code, j = call(LOCAL, '/api/local/status')
    check('compteur inchangé après ré-appairage', j['devices'] == 1, j['devices'])
    code, _ = call(REMOTE, '/api/login', {'role': 'secretaire', 'password': '0000'}, device=device)
    check('ancien jeton remplacé refusé', code == 401, code)
    code, j = call(REMOTE, '/api/login', {'role': 'secretaire', 'password': '0000'}, device=device2)
    check('nouveau jeton accepté', code == 200, code)
    # Deuxième poste réel, puis révocation
    code, j = call(LOCAL, '/api/local/status'); fresh = j['pairCode']
    code, j = call(REMOTE, '/api/pair', {'code': fresh, 'name': 'Poste accueil', 'deviceId': 'poste-test-2'})
    device3 = j['deviceToken']
    code, j = call(LOCAL, '/api/local/status')
    check('compteur à 2 avec un vrai deuxième poste', j['devices'] == 2, j['devices'])
    code, j = call(LOCAL, '/api/local/devices/revoke', {'id': 'poste-test-2'})
    check('révocation du deuxième poste', code == 200 and j['removed'] == 1 and j['devices'] == 1, j)
    code, _ = call(REMOTE, '/api/login', {'role': 'secretaire', 'password': '0000'}, device=device3)
    check('jeton révoqué refusé', code == 401, code)
    code, _ = call(REMOTE, '/api/local/devices/revoke', {'all': True})
    check('révocation refusée depuis le réseau', code == 403, code)

    # 14. Migration : 8 appairages fantômes anciens -> 1 poste conservé
    srv.terminate(); srv.wait(timeout=5)
    legacy_dir = tempfile.mkdtemp(prefix='cabinet-legacy-')
    legacy = {'stores': {}, 'sharing': True, 'pairCode': '123456', 'devices': [
        {'name': 'Poste secrétaire', 'tokenHash': f'hash{i}',
         'pairedAt': f'2026-12-2{i}T10:00:00+01:00'} for i in range(8)]}
    with open(os.path.join(legacy_dir, 'cabinet-data.json'), 'w') as f:
        json.dump(legacy, f)
    srv = start_server(legacy_dir)
    code, j = call(LOCAL, '/api/local/status')
    check('nettoyage migration : 8 fantômes -> 1 poste',
          j['devices'] == 1 and j['deviceList'][0]['pairedAt'].startswith('2026-12-27'), j)
finally:
    srv.terminate()
    try: srv.wait(timeout=5)
    except Exception: srv.kill()

print('\n' + ('TOUS LES TESTS PASSENT' if not fails else f'ÉCHECS: {fails}'))
sys.exit(1 if fails else 0)
