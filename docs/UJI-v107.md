# Home Labs v107 · Pengujian integrasi

24 Desember 2026. Sumber awal v106: `ce3f69d9873e999e334b8a29cf54414e5256542ad2f24c3f98974dfc984a6568`. Paket sumber pengujian v107. Batas utama: restart seluruh layanan rootless masih gagal. Mode khusus restart daemon lulus dua kali di guest.

## Pengujian tambahan pada sumber kerja

`go107-more.jsonl`: vet lulus, 353 PASS, 109 SKIP, 0 FAIL termasuk subtes. [Matriks per nama](TES-TERTUNDA-v107.md) memisahkan hasil lokal dan pengujian dengan prasyarat khusus. Paket sumber final menyertakan perubahan setelah pengarsipan awal serta [instruksi uji Qucloud](../prom.txt).

- `pg107-2.log`: 21 tes PostgreSQL lulus. `maria107-2.log` dan `maria107-3.log`: 9 tes MariaDB lulus setelah klien pemulihan ditambahkan. Subtes `TestLab35SQL/mariadb` juga lulus. Kedua kelompok awal memakai biner tes terdahulu. PostgreSQL lulus ulang 21/21 dengan biner tes yang dibangun kembali (`pg107-full.log`). `mongo107-1.log`: 10 tes MongoDB lulus dengan biner tes yang dibangun dalam runner, di container tanpa jaringan eksternal dalam QEMU. Image diambil di guest sesuai digest katalog.
- `engine107-1.log`: `TestLab35Engine`, `TestStackRestore44`, `TestLocalRegistry39`, `TestMultiRegistry41` dan `TestVendor41` (Adminer) lulus. `vm107-pull51.log`: dua boot dengan pemutusan saat pull; draf dapat dicoba ulang. `stream107.log`: backup dan restore 64 MiB lulus. `local107-2.log`: ACL Redis, proses turunan terminal container dan simulasi Nginx Proxy Manager lulus. Tes keluar cepat dari terminal ditelusuri terpisah.
- `api107-2.log`: `tests/e2e/api41.py` memeriksa 118 pasangan metode dan jalur dengan sesi dan origin. Ekspektasi katalog diperbarui dari 28 ke 27 ID tepat, mencakup 25 resep dan dua aplikasi native. Kode penolakan yang diharapkan ikut diuji. `https107.log`: `tests/e2e/https.py` lulus dengan sertifikat uji lokal.
- `browser107-base.log` dan `browser107-3.log`: `TestBrowser41` lulus di Chromium headless 360 × 780, termasuk login, SQLite, backup, restore, unduh dan jadwal. Mode `HL_BROWSER_LARGE49=1` memeriksa paginasi dan pencarian pada 10.000, 50.000 dan 99.999 berkas. Heap JS sesudah pengumpulan sampah 3,69/3,63/3,64 MiB. Refresh mempertahankan filter; tes sekarang memastikan nilai bertahan dan menghapus filter sebelum menghitung seluruh isi folder lagi.

Unduhan khusus tes di luar sumber: 15 paket Ubuntu di `db107-debs` (postgresql-16, mariadb-server, mariadb-server-core, mariadb-client-core, mysql-server-core-8.0, mysql-client-core-8.0, docker-registry, ksmbd-tools, libaio1t64, liburing2, libllvm17t64, libprotobuf-lite32t64, libmecab2, libevent-core-2.1-7t64, libevent-pthreads-2.1-7t64). Untuk browser: Playwright 1.55.0, greenlet 3.2.4, pyee 13.0.0, typing_extensions 4.15.0 dari wheel dengan SHA-256 diperiksa, Chromium Headless Shell 140.0.7339.16 build 1187 dan libatk1.0-0t64, libatk-bridge2.0-0t64, libatspi2.0-0t64, libxcomposite1, libxdamage1. Ekstraksi lokal ke ruang kerja, tanpa instalasi paket sistem. Uji browser menggunakan `CHROMIUM`, `PYTHONPATH`, `PLAYWRIGHT_NODEJS_PATH` dan `LD_LIBRARY_PATH` khusus proses.

- `pair107-1.log`: dua VM terhubung lewat NIC virtual khusus. NFS 4.2 dan SMB 3.0 masing-masing lulus `TestLinkLoss47`, `TestNFS36` dan `TestReadOnlyNAS53`. SMB juga lulus `TestSMBInterrupt40`. Total tujuh eksekusi dan empat nama unik. Sesudah jaringan terputus lalu tersambung lagi, hash salinan sebelumnya tetap cocok dan percobaan ulang berhasil. Uji ini tidak mencakup NAS fisik.

- `nfs107d.log`: 47 PASS, 0 FAIL, termasuk pendaftaran titik mount terpisah untuk `TestNFS36`. `TestLab35SQL/mysql` lulus dengan MySQL 8.0.46 Ubuntu. Putaran `mysql107-4.log` secara keseluruhan gagal: `TestMySQL8RestoreConflict64` belum mendapat bukti dari image 8.4. Tes khusus 8.4 dicatat terpisah.
- `passkeys107.log`: login dengan autentikator virtual Chromium lulus. `panel.py`, `panel67.py`, `panel81.py` dan `panel83.py` lulus, termasuk skenario dengan respons tiruan. `panel.py` memeriksa 27 entri setelah Immich dihapus. `visual41.py`: 16 tampilan × 12 lebar (320 sampai 1920 piksel), 192 pemeriksaan tanpa luapan horizontal. Perbedaan warna rata-rata terhadap acuan tetap ada, maksimum 20,5 pada tampilan aplikasi v9 lebar 360. Ini belum membuktikan kecocokan visual penuh. Pillow 11.3.0 dan psutil 7.0.0 diekstrak dari wheel yang diperiksa SHA-256 ke ruang kerja browser.

