# Emulasi eksternal v102

Resep vendor lewat panel di Docker guest QEMU, NFSv3/rpcbind, dan rootless Docker uid non-root. Hasil persis dan batasnya di docs/UJI-v102-jalur-a.md, docs/UJI-v102-jalur-b.md, dan docs/UJI-v102-jalur-c.md. Semua skrip QEMU memakai flock yang sama dan membersihkan prosesnya. Ini emulasi VM, bukan perangkat fisik.


Resep vendor katalog dipasang lewat API panel di guest QEMU TCG yang sama
dengan `tests/emu101/docker_guest.py` (kernel Ubuntu 6.8.0-163-generic,
dockerd 29.1.3 overlay2, iptables legacy). Hasil persis dan batasnya di
`docs/UJI-v102-jalur-a.md`. Ini emulasi VM, bukan perangkat fisik.

Guest memakai user-net NAT (`virtio-net-pci`, 10.0.2.15/24, gateway
10.0.2.2, DNS 10.0.2.3). Panel menarik image pin digest persis dari
registry di dalam guest; tidak ada `docker compose` manual untuk pasang,
stop/start, atau uninstall. Di sandbox ini egress langsung diblokir,
jadi skrip meneruskan proxy egress host ke dockerd guest: forwarder TCP
host mendengarkan di 127.0.0.1, guest menjangkaunya lewat gateway slirp
10.0.2.2, dan URL proxy (termasuk kredensialnya) hanya lewat cmdline
kernel saat boot, tidak ditulis ke disk guest, source, atau log. Env
proxy dihapus sebelum panel jalan agar tidak masuk ke container. Bundle
CA host disalin ke guest untuk TLS registry. Tanpa proxy di env host,
guest menarik langsung lewat NAT.

`docker save`/`docker load` dari cache host tidak dipakai sebagai jalur
utama: tar hasil save image pin kehilangan referensi digest saat load
(`Loaded image ID: sha256:...` tanpa RepoDigest), sehingga compose
tetap harus ke registry. Opsi `--images` tetap ada untuk memuat tar ke
guest, tetapi tidak membuktikan pemasangan resep pin.

```bash
python3 tests/emu102/vendor_guest.py --ids navidrome,vaultwarden \
  --ram 1024 --timeout 3600
python3 tests/emu102/vendor_guest.py --mode all25 --ram 1024
python3 tests/emu102/vendor_guest.py --mode reinstall --ids navidrome
```

Opsi: `--debs` direktori paket kernel/modul/busybox (bawaan
`~/workspace/.hl101-cache/debs`), `--disk-gb`, `--workdir` ruang kerja
besar, `--lock` flock QEMU (bawaan `~/workspace/.hl101-qemu.lock`),
`--keep` mempertahankan direktori kerja. Bila biner host tidak ada di
sistem, `HL_HOSTROOT` menunjuk root ekstraksi deb docker/containerd/
runc dan `HL_QEMU` biner/wrapper QEMU. Bila `web/dist` tidak ada, skrip
membuat stub `index.html` hanya selama build panel lalu menghapusnya;
API panel tidak bergantung pada aset itu.

Sejak v107, mode `all25` menjalankan `docker compose config -q` di guest
untuk 25 spesifikasi yang dihasilkan dari resep panel. Mode ini juga
memeriksa 25 resep katalog `ready`+`locked` dan validate
panel untuk semuanya, dengan lock file berisi nilai dummy untuk resep
yang memerlukan token/email/host eksternal. Mode batch membuktikan per
resep: install panel sampai job `ready`, container berjalan dan
terkelola panel, `docker compose config -q` di folder instalasi, fungsi
nyata aplikasi (HTTP/TCP, dan klien database di dalam container lewat
`docker exec` untuk resep database), stop/start lewat API panel,
uninstall lewat panel, dan residu folder/metadata/container nol. Mode
`reinstall` memasang, melepas, mematikan eth0 guest, lalu memasang lagi
dari image pin yang sudah ada di dockerd guest. Probe memeriksa penanda
boot `hl102.mode`, hasil fungsi aplikasi kedua kali pemasangan, status
eth0 sebelum dan sesudah pemasangan offline serta pemulihan eth0.


Mount kernel NFSv3 sungguhan di QEMU TCG guest: kernel Ubuntu
6.8.0-163-generic + modul sunrpc/grace/lockd/nfs/nfsv3/nfsd dari paket
`linux-modules-6.8.0-163-generic`, server `rpcbind` + `rpc.statd` +
`rpc.mountd` + `rpc.nfsd -u -t -N 4 -V 3` dan klien `mount -t nfs
vers=3` (TCP dan UDP) di guest yang sama lewat loopback. Ini bukan NAS
fisik dan bukan jaringan LAN. Hasil persis dan batasnya di
`docs/UJI-v102-jalur-b.md`.

Diagnosis rpcbind tiga tahap di guest yang sama: rootfs persis v101
(user `rpc`, tanpa `_rpc`, tanpa `libnss_files.so.2`) gagal hidup;
menambah user `_rpc` ke `/etc/passwd` saja membuatnya hidup;
menambah `libnss_files.so.2` juga tetap hidup. Jadi akar kegagalan
v101 adalah user `_rpc` yang absen, bukan `libnss_files`.

