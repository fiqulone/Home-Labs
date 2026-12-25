#!/usr/bin/env python3
import argparse
import base64
import socket
import threading
import urllib.parse
import fcntl
import json
import os
import re
import shutil
import subprocess
import sys
import tempfile
import time

sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "emu101"))
import docker_guest as base

GUEST_INIT = r"""#!/bin/busybox sh
export PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
export HOME=/root
/bin/busybox --install -s /bin
rm -f /bin/ip
ln -s /usr/bin/ip /bin/ip
mount -t proc proc /proc
mount -t sysfs sys /sys
mount -t devtmpfs dev /dev 2>/dev/null
mkdir -p /dev/pts /dev/shm /sys/fs/cgroup /run /tmp /var/lib/docker /root /HOME
mount -t devpts devpts /dev/pts 2>/dev/null
mount -t tmpfs tmpfs /dev/shm
mount -t cgroup2 none /sys/fs/cgroup
mount -t tmpfs tmpfs /run
mount -t tmpfs tmpfs /tmp
ln -s /run /var/run 2>/dev/null
hostname hl102
/usr/bin/ip link set lo up
MODE=batch
IDS=""
PROXY64=""
for tok in $(cat /proc/cmdline); do
  case "$tok" in
    hl102.mode=*) MODE=${tok#hl102.mode=};;
    hl102.ids=*) IDS=${tok#hl102.ids=};;
    hl102.proxy=*) PROXY64=${tok#hl102.proxy=};;
  esac
done
echo "HL102-BOOT mode=$MODE ids=$IDS kernel=$(uname -r)"
fail() {
  echo "HL102-FAIL step=$1"
  tail -n 40 /tmp/dockerd.log 2>/dev/null
  tail -n 40 /tmp/panel.log 2>/dev/null
  echo "HL102-DONE-FAIL"
  sync
  poweroff -f
  sleep 5
  exit 1
}
LOADED=0
FAILED=""
for m in $(cat /lib/modules/order.txt); do
  if insmod "/lib/modules/$m" 2>/tmp/insmod.err; then
    LOADED=$((LOADED+1))
  else
    FAILED="$FAILED $m:$(cat /tmp/insmod.err)"
  fi
done
echo "HL102-MODULES loaded=$LOADED failed=[$FAILED]"
[ -z "$FAILED" ] || fail modules
if /usr/bin/ip link show eth0 >/dev/null 2>&1; then
  /usr/bin/ip link set eth0 up
  /usr/bin/ip addr add 10.0.2.15/24 dev eth0
  /usr/bin/ip route add default via 10.0.2.2
  echo "HL102-NET $(/usr/bin/ip -br addr show eth0) date=$(date -u +%Y-%m-%dT%H:%M:%SZ)"
fi
sysctl -w net.ipv4.ip_forward=1 >/dev/null
sysctl -w net.bridge.bridge-nf-call-iptables=1 >/dev/null 2>&1
mkdir -p /var/lib/docker/data /run/containerd /var/lib/docker/containerd-root
echo "HL102-DISK $(df -h / | tail -n 1) mem=$(grep MemTotal /proc/meminfo)"
containerd --address /run/containerd/containerd.sock --root /var/lib/docker/containerd-root --state /run/containerd > /tmp/containerd.log 2>&1 &
for i in $(seq 1 180); do [ -S /run/containerd/containerd.sock ] && break; sleep 1; done
[ -S /run/containerd/containerd.sock ] || fail containerd-start
if [ -n "$PROXY64" ]; then
  PROXY=$(echo "$PROXY64" | base64 -d)
  export http_proxy="$PROXY" https_proxy="$PROXY" HTTP_PROXY="$PROXY" HTTPS_PROXY="$PROXY" no_proxy=127.0.0.1,localhost NO_PROXY=127.0.0.1,localhost
  echo "HL102-PROXY len=${#PROXY} host=$(echo "$PROXY" | sed 's/.*@//')"
  PHOST=$(echo "$PROXY" | sed 's/.*@//;s/:.*//')
  PPORT=$(echo "$PROXY" | sed 's/.*://')
  echo "HL102-PROXYTCP $(echo | nc -w 8 "$PHOST" "$PPORT" 2>&1 | head -c 120) rc=$?"
  mkdir -p /etc/docker
  printf '{"proxies":{"http-proxy":"%s","https-proxy":"%s","no-proxy":"127.0.0.1,localhost"}}' "$PROXY" "$PROXY" > /etc/docker/daemon.json
fi
dockerd --host=unix:///var/run/docker.sock --containerd=/run/containerd/containerd.sock --data-root=/var/lib/docker/data \
  --exec-root=/run/docker --pidfile=/run/dockerd.pid --iptables=true \
  --ip6tables=false --bip=172.17.0.1/16 \
  --storage-driver=overlay2 --userland-proxy-path=/usr/bin/docker-proxy > /tmp/dockerd.log 2>&1 &
for i in $(seq 1 180); do
  if [ -S /var/run/docker.sock ] && docker info >/dev/null 2>&1; then break; fi
  sleep 1
done
docker info >/dev/null 2>&1 || fail dockerd-start
echo "HL102-DOCKERD $(docker info --format 'server={{.ServerVersion}} driver={{.Driver}} cgroup={{.CgroupVersion}}')"
unset http_proxy https_proxy HTTP_PROXY HTTPS_PROXY
for tar in /images/*.tar; do
  [ -e "$tar" ] || continue
  START=$(cut -d. -f1 /proc/uptime)
  if docker load -i "$tar" > /tmp/load.log 2>&1; then
    echo "HL102-LOAD tar=$(basename "$tar") ok secs=$(( $(cut -d. -f1 /proc/uptime) - START )) $(cat /tmp/load.log | tr '\n' ';')"
  else
    echo "HL102-LOAD tar=$(basename "$tar") FAIL"
    cat /tmp/load.log
    fail docker-load
  fi
  rm -f "$tar"
done
docker images --digests --format 'HL102-IMAGE {{.Repository}}@{{.Digest}} {{.Size}}'
/panel -version || fail panel-version
/panel -state /state -init || fail panel-init
mkdir -p /state/recipes
cp /locks/*.lock /state/recipes/ || fail locks-copy
/panel -state /state -register-home || fail register-home
HL_DOCKER_SOCKET=/var/run/docker.sock HL_CATALOG=1 /panel -state /state -port 8787 > /tmp/panel.log 2>&1 &
PANEL_PID=$!
for i in $(seq 1 120); do
  if wget -q -O /tmp/page http://127.0.0.1:8787/login 2>/dev/null; then break; fi
  sleep 1
done
[ -s /tmp/page ] || fail panel-http
echo "HL102-PANEL ok bytes=$(wc -c < /tmp/page)"
if [ "$MODE" = moved99 ]; then
  HL_TEST_VENDOR=1 HTTPS_PROXY="${PROXY:-}" /paneltest -test.run '^TestVendorRegistry39$' -test.v >/tmp/regtest 2>&1 &&
    grep -q '^--- PASS: TestVendorRegistry39 ' /tmp/regtest && echo "HL102 PASS TestVendorRegistry39" || echo "HL102 FAIL TestVendorRegistry39"
  while read -r name ref; do
    docker pull "$ref" >/tmp/pull99 2>&1 || fail "pull-$name"
    cid=$(docker create --pull=never --network none "$ref") || fail "create-$name"
    mkdir "/fs-$name" || fail mkdir
    (set -o pipefail; docker export "$cid" | tar -xpf - -C "/fs-$name") || fail "export-$name"
    docker rm -v "$cid" >/dev/null || fail remove
    docker image rm "$ref" >/dev/null || fail "release-$name"
    echo "HL102 ROOTFS $name"
  done </refs99
  export HL99_ROOTFS_APP=/fs-app HL99_ROOTFS_DATABASE=/fs-database HL99_ROOTFS_REDIS=/fs-redis
  HL_TEST_MOVED99=1 HL99_TCG=1 HL99_WORK=/var/lib HL99_CRUN=/usr/bin/crun /paneltest -test.run '^TestPaperlessMovedReal99$' -test.timeout 110m -test.v >/tmp/check99 2>&1 &&
    grep -q '^--- PASS: TestPaperlessMovedReal99 ' /tmp/check99 || {
      grep -hEo 'real99_test.go:[0-9]+|crun run [a-z]+|redis ping|paperless tidak siap|Permission denied|not found|No such file or directory|Read-only file system|connection refused|timed out|[A-Za-z]+Error:' /tmp/check99 /var/lib/moved99-*/log-*.txt | head -18 | sed 's/^/HL102 detail /'
      fail moved99
    }
  echo "HL102 PASS TestPaperlessMovedReal99"
  echo "HL102 DONE PASS"
elif [ "$MODE" = mysqllab ]; then
  REF=$(cat /mysql-ref)
  docker pull "$REF" >/tmp/mysql-pull 2>&1 || fail mysql-pull
  docker run --pull=never --rm --network=none --user 0 --entrypoint /bin/sh \
    -v /paneltest:/paneltest:ro -v /mysql-tests:/mysql-tests:ro -v /catalog:/catalog:ro -w /catalog "$REF" -c '
    export HL_TEST_MYSQLD=$(command -v mysqld)
    mysqld --version
    while read -r test; do
      if /paneltest -test.v -test.run "^${test}$" -test.timeout 300s >/tmp/test.log 2>&1 &&
         grep -q "^--- PASS: $test " /tmp/test.log && ! grep -q -- "--- SKIP:" /tmp/test.log; then
        echo "HL102 MYSQL PASS $test"
      else
        echo "HL102 MYSQL FAIL $test"
        grep -Eo "[a-z0-9_]+_test.go:[0-9]+|MY-[0-9]+|not found|Permission denied|tidak siap" /tmp/test.log | head -8
      fi
    done </mysql-tests
  ' >/tmp/mysql-result 2>&1
  MRC=$?
  grep -E '^HL102 MYSQL |^[a-z0-9_]+_test.go:[0-9]+$|^MY-[0-9]+$' /tmp/mysql-result
  [ "$MRC" = 0 ] && [ "$(grep -c '^HL102 MYSQL PASS ' /tmp/mysql-result)" = 7 ] || fail mysql-tests
  echo "HL102 DONE PASS"
elif [ "$MODE" = enginelab ]; then
  export HL_DOCKER_SOCKET=/var/run/docker.sock HL_LAB_DOCKER=1 HL_LAB_RESTORE44=1 HL_TEST_VENDOR_APP=adminer
  mkdir -p /mini/bin
  cp /bin/busybox /mini/bin/
  ln -s busybox /mini/bin/sh
  tar -C /mini -cf - . | docker import --change 'CMD ["/bin/busybox","sleep","3600"]' - homelabs-test:local >/tmp/import.log || fail import
  docker-registry serve /registry.yml >/tmp/reglog 2>&1 &
  for i in $(seq 1 45); do wget -qO- http://127.0.0.1/v2/ >/dev/null && break; sleep 1; done
  docker tag homelabs-test:local 127.0.0.1/lab:test
  docker push 127.0.0.1/lab:test >/tmp/push.log 2>&1 || fail push
  HL_TEST_LOCAL_IMAGE=$(docker inspect --format '{{index .RepoDigests 0}}' 127.0.0.1/lab:test)
  export HL_TEST_LOCAL_IMAGE
  engine_errors=0
  for test in TestLab35Engine TestStackRestore44 TestLocalRegistry39 TestMultiRegistry41 TestVendor41; do
    if /paneltest -test.v -test.run "^${test}$" -test.timeout 600s >/tmp/check.log 2>&1 &&
       grep -q "^--- PASS: $test " /tmp/check.log && ! grep -q -- '--- SKIP:' /tmp/check.log; then
      echo "HL102 ENGINE PASS $test"
    else
      engine_errors=$((engine_errors+1))
      echo "HL102 ENGINE FAIL $test $(grep -Eo '[a-z0-9_]+_test.go:[0-9]+' /tmp/check.log | head -2)"
    fi
  done
  [ "$engine_errors" = 0 ] || fail engine-tests
  echo "HL102 DONE PASS"
elif [ "$MODE" = mongolab ]; then
  REF=$(cat /mongo-ref)
  docker pull "$REF" >/tmp/mongo-pull 2>&1 || fail mongo-pull
  docker run --pull=never --rm --network=none --entrypoint /bin/sh -v /paneltest:/paneltest:ro -v /mongo-tests:/mongo-tests:ro "$REF" -c '
    mongod --dbpath /data/db --bind_ip 127.0.0.1 --port 59433 --auth --wiredTigerCacheSizeGB 0.25 --logpath /tmp/mongo.log --fork || exit 1
    while read -r test; do
      if HL_TEST_FRESH_MONGO=1 /paneltest -test.v -test.run "^${test}$" -test.timeout 180s >/tmp/test.log 2>&1 &&
         grep -q "^--- PASS: $test " /tmp/test.log && ! grep -q -- "--- SKIP:" /tmp/test.log; then
        echo "HL102 MONGO PASS $test"
      else
        echo "HL102 MONGO FAIL $test"
        grep -Eo "[a-z0-9_]+_test.go:[0-9]+" /tmp/test.log | head -3
      fi
    done </mongo-tests
  ' >/tmp/mongolab.log 2>&1
  MRC=$?
  grep -E '^HL102 MONGO |^[a-z0-9_]+_test.go:[0-9]+$' /tmp/mongolab.log
  [ "$MRC" = 0 ] && [ "$(grep -c '^HL102 MONGO PASS ' /tmp/mongolab.log)" = 10 ] || fail mongo-tests
  echo "HL102 DONE PASS"
elif [ "$MODE" = all25 ]; then
  HL107_COMPOSE_GUEST=1 /paneltest -test.run '^TestComposeGuest107$' -test.v >/tmp/config.log 2>&1 || { grep 'FAIL:' /tmp/config.log; fail compose-config; }
  COUNT=$(grep -c -- '--- PASS: TestComposeGuest107/' /tmp/config.log)
  [ "$COUNT" = 25 ] || fail compose-count
  echo "HL102 COMPOSE configPass=$COUNT"
  /probe -mode all25
elif [ "$MODE" = reinstall ]; then
  /probe -mode reinstall -ids "$IDS"
else
  /probe -mode batch -ids "$IDS"
fi
RC=$?
echo "HL102-PROBE rc=$RC uptime=$(cat /proc/uptime)"
echo "HL102-DOCKERDLOG-BEGIN"
grep -iE 'error|failed|proxy|dial|tls|certificate|denied|timeout' /tmp/dockerd.log | tail -n 30
echo "HL102-DOCKERDLOG-END"
docker ps -a --format 'HL102-CONTAINER {{.Names}} {{.State}} {{.Status}}'
echo "HL102-DISK-END $(df -h / | tail -n 1)"
sync
poweroff -f
sleep 5
"""


