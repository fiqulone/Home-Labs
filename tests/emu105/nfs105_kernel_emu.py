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
    "kernel/fs/netfs/netfs",
    "kernel/fs/nfs/nfs",
    "kernel/fs/nfs/nfsv3",
    "kernel/fs/nfs/nfsv4",
    "kernel/fs/nfsd/nfsd",
]
BINARIES = [
    "usr/sbin/exportfs",
    "usr/sbin/rpc.nfsd",
    "usr/sbin/rpc.mountd",
    "usr/sbin/rpc.statd",
    "usr/sbin/mount.nfs",
    "usr/sbin/showmount",
    "usr/bin/rpcinfo",
    "sbin/rpcbind",
]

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
hostname hl102
PASS=0
FAIL=0
ok() { PASS=$((PASS+1)); echo "HL105 PASS $1 $2"; }
bad() { FAIL=$((FAIL+1)); echo "HL105 FAIL $1 $2"; }
check() { if [ "$2" = 0 ]; then ok "$1" "$3"; else bad "$1" "$3 rc=$2"; fi; }
hash() { sha256sum "$1" 2>/dev/null | cut -d' ' -f1; }
echo "HL105 BOOT $(uname -r) uptime=$(cut -d' ' -f1 /proc/uptime)"
MODFAIL=""
for m in sunrpc grace lockd nfs_acl auth_rpcgss netfs nfs nfsv3 nfsv4 nfsd; do
  insmod /modules/$m.ko 2>/tmp/insmod.err || MODFAIL="$MODFAIL $m:$(cat /tmp/insmod.err)"
