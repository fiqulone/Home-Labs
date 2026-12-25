#!/usr/bin/env python3
import argparse
import fcntl
import glob
import gzip
import io
import os
import shutil
import subprocess
import sys
import tarfile
import tempfile
import time

WANTED = [
    "bridge", "veth", "overlay", "br_netfilter", "nf_nat", "nf_conntrack",
    "ip_tables", "iptable_filter", "iptable_nat", "iptable_mangle",
    "xt_conntrack", "xt_addrtype", "xt_MASQUERADE", "xt_tcpudp",
    "xt_comment", "xt_mark", "xt_REDIRECT", "xt_REJECT", "ipt_REJECT",
    "iptable_raw", "xt_CT", "nf_conntrack_netlink", "xt_nat",
    "virtio_pci", "virtio_blk", "ext4",
]
CORE = {"bridge", "veth", "overlay", "nf_nat", "iptable_nat", "virtio_blk", "ext4"}

GUEST_INIT = r"""#!/bin/busybox sh
export PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
export HOME=/root
/bin/busybox --install -s /bin
rm -f /bin/ip
ln -s /usr/bin/ip /bin/ip
mount -t proc proc /proc
mount -t sysfs sys /sys
mount -t devtmpfs dev /dev 2>/dev/null
mkdir -p /dev/pts /dev/shm /sys/fs/cgroup /run /tmp /var/lib/docker /root
mount -t devpts devpts /dev/pts 2>/dev/null
mount -t tmpfs tmpfs /dev/shm
mount -t cgroup2 none /sys/fs/cgroup
mount -t tmpfs tmpfs /run
mount -t tmpfs tmpfs /tmp
ln -s /run /var/run 2>/dev/null
hostname hl101
/usr/bin/ip link set lo up
MODE=full
case "$(cat /proc/cmdline)" in *hl101.mode=verify*) MODE=verify;; esac
echo "HL101-BOOT mode=$MODE kernel=$(uname -r) uptime=$(cat /proc/uptime)"
fail() {
  echo "HL101-FAIL step=$1"
  tail -n 60 /tmp/dockerd.log 2>/dev/null
  echo "HL101-DONE-FAIL"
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
echo "HL101-MODULES loaded=$LOADED failed=[$FAILED]"
echo "HL101-LSMOD $(cut -d' ' -f1 /proc/modules | tr '\n' ' ')"
[ -z "$FAILED" ] || fail modules
grep -q overlay /proc/filesystems || fail overlay-fs
if [ "$MODE" = full ]; then
  /usr/bin/ip link add brtest type bridge || fail bridge-add
  /usr/bin/ip -br link show brtest
  /usr/bin/ip link del brtest || fail bridge-del
  echo "HL101-IPBIN $(ls -l /bin/ip /usr/bin/ip 2>&1 | tr '\n' ';') $(/usr/bin/ip -V 2>&1)"
  echo "HL101-BRIDGE ok"
  /usr/bin/ip link add vtest0 type veth peer name vtest1 || fail veth-add
  /usr/bin/ip -br link show vtest0
  /usr/bin/ip link del vtest0 || fail veth-del
  echo "HL101-VETH ok"
  mkdir -p /tmp/ovl/lower /tmp/ovl/upper /tmp/ovl/work /tmp/ovl/merged
  echo ovl-ok > /tmp/ovl/lower/f
  mount -t overlay overlay -o lowerdir=/tmp/ovl/lower,upperdir=/tmp/ovl/upper,workdir=/tmp/ovl/work /tmp/ovl/merged || fail overlay-mount
  [ "$(cat /tmp/ovl/merged/f)" = ovl-ok ] || fail overlay-read
  umount /tmp/ovl/merged
  echo "HL101-OVERLAY ok"
fi
sysctl -w net.ipv4.ip_forward=1 >/dev/null
sysctl -w net.bridge.bridge-nf-call-iptables=1 >/dev/null 2>&1
mkdir -p /var/lib/docker/data
echo "HL101-DISK $(df -h /var/lib/docker | tail -n 1)"
start_containerd() {
  mkdir -p /run/containerd /var/lib/docker/containerd-root
  containerd --address /run/containerd/containerd.sock --root /var/lib/docker/containerd-root --state /run/containerd > /tmp/containerd.log 2>&1 &
  CONTAINERD_PID=$!
  for i in $(seq 1 180); do
    [ -S /run/containerd/containerd.sock ] && return 0
    kill -0 "$CONTAINERD_PID" 2>/dev/null || return 1
    sleep 1
  done
  return 1
}
start_dockerd() {
  dockerd --host=unix:///var/run/docker.sock --containerd=/run/containerd/containerd.sock --data-root=/var/lib/docker/data \
    --exec-root=/run/docker --pidfile=/run/dockerd.pid --iptables=true \
    --ip6tables=false --bip=172.17.0.1/16 \
    --storage-driver=overlay2 --userland-proxy-path=/usr/bin/docker-proxy > /tmp/dockerd.log 2>&1 &
  DOCKERD_PID=$!
  for i in $(seq 1 120); do
    if [ -S /var/run/docker.sock ] && docker info >/dev/null 2>&1; then return 0; fi
    kill -0 "$DOCKERD_PID" 2>/dev/null || return 1
    sleep 1
  done
  return 1
}
wait_healthy() {
  for i in $(seq 1 60); do
    H=$(docker inspect -f '{{.State.Health.Status}}' "$1" 2>/dev/null)
    [ "$H" = healthy ] && return 0
    sleep 2
  done
  return 1
}
wait_running() {
  for i in $(seq 1 60); do
    S=$(docker inspect -f '{{.State.Running}}' "$1" 2>/dev/null)
    [ "$S" = true ] && return 0
    sleep 2
  done
  return 1
}
start_containerd || fail containerd-start
start_dockerd || fail dockerd-start
echo "HL101-DOCKERD $(docker info --format 'server={{.ServerVersion}} driver={{.Driver}} cgroup={{.CgroupVersion}} containers={{.Containers}} images={{.Images}}')"
echo "HL101-IPTABLES $(iptables --version)"
if [ "$MODE" = verify ]; then
  wait_running hl101-web-1 || fail verify-web-running
  wait_running hl101-client-1 || fail verify-client-running
  wait_healthy hl101-web-1 || fail verify-health
  BODY=$(wget -q -O - http://127.0.0.1:18080/) || fail verify-port
  MARKER=$(docker exec hl101-web-1 cat /data/marker) || fail verify-marker
  echo "HL101-VERIFY body=[$BODY] marker=[$MARKER] restartcount=$(docker inspect -f '{{.RestartCount}}' hl101-web-1)"
  docker compose --progress=plain -p hl101 -f /root/compose.yaml ps
  echo "HL101-DONE mode=verify uptime=$(cat /proc/uptime)"
  poweroff -f
  sleep 5
  exit 0
fi
docker import --change 'CMD ["/bin/sh","/serve.sh"]' --change 'EXPOSE 8080' /img.tar hl101/busybox:latest || fail import
echo "HL101-IMPORT $(docker images --format '{{.Repository}}:{{.Tag}} {{.Size}}')"
docker run -d --name solo --memory=64m --cpus=0.5 -p 18081:8080 hl101/busybox:latest >/dev/null || fail solo-run
for i in $(seq 1 60); do BODY=$(wget -q -O - http://127.0.0.1:18081/ 2>/dev/null) && break; sleep 1; done
[ "$BODY" = hl101-web-ok ] || fail solo-port
MEMMAX=$(docker exec solo cat /sys/fs/cgroup/memory.max) || fail solo-exec
echo "HL101-SOLO body=[$BODY] memory.max=$MEMMAX limit=$(docker inspect -f '{{.HostConfig.Memory}} {{.HostConfig.NanoCpus}}' solo)"
docker rm -f solo >/dev/null || fail solo-rm
docker compose --progress=plain -p hl101 -f /root/compose.yaml up -d || fail compose-up
wait_healthy hl101-web-1 || fail compose-health
wait_running hl101-client-1 || fail compose-client
docker compose --progress=plain -p hl101 -f /root/compose.yaml ps
echo "HL101-COMPOSE-UP ok health=$(docker inspect -f '{{.State.Health.Status}}' hl101-web-1)"
NS=$(docker exec hl101-client-1 nslookup web 2>&1) || fail dns-nslookup
echo "HL101-DNS $(echo "$NS" | tr '\n' ';')"
BODY=$(docker exec hl101-client-1 wget -q -O - http://web:8080/) || fail dns-wget
[ "$BODY" = hl101-web-ok ] || fail dns-body
echo "HL101-EXEC-DNS body=[$BODY]"
BODY=$(wget -q -O - http://127.0.0.1:18080/) || fail port-map
[ "$BODY" = hl101-web-ok ] || fail port-body
echo "HL101-PORT body=[$BODY] map=$(docker port hl101-web-1)"
MEMMAX=$(docker exec hl101-web-1 cat /sys/fs/cgroup/memory.max) || fail limit-exec
echo "HL101-LIMIT memory.max=$MEMMAX hostconfig=$(docker inspect -f '{{.HostConfig.Memory}} {{.HostConfig.NanoCpus}}' hl101-web-1)"
docker exec hl101-web-1 sh -c 'echo hl101-marker-42 > /data/marker' || fail marker-write
WEBPID=$(docker inspect -f '{{.State.Pid}}' hl101-web-1) || fail web-pid
kill -9 "$WEBPID" || fail kill-web
for i in $(seq 1 60); do
  RC=$(docker inspect -f '{{.RestartCount}}' hl101-web-1 2>/dev/null)
  [ "$RC" -ge 1 ] 2>/dev/null && break
  sleep 2
done
[ "$RC" -ge 1 ] 2>/dev/null || fail restart-policy
wait_running hl101-web-1 || fail restart-running
wait_healthy hl101-web-1 || fail restart-health
MARKER=$(docker exec hl101-web-1 cat /data/marker) || fail marker-read
echo "HL101-RESTART restartcount=$(docker inspect -f '{{.RestartCount}}' hl101-web-1) marker=[$MARKER]"
kill "$DOCKERD_PID" || fail dockerd-stop
for i in $(seq 1 120); do kill -0 "$DOCKERD_PID" 2>/dev/null || break; sleep 1; done
kill -0 "$DOCKERD_PID" 2>/dev/null && fail dockerd-stop-timeout
sleep 2
start_dockerd || fail dockerd-restart
wait_running hl101-web-1 || fail dockerd-restart-web
wait_running hl101-client-1 || fail dockerd-restart-client
wait_healthy hl101-web-1 || fail dockerd-restart-health
BODY=$(wget -q -O - http://127.0.0.1:18080/) || fail dockerd-restart-port
MARKER=$(docker exec hl101-web-1 cat /data/marker) || fail dockerd-restart-marker
echo "HL101-DOCKERD-RESTART body=[$BODY] marker=[$MARKER]"
if [ -x /panel ]; then
  /panel -version || fail panel-version
  /panel -state /var/lib/docker/panel-state -init || fail panel-init
  /panel -state /var/lib/docker/panel-state -port 8787 > /tmp/panel.log 2>&1 &
  for i in $(seq 1 60); do
    if wget -q -O /tmp/page http://127.0.0.1:8787/ 2>/dev/null; then break; fi
    sleep 1
  done
  [ -s /tmp/page ] || fail panel-http
  echo "HL101-PANEL ok bytes=$(wc -c < /tmp/page)"
fi
sync
echo "HL101-DONE mode=full uptime=$(cat /proc/uptime)"
poweroff -f
sleep 5
"""

