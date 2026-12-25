# Uji v101 jalur C · live-restore dockerd di guest QEMU, rootless (emulasi VM)

Bukti dari QEMU TCG tanpa `/dev/kvm` di VM sandbox. Guest kernel Ubuntu
6.8.0-163-generic dari `linux-image-6.8.0-163-generic` + 29 modul dari
`linux-modules-6.8.0-163-generic` di `~/workspace/.hl101-cache/debs`
(overlay, llc, stp, bridge, veth, br_netfilter, nf_conntrack, nf_nat,
nfnetlink, nf_defrag_ipv4/ipv6, libcrc32c, nf_reject_ipv4, x_tables,
ip_tables, iptable_filter, iptable_nat, ipt_REJECT, xt_conntrack,
xt_addrtype, xt_MASQUERADE, xt_tcpudp, xt_LOG, nf_tables, nft_compat,
nft_chain_nat, nft_masq, nft_ct, nf_log_syslog; dependensi dari
`modinfo`), busybox-static, dockerd/docker/containerd 29.1.3/2.2.1 dan
runc 1.3.4 dari host. Initrd 93,6 MB, RAM guest 2 GiB, 2 vCPU TCG,
rootfs initramfs di-`switch_root` ke tmpfs (tanpa itu runc gagal
`pivot_root .: invalid argument` di ramfs), containerd terpisah di
`/run/containerd/containerd.sock`, dockerd `--live-restore
--storage-driver=overlay2 --iptables=false` bridge bawaan. Skrip
berulang di `tests/emu101/`, QEMU di bawah `flock
~/workspace/.hl101-qemu.lock`, guest selalu `poweroff -f`. Ini emulasi
VM, bukan perangkat fisik dan bukan Compose vendor.

## Live-restore container buatan dockerd sendiri (#14, #05, #06, #12)

Run `all` (fase rootful selesai sebelum rootless gagal, lihat bawah):

- Modul: bridge, veth, dan overlay terbukti di guest (buat bridge+veth,
  mount overlay baca berkas), semua 29 modul termuat tanpa gagal.
- `dockerd-rootful`: versi 29.1.3, `live=true driver=overlay2
  cgroup=cgroupfs/2`, epoch SO_PEERCRED `195 dockerd 2973 uid=0`.
- Container `hl101` (`--network=none`, bind heartbeat): pid host guest
  346, StartedAt `2026-12-23T11:47:56.19823055Z`, heartbeat
  `1 1798026479249780280 10` (pid dalam container, start ns, hitungan).
- Bridge: container kedua di docker0 `172.17.0.2`, ping gateway
  172.17.0.1 1/1 diterima 25,2 ms. Jaringan user-defined: ping nama
  `hl101dns` gagal `bad address` dengan `--iptables=false` (DNS
  tertanam tidak terbukti; batas tercatat, bukan lulus).
- Exec: `docker exec` uid=0 membaca heartbeat yang sama. PTY:
  `docker exec -it --user 65534:65534 /bin/sh` lewat PTY sungguhan
  dengan env persis panel (`env -i PATH=/usr/bin:/bin
  TERM=xterm-256color`) membalas `pty-ok`, `uid=65534`, `/dev/pts/0`.
- Statistik Engine API (`/containers/<id>/stats?stream=false&
  one-shot=true`, bentuk yang dibaca panel): `cpu_total=5750223000
  online_cpus=2 mem_usage=1335296 mem_limit=2062172160 pids=4`;
  CLI `docker stats` sepakat (4,30%, 1,27 MiB).
- Live-restore: dockerd di-SIGTERM, socket hilang, heartbeat lanjut
  hitungan 10 menjadi 188 dengan pid/start yang sama. Dockerd hidup
  lagi epoch baru `797 dockerd 11233`, container pid 346 dan StartedAt
  persis sama, heartbeat 250, exec sesudah restore lulus. Container
  bridge juga tetap pid 424 running sesudah restart dockerd.
- Batas statistik sesudah restore: container `--network=none`
  membalas Engine 500 `failed to retrieve the statistics for  in netns
  /run/docker/netns/56a17be57ee1: Link not found` dan CLI 0B/0 pids
  walau container running dan exec lulus; panel memetakan 500 ke 502
  "Statistik tidak tersedia", jadi tidak ada bug panel yang terbukti
  dari ini. Skrip kini mencatatnya BOUND dan memeriksa statistik
  container bridge sesudah restore sebagai penanda wajib.
