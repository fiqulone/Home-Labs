# Home Labs v42 · Laporan pengujian 20 Desember 2026

Paket uji lanjutan v41. [Matriks fitur](AUDIT-FITUR-v42.md) memisahkan kesiapan aplikasi dari verifikasi registry. [Cakupan HTTP](CAKUPAN-v42.md) berisi kode respons per operasi. [Panduan](../MULAI.md) mencakup pemasangan, upgrade, pemulihan dan pelepasan.

## Hasil

| Lingkungan | Hasil yang diamati |
|---|---|
| Sumber | SHA256SUMS dan cek-progress v41 lulus sebelum perubahan. HTML acuan dibandingkan per byte dengan arsip asal. |
| Go 1.24.6 Linux | Tes semua paket, race dan vet lulus. Biner statis AMD64 dan ARM64 dibangun dengan frontend produksi. Tes bersyarat dijalankan terpisah sesuai fasilitas. |
| Vue dan TypeScript | Dependensi dari direktori kerja v41, vue-tsc dan build Vite berhasil. Chromium menguji navigasi, pencarian, urutan, filter, pemilihan mesin dan port, serta dialog. Bagian kontrol container dalam panel.py memakai intersepsi respons khusus tes dan hanya membuktikan interaksi UI. |
| Autentikasi | Pengaturan tersimpan, setup tanpa login otomatis, cookie, logout, TOTP, pencabutan sesi, TLS localhost dan passkey virtual. Biner AMD64 dan ARM64 melalui qemu-aarch64 memberi kode yang sama untuk 118 pasangan. |
| SQLite dan Files | TestBrowser41 menggunakan volume sementara asli. Membuat berkas, membaca tabel, membatalkan hapus, menjalankan backup latar belakang, verifikasi, restore dan pemeriksaan nilai 41. Pratinjau, unduhan dan penolakan jalur privat diperiksa. |
| Server database | PostgreSQL 17, MariaDB 11.8.9, MySQL 8.4.13, MongoDB 7.0.14 dan Redis dijalankan lokal. Arsip dan isi restore diperiksa. Tabel atau koleksi diperiksa untuk empat mesin. Kelima server lulus Transfer42 melalui handler HTTP, termasuk penolakan unduhan lintas sesi, berkas rusak, pemulihan oleh sesi lain dan pengulangan rencana. |
| Perlindungan | Uji lokal mencakup batas arsip, proteksi rusak, pembatalan sebelum publikasi, penolakan pembatalan terlambat, sumber berubah dan jurnal terinterupsi. |
| Docker | Plugin Compose 2.39.4 memvalidasi 27 resep. Registry publik memberi manifest dan konfigurasi yang cocok untuk 31 referensi pada dua arsitektur. Docker 27.5.1 di VM menjalankan uji siklus hidup, log, statistik, stop manual dan bind mount. Registry 2.8.3 lokal melayani pull instalasi manual dan impor Compose dua layanan hingga uninstall. |
| Penyimpanan | VM Linux 6.12.117 memakai SMB 3.1.1 dengan autentikasi dan NFSv3 loopback. Restore SQLite serta isi ZIP Files diperiksa. Proses penulis SMB dihentikan, arsip lama tetap ada. TestFaults41 mengisi tmpfs 2 MiB, menguji remount baca saja dan pelepasan mount. |
| Pemadaman | QEMU AMD64 dihentikan paksa pada transaksi SQLite di ext4. Dua boot berikutnya mempertahankan admin, nilai 41 yang telah dikomit, menolak nilai 77 yang belum dikomit dan menandai jurnal terputus. |
| Installer | Biner AMD64 asli v40 dan v41 digunakan untuk upgrade dan login ulang. Uji memeriksa preferensi, penolakan konflik, pelepasan dan keberadaan state. Unit systemd pengguna diuji dua boot dengan pengelola pengguna UID 1000 dan target lab yang disiapkan khusus. |

