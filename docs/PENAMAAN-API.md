# Home Labs · Standar penamaan API

**Keputusan v22 · 19 Desember 2026 · Opsi B**

Semua layanan backend Home Labs wajib memakai awalan **`/_core/`**. Gunakan pasangan metode dan jalur dalam daftar ini untuk router Go, klien Vue/TypeScript, SSE, WebSocket, pengujian dan dokumentasi. Versi paket proyek tidak masuk ke URL.

| Kebutuhan | Nama yang digunakan |
|---|---|
| Membuka halaman Login | `GET /login` |
| Mengirim formulir Login | `POST /_core/login` |
| Memeriksa sesi pengguna | `GET /_core/session` |
| Membuka daftar Container di browser | `GET /containers` |
| Mengambil data Container | `GET /_core/containers` |
| Membuka aliran Dashboard | `GET /_core/events` melalui SSE |
| Membuka koneksi Terminal | `GET /_core/terminal/ws` dengan upgrade WebSocket |

**Cakupan keputusan.** Awalan dan nama dasar Opsi B dikunci. Daftar di bawah menetapkan ejaan yang harus dipakai bila suatu fitur dibangun. Rute yang dicadangkan untuk fitur mendatang tidak otomatis aktif. Paket v30 berisi simulasi HTML. Contoh URL halaman hanya menjelaskan batas antara frontend dan backend.

## 1. Aturan wajib

1. Gunakan satu origin untuk UI dan backend. Tulis URL relatif terhadap akar situs. Hindari domain atau port tetap di kode klien. Contoh nilai dasar klien adalah `const CORE_BASE = '/_core'`. Tambahkan awalan tepat sekali.
2. Gunakan huruf kecil bahasa Inggris pada segmen tetap. Pisahkan beberapa kata dengan tanda hubung, misalnya `removal-plan`. Garis bawah awal pada `_core` wajib dipertahankan. Jangan tambahkan garis miring di akhir endpoint.
3. Pakai bentuk jamak untuk koleksi, misalnya `containers`, `databases` dan `backups`. Gunakan nama tunggal untuk layanan atau keadaan tunggal seperti `system`, `storage`, `session` dan `terminal`. Ikuti ejaan resmi `settings` dan `files`.
4. Gunakan `GET` untuk membaca, `POST` untuk membuat atau menjalankan aksi, `PATCH` untuk memperbarui sebagian, dan `DELETE` untuk menghapus atau mencabut. Jangan memakai segmen generik `get`, `post`, `set` atau `delete`. Aksi khusus seperti `restart` memakai `POST` pada objek terkait.
5. Tulis parameter jalur sebagai `{id}` dalam kontrak. Saat memanggil API, ganti dengan ID stabil milik objek induk. Contoh untuk container dengan ID contoh `ctr-42` adalah `POST /_core/containers/ctr-42/restart`. Jangan kirim kurung kurawal secara literal.
6. Gunakan parameter kueri untuk filter, halaman dan pilihan tampilan. Pertahankan nama `camelCase` seperti `pageSize`, `installationId` dan `ramMaxMiB`. Pertahankan kapitalisasi nilai asli, termasuk nama folder `HOME`. Jangan taruh kata sandi, token atau rahasia di URL.
7. Jangan menambah nomor versi, variasi awalan, atau alias untuk nama lama. Semua contoh API pada dokumen proyek sebelum v22 mengikuti awalan baru. Perubahan yang memutus kompatibilitas harus dibahas dan disetujui sebelum nama diganti.

## 2. Daftar endpoint resmi

Setiap baris adalah satu pasangan metode dan jalur. Gunakan REST untuk operasi biasa. Baris bertanda SSE atau WebSocket memakai transport tersebut. Tanda kurung kurawal selalu menunjukkan parameter.

### Autentikasi dan profil

| Metode | Jalur | Fungsi |
|---|---|---|
| POST | `/_core/setup` | Membuat admin pertama sekali melalui jalur lokal tepercaya |
| POST | `/_core/login` | Memulai atau menyelesaikan autentikasi sesuai faktor yang aktif |
| POST | `/_core/logout` | Mencabut sesi saat ini |
| GET | `/_core/session` | Memeriksa sesi saat ini |
| GET | `/_core/me` | Membaca profil pengguna aktif |
| PATCH | `/_core/me` | Memperbarui bidang profil yang diizinkan |

