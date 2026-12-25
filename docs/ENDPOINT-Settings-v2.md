# Home Labs · Endpoint Settings v2 Night

**Dikunci dalam v29 pada 19 Desember 2026.** Sebelas pasangan metode dan jalur tambahan beserta fungsinya telah disetujui. Ikuti [daftar resmi](PENAMAAN-API.md#pengaturan-keamanan-dan-pembaruan) dan [alur antarmuka](SETTINGS.md). Pratinjau tidak mengirim permintaan API.

## Gunakan kembali

| Area | Rute yang sudah ada |
|---|---|
| Profil dan sesi | `GET /_core/me`, `PATCH /_core/me`, `GET /_core/session`, `POST /_core/logout` |
| Preferensi | `GET /_core/settings`, `PATCH /_core/settings` untuk bidang yang diizinkan |
| Jaringan hanya baca | `GET /_core/settings/network`, `GET /_core/network` |
| Sesi aktif | `GET /_core/security/sessions`, `DELETE /_core/security/sessions/{id}` |
| Faktor masuk | `GET /_core/security/2fa`, `GET /_core/security/passkeys` |
| Sistem dan versi | `GET /_core/system`, `GET /_core/updates` |
| Hasil pekerjaan | `GET /_core/jobs/{id}`, `GET /_core/jobs/{id}/events` |

## 11 endpoint tambahan yang dikunci

| Metode | Jalur | Tujuan |
|---|---|---|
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

Kode tetap di demo dan login contoh hanya untuk menguji navigasi. Jangan gunakan sebagai kredensial produksi. Terapkan aturan sesi, izin dan verifikasi ulang dalam docs/AUTENTIKASI.md. Pembuatan perangkat di HTML hanya mengubah daftar dummy. Simulasi menyalakan kembali server menggunakan data lokal dan tidak mengasumsikan host yang mati bisa menerima permintaan HTTP.

## v46

Rute tetap. Lihat [perubahan kontrak](KONTRAK-API.md#perubahan-v46) dan [batas pengujian](CAKUPAN-v46.md).
