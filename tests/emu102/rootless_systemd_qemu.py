#!/usr/bin/env python3
import fcntl
import glob
import hashlib
import os
import re
import shutil
import subprocess
import sys
import tarfile
import tempfile
import time

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
import rootless_qemu as rq

REQUIRED = [
    "boot-systemd", "modules-loaded", "linger-user", "user-systemctl", "user-scope",
    "dockerd-rootless-service", "rootless-info", "container-rootless",
    "port-publish-rootless", "stats-systemd", "limits-rootless",
    "panel-socket-xdg", "exec-before-restore", "live-restore-down", "live-restore-adopted",
    "exec-after-restore", "http-after-restore",
]

STORAGE = os.environ.get("HL107_STORAGE") == "1"
INSTALL = os.environ.get("HL107_INSTALL") == "1"
MOUNT_TESTS = {
    "files": "NestedMount60 FilesUSBSwapPreview67 FilesUSBSwapDownload67",
    "httpapi": (
        "ArchiveMetadataFullNoOrphan77 PackMetadataFullNoOrphan77 PackCapacityReserve85 "
        "ScheduledArchiveMarkerFullNoOrphan86 NASMountDetachMidCopy99 NASReadOnlyReauth99 "
        "FullNAS54 HomeMountDetach56 VolumeMountDetach56 PublishAdoptFull62 ReplicaAdoptFull62 "
        "SQLiteReadOnlyWAL67 SQLiteHotWALReadOnlyFS67 RegisterHomeRetryAfterStateFull76 "
        "RegisterHomeRetryAfterFilesystemFull76 RegisterHomeRetryAfterHomeFull76 "
        "RegisteredDeviceRename99 VolumeStampDeviceRename99 CapacityTotal61b ExtractCapacity61b "
        "SQLiteRestoreCapacity61b ApplyAppCapacity61b RegisterVolumeRetryAfterStateFull75"
    ),
}
COLD = os.environ.get("HL107_COLD_RESTART") == "1"
if COLD:
    if any(os.environ.get(k) == "1" for k in ("HL107_DAEMON_ONLY", "HL107_SHIM_RUNTIME", "HL107_GUEST_PORT", "HL107_ATTACHED_NETNS")):
        raise ValueError("cold restart requires an unmodified service")
    REQUIRED = REQUIRED[:-4] + ["cold-stop", "cold-start", "cold-data", "cold-http"]

