# Home Labs v108 · Qucloud + VPN Manager + Network Server native

25 Desember 2026. Dari v107 final (SHA-256 zip 2826a33a5ef5545eb1f3dd4e1a2796939fa4bf2ec040596eca8339f0148c772e), izin pemilik memproses di VM.

## Qucloud native
Pilih port, HTTP lokal cuma port atau HTTPS dengan form domain (domain wajib valid, HTTP berisi domain ditolak), token GitHub opsional disimpan QC_GITHUB_TOKEN di config/env 0600 tanpa bocor ke respons/job/marker/log, secret ENCRYPTION_KEYS+CSRF dibuat otomatis acak, install baru nama/email/password admin, backup .qcmig dari link download HTTPS (streaming file sementara 0600, verify+import, terhapus; HTTP/redirect turun/404 ditolak) selain berkas server lama. Batas: terminasi TLS proxy di depan port lokal; token tersimpan untuk auto update, mekanisme auto-update belum dibangun. Tes baru 5/5 PASS.

## VPN Manager native
Katalog ke-28 vpnmanager dari rumah-vpn tanpa Docker, port pilihan bawaan 8088, HL_VPN_MANAGER_BINARY/rumah-vpn, unit homelabs-vpnmanager, password admin setup, secret 2FA otomatis config/admin-totp.txt 0600, kuota WireGuard/OpenVPN terpisah dipertahankan, source native/vpnmanager bersih tanpa data/rahasia/install.sh root. Smoke biner asli login admin+TOTP+dashboard+traffic 200. Batas: trafik UDP dan penegakan kuota nyata belum terbukti, endpoint/interface host diatur pemilik.

## Network Server native
wgdash vet+tes modul 6/6 PASS, build amd64 PASS, install via panel biner asli PASS (password hash, marker, HTTP 200).

## Qucloud asli prom.txt
Frontend npm ci+build PASS. TestQucloudFreshReal98 SKIP terblokir execution-risk check biner staging, menunggu izin eksplisit menjalankan biner itu. TestQucloudReal98 SKIP paket .qcmig uji tidak tersedia. SKIP tidak dihitung lulus.

## Gabungan
go vet ./... bersih; go test ./... penuh PASS (httpapi 166s); native networkserver+vpnmanager vet+tes PASS; frontend build PASS.
