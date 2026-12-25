# Home Labs v43 · Pengujian 21 Desember 2026

Paket uji berbasis Home-Labs-Project-v42.zip. SHA256 arsip sumber `6e2d3e9cbebb0caceeca1c8ee7ef04f73a55cffa14a48d1a753c488b41c2188e`. Pemeriksaan awal checksum dan sidik progress lulus. Lihat [audit per fitur](AUDIT-FITUR-v43.md), [status HTTP](CAKUPAN-v43.md) dan [layar](visual-v43/README.md).

## Uji instalasi Docker

VM Linux AMD64 terpisah dengan Docker 27.5.1 dan Compose 2.39.4 menjalankan TestVendor41 menggunakan handler Go dan Docker Engine nyata. Registry loopback berisi lapisan yang diambil dari Docker Hub dan GHCR serta diverifikasi terhadap digest versi tersemat. Nama registry disesuaikan dalam tes. Uji tidak mengukur kecepatan unduh Internet dari VPS. Proses menggunakan emulasi QEMU TCG. Setiap percobaan memulai instalasi pada direktori data dan state baru, dengan cache image yang dapat digunakan kembali. Pengujian berhenti jika daemon berisi container.

Percobaan awal terputus ketika mengekstrak image Immich. Kedua pengujian berikutnya terhenti selama inisialisasi, sebelum ada hasil lengkap. VM dibuat aktif kembali, stack uji sebelumnya dilepas dan pengujian diulang dari volume aplikasi baru. Dalam percobaan terpisah, microservices Immich gagal memuat binding native. Ukuran dan SHA256 modul di disk guest identik dengan berkas dari lapisan registry. Pemeriksaan pemuatan langsung melalui pekerja Node menunjukkan libvips.so.42 tidak ditemukan. Cache pustaka /etc/ld.so.cache dalam salah satu lapisan hasil ekstraksi berukuran nol byte sesudah interupsi, sedangkan berkas asli dalam image berukuran 13.455 byte. Menambah memori guest saja tidak menyelesaikannya. Pengujian bersih memakai disk baru dan menarik ulang image. Hasil inspeksi lapisan baru menunjukkan ukuran cache kembali 13.455 byte. Jangan gunakan ulang cache Docker yang rusak.

Pada Paperless-ngx, migrasi, pembuatan admin dan pemeriksaan Django berhasil. Inisialisasi awal memerlukan 479 detik. Worker web dan antrean masih mulai saat toleransi pertama habis. Compose melaporkan unhealthy dan panel menolak pemasangan setelah 704 detik. Konfigurasi baru memeriksa 127.0.0.1 port 8000, memberi batas 30 detik untuk curl, 35 detik per pemeriksaan Docker dan masa awal 900 detik. Pemeriksaan dapat berhasil lebih awal. Batas pekerjaan keseluruhan tetap 32 menit.

### Immich · lulus

Instalasi pada VM dengan disk baru, volume kosong dan registry lokal. Waktu mengikuti jurnal pekerjaan di guest. Pada detik 1 panel mulai mengunduh, detik 467 menjalankan layanan, detik 727 memeriksa HTTP dan detik 728 menulis status Terpasang. Keempat layanan app, database, redis dan immich-machine-learning berstatus healthy. GET /api/server/ping pada port 19241 dari host Docker menghasilkan HTTP 200. Tidak ada restart manual atau percobaan ulang otomatis dalam siklus ini. Permintaan rencana pelepasan diterima, DELETE terkonfirmasi menghasilkan 204 dan direktori instalasi hilang. TestVendor41 lulus dalam 741,32 detik. Bukti tidak mencakup unggah koleksi foto, inferensi ML, login LAN atau beban jangka panjang.

Pemulihan otomatis satu kali saat kode keluar 1 bersifat terbatas pada dua pola log. TestMigration43 memeriksa pengenalan tanda dan penolakan kondisi berisiko. Keberhasilan jalur pemulihan ini pada kegagalan vendor tidak terbukti oleh siklus bersih. Cache Docker yang rusak perlu diperbaiki terpisah. Panel tidak menghapus image maupun data pengguna secara otomatis.

