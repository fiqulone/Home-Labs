#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
command -v python3 >/dev/null || { echo 'Python 3 diperlukan.' >&2; exit 2; }
exec python3 - "$@" <<'PY'
import os,re,sys
from pathlib import Path
try:
    from pygments.lexers import get_lexer_by_name
    from pygments.token import Comment
    from pygments.util import ClassNotFound
except ImportError:
    print('Pygments diperlukan untuk pemeriksaan. Pasang di lingkungan pengembangan dengan python3 -m pip install Pygments.',file=sys.stderr)
    raise SystemExit(2)
langs={'.go':'go','.vue':'vue','.ts':'typescript','.mts':'typescript','.cts':'typescript','.tsx':'typescript','.js':'javascript','.mjs':'javascript','.cjs':'javascript','.jsx':'jsx','.css':'css','.scss':'scss','.html':'html','.htm':'html','.sql':'sql','.sh':'bash','.bash':'bash','.py':'python','.yaml':'yaml','.yml':'yaml','.svg':'xml'}
skip={'.git','.venv','venv','node_modules','vendor','dist','build','coverage','arsip','__pycache__','.cache','.vite'}
def fail(e):
    print(e,file=sys.stderr)
    raise SystemExit(2)
def scan(path):
    if path.is_symlink():
        fail('Target berupa symlink: '+str(path))
    if path.is_file():
        if path.suffix.lower() not in langs: fail('Ekstensi tidak didukung: '+str(path))
        yield path
        return
    if not path.is_dir(): fail('Target tidak ditemukan: '+str(path))
    for base,dirs,files in os.walk(path,onerror=fail):
        dirs[:]=sorted(d for d in dirs if d not in skip)
        for name in sorted(files):
            p=Path(base)/name
            if p.is_symlink() or not p.is_file() or p.suffix.lower() not in langs: continue
            if p.parent==Path('.') and p.match('Home-Labs-*.html'): continue
            if name.endswith(('.min.js','.min.css','.gen.go')) or name in {'pnpm-lock.yaml','yarn.lock'}: continue
            yield p
def tokens(lang,text):
    def lex(name,source):
        return get_lexer_by_name(name,stripnl=False,ensurenl=False).get_tokens(source)
    try:
        stream=lex(lang,text)
    except ClassNotFound:
        if lang!='vue': raise
        pos=0
        for block in re.finditer(r'^<(script|style)\b([^>]*)>(.*?)^</\1\s*>',text,re.M|re.S):
            yield from lex('html',text[pos:block.start(3)])
            kind,attrs,body=block.groups()
            match=re.search(r'''\blang=["']([^"']+)["']''',attrs)
            name=match[1] if match else ('javascript' if kind=='script' else 'css')
            yield from lex(name,body)
            pos=block.end(3)
        yield from lex('html',text[pos:])
    else:
        yield from stream
def run():
    paths=sorted(set(p for root in sys.argv[1:] or ['.'] for p in scan(Path(root))))
    issues=0
    production=0
    for p in paths:
        lang=langs[p.suffix.lower()]
        text=p.read_text(encoding='utf-8-sig')
        if lang in ('go','typescript','vue','javascript','tsx','jsx','css','scss','html','sql'): production+=1
        line=1
        for tok,value in tokens(lang,text):
            n=line
            line+=value.count('\n')
            if tok not in Comment or tok in Comment.Preproc or not value.strip(): continue
            if n==1 and value.startswith('#!'): continue
            if lang=='go' and re.match(r'//go:(?:build|embed)\s+\S',value): continue
            issues+=1
            print(f'{p}:{n}: komentar {lang}')
    print(f'{len(paths)} berkas diperiksa, {issues} komentar.')
    if not production: print('Tidak ada sumber Go atau web yang diperiksa.')
    if not paths: return 2
    return int(issues>0)
try:
    result=run()
except Exception as exc:
    fail(exc)
raise SystemExit(result)
PY
