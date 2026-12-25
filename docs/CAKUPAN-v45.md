# Home Labs v45 · Cakupan 118 operasi

[Penamaan](PENAMAAN-API.md) dan [kontrak](KONTRAK-API.md) tetap menjadi acuan. Tidak ada jalur baru. TestInventory memeriksa penolakan tanpa sesi untuk 116 operasi privat. api41.py mengirim permintaan jaringan ke biner AMD64 dan ARM64 di QEMU user mode, memakai state baru, setup, login, cookie sah, logout terakhir dan pengecekan sesi sesudah logout. Setiap metode selain GET juga diuji dengan Origin lain dan harus ditolak 403.

## Cara membaca tabel

Kolom lingkup diwarisi dari audit sebelumnya dan menunjukkan tujuan operasi. Dua kolom terakhir hanya merekam status HTTP v45. Parameter yang tidak tersedia memakai ID absent, kecuali contoh Jellyfin dan SQLite. Mutasi selain autentikasi memakai objek kosong. Pengujian sengaja tanpa HOME terdaftar, profil, Docker dan izin operasi host. 400 atau 422 menunjukkan input ditolak, 403 pembatasan akses, 404 objek tidak ditemukan, 409 konflik keadaan, 503 prasyarat tidak tersedia. Status 200 untuk pembacaan atau formulir kosong tidak membuktikan perubahan persisten. Lihat [matriks](AUDIT-FITUR-v45.md) untuk operasi positif yang benar-benar diuji. Jalur lainnya masih perlu skenario positif, pengujian kesalahan dan pemeriksaan integrasi Vue secara terpisah.

## Perubahan v45

- GET dan PATCH `/_core/settings` menyediakan preferences.backupRetention pada respons. Kirim `{"backupRetention":14}` untuk mengubah nilai awal jadwal baru. Pilihan 3, 5, 7, 14 atau 30. Nilai lain ditolak 422.
- POST `/_core/backups/schedules` tanpa retention atau dengan angka 0 memakai preferensi. PATCH jadwal yang ada mempertahankan jumlah sebelumnya jika tidak diisi. Nilai per jadwal secara eksplisit tetap dapat memakai 1 hingga 365.
- GET `/_core/jobs/{id}` dan aliran peristiwa dapat membawa processedBytes dan totalBytes selama penyalinan atau verifikasi ZIP dengan ukuran diketahui. Hitungan dimulai lagi pada fase baru. Jangan menghitung persentase seluruh pekerjaan dari satu fase.
- GET `/_core/backups/activities` memperlihatkan pemulihan yang tertahan. GET `/_core/notifications` mengikuti preferensi peringatan pengguna. Identitas belum cocok menahan kontrol instalasi sampai pemeriksaan berhasil.
- POST `/_core/databases/{id}/keys` menerima type string, list atau set dengan name, value dan ttlSeconds. Tipe tanpa nilai tetap berarti string. Untuk list dan set masukkan satu nilai awal. Detail key dapat mengembalikan count. Nilai ttl -1 berarti tanpa kedaluwarsa. Kursor daftar yang salah ditolak 400.
- GET `/_core/databases/{id}/users` untuk Redis menampilkan akun dengan nama terkelola hl_ di luar pengelola. Isi targetId dengan nama key terkelola untuk memeriksa hak perintah GET dan SET melalui ACL DRYRUN. Respons items memuat userId, name dan rights bila ada target. Batas 100 akun. Kegagalan membaca izin menghasilkan 503. Tidak ada password atau hash dalam respons.
- GET `/_core/databases/{id}/keys` menerima pageSize 1–100 sebagai petunjuk COUNT untuk SCAN. Tetap gunakan nextCursor sampai 0 meskipun satu kelompok kosong.
- GET `/_core/updates` mengembalikan versi 45. Tidak ada rute baru.

## Perubahan v44

