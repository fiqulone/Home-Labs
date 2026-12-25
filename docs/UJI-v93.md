# Home Labs v93 · Bukti uji

Dua jalur paralel tak tumpang tindih di salinan terisolasi, digabung berurutan, dites gabungan.

## Jalur A · body TOTP lambat
- auth.security() decode body di bawah mutex sesi; body enroll/verify/disable lambat membekukan valid(). Body kini di-pra-baca terbatas sebelum lock (TestTOTPSlowBodyDoesNotBlockSession93, 3 subtes gagal sebelum fix, race lulus).

## Jalur B · backup nama backslash
- Backup files:all menolak nama ber-backslash. Entri Files ber-\ atau % kini di-encode %5C/%25 bertanda extra field privat hl v1; restore hanya decode escape kanonik bertanda, arsip asing backslash mentah/zip-slip tetap ditolak, bundle lama literal persis (TestFilesBackslashBackupRestore93, TestForeignBackslashArchive93, TestOldBundleRestore93, TestArchive43 lulus). Sisa: backup app: nama backslash masih ditolak gagal tertutup.

## Bukti gabungan
- Frontend, go vet root+native, suite Go penuh (satu-satunya gagal TestReplicaCancelBundle57 timeout pra-ada sandbox CPU terbatas, lulus jalan ulang -skip), build panel+wgdash AMD64/ARM64, install93 upgrade v92→v93 + rollback v92, ekstrak ulang checksum+cek-progress.

## Sisa jujur
- Qucloud resmi+.qcmig nyata, Paperless vendor Docker sungguhan, Android/ARM64/UPS fisik, Cloudflare, Tailscale belum terbukti.
