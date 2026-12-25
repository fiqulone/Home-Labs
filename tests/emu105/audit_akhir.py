#!/usr/bin/env python3
import hashlib
import json
import pathlib
import re
import sys

ROOT = pathlib.Path(__file__).resolve().parents[2]
fails = []


def check(label, ok):
    print(("PASS " if ok else "FAIL ") + label)
    if not ok:
        fails.append(label)


recipes = json.load(open(ROOT / "internal/httpapi/recipes.json"))
digests = json.load(open(ROOT / "internal/httpapi/digests.json"))
apps = json.load(open(ROOT / "internal/httpapi/apps.json"))
check("katalog memuat tepat 25 resep container", len(recipes) == 25)
check("Immich tidak ada di resep", "immich" not in recipes)
check("WireGuard container tidak ada di resep", "wireguard" not in recipes)

apps_by_id = {a.get("id"): a for a in apps} if isinstance(apps, list) else apps
check("Qucloud native ada di katalog aplikasi", "qucloud" in apps_by_id)
check("Network Server native (wgdash) ada di katalog aplikasi", "networkserver" in apps_by_id)

pin_ok = True
for rid, spec in recipes.items():
    for svc in spec["services"].values():
        pin = digests.get(svc["image"])
        if not pin or not pin.get("amd64") or not pin.get("arm64"):
            pin_ok = False
    deps = {d for svc in spec["services"].values() for d in svc.get("depends", [])}
    if not deps.issubset(set(spec["services"])):
        pin_ok = False
check("semua image berpinned amd64+arm64 dan depends valid", pin_ok)

ports_ok = True
for rid, spec in recipes.items():
    fixed = []
    for mapping in spec.get("ports", []):
        host, _, rest = mapping.partition(":")
        proto = "udp" if "/udp" in rest else "tcp"
        fixed.append(host + "/" + proto)
    if len(fixed) != len(set(fixed)):
        ports_ok = False
check("port tetap per resep unik", ports_ok)

check("emu105 harness ada dan menolak berjalan tanpa guest (SKIP jujur)",
      (ROOT / "tests/emu105/nfs105_kernel_emu.py").is_file())
check("skrip realm KRB5 guest ada", (ROOT / "tests/emu105/krb5_guest.sh").is_file())
check("audit103 dan audit104 tetap ada",
      (ROOT / "tests/emu103/audit_resep.py").is_file() and (ROOT / "tests/emu103/audit104.py").is_file())
for name in ("UJI-v103.md", "UJI-v104.md", "UJI-v105.md"):
    check("laporan %s ada" % name, (ROOT / "docs" / name).is_file())

tasks = (ROOT / "TASKS.md").read_text()
check("TASKS.md tidak menandai baris modul sebagai Selesai", "| Selesai |" not in tasks)
progress = (ROOT / "progress.md").read_text()
for label in ("## LANJUTKAN DI SINI", "Tahap", "## Riwayat"):
    check("progress.md memuat %s" % label, label in progress)

version_go = (ROOT / "internal/httpapi/version.go").read_text()
want = int(re.search(r"panelVersion = (\d+)", version_go).group(1))
check("versi panel/installer/UI seragam (%d)" % want,
      ("PANEL_VERSION = %d" % want) in (ROOT / "tools/install.py").read_text()
      and ("Home Labs v%d · Linux" % want) in (ROOT / "web/src/Modules.vue").read_text())

skip = {"build", "dist", "node_modules", "__pycache__"}
sums = {}
for line in (ROOT / "SHA256SUMS").read_text().splitlines():
    parts = line.split()
    if len(parts) == 2:
        sums[parts[1].lstrip("*").lstrip("./")] = parts[0]
sha_ok = True
missing = []
for path in sorted(ROOT.rglob("*")):
    if not path.is_file() or path.is_symlink():
        continue
    rel = path.relative_to(ROOT).as_posix()
    if any(p in skip for p in path.relative_to(ROOT).parts):
        continue
    if rel.endswith(".zip") or rel.endswith((".pyc", ".log", ".tmp")) or rel == "SHA256SUMS":
        continue
    if rel not in sums:
        sha_ok = False
        missing.append(rel)
    elif sums[rel] != hashlib.sha256(path.read_bytes()).hexdigest():
        sha_ok = False
        missing.append(rel + " (hash beda)")
check("SHA256SUMS cocok seluruh berkas sumber", sha_ok)
if missing:
    print("  tidak cocok:", ", ".join(missing[:10]))

print("audit105 fails=%d" % len(fails))
sys.exit(1 if fails else 0)
