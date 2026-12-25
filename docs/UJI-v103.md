# Uji v103 · Akar resep gagal v102 diperbaiki, bukti statik mesin ini

Tanggal: 24 Desember 2026. Mesin pengembangan sesi ini tidak
memiliki Go, Docker, QEMU, `zip`, node_modules, atau Pygments, dan
aturan sesi melarang memasang apa pun. Karena itu putaran ini
tidak mengklaim bukti VM/container baru: perbaikan didasarkan
pada akar yang terbukti dari bukti guest v102
(`docs/UJI-v102-jalur-a.md`), diverifikasi dengan audit statik
Python `tests/emu103/audit_resep.py` yang gagal sebelum fix
(13 FAIL) dan lulus sesudahnya (15 PASS). Tes Go baru
`internal/httpapi/recipes103_test.go` ditulis tetapi belum
dijalankan karena toolchain Go absen; kompilasi panel v103 juga
belum terbukti di mesin ini.

## Perbaikan akar

- Gitea, Pi-hole: penyebab berhenti di guest v102 adalah folder
  data panel mode 0700 milik akun panel, sedangkan image
  `gitea/gitea` (user `git` uid 1000) dan Pi-hole (uid 1000)
  tidak menjalankan entrypoint root yang mengubah pemilik.
  `permissions.go` kini menyediakan `grantDataUID(dir, uid)`
  generik; `grantPGAdmin` tetap sebagai pembungkus 5050.
  `dataGrants` di `docker.go` memasang ACL untuk pgadmin4
  (5050), gitea (1000), pihole (1000), jellyfin (1500) saat
  resep terkunci digest, dengan pemeriksaan symlink hilang
  yang sama seperti sebelumnya.
- MySQL: healthcheck lama `mysqladmin ping --silent` tanpa
  kata sandi tidak dapat sehat pada MySQL 8.4 yang mewajibkan
  autentikasi root, sehingga job v102 gagal "layanan belum
  siap" walau server hidup. Healthcheck kini
  `mysqladmin ping -h 127.0.0.1 -uroot -p"$MYSQL_ROOT_PASSWORD" --silent`
  dengan jendela `start_period 60s`, `retries 30`, interval
  10 detik untuk emulasi TCG yang lambat.
- MongoDB: healthcheck dan probe kini memakai
  `--serverSelectionTimeoutMS 15000`; probe guest mencoba
  ulang sampai 12 kali dengan jeda 10 detik sebagai ganti
  satu percobaan mongosh yang habis pada batas bawaan.
- qBittorrent: probe membaca ulang log container sampai
  12 kali untuk mendapatkan kata sandi sementara, bukan
  satu kali baca sesudah HTTP pertama menjawab.
- Paperless: batas probe guest diperpanjang dari 31 ke
  40 menit agar tidak habis sebelum batas panel 32 menit.

## Yang terbukti nyata sesi ini

- `python3 tests/emu103/audit_resep.py`: 13 FAIL sebelum fix,
  15 PASS sesudah fix.
- `python3 -m py_compile tools/install.py`: lulus.
- `sha256sum -c SHA256SUMS` awal sesi: seluruh berkas sumber
  v102 OK; hanya dua biner `build/` yang memang tidak ikut
  paket sumber ringan.
- Versi satu sumber 103 selaras di panel, installer, UI, dan
  tes konsistensi; installer kini mengenali biner resmi v102
  dari hash `SHA256SUMS` v102 untuk upgrade/rollback.
- `bash tools/cek-komentar.sh` tidak dapat berjalan: Pygments
  absen dan pemasangan dilarang sesi ini. Go vet/test/build
  tidak dapat berjalan: Go absen. Frontend tidak dibangun:
  `npm ci` dilarang sesi ini dan `node_modules` absen.

## Belum terbukti dan alasannya

- PASS fungsi container nyata untuk Jellyfin, Nextcloud,
  Gitea, Pi-hole, qBittorrent, MongoDB, Paperless, MySQL,
  pgAdmin, phpMyAdmin, Aria2, Nginx Proxy Manager,
  JDownloader2, Home Assistant di VM bersih: tidak ada
  QEMU/Docker/Go/registry di mesin sesi ini. Perbaikan di
  atas adalah perbaikan akar dari bukti v102, bukan bukti
  PASS baru. Jalankan ulang `tests/emu102/vendor_guest.py`
  pada mesin dengan toolchain lengkap.
- Rootless live-restore, systemd user session, statistik
  mem/pids rootless, NFSv3 UDP klien, KDC/GSS, konflik kunci
  NLM dua klien: dilanjutkan sebagai skrip dan perbaikan
  panel pada v104/v105, bukti guest tetap belum ada di
  mesin ini.
- Fisik/Android/ARM64/UPS, boot/media/UUID fisik, LAN/NAS
  fisik, Cloudflare Tunnel, Tailscale, paket `.qcmig`
  produksi, bundel frontend dist resmi, pemantauan
  berhari-hari: tidak diklaim.