- `mysql84-107.log`: pengulangan menggunakan image MySQL 8.4 sesuai digest AMD64 katalog di QEMU lulus 7/7, termasuk konflik pemulihan, grant parsial, akun host berbeda dan sesi setelah downgrade. Waktu 553,8 detik. Biner MySQL Ubuntu pada percobaan awal menyebut Ubuntu dalam keluaran versi, sehingga tes khusus katalog tidak dapat dibuktikan di situ.
- `browser107-5.log`: putaran gabungan volume41 dan panel80 lulus 56,49 detik. Setiap skrip memakai HOME sementara sendiri. Terminal panel80 menggunakan WebSocket tiruan. `engine58-107.log` lulus dengan socket Docker tiruan. `persist107.log` lulus: pengaturan sesudah start ulang, tiga SSE di tiga tab dan lima siklus buka-tutup tiga tab. Sembilan file descriptor dan sembilan thread tercatat sesudah tiap siklus; pemantauan jangka panjang masih terpisah.
- `upgrade41-107.log`: upgrade v106 ke v107, rollback, upgrade ulang dan pelepasan dengan biner asli di direktori sementara. Login serta preferensi Fahrenheit dipertahankan, salinan konflik ditolak dan berkas akun tetap utuh. Skrip membaca versi dari biner baru untuk memilih nama salinan rollback. `install106.py` (simulasi) dan `install107.py` (AMD64) juga lulus ulang. SHA-256 tiga arsip sama dengan catatan sebelumnya.

- `CGO_ENABLED=1 go test -race -count=1 -buildvcs=false -json ./...`: modul utama 353 PASS, 109 SKIP, 0 FAIL pada tingkat tes dan subtes. Nama yang dilewati sama dengan putaran normal. `homelabs/web` tidak memiliki tes Go. Modul `native/networkserver` lulus vet dan 6/6 dengan deteksi race. Tidak ada peringatan data race pada kedua putaran.
- Pengujian tambahan dengan `-race`: `TestStreaming47` lulus. `TestBrowser41` melewati batas 6,5 detik dua kali saat membuat SQLite. `volume41.py` kini memeriksa status respons POST pembuatan SQLite. Putaran biasa lulus dengan batas semula (`browser107-6.log`). Gabungan volume41 dan panel80 dengan `-race`, `HL_BROWSER_TIMEOUT_MS=35000`, `HL_BROWSER_LARGE49=1` dan `HL_BROWSER80=1` lulus 61,34 detik (`race107-browser3.log`). Batas 35 detik hanya dipakai pada pengulangan tersebut.

- `power107-2.log`: lima boot QEMU dan empat pemutusan paksa. Transaksi SQLite, backup, ekstraksi serta sinkronisasi diuji dengan disk virtual 768 MiB. `TestPower41`, `TestDrives50`, `TestFaults41` dan tiga pemulihan `TestCutArchive46` lulus. `lsblk` telah disertakan di guest. `vm107-system2.log` menunjukkan PTY akun 1002, resize dan pencabutan sesi lulus; perintah restart berakhir 503. Tes daya belum lulus pada putaran ini.
- `maria107-full.log`: seluruh sembilan tes MariaDB dan subtes `TestLab35SQL/mariadb` lulus ulang dengan biner tes yang dibangun kembali. `moved99-107.log`: hanya `TestVendorRegistry39` lulus. Ekspor filesystem Paperless gagal sebelum tes pindah folder. Pengulangan mengalirkan ekspor langsung ke tar dan menambah batas waktu khusus TCG. Tes pindah folder memakai proses aplikasi nyata dengan API engine tiruan.
- `go107-moved.jsonl`: koneksi kedua pada `TestSessionPTY/WSS` gagal memenuhi pemeriksaan konflik. Tes kini menunggu keluaran ukuran PTY pertama sebelum mengharuskan status 409, lalu memeriksa resize dan pencabutan sesi. `pty107-repeat.log`: 10/10 putaran WS dan WSS dengan `-race` lulus. `go107-ptyfix.jsonl` dan `race107-ptyfix.jsonl`: masing-masing 353 PASS, 109 SKIP, 0 FAIL; vet lulus.

- `engines107-3.log`: `TestEngines` lulus di guest PostgreSQL 16 dan Redis dengan `HL_TEST_DUMP=1` dan `HL_TEST_RESTORE=1`. Pengujian mencakup koneksi, cakupan ACL, ekspor privat, impor PostgreSQL sinkron dan asinkron, pembacaan ulang nilai 37 dan penolakan permintaan impor berulang dengan 409. Perintah inisialisasi guest memakai jalur absolut `setpriv` dan pemisah opsi `--`.

- `local107-4.log`: `TestTerminalQuickExit57` lulus 10/10 setelah tes memastikan proses turunan sudah berpindah ke UID 65534 dalam sesi terpisah sebelum perintah keluar. Tidak ada perubahan pada penghentian proses produksi. Keluar saat proses masih berpindah UID belum dibuktikan oleh skenario ini. `TestContainerTerminalDescendant58`, `TestRedisACL46` dan subtes simulasi Nginx Proxy Manager juga lulus dengan penanda PASS masing-masing.

- `unit107-1.log`: 5/5 tahap pengujian `HL107_INSTALL=1` di QEMU AMD64, PID 1 systemd, akun guest UID 1000. Pemasangan v107, upgrade dari salinan biner v106, rollback v106, upgrade ulang v107 dan pelepasan lulus. Empat kali unit pengguna dijalankan dan dihentikan. Setiap kali, halaman HTTP tersedia, unit aktif, `/proc/<PID>/exe` sama dengan biner tujuan, dan proses berhenti sesudah stop. Hash berkas akun berstatus pending dan kedua penanda volume cocok setelah setiap siklus dan pelepasan. Uji ini menghentikan layanan sebelum mengganti biner. Pengujian login dengan akun yang sudah dibuat dilakukan terpisah melalui `upgrade41.py`. Tidak ada unit host yang diaktifkan.

- `vm107-premeta53.log`: dua boot dengan pemutusan setelah data pemulihan tersedia dan sebelum metadata instalasi terbit. `TestBeforeMetadata53` memeriksa rekonsiliasi dua kali, status terputus, isi data, ID container dan tidak adanya duplikasi. Lulus.
- `pgbrowser107-1.log`: pratinjau PostgreSQL serta Redis List, Set, String dan pemeriksaan ACL tercapai. Pembuatan akun tidak berjalan karena mode edit Redis belum diaktifkan. `db107.py browser` kini menyetel `HL_REDIS_ACL=1` untuk proses uji. Server database berada dalam guest QEMU dengan jaringan terbatas. Chromium serta panel sementara menggunakan port loopback acak. Kata sandi dibuat di guest dan diteruskan melalui kanal serial privat.