`/welcome` dan `/setup` merupakan halaman awal lokal. Tidak ada endpoint registrasi publik atau reset setup. Setelah pembuatan admin berhasil, server mengunci setup secara persisten dan mengirim `303` ke `/login` tanpa membuat sesi. Setelah terkunci atau melalui jalur publik, halaman awal dan API setup mengembalikan `404`. Bila status instalasi meragukan, ikuti prosedur pemulihan lokal dalam `docs/AUTENTIKASI.md`.

### Dashboard dan monitoring

| Metode | Jalur | Fungsi |
|---|---|---|
| GET | `/_core/system` | Informasi sistem server |
| GET | `/_core/resources` | Kapasitas total dan kapasitas yang dapat dialokasikan |
| GET | `/_core/events` | SSE bersama untuk snapshot, metrik, volume dan aktivitas |
| GET | `/_core/network` | Antarmuka dan status jaringan |
| GET | `/_core/notifications` | Daftar notifikasi |

Dashboard memakai satu aliran SSE bersama. Hindari membuat koneksi terpisah untuk setiap kartu. Untuk penyuntingan batas resource, gunakan `GET /_core/resources?installationId=inst-42`.

### Aplikasi, deploy dan instalasi

| Metode | Jalur | Fungsi |
|---|---|---|
| GET | `/_core/apps` | Katalog aplikasi |
| GET | `/_core/apps/{id}` | Detail entri katalog |
| GET | `/_core/deployments/options` | [Pilihan Custom Install v2](CUSTOM-INSTALL.md) sesuai izin pemasang |
| POST | `/_core/deployments/validate` | Memeriksa konfigurasi katalog, custom atau Compose |
| POST | `/_core/deployments` | Memulai deploy yang telah divalidasi |
| GET | `/_core/deployments/history` | Riwayat hasil pemasangan |
| GET | `/_core/deployments/active` | Proyek dengan container aktif |
| GET | `/_core/installations` | Daftar instalasi terkelola |
| GET | `/_core/installations/{id}` | Detail satu instalasi |
| PATCH | `/_core/installations/{id}/resources` | Memperbarui batas CPU dan RAM |
| POST | `/_core/installations/{id}/update` | Memperbarui aplikasi lokal terpasang dan mengembalikan ID pekerjaan |
| GET | `/_core/installations/{id}/removal-plan` | Meninjau dampak penghapusan |
| DELETE | `/_core/installations/{id}` | Menghapus instalasi setelah verifikasi rencana dan konfirmasi |
| GET | `/_core/jobs/{id}` | Progres atau hasil pekerjaan |
| GET | `/_core/jobs/{id}/events` | SSE progres pekerjaan tertentu |

Satu entri katalog dapat memiliki beberapa instalasi. Satu instalasi dapat mencakup beberapa container. ID katalog, instalasi, pekerjaan dan container tidak dapat dipertukarkan.

Contoh riwayat berhasil pada halaman pertama adalah `GET /_core/deployments/history?result=success&page=1&pageSize=10`. Gunakan `all`, `success` atau `failed` untuk `result`. Filter Aktif memakai jalur `/_core/deployments/active` tersendiri.

### Container

| Metode | Jalur | Fungsi |
|---|---|---|
| GET | `/_core/containers` | Daftar container |
| GET | `/_core/containers/{id}` | Ringkasan satu container |
| POST | `/_core/containers/{id}/start` | Menjalankan container |
| POST | `/_core/containers/{id}/stop` | Menghentikan container |
| POST | `/_core/containers/{id}/restart` | Memulai ulang container |
| GET | `/_core/containers/{id}/logs` | Membaca kumpulan log |
| GET | `/_core/containers/{id}/logs/stream` | SSE log langsung |
| GET | `/_core/containers/{id}/stats` | Membaca statistik penggunaan |
| GET | `/_core/containers/{id}/terminal/ws` | WebSocket terminal container yang dipilih |

