#!/usr/bin/env python3
import glob
import gzip
import os
import shutil
import subprocess
import sys
import tempfile
import time

INIT_PANEL = """#!/bin/busybox sh
/bin/busybox --install -s /bin
mount -t proc proc /proc
mount -t sysfs sys /sys
mount -t devtmpfs dev /dev 2>/dev/null
ip link set lo up
echo "HL100-GUEST-BOOT $(uname -r) $(cat /proc/uptime)"
/panel -version
/panel -state /root/state -init
/panel -state /root/state -port 8787 &
for i in $(seq 1 20); do
 if wget -q -O /tmp/page http://127.0.0.1:8787/ 2>/dev/null; then echo "HL100-PANEL-OK try=$i bytes=$(wc -c < /tmp/page)"; break; fi
 sleep 1
done
echo "HL100-GUEST-DONE uptime=$(cat /proc/uptime)"
poweroff -f
"""

INIT_MODULES = """#!/bin/busybox sh
/bin/busybox --install -s /bin
mount -t proc proc /proc
mount -t sysfs sys /sys
mount -t devtmpfs dev /dev 2>/dev/null
ip link set lo up
echo "HL100-MOD bridge: $(ip link add br0 type bridge 2>&1)"
echo "HL100-MOD veth: $(ip link add v0 type veth peer name v1 2>&1)"
mkdir -p /tmp/a /tmp/b /tmp/c /tmp/d
echo x > /tmp/a/f
echo "HL100-MOD overlay: $(mount -t overlay overlay -o lowerdir=/tmp/a,upperdir=/tmp/b,workdir=/tmp/c /tmp/d 2>&1)"
echo HL100-MOD-DONE
poweroff -f
"""

PROBE = """#!/bin/busybox sh
/bin/busybox --install -s /bin
ip link set lo up
for i in $(seq 1 30); do
 if wget -q -O /tmp/page http://127.0.0.1:8787/ 2>/dev/null; then echo "HL100-SYSTEMD-PANEL-OK try=$i bytes=$(wc -c < /tmp/page)" > /dev/console; break; fi
 sleep 1
done
echo "HL100-SYSTEMD-DONE uptime=$(cat /proc/uptime)" > /dev/console
systemctl poweroff
"""


def write(path, data, mode=0o644):
    os.makedirs(os.path.dirname(path), exist_ok=True)
    open(path, "w").write(data)
    os.chmod(path, mode)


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


def copy_with_libs(dst, path):
    target = dst + path
    os.makedirs(os.path.dirname(target), exist_ok=True)
    if not os.path.exists(target):
        shutil.copy2(path, target)
    out = subprocess.run(["ldd", path], capture_output=True, text=True).stdout
    for line in out.splitlines():
        for tok in line.split():
            if tok.startswith("/") and os.path.exists(tok):
                t = dst + tok
                os.makedirs(os.path.dirname(t), exist_ok=True)
                if not os.path.exists(t):
                    shutil.copy2(tok, t)


def build_systemd(fs):
    for b in glob.glob("/usr/lib/systemd/systemd-*") + ["/usr/lib/systemd/systemd", "/usr/bin/systemctl", "/usr/bin/systemd-tmpfiles", "/usr/bin/systemd-sysusers", "/usr/bin/journalctl"]:
        if os.path.isfile(b) and os.access(b, os.X_OK):
            copy_with_libs(fs, b)
    units = fs + "/usr/lib/systemd/system"
    os.makedirs(units, exist_ok=True)
    for f in os.listdir("/usr/lib/systemd/system"):
        p = "/usr/lib/systemd/system/" + f
        if os.path.isfile(p) and not os.path.islink(p):
            shutil.copy2(p, units + "/" + f)
    write(fs + "/etc/passwd", "root:x:0:0:root:/root:/bin/sh\nsystemd-journal:x:101:101::/run/systemd:/usr/sbin/nologin\nsystemd-network:x:102:102::/run/systemd:/usr/sbin/nologin\nsystemd-resolve:x:103:103::/run/systemd:/usr/sbin/nologin\nsystemd-timesync:x:104:104::/run/systemd:/usr/sbin/nologin\ndbus:x:105:105::/run/dbus:/usr/sbin/nologin\n")
    write(fs + "/etc/group", "root:x:0:\nsystemd-journal:x:101:\nsystemd-network:x:102:\nsystemd-resolve:x:103:\nsystemd-timesync:x:104:\ndbus:x:105:\n")
    write(fs + "/etc/hostname", "hl100\n")
    write(fs + "/etc/os-release", "ID=hl100\n")
    os.makedirs(fs + "/etc/systemd/system/multi-user.target.wants", exist_ok=True)
    os.symlink("/usr/lib/systemd/system/multi-user.target", fs + "/etc/systemd/system/default.target")
    write(fs + "/etc/systemd/system/panel.service", "[Unit]\nDescription=panel\nAfter=network.target\n[Service]\nExecStartPre=-/panel -state /root/state -init\nExecStart=/panel -state /root/state -port 8787\nRestart=on-failure\n[Install]\nWantedBy=multi-user.target\n")
    write(fs + "/probe.sh", PROBE, 0o755)
    write(fs + "/etc/systemd/system/probe.service", "[Unit]\nDescription=probe\nAfter=panel.service\n[Service]\nType=oneshot\nExecStart=/probe.sh\n[Install]\nWantedBy=multi-user.target\n")
    os.symlink("../panel.service", fs + "/etc/systemd/system/multi-user.target.wants/panel.service")
    os.symlink("../probe.service", fs + "/etc/systemd/system/multi-user.target.wants/probe.service")
    write(fs + "/init", "#!/bin/busybox sh\nexec /usr/lib/systemd/systemd\n", 0o755)


