# Uji v97 · Audit akhir lokal

- PostgreSQL: `TestPGPublicLargeObjectSequenceSelectBlocksRead97` gagal sebelum fix di PostgreSQL 16 nyata (SELECT PUBLIC large object, sequence, dan default privileges sequence membocorkan ke user CONNECT-only), lulus sesudahnya; PATCH/POST hak baca 409, DELETE grant penuh tetap 204.
- Native: `TestStartNativeSystemdReadyFail97` gagal sebelum fix (instance kedua dieksekusi langsung sesudah `systemctl --user enable --now` sukses tetapi belum ready), lulus sesudahnya; fallback langsung hanya bila systemd gagal.
- Frontend, go vet root+native, suite Go penuh, build panel+wgdash AMD64/ARM64, biner Home Labs v97, install97 upgrade v96→v97 + rollback v96 lulus.
- Audit akhir lokal selesai untuk sisa yang bisa dibuktikan di VM sandbox ini. Sisa persis hanya bukti eksternal/fisik di TASKS.md bagian Audit akhir lokal v97: Qucloud resmi + `.qcmig` nyata, Paperless/Nextcloud dan resep vendor di Docker sungguhan, rootless/live-restore Docker nyata, NAS NFS/SMB dan autentikasi ulang nyata, UUID/media/boot systemd fisik, USB/Android/ARM64/UPS fisik, sertifikat LAN/WebAuthn fisik, izin daya unit pengguna OS nyata, pantau berhari-hari, Cloudflare, Tailscale.
