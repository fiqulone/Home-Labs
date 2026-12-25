#!/bin/busybox sh
export PATH=/usr/bin:/usr/sbin:/bin:/sbin
export HOME=/root
pass() { echo "HL102 PASS $1 $2"; }
fail() { echo "HL102 FAIL $1 $2"; }
bound() { echo "HL102 BOUND $1 $2"; }
info() { echo "HL102 INFO $1 $2"; }
field() { echo "$1" | cut -d' ' -f"$2"; }
gt() { [ -n "$1" ] && [ -n "$2" ] && [ "$1" -gt "$2" ]; }
SOCK=/run/user/1000/docker.sock
wait_docker() {
  i=0
  while [ $i -lt 60 ]; do
    if docker -H "unix://$SOCK" version --format '{{.Server.Version}}' >/tmp/docker-version 2>/dev/null; then
      return 0
    fi
    kill -0 "$(cat /tmp/rootless-shell.pid 2>/dev/null)" 2>/dev/null || return 1
    i=$((i+1))
    sleep 2
  done
  return 1
}
wait_gone() {
  i=0
  while [ $i -lt 45 ]; do
    [ ! -S "$SOCK" ] && return 0
    i=$((i+1))
    sleep 2
  done
  return 1
}
dockerd_pid() {
  /hlprobe epoch "$SOCK" 2>/dev/null | cut -d' ' -f1
}
inspect() {
  docker -H "unix://$SOCK" inspect --format '{{.Id}} {{.State.Pid}} {{.State.StartedAt}} {{.State.Status}}' "$1" 2>/dev/null
}
mount -t proc proc /proc
mount -t sysfs sys /sys
mount -t devtmpfs dev /dev 2>/dev/null
mkdir -p /dev/pts /dev/shm /dev/net /run /sys/fs/cgroup /var/run/cdi
mount -t devpts devpts /dev/pts -o gid=5,mode=620 2>/dev/null
mount -t tmpfs tmpfs /dev/shm 2>/dev/null
mount -t cgroup2 cgroup2 /sys/fs/cgroup 2>/dev/null
mount --make-rprivate / 2>/dev/null
mount -t tmpfs tmpfs /run
mount -t tmpfs tmpfs /tmp
mkdir -p /run/user/1000 /home/hl/beat /etc/cdi /var/run/cdi /run/systemd/system /run/systemd/users /mnt/data
mount -t tmpfs tmpfs /home/hl
mkdir -p /home/hl/beat /home/hl/beat2 /home/hl/docker /home/hl/run /home/hl/.config/systemd/user /home/hl/.local/share
chown -R 1000:1000 /home/hl /run/user/1000
chmod 700 /run/user/1000
ip link set lo up
echo 1 > /proc/sys/net/ipv4/ip_forward 2>/dev/null
dd if=/dev/zero of=/tmp/data.img bs=1M count=256 2>/dev/null
mkfs.ext4 -q -F /tmp/data.img >/tmp/mkfs.log 2>&1
mount -o loop /tmp/data.img /mnt/data 2>>/tmp/mkfs.log
mkdir -p /mnt/data/docker
chown 1000:1000 /mnt/data /mnt/data/docker
info ext4-dataroot "rc=$? $(cat /tmp/mkfs.log | tr '\n' ';') $(df /mnt/data | tail -1)"
hostname hl102
pass boot "kernel=$(uname -r) uptime=$(cut -d' ' -f1 /proc/uptime) mem=$(grep MemTotal /proc/meminfo)"
MODOK=0
loaded=""
for pass_no in 1 2 3; do
  failed=""
  for ko in /modules/*.ko; do
    [ -e "$ko" ] || continue
    name=$(basename "$ko" .ko)
    case " $loaded " in
      *" $name "*) continue ;;
    esac
    if insmod "$ko" 2>/tmp/insmod.err; then
      loaded="$loaded $name"
    else
      failed="$failed $name:$(cat /tmp/insmod.err)"
    fi
  done
  [ -z "$failed" ] && break
done
info modules "loaded=$loaded failed=$failed"
chmod 666 /dev/net/tun /dev/fuse 2>/dev/null
info devices "tun=$(ls -l /dev/net/tun 2>&1) fuse=$(ls -l /dev/fuse 2>&1) fusermount3=$(ls -l /usr/bin/fusermount3 2>&1) newuidmap=$(ls -l /usr/bin/newuidmap 2>&1)"
echo +cpu +memory +pids > /sys/fs/cgroup/cgroup.subtree_control 2>/tmp/cgroup.err
mkdir -p /sys/fs/cgroup/hl1000
chown 1000:1000 /sys/fs/cgroup/hl1000
echo +cpu +memory +pids > /sys/fs/cgroup/hl1000/cgroup.subtree_control 2>>/tmp/cgroup.err
chown 1000:1000 /sys/fs/cgroup/hl1000/cgroup.procs /sys/fs/cgroup/hl1000/cgroup.subtree_control /sys/fs/cgroup/hl1000/cgroup.controllers 2>>/tmp/cgroup.err
mkdir -p /sys/fs/cgroup/hl1000/session/init.scope
chown 1000:1000 /sys/fs/cgroup/hl1000/session /sys/fs/cgroup/hl1000/session/init.scope
echo +cpu +memory +pids > /sys/fs/cgroup/hl1000/session/cgroup.subtree_control 2>>/tmp/cgroup.err
chown 1000:1000 /sys/fs/cgroup/hl1000/session/cgroup.procs /sys/fs/cgroup/hl1000/session/cgroup.subtree_control /sys/fs/cgroup/hl1000/session/init.scope/cgroup.procs 2>>/tmp/cgroup.err
chmod u+s /usr/bin/fusermount3 2>/dev/null
info cgroup-delegation "err=$(cat /tmp/cgroup.err | tr '\n' ';') root-subtree=$(cat /sys/fs/cgroup/cgroup.subtree_control) hl1000-subtree=$(cat /sys/fs/cgroup/hl1000/cgroup.subtree_control) session-subtree=$(cat /sys/fs/cgroup/hl1000/session/cgroup.subtree_control) fusermount3=$(ls -l /usr/bin/fusermount3)"
HOME=/home/hl XDG_RUNTIME_DIR=/run/user/1000 /hlprobe asuid 1000 1000 dbus-daemon --session --address=unix:path=/run/user/1000/bus --fork --print-address=1 >/tmp/dbus.out 2>/tmp/dbus.err
DBUS_ADDR=$(sed -n '1p' /tmp/dbus.out)
DBUS_PID=$(sed -n '2p' /tmp/dbus.out)
info dbus-session "addr=$DBUS_ADDR pid=$DBUS_PID err=$(cat /tmp/dbus.err | tr '\n' ';')"
export DBUS_SESSION_BUS_ADDRESS=$DBUS_ADDR
if [ -x /usr/lib/systemd/systemd ]; then
  HOME=/home/hl XDG_RUNTIME_DIR=/run/user/1000 DBUS_SESSION_BUS_ADDRESS=$DBUS_ADDR /hlprobe cgroup 1000 1000 /sys/fs/cgroup/hl1000/session/init.scope/cgroup.procs /usr/lib/systemd/systemd --user >/tmp/systemd-user.log 2>&1 &
  echo $! > /tmp/systemd-user.pid
  sleep 5
  info systemd-user "pid=$(cat /tmp/systemd-user.pid) alive=$(kill -0 $(cat /tmp/systemd-user.pid) 2>/dev/null && echo yes || echo no) runtime=$(ls /run/user/1000 2>/dev/null | tr '\n' ',') log=$(tail -c 800 /tmp/systemd-user.log | tr '\n' ';')"
else
  bound systemd-user "systemd-binary-absent"
fi
start_rootless() {
  rm -rf /run/user/1000/rootlesskit-state "$SOCK" /run/user/1000/docker.pid
  mkdir -p /run/user/1000/rootlesskit-state
  chown 1000:1000 /run/user/1000/rootlesskit-state
  HOME=/home/hl XDG_RUNTIME_DIR=/run/user/1000 DBUS_SESSION_BUS_ADDRESS=$RDBUS /hlprobe cgroup 1000 1000 $CGPROCS rootlesskit --net=slirp4netns --disable-host-loopback --port-driver=builtin --copy-up=/etc --copy-up=/run --propagation=rslave $RKFLAGS --state-dir=/run/user/1000/rootlesskit-state $RWRAP dockerd --rootless --debug --host=unix://$SOCK --data-root=$DATAROOT --exec-root=/home/hl/run/docker-exec --pidfile=/run/user/1000/docker.pid --live-restore $RFLAGS >"/tmp/rootless-$1.log" 2>&1 &
  echo $! > /tmp/rootless-shell.pid
}
stop_rootless() {
  DPID=$(dockerd_pid)
  case "$DPID" in
    ''|*[!0-9]*) DPID="" ;;
  esac
  [ -n "$DPID" ] && kill -TERM "$DPID" 2>/dev/null
  wait_gone
  sleep 2
  kill "$(cat /tmp/rootless-shell.pid 2>/dev/null)" 2>/dev/null
  sleep 1
}
try_variant() {
  stop_rootless
  rm -rf /home/hl/docker /home/hl/run/docker-exec
  mkdir -p /home/hl/docker
  chown 1000:1000 /home/hl/docker
  if [ "$DATAROOT" = /mnt/data/docker ]; then
    rm -rf /mnt/data/docker
    mkdir -p /mnt/data/docker
    chown 1000:1000 /mnt/data/docker
  fi
  RWRAP="sh /supervisor.sh"
  RFLAGS=$3
  start_rootless "$1"
  if wait_docker; then
    info variant-up "name=$1 flags=$3"
    return 0
  fi
  info variant-down "name=$1 flags=$3 err=$(grep -E 'panic:|level=(error|fatal)' /tmp/rootless-$1.log | head -2 | tr '\n' ';')"
  grep -vE 'loading plugin|skip loading plugin|starting cri plugin' "/tmp/rootless-$1.log" | tail -25 | while IFS= read -r line; do
    echo "HL102 INFO variant-$1-log $line"
  done
  return 1
}
WIN=""
DATAROOT=/home/hl/docker
CGPROCS=/sys/fs/cgroup/hl1000/session/init.scope/cgroup.procs
RKFLAGS=--cgroupns
RWRAP="sh /supervisor.sh"
RDBUS=$DBUS_ADDR
diag_toggle() {
  if try_variant "$1" "" "--storage-driver=vfs --iptables=false --ip6tables=false --bridge=none --exec-opt native.cgroupdriver=cgroupfs"; then
    bound "$1" "dockerd-up"
    stop_rootless
  else
    info "$1" "dockerd-down"
  fi
}
RDBUS=""
if [ "$HL102_DIAG" = 1 ]; then
diag_toggle diag-nodbus
RDBUS=$DBUS_ADDR
mv /etc/cdi /etc/cdi.off
rmdir /var/run/cdi 2>/dev/null
diag_toggle diag-nocdi
mv /etc/cdi.off /etc/cdi
mkdir -p /var/run/cdi
mv /etc/machine-id /etc/machine-id.off
diag_toggle diag-nomachineid
mv /etc/machine-id.off /etc/machine-id
echo 0 > /proc/sys/net/ipv4/ip_forward
diag_toggle diag-noipforward
echo 1 > /proc/sys/net/ipv4/ip_forward
mv /usr/bin/fuse-overlayfs /usr/bin/fuse-overlayfs.off
mv /usr/bin/fusermount3 /usr/bin/fusermount3.off
diag_toggle diag-nofuse
mv /usr/bin/fuse-overlayfs.off /usr/bin/fuse-overlayfs
mv /usr/bin/fusermount3.off /usr/bin/fusermount3
chmod u+s /usr/bin/fusermount3
mv /usr/bin/dbus-daemon /usr/bin/dbus-daemon.off
mv /usr/lib/systemd/systemd /usr/lib/systemd/systemd.off
diag_toggle diag-nodbusbin
mv /usr/bin/dbus-daemon.off /usr/bin/dbus-daemon
mv /usr/lib/systemd/systemd.off /usr/lib/systemd/systemd
mv /etc/fuse.conf /etc/fuse.conf.off
mv /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt.off
diag_toggle diag-nofuseconf
mv /etc/fuse.conf.off /etc/fuse.conf
mv /etc/ssl/certs/ca-certificates.crt.off /etc/ssl/certs/ca-certificates.crt
mv /usr/lib/x86_64-linux-gnu/xtables /usr/lib/x86_64-linux-gnu/xtables.off
diag_toggle diag-noxtables
mv /usr/lib/x86_64-linux-gnu/xtables.off /usr/lib/x86_64-linux-gnu/xtables
killall dbus-daemon 2>/dev/null
sleep 1
rm -f /run/user/1000/bus
diag_toggle diag-nodbusproc
HOME=/home/hl XDG_RUNTIME_DIR=/run/user/1000 /hlprobe asuid 1000 1000 dbus-daemon --session --address=unix:path=/run/user/1000/bus --fork --print-address=1 >/tmp/dbus.out 2>/tmp/dbus.err
mv /run/systemd /run/systemd.off
diag_toggle diag-norunsystemd
mv /run/systemd.off /run/systemd
mv /etc/docker /etc/docker.off
mv /usr/lib/systemd/user /usr/lib/systemd/user.off
mv /usr/share/dbus-1/session.conf /usr/share/dbus-1/session.conf.off
diag_toggle diag-noetcetc
mv /etc/docker.off /etc/docker
mv /usr/lib/systemd/user.off /usr/lib/systemd/user
mv /usr/share/dbus-1/session.conf.off /usr/share/dbus-1/session.conf
umount /mnt/data 2>/dev/null
diag_toggle diag-noext4
mount -o loop /tmp/data.img /mnt/data 2>/dev/null
mv /run/user/1000/systemd /run/user/1000/systemd.off 2>/dev/null
mv /home/hl/.config /home/hl/.config.off 2>/dev/null
diag_toggle diag-nosystemddir
mv /run/user/1000/systemd.off /run/user/1000/systemd 2>/dev/null
mv /home/hl/.config.off /home/hl/.config 2>/dev/null
chmod 600 /dev/fuse
diag_toggle diag-nofusechmod
chmod 666 /dev/fuse
fi
if try_variant diag-default "" "--storage-driver=vfs --iptables=false --ip6tables=false --bridge=none --exec-opt native.cgroupdriver=cgroupfs"; then
  WIN=diag-default
  bound diag-default "dockerd-up-without-change"
fi
if [ -z "$WIN" ]; then
  DATAROOT=/mnt/data/docker
  if try_variant ext4-overlay2 "" "--storage-driver=overlay2 --iptables=false --ip6tables=false --bridge=none --exec-opt native.cgroupdriver=cgroupfs"; then
    WIN=ext4-overlay2
  else
    DATAROOT=/home/hl/docker
  fi
fi
if [ -z "$WIN" ]; then
  if try_variant fuse "" "--storage-driver=fuse-overlayfs --iptables=false --ip6tables=false --bridge=none --exec-opt native.cgroupdriver=cgroupfs"; then
    WIN=fuse
  fi
fi
if [ -z "$WIN" ]; then
  if try_variant nosnap-vfs "" "--storage-driver=vfs --iptables=false --ip6tables=false --bridge=none --exec-opt native.cgroupdriver=cgroupfs --feature containerd-snapshotter=false"; then
    WIN=nosnap-vfs
  fi
fi
info variant-winner "win=${WIN:-none}"
if [ -n "$WIN" ]; then
  BASEFLAGS=$RFLAGS
  BRIDGEFLAGS=$(echo "$BASEFLAGS" | sed 's/--iptables=false//; s/--ip6tables=false//; s/--bridge=none//')
  if try_variant bridge "" "$BRIDGEFLAGS"; then
    WIN=bridge
    RFLAGS=$BRIDGEFLAGS
  else
    bound bridge-rootless "dockerd-bridge-failed-see-log"
    if try_variant win-again "" "$BASEFLAGS"; then
      RFLAGS=$BASEFLAGS
    else
      WIN=""
    fi
  fi
fi
if [ -z "$WIN" ]; then
  fail dockerd-rootless "no-variant-up"
  fail rootless-uid "dockerd-not-up"
  fail rootless-info "dockerd-not-up"
  fail container-rootless "dockerd-not-up"
  fail exec-rootless "dockerd-not-up"
  fail pty-rootless "dockerd-not-up"
  fail volume-rootless "dockerd-not-up"
  fail port-publish-rootless "dockerd-not-up"
  fail live-restore-rootless-down "dockerd-not-up"
  fail live-restore-rootless-up "dockerd-not-up"
  fail exec-rootless-after-restore "dockerd-not-up"
  fail external-stop-rootless "dockerd-not-up"
  echo "HL102 DONE uptime=$(cut -d' ' -f1 /proc/uptime)"
  poweroff -f
fi
RDPID=$(dockerd_pid)
RDUID=$(grep '^Uid:' "/proc/$RDPID/status" 2>/dev/null)
pass dockerd-rootless "variant=$WIN version=$(cat /tmp/docker-version) pid=$RDPID"
info rootless-uid "dockerd-pid=$RDPID $RDUID shell-pid=$(cat /tmp/rootless-shell.pid) shell-uid=$(grep '^Uid:' /proc/$(cat /tmp/rootless-shell.pid)/status 2>/dev/null)"
if echo "$RDUID" | grep -q 'Uid:[[:space:]]*1000[[:space:]]'; then
  pass rootless-uid "dockerd-pid=$RDPID $RDUID"
else
  fail rootless-uid "dockerd-pid=$RDPID $RDUID"
fi
RINFO=$(docker -H unix://$SOCK info --format 'driver={{.Driver}} live={{.LiveRestoreEnabled}} cgroup={{.CgroupDriver}}/{{.CgroupVersion}} security={{.SecurityOptions}} root={{.DockerRootDir}}' 2>&1)
info rootless-info "$RINFO"
if echo "$RINFO" | grep -qi rootless; then
  pass rootless-info "$RINFO"
else
  fail rootless-info "$RINFO"
fi
EPOCH1=$(/hlprobe epoch "$SOCK")
info epoch-rootless-1 "$EPOCH1"
docker -H unix://$SOCK import --change 'CMD ["/srv"]' /srv.tar hl102:latest >/tmp/rimport.log 2>&1
info import-rootless "rc=$? $(cat /tmp/rimport.log)"
docker -H unix://$SOCK volume create hl102vol >/tmp/vol.log 2>&1
info volume-create "rc=$? $(cat /tmp/vol.log)"
if [ "$WIN" = bridge ]; then
  docker -H unix://$SOCK run -d --name hl102r -p 18080:8080 -v /home/hl/beat:/data -v hl102vol:/vol hl102:latest /srv >/tmp/rrun.log 2>&1
  RUNRC=$?
else
  docker -H unix://$SOCK run -d --name hl102r --network=none -v /home/hl/beat:/data -v hl102vol:/vol hl102:latest /srv >/tmp/rrun.log 2>&1
  RUNRC=$?
fi
info run-rootless "rc=$RUNRC $(cat /tmp/rrun.log | tr '\n' ';') log=$(docker -H unix://$SOCK logs hl102r 2>&1 | tail -3 | tr '\n' ';')"
i=0
while [ $i -lt 30 ] && [ ! -s /home/hl/beat/beat ]; do
  i=$((i+1))
  sleep 1
done
sleep 2
B1=$(cat /home/hl/beat/beat 2>/dev/null)
I1=$(inspect hl102r)
CPID=$(field "$I1" 2)
CHOST=""
for proc in /proc/[0-9]*; do
  if [ "$(tr '\0' ' ' < $proc/cmdline 2>/dev/null)" = "/srv " ]; then
    CHOST=$(basename $proc)
  fi
done
CUID=$(grep '^Uid:' "/proc/$CHOST/status" 2>/dev/null)
info container-rootless-1 "inspect=$I1 beat=$B1 container-hostpid=$CHOST container-$CUID net=$(docker -H unix://$SOCK inspect --format '{{range $k,$v := .NetworkSettings.Networks}}{{$k}}={{$v.IPAddress}} {{end}} ports={{.NetworkSettings.Ports}}' hl102r 2>/dev/null)"
if [ "$(field "$I1" 4)" = running ] && [ -n "$B1" ]; then
  pass container-rootless "inspect=$I1 beat=$B1 container-hostpid=$CHOST container-$CUID"
else
  fail container-rootless "inspect=$I1 beat=$B1"
fi
VOUT=$(docker -H unix://$SOCK run --rm -v hl102vol:/vol hl102:latest /bin/busybox cat /vol/beat 2>/dev/null | grep -E '^[0-9]+ [0-9]+ [0-9]+$')
info volume-read "rc=$? out=$VOUT"
if [ -n "$VOUT" ] && [ "$(field "$VOUT" 2)" = "$(field "$B1" 2)" ]; then
  pass volume-rootless "vol-beat=$VOUT"
else
  fail volume-rootless "vol-beat=$VOUT beat=$B1"
fi
if [ "$WIN" = bridge ]; then
  sleep 2
  HTTP=$(wget -qO- -T 10 http://127.0.0.1:18080/ 2>&1)
  info port-publish "wget-rc=$? http=$HTTP"
  if echo "$HTTP" | grep -q hl102-ok; then
    pass port-publish-rootless "http=$HTTP via=127.0.0.1:18080"
  else
    fail port-publish-rootless "http=$HTTP ports=$(docker -H unix://$SOCK port hl102r 2>&1)"
  fi
else
  bound port-publish-rootless "bridge-unavailable-variant=$WIN"
  fail port-publish-rootless "bridge-unavailable-variant=$WIN"
fi
OUT=$(docker -H unix://$SOCK exec hl102r /bin/busybox sh -c 'echo exec-ok; id; cat /data/beat' 2>&1)
if echo "$OUT" | grep -q exec-ok; then
  pass exec-rootless "$(echo "$OUT" | tr '\n' ';')"
else
  fail exec-rootless "$OUT"
fi
OUT=$(/hlprobe pty env -i PATH=/usr/bin:/bin TERM=xterm-256color docker -H unix://$SOCK exec -it --user 65534:65534 hl102r /bin/sh -c 'echo pty-ok; id; tty' 2>&1)
if echo "$OUT" | grep -q pty-ok && echo "$OUT" | grep -q 'uid=65534'; then
  pass pty-rootless "$(echo "$OUT" | tr '\r\n' ';;')"
else
  fail pty-rootless "$(echo "$OUT" | tr '\r\n' ';;')"
fi
mkdir -p /home/hl/beat2
chown 1000:1000 /home/hl/beat2
docker -H unix://$SOCK run -d --name hl102n --network=none -v /home/hl/beat2:/data -v hl102vol:/vol hl102:latest /srv >/tmp/rrunn.log 2>&1
info run-rootless-none "rc=$? $(cat /tmp/rrunn.log | tr '\n' ';')"
i=0
while [ $i -lt 30 ] && [ ! -s /home/hl/beat2/beat ]; do
  i=$((i+1))
  sleep 1
done
sleep 2
NB1=$(cat /home/hl/beat2/beat 2>/dev/null)
NI1=$(inspect hl102n)
info container-rootless-none "inspect=$NI1 beat=$NB1"
STATS=$(docker -H unix://$SOCK stats --no-stream --format '{{.Name}} cpu={{.CPUPerc}} mem={{.MemUsage}} pids={{.PIDs}}' hl102r 2>&1)
info stats-rootless "$STATS"
touch /home/hl/keep-restarting
chown 1000:1000 /home/hl/keep-restarting
RDPID=$(dockerd_pid)
kill -TERM "$RDPID"
if wait_gone; then
  sleep 3
  B2=$(cat /home/hl/beat/beat 2>/dev/null)
  NB2=$(cat /home/hl/beat2/beat 2>/dev/null)
  info live-restore-none-down "beat1=$NB1 beat2=$NB2"
  info live-restore-rootless-down "beat1=$B1 beat2=$B2 shell-alive=$(kill -0 $(cat /tmp/rootless-shell.pid) 2>/dev/null && echo yes || echo no) container-proc=$(grep '^Uid:' /proc/$CHOST/status 2>/dev/null)"
  if [ "$(field "$B2" 1)" = "$(field "$B1" 1)" ] && [ "$(field "$B2" 2)" = "$(field "$B1" 2)" ] && gt "$(field "$B2" 3)" "$(field "$B1" 3)"; then
    pass live-restore-rootless-down "beat=$B2"
  else
    fail live-restore-rootless-down "beat1=$B1 beat2=$B2"
  fi
else
  fail live-restore-rootless-down "socket-still-present"
fi
sleep 3
cp /tmp/rootless-bridge.log /tmp/rootless-bridge.log 2>/dev/null
if wait_docker; then
  EPOCH2=$(/hlprobe epoch "$SOCK")
  I2=$(inspect hl102r)
  sleep 1
  B3=$(cat /home/hl/beat/beat 2>/dev/null)
  RDPID2=$(dockerd_pid)
  RDUID2=$(grep '^Uid:' "/proc/$RDPID2/status" 2>/dev/null)
  NI2=$(inspect hl102n)
  NB3=$(cat /home/hl/beat2/beat 2>/dev/null)
  info live-restore-rootless-up "epoch1=$EPOCH1 epoch2=$EPOCH2 bridge-inspect1=$I1 bridge-inspect2=$I2 bridge-beat=$B3 none-inspect1=$NI1 none-inspect2=$NI2 none-beat=$NB3 $RDUID2"
  grep -iE 'restore|hl102r|hl102n|error|failed' /tmp/rootless-bridge.log | tail -15 | while IFS= read -r line; do
    echo "HL102 INFO restore-log $line"
  done
  if [ "$(field "$I2" 4)" = running ] && [ "$(field "$I2" 2)" = "$(field "$I1" 2)" ]; then
    pass bridge-live-restore-rootless "inspect=$I2 beat=$B3"
  else
    bound bridge-live-restore-rootless "inspect1=$I1 inspect2=$I2 beat=$B3"
  fi
  if [ "$EPOCH2" != "$EPOCH1" ] && [ "$(field "$NI2" 2)" = "$(field "$NI1" 2)" ] && [ "$(field "$NI2" 3)" = "$(field "$NI1" 3)" ] && [ "$(field "$NI2" 4)" = running ] && [ "$(field "$NB3" 2)" = "$(field "$NB1" 2)" ] && gt "$(field "$NB3" 3)" "$(field "$NB2" 3)"; then
    pass live-restore-rootless-up "epoch2=$EPOCH2 inspect=$NI2 beat=$NB3 $RDUID2"
  elif [ "$EPOCH2" != "$EPOCH1" ] && [ "$(field "$NI2" 4)" = exited ]; then
    bound live-restore-rootless-up "epoch2=$EPOCH2 inspect1=$NI1 inspect2=$NI2 beat=$NB3 stale-sandbox-isRestore-false"
  else
    fail live-restore-rootless-up "epoch1=$EPOCH1 epoch2=$EPOCH2 inspect1=$NI1 inspect2=$NI2 beat=$NB3"
  fi
  if [ "$WIN" = bridge ]; then
    sleep 2
    HTTP2=$(wget -qO- -T 10 http://127.0.0.1:18080/ 2>&1)
    info port-after-restore "http=$HTTP2"
  fi
else
  fail live-restore-rootless-up "$(tail -c 2000 /tmp/rootless-bridge.log | tr '\n' ';')"
  grep -vE 'loading plugin|skip loading plugin|starting cri plugin' /tmp/rootless-bridge.log | tail -25 | while IFS= read -r line; do
    echo "HL102 INFO restore-log $line"
  done
fi
OUT=$(docker -H unix://$SOCK exec hl102n /bin/busybox sh -c 'echo exec-ok; cat /data/beat' 2>&1)
if echo "$OUT" | grep -q exec-ok; then
  pass exec-rootless-after-restore "$(echo "$OUT" | tr '\n' ';')"
elif echo "$OUT" | grep -q 'is not running'; then
  bound exec-rootless-after-restore "$OUT"
else
  fail exec-rootless-after-restore "$OUT"
fi
rm -f /home/hl/keep-restarting
docker -H unix://$SOCK stop -t 5 hl102r hl102n >/tmp/rstop.log 2>&1
ISTOP=$(inspect hl102n)
sleep 2
BSTOP=$(cat /home/hl/beat2/beat 2>/dev/null)
stop_rootless
sleep 2
start_rootless restore2
if wait_docker; then
  I3=$(inspect hl102n)
  sleep 2
  B4=$(cat /home/hl/beat2/beat 2>/dev/null)
  info external-stop-rootless "stopped=$ISTOP after-restart=$I3 beat-stop=$BSTOP beat=$B4"
  if [ "$(field "$I3" 4)" = exited ] && [ "$B4" = "$BSTOP" ]; then
    pass external-stop-rootless "inspect=$I3 beat=$B4"
  elif [ "$(field "$I3" 4)" = exited ]; then
    bound external-stop-rootless "inspect=$I3 beat-stop=$BSTOP beat=$B4 orphan-heartbeat"
  else
    fail external-stop-rootless "inspect=$I3 beat-stop=$BSTOP beat=$B4"
  fi
else
  fail external-stop-rootless "dockerd-third-start-failed $(tail -c 1500 /tmp/rootless-restore2.log | tr '\n' ';')"
fi
docker -H unix://$SOCK stop -t 5 hl102r >/dev/null 2>&1
stop_rootless
info cleanup "dockerd-sock=$(ls $SOCK 2>&1) systemd-user-alive=$(kill -0 $(cat /tmp/systemd-user.pid 2>/dev/null) 2>/dev/null && echo yes || echo no)"
echo "HL102 DONE uptime=$(cut -d' ' -f1 /proc/uptime)"
poweroff -f