done
[ -z "$MODFAIL" ]; check modules_insmod $? "$MODFAIL"
grep -qw nfs /proc/filesystems && grep -qw nfsd /proc/filesystems
check filesystems $? "$(grep -E 'nfs' /proc/filesystems | tr '\n' ' ')"
mkdir -p /srv/v3 /srv/v3ro /srv/v3squash /srv/v3deny /srv/v3full
mkdir -p /mnt/v3 /mnt/v3udp /mnt/v3ro /mnt/v3squash /mnt/v3deny /mnt/v3full /mnt/v3detach /mnt/local /HOME
mkdir -p /run/rpc_pipefs /run/rpcbind /var/lib/nfs/sm /var/lib/nfs/sm.bak
touch /var/lib/nfs/state
chown -R 102:65534 /var/lib/nfs
chmod 777 /srv/v3squash
mount -t tmpfs -o size=64M tmpfs /HOME
mount -t tmpfs -o size=16M tmpfs /srv/v3ro
mount -t tmpfs -o size=6M tmpfs /srv/v3full
chmod 777 /srv/v3squash
dd if=/dev/urandom of=/tmp/good.bin bs=1M count=4 2>/dev/null
dd if=/dev/urandom of=/tmp/big.bin bs=1M count=32 2>/dev/null
cp /tmp/good.bin /srv/v3/good.db
cp /tmp/good.bin /srv/v3ro/good.db
cp /tmp/good.bin /srv/v3deny/good.db
GOOD=$(hash /tmp/good.bin)
BIG=$(hash /tmp/big.bin)
mount -t rpc_pipefs rpc_pipefs /run/rpc_pipefs
mount -t nfsd nfsd /proc/fs/nfsd
chown 101:65534 /run/rpcbind
chmod 755 /run/rpcbind
chmod 1777 /run
rpcbind -w >/tmp/rbA.log 2>&1; ARC=$?
sleep 2
rpcinfo -p 127.0.0.1 >/tmp/rpcinfo.log 2>&1; PRC=$?
APID=$(pidof rpcbind)
[ $PRC -ne 0 ] && [ -z "$APID" ]; check rpcbind_stageA_v101_rootfs_fails $? "rpcbind_rc=$ARC rpcinfo_rc=$PRC pid=$APID log=$(cat /tmp/rbA.log) $(cat /tmp/rpcinfo.log)"
killall rpcbind 2>/dev/null; sleep 1; rm -f /run/rpcbind.lock /run/rpcbind.sock
echo '_rpc:x:101:65534:rpc:/run/rpcbind:/usr/sbin/nologin' >> /etc/passwd
rpcbind -w >/tmp/rbB.log 2>&1; BRC=$?
sleep 2
rpcinfo -p 127.0.0.1 >/tmp/rpcinfo.log 2>&1; PRC=$?
BPID=$(pidof rpcbind)
[ $PRC = 0 ] && [ -n "$BPID" ]; check rpcbind_stageB_rpc_user_lives $? "rpcbind_rc=$BRC rpcinfo_rc=$PRC pid=$BPID log=$(cat /tmp/rbB.log)"
killall rpcbind 2>/dev/null; sleep 1; rm -f /run/rpcbind.lock /run/rpcbind.sock
mkdir -p /usr/lib/x86_64-linux-gnu /lib/x86_64-linux-gnu
cp /opt-stage/libnss_files.so.2 /usr/lib/x86_64-linux-gnu/libnss_files.so.2
cp /opt-stage/libnss_files.so.2 /lib/x86_64-linux-gnu/libnss_files.so.2
rpcbind -w >/tmp/rbC.log 2>&1; CRC=$?
sleep 1
rpcinfo -p 127.0.0.1 >/tmp/rpcinfo.log 2>&1; PRC=$?
[ $CRC = 0 ] && [ $PRC = 0 ] && grep -q '100000.*111.*portmapper' /tmp/rpcinfo.log
check rpcbind_stageC_nss_files_also_lives $? "rpcbind_rc=$CRC $(tr '\n' ';' </tmp/rpcinfo.log)"
chown 101:0 /run/rpcbind
pidof rpcbind >/dev/null; check rpcbind_process_alive $? "pid=$(pidof rpcbind) owner_run_rpcbind=$(ls -ld /run/rpcbind)"
rpc.statd -L >/tmp/statd.log 2>&1; check statd_start $? "$(cat /tmp/statd.log)"
rpc.mountd --foreground >/tmp/mountd.log 2>&1 &
MOUNTD_PID=$!
sleep 1
exportfs -ra >/tmp/exportfs.log 2>&1; check nfs_export $? "$(cat /tmp/exportfs.log) $(exportfs -v 2>&1 | tr '\n' ';')"
rpc.nfsd -d -u -t -N 4 -V 3 --host 127.0.0.1 --port 2049 4 >/tmp/nfsd.log 2>&1; NFSD_RC=$?
check nfsd_v3_start $NFSD_RC "threads=$(cat /proc/fs/nfsd/threads 2>/dev/null) versions=$(cat /proc/fs/nfsd/versions 2>/dev/null) $(cat /tmp/nfsd.log)"
sleep 1
rpcinfo -p 127.0.0.1 >/tmp/rpcinfo.log 2>&1
grep -q '100003 *3 *tcp *2049 *nfs' /tmp/rpcinfo.log && grep -q '100003 *3 *udp *2049 *nfs' /tmp/rpcinfo.log && grep -q '100005 *3 .*mountd' /tmp/rpcinfo.log && grep -q '100024 .*status' /tmp/rpcinfo.log
check rpcinfo_registrations $? "$(tr '\n' ';' </tmp/rpcinfo.log)"
showmount -e 127.0.0.1 >/tmp/showmount.log 2>&1
check showmount_exports $? "$(tr '\n' ';' </tmp/showmount.log)"
timeout 30 mount -t nfs 127.0.0.1:/srv/v3 /mnt/v3 -o vers=3,hard,proto=tcp,sec=sys >/tmp/mount.log 2>&1
check nfs3_mount_tcp $? "$(cat /tmp/mount.log) $(grep ' /mnt/v3 ' /proc/mounts)"
grep ' /mnt/v3 ' /proc/mounts | grep -q 'vers=3'
check nfs3_mounts_vers3 $?
[ "$(hash /mnt/v3/good.db)" = "$GOOD" ]; check nfs3_read_hash $?
cp /tmp/big.bin /mnt/v3/big.db && sync
grep -q " /mnt/v3 nfs" /proc/mounts && [ "$(hash /mnt/v3/big.db)" = "$BIG" ]; check nfs3_write_hash $?
rpcinfo -p 127.0.0.1 2>/dev/null | grep -q '100003 *3 *udp *2049 *nfs'
check nfs3_udp_server_registered $?
if [ -x /panel ]; then
  /panel -state /root/state -init >/tmp/panel.log 2>&1
  /panel -state /root/state -register-home >>/tmp/panel.log 2>&1; check panel_register_home $? "$(cat /tmp/panel.log)"
  /panel -state /root/state -register-nas nfs3nas=/mnt/v3 >>/tmp/panel.log 2>&1; check panel_register_nfs3 $? "$(tail -2 /tmp/panel.log)"
  /panel -state /root/state -register-nas localnas=/mnt/local >>/tmp/panel.log 2>&1
  [ $? -ne 0 ]; check panel_register_local_rejected $?
