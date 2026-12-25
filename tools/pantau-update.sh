#!/usr/bin/env bash
set -eu
umask 077
if [[ $# != 2 || $1 != --all || ! -d $2 ]]; then
 echo 'Pemakaian: bash pantau-update.sh --all DIREKTORI_LAPORAN' >&2
 exit 2
fi
base=$(cd "$(dirname "$0")" && pwd)
out=$(cd "$2" && pwd)
tmp=$(mktemp -d "$out/.check.XXXXXXXX")
trap 'rm -rf "$tmp"' EXIT
trap 'exit 0' TERM INT
while true; do
 if bash "$base/cek-update.sh" --all >"$tmp/update.json"; then
   mv -f "$tmp/update.json" "$out/update.json"
   echo "Laporan diperbarui $(date -Is)"
 else
   echo "Pemeriksaan gagal $(date -Is). Laporan lama dipertahankan." >&2
 fi
 sleep 21600
done
