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


docker_go = (ROOT / "internal/httpapi/docker.go").read_text()
fleet_go = (ROOT / "internal/httpapi/fleet.go").read_text()
detail = (ROOT / "web/src/FleetDetail.vue").read_text()
stats_test = (ROOT / "internal/httpapi/v61c_test.go").read_text()

check("pullCompose mencoba 5 kali", "attempt < 5" in docker_go)
check("pullDelay backoff eksponensial terpusat", "func pullDelay(attempt int) time.Duration" in docker_go)
check("pullDelay 3/6/12/24 detik", "3<<(attempt-1)" in docker_go)
check("stats tidak gagal hanya karena memory_stats kosong rootless",
      "typed.Memory == nil" not in fleet_go.split("return nil, false")[0][-2000:])
check("stats melaporkan memoryAvailable", '"memoryAvailable"' in fleet_go)
check("stats melaporkan pids dan pidsAvailable", '"pidsAvailable"' in fleet_go and "pids_stats" in fleet_go)
check("CPU tetap wajib pada stats", "typed.CPU.Usage.TotalUsage == nil" in fleet_go)
check("UI menampilkan RAM tak tersedia, bukan angka palsu", "memoryAvailable" in detail)
check("tes v61c diselaraskan: 7 kunci dan memory kosong bukan 502",
      "len(got) != 7" in stats_test and '"memory_stats":{}}`' not in stats_test)
check("socket() cadangan XDG_RUNTIME_DIR untuk sesi user rootless",
      "XDG_RUNTIME_DIR" in docker_go and "/docker.sock" in docker_go)
check("socket env tetap didahulukan", 'os.Getenv("HL_DOCKER_SOCKET")' in docker_go)

version_go = (ROOT / "internal/httpapi/version.go").read_text()
want = int(re.search(r"panelVersion = (\d+)", version_go).group(1))
check("versi installer/UI sama dengan panel (%d)" % want,
      ("PANEL_VERSION = %d" % want) in (ROOT / "tools/install.py").read_text()
      and ("Home Labs v%d · Linux" % want) in (ROOT / "web/src/Modules.vue").read_text())

print("audit104 fails=%d" % len(fails))
sys.exit(1 if fails else 0)
