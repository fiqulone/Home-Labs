# Sisa pekerjaan v52

Tambahan v52 untuk Custom dan Container mencakup pembacaan batas CPU dan RAM per layanan, validasi total serta pemisahan formulir impor. Hasil versi terdahulu tetap dicatat sesuai versi pengujian. Lihat [hasil v52](UJI-v52.md).

Perbandingan terhadap 30 paket v48 dengan kriteria penuh v49. Satu paket selesai dan 29 masih terbuka, termasuk pengujian yang memerlukan perangkat khusus. Nomor 15 lulus untuk dua sisi pertukaran di VM. Nomor lain masih parsial atau memerlukan lingkungan eksternal. Bukti lama tetap di [v49](SISA-PEKERJAAN-v49.md).

| No | Modul | Bukti kumulatif hingga v52 | Sisa verifikasi |
|---|---|---|---|
| 1 | Glass dan Settings | Chromium, HTTPS localhost dan passkey virtual | Cocokkan autofill, kesalahan login, sukses, modal, urutan fokus dan keyboard HP fisik dengan HTML. Setup kedua harus tetap ditolak. |
| 2 | Dashboard | Dua belas lebar tanpa overflow | Cocokkan jam, animasi, label panjang, notifikasi dan widget pada 320, 639, 640 dan 1920 dengan volume serta jaringan aktif. Uji navigasi kembali dari cache browser. |
| 3 | Katalog dan deploy | Kisi, daftar, urutan dan progres di browser | Bandingkan daftar, kisi, filter, detail terpasang, pembaruan, status gagal dan pemulihan job dengan data setara di acuan v9, v10.3 dan v6. |
| 4 | Custom | Perbaikan batas saat berganti layanan dan konflik port. VM delapan layanan, 16 bind. v52 ikon PNG dipertahankan setelah boot ulang, batas utama dan pendamping cocok dengan Docker sesudah migrasi | Uji ikon melalui browser yang terhubung langsung ke guest setelah reboot dan bandingkan seluruh kolom dengan referensi. Unggahan multipart, pembacaan setelah reboot dan render browser telah diuji terpisah. |
| 5 | Container | v52 memperbaiki batas waktu restart dan memuat slider sesuai layanan. Engine nyata, statistik, log SSE dan batas setelah restart | Uji log panjang, statistik disk dan jaringan, batas resource, status kesehatan dan perubahan halaman saat Engine hilang. |
| 6 | Terminal | Dua PTY di VM, UID, resize dan revoke | Cek keyboard Android, salin tempel, pencarian, resize, reconnect, proses turunan dan pencabutan sesi server maupun container pada perangkat nyata. |
| 7 | Semua resep | 27 Compose, 31 referensi dua arsitektur. Hasil vendor historis | Gunakan satu VM kosong per kasus. Verifikasi fungsi pengguna, hak akses, UID/GID, persistensi dan pelepasan tiap aplikasi. Catat efek melepas dengan data dipertahankan sesuai keputusan kontrak. |
| 8 | Immich | Tidak diulang | Jalankan TestVendor41 dengan HL_TEST_VENDOR_RESTORE=1 dan HL_TEST_PROCESSING=1. Periksa foto asli, preview, metadata, model dan layanan setelah restore. |
| 9 | Paperless | Tidak diulang | Ulangi dengan dokumen serta HL_TEST_OCR_PNG. Verifikasi indeks, unduhan asli, media, pengguna dan Redis setelah perpindahan folder. |
| 10 | Tunnel | Menunggu akun pemilik | Jalankan tes HTTPS origin unik di tunnel uji yang disiapkan pemilik. Verifikasi sesudah reboot dan pencabutan token. |
| 11 | Tailscale | Menunggu tailnet uji | Pakai auth key sekali pakai di tailnet uji. Periksa identitas node, konektivitas peer dan state setelah restart. |
| 12 | Deploy | Draf saat pull, jurnal sesudah up, putus saat uninstall, verifikasi residu dan konflik TCP serta UDP | Uji pemutusan tepat setelah up sebelum metadata tercatat, kegagalan parsial saat menghapus data, dan pengulangan pada vendor. |
| 13 | Daya | SQLite dan tiga fase arsip. Systemd restart dan poweroff | Boot dengan HOME nyata terlambat, berubah UUID atau tidak tersedia. Cek Docker mendahului panel, database menunggu media, semua layanan berhenti sesuai niat. |
| 14 | Docker | Dua restart dockerd dengan socket khusus dan stop manual | Uji rootless, live-restore, penghentian eksternal dan restart saat socket tidak tersedia. |
| 15 | Pertukaran | Kedua sisi pertukaran lulus di dua pasang boot | Selesai untuk kriteria VM. TestBootExchange45 memeriksa hash kedua pohon, status berhenti, identitas dan penolakan pengulangan. Salinan lama tetap ada. |
| 16 | Listrik fisik | Tidak tersedia perangkat | Uji rangkaian berulang pada drive eksternal, UPS dan ARM64 fisik. Tinjau jurnal filesystem dan integritas DB sesudah setiap siklus. |
| 17 | NAS | Dua guest NFS dan SMB, putus saat transfer 128 MiB, cek versi lama dan retry | Uji putus lama, penuh, read-only, cabut mount, putus saat fsync dan autentikasi ulang. Pastikan versi baik tetap utuh. |
| 18 | Backup | Pemutusan saat backup, pengaturan retensi di browser | Uji retensi, jadwal bertabrakan, perubahan zona, sumber putus, replikasi beberapa volume dan pembatalan selama transfer panjang. |
| 19 | Restore | Ekstraksi, sinkronisasi dan pemeriksaan identitas | Ukur waktu respons sebelum 202, tunggu kunci modul, pembatalan di seluruh fase, efek sesi habis, dan rekonsiliasi job sesudah reboot. |
| 20 | SQLite | Putus saat transaksi dan pemeriksaan ulang | Uji WAL besar, sidecar, filesystem rusak, interupsi saat publikasi penanda kepemilikan, ekspor dan editor sesuai izin kontrak. |
| 21 | PostgreSQL | PostgreSQL 17.12, transfer dan restore, pratinjau 26 baris | Matriks grant per skema, pemilik, koneksi aktif, impor gagal parsial, skema non-public dan editor sesuai kontrak. |
| 22 | MySQL dan MariaDB | MySQL 8.4.5 dan MariaDB 11.8.9 di VM, hak dan restore | Uji tiap mesin pada versi katalog, grant parsial, akun host lain, karakter non-ASCII, restore ke target berkonflik dan migrasi. |
| 23 | MongoDB | MongoDB 7.0.14 ekspor, transfer dan restore | Uji koleksi besar, indeks, batas BSON, editor dan peran. Periksa isi sesudah impor terputus. |
| 24 | Redis | Redis 8.0.2, tiga tipe key, ACL, transfer dan restore | Uji perubahan oleh admin lain tepat sebelum EXEC, FILE gagal saat restart dan CLIENT KILL ditolak. Perlu prosedur rekonsiliasi tanpa menimpa perubahan luar. |
| 25 | Database bawaan | Enam mesin terpisah. Stack vendor belum diulang | Audit pemisahan akun dan data tiap stack, kelola tabel atau koleksi serta editor baris hanya sesuai metode yang disetujui. |
| 26 | Files | Paginasi 99.999 entri dan sampel heap Chromium | Uji pergantian USB saat preview atau unduh, mount bersarang dan perubahan direktori saat paginasi. |
| 27 | Keamanan | Penolakan lintas sesi, pencabutan PTY dan autentikator virtual | Validasi sertifikat LAN tepercaya, WebAuthn fisik, timeout simultan SSE, WSS dan unduhan, serta pemeriksaan privasi log. |
| 28 | Instalasi | Upgrade langsung v48 ke v52 di ARM64 emulasi. Upgrade berantai v49 ke v51, rollback sampai v49 dan upgrade langsung pada kedua arsitektur | Uji upgrade berantai pada unit aktif dari biner resmi lama, rollback biner dan state, installer ARM64 fisik dan publikasi pembaruan. |
| 29 | API | v52 mengulang 118 permintaan pada tiap arsitektur. 12 bukti positif tambahan dari v50 di VM untuk 118 operasi kumulatif | Uji setiap pasangan melalui autentikasi penuh, UI, konflik, konfirmasi dan pembacaan ulang setelah restart. Cek izin daya pada unit pengguna biasa. |
| 30 | Performa | Startup, enam siklus tiga tab, SSE, FD dan thread | Uji beberapa hari dengan puluhan tab buka/tutup, penghentian goroutine, puncak RAM selama restore, cache, startup dingin dan beban ARM terbatas. |