Paket .deb yang dibutuhkan di direktori cache: linux-image,
linux-modules, busybox-static, nfs-common, nfs-kernel-server, rpcbind,
plus dependensi yang tidak ada di host (libnfsidmap1,
libevent-core-2.1-7t64, keyutils). Pustaka lain diambil dari host
lewat ldd.

```bash
apt-get download linux-image-6.8.0-163-generic \
  linux-modules-6.8.0-163-generic busybox-static nfs-common \
  nfs-kernel-server rpcbind libnfsidmap1 libevent-core-2.1-7t64 \
  keyutils
mkdir -p web/dist && printf '<!doctype html>\n' > web/dist/index.html
CGO_ENABLED=0 go build -o /tmp/panel ./cmd/homelabs
CGO_ENABLED=0 go test -c -o /tmp/paneltest ./internal/httpapi
HL_PANEL=/tmp/panel HL_PANEL_TEST=/tmp/paneltest \
  python3 tests/emu102/nfs3_kernel_emu.py
```

`web/dist` stub hanya untuk build biner panel dari salinan tanpa aset
frontend; hapus sesudahnya bila salinan akan dipaketkan.

`HL102_DEBS` (atau `HL101_DEBS`) menunjuk daftar direktori .deb
dipisah `:` (bawaan `~/workspace/.hl101-cache/debs` dan
`~/workspace/.hl101-cache-b/debs`). `HL102_WORK` mempertahankan
direktori kerja (ekstrak .deb + rootfs + initrd) untuk jalan ulang
cepat. `HL102_RAM` mengatur RAM guest (bawaan 1024 MB),
`HL102_TIMEOUT` batas QEMU detik (bawaan 900). Skrip mengambil
`~/workspace/.hl101-qemu.lock` selama QEMU berjalan (flock yang sama
dengan jalur lain) dan membersihkan direktori kerjanya sendiri bila
`HL102_WORK` tidak diset. Tanpa `HL_PANEL`/`HL_PANEL_TEST`
pemeriksaan panel dilewati.

Tes panel di guest adalah `TestNASRealMount102` dan
`TestNASRealDetach102` di `internal/httpapi/nas102_test.go`; di host
keduanya skip kecuali `HL102_NAS_NFS3`/`HL102_DETACH_DIR` diset ke
mount nyata.


Rootless Docker uid 1000 di guest QEMU TCG: rootfs lengkap
(passwd/group/subuid/subgid, `/run/user/1000`, dbus session,
percobaan systemd user, fuse-overlayfs+fusermount3, slirp4netns
rootlesskit, iptables/nft + modul xt_nat/nft_nat, delegasi cgroup2
`hl1000/session/init.scope`, newuidmap setuid), container bridge,
port publish, volume, exec/PTY, dan batas live-restore rootless.
Hasil persis dan batasnya di `docs/UJI-v102-jalur-c.md`. Ini
emulasi VM, bukan perangkat fisik dan bukan ARM64.

```bash
mkdir -p /tmp/hl102-debs && cd /tmp/hl102-debs
apt-get download linux-image-6.8.0-163-generic \
  linux-modules-6.8.0-163-generic busybox-static \
  rootlesskit slirp4netns libslirp0 fuse-overlayfs fuse3 libfuse3-3
cd /path/ke/source
HL_DEBS=/tmp/hl102-debs HL_WORK=/path/ruang-kerja-besar \
  python3 tests/emu102/rootless_qemu.py rootless
HL102_DIAG=1 HL_DEBS=/tmp/hl102-debs \
  python3 tests/emu102/rootless_qemu.py rootless
```

Prasyarat host: `qemu-system-x86_64`, `dpkg-deb`, `zstd`,
`modinfo`, Go, dan biner host `dockerd`, `docker`, `containerd`,
`containerd-shim-runc-v2`, `docker-proxy`, `docker-init`, `runc`,
`newuidmap`, `newgidmap`, `ip`, `nsenter`, `dbus-daemon`,
`strace`, `systemd`, `mkfs.ext4`, `xtables-nft-multi`, `nft`
beserta pustakanya dan ekstensi xtables. Bila biner host ada di
root ekstraksi deb, tunjuk `HL_HOSTROOT=/path/hostroot`.
`HL_EXTRA_DEBS` menambah direktori deb kedua. QEMU berjalan di
bawah `flock` `HL_QEMU_LOCK` (bawaan
`~/workspace/.hl101-qemu.lock`), RAM guest bawaan 1536 MB
(`HL102_RAM`), 2 vCPU TCG, guest selalu `poweroff -f`.
`HL102_DIAG=1` menjalankan toggle diagnosis satu-satu
(dbus/cdi/machine-id/ip_forward/fuse/xtables/systemd-dir dan
lainnya) sebelum varian utama. Baris `BOUND` adalah batas yang
tercatat, bukan target lulus; fase gagal bila penanda wajibnya
hilang.