### Paperless-ngx · lulus

Instalasi ulang pada volume data baru dengan image Docker tersimpan dari registry lab. Panel tetap memanggil Compose pull. Jurnal pekerjaan mencatat proses mulai menjalankan layanan pada detik 2. Migrasi, pembuatan administrator, pengecekan Django dan inisialisasi internal selesai dalam 503 detik menurut log aplikasi. Pada detik 703 panel memeriksa HTTP dan identitas layanan. Status Terpasang tercatat pada detik 704. Ketiga layanan app, database dan redis berstatus healthy. GET ke port loopback 19241 mencapai HTTP 200. Tidak ada restart manual. Rencana pelepasan dan DELETE terkonfirmasi berhasil dengan status 204 dan direktori instalasi hilang. TestVendor41 lulus dalam 722,60 detik. Percobaan membaca log setelah pelepasan mengembalikan container tidak ditemukan karena sudah dihapus.

Kedua siklus vendor memakai handler Go tanpa menjalankan browser di dalam VM. Tes Paperless-ngx memakai pembuatan kata sandi acak untuk kompatibilitas klien lama. Pengiriman kata sandi pilihan lewat panel diuji terpisah. Durasi uji bukan jaminan waktu pemasangan pada perangkat lain. VM memakai kompilasi pengujian v43 saat pengembangan. Perubahan selanjutnya di luar alur sukses mencakup diagnosis galat dan pilihan jadwal. Jalur pemulihan setelah boot fisik belum diuji untuk kedua aplikasi.

## Bukti pengujian lokal

| Area | Pengujian dan batas |
|---|---|
| Backend | Go 1.24.6, seluruh paket, race dan vet. Pemeriksaan Compose untuk 27 resep, tes identitas volume, jurnal, izin, proteksi dan konflik data. Tes bersyarat dijalankan terpisah sesuai lingkungan. |
| Frontend | vue-tsc, build Vite, Chromium di HP emulasi dan desktop. Pengaturan, navigasi, filter, pilihan sumber, formulir, terminal dan log pekerjaan. Uji slider Custom pada panel.py memakai opsi pengujian, tanpa deploy Docker dari Chromium. |
| Paperless-ngx | Chromium memeriksa penolakan kata sandi singkat, kegagalan socket nyata saat validasi, ketiadaan rahasia pada respons dan pengosongan saat keluar dari halaman. TestInitialPassword43 memeriksa pemisahan kata sandi di konfigurasi. Login ke antarmuka vendor menggunakan nilai pilihan pengguna belum diuji. |
| SQLite dan Files | TestBrowser41 membuka volume sementara, membuat database, mencari dan mengurutkan data, membatalkan penghapusan, membuat dan memverifikasi cadangan, memulihkan ke nama baru dan membaca isinya. Pratinjau dan unduh Files serta penolakan akses ke backup diperiksa. TestPreview43 menguji pengurutan numerik dan pencarian literal. |
| Lima server database | PostgreSQL 17 dan Redis pada loopback melalui TestEngines, MariaDB dan MySQL 8.4.13 melalui TestLab35SQL, MongoDB 7.0.14 melalui TestMongoLab. Dump, impor, pembacaan setelah restore, penolakan duplikasi dan siklus transfer privat. Server berjalan terpisah dari VM vendor. |
| Backup | TestRestore42 menguji folder kosong bertingkat, berkas dan preferensi. TestWeekly43 menguji ketujuh hari, jadwal lama, pergantian hari, duplikasi dan jeda tanpa sumber. TestArchive43 menolak jalur ganda, keluar direktori dan benturan tipe. Pembatalan serta retensi diuji terpisah. |
| Terminal | TestSessionPTY memeriksa shell lokal, ukuran jendela dan penutupan sesi. Chromium memeriksa pencarian, dropdown, Escape dan minimalkan. |
| Akses | Setup, login dan logout, TLS localhost, sesi, TOTP dan passkey virtual. HTTP untuk 118 pasangan metode dan jalur pada biner AMD64 serta ARM64 melalui qemu-aarch64. Respons sukses dan penolakan dipisahkan pada tabel cakupan. |
| Instalasi Linux | Akun Linux sementara, instalasi, upgrade biner v42 asli ke v43, konflik salinan lama, pengulangan, login dengan akun yang sama, preferensi dan pelepasan tanpa menghapus state. Kedua arsitektur, termasuk Python ARM64 di emulasi. Pembuatan unit diuji tanpa memulai systemd host. |
| Visual | 14 HTML tingkat atas dan 20 HTML arsip dibuka di Chromium. Perbandingan 14 keadaan masing-masing pada lebar 360, 768 dan 1366 piksel. Dashboard juga diperiksa pada 320, 639, 640, 1024 dan 1920. Perbedaan terlihat pada Custom, katalog, tampilan tanpa volume dan keadaan layanan. Belum semua modal atau detail dibandingkan. |

