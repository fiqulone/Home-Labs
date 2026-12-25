# Home Labs v110 · Gabungan bukti sisa v109 di Oracle

25 Desember 2026. Dari v109 (SHA-256 zip 41f4fbd6cdec38949838a64a8011c633e9e8bac4ea6120ba7605a29fc6353963), izin pemilik menggabungkan jalur wgdash peer/firewall dan VPN, build, tes penuh, dan paketkan di VM. Bukti sisa dikerjakan terisolasi di Oracle `laboratoriu`; produksi tidak disentuh.

## Bukti Oracle sisa v109

- wgdash manajer peer server PASS: genkey, tambah/hapus peer live, config klien unduh, handshake dan ping nyata.
- Firewall UDP panel/wgdash PASS: dua lapisan nftables dan iptables, idempoten, hanya aturan miliknya.
- Upload chunk besar lewat proxy Qucloud PASS: 192 MiB, 6 chunk, hash cocok.
- Restore `.qcmig` via link HTTPS diulang PASS: login dan TOTP lama, file utuh.
- VPN Manager diulang PASS 38/38: WireGuard dan OpenVPN trafik nyata, kuota terpisah, satu habis yang lain tetap jalan.
- Paket `.qcmig` produksi di Oracle ada 1,2 GB keadaan 21 Desember; verify butuh passphrase pemilik dimasukkan langsung di server, bukan lewat chat, jadi belum terbukti.

## Gabungan v110

- Jalur wgdash: native/networkserver/peerserver.go dan peerserver_test.go, main.go, external.go, index.html; firewall internal/httpapi/native.go dan nativefirewall_test.go; docs/NATIVE.md.
- Versi panel dan installer disamakan 110.

## Tes gabungan v110 di VM

- Frontend npm ci dan build PASS.
- go vet root, native networkserver, native vpnmanager PASS; tes native keduanya PASS.
- Build panel amd64 dan arm64 PASS.
- go test ./... penuh PASS exit 0: 311 PASS, 68 SKIP, 0 FAIL. SKIP tidak dihitung lulus.
- cek-komentar 407 berkas 0 komentar.

## Sisa belum terbukti

- Paket `.qcmig` produksi menunggu passphrase pemilik di server dan paket terbaru.
- Bukti fisik/ARM64, akun eksternal, dan pemantauan berhari-hari menunggu pemilik.