def copy_binary(fs, hostroot, path):
    src = hostroot + path
    if not os.path.exists(src):
        return False
    target = fs + path
    os.makedirs(os.path.dirname(target), exist_ok=True)
    if not os.path.exists(target):
        shutil.copy2(src, target)
        if shutil.which("strip"):
            subprocess.run(["strip", target], capture_output=True)
    env = dict(os.environ)
    if hostroot:
        env["LD_LIBRARY_PATH"] = hostroot + "/usr/lib/x86_64-linux-gnu:" + hostroot + "/lib/x86_64-linux-gnu"
    out = subprocess.run(["ldd", src], capture_output=True, text=True, env=env).stdout
    for line in out.splitlines():
        for tok in line.split():
            if tok.startswith("/") and (os.path.exists(hostroot + tok) or os.path.exists(tok)):
                t = fs + tok
                os.makedirs(os.path.dirname(t), exist_ok=True)
                if not os.path.exists(t):
                    shutil.copy2(hostroot + tok if os.path.exists(hostroot + tok) else tok, t)
    return True


def pinned_refs(repo, ids):
    recipes = json.load(open(os.path.join(repo, "internal/httpapi/recipes.json")))
    digests = json.load(open(os.path.join(repo, "internal/httpapi/digests.json")))
    refs = []
    for rid in ids:
        for service in recipes[rid]["services"].values():
            ref = service["image"]
            pin = ref.rsplit(":", 1)[0] + "@" + digests[ref]["amd64"]
            if pin not in refs:
                refs.append(pin)
    return refs