- GET `/_core/backups` menandai arsip pendukung dengan appRestore. Kelayakan diperiksa ulang ketika merencanakan dan menjalankan pemulihan.
- POST `/_core/backups/{id}/restore-plan` menerima `{"mode":"application","name":"sebelum_pulih"}`. POST `/_core/backups/{id}/restore` memerlukan nilai yang sama, planId sekali pakai, confirmName sesuai ID cadangan serta verifikasi ulang administrator. Hasil sukses menyatakan verified, applied dan stopped bernilai benar. Status 403 untuk verifikasi ulang, 409 untuk konflik, 422 untuk format yang tidak didukung.
- GET `/_core/databases/{id}/catalogs/{catalogId}?objects=1&offset=0&object=sample&schema=public&start=0` memeriksa objek pada halaman katalog yang ditunjuk. Offset metadata kelipatan 50 dan start data kelipatan 25 sampai 100000. Hasil memuat columns, rows, start dan more. Gunakan nama database sebagai schema untuk MySQL atau MariaDB dan kosongkan untuk MongoDB. Nama database harus berawalan hl_ dan profil tetap dibatasi daftar tujuan operator.
- GET `/_core/updates` pada v44 melaporkan versi 44. Semua jalur lama dipertahankan.

## Perubahan kontrak yang kompatibel

- GET `/_core/databases/{id}/catalogs/{catalogId}?objects=1&offset=0` membaca metadata untuk nama mandiri hl_. Offset kelipatan 50 sampai 100000. Tanpa parameter, respons lama dipertahankan.
- POST `/_core/backups` menerima header opsional `Prefer: respond-async`. Setelah validasi, respons 202 membawa jobId. Tanpa header, permintaan tetap sinkron. Gunakan GET jobs/{id} atau aliran events yang sudah ada dan POST cancel sebelum publikasi. Periksa failedCopies meskipun arsip lokal berhasil dibuat.
- Modul Vue menggunakan rute lama untuk pencarian koneksi, rincian objek, kontrol pekerjaan dan pembatalan. Uji positif mencakup siklus SQLite via Chromium, impor PostgreSQL via handler, kontrol Docker di VM serta pengaturan dan akun. Terminal memerlukan upgrade WebSocket tersendiri.

## Perubahan v42 pada rute yang sama

- GET `/_core/jobs/{id}` dan peristiwa job di `/_core/jobs/{id}/events` menyertakan events berisi text dan elapsed dalam detik untuk deploy baru. completed dan total menyatakan tahap yang selesai dan jumlah tahap, terpisah dari ukuran image. Hanya tampilkan pembatalan ketika state bernilai running dan cancelable aktif. Catatan lama mungkin tidak memiliki rincian tahap. Jika koneksi terputus, baca ulang jobId yang sama.
- Pemasangan melalui POST `/_core/deployments` memakai Idempotency-Key dengan nilai planId. Permintaan identik dalam sesi yang sama mengembalikan jobId semula. Perubahan isi dengan kunci lama ditolak.

- deployments/options mengembalikan batas pilihan yang diizinkan. deployments/validate dan deployments menerima limits opsional dengan cpuMax, ramMaxMiB dan revision dari GET resources. Saat membuat pekerjaan, kirim Idempotency-Key bernilai planId. Pengulangan permintaan identik dari sesi yang sama mengembalikan jobId terdahulu. Pemeriksaan ganda mencakup port yang direservasi selama pemasangan. Batas tidak diterapkan pada pendamping.
- Detail berkas SQLite menerima parameter table dan offset kelipatan 25. Hanya tabel biasa dari schema main. Pratinjau hanya baca, batas 32 kolom dan 256 karakter per nilai. BLOB ditandai tanpa mengirim isi.
- POST databases/{id}/exports untuk profil lokal memakai targetId nama hl_ atau string kosong untuk Redis. Respons mengembalikan exportId untuk jalur download. GET memeriksa sesi, profil, masa berlaku dan digest. Ekspor SQLite lama tetap memakai jobId.
- POST databases/{id}/imports menerima backupId arsip terdaftar dan name baru untuk meninjau tujuan. Kirim ulang dengan planId dan confirmName berisi ID cadangan. Server memerlukan profil asal dan HL_DB_RESTORE. Unggahan SQLite lama tetap memakai multipart.
- Penghapusan katalog MySQL, MariaDB dan MongoDB dibatasi pada database kosong yang dicatat saat dibuat oleh panel dan lolos pemeriksaan akses serta jadwal. Rencana berumur 90 detik, nama dan token harus cocok. Penghapusan database berisi data tetap diblokir untuk ketiganya.
- POST backups/{id}/restore-plan dan restore menerima mode opsional files atau preferences serta name untuk folder atau salinan. Wajib konfirmasi ID pada langkah akhir. Mode kosong tetap mengekstrak ZIP ke lokasi terpisah. Pemulihan preferensi mencocokkan revisi terbaru. Akun dan jadwal tidak berubah.
- POST updates/check membaca manifest lokal atau HTTPS yang dikonfigurasi operator. Tidak memasang pembaruan.

