# Home Labs v41 · Laporan pengujian 20 Desember 2026

Paket uji lanjutan v40. [Matriks fitur](AUDIT-FITUR-v41.md) memisahkan kesiapan aplikasi dari verifikasi registry. [Cakupan HTTP](CAKUPAN-v41.md) berisi kode respons per operasi. [Panduan](../MULAI.md) mencakup pemasangan, upgrade, pemulihan dan pelepasan.

## Hasil

| Lingkungan | Hasil yang diamati |
|---|---|
| Sumber | SHA256SUMS dan cek-progress v40 lulus sebelum perubahan. HTML acuan dibandingkan per byte dengan arsip asal. |
| Go 1.24.6 Linux | Tes semua paket, race dan vet lulus. Biner statis AMD64 dan ARM64 dibangun dengan frontend produksi. Tes bersyarat dijalankan terpisah sesuai fasilitas. |
| Vue dan TypeScript | npm ci, vue-tsc dan build Vite berhasil. Chromium menguji navigasi, pencarian, urutan, filter, pemilihan mesin dan port, serta dialog. Bagian kontrol container dalam panel.py memakai intersepsi respons khusus tes dan hanya membuktikan interaksi UI. |
| Autentikasi | Pengaturan tersimpan, setup tanpa login otomatis, cookie, logout, TOTP, pencabutan sesi, TLS localhost dan passkey virtual. Biner AMD64 dan ARM64 melalui qemu-aarch64 memberi kode yang sama untuk 118 pasangan. |
| SQLite dan Files | TestBrowser41 menggunakan volume sementara asli. Membuat berkas, membaca tabel, membatalkan hapus, menjalankan backup latar belakang, verifikasi, restore dan pemeriksaan nilai 41. Pratinjau, unduhan dan penolakan jalur privat diperiksa. |
| Server database | PostgreSQL 17, MariaDB 11.8.9, MySQL 8.4.13, MongoDB 7.0.14 dan Redis dijalankan lokal. Arsip dan isi restore diperiksa. Tabel atau koleksi diperiksa untuk empat mesin. Impor PostgreSQL melalui handler dan penolakan pemakaian ulang diuji. |
| Perlindungan | Uji lokal mencakup batas arsip, proteksi rusak, pembatalan sebelum publikasi, penolakan pembatalan terlambat, sumber berubah dan jurnal terinterupsi. |
| Docker | Plugin Compose 2.39.4 memvalidasi 27 resep. Registry publik memberi manifest dan konfigurasi yang cocok untuk 31 referensi pada dua arsitektur. Docker 27.5.1 di VM menjalankan uji siklus hidup, log, statistik, stop manual dan bind mount. Registry 2.8.3 lokal melayani pull instalasi manual dan impor Compose dua layanan hingga uninstall. |
| Penyimpanan | VM Linux 6.12.117 memakai SMB 3.1.1 dengan autentikasi dan NFSv3 loopback. Restore SQLite serta isi ZIP Files diperiksa. Proses penulis SMB dihentikan, arsip lama tetap ada. TestFaults41 mengisi tmpfs 2 MiB, menguji remount baca saja dan pelepasan mount. |
| Pemadaman | QEMU AMD64 dihentikan paksa pada transaksi SQLite di ext4. Dua boot berikutnya mempertahankan admin, nilai 41 yang telah dikomit, menolak nilai 77 yang belum dikomit dan menandai jurnal terputus. |
| Installer | Biner AMD64 asli v40 digunakan untuk upgrade dan login ulang. Uji memeriksa preferensi, penolakan konflik, pelepasan dan keberadaan state. Unit systemd pengguna diuji dua boot dengan pengelola pengguna UID 1000 dan target lab yang disiapkan khusus. |

VM menggunakan emulasi TCG dan disk laboratorium. Beberapa uji VM dijalankan selama implementasi sebelum build akhir. Pengujian ulang arsip mencakup suite lokal, Chromium dan server database, tanpa mengulangi seluruh VM. Jaringan publik Docker di dalam VM dinonaktifkan. Image vendor AMD64 disalin dengan digest yang sama ke registry lokal. Boot otomatis distro dengan linger, pemadaman pada tumpukan produksi, LAN Android, ARM64 fisik, NAS terpisah, kabel terputus dan UPS belum terbukti.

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

Chromium membuka 14 HTML utama dalam ukuran 360×780, 768×1024 dan 1366×768. Delapan layar Vue memiliki pasangan pembanding otomatis. Files dan Storage direkam tersendiri. Dashboard juga diperiksa pada lebar 320, 639, 640, 1024 dan 1920. Nilai di bawah adalah rata-rata selisih absolut kanal RGB pada skala 0–255. Data mesin, daftar kosong, waktu, banner sukses login dan status layanan memengaruhi angka. Angka ini tidak mengukur persentase penyelesaian. Detail Deploy, Custom, Terminal serta seluruh modal belum dibandingkan satu per satu.

| Layar | 360 | 768 | 1366 |
|---|---:|---:|---:|
| welcome | 15.28 | 8.38 | 6.51 |
| login | 29.59 | 13.46 | 10.11 |
| dashboard | 15.13 | 13.11 | 10.01 |
| aplikasi | 15.64 | 12.02 | 7.33 |
| container | 10.62 | 4.87 | 3.7 |
| database | 7.11 | 2.99 | 2.33 |
| backup | 8.92 | 4.24 | 2.93 |
| pengaturan | 4.19 | 3.08 | 2.31 |
