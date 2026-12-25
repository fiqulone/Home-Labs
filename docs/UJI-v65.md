# Home Labs v65 · Bukti uji

## Perubahan

- PostgreSQL: revoke penuh dan downgrade mencabut grant large object (SELECT/UPDATE beserta grant option) dan memverifikasi residu ACL nol; REVOKE non-grantor yang hanya WARNING di PostgreSQL kini gagal tertutup 409. Large object milik user memblokir downgrade/revoke 409 sebelum mutasi apa pun sampai ownership dipindah manual, hak lama dan data utuh.
- Redis: perubahan admin sebelum EXEC tidak lagi tertimpa, kegagalan ACL SAVE (FILE) memulihkan keadaan sebelum persis termasuk selector, CLIENT KILL hanya sesudah SAVE dan berkas panel terbukti dengan pra-cek izin, tanda tangan ACL kanonik tahan urutan perintah berubah sesudah restart dan berkas panel lama termigrasi.
- NAS bundle: retry terbatas fault autentikasi kini menjangkau bundlePath jalur aksi (restore aplikasi async, impor database, prune replika) dan reconcile (adopsi replika ter-cache per target, sapuan temp target/drive); listing bundle sengaja tanpa retry agar daftar tidak menunggu saat NAS mati permanen. Galat non-autentikasi tidak diulang, versi baik utuh tanpa residu.
- Versi 65 satu sumber; installer mengenal upgrade v64 ke v65 dan rollback v64, termasuk peta versi v64 yang sebelumnya hilang.

## Bukti

- TestPGLargeObject65 dan TestPGLargeObjectGrantor65 lulus PostgreSQL 16.16 nyata, termasuk pre-fix gagal dan isi large object utuh.
- TestRedisACLAdminBeforeExec65, TestRedisACLFileFailure65, TestRedisACLKILLDenied65, TestRedisACLSignature65, TestRedisACLLegacyPanel65 lulus Redis 7.0.15 asli tiga putaran bersama TestRedisACL46.
- TestNASBundlePathRetry65 dan TestNASReconcileRetry65 lulus, termasuk race dan tiga pengulangan; regresi NAS v63/v64 dan kelompok bundle/replica/reconcile lulus.
- Frontend, suite Go penuh, go vet, build panel+wgdash AMD64/ARM64, install65.py lulus.

## Sisa jujur

- Qucloud biner/installer resmi dan paket .qcmig nyata belum dibuktikan; Paperless vendor sehat belum.
- Grant large object ke PUBLIC tidak dicabut, rantai grant option ke pihak ketiga bisa gagal tertutup 409 perlu CASCADE manual.
- Balapan Redis sesudah EXEC sebelum berkas panel/KILL tetap mungkin dan berujung 409 rekonsiliasi manual; Redis tidak menyediakan CAS ACL. Pengguna lama yang sudah restart sebelum upgrade tetap terkunci 409.
- NAS fisik NFS/SMB nyata belum terbukti; boot reconcile tertunda terbatas sekitar 1,2 detik per target/drive saat autentikasi mati permanen. Pemanggil targetDir lain di luar cakupan belum me-retry.
- Mongo indeks/BSON/interupsi insert, editor izin database, Android/ARM64/UPS fisik, Cloudflare, Tailscale, pantau berhari-hari tetap terbuka.
