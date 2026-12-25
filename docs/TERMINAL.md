# Home Labs · Terminal Server v2.1 Night

**Opsi A · Local PTY · dikunci 19 Desember 2026.** [Terminal v2.1 Night](../Home-Labs-Terminal-Server-v2.1-Night.html) menjadi acuan visual dan interaksi. HTML hanya menyimulasikan perintah dan keluaran. Gunakan data fiktif.

## Membuka terminal

Dari Manajemen Server, pilih Terminal. Dashboard tidak membuka sesi di latar. Setelah akses disetujui, tampilkan langsung prompt tanpa formulir SSH, banner Welcome, nama distro, statistik atau waktu login. Contoh `admin@homelabs:~$` hanya data demo. Shell produksi menentukan akun, host dan direktori sebenarnya. Antarmuka berlaku untuk Linux tanpa mengasumsikan Armbian.

| Kontrol | Perilaku |
|---|---|
| Merah | Minta konfirmasi sebelum mengakhiri sesi. Batal kembali ke terminal. |
| Kuning | Minimalkan ke Manajemen Server. Lanjutkan sesi yang masih aktif tanpa membuka proses baru. |
| Hijau | Masuk atau keluar layar penuh. Hitung ulang ukuran PTY. |
| Pencarian dan menu | Pertahankan pencarian, riwayat sesi, salin keluaran, bersihkan layar dan pengaturan sesuai HTML. |

## Akses host

Backend Go membuka pseudoterminal lokal di host Linux. Gunakan xterm.js pada klien produksi. Koneksi lokal ini tidak memerlukan layanan SSH, port 22, kunci SSH atau password Linux. Autentikasi Home Labs tetap wajib. Jika perintah tertentu meminta autentikasi sistem, ikuti kebijakan host tanpa menyimpan jawaban atau memberikan hak otomatis.

1. Sebelum upgrade `GET /_core/terminal/ws`, validasi sesi admin, izin Terminal, Origin yang diizinkan dan masa berlaku autentikasi. Tolak jika pemeriksaan gagal. Gunakan HTTPS dan WSS untuk akses jaringan, termasuk melalui Cloudflare Tunnel. Untuk akses internet, minta verifikasi ulang jika autentikasi tidak lagi baru sesuai kebijakan panel. Gunakan passkey bila diaktifkan.
2. Petakan identitas ke akun OS terbatas yang ditentukan server. Jangan menerima akun atau shell bebas dari klien. Tanpa root otomatis, akses socket Docker, grup istimewa atau pewarisan rahasia proses backend. Jika pemetaan belum tersedia, jangan buka shell.
3. Gunakan satu WebSocket per sesi PTY. Pisahkan input, output, perubahan ukuran dan penutupan. Batasi sesi bersamaan, ukuran pesan, antrean dan durasi. Jangan masukkan token ke URL. Catat hanya metadata akses dan hasil penutupan. Jangan merekam ketikan, isi layar atau rahasia. Simpan riwayat UI hanya di memori sesi dan jangan masukkan input tersembunyi ke riwayat.
4. Minimalkan hanya selama koneksi masih sah. Saat logout, izin dicabut, batas waktu tercapai atau koneksi putus, tutup kanal, PTY dan kelompok proses terkait. Bersihkan riwayat UI. Setelah putus, pengguna memulai sesi baru tanpa memutar ulang perintah.

Terminal container memakai `GET /_core/containers/{id}/terminal/ws` dengan pemeriksaan izin per container. Log instalasi memakai SSE `GET /_core/jobs/{id}/events`. Keduanya tidak memberi akses ke shell host.

## Uji penerimaan sebelum aktivasi

- Uji host dengan SSH dimatikan. Pastikan sesi berizin mencapai prompt akun terbatas dan pembukaan Dashboard saja tidak menghasilkan proses.
- Tolak sesi kedaluwarsa, izin kurang atau Origin asing sebelum membuat PTY. Uji pencabutan akses saat sesi aktif.
- Periksa keyboard Android, rotasi layar, fokus keyboard fisik, minimalkan, lanjutkan, layar penuh serta batal tutup. Pastikan keyboard virtual tidak menutup baris input.
- Putuskan koneksi dan uji timeout ketika diminimalkan. Pastikan proses selesai, riwayat UI kosong dan tidak ada sesi lama yang dapat dilanjutkan.

## Integrasi [Settings v2 Night](SETTINGS.md) · v29

Tutup PTY dan koneksi terkait saat sesi dicabut melalui Pengaturan atau kedaluwarsa.

## Regresi v47

Panel melepas pendengar paste dan resize sebelum elemen terminal dibongkar, membersihkan dekorasi pencarian saat kueri kosong dan menghindari pengambilan fokus pada koneksi yang dibuka ketika terminal diminimalkan. Pengujian emulasi layar HP tidak mengesahkan keyboard fisik.