GUEST_SCRIPT = r"""#!/bin/busybox sh
export PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
echo "HL102S BOOT pid1=$(cat /proc/1/comm) kernel=$(uname -r) systemd=$(/usr/lib/systemd/systemd --version | head -1)"
PASS=0
FAIL=0
ok() { PASS=$((PASS+1)); echo "HL102S PASS $1 $2"; }
bad() { FAIL=$((FAIL+1)); echo "HL102S FAIL $1 $2"; }
bound() { echo "HL102S BOUND $1 $2"; }
info() { echo "HL102S INFO $1 $2"; }
if [ "$(cat /proc/1/comm)" = systemd ]; then ok boot-systemd "pid1=systemd"; else bad boot-systemd "pid1=$(cat /proc/1/comm)"; fi
ip link set lo up 2>/dev/null
echo 1 > /proc/sys/net/ipv4/ip_forward 2>/dev/null
mkdir -p /home/hl/beat /home/hl/beat2 /home/hl/docker /home/hl/run
if [ -f /usr/hl-panel-recovery ]; then
  mkdir -p /home/hl/lab/demo/data/app /home/hl/lab/demo/data/idle
fi
chown -R 1000:1000 /home/hl /home/hl/.config 2>/dev/null
MODOK=0
for ko in /modules/*.ko; do insmod "$ko" 2>/tmp/insmod.err && MODOK=$((MODOK+1)); done
info modules "loaded=$MODOK err=$(cat /tmp/insmod.err 2>/dev/null)"
if [ $MODOK -ge 20 ]; then ok modules-loaded "loaded=$MODOK"; else bad modules-loaded "loaded=$MODOK"; fi
chmod 666 /dev/net/tun /dev/fuse 2>/dev/null
chmod u+s /usr/bin/fusermount3 2>/dev/null
systemctl start dbus.service >/tmp/dbus-start.log 2>&1
loginctl enable-linger hl >/tmp/linger.log 2>&1
LRC=$?
sleep 3
info linger "rc=$LRC runtime=$(ls /run/user/1000 2>/dev/null | tr '\n' ',') log=$(cat /tmp/linger.log /tmp/dbus-start.log 2>/dev/null | tr '\n' ';')"
if [ "$LRC" = 0 ] && [ -d /run/user/1000/systemd ] && runuser -u hl -- env XDG_RUNTIME_DIR=/run/user/1000 DBUS_SESSION_BUS_ADDRESS=unix:path=/run/user/1000/bus systemctl --user is-system-running >/dev/null 2>&1; then
  ok linger-user "runtime dir systemd ada"
else
  bad linger-user "runtime=$(ls /run/user/1000 2>&1) log=$(cat /tmp/linger.log 2>/dev/null)"
fi
UC() { runuser -u hl -- env HOME=/home/hl XDG_RUNTIME_DIR=/run/user/1000 DBUS_SESSION_BUS_ADDRESS=unix:path=/run/user/1000/bus PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin "$@" 2>&1; }
UC systemctl --user start dbus.service
if UC busctl --user --timeout=15s call org.freedesktop.systemd1 /org/freedesktop/systemd1 org.freedesktop.DBus.Peer Ping && UC systemd-run --user --scope --unit=hlcheck /usr/bin/busybox true; then
  ok user-scope "dbus ping and transient scope"
else
  bad user-scope "dbus or scope failed"
  UC systemctl --user --no-pager status dbus.service
  journalctl --no-pager -o cat -n 40 _UID=1000
  systemctl poweroff --force --force
  exit 1
fi
UOUT=$(UC systemctl --user --no-pager status dockerd-rootless.service 2>&1 | head -3)
info user-unit "state=$(UC systemctl --user is-enabled dockerd-rootless.service 2>&1) $UOUT"
UC systemctl --user daemon-reload >/dev/null 2>&1
UC systemctl --user start dockerd-rootless.service >/tmp/unit-start.log 2>&1
URC=$?
SOCK=/run/user/1000/docker.sock
i=0
while [ "$URC" = 0 ] && [ $i -lt 120 ] && [ ! -S "$SOCK" ]; do i=$((i+1)); sleep 1; done
sleep 2
UC systemctl --user --no-pager status dockerd-rootless.service >/tmp/unit-status.log 2>&1
info service "rc=$URC sock=$(ls -l $SOCK 2>&1) status=$(head -5 /tmp/unit-status.log | tr '\n' ';') startlog=$(cat /tmp/unit-start.log | tr '\n' ';')"
D() { UC docker -H unix://$SOCK "$@" 2>&1; }
MODE=/run/user/1000/hl-daemon
if [ -x /usr/bin/hl-supervise ]; then
  i=0
  while [ $i -lt 60 ] && ! D version --format '{{.Server.Version}}' >/dev/null; do i=$((i+1)); sleep 1; done
fi
if [ "$URC" = 0 ] && [ -S "$SOCK" ] && D version --format '{{.Server.Version}}' >/tmp/server-version; then
  ok dockerd-rootless-service "version=$(cat /tmp/server-version)"
else
  bad dockerd-rootless-service "rc=$URC socket=$(ls $SOCK 2>&1)"
  journalctl --no-pager -o cat -n 100 _SYSTEMD_USER_UNIT=dockerd-rootless.service | tail -45
  tail -35 /tmp/rootless-unit.log
  systemctl poweroff --force --force
  exit 1
fi
RINFO=$(D info --format 'driver={{.Driver}} live={{.LiveRestoreEnabled}} cgroup={{.CgroupDriver}}/{{.CgroupVersion}} security={{.SecurityOptions}} root={{.DockerRootDir}}')
info info "$RINFO"
if echo "$RINFO" | grep -q 'name=rootless' && echo "$RINFO" | grep -q 'cgroup=systemd/2'; then ok rootless-info "$RINFO"; else bad rootless-info "$RINFO"; fi
LIVE=true
if [ -f /usr/hl-cold ]; then LIVE=false; fi
if UC systemctl --user is-active --quiet dockerd-rootless.service && echo "$RINFO" | grep -q "live=$LIVE "; then ok user-systemctl "live=$LIVE"; else bad user-systemctl "info=$RINFO"; fi
D import --change 'CMD ["/srv"]' /srv.tar hl102:latest >/tmp/import.log 2>&1
D volume create hl102vol >/dev/null 2>&1
if [ -f /usr/hl-panel-recovery ]; then
  D run --pull=never -d --name hl102r --label com.docker.compose.project=homelabs-demo --label com.docker.compose.service=app -p 18080:8080 -v /home/hl/lab/demo/data/app:/data hl102:latest /srv >/tmp/run.log 2>&1
  D run --pull=never -d --name hlidle --label com.docker.compose.project=homelabs-demo --label com.docker.compose.service=idle -v /home/hl/lab/demo/data/idle:/data hl102:latest /srv
  rmdir /home/hl/beat && ln -s /home/hl/lab/demo/data/app /home/hl/beat
else
  D run --pull=never -d --name hl102r -p 18080:8080 -v /home/hl/beat:/data -v hl102vol:/vol hl102:latest /srv >/tmp/run.log 2>&1
fi
i=0
while [ $i -lt 30 ] && [ ! -s /home/hl/beat/beat ]; do i=$((i+1)); sleep 1; done
sleep 2
B1=$(cat /home/hl/beat/beat 2>/dev/null)
inspect_running() {
  row=$(D inspect --format '{{.Id}} {{.State.Pid}} {{.State.StartedAt}} {{.State.Status}}' hl102r) || return 1
  echo "$row" | grep -Ex '[a-f0-9]{64} [1-9][0-9]* [^ ]+ running'
}
I1=$(inspect_running)
info container "inspect=$I1 beat=$B1 runlog=$(cat /tmp/run.log)"
if [ -n "$I1" ] && [ -n "$B1" ]; then
  ok container-rootless "inspect=$I1 beat=$B1"
else
  bad container-rootless "inspect=$I1 beat=$B1"
  cat /tmp/import.log /tmp/run.log
  journalctl --no-pager -o cat -n 50 _UID=1000
  tail -35 /tmp/rootless-unit.log
  systemctl poweroff --force --force
  exit 1
fi
D run --pull=never -d --name hl102lim --network=none --memory=32m --pids-limit=16 -v /home/hl/beat2:/data -v hl102vol:/vol hl102:latest /srv >/tmp/runlim.log 2>&1
sleep 3
STATS=$(D stats --no-stream --format '{{.Name}} cpu={{.CPUPerc}} mem={{.MemUsage}} pids={{.PIDs}}' hl102r)
info stats "$STATS"
PIDNUM=$(D inspect --format '{{.State.Status}}' hl102lim)
CGPATH=$(D inspect --format '{{.Id}}' hl102lim)
LIMMEM=$(find /sys/fs/cgroup -name memory.max -path "*$CGPATH*" 2>/dev/null | head -1)
LIMTXT=""
[ -n "$LIMMEM" ] && LIMTXT="memory.max=$(cat $LIMMEM) pids.max=$(cat $(dirname $LIMMEM)/pids.max 2>/dev/null) cgroup=$LIMMEM"
info limits "limcontainer=$PIDNUM $LIMTXT inspectlim=$(D inspect --format 'mem={{.HostConfig.Memory}} pids={{.HostConfig.PidsLimit}}' hl102lim 2>&1)"
if echo "$STATS" | grep -Eq 'cpu=[0-9.]+% mem=[0-9.]*[1-9][0-9.]*[KMG]iB.*pids=[1-9][0-9]*$'; then ok stats-systemd "stats=$STATS"; else bad stats-systemd "stats=$STATS"; fi
if [ -n "$LIMMEM" ] && [ "$(cat "$LIMMEM")" = 33554432 ] && [ "$(cat "$(dirname "$LIMMEM")/pids.max")" = 16 ] && [ "$PIDNUM" = running ]; then ok limits-rootless "$LIMTXT"; else bad limits-rootless "status=$PIDNUM $LIMTXT stats=$STATS"; fi
HTTP=$(wget -qO- -T 10 http://127.0.0.1:18080/ 2>&1)
if echo "$HTTP" | grep -q hl102-ok; then ok port-publish-rootless "http=$HTTP"; else bad port-publish-rootless "http=$HTTP"; fi
if UC env HL107_ROOTLESS_GUEST=1 HL107_CONTAINER="${I1%% *}" /paneltest -test.run '^TestRootlessGuest107$' -test.v >/tmp/paneltest.log && grep -q '^--- PASS: TestRootlessGuest107 ' /tmp/paneltest.log; then
  ok panel-socket-xdg "engine inspect via XDG"
else
  bad panel-socket-xdg "$(cat /tmp/paneltest.log)"
fi
OUT=$(D exec hl102r /bin/busybox cat /data/beat)
if [ $? = 0 ] && [ "${OUT% *}" = "${B1% *}" ]; then ok exec-before-restore "$OUT"; else bad exec-before-restore "$OUT"; fi
if [ "$LIVE" = false ]; then
  OLD=$(UC systemctl --user show -p MainPID --value dockerd-rootless.service)
  PID1=$(echo "$I1" | cut -d' ' -f2)
  panel_phase() {
    UC env HL107_ROOTLESS_GUEST=1 HL107_CONTAINER="${I1%% *}" HL107_PANEL_PHASE="$1" /paneltest -test.run '^TestRootlessGuest107$' -test.v > /tmp/phase.log
    rc=$?
    cat /tmp/phase.log
    [ "$rc" = 0 ] && grep -q '^--- PASS: TestRootlessGuest107 ' /tmp/phase.log
  }
  if [ -f /usr/hl-panel-recovery ]; then
    if ! panel_phase capture || ! D stop hlidle || ! D exec hl102r /bin/busybox cp /data/beat /data/check; then bad capture "panel"; fi
  elif ! D exec hl102r /bin/sh -c '/bin/busybox cp /data/beat /vol/check && /bin/busybox cp /vol/check /data/check'; then bad cold-write "write failed"; fi
  CHECK=$(cat /home/hl/beat/check)
  UC systemctl --user stop dockerd-rootless.service
  RC=$?
  PAUSED=$(cat /home/hl/beat/beat)
  sleep 3
  if [ "$RC" = 0 ] && [ "$OLD" -gt 1 ] && [ -n "$PID1" ] && [ ! -d "/proc/$OLD" ] && [ ! -d "/proc/$PID1" ] && ! D info >/dev/null && [ "$PAUSED" = "$(cat /home/hl/beat/beat)" ]; then ok cold-stop "daemon and container stopped"; else bad cold-stop "stop rc=$RC"; fi
  UC systemctl --user start dockerd-rootless.service
  RC=$?
  NEW=$(UC systemctl --user show -p MainPID --value dockerd-rootless.service)
  STATE=$(D inspect --format '{{.State.Status}}' hl102r)
  recover_container() {
    if [ -f /usr/hl-panel-recovery ]; then panel_phase resume; else D start hl102r; fi
  }
  if [ "$RC" = 0 ] && [ "$NEW" -gt 1 ] && [ "$OLD" != "$NEW" ] && [ "$STATE" = exited ] && recover_container; then
    I2=$(inspect_running)
    if [ "${I2%% *}" = "${I1%% *}" ] && [ "$(echo "$I2" | cut -d' ' -f3)" != "$(echo "$I1" | cut -d' ' -f3)" ]; then ok cold-start "unit $OLD to $NEW, same container"; else bad cold-start "identity"; fi
  else bad cold-start "state=$STATE rc=$RC"; fi
  if [ -f /usr/hl-panel-recovery ]; then
    if [ -n "$CHECK" ] && [ "$(D exec hl102r /bin/busybox cat /data/check)" = "$CHECK" ] && [ "$(D inspect --format '{{.State.Status}}' hlidle)" = exited ]; then ok cold-data "panel recovery, bind intact, idle exited"; else bad cold-data "panel state"; fi
  elif [ -n "$CHECK" ] && [ "$(D exec hl102r /bin/busybox cat /vol/check)" = "$CHECK" ] && [ "$(D exec hl102r /bin/busybox cat /data/check)" = "$CHECK" ]; then ok cold-data "bind and volume"; else bad cold-data "data mismatch"; fi
  if [ -n "$HTTP" ] && [ "$(wget -qO- -T 10 http://127.0.0.1:18080/)" = "$HTTP" ]; then ok cold-http "port 18080"; else bad cold-http "HTTP unavailable"; fi
else
if [ -x /usr/bin/hl-supervise ]; then
  OLD=$(cat "$MODE.pid")
  UC touch "$MODE.stop"
  i=0
  while [ $i -lt 90 ] && [ ! -f "$MODE.down" ] && [ ! -f "$MODE.failed" ]; do i=$((i+1)); sleep 1; done
  if [ -x /usr/bin/hl-guestport ]; then
    if [ -f "$MODE.released" ]; then info guest-port "released 18080"; else
      bad guest-port "release failed"
      tail -20 /tmp/rootless-unit.log
      systemctl poweroff --force --force
      exit 1
    fi
  fi
  [ -f "$MODE.down" ] && ! kill -0 "$OLD" 2>/dev/null
  STOPRC=$?
else
  UC systemctl --user stop dockerd-rootless.service >/tmp/unit-stop.log 2>&1
  STOPRC=$?
fi
BSTOP=$(cat /home/hl/beat/beat 2>/dev/null)
sleep 3
B2=$(cat /home/hl/beat/beat 2>/dev/null)
info down "beat1=$B1 beat2=$B2 sock=$(ls $SOCK 2>&1)"
F1=$(echo $B1 | cut -d' ' -f1-2)
F2=$(echo $B2 | cut -d' ' -f1-2)
N2=$(echo $B2 | cut -d' ' -f3)
N1=$(echo $BSTOP | cut -d' ' -f3)
if [ "$STOPRC" = 0 ] && ! D info >/dev/null && [ -n "$B2" ] && [ "$F2" = "$F1" ] && [ -n "$N2" ] && [ "$N2" -gt "$N1" ] 2>/dev/null; then ok live-restore-down "beat=$B2"; else bad live-restore-down "beat1=$B1 beat2=$B2"; fi
if [ -x /usr/bin/hl-supervise ]; then
  UC touch "$MODE.start"
  i=0
  while [ $i -lt 120 ] && ! D version --format '{{.Server.Version}}' >/dev/null; do i=$((i+1)); sleep 1; done
  NEW=$(cat "$MODE.pid")
  info daemon-only "old=$OLD new=$NEW"
  if [ -z "$NEW" ] || [ "$OLD" = "$NEW" ] || ! kill -0 "$NEW"; then bad daemon-restart "invalid PID"; fi
elif ! UC systemctl --user start dockerd-rootless.service >/tmp/unit-start2.log 2>&1; then
  bad daemon-restart "systemctl failed"
fi
i=0
while [ $i -lt 120 ] && [ ! -S "$SOCK" ]; do i=$((i+1)); sleep 1; done
sleep 3
I2=$(inspect_running)
B3=$(cat /home/hl/beat/beat 2>/dev/null)
info up "inspect=$I2 beat=$B3"
if [ -z "$I2" ]; then
  D inspect --format '{{.Name}} {{.State.Status}} {{.State.ExitCode}} {{.State.Error}}' hl102r hl102lim
  grep -Ei 'restore|sandbox|shim|level=(error|warning)' /tmp/rootless-unit.log | tail -22
fi
case "$I2" in *" running")
  if [ "$I1" = "$I2" ] && [ "${B3##* }" -gt "$N2" ] && echo "$B3" | grep -q "^$F1 "; then ok live-restore-adopted "inspect=$I2 beat=$B3"; else bad live-restore-adopted "inspect=$I2 beat=$B3"; fi
  ;;
  *) bad live-restore-adopted "inspect=$I2 beat=$B3 (container tidak diadopsi dockerd baru)" ;;
esac
OUT=$(D exec hl102r /bin/busybox cat /data/beat)
if [ $? = 0 ] && [ "${OUT% *}" = "$F1" ] && [ "${OUT##* }" -ge "${B3##* }" ]; then ok exec-after-restore "$OUT"; else bad exec-after-restore "$OUT"; fi
HTTP2=$(wget -qO- -T 10 http://127.0.0.1:18080/ 2>&1)
if [ "$HTTP2" = "$HTTP" ] && [ -n "$HTTP2" ]; then ok http-after-restore "$HTTP2"; else bad http-after-restore "published port unavailable"; fi
fi
if [ "$FAIL" != 0 ]; then grep -Ei 'port mapping|sandbox|level=error|setns' /tmp/rootless-unit.log | tail -12; fi
echo "HL102S SUMMARY pass=$PASS fail=$FAIL"
if [ $FAIL = 0 ]; then echo "HL102S DONE PASS"; else echo "HL102S DONE FAIL"; fi
sync
systemctl poweroff --force --force 2>/dev/null
poweroff -f 2>/dev/null
sleep 5
"""

