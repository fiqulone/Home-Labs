# Home Labs v88 · Bukti uji

Dua jalur paralel tak tumpang tindih di salinan terisolasi, digabung berurutan, dites gabungan.

## Jalur A · bundle korup bisa dikelola
- Bundle ZIP lokal korup sebelumnya zombie permanen: tidak bisa diproteksi/dilepas/dihapus manual. PATCH proteksi, DELETE, dan removal-plan kini melewati gerbang digest; verify/restore tetap 409. Token hapus diikat digest isi saat ini, versi terakhir tetap tidak bisa dihapus (TestCorruptBundleManageable88, gagal sebelum fix).

## Jalur B · POST grant PostgreSQL
- POST grants hak baca sebelumnya tidak mencabut CREATE/TEMPORARY tingkat database lama. REVOKE ALL ON DATABASE kini selalu sebelum GRANT, POST/PATCH semantik set penuh (TestPGPostGrantReadRevokesDatabaseWrite88, PostgreSQL nyata, gagal sebelum fix).

## Bukti gabungan
- Frontend, go vet root+native, suite Go penuh, build panel+wgdash AMD64/ARM64, install88 upgrade v87→v88 + rollback v87, ekstrak ulang checksum+cek-progress.

## Sisa jujur
- Qucloud resmi+.qcmig nyata, Paperless vendor Docker sungguhan, Android/ARM64/UPS fisik, Cloudflare, Tailscale belum terbukti.
