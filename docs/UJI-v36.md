# Home Labs v36 · 20 Desember 2026

Paket uji lokal untuk Linux AMD64 dan ARM64. [Panduan](../MULAI.md) · [Cakupan API](CAKUPAN-v36.md) · [Riwayat pengujian daya v35](UJI-v35.md)

## Hasil dan batas pengujian

| Bagian | Yang diperiksa | Yang masih perlu dibuktikan |
|---|---|---|
| Katalog | 27 templat dari 28 entri. Qucloud tetap Segera. Compose v2.36.2 menerima konfigurasi dengan nilai uji dan digest pengganti. | Unduh, jalankan, cek kesehatan, izin folder, pembaruan dan uninstall setiap aplikasi pada kedua arsitektur. |
| NAS | NFS 4.1 di VM Linux dengan server dan klien pada loopback. Registrasi, salinan SQLite dan pemulihan menghasilkan nilai 36. | SMB, perangkat NAS fisik, koneksi putus, ruang habis dan penggantian drive. |
| SQL | Ekspor dari PostgreSQL 17, MySQL 8.4 dan MariaDB 10.11 memakai utilitas masing-masing. ZIP dibaca kembali. | Impor ke server baru, pembandingan data, role dan objek khusus. |
| MongoDB dan Redis | MongoDB 7 dan Redis 7.4 aktif. Pembuatan dan pembacaan arsip data uji. | Pemulihan indeks dan TTL pada server baru, pengujian beban serta perubahan selama proses. |
| Panel | Chromium desktop dan ponsel untuk alur Files, SQLite, arsip Files, tujuan backup, jadwal, TOTP dan terminal. | Pemeriksaan tiap keadaan layar terhadap HTML terkunci, perangkat Android dan autentikator fisik. |
| Daya | Mekanisme boot dan jurnal dari v35 dipertahankan. | Pemadaman saat menulis ZIP atau NAS, UPS dan Armbian fisik. |

## Menyiapkan aplikasi

Gunakan mesin uji terisolasi, HOME yang sudah terdaftar dan akun panel yang sudah selesai disiapkan. Periksa [daftar layanan dan mount](../internal/httpapi/recipes.json). Socket Docker memberi kewenangan luas pada host. Batasi akses panel. Jangan membuka port panel langsung ke internet.

Untuk memilih satu aplikasi, jalankan dari akar paket dengan akun Linux panel dan Docker CLI yang dapat membaca registry. Tambahkan opsi `--state` pada alat persiapan jika direktori state berbeda.

```bash
python3 tools/prepare-app.py jellyfin
HL_DOCKER_SOCKET=/var/run/docker.sock ./homelabs
```

Alat memilih manifest Linux sesuai arsitektur host dan menyimpan digest di recipes/ID.lock dalam state. Periksa digest terhadap penerbit sebelum memasang. Tag dapat berubah ketika alat dijalankan ulang. Buka Aplikasi, pilih entri, periksa port, lalu pasang dan tinjau hasil deploy. Periksa UID, GID dan akses tulis setiap direktori sebelum memakai data penting.

Opsi `HL_CATALOG=1` menggunakan digest bawaan untuk 24 dari 31 referensi image saat tidak ada file lock. Immich, Paperless-ngx, Home Assistant, qBittorrent dan WireGuard memerlukan resolusi tambahan melalui alat persiapan. Ketersediaan juga bergantung pada parameter berikut yang dibaca saat membuat lock.

| ID | Variabel lingkungan atau opsi |
|---|---|
| cloudflaretunnel | HL_TUNNEL_TOKEN |
| tailscale | HL_TS_AUTHKEY |
| wireguard | HL_WG_HOST dan opsi --net-admin setelah memeriksa kebutuhan NET_ADMIN |
| phpmyadmin | HL_PMA_HOST |
| pgadmin4 | HL_PG_EMAIL |

Simpan rahasia secara privat. File lock, compose.yaml dan arsip aplikasi bisa memuat token atau kata sandi tanpa enkripsi. Port lokal memerlukan konfigurasi jaringan terpisah untuk akses LAN, DNS dan VPN. Jangan menganggap layanan siap hanya karena status container running.

## Menambahkan NAS

Pasang ekspor NFS atau SMB sebagai mount khusus di Linux terlebih dahulu. Kelola kredensial melalui sistem operasi. Akun panel memerlukan akses tulis, sinkronisasi, pembacaan kembali dan publikasi berkas tanpa menimpa. Hentikan panel saat mendaftarkan mount. Gunakan lokasi state yang sama dengan layanan.

```bash
findmnt --mountpoint /mnt/arsip
./homelabs -register-nas arsip=/mnt/arsip
```

Jalankan kembali panel dengan konfigurasi biasa. Di Backup → Pengaturan Backup pilih arsip, beri nama, tambah dan uji. Coba buat cadangan kecil, pilih salinan tujuan, verifikasi dan pulihkan ke nama baru. Bandingkan hasil sebelum menjadwalkan data nyata. Panel tetap membuat arsip utama di HOME. Simpan state secara terpisah karena memuat metadata verifikasi. Mount yang macet dapat menahan operasi panel.

## Memilih sumber dan memulihkan

Pilih Backup → Buat, tentukan satu sumber, periksa tujuan dan tekan Mulai backup. Jadwal menggunakan WIB. Hentikan penulisan ke sumber sebelum mencadangkan untuk memperoleh hasil konsisten. ZIP menyimpan berkas biasa, tanpa symlink, mount turunan, ACL atau jaminan pemulihan pemilik berkas. Arsip tidak dienkripsi.

| Sumber | Isi dan prasyarat |
|---|---|
| SQLite | Salinan database. Pulihkan langsung dengan nama database baru. |
| Files | Berkas di /HOME/Files. Maksimal 100.000 berkas untuk pemindaian direktori. |
| Pengaturan | Preferensi, jadwal, tujuan dan pengaturan tampilan atau notifikasi yang tersimpan. Akun dan kunci tidak termasuk. |
| Aplikasi | Direktori instalasi terkelola. Hentikan semua container proyek dahulu. Data di luar direktori harus dicadangkan terpisah. |
| Container | compose.yaml saja. Image dan data volume tidak termasuk. |
| PostgreSQL | pg_dump -Fc tanpa owner dan ACL. Periksa isi dengan pg_restore --list. |
| MySQL dan MariaDB | SQL dari mysqldump atau mariadb-dump sesuai mesin. Gunakan utilitas yang cocok dengan server. |
| MongoDB | BSON per koleksi. Indeks dan pengguna perlu dikelola terpisah. |
| Redis | JSONL berisi DUMP dan TTL untuk kunci hl_* saja. Tidak mencakup seluruh instans. |

Selain SQLite, backup database memakai profil pengelola lokal yang diizinkan melalui HL_DB_ENDPOINTS. Pilih database berawalan hl_ untuk SQL atau MongoDB. Pastikan utilitas SQL tersedia di PATH proses panel.

Pulihkan salinan ZIP mengekstrak berkas ke /HOME/restore/NAMA_BARU. Bandingkan hasil dengan sumber dan lakukan impor pada lingkungan terpisah. Panel belum mengimpor otomatis ke server aktif, mengaktifkan ulang aplikasi dari ZIP atau memulihkan seluruh host. Jangan hapus sumber sebelum menguji pemulihan secara menyeluruh.
