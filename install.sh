#!/usr/bin/env bash
set -euo pipefail

RELEASE_VERSION=1.1.22
HL_VERSION="${HL_VERSION:-$RELEASE_VERSION}"
HL_VERSION="${HL_VERSION#v}"
HL_PORT="${HL_PORT:-8787}"
HL_PREFIX="${HL_PREFIX:-/opt/homelabs}"
HL_STATE="${HL_STATE:-/var/lib/homelabs}"
HL_BIND="${HL_BIND:-}"
HL_DOWNLOAD_URL="${HL_DOWNLOAD_URL:-}"
HL_RELEASE_BASE="${HL_RELEASE_BASE:-https://github.com/fiqulone/Home-Labs/releases/download}"
HL_PACKAGE="${HL_PACKAGE:-}"
HL_NO_SYSTEMD="${HL_NO_SYSTEMD:-0}"
HL_HOME="${HL_HOME:-/HOME}"
HL_NO_FILES="${HL_NO_FILES:-0}"
HL_NO_DOCKER="${HL_NO_DOCKER:-0}"
HL_SKIP_DEPS="${HL_SKIP_DEPS:-0}"
HL_BIN_DIR="${HL_BIN_DIR:-/usr/local/bin}"
HL_UNIT_DIR="${HL_UNIT_DIR:-/etc/systemd/system}"

if [ -t 1 ]; then
  BIRU=$'\033[1;34m'; BIRU_MUDA=$'\033[1;36m'; PUTIH=$'\033[1;37m'
  HIJAU=$'\033[1;32m'; KUNING=$'\033[1;33m'; MERAH=$'\033[1;31m'; REDUP=$'\033[2m'; RESET=$'\033[0m'
else
  BIRU=''; BIRU_MUDA=''; PUTIH=''; HIJAU=''; KUNING=''; MERAH=''; REDUP=''; RESET=''
fi

ok()   { printf '[ %sOK%s ] %s\n' "$HIJAU" "$RESET" "$1"; }
info() { printf '[ %sINFO%s ] %s\n' "$BIRU_MUDA" "$RESET" "$1"; }
warn() { printf '[ %sPERINGATAN%s ] %s\n' "$KUNING" "$RESET" "$1"; }
gagal() { printf '[ %sGAGAL%s ] %s\n' "$MERAH" "$RESET" "$1" >&2; exit 1; }

