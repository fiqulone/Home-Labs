# Emulasi eksternal v101

Docker+Compose guest, mount kernel NFS/SMB, dan live-restore dockerd di QEMU TCG. Hasil persis dan batasnya di docs/UJI-v101-jalur-a.md, docs/UJI-v101-jalur-b.md, dan docs/UJI-v101-jalur-c.md. Semua skrip mengambil flock QEMU yang sama dan membersihkan prosesnya. Ini emulasi VM, bukan perangkat fisik.

## Jalur A · Docker guest


Docker Engine dan Compose sungguhan di guest QEMU TCG (kernel Ubuntu
6.8.0-163-generic + modul bridge/veth/overlay/nf_nat dari paket distro),
bukan perangkat fisik. Hasil persis dan batasnya di
`docs/UJI-v101-jalur-a.md`.

Prasyarat host: `qemu-system-x86_64`, `dpkg-deb`, `depmod`, `unzstd`,
`mkfs.ext4`, dockerd/docker/containerd/runc/iptables-legacy host, dan paket
`linux-image-6.8.0-163-generic`, `linux-modules-6.8.0-163-generic`,
`busybox-static` di direktori deb. Image container dibangun lokal dari
busybox (docker import), tanpa pull.

```bash
mkdir -p /tmp/hl101-debs && cd /tmp/hl101-debs
apt-get download linux-image-6.8.0-163-generic \
  linux-modules-6.8.0-163-generic busybox-static
cd /path/ke/source
python3 tests/emu101/docker_guest.py --debs /tmp/hl101-debs
```

Opsi: `--panel /path/panel` memakai biner panel siap (tanpa itu skrip
membangun panel dari source bila Go ditemukan, `--no-panel` melewatinya),
`--ram MB` (bawaan 1024), `--timeout detik` per boot (bawaan 900),
`--boots 1` melewati boot verifikasi reboot, `--workdir DIR` untuk ruang
kerja besar bila `/tmp` kecil, `--lock FILE` untuk flock QEMU
(bawaan `~/workspace/.hl101-qemu.lock`).

Dua boot memakai disk ext4 virtio yang sama: boot pertama membuktikan
modul, bridge/veth/overlay, dockerd, container tunggal, Compose dua
layanan (DNS service, port mapping, healthcheck, exec, limit cgroup),
restart policy, restart dockerd, dan panel; boot kedua membuktikan
container `unless-stopped` dan volume kembali sesudah reboot guest.

## Jalur B · Mount kernel NFS/SMB


Mount kernel NFS/SMB sungguhan di QEMU TCG guest: kernel Ubuntu
6.8.0-163-generic + modul nfs/nfsv3/nfsv4/nfsd/cifs dari paket
`linux-modules-6.8.0-163-generic`, server `rpc.nfsd`/`rpc.mountd` dan
`smbd` di guest yang sama lewat loopback, klien `mount -t nfs` dan
`mount -t cifs` kernel. Ini bukan NAS fisik dan bukan jaringan LAN.

Paket .deb yang dibutuhkan di direktori cache: linux-image,
linux-modules, busybox-static, nfs-common, nfs-kernel-server,
cifs-utils, samba, samba-common, samba-common-bin, samba-libs,
smbclient, plus dependensi yang tidak ada di host (libldb2, libtdb1,
libtevent0t64, libtalloc2, libwbclient0, libnfsidmap1,
libevent-core-2.1-7t64, rpcbind, keyutils, libcups2t64,
libdevmapper1.02.1). Pustaka lain diambil dari host lewat ldd.