- `moved99-107b.log`: `TestPaperlessMovedReal99` dan `TestVendorRegistry39` lulus, QEMU keluar 0 setelah 3.647,2 detik. Paperless, PostgreSQL dan Redis memakai filesystem image katalog yang diekspor langsung ke tar dalam guest. Setelah HOME dipindah dan backup dipulihkan, ID dokumen teks, hasil pencarian, unduhan asli dan nilai Redis cocok. Penanda yang dibuat sesudah backup sudah tidak ada. API Docker panel dalam skenario ini menggunakan tiruan. PNG OCR opsional tidak disertakan dalam putaran pemindahan; OCR saat restart diuji terpisah. Pesan tes kini menyebut OCR hanya jika PNG benar-benar diuji.

- `vm107-system3.log`: setelah target dan unit daya systemd disertakan di image guest, `TestGuest50` lulus pada kedua boot. Terminal berjalan dengan UID 1002, ukuran 33 × 103 dan pencabutan sesi berhasil. Endpoint restart dan shutdown masing-masing menolak permintaan tanpa verifikasi atau dengan hostname salah, kemudian mengembalikan 202 untuk permintaan sah. Kernel guest mencatat `Restarting system` dan `Power down`. Permintaan daya dijalankan oleh proses uji root di VM; izin polkit akun produksi tetap perlu diverifikasi. Hasil ini terpisah dari restart Docker rootless dengan live-restore.
- `vm107-installed51.log`: `TestInstalled51` lulus dalam tiga boot dengan pemutusan setelah instalasi dan saat penghapusan. Data pemeriksaan tetap utuh, hanya satu container berjalan saat dilanjutkan, batas 0,5 CPU dan 128 MiB pulih, ikon cocok, status nonaktif dihormati dan penghapusan akhir tidak menyisakan container.

- `vm107-before.log` dan `vm107-exchange.log`: `TestBootExchange45` lulus sebelum dan sesudah pertukaran folder, masing-masing dua boot QEMU. Isi folder aktif dan salinan, identitas layanan serta pencegahan pertukaran ulang sesuai dengan fase pemadaman. Dua skenario dihitung sebagai satu nama tes.
- `pgbrowser107-2.log`: pembuatan akun ACL belum terkonfirmasi. Guest kini menyediakan `aclfile` yang dapat disimpan Redis. `postgres44.py` memeriksa respons HTTP saat membuat akun dan mencabut izin. `pgbrowser107-3.log`: pratinjau PostgreSQL, tiga tipe Redis, pemeriksaan, pembuatan dan pencabutan ACL serta retensi lulus. `engines107-4.log`: `TestEngines` lulus ulang dengan konfigurasi tersebut.
- `go107-acl.jsonl`: vet lulus, 353 PASS, 109 SKIP, 0 FAIL. Tes Qucloud asli kini memakai sandi admin acak untuk instalasi baru dan tidak mencetak isi konfigurasi saat pemeriksaan migrasi gagal. `TestQucloudNative56`, `TestQucloudMigration56` dan `TestQucloudBundleEnv98` lulus dengan data uji. Dua tes asli tetap SKIP. Instalasi baru memerlukan biner dan `HL_TEST_QUCLOUD_FRESH`; migrasi memerlukan biner, berkas `.qcmig` uji dan frasa sandi melalui lingkungan privat.

## Rekap siklus aplikasi berlabel v107

23/23 resep tanpa akun eksternal lulus di QEMU AMD64. Pencocokan per ID mensyaratkan label panel v107, QEMU rc=0, jumlah container terkelola sama dengan yang terpasang, Compose valid, fungsi berhasil, stop/start panel, pemeriksaan HTTP bagi aplikasi web dan RESULT PASS setelah uninstall serta pemeriksaan sisa instalasi. Hasil per ID dapat berasal dari batch campuran; kegagalan ID lain dicatat terpisah. Beberapa build memakai label yang sama selama integrasi. Cloudflare Tunnel dan Tailscale hanya diperiksa sampai validasi Compose dan panel. Cakupan fungsi tiap probe dijelaskan di bawah. Log asli tidak disertakan.

| ID | Log guest | Detik |
|---|---|---:|
| `adguardhome` | `vendor107-adguardhome.log` | 70.8 |
| `adminer` | `vendor107-adguardhome.log` | 59.5 |
| `aria2ariang` | `vendor107-retry1.log` | 59.6 |
| `gitea` | `vendor107-final6.log` | 106.9 |
| `homeassistant` | `vendor107-jh-retry1.log` | 1059.0 |
| `jdownloader2` | `vendor107-jdownloader2.log` | 183.1 |
| `jellyfin` | `vendor107-jh-retry1.log` | 535.3 |
| `mariadb` | `vendor107-adguardhome.log` | 170.6 |
| `mongodb` | `vendor107-final6.log` | 221.4 |
| `mysql` | `vendor107-final6.log` | 366.1 |
| `navidrome` | `vendor107-adguardhome.log` | 88.3 |
| `nextcloud` | `vendor107-nextcloud.log` | 1004.5 |
| `nginxproxymanager` | `vendor107-retry1.log` | 472.8 |
| `paperlessngx` | `vendor107-paperless-retry2.log` | 2703.2 |
| `pgadmin4` | `vendor107-pg-retry2.log` | 1036.7 |
| `phpmyadmin` | `vendor107-final6.log` | 177.4 |
| `pihole` | `vendor107-final6.log` | 116.3 |
| `postgresql` | `vendor107-postgresql.log` | 127.8 |
| `qbittorrent` | `vendor107-final6.log` | 99.3 |
| `redis` | `vendor107-postgresql.log` | 48.1 |
| `syncthing` | `vendor107-postgresql.log` | 108.3 |
| `uptimekuma` | `vendor107-postgresql.log` | 296.5 |
| `vaultwarden` | `vendor107-vault-retry1.log` | 176.3 |

## Build dan pemasangan

