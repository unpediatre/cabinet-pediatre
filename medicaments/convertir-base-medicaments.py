#!/usr/bin/env python3
"""Convertit une liste officielle tunisienne de médicaments en JSON importable
dans Cabinet Pédiatrie (module Médicaments).

Sources officielles publiques (à télécharger par vos soins) :
  - DPM, liste des AMM : https://dpm.tn/images/pdf/liste_amm.xls
  - CNAM, prix des médicaments classés V/E/I : https://www.cnam.nat.tn/
    (rubrique des listes de médicaments couverts par le régime de base)

Usage :
  python3 convertir-base-medicaments.py liste_amm.xlsx
  python3 convertir-base-medicaments.py prix_cnam.xlsx
Produit medicaments.json à côté du fichier source, à importer dans
l'application via « Importer la base » au-dessus du champ Traitement prescrit.

Formats lus : .xlsx (openpyxl), .csv/.tsv, .xls si le module xlrd est installé
(sinon : ouvrir dans Excel/LibreOffice et enregistrer en .xlsx).
"""
import csv
import json
import re
import sys
import unicodedata
from pathlib import Path

COLMAP = [
    ("nom", ["specialite", "medicament", "nom commercial", "produit", "denomination", "nom"]),
    ("dci", ["dci", "principe actif", "principes actifs", "composition", "molecule"]),
    ("dosage", ["dosage", "concentration"]),
    ("forme", ["forme pharmaceutique", "forme", "galenique"]),
    ("presentation", ["presentation", "conditionnement", "boite"]),
    ("labo", ["laboratoire", "titulaire", "fabricant", "labo"]),
    ("prix", ["prix public", "prix", "pp", "tarif"]),
    ("cnam", ["veic", "cnam", "classe", "remboursement"]),
]


def norm(s):
    s = unicodedata.normalize("NFD", str(s or ""))
    s = "".join(c for c in s if unicodedata.category(c) != "Mn")
    return re.sub(r"[^a-z0-9]+", " ", s.lower()).strip()


def read_rows(path):
    ext = path.suffix.lower()
    if ext == ".xlsx":
        from openpyxl import load_workbook

        wb = load_workbook(path, read_only=True, data_only=True)
        ws = wb.active
        return [[("" if c is None else str(c)) for c in row] for row in ws.iter_rows(values_only=True)]
    if ext == ".xls":
        try:
            import xlrd
        except ImportError:
            sys.exit("Format .xls : installez xlrd (pip install xlrd) ou enregistrez le fichier en .xlsx dans Excel/LibreOffice.")
        wb = xlrd.open_workbook(path)
        ws = wb.sheet_by_index(0)
        return [[str(ws.cell_value(r, c)) for c in range(ws.ncols)] for r in range(ws.nrows)]
    text = path.read_text(encoding="utf-8-sig", errors="replace")
    delim = "\t" if "\t" in text.splitlines()[0] else (";" if text.splitlines()[0].count(";") > text.splitlines()[0].count(",") else ",")
    return list(csv.reader(text.splitlines(), delimiter=delim))


def map_rows(rows):
    # Trouve la ligne d'en-tête : celle qui contient un libellé de nom connu.
    header_i = 0
    for i, row in enumerate(rows[:15]):
        heads = [norm(c) for c in row]
        if any(h in COLMAP[0][1] for h in heads):
            header_i = i
            break
    heads = [norm(c) for c in rows[header_i]]
    idx = {}
    for key, labels in COLMAP:
        for label in labels:
            if label in heads:
                idx[key] = heads.index(label)
                break
        if key not in idx:
            for j, h in enumerate(heads):
                if any(label in h for label in labels):
                    idx[key] = j
                    break
    if "nom" not in idx:
        idx["nom"] = 0
    items = []
    for row in rows[header_i + 1:]:
        if not row or idx["nom"] >= len(row) or not str(row[idx["nom"]]).strip():
            continue
        items.append([
            str(row[idx[key]]).strip() if key in idx and idx[key] < len(row) and row[idx[key]] is not None else ""
            for key, _ in COLMAP
        ])
    return items


def main():
    if len(sys.argv) != 2:
        sys.exit(__doc__)
    src = Path(sys.argv[1])
    items = map_rows(read_rows(src))
    if not items:
        sys.exit("Aucune ligne reconnue : vérifiez qu'il s'agit bien de la liste DPM ou CNAM.")
    out = src.with_name("medicaments.json")
    out.write_text(json.dumps(
        {"source": src.name, "items": items}, ensure_ascii=False), encoding="utf-8")
    print(f"{len(items)} présentations -> {out}")
    print("Importez ce fichier dans Cabinet Pédiatrie : bouton « Importer la base » "
          "au-dessus du champ Traitement prescrit.")


if __name__ == "__main__":
    main()
