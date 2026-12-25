# Home Labs v69 · Bukti uji

Dua jalur paralel tak tumpang tindih, digabung berurutan, dites gabungan penuh.

## Jalur A · Preferensi dan pesan 409

- `preferences.revision` persisten monoton: PATCH revision basi ditolak 409 tanpa menulis, respons memuat preferensi terkini; PATCH tanpa revision tetap kompatibel dan menaikkan revision; restore preferensi lama tidak menurunkan revision (sidecar hash mendeteksi isi berubah, revision efektif naik).
- UI Pengaturan dan Retensi Backup mengirim revision, pada 409 memuat nilai terkini dan menampilkan pesan berubah di tab lain tanpa menimpa.
- Aksi container yang ditolak gate dependensi 409 menampilkan pesan server persis, state tidak reset, daftar dimuat ulang.
- TestPreferencesRevision69 lulus.

## Jalur B · Docker dan boot

- Penghentian/penghidupan eksternal pada epoch sama kini direkonsiliasi mengikuti intent; volume belum utuh tidak dihidupkan; crash-loop tetap dibatasi satu percobaan per epoch sampai teramati running.
- Socket hilang di tengah stop/start dan gerbang dependensi dibalas 503 jelas, intent/metadata byte-identik, operasi berikutnya sesudah socket kembali berhasil tanpa restart panel.
- Live-restore epoch berubah: container running tidak di-start ulang, exited mengikuti intent dua arah, mount berubah ditolak lalu pulih.
- TestExternalStopStart69, TestSocketLostMidOperation69, TestLiveRestoreEpoch69 lulus (engine palsu + socket Unix nyata lokal).

## Bukti gabungan

- Frontend Vue/TypeScript/Vite, suite Go penuh (httpapi 102,5 dtk), go vet, build panel+wgdash AMD64/ARM64, install69.py lulus; biner Home Labs v69.
- cek-komentar.sh gagal lingkungan VM (Pygments tanpa lexer vue), bukan temuan komentar.

## Sisa jujur

- Qucloud resmi+.qcmig nyata, Paperless vendor Docker sungguhan, rootless/live-restore Docker nyata belum terbukti.
- Rekonsiliasi eksternal mengikuti loop recoverBoot, deteksi terburuk ±30 detik.
- Android/ARM64/UPS fisik, Cloudflare, Tailscale tetap terbuka.