SUPERVISOR = r"""#!/bin/sh
set -eu
[ "${_DOCKERD_ROOTLESS_CHILD:-}" = 1 ]
base="$XDG_RUNTIME_DIR/hl-daemon"
unset NOTIFY_SOCKET
/usr/bin/dockerd "$@" &
pid=$!
echo "$pid" > "$base.pid"
while [ ! -f "$base.stop" ]; do kill -0 "$pid"; sleep 1; done
kill -TERM "$pid"
wait "$pid"
if [ -x /usr/bin/hl-guestport ]; then
  /usr/bin/hl-guestport || { touch "$base.failed"; exit 1; }
  touch "$base.released"
fi
touch "$base.down"
while [ ! -f "$base.start" ]; do sleep 1; done
echo "$$" > "$base.pid"
exec /usr/bin/dockerd "$@"
"""

SHIM_RUNTIME = r"""#!/bin/sh
set -eu
[ "${_DOCKERD_ROOTLESS_CHILD:-}" = 1 ]
[ "$XDG_RUNTIME_DIR" = /run/user/1000 ]
umask 077
mkdir -p "$XDG_RUNTIME_DIR/hl-shims"
ln -s "$XDG_RUNTIME_DIR/hl-shims" /run/containerd
exec /usr/bin/dockerd "$@"
"""