Go 1.24.7, Node 26.15.1. Dependensi Go diunduh ke cache kerja untuk modul utama dan `native/networkserver`; frontend menggunakan 52 paket dari `npm ci --no-audit --no-fund` pada tahap v106. QEMU 8.2.2 dan dependensi guest berasal dari paket deb yang diunduh dan diekstrak lokal. Tidak ada instalasi paket sistem. `tools/cek-komentar.sh` memakai lexer HTML, TypeScript dan CSS yang tersedia untuk blok Vue saat Pygments 2.17.2 tidak mengenal alias vue.

Perintah dari akar proyek dengan PATH Go 1.24.7:

```bash
(cd web && npm run build)
go vet ./...
go test -json -buildvcs=false ./...
(cd native/networkserver && go vet ./... && go test ./...)
for arch in amd64 arm64; do
  GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-s -w" -o "build/homelabs-linux-$arch" ./cmd/homelabs
  (cd native/networkserver && GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-s -w" -o "../../build/wgdash-linux-$arch" .)
done
python3 tests/e2e/install106.py
python3 tests/e2e/install107.py ../build106/homelabs-linux-amd64
```

Frontend, vet dan tes native, build dan kedua uji installer lulus. `install106.py` memakai simulasi. `install107.py` menjalankan installer tanpa modifikasi dan memeriksa hash berkas, keluaran `-version` dan unit pengguna dalam HOME sementara: pasang v107, upgrade dari v106, rollback v106, upgrade kembali v107. Unit tidak diaktifkan. Hash v103 dan v104 belum diketahui.

| Biner | SHA-256 |
|---|---|
| panel amd64 | `f24235f0ef20e945ab138d91b4a37c83cafc0b8b5b0d6ac4173f4e2ae2ee5ded` |
| panel arm64 | `873a64f44d0892d1b5249482022799d4aa83e9173d874f2af438d77fb525e659` |
| wgdash amd64 | `7181412e26c3025ed83aa4f6b822cc8bc80209ca9824d5f0b68679d951d1eb1b` |
| wgdash arm64 | `ec40b17d99184c4662234203f4bd04c5fdfc9db188a987c99ea262ec3877c7b3` |

## Bukti guest

Uji lokal pertama dengan `umask 077`: 344 PASS, 110 SKIP, 1 FAIL termasuk subtes. `TestAppBackslashBackupRestore94` membuat berkas mode 0640 yang berubah menjadi 0600 oleh umask, lalu mengharapkan hasil restore 0640. Fixture kini menetapkan mode 0640 eksplisit sesudah pembuatan. Uji terarah lulus tanpa mengubah kode restore. Simulasi `TestRecipeLifecycleAll100`: 24 PASS dan Nginx Proxy Manager SKIP. Pemeriksaan komentar Vue diuji pula dengan tiga komentar sementara di blok TypeScript, HTML dan CSS; ketiganya terdeteksi.

QEMU AMD64, kernel Ubuntu 6.8.0-163-generic, Docker 29.10.2. Semua guest memakai satu flock. Perintah di bawah membutuhkan cache deb dan variabel lingkungan lokal (`HL_QEMU`, `HL_GO`, `HL_HOSTROOT`, `HL_WORK`, `HL_DEBS`, `HL_QEMU_LOCK`, `HL105_DEBS`, `HL105_WORK`, `HL105_KRB5_WORK`, `HL_PANEL`, `HL_PANEL_TEST`), direktori kerja baru serta QEMU di PATH.

```bash
CGO_ENABLED=0 go test -c -o "$HL_PANEL_TEST" ./internal/httpapi
python3 tests/emu105/nfs105_kernel_emu.py
python3 tests/emu105/krb5_kernel_emu.py
HL102_RAM=3072 python3 tests/emu102/rootless_systemd_qemu.py
python3 tests/emu102/vendor_guest.py --mode all25 --debs "$HL_DEBS" --lock "$HL_QEMU_LOCK" --workdir "$HL_WORK" --ram 2048 --timeout 1200 --disk-gb 5
python3 tests/emu102/vendor_guest.py --mode batch --ids "$IDS" --debs "$HL_DEBS" --lock "$HL_QEMU_LOCK" --workdir "$HL_WORK" --ram 3072 --timeout 6400 --disk-gb 12
```

Uji Go kedua: 344 PASS, 110 SKIP, 1 FAIL (`TestNASBundleRetry64`). Pemulihan penanda berbasis jeda 10 ms dapat terjadi terlalu awal. `v63nas_test.go` dan `v64_test.go` kini memulihkan penanda saat probe autentikasi pertama, lalu mengembalikan EACCES agar percobaan ulang tetap wajib. `go test ./internal/httpapi -run '^TestNAS(BundleRetry64|CopyTargetReauth63)$' -count=30` dan `go vet ./internal/httpapi` lulus. Kode produksi NAS tidak berubah.

Putaran ketiga `go vet ./...` dan `go test -json -count=1 -buildvcs=false ./...` selesai dengan kode 0. Dari 455 tes termasuk subtes, 345 PASS, 110 SKIP, 0 FAIL. Paket cmd/homelabs, internal/files, internal/monitor dan internal/httpapi lulus. Paket web dan tests/emu102 tidak memiliki tes Go. Penggabungan helper dua tes NAS dilakukan setelah putaran ketiga dimulai dan diuji terpisah. `TestQucloudNative56`, `TestNetworkServerNative56`, `TestQucloudMigration56` dan `TestQucloudBundleEnv98` lulus pada putaran pertama; dua tes Qucloud asli v98 dilewati karena memerlukan biner dan masukan eksternal.

