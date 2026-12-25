#!/usr/bin/env python3
import fcntl
import glob
import gzip
import os
import shutil
import subprocess
import sys
import tarfile
import tempfile
import time

HERE = os.path.dirname(os.path.abspath(__file__))
WANTED_MODULES = [
    "overlay", "bridge", "stp", "llc", "veth", "br_netfilter",
    "nf_conntrack", "nf_nat", "nfnetlink", "nf_defrag_ipv4",
    "nf_reject_ipv4", "x_tables", "ip_tables", "iptable_filter",
    "iptable_nat", "ipt_REJECT", "xt_conntrack", "xt_addrtype",
    "xt_MASQUERADE", "xt_tcpudp", "xt_LOG", "nf_tables", "nft_compat", "xt_nat", "xt_REDIRECT", "nft_nat", "nft_redir", "xt_comment", "xt_multiport", "iptable_mangle", "iptable_raw",
    "nft_chain_nat", "nft_masq", "nft_ct", "nf_log_syslog",
]
HOST_BINARIES = [
    "/usr/bin/dockerd", "/usr/bin/docker", "/usr/bin/containerd",
    "/usr/bin/containerd-shim-runc-v2", "/usr/bin/docker-proxy",
    "/usr/sbin/runc", "/usr/sbin/xtables-nft-multi", "/usr/sbin/nft",
    "/usr/bin/newuidmap", "/usr/bin/newgidmap", "/usr/bin/ip", "/usr/bin/nsenter",
    "/usr/bin/dbus-daemon", "/usr/bin/strace", "/usr/lib/systemd/systemd", "/usr/sbin/mkfs.ext4", "/usr/bin/docker-init",
]
REQUIRED = {
    "rootless": [
        "boot", "dockerd-rootless", "rootless-uid", "rootless-info",
        "container-rootless", "exec-rootless", "pty-rootless",
        "volume-rootless", "port-publish-rootless",
        "live-restore-rootless-down",
    ],
}


def run(args, check=True, env=None):
    result = subprocess.run(args, capture_output=True, text=True, env=env)
    if check and result.returncode != 0:
        raise RuntimeError(f"{args}: {result.stdout} {result.stderr}")
    return result


def write(path, data, mode=0o644):
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, "w") as handle:
        handle.write(data)
    os.chmod(path, mode)


def deb_dirs():
    dirs = [os.environ.get("HL_DEBS", os.path.expanduser("~/workspace/.hl101-cache/debs"))]
    dirs += [d for d in os.environ.get("HL_EXTRA_DEBS", "").split(":") if d]
    return [os.path.expanduser(d) for d in dirs]


def find_deb(prefix):
    for directory in deb_dirs():
        hits = sorted(glob.glob(os.path.join(directory, prefix + "*.deb")))
        if hits:
            return hits[0]
    return ""


def extract_deb(deb, dst):
    os.makedirs(dst, exist_ok=True)
    return run(["dpkg-deb", "-x", deb, dst], check=False).returncode == 0


def hostroot():
    return os.path.expanduser(os.environ.get("HL_HOSTROOT", ""))


def host_env():
    env = dict(os.environ)
    root = hostroot()
    if root:
        libs = root + "/usr/lib/x86_64-linux-gnu:" + root + "/lib/x86_64-linux-gnu"
        env["LD_LIBRARY_PATH"] = libs + (":" + env["LD_LIBRARY_PATH"] if env.get("LD_LIBRARY_PATH") else "")
        env["QEMU_MODULE_DIR"] = root + "/usr/lib/x86_64-linux-gnu/qemu"
    return env


def copy_with_libs(fs, path, dest_path=None):
    target = fs + (dest_path or path)
    os.makedirs(os.path.dirname(target), exist_ok=True)
    if not os.path.exists(target):
        shutil.copy2(path, target)
    out = run(["ldd", path], check=False, env=host_env()).stdout
    root = hostroot()
    for line in out.splitlines():
        for token in line.split():
            if token.startswith("/") and os.path.exists(token):
                rel = token[len(root):] if root and token.startswith(root + "/") else token
                dest = fs + rel
                os.makedirs(os.path.dirname(dest), exist_ok=True)
                if not os.path.exists(dest):
                    shutil.copy2(token, dest)