DOCKER_SIAP=0
pasang_dependensi() {
  DOCKER_SIAP=0
  if [ "$HL_SKIP_DEPS" = "1" ]; then
    if [ "$HL_NO_DOCKER" != "1" ] && [ -S /run/docker.sock ]; then DOCKER_SIAP=1; fi
    info "Pemasangan dependensi dilewati (HL_SKIP_DEPS=1)."
    return 0
  fi
  if [ "$HL_NO_DOCKER" != "1" ] && [ -S /run/docker.sock ]; then DOCKER_SIAP=1; fi
  if [ "$HL_NO_SYSTEMD" = "1" ]; then
    info "Mode tanpa systemd: dependensi sistem tidak dipasang otomatis."
    return 0
  fi
  if [ "$(id -u)" -ne 0 ]; then
    warn "Dependensi sistem perlu root. Pasang manual: Docker Engine, plugin Compose, util-linux, curl, ca-certificates."
    return 0
  fi
  if ! command -v apt-get >/dev/null 2>&1; then
    if [ "$DOCKER_SIAP" = "1" ]; then
      ok "Docker Engine ditemukan        : /run/docker.sock"
    else
      warn "apt-get tidak ditemukan. Pasang manual: Docker Engine, plugin Compose, util-linux, curl, ca-certificates."
    fi
    return 0
  fi
  local kompos="" kandidat
  if [ "$HL_NO_DOCKER" != "1" ]; then
    for kandidat in docker-compose-v2 docker-compose; do
      if apt-cache show "$kandidat" >/dev/null 2>&1; then kompos="$kandidat"; break; fi
    done
  fi
  local paket=(util-linux iproute2 curl ca-certificates smartmontools unzip wireguard-tools openvpn)
  if [ "$HL_NO_DOCKER" != "1" ]; then
    paket+=(docker.io)
    if [ -n "$kompos" ]; then paket+=("$kompos"); fi
  fi
  info "Memasang dependensi sistem: ${paket[*]} ..."
  apt-get update -qq || warn "apt-get update gagal, mencoba memakai indeks paket yang ada."
  DEBIAN_FRONTEND=noninteractive apt-get install -y -qq "${paket[@]}" || warn "Sebagian dependensi gagal dipasang. Periksa jaringan dan indeks paket, lalu jalankan ulang installer."
  if [ "$HL_NO_DOCKER" = "1" ]; then
    info "Docker dilewati (HL_NO_DOCKER=1), Container memakai socket yang diatur operator."
    return 0
  fi
  if ! command -v dockerd >/dev/null 2>&1; then
    warn "dockerd tidak ditemukan setelah pemasangan. Pasang Docker Engine manual, lalu jalankan ulang installer."
    return 0
  fi
  systemctl enable --now docker >/dev/null 2>&1 || warn "Layanan docker gagal dimulai saat pemasangan. Periksa: systemctl status docker"
  local i
  for i in $(seq 1 30); do
    if [ -S /run/docker.sock ]; then break; fi
    sleep 1
  done
  if [ -S /run/docker.sock ]; then
    DOCKER_SIAP=1
    ok "Docker Engine siap               : /run/docker.sock"
  else
    DOCKER_SIAP=0
    warn "Socket /run/docker.sock belum muncul. Periksa: systemctl status docker"
  fi
  if command -v docker >/dev/null 2>&1 && docker compose version >/dev/null 2>&1; then
    ok "Plugin Compose siap             : $(docker compose version 2>/dev/null | head -1)"
  else
    warn "Plugin docker compose belum berfungsi. Periksa: docker compose version"
  fi
  return 0
}

buka_port_panel() {
  if [ "$HL_NO_SYSTEMD" = "1" ]; then return 0; fi
  if command -v ufw >/dev/null 2>&1 && ufw status 2>/dev/null | grep -q "Status: active"; then
    if ufw allow proto tcp from any to "$HL_BIND" port "$HL_PORT" comment 'Home Labs' >/dev/null 2>&1; then
      ok "Firewall (ufw) dibuka          : $HL_BIND:$HL_PORT/tcp"
    else
      warn "Aturan ufw untuk $HL_BIND:$HL_PORT gagal dibuat. Buka port itu secara manual bila panel tidak terjangkau."
    fi
    return 0
  fi
  if command -v firewall-cmd >/dev/null 2>&1 && firewall-cmd --state 2>/dev/null | grep -q running; then
    if firewall-cmd --permanent "--add-rich-rule=rule family=ipv4 destination address=$HL_BIND/32 port protocol=tcp port=$HL_PORT accept" >/dev/null 2>&1 && firewall-cmd --reload >/dev/null 2>&1; then
      ok "Firewall (firewalld) dibuka    : $HL_BIND:$HL_PORT/tcp"
    else
      warn "Aturan firewalld untuk $HL_BIND:$HL_PORT gagal dibuat. Buka port itu secara manual bila panel tidak terjangkau."
    fi
    return 0
  fi
  info "Firewall ufw/firewalld tidak aktif, aturan port tidak diubah."
  return 0
}

banner() {
  printf '%s' "$BIRU"
  cat <<'EOF'
  _   _  ___  __  __ _____   _        _    ____  ____
 | | | |/ _ \|  \/  | ____| | |      / \  | __ )| ___|
 | |_| | | | | |\/| |  _|   | |     / _ \ |  _ \\___ \
 |  _  | |_| | |  | | |___  | |___ / ___ \| |_) |___) |
 |_| |_|\___/|_|  |_|_____| |_____/_/   \_\____/|____/