def lock_files(repo, dst):
    recipes = json.load(open(os.path.join(repo, "internal/httpapi/recipes.json")))
    digests = json.load(open(os.path.join(repo, "internal/httpapi/digests.json")))
    os.makedirs(dst, exist_ok=True)
    dummy = {
        "$HL_TUNNEL_TOKEN": "dummy-token-102",
        "$HL_PG_EMAIL": "admin@example.id",
        "$HL_PMA_HOST": "127.0.0.1",
        "$HL_TS_AUTHKEY": "dummy-authkey-102",
    }
    for rid, spec in recipes.items():
        lock = {"arch": "amd64", "images": {}, "values": {}}
        for service in spec["services"].values():
            ref = service["image"]
            lock["images"][ref] = ref.rsplit(":", 1)[0] + "@" + digests[ref]["amd64"]
            for value in service["env"].values():
                if value.startswith("$"):
                    lock["values"][value] = dummy[value]
        with open(os.path.join(dst, rid + ".lock"), "w") as f:
            json.dump(lock, f)


def build_go(repo, work, package, out):
    go = os.environ.get("HL_GO") or shutil.which("go") or os.path.expanduser("~/workspace/.hl-toolchain/go/bin/go")
    env = dict(os.environ)
    env.setdefault("GOCACHE", os.path.join(work, "gocache"))
    env.setdefault("GOPATH", os.path.join(work, "gopath"))
    env["CGO_ENABLED"] = "0"
    r = subprocess.run([go, "build", "-trimpath", "-ldflags=-s -w", "-o", out, package],
                       cwd=repo, env=env, capture_output=True, text=True, timeout=900)
    if r.returncode != 0:
        print(r.stdout[-3000:])
        print(r.stderr[-3000:])
        raise SystemExit("FAIL build " + package)
    return out


