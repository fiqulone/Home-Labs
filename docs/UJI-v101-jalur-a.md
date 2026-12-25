# Uji v101 jalur A · Docker guest QEMU sungguhan (emulasi VM)

Bukti dari VM sandbox tanpa `/dev/kvm` (QEMU TCG, flock
`~/workspace/.hl101-qemu.lock`, RAM guest 1024 MB, 2 vCPU). Ini bukan
perangkat fisik dan bukan Armbian. Skrip berulang:
`tests/emu101/docker_guest.py` (lihat `tests/emu101/README.md`).

## Susunan guest

- Kernel Ubuntu 6.8.0-163-generic dari paket `linux-image-6.8.0-163-generic`
  dan 30 modul dari `linux-modules-6.8.0-163-generic` (bridge, veth,
  overlay, br_netfilter, nf_nat, nf_conntrack, ip_tables, iptable_filter,
  iptable_nat, iptable_mangle, iptable_raw, xt_conntrack, xt_addrtype,
  xt_MASQUERADE, xt_tcpudp, xt_comment, xt_mark, xt_REDIRECT, xt_CT,
  xt_nat, ipt_REJECT, nf_conntrack_netlink, dan dependensinya; nama
  `xt_REJECT` tidak ada di paket, penggantinya `ipt_REJECT` termuat).
  `virtio_blk`, `virtio_pci`, dan `ext4` builtin kernel.
- Initramfs kecil (1.173.798 byte, busybox-static 1.36.1) me-mount disk
  ext4 virtio 2 GB lalu `switch_root`; rootfs di disk berisi busybox,
  modul, dockerd/docker 29.1.3, containerd 2.2.1, runc, docker-proxy,
  docker-init, plugin Compose, iptables legacy 1.8.10, iproute2, dan
  pustaka host-nya. Rootfs ramfs initramfs murni gagal
  `pivot_root .: invalid argument` saat container start, karena itu
  rootfs pindah ke disk.
- containerd dijalankan terpisah sebelum dockerd
  (`dockerd --containerd=/run/containerd/containerd.sock`) karena
  containerd terkelola dockerd pernah timeout 15 detik di bawah beban
  host bersama. Belum lewat systemd di guest.
- Image container dibangun lokal tanpa pull: rootfs busybox diimpor
  `docker import` menjadi `hl101/busybox:latest` 2,12 MB (httpd di 8080).

## Bukti lulus (satu run penuh, dua boot disk yang sama)

Boot pertama wall 149,2 detik, boot verifikasi 53,9 detik,
`PASS docker_guest`:

- 30/30 modul termuat `failed=[]`; bridge dan veth dibuat+dihapus lewat
  iproute2 (`ip utility, iproute2-6.1.0`); overlay mount manual terbaca.
- `HL101-DOCKERD server=29.1.3 driver=overlay2 cgroup=2`,
  `iptables v1.8.10 (legacy)`. Tabel raw dan target DNAT butuh modul
  `iptable_raw` dan `xt_nat`; tanpa keduanya endpoint bridge dan port
  mapping gagal persis di iptables.
- Container tunggal `--memory=64m --cpus=0.5 -p 18081:8080` membalas
  `hl101-web-ok` lewat port mapping; exec membaca
  `/sys/fs/cgroup/memory.max=67108864`, HostConfig `67108864 500000000`.
- Compose dua layanan (`web` + `client`, `depends_on` healthy):
  healthcheck wget mencapai `healthy`; exec di client `nslookup web`
  membalas `172.18.0.2` dari DNS tertanam 127.0.0.11 dan
  `wget http://web:8080/` membalas `hl101-web-ok`; port mapping
  `8080/tcp -> 0.0.0.0:18080` membalas dari guest; limit Compose
  `mem_limit: 64m` + `cpus: 0.5` terbaca sama di cgroup container.
- Restart persistence: proses web dibunuh dari host guest
  (`kill -9` PID container; `docker kill` dan SIGKILL ke PID 1 dari dalam
  container tidak memicu restart policy `unless-stopped`), container
  hidup lagi `restartcount=1`, sehat lagi, marker volume
  `hl101-marker-42` utuh. Dockerd dihentikan dan dijalankan lagi:
  kedua container kembali, port dan marker tetap membalas.
- Panel Home Labs v100 dari source salinan ini: `-version`, `-init`,
  HTTP 127.0.0.1:8787 membalas 389 byte di guest yang sama dengan Docker.
- Boot kedua (reboot guest, disk sama): dockerd melihat
  `containers=2 images=1`, kedua container `unless-stopped` jalan lagi
  sendiri, sehat, port mapping dan marker volume tetap
  `hl101-web-ok` / `hl101-marker-42`.

## Batas dan sisa

- Bukan fisik: TCG x86_64, bukan ARM64/Armbian, tanpa systemd guest,
  containerd manual, iptables legacy saja (tanpa nft/ip6tables di guest),
  swap limit tidak didukung kernel guest (`No swap limit support`).
- Image busybox representatif, bukan resep vendor katalog; panel baru
  dibuktikan hidup berdampingan dengan Docker, belum deploy resep lewat
  panel di guest ini.
- Rootless uid nyata dan live-restore container buatan dockerd belum
  dibuktikan di guest ini.

## Reproduksi

```bash
mkdir -p /tmp/hl101-debs && cd /tmp/hl101-debs
apt-get download linux-image-6.8.0-163-generic \
  linux-modules-6.8.0-163-generic busybox-static
cd /path/ke/source
python3 tests/emu101/docker_guest.py --debs /tmp/hl101-debs \
  --workdir tests/emu101 --timeout 900
```

Host perlu qemu-system-x86_64, dpkg-deb, depmod, unzstd, mkfs.ext4, dan
binary dockerd/docker/containerd/runc/iptables host. Tanpa `--panel`
skrip membangun panel dari source bila Go ditemukan.
