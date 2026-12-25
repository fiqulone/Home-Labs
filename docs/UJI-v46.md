# Pengujian Home Labs v46 · 21 Desember 2026

Sumber v45 memiliki SHA-256 `e25bb518359795f4b074ca9f108d92cf4fe6cf97a484aa5aed75277825f63027`. Checksum dan penanda progres cocok sebelum perubahan. Dokumen ini memisahkan uji baru dari [hasil terdahulu](UJI-v45.md). Semua akun, direktori dan mesin uji bersifat sementara.

## Pengujian pada host terisolasi

| Area | Bukti v46 | Batas |
|---|---|---|
| Frontend | npm ci, vue-tsc --noEmit dan Vite produksi. Chromium panel, HTTPS, passkeys, volume41 dan postgres44 lulus. [42 perbandingan](visual-v46/README.md) dengan 14 layar di tiga ukuran | Akun WebAuthn virtual dan sertifikat lokal. Belum mengesahkan perangkat Android, LAN atau seluruh dialog |
| API | TestInventory dan api41.py mencakup 118 pasangan pada Linux AMD64 dan melalui QEMU user ARM64. [Hasil per rute](CAKUPAN-v46.md) | Emulasi ARM64 memerlukan waktu tunggu lebih panjang saat hashing login. Belum seluruh efek positif dibuktikan |
| Terminal | TestSessionPTY memeriksa PTY lokal WS dan WSS, resize, penolakan sesi kedua dan penghentian proses setelah pencabutan sesi | Belum uji keyboard perangkat nyata atau sesi lama |
| Files | TestBrowser41 membaca isi melalui preview dan download serta menolak area backup. TestSecondVolume memeriksa volume kedua | Tidak ada perubahan izin operasi Files |
| Restore folder | TestBackupQueue41 memperoleh 202, membaca status, memeriksa isi Files/salinan/doc dan menolak duplikasi serta pembatalan setelah terbit. TestInterruptedExtract46 memeriksa jurnal, symlink, pembatalan penulisan dan folder sementara | Hanya pemulihan ZIP terpisah dan mode files mendukung antrean baru. Tahap rencana masih membaca arsip secara sinkron |
| Registry | cek-registry.py --config memeriksa 31 referensi, dua arsitektur, digest manifest dan konfigurasi. Compose 2.39.4 config --quiet menerima 27 resep pada AMD64 | Tiga tag berubah. Tidak ada pembaruan otomatis. Pemeriksaan manifest tidak menjalankan image |
| Upgrade | install.py dan upgrade41.py menggunakan HOME sementara, setup, dua kali upgrade, login ulang, pemeriksaan preferensi, konflik salinan dan uninstall | Biner langsung yang disertakan sebagai masukan hanya v45. v40–v44 tetap dikenali, bukti lama di UJI-v45 |

## Enam mesin nyata

Semua layanan jaringan dibatasi pada loopback. PostgreSQL dan MariaDB dijalankan dengan TCP karena lingkungan host menolak soket Unix. MongoDB 8.0.12 gagal memulai tcmalloc karena informasi CPU tidak tersedia. Pengujian yang lulus menggunakan MongoDB 7.0.14. Tidak ada data pengguna yang dipakai.

| Mesin | Skenario yang lulus |
|---|---|
| SQLite | Pembuatan berkas, pratinjau, filter, retensi, backup dan verifikasi, pemulihan ke nama baru. Chromium membuka database hasil dan membaca nilai 41 |
| PostgreSQL 17.12 | TestEngines, hak akun, ekspor privat, impor HTTP, pemulihan nilai 37 dan penolakan target ganda. Chromium berpindah antara halaman 25 baris dan satu baris |
| Redis 7.2.7 | TestEngines, tiga tipe, TTL, restore nilai dan TTL. TestRedisACL46 menguji pembatasan key, GET, SET, cabut, beri kembali, penggantian sandi, restart proses dan penolakan aturan yang diubah dari luar. Chromium membuat dan mencabut akun lewat ACL |
| MariaDB 11.8.9 | TestLab35SQL/mariadb, akun dan izin, ekspor, impor, pembacaan objek dan pemeriksaan tabel berisi baris setelah restore |
| MySQL 8.4.5 | TestLab35SQL/mysql pada server terpisah dengan pengujian yang sama |
| MongoDB 7.0.14 | TestMongoLab, koleksi, akun, transfer, impor, restore dan penghitungan dokumen dengan nilai uji |

Transfer42 menolak unduhan lintas sesi, berkas ekspor rusak dan penggunaan ulang rencana impor untuk kelima mesin jaringan. Uji baca isi hanya membuktikan nilai yang diperiksa. Belum ada pembuktian migrasi data besar, semua tipe objek atau kombinasi hak.

