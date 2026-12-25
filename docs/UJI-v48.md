# Pengujian Home Labs v48 · 21 Desember 2026

Sumber v47 memiliki SHA-256 `680021ffae6c02225a7e736ec5ffc66962a31ddd5145564cad33ab2526ac961a`. Semua percobaan memakai akun, volume dan proses lab. Lihat [hasil per modul dan aplikasi](AUDIT-FITUR-v48.md), [118 operasi](CAKUPAN-v48.md), [visual](visual-v48/README.md), [performa](PERFORMA-v48.md) dan [pekerjaan terbuka](SISA-PEKERJAAN-v48.md).

## Cakupan yang dijalankan

| Bagian | Hasil dan batas |
|---|---|
| Rilis | npm ci, vue-tsc, Vite, Go test, vet dan race. Pada suite dengan Chromium, Redis lokal, Compose dan streaming, 54 tes tingkat atas lulus, 17 dilewati sesuai prasyarat. Beberapa yang dilewati dijalankan secara terpisah di bawah. |
| Kompatibilitas | release48.py membandingkan 34 acuan dan tiga JSON dengan ZIP asal. Dua ELF mengandung 14 aset produksi. Install, upgrade dari biner v47 asli, uninstall dengan state dipertahankan dan api41.py lulus di AMD64 dan ARM64 mode pengguna QEMU. Tidak ada pengujian ulang langsung dari v40–v46. |
| Browser | panel.py, passkeys.py, https.py, visual41.py, persistence47.py, postgres44.py dan TestBrowser41. Termasuk penambahan layanan dan port di formulir, pemulihan SQLite, profil, retensi, pratinjau PostgreSQL 25+1 dan ACL Redis. Opsi fitur yang diatur oleh tes UI tidak membuktikan deploy Docker. |
| Akun | Setup sekali, login, preferensi sesudah restart, origin berbeda, cookie Secure, TOTP, penolakan ulang, penonaktifan serta login setelah 2FA dimatikan, passkey virtual dengan batal lalu hapus dan daftar dibaca ulang. HTTPS localhost memakai sertifikat uji dengan pengecualian trust di browser. TestReadback48 menguji sesi kedua, jurnal SQLite, rencana hapus, sandi dan pembacaan ulang state. |
| Files | TestPages48 membaca 5.101 entri, menolak cursor usang dan input salah. Uji browser dan mount terpisah. Belum mengukur konsumsi RAM daftar sangat besar di HP. |
| PostgreSQL dan Redis | PostgreSQL 17.12 dan Redis 8.0.2 nyata. TestEngines termasuk impor PostgreSQL 202, pembacaan ulang nilai 37, replay, Redis tiga tipe dan TTL. TestRedisACL46 mencakup pemutusan klien, aturan berubah, restart dan kegagalan ACL SAVE sesudah mutasi. Perubahan yang sudah aktif perlu rekonsiliasi jika penyimpanan gagal. |
| MongoDB | TestMongoLab dengan 7.0.14, transfer dan pemeriksaan pemulihan. Versi lab berbeda dari image katalog. |
| MariaDB dan MySQL | TestLab35SQL lulus pada server terpisah di VM, MariaDB 11.8.9 dan MySQL Community 8.4.5. Pengguna, sandi, grant, pencabutan, Transfer42, impor dan pemulihan. Waktu tes 14,28 detik sesudah kedua server siap. |
| Registry | TestRecipes36 memeriksa 27 konfigurasi Compose. cek-registry.py --config memeriksa 31 referensi pada dua arsitektur. Tag qBittorrent, Pi-hole dan Vaultwarden bergeser. Digest disetujui tetap. Bukti pasang 25 resep berasal dari versi terdahulu. |

## Pemulihan dan jaringan

- Debian 13 di QEMU, kernel 6.12.122, systemd PID 1. Tiga identitas boot, linger, user service aktif dan HTTP 401 dari panel tanpa sesi. Reboot biasa lalu pemutusan proses VM saat transaksi SQLite. TestPower41 dan TestFaults41 lulus, termasuk skenario volume lepas, salah identitas, penuh dan hanya baca. Belum ada bukti lengkap boot dengan HOME terlambat dan seluruh aplikasi aktif.
- Dalam VM systemd terpisah, Docker Engine 26.1.5 dan Compose 2.26.1 menggunakan image lokal BusyBox. TestStackRestore44 lulus dalam 99,69 detik termasuk varian asinkron 42,45 detik. Periksa dua layanan, data lama, mode 0640, konflik dan isi dari dalam container. TestLab35Engine lulus 51,46 detik. Dua restart daemon dalam boot yang sama, pemeriksaan generasi proses, isi bind mount, log, CPU dan pilihan stop. Tes memanggil fungsi resume langsung. Waktu tunggu loop otomatis di semua kondisi belum diverifikasi.
- Tiga pemutusan paksa di fase backup, extract dan sync memakai empat boot dengan disk data ext4 tersendiri. TestCutArchive46 melaporkan pemulihan tiap fase, cadangan sebelumnya utuh dan hasil parsial tidak dipublikasikan. Sesudah POWER48-DONE ada pesan I/O pada disk sistem sementara vda saat penghentian. Disk data vdc lolos pemeriksaan. Belum menguji putus saat deploy, uninstall atau kedua sisi pertukaran direktori pada build ini.
- NFS 4.2 dan SMB 3.0 KSMBD dengan sandi SMB sementara. Satu VM tanpa jaringan luar dengan dua namespace jaringan dan veth. Link diturunkan dan dinaikkan saat salinan 128 MiB berlangsung. TestLinkLoss47 lulus dalam 176,74 detik pada NFS dan 86,12 detik pada SMB. Salinan awal keduanya berhasil setelah tersambung lagi. Pemeriksaan hash, arsip terdahulu dan percobaan ulang lulus. TestNFS36 lulus pada kedua mount dalam 17,22 dan 21,39 detik. NFS memakai pembatasan alamat klien, tanpa Kerberos. Belum memakai dua host mandiri.

