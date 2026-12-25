# Pengujian Home Labs v47 · 21 Desember 2026

Sumber Home-Labs-Project-v46.zip memiliki SHA-256 `58c0919886c37bf040029b7ca41eb0b0a4acc6bef89b50d18c0d30b046ed869e`. SHA256SUMS cocok. Pemeriksaan progress pertama ikut menghitung folder lampiran. Setelah proyek ditempatkan di direktori sendiri, penanda asli cocok tanpa regenerasi. Riwayat v46 dan versi sebelumnya tetap berada dalam paket.

## Hasil pada akun dan direktori sementara

| Area | Uji yang lulus | Batas |
|---|---|---|
| Build | npm ci, vue-tsc --noEmit, Vite, Go test, race, vet, Linux AMD64 dan ARM64. release47.py memeriksa mesin ELF, isi 14 aset per biner dan 34 acuan HTML | Tes dengan syarat lingkungan dapat dilewati Go. Hanya pelaksanaan terpisah yang tercatat di sini yang menjadi bukti integrasi |
| UI | Chromium panel, HTTPS localhost, passkeys, volume41 lewat TestBrowser41, postgres44, visual41. [42 pasangan](visual-v47/README.md) dari sumber Vue terakhir | Browser headless dan autentikator virtual. Satu percobaan HTTPS mengalami putus soket dan lulus ulang. Sertifikat sementara lokal, tanpa pengesahan hostname LAN, Android fisik atau seluruh modal |
| API | TestInventory, api41.py, persistence47.py, TestAccountState46, TestSessionPTY pada WS dan WSS. Akun, penolakan setup kedua, preferensi sesudah restart, origin berbeda, logout dan tiga tab. PTY lokal diuji tanpa SSH | [118 pasangan](CAKUPAN-v47.md) tidak mencakup seluruh efek positif per rute. Kode 403, 404 atau 503 tidak menjadi bukti keberhasilan bisnis |
| Cadangan | TestDestinations47 memeriksa pembuatan, penggantian nama, penolakan duplikasi, uji tulis tanpa residu, penghapusan tujuan, proteksi dan sisa versi setelah muat ulang. TestRestorePreferences47 memeriksa 202, konflik, konversi Light, salinan dan replay rencana. TestStreaming47 memeriksa 1.001 berkas | Kegagalan persisten sesudah publikasi, transfer NAS terputus dan seluruh jenis restore asinkron belum disahkan |
| Katalog | TestRecipes36 dan docker-compose 2.26.1 memvalidasi 27 konfigurasi. Manifest dan blob konfigurasi pada 31 referensi diperiksa terhadap dua arsitektur. HTTP 429 untuk PostgreSQL Immich lulus saat diulang | Tiga tag berubah. Tidak ada penggantian image. [25 instalasi terdahulu](AUDIT-FITUR-v47.md) tetap bukti historis, termasuk Immich dan Paperless-ngx |
| Installer | Instalasi baru, pemasangan ulang, penolakan tujuan berbeda, upgrade langsung dari v40 dan v46 asli, salinan konflik, login dan pengaturan bertahan, uninstall mempertahankan state pada AMD64 dan ARM64 QEMU user | Biner v41–v45 tidak disertakan, tidak diuji ulang secara langsung. Lihat UJI-v45 dan UJI-v46. Tidak ada rekayasa nomor versi |
| Penyimpanan | TestLateVolume, TestExistingVolume, TestExtraVolumes, TestBrowser41, pemeriksaan identitas dan isi hasil | TestLateVolume mengganti folder lab. Ini tidak menyamai boot disk fisik terlambat. Uji NFS dan SMB v46 belum diulang |

## Enam mesin

