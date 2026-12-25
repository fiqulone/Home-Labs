# Home Labs v76 · Bukti uji

Dua jalur paralel tak tumpang tindih di salinan terisolasi, digabung berurutan, dites gabungan penuh.

## Jalur A · PostgreSQL hak baca
- PATCH level sama/naik ke TEMPORARY, POST grant ulang, dan POST user baru CONNECT sebelumnya tidak membersihkan grant tulis parsial. Kini setiap POST/PATCH di bawah CREATE selalu membersihkan tulis parsial sebelum grant.
- pgPublicExcess kini mencakup tulis PUBLIC level kolom, sequence, dan fungsi volatil PUBLIC eksplisit maupun bawaan; skema pg_temp dikecualikan dari cek owned.
- TestPGReadPatchCleansPartialWrite76 dan TestPGPublicWriteBlocksReadPatch76 gagal sebelum fix, lulus PostgreSQL 16 nyata sesudahnya. Konsekuensi fail-closed: fungsi volatil EXECUTE PUBLIC memblokir grant hak-baca 409 sampai dicabut admin.

## Jalur B · Registrasi HOME
- Register() gagal sesudah marker/volume dibuat sebelumnya meninggalkan residu yang menghalangi retry selamanya. Kini rollback per file yang dibuat sesi ini (dev+inode+prefix kunci diverifikasi, non-rekursif), file asing tidak disentuh, rename terbit yang gagal sync tidak menghancurkan registrasi.
- 4 tes storage76 tmpfs penuh: 3 gagal sebelum fix, semua lulus sesudahnya.

## Bukti gabungan
- Frontend, go vet, suite Go penuh, build panel+wgdash AMD64/ARM64, install76 upgrade v75→v76 + rollback v75 lulus, biner Home Labs v76.

## Sisa jujur
- Qucloud resmi+.qcmig nyata, Paperless vendor Docker sungguhan, Android/ARM64/UPS fisik, Cloudflare, Tailscale belum terbukti. Marker yatim akibat listrik putus di tengah Register tetap perlu operator.
