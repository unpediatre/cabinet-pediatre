#!/usr/bin/env python3
"""Construit la base médicaments embarquée depuis la liste AMM DPM (.xls).
Nettoyage : espaces, déduplication exacte, dictionnaires pour champs répétés.
Sortie : base-amm.json (compact) + statistiques."""
import json, re, sys, unicodedata, collections, datetime

def clean(v):
    s = ' '.join(str(v).split())
    return '' if s.lower() == 'nan' else s

def norm(s):
    return unicodedata.normalize('NFD', s.lower()).encode('ascii','ignore').decode()

rows = json.load(open('/tmp/amm/sheet0.json'))
head, data = rows[0], rows[1:]
assert head[0] == 'Nom' and head[4] == 'DCI', head

seen, items, dup = set(), [], 0
for r in data:
    rec = [clean(r[c]) for c in range(17)]
    if not rec[0]:
        continue
    key = tuple(norm(x) for x in rec)
    if key in seen:
        dup += 1; continue
    seen.add(key); items.append(rec)

# Tri pratique : nom, puis forme pédiatrique d'abord, dosage
PED = ['gouttes','sirop','suspension buvable','solution buvable','poudre pour suspension',
       'suppositoire','granules','poudre pour solution orale','sachet']
def ped_rank(forme):
    f = norm(forme)
    for i,p in enumerate(PED):
        if p in f: return i
    return len(PED)
items.sort(key=lambda r: (norm(r[0]), ped_rank(r[2]), norm(r[1]), norm(r[3])))

# Dictionnaires
dict_cols = {'forme':2,'dci':4,'classe':5,'sous':6,'labo':7,'tableau':12,'gpb':15,'veic':16}
dicts, encoded = {}, []
for name, c in dict_cols.items():
    vals = sorted(set(r[c] for r in items if r[c]), key=norm)
    dicts[name] = vals
idx = {name:{v:i for i,v in enumerate(vals)} for name,vals in dicts.items()}
for r in items:
    encoded.append([
        r[0], r[1], idx['forme'].get(r[2],-1), r[3], idx['dci'].get(r[4],-1),
        idx['classe'].get(r[5],-1), idx['sous'].get(r[6],-1), idx['labo'].get(r[7],-1),
        r[8], idx['tableau'].get(r[12],-1), r[14], idx['gpb'].get(r[15],-1),
        idx['veic'].get(r[16],-1)])
# champs: nom,dosage,forme,pres,dci,classe,sous,labo,amm,tableau,indications,gpb,veic
base = {
  'source': 'Liste AMM — Direction de la Pharmacie et du Médicament (DPM), fichier liste_amm_0_jekf.xls fourni par le Dr Smart',
  'date_fichier': '2024-01-19',
  'date_amm_max': '2024-01-09',
  'dicts': dicts, 'items': encoded}
out = json.dumps(base, ensure_ascii=False, separators=(',',':'))
open('/home/hatch/workspace/cabinet-medicaments/base-amm.json','w',encoding='utf-8').write(out)
import gzip
print('lignes source:', len(data), '| doublons exacts retirés:', dup, '| présentations retenues:', len(items))
print('noms uniques:', len(set(norm(r[0]) for r in items)), '| DCI uniques:', len(dicts['dci']),
      '| labos:', len(dicts['labo']), '| formes:', len(dicts['forme']))
print('JSON octets:', len(out.encode()), '| gzip:', len(gzip.compress(out.encode(),9)))
ped = sum(1 for r in items if ped_rank(r[2]) < len(PED))
print('formes pédiatriques (sirop/suspension/gouttes/suppo/sachet...):', ped)
