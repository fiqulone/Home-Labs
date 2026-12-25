# Uji v96

- Backup/jadwal: `TestSchedulePausedEditWithoutSource96` gagal sebelum fix (PATCH jadwal nonaktif dengan retensi/jam berubah ditolak 422 saat sumber hilang), lulus sesudahnya; mengaktifkan kembali tetap 422, mengganti sumber tetap diperiksa.
- Network Server native: `TestNativeReplaceStaleCredentials96` dan `TestNativeCreateStaleCredentials96` gagal sebelum fix (`.auth`/`.pass` OpenVPN lama tertinggal dan terkirim ke config polos berikutnya), lulus sesudahnya termasuk kontrol positif config auth+ENCRYPTED.
- Frontend, go vet root+native, suite Go penuh, build panel+wgdash AMD64/ARM64, biner Home Labs v96, install96 upgrade v95→v96 + rollback v95 lulus.
- Sisa eksternal/fisik: Qucloud resmi + `.qcmig` nyata, Paperless Docker sungguhan, Android/ARM64/UPS fisik, Cloudflare, Tailscale.