EOF
  printf '%s        %sby bangfiqul%s %s· panel server rumahan v%s%s\n\n' \
    "$RESET" "$PUTIH" "$RESET" "$REDUP" "$HL_VERSION" "$RESET"
}

banner

case "$(uname -m)" in
  x86_64|amd64) ARCH=amd64 ;;
  aarch64|arm64) ARCH=arm64 ;;
  *) gagal "Arsitektur $(uname -m) belum didukung, perlu x86_64 atau ARM64." ;;
esac
ok "Arsitektur perangkat : $(uname -m)"

[ "$(uname -s)" = "Linux" ] || gagal "Home Labs hanya untuk Linux."
ok "Sistem operasi       : Linux"

DISTRO="linux"
if [ -r /etc/os-release ]; then
  DISTRO=$(. /etc/os-release; printf '%s' "${ID:-linux}")
fi
ok "Distribusi Linux     : $DISTRO"

MEM_KB=$(awk '/^MemTotal:/ {print $2}' /proc/meminfo 2>/dev/null || echo 0)
if [ "${MEM_KB:-0}" -ge 524288 ]; then
  ok "Memori cukup         : $((MEM_KB / 1024)) MB"
else
  warn "Memori terdeteksi $((MEM_KB / 1024)) MB, disarankan minimal 512 MB."
fi

DISK_DIR="$HL_PREFIX"
while [ ! -d "$DISK_DIR" ] && [ "$DISK_DIR" != "/" ]; do DISK_DIR=$(dirname "$DISK_DIR"); done
DISK_KB=$(df -Pk "$DISK_DIR" 2>/dev/null | awk 'NR==2 {print $4}' || echo 0)
if [ "${DISK_KB:-0}" -ge 1048576 ]; then
  ok "Ruang disk cukup     : $((DISK_KB / 1024)) MB kosong"
else
  warn "Ruang disk kosong $((DISK_KB / 1024)) MB, disarankan minimal 1 GB."
fi

if [ -z "$HL_BIND" ]; then
  HL_BIND=$(ip -4 route get 1.1.1.1 2>/dev/null | awk '{for(i=1;i<=NF;i++) if($i=="src") print $(i+1)}' | head -1)
  [ -n "$HL_BIND" ] || HL_BIND=$(hostname -I 2>/dev/null | awk '{print $1}')
  [ -n "$HL_BIND" ] || HL_BIND="127.0.0.1"
fi
case "$HL_BIND" in
  10.*|192.168.*|172.1[6-9].*|172.2[0-9].*|172.3[01].*|127.*) ;;
  *) gagal "Alamat $HL_BIND bukan IP jaringan lokal. Atur HL_BIND ke IP LAN perangkat ini." ;;
esac
ok "Alamat jaringan lokal: $HL_BIND"

if [ "$(id -u)" -ne 0 ] && [ "$HL_NO_SYSTEMD" != "1" ]; then
  gagal "Jalankan dengan sudo: curl -fsSL <alamat>/install.sh | sudo bash"
fi

pasang_dependensi

SCRIPT_DIR=""
if [ -n "${BASH_SOURCE[0]:-}" ] && [ -f "${BASH_SOURCE[0]}" ]; then
  SCRIPT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
fi

TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT
SUMBER_BIN=""
SUMBER_DIR=""

cari_biner() {
  local dir="$1"
  if [ -f "$dir/build/homelabs-linux-$ARCH" ]; then
    SUMBER_BIN="$dir/build/homelabs-linux-$ARCH"; SUMBER_DIR="$dir/build"; return 0
  fi
  if [ -f "$dir/homelabs-linux-$ARCH" ]; then
    SUMBER_BIN="$dir/homelabs-linux-$ARCH"; SUMBER_DIR="$dir"; return 0
  fi
  local ketemu
  ketemu=$(find "$dir" -maxdepth 3 -name "homelabs-linux-$ARCH" -type f 2>/dev/null | head -1)
  if [ -n "$ketemu" ]; then
    SUMBER_BIN="$ketemu"; SUMBER_DIR=$(dirname "$ketemu"); return 0
  fi
  return 1
}

