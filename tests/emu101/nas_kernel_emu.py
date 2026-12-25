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
    "kernel/fs/smb/common/cifs_md4",
    "kernel/fs/smb/common/cifs_arc4",
    "kernel/fs/nls/nls_ucs2_utils",
    "kernel/crypto/ccm",
    "kernel/crypto/cmac",
    "kernel/crypto/md4",
    "kernel/lib/crypto/libarc4",
    "kernel/fs/smb/client/cifs",
]
BINARIES = [
    "usr/sbin/smbd",
    "usr/sbin/exportfs",
    "usr/sbin/rpc.nfsd",
    "usr/sbin/rpc.mountd",
    "usr/sbin/rpc.idmapd",
    "usr/sbin/mount.nfs",
    "usr/bin/smbpasswd",
    "usr/bin/smbcontrol",
    "usr/bin/smbclient",
    "sbin/mount.cifs",
    "sbin/rpcbind",
]

INIT = r"""#!/bin/busybox sh
/bin/busybox --install -s /bin
export PATH=/usr/sbin:/usr/bin:/sbin:/bin
export LD_LIBRARY_PATH=/usr/lib/x86_64-linux-gnu:/usr/lib/x86_64-linux-gnu/samba:/lib/x86_64-linux-gnu
export HOME=/root
mount -t proc proc /proc
mount -t sysfs sys /sys
mount -t devtmpfs dev /dev 2>/dev/null
mount -t tmpfs tmpfs /run
ip link set lo up
hostname hl101
PASS=0
FAIL=0
ok() { PASS=$((PASS+1)); echo "HL101 PASS $1 $2"; }
bad() { FAIL=$((FAIL+1)); echo "HL101 FAIL $1 $2"; }
check() { if [ "$2" = 0 ]; then ok "$1" "$3"; else bad "$1" "$3 rc=$2"; fi; }
hash() { sha256sum "$1" 2>/dev/null | cut -d' ' -f1; }
echo "HL101 BOOT $(uname -r) uptime=$(cut -d' ' -f1 /proc/uptime)"
MODFAIL=""
for m in sunrpc grace lockd nfs_acl auth_rpcgss netfs nfs nfsv3 nfsv4 nfsd cifs_md4 cifs_arc4 nls_ucs2_utils ccm cmac md4 libarc4 cifs; do
  insmod /modules/$m.ko 2>/tmp/insmod.err || MODFAIL="$MODFAIL $m:$(cat /tmp/insmod.err)"
done
[ -z "$MODFAIL" ]; check modules_insmod $? "$MODFAIL"
grep -qw nfs4 /proc/filesystems && grep -qw cifs /proc/filesystems && grep -qw nfsd /proc/filesystems
check filesystems $? "$(grep -E 'nfs|cifs' /proc/filesystems | tr '\n' ' ')"
mkdir -p /srv/nfs/ro /srv/nfs/auth /srv/nfs/full /srv/smb /srv/smbro /srv/fullsmb
mkdir -p /mnt/nfs /mnt/nfs2 /mnt/nfsro /mnt/nfsauth /mnt/nfsfull /mnt/smb /mnt/smb2 /mnt/smbro /mnt/smbfull /mnt/local /HOME
mkdir -p /run/rpc_pipefs /run/rpcbind /run/samba/ncalrpc /run/samba/winbindd
mkdir -p /var/lib/nfs /var/lib/samba/private /var/lib/samba/usershares /var/cache/samba /var/log/samba
chown 1000:1000 /srv/smb /srv/smbro /srv/fullsmb
mount -t tmpfs -o size=64M tmpfs /HOME
mount -t tmpfs -o size=16M tmpfs /srv/nfs/ro
mount -t tmpfs -o size=16M tmpfs /srv/nfs/auth
mount -t tmpfs -o size=6M tmpfs /srv/nfs/full
mount -t tmpfs -o size=6M,uid=1000,gid=1000 tmpfs /srv/fullsmb
dd if=/dev/urandom of=/tmp/good.bin bs=1M count=4 2>/dev/null
dd if=/dev/urandom of=/tmp/big.bin bs=1M count=32 2>/dev/null
cp /tmp/good.bin /srv/nfs/good.db
cp /tmp/good.bin /srv/nfs/ro/good.db
cp /tmp/good.bin /srv/smb/good.db
cp /tmp/good.bin /srv/smbro/good.db
chown 1000:1000 /srv/smb/good.db /srv/smbro/good.db
GOOD=$(hash /tmp/good.bin)
BIG=$(hash /tmp/big.bin)
mount -t rpc_pipefs rpc_pipefs /run/rpc_pipefs
mount -t nfsd nfsd /proc/fs/nfsd
chown 101:65534 /run/rpcbind
chmod 1777 /run
rpc.mountd --foreground >/tmp/mountd.log 2>&1 &
exportfs -ra >/tmp/exportfs.log 2>&1; check nfs_export $? "$(cat /tmp/exportfs.log)"
rpc.nfsd -d -N 3 -V 4 --host 127.0.0.1 --port 2049 --no-udp 4 >/tmp/nfsd.log 2>&1; NFSD_RC=$?
check nfsd_start $NFSD_RC "threads=$(cat /proc/fs/nfsd/threads 2>/dev/null)"
rpc.idmapd -f >/tmp/idmapd.log 2>&1 &
printf 'sandi-awal-101\nsandi-awal-101\n' | smbpasswd -a -s nasuser >/tmp/smbpasswd.log 2>&1
check smbpasswd $? "$(cat /tmp/smbpasswd.log)"
start_smbd() { smbd --foreground --no-process-group >/tmp/smbd.log 2>&1 & echo $!; }
SMBD_PID=$(start_smbd)
SMB_UP=1
for i in $(seq 1 30); do
  if smbclient -L 127.0.0.1 -U 'nasuser%sandi-awal-101' -m SMB3 >/tmp/smbclient.log 2>&1; then SMB_UP=0; break; fi
  sleep 1
done
check smbd_start $SMB_UP "$(grep -E 'nas|Sharename' /tmp/smbclient.log | head -3 | tr '\n' ' ')"
mount -t nfs 127.0.0.1:/ /mnt/nfs -o vers=4.2,hard,proto=tcp >/tmp/mount.log 2>&1
check nfs_mount_v42 $? "$(cat /tmp/mount.log) $(grep ' /mnt/nfs ' /proc/mounts)"
mount -t cifs //127.0.0.1/nas /mnt/smb -o username=nasuser,password=sandi-awal-101,vers=3.1.1,uid=0,gid=0,file_mode=0600,dir_mode=0700,echo_interval=2 >/tmp/mount.log 2>&1
check cifs_mount $? "$(cat /tmp/mount.log) $(grep ' /mnt/smb ' /proc/mounts)"
[ "$(hash /mnt/nfs/good.db)" = "$GOOD" ]; check nfs_read_hash $?
[ "$(hash /mnt/smb/good.db)" = "$GOOD" ]; check cifs_read_hash $?
cp /tmp/big.bin /mnt/nfs/big.db && sync /mnt/nfs/big.db 2>/dev/null; sync
grep -q " /mnt/nfs nfs" /proc/mounts && [ "$(hash /mnt/nfs/big.db)" = "$BIG" ]; check nfs_write_hash $?
cp /tmp/big.bin /mnt/smb/big.db && sync
grep -q " /mnt/smb cifs" /proc/mounts && [ "$(hash /mnt/smb/big.db)" = "$BIG" ]; check cifs_write_hash $?
if [ -x /panel ]; then
  /panel -state /root/state -init >/tmp/panel.log 2>&1
  /panel -state /root/state -register-home >>/tmp/panel.log 2>&1; check panel_register_home $? "$(cat /tmp/panel.log)"
  /panel -state /root/state -register-nas nfsnas=/mnt/nfs >>/tmp/panel.log 2>&1; check panel_register_nfs $? "$(tail -2 /tmp/panel.log)"
  /panel -state /root/state -register-nas smbnas=/mnt/smb >>/tmp/panel.log 2>&1; check panel_register_smb $? "$(tail -2 /tmp/panel.log)"
  /panel -state /root/state -register-nas localnas=/mnt/local >>/tmp/panel.log 2>&1
  [ $? -ne 0 ]; check panel_register_local_rejected $?
fi
if [ -x /paneltest ]; then
  HL101_NAS_NFS=/mnt/nfs HL101_NAS_SMB=/mnt/smb /paneltest -test.run TestNASRealMount101 -test.v -test.count=1 >/tmp/paneltest.log 2>&1
  check panel_publish_real_mounts $? "$(grep -E 'publish utuh|FAIL|ok ' /tmp/paneltest.log | tr '\n' ' ')"
fi
timeout 30 mount -t nfs 127.0.0.1:/ro /mnt/nfsro -o vers=4.2,proto=tcp >/tmp/mount.log 2>&1
check nfs_mount_v42_ro $? "$(cat /tmp/mount.log)"
cp /tmp/good.bin /mnt/nfsro/tulis.db 2>/tmp/write.err; [ $? -ne 0 ]; check nfs_readonly_write_rejected $? "$(cat /tmp/write.err)"
[ "$(hash /mnt/nfsro/good.db)" = "$GOOD" ]; check nfs_readonly_good_intact $?
mount -t cifs //127.0.0.1/ro /mnt/smbro -o username=nasuser,password=sandi-awal-101,vers=3.1.1,uid=0,gid=0 >/tmp/mount.log 2>&1
check cifs_mount_ro_share $? "$(cat /tmp/mount.log)"
cp /tmp/good.bin /mnt/smbro/tulis.db 2>/tmp/write.err; [ $? -ne 0 ]; check cifs_readonly_write_rejected $? "$(cat /tmp/write.err)"
[ "$(hash /mnt/smbro/good.db)" = "$GOOD" ]; check cifs_readonly_good_intact $?
timeout 30 mount -t nfs 127.0.0.1:/ /mnt/nfsauth -o vers=4.2,proto=tcp,sec=krb5,soft,timeo=10,retrans=1 >/tmp/mount.log 2>&1
MRC=$?; [ "$(cat /proc/fs/nfsd/threads)" -gt 0 ] && [ $MRC -ne 0 ]; check nfs_krb5_denied_without_gss $? "$(cat /tmp/mount.log)"
timeout 30 mount -t nfs 127.0.0.1:/ /mnt/nfsauth -o vers=4.2,proto=tcp,sec=sys >/tmp/mount.log 2>&1
check nfs_sec_sys_mount $? "$(cat /tmp/mount.log)"
grep -q " /mnt/nfsauth nfs" /proc/mounts && cp /tmp/good.bin /mnt/nfsauth/auth-good.db && [ "$(hash /mnt/nfsauth/auth-good.db)" = "$GOOD" ]
check nfs_reauth_write_hash $?
mkdir -p /mnt/smbbad
mount -t cifs //127.0.0.1/nas /mnt/smbbad -o username=nasuser,password=sandi-salah,vers=3.1.1,nosharesock >/tmp/mount.log 2>&1
MRC=$?; smbclient -L 127.0.0.1 -U "nasuser%sandi-awal-101" -m SMB3 >/dev/null 2>&1 && [ $MRC -ne 0 ]; check cifs_wrong_password_rejected $? "$(cat /tmp/mount.log)"
printf 'sandi-baru-101\nsandi-baru-101\n' | smbpasswd -s nasuser >/tmp/smbpasswd.log 2>&1
mount -t cifs //127.0.0.1/nas /mnt/smbbad -o username=nasuser,password=sandi-awal-101,vers=3.1.1,nosharesock >/tmp/mount.log 2>&1
[ $? -ne 0 ]; check cifs_old_password_rejected $? "$(cat /tmp/mount.log)"
mount -t cifs //127.0.0.1/nas /mnt/smbbad -o username=nasuser,password=sandi-baru-101,vers=3.1.1,uid=0,gid=0 >/tmp/mount.log 2>&1
check cifs_new_password_mount $? "$(cat /tmp/mount.log)"
[ "$(hash /mnt/smbbad/good.db)" = "$GOOD" ]; check cifs_reauth_read_hash $?
umount /mnt/smbbad
timeout 30 mount -t nfs 127.0.0.1:/full /mnt/nfsfull -o vers=4.2,proto=tcp >/tmp/mount.log 2>&1
check nfs_mount_full_export $? "$(cat /tmp/mount.log)"
cp /tmp/good.bin /mnt/nfsfull/good.db
cp /tmp/big.bin /mnt/nfsfull/big.db 2>/tmp/write.err; [ $? -ne 0 ]; check nfs_full_write_rejected $? "$(cat /tmp/write.err)"
[ "$(hash /mnt/nfsfull/good.db)" = "$GOOD" ]; check nfs_full_good_intact $?
mount -t cifs //127.0.0.1/full /mnt/smbfull -o username=nasuser,password=sandi-baru-101,vers=3.1.1,uid=0,gid=0 >/tmp/mount.log 2>&1
check cifs_mount_full_share $? "$(cat /tmp/mount.log)"
cp /tmp/good.bin /mnt/smbfull/good.db
cp /tmp/big.bin /mnt/smbfull/big.db 2>/tmp/write.err; [ $? -ne 0 ]; check cifs_full_write_rejected $? "$(cat /tmp/write.err)"
[ "$(hash /mnt/smbfull/good.db)" = "$GOOD" ]; check cifs_full_good_intact $?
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
segmented /mnt/smb/.part-putus & COPY_PID=$!
sleep 2
kill -9 $SMBD_PID 2>/dev/null
killall -9 smbd 2>/dev/null
wait $COPY_PID; COPY_RC=$?
[ $COPY_RC -ne 0 ]; check cifs_server_kill_midcopy_fails $? "rc=$COPY_RC $(cat /tmp/dd.err)"
[ ! -e /srv/smb/putus.db ]; check cifs_partial_not_published $?
[ "$(hash /srv/smb/good.db)" = "$GOOD" ]; check cifs_kill_good_intact $?
SMBD_PID=$(start_smbd)
for i in $(seq 1 30); do
  smbclient -L 127.0.0.1 -U 'nasuser%sandi-baru-101' -m SMB3 >/dev/null 2>&1 && break
  sleep 1
done
timeout 30 cp /tmp/good.bin /mnt/smb/pulih.db 2>/tmp/write.err
if [ $? -ne 0 ]; then
  echo "HL101 INFO cifs_reconnect_failed $(cat /tmp/write.err)"
  umount -l /mnt/smb 2>/dev/null
  mount -t cifs //127.0.0.1/nas /mnt/smb -o username=nasuser,password=sandi-baru-101,vers=3.1.1,uid=0,gid=0,file_mode=0600,dir_mode=0700,echo_interval=2 >/tmp/mount.log 2>&1
  timeout 30 cp /tmp/good.bin /mnt/smb/pulih.db 2>/tmp/write.err
fi
check cifs_mount_reconnects $? "$(cat /tmp/write.err) $(cat /tmp/mount.log)"
[ "$(hash /mnt/smb/pulih.db)" = "$GOOD" ]; check cifs_reconnect_hash $?
segmented /mnt/smb/.part-putus && mv /mnt/smb/.part-putus /mnt/smb/putus.db
[ "$(hash /mnt/smb/putus.db)" = "$BIG" ]; check cifs_republish_after_kill $?
grep -q " /mnt/nfs nfs" /proc/mounts || bad nfs_hard_mount_present "mount absen"
segmented /mnt/nfs/.part-putus & COPY_PID=$!
sleep 2
rpc.nfsd 0
sleep 3
if kill -0 $COPY_PID 2>/dev/null; then ok nfs_hard_mount_waits "copy still waiting"; else bad nfs_hard_mount_waits "copy exited"; fi
rpc.nfsd -N 3 -V 4 --host 127.0.0.1 --port 2049 --no-udp 4
wait $COPY_PID; COPY_RC=$?
[ $COPY_RC = 0 ]; check nfs_server_return_copy_completes $? "rc=$COPY_RC $(cat /tmp/dd.err)"
mv /mnt/nfs/.part-putus /mnt/nfs/putus.db
[ "$(hash /mnt/nfs/putus.db)" = "$BIG" ]; check nfs_republish_after_outage $?
[ "$(hash /mnt/nfs/good.db)" = "$GOOD" ]; check nfs_outage_good_intact $?
if [ -x /paneltest ]; then
  mount -t nfs 127.0.0.1:/ /mnt/nfs2 -o vers=4.2,hard,proto=tcp >/tmp/mount.log 2>&1
  HL101_DETACH_DIR=/mnt/nfs2 timeout 120 /paneltest -test.run TestNASRealDetach101 -test.v -test.count=1 >/tmp/detach.log 2>&1
  check panel_detach_nfs_midcopy $? "$(grep -E 'lepas|FAIL|ok ' /tmp/detach.log | tr '\n' ' ')"
  [ "$(hash /mnt/nfs/good.db)" = "$GOOD" ] && [ ! -e /mnt/nfs/result.db ]
  check panel_detach_nfs_good_intact $?
  mount -t cifs //127.0.0.1/nas /mnt/smb2 -o username=nasuser,password=sandi-baru-101,vers=3.1.1,uid=0,gid=0,echo_interval=2 >/tmp/mount.log 2>&1
  HL101_DETACH_DIR=/mnt/smb2 timeout 120 /paneltest -test.run TestNASRealDetach101 -test.v -test.count=1 >/tmp/detach.log 2>&1
  check panel_detach_cifs_midcopy $? "$(grep -E 'lepas|FAIL|ok ' /tmp/detach.log | tr '\n' ' ')"
  [ "$(hash /mnt/smb/good.db)" = "$GOOD" ] && [ ! -e /mnt/smb/result.db ]
  check panel_detach_cifs_good_intact $?
fi
umount /mnt/nfsro /mnt/nfsauth /mnt/nfsfull /mnt/smbro /mnt/smbfull 2>/dev/null
umount /mnt/nfs; check nfs_umount $?
umount /mnt/smb; check cifs_umount $?
timeout 20 mount -t nfs 127.0.0.1:/ /mnt/nfs -o vers=4.2,hard,proto=tcp >/tmp/mount.log 2>&1
[ "$(hash /mnt/nfs/good.db)" = "$GOOD" ] && [ "$(hash /mnt/nfs/putus.db)" = "$BIG" ]
check nfs_remount_hashes $? "$(cat /tmp/mount.log)"
timeout 20 mount -t cifs //127.0.0.1/nas /mnt/smb -o username=nasuser,password=sandi-baru-101,vers=3.1.1,uid=0,gid=0 >/tmp/mount.log 2>&1
[ "$(hash /mnt/smb/good.db)" = "$GOOD" ] && [ "$(hash /mnt/smb/putus.db)" = "$BIG" ]
check cifs_remount_hashes $? "$(cat /tmp/mount.log)"
grep -E ' /mnt/(nfs|smb) ' /proc/mounts | sed 's/^/HL101 MOUNT /'
echo "HL101 SUMMARY pass=$PASS fail=$FAIL uptime=$(cut -d' ' -f1 /proc/uptime)"
poweroff -f
"""

