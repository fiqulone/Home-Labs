# Home Labs v63 · Bukti uji

## Perubahan

- MongoDB: reset kata sandi kini mendeautentikasi koneksi lama. Probe mesin nyata membuktikan `updateUser` membiarkan koneksi lama terautentikasi penuh dan `killAllSessions`/`invalidateUserCache` tidak memutusnya; satu-satunya jalan ialah drop+create ulang pengguna dengan roles dan customData utuh. Downgrade/revoke peran langsung berlaku di koneksi aktif.
- PostgreSQL: revoke mencabut grant ALL TABLES/SEQUENCES/FUNCTIONS/SCHEMA parsial milik pengguna di database target sebelum CONNECT dicabut dan sesi diterminasi; grant parsial tidak bangkit saat CONNECT diberikan ulang. Gagal mencabut = 409 dan CONNECT utuh.
- MySQL/MariaDB: downgrade/revoke membersihkan grant tabel/kolom parsial dan prosedur, bukan hanya grant level database; grant tabel parsial kini tampil di daftar izin. Katalog MySQL `mysql:8.4` beserta digest kedua arsitektur terverifikasi.
- Installer: HL_POWER/HL_HOSTNAME opt-in eksplisit `--unit --power`/`--hostname`; bawaan mati tanpa baris Environment, env installer tidak diwarisi, `--no-power`/`--no-hostname` menulis =0 yang mengalahkan panel.env, pilihan lama dipertahankan saat upgrade unit maupun rollback, unit asing/symlink ditolak utuh. Template unit hanya contoh terkomentar.
- NAS: fault autentikasi (EACCES/EPERM/ESTALE/EKEYEXPIRED/EKEYREVOKED) pada volume NFS/SMB berstatus "Perlu autentikasi ulang NAS"; publish salinan dan resolusi target replikasi SQLite me-retry terbatas 3 percobaan (200 ms + 1 detik) hanya untuk fault retry, berhenti bila dibatalkan, versi baik tidak ditimpa dan tanpa residu parsial.
- Performa: sharedStorage SSE memakai cache TTL 5 detik bersama semua tab dengan invalidasi segera bila snapshot base monitor berganti; endpoint volume tetap selalu segar.
- Versi 63 satu sumber; installer mengenal upgrade v62 ke v63 dan rollback v62.

## Bukti

- TestMongoSession63 lulus pada MongoDB 8.0.12 asli: downgrade menolak tulis koneksi lama, reset mendeautentikasi koneksi lama dan kata sandi lama ditolak, peran utuh dengan kata sandi baru, revoke menolak baca/tulis.
- TestSQLPartialGrant63 (MariaDB 10.11) dan TestMySQL8CatalogPartial63 (MySQL 8.4.7, partial_revokes=ON) lulus: grant parsial mati, residu tabel grant 0, sesi aktif terputus saat revoke.
- TestPGPartialGrant63 (PostgreSQL 16) lulus; regresi TestPGRevokeSession62 dan TestSQLRevokeSession62 tetap lulus.
- TestNASAuthFault63, TestNASRetry63, TestNASVolumeStatus63, TestNASCopyTargetReauth63, TestNASCopyTargetAuthPermanent63, TestSharedStorageCache63 lulus, termasuk race subset terkait.
- install63.py INSTALL63 OK (termasuk simulasi upgrade biner lama dan rollback mempertahankan unit); install57.py INSTALL63, upgrade v62 dilewati karena biner build kini v63; systemd-analyze verify varian unit exit 0.
- Frontend Vue/TypeScript/Vite, suite Go penuh, go vet, build panel+wgdash AMD64/ARM64 lulus.

## Sisa jujur

- Qucloud biner/installer resmi dan paket .qcmig nyata belum dibuktikan; Paperless vendor sehat belum.
- Autentikasi ulang NFS/SMB nyata tetap terbuka: panel tidak menyimpan kredensial mount, jadi hanya status jelas dan retry singkat menunggu reauth eksternal; replikasi bundle belum me-retry resolusi target pra-salin.
- Mongo revoke sampai peran kosong lalu grant ulang dapat menghidupkan koneksi lama; reset tidak atomik (jendela drop ke create, gagal create = 409 dan admin membuat ulang). PostgreSQL default privileges dan grant tipe belum dicabut.
- Keberhasilan daya/hostname nyata pada unit pengguna biasa bergantung izin OS/polkit host dan belum dibuktikan di mesin nyata.
- Android/ARM64/UPS fisik, Cloudflare, Tailscale, pantau berhari-hari tetap terbuka.
