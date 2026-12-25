#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
if [[ ${HL_LAB_DOCKER:-} != 1 || -z ${HL_DOCKER_SOCKET:-} || ! -S "$HL_DOCKER_SOCKET" ]];then
  printf '%s\n' 'Gunakan VM sekali pakai dengan HL_LAB_DOCKER=1 dan HL_DOCKER_SOCKET mengarah ke daemon Docker kosong.' >&2
  exit 2
fi
if [[ $# -ne 1 ]];then
  printf '%s\n' 'Pemakaian: bash tools/uji-resep.sh ID_APLIKASI' >&2
  exit 2
fi
export HL_TEST_VENDOR_APP="$1"
unset HL_TEST_MIRROR41
python3 - <<'PY'
from pathlib import Path
import json,os,sys
recipes=json.loads(Path('internal/httpapi/recipes.json').read_text())
app=os.environ['HL_TEST_VENDOR_APP']
if app=='cloudflaretunnel' and (not os.getenv('HL_TEST_TUNNEL_URL','').startswith('https://') or not 16<=len(os.getenv('HL_TEST_TUNNEL_MARKER',''))<=128):
    sys.exit('Siapkan URL uji dan penanda origin sebelum memasang konektor.')
if app not in recipes:
    sys.exit("Resep tidak tersedia.")
for service in recipes[app]['services'].values():
    for name in service['env'].values():
        if name.startswith('$') and not os.getenv(name[1:]):
            sys.exit("Variabel belum diisi: "+name[1:])
PY
docker --host "unix://$HL_DOCKER_SOCKET" compose version
containers=$(docker --host "unix://$HL_DOCKER_SOCKET" ps -aq)
if [[ -n "$containers" ]];then
  printf '%s\n' 'Daemon tidak kosong. Pengujian dibatalkan.' >&2
  exit 1
fi
go test -count=1 -buildvcs=false -timeout=36m -v -run '^TestVendor41$' ./internal/httpapi
