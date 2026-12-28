#!/usr/bin/env python3
"""Construit Cabinet Pédiatrie.app (macOS universel Intel + Apple Silicon)
depuis Linux : compilation croisée Go, binaire universel (fat Mach-O)
assemblé ici faute de lipo, icône .icns depuis le PNG 1024, bundle .app,
archive zip préservant les permissions d'exécution."""
import io, os, plistlib, struct, subprocess, sys, zipfile
from PIL import Image

REPO = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
ROOT = os.path.expanduser('~/workspace/cabinet-pediatrie-multiposte')
SRC = os.path.join(REPO, 'server')
OUT = os.path.join(REPO, 'scripts', 'macos-build')
GO = os.path.join(ROOT, 'toolchain', 'go', 'bin', 'go')
ICON = os.path.expanduser('~/workspace/your_files/cabinet-pediatrie-icon-1024.png')
APP = os.path.join(OUT, 'Cabinet Pédiatrie.app')
VERSION = '1.5.4'

os.makedirs(OUT, exist_ok=True)
env = dict(os.environ, CGO_ENABLED='0', GOOS='darwin',
           GOCACHE=os.path.join(ROOT, 'toolchain', 'gocache'),
           GOPATH=os.path.join(ROOT, 'toolchain', 'gopath'),
           GOFLAGS='-mod=mod', GOPROXY='off')

bins = {}
for arch in ('amd64', 'arm64'):
    out = os.path.join(OUT, f'cabinet-darwin-{arch}')
    r = subprocess.run([GO, 'build', '-trimpath', '-ldflags=-s -w', '-o', out, '.'],
                       cwd=SRC, env=dict(env, GOARCH=arch),
                       capture_output=True, text=True)
    print(arch, r.returncode, r.stderr.strip()[-500:])
    if r.returncode: sys.exit(1)
    bins[arch] = open(out, 'rb').read()
    print(' ', arch, len(bins[arch]), 'octets')

# --- Binaire universel (fat Mach-O), format documenté par Apple ---
# En-tête fat big-endian : magic 0xCAFEBABE, nfat_arch, puis par tranche
# cputype, cpusubtype, offset, size, align (2^align). Les tranches sont
# alignées à 2^14 (16 Ko), exigence des pages Apple Silicon.
CPU = {'amd64': (0x01000007, 3), 'arm64': (0x0100000C, 0)}
ALIGN = 14
header_size = 8 + 20 * len(bins)
offset = (header_size + (1 << ALIGN) - 1) // (1 << ALIGN) * (1 << ALIGN)
entries, blobs = [], []
for arch, data in bins.items():
    entries.append((arch, offset, len(data)))
    blobs.append((offset, data))
    offset += len(data)
    offset = (offset + (1 << ALIGN) - 1) // (1 << ALIGN) * (1 << ALIGN)
fat = bytearray(offset)
struct.pack_into('>II', fat, 0, 0xCAFEBABE, len(bins))
for i, (arch, off, size) in enumerate(entries):
    cpu, sub = CPU[arch]
    struct.pack_into('>IIIII', fat, 8 + 20 * i, cpu, sub, off, size, ALIGN)
for off, data in blobs:
    fat[off:off + len(data)] = data
# Vérification : relire l'en-tête et contrôler les magics Mach-O 64 bits.
magic, n = struct.unpack_from('>II', fat, 0)
assert magic == 0xCAFEBABE and n == 2
for i in range(n):
    cpu, sub, off, size, al = struct.unpack_from('>IIIII', fat, 8 + 20 * i)
    assert off % (1 << al) == 0
    m = struct.unpack_from('<I', fat, off)[0]
    assert m == 0xFEEDFACF, hex(m)  # MH_MAGIC_64 little-endian
    print(f'  tranche cpu={cpu:#x} offset={off} size={size} align=2^{al} magic OK')
print('binaire universel :', len(fat), 'octets')

# --- Icône .icns (chunks PNG) ---
img = Image.open(ICON).convert('RGBA')
chunks = [(b'ic07', 128), (b'ic08', 256), (b'ic09', 512), (b'ic10', 1024),
          (b'ic11', 32), (b'ic12', 64), (b'ic13', 256), (b'ic14', 512)]
body = b''
for tag, size in chunks:
    buf = io.BytesIO()
    img.resize((size, size), Image.LANCZOS).save(buf, 'PNG')
    png = buf.getvalue()
    body += tag + struct.pack('>I', len(png) + 8) + png
icns = b'icns' + struct.pack('>I', len(body) + 8) + body
print('icns :', len(icns), 'octets')

# --- Bundle .app ---
macos_dir = os.path.join(APP, 'Contents', 'MacOS')
res_dir = os.path.join(APP, 'Contents', 'Resources')
os.makedirs(macos_dir, exist_ok=True)
os.makedirs(res_dir, exist_ok=True)
exe = os.path.join(macos_dir, 'CabinetPediatrie')
open(exe, 'wb').write(fat)
os.chmod(exe, 0o755)
open(os.path.join(res_dir, 'AppIcon.icns'), 'wb').write(icns)
open(os.path.join(APP, 'Contents', 'PkgInfo'), 'w').write('APPL????')
plist = {
    'CFBundleName': 'Cabinet Pédiatrie',
    'CFBundleDisplayName': 'Cabinet Pédiatrie',
    'CFBundleExecutable': 'CabinetPediatrie',
    'CFBundleIdentifier': 'tn.drmhiri.cabinetpediatrie',
    'CFBundleIconFile': 'AppIcon',
    'CFBundlePackageType': 'APPL',
    'CFBundleShortVersionString': VERSION,
    'CFBundleVersion': VERSION,
    'LSMinimumSystemVersion': '10.13',
    'NSHighResolutionCapable': True,
    'NSLocalNetworkUsageDescription':
        "Cabinet Pédiatrie partage les rendez-vous avec le poste secrétaire "
        "sur le réseau local du cabinet, uniquement si vous activez le partage.",
    'NSHumanReadableCopyright': 'Dr MHIRI Kais — application libre et gratuite',
}
with open(os.path.join(APP, 'Contents', 'Info.plist'), 'wb') as f:
    plistlib.dump(plist, f)
print('bundle :', APP)

# --- Zip préservant les permissions (indispensable pour l'exécutable) ---
zip_path = os.path.expanduser(
    '~/workspace/your_files/CabinetPediatrie-macOS-1.5.4.zip')
with zipfile.ZipFile(zip_path, 'w', zipfile.ZIP_DEFLATED) as z:
    for dirpath, _, files in os.walk(APP):
        for fn in files:
            full = os.path.join(dirpath, fn)
            arc = os.path.relpath(full, OUT)
            zi = zipfile.ZipInfo(arc)
            zi.external_attr = (os.stat(full).st_mode & 0xFFFF) << 16
            zi.compress_type = zipfile.ZIP_DEFLATED
            z.writestr(zi, open(full, 'rb').read())
print('zip :', zip_path, os.path.getsize(zip_path), 'octets')
# Contrôle du zip : permission exécutable conservée sur le binaire.
with zipfile.ZipFile(zip_path) as z:
    for info in z.infolist():
        mode = info.external_attr >> 16
        print(' ', oct(mode), info.filename, info.file_size)
        if info.filename.endswith('MacOS/CabinetPediatrie'):
            assert mode & 0o111, 'exécutable non exécutable dans le zip !'
print('OK')
