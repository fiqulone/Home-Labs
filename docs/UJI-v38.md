# Home Labs v38 · Katalog dan Docker

Baca [panduan menjalankan panel](../MULAI.md), [persiapan aplikasi dan impor database v37](UJI-v37.md) dan [prasyarat resep serta NAS v36](UJI-v36.md). Untuk upgrade, gunakan direktori state yang sama dan jangan ulangi setup.

## Memantau perubahan image

Setelah registrasi HOME dan aktivasi HL_DOCKER_SOCKET, sediakan Docker CLI dalam PATH layanan panel. Gunakan Aplikasi → Laporan Docker untuk melihat status layanan dan waktu pemeriksaan. Tab Update menyaring daftar. Satu aplikasi dengan beberapa layanan yang berubah hanya dihitung sekali. Tombol Detail muncul ketika persiapan belum lengkap atau Docker belum tersedia.

Panel meminta metadata tag katalog saat mulai, setelah pemasangan atau pelepasan dan setiap enam jam. Referensi yang sama diperiksa sekali setiap putaran. Saat pemeriksaan gagal, jeda awal satu menit bertambah sampai satu jam. Variabel HL_IMAGE_CHECK=0 menonaktifkan pemeriksaan ini setelah panel dimulai ulang. Registry akan menerima permintaan metadata dari host. Pemeriksa tidak memasang pembaruan atau memulai ulang layanan.

| Status | Arti |
|---|---|
| Update | Digest konfigurasi image tujuan untuk platform Linux host berbeda dari ImageID container. Periksa catatan penerbit dan buat cadangan sebelum mengubah instalasi. |
| Terkini | Konfigurasi cocok saat diperiksa. |
| Terkunci | Tidak ada tag katalog yang cocok untuk dipantau. |
| Gagal diperiksa | Periksa akses registry, Docker CLI dan arsitektur. |
| Belum ada hasil pemeriksaan | Belum ada hasil untuk layanan yang dapat dikenali. Periksa juga HOME, registrasi layanan dan koneksi Docker. |

Pemeriksaan memakai identitas proyek, ID container dari catatan boot dan layanan yang dimiliki panel. Hanya repositori yang cocok dengan templat bawaan dipantau. Acuan tag mengikuti templat dalam paket. Image instalasi tetap dipatok ke digest. GET /_core/updates memuat hasil terakhir dalam memori dan perubahan imageRevision pada SSE /_core/events memicu pembacaan ulang. Pemeriksaan versi panel melalui manifest lokal tetap terpisah.

## Bukti uji dan cakupan

- Docker Engine 27.5.1 pada VM Linux menerima pemeriksaan koneksi selama 27 validasi pemasangan. Handler panel menguji port dan rencana pemasangan. Docker Compose memvalidasi struktur dengan digest dan parameter pengganti. Image uji lokal dijalankan di VM. Belum ada uji menjalankan semua image vendor. Qucloud tetap Segera.
- TestImageMonitor38 menguji perubahan digest, hasil cocok dan kegagalan dengan respons Docker dan registry simulasi. Permintaan nyata untuk metadata Jellyfin tidak menghasilkan manifest di lingkungan ini. Pembaruan registry langsung belum terverifikasi.
- SMB 3.1.1 dengan akun lokal sementara dan NTLMSSP pada klien CIFS dan ksmbd dalam satu VM. Uji salinan SQLite dan ZIP Files serta pembacaan kembali lulus. NAS fisik, domain dan sambungan terputus belum diuji.
- MySQL dan MariaDB berhasil mengekspor dan mengimpor data uji di VM. [Hasil pemadaman VM dan tiga mesin database lain](UJI-v37.md) berasal dari v37.
- Uji Chromium pada lebar 390 dan 1366 piksel mencakup pencarian, daftar, kisi, pengurutan dan laporan. Pemeriksaan visual difokuskan pada katalog. Seluruh layar, ARM64 fisik dan UPS belum diverifikasi.
