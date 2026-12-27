#!/usr/bin/env python3
"""Assemble Cabinet Pédiatrie + module médicaments v3 (section dédiée) (base AMM embarquée gzip+b64)."""
import base64, gzip, hashlib
base = open('/home/hatch/workspace/cabinet-medicaments/base-amm.json','rb').read()
b64 = base64.b64encode(gzip.compress(base, 9)).decode()
mod = open('/home/hatch/workspace/cabinet-medicaments/medicaments-v3.js',encoding='utf-8').read()
assert '__BASE_B64__' in mod
mod = mod.replace('__BASE_B64__', b64)
if '<script>' not in mod:  # v3 = JS brut (partagé avec Windows), à envelopper
    mod = '<!-- Cabinet Pédiatrie — module Médicaments v3, section dédiée + base AMM embarquée -->\n<script>\n' + mod + '\n</script>'
src = open('/home/hatch/workspace/user/files/index.html',encoding='utf-8').read()
assert src.rstrip().endswith('</html>')
pos = src.rfind('</body>')
web = src[:pos] + mod + '\n' + src[pos:]
open('/home/hatch/workspace/your_files/cabinet-pediatrie-medicaments.html','w',encoding='utf-8').write(web)
# asset APK = web + pont Android après meta viewport
bridge = open('/home/hatch/workspace/apk-cabinet-pediatrie/bridge.js',encoding='utf-8').read()
marker = '<meta name="viewport" content="width=device-width, initial-scale=1.0">'
assert marker in web
asset = web.replace(marker, marker + '\n' + bridge, 1)
open('/home/hatch/workspace/apk-cabinet-pediatrie/app/src/main/assets/index.html','w',encoding='utf-8').write(asset)
for name, s in [('base json', base.decode()), ('b64 gzip', b64), ('web html', web), ('apk asset', asset)]:
    print(name, len(s.encode()), 'sha256', hashlib.sha256(s.encode()).hexdigest()[:16])
print('web sans module == source:', web.replace(mod+'\n','',1)==src)