def collect_modules(root, fs):
    debs = []
    for directory in deb_dirs():
        debs += sorted(glob.glob(os.path.join(directory, "linux-modules-*.deb")))
    if not debs:
        print("HL102 BOUND modules-host no-linux-modules-deb")
        return False
    dst = os.path.join(root, "modules-deb")
    extracted = [deb for deb in debs if extract_deb(deb, dst)]
    if not extracted:
        print("HL102 BOUND modules-host deb-extract-failed size=" + str(os.path.getsize(debs[0])))
        return False
    paths = {}
    for dirpath, dirs, files in os.walk(dst):
        for name in files:
            if ".ko" in name:
                paths[name.split(".ko")[0].replace("-", "_")] = os.path.join(dirpath, name)
    if not paths:
        print("HL102 BOUND modules-host no-ko-in-deb")
        return False
    deps = {}
    for name, path in paths.items():
        depends = run(["modinfo", "-F", "depends", path], check=False).stdout.strip()
        deps[name] = [paths[dep.replace("-", "_")] for dep in depends.split(",") if dep.replace("-", "_") in paths]
        deps[name + ":path"] = [path]
    ordered = []
    seen = set()

    def visit(name):
        if name in seen or name not in deps:
            return
        seen.add(name)
        for dep in deps[name]:
            visit(os.path.basename(dep).split(".ko")[0])
        ordered.append(deps[name + ":path"][0])

    for name in WANTED_MODULES:
        visit(name.replace("-", "_"))
    missing = [name for name in WANTED_MODULES if name.replace("-", "_") not in deps]
    if missing:
        print("HL102 BOUND modules-host missing=" + ",".join(missing))
    os.makedirs(fs + "/modules", exist_ok=True)
    for index, path in enumerate(ordered):
        out = os.path.join(fs, "modules", f"{index:02d}-{os.path.basename(path).split('.ko')[0]}.ko")
        if path.endswith(".zst"):
            run(["zstd", "-d", "-q", "-f", path, "-o", out])
        else:
            shutil.copy2(path, out)
    print(f"HL102 INFO modules-host count={len(ordered)} names=" + ",".join(os.path.basename(p).split(".ko")[0] for p in ordered))
    return len(ordered) > 0


def mkinitrd(fs, out_path):
    out = gzip.open(out_path, "wb", compresslevel=1)
    ino = [1]

    def pad(count):
        rest = (4 - count % 4) % 4
        if rest:
            out.write(b"\0" * rest)

    def entry(name, data, mode, uid=0, gid=0):
        name_bytes = name.encode() + b"\0"
        fields = [ino[0], mode, uid, gid, 1, 0, len(data), 0, 0, 0, 0, len(name_bytes), 0]
        ino[0] += 1
        out.write(b"070701" + b"".join(b"%08x" % field for field in fields) + name_bytes)
        pad(110 + len(name_bytes))
        out.write(data)
        pad(len(data))

    for dirpath, dirs, files in os.walk(fs):
        for name in sorted(dirs):
            path = os.path.join(dirpath, name)
            rel = os.path.relpath(path, fs)
            stat = os.lstat(path)
            if os.path.islink(path):
                entry(rel, os.readlink(path).encode(), 0o120777, stat.st_uid, stat.st_gid)
            else:
                entry(rel, b"", 0o40755, stat.st_uid, stat.st_gid)
        for name in sorted(files):
            path = os.path.join(dirpath, name)
            rel = os.path.relpath(path, fs)
            stat = os.lstat(path)
            if os.path.islink(path):
                entry(rel, os.readlink(path).encode(), 0o120777, stat.st_uid, stat.st_gid)
            else:
                entry(rel, open(path, "rb").read(), 0o100000 | ((stat.st_mode & 0o7000) | (0o755 if stat.st_mode & 0o111 else 0o644)), stat.st_uid, stat.st_gid)
    entry("TRAILER!!!", b"", 0)
    out.close()