fi
if [ -x /paneltest ]; then
  HL102_NAS_NFS3=/mnt/v3 /paneltest -test.run TestNASRealMount102 -test.v -test.count=1 >/tmp/paneltest.log 2>&1 && grep -q '^--- PASS: TestNASRealMount102 ' /tmp/paneltest.log
  check panel_publish_nfs3 $? "$(grep -E 'publish utuh|FAIL|ok ' /tmp/paneltest.log | tr '\n' ' ')"
  HL101_NAS_NFS=/mnt/v3 /paneltest -test.run '^TestNASRealMount101$' -test.v >/tmp/mount101.log 2>&1 && grep -q '^--- PASS: TestNASRealMount101 ' /tmp/mount101.log
  check panel_mount101 $? "$(grep -E 'FAIL|_test.go:' /tmp/mount101.log | head -1)"
  mkdir /mnt/v3/empty36 /mnt/test36 && mount -o bind /mnt/v3/empty36 /mnt/test36 &&
    HL_TEST_EMPTY_NAS=/mnt/test36 /paneltest -test.run '^TestNFS36$' -test.v >/tmp/nfs36.log 2>&1 && grep -q '^--- PASS: TestNFS36 ' /tmp/nfs36.log
  check panel_nfs36 $? "$(grep -E 'FAIL|_test.go:' /tmp/nfs36.log | head -1 | cut -c1-100)"
  umount /mnt/test36
