#!/usr/bin/env bash
# Construit les deux installateurs Cabinet Pédiatrie 1.5.3 :
#   dist/CabinetPediatrie-Installation-1.5.0-Windows10-11.exe  (interface WebView2 moderne)
#   dist/CabinetPediatrie-Installation-1.5.0-Windows7-8.exe    (interface native, Go 1.20)
#
# Avant de publier : remplacer app.exe par l'application finale 1.5.3
# Windows 10/11 et app-win7.exe par sa variante Windows 7/8 (build Go 1.20),
# puis relancer ce script. (Les fichiers actuels sont des placeholders :
# copies des app.exe 1.4.0 des installateurs existants.)
set -euo pipefail
cd "$(dirname "$0")"

TOOLCHAIN="$(cd ../toolchain && pwd)"
GO="$TOOLCHAIN/go/bin/go"          # Go récent (Windows 10/11)
GO120="$TOOLCHAIN/go1.20/bin/go"   # Go 1.20 (dernier compatible Windows 7/8)
export GOCACHE="${GOCACHE:-$TOOLCHAIN/gocache}"
export GOFLAGS=-mod=mod
export GOPROXY="${GOPROXY:-off}"   # dépendances déjà dans le cache de modules
VERSION=1.5.3
mkdir -p dist

[ -f app.exe ] || { echo "ERREUR : app.exe introuvable (programme à embarquer)"; exit 1; }
echo "app.exe embarqué : $(stat -c%s app.exe) octets, md5 $(md5sum app.exe | cut -d' ' -f1)"

echo "== Tests unitaires (logique + serveur local) =="
"$GO" test ./...
echo "== Tests avec Go 1.20 (compatibilité Windows 7/8 du code) =="
"$GO120" test ./...

echo "== Analyse statique Windows (WebView2 + natif) =="
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 "$GO" vet -tags webview2 .
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 "$GO120" vet .

echo "== Build Windows 10/11 (WebView2) =="
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 "$GO" build -tags webview2 -trimpath \
  -ldflags "-s -w -H windowsgui -X 'main.variant=Windows 10/11'" \
  -o "dist/CabinetPediatrie-Installation-$VERSION-Windows10-11.exe" .

echo "== Build Windows 7/8 (natif, Go 1.20) =="
# L'app embarquée doit être la variante Windows 7/8 : échange temporaire.
if [ -f app-win7.exe ]; then
  cp app.exe .app-win10.bak
  cp app-win7.exe app.exe
  trap 'mv -f .app-win10.bak app.exe' EXIT
  echo "app-win7.exe embarqué : $(stat -c%s app-win7.exe) octets, md5 $(md5sum app-win7.exe | cut -d' ' -f1)"
else
  echo "ATTENTION : app-win7.exe absent, l'installateur Windows 7/8 embarquera l'app Windows 10/11 (inutilisable sous Windows 7/8) !"
fi
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 "$GO120" build -trimpath \
  -ldflags "-s -w -H windowsgui -X 'main.variant=Windows 7/8'" \
  -o "dist/CabinetPediatrie-Installation-$VERSION-Windows7-8.exe" .
if [ -f .app-win10.bak ]; then mv -f .app-win10.bak app.exe; trap - EXIT; fi

echo "== Vérifications des exécutables produits =="
python3 - "$VERSION" <<'PY'
import struct, sys
version = sys.argv[1]
for name, win7 in [(f"dist/CabinetPediatrie-Installation-{version}-Windows10-11.exe", False),
                   (f"dist/CabinetPediatrie-Installation-{version}-Windows7-8.exe", True)]:
    data = open(name, "rb").read()
    assert data[:2] == b"MZ", name
    pe = struct.unpack_from("<I", data, 0x3C)[0]
    assert data[pe:pe+4] == b"PE\0\0", name
    machine, nsections = struct.unpack_from("<HH", data, pe + 4)
    opt_size = struct.unpack_from("<H", data, pe + 20)[0]
    subsystem = struct.unpack_from("<H", data, pe + 24 + 68)[0]  # PE32+
    sections = []
    for i in range(nsections):
        off = pe + 24 + opt_size + i * 40
        sections.append(data[off:off+8].rstrip(b"\0").decode())
    assert machine == 0x8664, (name, hex(machine))          # amd64
    assert subsystem == 2, (name, subsystem)                # Windows GUI, pas de console
    assert ".rsrc" in sections, (name, sections)            # icône embarquée
    assert version.encode() in data, name
    if win7:
        # API Windows 8+ utilisée par Go >= 1.21 : doit être absente.
        assert b"GetSystemTimePreciseAsFileTime" not in data, name
    print(f"OK {name} : {len(data)} octets, amd64, GUI, icône .rsrc"
          + (", sans GetSystemTimePreciseAsFileTime" if win7 else ""))
PY

ls -lh dist/
echo "Terminé. Rappel : tester sur un vrai Windows 10/11 et, si possible, Windows 7/8 avant publication."
