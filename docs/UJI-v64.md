# Home Labs v64 · Bukti uji

## Perubahan

- MongoDB: revoke sampai peran kosong kini drop+insert ulang dokumen pengguna dengan userId baru, credentials dan customData utuh, kata sandi lama tetap berlaku; koneksi lama tidak hidup lagi sesudah grant ulang. Reset sesudah peran kosong juga terbukti.
- PostgreSQL: revoke penuh dan downgrade mencabut grant TYPE/DOMAIN serta ALTER DEFAULT PRIVILEGES (tables/sequences/functions/types/schemas) per owner/skema; gagal = 409 dan CONNECT utuh, grant tabel lama tidak hilang saat downgrade, tidak bangkit saat CONNECT diberikan ulang.
- MySQL/MariaDB: create/reset ditolak 409 bila nama sama ada di host lain; revoke/downgrade membersihkan grant semua host dan kill sesi tanpa filter host; daftar izin menampilkan grant host lain berlabel host. Nama prosedur non-ASCII double-encoded diperbaiki (MariaDB retry nama repair, MySQL 8 fallback hapus baris procs_priv persis + FLUSH PRIVILEGES). Username/target non-ASCII ditolak 422, data/tabel/kolom/prosedur non-ASCII utuh.
- Restore MySQL/MariaDB: target sudah ada, target=sumber, dan target non-managed ditolak dengan data penjaga utuh; target baru berhasil dengan data non-ASCII utuh; restore ulang ke hasil sebelumnya ditolak.
- NAS bundle: resolusi target pra-salin replikasi bundle me-retry terbatas fault autentikasi seperti SQLite v63; fault permanen meninggalkan bundle lokal dan versi baik utuh tanpa residu, galat non-autentikasi tidak diulang.
- Versi 64 satu sumber; installer mengenal upgrade v63 ke v64 dan rollback v63, termasuk peta versi v62/v63 yang sebelumnya hilang.

## Bukti

- TestMongoRevokeEmpty64 (MongoDB 8.0.12), TestPGDefaultType64 (PostgreSQL 16.16), TestSQLHostOther64 + TestSQLRestoreConflict64 (MariaDB 10.11.14), TestMySQL8HostOther64 + TestMySQL8RestoreConflict64 (MySQL 8.4.7, partial_revokes=ON), TestNASBundleRetry64 lulus mesin nyata.
- Regresi v62/v63/replica/NAS 20 tes lulus, race subset NAS/bundle lulus.
- Frontend Vue/TypeScript/Vite, suite Go penuh, go vet, build panel+wgdash AMD64/ARM64, install64.py lulus.

## Sisa jujur

- Qucloud biner/installer resmi dan paket .qcmig nyata belum dibuktikan; Paperless vendor sehat belum.
- Mongo buat-ulang tidak atomik (jendela drop ke insert, gagal = 409 admin membuat ulang) dan butuh manager root untuk insert system.users.
- PostgreSQL grant large object belum dicabut; default privileges owner tak dikenal/manager bukan anggota owner gagal tertutup 409.
- Akun bayangan MySQL/MariaDB harus dihapus manual sebelum create/reset; sesi bayangan tidak terbukti login dari TCP lokal, bukti dari tabel grant semua host bersih. Editor umum belum ada di produk.
- Retry bundle hanya jalur replikasi pra-salin; reconcile/bundlePath tidak me-retry.
- Android/ARM64/UPS fisik, Cloudflare, Tailscale, pantau berhari-hari tetap terbuka.