STAGE1 = """#!/bin/busybox sh
/bin/busybox --install -s /bin
mount -t proc proc /proc
mount -t sysfs sys /sys
mount -t devtmpfs dev /dev 2>/dev/null
for i in $(seq 1 30); do [ -b /dev/vda ] && break; sleep 1; done
mkdir -p /newroot
mount -t ext4 /dev/vda /newroot || { echo HL101-FAIL step=mount-root-disk; poweroff -f; }
exec switch_root /newroot /init
"""

COMPOSE = """name: hl101
services:
  web:
    image: hl101/busybox:latest
    ports:
      - "18080:8080"
    restart: unless-stopped
    mem_limit: 64m
    cpus: 0.5
    volumes:
      - data:/data
    healthcheck:
      test: ["CMD", "wget", "-q", "-O", "/dev/null", "http://127.0.0.1:8080/"]
      interval: 2s
      timeout: 2s
      retries: 30
      start_period: 2s
  client:
    image: hl101/busybox:latest
    command: ["/bin/sh", "-c", "while true; do sleep 3600; done"]
    depends_on:
      web:
        condition: service_healthy
    restart: unless-stopped
volumes:
  data:
"""


def write(path, data, mode=0o644):
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, "w") as f:
        f.write(data)
    os.chmod(path, mode)


