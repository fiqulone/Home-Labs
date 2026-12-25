# Home Labs v44 · Pengujian 21 Desember 2026

Dasar Home-Labs-Project-v43.zip, SHA-256 `14701a6bd7bf5c5db17cf34dbfeb7a2a4dc92d2233b0726cf145d103fb04a15e`. Checksum sumber dan penanda progres lulus. Pengujian memakai direktori sementara atau VM lab. Tidak ada akses VPS pengguna.

## Bukti Docker dan batas reproduksi

Sesi pertama memakai VM Linux AMD64 terisolasi dengan Docker 27.5.1 dan Compose 2.39.4. Registry lokal dan cache image resmi menggunakan digest terkunci. Masing-masing mendapat direktori data baru. Ini tidak mengukur akses langsung registry dari jaringan VPS.

| Aplikasi | Bukti sesi pertama |
|---|---|
| Immich | Empat layanan sehat, HTTP 200 tanpa restart manual, pendaftaran dan login 201, unggah PNG 201, unduh asli 200 identik per byte. Uninstall terkonfirmasi lulus. TestVendor41 berlangsung 233,03 detik. |
| Paperless-ngx | Tiga layanan sehat, HTTP 200 tanpa restart manual. Kata sandi awal dibuat khusus tes dan dikirim lewat initialPassword. Token, unggah teks dan unduh asli mengembalikan 200. Isi indeks dan byte asli cocok. Uninstall lulus. TestVendor41 berlangsung 669,02 detik. |

Setelah lingkungan berganti, salinan kerja kembali ke v42. Sumber v43 dari penyimpanan diambil ulang, hash cocok dan perubahan v44 diterapkan kembali. Dua uji di atas memakai kompilasi pengembangan sebelum pergantian sesi. Belum ada pengulangan vendor pada biner ZIP akhir. Login dilakukan melalui API vendor. OCR gambar, pengenalan wajah, transkode, media besar dan persistensi dua vendor setelah reboot belum diuji.

## Pengujian ulang v44

TestStackRestore44 lulus di VM Docker kosong dengan dua layanan Compose dan penyimpanan terpisah. Tes menolak backup aktif, pemulihan tanpa verifikasi, data berubah setelah rencana, konfirmasi salah, penggunaan ulang serta tujuan yang telah ada. Setelah pertukaran, identitas container tetap sama. Hanya data lama yang ada di folder salinan. Mode 0640 dan isi diperiksa dengan membaca berkas lama serta docker exec setelah kedua container dimulai. Pengujian ini menggunakan handler dan Docker nyata dengan pengguna root dalam VM. UI pemulihan aplikasi, akun Linux biasa dengan UID container berbeda dan pemutusan daya saat pertukaran belum diuji.

Empat server database menjalankan pratinjau pada objek yang benar-benar dipulihkan. Offset salah dan objek asing ditolak. Chromium menjalankan menu Informasi koneksi, Uji koneksi dan Kelola pada PostgreSQL lokal. Sebanyak 26 baris dibagi menjadi halaman 25 dan 1 pada lebar 360, 768 dan 1366 piksel. Pemeriksaan registry tercantum dalam [matriks](AUDIT-FITUR-v44.md).

Proses awal menemukan checksum build lama dan kesalahan pemilihan digest v43. Daftar checksum dibuat ulang dan installer diperbaiki untuk memilih arsitektur masing-masing. Konflik salinan lama sengaja diuji agar tidak tertimpa.

## Bukti pengujian lokal