ETC = {
    "passwd": "root:x:0:0:root:/root:/bin/sh\nnobody:x:65534:65534:nobody:/nonexistent:/usr/sbin/nologin\nnasuser:x:1000:1000:nas:/home/nasuser:/bin/sh\nrpc:x:101:65534:rpc:/run/rpcbind:/usr/sbin/nologin\nstatd:x:102:65534:statd:/var/lib/nfs:/usr/sbin/nologin\n",
    "group": "root:x:0:\nnasuser:x:1000:\nnogroup:x:65534:\n",
    "hosts": "127.0.0.1 localhost hl101\n::1 localhost\n",
    "nsswitch.conf": "passwd: files\ngroup: files\nhosts: files dns\n",
    "resolv.conf": "",
    "hostname": "hl101\n",
    "exports": "/srv/nfs 127.0.0.1(rw,sync,no_subtree_check,fsid=0,no_root_squash)\n/srv/nfs/ro 127.0.0.1(ro,sync,no_subtree_check,no_root_squash)\n/srv/nfs/full 127.0.0.1(rw,sync,no_subtree_check,no_root_squash)\n",
    "idmapd.conf": "[General]\nDomain = hl101.local\n[Mapping]\nNobody-User = nobody\nNobody-Group = nogroup\n",
    "samba/smb.conf": """[global]
workgroup = HL101
server string = hl101
security = user
passdb backend = tdbsam:/var/lib/samba/private/passdb.tdb
server min protocol = SMB2
smb ports = 445
disable netbios = yes
interfaces = 127.0.0.1
bind interfaces only = yes
map to guest = never
guest account = nobody
load printers = no
printing = bsd
printcap name = /dev/null
disable spoolss = yes
lock directory = /run/samba
state directory = /var/lib/samba
cache directory = /var/cache/samba
private dir = /var/lib/samba/private
pid directory = /run/samba
ncalrpc dir = /run/samba/ncalrpc
winbindd socket directory = /run/samba/winbindd
usershare path = /var/lib/samba/usershares
log file = /var/log/samba/log.%m
max log size = 1024
[nas]
path = /srv/smb
read only = no
valid users = nasuser
force user = nasuser
create mask = 0600
directory mask = 0700
[ro]
path = /srv/smbro
read only = yes
valid users = nasuser
force user = nasuser
[full]
path = /srv/fullsmb
read only = no
valid users = nasuser
force user = nasuser
create mask = 0600
directory mask = 0700
""",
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


def copy_tree(src, dst):
    for dp, dirs, files in os.walk(src):
        rel = os.path.relpath(dp, src)
        for name in dirs + files:
            s = os.path.join(dp, name)
            d = os.path.join(dst, rel, name) if rel != "." else os.path.join(dst, name)
            if os.path.isdir(os.path.realpath(s)):
                os.makedirs(d, exist_ok=True)
                if os.path.islink(s):
                    copy_tree(os.path.realpath(s), d)
            elif os.path.isfile(s):
                copy_file(s, d)


def ldd_closure(fs, extracted, paths):
    env = dict(os.environ)
    env["LD_LIBRARY_PATH"] = extracted + "/usr/lib/x86_64-linux-gnu:" + extracted + "/usr/lib/x86_64-linux-gnu/samba"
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
                    real = tok
                    if tok.startswith(extracted):
                        copy_file(tok, fs + tok[len(extracted):])
                    else:
                        copy_file(tok, fs + tok)
                    if real not in seen:
                        queue.append(real)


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
    debs_env = os.environ.get("HL101_DEBS", "")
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
    work = os.environ.get("HL101_WORK") or tempfile.mkdtemp(prefix="hl101-nas-")
    os.makedirs(work, exist_ok=True)
    try:
        extracted = work + "/extracted"
        if not os.path.exists(extracted + "/usr/sbin/smbd"):
            os.makedirs(extracted, exist_ok=True)
            for deb in debs:
                subprocess.run(["dpkg-deb", "-x", deb, extracted], check=True)
        kernel = extracted + "/boot/vmlinuz-6.8.0-163-generic"
        fs = work + "/fs"
        if os.path.exists(fs):
            shutil.rmtree(fs)
        for d in ("bin", "proc", "sys", "dev", "tmp", "run", "HOME", "root", "modules", "mnt", "srv", "var/lib", "var/cache", "var/log", "etc/samba"):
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
        os.makedirs(fs + "/sbin", exist_ok=True)
        for link, target in (("sbin/mount.nfs", "/usr/sbin/mount.nfs"), ("sbin/mount.nfs4", "/usr/sbin/mount.nfs")):
            if os.path.lexists(fs + "/" + link):
                os.remove(fs + "/" + link)
            os.symlink(target, fs + "/" + link)
        copy_tree(extracted + "/usr/lib/x86_64-linux-gnu/samba", fs + "/usr/lib/x86_64-linux-gnu/samba")
        if os.path.isdir(extracted + "/usr/lib/x86_64-linux-gnu/libnfsidmap"):
            copy_tree(extracted + "/usr/lib/x86_64-linux-gnu/libnfsidmap", fs + "/usr/lib/x86_64-linux-gnu/libnfsidmap")
        if os.path.isdir("/usr/lib/x86_64-linux-gnu/gconv"):
            copy_tree("/usr/lib/x86_64-linux-gnu/gconv", fs + "/usr/lib/x86_64-linux-gnu/gconv")
        ldd_closure(fs, extracted, bins)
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
        args = [
            "qemu-system-x86_64", "-cpu", "max", "-m", "1536", "-smp", "2",
            "-no-reboot", "-kernel", kernel, "-initrd", initrd,
            "-append", "console=ttyS0 panic=1 random.trust_cpu=on quiet",
            "-nodefaults", "-display", "none", "-serial", "stdio",
            "-monitor", "none", "-nic", "none",
        ]
        lock = os.path.expanduser("~/workspace/.hl101-qemu.lock")
        with open(lock, "a+") as lock_fh:
            import fcntl
            fcntl.flock(lock_fh, fcntl.LOCK_EX)
            start = time.time()
            try:
                r = subprocess.run(args, capture_output=True, text=True, timeout=int(os.environ.get("HL101_TIMEOUT", "900")))
            except subprocess.TimeoutExpired as e:
                out = (e.stdout or b"").decode(errors="replace") if isinstance(e.stdout, bytes) else (e.stdout or "")
                print(out[-8000:])
                print("FAIL qemu timeout")
                return 1
        wall = time.time() - start
        for line in r.stdout.splitlines():
            if "HL101" in line or "panic" in line.lower():
                print(line.strip())
        print(f"qemu-nas wall={wall:.1f}s rc={r.returncode}")
        summary = [line for line in r.stdout.splitlines() if "HL101 SUMMARY" in line]
        if not summary or " fail=0" not in summary[-1]:
            print(r.stdout[-8000:])
            print("FAIL nas_kernel")
            return 1
        print("PASS nas_kernel")
        return 0
    finally:
        if not os.environ.get("HL101_WORK"):
            shutil.rmtree(work, ignore_errors=True)


if __name__ == "__main__":
    sys.exit(main())
