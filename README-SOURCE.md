# Home Labs v109 · Source ringan

Baca [status uji](docs/UJI-v109.md), [antrean](TASKS.md) dan [catatan kelanjutan](progress.md). Paket pengembangan ini berasal dari sumber v105 melalui v106. Biner dibangun lokal setelah verifikasi sumber. Uji installer v107 dengan `python3 tests/e2e/install107.py /jalur/biner-v106` memakai biner panel v106 asli untuk arsitektur lokal.

## Membangun dari sumber

Gunakan akun Linux biasa. Siapkan Bash, Go 1.24.x, Node.js 22.12+ atau 24, npm, Python 3, utilitas GNU dan akses ke dependensi Go serta npm. Pemeriksaan komentar menggunakan Pygments. Periksa isi sebelum mengubah berkas.

```bash
sha256sum -c SHA256SUMS
bash tools/cek-progress.sh
bash tools/build-source.sh
sha256sum -c SHA256SUMS
python3 tests/e2e/install106.py
```

Jalankan setiap langkah hanya jika sebelumnya berhasil. Skrip tambahan tools/build-source.sh memanggil tools/build.sh, kemudian menambahkan atau memperbarui checksum dua biner lokal di SHA256SUMS agar installer dapat memeriksanya. Skrip tidak memasang atau menjalankan layanan. Setelah build, ikuti [panduan instalasi](MULAI.md). Jangan menjalankan inisialisasi ulang untuk upgrade.

Untuk pengembangan frontend, jalankan `npm ci` lalu `npm run build` dari direktori web sebelum mengompilasi Go di akar proyek. Berkas web/embed.go membutuhkan hasil build tersebut.

## Isi dan batas

- Source Go dan Vue, aset sumber, lockfile, skrip instalasi, unit systemd, pengujian, dokumentasi, lisensi dan 34 HTML referensi tetap tersedia.
- Biner Linux, web/dist dan screenshot PNG hasil uji tidak ikut. Tautan PNG pada indeks visual historis merujuk ke arsip lengkap asal. Untuk membuat bukti baru gunakan `HL_CAPTURE=/tmp/visual-homelabs python3 tests/e2e/visual41.py` setelah menyiapkan Playwright dan Chromium. Atur CHROMIUM ke lokasi executable bila diperlukan.
- Tidak ada node_modules, disk VM, registry lokal atau dependensi toolchain di ZIP. Pengujian integrasi membutuhkan lingkungan yang dijelaskan di dokumentasi.
- Biner kompilasi lokal dapat berbeda dari biner paket resmi. Untuk menguji upgrade dari rilis terdahulu, gunakan arsip lengkap versi terkait. Pertahankan validasi digest installer.
- SHA256SUMS dan sidik progress.md dihitung ulang khusus untuk isi paket ringan. Simpan arsip sumber awal terpisah. Hasil build lokal tidak perlu disertakan pada ZIP pengembangan berikutnya.
