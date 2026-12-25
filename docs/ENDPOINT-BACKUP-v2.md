# Home Labs · Endpoint Backup v2 Night

**Disetujui dalam v28 pada 19 Desember 2026.** Lima rute Backup awal dan 18 tambahan dikunci untuk implementasi mendatang. HTML tetap simulasi offline. [Standar API](PENAMAAN-API.md#backup) memuat pasangan metode dan jalur.

## Rute yang sudah ditetapkan

| Metode | Jalur | Pemakaian |
|---|---|---|
| GET | `/_core/backups` | Daftar versi dengan pencarian, filter sumber, target, proteksi, status verifikasi, urutan dan paginasi |
| POST | `/_core/backups` | Buat backup dengan sourceId dan targetId. Opsi kompresi, label dan verifikasi perlu disepakati |
| GET | `/_core/backups/{id}` | Detail versi, lokasi, ukuran, status dan metadata manifest yang aman |
| POST | `/_core/backups/{id}/restore` | Pulihkan berdasarkan ID backup dengan konfirmasi |
| GET | `/_core/backups/schedules` | Daftar jadwal |
| GET | `/_core/jobs/{id}` | Rekonsiliasi status pekerjaan |
| GET | `/_core/jobs/{id}/events` | SSE progres dan hasil tiap pekerjaan |
| GET | `/_core/storage/volumes` | Pilihan volume yang tersedia |
| GET | `/_core/events` | Perubahan volume dan aktivitas bersama |

Sumber acuan adalah docs/PENAMAAN-API.md, docs/KONTRAK-API.md serta docs/PEMULIHAN-LISTRIK.md dari paket proyek. Kolom tambahan dan parameter filter di atas adalah rancangan. Gunakan detail dan riwayat yang telah diotorisasi untuk mengunduh manifest dan log JSON. Tombol demo tidak mengunduh arsip asli.

## 18 tambahan yang dikunci dalam v28

| Metode | Jalur | Fungsi |
|---|---|---|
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

## Batas implementasi

- Rute tetap sources, schedules, targets, activities dan validate harus lebih dahulu dicocokkan daripada parameter id. Gunakan sumber dan target berdasarkan ID. Lokasi contoh HTML tidak mengizinkan browser menentukan jalur absolut server.
- Operasi lama mengembalikan 202 dengan jobId. Server memvalidasi sesi, izin, identitas mount, ruang, aktivitas lain dan kepemilikan sebelum menulis. Gunakan kunci idempotensi dan rencana berumur pendek yang terikat pada pengguna, operasi, sumber, target serta versi.
- Verifikasi dan uji kelayakan berbeda. Uji kelayakan tidak membuktikan pemulihan penuh. Tahan pemulihan saat integritas gagal. Pertahankan kunci setup administrator. Periksa kembali tujuan sebelum menimpa. Konfirmasi ketik di UI tidak menggantikan otorisasi server.
- Pertahankan versi terverifikasi terakhir dan semua versi dilindungi. Jalankan retensi hanya setelah versi baru terverifikasi. Saat daya kembali, cocokkan jurnal dan volume. Jangan otomatis mengulangi pemulihan atau penghapusan yang terputus.
- Gunakan mekanisme konsisten per mesin database. Hindari penggandaan data aplikasi dan database bawaan saat memilih semua sumber. Jangan kembalikan kredensial, rahasia konfigurasi atau isi berkas privat dalam log.
- Jadwal produksi berjalan di server. Simulasi offline, pemadaman dan reset data demo tidak memerlukan endpoint. Tidak ada izin baru untuk mount, format, eject atau menulis melalui Files.

## v46

Rute tetap. Lihat [perubahan kontrak](KONTRAK-API.md#perubahan-v46) dan [batas pengujian](CAKUPAN-v46.md).