fi
timeout 30 mount -t nfs 127.0.0.1:/srv/v3ro /mnt/v3ro -o vers=3,proto=tcp,sec=sys >/tmp/mount.log 2>&1
check nfs3_mount_ro $? "$(cat /tmp/mount.log)"
cp /tmp/good.bin /mnt/v3ro/tulis.db 2>/tmp/write.err; [ $? -ne 0 ]; check nfs3_readonly_write_rejected $? "$(cat /tmp/write.err)"
[ "$(hash /mnt/v3ro/good.db)" = "$GOOD" ]; check nfs3_readonly_good_intact $?
timeout 30 mount -t nfs 127.0.0.1:/srv/v3deny /mnt/v3deny -o vers=3,proto=tcp,sec=sys,soft,timeo=20,retrans=2 >/tmp/mount.log 2>&1
MRC=$?
rpcinfo -p 127.0.0.1 >/dev/null 2>&1 && [ $MRC -ne 0 ] && ! grep -q ' /mnt/v3deny ' /proc/mounts
check nfs3_host_restriction_denied $? "mount_rc=$MRC $(cat /tmp/mount.log)"
timeout 30 mount -t nfs 127.0.0.1:/srv/v3squash /mnt/v3squash -o vers=3,proto=tcp,sec=sys >/tmp/mount.log 2>&1
check nfs3_mount_squash $? "$(cat /tmp/mount.log)"
cp /tmp/good.bin /mnt/v3squash/squash.db && sync
OWNER=$(stat -c %u /srv/v3squash/squash.db 2>/dev/null)
[ "$OWNER" = 65534 ] && [ "$(hash /mnt/v3squash/squash.db)" = "$GOOD" ]
check nfs3_root_squash_owner $? "owner=$OWNER"
timeout 30 mount -t nfs 127.0.0.1:/srv/v3 /mnt/v3deny -o vers=3,proto=tcp,sec=krb5,soft,timeo=10,retrans=1 >/tmp/mount.log 2>&1
MRC=$?
[ "$(cat /proc/fs/nfsd/threads)" -gt 0 ] && [ $MRC -ne 0 ]; check nfs3_krb5_denied_without_gss $? "mount_rc=$MRC $(cat /tmp/mount.log)"
timeout 30 mount -t nfs 127.0.0.1:/srv/v3full /mnt/v3full -o vers=3,proto=tcp,sec=sys >/tmp/mount.log 2>&1
check nfs3_mount_full_export $? "$(cat /tmp/mount.log)"
cp /tmp/good.bin /mnt/v3full/good.db
cp /tmp/big.bin /mnt/v3full/big.db 2>/tmp/write.err; [ $? -ne 0 ]; check nfs3_full_write_rejected $? "$(cat /tmp/write.err)"
[ "$(hash /mnt/v3full/good.db)" = "$GOOD" ]; check nfs3_full_good_intact $?
segmented() {
  dst=$1
  rm -f "$dst"
  i=0
  while [ $i -lt 32 ]; do
    dd if=/tmp/big.bin of="$dst" bs=1M skip=$i count=1 seek=$i conv=notrunc,fsync 2>/tmp/dd.err || return 1
    i=$((i+1))
    sleep 0.05
  done
  return 0
}
segmented /mnt/v3/.part-putus & COPY_PID=$!
sleep 2
rpc.nfsd 0
sleep 3
if kill -0 $COPY_PID 2>/dev/null; then ok nfs3_hard_mount_waits "copy still waiting"; else bad nfs3_hard_mount_waits "copy exited"; fi
rpc.nfsd -u -t -N 4 -V 3 --host 127.0.0.1 --port 2049 4
wait $COPY_PID; COPY_RC=$?
[ $COPY_RC = 0 ]; check nfs3_server_return_copy_completes $? "rc=$COPY_RC $(cat /tmp/dd.err)"
mv /mnt/v3/.part-putus /mnt/v3/putus.db
[ "$(hash /mnt/v3/putus.db)" = "$BIG" ]; check nfs3_republish_after_outage $?
[ "$(hash /mnt/v3/good.db)" = "$GOOD" ]; check nfs3_outage_good_intact $?
if [ -x /paneltest ]; then
  timeout 30 mount -t nfs 127.0.0.1:/srv/v3 /mnt/v3detach -o vers=3,hard,proto=tcp,sec=sys >/tmp/mount.log 2>&1
  HL102_DETACH_DIR=/mnt/v3detach timeout 120 /paneltest -test.run TestNASRealDetach102 -test.v -test.count=1 >/tmp/detach.log 2>&1 && grep -q '^--- PASS: TestNASRealDetach102 ' /tmp/detach.log
  check panel_detach_nfs3_midcopy $? "$(tr '\n' ';' </tmp/detach.log)"
  [ "$(hash /mnt/v3/good.db)" = "$GOOD" ] && [ ! -e /mnt/v3/result.db ]
  check panel_detach_nfs3_good_intact $?
  timeout 30 mount -t nfs 127.0.0.1:/srv/v3 /mnt/v3detach -o vers=3,hard,proto=tcp,sec=sys >/tmp/mount.log 2>&1 &&
    HL101_DETACH_DIR=/mnt/v3detach timeout 120 /paneltest -test.run '^TestNASRealDetach101$' -test.v >/tmp/detach101.log 2>&1 &&
    grep -q '^--- PASS: TestNASRealDetach101 ' /tmp/detach101.log &&
    [ "$(hash /mnt/v3/good.db)" = "$GOOD" ] && [ ! -e /mnt/v3/result.db ]
  check panel_detach101 $? "$(grep -E 'FAIL|_test.go:' /tmp/detach101.log | head -1)"