def run_guest(cmd, timeout, ids):
    events = re.compile(r"^HL102 (JOB|INSTALLED|COMPOSE-CONFIG|FUNCTION|PANEL-STOP|PANEL-START|AFTER-START|RESULT) id=([a-z0-9]+)\b")
    lines = []
    start = time.monotonic()
    with subprocess.Popen(cmd, stdout=subprocess.PIPE, stderr=subprocess.STDOUT,
                          text=True, errors="replace") as proc:
        def collect():
            for line in proc.stdout:
                lines.append(line)
                event = events.match(line)
                if event and event[2] in ids:
                    print("PROGRESS elapsed=%ds id=%s step=%s" %
                          (time.monotonic() - start, event[2], event[1]), flush=True)

        reader = threading.Thread(target=collect)
        reader.start()
        try:
            rc = proc.wait(timeout=timeout)
        except subprocess.TimeoutExpired:
            proc.kill()
            proc.wait()
            rc = -9
            print("TIMEOUT setelah %ds" % timeout)
        finally:
            if proc.poll() is None:
                proc.kill()
                proc.wait()
            reader.join()
    return "".join(lines), rc


def passed_guest(out, rc, mode, ids):
    lines = out.splitlines()
    if rc != 0 or "HL102 DONE PASS" not in lines or "HL102-FAIL" in out or "HL102 DONE FAIL" in out:
        return False
    if not any(line.startswith("HL102-PROBE rc=0 ") for line in lines):
        return False
    if mode == "moved99":
        return all("HL102 PASS " + t in lines for t in ("TestVendorRegistry39", "TestPaperlessMovedReal99"))
    if mode == "mysqllab":
        return re.findall(r"^HL102 MYSQL PASS (\w+)$", out, re.M) == mysql_tests() and "HL102 MYSQL FAIL" not in out
    if mode == "enginelab":
        expected = ["TestLab35Engine", "TestStackRestore44", "TestLocalRegistry39", "TestMultiRegistry41", "TestVendor41"]
        return re.findall(r"^HL102 ENGINE PASS (\w+)$", out, re.M) == expected and "HL102 ENGINE FAIL" not in out
    if mode == "mongolab":
        return re.findall(r"^HL102 MONGO PASS (\w+)$", out, re.M) == mongo_tests() and "HL102 MONGO FAIL" not in out
    if mode == "all25":
        return ("HL102 COMPOSE configPass=25" in lines and
                "HL102 ALL25 recipes=25 validatePass=25 ready=25 locked=25" in lines)
    if mode == "reinstall":
        return (len(ids) == 1 and "HL102 REINSTALL net-down verified" in lines and
                "HL102 REINSTALL PASS id=" + ids[0] in lines)
    completed = re.findall(r"^HL102 RESULT id=([a-z0-9]+) PASS secs=", out, re.M)
    return mode == "batch" and bool(ids) and completed == ids and not re.search(r"^HL102 RESULT .* FAIL ", out, re.M)


