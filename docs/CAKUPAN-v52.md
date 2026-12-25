# Home Labs v52 · 118 operasi

Tambahan v52 untuk Custom dan Container mencakup pembacaan batas CPU dan RAM per layanan, validasi total serta pemisahan formulir impor. Hasil versi terdahulu tetap dicatat sesuai versi pengujian. Lihat [hasil v52](UJI-v52.md).

20 implementasi selesai dengan pengujian sebagian dan 98 implementasi sebagian. Pada v50 seluruh 12 operasi yang sebelumnya tanpa hasil positif memiliki bukti tambahan di VM. Belum ada operasi yang dinyatakan lengkap untuk seluruh kriteria. Kolom HTTP berasal dari api41.py dengan ID tidak ada, tanpa HOME dan tanpa Docker. Bukti sukses berasal dari skenario terpisah. Tes handler memakai permintaan internal dengan sesi uji jika diperlukan. Terminal memakai koneksi WebSocket nyata. Daya memakai proses uji root di guest systemd. Hak pada unit pengguna standar tetap perlu diverifikasi.

Setiap baris masih perlu dicocokkan dengan hak, input, konflik, konfirmasi, perubahan data, pembacaan ulang setelah restart dan UI. Bukti selain tambahan di atas mengikuti v50 jika tidak disebut di UJI-v51.

