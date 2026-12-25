# Uji v102 jalur C · rootless Docker uid 1000 di guest QEMU (emulasi VM)

Bukti dari QEMU TCG tanpa `/dev/kvm` di VM sandbox, di bawah
`flock ~/workspace/.hl101-qemu.lock`, RAM guest 1536 MB, 2 vCPU,
guest selalu `poweroff -f`, proses QEMU terverifikasi mati
sesudah run. Guest kernel Ubuntu 6.8.0-163-generic + 37 modul
(bridge/veth/overlay/nf_nat/iptables/nft/xt_nat/nft_nat dan
dependensinya), busybox-static, dockerd/docker/containerd
29.1.3/2.2.1 dan runc 1.3.4 dari host, rootlesskit 1.1.1,
slirp4netns 1.2.1, fuse-overlayfs 1.13 + fuse3 dari deb Ubuntu.
Skrip berulang di `tests/emu102/`. Ini emulasi VM, bukan
perangkat fisik dan bukan ARM64.

## Rootfs lengkap dan akar panic v101

Guest disiapkan seperti mesin rootless sungguhan: user `hl`
uid/gid 1000, `/etc/passwd`/`group`/`subuid`/`subgid`
(`hl:100000:65536`), newuidmap/newgidmap setuid,
`/run/user/1000` mode 700 milik 1000, dbus session
`unix:path=/run/user/1000/bus`, percobaan systemd user session
(binary + unit user + `/run/systemd/system` + machine-id;
systemd user tidak bertahan hidup di guest busybox ini,
`alive=no`, runtime `bus,dbus-1,systemd` — dbus session adalah
pengganti setara yang terbukti dipakai), fuse-overlayfs +
fusermount3 (setuid dipasang guest root karena paket Ubuntu
memakai setcap postinst yang hilang di initrd), slirp4netns
dengan port-driver builtin rootlesskit, iptables/nft +
ekstensi xtables, delegasi cgroup2
`/sys/fs/cgroup/hl1000/session/init.scope` (subtree
`cpu memory pids` di hl1000 dan session, milik 1000; proses
tidak boleh di hl1000 sendiri sesudah subtree aktif —
`cgroup.procs: device or resource busy`, aturan
no-internal-process), `/etc/cdi` + `/var/run/cdi`,
`/etc/docker`, `/etc/fuse.conf`, ca-certificates, os-release,
docker-init, `ip_forward=1`, dan loop ext4 256 MB untuk
data-root alternatif.

Dengan rootfs itu dockerd rootless naik pada varian persis
v101 (`--rootless --live-restore --storage-driver=vfs
--iptables=false --ip6tables=false --bridge=none --exec-opt
native.cgroupdriver=cgroupfs`, slirp4netns builtin), termasuk
replikasi layout cgroup lama v101 (launch di `hl1000` +
`--pidns --cgroupns --evacuate-cgroup2=hl101.slice`).
Toggle diagnosis satu-satu (`HL102_DIAG=1`, 14 varian) semuanya
tetap naik: tanpa env dbus, tanpa proses dbus/bus, tanpa
binary dbus/systemd, tanpa `/etc/cdi`+`/var/run/cdi`, tanpa
machine-id, tanpa ip_forward, tanpa fuse-overlayfs+
fusermount3, tanpa fuse.conf+ca-certificates, tanpa ekstensi
xtables, tanpa `/run/systemd`, tanpa `/etc/docker`+unit
systemd+session.conf, tanpa loop ext4, tanpa direktori
systemd user, dan `/dev/fuse` mode 600. Jadi panic v101
(`NewDaemon` gagal sesudah `Creating a containerd client`,
panic nil di `Events.Close` dari `Shutdown`) tidak
tereproduksi dan tidak terisolasi ke satu berkas: akar persis
yang terbukti adalah rootfs guest minimal v101 secara
keseluruhan — kombinasi kelengkapan di atas membuat
inisialisasi yang sama lulus; tidak ada satu toggle tunggal
yang mengembalikan panic. Klaim akar tunggal (snapshotter,
dbus, cdi, cgroup, atau fusermount3 saja) terbukti salah oleh
toggle di atas. Varian `--feature containerd-snapshotter=false`
juga naik, tetapi tidak diperlukan.

Dua akar terpisah yang terisolasi persis selama jalur ini:

- Bridge rootless gagal `Couldn't load match 'addrtype'`
  karena ekstensi xtables `.so` tidak ada di rootfs; sesudah
  disalin, dockerd bridge naik. Container bridge kemudian
  gagal DNAT `Extension DNAT revision 0 not supported, missing
  kernel module` karena modul `xt_nat`/`nft_nat` belum
  dimuat; sesudah modul ditambah, port publish lulus.
