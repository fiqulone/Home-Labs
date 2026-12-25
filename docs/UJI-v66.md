# Home Labs v66 · Bukti uji

## Perubahan

- MongoDB dump kini menyertakan `<koleksi>.meta.bson`: indeks (unik, partial, TTL, teks, sparse, hidden, collation, weights) dan opsi koleksi (validator, validationLevel/Action, capped, collation). Sebelumnya restore kehilangan semua indeks selain `_id_` dan validator. View/timeseries/clustered dan opsi tak dikenal ditolak saat dump, bukan hilang diam-diam. Bundle lama tanpa meta tetap bisa direstore.
- Restore Mongo gagal di tengah insert (mis. duplikat `_id`) kini menghapus database target parsial yang baru dibuat, sehingga retry tidak terhalang ErrExist. Dokumen >4 MiB di-insert satu-satu.
- Batas BSON: dokumen mendekati 16 MiB diterima, deklarasi >16 MiB, terpotong, dan rusak ditolak sebelum target dibuat; metadata asing ditolak.
- Peran editor Mongo terbukti: `read` bisa membaca tetapi insert/update/delete/buat indeks/buat koleksi/drop ditolak; naik `readWrite` bisa tulis; turun lagi ke `read` langsung menolak tulis di koneksi yang sama.
- PostgreSQL: grant PUBLIC berlebih (tulis tabel, CREATE skema, UPDATE large object, CONNECT/CREATE/TEMPORARY database sesuai arah) memblokir downgrade/revoke 409 sebelum mutasi, hak lama utuh. PUBLIC tidak dicabut otomatis karena berdampak ke semua peran.
- Versi 66 satu sumber; installer mengenal upgrade v65 ke v66 dan rollback v65.

## Bukti

- TestMongoIndexRestore66: 1.200 dokumen, indeks unik/partial/TTL/teks + validator pulih dan bekerja (duplikat dan dokumen tanpa field wajib ditolak), MongoDB 8.0.12 asli.
- TestMongoRestoreInterrupted66: duplikat `_id` gagal, target parsial bersih, retry berhasil 2 dokumen.
- TestMongoBSONLimit66 dan TestMongoEditorRole66 lulus.
- TestPGPublicExcess66 lulus PostgreSQL 16 nyata; regresi TestPGLargeObject65 lulus.
- Frontend, suite Go penuh, go vet, build panel+wgdash AMD64/ARM64, install66.py lulus.

## Sisa jujur

- Qucloud biner/installer resmi dan paket .qcmig nyata belum dibuktikan; Paperless vendor sehat belum.
- Mongo view, timeseries, clustered collection, dan opsi indeks/koleksi di luar daftar putih ditolak dump dan perlu penanganan manual.
- Grant PUBLIC harus dicabut manual sebelum downgrade/revoke; panel tidak mencabutnya otomatis.
- Android/ARM64/UPS fisik, Cloudflare, Tailscale, pantau berhari-hari tetap terbuka.