def extract_deb(deb, dst):
    os.makedirs(dst, exist_ok=True)
    subprocess.run(["dpkg-deb", "-x", deb, dst], check=True)


def find_one(pattern):
    hits = sorted(glob.glob(pattern))
    return hits[0] if hits else ""


def copy_with_libs(dst, path, dest=None):
    target = dst + (dest or path)
    os.makedirs(os.path.dirname(target), exist_ok=True)
    if not os.path.exists(target):
        shutil.copy2(path, target)
        if shutil.which("strip"):
            subprocess.run(["strip", target], capture_output=True)
    out = subprocess.run(["ldd", path], capture_output=True, text=True).stdout
    for line in out.splitlines():
        for tok in line.split():
            if tok.startswith("/") and os.path.exists(tok):
                t = dst + tok
                os.makedirs(os.path.dirname(t), exist_ok=True)
                if not os.path.exists(t):
                    shutil.copy2(tok, t)


def resolve_modules(modules_root):
    dep_files = glob.glob(modules_root + "/lib/modules/*/modules.dep")
    if not dep_files:
        versions = [os.path.basename(d) for d in glob.glob(modules_root + "/lib/modules/*") if os.path.isdir(d)]
        if versions and shutil.which("depmod"):
            subprocess.run(["depmod", "-b", modules_root, versions[0]], capture_output=True)
        dep_files = glob.glob(modules_root + "/lib/modules/*/modules.dep")
    if not dep_files:
        raise SystemExit("FAIL modules.dep tidak ditemukan")
    by_name = {}
    deps = {}
    base = os.path.dirname(dep_files[0])
    for line in open(dep_files[0]):
        if ":" not in line:
            continue
        left, right = line.split(":", 1)
        name = os.path.basename(left.strip())
        for suffix in (".ko.zst", ".ko.xz", ".ko.gz", ".ko"):
            if name.endswith(suffix):
                name = name[: -len(suffix)]
                break
        by_name[name] = os.path.join(base, left.strip())
        dep_names = []
        for item in right.split():
            dn = os.path.basename(item)
            for suffix in (".ko.zst", ".ko.xz", ".ko.gz", ".ko"):
                if dn.endswith(suffix):
                    dn = dn[: -len(suffix)]
                    break
            dep_names.append(dn)
        deps[name] = dep_names
    builtin = set()
    builtin_file = os.path.join(base, "modules.builtin")
    if os.path.exists(builtin_file):
        for line in open(builtin_file):
            bn = os.path.basename(line.strip())
            if bn.endswith(".ko"):
                builtin.add(bn[:-3])
    order = []
    seen = set()
    missing = []

    def visit(name):
        if name in seen:
            return
        if name in builtin:
            seen.add(name)
            return
        if name not in by_name:
            missing.append(name)
            return
        seen.add(name)
        for dep in deps.get(name, []):
            visit(dep)
        order.append(name)

    for name in WANTED:
        visit(name)
    core_missing = [m for m in missing if m in CORE]
    if core_missing:
        raise SystemExit("FAIL modul inti hilang: " + ",".join(core_missing))
    return by_name, order, missing