fi
umount /mnt/v3ro /mnt/v3squash /mnt/v3full 2>/dev/null
umount /mnt/v3; check nfs3_umount $?
timeout 30 mount -t nfs 127.0.0.1:/srv/v3 /mnt/v3 -o vers=3,hard,proto=tcp,sec=sys >/tmp/mount.log 2>&1
[ "$(hash /mnt/v3/good.db)" = "$GOOD" ] && [ "$(hash /mnt/v3/putus.db)" = "$BIG" ]
check nfs3_remount_hashes $? "$(cat /tmp/mount.log)"
umount /mnt/v3
kill $MOUNTD_PID 2>/dev/null
killall rpcbind 2>/dev/null
sleep 1
timeout 20 mount -t nfs 127.0.0.1:/srv/v3 /mnt/v3 -o vers=3,proto=tcp,sec=sys,soft,timeo=10,retrans=1 >/tmp/mount.log 2>&1
MRC=$?
[ $MRC -ne 0 ] && ! grep -q ' /mnt/v3 ' /proc/mounts
check nfs3_mount_fails_without_rpcbind $? "mount_rc=$MRC $(cat /tmp/mount.log)"
rm -f /run/rpcbind.lock /run/rpcbind.sock
rpcbind -w >/tmp/rbD.log 2>&1
rpc.mountd --foreground >/tmp/mountd.log 2>&1 &
MOUNTD_PID=$!
sleep 1
exportfs -ra >/tmp/exportfs.log 2>&1
rpc.nfsd -u -t -N 4 -V 3 --host 127.0.0.1 --port 2049 4 >/tmp/nfsd.log 2>&1
timeout 30 mount -t nfs 127.0.0.1:/srv/v3 /mnt/v3 -o vers=3,hard,proto=tcp,sec=sys >/tmp/mount.log 2>&1
MRC=$?
[ $MRC = 0 ] && [ "$(hash /mnt/v3/good.db)" = "$GOOD" ]
check nfs3_mount_after_rpcbind_restart $? "mount_rc=$MRC $(cat /tmp/mount.log)"

echo "HL105 BEGIN"
CFG=$(grep CONFIG_NFS_DISABLE_UDP_SUPPORT "/boot/config-$(uname -r)")
echo "HL105 UDP-CFG $CFG"
if [ -z "$CFG" ]; then
  bad nfs105_udp_config_missing
elif [ "$CFG" = CONFIG_NFS_DISABLE_UDP_SUPPORT=y ]; then
  timeout 30 mount -t nfs 127.0.0.1:/srv/v3 /mnt/v3udp -o vers=3,proto=udp,soft,timeo=50,retrans=3 >/tmp/mnt105.log 2>&1
  URC=$?
  [ $URC = 32 ] && ! grep -q ' /mnt/v3udp ' /proc/mounts
  check nfs105_udp_kernel_disabled_boundary $? "rc=$URC cfg=$CFG $(cat /tmp/mnt105.log)"
else
  timeout 30 mount -t nfs 127.0.0.1:/srv/v3 /mnt/v3udp -o vers=3,hard,proto=udp,sec=sys >/tmp/mnt105.log 2>&1
  URC=$?
  WOK=1
  if [ $URC = 0 ]; then
    cp /tmp/good.bin /mnt/v3udp/udp105.db 2>/tmp/w105.err && [ "$(hash /mnt/v3udp/udp105.db)" = "$GOOD" ] && WOK=0
  fi
  umount /mnt/v3udp 2>/dev/null
  [ $URC = 0 ] && [ $WOK = 0 ]
  check nfs105_udp_client_mount_io $? "rc=$URC $(cat /tmp/mnt105.log) $(cat /tmp/w105.err 2>/dev/null)"