def mysql_tests():
    with open(os.path.join(os.path.dirname(__file__), "db107.json")) as f:
        return [t for t in json.load(f)["MySQL"] if t.startswith("TestMySQL8")]


def mongo_tests():
    with open(os.path.join(os.path.dirname(__file__), "db107.json")) as f:
        return ["TestMongoLab"] + json.load(f)["MongoDB"]


def main():
    sys.stdout.reconfigure(line_buffering=True)
    ap = argparse.ArgumentParser()
    ap.add_argument("--ids", default="")
    ap.add_argument("--mode", default="batch", choices=["batch", "all25", "reinstall", "mongolab", "enginelab", "mysqllab", "moved99"])
    ap.add_argument("--debs", default=os.path.expanduser("~/workspace/.hl101-cache/debs"))
    ap.add_argument("--images", default="", help="direktori tar image hasil docker save")
    ap.add_argument("--ram", type=int, default=1024)
    ap.add_argument("--disk-gb", type=int, default=8)
    ap.add_argument("--timeout", type=int, default=3600)
    ap.add_argument("--lock", default=os.path.expanduser("~/workspace/.hl101-qemu.lock"))
    ap.add_argument("--workdir", default=os.environ.get("HL102_WORKDIR", ""))
    ap.add_argument("--keep", action="store_true")
    args = ap.parse_args()
    ids = [x for x in args.ids.split(",") if x]
    repo = os.path.abspath(os.path.join(os.path.dirname(__file__), "..", ".."))
    kernel_deb = base.find_one(args.debs + "/linux-image-6.8.0-163-generic_*.deb")
    modules_deb = base.find_one(args.debs + "/linux-modules-6.8.0-163-generic_*.deb")
    busybox_deb = base.find_one(args.debs + "/busybox-static_*.deb")
    if not kernel_deb or not modules_deb or not busybox_deb:
        print("SKIP deb kernel/modul/busybox di " + args.debs)
        return 0
    work = tempfile.mkdtemp(prefix="hl102-vendor-", dir=args.workdir or None)
    try:
        base.extract_deb(kernel_deb, work + "/kimg")
        base.extract_deb(modules_deb, work + "/kmod")
        base.extract_deb(busybox_deb, work + "/bb")
        kernel = base.find_one(work + "/kimg/boot/vmlinuz-*")
        busybox = work + "/bb/usr/bin/busybox"
        base.WANTED = base.WANTED + ["virtio_net"]
        by_name, order, missing = base.resolve_modules(work + "/kmod")
        print("modul urutan=%d hilang=%s" % (len(order), ",".join(missing) or "-"))
        fs = work + "/fs"
        for d in ("bin", "proc", "sys", "dev", "tmp", "run", "root", "HOME",
                  "var/lib/docker", "usr/bin", "usr/sbin", "etc", "lib/modules",
                  "images", "locks"):
            os.makedirs(fs + "/" + d, exist_ok=True)
        shutil.copy2(busybox, fs + "/bin/busybox")
        os.chmod(fs + "/bin/busybox", 0o755)
        for name in order:
            src = by_name[name]
            dst = fs + "/lib/modules/" + name + ".ko"
            if src.endswith(".zst"):
                subprocess.run(["unzstd", "-q", "-f", "-o", dst, src], check=True)
            elif src.endswith(".xz"):
                with open(dst, "wb") as f:
                    subprocess.run(["xz", "-dc", src], stdout=f, check=True)
            elif src.endswith(".gz"):
                with open(dst, "wb") as f:
                    subprocess.run(["gzip", "-dc", src], stdout=f, check=True)
            else:
                shutil.copy2(src, dst)
        base.write(fs + "/lib/modules/order.txt", "".join(n + ".ko\n" for n in order))
        hostroot = os.environ.get("HL_HOSTROOT", "")
        for path in ("/usr/bin/dockerd", "/usr/bin/docker", "/usr/bin/containerd",
                     "/usr/bin/containerd-shim-runc-v2", "/usr/sbin/runc",
                     "/usr/bin/ip", "/usr/bin/docker-proxy", "/usr/bin/docker-init",
                     "/usr/sbin/xtables-legacy-multi"):
            if not copy_binary(fs, hostroot, path) and not copy_binary(fs, "", path):
                print("SKIP host binary " + path)
                return 0
        if not copy_binary(fs, hostroot, "/usr/libexec/docker/cli-plugins/docker-compose"):
            copy_binary(fs, "", "/usr/libexec/docker/cli-plugins/docker-compose")
        for name in ("iptables", "iptables-restore", "iptables-save"):
            link = fs + "/usr/sbin/" + name
            if os.path.lexists(link):
                os.remove(link)
            os.symlink("xtables-legacy-multi", link)
        xtables = (os.environ.get("HL_HOSTROOT", "") + "/usr/lib/x86_64-linux-gnu/xtables")
        if not os.path.isdir(xtables):
            xtables = "/usr/lib/x86_64-linux-gnu/xtables"
        if os.path.isdir(xtables):
            shutil.copytree(xtables, fs + "/usr/lib/x86_64-linux-gnu/xtables")
        nss = "/usr/lib/x86_64-linux-gnu/libnss_files.so.2"
        if os.path.exists(nss) and not os.path.exists(fs + nss):
            os.makedirs(os.path.dirname(fs + nss), exist_ok=True)
            shutil.copy2(nss, fs + nss)
        base.write(fs + "/etc/passwd", "root:x:0:0:root:/root:/bin/sh\n")
        base.write(fs + "/etc/group", "root:x:0:\ndocker:x:999:\n")
        base.write(fs + "/etc/hosts", "127.0.0.1 localhost hl102\n")
        base.write(fs + "/etc/resolv.conf", "nameserver 10.0.2.3\n")
        base.write(fs + "/usr/lib/os-release", "ID=hl102\nNAME=\"Home Labs guest\"\n")
        base.write(fs + "/etc/nsswitch.conf", "passwd: files\ngroup: files\nhosts: files dns\n")
        lock_files(repo, fs + "/locks")
        ca = "/etc/ssl/certs/ca-certificates.crt"
        if os.path.exists(ca):
            os.makedirs(fs + "/etc/ssl/certs", exist_ok=True)
            shutil.copy2(ca, fs + "/etc/ssl/certs/ca-certificates.crt")
        if args.images:
            for name in sorted(os.listdir(args.images)):
                if name.endswith(".tar"):
                    src = os.path.join(args.images, name)
                    print("image tar %s bytes=%d" % (name, os.path.getsize(src)))
                    shutil.copy2(src, fs + "/images/" + name)
        dist = os.path.join(repo, "web/dist")
        stub = not os.path.isdir(dist)
        if stub:
            os.makedirs(dist)
            with open(os.path.join(dist, "index.html"), "w") as f:
                f.write("<!doctype html><title>Home Labs</title>\n")
        try:
            panel = build_go(repo, work, "./cmd/homelabs", work + "/panel")
            probe = build_go(repo, work, "./tests/emu102", work + "/probe")
        finally:
            if stub:
                shutil.rmtree(dist, ignore_errors=True)
        shutil.copy2(panel, fs + "/panel")
        shutil.copy2(probe, fs + "/probe")
        if args.mode == "mongolab":
            ref, = pinned_refs(repo, ["mongodb"])
            base.write(fs + "/mongo-ref", ref + "\n")
            base.write(fs + "/mongo-tests", "\n".join(mongo_tests()) + "\n")
        if args.mode == "enginelab":
            if not copy_binary(fs, os.environ["HL_DB_BIN"], "/usr/bin/docker-registry"):
                raise RuntimeError("docker-registry")
            base.write(fs + "/registry.yml", "version: 0.1\nstorage:\n  filesystem:\n    rootdirectory: /registry\nhttp:\n  addr: 127.0.0.1:80\n")
        if args.mode == "mysqllab":
            ref, = pinned_refs(repo, ["mysql"])
            base.write(fs + "/mysql-ref", ref + "\n")
            base.write(fs + "/mysql-tests", "\n".join(mysql_tests()) + "\n")
            os.makedirs(fs + "/catalog")
            for name in ("recipes.json", "digests.json"):
                shutil.copy2(os.path.join(repo, "internal/httpapi", name), fs + "/catalog/" + name)
        if args.mode == "moved99":
            if not copy_binary(fs, "", "/usr/bin/crun"):
                raise RuntimeError("crun")
            with open(os.path.join(repo, "internal/httpapi/recipes.json")) as f:
                services = json.load(f)["paperlessngx"]["services"]
            refs = pinned_refs(repo, ["paperlessngx"])
            base.write(fs + "/refs99", "".join(f"{k} {ref}\n" for k, ref in zip(services, refs, strict=True)))
        if args.mode in ("all25", "mongolab", "enginelab", "mysqllab", "moved99"):
            subprocess.run([os.environ.get("HL_GO", "go"), "test", "-c", "-o", fs + "/paneltest", "./internal/httpapi"],
                           cwd=repo, env=dict(os.environ, CGO_ENABLED="0"), check=True)
        if os.environ.get("HL102_PROBE_KEEP"):
            base.write(fs + "/probe-keep", "")
        os.chmod(fs + "/panel", 0o755)
        os.chmod(fs + "/probe", 0o755)
        print("panel=%d probe=%d" % (os.path.getsize(panel), os.path.getsize(probe)))
        base.write(fs + "/init", GUEST_INIT, 0o755)
        fs1 = work + "/fs1"
        for d in ("bin", "proc", "sys", "dev", "newroot"):
            os.makedirs(fs1 + "/" + d, exist_ok=True)
        shutil.copy2(busybox, fs1 + "/bin/busybox")
        os.chmod(fs1 + "/bin/busybox", 0o755)
        base.write(fs1 + "/init", base.STAGE1, 0o755)
        initrd = work + "/initrd.gz"
        base.mkinitrd(fs1, initrd)
        disk = work + "/disk.img"
        with open(disk, "wb") as f:
            f.truncate(args.disk_gb * 1024 * 1024 * 1024)
        subprocess.run(["mkfs.ext4", "-q", "-F", "-L", "hl102", "-d", fs, disk], check=True)
        print("disk=%dGB ram=%dMB mode=%s ids=%s" % (args.disk_gb, args.ram, args.mode, args.ids))
        append = "console=ttyS0 panic=1 random.trust_cpu=on quiet hl102.mode=%s hl102.ids=%s" % (args.mode, args.ids)
        netdev = "user,id=net0"
        proxy = os.environ.get("HL102_PROXY") or os.environ.get("https_proxy") or os.environ.get("HTTPS_PROXY") or ""
        if proxy:
            parsed = urllib.parse.urlparse(proxy)
            info = socket.getaddrinfo(parsed.hostname, parsed.port or 3128, proto=socket.IPPROTO_TCP)[0]
            target_family, target = info[0], info[4]
            listener = socket.socket()
            listener.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
            listener.bind(("127.0.0.1", 0))
            listener.listen(64)
            fwd_port = listener.getsockname()[1]
            def forward():
                while True:
                    try:
                        client, _ = listener.accept()
                    except OSError:
                        return
                    def relay(client=client):
                        try:
                            upstream = socket.socket(target_family, socket.SOCK_STREAM)
                            upstream.settimeout(30)
                            upstream.connect(target)
                            upstream.settimeout(None)
                        except OSError:
                            client.close()
                            return
                        def pump(src, dst):
                            try:
                                while True:
                                    data = src.recv(65536)
                                    if not data:
                                        break
                                    dst.sendall(data)
                            except OSError:
                                pass
                            try:
                                dst.shutdown(socket.SHUT_WR)
                            except OSError:
                                pass
                        threading.Thread(target=pump, args=(client, upstream), daemon=True).start()
                        threading.Thread(target=pump, args=(upstream, client), daemon=True).start()
                    threading.Thread(target=relay, daemon=True).start()
            threading.Thread(target=forward, daemon=True).start()
            auth = ""
            if parsed.username:
                auth = urllib.parse.quote(urllib.parse.unquote(parsed.username), safe="") + ":" + urllib.parse.quote(urllib.parse.unquote(parsed.password or ""), safe="") + "@"
            guest_proxy = "http://%s10.0.2.2:%d" % (auth, fwd_port)
            append += " hl102.proxy=" + base64.b64encode(guest_proxy.encode()).decode()
            netdev += ",guestfwd=tcp:10.0.2.100:3128-tcp:127.0.0.1:%d" % fwd_port
            print("proxy egress host diteruskan ke guest lewat guestfwd (nilai tidak dicatat)")
        cmd = [os.environ.get("HL_QEMU") or "qemu-system-x86_64", "-cpu", "max", "-m", str(args.ram), "-smp", "2",
               "-no-reboot", "-kernel", kernel, "-initrd", initrd, "-append", append,
               "-nodefaults", "-display", "none", "-serial", "stdio", "-monitor", "none",
               "-netdev", netdev, "-device", "virtio-net-pci,netdev=net0",
               "-drive", "file=%s,format=raw,if=virtio" % disk]
        lock_fd = open(args.lock, "w")
        print("menunggu flock " + args.lock)
        fcntl.flock(lock_fd, fcntl.LOCK_EX)
        start = time.time()
        try:
            out, rc = run_guest(cmd, args.timeout, ids)
        finally:
            fcntl.flock(lock_fd, fcntl.LOCK_UN)
            lock_fd.close()
        wall = time.time() - start
        for line in out.splitlines():
            if "HL102" in line or "Home Labs v" in line:
                print(line.strip()[:500])
        print("boot wall=%.1fs rc=%s" % (wall, rc))
        if passed_guest(out, rc, args.mode, ids):
            print("PASS vendor_guest mode=%s ids=%s" % (args.mode, args.ids))
            return 0
        print("FAIL vendor_guest")
        print(out[-8000:])
        return 1
    finally:
        if args.keep:
            print("work=" + work)
        else:
            shutil.rmtree(work, ignore_errors=True)


if __name__ == "__main__":
    sys.exit(main())