### Database

| Metode | Jalur | Fungsi |
|---|---|---|
| GET | `/_core/databases` | Daftar sumber database |
| GET | `/_core/databases/{id}` | Detail sumber database |

#### 33 endpoint tambahan · dikunci 19 Desember 2026

Dua GET di atas dan 33 pasangan metode serta jalur di bawah telah disetujui pemilik. Total 35 endpoint Database. Persetujuan mencakup nama, metode, cakupan dan fungsi. Implementasi backend belum tersedia. Bagian 4 berlaku untuk perubahan berikutnya. Tidak ada perubahan rute lama. Segmen tetap `discovery`, `connection-tests` dan `validate` didahulukan atas parameter. Lihat [kontrak Database](KONTRAK-API.md#database-v26) untuk persyaratan akses, isi dan galat.

| Metode | Jalur | Tujuan | Izin | Masukan → hasil |
|---|---|---|---|---|
| POST | `/_core/databases/discovery` | Baca ulang registri lokal | kelola | installationId opsional → daftar sumber terdeteksi |
| POST | `/_core/databases/connection-tests` | Uji calon profil sebelum disimpan | kelola | engine, installationId atau host dan port eksternal, manager → hasil uji |
| POST | `/_core/databases` | Hubungkan server eksternal | kelola | name, engine, host, port, manager → sumber baru |
| POST | `/_core/databases/{id}/profile` | Hubungkan mesin yang terdeteksi | kelola | manager, endpointId → profil terverifikasi |
| PATCH | `/_core/databases/{id}/profile` | Ubah profil setelah tes sukses | kelola | bidang profil yang berubah → profil tersamarkan |
| DELETE | `/_core/databases/{id}/profile` | Putuskan profil tanpa menghapus data | kelola | tanpa isi → 204 |
| GET | `/_core/databases/{id}/endpoints` | Baca alamat layanan yang sudah tersedia | baca | tanpa isi → endpointId, kind, host, port, available |
| POST | `/_core/databases/{id}/connection-tests` | Uji pengelola atau akun aplikasi | uji | endpointId, accountType, targetId dan userId jika akun aplikasi, password bila diperlukan → hasil uji |
| GET | `/_core/databases/{id}/catalogs` | Daftar database logis | baca | page, pageSize → daftar, pemilik, ukuran, jumlah pengguna dan proteksi |
| POST | `/_core/databases/{id}/catalogs/validate` | Tinjau pembuatan tanpa perubahan | buat | rancangan tanpa password → planId, expiresAt, grants, warnings |
| POST | `/_core/databases/{id}/catalogs` | Buat database dan jalankan pilihan akun | buat | planId dan password untuk akun baru → hasil pembuatan |
| GET | `/_core/databases/{id}/catalogs/{catalogId}` | Detail database logis | baca | tanpa isi → nama, ukuran, pemilik, atribut mesin, proteksi |
| GET | `/_core/databases/{id}/catalogs/{catalogId}/removal-plan` | Periksa dampak dan dependensi | hapus | tanpa isi → dampak, blocked, confirmationToken |
| DELETE | `/_core/databases/{id}/catalogs/{catalogId}` | Hapus database logis terpilih | hapus | konfirmasi melalui header → 204 |
| GET | `/_core/databases/{id}/users` | Daftar akun, role atau ACL | baca | targetId opsional → akun dan cakupan tanpa rahasia |
| POST | `/_core/databases/{id}/users` | Buat akun untuk target yang sudah ada | akun | username, password, scope, targetId, rights → userId dan grantId |
| POST | `/_core/databases/{id}/users/{userId}/grants` | Beri akses kepada akun tersedia | akun | targetId, rights → grantId |
| PATCH | `/_core/databases/{id}/users/{userId}/grants/{grantId}` | Ubah izin pada target semula | akun | rights → izin efektif |
| DELETE | `/_core/databases/{id}/users/{userId}/grants/{grantId}` | Cabut hak terpilih | akun | konfirmasi nama akun → 204 |
| POST | `/_core/databases/{id}/users/{userId}/password-reset` | Ganti password akun mesin | akun | newPassword, confirmName → 204 |
| GET | `/_core/databases/{id}/files` | Daftar SQLite | baca | tanpa isi → fileId, nama, ukuran, pemilik, protected |
| POST | `/_core/databases/{id}/files` | Buat SQLite mandiri | buat | name → fileId, lokasi terkelola |
| GET | `/_core/databases/{id}/files/{fileId}` | Baca metadata dan tabel SQLite | baca | tanpa isi → nama, tabel, pemilik, proteksi |
| GET | `/_core/databases/{id}/files/{fileId}/removal-plan` | Periksa perlindungan berkas | hapus | tanpa isi → dampak, blocked, confirmationToken |
| DELETE | `/_core/databases/{id}/files/{fileId}` | Hapus SQLite mandiri yang diizinkan | hapus | konfirmasi melalui header → 204 |
| GET | `/_core/databases/{id}/keys` | Daftar key Redis | baca | cursor, pageSize → keyId, nama, tipe, TTL, nextCursor |
| POST | `/_core/databases/{id}/keys` | Buat key Redis | buat | name, type, value, ttlSeconds opsional → keyId |
| GET | `/_core/databases/{id}/keys/{keyId}` | Informasi key | baca | tanpa isi → tipe, ukuran, TTL |
| GET | `/_core/databases/{id}/keys/{keyId}/removal-plan` | Periksa cakupan key | hapus | tanpa isi → dampak, blocked, confirmationToken |
| DELETE | `/_core/databases/{id}/keys/{keyId}` | Hapus satu key | hapus | konfirmasi melalui header → 204 |
| POST | `/_core/databases/{id}/imports` | Impor ke target diizinkan | impor | multipart dengan file, format, targetId atau newName, konfirmasi penggantian → 202 jobId |
| POST | `/_core/databases/{id}/exports` | Ekspor target | ekspor | targetId, format → 202 jobId |
| GET | `/_core/databases/{id}/exports/{exportId}/download` | Unduh hasil ekspor siap | ekspor | tanpa isi → berkas biner privat |

### Files

| Metode | Jalur | Fungsi |
|---|---|---|
| GET | `/_core/files` | Membaca isi folder pada volume yang diizinkan |
| GET | `/_core/files/preview` | Pratinjau berkas yang didukung |
| GET | `/_core/files/download` | Mengunduh berkas yang diizinkan |
| POST | `/_core/files/upload` | Mengunggah berkas ke folder volume terdaftar |
| POST | `/_core/files/copy` | Menyalin berkas atau folder antar folder volume terdaftar |
| POST | `/_core/files/move` | Memindahkan berkas atau folder antar folder volume terdaftar |

Lalu lintas baca lama tetap terbatas pada folder `Files` tiap volume dan hanya baca. Dengan parameter `browse=1`, GET yang sama menjelajahi akar volume terdaftar (HOME terdaftar dan drive backup terdaftar) untuk baca, salin, pindah, dan unggah. Folder privat HOME (database, backup, restore, Deployments, folder instalasi, penanda volume, HomeLabsBackup) tetap ditolak; nama tujuan tidak boleh menimpa yang ada. Gunakan ID volume dan jalur relatif sesuai kontrak. Server memeriksa cakupan akses setiap kali membaca atau menulis berkas.

### Terminal server

| Metode | Jalur | Fungsi |
|---|---|---|
| GET | `/_core/terminal/ws` | WebSocket [Terminal Server Local PTY](TERMINAL.md) |

Terminal server dan terminal container memiliki jalur berbeda. Keduanya tetap nonaktif sampai kontrol akses siap. Membuka halaman Dashboard tidak boleh memulai sesi terminal.

### Storage

| Metode | Jalur | Fungsi |
|---|---|---|
| GET | `/_core/storage` | Ringkasan penyimpanan |
| GET | `/_core/storage/drives` | Daftar drive fisik |
| GET | `/_core/storage/volumes` | Daftar volume |

Tidak ada izin baru untuk format, mount, eject, pembuatan atau penggabungan volume.

### Backup

| Metode | Jalur | Fungsi |
|---|---|---|
| GET | `/_core/backups` | Daftar cadangan |
| POST | `/_core/backups` | Membuat cadangan |
| GET | `/_core/backups/{id}` | Detail cadangan |
| POST | `/_core/backups/{id}/restore` | Meminta pemulihan cadangan |
| GET | `/_core/backups/schedules` | Daftar jadwal pencadangan |
| GET | `/_core/backups/sources` | Sumber yang diizinkan, ukuran perkiraan, pemilik dan metode yang didukung |
| POST | `/_core/backups/validate` | Tinjau sumber, kapasitas, identitas volume dan kompatibilitas tujuan |
| PATCH | `/_core/backups/{id}` | Aktifkan atau lepaskan proteksi versi |
| POST | `/_core/backups/{id}/verify` | Jalankan verifikasi integritas |
| POST | `/_core/backups/{id}/restore-plan` | Uji kelayakan dan tinjau dampak ke lokasi baru atau asli tanpa menulis data |
| GET | `/_core/backups/{id}/removal-plan` | Cek proteksi, ketergantungan dan versi terakhir yang valid |
| DELETE | `/_core/backups/{id}` | Hapus hanya versi terpilih setelah konfirmasi |
| POST | `/_core/backups/schedules` | Tambah jadwal dengan zona waktu, frekuensi dan retensi |
| PATCH | `/_core/backups/schedules/{id}` | Ubah, jeda atau aktifkan jadwal |
| POST | `/_core/backups/schedules/{id}/run` | Jalankan satu kali dengan konfigurasi tersimpan |
| DELETE | `/_core/backups/schedules/{id}` | Hapus jadwal tanpa menghapus arsip |
| GET | `/_core/backups/targets` | Daftar tujuan, kapasitas, status dan penggunaan per kategori |
| POST | `/_core/backups/targets` | Tambah profil volume atau NAS yang diizinkan |
| PATCH | `/_core/backups/targets/{id}` | Ubah profil atau tujuan utama |
| POST | `/_core/backups/targets/{id}/test` | Uji identitas, akses dan kapasitas tujuan |
| DELETE | `/_core/backups/targets/{id}` | Lepas profil kosong tanpa menghapus data atau melepas mount |
| GET | `/_core/backups/activities` | Riwayat backup, verifikasi, pemulihan dan penghapusan beserta hasil atau alasan gagal |
| POST | `/_core/jobs/{id}/cancel` | Ajukan pembatalan hanya pada tahap yang aman |

**v28** mengunci 18 baris tambahan di atas. Segmen tetap `schedules`, `activities`, `sources`, `validate` dan `targets` memiliki prioritas atas `{id}`. Pemulihan cadangan wajib mempertahankan kunci setup yang sudah selesai.

### Pengaturan, keamanan dan pembaruan

| Metode | Jalur | Fungsi |
|---|---|---|
| GET | `/_core/settings` | Membaca pengaturan |
| PATCH | `/_core/settings` | Memperbarui pengaturan yang diizinkan |
| GET | `/_core/settings/network` | Membaca konfigurasi jaringan |
| GET | `/_core/security/sessions` | Daftar sesi pengguna |
| DELETE | `/_core/security/sessions/{id}` | Mencabut sesi tertentu |
| GET | `/_core/security/passkeys` | Daftar metadata passkey |
| GET | `/_core/security/2fa` | Membaca status faktor kedua |
| GET | `/_core/updates` | Informasi pembaruan |
| POST | `/_core/security/reauthenticate` | Verifikasi ulang pemilik sesi sebelum tindakan sensitif |
| PATCH | `/_core/security/password` | Mengganti kata sandi akun panel |
| POST | `/_core/security/2fa/enrollments` | Memulai pendaftaran autentikator |
| POST | `/_core/security/2fa/enrollments/{id}/verify` | Mengonfirmasi pendaftaran sebelum mengaktifkan faktor |
| DELETE | `/_core/security/2fa` | Menonaktifkan faktor setelah verifikasi ulang |
| POST | `/_core/security/passkeys/registrations` | Memulai pendaftaran passkey |
| POST | `/_core/security/passkeys/registrations/{id}/verify` | Menyelesaikan pendaftaran perangkat |
| DELETE | `/_core/security/passkeys/{id}` | Mencabut passkey tertentu |
| POST | `/_core/updates/check` | Meminta pemeriksaan versi baru tanpa pemasangan |
| POST | `/_core/system/restart` | Meminta mulai ulang host dengan konfirmasi |
| POST | `/_core/system/shutdown` | Meminta pemadaman host dengan konfirmasi |

**v29** mengunci 11 baris tambahan di atas. Lihat [rincian Settings v2](ENDPOINT-Settings-v2.md).

`/_core/network` menyajikan status operasional. `/_core/settings/network` menyajikan konfigurasi. Pengaturan 2FA dan passkey hanya tersedia setelah login. Verifikasi ulang diperlukan sebelum mengubah pengaturan keamanan. Dahulukan jalur tetap registrations sebelum parameter id pada passkey.

## 3. Batas routing dan akses

- Go menangani `/_core` dan seluruh turunannya sebelum fallback Vue. Jalur API yang tidak dikenal menghasilkan respons API `404`. Jangan mengembalikan halaman HTML aplikasi untuk kesalahan API.
- Bedakan metode yang tidak didukung pada rute aktif (`405`) dari rute yang sengaja ditutup. Tetap pertahankan aturan khusus `404` untuk setup yang terkunci.
- Akses privat memerlukan sesi valid dan izin yang sesuai. Gunakan `401` atau `403` sesuai kontrak. Periksa akses sebelum memulai aliran SSE atau upgrade WebSocket. Tutup koneksi privat saat sesi dicabut.
- Awalan `/_core/` adalah konvensi penamaan. Seluruh ketentuan keamanan, CSRF, cookie, akses lokal dan HTTPS dalam `docs/AUTENTIKASI.md` tetap berlaku.

## 4. Prosedur pengembangan

1. Cari operasi di daftar resmi sebelum menulis handler Go atau pemanggil TypeScript. Gunakan metode dan jalur persis seperti yang terdaftar.
2. Bila operasi belum terdaftar, usulkan nama, tujuan, metode, kebutuhan otorisasi dan dampak kompatibilitas. Setelah disetujui, tambahkan ke daftar ini dan lengkapi `docs/KONTRAK-API.md` sebelum implementasi.
3. Dokumentasikan parameter, permintaan, respons, kesalahan dan transport pada kontrak teknis. Jangan menambah alias hanya untuk menyesuaikan nama komponen UI.
4. Perbarui router, pemanggil, pengujian dan contoh bersama-sama. Nama yang telah disetujui hanya boleh diubah dengan persetujuan pemilik proyek.

### Pemeriksaan sebelum penggabungan

- [ ] Semua pasangan metode dan jalur yang diimplementasikan terdapat dalam daftar ini.
- [ ] Awalan dipasang tepat sekali pada REST, SSE dan WebSocket.
- [ ] Segmen tetap dan parameter ID tidak saling tertukar.
- [ ] URL API yang salah tidak jatuh ke halaman Vue.
- [ ] Pengujian mencakup akses tanpa sesi, izin tidak cukup, logout dan penguncian setup.
- [ ] Tidak ada jalur lama, kredensial demo atau endpoint yang belum disetujui dalam implementasi produksi.

Jika ada perbedaan nama, gunakan `docs/PENAMAAN-API.md` sebagai acuan. Gunakan `docs/KONTRAK-API.md` untuk struktur data dan `docs/AUTENTIKASI.md` untuk aturan akses. Keputusan desain dan stack yang telah dikunci tetap berlaku.

**Catatan v28.** Ikuti [rincian Backup](ENDPOINT-BACKUP-v2.md) untuk batas pemulihan dan penanganan pekerjaan.

## v46

Rute tetap. Lihat [perubahan kontrak](KONTRAK-API.md#perubahan-v46) dan [batas pengujian](CAKUPAN-v46.md).

## Audit v47

Standar Opsi B tetap 118 pasangan. [Perilaku terbaru](KONTRAK-API.md#perubahan-v47) dan [bukti per rute](CAKUPAN-v47.md).
