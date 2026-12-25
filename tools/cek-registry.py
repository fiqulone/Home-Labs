import concurrent.futures
import hashlib
import argparse
import re
import json
import urllib.parse
import urllib.request
from pathlib import Path

parser=argparse.ArgumentParser()
parser.add_argument("--config",action="store_true",help="Periksa blob konfigurasi, arsitektur, pengguna, port dan volume")
args=parser.parse_args()

class Redirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self,req,fp,code,msg,headers,newurl):
        if not newurl.startswith("https://"):
            raise ValueError("Pengalihan tidak aman")
        request=super().redirect_request(req,fp,code,msg,headers,newurl)
        if request and request.host!=req.host:
            request.remove_header("Authorization")
        return request

base = Path(__file__).resolve().parents[1] / "internal/httpapi"
pins = json.loads((base/"digests.json").read_text())
recipes = json.loads((base/"recipes.json").read_text())
refs = {s["image"] for r in recipes.values() for s in r["services"].values()}
if refs != set(pins):
    raise SystemExit("Daftar image dan digest tidak sesuai.")

def fetch(url, headers, expected=None):
    with urllib.request.build_opener(Redirect).open(urllib.request.Request(url, headers=headers),timeout=25) as res:
        data = res.read(4194305)
    if len(data)>4194304 or expected and "sha256:"+hashlib.sha256(data).hexdigest()!=expected:
        raise ValueError("Isi manifest tidak sesuai digest")
    return json.loads(data)

def inspect(ref):
    try:
        repo,tag = ref.rsplit(":",1)
        gh = repo.startswith("ghcr.io/")
        host = "ghcr.io" if gh else "registry-1.docker.io"
        repo = repo.removeprefix("ghcr.io/") if "/" in repo else "library/"+repo
        auth = "https://ghcr.io/token" if gh else "https://auth.docker.io/token"
        query = urllib.parse.urlencode(dict(service="ghcr.io" if gh else "registry.docker.io",scope="repository:"+repo+":pull"))
        token = fetch(auth+"?"+query,{})["token"]
        headers = {"Authorization":"Bearer "+token,"Accept":"application/vnd.oci.image.index.v1+json, application/vnd.docker.distribution.manifest.list.v2+json, application/vnd.oci.image.manifest.v1+json, application/vnd.docker.distribution.manifest.v2+json"}
        path = "https://"+host+"/v2/"+repo+"/manifests/"
        index = fetch(path+tag,headers)
        report = []
        for arch in ("amd64","arm64"):
            match = [m["digest"] for m in index["manifests"] if m.get("platform",{}).get("os")=="linux" and m["platform"].get("architecture")==arch]
            if len(match)!=1:
                raise ValueError("Arsitektur ambigu atau hilang")
            pin = pins[ref][arch]
            if not re.fullmatch("sha256:[0-9a-f]{64}",pin):
                raise ValueError("Format digest")
            manifest = fetch(path+pin,headers,pin)
            if not manifest.get("layers") or not manifest.get("config",{}).get("digest"):
                raise ValueError("Manifest tidak lengkap")
            report.append(arch+(" cocok" if match[0]==pin else " tag berubah"))
            if args.config:
                config=manifest["config"]["digest"]
                if not re.fullmatch("sha256:[0-9a-f]{64}",config):
                    raise ValueError("Format konfigurasi")
                blob=fetch("https://"+host+"/v2/"+repo+"/blobs/"+config,{"Authorization":"Bearer "+token},config)
                if blob.get("architecture")!=arch or blob.get("os")!="linux":
                    raise ValueError("Arsitektur salah")
                details=blob["config"]
                report[-1]+=" "+json.dumps([details.get("User") or "default",sorted(details.get("ExposedPorts") or {}),sorted(details.get("Volumes") or {})])
        return ref+" "+", ".join(report),True
    except Exception as e:
        return ref+" belum terverifikasi "+type(e).__name__+" "+str(getattr(e,"code","")),False

with concurrent.futures.ThreadPoolExecutor(max_workers=6) as pool:
    results = list(pool.map(inspect,sorted(refs)))
for line,ok in results:
    print(line)
raise SystemExit(int(not all(ok for line,ok in results)))
