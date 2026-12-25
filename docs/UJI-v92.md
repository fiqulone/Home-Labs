# Home Labs v92 · Bukti uji

Dua jalur paralel tak tumpang tindih di salinan terisolasi, digabung berurutan, dites gabungan.

## Jalur A · nama berkas backslash Files
- Nama sah Linux ber-backslash tampil di daftar tetapi preview/unduh/folder ditolak 403. Penolakan backslash di ServeChecked dihapus; traversal tetap tertahan fs.ValidPath + awalan Files/ + Openat2 RESOLVE_BENEATH|NO_SYMLINKS|NO_XDEV (TestFilesBackslashName92, gagal sebelum fix; traversal Files/..\secret.txt tetap 403). Sisa: backup files:all masih menolak nama ber-backslash (anti zip-slip TestArchive43), perlu keputusan format entri.

## Jalur B · body login passkey lambat
- module.keys() mengambil mutex sesi sebelum membaca body; login passkey finish tanpa auth bisa slow-drip dan membekukan valid() sesi sah. Body POST passkey kini di-pra-baca terbatas sebelum lock, penolakan oversize downstream sama (TestPasskeyLoginSlowBodyDoesNotBlockSession92, gagal sebelum fix, race lulus). Sisa sekelas: auth.security() TOTP masih decode di bawah mutex, butuh sesi admin.

## Bukti gabungan
- Frontend, go vet root+native, suite Go penuh, build panel+wgdash AMD64/ARM64, install92 upgrade v91→v92 + rollback v91, ekstrak ulang checksum+cek-progress.

## Sisa jujur
- Qucloud resmi+.qcmig nyata, Paperless vendor Docker sungguhan, Android/ARM64/UPS fisik, Cloudflare, Tailscale belum terbukti.