| Mesin | Bukti v47 |
|---|---|
| SQLite | TestRecovery, TestBrowser41 dan uji arsip. Pemulihan ke nama baru dan baca isi melalui Chromium |
| PostgreSQL 17.12 | TestEngines dengan ekspor, transfer, impor dan baca isi setelah restore. Chromium membaca dua halaman 25 dan 1 baris |
| Redis 8.0.2 | TestEngines dan TestRedisACL46, tiga tipe, TTL, izin satu key, penolakan ACL eksternal, penggantian sandi, koneksi lama, restart dan kegagalan awal SAVE melalui direktori tanpa izin tulis. Chromium membuat dan mencabut izin |
| MariaDB 11.8.9 | TestLab35SQL/mariadb dan Transfer42 pada port 59434, ekspor, impor, restore serta pemeriksaan tabel |
| MySQL 8.4.5 | TestLab35SQL/mysql dan Transfer42 pada port 59435 dengan proses tersendiri |
| MongoDB 7.0.14 | TestMongoLab dan Transfer42 pada port 59433 dengan autentikasi, koleksi, akun dan pemeriksaan dokumen hasil |

Host menolak socket Unix untuk database. Pengujian jaringan memakai TCP loopback dan akun lab baru. Percobaan awal PostgreSQL saat kompilasi paralel melewati batas 12 detik pada DROP DATABASE. Log PostgreSQL mencatat pembatalan perintah. Uji ulang pada instance kosong lulus tanpa mengubah batas waktu. Skenario UI menggunakan instance terpisah berisi satu tabel sesuai UJI-v45 agar tombol Tabel tidak ambigu. MariaDB memerlukan akun tester untuk localhost. Tidak ada jaminan seluruh kombinasi hak, editor baris, tipe data, aturan eksternal serentak atau ACL SAVE pascaperubahan telah tertangani.

## Mengulang pemeriksaan

Gunakan salinan bersih. Periksa installer sebelum membangun ulang agar SHA256SUMS tetap sesuai. Python membutuhkan Playwright, Pillow, psutil, Pygments dan Chromium. Gunakan target42.py untuk pengaturan QEMU user dengan Python ARM64 dan root library ARM64. Ganti lokasi biner lama dengan salinan autentik dari ZIP sumber.

```bash
sha256sum -c SHA256SUMS
bash tools/cek-progress.sh
bash tools/cek-komentar.sh
python3 tests/e2e/release47.py ../Home-Labs-Project-v46.zip
python3 tests/e2e/install.py
python3 tests/e2e/upgrade41.py ../v46/build/homelabs-linux-amd64 v46
python3 tests/e2e/api41.py
HL_TABS47=1 python3 tests/e2e/persistence47.py
python3 tests/e2e/panel.py
python3 tests/e2e/https.py
python3 tests/e2e/passkeys.py
HL_CAPTURE=../visual47 python3 tests/e2e/visual41.py
bash tools/build.sh
go test -race -count=1 ./...
go vet ./...
HL_TEST_STREAM47=1 HL_TEST_REDIS_BIN="$(command -v redis-server)" HL_TEST_COMPOSE="$(command -v docker-compose)" HL_BROWSER41=1 go test -count=1 -v ./internal/httpapi
python3 tools/cek-registry.py --config
```

