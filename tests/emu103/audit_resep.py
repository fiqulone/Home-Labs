#!/usr/bin/env python3
import pathlib
import re
import sys

ROOT = pathlib.Path(__file__).resolve().parents[2]
fails = []


def check(label, ok):
    print(("PASS " if ok else "FAIL ") + label)
    if not ok:
        fails.append(label)


recipes_go = (ROOT / "internal/httpapi/recipes.go").read_text()
docker_go = (ROOT / "internal/httpapi/docker.go").read_text()
perm_go = (ROOT / "internal/httpapi/permissions.go").read_text()
probe_go = (ROOT / "tests/emu102/probe.go").read_text()

check("mysql healthcheck memakai kata sandi root dari env",
      'mysqladmin ping -h 127.0.0.1 -uroot -p\\"$$MYSQL_ROOT_PASSWORD\\"' in recipes_go)
check("mysql healthcheck tanpa autentikasi lama hilang",
      'probe = "mysqladmin ping -h 127.0.0.1 --silent"' not in recipes_go)
check("mysql healthcheck jendela panjang untuk TCG lambat",
      'id == "mysql"' in recipes_go and '"retries": 30' in recipes_go)
check("mongo healthcheck serverSelectionTimeoutMS eksplisit",
      "serverSelectionTimeoutMS=15000" in recipes_go)
check("grantDataUID generik ada di permissions.go",
      "func grantDataUID(dir string, uid uint32) bool" in perm_go)
check("grantPGAdmin tetap ada sebagai pembungkus 5050",
      "grantDataUID(dir, 5050)" in perm_go)
for rid, uid in (("gitea", 1000), ("pihole", 1000), ("jellyfin", 1500)):
    check("dataGrant %s uid %d di docker.go" % (rid, uid),
          '"%s": %d' % (rid, uid) in docker_go)
check("deploy memasang dataGrant saat locked",
      "dataGrants[id]" in docker_go)
check("probe mongo memakai serverSelectionTimeoutMS dan retry",
      "serverSelectionTimeoutMS" in probe_go and "mongoRetry" in probe_go)
check("probe qbittorrent memakai port selaras dan sandi sesi",
      "qbtLogRetry" in probe_go and 'env["WEBUI_PORT"] = strconv.Itoa(in.Port)' in recipes_go and "HostHeaderValidation" not in recipes_go)
check("probe paperless batas 40 menit melebihi panel 32 menit",
      "40 * time.Minute" in probe_go)

version_go = (ROOT / "internal/httpapi/version.go").read_text()
want = int(re.search(r"panelVersion = (\d+)", version_go).group(1))
installer = (ROOT / "tools/install.py").read_text()
check("versi installer sama dengan panel (%d)" % want,
      ("PANEL_VERSION = %d" % want) in installer)
check("UI Modules.vue sama dengan panel",
      ("Home Labs v%d · Linux" % want) in (ROOT / "web/src/Modules.vue").read_text())

print("audit103 fails=%d" % len(fails))
sys.exit(1 if fails else 0)