def build(root, phase):
    fs = os.path.join(root, "fs")
    for name in ("usr/bin", "usr/sbin", "usr/lib/x86_64-linux-gnu", "proc", "sys", "dev", "tmp", "run", "root", "home/hl", "etc", "var/lib/docker", "beat"):
        os.makedirs(os.path.join(fs, name), exist_ok=True)
    os.symlink("usr/bin", fs + "/bin")
    os.symlink("usr/sbin", fs + "/sbin")
    os.symlink("usr/lib", fs + "/lib")
    os.makedirs(fs + "/lib64", exist_ok=True)
    shutil.copy2("/lib64/ld-linux-x86-64.so.2", fs + "/lib64/ld-linux-x86-64.so.2")
    kernel = os.environ.get("HL_KERNEL", "")
    busybox = os.environ.get("HL_BUSYBOX", "")
    if not kernel or not busybox:
        image_deb = find_deb("linux-image-")
        busybox_deb = find_deb("busybox-static")
        if not image_deb or not busybox_deb:
            print("SKIP kernel-or-busybox-deb")
            return None
        extract_deb(image_deb, os.path.join(root, "image-deb"))
        extract_deb(busybox_deb, os.path.join(root, "busybox-deb"))
        kernels = glob.glob(os.path.join(root, "image-deb/boot/vmlinuz-*"))
        kernel = kernel or (kernels[0] if kernels else "")
        busybox = busybox or os.path.join(root, "busybox-deb/usr/bin/busybox")
    if not kernel or not os.path.exists(busybox):
        print("SKIP kernel-or-busybox")
        return None
    shutil.copy2(busybox, fs + "/usr/bin/busybox")
    os.chmod(fs + "/usr/bin/busybox", 0o755)
    for path in HOST_BINARIES:
        if os.path.exists(path):
            copy_with_libs(fs, path)
        elif hostroot() and os.path.exists(hostroot() + path):
            copy_with_libs(fs, hostroot() + path, path)
        elif hostroot() and os.path.exists(hostroot() + "/usr/bin/" + os.path.basename(path)):
            copy_with_libs(fs, hostroot() + "/usr/bin/" + os.path.basename(path), path)
    for name in ("iptables", "iptables-restore", "iptables-save", "ip6tables", "ip6tables-restore", "ip6tables-save"):
        link = fs + "/usr/sbin/" + name
        if not os.path.lexists(link):
            os.symlink("xtables-nft-multi", link)
    rootless = False
    for prefix in ("rootlesskit", "slirp4netns", "libslirp0", "fuse-overlayfs", "fuse3", "libfuse3-3"):
        deb = find_deb(prefix)
        if deb and extract_deb(deb, os.path.join(root, prefix + "-deb")):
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
            if prefix == "rootlesskit":
                rootless = True
    rootlesskit_tar = os.path.expanduser(os.environ.get("HL_ROOTLESSKIT_TAR", ""))
    if rootlesskit_tar and os.path.exists(rootlesskit_tar):
        with tarfile.open(rootlesskit_tar) as tar:
            for member in tar.getmembers():
                if os.path.basename(member.name) in ("rootlesskit", "rootlessctl", "rootlesskit-docker-proxy") and member.isfile():
                    source = tar.extractfile(member)
                    dest = fs + "/usr/bin/" + os.path.basename(member.name)
                    with open(dest, "wb") as handle:
                        shutil.copyfileobj(source, handle)
                    os.chmod(dest, 0o755)
        rootless = True
    for binary in ("/usr/bin/rootlesskit", "/usr/bin/slirp4netns", "/usr/bin/fuse-overlayfs", "/usr/bin/fusermount3"):
        if os.path.exists(fs + binary):
            out = run(["ldd", fs + binary], check=False).stdout
            for line in out.splitlines():
                for token in line.split():
                    if token.startswith("/") and os.path.exists(token) and not os.path.exists(fs + token):
                        os.makedirs(os.path.dirname(fs + token), exist_ok=True)
                        shutil.copy2(token, fs + token)
    go = os.environ.get("HL_GO") or shutil.which("go") or os.path.expanduser("~/workspace/.hl-toolchain/go/bin/go")
    env = dict(os.environ, CGO_ENABLED="0", GOFLAGS="-mod=mod", GOCACHE=os.path.join(root, "gocache"))
    run([go, "build", "-o", fs + "/hlprobe", os.path.join(HERE, "hlprobe.go")], env=env)
    run([go, "build", "-o", os.path.join(root, "srv"), os.path.join(HERE, "srv102.go")], env=env)
    image_root = os.path.join(root, "image")
    os.makedirs(image_root + "/bin")
    os.makedirs(image_root + "/data")
    os.makedirs(image_root + "/tmp")
    shutil.copy2(busybox, image_root + "/bin/busybox")
    os.symlink("busybox", image_root + "/bin/sh")
    shutil.copy2(os.path.join(root, "srv"), image_root + "/srv")
    with tarfile.open(fs + "/srv.tar", "w") as tar:
        for name in ("bin", "data", "tmp", "srv"):
            tar.add(os.path.join(image_root, name), arcname=name)
    write(fs + "/etc/passwd", "root:x:0:0:root:/root:/bin/sh\nhl:x:1000:1000:hl:/home/hl:/bin/sh\nnobody:x:65534:65534:nobody:/nonexistent:/bin/sh\n")
    write(fs + "/etc/group", "root:x:0:\nhl:x:1000:\nnogroup:x:65534:\ndocker:x:999:\n")
    write(fs + "/etc/subuid", "hl:100000:65536\n")
    write(fs + "/etc/subgid", "hl:100000:65536\n")
    write(fs + "/etc/resolv.conf", "nameserver 10.0.2.3\n")
    write(fs + "/etc/hosts", "127.0.0.1 localhost hl101\n::1 localhost\n")
    write(fs + "/etc/nsswitch.conf", "passwd: files\ngroup: files\nhosts: files dns\n")
    write(fs + "/etc/machine-id", "0123456789abcdef0123456789abcdef\n")
    write(fs + "/etc/fuse.conf", "user_allow_other\n")
    for extra in ("/usr/share/dbus-1/session.conf", "/etc/ssl/certs/ca-certificates.crt", "/usr/lib/os-release"):
        if os.path.exists(extra):
            os.makedirs(os.path.dirname(fs + extra), exist_ok=True)
            shutil.copy2(extra, fs + extra)
    for unit in ("default.target", "basic.target", "sockets.target", "timers.target", "paths.target", "dbus.socket", "dbus.service"):
        src = "/usr/lib/systemd/user/" + unit
        if os.path.exists(src):
            os.makedirs(fs + "/usr/lib/systemd/user", exist_ok=True)
            shutil.copy2(src, fs + "/usr/lib/systemd/user/" + unit)
    for xt in glob.glob("/usr/lib/x86_64-linux-gnu/xtables/*.so"):
        os.makedirs(fs + "/usr/lib/x86_64-linux-gnu/xtables", exist_ok=True)
        shutil.copy2(xt, fs + "/usr/lib/x86_64-linux-gnu/xtables/" + os.path.basename(xt))
    os.makedirs(fs + "/etc/cdi", exist_ok=True)
    os.makedirs(fs + "/etc/docker", exist_ok=True)
    os.makedirs(fs + "/usr/share/dbus-1/services", exist_ok=True)
    write(fs + "/supervisor.sh", "#!/bin/busybox sh\nwhile true; do\n  \"$@\"\n  [ -f /home/hl/keep-restarting ] || break\n  sleep 2\ndone\n", 0o755)
    shutil.copy2(os.path.join(HERE, "guest102.sh"), fs + "/guest102.sh")
    os.chmod(fs + "/guest102.sh", 0o755)
    init = "#!/bin/busybox sh\n/bin/busybox --install -s /bin\nmount -t proc proc /proc\nmount -t sysfs sys /sys\nmount -t devtmpfs dev /dev 2>/dev/null\nmkdir -p /newroot\nmount -t tmpfs tmpfs /newroot\nfor d in bin sbin lib lib64 usr etc root modules; do [ -e /$d ] && cp -a /$d /newroot/; done\ncp -a /hlprobe /srv.tar /guest102.sh /supervisor.sh /newroot/\nmkdir -p /newroot/proc /newroot/sys /newroot/dev /newroot/run /newroot/tmp /newroot/var/lib/docker /newroot/var/lib/containerd /newroot/home/hl /newroot/beat /newroot/beatbr /newroot/beatdns /newroot/beatdns2\nexec switch_root /newroot /usr/bin/env HL102_DIAG=" + os.environ.get("HL102_DIAG", "0") + " /bin/busybox sh /guest102.sh " + phase + "\n"
    write(fs + "/init", init, 0o755)
    collect_modules(root, fs)
    initrd = os.path.join(root, "initrd.gz")
    mkinitrd(fs, initrd)
    print(f"HL102 INFO initrd bytes={os.path.getsize(initrd)} rootlesskit={rootless} kernel={kernel}")
    return kernel, initrd


