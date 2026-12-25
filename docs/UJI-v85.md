# Home Labs v85 · Bukti uji

Dua jalur paralel tak tumpang tindih di salinan terisolasi, digabung berurutan, dites gabungan.

## Jalur A · cadangan kapasitas backup
- Cadangan kapasitas 1 MiB yang dijaga `capacityFor` sebelumnya bisa dilewati saat menulis paket backup/ekspor dan salinan SQLite terjadwal, sehingga disk bisa terisi sampai habis. Penulisan kini dibatasi `writeLimit` (sisa ruang dikurangi cadangan) dan salinan SQLite mengecek kapasitas sumber sebelum mulai (TestPackCapacityReserve85, gagal sebelum fix).

## Jalur B · laporan image saat Engine gagal
- `scanImages` sebelumnya menimpa laporan image terakhir dengan hasil kosong saat daftar container gagal dibaca dari Engine. Kegagalan Engine kini mempertahankan laporan sebelumnya (TestImageReportRetainedOnEngineFailure85, gagal sebelum fix).

## Bukti gabungan
- Frontend, go vet root+native, suite Go penuh kecuali timeout lama TestReplicaCancelBundle57/SQLite57 di sandbox CPU terbatas, build panel+wgdash AMD64/ARM64, install85 upgrade v84→v85 + rollback v84, ekstrak ulang checksum+cek-progress.

## Sisa jujur
- Qucloud resmi+.qcmig nyata, Paperless vendor Docker sungguhan, Android/ARM64/UPS fisik, Cloudflare, Tailscale belum terbukti.
