# Home Labs v78 · Bukti uji

Dua jalur paralel tak tumpang tindih di salinan terisolasi, digabung berurutan, dites gabungan penuh. Sidik progress v77 dicatat ulang sebelum putaran (cek-progress lulus).

## Jalur A · Backup
- Retensi replica SQLite kini menghormati proteksi versi lokal (.lock): salinan versi terlindungi tidak dihapus retensi jadwal, tidak mengonsumsi kuota, cek ulang sebelum hapus, sidecar .lock dibersihkan saat prune (TestReplicaRetentionProtected78, gagal sebelum fix).

## Jalur B · PostgreSQL
- POST buat pengguna memvalidasi kata sandi dan keberadaan role sebelum revoke apa pun; sebelumnya POST ditolak 409/422 tetap melucuti hak tulis pengguna lama (TestPGCreateExistingUserNoStrip78).
- Downgrade hak baca fail-closed 409 bila pengguna memiliki extension/publication/subscription/event trigger/FDW/foreign server/language/tablespace/collation/conversion/operator/opclass/opfamily/ts_config/ts_dict/statistic_ext (TestPGDowngradeOwnedObjects78).
- Grant SET/ALTER SYSTEM parameter dicabut saat downgrade dan PUBLIC-nya memblokir hak baca 409 (TestPGParameterGrant78). Ketiga tes gagal sebelum fix, lulus PostgreSQL 16.16 nyata; 14 tes TestPG* lulus.

## Bukti gabungan
- Frontend, go vet root+native, build panel+wgdash AMD64/ARM64, biner Home Labs v78, install78 upgrade v77→v78 + rollback v77 lulus.
- Suite Go penuh: hanya TestReplicaCancelBundle57 timeout 90 dtk fase replikasi, gagal sama pra-ada v76/v77 di VM ini dan pada jalan ulang sepi; paket lain lulus.

## Sisa jujur
- Qucloud resmi+.qcmig nyata, Paperless vendor Docker sungguhan, Android/ARM64/UPS fisik, Cloudflare, Tailscale belum terbukti. Grant USAGE FDW/foreign server/language dan CREATE tablespace belum dicabut downgrade.
