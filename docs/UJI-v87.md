# Home Labs v87 · Bukti uji

Dua jalur paralel tak tumpang tindih di salinan terisolasi, digabung berurutan, dites gabungan.

## Jalur A · dump Redis kosong
- Key satu-satunya yang kedaluwarsa antara SCAN dan DUMP membuat dump kosong tercatat sukses padahal restore menolak paket tanpa key. Pemeriksaan akhir kini menghitung key yang benar-benar tertulis (TestRedisDumpExpiredKey87, TestRedisDumpLiveKey87, gagal sebelum fix).

## Jalur B · prompt TOTP tidak mengunci
- Login kata sandi benar tanpa kode TOTP (428) sebelumnya dihitung percobaan gagal sehingga kode benar berikutnya bisa ditolak 429 terkunci. Keadaan gate kini dipulihkan pada jalur 428; kata sandi/kode salah tetap dihitung (TestLoginCodePromptDoesNotLock87, gagal sebelum fix).

## Bukti gabungan
- Frontend, go vet root+native, suite Go penuh, build panel+wgdash AMD64/ARM64, install87 upgrade v86→v87 + rollback v86, ekstrak ulang checksum+cek-progress.

## Sisa jujur
- Qucloud resmi+.qcmig nyata, Paperless vendor Docker sungguhan, Android/ARM64/UPS fisik, Cloudflare, Tailscale belum terbukti.
