#!/bin/bash
# Cabinet Pédiatrie — APK Android hors-ligne.
# Leçons du jeu Dr Mhiri v1 (échec d'installation HONOR) appliquées :
# resources.arsc NON compressé (-0 arsc), assets/dex stockés, zipalign avant
# signature, signature v1+v2+v3, vérifications apksigner/zipalign/badging.
set -e
cd "$(dirname "$0")"
export JAVA_HOME=$PWD/toolchain/jdk-17.0.21.1+2
export PATH=$JAVA_HOME/bin:$PATH
BT=$PWD/toolchain/android-sdk/build-tools/34.0.0
AJAR=$PWD/toolchain/android-sdk/platforms/android-34/android.jar
SRC=~/workspace/user/files/index.html

# Asset = application d'origine intacte + pont Android injecté après <head>.
# Aucune logique métier touchée ; empreintes rapportées pour preuve.
python3 - <<'PY'
src = open('/home/hatch/workspace/user/files/index.html', encoding='utf-8').read()
bridge = open('bridge.js', encoding='utf-8').read()
marker = '<meta name="viewport" content="width=device-width, initial-scale=1.0">'
assert marker in src, 'marqueur head introuvable'
out = src.replace(marker, marker + '\n' + bridge, 1)
assert out.count('AndroidBridge') >= 3 and len(out) > len(src)
open('app/src/main/assets/index.html', 'w', encoding='utf-8').write(out)
import hashlib
print('source sha256 :', hashlib.sha256(src.encode()).hexdigest())
print('asset  sha256 :', hashlib.sha256(out.encode()).hexdigest())
print('asset sans pont == source :',
      out.replace('\n' + bridge, '', 1) == src)
PY

rm -rf build && mkdir -p build/compiled build/classes build/dex
$BT/aapt2 compile --dir app/src/main/res -o build/compiled/res.zip
$BT/aapt2 link -o build/unsigned.apk -I $AJAR --manifest app/src/main/AndroidManifest.xml \
  -A app/src/main/assets -0 arsc build/compiled/res.zip
javac -encoding UTF-8 -source 17 -target 17 -cp $AJAR -d build/classes \
  app/src/main/java/tn/drmhiri/cabinet/MainActivity.java
$BT/d8 --lib $AJAR --min-api 26 --output build/dex \
  build/classes/tn/drmhiri/cabinet/MainActivity.class \
  'build/classes/tn/drmhiri/cabinet/MainActivity$Bridge.class' \
  'build/classes/tn/drmhiri/cabinet/MainActivity$1.class' \
  'build/classes/tn/drmhiri/cabinet/MainActivity$2.class' \
  'build/classes/tn/drmhiri/cabinet/MainActivity$3.class'
python3 - <<'PY'
import zipfile
zin = zipfile.ZipFile('build/unsigned.apk')
zout = zipfile.ZipFile('build/withdex.apk', 'w', zipfile.ZIP_DEFLATED)
for item in zin.infolist():
    data = zin.read(item.filename)
    comp = zipfile.ZIP_STORED if item.filename.startswith('assets/') \
        or item.filename == 'resources.arsc' else zipfile.ZIP_DEFLATED
    zout.writestr(item.filename, data, compress_type=comp)
zout.writestr('classes.dex', open('build/dex/classes.dex','rb').read(),
              compress_type=zipfile.ZIP_STORED)
zout.close(); zin.close()
PY
$BT/zipalign -f -p 4 build/withdex.apk build/aligned.apk
mkdir -p ~/workspace/your_files
$BT/apksigner sign --ks debug.keystore --ks-pass pass:android --key-pass pass:android \
  --v1-signing-enabled true --v2-signing-enabled true --v3-signing-enabled true \
  --out ~/workspace/your_files/cabinet-pediatrie.apk build/aligned.apk
echo '=== apksigner verify ==='
$BT/apksigner verify --verbose ~/workspace/your_files/cabinet-pediatrie.apk
echo '=== zipalign check ==='
$BT/zipalign -c -v 4 ~/workspace/your_files/cabinet-pediatrie.apk | grep -E 'resources.arsc|classes.dex|assets/index.html|Verification'
echo '=== badging ==='
$BT/aapt2 dump badging ~/workspace/your_files/cabinet-pediatrie.apk
echo '=== permissions ==='
$BT/aapt2 dump permissions ~/workspace/your_files/cabinet-pediatrie.apk || true
ls -la ~/workspace/your_files/cabinet-pediatrie.apk
echo BUILD_OK