## Cara mengulang

Di akar proyek dengan Node, Go, Chromium, Playwright dan dependensi terkait tersedia, jalankan pemeriksaan berikut. Tetapkan CHROMIUM bila browser dikelola di luar Playwright. HL_TEST_COMPOSE dapat diarahkan ke executable plugin Docker Compose.

```bash
sha256sum -c SHA256SUMS
bash tools/cek-komentar.sh
bash tools/cek-progress.sh
go test -count=1 ./...
go vet ./...
go test -race -count=1 ./...
HL_BROWSER41=1 go test -count=1 -run '^TestBrowser41$' ./internal/httpapi
python3 tests/e2e/api41.py
python3 tests/e2e/panel.py
python3 tests/e2e/https.py
python3 tests/e2e/passkeys.py
python3 tests/e2e/visual41.py
python3 tests/e2e/install.py
python3 tools/cek-registry.py --config
```

Gunakan satu VM sekali pakai per perintah di bawah. Sesuaikan socket. Uji menghapus instalasi uji setelah konfirmasi. Jangan arahkan ke server pengguna.

```bash
HL_LAB_DOCKER=1 HL_DOCKER_SOCKET=/var/run/docker.sock bash tools/uji-resep.sh immich
HL_LAB_DOCKER=1 HL_DOCKER_SOCKET=/var/run/docker.sock bash tools/uji-resep.sh paperlessngx
```

## Batas

Hasil v42 untuk SMB, NFS, pemadaman VM, systemd, Custom multi-container dan PTY container tercatat di [laporan sebelumnya](UJI-v42.md). Belum diulang di v43. Belum ada uji perangkat Armbian, NAS fisik, UPS, keyboard Android, sertifikat LAN tepercaya, akun Cloudflare Tunnel atau Tailscale. Pemulihan seluruh stack aplikasi dari arsip, paritas lengkap HTML, editor data lintas mesin dan uji positif semua endpoint masih terbuka. Tidak ada perubahan pada VPS pengguna.

## Verifikasi paket

Arsip pemeriksaan diekstrak ke direktori baru. Pemeriksaan ZIP, checksum, sidik proyek dan komentar lulus. Sebanyak 34 HTML acuan sama per byte dengan v42. Tes Go semua paket, race, vet, Chromium, enam mesin database, 118 respons HTTP, installer dan upgrade kedua arsitektur diulang dari ekstraksi. npm ci offline, vue-tsc, Vite dan kompilasi Go dua arsitektur menghasilkan ulang aset dan biner dengan checksum yang sama. Tangkapan layar terakhir berasal dari pengujian ini. Hasil VM berasal dari kompilasi pengujian saat pengembangan. Perubahan laporan dan gambar setelah itu diperiksa kembali dalam paket akhir.
