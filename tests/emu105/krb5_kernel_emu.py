#!/usr/bin/env python3
import glob
import gzip
import os
import shutil
import subprocess
import sys
import tempfile
import time

MODULES = [
    "kernel/net/sunrpc/sunrpc",
    "kernel/fs/nfs_common/grace",
    "kernel/fs/lockd/lockd",
    "kernel/fs/nfs_common/nfs_acl",
    "kernel/net/sunrpc/auth_gss/auth_rpcgss",
    "kernel/net/sunrpc/auth_gss/rpcsec_gss_krb5",
    "kernel/crypto/krb5/krb5",
    "kernel/crypto/krb5enc",
    "kernel/fs/netfs/netfs",
    "kernel/fs/nfs/nfs",
    "kernel/fs/nfs/nfsv3",
    "kernel/fs/nfsd/nfsd",
]
BINARIES = [
    "usr/sbin/exportfs",
    "usr/sbin/rpc.nfsd",
    "usr/sbin/rpc.mountd",
    "usr/sbin/rpc.statd",
    "usr/sbin/mount.nfs",
    "usr/sbin/showmount",
    "usr/sbin/rpc.gssd",
    "usr/sbin/rpc.svcgssd",
    "usr/sbin/krb5kdc",
    "usr/sbin/kdb5_util",
    "usr/sbin/kadmin.local",
    "usr/bin/rpcinfo",
    "sbin/rpcbind",
]
MIT_BINARIES = ["kinit", "ktutil", "klist", "kvno"]

INIT = r"""#!/bin/busybox sh
/bin/busybox --install -s /bin
export PATH=/usr/sbin:/usr/bin:/sbin:/bin
export LD_LIBRARY_PATH=/usr/lib/x86_64-linux-gnu:/lib/x86_64-linux-gnu
export HOME=/root
mount -t proc proc /proc
mount -t sysfs sys /sys
mount -t devtmpfs dev /dev 2>/dev/null
mount -t tmpfs tmpfs /run
ip link set lo up
hostname hl105.HL105.LOCAL
echo "HL105K BOOT $(uname -r)"
MODFAIL=""
for m in sunrpc grace lockd nfs_acl auth_rpcgss rpcsec_gss_krb5 krb5 krb5enc netfs nfs nfsv3 nfsd; do
  insmod /modules/$m.ko 2>/tmp/insmod.err || MODFAIL="$MODFAIL $m:$(cat /tmp/insmod.err)"
done
echo "HL105K MODULES $MODFAIL"
mkdir -p /srv/v3krb /mnt/v3krb /run/rpc_pipefs /run/rpcbind /var/lib/nfs/sm /var/lib/nfs/sm.bak /var/tmp
chmod 1777 /var/tmp
touch /var/lib/nfs/state
chown -R 102:65534 /var/lib/nfs
mount -t rpc_pipefs rpc_pipefs /run/rpc_pipefs
ln -s /run/rpc_pipefs /var/lib/nfs/rpc_pipefs
mount -t nfsd nfsd /proc/fs/nfsd
cp /opt-stage/libnss_files.so.2 /usr/lib/x86_64-linux-gnu/libnss_files.so.2
cp /opt-stage/libnss_files.so.2 /lib/x86_64-linux-gnu/libnss_files.so.2
echo '_rpc:x:101:65534:rpc:/run/rpcbind:/usr/sbin/nologin' >> /etc/passwd
chown 101:65534 /run/rpcbind
chmod 755 /run/rpcbind
chmod 1777 /run
rpcbind -w >/tmp/rb.log 2>&1
sleep 2
rpc.statd -L >/tmp/statd.log 2>&1
rpc.mountd --foreground >/tmp/mountd.log 2>&1 &
sleep 1
exportfs -ra >/tmp/exportfs.log 2>&1
rpc.nfsd -d -u -t -N 4 -V 3 --host 127.0.0.1 --port 2049 4 >/tmp/nfsd.log 2>&1
sleep 1
rpcinfo -p 127.0.0.1 2>&1 | sed 's/^/HL105K RPCINFO /'
/krb5_guest.sh >/tmp/krb5.log 2>&1
KRC=$?
grep '^HL105 KRB5 PASS ' /tmp/krb5.log
echo "HL105K KRB5_RC=$KRC"
echo "HL105K PIDS gssd=$(pidof rpc.gssd) svcgssd=$(pidof rpc.svcgssd) kdc=$(pidof krb5kdc)"
ls /run/rpc_pipefs/ 2>&1 | sed 's/^/HL105K PIPE /'
ls /run/rpc_pipefs/nfs/ 2>&1 | sed 's/^/HL105K PIPE /'
klist 2>&1 | sed 's/^/HL105K KLIST /'
sed 's/^/HL105K SVC /' /tmp/svcgssd.log 2>/dev/null | head -20
sed 's/^/HL105K CLNT /' /tmp/gssd.log 2>/dev/null | head -20
cat /tmp/krb5kdc.log 2>/dev/null | sed 's/^/HL105K LOG /' | head -40
if [ $KRC = 0 ]; then echo "HL105K SUMMARY pass=1 fail=0"; else echo "HL105K SUMMARY pass=0 fail=1"; fi
poweroff -f
"""