Sesudah putaran ketiga, `go test -v -count=3 ./tests/emu102` lulus untuk tiga tes baru: keluaran daftar container kosong dibedakan dari respons rusak atau galat HTTP, pemilihan field Compose berbasis JSON, dan pembacaan PNG uji OCR. Hasil PNG ini hanya membuktikan masukan uji. Probe instalasi ulang kini memeriksa penanda boot, fungsi aplikasi pada kedua pemasangan, perubahan status eth0 di guest dan sisa instalasi. Uji Redis dijalankan dengan `python3 tests/emu102/vendor_guest.py --mode reinstall --ids redis --debs "$HL_DEBS" --lock "$HL_QEMU_LOCK" --workdir "$HL_WORK" --ram 2048 --timeout 2400 --disk-gb 5`. Redis v107 lulus mode reinstall dalam 91,2 detik. Fungsi PING, SET dan GET berhasil pada pemasangan pertama dan pemasangan ulang dari cache saat eth0 guest terkonfirmasi nonaktif. Parser menerima log lengkap dan menolak salinan tanpa bukti eth0 turun. Mode ini tidak mencakup stop/start panel. Pemeriksaan tambahan atas respons rusak diterapkan setelah antrean awal dimulai. Simulasi lokal Nginx Proxy Manager dilewati karena port TCP 8080 dipakai proses lain; proses tersebut tidak diubah.

Putaran keempat setelah perubahan tes NAS dan probe: `go vet ./...` dan `go test -json -buildvcs=false -count=1 ./...` lulus. Total termasuk subtes: 458 dijalankan, 348 PASS, 110 SKIP, 0 FAIL. Lima paket lulus termasuk `tests/emu102`; `web` tidak memiliki tes Go. SKIP tidak dihitung sebagai keberhasilan integrasi.

Pengujian awal dilakukan sebelum versi internal dinaikkan dari 106 ke 107.

- MySQL 341,8 s, Gitea 106,9 s, Pi-hole 115,8 s, MongoDB 229,7 s, phpMyAdmin 188,7 s lulus pasang, periksa fungsi, stop/start dan hapus instalasi uji. Gitea memakai `INSTALL_LOCK` dan secret acak. MongoDB memakai opsi timeout pada URI. phpMyAdmin diuji sampai halaman web.
- Guest `compose107.log` (label internal v106, 72,6 detik) menjalankan `docker compose config -q` nyata 25/25 dan validasi rencana panel 25/25, ready=25, locked=25. Pemeriksaan ini tidak menjalankan semua container. Pengulangan `compose107b.log` label v107 setelah perubahan pgAdmin: configPass=25, validatePass=25, ready=25, locked=25 dalam 66,1 detik. Koneksi Cloudflare dan Tailscale eksternal tidak diuji.
- Regresi qBittorrent: beberapa percobaan login gagal 401. Skrip percobaan yang mematikan validasi Host dibuang. Port target mengikuti pilihan pengguna dan probe mengambil sandi sesi sementara. pgAdmin memakai `/login`, cookie sesi, token CSRF dan pemeriksaan `/browser/` tanpa mengikuti pengalihan.
- NFS: laporan awal 45 PASS tidak sah untuk dua tes Go karena keduanya SKIP. Harness kini memeriksa nama variabel, baris PASS eksplisit dan konfigurasi kernel yang sesuai. Kerberos `sec=krb5p` awal lulus tulis/baca dan unmount, belum memeriksa hash.

Uji ulang NFS `nfs107.log`: 43 PASS, 1 FAIL dalam 166,9 detik. `TestNASRealMount102` dan `TestNASRealDetach102` benar-benar lulus, hash berkas baik tetap sama sesudah pelepasan mount. UDP ditolak rc=32 dengan `CONFIG_NFS_DISABLE_UDP_SUPPORT=y`. Percobaan mengunci dari mount kedua mendapat rc=0 saat seharusnya konflik. Harness lama menunggu dua detik tanpa memastikan kunci pertama sudah dipegang. Uji ulang memakai berkas penanda setelah akuisisi kunci dan pelepasan eksplisit, pemeriksaan status kedua proses, serta batas waktu. Sintaks init diperiksa dengan `sh -n`. Pengulangan `nfs107b.log` lulus 44/44 dalam 126,4 detik. Penanda pemegang kunci baru terlihat setelah 85 siklus tunggu. Proses kedua ditolak rc=1, pemegang selesai rc=0 dan penguncian berikutnya berhasil. Bukti berlaku untuk dua mount pada satu kernel dan UDP ditolak oleh konfigurasi kernel.

Kerberos `krb107.log`: KRB5_RC=0, pass=1 fail=0, QEMU rc=0, 16,6 detik. Skrip dalam staging sama dengan `krb5_guest.sh` saat pemeriksaan. Mount NFSv3 memakai sec=krb5p sesuai /proc/mounts, SHA-256 masukan acak 65.536 byte sama dengan hasil baca di mount dan export server, lalu unmount lulus. Nilai digest tidak dicetak oleh filter log host. Uji lokal satu guest.

## Hasil batch lanjutan

`IDS=qbittorrent,pgadmin4,aria2ariang,nginxproxymanager` dengan RAM 2560 MiB, timeout 4200 detik: qBittorrent 5.3.1 PASS 213,3 detik (login 204, versi 200, HTTP sesudah start 200). pgAdmin gagal 857,7 detik tanpa respons, Aria2 gagal 38 detik karena koneksi RPC terputus dan Nginx Proxy Manager gagal 409,3 detik karena API 502. Percobaan baru memakai port internal pgAdmin 5050 dengan `PGADMIN_LISTEN_PORT`, retry RPC dan pembacaan layanan aria2, serta pemeriksaan kesiapan API dan pembuatan pengguna awal Nginx Proxy Manager mengikuti alur setup upstream. Pengulangan `vendor107-retry1.log`: Aria2 lulus 59,6 detik (UI dan RPC versi), Nginx Proxy Manager lulus 472,8 detik (buat admin 201, login dan profil 200). pgAdmin login dan dashboard 200, gagal setelah start ulang (HTTP 0 setelah jendela 180 detik). Uninstall berhasil. Pengulangan `IDS=pgadmin4` (`vendor107-pg-retry2.log`, v107) lulus 1036,7 detik: halaman login, POST login dan dashboard HTTP 200 sebelum dan setelah stop/start panel menggunakan sesi baru, lalu uninstall dan pemeriksaan residu lulus. Batas tunggu halaman login 600 detik. Hash panel di atas diperbarui setelah perubahan pgAdmin; uji installer asli lulus kembali. Putaran kelima setelah perubahan ini: `go vet ./...` dan `go test -json -count=1 -buildvcs=false ./...` lulus, 348 PASS, 110 SKIP, 0 FAIL. Simulasi lokal Aria2 dan pgAdmin lulus. Bukti fungsi di guest tetap diperiksa terpisah.