| Area | Pengujian dan batas |
|---|---|
| Backend | Go 1.24.6, seluruh paket, race dan vet. Pemeriksaan Compose untuk 27 resep, tes identitas volume, jurnal, izin, proteksi dan konflik data. Tes bersyarat dijalankan terpisah sesuai lingkungan. |
| Frontend | vue-tsc, build Vite, Chromium di HP emulasi dan desktop. Pengaturan, navigasi, filter, pilihan sumber, formulir, terminal dan log pekerjaan. Uji slider Custom pada panel.py memakai opsi pengujian, tanpa deploy Docker dari Chromium. |
| Paperless-ngx | Chromium memeriksa penolakan kata sandi singkat, kegagalan socket nyata saat validasi, ketiadaan rahasia pada respons dan pengosongan saat keluar dari halaman. TestInitialPassword43 memeriksa pemisahan kata sandi di konfigurasi. Login API diuji di VM awal. |
| SQLite dan Files | TestBrowser41 membuka volume sementara, membuat database, mencari dan mengurutkan data, membatalkan penghapusan, membuat dan memverifikasi cadangan, memulihkan ke nama baru dan membaca isinya. Pratinjau dan unduh Files serta penolakan akses ke backup diperiksa. TestPreview43 menguji pengurutan numerik dan pencarian literal. |
| Lima server database | PostgreSQL 17 dan Redis pada loopback melalui TestEngines, MariaDB dan MySQL 8.4.13 melalui TestLab35SQL, MongoDB 7.0.14 melalui TestMongoLab. Dump, impor, pembacaan setelah restore, penolakan duplikasi dan siklus transfer privat. Server berjalan terpisah dari VM vendor. |
| Backup | TestRestore42 menguji folder kosong bertingkat, berkas dan preferensi. TestWeekly43 menguji ketujuh hari, jadwal lama, pergantian hari, duplikasi dan jeda tanpa sumber. TestArchive43 menolak jalur ganda, keluar direktori dan benturan tipe. Pembatalan serta retensi diuji terpisah. |
| Terminal | TestSessionPTY memeriksa shell lokal, ukuran jendela dan penutupan sesi. Chromium memeriksa pencarian, dropdown, Escape dan minimalkan. |
| Akses | Setup, login dan logout, TLS localhost, sesi, TOTP dan passkey virtual. HTTP untuk 118 pasangan metode dan jalur pada biner AMD64 serta ARM64 melalui qemu-aarch64. Respons sukses dan penolakan dipisahkan pada tabel cakupan. |
| Instalasi Linux | Akun Linux sementara, instalasi, upgrade biner v43 asli ke v44, konflik salinan lama, pengulangan, login dengan akun yang sama, preferensi dan pelepasan tanpa menghapus state. Kedua arsitektur, termasuk Python ARM64 di emulasi. Pembuatan unit diuji tanpa memulai systemd host. |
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
HL_TEST_CONTENT=1 HL_LAB_DOCKER=1 HL_DOCKER_SOCKET=/var/run/docker.sock bash tools/uji-resep.sh immich
HL_TEST_CONTENT=1 HL_LAB_DOCKER=1 HL_DOCKER_SOCKET=/var/run/docker.sock bash tools/uji-resep.sh paperlessngx
```

## Mengulang skenario tambahan

- Pada VM sekali pakai dengan Docker kosong, siapkan image lokal homelabs-test:local berisi /bin/busybox statis. Jalankan `HL_LAB_RESTORE44=1 HL_DOCKER_SOCKET=/var/run/docker.sock go test -count=1 -v -run '^TestStackRestore44$' ./internal/httpapi`.
- Untuk tes browser gunakan PostgreSQL lokal sementara terpisah dengan pengelola tester, database hl_demo dan satu tabel public.sample. Buat tabel dengan `CREATE TABLE sample AS SELECT n AS id, 'dokumen ' || n AS nama FROM generate_series(1,26) AS n`. Tetapkan HL_TEST_PASSWORD dan HL_TEST_PG_PORT di lingkungan uji, kemudian jalankan `python3 tests/e2e/postgres44.py`. Gunakan kredensial khusus pengujian.

## Batas

Bukti SMB, NFS, pemadaman VM, systemd dan PTY container berasal dari [v42](UJI-v42.md). Belum diuji ulang pada v44. Armbian fisik, NAS fisik, UPS, keyboard Android, sertifikat LAN tepercaya dan akun Cloudflare Tunnel atau Tailscale tidak tersedia. Lihat [cakupan](CAKUPAN-v44.md) untuk perbedaan antara permintaan HTTP dan bukti fungsi positif. Semua 34 HTML acuan dibandingkan per byte dengan arsip asli. Paritas visual semua detail belum tercapai.