def main():
    phase = sys.argv[1] if len(sys.argv) > 1 else "rootless"
    qemu = os.environ.get("HL_QEMU") or shutil.which("qemu-system-x86_64") or (hostroot() + "/usr/bin/qemu-system-x86_64" if hostroot() else "")
    if phase not in REQUIRED or not qemu or not os.path.exists(qemu):
        print("SKIP qemu-or-phase")
        return 0
    work = os.environ.get("HL_WORK", "")
    root = tempfile.mkdtemp(prefix="hl102-qemu-", dir=os.path.expanduser(work) if work else None)
    try:
        built = build(root, phase)
        if not built:
            return 0
        kernel, initrd = built
        args = [
            qemu, "-cpu", "max", "-m", os.environ.get("HL102_RAM", "1536"),
            "-smp", os.environ.get("HL102_SMP", "2"), "-no-reboot", "-kernel", kernel,
            "-initrd", initrd, "-append", "console=ttyS0 panic=1 random.trust_cpu=on quiet",
            "-nodefaults", "-display", "none", "-serial", "stdio", "-monitor", "none", "-nic", "none",
        ]
        if hostroot():
            for share in ("/usr/share/qemu", "/usr/share/seabios"):
                if os.path.isdir(hostroot() + share):
                    args += ["-L", hostroot() + share]
        lock_path = os.path.expanduser(os.environ.get("HL_QEMU_LOCK", "~/workspace/.hl101-qemu.lock"))
        os.makedirs(os.path.dirname(lock_path), exist_ok=True)
        print("HL102 INFO waiting-qemu-lock " + lock_path, flush=True)
        with open(lock_path, "w") as lock:
            fcntl.flock(lock, fcntl.LOCK_EX)
            print("HL102 INFO qemu-start phase=" + phase, flush=True)
            start = time.time()
            try:
                result = subprocess.run(args, capture_output=True, text=True, timeout=int(os.environ.get("HL102_TIMEOUT", "900")), env=host_env())
                output = result.stdout + result.stderr
                returncode = result.returncode
            except subprocess.TimeoutExpired as error:
                output = (error.stdout or b"").decode(errors="replace") if isinstance(error.stdout, bytes) else (error.stdout or "")
                returncode = 124
            wall = time.time() - start
        markers = []
        for line in output.splitlines():
            if "HL102" in line:
                print(line.strip())
                markers.append(line.strip())
        passed = {line.split()[2] for line in markers if line.startswith("HL102 PASS ") and len(line.split()) > 2}
        failed = [line for line in markers if line.startswith("HL102 FAIL ")]
        missing = [name for name in REQUIRED[phase] if name not in passed]
        print(f"HL102 INFO qemu-done wall={wall:.1f}s rc={returncode} pass={len(passed)} fail={len(failed)} missing={','.join(missing)}")
        if failed or missing or "HL102 DONE" not in output:
            print(output[-4000:])
            return 1
        print("PASS live_restore_qemu_" + phase)
        return 0
    finally:
        if os.environ.get("HL102_KEEP") != "1":
            shutil.rmtree(root, ignore_errors=True)
        else:
            print("HL102 INFO kept " + root)


if __name__ == "__main__":
    sys.exit(main())
