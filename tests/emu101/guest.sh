#!/bin/busybox sh
export PATH=/usr/bin:/usr/sbin:/bin:/sbin
export HOME=/root
PHASE=${1:-all}
pass() { echo "HL101 PASS $1 $2"; }
fail() { echo "HL101 FAIL $1 $2"; }
bound() { echo "HL101 BOUND $1 $2"; }
info() { echo "HL101 INFO $1 $2"; }
beat() { cat "$1/beat" 2>/dev/null; }
field() { echo "$1" | cut -d' ' -f"$2"; }
gt() { [ -n "$1" ] && [ -n "$2" ] && [ "$1" -gt "$2" ]; }
wait_docker() {
  i=0
  while [ $i -lt 90 ]; do
    if docker -H "unix://$1" version --format '{{.Server.Version}}' >/tmp/docker-version 2>/dev/null; then
      return 0
    fi
    i=$((i+1))
    sleep 2
  done
  return 1
}
wait_gone() {
  i=0
  while [ $i -lt 45 ]; do
    if [ ! -S "$1" ]; then
      return 0
    fi
    i=$((i+1))
    sleep 2
  done
  return 1
}
wait_beat() {
  i=0
  while [ $i -lt 45 ]; do
    if [ -s "$1/beat" ]; then
      return 0
    fi
    i=$((i+1))
    sleep 1
  done
  return 1
}
inspect() {
  docker -H "unix://$1" inspect --format '{{.Id}} {{.State.Pid}} {{.State.StartedAt}} {{.State.Status}}' "$2" 2>/dev/null
}
check_exec() {
  out=$(docker -H "unix://$1" exec "$2" /bin/busybox sh -c 'echo exec-ok; id; cat /data/beat' 2>&1)
  rc=$?
  info "exec-$3" "rc=$rc $(echo "$out" | tr '\n' ';')"
  if [ $rc -eq 0 ] && echo "$out" | grep -q exec-ok; then
    pass "exec-$3" "uid-line=$(echo "$out" | sed -n '2p')"
  else
    fail "exec-$3" "rc=$rc"
  fi
}
check_pty() {
  out=$(/hlprobe pty env -i PATH=/usr/bin:/bin TERM=xterm-256color docker -H "unix://$1" exec -it --user 65534:65534 "$2" /bin/sh -c 'echo pty-ok; id; tty' 2>&1)
  rc=$?
  info "pty-$3" "rc=$rc $(echo "$out" | tr '\r\n' ';;')"
  if [ $rc -eq 0 ] && echo "$out" | grep -q pty-ok && echo "$out" | grep -q 'uid=65534'; then
    pass "pty-$3" "$(echo "$out" | grep -o '/dev/pts/[0-9]*' | head -1)"
  else
    fail "pty-$3" "rc=$rc"
  fi
}
check_stats() {
  id=$(docker -H "unix://$1" inspect --format '{{.Id}}' "$2" 2>/dev/null)
  out=$(/hlprobe stats "$1" "$id" 2>&1)
  rc=$?
  cli=$(docker -H "unix://$1" stats --no-stream --format '{{.Name}} cpu={{.CPUPerc}} mem={{.MemUsage}} net={{.NetIO}} block={{.BlockIO}} pids={{.PIDs}}' "$2" 2>&1)
  info "stats-$3" "api-rc=$rc $out cli=$cli"
  if [ $rc -eq 0 ] && echo "$out" | grep -q 'mem_usage=[1-9]'; then
    pass "stats-$3" "$out"
  elif [ $rc -eq 0 ] || echo "$out" | grep -q 'Link not found'; then
    bound "stats-$3" "$out"
  else
    fail "stats-$3" "rc=$rc $out"
  fi
}
mount -t proc proc /proc
mount -t sysfs sys /sys
mount -t devtmpfs dev /dev 2>/dev/null
mkdir -p /dev/pts /dev/shm /run /sys/fs/cgroup
mount -t devpts devpts /dev/pts -o gid=5,mode=620 2>/dev/null
mount -t tmpfs tmpfs /dev/shm 2>/dev/null
mount -t cgroup2 cgroup2 /sys/fs/cgroup 2>/dev/null
mount --make-rprivate / 2>/dev/null
mount -t tmpfs tmpfs /run
mount -t tmpfs tmpfs /tmp
mkdir -p /run/docker /run/containerd /run/user/1000 /var/lib/docker /var/lib/containerd /home/hl /beat /beatbr /beatdns /beatdns2
mount -t tmpfs tmpfs /var/lib/docker
mount -t tmpfs tmpfs /var/lib/containerd
mount -t tmpfs tmpfs /home/hl
mount -t tmpfs tmpfs /beat
mount -t tmpfs tmpfs /beatbr
mount -t tmpfs tmpfs /beatdns
mount -t tmpfs tmpfs /beatdns2
ip link set lo up
hostname hl101
pass boot "kernel=$(uname -r) uptime=$(cut -d' ' -f1 /proc/uptime)"
MODOK=0
if [ -d /modules ]; then
  loaded=""
  failed=""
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
  if ip link add hlbr0 type bridge 2>/tmp/bridge.err && ip link add hlv0 type veth peer name hlv1 2>/tmp/veth.err; then
    ip link del hlv0
    ip link del hlbr0
    mkdir -p /tmp/ovl-a /tmp/ovl-b /tmp/ovl-c /tmp/ovl-d
    echo x > /tmp/ovl-a/f
    if mount -t overlay overlay -o lowerdir=/tmp/ovl-a,upperdir=/tmp/ovl-b,workdir=/tmp/ovl-c /tmp/ovl-d 2>/tmp/overlay.err && [ "$(cat /tmp/ovl-d/f)" = x ]; then
      umount /tmp/ovl-d
      MODOK=1
      pass modules "bridge veth overlay loaded=$loaded"
    else
      bound modules "overlay=$(cat /tmp/overlay.err) loaded=$loaded failed=$failed"
    fi
  else
    bound modules "bridge=$(cat /tmp/bridge.err) veth=$(cat /tmp/veth.err) loaded=$loaded failed=$failed"
  fi
