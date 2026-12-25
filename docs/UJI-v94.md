# Uji v94

- Backup aplikasi nama backslash: `TestAppBackslashBackupRestore94` gagal sebelum fix (backup app ditolak), lulus sesudahnya. Encoding `%5C`/`%25` + marker privat sama v93; restore generik dan restore data app isi+mode persis, bundle lama tanpa tanda tetap literal.
- PostgreSQL: `TestPGPublicViewSelectBlocksRead94` gagal sebelum fix (PATCH hak baca 200, view SELECT PUBLIC membocorkan tabel rahasia), lulus sesudahnya di PostgreSQL 16 nyata; hak baca ditolak 409 selama ada relasi SELECT ke PUBLIC.
- Frontend, go vet root+native, suite Go penuh (skip `TestReplicaCancelBundle57` timeout pra-ada; satu kegagalan versi konsisten diperbaiki lalu lulus), build panel+wgdash AMD64/ARM64, biner Home Labs v94, install94 upgrade v93→v94 + rollback v93 lulus.
- Sisa: Qucloud resmi + `.qcmig` nyata, Paperless Docker sungguhan, Android/ARM64/UPS fisik, Cloudflare, Tailscale. SELECT PUBLIC tingkat kolom dan default privileges SELECT PUBLIC belum dicakup.
