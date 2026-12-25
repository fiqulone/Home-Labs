# Home Labs v52 · 22 Desember 2026

Paket pengujian. Sumber v51 SHA-256 `8b42de51c8703a86b9d63f9d8464985c3398e9c3a8d25dd3581fa9b5f6b3eea1`. Acuan v48 SHA-256 `014d6b0b887ba3562f7b3984106e47b00145f869061aec900dbdb1a5fd1ef94a`. Tidak ada perubahan server produksi.

## Perilaku yang berubah

- Sebelumnya setiap perubahan batas container mengganti satu pasang nilai untuk seluruh instalasi. Sekarang GET menyajikan batas utama dan pendamping terpisah. PATCH membandingkan ID Docker dengan layanan di rencana boot serta memeriksa kapasitas gabungan sebelum mengubah Engine. Penulisan dilakukan setelah verifikasi langsung. Jika penyimpanan gagal, aplikasi mencoba mengembalikan batas semula.
- Catatan lama satu layanan tetap dibaca. Untuk catatan lama dengan beberapa layanan, panel memeriksa seluruh ID lewat Engine, lalu menyimpan format baru saat pengubahan berikutnya. Jika verifikasi gagal, panel menolak menebak. File yang tidak cocok dengan manifest juga ditolak. Pembuatan ulang dari Compose masih menggunakan batas pada waktu instalasi. Berhenti paksa tepat antara pembaruan Docker dan penulisan catatan tetap memerlukan rekonsiliasi.
- Panel Batas memuat nilai tersimpan sesuai layanan. Impor Compose tidak mewarisi batas Manual. Perubahan teks Compose atau nama layanan utama mengosongkan pilihan batas impor agar tidak dipindahkan ke layanan lain.
- Ikon unggahan yang telah dinormalisasi sebagai PNG 32 × 32 disertakan dalam riwayat baru dan deployment aktif terkelola. Ikon yang gagal dimuat kembali ke simbol bawaan. Riwayat sebelum v52 tidak diubah.

## Bukti dan batas

- TestResourceState52 memeriksa penjumlahan RAM dan CPU, pergantian revisi kapasitas, pembacaan ulang, manifest tidak cocok dan JSON rusak.
- Chromium 140 menjalankan panel.py dengan font DejaVu dan Liberation. Formulir diuji pada 390 dan 1366 piksel. Uji memakai data lokal sementara dan respons yang dikendalikan untuk daftar container, batas tersimpan dan opsi Custom. Riwayat sementara memuat PNG contoh. Uji memeriksa gambar berhasil didekode serta slider layanan pendamping menampilkan 0,25 CPU dan 128 MiB. Pengujian awal dengan konfigurasi font sistem menghasilkan innerText kosong pada angka progres. Pengujian ulang dengan font lokal memeriksa nilai 2/5 yang terlihat.
- visual41.py dijalankan sebelum tambahan ikon. 48 pasangan dan 192 pengukuran lebar tersedia di [visual](visual-v52/README.md). Hasil tidak membuktikan kesamaan piksel maupun keyboard Android.
- Kedua biner memuat 14 aset produksi. release52.py membandingkan 34 HTML, katalog, resep, digest dan 118 pasangan metode serta rute dengan sumber yang dikunci. Perbandingan arsip memakai ZIP asli v48. Pengujian v51 ke v52 lalu rollback dan upgrade ulang lulus pada AMD64 dan ARM64 emulasi sebelum perubahan ikon. Akun dan preferensi tetap ada.
- [Bukti v50](UJI-v50.md) dan [v51](UJI-v51.md) memuat pengujian database, jaringan NAS, pemadaman, systemd serta Docker terdahulu. Aplikasi vendor dan seluruh pengujian versi lama tidak diulang pada build ini.

## Reproduksi

Gunakan akun Linux biasa dan direktori sementara. Ikuti [laboratorium VM](../tests/vm50/README.md). Jalankan pengujian satu demi satu jika emulasi lambat.

```bash
go test -count=1 ./...
go vet ./...
python3 tests/e2e/panel.py
python3 tests/e2e/api41.py
python3 tests/e2e/install.py
python3 tests/e2e/upgrade41.py "$OLD48/build/homelabs-linux-amd64" v48
python3 tests/e2e/release52.py "$ZIP48"
CGO_ENABLED=0 go test -c -o "$LAB/check" ./internal/httpapi
python3 tests/vm50/run.py "$LAB" registry
python3 tests/vm50/run.py "$LAB" installed51
```