| Metode | Jalur | AMD64 | ARM64 | Cakupan | Bukti atau pekerjaan tersisa |
|---|---|---:|---:|---|---|
| POST | `/_core/setup` | 303 | 303 | Implementasi selesai, uji sebagian | persistence47.py · akun, sesi, konfigurasi setelah restart dan pembukaan SSE |
| POST | `/_core/login` | 204 | 204 | Implementasi selesai, uji sebagian | persistence47.py · akun, sesi, konfigurasi setelah restart dan pembukaan SSE |
| POST | `/_core/logout` | 303 | 303 | Implementasi selesai, uji sebagian | persistence47.py · akun, sesi, konfigurasi setelah restart dan pembukaan SSE |
| GET | `/_core/session` | 200 | 200 | Implementasi selesai, uji sebagian | persistence47.py · akun, sesi, konfigurasi setelah restart dan pembukaan SSE |
| GET | `/_core/me` | 200 | 200 | Implementasi sebagian | TestAccountState46 |
| PATCH | `/_core/me` | 422 | 422 | Implementasi sebagian | TestAccountState46 |
| GET | `/_core/system` | 200 | 200 | Implementasi sebagian | Respons tersedia, isi perlu audit |
| GET | `/_core/resources` | 200 | 200 | Implementasi sebagian | Respons tersedia, isi perlu audit |
| GET | `/_core/events` | 200 | 200 | Implementasi sebagian | persistence47.py · akun, sesi, konfigurasi setelah restart dan pembukaan SSE |
| GET | `/_core/network` | 200 | 200 | Implementasi sebagian | Respons tersedia, isi perlu audit |
| GET | `/_core/notifications` | 200 | 200 | Implementasi sebagian | Respons tersedia, isi perlu audit |
| GET | `/_core/apps` | 200 | 200 | Implementasi sebagian | 28 entri dan 27 resep |
| GET | `/_core/apps/{id}` | 200 | 200 | Implementasi sebagian | Respons tersedia, isi perlu audit |
| GET | `/_core/deployments/options` | 200 | 200 | Implementasi sebagian | Respons tersedia, isi perlu audit |
| POST | `/_core/deployments/validate` | 422 | 422 | Implementasi sebagian | TestLocalRegistry39 dan TestMultiRegistry41 · validasi digest dan port |
| POST | `/_core/deployments` | 422 | 422 | Implementasi sebagian | TestLocalRegistry39 dan TestMultiRegistry41 · job, kunci idempoten dan pemasangan · TestPullCut51, interupsi sebelum up |
| GET | `/_core/deployments/history` | 200 | 200 | Implementasi sebagian | Respons tersedia, isi perlu audit |
| GET | `/_core/deployments/active` | 503 | 503 | Implementasi sebagian | TestLab35Engine · nama proyek aktif |
| GET | `/_core/installations` | 200 | 200 | Implementasi sebagian | Respons tersedia, isi perlu audit |
| GET | `/_core/installations/{id}` | 409 | 409 | Implementasi sebagian | TestInstallationReadback49 · metadata lokal setelah modul dibuka ulang |
| PATCH | `/_core/installations/{id}/resources` | 409 | 409 | Implementasi sebagian | TestLocalRegistry39 · 0,5 CPU, 128 MiB dan baca ulang setelah restart. TestMultiRegistry41 · dua layanan, migrasi catatan dan penolakan total berlebih |
| GET | `/_core/installations/{id}/removal-plan` | 409 | 409 | Implementasi sebagian | TestInstallationReadback49 · token lintas sesi ditolak dan manifest berubah |
| DELETE | `/_core/installations/{id}` | 409 | 409 | Implementasi sebagian | TestLocalRegistry39 · konfirmasi, HTTP 204, folder hilang |
| GET | `/_core/jobs/{id}` | 404 | 404 | Implementasi sebagian | TestBackupQueue41, jurnal dan isi Files |
| GET | `/_core/jobs/{id}/events` | 404 | 404 | Implementasi sebagian | TestBackupQueue41 · event akhir dan ID arsip |
| GET | `/_core/containers` | 503 | 503 | Implementasi sebagian | TestLab35Engine · ID container nyata |
| GET | `/_core/containers/{id}` | 503 | 503 | Implementasi sebagian | TestLab35Engine · mux dengan Docker VM, detail, log, CPU dan kontrol state |
| POST | `/_core/containers/{id}/start` | 503 | 503 | Implementasi selesai, uji sebagian | TestLab35Engine · mux dengan Docker VM, detail, log, CPU dan kontrol state |
| POST | `/_core/containers/{id}/stop` | 503 | 503 | Implementasi selesai, uji sebagian | TestLab35Engine · mux dengan Docker VM, detail, log, CPU dan kontrol state |
| POST | `/_core/containers/{id}/restart` | 503 | 503 | Implementasi selesai, uji sebagian | TestLab35Engine · mux dengan Docker VM, detail, log, CPU dan kontrol state |
| GET | `/_core/containers/{id}/logs` | 503 | 503 | Implementasi sebagian | TestLab35Engine · mux dengan Docker VM, detail, log, CPU dan kontrol state |
| GET | `/_core/containers/{id}/logs/stream` | 503 | 503 | Implementasi sebagian | TestLab35Engine · event logs berisi ready35 |
| GET | `/_core/containers/{id}/stats` | 503 | 503 | Implementasi sebagian | TestLab35Engine · mux dengan Docker VM, detail, log, CPU dan kontrol state |
| GET | `/_core/containers/{id}/terminal/ws` | 503 | 503 | Implementasi sebagian | TestLab35Engine · tolak tanpa verifikasi, UID 65534, resize, sesi dicabut |
| GET | `/_core/databases` | 200 | 200 | Implementasi sebagian | Respons tersedia, isi perlu audit |
| GET | `/_core/databases/{id}` | 404 | 404 | Implementasi sebagian | TestEngines |
| POST | `/_core/databases/discovery` | 200 | 200 | Implementasi sebagian | Chromium postgres44 |
| POST | `/_core/databases/connection-tests` | 403 | 403 | Implementasi sebagian | TestEngines |
| POST | `/_core/databases` | 403 | 403 | Implementasi sebagian | Profil PostgreSQL dan Redis di Chromium |
| POST | `/_core/databases/{id}/profile` | 404 | 404 | Implementasi sebagian | TestRedisACL46/Profile49 · Redis nyata, konflik dan pembacaan ulang |
| PATCH | `/_core/databases/{id}/profile` | 404 | 404 | Implementasi sebagian | TestRedisACL46/Profile49 · Redis nyata, konflik dan pembacaan ulang |
| DELETE | `/_core/databases/{id}/profile` | 404 | 404 | Implementasi sebagian | TestEngines · pelepasan profil |
| GET | `/_core/databases/{id}/endpoints` | 404 | 404 | Implementasi sebagian | TestEngines |
| POST | `/_core/databases/{id}/connection-tests` | 404 | 404 | Implementasi sebagian | Chromium postgres44 |
| GET | `/_core/databases/{id}/catalogs` | 404 | 404 | Implementasi sebagian | Chromium postgres44 |
| POST | `/_core/databases/{id}/catalogs/validate` | 404 | 404 | Implementasi sebagian | TestEngines |
| POST | `/_core/databases/{id}/catalogs` | 404 | 404 | Implementasi sebagian | Chromium postgres44 |
| GET | `/_core/databases/{id}/catalogs/{catalogId}` | 404 | 404 | Implementasi sebagian | Chromium postgres44 |
| GET | `/_core/databases/{id}/catalogs/{catalogId}/removal-plan` | 404 | 404 | Implementasi sebagian | testEmptyCatalog, tiga mesin |
| DELETE | `/_core/databases/{id}/catalogs/{catalogId}` | 404 | 404 | Implementasi sebagian | testEmptyCatalog, tiga mesin |
| GET | `/_core/databases/{id}/users` | 404 | 404 | Implementasi sebagian | TestRedisACL46 dan izin aktual Redis |
| POST | `/_core/databases/{id}/users` | 404 | 404 | Implementasi sebagian | TestRedisACL46 dan izin aktual Redis |
| POST | `/_core/databases/{id}/users/{userId}/grants` | 404 | 404 | Implementasi sebagian | TestRedisACL46 dan izin aktual Redis lokal |
| PATCH | `/_core/databases/{id}/users/{userId}/grants/{grantId}` | 404 | 404 | Implementasi sebagian | TestRedisACL46 dan izin aktual Redis lokal |
| DELETE | `/_core/databases/{id}/users/{userId}/grants/{grantId}` | 404 | 404 | Implementasi sebagian | TestRedisACL46 dan izin aktual Redis lokal |
| POST | `/_core/databases/{id}/users/{userId}/password-reset` | 404 | 404 | Implementasi sebagian | TestRedisACL46 dan izin aktual Redis lokal |
| GET | `/_core/databases/{id}/files` | 503 | 503 | Implementasi sebagian | TestRecovery, TestBrowser41 |
| POST | `/_core/databases/{id}/files` | 503 | 503 | Implementasi sebagian | TestRecovery, TestBrowser41 |
| GET | `/_core/databases/{id}/files/{fileId}` | 503 | 503 | Implementasi sebagian | TestRecovery, TestBrowser41 |
| GET | `/_core/databases/{id}/files/{fileId}/removal-plan` | 503 | 503 | Implementasi sebagian | TestReadback48 · token sesi, blokir journal, hilang setelah reload |
| DELETE | `/_core/databases/{id}/files/{fileId}` | 503 | 503 | Implementasi sebagian | TestReadback48 · token lintas sesi ditolak, berkas dan penanda hilang, pengulangan 404 |
| GET | `/_core/databases/{id}/keys` | 404 | 404 | Implementasi sebagian | TestEngines, tipe dan TTL Redis |
| POST | `/_core/databases/{id}/keys` | 404 | 404 | Implementasi sebagian | TestEngines, tipe dan TTL Redis |
| GET | `/_core/databases/{id}/keys/{keyId}` | 404 | 404 | Implementasi sebagian | TestEngines, tipe dan TTL Redis |
| GET | `/_core/databases/{id}/keys/{keyId}/removal-plan` | 404 | 404 | Implementasi sebagian | TestEngines, tipe dan TTL Redis |
| DELETE | `/_core/databases/{id}/keys/{keyId}` | 404 | 404 | Implementasi sebagian | TestEngines, tipe dan TTL Redis |
| POST | `/_core/databases/{id}/imports` | 409 | 409 | Implementasi sebagian | Transfer42, impor atau ekspor privat |
| POST | `/_core/databases/{id}/exports` | 409 | 409 | Implementasi sebagian | Transfer42, impor atau ekspor privat |
| GET | `/_core/databases/{id}/exports/{exportId}/download` | 409 | 409 | Implementasi sebagian | Transfer42, impor atau ekspor privat |
| GET | `/_core/files` | 403 | 403 | Implementasi sebagian | TestPages48 · 5.101 nama, sesi tidak diizinkan, cursor rusak dan direktori berubah |
| GET | `/_core/files/preview` | 403 | 403 | Implementasi sebagian | TestBrowser41, pembacaan isi |
| GET | `/_core/files/download` | 403 | 403 | Implementasi sebagian | TestBrowser41, pembacaan isi |
| GET | `/_core/terminal/ws` | 403 | 403 | Implementasi sebagian | TestGuest50 · sudo dari UID 1001 ke 1002, resize, sesi dicabut |
| GET | `/_core/storage` | 200 | 200 | Implementasi sebagian | Respons tersedia, isi perlu audit |
| GET | `/_core/storage/drives` | 503 | 503 | Implementasi sebagian | TestDrives50 · lsblk mendeteksi vda 768 MiB |
| GET | `/_core/storage/volumes` | 200 | 200 | Implementasi sebagian | Respons tersedia, isi perlu audit |
| GET | `/_core/backups` | 503 | 503 | Implementasi sebagian | TestReadback48 · ID ditemukan setelah pembuatan |
| POST | `/_core/backups` | 503 | 503 | Implementasi sebagian | TestBackupQueue41, jurnal dan isi Files |
| GET | `/_core/backups/{id}` | 503 | 503 | Implementasi sebagian | TestReadback48 · verifikasi ulang sesudah reload |
| POST | `/_core/backups/{id}/restore` | 503 | 503 | Implementasi sebagian | TestBrowser41 · SQLite asinkron. TestEngines · impor PostgreSQL asinkron dan isi 37. TestRestorePreferences47, TestBackupQueue41 |
| GET | `/_core/backups/schedules` | 200 | 200 | Implementasi sebagian | TestWeekly43, volume41 |
| GET | `/_core/backups/sources` | 503 | 503 | Implementasi sebagian | TestReadback48 · nama SQLite terdaftar |
| POST | `/_core/backups/validate` | 503 | 503 | Implementasi sebagian | TestBackupQueue41, jurnal dan isi Files |
| PATCH | `/_core/backups/{id}` | 503 | 503 | Implementasi sebagian | TestDestinations47 · persisten, duplikasi ditolak, proteksi dan hash arsip tersisa |
| POST | `/_core/backups/{id}/verify` | 503 | 503 | Implementasi sebagian | TestRecovery, penolakan kerusakan |
| POST | `/_core/backups/{id}/restore-plan` | 503 | 503 | Implementasi sebagian | TestBrowser41, TestRecovery, TestEngines, TestBackupQueue41 |
| GET | `/_core/backups/{id}/removal-plan` | 503 | 503 | Implementasi sebagian | TestDestinations47 · persisten, duplikasi ditolak, proteksi dan hash arsip tersisa |
| DELETE | `/_core/backups/{id}` | 503 | 503 | Implementasi sebagian | TestDestinations47 · persisten, duplikasi ditolak, proteksi dan hash arsip tersisa |
| POST | `/_core/backups/schedules` | 400 | 400 | Implementasi sebagian | TestWeekly43, volume41 |
| PATCH | `/_core/backups/schedules/{id}` | 400 | 400 | Implementasi sebagian | TestWeekly43, volume41 |
| POST | `/_core/backups/schedules/{id}/run` | 404 | 404 | Implementasi selesai, uji sebagian | TestWeekly43 · baca status dan hash, sumber hilang, arsip lama tetap utuh |
| DELETE | `/_core/backups/schedules/{id}` | 404 | 404 | Implementasi sebagian | TestWeekly43, volume41 |
| GET | `/_core/backups/targets` | 200 | 200 | Implementasi sebagian | TestDestinations47 · persisten, duplikasi ditolak, proteksi dan hash arsip tersisa |
| POST | `/_core/backups/targets` | 422 | 422 | Implementasi sebagian | TestDestinations47 · persisten, duplikasi ditolak, proteksi dan hash arsip tersisa |
| PATCH | `/_core/backups/targets/{id}` | 422 | 422 | Implementasi sebagian | TestDestinations47 · persisten, duplikasi ditolak, proteksi dan hash arsip tersisa |
| POST | `/_core/backups/targets/{id}/test` | 503 | 503 | Implementasi sebagian | TestDestinations47 · persisten, duplikasi ditolak, proteksi dan hash arsip tersisa |
| DELETE | `/_core/backups/targets/{id}` | 404 | 404 | Implementasi sebagian | TestDestinations47 · persisten, duplikasi ditolak, proteksi dan hash arsip tersisa |
| GET | `/_core/backups/activities` | 200 | 200 | Implementasi sebagian | Respons tersedia, isi perlu audit |
| POST | `/_core/jobs/{id}/cancel` | 409 | 409 | Implementasi sebagian | TestBackupQueue41, jurnal dan isi Files |
| GET | `/_core/settings` | 200 | 200 | Implementasi sebagian | persistence47.py · akun, sesi, konfigurasi setelah restart dan pembukaan SSE |
| PATCH | `/_core/settings` | 200 | 200 | Implementasi sebagian | persistence47.py · akun, sesi, konfigurasi setelah restart dan pembukaan SSE |
| GET | `/_core/settings/network` | 200 | 200 | Implementasi sebagian | Respons tersedia, isi perlu audit |
| GET | `/_core/security/sessions` | 200 | 200 | Implementasi selesai, uji sebagian | TestAccountState46 |
| DELETE | `/_core/security/sessions/{id}` | 404 | 404 | Implementasi selesai, uji sebagian | TestAccountState46 |
| GET | `/_core/security/passkeys` | 200 | 200 | Implementasi sebagian | Respons tersedia, isi perlu audit |
| GET | `/_core/security/2fa` | 200 | 200 | Implementasi selesai, uji sebagian | Respons tersedia, isi perlu audit |
| GET | `/_core/updates` | 200 | 200 | Implementasi selesai, uji sebagian | Versi 48 dari dua biner dan hasil manifest lokal sesudah muat ulang |
| POST | `/_core/security/reauthenticate` | 403 | 403 | Implementasi sebagian | Chromium ACL Redis |
| PATCH | `/_core/security/password` | 403 | 403 | Implementasi selesai, uji sebagian | TestReadback48 · penolakan sandi salah, dua sesi dicabut, hash dibaca sesudah reload |
| POST | `/_core/security/2fa/enrollments` | 403 | 403 | Implementasi selesai, uji sebagian | TestSecondFactor |
| POST | `/_core/security/2fa/enrollments/{id}/verify` | 403 | 403 | Implementasi selesai, uji sebagian | TestSecondFactor |
| DELETE | `/_core/security/2fa` | 403 | 403 | Implementasi selesai, uji sebagian | TestSecondFactor · tolak kode salah dan replay, nonaktifkan, baca ulang dan login |
| POST | `/_core/security/passkeys/registrations` | 403 | 403 | Implementasi selesai, uji sebagian | Autentikator virtual Chromium |
| POST | `/_core/security/passkeys/registrations/{id}/verify` | 403 | 403 | Implementasi selesai, uji sebagian | Autentikator virtual Chromium |
| DELETE | `/_core/security/passkeys/{id}` | 403 | 403 | Implementasi selesai, uji sebagian | https.py · dialog batal, konfirmasi, penghapusan dan daftar kosong |
| POST | `/_core/updates/check` | 503 | 503 | Implementasi selesai, uji sebagian | TestReadback48 · manifest lokal, tolak saat hilang, baca hasil tersimpan |
| POST | `/_core/system/restart` | 403 | 403 | Implementasi sebagian | TestGuest50 · tolak hostname salah, 202 dan reboot systemd |
| POST | `/_core/system/shutdown` | 403 | 403 | Implementasi sebagian | TestGuest50 · tolak hostname salah, 202 dan poweroff systemd |
