# Pengujian v50 · 22 Desember 2026

Sumber v49 SHA-256 `cc464368d9ef28ca55b3eb3fa550854f845e26fd84c3d3e24245dec5ed82f445`. Paket uji Linux, Go 1.24.10, Vue 3 dan Vite. Data sementara. [Lingkungan VM](../tests/vm50/README.md) dan [kriteria setiap paket](SISA-PEKERJAAN-v50.md).

## Perubahan

- Socket Docker khusus kini menggunakan PID peer Unix dan waktu mulai dockerd untuk mengenali restart. Identitas yang tidak bisa diverifikasi kembali ke identitas boot. Dua restart daemon diuji, termasuk pemulihan otomatis tanpa mengaktifkan container yang sengaja dihentikan.
- Di Custom, batas sumber daya tetap mengikuti layanan saat pilihan utama berpindah. Nomor port yang sama untuk TCP dan UDP diperbolehkan. Konflik protokol yang sama ditunjukkan di kolom dan menahan tombol Lanjut.
- Installer mengenali kedua biner v49, menyimpan versi sebelumnya dan mendukung rollback biner. State tetap di tempatnya.
- Pemilihan tabel dalam tes browser sekarang dibatasi ke hl_demo agar hasil restore database lain tidak membuat tombol ambigu.

## Bukti

| Uji | Hasil dan batas |
|---|---|
| Go | 60 tes tingkat atas lulus dan 20 dilewati pada suite umum dengan Redis, Compose, streaming dan Chromium. Race dan vet lulus. Sejumlah tes bersyarat dijalankan terpisah di bawah. |
| Power | Lima boot ext4. Empat pemutusan paksa saat transaksi SQLite, backup, ekstraksi dan sinkronisasi. Jurnal diperiksa ulang. TestFaults41 menguji penuh, hanya baca dan lepas mount. TestPGAdminAccess42 dan TestSocketPeer50 lulus di guest. |
| Restore | TestStackRestore44 sinkron dan asinkron lulus. Dua pasang boot tambahan memutus VM di kedua sisi RENAME_EXCHANGE. TestBootExchange45 memeriksa rencana, kedua pohon data, layanan tetap berhenti dan rekonsiliasi kedua ditolak. |
| Docker | TestDrives50 menemukan vda 768 MiB. TestLab35Engine memeriksa container, daftar deployment aktif, statistik, log SSE, terminal UID 65534 serta dua restart. |
| Custom | Registry lokal dengan BusyBox. TestLocalRegistry39 memeriksa plan, pengiriman berulang, batas 0,5 CPU dan 128 MiB, baca data serta uninstall. TestMultiRegistry41 memeriksa delapan container, 16 bind, svc7, TCP dan UDP pada port 19239 dan uninstall. Tes ini memanggil handler, uji browser terpisah. |
| Systemd | systemd 257 sebagai PID 1. TestGuest50 membuka WebSocket sebagai UID 1001 ke bash UID 1002 dengan sudo terbatas. Ukuran 33 × 103 dan penutupan sesi diperiksa. Handler daya diuji dengan proses root terpisah, dua penolakan 403 dan respons 202, dilanjutkan reboot dan poweroff guest. |
| Database | SQLite, PostgreSQL 17.12, Redis 8.0.2, MongoDB 7.0.14, MySQL 8.4.5 dan MariaDB 11.8.9. Dua mesin terakhir di VM. Lima server menjalani ekspor, transfer lintas sesi ditolak, pemulihan dan penolakan duplikat. Pratinjau PostgreSQL dan ACL Redis dijalankan lewat browser. Versi pengujian dapat berbeda dari katalog. |
| API | 118 pasangan diuji pada dua biner dengan data minimal. Dua belas bukti sukses tambahan dicatat di [matriks](CAKUPAN-v50.md). Ada pengujian yang langsung memanggil handler. |
| Browser | panel.py, https.py, passkeys.py, postgres44.py, persistence47.py dan visual41.py. TLS localhost memakai pengecualian sertifikat uji dan WebAuthn virtual. Sejumlah tampilan menggunakan respons khusus tes. 48 pasangan tangkapan layar, 192 pemeriksaan lebar tanpa luapan. |
| Integritas | 34 HTML, apps, recipes dan digests identik dengan v49. Empat belas aset tertanam di masing-masing ELF. 27 Compose dan 31 referensi registry diperiksa. Delapan tag berubah. |
| Instalasi | install.py, upgrade41.py dan api41.py pada AMD64 dan emulasi pengguna ARM64. Konflik salinan, upgrade, rollback, upgrade ulang, sesi baru dan pelepasan biner. Unit pengguna aktif di ARM fisik belum diuji. |

## Kendala dan pengulangan

Pustaka libsmartcols, akun PAM dan kesiapan registry sempat menghalangi tes guest. Dependensi dan penantian layanan diperbaiki. Chromium serta beberapa proses QEMU terputus saat berjalan bersamaan. Pengujian diulang dengan beban lebih kecil. Tes database dijalankan ulang setelah menyiapkan hl_demo dan izin ACL secara eksplisit. Tidak ada klaim uji perangkat fisik atau koneksi vendor eksternal.

## Reproduksi

Gunakan instruksi v49 untuk browser dan siapkan lingkungan sementara sesuai [VM](../tests/vm50/README.md). Tes database memerlukan instans khusus yang kosong. Gunakan kredensial sekali pakai. Jangan arahkan ke data operasional.

```bash
(cd web && npm ci && npm run build)
HL_BROWSER41=1 HL_TEST_STREAM47=1 go test -count=1 -v ./...
go test -race -count=1 ./...
go vet ./...
HL_LARGE49=1 go test -count=1 -v ./internal/files ./internal/monitor
HL_BROWSER41=1 HL_BROWSER_LARGE49=1 go test -count=1 -v -run '^TestBrowser41$' ./internal/httpapi
python3 tests/e2e/release50.py ../Home-Labs-Project-v49.zip
python3 tests/e2e/upgrade41.py ../old49/homelabs-linux-amd64 v49
```