## Hasil integrasi

Suite Go v52 dengan Redis 8.0.2 dan Docker Compose mencatat 61 tes tingkat atas lulus dan 24 dilewati. go vet lulus. TestRedisACL46 awalnya gagal memulai Redis karena lokasi liblzf belum tersedia pada pemuat pustaka. Sesudah mengonfigurasi direktori pustaka paket Debian, pengujian ACL dan profil lulus. Pengujian race terakhir dilakukan pada v51.

Matriks 118 status HTTP cocok dengan percobaan AMD64 dan ARM64. Uji ini meliputi permintaan negatif, misalnya tanpa konfirmasi atau ketika Docker tidak tersedia. Status seperti 403 atau 409 tidak membuktikan jalur berhasil. Lihat [matriks](CAKUPAN-v52.md). Tes integrasi terpisah memanggil handler instalasi secara langsung dengan Docker Engine nyata.

Pada boot awal, daemon gagal menunggu containerd di QEMU saat kompilasi berjalan. Percobaan berikutnya sempat mengembalikan 502 pada start. Harness kini bisa memulai containerd mandiri di guest untuk skenario registry dan pemutusan saat instalasi. Saat restart, Docker menunggu 10 detik hingga proses berhenti sebelum memulai ulang. Anggaran lama 20 detik dapat habis sebelum Docker menyelesaikan operasi. V52 menetapkan maksimum 60 detik khusus POST start, stop dan restart. Pembacaan tetap 20 detik dan tenggat pemanggil yang lebih pendek tetap berlaku. Semua percobaan memakai guest dan disk sementara. Jangan gunakan skrip init guest pada host.

TestInstalled51 mengunggah ikon melalui formulir multipart ke deployment dengan registry lokal dan BusyBox. PNG cocok dengan metadata pada daftar aktif dan riwayat, termasuk sesudah pemutusan pertama, ketika tepat satu container berjalan dan data probe tetap sama. Runner memutus daya kedua kali setelah kebijakan menjalankan otomatis dinonaktifkan. Pengujian ini memakai build sebelum perubahan tenggat operasi Docker.

Pada ARM64 emulasi, API 118 operasi dan upgrade langsung dari v48, rollback ke v48 dan upgrade ulang lulus pada build sebelum perubahan tenggat Docker. Layanan dijalankan memakai QEMU user. Ini tidak mencakup kernel ARM, bootloader, systemd perangkat atau daya fisik.

Ketiga boot untuk TestInstalled51 lulus. Pada boot terakhir layanan tetap nonaktif, data tetap ada sampai konfirmasi hapus dan tidak ada container tersisa setelah penghapusan. HTTPS localhost dan passkey virtual juga lulus pada biner dengan tenggat baru. Sertifikat lokal sementara tidak mewakili rantai kepercayaan perangkat pengguna.

TestLocalRegistry39 lulus dalam 89,51 detik pada guest Linux dengan Docker Engine, Compose dan registry lokal. Setelah mengubah batas dari 1 CPU dan 256 MiB menjadi 0,5 CPU dan 128 MiB, stop, start dan restart berhasil. Pembacaan ulang Docker dan isi probe cocok. Penghapusan lulus. Suite Go dan vet diulang sesudah penyesuaian tenggat dan lulus.

TestMultiRegistry41 menyiapkan delapan layanan dan 16 bind mount. Layanan utama svc7 memakai TCP serta UDP pada nomor port yang sama. Uji memberi svc7 batas 0,5 CPU dan svc0 batas 0,25 CPU, masing-masing 128 MiB. Batas gabungan yang melebihi kapasitas mendapat HTTP 409. GET dan Docker inspect menunjukkan nilai tetap benar. Setelah mengganti format catatan dengan format lama v51 untuk menguji migrasi, GET, PATCH dan pemeriksaan ulang masing-masing layanan lulus.

Penghapusan setelah uji delapan layanan lulus. TestMultiRegistry41 selesai dalam 124,30 detik termasuk validasi, instalasi, pengubahan, migrasi dan penghapusan. Waktu ini diukur di VM emulasi, bukan estimasi untuk perangkat asli.
