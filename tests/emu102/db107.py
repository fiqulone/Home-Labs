import fcntl
import json
import os
from pathlib import Path
import re
import shutil
import socket
import subprocess
import sys
import tempfile

import rootless_qemu as rq

INIT = r"""#!/bin/busybox sh
export PATH=/usr/lib/postgresql/16/bin:/usr/bin:/usr/sbin:/bin HOME=/root LC_ALL=C TMPDIR=/tmp
/bin/busybox --install -s /bin
mount -t proc proc /proc
mount -t sysfs sys /sys
mount -t devtmpfs dev /dev
mkdir -p /dev/pts /dev/shm /var/tmp /var/lib/mysql /var/lib/mysql-files /run/mysqld /tmp /root
mount -t devpts devpts /dev/pts
mount -t tmpfs -o size=256m tmpfs /dev/shm
mount -t tmpfs -o size=1400m,mode=1777 tmpfs /tmp
ln -s /proc/self/fd /dev/fd
ip link set lo up
if [ -x /usr/sbin/mysqld ]; then /usr/sbin/mysqld --version; fi
export HL_TEST_REDIS_BIN=/usr/bin/redis-server HL_TEST_MYSQLD=/usr/sbin/mysqld
"""

LAB = r"""
umask 077
export HL_TEST_DUMP=1 HL_TEST_RESTORE=1
pw=$(cat /proc/sys/kernel/random/uuid)
case "$group" in
PostgreSQL)
  export HL_TEST_PASSWORD="$pw"
  mkdir /tmp/pg
  echo "$pw" >/tmp/pg/pw
  chown -R 65534:65534 /tmp/pg
  /usr/bin/setpriv --reuid=65534 --regid=65534 --clear-groups -- initdb -D /tmp/pg/data -U tester --auth=scram-sha-256 --pwfile=/tmp/pg/pw >/tmp/initlog 2>&1 || exit 1
  bind=127.0.0.1
  if [ "$browser" = 1 ]; then
    ip addr add 10.0.2.15/24 dev eth0
    ip link set eth0 up
    echo "host all tester 10.0.2.2/32 scram-sha-256" >>/tmp/pg/data/pg_hba.conf
    bind=127.0.0.1,10.0.2.15
  fi
  /usr/bin/setpriv --reuid=65534 --regid=65534 --clear-groups -- pg_ctl -D /tmp/pg/data -l /tmp/pg/db.log -o "-k /tmp/pg -p 59431 -h $bind" -w start >/tmp/pgstart 2>&1 || exit 1
  hash=$(printf '%s' "$pw" | sha256sum | cut -d' ' -f1)
  printf 'user default on #%s ~* &* +@all\n' "$hash" >/tmp/users.acl
  redis-server --bind $(echo "$bind" | tr ',' ' ') --port 59432 --aclfile /tmp/users.acl --dir /tmp --daemonize yes
  ;;
MariaDB|MySQL)
  export HL_LAB_SQL="$pw"
  echo "CREATE USER 'tester'@'127.0.0.1' IDENTIFIED BY '$pw';" >/tmp/ini
  echo "GRANT ALL PRIVILEGES ON *.* TO 'tester'@'127.0.0.1' WITH GRANT OPTION;" >>/tmp/ini
  set -- --no-defaults --user=root --basedir=/usr --datadir=/tmp/db --innodb-buffer-pool-size=32M --performance-schema=OFF
  if [ "$group" = MySQL ]; then
    mysqld "$@" --initialize-insecure >/tmp/initlog 2>&1 || exit 1
    set -- mysqld "$@" --port=59435 --mysqlx=OFF --partial-revokes=ON
  else
    mariadb-install-db --no-defaults --basedir=/usr --datadir=/tmp/db --auth-root-authentication-method=normal --skip-name-resolve >/tmp/initlog 2>&1 || exit 1
    set -- mariadbd "$@" --port=59434
  fi
  "$@" --bind-address=127.0.0.1 --socket=/tmp/lab.sock --pid-file=/tmp/lab.pid --skip-name-resolve --init-file=/tmp/ini >/tmp/serverlog 2>&1 &
  pid=$!
  for i in $(seq 1 75); do grep -q 'ready for connections' /tmp/serverlog && break; kill -0 "$pid" || exit 1; sleep 1; done
  grep -q 'ready for connections' /tmp/serverlog || exit 1
  ;;
esac
"""