## Menjalankan ulang

Gunakan direktori kerja baru dan akun Linux biasa. Gunakan Go yang mendukung go.mod, Node yang mendukung Vite, Python dengan Playwright, Pillow dan Pygments. Tetapkan CHROMIUM ke biner lokal bila diperlukan. Selesaikan build Vue sebelum Go memuat aset tertanam. Percobaan paralel awal gagal karena nama aset berubah saat kompilasi. Jalankan langkah berikut dengan urutan yang tertera.

```bash
sha256sum -c SHA256SUMS
bash tools/cek-progress.sh
bash tools/cek-komentar.sh
bash tools/build.sh
go test -buildvcs=false -race -count=1 ./...
go vet -buildvcs=false ./...
HL_TEST_REDIS_BIN="$(command -v redis-server)" go test -buildvcs=false -count=1 -v -run '^TestRedisACL46$' ./internal/httpapi
HL_BROWSER41=1 go test -buildvcs=false -count=1 -run '^TestBrowser41$' ./internal/httpapi
python3 tests/e2e/api41.py
python3 tests/e2e/panel.py
python3 tests/e2e/https.py
python3 tests/e2e/passkeys.py
python3 tests/e2e/visual41.py
python3 tools/cek-registry.py --config
```

Jalankan tes installer dari ZIP yang belum dibangun ulang karena pemeriksaan memakai digest distribusi. Gunakan `python3 tests/e2e/install.py` dan `python3 tests/e2e/upgrade41.py /lokasi/v45/build/homelabs-linux-amd64 v45`. Untuk API di bawah emulasi, arahkan HL_BINARY ke peluncur QEMU yang meneruskan argumen dan tetapkan HL_TEST_API_TIMEOUT=60.