Atas izin pemilik, 13 cache Go sementara, satu disk dan staging diagnostik qBittorrent lama serta dua staging NFS/Kerberos lama di workspace dibersihkan (4,34 GiB). Log, biner rujukan dan sumber dipertahankan.

`IDS=jdownloader2,homeassistant,jellyfin`: JDownloader2 lulus (183,1 detik, HTTP 200, halaman 18.436 byte, stop/start, uninstall; tanpa unduhan eksternal). Home Assistant masih mengunduh image ketika probe berhenti setelah 843 detik. Jellyfin selesai setup tetapi autentikasi HTTP 400 setelah 525,3 detik. Uji ulang `IDS=jellyfin,homeassistant` (`vendor107-jh-retry1.log`) lulus 2/2. Jellyfin 535,3 detik: setup 204, login dan /Users/Me 200. Home Assistant 1059,0 detik: UI dan onboarding 200 dengan empat tahap. Keduanya lulus stop/start panel, HTTP 200 sesudah start, uninstall dan pemeriksaan residu. Belum menguji pemutaran media atau perangkat otomasi fisik. Batas waktu panel Home Assistant dinaikkan dari 15 ke 32 menit dan probe menjadi 40 menit; probe standar menjadi 18 menit. Jellyfin memakai header Authorization MediaBrowser dan wajib membaca /Users/Me. Error kompilasi sementara pada konversi respons probe ke string telah dikoreksi. Kedua biner panel dibangun ulang setelah perubahan timeout, hash di atas diperbarui dan installer AMD64 lulus kembali.

Putaran keenam setelah perubahan Home Assistant, Jellyfin dan penambahan dua tes probe: `go vet ./...` dan `go test -json -count=1 -buildvcs=false ./...` lulus. Dari 460 tes termasuk subtes, 350 PASS, 110 SKIP, 0 FAIL. Pengujian Go ini tidak menentukan hasil vendor di QEMU.

Paperless pertama (`IDS=paperlessngx`): job ready setelah 1745,2 detik, 3/3 container terkelola berjalan, compose config lulus, halaman, token dan unggah HTTP 200. OCR/pencarian gagal setelah 15 menit menunggu; hasil fungsi gagal pada 2670,4 detik. Uninstall uji berhasil. Penyebab belum dipastikan. Uji ulang menggunakan `tests/emu102/testdata/ocr107.png`, gambar uji 1200×800 berisi teks biasa yang dibuat lokal dengan Cairo dan DejaVu Sans yang sudah tersedia. Probe baru memeriksa status tugas, isi hasil OCR, ID yang sama dalam pencarian, lalu kesamaan byte unduhan. `go test -count=1 -v ./tests/emu102` 6/6 PASS. Ini belum membuktikan OCR di guest. Uji ulang masuk antrean.

Putaran ketujuh setelah pembaruan probe Paperless dan pgAdmin: `go vet ./...` dan `go test -json -count=1 -buildvcs=false ./...` lulus. Total 461 tes termasuk subtes: 351 PASS, 110 SKIP, 0 FAIL. Lima paket lulus, `web` tanpa tes Go.

`vendor107-paperless-retry1.log`: tiga container berjalan setelah 1744,5 detik. Token, unggah dan unduh HTTP 200, OCR dan indeks lulus, berkas asli sama persis. Setelah stop/start, halaman belum merespons dalam 180 detik. Siklus gagal pada 2085,1 detik dan uninstall berhasil. Uji berikutnya memberi waktu 900 detik untuk halaman, login kembali, memeriksa ID dan teks dari indeks serta mengunduh dokumen yang sama tanpa unggah baru. `TestPaperAfterStart107` lulus tiga pengulangan dengan server simulasi (kasus positif, ID salah, isi berubah).

`vendor107-paperless-retry2.log` v107: siklus Paperless lulus dalam 2703,2 detik. Login, unggah, OCR, pencarian dan unduhan asli berhasil. Sesudah stop/start dari panel, login baru dan pencarian menemukan ID yang sama tanpa unggah ulang, unduh HTTP 200 dan isi cocok byte demi byte. Uninstall serta pemeriksaan residu lulus. Uji ini tidak mencakup pemulihan backup ke folder berbeda.

Dua log batch berikutnya menambah lima siklus lulus. `vendor107-nextcloud.log`: Nextcloud 1004,5 detik, status installed, WebDAV PUT 201 dan GET 200 dengan isi sesuai, HTTP 200 sesudah restart. `vendor107-adguardhome.log`: AdGuard Home 70,8 detik dengan login, rewrite dan satu jawaban DNS; Adminer 59,5 detik dengan halaman login; MariaDB 170,6 detik dengan SQL; Navidrome 88,3 detik dengan login dan ping API. Keduanya memuat PASS vendor_guest. Total 18/23 siklus yang dapat diuji tanpa akun eksternal.

`vendor107-postgresql.log`: empat siklus lulus, PostgreSQL 127,8 detik (SQL), Redis 48,1 detik (PING/SET/GET), Syncthing 108,3 detik (status dan folder), Uptime Kuma 296,5 detik (halaman dan API entry). Vaultwarden: admin 200 dan daftar pengguna valid, tetapi indikator UI pendaftaran tidak menunjukkan nonaktif. Opsi undangan memengaruhi indikator ini. Uji ulang mewajibkan SIGNUPS_ALLOWED=false serta HTTP 400 dengan pesan penolakan pendaftaran untuk alamat acak tanpa undangan di domain .invalid. `TestRegistrationEvidence107` lulus. Total 22/23 ID unik dengan baris RESULT PASS pada log sesi; status batch awal yang juga memuat kegagalan tetap FAIL.

Putaran kedelapan: `go vet ./...` dan `go test -json -count=1 -buildvcs=false ./...` selesai kode 0, 462 tes termasuk subtes, 352 PASS, 110 SKIP, 0 FAIL. Nginx Proxy Manager dilewati di simulasi port, lulus dalam guest. Pengulangan frontend termasuk vue-tsc, vet dan tes native, keempat build (hash identik) serta kedua installer lulus. Enam siklus sebelumnya memakai label v106, 16 siklus berlabel v107. Pengulangan `IDS=mysql,gitea,pihole,mongodb,phpmyadmin,qbittorrent` lulus 6/6, label v107, QEMU 1116,4 detik rc=0.