def prepare(root, group, names):
    fs = root / "fs"
    for folder in ("bin", "usr/bin", "usr/sbin", "usr/lib", "lib64", "etc", "dev", "sys", "proc"):
        (fs / folder).mkdir(parents=True, exist_ok=True)
    (fs / "lib").symlink_to("usr/lib")
    (fs / "sbin").symlink_to("usr/sbin")
    rq.extract_deb(rq.find_deb("busybox-static"), str(root / "bb"))
    rq.extract_deb(rq.find_deb("linux-image-6.8.0-"), str(root / "kernel"))
    shutil.copy2(root / "bb/usr/bin/busybox", fs / "bin/busybox")
    shutil.copy2(os.environ["HL_PANEL_TEST"], fs / "paneltest")
    for name in ("recipes.json", "digests.json"):
        shutil.copy2(Path(__file__).resolve().parents[2] / "internal/httpapi" / name, fs / name)
    (fs / "etc/passwd").write_text("root:x:0:0:root:/root:/bin/sh\nnobody:x:65534:65534:nobody:/tmp:/bin/sh\n")
    (fs / "etc/group").write_text("root:x:0:\nnogroup:x:65534:\n")
    (fs / "etc/hosts").write_text("127.0.0.1 localhost\n")
    (fs / "etc/nsswitch.conf").write_text("passwd: files\ngroup: files\nhosts: files\n")
    (fs / "etc/localtime").write_bytes(Path("/usr/share/zoneinfo/UTC").read_bytes())
    shutil.copy2("/lib64/ld-linux-x86-64.so.2", fs / "lib64/ld-linux-x86-64.so.2")
    for path in ("bash", "setpriv", "setsid"):
        rq.copy_with_libs(str(fs), "/usr/bin/" + path)
    (fs / "bin/bash").symlink_to("/usr/bin/bash")
    if group == "local":
        (fs / "usr/bin/touch").symlink_to("/bin/busybox")
        for path in ("/usr/bin/redis-server", "/usr/bin/docker", "/usr/libexec/docker/cli-plugins/docker-compose"):
            rq.copy_with_libs(str(fs), path)
    else:
        src = Path(os.environ["HL_DB_BIN"])
        if group == "PostgreSQL":
            paths = ["usr/lib/postgresql/16/bin/" + n for n in ("postgres", "initdb", "pg_ctl")]
            for name in ("psql", "pg_dump", "pg_restore"):
                rq.copy_with_libs(str(fs), "/usr/lib/postgresql/16/bin/" + name)
            rq.copy_with_libs(str(fs), "/usr/bin/redis-server")
            for d in ("usr/share/postgresql", "usr/lib/postgresql/16/lib"):
                shutil.copytree(src / d, fs / d, ignore=shutil.ignore_patterns("bitcode", "llvmjit.so"))
        else:
            paths = ["usr/sbin/mysqld", "usr/bin/mysql", "usr/bin/mysqldump"] if group == "MySQL" else [
                "usr/sbin/mariadbd", "usr/bin/my_print_defaults", "usr/bin/mariadb-install-db", "usr/bin/resolveip"]
            if group == "MariaDB":
                for name in ("mariadb", "mariadb-dump"):
                    rq.copy_with_libs(str(fs), "/usr/bin/" + name)
            shutil.copytree(src / "usr/share/mysql", fs / "usr/share/mysql", symlinks=True)
            for lib in (src / "usr/lib/x86_64-linux-gnu").glob("lib*.so*"):
                if not lib.name.startswith("libLLVM") and lib.is_file():
                    rq.copy_with_libs(str(fs), str(lib), "/usr/lib/x86_64-linux-gnu/" + lib.name)
        for path in paths:
            rq.copy_with_libs(str(fs), str(src / path), "/" + path)
    script = INIT
    for name in names:
        if name.startswith(("TestLab35SQL/", "TestEngines")):
            script += f'group={group}\n(\n' + LAB
        pattern = "/".join("^" + n + "$" for n in name.split("/"))
        repeat = 10 if name == "TestTerminalQuickExit57" else 1
        script += f"""/paneltest -test.run '{pattern}' -test.count={repeat} -test.v -test.timeout 240s >/tmp/report 2>&1
rc=$?
if [ "$rc" = 0 ] && [ "$(grep -cE '^[ ]*--- PASS: {name} ' /tmp/report)" = {repeat} ] && ! grep -q -- '--- SKIP:' /tmp/report; then
  echo 'HLDB PASS {name}'
  echo 'HLDB COUNT {name} {repeat}'
else
  echo 'HLDB FAIL {name}'
  grep -Eo '[a-z0-9_]+_test.go:[0-9]+|not found|Permission denied|No such file or directory|error while loading shared libraries: [^ :]+|not ready|timed out|cannot be run as root|unknown option|not permitted|out of memory|invalid argument|MY-[0-9]+|initialize|turunan cepat masih hidup|tidak siap' /tmp/report | head -12
fi
"""
        if name.startswith(("TestLab35SQL/", "TestEngines")):
            script += """exit 0
) || {
  echo "HLDB FAIL setup"
  grep -hEo 'MY-[0-9]+|not found|invalid argument|Permission denied|could not [a-z ]+|No such file or directory|error while loading shared libraries: [^ :]+|not permitted|cannot [a-z ]+|unrecognized option' /tmp/initlog /tmp/pgstart /tmp/pg/db.log /tmp/serverlog 2>/dev/null | head -10
}
"""
    if not names:
        script = INIT + "group=PostgreSQL\nbrowser=1\n(\nset -e\n" + LAB + r"""
export PGPASSWORD="$pw"
psql -h 127.0.0.1 -p 59431 -U tester -d postgres -c 'CREATE DATABASE hl_demo' >/tmp/create 2>&1
psql -h 127.0.0.1 -p 59431 -U tester -d hl_demo -c "CREATE TABLE sample AS SELECT n AS id, 'dokumen ' || n AS nama FROM generate_series(1,26) AS n" >/tmp/sample 2>&1
echo "$pw" >/dev/ttyS1
read -r done </dev/ttyS1
)
"""
    rq.write(str(fs / "init"), script + "echo 'HLDB DONE'\npoweroff -f\n", 0o755)
    rq.mkinitrd(str(fs), str(root / "guest.gz"))
    return next((root / "kernel/boot").glob("vmlinuz-*"))