- `--evacuate-cgroup2` rootlesskit 1.1.1 mewajibkan
  `--pidns`, dan pidns membunuh container saat dockerd
  (init pidns) mati, jadi live-restore mustahil dengan
  kombinasi itu. Jalur akhir tanpa pidns dan tanpa evacuate,
  cgroupns saja.

## Bukti rootless (run akhir, rc=0, 10 PASS 0 FAIL, wall QEMU 181,5 dtk)

- `dockerd-rootless variant=bridge version=29.1.3 pid=447`,
  epoch SO_PEERCRED `447 dockerd 4055 uid=1000 gid=1000`,
  `/proc/447/status` `Uid: 1000 1000 1000 1000`. Pidfile
  dockerd berisi pid di dalam namespace, jadi uid/pid host
  dibaca lewat epoch peer-cred, bukan pidfile.
- `docker info`: `driver=vfs live=true cgroup=none/2
  security=[name=seccomp,profile=builtin name=rootless
  name=cgroupns] root=/home/hl/docker`.
- Container bridge `hl102r` running pid host 762
  `Uid: 1000`, IP `172.17.0.2`, port
  `map[8080/tcp:[{0.0.0.0 18080} {:: 18080}]]`, heartbeat
  bind volume jalan. Container kedua `--network=none`
  running pid 1143.
- Port publish lewat slirp/rootlesskit builtin:
  `wget http://127.0.0.1:18080/` dari guest host membalas
  `hl102-ok pid=1`.
- Volume bernama `hl102vol`: container kedua membaca
  heartbeat yang sama dari volume (`vol-beat` start-ns sama).
- Exec `uid=0` di dalam container (root terpetakan ke uid
  host 1000), PTY `pty-ok uid=65534 /dev/pts/0`, statistik
  CLI cpu terbaca tetapi `mem=0B / 0B pids=0` karena cgroup
  driver `none` di rootless tanpa delegasi systemd penuh.
- Panel: socket rootless `/run/user/1000/docker.sock` dapat
  ditunjuk panel lewat `HL_DOCKER_SOCKET` yang sudah ada, dan
  epoch panel memakai SO_PEERCRED yang sama dengan probe di
  atas (pid host + comm `dockerd` + uid 1000 terbukti).
  Tidak ada bug panel socket rootless/epoch yang terbukti;
  tidak ada perubahan kode panel di jalur ini.

## Batas live-restore rootless (persis)

Container bertahan saat dockerd di-SIGTERM: heartbeat bridge
naik 11 ke 101 dan container none 10 ke 33 selama dockerd
mati, proses container tetap uid 1000. Dockerd baru naik
dengan epoch baru `1187 dockerd 10547 uid=1000`, tetapi
container tidak diadopsi: inspect bridge dan none sama-sama
`exited` dengan StartedAt lama, exec membalas `is not
running`, port publish putus (`Connection reset by peer`),
log dockerd baru `Removing stale sandbox ... isRestore=false`
dan `error locating sandbox id ... not found`, plus
`Failed to reserve existing port mapping ... conflict with
ID 1` pada restart supervisor. Tiga cara restart dicoba dan
semuanya batas yang sama: pidns+evacuate (container mati
bersama init pidns), rootlesskit baru (netns baru), dan
supervisor di dalam rootlesskit yang sama (netns sama,
exec-root persisten di `/home/hl/run/docker-exec`). Proses
container kadang tetap hidup sebagai yatim sesudahnya
(heartbeat lanjut walau inspect `exited`), jadi stop
eksternal sesudah restore gagal tidak bersih. Kesimpulan
persis: live-restore container rootless tidak terbukti dan
tidak diklaim; yang terbukti hanya container bertahan
melewati kematian dockerd, bukan adopsi kembali oleh dockerd
baru. Skrip mencatatnya `BOUND`, bukan lulus.

## Sisa

- Akar tunggal panic v101 tidak terisolasi (lihat toggle di
  atas); rootfs lengkap adalah perbaikan terbuktinya.
- systemd user session sungguhan (systemd sebagai PID 1
  guest, `systemctl --user`, delegasi cgroup systemd,
  cgroup driver systemd, statistik memori/pids) belum
  terbukti; dbus session adalah pengganti yang dipakai.
- Live-restore rootless seperti batas persis di atas.
- Storage overlay2/fuse-overlayfs sebagai driver utama,
  Compose vendor, dan limit cgroup container rootless belum
  dibuktikan jalur ini (driver terbukti vfs, snapshotter
  bawaan containerd aktif).
- Fisik/ARM64/Android tidak diklaim.