Untuk server database kosong dan konektor milik akun uji, ikuti [instruksi variabel dan protokol](UJI-v46.md#menjalankan-ulang). Gunakan instance PostgreSQL terpisah berisi hl_demo dan public.sample dari [UJI-v45](UJI-v45.md). Pengujian mesin nyata membuat serta menghapus objek uji. Jangan gunakan profil aktif. Untuk Cloudflare Tunnel dan Tailscale gunakan tools/uji-resep.sh pada VM khusus dan periksa akun vendor. Qucloud tetap Segera.

## Laboratorium VM

Pengujian VM memakai backend rilis dengan aset sebelum koreksi akhir lebar Custom. Setelah koreksi, kedua biner dibangun ulang dan diuji di luar VM. Pada host tanpa KVM, percobaan awal melalui GRUB belum mencapai login. Boot kernel langsung memperlihatkan wizard firstboot interaktif. Pengujian berikutnya menggunakan salinan ext4 Debian 13 nocloud AMD64, kernel 6.12.122+deb13-amd64, initrd yang cocok, QEMU 10.0.13 TCG, satu vCPU qemu64, RAM 1.200 MiB, tanpa NIC eksternal. Guest menggunakan systemd 257 sebagai PID 1. Pada lab ini firstboot, pengelola jaringan, timesyncd, AppArmor dan getty serial dinonaktifkan untuk pengujian tanpa interaksi. Log boot mencatat kegagalan soket netlink systemd-networkd yang layanannya dimask. Hasil tidak mencakup kebijakan keamanan dan jaringan lengkap host produksi.

Untuk mereproduksi, gunakan komputer x86-64 Linux biasa, pexpect, Go, debugfs dan qemu-system-x86_64. Siapkan hanya bahan uji tepercaya. Gunakan image partisi ext4 yang belum dipakai, bukan disk GPT atau perangkat fisik. Ekstrak kernel dan initrd dari /boot image yang sama. Siapkan guest.tar yang memuat pohon usr hasil ekstraksi paket Debian docker.io, docker-cli, docker-compose, runc, containerd, iptables, tini, busybox-static dan pustaka dependensi. Skrip guest hanya boleh dipakai di VM sekali pakai. Skrip pembungkus menyalin image ke direktori sementara, mengubah fstab salinan, mendaftarkan unit pengujian, memutus QEMU setelah penanda transaksi dan menyalakannya lagi. Siapkan ruang 6 GiB atau lebih. Skrip ini merangkum langkah lab dengan tambahan pemeriksaan lingkungan. Rangkaian pembungkus yang dikemas belum diulang utuh sebagai satu perintah.

```bash
python3 tests/vm47/run.py root.ext4 vmlinuz initrd.img guest.tar
```

## Bukti reboot dan pemadaman

Unit hasil installer --unit dijalankan sebagai pengguna lab UID 1000. systemd memulai unit pengguna melalui linger. Pemeriksa otomatis melakukan GET /_core/session tanpa cookie lewat loopback. Tidak ada login interaktif pada ketiga boot. loginctl menunjukkan Sessions=1 dalam lingkungan layanan ini. Uji ini tidak menyatakan jumlah sesi logind nol. Nomor boot berbeda dan respons privat 401 mengonfirmasi server menjawab. Unit standar tidak mengaktifkan Files atau socket Docker.

| Urutan | Boot ID | PID 1 | Linger | Unit | HTTP |
|---|---|---|---|---|---|
| Pemasangan dan enable | 8ff23c3e-9ff2-4ec1-ae5c-92c35fec0074 | systemd | yes | active | 401 |
| Sesudah systemctl reboot | e404b565-fc47-4384-9a2b-3f3c500b2dd7 | systemd | yes | active | 401 |
| Setelah QEMU diputus dan dinyalakan kembali | b28312a0-c646-4de4-97a5-d1d97220bdd5 | systemd | yes | active | 401 |

TestFaults41 lulus pada tmpfs 2 MiB. Berkas 3 MiB tidak diterbitkan, isi lama tetap ada, remount read-only menolak akses tulis dan unmount menghasilkan status menunggu. TestPower41 memutus proses emulator di penanda HL41-POWER-CUT setelah BEGIN IMMEDIATE dan INSERT 77, sebelum COMMIT. Saat boot berikutnya ext4 melaporkan recovery complete. initrd tidak menjalankan fsck dan journald mengganti jurnal pengguna yang tidak ditutup bersih. Pemeriksaan SQLite lulus dalam 6,96 detik. Tepat satu baris tersisa dengan jumlah 41. Setup tidak terbuka lagi, identitas volume cocok, jurnal pekerjaan menjadi interrupted. Skenario memakai data tes terpisah dari state unit. Uji ini tidak menjamin keselamatan semua filesystem, controller atau media fisik. Tahap backup, ekstraksi dan sinkronisasi memiliki [bukti v46](UJI-v46.md) dan belum diulang pada v47.

## NAS terisolasi

Jalankan TestNFS36 pada mount kosong terpisah untuk tiap protokol dan akun uji. TestLinkLoss47 menulis 128 MiB acak ke direktori unik. Gunakan VM klien dengan NIC data tersendiri, konsol serial lain dan NAS uji tanpa data pengguna. Tentukan HL_TEST_EMPTY_NAS ke mount NFS atau SMB dan HL_TEST_NAS47_ADDR ke alamat server pada port 2049 atau 445. Saat tes menampilkan HL47-LINK-DOWN pada penyalinan parsial, putuskan link NIC data dari hypervisor. Sambungkan lagi saat HL47-LINK-UP muncul. Tes mensyaratkan kegagalan TCP, pemulihan koneksi, pemeriksaan hash arsip sebelumnya dan salinan baru. Jangan memutus jaringan host. Skrip akan dilewati jika variabel belum diisi. Skenario ini belum dijalankan pada v47.

```bash
go test -count=1 -timeout 10m -v -run '^TestLinkLoss47$' ./internal/httpapi
```

## Docker di VM setelah pemulihan

Setelah pemeriksaan transaksi, VM memulai Docker Engine 26.1.5, containerd 1.7.24 dan Compose 2.26.1. Tidak ada pengambilan image vendor otomatis. Image lokal berisi BusyBox statis. TestStackRestore44 lulus dalam 132,51 detik. Dua layanan memakai bind yang berbeda. Backup saat aktif ditolak. Sesudah keduanya berhenti, arsip dibuat, data aktif diganti, lalu rencana yang sudah kedaluwarsa akibat perubahan data dan konfirmasi yang salah ditolak. Restore yang sah menyimpan data lama di folder terpisah. Tes memeriksa mode berkas 0640, identitas direktori dan isi dari docker exec pada masing-masing layanan setelah dinyalakan kembali. Ini tidak membuktikan pemulihan seluruh media, kepemilikan UID/GID dan database aplikasi vendor.

TestLab35Engine lulus dalam 70,47 detik. Container lab mempertahankan isi bind saat dinyalakan kembali melalui mekanisme resume. Pengujian membaca status running, memeriksa isi log dan keberadaan statistik CPU, menjalankan restart, stop, start dan memastikan simulasi nomor boot berikutnya menghormati keputusan stop panel. Skenario ini tidak memverifikasi akurasi seluruh statistik, terminal interaktif container atau kesiapan database pada boot stack vendor.

Setelah kontainer uji dilepas, systemctl restart docker selesai dan skrip mencapai docker info. Log dipotong pada judul Server. Kelangsungan stack aktif dan kueri API penuh setelah restart belum dibuktikan. Mesin dimatikan normal setelah itu.

## Bukti konsol terpilih

Cuplikan berurutan dari konsol serial dua proses QEMU. Baris progres boot, log kernel lain dan keluaran yang tidak terkait dihilangkan.

```text
systemd
AUTOSTART47
systemd
8ff23c3e-9ff2-4ec1-ae5c-92c35fec0074
Sessions=1
Linger=yes
active
HTTP/1.0 401 Unauthorized
=== RUN   TestFaults41
--- PASS: TestFaults41 (1.43s)
+ systemctl reboot
systemd
systemd
8ff23c3e-9ff2-4ec1-ae5c-92c35fec0074
Sessions=1
Linger=yes
active
HTTP/1.0 401 Unauthorized
systemd
e404b565-fc47-4384-9a2b-3f3c500b2dd7
Sessions=1
Linger=yes
AUTOSTART47
=== RUN   TestPower41
HL41-POWER-CUT
systemd
systemd
8ff23c3e-9ff2-4ec1-ae5c-92c35fec0074
Sessions=1
Linger=yes
active
HTTP/1.0 401 Unauthorized
systemd
e404b565-fc47-4384-9a2b-3f3c500b2dd7
Sessions=1
Linger=yes
active
HTTP/1.0 401 Unauthorized
systemd
b28312a0-c646-4de4-97a5-d1d97220bdd5
Sessions=1
Linger=yes
active
HTTP/1.0 401 Unauthorized
AUTOSTART47
=== RUN   TestPower41
--- PASS: TestPower41 (6.96s)
Docker Compose version 2.26.1-4
=== RUN   TestStackRestore44
--- PASS: TestStackRestore44 (132.51s)
=== RUN   TestLab35Engine
--- PASS: TestLab35Engine (70.47s)
+ systemctl restart docker
VM-FINISH
```