fi
mkdir -p /mnt/v3b
timeout 30 mount -t nfs 127.0.0.1:/srv/v3 /mnt/v3b -o vers=3,hard,proto=tcp,sec=sys >/tmp/mnt105.log 2>&1
check nfs105_second_mount $? "$(cat /tmp/mnt105.log)"
: > /mnt/v3/lock105.bin
command -v flock >/dev/null 2>&1
if [ $? = 0 ]; then
  timeout 150 flock -x /mnt/v3/lock105.bin -c 'touch /tmp/held105 && while [ ! -e /tmp/release105 ]; do sleep 1; done' >/tmp/holder105.log 2>&1 &
  HPID=$!
  i=0
  while [ ! -e /tmp/held105 ] && kill -0 "$HPID" 2>/dev/null && [ "$i" -lt 110 ]; do
    i=$((i+1))
    sleep 1
  done
  LRC=125
  if [ -e /tmp/held105 ] && kill -0 "$HPID" 2>/dev/null; then
    timeout 20 flock -n /mnt/v3b/lock105.bin -c true 2>/tmp/lock105.err
    LRC=$?
  fi
  [ "$LRC" = 1 ] && kill -0 "$HPID" 2>/dev/null
  check nfs105_nlm_conflict_second_mount $? "contender_rc=$LRC $(cat /tmp/lock105.err)"
  touch /tmp/release105
  wait "$HPID"
  HRC=$?
  [ "$HRC" = 0 ] && timeout 20 flock -n /mnt/v3b/lock105.bin -c true
  check nfs105_nlm_acquire_after_release $? "holder_rc=$HRC wait=$i $(cat /tmp/holder105.log)"
else
  bad nfs105_nlm_no_flock_binary "flock tidak ada di guest"
fi
umount /mnt/v3b 2>/dev/null
if [ -x /usr/sbin/krb5kdc ] && [ -x /usr/sbin/rpc.gssd ] && [ -x /usr/sbin/rpc.svcgssd ]; then
  echo "HL105 KRB5 binaries present, run tests/emu105/krb5_guest.sh scenario separately"
else
  echo "HL105 SKIP krb5 binaries absent in guest rootfs"