def mkinitrd(root, out_path):
    out = gzip.open(out_path, "wb", compresslevel=1)
    ino = [1]

    def pad(n):
        r = (4 - n % 4) % 4
        if r:
            out.write(b"\0" * r)

    def entry(name, data, mode):
        nb = name.encode() + b"\0"
        fields = [ino[0], mode, 0, 0, 1, 0, len(data), 0, 0, 0, 0, len(nb), 0]
        ino[0] += 1
        out.write(b"070701" + b"".join(b"%08x" % f for f in fields) + nb)
        pad(110 + len(nb))
        out.write(data)
        pad(len(data))

    for dp, dirs, files in os.walk(root):
        dirs.sort()
        real_dirs = []
        for d in dirs:
            p = os.path.join(dp, d)
            rel = os.path.relpath(p, root)
            if os.path.islink(p):
                entry(rel, os.readlink(p).encode(), 0o120777)
            else:
                entry(rel, b"", 0o40755)
                real_dirs.append(d)
        dirs[:] = real_dirs
        for f in sorted(files):
            p = os.path.join(dp, f)
            rel = os.path.relpath(p, root)
            if os.path.islink(p):
                entry(rel, os.readlink(p).encode(), 0o120777)
            else:
                entry(rel, open(p, "rb").read(), 0o100755 if os.access(p, os.X_OK) else 0o100644)
    entry("TRAILER!!!", b"", 0)
    out.close()


