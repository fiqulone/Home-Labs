# Aturan kode dan kelanjutan kerja

## Setiap sesi AI

1. Baca [AGENTS.md](../AGENTS.md) dan bagian **LANJUTKAN DI SINI** di [progress.md](../progress.md). Periksa perubahan pengguna dan kondisi repositori. Tugas terbaru pemilik menentukan pekerjaan saat ini.
2. Jalankan `bash tools/cek-progress.sh`. Jika berubah, bandingkan keadaan nyata dengan catatan sebelum melanjutkan. Jangan membatalkan perubahan pengguna atau menganggap semua pekerjaan sudah selesai.
3. Setelah tiap tahap, sebelum serah terima, ketika terhambat atau sebelum membuat ZIP, perbarui penanda, daftar pekerjaan dan riwayat bila ada perubahan. Sebutkan berkas, tindakan berikutnya, pengujian dan keterbatasan. Pertanyaan tanpa perubahan proyek tidak memerlukan entri.
4. Periksa kode dan jalankan pengujian yang relevan. Setelah isi catatan benar, jalankan perintah berikut dari akar proyek.

```bash
bash tools/cek-komentar.sh
bash tools/cek-progress.sh --catat
bash tools/cek-progress.sh
```

5. Buat ulang SHA256SUMS setelah mencatat progres untuk paket rilis. Ekstrak ZIP ke direktori baru dan jalankan `sha256sum -c SHA256SUMS` serta kedua pemeriksaan di sana. Jangan mengklaim lulus jika ada pemeriksaan gagal atau belum dijalankan.

## Kode bersih

Kode aplikasi dan tes buatan proyek ditulis tanpa komentar penjelas. Berlaku untuk Go, Vue, TypeScript, JavaScript, CSS, HTML, skrip dan sumber terkait. Hindari TODO, FIXME, judul blok, penanda buatan AI, catatan perubahan, contoh nonaktif dan kode lama yang dikomentari. Gunakan nama yang jelas, fungsi kecil dan pengujian. Tulis alasan arsitektur di docs dan status pekerjaan di progress.md.

Pertahankan sintaks yang diperlukan seperti shebang serta direktif build Go. Jangan menambahkan direktif untuk menyamarkan catatan biasa. Pertahankan pemberitahuan lisensi wajib. Jangan menghapus isi string, URL, regex atau teks UI. Pertahankan HTML acuan terkunci, arsip, kode pihak ketiga dan hasil build. Jangan mengedit berkas tersebut agar lolos pemeriksaan.

## Alat pemeriksaan

Kedua alat dijalankan dengan Bash dan Python 3. Pemeriksa komentar memerlukan Pygments di lingkungan pengembangan. Jika belum tersedia, gunakan lingkungan virtual Python dan pasang dengan `python3 -m pip install Pygments`. Ini tidak menambah dependensi runtime Home Labs.

- `bash tools/cek-komentar.sh` memindai berkas sumber yang didukung. Untuk cakupan tertentu gunakan misalnya `bash tools/cek-komentar.sh cmd internal web/src` setelah direktori tersedia. Jalur relatif dihitung dari akar proyek. Keluaran memuat berkas dan baris. Pemeriksa tidak mengubah berkas.
- Pemindaian standar melewati HTML referensi Home-Labs di akar, arsip, vendor, node_modules, dist, build dan beberapa keluaran otomatis. Direktif go:build, go:embed dan shebang awal dikecualikan. Pemeriksaan berbasis token dapat keliru pada sintaks campuran, arahan khusus atau kode yang belum lengkap. Tinjau temuan sebelum mengedit.
- `bash tools/cek-progress.sh` membandingkan sidik isi berkas dengan catatan. Mode `--catat` menulis dua sidik di akhir progress.md dan menolak perubahan proyek jika isi catatan belum diperbarui. Pemeriksa melewati SHA256SUMS, metadata Git, symlink, dependensi, keluaran build, ZIP, log dan berkas lingkungan lokal. Sidik tidak membuktikan kebenaran catatan. Tinjauan manusia atau AI tetap diperlukan.
- Kode keluar 0 berarti sesuai, 1 berarti temuan atau catatan belum sinkron, 2 berarti pemeriksaan tidak lengkap atau masukan tidak valid. Alat berjalan saat dipanggil. Tidak ada pemantau latar belakang atau hook Git yang dipasang otomatis.
