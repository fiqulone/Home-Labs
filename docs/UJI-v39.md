# Home Labs v39 · Container dan instalasi

Paket uji untuk Linux. Gunakan [panduan awal](../MULAI.md), [pengaturan monitoring image](UJI-v38.md), [impor dan pemulihan](UJI-v37.md) serta [pengaturan tiap resep dan NAS](UJI-v36.md). Informasi digest dan pemilihan registry di bawah menggantikan catatan versi sebelumnya.

## Persiapan katalog

Paket memuat 31 referensi image untuk 27 resep. Setiap referensi memiliki digest manifest Linux AMD64 dan ARM64. Qucloud tetap Segera. Sebanyak 24 referensi mempertahankan snapshot dari v38. Tujuh tambahan diperoleh dari GitHub Container Registry untuk Immich beserta layanan pendampingnya, Home Assistant, Paperless-ngx, WireGuard dan qBittorrent. LSCR tidak mengembalikan manifest dalam percobaan ini sehingga dua resep LinuxServer baru memakai ghcr.io/linuxserver. Lock lama dengan alamat LSCR tetap dibaca tanpa mengubah berkas. Pemasangan lama tidak dimigrasikan. Pemeriksa melaporkan Terkunci jika repositori berbeda.

Setelah setup, verifikasi sumber image dan ikuti prasyarat di panduan v36. Gunakan akun dan lokasi state layanan panel. Untuk menyiapkan lock tanpa akses ke registry saat persiapan, jalankan dari akar paket.

```bash
python3 tools/prepare-app.py all --bundled
```

Perintah massal melewati lock yang sudah ada dan melaporkan ID yang perlu ditangani. Pastikan variabel yang diperlukan tersedia, antara lain HL_TUNNEL_TOKEN, HL_TS_AUTHKEY, HL_PMA_HOST dan HL_PG_EMAIL. Jika telah memeriksa kebutuhan NET_ADMIN dan mengatur HL_WG_HOST untuk WireGuard, jalankan terpisah.

```bash
python3 tools/prepare-app.py wireguard --bundled --net-admin
```

Perintah satu ID dapat mengganti lock untuk pemasangan berikutnya. Simpan lock secara privat. Tanpa --bundled, alat meminta metadata langsung dari registry. Opsi --pull mengunduh image saat persiapan. Proses deploy panel tetap menjalankan Compose pull dan membutuhkan akses registry. Jangan menaruh token pada baris perintah. Periksa ruang penyimpanan, hak akses, jaringan dan konflik port sebelum memasang aplikasi.

## Container

Buka Container untuk memeriksa layanan, port, status, CPU dan RAM. Filter berdasarkan status atau Update dan cari nama, proyek katalog, image atau port. Urutkan berdasarkan nama, CPU, RAM atau waktu dibuat. Penggunaan CPU dihitung dari dua sampel counter Docker, sehingga nilai belum tersedia pada pembacaan pertama. RAM memakai usage dari Docker. Pembaruan selanjutnya dijadwalkan lima detik setelah putaran terakhir selama halaman terlihat. Maksimal tiga pembacaan statistik berjalan bersamaan.

Kontrol mengharuskan ID container cocok dengan catatan layanan yang dikelola panel. Container eksternal atau layanan yang telah diganti di luar panel bisa tampil hanya baca. Periksa catatan boot dan kepemilikan sebelum mengambil tindakan. Panel tidak mengambil alih container lain otomatis.

## Hasil uji

| Pengujian | Hasil dan batas |
|---|---|
| Registry publik | TestVendorRegistry39 membaca manifest Cloudflare dan digest konfigurasi AMD64 melalui Docker CLI dalam sekitar 60 detik. Batas waktu pemeriksaan per referensi dinaikkan menjadi 180 detik. Sebagian tag publik belum berhasil diperiksa ulang. |
| Resep | Pembuatan 27 lock menggunakan nilai parameter uji dan digest bawaan berhasil tanpa Docker CLI. Validasi Compose v2.36.2 dan validasi pra-instalasi terhadap Docker Engine 27.5.1 di VM lulus untuk 27 resep. |
| Pemasangan nyata di VM | Image uji BusyBox dikirim ke Docker Registry 2.8.3 di loopback lalu dihapus dari cache. Handler Custom Install mengunduh berdasarkan digest, menjalankan Compose, memeriksa port 19239 dan identitas, lalu menjalankan penghapusan terkonfirmasi. Direktori dan container bersih. VM tanpa jaringan luar. DNS internal Docker memberi peringatan iptables dan koneksi keluar belum diuji. |
| Chromium | Alur panel umum pada lebar 390 dan 1366 piksel. Uji khusus daftar Container menggunakan respons terkontrol untuk menguji perubahan CPU, RAM, pengurutan, filter Update dan pencarian port. |
| Pekerjaan tersisa | Menjalankan tiap image vendor, membandingkan semua layar, menguji NAS fisik, gangguan transfer, Armbian ARM64 dan UPS. Hasil uji SMB serta daya VM sebelumnya tercatat di v38 dan v37. |

Jalankan pengujian integrasi khusus pada VM sekali pakai. HL_TEST_VENDOR=1 mengaktifkan uji metadata publik. HL_TEST_LOCAL_IMAGE memerlukan image uji dengan digest yang sudah diterbitkan di registry lab. Uji tersebut membuat lalu menghapus instalasi custom-lab dan memerlukan port 19239 yang kosong. Jangan jalankan pada Docker produksi.