unduh_paket() {
  info "Mengunduh Home Labs v$HL_VERSION ($ARCH) ..."
  if command -v curl >/dev/null; then
    curl -fsSL "$HL_DOWNLOAD_URL" -o "$TMP/unduhan"
  elif command -v wget >/dev/null; then
    wget -qO "$TMP/unduhan" "$HL_DOWNLOAD_URL"
  else
    gagal "curl atau wget diperlukan untuk mengunduh."
  fi
  case "$HL_DOWNLOAD_URL" in
    *.zip) command -v unzip >/dev/null || gagal "unzip belum ada untuk membuka unduhan."
           unzip -q "$TMP/unduhan" -d "$TMP/paket"; cari_biner "$TMP/paket" || gagal "Biner tidak ada di unduhan." ;;
    *.tar.gz|*.tgz) mkdir -p "$TMP/paket"; tar -xzf "$TMP/unduhan" -C "$TMP/paket"
           cari_biner "$TMP/paket" || gagal "Biner tidak ada di unduhan." ;;
    *) SUMBER_BIN="$TMP/unduhan"; SUMBER_DIR="$TMP" ;;
  esac
}

if [ -n "$HL_PACKAGE" ]; then
  info "Memakai paket lokal $HL_PACKAGE ..."
  case "$HL_PACKAGE" in
    *.zip) command -v unzip >/dev/null || gagal "unzip belum ada untuk membuka paket."
           unzip -q "$HL_PACKAGE" -d "$TMP/paket" ;;
    *.tar.gz|*.tgz) mkdir -p "$TMP/paket"; tar -xzf "$HL_PACKAGE" -C "$TMP/paket" ;;
    *) gagal "Format paket belum dikenal: $HL_PACKAGE" ;;
  esac
  cari_biner "$TMP/paket" || gagal "Biner homelabs-linux-$ARCH tidak ada di paket."
elif [ -n "$SCRIPT_DIR" ] && cari_biner "$SCRIPT_DIR"; then
  info "Memakai biner dari folder paket ini ..."
elif [ -n "$HL_RELEASE_BASE" ]; then
  HL_DOWNLOAD_URL="$HL_RELEASE_BASE/v$HL_VERSION/homelabs-v$HL_VERSION-linux-$ARCH.zip"
  unduh_paket
elif [ -n "$HL_DOWNLOAD_URL" ]; then
  unduh_paket
else
  gagal "Sumber biner belum diatur. Jalankan dari folder paket hasil ekstrak, atau atur HL_PACKAGE, HL_DOWNLOAD_URL, atau HL_RELEASE_BASE (base URL rilis, arsitektur dipilih otomatis)."
fi
ok "Paket panel siap     : homelabs-linux-$ARCH"

info "Memasang panel ke $HL_PREFIX ..."
mkdir -p "$HL_PREFIX" "$(dirname "$HL_STATE")" "$HL_BIN_DIR"
install -m 0755 "$SUMBER_BIN" "$HL_PREFIX/homelabs"
for ekstra in "wgdash-linux-$ARCH" "rumah-vpn-linux-$ARCH"; do
  if [ -f "$SUMBER_DIR/$ekstra" ]; then
    install -m 0755 "$SUMBER_DIR/$ekstra" "$HL_PREFIX/${ekstra%-linux-*}"
  fi
done
printf '%s\n' "$HL_VERSION" > "$HL_PREFIX/VERSION"
ok "Panel terpasang      : $HL_PREFIX/homelabs"

if [ ! -e "$HL_STATE/account" ]; then
  info "Menyiapkan instalasi baru ..."
  rm -rf "$HL_STATE"
  "$HL_PREFIX/homelabs" -init -state "$HL_STATE" >/dev/null || gagal "Menyiapkan instalasi baru gagal."
  ok "Instalasi baru siap, buat admin saat pertama membuka panel"
else
  ok "Data lama dipertahankan di $HL_STATE"
fi

info "Menyiapkan storage utama $HL_HOME ..."
if [ -L "$HL_HOME" ]; then
  warn "$HL_HOME adalah symlink, pendaftaran HOME dilewati. Periksa manual."