def build_image_tar(busybox, out_path):
    with tarfile.open(out_path, "w") as tar:
        def add_bytes(name, data, mode=0o644):
            info = tarfile.TarInfo(name)
            info.size = len(data)
            info.mode = mode
            info.uid = info.gid = 0
            tar.addfile(info, io.BytesIO(data))

        def add_dir(name):
            info = tarfile.TarInfo(name)
            info.type = tarfile.DIRTYPE
            info.mode = 0o755
            info.uid = info.gid = 0
            tar.addfile(info)

        for d in ("bin", "www", "data", "tmp", "proc", "sys", "dev", "etc"):
            add_dir(d)
        data = open(busybox, "rb").read()
        add_bytes("bin/busybox", data, 0o755)
        for applet in ("sh", "httpd", "wget", "nslookup", "sleep", "cat", "echo"):
            info = tarfile.TarInfo("bin/" + applet)
            info.type = tarfile.SYMTYPE
            info.linkname = "busybox"
            info.mode = 0o777
            info.uid = info.gid = 0
            tar.addfile(info)
        add_bytes("www/index.html", b"hl101-web-ok\n")
        add_bytes("serve.sh", b"#!/bin/sh\nexec /bin/httpd -f -p 8080 -h /www\n", 0o755)
        add_bytes("etc/passwd", b"root:x:0:0:root:/root:/bin/sh\n")
        add_bytes("etc/group", b"root:x:0:\n")


def build_panel(repo, work):
    go = os.environ.get("HL_GO") or shutil.which("go") or os.path.expanduser("~/workspace/.hl-toolchain/go/bin/go")
    if not go or not os.path.exists(go):
        return ""
    out = os.path.join(work, "panel")
    env = dict(os.environ)
    env.setdefault("GOCACHE", os.path.join(work, "gocache"))
    env.setdefault("GOPATH", os.path.join(work, "gopath"))
    env["CGO_ENABLED"] = "0"
    r = subprocess.run([go, "build", "-trimpath", "-ldflags=-s -w", "-o", out, "./cmd/homelabs"],
                       cwd=repo, env=env, capture_output=True, text=True, timeout=600)
    if r.returncode != 0:
        print(r.stdout[-2000:])
        print(r.stderr[-2000:])
        raise SystemExit("FAIL build panel")
    return out


def run_boot(args, kernel, initrd, disk, mode, timeout):
    append = "console=ttyS0 panic=1 random.trust_cpu=on quiet hl101.mode=" + mode
    cmd = [
        "qemu-system-x86_64", "-cpu", "max", "-m", str(args.ram), "-smp", "2",
        "-no-reboot", "-kernel", kernel, "-initrd", initrd, "-append", append,
        "-nodefaults", "-display", "none", "-serial", "stdio", "-monitor", "none",
        "-nic", "none", "-drive", "file=%s,format=raw,if=virtio" % disk,
    ]
    start = time.time()
    try:
        r = subprocess.run(cmd, capture_output=True, text=True, timeout=timeout)
        out = r.stdout + r.stderr
        rc = r.returncode
    except subprocess.TimeoutExpired as e:
        out = (e.stdout or b"").decode(errors="replace") if isinstance(e.stdout, bytes) else (e.stdout or "")
        rc = -9
        print("TIMEOUT boot=%s setelah %ds" % (mode, timeout))
    wall = time.time() - start
    for line in out.splitlines():
        if "HL101" in line or "Home Labs v" in line or "hl101-" in line:
            print(line.strip()[:300])
    print("boot=%s wall=%.1fs rc=%s" % (mode, wall, rc))
    return out, rc, wall


