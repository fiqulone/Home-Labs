# Home Labs v46 · Audit 118 operasi

[Kontrak](KONTRAK-API.md#perubahan-v46) dan [penamaan](PENAMAAN-API.md) tetap memakai /_core/. TestInventory mencocokkan pola pada mux dan memeriksa 401 tanpa sesi untuk 116 operasi privat. api41.py memakai akun sementara di biner AMD64 lalu ARM64 melalui QEMU user. Setiap mutasi dari origin lain ditolak 403. Sesi setelah logout ditolak. Periksa [laporan](UJI-v46.md) untuk lingkungan tiap uji.

Kolom kode menunjukkan hasil satu skenario jaringan per arsitektur. Selain setup dan login, mutasi memakai objek kosong. Objek absen, HOME belum aktif dan Docker tidak terhubung. Lingkup merupakan catatan historis. Kolom terakhir menunjuk sebagian uji tambahan pada AMD64. Tanda “Perlu skenario positif” berarti efek penyimpanan dan alur Vue belum disahkan per operasi. Kode 200 sendiri tidak menjamin data benar. Uji Go pada mux internal memeriksa fungsi di luar lapisan autentikasi. Pembuktian alur Vue dicatat terpisah.

| Metode | Jalur | Sejak | Lingkup historis | AMD64 | ARM64 | Bukti tambahan atau kekurangan |
|---|---|---|---|---:|---:|---|
| POST | `/_core/setup` | ≤ v32 | Sesi dan akun lokal | 303 | 303 | Chromium, sesi dan cookie |
| POST | `/_core/login` | ≤ v32 | Sesi dan akun lokal | 204 | 204 | Chromium, sesi dan cookie |
| POST | `/_core/logout` | ≤ v32 | Sesi dan akun lokal | 303 | 303 | Chromium, sesi dan cookie |
| GET | `/_core/session` | ≤ v32 | Sesi dan akun lokal | 200 | 200 | Chromium, sesi dan cookie |
| GET | `/_core/me` | v33 | Nama tampilan dan username | 200 | 200 | TestAccountState46 |
| PATCH | `/_core/me` | v33 | Nama tampilan dan username | 422 | 422 | TestAccountState46 |
| GET | `/_core/system` | ≤ v32 | Linux | 200 | 200 | Respons tersedia, isi perlu audit |
| GET | `/_core/resources` | v33 | Kapasitas host dan cgroup dasar | 200 | 200 | Respons tersedia, isi perlu audit |
| GET | `/_core/events` | ≤ v32 | Snapshot dan metrik Linux | 200 | 200 | Respons tersedia, isi perlu audit |
| GET | `/_core/network` | ≤ v32 | Antarmuka lokal | 200 | 200 | Respons tersedia, isi perlu audit |
| GET | `/_core/notifications` | v33 | Aktivitas, status HOME dan pemeriksaan boot | 200 | 200 | Respons tersedia, isi perlu audit |
| GET | `/_core/apps` | ≤ v32 | 28 entri, 27 templat, digest per arsitektur dan resep operator | 200 | 200 | 28 entri dan 27 resep |
| GET | `/_core/apps/{id}` | ≤ v32 | 28 entri, 27 templat, digest per arsitektur dan resep operator | 200 | 200 | Respons tersedia, isi perlu audit |
| GET | `/_core/deployments/options` | ≤ v32 | Rencana, port, layanan dan batas Docker | 200 | 200 | Respons tersedia, isi perlu audit |
| POST | `/_core/deployments/validate` | ≤ v32 | Rencana, port, layanan dan batas Docker | 422 | 422 | Perlu skenario positif |
| POST | `/_core/deployments` | ≤ v32 | Rencana, port, layanan dan batas Docker | 422 | 422 | Perlu skenario positif |
| GET | `/_core/deployments/history` | ≤ v32 | Rencana, port, layanan dan batas Docker | 200 | 200 | Respons tersedia, isi perlu audit |
| GET | `/_core/deployments/active` | ≤ v32 | Rencana, port, layanan dan batas Docker | 503 | 503 | Perlu skenario positif |
| GET | `/_core/installations` | v33 | Instalasi v33 dengan manifest | 200 | 200 | Respons tersedia, isi perlu audit |
| GET | `/_core/installations/{id}` | v33 | Instalasi v33 dengan manifest | 409 | 409 | Perlu skenario positif |
| PATCH | `/_core/installations/{id}/resources` | v33 | Pemeriksaan batas melalui Docker Engine | 409 | 409 | Perlu skenario positif |
| GET | `/_core/installations/{id}/removal-plan` | v33 | Instalasi v33 dengan manifest | 409 | 409 | Perlu skenario positif |
| DELETE | `/_core/installations/{id}` | v33 | Instalasi v33 dengan manifest | 409 | 409 | Perlu skenario positif |
| GET | `/_core/jobs/{id}` | ≤ v32 | Status lokal dan SSE, batal saat persiapan | 404 | 404 | TestBackupQueue41, jurnal dan isi Files |
| GET | `/_core/jobs/{id}/events` | v33 | Status lokal dan SSE, batal saat persiapan | 404 | 404 | Perlu skenario positif |
| GET | `/_core/containers` | ≤ v32 | Docker Engine 27.5.1 pada VM Linux | 503 | 503 | Perlu skenario positif |
| GET | `/_core/containers/{id}` | ≤ v32 | Docker Engine 27.5.1 pada VM Linux | 503 | 503 | Perlu skenario positif |
| POST | `/_core/containers/{id}/start` | ≤ v32 | Docker Engine 27.5.1 pada VM Linux | 503 | 503 | Perlu skenario positif |
| POST | `/_core/containers/{id}/stop` | ≤ v32 | Docker Engine 27.5.1 pada VM Linux | 503 | 503 | Perlu skenario positif |
| POST | `/_core/containers/{id}/restart` | ≤ v32 | Docker Engine 27.5.1 pada VM Linux | 503 | 503 | Perlu skenario positif |
| GET | `/_core/containers/{id}/logs` | v33 | Docker Engine 27.5.1 pada VM Linux | 503 | 503 | Perlu skenario positif |
| GET | `/_core/containers/{id}/logs/stream` | v33 | Belum diuji pada Engine | 503 | 503 | Perlu skenario positif |
| GET | `/_core/containers/{id}/stats` | v33 | Docker Engine 27.5.1 pada VM Linux | 503 | 503 | Perlu skenario positif |
| GET | `/_core/containers/{id}/terminal/ws` | v33 | Belum diuji pada Engine | 503 | 503 | Perlu skenario positif |
| GET | `/_core/databases` | ≤ v32 | Profil eksternal atau SQLite | 200 | 200 | Respons tersedia, isi perlu audit |
| GET | `/_core/databases/{id}` | v33 | Profil eksternal atau SQLite | 404 | 404 | TestEngines |
| POST | `/_core/databases/discovery` | v33 | Profil eksternal atau SQLite | 200 | 200 | Chromium postgres44 |
| POST | `/_core/databases/connection-tests` | v33 | Profil eksternal atau SQLite | 403 | 403 | TestEngines |
| POST | `/_core/databases` | v33 | Profil eksternal atau SQLite | 403 | 403 | Profil PostgreSQL dan Redis di Chromium |
| POST | `/_core/databases/{id}/profile` | v33 | Profil eksternal atau SQLite | 404 | 404 | Perlu skenario positif |
| PATCH | `/_core/databases/{id}/profile` | v33 | Profil eksternal atau SQLite | 404 | 404 | Perlu skenario positif |
| DELETE | `/_core/databases/{id}/profile` | v33 | Profil eksternal atau SQLite | 404 | 404 | Perlu skenario positif |
| GET | `/_core/databases/{id}/endpoints` | v33 | Profil eksternal atau SQLite | 404 | 404 | TestEngines |
| POST | `/_core/databases/{id}/connection-tests` | v33 | Profil eksternal atau SQLite | 404 | 404 | Chromium postgres44 |
| GET | `/_core/databases/{id}/catalogs` | v33 | PostgreSQL, sebagian MySQL, MariaDB dan MongoDB | 404 | 404 | Chromium postgres44 |
| POST | `/_core/databases/{id}/catalogs/validate` | v33 | PostgreSQL, sebagian MySQL, MariaDB dan MongoDB | 404 | 404 | TestEngines |
| POST | `/_core/databases/{id}/catalogs` | v33 | PostgreSQL, sebagian MySQL, MariaDB dan MongoDB | 404 | 404 | Chromium postgres44 |
| GET | `/_core/databases/{id}/catalogs/{catalogId}` | v33 | PostgreSQL, sebagian MySQL, MariaDB dan MongoDB | 404 | 404 | Chromium postgres44 |
| GET | `/_core/databases/{id}/catalogs/{catalogId}/removal-plan` | v33 | Konfirmasi, proteksi dan dependensi sesuai mesin | 404 | 404 | testEmptyCatalog, tiga mesin |
| DELETE | `/_core/databases/{id}/catalogs/{catalogId}` | v33 | Konfirmasi, proteksi dan dependensi sesuai mesin | 404 | 404 | testEmptyCatalog, tiga mesin |
| GET | `/_core/databases/{id}/users` | v33 | PostgreSQL, MongoDB dan SQL lokal terbatas. Lihat MULAI.md | 404 | 404 | TestRedisACL46 dan izin aktual Redis |
| POST | `/_core/databases/{id}/users` | v33 | PostgreSQL, MongoDB dan SQL lokal terbatas. Lihat MULAI.md | 404 | 404 | TestRedisACL46 dan izin aktual Redis |
| POST | `/_core/databases/{id}/users/{userId}/grants` | v33 | PostgreSQL, MongoDB dan SQL lokal terbatas. Lihat MULAI.md | 404 | 404 | TestRedisACL46 dan izin aktual Redis |
| PATCH | `/_core/databases/{id}/users/{userId}/grants/{grantId}` | v33 | PostgreSQL, MongoDB dan SQL lokal terbatas. Lihat MULAI.md | 404 | 404 | TestRedisACL46 dan izin aktual Redis |
| DELETE | `/_core/databases/{id}/users/{userId}/grants/{grantId}` | v33 | PostgreSQL, MongoDB dan SQL lokal terbatas. Lihat MULAI.md | 404 | 404 | TestRedisACL46 dan izin aktual Redis |
| POST | `/_core/databases/{id}/users/{userId}/password-reset` | v33 | PostgreSQL, MongoDB dan SQL lokal terbatas. Lihat MULAI.md | 404 | 404 | TestRedisACL46 dan izin aktual Redis |
| GET | `/_core/databases/{id}/files` | ≤ v32 | SQLite saja | 503 | 503 | TestRecovery, TestBrowser41 |
| POST | `/_core/databases/{id}/files` | ≤ v32 | SQLite saja | 503 | 503 | TestRecovery, TestBrowser41 |
| GET | `/_core/databases/{id}/files/{fileId}` | ≤ v32 | SQLite saja | 503 | 503 | TestRecovery, TestBrowser41 |
| GET | `/_core/databases/{id}/files/{fileId}/removal-plan` | v33 | SQLite saja | 503 | 503 | Perlu skenario positif |
| DELETE | `/_core/databases/{id}/files/{fileId}` | v33 | SQLite saja | 503 | 503 | Perlu skenario positif |
| GET | `/_core/databases/{id}/keys` | v33 | Redis, namespace hl_ | 404 | 404 | TestEngines, tipe dan TTL Redis |
| POST | `/_core/databases/{id}/keys` | v33 | Redis, namespace hl_ | 404 | 404 | TestEngines, tipe dan TTL Redis |
| GET | `/_core/databases/{id}/keys/{keyId}` | v33 | Redis, namespace hl_ | 404 | 404 | TestEngines, tipe dan TTL Redis |
| GET | `/_core/databases/{id}/keys/{keyId}/removal-plan` | v33 | Redis, namespace hl_ | 404 | 404 | TestEngines, tipe dan TTL Redis |
| DELETE | `/_core/databases/{id}/keys/{keyId}` | v33 | Redis, namespace hl_ | 404 | 404 | TestEngines, tipe dan TTL Redis |
| POST | `/_core/databases/{id}/imports` | v33 | Unggah SQLite atau impor arsip terdaftar ke profil asal | 409 | 409 | Transfer42, impor atau ekspor privat |
| POST | `/_core/databases/{id}/exports` | v33 | Ekspor privat SQLite dan lima mesin lokal | 409 | 409 | Transfer42, impor atau ekspor privat |
| GET | `/_core/databases/{id}/exports/{exportId}/download` | v33 | Ekspor privat SQLite dan lima mesin lokal | 409 | 409 | Transfer42, impor atau ekspor privat |
| GET | `/_core/files` | ≤ v32 | HOME/Files hanya baca | 403 | 403 | TestBrowser41, area privat ditolak |
| GET | `/_core/files/preview` | ≤ v32 | HOME/Files hanya baca | 403 | 403 | TestBrowser41, pembacaan isi |
| GET | `/_core/files/download` | ≤ v32 | HOME/Files hanya baca | 403 | 403 | TestBrowser41, pembacaan isi |
| GET | `/_core/terminal/ws` | ≤ v32 | WebSocket dan Bash diuji, sudo terpisah belum diuji | 403 | 403 | Perlu skenario positif |
| GET | `/_core/storage` | ≤ v32 | Kapasitas dan status volume terdaftar, inventaris lsblk | 200 | 200 | Respons tersedia, isi perlu audit |
| GET | `/_core/storage/drives` | v33 | Kapasitas dan status volume terdaftar, inventaris lsblk | 503 | 503 | Perlu skenario positif |
| GET | `/_core/storage/volumes` | v33 | Kapasitas dan status volume terdaftar, inventaris lsblk | 200 | 200 | Respons tersedia, isi perlu audit |
| GET | `/_core/backups` | ≤ v32 | SQLite dan arsip ZIP | 503 | 503 | Perlu skenario positif |
| POST | `/_core/backups` | ≤ v32 | SQLite dan arsip ZIP | 503 | 503 | TestBackupQueue41, jurnal dan isi Files |
| GET | `/_core/backups/{id}` | ≤ v32 | SQLite dan arsip ZIP | 503 | 503 | Perlu skenario positif |
| POST | `/_core/backups/{id}/restore` | ≤ v32 | Ekstraksi, Files, preferensi atau impor database | 503 | 503 | TestBackupQueue41, jurnal dan isi Files |
| GET | `/_core/backups/schedules` | ≤ v32 | SQLite dan arsip ZIP | 200 | 200 | TestWeekly43, volume41 |
| GET | `/_core/backups/sources` | v33 | SQLite dan arsip ZIP | 503 | 503 | Perlu skenario positif |
| POST | `/_core/backups/validate` | ≤ v32 | SQLite dan arsip ZIP | 503 | 503 | TestBackupQueue41, jurnal dan isi Files |
| PATCH | `/_core/backups/{id}` | v33 | SQLite dan arsip ZIP | 503 | 503 | Perlu skenario positif |
| POST | `/_core/backups/{id}/verify` | ≤ v32 | SQLite dan arsip ZIP | 503 | 503 | TestRecovery, penolakan kerusakan |
| POST | `/_core/backups/{id}/restore-plan` | ≤ v32 | Ekstraksi, Files, preferensi atau impor database | 503 | 503 | TestBackupQueue41, jurnal dan isi Files |
| GET | `/_core/backups/{id}/removal-plan` | v33 | SQLite dan arsip ZIP | 503 | 503 | Perlu skenario positif |
| DELETE | `/_core/backups/{id}` | v33 | SQLite dan arsip ZIP | 503 | 503 | Perlu skenario positif |
| POST | `/_core/backups/schedules` | ≤ v32 | SQLite dan arsip ZIP | 400 | 400 | TestWeekly43, volume41 |
| PATCH | `/_core/backups/schedules/{id}` | ≤ v32 | SQLite dan arsip ZIP | 400 | 400 | TestWeekly43, volume41 |
| POST | `/_core/backups/schedules/{id}/run` | ≤ v32 | SQLite dan arsip ZIP | 404 | 404 | Perlu skenario positif |
| DELETE | `/_core/backups/schedules/{id}` | ≤ v32 | SQLite dan arsip ZIP | 404 | 404 | TestWeekly43, volume41 |
| GET | `/_core/backups/targets` | v33 | HOME, volume tambahan dan NAS terpasang | 200 | 200 | Respons tersedia, isi perlu audit |
| POST | `/_core/backups/targets` | v33 | HOME, volume tambahan dan NAS terpasang | 422 | 422 | Perlu skenario positif |
| PATCH | `/_core/backups/targets/{id}` | v33 | HOME, volume tambahan dan NAS terpasang | 422 | 422 | Perlu skenario positif |
| POST | `/_core/backups/targets/{id}/test` | v33 | HOME, volume tambahan dan NAS terpasang | 503 | 503 | Perlu skenario positif |
| DELETE | `/_core/backups/targets/{id}` | v33 | HOME, volume tambahan dan NAS terpasang | 404 | 404 | Perlu skenario positif |
| GET | `/_core/backups/activities` | v33 | SQLite dan arsip ZIP | 200 | 200 | Respons tersedia, isi perlu audit |
| POST | `/_core/jobs/{id}/cancel` | v33 | Status lokal dan SSE, batal saat persiapan | 409 | 409 | TestBackupQueue41, jurnal dan isi Files |
| GET | `/_core/settings` | ≤ v32 | Profil, tema, suhu, notifikasi, batas sesi, waktu, identitas dan jaringan | 200 | 200 | Retensi di Chromium dan preferensi setelah upgrade |
| PATCH | `/_core/settings` | ≤ v32 | Profil, tema, suhu, notifikasi, batas sesi, waktu, identitas dan jaringan | 200 | 200 | Retensi di Chromium dan preferensi setelah upgrade |
| GET | `/_core/settings/network` | v33 | Profil, tema, suhu, notifikasi, batas sesi, waktu, identitas dan jaringan | 200 | 200 | Respons tersedia, isi perlu audit |
| GET | `/_core/security/sessions` | ≤ v32 | Akun panel lokal | 200 | 200 | TestAccountState46 |
| DELETE | `/_core/security/sessions/{id}` | ≤ v32 | Akun panel lokal | 404 | 404 | TestAccountState46 |
| GET | `/_core/security/passkeys` | v33 | WebAuthn HTTP dan HTTPS localhost dengan autentikator virtual | 200 | 200 | Respons tersedia, isi perlu audit |
| GET | `/_core/security/2fa` | ≤ v32 | Akun panel lokal | 200 | 200 | Respons tersedia, isi perlu audit |
| GET | `/_core/updates` | v33 | Manifest lokal dan status image katalog | 200 | 200 | Versi 46 dari dua biner |
| POST | `/_core/security/reauthenticate` | v33 | Akun panel lokal | 403 | 403 | Chromium ACL Redis |
| PATCH | `/_core/security/password` | ≤ v32 | Akun panel lokal | 403 | 403 | Perlu skenario positif |
| POST | `/_core/security/2fa/enrollments` | ≤ v32 | Akun panel lokal | 403 | 403 | TestSecondFactor |
| POST | `/_core/security/2fa/enrollments/{id}/verify` | ≤ v32 | Akun panel lokal | 403 | 403 | TestSecondFactor |
| DELETE | `/_core/security/2fa` | ≤ v32 | Akun panel lokal | 403 | 403 | Perlu skenario positif |
| POST | `/_core/security/passkeys/registrations` | v33 | WebAuthn HTTP dan HTTPS localhost dengan autentikator virtual | 403 | 403 | Autentikator virtual Chromium |
| POST | `/_core/security/passkeys/registrations/{id}/verify` | v33 | WebAuthn HTTP dan HTTPS localhost dengan autentikator virtual | 403 | 403 | Autentikator virtual Chromium |
| DELETE | `/_core/security/passkeys/{id}` | v33 | WebAuthn HTTP dan HTTPS localhost dengan autentikator virtual | 403 | 403 | Perlu skenario positif |
| POST | `/_core/updates/check` | v33 | Manifest lokal atau HTTPS | 503 | 503 | Perlu skenario positif |
| POST | `/_core/system/restart` | v33 | systemctl opsional, tidak dijalankan | 403 | 403 | Perlu skenario positif |
| POST | `/_core/system/shutdown` | v33 | systemctl opsional, tidak dijalankan | 403 | 403 | Perlu skenario positif |