fi
grep -E ' /mnt/v3 ' /proc/mounts | sed 's/^/HL105 MOUNT /'
rpcinfo -p 127.0.0.1 2>&1 | sed 's/^/HL105 RPCINFO /'
echo "HL105 SUMMARY pass=$PASS fail=$FAIL uptime=$(cut -d' ' -f1 /proc/uptime)"
poweroff -f
"""

ETC = {
    "passwd": "root:x:0:0:root:/root:/bin/sh\nnobody:x:65534:65534:nobody:/nonexistent:/usr/sbin/nologin\nnasuser:x:1000:1000:nas:/home/nasuser:/bin/sh\nrpc:x:101:65534:rpc:/run/rpcbind:/usr/sbin/nologin\nstatd:x:102:65534:statd:/var/lib/nfs:/usr/sbin/nologin\n",
    "group": "root:x:0:\nnasuser:x:1000:\nnogroup:x:65534:\n",
    "hosts": "127.0.0.1 localhost hl102\n::1 localhost\n",
    "nsswitch.conf": "passwd: files\ngroup: files\nhosts: files dns\n",
    "resolv.conf": "",
    "hostname": "hl102\n",
    "exports": "/srv/v3 127.0.0.1(rw,sync,no_subtree_check,no_root_squash)\n/srv/v3ro 127.0.0.1(ro,sync,no_subtree_check,no_root_squash)\n/srv/v3squash 127.0.0.1(rw,sync,no_subtree_check,root_squash,anonuid=65534,anongid=65534)\n/srv/v3deny 192.0.2.10(rw,sync,no_subtree_check,no_root_squash)\n/srv/v3full 127.0.0.1(rw,sync,no_subtree_check,no_root_squash)\n",
}


def write(path, data, mode=0o644):
    os.makedirs(os.path.dirname(path), exist_ok=True)
    if isinstance(data, str):
        data = data.encode()
    open(path, "wb").write(data)
    os.chmod(path, mode)


def copy_file(src, dst):
    os.makedirs(os.path.dirname(dst), exist_ok=True)
    if not os.path.exists(dst):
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
    work = os.environ.get("HL105_WORK") or tempfile.mkdtemp(prefix="hl102-nfs3-")
    os.makedirs(work, exist_ok=True)
    try:
        extracted = work + "/extracted"
        if not os.path.exists(extracted + "/usr/sbin/rpc.nfsd"):
            os.makedirs(extracted, exist_ok=True)
            for deb in debs:
                subprocess.run(["dpkg-deb", "-x", deb, extracted], check=True)
        kernel = extracted + "/boot/vmlinuz-6.8.0-163-generic"
        fs = work + "/fs"
        if os.path.exists(fs):
            shutil.rmtree(fs)
        for d in ("bin", "proc", "sys", "dev", "tmp", "run", "HOME", "root", "modules", "mnt", "srv", "var/lib", "etc", "opt-stage"):
            os.makedirs(fs + "/" + d, exist_ok=True)
        copy_file(extracted + "/usr/bin/busybox", fs + "/bin/busybox")
        os.chmod(fs + "/bin/busybox", 0o755)
        config = kernel.replace("/vmlinuz-", "/config-")
        copy_file(config, fs + "/boot/" + os.path.basename(config))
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
        if os.path.exists(extracted + "/usr/bin/flock"):
            copy_file(extracted + "/usr/bin/flock", fs + "/usr/bin/flock")
            os.chmod(fs + "/usr/bin/flock", 0o755)
            bins.append(extracted + "/usr/bin/flock")
        os.makedirs(fs + "/sbin", exist_ok=True)
        for link, target in (("sbin/mount.nfs", "/usr/sbin/mount.nfs"), ("sbin/mount.nfs4", "/usr/sbin/mount.nfs")):
            if os.path.lexists(fs + "/" + link):
                os.remove(fs + "/" + link)
            os.symlink(target, fs + "/" + link)
        ldd_closure(fs, extracted, bins)
        for cand in ("/usr/lib/x86_64-linux-gnu/libnss_files.so.2", "/lib/x86_64-linux-gnu/libnss_files.so.2"):
            if os.path.exists(cand):
                copy_file(cand, fs + "/opt-stage/libnss_files.so.2")
                break
        for extra in ("/etc/netconfig", "/etc/services", "/etc/protocols", "/etc/rpc", "/etc/ld.so.cache"):
            if os.path.exists(extra):
                copy_file(extra, fs + extra)
        for rel, data in ETC.items():
            write(fs + "/etc/" + rel, data)
        for env, dst in (("HL_PANEL", "/panel"), ("HL_PANEL_TEST", "/paneltest")):
            src = os.environ.get(env, "")
            if src:
                copy_file(src, fs + dst)
                os.chmod(fs + dst, 0o755)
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
                print("FAIL qemu timeout")
                return 1
        wall = time.time() - start
        for line in r.stdout.splitlines():
            if "HL105" in line or "panic" in line.lower():
                print(line.strip())
        print(f"qemu-nfs3 wall={wall:.1f}s rc={r.returncode}")
        summary = [line for line in r.stdout.splitlines() if "HL105 SUMMARY" in line]
        required = ("panel_mount101", "panel_detach101", "panel_nfs36", "panel_publish_nfs3", "panel_detach_nfs3_midcopy", "panel_detach_nfs3_good_intact",
                    "nfs105_nlm_conflict_second_mount", "nfs105_nlm_acquire_after_release")
        passed = {line.split()[2] for line in r.stdout.splitlines() if line.startswith("HL105 PASS ") and len(line.split()) >= 3}
        missing = set(required) - passed
        if not passed.intersection({"nfs105_udp_kernel_disabled_boundary", "nfs105_udp_client_mount_io"}):
            missing.add("udp")
        if r.returncode or missing or not summary or " fail=0" not in summary[-1]:
            print("missing:", sorted(missing))
            print(r.stdout[-8000:])
            print("FAIL nfs3_kernel")
            return 1
        print("PASS nfs3_kernel")
        return 0
    finally:
        if not os.environ.get("HL105_WORK"):
            shutil.rmtree(work, ignore_errors=True)


if __name__ == "__main__":
    sys.exit(main())