- Stop eksternal/intent: `docker stop hl101` lalu restart dockerd,
  container tetap `exited`, heartbeat berhenti di 328; `docker start`
  sesudahnya running pid 1153 heartbeat baru. Niat stop dihormati
  live-restore, container berjalan tidak dimatikan restart dockerd.
- Tes panel terkait tetap lulus lokal: `TestEpochPeer61c`,
  `TestStats61c`, `TestLiveRestoreEpoch69`, `TestExternalStopStart69`.
  Tidak ada perubahan kode panel di jalur ini; tidak ada bug panel
  nyata yang terbukti dari guest.

## Rootless uid non-root (#14): batas persis

Guest disiapkan penuh untuk rootless sungguhan: user `hl` uid/gid
1000, `/etc/subuid`+`subgid` `hl:100000:65536`, newuidmap/newgidmap
setuid, rootlesskit 1.1.1 (deb Ubuntu) dan 2.3.5 (tarball resmi,
`HL_ROOTLESSKIT_TAR`), slirp4netns+libslirp, fuse-overlayfs, `ip` dan
`nsenter` asli, delegasi cgroup2 `/sys/fs/cgroup/hl1000` milik 1000.
`CONFIG_TUN=y` di kernel ini (tun bawaan, bukan modul;
`linux-modules-extra` tidak memuat `tun.ko`), `/dev/net/tun` ada dan
sesudah `chmod 666` (devtmpfs bawaan 600 tanpa udev) rootlesskit
berhasil membuat tap slirp4netns.

Dockerd rootless tetap tidak pernah naik. Semua varian berikut gagal
identik, data-root dan exec-root segar tiap percobaan:
slirp+port-driver builtin, slirp+port-driver slirp4netns, dengan dan
tanpa `--cgroup-parent=hl1000`, dengan dan tanpa `--exec-opt
native.cgroupdriver=cgroupfs`, storage vfs/overlay2/fuse-overlayfs,
dengan dan tanpa `--live-restore`, rootlesskit `--copy-up=/run
--propagation=rslave --pidns --cgroupns
--evacuate-cgroup2=hl101.slice` di cgroup terdelegasi, dan host-net
tanpa flag `--rootless`. Log penuh `--debug` menunjukkan urutan
persis: `Running in rootless mode`, `Running with RootlessKit
integration`, containerd terkelola booted, `Creating a containerd
client`, lalu `stopping healthcheck following graceful shutdown` dan
panic nil pointer di `daemon/events.(*Events).Close`
(events.go:157) dari `Daemon.Shutdown` (daemon.go:1513) yang dipanggil
defer `NewDaemon` (daemon.go:914) sesudah `NewDaemon` gagal di
daemon.go:1057; error asal NewDaemon tidak tercetak sebelum panic
menutupinya. Jadi batasnya adalah dockerd 29.1.3 Ubuntu di rootfs
guest minimal ini gagal inisialisasi sesudah containerd client,
sebelum socket API melayani, di semua varian di atas; uid dockerd
1000, container rootless, exec/PTY/statistik rootless, dan
live-restore rootless belum terbukti dan tidak diklaim. Emulasi
terdekat yang sudah ada tetap v100 (dockerd user-namespace
root-mapped + shim containerd bertahan). Sisa persis: rootless
Docker uid non-root di mesin/rootfs lengkap (systemd user session,
delegasi cgroup, udev) atau akar error NewDaemon di atas.

## Sisa

- Compose multi-layanan vendor, down vendor, dan limit cgroup
  container terkelola di Docker sungguhan belum dibuktikan jalur ini.
- DNS tertanam jaringan user-defined dengan iptables menyala belum
  dibuktikan (di sini `--iptables=false`).
- Statistik container `--network=none` sesudah live-restore membalas
  Engine 500 di atas; statistik bridge sesudah restore adalah
  penanda wajib skrip berikutnya.
- Rootless seperti batas persis di atas. Fisik/ARM64/Android tidak
  diklaim.