elif mkdir -p "$HL_HOME" 2>/dev/null; then
  if [ -L "$HL_HOME/Files" ]; then
    warn "$HL_HOME/Files adalah symlink, folder Files tidak dibuat. Panel akan menolak Files sampai symlink diganti folder biasa."
  elif [ ! -d "$HL_HOME/Files" ]; then
    install -d -m 0700 "$HL_HOME/Files" 2>/dev/null || warn "Folder $HL_HOME/Files tidak dapat dibuat."
  fi
  if [ -f "$HL_STATE/volume" ] && [ -f "$HL_HOME/.homelabs-volume" ] && [ -f "$HL_STATE/filesystem" ]; then
    ok "Storage HOME sudah terdaftar : $HL_HOME"
  elif [ -f "$HL_STATE/volume" ] && [ -f "$HL_HOME/.homelabs-volume" ]; then
    if "$HL_PREFIX/homelabs" -state "$HL_STATE" -verify-home 2>/dev/null; then
      ok "Identitas HOME lama diverifikasi: $HL_HOME"
    else
      warn "Penanda HOME ada tetapi identitas filesystem belum cocok. Periksa manual, jangan hapus penanda: $HL_PREFIX/homelabs -state $HL_STATE -verify-home"
    fi
  elif [ -e "$HL_STATE/volume" ] || [ -e "$HL_HOME/.homelabs-volume" ] || [ -e "$HL_STATE/filesystem" ]; then
    warn "Penanda HOME hanya sebagian ada untuk $HL_HOME. Pendaftaran dilewati, periksa manual sebelum memakai Files."
  elif "$HL_PREFIX/homelabs" -state "$HL_STATE" -register-home >/dev/null 2>&1; then
    ok "Storage HOME terdaftar        : $HL_HOME"
  else
    warn "Pendaftaran HOME gagal, dashboard tetap berjalan tanpa volume HOME. Periksa izin dan mount $HL_HOME, lalu jalankan sekali: $HL_PREFIX/homelabs -state $HL_STATE -register-home"
  fi
else
  warn "Folder $HL_HOME tidak dapat dibuat. Dashboard tetap berjalan tanpa volume HOME."
fi

if command -v modprobe >/dev/null 2>&1; then
  if modprobe drivetemp 2>/dev/null; then
    ok "Sensor suhu drive aktif       : drivetemp"
  else
    info "Modul drivetemp tidak tersedia, suhu SSD/HDD SATA tampil bila kernel menyediakannya."
  fi
  if [ "$HL_NO_SYSTEMD" != "1" ] && [ -d /etc/modules-load.d ]; then
    printf 'drivetemp\n' > /etc/modules-load.d/homelabs.conf 2>/dev/null || true
  fi
fi

cat > "$HL_BIN_DIR/homelabs-uninstall" <<EOF
#!/usr/bin/env bash
set -euo pipefail
if [ "\$(id -u)" -ne 0 ] && [ "$HL_NO_SYSTEMD" != "1" ]; then
  echo "Jalankan dengan sudo: sudo homelabs-uninstall" >&2; exit 1
fi
if [ "$HL_NO_SYSTEMD" = "1" ]; then
  if [ -f "$HL_PREFIX/homelabs.pid" ]; then
    kill "\$(cat "$HL_PREFIX/homelabs.pid")" 2>/dev/null || true
    rm -f "$HL_PREFIX/homelabs.pid"
  fi
else
  systemctl disable --now homelabs.service 2>/dev/null || true
  rm -f "$HL_UNIT_DIR/homelabs.service"
  systemctl daemon-reload 2>/dev/null || true
fi
rm -rf "$HL_PREFIX"
rm -f "$HL_BIN_DIR/homelabs-uninstall"
echo "Home Labs sudah dilepas. Data di $HL_STATE tetap disimpan, hapus manual bila tidak diperlukan lagi."
EOF
chmod 0755 "$HL_BIN_DIR/homelabs-uninstall"
ok "Perintah lepas siap  : homelabs-uninstall"

