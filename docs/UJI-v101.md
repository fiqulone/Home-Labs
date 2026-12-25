# Uji v101 · Docker guest, mount kernel, live-restore

Rincian per jalur: [UJI-v101-jalur-a.md](UJI-v101-jalur-a.md),
[UJI-v101-jalur-b.md](UJI-v101-jalur-b.md),
[UJI-v101-jalur-c.md](UJI-v101-jalur-c.md). Skrip berulang di
`tests/emu101/`. Semua bukti QEMU TCG emulasi VM, bukan perangkat fisik.

## Docker+Compose guest (#09, #25, #07, #12, #05)

- Guest kernel Ubuntu 6.8.0-163-generic + 30 modul
  bridge/veth/overlay/nf_nat/iptables, rootfs ext4 virtio,
  dockerd 29.1.3 overlay2, containerd terpisah, iptables legacy.
- Container tunggal dan Compose dua layanan nyata: healthcheck
  healthy, DNS tertanam service, exec, port mapping, limit
  cgroup memory/CPU terbaca di container.
- Restart policy `unless-stopped` sesudah kill -9 PID container,
  restart dockerd, panel hidup berdampingan, dan boot kedua disk
  sama container+volume kembali sendiri. `PASS docker_guest`,
  boot full 149,2 dtk, verify 53,9 dtk.
- Sisa: resep vendor lewat panel di guest, systemd guest, nft,
  ARM64/fisik.

## Mount kernel NFS/SMB (#17, #13, #18)

- Satu guest loopback: NFSv4.2 (`rpc.nfsd -N 3 -V 4`) dan SMB 3.1.1
  (`smbd`) server+klien, mount kernel nyata, **54 PASS, 0 FAIL**.
- Baca/tulis hash, panel register NAS dan publish di kedua mount,
  hanya baca, penuh, autentikasi ulang SMB, `sec=krb5` ditolak,
  putus tengah salin, hard mount menunggu server kembali, mount
  lepas tengah salin panel ditolak versi baik utuh, umount/remount.
- Tes baru gated-env `internal/httpapi/nas101_test.go`. Tidak ada
  bug panel terbukti.
- Sisa: NFSv3 (rpcbind tidak hidup di rootfs minimal), KDC/GSS,
  pembatasan klien per-export, LAN/NAS fisik.

## Live-restore dan rootless (#14, #05, #06)

- Live-restore container buatan dockerd sendiri terbukti di guest:
  pid/StartedAt/heartbeat sama melewati SIGTERM dan restart
  dockerd, container bridge tetap running, exec/PTY/statistik
  Engine lulus, stop eksternal dihormati, start sesudah stop jalan.
- Statistik container `--network=none` sesudah restore membalas
  Engine 500; panel memetakannya 502, bukan bug panel terbukti.
- Rootless uid 1000 belum terbukti: dockerd 29.1.3 di rootfs guest
  minimal panic di Shutdown sesudah NewDaemon gagal, di semua
  varian slirp/host, storage, cgroup, dan live-restore yang dicoba.
  Batas persis di jalur C. Sisa rootfs lengkap/systemd user session
  atau akar error NewDaemon.

## Regresi v101

- Frontend Vue/TypeScript/Vite, go vet root+native, suite Go penuh,
  build panel+wgdash AMD64/ARM64, biner Home Labs v101,
  install101 upgrade v100→v101 + rollback v100.
- Fisik/Android/UPS/Cloudflare/Tailscale tidak diklaim.