Gunakan kelima mesin jaringan kosong khusus pengujian. Akun tester pada PostgreSQL port 59431 dan default pada Redis port 59432 memakai sandi lab yang sama di HL_TEST_PASSWORD. TestLab35SQL memakai tester pada port 59434 untuk MariaDB dan 59435 untuk MySQL dengan HL_LAB_SQL. Aktifkan HL_TEST_DUMP=1 dan HL_TEST_RESTORE=1 serta sediakan utilitas asli tiap mesin di PATH. TestMongoLab memakai HL_TEST_FRESH_MONGO=1 dengan server baru port 59433 berautentikasi tanpa akun awal. Gunakan database dan instance baru untuk setiap putaran. Tes dapat membuat dan menghapus data lab. Lihat juga [skenario Chromium](UJI-v45.md#mengulang-pengujian). Untuk uji ACL di postgres44.py gunakan Redis tanpa akun aplikasi, aclfile sementara, HL_REDIS_ACL=1 dan HL_TEST_ACL46=1.

Untuk konektor, gunakan VM terpisah per resep, Docker kosong dan kredensial sementara dari pemilik layanan. Ikuti [prosedur vendor](UJI-v45.md#cara-mengulang) dengan `bash tools/uji-resep.sh cloudflaretunnel` atau `bash tools/uji-resep.sh tailscale` serta variabel HL_TUNNEL_TOKEN atau HL_TS_AUTHKEY yang dipasok secara privat. Jangan menyimpan nilainya di proyek. Konfirmasi identitas pada akun eksternal sebelum menerima hasil.

## VM, Docker dan pemadaman

QEMU TCG AMD64, Linux 6.12.115-0-virt, ext4 dan init BusyBox. Docker Engine 27.5.1 memakai vfs tanpa aturan iptables di VM dengan RAM 1152 MiB. Compose 2.39.4 menjalankan dua layanan dari image BusyBox lokal. TestStackRestore44 lulus termasuk penolakan tanpa konfirmasi, pemeriksaan isi kedua layanan dengan docker exec setelah pemulihan, mode 0640 dan salinan data sebelumnya. Belum menguji variasi UID/GID semua vendor. TestSessionPTY, TestBackupQueue41, TestLateVolume dan TestFaults41 juga lulus, termasuk volume terlambat, hilang, penuh dan baca saja.

| Pemutusan paksa proses VM | Pemeriksaan setelah boot pada disk yang sama |
|---|---|
| TestPower41 pada transaksi SQLite | Nilai tersimpan 41 bertahan, perubahan 77 yang belum commit tidak diterapkan. Jurnal diperiksa |
| TestCutArchive46 fase backup | Arsip sementara terdeteksi. Cadangan valid sebelumnya tetap dapat dibaca |
| Fase extract | Berkas yang sedang diekstrak terdeteksi. Data asal tetap utuh |
| Fase sync | Sesudah ekstraksi, sebelum sinkronisasi direktori. Berkas sudah disinkronkan. Jurnal terputus dan tidak ada publikasi ulang |

Ketiga fase lulus pada disk baru setelah perbaikan tes. Pada putaran pertama, berkas sumber uji menjadi kosong setelah pemutusan saat ekstraksi. Pemeriksaan ext4 menunjukkan persiapan tes belum menyinkronkan isi sumber. Tes kini menyinkronkannya sebelum memulai pekerjaan. Hasil ini terbatas pada titik yang teramati di VM, termasuk pemeriksaan checksum, pembukaan arsip sebelumnya dan rekonsiliasi jurnal. Belum mencakup cache perangkat fisik atau UPS.

Untuk reproduksi, kompilasi dari akar proyek dengan perintah berikut lalu salin biner ke VM sekali pakai dengan disk ext4 kosong khusus pengujian. Jangan memakai mount data utama.

```bash
CGO_ENABLED=0 GOARCH=amd64 go test -buildvcs=false -c -o /tmp/lab46.test ./internal/httpapi
```

Di guest pasang disk uji di /lab. Jalankan perintah pertama untuk tiap nilai fase backup, extract dan sync, satu per satu. Dari host hentikan paksa hanya proses QEMU uji tepat saat konsol serial menghasilkan PUTUS46 diikuti nama fase. Boot ulang disk yang sama dan jalankan perintah kedua dengan fase yang sama. Gunakan direktori fase baru setiap putaran.

```bash
export HL_TEST_CUT46=/lab HL_TEST_PHASE46=backup
./lab46.test -test.v -test.run '^TestCutArchive46$'
HL_TEST_REBOOT46=1 ./lab46.test -test.v -test.run '^TestCutArchive46$'
```

## Pemeriksaan proses dan distribusi

Go 1.26.12, build tertanam Linux AMD64 dan ARM64 tanpa CGO, go test seluruh paket, race dan vet lulus. Uji race awal menemukan asumsi keliru di TestSecondFactor saat proses melewati jendela TOTP. Tes menunggu jendela berikutnya dan tidak lagi menghapus status pemakaian kode. TestAccountState46 juga lulus dengan race secara terpisah untuk persistensi profil, nama kosong dan pencabutan sesi lain.

Installer, upgrade v45 dan uninstall dengan data dipertahankan lulus pada AMD64 dan ARM64 emulasi. Unit lulus systemd-analyze --user verify, enable, is-enabled dan disable di direktori pengguna sementara. Belum ada boot dengan systemd sebagai PID 1 dan pengelola sesi pengguna aktif. Belum ada pengujian Armbian fisik. Untuk distribusi, ekstrak ZIP ke direktori baru, periksa SHA256SUMS, penanda progres dan komentar, jalankan tes Go, api41.py dan install.py lalu periksa ulang SHA256SUMS.

Tidak ada instalasi bersih Immich atau Paperless-ngx pada putaran ini. Kapasitas disk sementara terbatas untuk image dan volume kedua stack. Bukti 25 dari 27 instalasi bersifat kumulatif. Cloudflare Tunnel dan Tailscale masih memerlukan akun eksternal. Qucloud tetap Segera.

## NFS dan SMB

TestNFS36 lulus pada mount NFS 4.2 dan SMB 3.0 terautentikasi dengan akun sementara. Server Linux nfsd dan ksmbd serta klien berada pada loopback di dalam VM. Percobaan pertama gagal menjalankan NFS karena opsi penonaktifan NFS v2 tidak didukung utilitas VM. Setelah opsi itu dihapus, mount dan pengujian berhasil. Kedua protokol melewati pencadangan SQLite, pembacaan nilai 36 setelah restore, pemeriksaan digest ZIP serta ekstraksi dan pembacaan isi 37. TestSMBInterrupt40 menghentikan proses penyalinan saat berkas parsial terlihat, memeriksa jurnal interrupted, tidak adanya publikasi parsial dan isi salinan lama. Ini belum menguji putus jaringan, NAS offline lama, Kerberos, listrik NAS atau NAS fisik.

Ulangi hanya di VM lab dengan satu mount kosong khusus untuk setiap protokol. Pasang SMB menggunakan berkas kredensial privat di luar proyek. Ganti lokasi sesuai mount masing-masing.

```bash
HL_TEST_EMPTY_NAS=/nfs ./lab46.test -test.v -test.run '^TestNFS36$'
HL_TEST_EMPTY_NAS=/smb ./lab46.test -test.v -test.run '^(TestNFS36|TestSMBInterrupt40)$'
```