def main():
    sys.stdout.reconfigure(line_buffering=True)
    ap = argparse.ArgumentParser()
    ap.add_argument("--debs", default=os.path.expanduser("~/workspace/.hl101-cache/debs"))
    ap.add_argument("--panel", default="")
    ap.add_argument("--no-panel", action="store_true")
    ap.add_argument("--ram", type=int, default=1024)
    ap.add_argument("--timeout", type=int, default=900)
    ap.add_argument("--boots", type=int, default=2)
    ap.add_argument("--lock", default=os.path.expanduser("~/workspace/.hl101-qemu.lock"))
    ap.add_argument("--keep", action="store_true")
    ap.add_argument("--workdir", default=os.environ.get("HL101_WORKDIR", ""))
    args = ap.parse_args()
    if not shutil.which("qemu-system-x86_64"):
        print("SKIP qemu-system-x86_64")
        return 0
    for tool in ("dpkg-deb", "mkfs.ext4", "unzstd"):
        if not shutil.which(tool):
            print("SKIP " + tool)
            return 0
    kernel_deb = find_one(args.debs + "/linux-image-6.8.0-163-generic_*.deb")
    modules_deb = find_one(args.debs + "/linux-modules-6.8.0-163-generic_*.deb")
    busybox_deb = find_one(args.debs + "/busybox-static_*.deb")
    if not kernel_deb or not modules_deb or not busybox_deb:
        print("SKIP deb kernel/modul/busybox di " + args.debs)
        return 0
    for deb in (kernel_deb, modules_deb, busybox_deb):
        r = subprocess.run(["dpkg-deb", "-I", deb], capture_output=True, text=True)
        if r.returncode != 0:
            print("FAIL deb belum lengkap: " + deb)
            return 1
    repo = os.path.abspath(os.path.join(os.path.dirname(__file__), "..", ".."))
    work = tempfile.mkdtemp(prefix="hl101-docker-", dir=args.workdir or None)
    try:
        extract_deb(kernel_deb, work + "/kimg")
        extract_deb(modules_deb, work + "/kmod")
        extract_deb(busybox_deb, work + "/bb")
        kernel = find_one(work + "/kimg/boot/vmlinuz-*")
        busybox = work + "/bb/usr/bin/busybox"
        by_name, order, missing = resolve_modules(work + "/kmod")
        print("modul urutan=%d hilang=%s" % (len(order), ",".join(missing) or "-"))
        print("modul: " + " ".join(order))
        fs = work + "/fs"
        for d in ("bin", "proc", "sys", "dev", "tmp", "run", "root", "HOME",
                  "var/lib/docker", "usr/bin", "usr/sbin", "etc", "lib/modules"):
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
        write(fs + "/lib/modules/order.txt", "".join(n + ".ko\n" for n in order))
        for path in ("/usr/bin/dockerd", "/usr/bin/docker", "/usr/bin/containerd",
                     "/usr/bin/containerd-shim-runc-v2", "/usr/sbin/runc",
                     "/usr/bin/ip", "/usr/bin/docker-proxy", "/usr/bin/docker-init",
                     "/usr/sbin/xtables-legacy-multi"):
            if not os.path.exists(path):
                print("SKIP host binary " + path)
                return 0
            copy_with_libs(fs, path)
        copy_with_libs(fs, "/usr/libexec/docker/cli-plugins/docker-compose")
        for name in ("iptables", "iptables-restore", "iptables-save"):
            link = fs + "/usr/sbin/" + name
            if os.path.lexists(link):
                os.remove(link)
            os.symlink("xtables-legacy-multi", link)
        xtables = "/usr/lib/x86_64-linux-gnu/xtables"
        if os.path.isdir(xtables):
            shutil.copytree(xtables, fs + xtables)
        nss = "/usr/lib/x86_64-linux-gnu/libnss_files.so.2"
        if os.path.exists(nss) and not os.path.exists(fs + nss):
            os.makedirs(os.path.dirname(fs + nss), exist_ok=True)
            shutil.copy2(nss, fs + nss)
        write(fs + "/etc/passwd", "root:x:0:0:root:/root:/bin/sh\n")
        write(fs + "/etc/group", "root:x:0:\ndocker:x:999:\n")
        write(fs + "/etc/hosts", "127.0.0.1 localhost hl101\n")
        write(fs + "/etc/resolv.conf", "nameserver 127.0.0.11\n")
        write(fs + "/usr/lib/os-release", "ID=hl101\nNAME=\"Home Labs guest\"\n")
        write(fs + "/etc/nsswitch.conf", "passwd: files\ngroup: files\nhosts: files dns\n")
        write(fs + "/root/compose.yaml", COMPOSE)
        build_image_tar(busybox, fs + "/img.tar")
        panel = args.panel
        if not panel and not args.no_panel:
            panel = build_panel(repo, work)
        if panel:
            shutil.copy2(panel, fs + "/panel")
            os.chmod(fs + "/panel", 0o755)
            print("panel=%s bytes=%d" % (panel, os.path.getsize(panel)))
        write(fs + "/init", GUEST_INIT, 0o755)
        fs1 = work + "/fs1"
        for d in ("bin", "proc", "sys", "dev", "newroot"):
            os.makedirs(fs1 + "/" + d, exist_ok=True)
        shutil.copy2(busybox, fs1 + "/bin/busybox")
        os.chmod(fs1 + "/bin/busybox", 0o755)
        write(fs1 + "/init", STAGE1, 0o755)
        initrd = work + "/initrd.gz"
        mkinitrd(fs1, initrd)
        print("initrd=%d ram=%dMB" % (os.path.getsize(initrd), args.ram))
        disk = work + "/disk.img"
        with open(disk, "wb") as f:
            f.truncate(2 * 1024 * 1024 * 1024)
        subprocess.run(["mkfs.ext4", "-q", "-F", "-L", "hl101", "-d", fs, disk], check=True)
        markers_full = ["HL101-BRIDGE ok", "HL101-VETH ok", "HL101-OVERLAY ok",
                        "HL101-DOCKERD server=", "HL101-IMPORT", "HL101-SOLO",
                        "HL101-COMPOSE-UP ok", "HL101-DNS", "HL101-EXEC-DNS",
                        "HL101-PORT", "HL101-LIMIT", "HL101-RESTART",
                        "HL101-DOCKERD-RESTART", "HL101-DONE mode=full"]
        if panel:
            markers_full.append("HL101-PANEL ok")
        lock_fd = open(args.lock, "w")
        print("menunggu flock " + args.lock)
        fcntl.flock(lock_fd, fcntl.LOCK_EX)
        try:
            out, rc, _ = run_boot(args, kernel, initrd, disk, "full", args.timeout)
            missing_markers = [m for m in markers_full if m not in out]
            if missing_markers or "HL101-FAIL" in out:
                print("FAIL boot full hilang:", missing_markers)
                print(out[-6000:])
                return 1
            if args.boots >= 2:
                out2, rc2, _ = run_boot(args, kernel, initrd, disk, "verify", args.timeout)
                if "HL101-VERIFY" not in out2 or "HL101-DONE mode=verify" not in out2 or "HL101-FAIL" in out2:
                    print("FAIL boot verify")
                    print(out2[-6000:])
                    return 1
        finally:
            fcntl.flock(lock_fd, fcntl.LOCK_UN)
            lock_fd.close()
        print("PASS docker_guest")
        return 0
    finally:
        if args.keep:
            print("work=" + work)
        else:
            shutil.rmtree(work, ignore_errors=True)


if __name__ == "__main__":
    sys.exit(main())
