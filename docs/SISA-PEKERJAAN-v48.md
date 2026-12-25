# Home Labs v48 · Daftar kerja terbuka

Inventaris berisi **30 paket pekerjaan**. Ini unit tindak lanjut yang bisa diuji terpisah, bukan persentase. Sebagian melintasi beberapa modul. Audit tetap terbuka untuk 118 operasi. Gunakan [matriks](CAKUPAN-v48.md), [riwayat resep](AUDIT-FITUR-v48.md) dan [hasil VM](UJI-v48.md). Jangan menyalakan opsi tulis Files, format, gabung storage atau Qucloud.

| No | Bagian | Tindakan berikut dan syarat penerimaan |
|---:|---|---|
| 1 | Glass dan Settings | Cocokkan autofill, kesalahan login, sukses, modal, urutan fokus dan keyboard HP fisik dengan HTML. Setup kedua harus tetap ditolak. |
| 2 | Dashboard | Cocokkan jam, animasi, label panjang, notifikasi dan widget pada 320, 639, 640 dan 1920 dengan volume serta jaringan aktif. Uji navigasi kembali dari cache browser. |
| 3 | Katalog dan deploy | Bandingkan daftar, kisi, filter, detail terpasang, pembaruan, status gagal dan pemulihan job dengan data setara di acuan v9, v10.3 dan v6. |
| 4 | Custom | Selesaikan ikon, urutan layanan utama, kapasitas semua layanan, konflik per kolom dan beberapa bind per layanan dari formulir. Uji instalasi lengkap dari draf delapan layanan. |
| 5 | Container | Uji log panjang, statistik disk dan jaringan, batas resource, status kesehatan dan perubahan halaman saat Engine hilang. |
| 6 | Terminal | Cek keyboard Android, salin tempel, pencarian, resize, reconnect, proses turunan dan pencabutan sesi server maupun container pada perangkat nyata. |
| 7 | Semua resep | Gunakan satu VM kosong per kasus. Verifikasi fungsi pengguna, hak akses, UID/GID, persistensi dan pelepasan tiap aplikasi. Catat efek melepas dengan data dipertahankan sesuai keputusan kontrak. |
| 8 | Immich | Jalankan TestVendor41 dengan HL_TEST_VENDOR_RESTORE=1 dan HL_TEST_PROCESSING=1. Periksa foto asli, preview, metadata, model dan layanan setelah restore. |
| 9 | Paperless | Ulangi dengan dokumen serta HL_TEST_OCR_PNG. Verifikasi indeks, unduhan asli, media, pengguna dan Redis setelah perpindahan folder. |
| 10 | Tunnel | Jalankan tes HTTPS origin unik di tunnel uji yang disiapkan pemilik. Verifikasi sesudah reboot dan pencabutan token. |
| 11 | Tailscale | Pakai auth key sekali pakai di tailnet uji. Periksa identitas node, konektivitas peer dan state setelah restart. |
| 12 | Deploy | Uji interupsi pada pull, sesudah up dan saat uninstall. Cegah efek ganda, cek retry, residu dan konflik port TCP/UDP. |
| 13 | Daya | Boot dengan HOME nyata terlambat, berubah UUID atau tidak tersedia. Cek Docker mendahului panel, database menunggu media, semua layanan berhenti sesuai niat. |
| 14 | Docker | Uji beberapa restart cepat, mode rootless, socket khusus dan live-restore. Uji penghentian dari luar panel dan batas deteksi daemon. |
| 15 | Pertukaran | Ulangi pemutusan di kedua sisi rename exchange, cek hash kedua pohon dan jurnal dengan TestBootExchange45. Pastikan folder lama dipertahankan. |
| 16 | Listrik fisik | Uji rangkaian berulang pada drive eksternal, UPS dan ARM64 fisik. Tinjau jurnal filesystem dan integritas DB sesudah setiap siklus. |
| 17 | NAS | Ulangi NFS dan SMB di dua host berbeda. Putus lama, penuh, read-only, cabut mount, putus saat fsync dan autentikasi ulang. Pastikan versi baik tetap utuh. |
| 18 | Backup | Uji retensi, jadwal bertabrakan, perubahan zona, sumber putus, replikasi beberapa volume dan pembatalan selama transfer panjang. |
| 19 | Restore | Ukur waktu respons sebelum 202, tunggu kunci modul, pembatalan di seluruh fase, efek sesi habis, dan rekonsiliasi job sesudah reboot. |
| 20 | SQLite | Uji WAL besar, sidecar, filesystem rusak, interupsi saat publikasi penanda kepemilikan, ekspor dan editor sesuai izin kontrak. |
| 21 | PostgreSQL | Matriks grant per skema, pemilik, koneksi aktif, impor gagal parsial, skema non-public dan editor sesuai kontrak. |
| 22 | MySQL dan MariaDB | Uji tiap mesin pada versi katalog, grant parsial, akun host lain, karakter non-ASCII, restore ke target berkonflik dan migrasi. |
| 23 | MongoDB | Uji koleksi besar, indeks, batas BSON, editor dan peran. Periksa isi sesudah impor terputus. |
| 24 | Redis | Uji perubahan oleh admin lain tepat sebelum EXEC, FILE gagal saat restart dan CLIENT KILL ditolak. Perlu prosedur rekonsiliasi tanpa menimpa perubahan luar. |
| 25 | Database bawaan | Audit pemisahan akun dan data tiap stack, kelola tabel atau koleksi serta editor baris hanya sesuai metode yang disetujui. |
| 26 | Files | Uji daftar mendekati batas 100 ribu, pergantian USB saat preview atau unduh, mount bersarang dan perubahan direktori saat paginasi. |
| 27 | Keamanan | Validasi sertifikat LAN tepercaya, WebAuthn fisik, timeout simultan SSE, WSS dan unduhan, serta pemeriksaan privasi log. |
| 28 | Instalasi | Uji upgrade berantai pada unit aktif dari biner resmi lama, rollback biner dan state, installer ARM64 fisik dan publikasi pembaruan. |
| 29 | API | Prioritaskan baris Belum positif. Untuk setiap pasangan catat input, hak, sukses, gagal, state, konflik, konfirmasi, UI dan hasil setelah restart. Restart dan shutdown hanya pada VM khusus. |
| 30 | Performa | Uji beberapa hari dengan puluhan tab buka/tutup, penghentian goroutine, puncak RAM selama restore, cache, startup dingin dan beban ARM terbatas. |