| Metode | Jalur | Sejak | Lingkup | AMD64 | ARM64 |
|---|---|---|---|---:|---:|
| POST | `/_core/setup` | ≤ v32 | Sesi dan akun lokal | 303 | 303 |
| POST | `/_core/login` | ≤ v32 | Sesi dan akun lokal | 204 | 204 |
| POST | `/_core/logout` | ≤ v32 | Sesi dan akun lokal | 303 | 303 |
| GET | `/_core/session` | ≤ v32 | Sesi dan akun lokal | 200 | 200 |
| GET | `/_core/me` | v33 | Nama tampilan dan username | 200 | 200 |
| PATCH | `/_core/me` | v33 | Nama tampilan dan username | 422 | 422 |
| GET | `/_core/system` | ≤ v32 | Linux | 200 | 200 |
| GET | `/_core/resources` | v33 | Kapasitas host dan cgroup dasar | 200 | 200 |
| GET | `/_core/events` | ≤ v32 | Snapshot dan metrik Linux | 200 | 200 |
| GET | `/_core/network` | ≤ v32 | Antarmuka lokal | 200 | 200 |
| GET | `/_core/notifications` | v33 | Aktivitas, status HOME dan pemeriksaan boot | 200 | 200 |
| GET | `/_core/apps` | ≤ v32 | 28 entri, 27 templat, digest per arsitektur dan resep operator | 200 | 200 |
| GET | `/_core/apps/{id}` | ≤ v32 | 28 entri, 27 templat, digest per arsitektur dan resep operator | 200 | 200 |
| GET | `/_core/deployments/options` | ≤ v32 | Rencana, port, layanan dan batas Docker | 200 | 200 |
| POST | `/_core/deployments/validate` | ≤ v32 | Rencana, port, layanan dan batas Docker | 422 | 422 |
| POST | `/_core/deployments` | ≤ v32 | Rencana, port, layanan dan batas Docker | 422 | 422 |
| GET | `/_core/deployments/history` | ≤ v32 | Rencana, port, layanan dan batas Docker | 200 | 200 |
| GET | `/_core/deployments/active` | ≤ v32 | Rencana, port, layanan dan batas Docker | 503 | 503 |
| GET | `/_core/installations` | v33 | Instalasi v33 dengan manifest | 200 | 200 |
| GET | `/_core/installations/{id}` | v33 | Instalasi v33 dengan manifest | 409 | 409 |
| PATCH | `/_core/installations/{id}/resources` | v33 | Pemeriksaan batas melalui Docker Engine | 409 | 409 |
| GET | `/_core/installations/{id}/removal-plan` | v33 | Instalasi v33 dengan manifest | 409 | 409 |
| DELETE | `/_core/installations/{id}` | v33 | Instalasi v33 dengan manifest | 409 | 409 |
| GET | `/_core/jobs/{id}` | ≤ v32 | Status lokal dan SSE, batal saat persiapan | 404 | 404 |
| GET | `/_core/jobs/{id}/events` | v33 | Status lokal dan SSE, batal saat persiapan | 404 | 404 |
| GET | `/_core/containers` | ≤ v32 | Docker Engine 27.5.1 pada VM Linux | 503 | 503 |
| GET | `/_core/containers/{id}` | ≤ v32 | Docker Engine 27.5.1 pada VM Linux | 503 | 503 |
| POST | `/_core/containers/{id}/start` | ≤ v32 | Docker Engine 27.5.1 pada VM Linux | 503 | 503 |
| POST | `/_core/containers/{id}/stop` | ≤ v32 | Docker Engine 27.5.1 pada VM Linux | 503 | 503 |
| POST | `/_core/containers/{id}/restart` | ≤ v32 | Docker Engine 27.5.1 pada VM Linux | 503 | 503 |
| GET | `/_core/containers/{id}/logs` | v33 | Docker Engine 27.5.1 pada VM Linux | 503 | 503 |
| GET | `/_core/containers/{id}/logs/stream` | v33 | Belum diuji pada Engine | 503 | 503 |
| GET | `/_core/containers/{id}/stats` | v33 | Docker Engine 27.5.1 pada VM Linux | 503 | 503 |
| GET | `/_core/containers/{id}/terminal/ws` | v33 | Belum diuji pada Engine | 503 | 503 |
| GET | `/_core/databases` | ≤ v32 | Profil eksternal atau SQLite | 200 | 200 |
| GET | `/_core/databases/{id}` | v33 | Profil eksternal atau SQLite | 404 | 404 |
| POST | `/_core/databases/discovery` | v33 | Profil eksternal atau SQLite | 200 | 200 |
| POST | `/_core/databases/connection-tests` | v33 | Profil eksternal atau SQLite | 403 | 403 |
| POST | `/_core/databases` | v33 | Profil eksternal atau SQLite | 403 | 403 |
| POST | `/_core/databases/{id}/profile` | v33 | Profil eksternal atau SQLite | 404 | 404 |
| PATCH | `/_core/databases/{id}/profile` | v33 | Profil eksternal atau SQLite | 404 | 404 |
| DELETE | `/_core/databases/{id}/profile` | v33 | Profil eksternal atau SQLite | 404 | 404 |
| GET | `/_core/databases/{id}/endpoints` | v33 | Profil eksternal atau SQLite | 404 | 404 |
| POST | `/_core/databases/{id}/connection-tests` | v33 | Profil eksternal atau SQLite | 404 | 404 |
| GET | `/_core/databases/{id}/catalogs` | v33 | PostgreSQL, sebagian MySQL, MariaDB dan MongoDB | 404 | 404 |
| POST | `/_core/databases/{id}/catalogs/validate` | v33 | PostgreSQL, sebagian MySQL, MariaDB dan MongoDB | 404 | 404 |
| POST | `/_core/databases/{id}/catalogs` | v33 | PostgreSQL, sebagian MySQL, MariaDB dan MongoDB | 404 | 404 |
| GET | `/_core/databases/{id}/catalogs/{catalogId}` | v33 | PostgreSQL, sebagian MySQL, MariaDB dan MongoDB | 404 | 404 |
| GET | `/_core/databases/{id}/catalogs/{catalogId}/removal-plan` | v33 | Konfirmasi, proteksi dan dependensi sesuai mesin | 404 | 404 |
| DELETE | `/_core/databases/{id}/catalogs/{catalogId}` | v33 | Konfirmasi, proteksi dan dependensi sesuai mesin | 404 | 404 |
| GET | `/_core/databases/{id}/users` | v33 | PostgreSQL, MongoDB dan SQL lokal terbatas. Lihat MULAI.md | 404 | 404 |
| POST | `/_core/databases/{id}/users` | v33 | PostgreSQL, MongoDB dan SQL lokal terbatas. Lihat MULAI.md | 404 | 404 |
| POST | `/_core/databases/{id}/users/{userId}/grants` | v33 | PostgreSQL, MongoDB dan SQL lokal terbatas. Lihat MULAI.md | 404 | 404 |
| PATCH | `/_core/databases/{id}/users/{userId}/grants/{grantId}` | v33 | PostgreSQL, MongoDB dan SQL lokal terbatas. Lihat MULAI.md | 404 | 404 |
| DELETE | `/_core/databases/{id}/users/{userId}/grants/{grantId}` | v33 | PostgreSQL, MongoDB dan SQL lokal terbatas. Lihat MULAI.md | 404 | 404 |
| POST | `/_core/databases/{id}/users/{userId}/password-reset` | v33 | PostgreSQL, MongoDB dan SQL lokal terbatas. Lihat MULAI.md | 404 | 404 |
| GET | `/_core/databases/{id}/files` | ≤ v32 | SQLite saja | 503 | 503 |
| POST | `/_core/databases/{id}/files` | ≤ v32 | SQLite saja | 503 | 503 |
| GET | `/_core/databases/{id}/files/{fileId}` | ≤ v32 | SQLite saja | 503 | 503 |
| GET | `/_core/databases/{id}/files/{fileId}/removal-plan` | v33 | SQLite saja | 503 | 503 |
| DELETE | `/_core/databases/{id}/files/{fileId}` | v33 | SQLite saja | 503 | 503 |
| GET | `/_core/databases/{id}/keys` | v33 | Redis, namespace hl_ | 404 | 404 |
| POST | `/_core/databases/{id}/keys` | v33 | Redis, namespace hl_ | 404 | 404 |
| GET | `/_core/databases/{id}/keys/{keyId}` | v33 | Redis, namespace hl_ | 404 | 404 |
| GET | `/_core/databases/{id}/keys/{keyId}/removal-plan` | v33 | Redis, namespace hl_ | 404 | 404 |
| DELETE | `/_core/databases/{id}/keys/{keyId}` | v33 | Redis, namespace hl_ | 404 | 404 |
| POST | `/_core/databases/{id}/imports` | v33 | Unggah SQLite atau impor arsip terdaftar ke profil asal | 409 | 409 |
| POST | `/_core/databases/{id}/exports` | v33 | Ekspor privat SQLite dan lima mesin lokal | 409 | 409 |
| GET | `/_core/databases/{id}/exports/{exportId}/download` | v33 | Ekspor privat SQLite dan lima mesin lokal | 409 | 409 |
| GET | `/_core/files` | ≤ v32 | HOME/Files hanya baca | 403 | 403 |
| GET | `/_core/files/preview` | ≤ v32 | HOME/Files hanya baca | 403 | 403 |
| GET | `/_core/files/download` | ≤ v32 | HOME/Files hanya baca | 403 | 403 |
| GET | `/_core/terminal/ws` | ≤ v32 | WebSocket dan Bash diuji, sudo terpisah belum diuji | 403 | 403 |
| GET | `/_core/storage` | ≤ v32 | Kapasitas dan status volume terdaftar, inventaris lsblk | 200 | 200 |
| GET | `/_core/storage/drives` | v33 | Kapasitas dan status volume terdaftar, inventaris lsblk | 503 | 503 |
| GET | `/_core/storage/volumes` | v33 | Kapasitas dan status volume terdaftar, inventaris lsblk | 200 | 200 |
| GET | `/_core/backups` | ≤ v32 | SQLite dan arsip ZIP | 503 | 503 |
| POST | `/_core/backups` | ≤ v32 | SQLite dan arsip ZIP | 503 | 503 |
| GET | `/_core/backups/{id}` | ≤ v32 | SQLite dan arsip ZIP | 503 | 503 |
| POST | `/_core/backups/{id}/restore` | ≤ v32 | Ekstraksi, Files, preferensi atau impor database | 503 | 503 |
| GET | `/_core/backups/schedules` | ≤ v32 | SQLite dan arsip ZIP | 200 | 200 |
| GET | `/_core/backups/sources` | v33 | SQLite dan arsip ZIP | 503 | 503 |
| POST | `/_core/backups/validate` | ≤ v32 | SQLite dan arsip ZIP | 503 | 503 |
| PATCH | `/_core/backups/{id}` | v33 | SQLite dan arsip ZIP | 503 | 503 |
| POST | `/_core/backups/{id}/verify` | ≤ v32 | SQLite dan arsip ZIP | 503 | 503 |
| POST | `/_core/backups/{id}/restore-plan` | ≤ v32 | Ekstraksi, Files, preferensi atau impor database | 503 | 503 |
| GET | `/_core/backups/{id}/removal-plan` | v33 | SQLite dan arsip ZIP | 503 | 503 |
| DELETE | `/_core/backups/{id}` | v33 | SQLite dan arsip ZIP | 503 | 503 |
| POST | `/_core/backups/schedules` | ≤ v32 | SQLite dan arsip ZIP | 400 | 400 |
| PATCH | `/_core/backups/schedules/{id}` | ≤ v32 | SQLite dan arsip ZIP | 400 | 400 |
| POST | `/_core/backups/schedules/{id}/run` | ≤ v32 | SQLite dan arsip ZIP | 404 | 404 |
| DELETE | `/_core/backups/schedules/{id}` | ≤ v32 | SQLite dan arsip ZIP | 404 | 404 |
| GET | `/_core/backups/targets` | v33 | HOME, volume tambahan dan NAS terpasang | 200 | 200 |
| POST | `/_core/backups/targets` | v33 | HOME, volume tambahan dan NAS terpasang | 422 | 422 |
| PATCH | `/_core/backups/targets/{id}` | v33 | HOME, volume tambahan dan NAS terpasang | 422 | 422 |
| POST | `/_core/backups/targets/{id}/test` | v33 | HOME, volume tambahan dan NAS terpasang | 503 | 503 |
| DELETE | `/_core/backups/targets/{id}` | v33 | HOME, volume tambahan dan NAS terpasang | 404 | 404 |
| GET | `/_core/backups/activities` | v33 | SQLite dan arsip ZIP | 200 | 200 |
| POST | `/_core/jobs/{id}/cancel` | v33 | Status lokal dan SSE, batal saat persiapan | 409 | 409 |
| GET | `/_core/settings` | ≤ v32 | Profil, tema, suhu, notifikasi, batas sesi, waktu, identitas dan jaringan | 200 | 200 |
| PATCH | `/_core/settings` | ≤ v32 | Profil, tema, suhu, notifikasi, batas sesi, waktu, identitas dan jaringan | 200 | 200 |
| GET | `/_core/settings/network` | v33 | Profil, tema, suhu, notifikasi, batas sesi, waktu, identitas dan jaringan | 200 | 200 |
| GET | `/_core/security/sessions` | ≤ v32 | Akun panel lokal | 200 | 200 |
| DELETE | `/_core/security/sessions/{id}` | ≤ v32 | Akun panel lokal | 404 | 404 |
| GET | `/_core/security/passkeys` | v33 | WebAuthn HTTP dan HTTPS localhost dengan autentikator virtual | 200 | 200 |
| GET | `/_core/security/2fa` | ≤ v32 | Akun panel lokal | 200 | 200 |
| GET | `/_core/updates` | v33 | Manifest lokal dan status image katalog | 200 | 200 |
| POST | `/_core/security/reauthenticate` | v33 | Akun panel lokal | 403 | 403 |
| PATCH | `/_core/security/password` | ≤ v32 | Akun panel lokal | 403 | 403 |
| POST | `/_core/security/2fa/enrollments` | ≤ v32 | Akun panel lokal | 403 | 403 |
| POST | `/_core/security/2fa/enrollments/{id}/verify` | ≤ v32 | Akun panel lokal | 403 | 403 |
| DELETE | `/_core/security/2fa` | ≤ v32 | Akun panel lokal | 403 | 403 |
| POST | `/_core/security/passkeys/registrations` | v33 | WebAuthn HTTP dan HTTPS localhost dengan autentikator virtual | 403 | 403 |
| POST | `/_core/security/passkeys/registrations/{id}/verify` | v33 | WebAuthn HTTP dan HTTPS localhost dengan autentikator virtual | 403 | 403 |
| DELETE | `/_core/security/passkeys/{id}` | v33 | WebAuthn HTTP dan HTTPS localhost dengan autentikator virtual | 403 | 403 |
| POST | `/_core/updates/check` | v33 | Manifest lokal atau HTTPS | 503 | 503 |
| POST | `/_core/system/restart` | v33 | systemctl opsional, tidak dijalankan | 403 | 403 |
| POST | `/_core/system/shutdown` | v33 | systemctl opsional, tidak dijalankan | 403 | 403 |