def main():
    mode = sys.argv[1] if len(sys.argv) > 1 else "panel"
    kernel = os.environ.get("HL_KERNEL", "")
    busybox = os.environ.get("HL_BUSYBOX", "")
    panel = os.environ.get("HL_PANEL", "")
    if mode not in ("panel", "systemd", "modules") or not shutil.which("qemu-system-x86_64"):
        print("SKIP qemu")
        return 0
    if not kernel or not busybox or (mode != "modules" and not panel):
        print("SKIP HL_KERNEL/HL_BUSYBOX/HL_PANEL")
        return 0
    root = tempfile.mkdtemp(prefix="hl100-qemu-")
    try:
        fs = root + "/fs"
        for d in ("bin", "proc", "sys", "dev", "tmp", "run", "HOME", "root"):
            os.makedirs(fs + "/" + d)
        shutil.copy2(busybox, fs + "/bin/busybox")
        os.chmod(fs + "/bin/busybox", 0o755)
        if mode == "modules":
            write(fs + "/init", INIT_MODULES, 0o755)
            markers = ["HL100-MOD bridge:", "HL100-MOD veth:", "HL100-MOD overlay:", "HL100-MOD-DONE"]
        else:
            shutil.copy2(panel, fs + "/panel")
            os.chmod(fs + "/panel", 0o755)
            if mode == "panel":
                write(fs + "/init", INIT_PANEL, 0o755)
                markers = ["HL100-GUEST-BOOT", "Home Labs v", "HL100-PANEL-OK", "HL100-GUEST-DONE"]
            else:
                build_systemd(fs)
                markers = ["Started panel.service", "HL100-SYSTEMD-PANEL-OK", "HL100-SYSTEMD-DONE"]
        initrd = root + "/initrd.gz"
        mkinitrd(fs, initrd)
        append = "console=ttyS0 panic=1 random.trust_cpu=on"
        if mode == "systemd":
            append += " systemd.unit=multi-user.target"
        else:
            append += " quiet"
        args = ["qemu-system-x86_64", "-cpu", "max", "-m", "768" if mode == "systemd" else "512", "-smp", "1", "-no-reboot", "-kernel", kernel, "-initrd", initrd, "-append", append, "-nodefaults", "-display", "none", "-serial", "stdio", "-monitor", "none", "-nic", "none"]
        start = time.time()
        r = subprocess.run(args, capture_output=True, text=True, timeout=120)
        wall = time.time() - start
        for line in r.stdout.splitlines():
            if "HL100" in line or "Home Labs v" in line or "Started panel" in line:
                print(line.strip())
        missing = [m for m in markers if m not in r.stdout]
        print(f"qemu-{mode} wall={wall:.1f}s rc={r.returncode} initrd={os.path.getsize(initrd)}")
        if missing:
            print("FAIL missing", missing)
            print(r.stdout[-3000:])
            return 1
        print("PASS qemu_" + mode)
        return 0
    finally:
        shutil.rmtree(root, ignore_errors=True)


if __name__ == "__main__":
    sys.exit(main())