`vendor107-vault-retry1.log` v107: Vaultwarden lulus 176,3 detik. Pendaftaran tanpa undangan ditolak HTTP 400 dengan pesan yang diharapkan dan SIGNUPS_ALLOWED=false, meskipun halaman masih menampilkan opsi pendaftaran. Login admin dan daftar pengguna HTTP 200, stop/start, HTTP 200 setelah start dan uninstall lulus. Total lintas build 23/23, termasuk 17 dengan label v107.

## Rootless systemd

Percobaan pertama `rootless107-1.log` berhenti pada timeout 420 detik. systemd berjalan tetapi eksekusi `/hltest.sh` gagal 203/EXEC; tidak ada bukti rootless. Perbaikan pada `tests/emu102/rootless_systemd_qemu.py`: siapkan tautan bin/sbin/lib di root guest secara eksplisit, sertakan runc, udevadm, mount, ldconfig dan systemd-tmpfiles, periksa keberadaan executable sebelum switch_root, lalu jalankan skrip melalui `/usr/bin/busybox sh`. Kedua skrip lulus `sh -n`. Percobaan kedua `rootless107-2.log` dengan `HL102_TIMEOUT=540` berhasil boot systemd 255 PID 1, memuat 37 modul dan membuat sesi pengguna. RootlessKit dari paket terpisah tidak mengenal `--detach-netns`, sehingga daemon gagal. Hitungan awal nol karena prefiks konsol systemd; parser yang diperbaiki mengenali tiga tahap lulus dalam log ini. Percobaan ketiga memakai RootlessKit dari paket docker-ce-rootless-extras yang telah tersedia dan melarang pull untuk dua container uji lokal.

Percobaan ketiga `rootless107-3.log`: boot, modul dan sesi pengguna berhasil. Socket terbentuk tetapi `systemctl --user start` keluar 1 dan Docker tidak bisa dihubungi. Angka 4 PASS pada ringkasan lama memuat satu hasil keliru: kata running pada pesan galat daemon cocok dengan pola status. Hanya tiga tahap awal terbukti. Uji keempat mewajibkan respons versi server, status sukses inspect, format ID/PID/waktu mulai/status yang tepat dan bukti aktivitas proses. PATH unit guest kini mencakup sbin untuk iptables, log unit diambil saat gagal. Uji sintaks shell dan simulasi keluaran inspect sah serta dua variasi pesan galat lulus. Belum ada bukti live-restore rootless.

Percobaan keempat `rootless107-4.log`: 6 tahap awal lulus, termasuk Docker 29.10.2 server, rootless, cgroup systemd/2 dan live=true. Pembuatan container gagal di runc saat permintaan unit scope ke systemd melewati batas waktu. Percobaan kelima mengaktifkan D-Bus pengguna sebelum daemon dan memeriksa ping serta pembuatan scope secara mandiri. `sh -n` lulus. Belum ada bukti bahwa container bertahan saat daemon berhenti.

Percobaan kelima `rootless107-5.log`: 13 PASS, 2 FAIL. D-Bus dan scope pengguna lulus, container aktif, statistik CPU/memori/PID terbaca, memory.max=33554432 dan pids.max=16 sesuai, port HTTP merespons dan panel memeriksa ID melalui XDG. Penghitung proses bertambah saat daemon berhenti. Sesudah daemon kembali, penghitung masih naik tetapi inspect tidak menemukan status running dan exec gagal. Live-restore lengkap gagal. Uji keenam memakai exec-root di runtime pengguna, overlay2 dan log pemulihan daemon.

Percobaan keenam `rootless107-6.log` dengan overlay2: 13/15 lulus. Kedua shim gagal dimuat ulang karena socket `/run/containerd/s/` tidak ditemukan saat koneksi TTRPC. Kedua sandbox dihapus sebagai stale dengan isRestore=false. Percobaan ketujuh memakai `HL107_SHIM_RUNTIME=1` pada perintah rootless untuk mengarahkan direktori socket ke runtime sesi pengguna dari dalam namespace guest. Pemeriksaan ke-16 mengharuskan HTTP yang sama sesudah restart. Tiga skrip guest lulus `sh -n`. Opsi ini khusus harness, tidak terpasang oleh installer.

### Hasil akhir rootless dan audit gabungan

- Percobaan 7: socket shim di runtime pengguna, 14/16 lulus. Adopsi berhasil, tetapi exec gagal saat setns dan HTTP tidak kembali. Restart seluruh layanan systemd belum lulus.
- Percobaan 8 dan 9: hanya dockerd dihentikan dan dimulai lagi dalam RootlessKit yang sama. Masing-masing 16/17 lulus; exec berhasil, HTTP gagal karena konflik pemetaan port di RootlessKit. Percobaan 9 memakai namespace jaringan terpasang. Percobaan 10 berhenti karena pemeriksaan mengharapkan satu pemetaan, sedangkan guest memiliki tcp4 dan tcp6.
- Percobaan 11 dan 12: 17/17 lulus dua kali (108,0 dan 111,1 detik, QEMU rc=0). `tests/emu102/guestport107.go` hanya dipakai dalam guest khusus untuk melepaskan pasangan pemetaan TCP 18080 setelah dockerd berhenti. Docker membuat ulang pemetaan. PID daemon berubah, ID, PID dan waktu mulai container sama, heartbeat bertambah selama daemon mati, exec dan HTTP pulih. Parser terakhir mewajibkan semua 17 penanda. Ini konfigurasi uji dengan supervisor khusus; installer dan layanan produksi tidak diubah. Jangan mengandalkan live-restore saat restart seluruh layanan atau mengasumsikan koneksi tanpa jeda.

```bash
HL107_GUEST_PORT=1 HL107_ATTACHED_NETNS=1 HL107_DAEMON_ONLY=1 HL102_RAM=3072 HL102_TIMEOUT=540 python3 tests/emu102/rootless_systemd_qemu.py
```

