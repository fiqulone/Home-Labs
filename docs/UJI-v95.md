# Uji v95

- Files: `TestFilesNonUTF8Name95` gagal sebelum fix (daftar biasa menampilkan nama non-UTF8 rusak U+FFFD yang tidak bisa dibuka), lulus sesudahnya; kedua jalur daftar konsisten menyembunyikan nama non-UTF8, backup tetap menyimpan byte nama apa adanya.
- PostgreSQL: `TestPGPublicColumnSelectBlocksRead95` dan `TestPGDefaultPublicSelectBlocksRead95` gagal sebelum fix di PostgreSQL 16 nyata (SELECT PUBLIC kolom/default privileges membocorkan), lulus sesudahnya; hak baca 409, jalur revoke penuh tidak berubah.
- Frontend, go vet root+native, suite Go penuh lulus (skip `TestReplicaCancelBundle57` timeout pra-ada), build panel+wgdash AMD64/ARM64, biner Home Labs v95, install95 upgrade v94→v95 + rollback v94 lulus.
- Sisa: Qucloud resmi + `.qcmig` nyata, Paperless Docker sungguhan, Android/ARM64/UPS fisik, Cloudflare, Tailscale.
