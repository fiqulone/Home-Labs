# Pengujian v49 · 22 Desember 2026

Sumber asli v48 SHA-256 `014d6b0b887ba3562f7b3984106e47b00145f869061aec900dbdb1a5fd1ef94a`. Seluruh 953 checksum dan sidik progres awal sesuai. Dua sesi sebelumnya terputus. Laporan ini mencatat hasil dari salinan kerja terakhir. Lingkungan Linux AMD64, Go 1.24.10, Vue 3, Vite 7.3.8, Chromium headless 140. Semua akun dan volume pengujian bersifat sementara.

| Pengujian | Hasil |
|---|---|
| Build | npm ci, vue-tsc, Vite, dua ELF Linux CGO nonaktif. release49.py membandingkan 34 acuan, apps, recipes dan digests dengan v48 serta 14 aset tertanam di masing-masing biner. |
| Go | Suite dengan Redis, Compose, Chromium dan streaming lulus 60 tes tingkat atas. 17 dilewati. Race terpisah 58 lulus dan 19 dilewati. Vet lulus. Tes volume besar serta pencatatan puncak memori juga dijalankan terpisah. |
| API | api41.py memeriksa 118 pasangan di kedua arsitektur, termasuk penolakan origin asing untuk mutasi. [Matriks](CAKUPAN-v49.md) mencatat batasnya. |
| Database | SQLite lokal dan Redis 8.0.2. TestRedisACL46/Profile49 menguji putus, sambung ulang, konflik, ID endpoint salah, sandi ditolak, PATCH dan pembacaan profil tersimpan melalui instans modul baru. Empat mesin lainnya tidak diuji ulang. |
| UI | panel.py, passkeys.py, https.py, persistence47.py, visual41.py dan TestBrowser41 lulus. Browser memakai autentikator virtual dan pengecualian trust untuk TLS localhost. Panel memakai jurnal dan respons khusus tes untuk beberapa kondisi UI. |
| Custom | TestCustom49 dan TestCustomIcon49 serta interaksi formulir. Validasi Compose 2.26.1 untuk 27 resep. cek-registry.py --config memeriksa 31 referensi di dua arsitektur. Tidak ada layer vendor yang dipasang. |
| Installer | install.py dan upgrade41.py pada AMD64 dan ARM64 QEMU user mode, Python ARM64. Biner v48 asli dijalankan, akun dibuat dan preferensi diubah. Konflik salinan ditolak. Upgrade, rollback biner, upgrade ulang, login, pembacaan preferensi dan uninstall mempertahankan akun. |
| Gangguan | TestStreams49 menguji pembatalan dua konteks dan kedaluwarsa. Penghentian PTY dan Docker riil, gangguan jaringan NAS, listrik dan reboot systemd tidak dijalankan pada paket akhir. Hasil VM v48 bersifat historis. |

## Kegagalan dan pengulangan

Kompilasi awal bersamaan dengan penyuntingan gagal karena fungsi belum lengkap. Kompilasi ulang setelah integrasi lulus. Pada Chromium font generik berukuran nol sehingga tombol Keluar, langkah instalasi dan konfirmasi restore tidak terlihat. Setelah mengarahkan FONTCONFIG_FILE ke konfigurasi dengan DejaVu dan Liberation, tes diulang dengan pemeriksaan yang sama. Acuan Deploy v6 langsung membuka formulir Jellyfin. Runner yang semula mencoba mengeklik di belakang dialog telah diperbaiki. Tidak ada HTML acuan yang diubah.

## Reproduksi

Gunakan akun biasa, volume kosong, Playwright, Pillow, psutil dan Chromium. Arahkan CHROMIUM, HL_TEST_COMPOSE serta HL_TEST_REDIS_BIN ke program masing-masing. Untuk ARM64 emulasi lihat tests/e2e/target42.py. Gunakan direktori terpisah untuk hasil pengambilan gambar.

```bash
(cd web && npm ci && npm run build)
go test -count=1 -race ./...
go vet ./...
HL_BROWSER41=1 HL_TEST_STREAM47=1 go test -count=1 -v ./...
HL_BROWSER41=1 HL_BROWSER_LARGE49=1 go test -count=1 -v -run '^TestBrowser41$' ./internal/httpapi
HL_LARGE49=1 go test -count=1 -v ./internal/files ./internal/monitor
python3 tests/e2e/api41.py
python3 tests/e2e/panel.py
python3 tests/e2e/https.py
python3 tests/e2e/passkeys.py
HL_CAPTURE=../visual python3 tests/e2e/visual41.py
HL_TABS47=1 HL_TAB_CYCLES=6 python3 tests/e2e/persistence47.py
python3 tests/e2e/release49.py ../Home-Labs-Project-v48.zip
python3 tests/e2e/upgrade41.py ../old/homelabs-linux-amd64 v48
```

## Tes dilewati pada suite utama
- TestStackRestore44
- TestBootExchange45
- TestLocalRegistry39
- TestMultiRegistry41
- TestEngines
- TestPGAdminAccess42
- TestLab35SQL
- TestLab35Engine
- TestMongoLab
- TestLinkLoss47
- TestNFS36
- TestSMBInterrupt40
- TestPower41
- TestFaults41
- TestCutArchive46
- TestVendorRegistry39
- TestVendor41