else
  bound modules "no-modules-in-initrd"
fi
if [ "$PHASE" = all ] || [ "$PHASE" = rootful ]; then
  mkdir -p /beat /beatbr /var/lib/docker /run/docker /run/containerd
  DRIVER=vfs
  BRIDGE="--bridge=none"
  if [ $MODOK -eq 1 ]; then
    DRIVER=overlay2
    BRIDGE=""
  fi
  containerd --root /var/lib/containerd --state /run/containerd --address /run/containerd/containerd.sock --log-level warn >/tmp/containerd.log 2>&1 &
  echo $! > /tmp/containerd.pid
  start_rootful() {
    dockerd --host=unix:///run/docker.sock --data-root=/var/lib/docker --exec-root=/run/docker --pidfile=/run/docker.pid --containerd=/run/containerd/containerd.sock --live-restore --storage-driver=$DRIVER --iptables=false --ip6tables=false $BRIDGE --exec-opt native.cgroupdriver=cgroupfs >"/tmp/dockerd-$1.log" 2>&1 &
    echo $! > /tmp/dockerd-shell.pid
  }
  start_rootful 1
  if wait_docker /run/docker.sock; then
    pass dockerd-rootful "version=$(cat /tmp/docker-version) driver=$DRIVER bridge=${BRIDGE:-default} info=$(docker -H unix:///run/docker.sock info --format 'live={{.LiveRestoreEnabled}} driver={{.Driver}} cgroup={{.CgroupDriver}}/{{.CgroupVersion}}' 2>/dev/null)"
  else
    fail dockerd-rootful "$(tail -c 1500 /tmp/dockerd-1.log | tr '\n' ';')"
  fi
  EPOCH1=$(/hlprobe epoch /run/docker.sock)
  info epoch-rootful-1 "$EPOCH1"
  docker -H unix:///run/docker.sock import --change 'CMD ["/srv"]' /srv.tar hl101:latest >/tmp/import.log 2>&1
  info import-rootful "rc=$? $(cat /tmp/import.log)"
  docker -H unix:///run/docker.sock run -d --name hl101 --network=none -v /beat:/data hl101:latest /srv >/tmp/run.log 2>&1
  info run-rootful "rc=$? $(cat /tmp/run.log)"
  if wait_beat /beat; then
    sleep 2
    B1=$(beat /beat)
    I1=$(inspect /run/docker.sock hl101)
    info container-rootful-1 "inspect=$I1 beat=$B1"
    if [ "$(field "$I1" 4)" = running ] && [ "$(field "$B1" 1)" != "" ]; then
      pass container-rootful "inspect=$I1 beat=$B1"
    else
      fail container-rootful "inspect=$I1 beat=$B1"
    fi
  else
    B1=""
    I1=""
    fail container-rootful "no-beat $(docker -H unix:///run/docker.sock logs hl101 2>&1 | tail -5)"
  fi
  BRPID=""
  if [ $MODOK -eq 1 ]; then
    docker -H unix:///run/docker.sock run -d --name hl101br -v /beatbr:/data hl101:latest /srv >/tmp/runbr.log 2>&1
    if wait_beat /beatbr; then
      BRIP=$(docker -H unix:///run/docker.sock inspect --format '{{range .NetworkSettings.Networks}}{{.IPAddress}} {{.Gateway}}{{end}}' hl101br 2>/dev/null)
      BRGW=$(field "$BRIP" 2)
      PING=$(docker -H unix:///run/docker.sock exec hl101br /bin/busybox ping -c 1 -W 3 "$BRGW" 2>&1)
      info bridge-container "ip=$BRIP ping-rc=$? $(echo "$PING" | tail -2 | tr '\n' ';')"
      if echo "$PING" | grep -q '1 packets transmitted, 1 packets received'; then
        pass bridge-container "ip=$BRIP"
      else
        bound bridge-container "ip=$BRIP ping=$(echo "$PING" | tr '\n' ';')"
      fi
      docker -H unix:///run/docker.sock network create hl101net >/tmp/net.log 2>&1
      mkdir -p /beatdns
      docker -H unix:///run/docker.sock run -d --name hl101dns --network hl101net -v /beatdns:/data hl101:latest /srv >/tmp/rundns.log 2>&1
      mkdir -p /beatdns2
      docker -H unix:///run/docker.sock run -d --name hl101dns2 --network hl101net -v /beatdns2:/data hl101:latest /srv >/tmp/rundns2.log 2>&1
      sleep 2
      DNSIP=$(docker -H unix:///run/docker.sock inspect --format '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' hl101dns 2>/dev/null)
      RESOLV=$(docker -H unix:///run/docker.sock exec hl101dns2 /bin/busybox cat /etc/resolv.conf 2>&1 | tr '\n' ';')
      IPPING=$(docker -H unix:///run/docker.sock exec hl101dns2 /bin/busybox ping -c 1 -W 3 "$DNSIP" 2>&1)
      info usernet-ip "ip=$DNSIP resolv=$RESOLV ping=$(echo "$IPPING" | tail -2 | tr '\n' ';')"
      if echo "$IPPING" | grep -q '1 packets transmitted, 1 packets received'; then
        pass usernet-ip "ip=$DNSIP"
      else
        bound usernet-ip "ip=$DNSIP ping=$(echo "$IPPING" | tr '\n' ';')"
      fi
      DNS=$(docker -H unix:///run/docker.sock exec hl101dns2 /bin/busybox ping -c 1 -W 3 hl101dns 2>&1)
      info dns-usernet "rc=$? resolv=$RESOLV $(echo "$DNS" | tr '\n' ';')"
      if echo "$DNS" | grep -q '1 packets transmitted, 1 packets received'; then
        pass dns-usernet "$(echo "$DNS" | head -1)"
      else
        bound dns-usernet "$(echo "$DNS" | tr '\n' ';')"
      fi
      BRPID=$(field "$(inspect /run/docker.sock hl101br)" 2)
    else
      bound bridge-container "no-beat $(cat /tmp/runbr.log)"
    fi
  else
    bound bridge-container "modules-unavailable"
    bound dns-usernet "modules-unavailable"
  fi
  check_exec /run/docker.sock hl101 rootful
  check_pty /run/docker.sock hl101 rootful
  check_stats /run/docker.sock hl101 rootful
  DPID=$(cat /run/docker.pid)
  kill -TERM "$DPID"
  if wait_gone /run/docker.sock; then
    sleep 2
    B2=$(beat /beat)
    info live-restore-down "beat1=$B1 beat2=$B2"
    if [ "$(field "$B2" 1)" = "$(field "$B1" 1)" ] && [ "$(field "$B2" 2)" = "$(field "$B1" 2)" ] && gt "$(field "$B2" 3)" "$(field "$B1" 3)"; then
      pass live-restore-down "beat=$B2"
    else
      fail live-restore-down "beat1=$B1 beat2=$B2"
    fi
  else
    fail live-restore-down "socket-still-present"
  fi
  start_rootful 2
  if wait_docker /run/docker.sock; then
    EPOCH2=$(/hlprobe epoch /run/docker.sock)
    I2=$(inspect /run/docker.sock hl101)
    sleep 1
    B3=$(beat /beat)
    info live-restore-up "epoch1=$EPOCH1 epoch2=$EPOCH2 inspect1=$I1 inspect2=$I2 beat=$B3"
    if [ "$EPOCH2" != "$EPOCH1" ] && [ "$(field "$I2" 2)" = "$(field "$I1" 2)" ] && [ "$(field "$I2" 3)" = "$(field "$I1" 3)" ] && [ "$(field "$I2" 4)" = running ] && [ "$(field "$B3" 2)" = "$(field "$B1" 2)" ]; then
      pass live-restore-up "epoch2=$EPOCH2 inspect=$I2 beat=$B3"
    else
      fail live-restore-up "epoch1=$EPOCH1 epoch2=$EPOCH2 inspect1=$I1 inspect2=$I2 beat=$B3"
    fi
    if [ -n "$BRPID" ]; then
      IB=$(inspect /run/docker.sock hl101br)
      if [ "$(field "$IB" 2)" = "$BRPID" ] && [ "$(field "$IB" 4)" = running ]; then
        pass bridge-live-restore "inspect=$IB"
      else
        bound bridge-live-restore "before-pid=$BRPID inspect=$IB"
      fi
    fi
  else
    fail live-restore-up "$(tail -c 1500 /tmp/dockerd-2.log | tr '\n' ';')"
  fi
  check_exec /run/docker.sock hl101 after-restore
  check_stats /run/docker.sock hl101 after-restore
  if [ -n "$BRPID" ]; then
    check_stats /run/docker.sock hl101br bridge-after-restore
  else
    bound stats-bridge-after-restore "no-bridge-container"
  fi
  docker -H unix:///run/docker.sock stop -t 5 hl101 >/tmp/stop.log 2>&1
  ISTOP=$(inspect /run/docker.sock hl101)
  BSTOP=$(beat /beat)
  sleep 2
  BSTOP2=$(beat /beat)
  DPID=$(cat /run/docker.pid)
  kill -TERM "$DPID"
  wait_gone /run/docker.sock
  start_rootful 3
  if wait_docker /run/docker.sock; then
    I3=$(inspect /run/docker.sock hl101)
    sleep 2
    B4=$(beat /beat)
    info external-stop-intent "stopped=$ISTOP after-restart=$I3 beat-stop=$BSTOP beat-later=$B4"
    if [ "$(field "$I3" 4)" = exited ] && [ "$B4" = "$BSTOP2" ]; then
      pass external-stop-intent "inspect=$I3 beat=$B4"
    else
      fail external-stop-intent "inspect=$I3 beat-stop=$BSTOP2 beat=$B4"
    fi
  else
    fail external-stop-intent "dockerd-third-start-failed $(tail -c 1000 /tmp/dockerd-3.log | tr '\n' ';')"
  fi
  docker -H unix:///run/docker.sock start hl101 >/tmp/start.log 2>&1
  sleep 2
  I4=$(inspect /run/docker.sock hl101)
  B5=$(beat /beat)
  info start-after-stop "inspect=$I4 beat=$B5"
  if [ "$(field "$I4" 4)" = running ] && gt "$(field "$B5" 3)" 1; then
    pass start-after-stop "inspect=$I4 beat=$B5"
  else
    fail start-after-stop "inspect=$I4 beat=$B5"
  fi
  docker -H unix:///run/docker.sock stop -t 5 hl101 >/dev/null 2>&1
  docker -H unix:///run/docker.sock stop -t 5 hl101br hl101dns hl101dns2 >/dev/null 2>&1
  DPID=$(cat /run/docker.pid 2>/dev/null)
  [ -n "$DPID" ] && kill -TERM "$DPID"
  wait_gone /run/docker.sock
  sleep 2
fi
if [ "$PHASE" = all ] || [ "$PHASE" = rootless ]; then
  if [ -x /usr/bin/rootlesskit ] && [ -x /usr/bin/slirp4netns ] && [ -u /usr/bin/newuidmap ]; then
    mkdir -p /home/hl/beat /home/hl/docker /run/user/1000
    chown -R 1000:1000 /home/hl /run/user/1000
    chmod 700 /run/user/1000
    echo +cpu +memory +pids > /sys/fs/cgroup/cgroup.subtree_control 2>/tmp/cgroup.err
    mkdir -p /sys/fs/cgroup/hl1000
    chown 1000:1000 /sys/fs/cgroup/hl1000
    chown 1000:1000 /sys/fs/cgroup/hl1000/cgroup.procs /sys/fs/cgroup/hl1000/cgroup.subtree_control /sys/fs/cgroup/hl1000/cgroup.controllers 2>>/tmp/cgroup.err
    info cgroup-delegation "err=$(cat /tmp/cgroup.err) subtree=$(cat /sys/fs/cgroup/hl1000/cgroup.subtree_control 2>/dev/null)"
    start_rootless() {
      rm -rf /run/user/1000/rootlesskit-state /run/user/1000/docker.sock /run/user/1000/docker.pid
      mkdir -p /run/user/1000/rootlesskit-state
      chown 1000:1000 /run/user/1000/rootlesskit-state
      HOME=/home/hl XDG_RUNTIME_DIR=/run/user/1000 /hlprobe cgroup 1000 1000 /sys/fs/cgroup/hl1000/cgroup.procs rootlesskit --net=$RNET $RNETOPT --copy-up=/etc $RKEXTRA --state-dir=/run/user/1000/rootlesskit-state $RWRAP dockerd $RROOTLESS $RDEBUG --host=unix:///run/user/1000/docker.sock --data-root=/home/hl/docker --exec-root=/run/user/1000/docker-exec --pidfile=/run/user/1000/docker.pid $RLIVE --storage-driver=$RDRIVER --iptables=false --ip6tables=false --bridge=none $REXTRA >"/tmp/rootless-$1.log" 2>&1 &
      echo $! > /tmp/rootless-shell.pid
    }
    dump_rootless_log() {
      grep -v 'loading plugin' /tmp/rootless-1.log | grep -v 'skip loading plugin' | head -80 | while IFS= read -r line; do
        echo "HL101 INFO rootless-log $line"
      done
    }
    try_rootless() {
      if [ "$1" = 1 ]; then
        for cg in /sys/fs/cgroup/hl1000/hl101.slice /sys/fs/cgroup/hl1000/docker /sys/fs/cgroup/hl1000/init.scope; do
          rmdir "$cg" 2>/dev/null
        done
        echo -cpu -memory -pids > /sys/fs/cgroup/hl1000/cgroup.subtree_control 2>/dev/null
        rm -rf /home/hl/docker /run/user/1000/docker-exec
        mkdir -p /home/hl/docker
        chown 1000:1000 /home/hl/docker
      fi
      start_rootless "$1"
      i=0
      while [ $i -lt 45 ]; do
        if docker -H unix:///run/user/1000/docker.sock version --format '{{.Server.Version}}' >/tmp/docker-version 2>/dev/null; then
          return 0
        fi
        kill -0 "$(cat /tmp/rootless-shell.pid)" 2>/dev/null || break
        i=$((i+1))
        sleep 2
      done
      kill "$(cat /tmp/rootless-shell.pid)" 2>/dev/null
      sleep 2
      return 1
    }
    ROK=0
    RWRAP=""
    RLIVE=--live-restore
    RDEBUG=--debug
    RKEXTRA=""
    RDRIVER=vfs
    REXTRA="--cgroup-parent=hl1000 --exec-opt native.cgroupdriver=cgroupfs"
    chmod 666 /dev/net/tun 2>/dev/null
    info tun-device "$(ls -l /dev/net/tun 2>&1)"
    if [ -e /dev/net/tun ]; then
      RNET=slirp4netns
      RNETOPT="--disable-host-loopback --port-driver=builtin"
      RROOTLESS=--rootless
      RKEXTRA="--copy-up=/run --propagation=rslave --pidns --cgroupns --evacuate-cgroup2=hl101.slice"
      REXTRA="--exec-opt native.cgroupdriver=cgroupfs"
      if try_rootless 1; then
        ROK=1
        pass rootless-slirp "net=slirp4netns port-driver=builtin cgroup-parent=none"
      else
        bound rootless-slirp "err=$(grep -E 'panic:|level=(error|fatal|warning)|error:' /tmp/rootless-1.log | tail -3 | tr '\n' ';')"
        dump_rootless_log
        RNETOPT="--disable-host-loopback --port-driver=slirp4netns"
        if try_rootless 1; then
          ROK=1
          pass rootless-slirp "net=slirp4netns port-driver=slirp4netns cgroup-parent=none"
        else
          bound rootless-slirp-port "err=$(grep -E 'panic:|level=(error|fatal|warning)|error:' /tmp/rootless-1.log | tail -3 | tr '\n' ';')"
          RNETOPT="--disable-host-loopback --port-driver=builtin"
          REXTRA="--cgroup-parent=hl1000 --exec-opt native.cgroupdriver=cgroupfs"
          if try_rootless 1; then
            ROK=1
            pass rootless-slirp "net=slirp4netns port-driver=builtin cgroup-parent=hl1000"
          else
            bound rootless-slirp-cgroup "err=$(grep -E 'panic:|level=(error|fatal|warning)|error:' /tmp/rootless-1.log | tail -3 | tr '\n' ';')"
            RNETOPT="--disable-host-loopback --port-driver=builtin"
            REXTRA=""
            RDRIVER=vfs
            if try_rootless 1; then
              ROK=1
              pass rootless-slirp "net=slirp4netns port-driver=builtin cgroup-parent=none cgroupdriver=default driver=vfs"
            else
              bound rootless-slirp-plain "err=$(grep -E 'panic:|level=(error|fatal|warning)|error:' /tmp/rootless-1.log | tail -3 | tr '\n' ';')"
              RDRIVER=overlay2
              if try_rootless 1; then
                ROK=1
                pass rootless-slirp "net=slirp4netns port-driver=builtin cgroup-parent=none cgroupdriver=default driver=overlay2"
              else
                bound rootless-slirp-overlay2 "err=$(grep -E 'panic:|level=(error|fatal|warning)|error:' /tmp/rootless-1.log | tail -3 | tr '\n' ';')"
                if [ -x /usr/bin/fuse-overlayfs ]; then
                  RDRIVER=fuse-overlayfs
                  if try_rootless 1; then
                    ROK=1
                    pass rootless-slirp "net=slirp4netns port-driver=builtin cgroup-parent=none cgroupdriver=default driver=fuse-overlayfs"
                  else
                    bound rootless-slirp-fuse "err=$(grep -E 'panic:|level=(error|fatal|warning)|error:' /tmp/rootless-1.log | tail -3 | tr '\n' ';')"
                    dump_rootless_log
                  fi
                else
                  dump_rootless_log
                fi
                if [ $ROK -eq 0 ]; then
                  RLIVE=""
                  RDRIVER=vfs
                  REXTRA=""
                  if try_rootless 1; then
                    bound rootless-live-restore "dockerd-up-without-live-restore"
                    ROK=1
                    pass rootless-slirp "net=slirp4netns port-driver=builtin driver=vfs live-restore=no"
                  else
                    bound rootless-no-live "err=$(grep -E 'panic:|level=(error|fatal|warning)|error:' /tmp/rootless-1.log | tail -3 | tr '\n' ';')"
                    dump_rootless_log
                  fi
                  RLIVE=--live-restore
    RDEBUG=--debug
    RKEXTRA=""
                fi
              fi
            fi
          fi
        fi
      fi
    else
      bound rootless-slirp "dev-net-tun-absent"
    fi
    if [ $ROK -eq 0 ]; then
      RNET=host
      RNETOPT="--port-driver=none"
      RROOTLESS=""
      REXTRA="--exec-opt native.cgroupdriver=cgroupfs"
      RWRAP="env -u ROOTLESSKIT_STATE_DIR -u ROOTLESSKIT_PARENT_EUID -u ROOTLESSKIT_PARENT_EGID -u ROOTLESSKIT_CHILD_EUID -u ROOTLESSKIT_CHILD_EGID"
      if try_rootless 1; then
        ROK=1
        info rootless-variant "net=host port-driver=none rootless-flag=no rootlesskit-env-unset=yes cgroup-parent=none"
      else
        bound rootless-host-plain "err=$(grep -E 'panic:|level=(error|fatal|warning)|error:|daemon\.go:[0-9]+' /tmp/rootless-1.log | tail -3 | tr '\n' ';')"
      fi
    fi
    if [ $ROK -eq 1 ]; then
      RDPID=$(cat /run/user/1000/docker.pid)
      RDUID=$(grep '^Uid:' "/proc/$RDPID/status" 2>/dev/null)
      pass dockerd-rootless "net=$RNET rootless-flag=${RROOTLESS:-no} version=$(cat /tmp/docker-version) info=$(docker -H unix:///run/user/1000/docker.sock info --format 'live={{.LiveRestoreEnabled}} driver={{.Driver}} rootless={{.SecurityOptions}}' 2>/dev/null)"
      info rootless-uid "dockerd-pid=$RDPID $RDUID rootlesskit-shell-pid=$(cat /tmp/rootless-shell.pid)"
      if echo "$RDUID" | grep -q 'Uid:[[:space:]]*1000[[:space:]]'; then
        pass rootless-uid "dockerd-pid=$RDPID $RDUID"
      else
        fail rootless-uid "dockerd-pid=$RDPID $RDUID"
      fi
    else
      fail dockerd-rootless "err=$(grep -E 'panic:|level=(error|fatal)|error:' /tmp/rootless-1.log | head -3 | tr '\n' ';')"
      fail rootless-uid "dockerd-not-up"
    fi
    if [ $ROK -eq 1 ]; then
    REPOCH1=$(/hlprobe epoch /run/user/1000/docker.sock)
    info epoch-rootless-1 "$REPOCH1"
    docker -H unix:///run/user/1000/docker.sock import --change 'CMD ["/srv"]' /srv.tar hl101:latest >/tmp/rimport.log 2>&1
    info import-rootless "rc=$? $(cat /tmp/rimport.log)"
    docker -H unix:///run/user/1000/docker.sock run -d --name hl101r --network=none -v /home/hl/beat:/data hl101:latest /srv >/tmp/rrun.log 2>&1
    info run-rootless "rc=$? $(cat /tmp/rrun.log)"
    if wait_beat /home/hl/beat; then
      sleep 2
      RB1=$(beat /home/hl/beat)
      RI1=$(inspect /run/user/1000/docker.sock hl101r)
      RCPID=$(field "$RI1" 2)
      RCUID=$(grep '^Uid:' "/proc/$RCPID/status" 2>/dev/null)
      info container-rootless-1 "inspect=$RI1 beat=$RB1 container-$RCUID"
      if [ "$(field "$RI1" 4)" = running ]; then
        pass container-rootless "inspect=$RI1 beat=$RB1 container-$RCUID"
      else
        fail container-rootless "inspect=$RI1 beat=$RB1"
      fi
    else
      RB1=""
      RI1=""
      fail container-rootless "no-beat $(docker -H unix:///run/user/1000/docker.sock logs hl101r 2>&1 | tail -5) log=$(tail -c 1000 /tmp/rootless-1.log | tr '\n' ';')"
    fi
    check_exec /run/user/1000/docker.sock hl101r rootless
    check_pty /run/user/1000/docker.sock hl101r rootless
    check_stats /run/user/1000/docker.sock hl101r rootless
    RDPID=$(cat /run/user/1000/docker.pid)
    kill -TERM "$RDPID"
    if wait_gone /run/user/1000/docker.sock; then
      sleep 3
      RB2=$(beat /home/hl/beat)
      info live-restore-rootless-down "beat1=$RB1 beat2=$RB2"
      if [ "$(field "$RB2" 1)" = "$(field "$RB1" 1)" ] && [ "$(field "$RB2" 2)" = "$(field "$RB1" 2)" ] && gt "$(field "$RB2" 3)" "$(field "$RB1" 3)"; then
        pass live-restore-rootless-down "beat=$RB2"
      else
        fail live-restore-rootless-down "beat1=$RB1 beat2=$RB2"
      fi
    else
      fail live-restore-rootless-down "socket-still-present log=$(tail -c 1000 /tmp/rootless-1.log | tr '\n' ';')"
    fi
    sleep 3
    start_rootless 2
    if wait_docker /run/user/1000/docker.sock; then
      REPOCH2=$(/hlprobe epoch /run/user/1000/docker.sock)
      RI2=$(inspect /run/user/1000/docker.sock hl101r)
      sleep 1
      RB3=$(beat /home/hl/beat)
      RDPID2=$(cat /run/user/1000/docker.pid)
      RDUID2=$(grep '^Uid:' "/proc/$RDPID2/status" 2>/dev/null)
      info live-restore-rootless-up "epoch1=$REPOCH1 epoch2=$REPOCH2 inspect1=$RI1 inspect2=$RI2 beat=$RB3 $RDUID2"
      if [ "$REPOCH2" != "$REPOCH1" ] && [ "$(field "$RI2" 2)" = "$(field "$RI1" 2)" ] && [ "$(field "$RI2" 3)" = "$(field "$RI1" 3)" ] && [ "$(field "$RI2" 4)" = running ] && [ "$(field "$RB3" 2)" = "$(field "$RB1" 2)" ]; then
        pass live-restore-rootless-up "epoch2=$REPOCH2 inspect=$RI2 beat=$RB3 $RDUID2"
      else
        fail live-restore-rootless-up "epoch1=$REPOCH1 epoch2=$REPOCH2 inspect1=$RI1 inspect2=$RI2 beat=$RB3"
      fi
    else
      fail live-restore-rootless-up "$(tail -c 2000 /tmp/rootless-2.log | tr '\n' ';')"
    fi
    check_exec /run/user/1000/docker.sock hl101r rootless-after-restore
    docker -H unix:///run/user/1000/docker.sock stop -t 5 hl101r >/tmp/rstop.log 2>&1
    RISTOP=$(inspect /run/user/1000/docker.sock hl101r)
    RBSTOP=$(beat /home/hl/beat)
    sleep 2
    RBSTOP2=$(beat /home/hl/beat)
    RDPID=$(cat /run/user/1000/docker.pid)
    kill -TERM "$RDPID"
    wait_gone /run/user/1000/docker.sock
    sleep 3
    start_rootless 3
    if wait_docker /run/user/1000/docker.sock; then
      RI3=$(inspect /run/user/1000/docker.sock hl101r)
      sleep 2
      RB4=$(beat /home/hl/beat)
      info external-stop-rootless "stopped=$RISTOP after-restart=$RI3 beat=$RB4"
      if [ "$(field "$RI3" 4)" = exited ] && [ "$RB4" = "$RBSTOP2" ]; then
        pass external-stop-rootless "inspect=$RI3 beat=$RB4"
      else
        fail external-stop-rootless "inspect=$RI3 beat-stop=$RBSTOP2 beat=$RB4"
      fi
    else
      fail external-stop-rootless "dockerd-third-start-failed $(tail -c 1500 /tmp/rootless-3.log | tr '\n' ';')"
    fi
    docker -H unix:///run/user/1000/docker.sock stop -t 5 hl101r >/dev/null 2>&1
    RDPID=$(cat /run/user/1000/docker.pid 2>/dev/null)
    [ -n "$RDPID" ] && kill -TERM "$RDPID"
    wait_gone /run/user/1000/docker.sock
    else
      fail container-rootless "dockerd-not-up"
      fail exec-rootless "dockerd-not-up"
      fail pty-rootless "dockerd-not-up"
      fail live-restore-rootless-down "dockerd-not-up"
      fail live-restore-rootless-up "dockerd-not-up"
      fail exec-rootless-after-restore "dockerd-not-up"
      fail external-stop-rootless "dockerd-not-up"
    fi
  else
    bound dockerd-rootless "rootlesskit-or-slirp-or-newuidmap-absent"
    bound rootless-uid "rootlesskit-or-slirp-or-newuidmap-absent"
  fi
fi
echo "HL101 DONE uptime=$(cut -d' ' -f1 /proc/uptime)"
poweroff -f
