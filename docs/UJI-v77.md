# Home Labs v77 · Bukti uji

Dua jalur paralel tak tumpang tindih di salinan terisolasi, digabung berurutan, dites gabungan penuh.

## Jalur A · Backup
- Retensi SQLite lokal mtime sama kini tie-breaker nama turun; sebelumnya versi nama-terbaru bisa terhapus (TestRetentionEqualModTime77).
- archiveJob/packJob gagal sidecar/metadata kini membersihkan arsip yatim terbitan sendiri bila digest cocok, retry bersih (TestArchiveMetadataFullNoOrphan77, TestPackMetadataFullNoOrphan77 tmpfs penuh). Ketiga tes gagal sebelum fix, lulus sesudahnya.
- Catatan: TestReplicaCancelBundle57 timeout pra-ada di VM ini, gagal sama pada v76 asli.

## Jalur B · PostgreSQL
- pgPublicExcess kini memeriksa default privileges PUBLIC tulis (tabel/sequence/schema masa depan); pembuatan user baca, POST/PATCH/DELETE grant fail-closed 409 sebelum mutasi (TestPGDefaultPublicWriteBlocksRead77, PostgreSQL 16.16 nyata, gagal sebelum fix). EXECUTE fungsi dan SELECT PUBLIC sengaja tidak diblokir.

## Bukti gabungan
- Frontend, go vet, suite Go penuh, build panel+wgdash AMD64/ARM64, install77 upgrade v76→v77 + rollback v76 lulus, biner Home Labs v77.

## Sisa jujur
- Qucloud resmi+.qcmig nyata, Paperless vendor Docker sungguhan, Android/ARM64/UPS fisik, Cloudflare, Tailscale belum terbukti.
