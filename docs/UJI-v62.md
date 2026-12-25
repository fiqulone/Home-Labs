# Home Labs v62 · Bukti uji

## Perubahan

- Replikasi: salinan lengkap yang sudah terbit sebelum interupsi/sumber putus kini diadopsi bila hash cocok dengan catatan yang diharapkan, termasuk volume tujuan penuh dan sumber hilang; salinan rusak tidak diadopsi dan tidak ditimpa. Reconcile mencatat adopsi replica.
- Database: revoke/reset kata sandi PostgreSQL serta MySQL/MariaDB kini menutup koneksi aktif akun tersebut, bukan hanya menolak login berikutnya.
- Dashboard/tab: frame SSE snapshot/metrics dikodekan sekali dan dipakai bersama semua tab; 50 tab konkuren berbagi frame yang sama dan goroutine kembali ke baseline sesudah tab ditutup.
- Katalog: ready/socket dihitung sekali per permintaan, detail hanya menghitung aplikasi yang diminta; hitung ulang 25 resep + 2 native, tanpa Immich/WireGuard kontainer, 27 pin digest selaras.
- Custom: ikon non-persegi menjaga rasio dengan padding transparan, tetap PNG 32x32.
- Daya: restart/shutdown ditolak tanpa HL_POWER, verifikasi ulang segar, hostname cocok, dan body sah; penolakan tidak mencatat aktivitas.
- Versi 62 satu sumber; installer mengenal upgrade v61 ke v62 dan rollback v61.

## Bukti

- TestPublishAdoptFull62, TestPublishExpected62, TestReplicaAdoptFull62, TestReplicaAdoptSourceGone62, TestReconcileAdoptReplica62 lulus.
- TestPGRevokeSession62 dan TestSQLRevokeSession62 lulus pada mesin database nyata lokal.
- TestEventFrames62, TestTabsGoroutine62, TestCatalogRecount62, TestPowerGate62, TestCustomIconAspect62 lulus, termasuk race pada irisan terkait.
- Frontend Vue/TypeScript/Vite, suite Go penuh, go vet, build panel+wgdash AMD64/ARM64, install57.py (INSTALL62) lulus.

## Sisa jujur

- Qucloud biner/installer resmi dan paket .qcmig nyata belum dibuktikan; Paperless vendor sehat belum.
- HL_POWER/HL_HOSTNAME belum dipasang installer/unit; keberhasilan daya unit pengguna biasa belum dibuktikan.
- sharedStorage masih dihitung ulang tiap detik saat tab terbuka.
- Android/ARM64/UPS fisik, Cloudflare, Tailscale, pantau berhari-hari tetap terbuka.
