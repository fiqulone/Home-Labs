# Home Labs v71 · Bukti uji

Dua jalur paralel tak tumpang tindih di salinan terisolasi, digabung berurutan, dites gabungan penuh.

## Jalur A · Redis
- Rekonsiliasi ACL diperluas 16 putaran dengan backoff terbatas menghormati konteks; delta admin pada 8 hook pertama lalu berhenti berakhir 409 konsisten, semua delta utuh di Redis+aclfile, berkas panel utuh, retry sesudah delta dicabut sukses.
- aclfile rusak (baris bukan user/komentar/kosong atau direktori) ditolak 503 sebelum probe SAVE, tanpa mengubah Redis, aclfile, atau berkas panel; sesudah diperbaiki retry sukses dan persisten restart.
- Admin yang tidak pernah berhenti berakhir 503 terbatas, tidak menggantung.
- TestRedisACLAdminEightHooks71, TestRedisACLCorruptFile71, TestRedisACLAdminNeverStops71 lulus Redis asli.

## Jalur B · SQLite
- Preview/daftar tabel kini memakai integrity_check + foreign_key_check yang sama dengan validDB, bukan quick_check saja; korupsi indeks/sel dan pelanggaran foreign key ditolak 422 konsisten dengan backup/ekspor.
- Berkas kosong/header palsu ditolak 422 di jalur verifikasi sebelum dibuka.
- TestSQLitePreviewForeignKey71, TestSQLitePreviewIndexCell71, TestSQLitePreviewEmpty71 lulus.

## Bukti gabungan
- Frontend, suite Go penuh, go vet, build panel+wgdash AMD64/ARM64, install71.py lulus; biner Home Labs v71.

## Sisa jujur
- Qucloud resmi+.qcmig nyata, Paperless vendor Docker sungguhan belum terbukti.
- Korupsi isi sel yang tidak terdeteksi integrity_check tetap tidak terdeteksi tanpa checksum eksternal.
- Android/ARM64/UPS fisik, Cloudflare, Tailscale tetap terbuka.