JALANKAN=("$HL_PREFIX/homelabs" -state "$HL_STATE" -port "$HL_PORT" -listen-ip "$HL_BIND" -allow-lan-http)
if [ "$HL_NO_FILES" != "1" ]; then
  JALANKAN+=(-files)
fi

if [ "$HL_NO_SYSTEMD" = "1" ]; then
  info "Menjalankan panel ..."
  if [ -f "$HL_PREFIX/homelabs.pid" ]; then
    kill "$(cat "$HL_PREFIX/homelabs.pid")" 2>/dev/null || true
    sleep 1
  fi
  nohup "${JALANKAN[@]}" > "$HL_PREFIX/homelabs.log" 2>&1 &
  echo $! > "$HL_PREFIX/homelabs.pid"
else
  info "Memasang layanan homelabs.service ..."
  mkdir -p "$HL_UNIT_DIR"
  DOCKER_WANTS=""
  DOCKER_ENV=""
  if [ "$DOCKER_SIAP" = "1" ]; then
    DOCKER_WANTS="Wants=docker.service"
    DOCKER_ENV="Environment=HL_DOCKER_SOCKET=${HL_DOCKER_SOCKET:-/run/docker.sock}
Environment=HL_CONTAINER_SHELL=1
Environment=HL_CATALOG=1"
  fi
  cat > "$HL_UNIT_DIR/homelabs.service" <<EOF
[Unit]
Description=Home Labs
After=network-online.target docker.service
Wants=network-online.target
$DOCKER_WANTS

[Service]
Type=simple
WorkingDirectory=$HL_PREFIX
$DOCKER_ENV
ExecStart=${JALANKAN[*]}
Restart=on-failure
RestartSec=5s
UMask=0077
TimeoutStopSec=30s

[Install]
WantedBy=multi-user.target
EOF
  systemctl daemon-reload
  info "Menjalankan layanan homelabs.service ..."
  systemctl enable --now homelabs.service >/dev/null 2>&1 || systemctl restart homelabs.service
  buka_port_panel
fi

info "Memeriksa panel berjalan ..."
SIAP=0
for _ in $(seq 1 30); do
  if command -v curl >/dev/null; then
    KODE=$(curl -s -o /dev/null -w '%{http_code}' "http://$HL_BIND:$HL_PORT/" 2>/dev/null || echo 000)
  else
    KODE=$(wget -q -O /dev/null "http://$HL_BIND:$HL_PORT/" 2>/dev/null && echo 200 || echo 000)
  fi
  case "$KODE" in 200|303|401) SIAP=1; break ;; esac
  sleep 1
done
[ "$SIAP" = "1" ] || gagal "Panel belum membalas di http://$HL_BIND:$HL_PORT/ — periksa: systemctl status homelabs"
ok "Panel berjalan       : http://$HL_BIND:$HL_PORT/"

printf '\n%sHome Labs v%s sudah terpasang.%s\n' "$PUTIH" "$HL_VERSION" "$RESET"
printf '  Buka panel : %shttp://%s:%s/%s\n' "$BIRU_MUDA" "$HL_BIND" "$HL_PORT" "$RESET"
printf '  Storage    : %s%s/Files%s (daftar ulang installer ini bila HOME belum terdaftar)\n' "$BIRU_MUDA" "$HL_HOME" "$RESET"
if [ "$DOCKER_SIAP" = "1" ]; then
  printf '  Docker     : %sEngine aktif di /run/docker.sock%s\n' "$BIRU_MUDA" "$RESET"
else
  printf '  Docker     : %sbelum aktif, halaman Container akan menampilkan tidak tersedia%s\n' "$KUNING" "$RESET"
fi
printf '  Lepas      : %ssudo homelabs-uninstall%s\n' "$BIRU_MUDA" "$RESET"
printf '  %sPanel memakai HTTP jaringan lokal, jangan buka port ini ke internet.%s\n' "$REDUP" "$RESET"
