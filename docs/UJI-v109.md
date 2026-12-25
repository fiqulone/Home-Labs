# Home Labs v109 · Perbaikan FAIL bukti Oracle v108

25 Desember 2026. Dari v108 (SHA-256 zip f4aeeb963d107be845fb0a53b2edd8c6c2c89a5fcc544a593ca6858d36861c19), izin pemilik memproses di VM/VPS. Tes ulang terisolasi di Oracle `laboratoriu` folder `~/hl109/` saja; produksi qcloud.my.id dan labs.fiqul.id tetap 200 sebelum dan sesudah, WireGuard produksi 51820, OpenVPN 1194, dan rumah-vpn 10.8.0.1:8088 tidak disentuh.

## Bukti Oracle v108

PASS Qucloud: biner asli /opt/qucloud/app/qucloud, install panel port 18088 health 200, login admin 200, upload sesudah TOTP, secret otomatis env 600 token tidak bocor, validasi http+domain/https tanpa domain 422, export .qcmig+verify sesudah salin manual, restore via link HTTPS job ready login+TOTP 200 file utuh hash sama, link http/localhost ditolak.
FAIL Qucloud v108: (1) GET / port pilihan 404 JSON walau bundle web ada, biner API-only dan readiness hanya /healthz; (2) export fresh gagal karena panel hanya menulis config/env sedangkan Qucloud mengharap .env di folder instalasi; (3) validMigrationURL hanya memeriksa hostname sehingga domain yang teresolusi ke 127.0.0.1 diterima; (4) docs/NATIVE.md usang.
PASS VPN v108: tanpa Docker di netns, login TOTP, handshake WireGuard+1MB, OpenVPN connect+1MB, metering terpisah, kuota WireGuard habis OpenVPN jalan, kuota OpenVPN habis WireGuard jalan, ccd-exclusive AUTH_FAILED.
FAIL VPN v108: metering WireGuard kurang menghitung potongan terakhir, katalog tanpa template server.conf ccd-exclusive/CA/OVPN_SOCK/endpoint, subnet OpenVPN hardcoded 10.9.0.0/24, guard menghapus tabel nft rvpn_* tak dikenal.
PASS Network v108: vet/tes 6/6, build, install panel, import tunnel up, handshake+ping nyata, down/delete.
FAIL Network v108: wgdash bukan manajer peer server, state stuck connecting karena wg show tanpa privilege, up bergantung sudo NOPASSWD, panel tidak membuka firewall UDP, external-down bisa mematikan wg0 produksi.

## Perbaikan v109

1. Qucloud UI port pilihan: subcommand panel `qucloud-proxy` menyajikan bundle web di port pilihan dan reverse-proxy API/healthz streaming ke Qucloud port internal loopback; readiness wajib GET / 200 berisi UI dan /healthz 200; bundle web tidak ada pemasangan ditolak 503 jelas. Child Qucloud mati mengikuti proxy (Pdeathsig) dan unit systemd menjalankan proxy.
2. Fresh install menulis .env dan config/env identik 0600, storage konsisten storage/ untuk fresh dan restore; export .qcmig langsung tanpa salin manual.
3. Download migrasi: host diresolusi DNS, semua IP hasil resolusi wajib publik global unicast, redirect diperiksa sama, dial dipin ke IP tervalidasi.
4. VPN: delta WireGuard dan OpenVPN dicatat sebelum guard/reconcile mencabut peer/klien; template openvpn-server.conf.example ccd-exclusive+pool-persist+management socket di source dan ditulis panel ke data/openvpn/server.conf.example; env OVPN_SUBNET, OVPN_SOCK, GUARD_PREFIX unik per instalasi; guard hanya menghapus tabel prefix instance sendiri.
5. Network: external-down menolak tanpa konfirmasi eksplisit nama interface atau allowlist WG_EXTERNAL_ALLOW; handshake wg show jatuh ke sudo -n wg show; katalog dan docs jujur klien/import saja, bukan manajer peer server.
6. Versi panel, installer, dan UI disamakan 109 (v108 UI/test masih 107); docs/NATIVE.md diperbarui.

## Tes ulang v109 di Oracle

- Frontend npm ci+build PASS. go vet ./... root PASS; native vpnmanager vet+tes PASS; native networkserver vet+tes PASS.
- Tes terarah Qucloud PASS termasuk TestQucloudProxy109, TestMigrationSSRF109, TestQucloudBundleMissing109, TestQucloudFreshDotEnv109; dua tes asli lama SKIP tanpa env masukan pada run terarah.
- Tes asli terisolasi port 18109 dengan biner /opt/qucloud/app/qucloud dan panel v109: install fresh PASS, GET / 200 berisi UI Qucloud, GET /healthz 200 status ok, login admin lewat port pilihan 200, setup+verify TOTP 200, buat file uji109.txt 201 lewat proxy, stop layanan, migration export PASS (1 user, 1 file/folder) dan migration verify PASS tanpa salin .env manual. Port uji bebas sesudah cleanup, produksi tetap 200.
- go test ./... -count=1 penuh PASS exit 0: 269 PASS, 108 SKIP, 0 FAIL (tes tingkat atas). SKIP tidak dihitung lulus.

## Sisa belum terbukti

- wgdash tetap bukan manajer peer server WireGuard (buat peer/genkey/config klien belum ada), panel tidak membuka firewall UDP, up tunnel tetap memerlukan hak jaringan host/sudo sempit.
- Upload chunk besar asli lewat proxy belum diulang; bukti v109 adalah buat file 201 lewat proxy, streaming unggah/unduh dibuktikan tes unit proxy, upload asli v108 sesudah TOTP tetap berlaku untuk API langsung.
- Restore .qcmig via link HTTPS dan trafik VPN nyata tidak diulang di v109; perubahan metering/guard/subnet dibuktikan tes unit modul, bukti trafik v108 tetap berlaku untuk perilaku yang tidak diubah.
- Paket .qcmig dari VPS produksi, bukti fisik/ARM64, dan akun eksternal tetap menunggu pemilik.