ETC = {
    "passwd": "root:x:0:0:root:/root:/bin/sh\nnobody:x:65534:65534:nobody:/nonexistent:/usr/sbin/nologin\nrpc:x:101:65534:rpc:/run/rpcbind:/usr/sbin/nologin\nstatd:x:102:65534:statd:/var/lib/nfs:/usr/sbin/nologin\nhl105user:x:1001:1001:hl105user:/nonexistent:/bin/sh\n",
    "group": "root:x:0:\nhl105user:x:1001:\nnogroup:x:65534:\n",
    "hosts": "127.0.0.1 localhost hl105 hl105.HL105.LOCAL\n::1 localhost\n",
    "nsswitch.conf": "passwd: files\ngroup: files\nhosts: files dns\n",
    "resolv.conf": "",
    "hostname": "hl105.HL105.LOCAL\n",
    "exports": "",
}


def write(path, data, mode=0o644):
    os.makedirs(os.path.dirname(path), exist_ok=True)
    if isinstance(data, str):
        data = data.encode()
    open(path, "wb").write(data)
    os.chmod(path, mode)


def copy_file(src, dst):
    os.makedirs(os.path.dirname(dst), exist_ok=True)
    if not os.path.lexists(dst):
        shutil.copy2(os.path.realpath(src), dst)


def ldd_closure(fs, extracted, paths):
    env = dict(os.environ)
    env["LD_LIBRARY_PATH"] = extracted + "/usr/lib/x86_64-linux-gnu"
    seen = set()
    queue = list(paths)
    while queue:
        path = queue.pop()
        if path in seen:
            continue
        seen.add(path)
        out = subprocess.run(["ldd", path], capture_output=True, text=True, env=env).stdout
        for line in out.splitlines():
            for tok in line.split():
                if tok.startswith("/") and os.path.exists(tok):
                    if tok.startswith(extracted):
                        copy_file(tok, fs + tok[len(extracted):])
                    else:
                        copy_file(tok, fs + tok)
                    if tok not in seen:
                        queue.append(tok)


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
        for d in sorted(dirs):
            p = os.path.join(dp, d)
            rel = os.path.relpath(p, root)
            if os.path.islink(p):
                entry(rel, os.readlink(p).encode(), 0o120777)
            else:
                entry(rel, b"", 0o40755)
        for f in sorted(files):
            p = os.path.join(dp, f)
            rel = os.path.relpath(p, root)
            if os.path.islink(p):
                entry(rel, os.readlink(p).encode(), 0o120777)
            else:
                entry(rel, open(p, "rb").read(), 0o100755 if os.access(p, os.X_OK) else 0o100644)
    entry("TRAILER!!!", b"", 0)
    out.close()