VM menggunakan emulasi TCG dan disk laboratorium. Beberapa uji VM dijalankan selama implementasi sebelum build akhir. Pengujian ulang arsip mencakup suite lokal, Chromium dan server database, tanpa mengulangi seluruh VM. Jaringan publik Docker di dalam VM dinonaktifkan. Image vendor AMD64 disalin dengan digest yang sama ke registry lokal. Boot otomatis distro dengan linger, pemadaman pada tumpukan produksi, LAN Android, ARM64 fisik, NAS terpisah, kabel terputus dan UPS belum terbukti.


## Instalasi di VM dan batas pengujian

15 dari 19 resep tersisa lulus siklus pemasangan, pemeriksaan status layanan dan pelepasan di VM. Bersama delapan hasil v41, terdapat bukti untuk 23 dari 27 resep sepanjang dua versi. Rincian tiap resep ada pada [audit](AUDIT-FITUR-v42.md). Qucloud tetap Segera. Semua pin tetap menggunakan digest yang diperiksa. Pindah registry hanya berlaku pada proses pengujian.

Sepuluh resep pertama (Gitea, JDownloader 2, Jellyfin, MariaDB, MySQL, phpMyAdmin, qBittorrent, Uptime Kuma, Nextcloud dan Home Assistant) menggunakan executable pengujian dasar v41 selama pengembangan v42. Uji berikutnya menggunakan kompilasi antara v42. Tidak semua vendor dijalankan ulang sesudah perubahan terakhir. Uji menjalankan handler deploy, Compose, pengecekan status, rencana pelepasan, konfirmasi dan pemeriksaan direktori. Sebagian image tidak punya healthcheck. Status running sesaat belum membuktikan login, kemampuan melayani klien, persistensi atau integrasi jaringan.

