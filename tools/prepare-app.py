import sys,argparse,json,os,platform,re,subprocess,tempfile
from pathlib import Path
parser=argparse.ArgumentParser()
parser.add_argument("app")
parser.add_argument("--state",type=Path,default=Path(os.getenv("XDG_CONFIG_HOME",Path.home()/".config"))/"homelabs")
parser.add_argument("--pull",action="store_true")
parser.add_argument("--bundled",action="store_true")
args=parser.parse_args()
items=json.loads((Path(__file__).resolve().parents[1]/"internal/httpapi/recipes.json").read_text())
if args.app=="all":
    if not (args.state/"account").is_file():
        parser.error("Periksa direktori state")
    failed=[]
    for app in items:
        if (args.state/"recipes"/(app+".lock")).exists():
            print(app,"sudah disiapkan, lock dipertahankan")
            continue
        cmd=[sys.executable,__file__,app,"--state",str(args.state)]
        if args.bundled:
            cmd.append("--bundled")
        if args.pull:
            cmd.append("--pull")
        if subprocess.run(cmd).returncode:
            failed.append(app)
        else:
            print(app,"siap")
    print("Perlu pemeriksaan",", ".join(failed) or "tidak ada")
    sys.exit(int(bool(failed)))
if args.app not in items or not (args.state/"account").is_file():
    parser.error("Periksa ID aplikasi dan state")
arch={"x86_64":"amd64","aarch64":"arm64","arm64":"arm64"}.get(platform.machine())
if not arch:
    parser.error("Arsitektur tidak didukung")
lock=dict(arch=arch,images={},values={})
for service in items[args.app]["services"].values():
    for v in service["env"].values():
        if v.startswith("$"):
            value=os.getenv(v[1:],"")
            if not re.fullmatch("[a-zA-Z0-9_+=@./:-]{1,8192}",value):
                parser.error("Periksa "+v[1:])
            lock["values"][v]=value
    ref=service["image"]
    if args.bundled:
        pins=json.loads((Path(__file__).resolve().parents[1]/"internal/httpapi/digests.json").read_text())
        hits=[pins.get(ref,{}).get(arch,"")]
    else:
        try:
            result=json.loads(subprocess.check_output(["docker","manifest","inspect",ref],timeout=180))
        except (OSError,ValueError,subprocess.SubprocessError):
            parser.error("Manifest tidak tersedia untuk "+ref)
        hits=[m["digest"] for m in result.get("manifests",[]) if m.get("platform",{}).get("os")=="linux" and m["platform"].get("architecture")==arch]
    if len(hits)!=1 or not re.fullmatch("sha256:[0-9a-f]{64}",hits[0]):
        parser.error("Manifest tidak cocok untuk "+ref)
    lock["images"][ref]=ref.rsplit(":",1)[0]+"@"+hits[0]
    if args.pull:
        cli=["docker"]
        socket=os.getenv("HL_DOCKER_SOCKET")
        if socket:
            if not socket.startswith("/"):
                parser.error("Periksa HL_DOCKER_SOCKET")
            cli.extend(["--host","unix://"+socket])
        try:
            subprocess.run(cli+["pull",lock["images"][ref]],timeout=1800,check=True)
        except (OSError,subprocess.SubprocessError):
            parser.error("Unduhan gagal untuk "+ref)
    print(ref,arch,hits[0])
folder=args.state/"recipes"
folder.mkdir(mode=0o700,exist_ok=True)
with tempfile.NamedTemporaryFile(dir=folder,mode="w",delete=False) as f:
    json.dump(lock,f)
    f.flush()
    os.fsync(f.fileno())
os.replace(f.name,folder/(args.app+".lock"))