Pengulangan akhir `go vet ./...`, `go vet tests/emu102/guestport107.go` dan `go test -json -count=1 -buildvcs=false ./...` lulus: 352 PASS, 110 SKIP, 0 FAIL termasuk subtes. Untuk verifikasi sumber gunakan `sha256sum -c SHA256SUMS`, `bash tools/cek-progress.sh`, `python3 tests/emu103/audit_resep.py`, `python3 tests/emu103/audit104.py` dan `python3 tests/emu105/audit_akhir.py`. ZIP sumber tidak memuat biner atau dependensi hasil build.

## Pemeriksaan tambahan untuk tiga kelompok uji

- Docker: 23 dari 25 ID memiliki cabang uji fungsi. Cloudflare Tunnel dan Tailscale tanpa akun tidak boleh lulus lewat respons HTTP umum. `go test -count=1 -v ./tests/emu102` lulus 5/5, termasuk dua tambahan untuk status pendaftaran Vaultwarden dan penolakan probe tanpa dukungan; `go vet ./tests/emu102` lulus. Probe Vaultwarden kini memeriksa isi JSON pengguna admin, Syncthing memeriksa ID folder dan Home Assistant memeriksa langkah onboarding. Guest yang sudah dibangun sebelumnya memakai pemeriksaan lama.
- NFS: hasil akhir memerlukan bukti publish, detach, perlindungan versi baik, konflik dan perolehan kembali kunci, serta salah satu hasil UDP sesuai konfigurasi kernel. Kerberos dijalankan secara terpisah.
- Rootless: pemeriksaan berikutnya mencocokkan nilai persis memory.max dan pids.max, serta mewajibkan exec sesudah restore membaca identitas proses dan penghitung yang tidak mundur. Versi sebelumnya hanya mencari penanda exec. `sh -n` lulus untuk kedua skrip rootless dan init NFS/Kerberos. Perubahan setelah guest masuk antrean memerlukan pemeriksaan saat boot berikutnya.

## Pelaporan selama QEMU berjalan

Peluncuran baru `vendor_guest.py` mencetak PROGRESS berisi waktu, ID yang diminta dan tahap saja. Pengujian proses lokal memverifikasi penyaringan detail, exit 7 dan timeout. Pemeriksaan hasil akhir mewajibkan kode probe nol, penanda selesai, dan hasil per ID sesuai urutan. Uji ulang parser pada log lama MySQL, batch campuran dan Compose menghasilkan keputusan yang sesuai; batch tidak lengkap dan kode gagal ditolak. Skrip yang sudah berjalan tetap menggunakan mekanisme awal.

## Batas dan penyimpangan

Pada tahap diagnostik sebelumnya Docker host dipakai di luar izin untuk Gitea, MongoDB, qBittorrent dan pgAdmin. Ada port host sementara, berkas uji di luar workspace, percobaan mount baca-saja citra guest yang gagal, serta pembersihan kontainer dan direktori sementara tanpa izin khusus. Cache image dan sisa berkas host tidak diverifikasi. Beberapa nilai uji sementara muncul di keluaran diagnostik lama. Log mentah dan disk guest dikecualikan dari paket. Hasil host tidak digunakan sebagai bukti guest.

ARM64 hanya dikompilasi silang. Android, perangkat ARM64, UPS, boot/media/UUID fisik, LAN/NAS fisik, akun eksternal, `.qcmig` produksi dan observasi berhari-hari memerlukan pengujian pemilik. Qucloud tetap native, networkserver tetap `wgdash` native dan Immich tetap dikeluarkan.

## Lanjutan sesudah pengemasan v107

[Laporan lengkap, termasuk 109 SKIP](TES-TERTUNDA-v107.md). Hanya sumber kerja dan tes berubah. Percobaan 13–15 menggunakan variabel QEMU dan biner seperti sebelumnya, masing-masing dalam shell bersih:

```bash
HL107_SHIM_RUNTIME=1 HL107_ATTACHED_NETNS=1 python3 tests/emu102/rootless_systemd_qemu.py
HL107_COLD_RESTART=1 python3 tests/emu102/rootless_systemd_qemu.py
HL107_GUEST_PORT=1 HL107_ATTACHED_NETNS=1 HL107_DAEMON_ONLY=1 python3 tests/emu102/rootless_systemd_qemu.py
```

Tes socket sebelumnya dilewati karena nama direktori sementara terlalu panjang. Alias sementara melalui `/proc` meluluskan tes terarah, tetapi saat dipakai global menghasilkan 44 FAIL termasuk subtes. Alias ditinggalkan. `internal/httpapi/docker69_test.go` kini memakai direktori pendek privat untuk satu socket dan menolak kegagalan listen. Dengan TMPDIR kerja biasa, `go vet ./...` dan `go test -json -count=1 -buildvcs=false ./...` lulus, 353 PASS, 109 SKIP, 0 FAIL.

### Pemulihan panel dan tes penyimpanan tambahan

Dengan lingkungan QEMU di atas, biner tes yang baru dibangun dan direktori kerja privat, jalankan dari akar sumber:

```bash
CGO_ENABLED=0 go test -c -o "$HL_PANEL_TEST" ./internal/httpapi
CGO_ENABLED=0 go test -c -o "$HL_FILES_TEST" ./internal/files
HL107_COLD_RESTART=1 HL107_PANEL_RECOVERY=1 python3 tests/emu102/rootless_systemd_qemu.py
HL107_STORAGE=1 python3 tests/emu102/rootless_systemd_qemu.py
```

Dua pengulangan per mode: 17/17 untuk pemulihan lewat fungsi panel setelah restart penuh dengan jeda dan 26/26 untuk penyimpanan. Mode penyimpanan menjalankan dua biner tes di guest sementara, memerlukan hasil PASS per nama dan kode nol kedua proses. Mode panel memakai rencana uji dua layanan dan Docker API nyata, tanpa `docker start` dari skrip pada jalur ini. Restart penuh dengan live-restore tetap gagal pada exec dan HTTP. `go vet ./...` lulus, putaran Go lokal 353 PASS, 109 SKIP, 0 FAIL. Lihat [rincian per tes](TES-TERTUNDA-v107.md).