- WireGuard memerlukan modul kernel dan izin NET_ADMIN. Uji membaca port antarmuka, belum melakukan pertukaran data dengan peer. Pi-hole memeriksa resolusi lokal. Untuk pgAdmin volume harus mendukung ACL. MongoDB diberi lebih banyak waktu untuk pemeriksaan mongosh.
- Percobaan awal Immich dan Paperless-ngx gagal saat mencari database dan Redis melalui DNS Docker. Pengujian ulang memakai iptables di guest serta registry dengan seluruh lapisan dependensi.
- Cloudflare Tunnel dan Tailscale hanya lulus pull dan eksekusi versi dalam container tanpa jaringan. TestConnector42 menguji HTTP lokal dengan respons 200, pengalihan dan kegagalan. Deploy memeriksa [kesiapan Cloudflare](https://github.com/cloudflare/cloudflared/blob/master/metrics/readiness.go) pada /ready dan [Tailscale](https://tailscale.com/docs/solutions/connect-kubernetes-pods-to-tailnet-using-sidecar) pada /healthz selama maksimal dua menit. Pengujian akun eksternal membutuhkan HL_TUNNEL_TOKEN atau HL_TS_AUTHKEY di VM terpisah dengan akses keluar. Rahasia tidak disertakan.
- Registry lokal terpisah menjalankan TestLocalRegistry39 dan TestMultiRegistry41. Uji manual memeriksa batas 1 CPU dan 256 MiB, perubahan ke 0,5 CPU dan 128 MiB, permintaan berulang, siklus hidup dan isi data. Kegagalan setelah Compose mulai dapat menyisakan container dan data. Periksa keadaan aktual sebelum mencoba lagi.
- Ekspor privat memeriksa sesi, waktu dan hash unduhan. Impor server dibatasi pada cadangan terdaftar untuk profil yang sesuai dengan HL_DB_RESTORE=1. Uji pemulihan Files dan preferensi memeriksa isi serta penolakan konflik. Pemulihan otomatis seluruh stack belum tersedia.
- Terminal melalui WebSocket pada Docker memakai shell BusyBox dengan UID 65534. Akses tanpa verifikasi ditolak. Pengiriman perintah, ukuran 31 baris × 100 kolom dan penutupan sesudah pencabutan sesi diuji. Untuk mengulang gunakan HL_TEST_LIMITS=1 HL_TEST_CONTAINER_PTY=1 dan HL_TEST_LOCAL_IMAGE berisi referensi registry ber-digest dengan /bin/sh, /bin/busybox, CMD sleep jangka panjang dan port 19239 host bebas untuk TestLocalRegistry39. Pengujian handler memasang sesi uji dalam memori. Alur login diuji terpisah.
- Uji passkey awal mengalami dua navigasi bersamaan saat logout. Vue kini memakai satu pengalihan ke login. Tiga pengulangan Chromium dengan autentikator virtual berhasil.
- SQLite menolak ekspor rusak. Pembersihan ekspor kedaluwarsa juga diperiksa saat rekonsiliasi. Penghapusan katalog MySQL, MariaDB dan MongoDB menguji nama kosong terkelola, token salah, konfirmasi sah dan pengulangan setelah penghapusan.
- Sistem pengujian systemd memerlukan inisialisasi state terlebih dahulu. VM tanpa state menolak koneksi. Setelah inisialisasi, dua boot berturut-turut menyajikan halaman welcome. Uji NAS dilakukan pada mount lokal VM, tanpa memutus kabel fisik.

Untuk satu resep pada VM kosong dengan Go, Docker, plugin Compose dan registry yang dapat dijangkau, gunakan perintah berikut. Sesuaikan ID berdasarkan matriks. Gunakan lingkungan privat untuk nilai wajib seperti HL_PG_EMAIL, HL_PMA_HOST atau HL_WG_HOST. WireGuard membutuhkan HL_TEST_NET_ADMIN=1. Untuk memeriksa batas tambahkan HL_TEST_LIMITS=1 pada VM dengan kapasitas cukup. Pengujian menghapus data percobaan saat berhasil.

```bash
HL_LAB_DOCKER=1 HL_DOCKER_SOCKET=/var/run/docker.sock bash tools/uji-resep.sh jellyfin
```

## Pemeriksaan setelah ekstraksi

Pada ekstraksi uji, 34 HTML identik dengan v41. Pemeriksaan sidik proyek, komentar, checksum, rangkaian Go, instalasi, upgrade, pengujian Chromium, replikasi 118 status HTTP serta server database lokal lulus. Dependensi web berasal dari direktori kerja terpisah. Build ulang Vue menghasilkan aset dengan checksum yang sama. Biner Go hasil kompilasi ulang dipastikan identik per byte. Laporan VM dan penyesuaian waktu awal Paperless-ngx beserta uji konfigurasi ditambahkan sebelum pengemasan akhir. Pengujian ini tidak mengulang instalasi vendor dari ZIP.

## Pengujian tambahan

Immich gagal pada percobaan pertama karena DNS dan pada percobaan kedua saat pemeriksaan awal. Setelah waktu inisialisasi diperpanjang, VM berhenti sebelum pengujian selesai. Disk yang sama dibuka kembali dan Compose dijalankan manual dengan --pull never --no-recreate. Proses API keluar dengan kode 1 pada akses ke tabel futo_backups_jobs yang tidak ada. Tidak ada perubahan skema manual. Pada boot berikutnya migrasi bawaan FUTO Backups berhasil, Immich 4.0.0 membuka port 2283 di container dan keempat layanan berstatus healthy bersamaan. Akses dari klien LAN belum diuji. Compose down berhasil. Siklus tanpa interupsi hingga uninstall melalui panel masih perlu diuji. Paperless-ngx selesai migrasi dan pembuatan administrator, tetapi masa awal 240 detik beserta percobaan tambahan habis sebelum layanan web siap dalam emulasi. Setelah boot ulang manual tiga layanan sehat. HTTP internal mengembalikan 200. Compose down berhasil. Masa awal di resep akhir menjadi 480 detik. Pemeriksaan HTTP tetap diwajibkan. Perubahan ini lulus validasi Compose, belum diulang dari volume kosong hingga uninstall melalui panel.

Installer, penolakan konflik biner, dua kali upgrade per versi dan pelepasan diuji juga melalui Python 3.13 ARM64 dan biner Go ARM64 dengan qemu-aarch64. Akun dan preferensi dipertahankan. Untuk mengulang di host AMD64, arahkan HL_TEST_QEMU ke qemu-aarch64 dan HL_TEST_ARM64_PYTHON ke akar filesystem Linux ARM64 berisi usr/bin/python3.13, pustaka dan pemuat dinamis. Jalankan install.py dan upgrade41.py dari tests/e2e dengan biner lama berakhiran arm64. Jangan atur kedua variabel itu untuk pengujian native.

Terminal instalasi mengambil jurnal dari jobs dan SSE. Uji Chromium di panel.py memakai berkas jurnal percobaan pada state privat sementara untuk menguji perpindahan tahap, minimalkan, buka kembali, unduh log dan hasil akhir. Pengujian Docker terpisah memeriksa jurnal aktual, batas CPU dan RAM serta pelepasan. Jumlah tahap selesai tidak menunjukkan jumlah byte yang diunduh.

## Mengulang tes dari akar paket

Gunakan direktori privat, cache dependensi atau akses modul, Python 3, Playwright, Pillow, Chromium, Pygments dan Node yang mendukung Vite 7. Atur CHROMIUM ke executable yang sesuai. Untuk validasi Compose, isi HL_TEST_COMPOSE dengan jalur absolut plugin Docker Compose.

```bash
sha256sum -c SHA256SUMS
bash tools/cek-komentar.sh
bash tools/cek-progress.sh
go test -count=1 ./...
go test -race -count=1 ./...
go vet ./...
python3 tests/e2e/api41.py
python3 tests/e2e/install.py
python3 tests/e2e/upgrade41.py /lokasi/v40/build/homelabs-linux-amd64
python3 tests/e2e/upgrade41.py /lokasi/v41/build/homelabs-linux-amd64 v41
python3 tests/e2e/panel.py
python3 tests/e2e/https.py
python3 tests/e2e/passkeys.py
HL_BROWSER41=1 go test -count=1 -run '^TestBrowser41$' ./internal/httpapi
HL_CAPTURE="$(mktemp -d)" python3 tests/e2e/visual41.py
(cd web && npm ci --no-audit --no-fund && npm run build)
for arch in amd64 arm64
do
  GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-s -w" -o "/tmp/homelabs-linux-$arch" ./cmd/homelabs
done
python3 tools/cek-registry.py --config
```

Untuk ARM64 tetapkan HL_BINARY ke lokasi biner ARM64 pada host asli atau pembungkus qemu-aarch64 yang meneruskan seluruh argumen. Perubahan tag registry setelah tanggal uji perlu diperiksa sebelum mengganti pin secara manual.

## Uji integrasi opsional

Gunakan VM sekali pakai, direktori baru dan port terisolasi. Uji dapat membuat dan menghapus data percobaan serta container. Jangan pakai kredensial atau mount produksi.

- TestEngines membutuhkan PostgreSQL pada 59431 dengan pengguna tester dan Redis pada 59432 dengan pengguna default. Berikan sandi sementara melalui HL_TEST_PASSWORD. TestLab35SQL membutuhkan MariaDB di 59434 dan MySQL di 59435 dengan pengguna tester serta HL_LAB_SQL. TestMongoLab membuat akun pertama di MongoDB kosong pada 59433. Pasang alat ekspor dan impor sesuai mesin. Jalankan perintah berikut hanya pada instans baru.

```bash
HL_TEST_FRESH_MONGO=1 HL_TEST_DUMP=1 HL_TEST_RESTORE=1 go test -count=1 -v -run '^(TestEngines|TestMongoLab|TestLab35SQL)$' ./internal/httpapi
```

- TestVendor41 memerlukan daemon khusus yang kosong, Compose, akses registry, direktori sementara yang bisa di-bind dan port 19241 bebas. Ganti redis dengan ID di matriks, satu VM baru per resep. Periksa variabel berawalan $ pada recipes.json. Jangan berikan akses NET_ADMIN di mesin produksi. Uji yang gagal dapat meninggalkan data privat dan container di VM. Hancurkan VM sesudah pemeriksaan.

```bash
HL_LAB_DOCKER=1 HL_DOCKER_SOCKET=/var/run/docker.sock HL_TEST_VENDOR_APP=redis go test -count=1 -timeout=25m -v -run '^TestVendor41$' ./internal/httpapi
```

- Untuk NAS, pasang share kosong secara terautentikasi oleh OS. Gunakan TestNFS36 untuk setiap mount dan TestSMBInterrupt40 hanya pada SMB kosong. Untuk pemadaman, kompilasi executable uji, pindahkan ke VM khusus dan simpan direktori uji baru di disk persisten. Saat HL41-POWER-CUT muncul, hentikan daya VM dari hypervisor, lalu boot ulang dan jalankan tahap baca. TestFaults41 membutuhkan hak mount pada VM sekali pakai.

```bash
HL_TEST_EMPTY_NAS=/mnt/uji go test -v -count=1 -run '^TestNFS36$' ./internal/httpapi
HL_TEST_EMPTY_NAS=/mnt/smb-kosong go test -v -count=1 -run '^TestSMBInterrupt40$' ./internal/httpapi
CGO_ENABLED=0 go test -c -buildvcs=false -o /tmp/hltest ./internal/httpapi
HL_TEST_VM_DIR=/lab/uji41 HL_TEST_VM_STAGE=write /tmp/hltest -test.v -test.run '^TestPower41$'
```

Sesudah boot, salin kembali executable bila /tmp kosong.

```bash
HL_TEST_VM_DIR=/lab/uji41 /tmp/hltest -test.v -test.run '^TestPower41$'
HL_TEST_FAULT_VM=1 /tmp/hltest -test.v -test.run '^TestFaults41$'
```

## Pemeriksaan visual

[Buka pasangan tangkapan layar](visual-v42/README.md).

Chromium membuka 14 HTML utama dalam ukuran 360×780, 768×1024 dan 1366×768. Empat belas keadaan Vue memiliki pasangan pembanding otomatis. Termasuk Files, Storage, formulir Custom tanpa izin pemasangan dan terminal tanpa sesi aktif. Dua puluh HTML arsip juga direkam terpisah sebagai riwayat. Dashboard juga diperiksa pada lebar 320, 639, 640, 1024 dan 1920. Nilai di bawah adalah rata-rata selisih absolut kanal RGB pada skala 0–255. Data mesin, daftar kosong, waktu, dan status layanan memengaruhi angka. Angka ini tidak mengukur persentase penyelesaian. Detail Deploy, konfigurasi lanjut Custom, sesi Terminal terhubung serta seluruh modal belum dibandingkan satu per satu.

| Layar | 360 | 768 | 1366 |
|---|---:|---:|---:|
| welcome | 0.24 | 0.09 | 0.07 |
| setup | 0.24 | 0.09 | 0.17 |
| sukses | 0.24 | 0.09 | 0.07 |
| login | 0.24 | 0.09 | 0.07 |
| dashboard | 14.46 | 13.39 | 10.17 |
| aplikasi | 15.63 | 12.02 | 7.33 |
| container | 10.62 | 4.87 | 3.7 |
| database | 7.11 | 2.99 | 2.33 |
| backup | 8.91 | 4.23 | 2.93 |
| pengaturan | 4.19 | 3.08 | 2.31 |
| file | 11.22 | 6.03 | 5.68 |
| storage | 9.47 | 5.84 | 5.94 |
| custom | 15.21 | 8.77 | 5.61 |
| terminal | 4.52 | 2.51 | 1.63 |
