# Home Labs · Uji v58

Tanggal 23 Desember 2026, VM sandbox x86_64, Go 1.24.5, Node 24.

## v58 selesai

- Qucloud native: format `ENCRYPTION_KEYS` diperbaiki dari `v1:<base64>` menjadi `v1=<base64>` sesuai config Qucloud asli; format lama membuat server asli gagal start walau biner palsu lulus. Konfigurasi hasil restore `.qcmig` yang ditulis installer sebagai `.env` di akar instalasi kini disalin ke `config/env` yang ditunjuk unit systemd. Tes TestQucloudNative56 dan TestQucloudMigration56 diperkuat untuk kedua hal ini.
- Terminal container: proses turunan uid 65534 di dalam container kini dilacak dan dibersihkan saat sesi ditutup/dicabut, proses nobody lama sebelum sesi tidak ikut dimatikan (TestContainerTerminalDescendant58).
- Engine hilang e2e browser sungguhan (tests/e2e/engine58.py, Chromium): peringatan jelas, navigasi tetap jalan, retry otomatis memulihkan daftar, data terakhir tampil saat Engine mati lagi, tanpa pageerror.
- Bukti Paperless #09 diperkuat untuk mesin Docker sungguhan: unggah teks + PNG OCR sebelum restore; sesudah restore login ulang, cek konten indeks, pencarian, unduhan asli persis byte, berkas media, dan kunci Redis persisten.
- Versi satu sumber 58: panel, installer, UI selaras; installer mengenal upgrade v57 ke v58 dan rollback v57.

## Batas jujur

- Container Docker tidak bisa start di VM sandbox ini, akar terbukti: tanpa CAP_NET_ADMIN, modul bridge tidak ada, dan setns ditolak seccomp (EPERM). Karena itu Paperless vendor sehat, OCR/Redis vendor, dan docker exec sungguhan belum terbukti; image Paperless/PostgreSQL/Redis lengkap dan cocok pin, perintah uji vendor ada di TASKS.md.
- Biner+installer Qucloud resmi dan paket `.qcmig` nyata belum dijalankan; checkout Qucloud lokal tidak memuat kode .qcmig, perlu source/installer rilis terbaru.
- Android/ARM64/UPS fisik, Cloudflare, Tailscale belum diuji.
