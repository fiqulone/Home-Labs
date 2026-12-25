# Home Labs v45 · Pengujian 21 Desember 2026

Paket diteruskan dari Home-Labs-Project-v44.zip dengan SHA-256 `d84d5ea0ddf0409385e0616e56303f67b12777e3a1517e77622ec0158fb49b51`. Checksum dan penanda progres awal cocok. Seluruh percobaan memakai data lab.

## Pengujian baru

- VM QEMU Linux AMD64 dengan Docker 27.5.1 dan Compose 2.39.4. Dua layanan menjalankan BusyBox dengan bind terpisah. Jalur normal TestStackRestore44 juga lulus tanpa pemutusan. Uji menolak jurnal rusak dan menjaga layanan tetap berhenti ketika pertukaran belum terjadi. Setelah pertukaran kedua, direktori disinkronkan lalu proses VM dihentikan secara paksa dengan SIGKILL sebelum catatan resume baru tersimpan. VM dinyalakan kembali dari disk yang sama. TestBootExchange45 memanggil fungsi rekonsiliasi secara langsung. Identitas folder aktif dan salinan cocok, isi dibaca, dua container tetap berhenti, penanda dibersihkan dan pengulangan ditolak. Ini tidak membuktikan autostart systemd atau keselamatan pada semua titik pemadaman.
- TestRetention45 memakai SQLite asli. Pilihan tidak valid ditolak, pengaturan awal diterapkan dan jadwal lama dipertahankan. Versi terproteksi dan versi yang diubah tetap ada. Hanya salinan sehat berlebih yang terhapus. TestProgress45 membaca hitungan byte pada jurnal, memastikan hitungan kembali ke nol pada tahap berikutnya dan penulisan berhenti ketika dibatalkan.
- Redis di loopback memeriksa pembuatan List serta Set, TTL, jumlah anggota, nama bentrok, kursor salah, penolakan tipe asing dan penghapusan terkonfirmasi. Redis 8.0.2 memeriksa ukuran halaman dan ACL akun sementara dengan GET pada satu key, penolakan SET serta penolakan kedua perintah di luar cakupan. Tidak ada key dibuat selama pemeriksaan. Chromium memakai profil PostgreSQL dan Redis sungguhan. Pada ekstraksi pertama pemeriksaan jumlah anggota dilakukan terlalu dini. Tes kini menunggu pola angka dengan unit B dan jumlah anggota secara eksplisit. Tiga tipe Redis dibuat dan dibaca melalui Vue. Retensi 14 disimpan lalu dibaca dari halaman serta API. Pratinjau PostgreSQL 25+1 baris diuji pada 360, 768 dan 1366 piksel.
- Tidak ada koneksi ke VPS pengguna. Uji vendor menggunakan kompilasi tes Go selama pengembangan, registry lokal di VM dengan image terkunci dan direktori data baru. Panel produksi di dalam ZIP dibangun terpisah. Hasil vendor dicatat di bawah.

## Hasil vendor

Paperless-ngx lulus TestVendor41 dalam 830,69 detik pada VM AMD64 dengan cache image dan data aplikasi baru. Ketiga layanan sehat, HTTP 200 tanpa restart manual. Login berhasil. Dokumen teks diindeks. PNG uji dengan teks HOME LABS diproses lewat OCR dan teks itu ditemukan di hasil API. Kedua unduhan asli cocok byte demi byte. Pelepasan dengan konfirmasi lulus. Pengujian tidak mengukur akurasi OCR bahasa Indonesia atau dokumen lain.

Immich pada percobaan awal memakai disk baru dan image yang diambil ulang. Proses QEMU dihentikan sebelum layanan utama sehat. Penyebab penghentian tidak dipastikan. Uji diulang terpisah pada disk lab yang sama dengan cache image, setelah menurunkan stack percobaan sebelumnya. Instalasi memakai direktori data baru. TestVendor41 lulus dalam 517,29 detik. Empat layanan sehat, HTTP 200 tanpa restart manual dalam instalasi yang lulus. Pendaftaran admin dan login berhasil, PNG terkirim, unduhan asli identik. Setelah impor awal 230.104 catatan lokasi, API memberikan pratinjau JPEG 128 × 128 yang berbeda dari berkas asli. Pelepasan dengan konfirmasi lulus tanpa sisa direktori aplikasi. Pengujian ini tidak mencakup pengenalan wajah atau pengunduhan model.

Biner tes kedua aplikasi dikompilasi sebelum perubahan terakhir pada modul pemulihan, Redis, jadwal dan Vue. Alur deploy kedua vendor tidak diubah sesudah uji. Uji instalasi dari registry publik secara langsung pada biner produksi ZIP dan ARM64 fisik tetap terbuka.

