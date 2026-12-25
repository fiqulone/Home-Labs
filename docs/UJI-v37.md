# Home Labs v37 · 20 Desember 2026

Paket uji Linux. Ikuti [MULAI](../MULAI.md) untuk registrasi dan [panduan v36](UJI-v36.md) untuk prasyarat tiap aplikasi, format arsip serta mount NAS. Bagian pemulihan di bawah menggantikan batas ekstraksi v36.

## Impor otomatis dari Backup

1. Gunakan profil pengelola lokal yang diizinkan di HL_DB_ENDPOINTS. Sediakan utilitas dari vendor yang sesuai di PATH layanan. Gunakan hanya arsip tepercaya karena dump SQL dapat memuat perintah yang dijalankan dengan hak pengelola. Simpan state dan arsip secara privat.
2. Aktifkan HL_DB_RESTORE=1 pada proses panel untuk mengizinkan impor. Tanpa opsi ini ekstraksi ZIP tetap tersedia. Sediakan ruang untuk salinan ZIP, hasil ekstraksi dan data tujuan.
3. Pilih Backup → Cadangan → arsip database → Impor otomatis. Isi nama baru seperti hl_salinan, tinjau profil dan tujuan, kemudian ketik ID cadangan. Panel memeriksa hash, struktur ZIP serta konfirmasi yang berlaku dua menit. Jangan tutup layanan saat impor berjalan.
4. Bandingkan hasil sebelum mengalihkan aplikasi. Jika terputus, periksa jurnal dan tujuan secara manual. Sebagian objek mungkin sudah dibuat. Panel tidak menghapus tujuan parsial atau mengulangi impor saat boot.

| Mesin | Hasil uji dengan server aktif | Batas |
|---|---|---|
| PostgreSQL | pg_dump dan pg_restore, nilai 37 dibaca kembali. Impor HTTP dan penolakan token kedua lulus. | Database baru, tanpa pemulihan owner dan ACL. |
| MySQL dan MariaDB | mysqldump dan mysql, mariadb-dump dan mariadb. Jumlah baris diperiksa setelah impor ke database baru. | Gunakan klien yang cocok. Dump tabel bukan salinan seluruh instans. |
| MongoDB | Koleksi BSON dipulihkan dan dokumen diperiksa. | Indeks khusus, izin dan opsi koleksi perlu diatur ulang. |
| Redis | RESTORE ke awalan baru, nilai dan sisa TTL diperiksa. | Hanya kunci terkelola hl_ yang masih berlaku. Nama hasil maksimal 49 karakter. Kunci lama tidak ditimpa. |

Kelima uji menolak impor kedua ke tujuan yang sama. Uji empat mesin selain PostgreSQL memanggil fungsi impor langsung. Pemulihan SQLite tetap memakai nama baru. Arsip Files, aplikasi dan konfigurasi tetap diekstrak ke /HOME/restore/.

## Katalog dan Docker

Jalankan setelah setup dengan akun panel. Periksa izin direktori, kredensial dan persyaratan jaringan di [panduan resep](UJI-v36.md). Gunakan Docker CLI pada host yang sama dengan panel.

```bash
python3 tools/prepare-app.py all
```

Perintah mencoba menyiapkan semua resep dan melaporkan ID yang gagal. Lock lama dilewati. Tambahkan --pull untuk mengunduh image baru saat persiapan. Gunakan satu ID untuk membuat ulang lock tertentu. WireGuard memerlukan izin eksplisit --net-admin. Hindari menaruh token di riwayat shell. Setelah meninjau digest, pasang dari panel satu per satu dan pilih port yang tersedia. Periksa konflik port tambahan, termasuk port DNS 1053 yang dipakai Pi-hole dan AdGuard Home. Jangan menjalankan kedua pemetaan yang sama bersamaan.

Sebanyak 27 templat lolos validasi Docker Compose dengan parameter uji. Qucloud tetap Segera. Uji persiapan massal memakai respons manifest simulasi. Docker Engine 27.5.1 di VM menjalankan image uji lokal. Tujuh referensi GHCR atau LSCR belum tersedia dalam snapshot digest. Instalasi penuh seluruh image vendor, konektivitas VPN, DNS, UID dan GID nyata belum terverifikasi. Pemeriksaan UDP serta kesehatan database berlaku pada instalasi baru.

## Penyimpanan dan daya

SMB 3.1.1 diuji dengan klien CIFS dan server ksmbd dalam satu VM Linux terisolasi. Registrasi, salinan SQLite, ZIP Files, verifikasi dan pembacaan kembali lulus. Uji memakai share sementara tanpa autentikasi. Untuk NAS nyata gunakan mount terautentikasi yang dikelola Linux dan batasi akses ke akun panel. NAS fisik, autentikasi domain dan jaringan putus belum diuji.

Uji pemadaman mematikan proses VM saat transaksi MySQL dan MariaDB terbuka. Setelah reboot, nilai tersimpan 35 tetap ada, penambahan 77 yang belum dikomit tidak masuk. HOME yang terlambat dan volume hanya baca ditahan. Jurnal terputus dikenali, salinan SQLite pulih, layanan aktif kembali berjalan dan layanan yang sengaja dihentikan tetap berhenti. Pemeriksaan kesiapan berlanjut setelah 16 kali percobaan dan percobaan start tetap dibatasi per boot. UPS, listrik fisik, RAID dan ARM64 fisik belum diuji.

## Antarmuka dan rilis

Panel menampilkan tinjauan deploy serta pilihan ekstraksi atau impor dan konfirmasi tujuan. Chromium menguji alur panel desktop dan ponsel. Kesesuaian tiap layar dengan seluruh HTML terkunci dan konfirmasi impor lewat perangkat nyata belum dibuktikan. Lihat [cakupan](CAKUPAN-v37.md) untuk batas per rute.