USER_UNIT = """[Unit]
Description=Docker Application Container Engine (Rootless)
Documentation=https://docs.docker.com/go/rootless/
Requires=dbus.service
After=dbus.service

[Service]
Environment=PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
Environment=DBUS_SESSION_BUS_ADDRESS=unix:path=%t/bus
StandardOutput=append:/tmp/rootless-unit.log
StandardError=inherit
ExecStart=/usr/bin/dockerd-rootless.sh --live-restore --exec-root=%t/hl-exec --storage-driver=overlay2 --feature containerd-snapshotter=false
ExecReload=/bin/kill -s HUP $MAINPID
TimeoutSec=120
RestartSec=2
Restart=always
StartLimitBurst=3
StartLimitInterval=60s
LimitNOFILE=infinity
LimitNPROC=infinity
LimitCORE=infinity
TasksMax=infinity
Delegate=yes
Type=notify
NotifyAccess=all
KillMode=process

[Install]
WantedBy=default.target
"""

HLTEST_UNIT = """[Unit]
Description=HL102S rootless systemd test
After=dbus.service systemd-logind.service
Requires=dbus.service systemd-logind.service

[Service]
Type=simple
StandardOutput=journal+console
StandardError=journal+console
ExecStart=/usr/bin/busybox sh /hltest.sh
TimeoutStartSec=1200

[Install]
WantedBy=multi-user.target
"""

