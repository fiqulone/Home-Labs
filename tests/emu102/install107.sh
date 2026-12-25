#!/bin/sh
set -eu
test "$(id -u)" = 1000
test "$HOME" = /home/hl
test "$(cat /proc/1/comm)" = systemd
test -f /opt/package/v106
cd /opt/package
bin=$HOME/.local/bin/homelabs
unit=$HOME/.config/systemd/user/homelabs.service
state=$HOME/.config/homelabs
install_panel() {
  python3.12 -B tools/install.py --unit "$@"
}
cycle() {
  cmp "$bin" "$1"
  cmp "$unit" /tmp/unit107
  systemctl --user daemon-reload
  systemctl --user start homelabs.service
  for i in $(seq 1 40); do
    if wget -q -O /tmp/home107 http://127.0.0.1:8787/; then break; fi
    sleep 1
  done
  test -s /tmp/home107
  systemctl --user is-active homelabs.service
  pid=$(systemctl --user show homelabs.service -p MainPID --value)
  test "$pid" -gt 1
  cmp "/proc/$pid/exe" "$1"
  systemctl --user stop homelabs.service
  test ! -d "/proc/$pid"
  sha256sum -c /tmp/state107
  echo "HL107I STEP $2"
}
install_panel
cp "$unit" /tmp/unit107
"$bin" -init
"$bin" -register-home
sha256sum "$state/account" "$state/volume" /HOME/.homelabs-volume >/tmp/state107
cycle build/homelabs-linux-amd64 fresh
cp v106 "$bin"
install_panel --upgrade
cmp "$bin.v106" v106
cycle build/homelabs-linux-amd64 upgraded
install_panel --rollback v106
cycle v106 rolled-back
install_panel --upgrade
cycle build/homelabs-linux-amd64 reinstalled
install_panel --remove
systemctl --user daemon-reload
test ! -e "$unit"
test ! -e "$bin"
sha256sum -c /tmp/state107
echo 'HL107I STEP removed'
