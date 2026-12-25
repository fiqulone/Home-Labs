# Home Labs v91 · Bukti uji

Dua jalur paralel tak tumpang tindih di salinan terisolasi, digabung berurutan, dites gabungan.

## Jalur A · SECURITY DEFINER PUBLIC PostgreSQL
- pgPublicExcess hanya memblokir fungsi volatile PUBLIC; fungsi SECURITY DEFINER STABLE/IMMUTABLE lolos dan membocorkan tabel tanpa grant sebagai pemilik. Syarat kini volatile ATAU prosecdef; invoker STABLE biasa tetap tidak memblokir (TestPGSecurityDefinerPublicBlocksRead91, gagal sebelum fix, PostgreSQL 16.16 nyata; seluruh TestPG lulus).

## Jalur B · body login lambat
- auth.post mengambil mutex sesi sebelum membaca body; body login diteteskan tanpa auth membekukan valid/SSE/terminal sampai ReadTimeout. Body kini di-decode sebelum mutex, logout hanya sesaat (TestLoginSlowBodyDoesNotBlockSession91, gagal sebelum fix, regresi sesi/stream race lulus).

## Bukti gabungan
- Frontend, go vet root+native, suite Go penuh, build panel+wgdash AMD64/ARM64, install91 upgrade v90→v91 + rollback v90, ekstrak ulang checksum+cek-progress.

## Sisa jujur
- Qucloud resmi+.qcmig nyata, Paperless vendor Docker sungguhan, Android/ARM64/UPS fisik, Cloudflare, Tailscale belum terbukti.