def main():
    debs_env = os.environ.get("HL105_DEBS", os.environ.get("HL101_DEBS", ""))
    deb_dirs = [d for d in debs_env.split(":") if d] or [
        os.path.expanduser("~/workspace/.hl101-cache/debs"),
        os.path.expanduser("~/workspace/.hl101-cache-b/debs"),
    ]
    debs = []
    for d in deb_dirs:
        debs += sorted(glob.glob(d + "/*.deb"))
    if not debs or not shutil.which("qemu-system-x86_64") or not shutil.which("dpkg-deb"):
        print("SKIP debs/qemu/dpkg-deb")
        return 0
    work = os.environ.get("HL105_KRB5_WORK") or tempfile.mkdtemp(prefix="hl105-krb5-")
    os.makedirs(work, exist_ok=True)
    try:
        extracted = work + "/extracted"
        if not os.path.exists(extracted + "/usr/sbin/krb5kdc"):
            os.makedirs(extracted, exist_ok=True)
            for deb in debs:
                subprocess.run(["dpkg-deb", "-x", deb, extracted], check=True)
        kernel = extracted + "/boot/vmlinuz-6.8.0-163-generic"
        fs = work + "/fs"
        if os.path.exists(fs):
            shutil.rmtree(fs)
        for d in ("bin", "proc", "sys", "dev", "tmp", "run", "root", "modules", "srv", "var/lib", "var/tmp", "etc", "opt-stage", "usr/lib/x86_64-linux-gnu", "lib/x86_64-linux-gnu"):
            os.makedirs(fs + "/" + d, exist_ok=True)
        copy_file(extracted + "/usr/bin/busybox", fs + "/bin/busybox")
        os.chmod(fs + "/bin/busybox", 0o755)
        mod_root = extracted + "/lib/modules/6.8.0-163-generic"
        for mod in MODULES:
            src = mod_root + "/" + mod + ".ko.zst"
            dst = fs + "/modules/" + os.path.basename(mod) + ".ko"
            with open(dst, "wb") as fh:
                subprocess.run(["unzstd", "-q", "-c", src], stdout=fh, check=True)
        bins = []
        for rel in BINARIES:
            copy_file(extracted + "/" + rel, fs + "/" + rel)
            os.chmod(fs + "/" + rel, 0o755)
            bins.append(extracted + "/" + rel)
        for rel in ("usr/bin/mount", "usr/bin/umount"):
            copy_file("/" + rel, fs + "/" + rel)
            bins.append("/" + rel)
        for name in MIT_BINARIES:
            src = extracted + "/usr/bin/" + name + ".mit"
            if not os.path.exists(src):
                src = extracted + "/usr/bin/" + name
            dst = fs + "/usr/bin/" + name
            copy_file(src, dst)
            os.chmod(dst, 0o755)
            bins.append(src)
        for src in sorted(glob.glob(extracted + "/usr/lib/x86_64-linux-gnu/libverto-*.so*")):
            if os.path.isfile(os.path.realpath(src)):
                copy_file(src, fs + "/usr/lib/x86_64-linux-gnu/" + os.path.basename(src))
                bins.append(src)
        os.makedirs(fs + "/sbin", exist_ok=True)
        for link, target in (("sbin/mount.nfs", "/usr/sbin/mount.nfs"), ("sbin/mount.nfs4", "/usr/sbin/mount.nfs")):
            if os.path.lexists(fs + "/" + link):
                os.remove(fs + "/" + link)
            os.symlink(target, fs + "/" + link)
        ldd_closure(fs, extracted, bins)
        plugin_root = extracted + "/usr/lib/x86_64-linux-gnu/krb5"
        if os.path.exists(plugin_root):
            for dp, dirs, files in os.walk(plugin_root):
                for name in files:
                    src = os.path.join(dp, name)
                    dst = fs + src[len(extracted):]
                    copy_file(src, dst)
                    bins.append(src)
        for cand in ("/usr/lib/x86_64-linux-gnu/libnss_files.so.2", "/lib/x86_64-linux-gnu/libnss_files.so.2"):
            if os.path.exists(cand):
                copy_file(cand, fs + "/opt-stage/libnss_files.so.2")
                break
        for extra in ("/etc/netconfig", "/etc/services", "/etc/protocols", "/etc/rpc", "/etc/ld.so.cache"):
            if os.path.exists(extra):
                copy_file(extra, fs + extra)
        for rel, data in ETC.items():
            write(fs + "/etc/" + rel, data)
        copy_file(os.path.join(os.path.dirname(os.path.abspath(__file__)), "krb5_guest.sh"), fs + "/krb5_guest.sh")
        os.chmod(fs + "/krb5_guest.sh", 0o755)
        write(fs + "/init", INIT, 0o755)
        initrd = work + "/initrd.gz"
        mkinitrd(fs, initrd)
        print(f"initrd={os.path.getsize(initrd)} debs={len(debs)}")
        ram = os.environ.get("HL105_RAM", "1024")
        args = [
            "qemu-system-x86_64", "-cpu", "max", "-m", ram, "-smp", "2",
            "-no-reboot", "-kernel", kernel, "-initrd", initrd,
            "-append", "console=ttyS0 panic=1 random.trust_cpu=on quiet",
            "-nodefaults", "-display", "none", "-serial", "stdio",
            "-monitor", "none", "-nic", "none",
        ]
        lock = os.path.expanduser(os.environ.get("HL_QEMU_LOCK", "~/workspace/.hl101-qemu.lock"))
        with open(lock, "a+") as lock_fh:
            import fcntl
            fcntl.flock(lock_fh, fcntl.LOCK_EX)
            start = time.time()
            try:
                r = subprocess.run(args, capture_output=True, text=True, timeout=int(os.environ.get("HL105_TIMEOUT", "900")))
            except subprocess.TimeoutExpired as e:
                out = (e.stdout or b"").decode(errors="replace") if isinstance(e.stdout, bytes) else (e.stdout or "")
                print(out[-8000:])
                print("FAIL krb5 timeout")
                return 1
        wall = time.time() - start
        for line in r.stdout.splitlines():
            if "HL105K" in line or "panic" in line.lower():
                print(line.strip())
        print(f"qemu-krb5 wall={wall:.1f}s rc={r.returncode}")
        summary = [line for line in r.stdout.splitlines() if "HL105K SUMMARY" in line]
        if r.returncode or not summary or "pass=1" not in summary[-1] or "HL105 KRB5 PASS" not in r.stdout:
            print(r.stdout[-8000:])
            print("FAIL krb5_kernel")
            return 1
        print("PASS krb5_kernel")
        return 0
    finally:
        if not os.environ.get("HL105_KRB5_WORK"):
            shutil.rmtree(work, ignore_errors=True)


if __name__ == "__main__":
    sys.exit(main())