```bash
apt-get download linux-image-6.8.0-163-generic \
  linux-modules-6.8.0-163-generic busybox-static nfs-common \
  nfs-kernel-server cifs-utils samba samba-common samba-common-bin \
  samba-libs smbclient libldb2 libtdb1 libtevent0t64 libtalloc2 \
  libwbclient0 libnfsidmap1 libevent-core-2.1-7t64 rpcbind keyutils \
  libcups2t64 libdevmapper1.02.1
CGO_ENABLED=0 go build -o /tmp/panel ./cmd/homelabs
CGO_ENABLED=0 go test -c -o /tmp/paneltest ./internal/httpapi
HL_PANEL=/tmp/panel HL_PANEL_TEST=/tmp/paneltest \
  python3 tests/emu101/nas_kernel_emu.py
```

`HL101_DEBS` menunjuk daftar direktori .deb dipisah `:` (bawaan
`~/workspace/.hl101-cache/debs` dan `~/workspace/.hl101-cache-b/debs`).
`HL101_WORK` mempertahankan direktori kerja (ekstrak .deb + rootfs +
initrd) untuk jalan ulang cepat. Skrip mengambil
`~/workspace/.hl101-qemu.lock` selama QEMU berjalan dan membersihkan
direktori kerjanya sendiri bila `HL101_WORK` tidak diset. Tanpa
`HL_PANEL`/`HL_PANEL_TEST` pemeriksaan panel dilewati.

Tes panel di guest adalah `TestNASRealMount101` dan
`TestNASRealDetach101` di `internal/httpapi/nas101_test.go`; di host
keduanya skip kecuali `HL101_NAS_NFS`/`HL101_NAS_SMB`/`HL101_DETACH_DIR`
diset ke mount nyata.

## Jalur C · Live-restore dan rootless


Bukti QEMU TCG guest kernel Ubuntu 6.8.0-163-generic: dockerd
`--live-restore` membuat containernya sendiri (overlay2, bridge,
exec/PTY, statistik Engine, stop eksternal), dan percobaan rootless
uid 1000 dengan rootlesskit+slirp4netns. Hasil persis dan batasnya di
`docs/UJI-v101-jalur-c.md`. Ini emulasi VM, bukan perangkat fisik.

```bash
apt-get download linux-image-6.8.0-163-generic \
  linux-modules-6.8.0-163-generic busybox-static \
  rootlesskit slirp4netns libslirp0 fuse-overlayfs
HL_DEBS=/path/debs HL_EXTRA_DEBS=/path/debs-lain \
HL_WORK=/path/ruang-kerja-besar HL_GO=/path/go \
  python3 tests/emu101/live_restore_qemu.py all
python3 tests/emu101/live_restore_qemu.py rootful
python3 tests/emu101/live_restore_qemu.py rootless
```

Prasyarat host: `qemu-system-x86_64`, `dpkg-deb`, `zstd`, `modinfo`,
Go, dan biner host `dockerd`, `docker`, `containerd`,
`containerd-shim-runc-v2`, `docker-proxy`, `runc`, `newuidmap`,
`newgidmap`, `ip`, `nsenter` beserta pustakanya. Bila biner host ada
di root ekstraksi deb, tunjuk `HL_HOSTROOT=/path/hostroot` (QEMU,
modul QEMU, dan pustaka diambil dari sana). RootlessKit tarball resmi
di luar deb dapat ditunjuk `HL_ROOTLESSKIT_TAR=/path/rootlesskit-x86_64.tar.gz`.
`HL_DEBS` bawaan `~/workspace/.hl101-cache/debs`; semua
`linux-modules-*.deb` di sana dibaca untuk modul guest. QEMU berjalan
di bawah `flock` `HL_QEMU_LOCK` (bawaan
`~/workspace/.hl101-qemu.lock`) dan proses guest selalu diakhiri
`poweroff -f`. `HL101_RAM`, `HL101_SMP`, dan `HL101_TIMEOUT`
mengatur guest. Baris `BOUND` adalah batas yang tercatat, bukan
target lulus; fase yang diminta gagal bila penanda wajibnya hilang.
Fase rootless saat ini gagal di guest minimal ini persis seperti
tercatat di dokumen uji; fase rootful adalah bukti lulusnya.
