# Uji v102 · Resep vendor panel, NFSv3, rootless

Rincian per jalur: [UJI-v102-jalur-a.md](UJI-v102-jalur-a.md),
[UJI-v102-jalur-b.md](UJI-v102-jalur-b.md),
[UJI-v102-jalur-c.md](UJI-v102-jalur-c.md). Skrip berulang di
`tests/emu102/`. Semua bukti QEMU TCG emulasi VM, bukan perangkat fisik.

## Resep vendor lewat panel di guest (#09, #25, #07)

- Katalog 25 resep ready dan terkunci digest, validate panel 25/25 di
  guest bersih. Panel menarik pin digest asli dari registry di guest;
  `docker save/load` cache host tidak cukup karena tidak menghasilkan
  RepoDigest.
- PASS penuh container nyata, fungsi, stop/start panel, uninstall
  residu nol (9): Vaultwarden, Navidrome, AdGuard Home, Syncthing,
  Redis, Adminer, Uptime Kuma, PostgreSQL, MariaDB.
- Bug nyata diperbaiki: reinstall offline gagal registry padahal image
  pin sudah di cache. Resep terkunci digest kini `pull --policy
  missing` dengan retry 3 kali; custom tetap pull biasa
  (`TestPullCompose102`, regresi 25/25). Guest reinstall offline
  sesudah fix PASS penuh.
- Terpasang ready tetapi fungsi belum lulus: Jellyfin, Nextcloud,
  Gitea, Pi-hole, qBittorrent, MongoDB. Belum ready: Paperless,
  MySQL, pgAdmin, dan yang gagal pull registry sesudah restart
  layanan sandbox (phpMyAdmin, Aria2, Nginx Proxy Manager,
  JDownloader2, Home Assistant, Cloudflare Tunnel, Tailscale).
  Cloudflare/Tailscale butuh akun asli, tidak diklaim.

## NFSv3 dan rpcbind (#17, #13, #18)

- **41 PASS, 0 FAIL** mount kernel NFSv3 di guest loopback: rpcbind,
  statd, mountd, nfsd `-u -t -V 3`, baca/tulis hash, panel register
  NAS dan publish, detach tengah salin ditolak versi baik utuh,
  hanya-baca, penuh, hard mount menunggu server, umount/remount.
- Akar rpcbind v101 terisolasi: biner Ubuntu menurunkan hak ke user
  `_rpc`, rootfs v101 hanya punya user `rpc`. Menambah `_rpc` ke
  passwd membuat rpcbind hidup; libnss_files bukan penyebab.
- Pembatasan host per-export dan root_squash terbukti; `sec=krb5`
  tanpa GSS ditolak. Klien UDP ditolak kernel guest
  `CONFIG_NFS_DISABLE_UDP_SUPPORT=y`, batas kernel bukan panel.
- Sisa: NFSv3 UDP klien, KDC/GSS sungguhan, konflik kunci NLM dua
  klien, LAN/NAS fisik.

## Rootless Docker uid non-root (#14, #05, #06)

- **10 PASS, 0 FAIL**: dockerd rootless uid 1000 hidup di rootfs
  lengkap, container bridge dan network-none jalan sebagai uid 1000,
  port publish lewat slirp/rootlesskit, volume bernama, exec/PTY,
  statistik CPU, panel menunjuk socket rootless dan epoch SO_PEERCRED
  uid 1000 terbukti.
- Panic v101 tidak tereproduksi di rootfs lengkap dan tidak terisolasi
  ke satu berkas; 14 toggle diagnosis tetap naik. Akar terbukti
  rootfs minimal v101 secara keseluruhan.
- Live-restore rootless belum terbukti: container bertahan saat
  dockerd SIGTERM tetapi dockerd baru tidak mengadopsinya. Dicatat
  sebagai batas, bukan lulus.
- Sisa: systemd user session sungguhan, statistik mem/pids,
  live-restore rootless, overlay2/fuse-overlayfs driver utama,
  Compose vendor rootless, limit cgroup rootless.

## Regresi v102

- Frontend Vue/TypeScript/Vite, go vet root+native, suite Go penuh,
  build panel+wgdash AMD64/ARM64, biner Home Labs v102,
  install102 upgrade v101→v102 + rollback v101.
- Fisik/Android/UPS/Cloudflare/Tailscale tidak diklaim.