## Regresi
| Area | Pengujian dan batas |
|---|---|
| Backend | Go 1.24.6, seluruh paket, race dan vet. Pemeriksaan Compose untuk 27 resep, tes identitas volume, jurnal, izin, proteksi dan konflik data. Tes bersyarat dijalankan terpisah sesuai lingkungan. |
| Frontend | vue-tsc, build Vite, Chromium di HP emulasi dan desktop. Pengaturan, navigasi, filter, pilihan sumber, formulir, terminal dan log pekerjaan. Uji slider Custom pada panel.py memakai opsi pengujian, tanpa deploy Docker dari Chromium. |
| Paperless-ngx | Chromium memeriksa penolakan kata sandi singkat, kegagalan socket nyata saat validasi, ketiadaan rahasia pada respons dan pengosongan saat keluar dari halaman. TestInitialPassword43 memeriksa pemisahan kata sandi di konfigurasi. Lihat hasil vendor. |
| SQLite dan Files | TestBrowser41 membuka volume sementara, membuat database, mencari dan mengurutkan data, membatalkan penghapusan, membuat dan memverifikasi cadangan, memulihkan ke nama baru dan membaca isinya. Pratinjau dan unduh Files serta penolakan akses ke backup diperiksa. TestPreview43 menguji pengurutan numerik dan pencarian literal. |
| Lima server database | PostgreSQL 17 dan Redis pada loopback melalui TestEngines, MariaDB dan MySQL 8.4.13 melalui TestLab35SQL, MongoDB 7.0.14 melalui TestMongoLab. Dump, impor, pembacaan setelah restore, penolakan duplikasi dan siklus transfer privat. Server berjalan terpisah dari VM vendor. |
| Backup | TestRestore42 menguji folder kosong bertingkat, berkas dan preferensi. TestWeekly43 menguji ketujuh hari, jadwal lama, pergantian hari, duplikasi dan jeda tanpa sumber. TestArchive43 menolak jalur ganda, keluar direktori dan benturan tipe. Pembatalan serta retensi diuji terpisah. |
| Terminal | TestSessionPTY memeriksa shell lokal, ukuran jendela dan penutupan sesi. Chromium memeriksa pencarian, dropdown, Escape dan minimalkan. |
| Akses | Setup, login dan logout, TLS localhost, sesi, TOTP dan passkey virtual. HTTP untuk 118 pasangan metode dan jalur pada biner AMD64 serta ARM64 melalui qemu-aarch64. Respons sukses dan penolakan dipisahkan pada tabel cakupan. |
| Instalasi Linux | Akun Linux sementara, instalasi, upgrade langsung biner resmi v40, v41, v42, v43 dan v44 ke v45, konflik salinan lama, pengulangan, login dengan akun yang sama, preferensi dan pelepasan tanpa menghapus state. Kedua arsitektur, termasuk Python ARM64 di emulasi. Pembuatan unit diuji tanpa memulai systemd host. |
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
HL_TEST_PROCESSING=1 HL_TEST_CONTENT=1 HL_LAB_DOCKER=1 HL_DOCKER_SOCKET=/var/run/docker.sock bash tools/uji-resep.sh immich
HL_TEST_OCR_PNG=/lab/pindai.png HL_TEST_CONTENT=1 HL_LAB_DOCKER=1 HL_DOCKER_SOCKET=/var/run/docker.sock bash tools/uji-resep.sh paperlessngx
```

## Mengulang pengujian

- Untuk OCR siapkan PNG teks hitam di atas putih dengan tulisan HOME LABS berukuran besar. Gunakan arsip sementara tanpa data pribadi. Jalur PNG di atas dibaca oleh proses uji.
- Di VM sekali pakai dengan Docker kosong siapkan image lokal homelabs-test:local berisi /bin/busybox statis. Jalankan `HL_LAB_RESTORE44=1 HL_DOCKER_SOCKET=/var/run/docker.sock go test -count=1 -v -run '^TestStackRestore44$' ./internal/httpapi`. Uji biasa mencakup kedua susunan folder. Untuk pemadaman gunakan VM khusus dengan /lab di disk persisten, TMPDIR=/lab dan HL_CUT45=1. Saat CABUT45 muncul, matikan hanya VM lab secara paksa. Setelah boot dari disk yang sama, pastikan Docker sudah siap lalu jalankan `TMPDIR=/lab HL_REBOOT45=1 HL_DOCKER_SOCKET=/var/run/docker.sock go test -count=1 -v -run '^TestBootExchange45$' ./internal/httpapi`. Gunakan VM sekali pakai baru untuk setiap percobaan.
- Untuk Chromium buat PostgreSQL terisolasi dengan akun tester dan database hl_demo. Isi satu tabel public.sample memakai `CREATE TABLE sample AS SELECT n AS id, 'dokumen ' || n AS nama FROM generate_series(1,26) AS n`. Tetapkan HL_TEST_PASSWORD, HL_TEST_PG_PORT dan HL_TEST_REDIS_PORT untuk dua server lab di loopback dengan kata sandi uji sementara yang sama. Jalankan `python3 tests/e2e/postgres44.py`. Redis opsional, tiga key tes memakai TTL 120 detik.

## Batas

SMB, NFS, systemd dan PTY container mengacu pada [uji v42](UJI-v42.md). Belum diulang pada v45. Belum ada Armbian fisik, NAS fisik, UPS, keyboard Android, sertifikat LAN tepercaya atau akun Cloudflare Tunnel dan Tailscale. Pemadaman sebelum sinkronisasi, media rusak, pemulihan pengguna non-root pada semua vendor, dan paritas semua detail visual belum terverifikasi. Jumlah rute tidak membuktikan kelengkapan setiap operasi.
