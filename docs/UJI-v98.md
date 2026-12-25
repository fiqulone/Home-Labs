# Uji v98 · Bukti eksternal dari VM

## Qucloud asli + .qcmig nyata (#08)

- Biner Qucloud asli dibangun dari ekspor bersih HEAD `fe3c82d` (label build 0.3.5), bukan checkout kotor.
- Instance sumber SQLite+storage lokal: bootstrap admin, login+TOTP API nyata, upload 6.424 byte
  (sha256 `9cf7cdfe…a86`), share link nyata; stop; `migration export` paket `.qcmig` asli 47 KB;
  `migration verify` valid; passphrase salah ditolak.
- Kontrak lama HomeLabs ke `install.sh` terbukti gagal dengan artefak asli: installer tidak punya
  `--verify-migration`, env `QC_DB_DRIVER/QC_STORAGE/QC_NO_DOMAIN` tidak dibaca, tidak ada passphrase,
  wajib root/systemd/apt/proxy/firewall, port/layout/storage beda, bootstrap sebelum migrasi DB gagal
  (`no such table: users`), biner tanpa bundel migrations/web gagal start.
- Perbaikan v98: HomeLabs memanggil biner resmi langsung `migration verify/import` dengan field setup
  passphrase paket (≥12, UI+API, ikut fingerprint plan), `.env` target ditulis sebelum import
  (origin/port/path tujuan agar rewrite origin DB benar), keep-keys ditulis ulang sesudah import
  (ENCRYPTION_KEYS/CSRF paket dipertahankan), storage migrasi `dir/storage`, bundel
  `HL_QUCLOUD_BUNDLE`/sebelah biner memberi `MIGRATIONS_DIR`+`WEB_DIR`, fresh start server
  (migrasi DB) dulu baru bootstrap admin.
- Bukti: `TestQucloudReal98` dan `TestQucloudFreshReal98` lulus dengan biner+paket asli di atas
  (gerbang env `HL_TEST_QUCLOUD_*`), job ready, `/healthz` 200, DB+env tujuan benar. Restore manual
  setara membuktikan login+TOTP admin lama, file/share utuh, unduh share publik hash identik.
- Sisa: paket `.qcmig` dari VPS produksi dan bundel frontend dist resmi (bukti ini web placeholder).

## Paperless + Nextcloud container nyata (#09, #25, #07)

- dockerd sandbox (vfs, bridge=none) daemon jalan dan 3 image pin terbaca, tetapi container lewat
  dockerd/libnetwork mustahil: seccomp memblokir `setns` semua namespace (EPERM), tanpa
  CAP_NET_ADMIN; rootless tidak menolong karena filter diwarisi.
- Container sungguhan jalan via containerd+crun host-net. Stack resep Paperless
  (app+PostgreSQL 16+Redis, adaptasi host `127.0.0.1` mengganti DNS service): sehat ±80 dtk,
  Paperless 3.6.2, `/api/status/` database/redis/celery/index OK. OCR PNG 7,7 dtk, teks persis,
  archive PDF+original+thumbnail ada di media.
- Stack resep Nextcloud terpisah (DB+Redis sendiri): `status.php` installed=true v35.0.4 ±85 dtk,
  WebDAV PUT 201 + GET isi persis, user admin di DB app.
- QEMU vm50 tidak dijalankan: cache lab (kernel/tools.img/busybox) tidak ada, guest 768MB/768M
  jauh di bawah kebutuhan Paperless (image 2,57GB, RSS stack ±0,8GB), TCG tidak masuk akal.
- Sisa persis: Compose bridge+DNS nama service+port mapping, `docker exec`/healthcheck container,
  limit cgroup, restart-persistence, restore Paperless pindah folder lewat panel, pasang/lepas
  25 resep VM bersih. Perlu mesin/VM dengan `setns` diizinkan.

## systemd / UUID / namespace emulasi (#13, #14, #06)

- `systemd-analyze verify` unit native lulus; systemd user manager yang diluncurkan manual
  menjalankan unit probe sukses dan PTY (`PTY-STDOUT`, exit 0). Bus sistem tidak ada di sandbox.
- Namespace user+mount+net: tmpfs/bind swap identitas terbukti, lo up di user+net.
  ext4 image: UUID berubah via tune2fs terbaca blkid, isi utuh via debugfs; loop mount mustahil
  (tidak ada /dev/loop). NFS/SMB mount dan rootless/live-restore Docker nyata belum terbukti;
  cache guest QEMU vm50 tidak tersedia.

## Regresi v98

- Frontend Vue/TypeScript/Vite, go vet root+native, suite Go penuh (skip timeout pra-ada
  `TestReplicaCancelBundle57`), build panel+wgdash AMD64/ARM64, biner Home Labs v98,
  install98 upgrade v97→v98 + rollback v97 lulus.
- Fisik/Android/UPS/Cloudflare/Tailscale tidak diklaim.
