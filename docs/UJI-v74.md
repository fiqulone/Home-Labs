# Home Labs v74 · Bukti uji

Dua jalur paralel tak tumpang tindih, digabung berurutan, dites gabungan penuh.

## Jalur A · Volume
- totalBytes/availableBytes/usedBytes jenuh di MaxUint64, tidak meluber membungkus pada filesystem sangat besar; Bfree>Blocks tidak underflow. TestVolumeBytesSaturate74 lulus.

## Jalur B · Decoder JSON
- Semua decoder JSON request di luar body() (login/setup, data, ganti kata sandi, jadwal, keamanan, dan wgdash login/create/replace/credentials) menolak ekor JSON/sampah; sebelumnya sesi terbit, kata sandi berubah, jadwal/database/config tertulis dari request berekor. Helper decodeJSON bersama, 9 tes json74 gagal sebelum fix, lulus sesudahnya, request sah tetap jalan.

## Bukti gabungan
- Frontend dibangun ulang, go vet root+native bersih, suite Go penuh lulus pada jalan ulang (httpapi 110,2 dtk; jalan pertama gagal flaky koneksi MySQL EOF), wgdash tes lulus, build panel+wgdash AMD64/ARM64, install74 upgrade v73→v74 + rollback v73 lulus, biner Home Labs v74.

## Sisa jujur
- Qucloud resmi+.qcmig nyata, Paperless vendor Docker sungguhan, Android/ARM64/UPS fisik, Cloudflare, Tailscale belum terbukti.