EXTRA_BINARIES = [
    "/usr/bin/systemctl", "/usr/bin/loginctl", "/usr/bin/journalctl", "/usr/bin/busctl", "/usr/bin/systemd-run",
    "/usr/lib/systemd/systemd-logind", "/usr/lib/systemd/systemd-user-runtime-dir",
    "/usr/lib/systemd/systemd-journald", "/usr/bin/systemd-tmpfiles", "/usr/bin/udevadm",
    "/usr/bin/runc", "/usr/bin/mount", "/usr/bin/umount", "/usr/sbin/ldconfig.real",
    "/usr/lib/x86_64-linux-gnu/security/pam_rootok.so",
    "/usr/lib/x86_64-linux-gnu/security/pam_systemd.so",
    "/usr/lib/x86_64-linux-gnu/security/pam_permit.so", "/usr/sbin/runuser",
    "/usr/bin/dbus-daemon", "/usr/bin/nsenter", "/usr/sbin/ip",
]


def build(root):
    fs = os.path.join(root, "fs")
    for name in ("usr/bin", "usr/sbin", "usr/lib/x86_64-linux-gnu", "proc", "sys", "dev", "tmp", "run", "root", "home/hl", "etc", "var/lib/docker", "var/tmp", "modules", "srvimg", "opt/hlpanel"):
        os.makedirs(os.path.join(fs, name), exist_ok=True)
    os.symlink("usr/bin", fs + "/bin")
    os.symlink("usr/sbin", fs + "/sbin")
    os.symlink("usr/lib", fs + "/lib")
    os.makedirs(fs + "/lib64", exist_ok=True)
    shutil.copy2("/lib64/ld-linux-x86-64.so.2", fs + "/lib64/ld-linux-x86-64.so.2")
    image_deb = rq.find_deb("linux-image-6.8.0-")
    busybox_deb = rq.find_deb("busybox-static")
    if not image_deb or not busybox_deb:
        print("SKIP kernel-or-busybox-deb")
        print("SKIP debs di " + ",".join(rq.deb_dirs()))
        return None
    rq.extract_deb(image_deb, os.path.join(root, "image-deb"))
    rq.extract_deb(busybox_deb, os.path.join(root, "busybox-deb"))
    kernels = sorted(glob.glob(os.path.join(root, "image-deb/boot/vmlinuz-*")))
    kernel = kernels[0] if kernels else ""
    busybox = os.path.join(root, "busybox-deb/usr/bin/busybox")
    if not kernel or not os.path.exists(busybox):
        print("SKIP kernel-or-busybox")
        return None
    shutil.copy2(busybox, fs + "/usr/bin/busybox")
    os.chmod(fs + "/usr/bin/busybox", 0o755)
    for path in rq.HOST_BINARIES + EXTRA_BINARIES:
        if os.path.exists(path):
            rq.copy_with_libs(fs, path)
        elif rq.hostroot() and os.path.exists(rq.hostroot() + path):
            rq.copy_with_libs(fs, rq.hostroot() + path, path)
        elif rq.hostroot() and os.path.exists(rq.hostroot() + "/usr/bin/" + os.path.basename(path)):
            rq.copy_with_libs(fs, rq.hostroot() + "/usr/bin/" + os.path.basename(path), path)
        elif rq.hostroot() and os.path.exists(rq.hostroot() + "/usr/sbin/" + os.path.basename(path)):
            rq.copy_with_libs(fs, rq.hostroot() + "/usr/sbin/" + os.path.basename(path), path)
    for name in ("iptables", "iptables-restore", "iptables-save", "ip6tables", "ip6tables-restore", "ip6tables-save"):
        link = fs + "/usr/sbin/" + name
        if not os.path.lexists(link):
            os.symlink("xtables-nft-multi", link)
    rootless = False
    for prefix in ("docker-ce-rootless-extras", "slirp4netns", "libslirp0", "fuse-overlayfs", "fuse3", "libfuse3-3"):
        deb = rq.find_deb(prefix)
        if deb and rq.extract_deb(deb, os.path.join(root, prefix + "-deb")):
            src = os.path.join(root, prefix + "-deb")
            for dirpath, dirs, files in os.walk(src):
                for name in files:
                    path = os.path.join(dirpath, name)
                    rel = os.path.relpath(path, src)
                    if rel.startswith("usr/share/doc"):
                        continue
                    dest = os.path.join(fs, rel)
                    os.makedirs(os.path.dirname(dest), exist_ok=True)
                    if os.path.islink(path):
                        if not os.path.lexists(dest):
                            os.symlink(os.readlink(path), dest)
                    elif not os.path.exists(dest):
                        shutil.copy2(path, dest)
            if prefix == "docker-ce-rootless-extras":
                rootless = True
    for binary in ("/usr/bin/rootlesskit", "/usr/bin/slirp4netns", "/usr/bin/fuse-overlayfs", "/usr/bin/fusermount3"):
        if os.path.exists(fs + binary):
            out = rq.run(["ldd", fs + binary], check=False).stdout
            for line in out.splitlines():
                for token in line.split():
                    if token.startswith("/") and os.path.exists(token) and not os.path.exists(fs + token):
                        os.makedirs(os.path.dirname(fs + token), exist_ok=True)
                        shutil.copy2(token, fs + token)
    if os.path.isdir("/usr/lib/systemd"):
        for dirpath, dirs, files in os.walk("/usr/lib/systemd"):
            for name in files:
                src = os.path.join(dirpath, name)
                dest = fs + src
                os.makedirs(os.path.dirname(dest), exist_ok=True)
                if os.path.islink(src):
                    if not os.path.lexists(dest):
                        os.symlink(os.readlink(src), dest)
                elif not os.path.exists(dest):
                    shutil.copy2(src, dest)
    for extra in ("/usr/share/dbus-1", "/etc/ssl/certs/ca-certificates.crt"):
        src = extra
        if os.path.isdir(src):
            shutil.copytree(src, fs + src, symlinks=True, dirs_exist_ok=True)
        elif os.path.exists(src):
            os.makedirs(os.path.dirname(fs + src), exist_ok=True)
            shutil.copy2(src, fs + src)
    go = os.environ.get("HL_GO") or shutil.which("go") or os.path.expanduser("~/workspace/.hl-toolchain/go/bin/go")
    env = dict(os.environ, CGO_ENABLED="0", GOFLAGS="-mod=mod", GOCACHE=os.path.join(root, "gocache"))
    rq.run([go, "build", "-o", os.path.join(root, "srv"), os.path.join(HERE, "srv102.go")], env=env)
    if os.environ.get("HL107_DAEMON_ONLY") == "1" and os.environ.get("HL107_GUEST_PORT") == "1":
        rq.run([go, "build", "-o", fs + "/usr/bin/hl-guestport", os.path.join(HERE, "guestport107.go")], env=env)
    image_root = os.path.join(root, "image")
    os.makedirs(image_root + "/bin")
    os.makedirs(image_root + "/data")
    os.makedirs(image_root + "/tmp")
    os.makedirs(image_root + "/vol")
    shutil.copy2(busybox, image_root + "/bin/busybox")
    os.symlink("busybox", image_root + "/bin/sh")
    shutil.copy2(os.path.join(root, "srv"), image_root + "/srv")
    with tarfile.open(fs + "/srv.tar", "w") as tar:
        for name in ("bin", "data", "tmp", "vol", "srv"):
            tar.add(os.path.join(image_root, name), arcname=name)
    panel_src = os.environ.get("HL_PANEL", "")
    repo = os.path.abspath(os.path.join(HERE, "..", ".."))
    if panel_src and os.path.exists(panel_src):
        shutil.copy2(panel_src, fs + "/opt/hlpanel/panel")
    else:
        rq.run([go, "build", "-trimpath", "-o", fs + "/opt/hlpanel/panel", "./cmd/homelabs"], env=env)
    os.chmod(fs + "/opt/hlpanel/panel", 0o755)
    rq.write(fs + "/etc/passwd", "root:x:0:0:root:/root:/bin/sh\nhl:x:1000:1000:hl:/home/hl:/bin/sh\nnobody:x:65534:65534:nobody:/nonexistent:/usr/sbin/nologin\nmessagebus:x:101:101::/nonexistent:/usr/sbin/nologin\nsystemd-network:x:998:998:systemd Network Management:/:/usr/sbin/nologin\nsystemd-resolve:x:991:991:systemd Resolver:/:/usr/sbin/nologin\nsystemd-timesync:x:996:996:systemd Time Synchronization:/:/usr/sbin/nologin\n")
    rq.write(fs + "/etc/group", "root:x:0:\nhl:x:1000:\nnogroup:x:65534:\ndocker:x:999:\nmessagebus:x:101:\nsystemd-network:x:998:\nsystemd-resolve:x:991:\nsystemd-timesync:x:996:\n")
    rq.write(fs + "/etc/subuid", "hl:100000:65536\n")
    rq.write(fs + "/etc/subgid", "hl:100000:65536\n")
    rq.write(fs + "/etc/resolv.conf", "nameserver 10.0.2.3\n")
    rq.write(fs + "/etc/hosts", "127.0.0.1 localhost hl102\n::1 localhost\n")
    rq.write(fs + "/etc/nsswitch.conf", "passwd: files\ngroup: files\nhosts: files dns\n")
    rq.write(fs + "/etc/machine-id", "0123456789abcdef0123456789abcdef\n")
    rq.write(fs + "/etc/fuse.conf", "user_allow_other\n")
    rq.write(fs + "/usr/lib/os-release", "ID=hl102s\nNAME=\"Home Labs systemd guest\"\nPRETTY_NAME=\"Home Labs systemd guest\"\n")
    for xt in glob.glob("/usr/lib/x86_64-linux-gnu/xtables/*.so"):
        os.makedirs(fs + "/usr/lib/x86_64-linux-gnu/xtables", exist_ok=True)
        shutil.copy2(xt, fs + "/usr/lib/x86_64-linux-gnu/xtables/" + os.path.basename(xt))
    os.makedirs(fs + "/etc/cdi", exist_ok=True)
    os.makedirs(fs + "/etc/docker", exist_ok=True)
    os.makedirs(fs + "/home/hl/.config/systemd/user", exist_ok=True)
    unit = USER_UNIT
    if COLD:
        rq.write(fs + "/usr/hl-cold", "cold\n")
        if os.environ.get("HL107_PANEL_RECOVERY") == "1":
            rq.write(fs + "/usr/hl-panel-recovery", "panel\n")
        unit = unit.replace(" --live-restore", "")
    if os.environ.get("HL107_DAEMON_ONLY") == "1":
        rq.write(fs + "/usr/bin/hl-supervise", SUPERVISOR, 0o755)
        unit = unit.replace("[Service]", "[Service]\nEnvironment=DOCKERD=/usr/bin/hl-supervise").replace("Type=notify", "Type=simple")
        print("HL102 INFO daemon-only restart inside persistent RootlessKit", flush=True)
    elif os.environ.get("HL107_SHIM_RUNTIME") == "1":
        rq.write(fs + "/usr/bin/hl-dockerd", SHIM_RUNTIME, 0o755)
        unit = unit.replace("[Service]", "[Service]\nEnvironment=DOCKERD=/usr/bin/hl-dockerd")
        print("HL102 INFO shared shim runtime in guest user session", flush=True)
    if os.environ.get("HL107_ATTACHED_NETNS") == "1":
        unit = unit.replace("[Service]", "[Service]\nEnvironment=DOCKERD_ROOTLESS_ROOTLESSKIT_DETACH_NETNS=false")
        print("HL102 INFO attached network namespace", flush=True)
    rq.write(fs + "/home/hl/.config/systemd/user/dockerd-rootless.service", unit)
    rq.write(fs + "/etc/systemd/system/hltest.service", HLTEST_UNIT)
    os.makedirs(fs + "/etc/systemd/system/multi-user.target.wants", exist_ok=True)
    os.symlink("/etc/systemd/system/hltest.service", fs + "/etc/systemd/system/multi-user.target.wants/hltest.service")
    rq.write(fs + "/etc/pam.d/runuser", "auth required pam_rootok.so\naccount required pam_permit.so\nsession required pam_permit.so\n")
    rq.write(fs + "/etc/pam.d/systemd-user", "account required pam_permit.so\nsession required pam_systemd.so\n")
    shutil.copy2(os.environ["HL_PANEL_TEST"], fs + "/paneltest")
    os.makedirs(fs + "/etc/systemd/system/default.target.wants", exist_ok=True)
    if not os.path.lexists(fs + "/etc/systemd/system/default.target"):
        os.symlink("/usr/lib/systemd/system/multi-user.target", fs + "/etc/systemd/system/default.target")
    script = GUEST_SCRIPT
    if INSTALL:
        if COLD or STORAGE:
            raise ValueError("installer requires its own guest")
        rq.copy_with_libs(fs, "/usr/bin/python3.12")
        shutil.copytree("/usr/lib/python3.12", fs + "/usr/lib/python3.12", ignore=shutil.ignore_patterns("__pycache__"))
        for name in ("_hashlib", "_bz2", "_lzma"):
            rq.copy_with_libs(fs, glob.glob("/usr/lib/python3.12/lib-dynload/" + name + ".*.so")[0])
        project = fs + "/opt/package"
        for subdir in ("tools", "build"):
            os.makedirs(project + "/" + subdir)
        shutil.copy2(repo + "/tools/install.py", project + "/tools/install.py")
        rel = "build/homelabs-linux-amd64"
        shutil.copy2(repo + "/" + rel, project + "/" + rel)
        shutil.copy2(os.environ["HL_PRIOR106"], project + "/v106")
        with open(project + "/" + rel, "rb") as f:
            rq.write(project + "/SHA256SUMS", hashlib.file_digest(f, "sha256").hexdigest() + "  " + rel + "\n")
        script = GUEST_SCRIPT.split("UOUT=$(UC systemctl", 1)[0] + r"""
mkdir /HOME && chown 1000:1000 /HOME || exit 1
if UC /bin/sh /opt/package/test.sh >/tmp/install.log 2>&1 && [ "$FAIL" = 0 ]; then
  echo 'HL107I DONE PASS'
else
  echo 'HL107I DONE FAIL'
  grep -Eo '([a-zA-Z]+Error|No such file or directory|Permission denied|not found|failed to start)' /tmp/install.log | head -5 | sed 's/^/HL107I /'
fi
grep '^HL107I STEP ' /tmp/install.log
systemctl poweroff --force --force
"""
        shutil.copy2(HERE + "/install107.sh", project + "/test.sh")
    elif STORAGE:
        if COLD:
            raise ValueError("storage and cold restart are separate guests")
        shutil.copy2(os.environ["HL_FILES_TEST"], fs + "/usr/bin/filestest")
        script = """#!/bin/busybox sh
export PATH=/usr/bin:/usr/sbin:/bin:/sbin HOME=/root TMPDIR=/tmp
for ko in /modules/*.ko; do insmod "$ko" 2>/dev/null; done
"""
        for pkg, names in MOUNT_TESTS.items():
            binary = "/paneltest" if pkg == "httpapi" else "/usr/bin/filestest"
            script += f"{binary} -test.v -test.run '^Test({'|'.join(names.split())})$' -test.timeout 180s >/tmp/results 2>&1\n"
            script += f'echo "HL107M {pkg} rc=$?"\n'
            script += "grep -E '^--- (PASS|FAIL|SKIP): Test|^    [a-z0-9_]+_test.go:' /tmp/results | sed 's/^/HL107M /'\n"
        script += "echo 'HL107M finished'\nsystemctl poweroff --force --force\n"
    rq.write(fs + "/hltest.sh", script, 0o755)
    if not os.path.lexists(fs + "/sbin/init"):
        os.makedirs(fs + "/sbin", exist_ok=True)
        os.symlink("../lib/systemd/systemd", fs + "/sbin/init")
    shutil.copy2("/usr/sbin/ldconfig", fs + "/usr/sbin/ldconfig")
    rq.collect_modules(root, fs)
    stage_init = r"""#!/bin/busybox sh
set -eu
export PATH=/usr/bin:/usr/sbin:/bin:/sbin
/usr/bin/busybox --install -s /usr/bin
/usr/bin/busybox mount -t proc proc /proc
/usr/bin/busybox mount -t sysfs sys /sys
/usr/bin/busybox mount -t devtmpfs dev /dev 2>/dev/null || true
mkdir -p /newroot
/usr/bin/busybox mount -t tmpfs -o size=75% tmpfs /newroot
for d in usr lib64 etc root modules home opt srv.tar hltest.sh paneltest; do
  cp -a /$d /newroot/
done
ln -s usr/bin /newroot/bin
ln -s usr/sbin /newroot/sbin
ln -s usr/lib /newroot/lib
mkdir -p /newroot/proc /newroot/sys /newroot/dev /newroot/run /newroot/tmp /newroot/var/lib/docker /newroot/var/lib/containerd /newroot/var/tmp
ln -s /run /newroot/var/run
chown -R 0:0 /newroot
chmod 4755 /newroot/usr/bin/newuidmap /newroot/usr/bin/newgidmap
chmod 1777 /newroot/tmp /newroot/var/tmp
for f in usr/bin/busybox bin/sh usr/bin/runc usr/bin/dockerd-rootless.sh usr/lib/systemd/systemd hltest.sh paneltest; do
  test -x /newroot/$f || { echo "HL102S FAIL missing $f"; exit 1; }
done
echo 'HL102S INFO stage-ready'
exec /usr/bin/busybox switch_root /newroot /usr/lib/systemd/systemd
"""
    rq.write(fs + "/init", stage_init, 0o755)
    initrd = os.path.join(root, "initrd.gz")
    rq.mkinitrd(fs, initrd)
    print(f"HL102 INFO initrd bytes={os.path.getsize(initrd)} rootlesskit={rootless} kernel={kernel}")
    return kernel, initrd