def browser_guest(cmd):
    with socket.socket() as pg, socket.socket() as redis:
        pg.bind(("127.0.0.1", 0))
        redis.bind(("127.0.0.1", 0))
        p, r = pg.getsockname()[1], redis.getsockname()[1]
    cmd += ["-netdev", f"user,id=db,restrict=on,hostfwd=tcp:127.0.0.1:{p}-:59431,hostfwd=tcp:127.0.0.1:{r}-:59432",
            "-device", "virtio-net-pci,netdev=db,romfile="]
    parent, child = socket.socketpair()
    with parent, child:
        fd = child.fileno()
        cmd += ["-chardev", f"socket,id=control,fd={fd}", "-serial", "chardev:control"]
        with subprocess.Popen(cmd, pass_fds=(fd,), stdout=subprocess.DEVNULL) as guest:
            child.close()
            try:
                parent.settimeout(150)
                pw = parent.makefile("rb").readline(64).decode().strip()
                if not re.fullmatch("[a-f0-9-]{36}", pw):
                    raise RuntimeError("database setup failed")
                env = dict(os.environ, HL_TEST_PASSWORD=pw, HL_TEST_PG_PORT=str(p),
                           HL_TEST_REDIS_PORT=str(r), HL_TEST_ACL46="1", HL_REDIS_ACL="1")
                result = subprocess.run([sys.executable, "tests/e2e/postgres44.py"], env=env, timeout=240)
                parent.sendall(b"done\n")
                return result.returncode or guest.wait(timeout=30)
            finally:
                if guest.poll() is None:
                    guest.kill()


def main():
    groups = json.loads(Path(__file__).with_suffix(".json").read_text())
    group = sys.argv[1]
    browser = group == "browser"
    if browser:
        group = "PostgreSQL"
    names = groups[group]
    if group == "MongoDB":
        raise ValueError("Gunakan vendor_guest.py --mode mongolab")
    if len(sys.argv) > 2:
        if set(sys.argv[2:]) - set(names):
            raise ValueError("unknown test")
        names = [n for n in names if n in sys.argv[2:]]
    if not names or not all(re.fullmatch(r"Test\w+(/\w+)?", n) for n in names):
        raise ValueError("test selection")
    with tempfile.TemporaryDirectory(dir=os.environ["HL_WORK"]) as tmp:
        root = Path(tmp)
        kernel = prepare(root, group, [] if browser else names)
        cmd = [os.environ["HL_QEMU"], "-cpu", "max", "-m", "3072", "-smp", "2", "-no-reboot",
               "-nodefaults", "-display", "none", "-serial", "stdio", "-monitor", "none",
               "-kernel", str(kernel), "-initrd", str(root / "guest.gz"), "-append",
               "console=ttyS0 panic=1 random.trust_cpu=on quiet"]
        with open(os.environ["HL_QEMU_LOCK"], "w") as lock:
            fcntl.flock(lock, fcntl.LOCK_EX)
            if browser:
                return browser_guest(cmd)
            result = subprocess.run(cmd, capture_output=True, text=True, errors="replace", timeout=300 + len(names)*250)
        print(result.stdout, result.stderr)
        return int(result.returncode != 0 or "HLDB DONE" not in result.stdout.splitlines() or
                   re.findall(r"^HLDB PASS (\S+)", result.stdout, re.M) != names or "HLDB FAIL" in result.stdout)


if __name__ == "__main__":
    sys.exit(main())
