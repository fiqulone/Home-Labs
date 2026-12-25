# Home Labs v40 · Cakupan API

TestInventory membaca 118 pasangan metode dan jalur langsung dari PENAMAAN-API.md dan memeriksa mux aplikasi. Pengujian juga memeriksa respons 401 untuk 116 rute privat tanpa sesi. Semua rute terdaftar. Kolom lingkup menjelaskan kemampuan terkait dan batas pengujian. Keberadaan handler tidak menjamin seluruh perilaku produksi. Angka 68 menunjukkan penambahan rute sejak v32.

Lihat [hasil uji](UJI-v40.md) dan [panduan](../MULAI.md) untuk aktivasi per modul. Akun OS, otorisasi panel, alamat mesin database dan volume harus disediakan oleh operator. ZIP dapat diekstrak ke folder baru. Impor ke profil database lokal memerlukan HL_DB_RESTORE=1 dan konfirmasi tujuan baru. Nama parameter fileId dipetakan ke berkas sumber sqlite.

| Metode | Jalur | Pertama tersedia | Lingkup |
|---|---|---|---|
| POST | `/_core/setup` | ≤ v32 | Sesi dan akun lokal |
| POST | `/_core/login` | ≤ v32 | Sesi dan akun lokal |
| POST | `/_core/logout` | ≤ v32 | Sesi dan akun lokal |
| GET | `/_core/session` | ≤ v32 | Sesi dan akun lokal |
| GET | `/_core/me` | v33 | Nama tampilan dan username |
| PATCH | `/_core/me` | v33 | Nama tampilan dan username |
| GET | `/_core/system` | ≤ v32 | Linux |
| GET | `/_core/resources` | v33 | Kapasitas host dan cgroup dasar |
| GET | `/_core/events` | ≤ v32 | Snapshot dan metrik Linux |
| GET | `/_core/network` | ≤ v32 | Antarmuka lokal |
| GET | `/_core/notifications` | v33 | Aktivitas, status HOME dan pemeriksaan boot |
| GET | `/_core/apps` | ≤ v32 | 28 entri, 27 templat, digest per arsitektur dan resep operator |
| GET | `/_core/apps/{id}` | ≤ v32 | 28 entri, 27 templat, digest per arsitektur dan resep operator |
| GET | `/_core/deployments/options` | ≤ v32 | Compose v2.36.2, validasi 27 resep dan deploy Custom dari registry lokal |
| POST | `/_core/deployments/validate` | ≤ v32 | Compose v2.36.2, validasi 27 resep dan deploy Custom dari registry lokal |
| POST | `/_core/deployments` | ≤ v32 | Compose v2.36.2, validasi 27 resep dan deploy Custom dari registry lokal |
| GET | `/_core/deployments/history` | ≤ v32 | Compose v2.36.2, validasi 27 resep dan deploy Custom dari registry lokal |
| GET | `/_core/deployments/active` | ≤ v32 | Compose v2.36.2, validasi 27 resep dan deploy Custom dari registry lokal |
| GET | `/_core/installations` | v33 | Instalasi v33 dengan manifest |
| GET | `/_core/installations/{id}` | v33 | Instalasi v33 dengan manifest |
| PATCH | `/_core/installations/{id}/resources` | v33 | Instalasi v33 dengan manifest |
| GET | `/_core/installations/{id}/removal-plan` | v33 | Instalasi v33 dengan manifest |
| DELETE | `/_core/installations/{id}` | v33 | Instalasi v33 dengan manifest |
| GET | `/_core/jobs/{id}` | ≤ v32 | Status lokal dan SSE, batal saat persiapan |
| GET | `/_core/jobs/{id}/events` | v33 | Status lokal dan SSE, batal saat persiapan |
| GET | `/_core/containers` | ≤ v32 | Docker Engine 27.5.1 pada VM Linux |
| GET | `/_core/containers/{id}` | ≤ v32 | Docker Engine 27.5.1 pada VM Linux |
| POST | `/_core/containers/{id}/start` | ≤ v32 | Docker Engine 27.5.1 pada VM Linux |
| POST | `/_core/containers/{id}/stop` | ≤ v32 | Docker Engine 27.5.1 pada VM Linux |
| POST | `/_core/containers/{id}/restart` | ≤ v32 | Docker Engine 27.5.1 pada VM Linux |
| GET | `/_core/containers/{id}/logs` | v33 | Docker Engine 27.5.1 pada VM Linux |
| GET | `/_core/containers/{id}/logs/stream` | v33 | Belum diuji pada Engine |
| GET | `/_core/containers/{id}/stats` | v33 | Docker Engine 27.5.1 pada VM Linux |
| GET | `/_core/containers/{id}/terminal/ws` | v33 | Belum diuji pada Engine |
| GET | `/_core/databases` | ≤ v32 | Profil eksternal atau SQLite |
| GET | `/_core/databases/{id}` | v33 | Profil eksternal atau SQLite |
| POST | `/_core/databases/discovery` | v33 | Profil eksternal atau SQLite |
| POST | `/_core/databases/connection-tests` | v33 | Profil eksternal atau SQLite |
| POST | `/_core/databases` | v33 | Profil eksternal atau SQLite |
| POST | `/_core/databases/{id}/profile` | v33 | Profil eksternal atau SQLite |
| PATCH | `/_core/databases/{id}/profile` | v33 | Profil eksternal atau SQLite |
| DELETE | `/_core/databases/{id}/profile` | v33 | Profil eksternal atau SQLite |
| GET | `/_core/databases/{id}/endpoints` | v33 | Profil eksternal atau SQLite |
| POST | `/_core/databases/{id}/connection-tests` | v33 | Profil eksternal atau SQLite |
| GET | `/_core/databases/{id}/catalogs` | v33 | PostgreSQL, sebagian MySQL, MariaDB dan MongoDB |
| POST | `/_core/databases/{id}/catalogs/validate` | v33 | PostgreSQL, sebagian MySQL, MariaDB dan MongoDB |
| POST | `/_core/databases/{id}/catalogs` | v33 | PostgreSQL, sebagian MySQL, MariaDB dan MongoDB |
| GET | `/_core/databases/{id}/catalogs/{catalogId}` | v33 | PostgreSQL, sebagian MySQL, MariaDB dan MongoDB |
| GET | `/_core/databases/{id}/catalogs/{catalogId}/removal-plan` | v33 | PostgreSQL, sebagian MySQL, MariaDB dan MongoDB |
| DELETE | `/_core/databases/{id}/catalogs/{catalogId}` | v33 | PostgreSQL, sebagian MySQL, MariaDB dan MongoDB |
| GET | `/_core/databases/{id}/users` | v33 | PostgreSQL, MongoDB dan SQL lokal terbatas. Lihat MULAI.md |
| POST | `/_core/databases/{id}/users` | v33 | PostgreSQL, MongoDB dan SQL lokal terbatas. Lihat MULAI.md |
| POST | `/_core/databases/{id}/users/{userId}/grants` | v33 | PostgreSQL, MongoDB dan SQL lokal terbatas. Lihat MULAI.md |
| PATCH | `/_core/databases/{id}/users/{userId}/grants/{grantId}` | v33 | PostgreSQL, MongoDB dan SQL lokal terbatas. Lihat MULAI.md |
| DELETE | `/_core/databases/{id}/users/{userId}/grants/{grantId}` | v33 | PostgreSQL, MongoDB dan SQL lokal terbatas. Lihat MULAI.md |
| POST | `/_core/databases/{id}/users/{userId}/password-reset` | v33 | PostgreSQL, MongoDB dan SQL lokal terbatas. Lihat MULAI.md |
| GET | `/_core/databases/{id}/files` | ≤ v32 | SQLite saja |
| POST | `/_core/databases/{id}/files` | ≤ v32 | SQLite saja |
| GET | `/_core/databases/{id}/files/{fileId}` | ≤ v32 | SQLite saja |
| GET | `/_core/databases/{id}/files/{fileId}/removal-plan` | v33 | SQLite saja |
| DELETE | `/_core/databases/{id}/files/{fileId}` | v33 | SQLite saja |
| GET | `/_core/databases/{id}/keys` | v33 | Redis, namespace hl_ |
| POST | `/_core/databases/{id}/keys` | v33 | Redis, namespace hl_ |
| GET | `/_core/databases/{id}/keys/{keyId}` | v33 | Redis, namespace hl_ |
| GET | `/_core/databases/{id}/keys/{keyId}/removal-plan` | v33 | Redis, namespace hl_ |
| DELETE | `/_core/databases/{id}/keys/{keyId}` | v33 | Redis, namespace hl_ |
| POST | `/_core/databases/{id}/imports` | v33 | SQLite saja |
| POST | `/_core/databases/{id}/exports` | v33 | SQLite saja |
| GET | `/_core/databases/{id}/exports/{exportId}/download` | v33 | SQLite saja |
| GET | `/_core/files` | ≤ v32 | HOME/Files hanya baca |
| GET | `/_core/files/preview` | ≤ v32 | HOME/Files hanya baca |
| GET | `/_core/files/download` | ≤ v32 | HOME/Files hanya baca |
| GET | `/_core/terminal/ws` | ≤ v32 | WebSocket dan Bash diuji, sudo terpisah belum diuji |
| GET | `/_core/storage` | ≤ v32 | Kapasitas dan status volume terdaftar, inventaris lsblk |
| GET | `/_core/storage/drives` | v33 | Kapasitas dan status volume terdaftar, inventaris lsblk |
| GET | `/_core/storage/volumes` | v33 | Kapasitas dan status volume terdaftar, inventaris lsblk |
| GET | `/_core/backups` | ≤ v32 | SQLite dan arsip ZIP |
| POST | `/_core/backups` | ≤ v32 | SQLite dan arsip ZIP |
| GET | `/_core/backups/{id}` | ≤ v32 | SQLite dan arsip ZIP |
| POST | `/_core/backups/{id}/restore` | ≤ v32 | SQLite dan arsip ZIP |
| GET | `/_core/backups/schedules` | ≤ v32 | SQLite dan arsip ZIP |
| GET | `/_core/backups/sources` | v33 | SQLite dan arsip ZIP |
| POST | `/_core/backups/validate` | ≤ v32 | SQLite dan arsip ZIP |
| PATCH | `/_core/backups/{id}` | v33 | SQLite dan arsip ZIP |
| POST | `/_core/backups/{id}/verify` | ≤ v32 | SQLite dan arsip ZIP |
| POST | `/_core/backups/{id}/restore-plan` | ≤ v32 | SQLite dan arsip ZIP |
| GET | `/_core/backups/{id}/removal-plan` | v33 | SQLite dan arsip ZIP |
| DELETE | `/_core/backups/{id}` | v33 | SQLite dan arsip ZIP |
| POST | `/_core/backups/schedules` | ≤ v32 | SQLite dan arsip ZIP |
| PATCH | `/_core/backups/schedules/{id}` | ≤ v32 | SQLite dan arsip ZIP |
| POST | `/_core/backups/schedules/{id}/run` | ≤ v32 | SQLite dan arsip ZIP |
| DELETE | `/_core/backups/schedules/{id}` | ≤ v32 | SQLite dan arsip ZIP |
| GET | `/_core/backups/targets` | v33 | HOME, volume tambahan dan NAS terpasang |
| POST | `/_core/backups/targets` | v33 | HOME, volume tambahan dan NAS terpasang |
| PATCH | `/_core/backups/targets/{id}` | v33 | HOME, volume tambahan dan NAS terpasang |
| POST | `/_core/backups/targets/{id}/test` | v33 | HOME, volume tambahan dan NAS terpasang |
| DELETE | `/_core/backups/targets/{id}` | v33 | HOME, volume tambahan dan NAS terpasang |
| GET | `/_core/backups/activities` | v33 | SQLite dan arsip ZIP |
| POST | `/_core/jobs/{id}/cancel` | v33 | Status lokal dan SSE, batal saat persiapan |
| GET | `/_core/settings` | ≤ v32 | Profil, tema, suhu, notifikasi, batas sesi, waktu, identitas dan jaringan |
| PATCH | `/_core/settings` | ≤ v32 | Profil, tema, suhu, notifikasi, batas sesi, waktu, identitas dan jaringan |
| GET | `/_core/settings/network` | v33 | Profil, tema, suhu, notifikasi, batas sesi, waktu, identitas dan jaringan |
| GET | `/_core/security/sessions` | ≤ v32 | Akun panel lokal |
| DELETE | `/_core/security/sessions/{id}` | ≤ v32 | Akun panel lokal |
| GET | `/_core/security/passkeys` | v33 | WebAuthn HTTP dan HTTPS localhost dengan autentikator virtual |
| GET | `/_core/security/2fa` | ≤ v32 | Akun panel lokal |
| GET | `/_core/updates` | v33 | Manifest lokal dan status image katalog |
| POST | `/_core/security/reauthenticate` | v33 | Akun panel lokal |
| PATCH | `/_core/security/password` | ≤ v32 | Akun panel lokal |
| POST | `/_core/security/2fa/enrollments` | ≤ v32 | Akun panel lokal |
| POST | `/_core/security/2fa/enrollments/{id}/verify` | ≤ v32 | Akun panel lokal |
| DELETE | `/_core/security/2fa` | ≤ v32 | Akun panel lokal |
| POST | `/_core/security/passkeys/registrations` | v33 | WebAuthn HTTP dan HTTPS localhost dengan autentikator virtual |
| POST | `/_core/security/passkeys/registrations/{id}/verify` | v33 | WebAuthn HTTP dan HTTPS localhost dengan autentikator virtual |
| DELETE | `/_core/security/passkeys/{id}` | v33 | WebAuthn HTTP dan HTTPS localhost dengan autentikator virtual |
| POST | `/_core/updates/check` | v33 | Manifest lokal |
| POST | `/_core/system/restart` | v33 | systemctl opsional, tidak dijalankan |
| POST | `/_core/system/shutdown` | v33 | systemctl opsional, tidak dijalankan |
