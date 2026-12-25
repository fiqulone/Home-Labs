from pathlib import Path
from zipfile import ZipFile
import hashlib
import re
import sys

root=Path(__file__).resolve().parents[2]
with ZipFile(sys.argv[1]) as old:
    html={p.relative_to(root).as_posix() for p in root.rglob("*.html") if p.parent in (root,root/"arsip")}
    originals={n.removeprefix("./"):n for n in old.namelist() if n.endswith(".html") and not n.startswith("web/")}
    assert len(html)==34 and html==originals.keys()
    for name,key in originals.items():
        assert (root/name).read_bytes()==old.read(key),name
    for name in ["digests.json","recipes.json","apps.json"]:
        key="internal/httpapi/"+name
        assert (root/key).read_bytes()==old.read(key)
    for arch,machine in [("amd64",62),("arm64",183)]:
        rel="build/homelabs-linux-"+arch
        data=(root/rel).read_bytes()
        assert data[:4]==b"\x7fELF" and int.from_bytes(data[18:20],"little")==machine
        assert hashlib.sha256(old.read(rel)).hexdigest() in (root/"tools/install.py").read_text()
        assets=[p for p in (root/"web/dist").rglob("*") if p.is_file()]
        assert assets and all(p.read_bytes() and p.read_bytes() in data for p in assets)
        assert b"Home Labs v51" in data
        print(arch,len(assets),"aset tertanam")
    table=(root/"docs/CAKUPAN-v51.md").read_text()
    def routes(t):
        return re.findall(r"^\| (GET|POST|PATCH|DELETE) \| `(/_core/[^`]+)`",t,re.M)
    assert len(set(routes(table)))==len(routes(table))==118
    assert sorted(routes(table))==sorted(routes((root/"docs/PENAMAAN-API.md").read_text()))
print("34 HTML, katalog, resep, digest dan rute sesuai")
