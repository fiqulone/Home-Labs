# Pengujian v51 · 22 Desember 2026

Sumber [v50](UJI-v50.md) SHA-256 `2e304ff5466276e2f8941db2594f00bf320799737182d529c4fd2f0f82cba631`. Pengujian dilakukan di lingkungan sementara tanpa koneksi ke server produksi. Lihat [runner VM](../tests/vm50/README.md) dan [30 pekerjaan](SISA-PEKERJAAN-v51.md).

## Perubahan perilaku

Draf pekerjaan yang terputus pada fase konfigurasi atau pull hanya dipisahkan jika identitas volume, ID, pohon direktori dan manifest cocok. Tidak boleh ada penanda layanan, instalasi atau pertukaran. Rename memakai RENAME_NOREPLACE. Salinan dipertahankan di HOME. Draf yang berubah atau memiliki izin tambahan yang tidak bisa diverifikasi perlu ditinjau. Tidak ada penghapusan otomatis atau up kedua. Saat meta instalasi sudah tersimpan, ID job harus cocok dan instalasi harus lolos pemeriksaan kepemilikan untuk mengembalikan status selesai.

## Bukti baru

- TestRecoverDraft51 memeriksa draf normal, perubahan isi, tabrakan tujuan, fase peluncuran, catatan resume, instalasi selesai, ID salah dan pemutusan setelah rename. Setiap kasus menjalankan rekonsiliasi dua kali.
- TestPullCut51 menggunakan Docker asli yang membuka koneksi registry lokal sementara respons sengaja ditahan. Runner mematikan QEMU ketika fase Mengunduh image tercatat. Boot berikutnya memeriksa manifest, direktori tujuan yang bebas dan status interrupted dengan opsi validasi ulang.
- Chromium menguji pemberitahuan draf dan instalasi yang sudah tercatat dengan jurnal sementara di 390 dan 1366 px. Pemeriksaan mencakup penghapusan penanda browser, perubahan pilihan layanan utama dan konflik port. Autentikator passkey virtual dan TLS localhost diuji terpisah. Sebanyak 192 pemeriksaan lebar dan 48 pasangan tangkapan layar dilakukan sebelum penyesuaian terakhir pada teks status selesai. Panel diuji ulang sesudahnya.
- Suite Go utama sebelum penambahan TestInstalled51 meluluskan 61 tes tingkat atas, 21 dilewati. Uji yang memerlukan lingkungan terisolasi dijalankan per skenario. Hasil VM systemd, enam database, 27 resep, 31 referensi registry dan pengujian 99.999 entri berasal dari v50. Bukti historis vendor tidak dianggap pengujian ulang.
- Biner AMD64 dan ARM64 dibangun tanpa CGO dan memuat aset produksi. Matriks 118 operasi membedakan hasil HTTP dasar dan bukti yang dikumpulkan pada skenario terpisah. Versi ini tetap paket uji.

## Reproduksi

```bash
(cd web && npm ci && npm run build)
HL_BROWSER41=1 HL_TEST_STREAM47=1 go test -count=1 -v ./...
go vet ./...
go test -race -count=1 ./...
python3 tests/e2e/panel.py
python3 tests/e2e/release51.py ../Home-Labs-Project-v50.zip
python3 tests/e2e/upgrade41.py ../v50/build/homelabs-linux-amd64 v50
HL_CHAIN50=../v50 python3 tests/e2e/upgrade41.py ../v49/build/homelabs-linux-amd64 v49
```

Gunakan direktori v49 dan v50 hasil ekstraksi yang lolos checksum. Untuk ARM64 terapkan target42.py dengan Python ARM64 dan qemu-aarch64. Untuk tes lain lihat UJI-v50. Jangan jalankan skrip guest langsung di server.

## VM dan pengujian lanjutan

| Skenario | Pemeriksaan |
|---|---|
| TestInstalled51 | Tiga boot nyata. Setelah up dan penulisan metadata, jurnal dikembalikan ke fase pemeriksaan akhir untuk mensimulasikan tertundanya penulisan. Pemutusan QEMU pertama diikuti konfirmasi job, verifikasi isi probe dan satu container berjalan. Pemutusan kedua setelah penanda disabled dibuat saat pelepasan. Boot ketiga memeriksa data tidak berubah, penolakan resume, konfirmasi baru, serta tidak ada sisa direktori instalasi dan container. |
| TestPortConflict51 | Socket TCP dan UDP lokal benar-benar ditempati. Validasi dan permintaan pemasangan ditolak 409 sebelum pembuatan plan dan folder. |
| Dua VM NAS | Guest berbeda memakai jaringan virtual tertutup dan dua disk sementara. NFS 4.2 dan SMB 3.0 masing-masing mengalami pemutusan NIC ketika sebagian berkas 128 MiB sudah ada di tujuan. TestLinkLoss47 mengamati koneksi gagal, hasil awal valid, checksum versi lama utuh dan salinan ulang identik. Biner uji dibangun saat v50. |
| Installer | Rangkaian v49 → v50 → v51 → v50 → v49 → v51 lulus dengan akun dan preferensi yang sama pada AMD64 dan ARM64 QEMU user. Biner dihentikan sebelum setiap penggantian. Versi lama tersedia sebagai salinan. Unit pengguna tidak diaktifkan dalam pengujian ini. |
| Kualitas | Race pada suite utama dan vet lulus. Uji race khusus draf diulang setelah perubahan tes. 34 HTML dan tiga berkas JSON terkunci identik. 14 aset tertanam pada setiap ELF. |

Pemutusan VM tidak mewakili kegagalan daya di perangkat fisik. Skenario pasca-up menguji jendela sesudah metadata instalasi tersedia. Pemutusan sebelum tersedianya metadata masih memerlukan pemeriksaan manual. Draf yang disimpan tidak dipakai ulang sebagai sumber rahasia dan tidak dihapus oleh panel.

TestNFS36 juga lulus pada kedua mount. Pemeriksaan membaca ulang nilai 36 dari salinan SQLite dan memverifikasi arsip Files setelah ekstraksi. Runner melaporkan PASS two guests.
