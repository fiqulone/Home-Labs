# Home Labs v84 · Bukti uji

Dua jalur paralel tak tumpang tindih di salinan terisolasi, digabung berurutan, dites gabungan.

## Jalur A · target salinan dijeda
- Target salinan yang dijeda (`Enabled=false`) sebelumnya tetap dihapus isinya oleh retensi bundle dan SQLite. Retensi kini melewati target nonaktif; salinan di target jeda utuh dan catatannya dipertahankan (TestDisabledTargetBundleRetention84, TestDisabledTargetSQLiteRetention84, gagal sebelum fix).

## Jalur B · hitungan sesi Pengaturan
- `GET /_core/settings` sebelumnya menghitung sesi kedaluwarsa sampai login baru. Sesi kedaluwarsa kini dipangkas (termasuk stream SSE-nya) sebelum jumlah dihitung, konsisten dengan daftar sesi keamanan (TestExpiredSessionCount84, gagal sebelum fix).

## Bukti gabungan
- Frontend, go vet root+native, suite Go penuh kecuali timeout lama TestReplicaCancelBundle57/SQLite57 di sandbox CPU terbatas, build panel+wgdash AMD64/ARM64, install84 upgrade v83→v84 + rollback v83, ekstrak ulang checksum+cek-progress.

## Sisa jujur
- Qucloud resmi+.qcmig nyata, Paperless vendor Docker sungguhan, Android/ARM64/UPS fisik, Cloudflare, Tailscale belum terbukti.