def main():
    qemu = os.environ.get("HL_QEMU") or shutil.which("qemu-system-x86_64") or (rq.hostroot() + "/usr/bin/qemu-system-x86_64" if rq.hostroot() else "")
    if not qemu or not os.path.exists(qemu):
        print("SKIP qemu")
        return 77
    work = os.environ.get("HL_WORK", "")
    root = tempfile.mkdtemp(prefix="hl102s-qemu-", dir=os.path.expanduser(work) if work else None)
    try:
        built = build(root)
        if not built:
            return 77
        kernel, initrd = built
        args = [
            qemu, "-cpu", "max", "-m", os.environ.get("HL102_RAM", "1536"),
            "-smp", os.environ.get("HL102_SMP", "2"), "-no-reboot", "-kernel", kernel,
            "-initrd", initrd, "-append", "console=ttyS0 panic=1 random.trust_cpu=on quiet systemd.getty_auto=no systemd.log_color=no systemd.log_target=console",
            "-nodefaults", "-display", "none", "-serial", "stdio", "-monitor", "none", "-nic", "none",
        ]
        if rq.hostroot():
            for share in ("/usr/share/qemu", "/usr/share/seabios"):
                if os.path.isdir(rq.hostroot() + share):
                    args += ["-L", rq.hostroot() + share]
        lock_path = os.path.expanduser(os.environ.get("HL_QEMU_LOCK", "~/workspace/.hl101-qemu.lock"))
        os.makedirs(os.path.dirname(lock_path), exist_ok=True)
        print("HL102 INFO waiting-qemu-lock " + lock_path, flush=True)
        with open(lock_path, "w") as lock:
            fcntl.flock(lock, fcntl.LOCK_EX)
            print("HL102 INFO qemu-start phase=systemd-rootless", flush=True)
            start = time.time()
            try:
                result = subprocess.run(args, capture_output=True, text=True, timeout=int(os.environ.get("HL102_TIMEOUT", "1200")), env=rq.host_env())
                output = result.stdout + result.stderr
                returncode = result.returncode
            except subprocess.TimeoutExpired as error:
                output = (error.stdout or b"").decode(errors="replace") if isinstance(error.stdout, bytes) else (error.stdout or "")
                returncode = 124
            wall = time.time() - start
        if INSTALL:
            lines = [line.split("HL107I ", 1)[1].strip() for line in output.splitlines() if "HL107I " in line]
            print(lines, "rc", returncode)
            return int(bool(returncode or lines != ["DONE PASS", "STEP fresh", "STEP upgraded",
                                                   "STEP rolled-back", "STEP reinstalled", "STEP removed"]))
        if STORAGE:
            lines = [line.split("HL107M ", 1)[1].strip() for line in output.splitlines() if "HL107M " in line]
            for line in lines:
                print(line[:220])
            want = sorted("Test" + n for names in MOUNT_TESTS.values() for n in names.split())
            got = sorted(m[1] for line in lines if (m := re.match(r"--- PASS: (Test\w+) ", line)))
            print(f"storage pass={len(got)}/{len(want)} wall={wall:.1f}s rc={returncode}")
            return int(bool(returncode or got != want or "finished" not in lines or
                            any(f"{pkg} rc=0" not in lines for pkg in MOUNT_TESTS)))
        markers = []
        for line in output.splitlines():
            marker = re.sub(r"^\[\s*\d+\.\d+\]\s+busybox\[\d+\]:\s+", "", line.strip())
            if marker.startswith(("HL102S ", "HL102 ")):
                print(marker[:600])
                markers.append(marker)
        passed = {line.split()[2] for line in markers if line.startswith("HL102S PASS ") and len(line.split()) > 2}
        failed = [line for line in markers if line.startswith("HL102S FAIL ")]
        bound = [line for line in markers if line.startswith("HL102S BOUND ")]
        missing = [name for name in REQUIRED if name not in passed]
        adopted = "live-restore-adopted" in passed
        print(f"HL102 INFO qemu-done wall={wall:.1f}s rc={returncode} pass={len(passed)} fail={len(failed)} bound={len(bound)} adopted={adopted} missing={','.join(missing)}")
        if returncode or failed or missing or "HL102S DONE PASS" not in markers:
            print(output[-12000:])
            return 1
        if bound or "HL102S SUMMARY pass=17 fail=0" not in markers:
            print("FAIL systemd-rootless tanpa bukti adopsi dan exec")
            return 1
        print("PASS systemd_rootless_qemu cold=%s adopted=%s bound=%d" % (COLD, adopted, len(bound)))
        return 0
    finally:
        if os.environ.get("HL102_KEEP") != "1":
            shutil.rmtree(root, ignore_errors=True)
        else:
            print("HL102 INFO kept " + root)


if __name__ == "__main__":
    sys.exit(main())
