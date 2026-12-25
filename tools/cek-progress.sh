#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
command -v python3 >/dev/null || { echo 'Python 3 diperlukan.' >&2; exit 2; }
exec python3 - "$@" <<'PY'
import hashlib,os,sys
from pathlib import Path
def fail(e):
    print(e,file=sys.stderr)
    raise SystemExit(2)
if sys.argv[1:] not in ([],['--catat']): fail('Pemakaian: bash tools/cek-progress.sh [--catat]')
doc=Path('progress.md')
if not doc.is_file() or doc.is_symlink(): fail('progress.md tidak tersedia.')
text=doc.read_text(encoding='utf-8')
key='## Sidik pemeriksaan'
if text.count(key)!=1: fail('Bagian sidik pemeriksaan tidak valid.')
body,old=text.split(key)
for label in ['## LANJUTKAN DI SINI','Tahap','Status','Terakhir selesai','Langkah berikutnya','Berkas utama','Verifikasi','Kendala','## Riwayat']:
    if label not in body: fail('Bagian hilang: '+label)
skip={'.git','.venv','venv','node_modules','vendor','dist','build','coverage','__pycache__','.cache','.vite','.idea','.vscode'}
h=hashlib.sha256()
for base,dirs,files in os.walk('.',onerror=fail):
    dirs[:]=sorted(d for d in dirs if d not in skip)
    for name in sorted(files):
        p=Path(base)/name
        if p in (doc,Path('SHA256SUMS')) or name in {'.DS_Store','Thumbs.db'} or name.startswith('.env') or p.suffix in {'.zip','.log','.tmp','.pyc'}: continue
        if p.is_symlink() or not p.is_file(): continue
        h.update(os.fsencode(str(p))+b'\0')
        h.update(hashlib.sha256(p.read_bytes()).digest())
project=h.hexdigest()
note=hashlib.sha256(body.encode()).hexdigest()
stamp=f'\n\nProyek `{project}`\n\nCatatan `{note}`\n'
if old==stamp:
    print('progress.md sesuai dengan snapshot proyek.')
    raise SystemExit(0)
if len(sys.argv)==1:
    sys.exit('Proyek atau progress.md berubah. Tinjau pekerjaan, perbarui catatan lalu jalankan bash tools/cek-progress.sh --catat.')
if note in old and project not in old:
    sys.exit('Perbarui isi progress.md sebelum mencatat perubahan proyek.')
doc.write_text(body+key+stamp,encoding='utf-8')
print('Sidik pemeriksaan diperbarui.')
PY
