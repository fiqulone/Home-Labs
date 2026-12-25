# Home Labs v79 · Bukti uji

Dua jalur paralel tak tumpang tindih di salinan terisolasi, digabung berurutan, dites gabungan.

## Jalur A · Files/SQLite/UI
- Cache daftar Files memvalidasi ulang entri ter-eksklusi; berkas yang hardlink luarnya dilepas kini tampil, cursor lama 409 (TestFilesHardlinkReleased79).
- Pratinjau SQLite menampilkan kolom generated dan tabel virtual FTS5/rtree tanpa kolom hidden/shadow/view (TestSQLiteGeneratedVirtual79).
- Muat ulang Files mempertahankan pencarian, hitungan hasil benar; mengosongkan cari terminal membersihkan sorotan/notice. Kedua tes Go gagal sebelum fix.

## Jalur B · Database/API
- PostgreSQL downgrade mencabut USAGE FDW/foreign server/language dan CREATE tablespace; PUBLIC FDW/server/tablespace memblokir 409.
- MySQL/MariaDB grant wildcard Db, PROXY, dan global_priv memblokir downgrade/revoke 409 sebelum mutasi; grant wildcard tampil di daftar izin.
- MongoDB akun bayangan authSource lain memblokir mutasi akun 409.
- POST grants read akun lama menjalankan downgrade penuh, tidak lagi membiarkan hak tulis. 7 tes db79 lulus PostgreSQL 16.16, MariaDB 10.11.14, MySQL 8.4.7, MongoDB 8.0 nyata, gagal sebelum fix.

## Bukti gabungan
- Frontend, go vet root+native, build panel+wgdash AMD64/ARM64, biner Home Labs v79, install79 upgrade v78→v79 + rollback v78 lulus.
- Suite Go penuh dengan -skip TestReplicaCancelBundle57 (timeout pra-ada v76-v78 di VM ini) lulus semua paket; jalan penuh tanpa skip terputus SIGTERM lingkungan sebelum hasil.

## Sisa jujur
- Qucloud resmi+.qcmig nyata, Paperless vendor Docker sungguhan, Android/ARM64/UPS fisik, Cloudflare, Tailscale belum terbukti. USAGE language efektif via PUBLIC bawaan plpgsql tetap ada. UI v79 belum bukti e2e browser.