## Kegagalan dan uji ulang

Tes penonaktifan 2FA sempat gagal 401 karena memakai cookie sebelum rotasi login. Tes kini memeriksa pencabutan sesi lama dan memakai cookie hasil login. TestWeekly43 juga memeriksa hash sesudah jadwal dijalankan dan saat sumber hilang. TestReadback48 memeriksa manifest lokal dan hasil yang tersimpan.

Unit pembuktian boot sempat 203/EXEC dan payload Docker kekurangan docker-proxy. Pemanggilan Bash dan isi paket VM diperbaiki. Proses gabungan berhenti saat uji Docker. Boot dan Docker dinilai dari bukti terpisah. VM SQL sempat kekurangan pustaka libedit dan ncurses serta gagal saat penghentian PID 1. Pengulangan dengan pustaka dan penutupan eksplisit mencapai END48 dan power down. Pengambilan gambar Chromium sebelumnya berhenti saat beban pengujian bersamaan. Pengulangan terpisah berhasil menyelesaikan 42 perbandingan dan pemeriksaan interaksi. Tidak ada hasil percobaan terhenti yang dihitung lulus penuh.

## Reproduksi di lingkungan terisolasi

Jalankan dari akar proyek dengan Go, Node, Python, Chromium, Playwright, psutil dan Pillow. Tentukan CHROMIUM bila lokasi berbeda. Uji bersyarat perlu dependensi masing-masing. Gunakan lingkungan bersih tanpa kredensial produksi.

```bash
(cd web && npm ci && npm run build)
go vet ./...
go test -count=1 ./...
go test -count=1 -race ./...
HL_BROWSER41=1 HL_TEST_STREAM47=1 go test -count=1 -v ./internal/httpapi
python3 tests/e2e/api41.py
python3 tests/e2e/https.py
python3 tests/e2e/panel.py
python3 tests/e2e/passkeys.py
python3 tests/e2e/release48.py ../Home-Labs-Project-v47.zip
CGO_ENABLED=0 go test -c -o ../check ./internal/httpapi
```

Gunakan akun biasa, QEMU x86_64, pexpect, debugfs dan salinan ext4 Debian tanpa partisi yang bersih, kernel dan initrd yang cocok. Jangan menjalankan skrip guest pada host. Siapkan payload tepercaya milik sendiri. Disk dan paket OS tidak disertakan. Perintah berikut menunjukkan urutan argumen. Pembungkus baru merangkum langkah yang dijalankan di lab, sebagian dijalankan langsung dengan perintah QEMU yang setara.

| Runner | Bahan |
|---|---|
| python3 tests/vm47/run.py fs kernel initrd guest.tar | systemd, user manager dan paket pendukung seperti v47. |
| bash tests/docker48/run.sh fs kernel initrd check guest.tar | Arsip pohon sistem guest dengan Engine, docker-proxy, containerd, runc, Compose, BusyBox statis, iptables dan dependensi. |
| bash tests/nas48/run.sh fs kernel initrd nas.tar | check di akar tar, utilitas NFS, CIFS, KSMBD, iproute2 serta modul kernel terkait di guest. |
| python3 tests/power48/run.py fs kernel initrd nas.tar | Memakai check dari tar, membuat disk data privat. |
| bash tests/sql48/run.sh fs kernel initrd sql.tar | check di akar tar, mysql/bin dan distribusi MySQL, usr untuk MariaDB, klien, ncurses, libedit, libbsd dan libmd. |

## Pengujian yang masih memerlukan prasyarat

Gunakan tools/uji-resep.sh dengan ID resep hanya pada daemon kosong di VM sekali pakai. Atur HL_LAB_DOCKER=1 dan HL_DOCKER_SOCKET. Untuk Immich serta Paperless-ngx pilih HL_TEST_VENDOR_RESTORE=1 dan HL_TEST_PROCESSING=1. Siapkan HL_TEST_OCR_PNG untuk pemeriksaan OCR. Tes baru mengunggah konten, memulihkan stack dan memeriksa ulang melalui aplikasi. Lingkungan Docker lokal memiliki image uji kecil. Seluruh layer vendor dan volume kerja untuk kedua stack belum disiapkan dan tes ini belum dijalankan.

Cloudflare Tunnel membutuhkan HL_TUNNEL_TOKEN, HL_TEST_TUNNEL_URL HTTPS tanpa query dan HL_TEST_TUNNEL_MARKER berisi penanda publik unik 16–128 karakter dari origin uji. Tailscale membutuhkan HL_TS_AUTHKEY uji dan status online. Jangan simpan rahasia di proyek atau keluaran tes. Kedua koneksi belum diuji. ARM64 fisik, Android, USB, UPS, sertifikat LAN tepercaya dan beban panjang juga belum terverifikasi.
