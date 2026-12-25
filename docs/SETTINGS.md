# Pengaturan · Settings v2 Night

**Dikunci dalam paket v29 pada 19 Desember 2026.** [HTML acuan](../Home-Labs-Settings-v2-Night.html) dibuka langsung pada halaman Pengaturan. Ikuti [standar visual](../DESIGN.md), [aturan autentikasi](AUTENTIKASI.md) dan [daftar endpoint](ENDPOINT-Settings-v2.md).

## Tampilan dan navigasi

Pertahankan header dengan ikon asli, profil administrator di posisi pertama, tiga kelompok daftar tanpa kolom pencarian, pemisah tipis sejajar teks dan indikator navigasi di kanan. Pertahankan ukuran, jarak, warna ikon dan perilaku responsif dari HTML v2. Kontrol sentuh tidak meninggalkan hover. Dukung keyboard, Escape, pengembalian fokus dan posisi gulir. Gunakan dropdown khusus.

| Bagian | Cakupan |
|---|---|
| Profil | Ubah nama tampilan, lihat username dan peran, keluar dari akun |
| Preferensi | Keamanan, notifikasi Dashboard, tampilan Night dan satuan suhu |
| Server | Nama dan hostname, jaringan hanya baca, zona waktu dan format jam |
| Sistem | Pemeriksaan pembaruan, Tentang Home Labs dan daya server |

## Batas fungsi

- Keamanan mencakup ubah kata sandi, 2FA, passkey, sesi perangkat dan batas waktu sesi. Minta verifikasi ulang sesuai kontrak. Jangan mengubah Welcome, Setup Administrator atau Login.
- Pengaturan notifikasi mencakup backup, penyimpanan, container, keamanan dan pembaruan. Tujuan, retensi dan riwayat tetap di [Pengaturan Backup](BACKUP.md).
- Pemeriksaan versi tidak memasang paket. Pengelolaan image tetap mengacu pada [katalog](KATALOG.md) dan Container.
- Bedakan operasi daya host dari kontrol layanan. Konfirmasikan hostname setelah verifikasi ulang. Saat server kembali menyala, ikuti [pemulihan listrik](PEMULIHAN-LISTRIK.md).
- Kode demo, sesi contoh, penyimpanan lokal, tombol reset pratinjau dan simulasi menyalakan host hanya untuk pengujian UI. Jangan menyalinnya sebagai mekanisme autentikasi, reset setup atau kendali host produksi.

## Pemeriksaan penerimaan

Uji tampilan HP, tablet dan desktop, nama panjang, fokus keyboard, pembatalan formulir, validasi hostname, kode salah, duplikasi passkey, pencabutan sesi, penutupan koneksi privat dan konfirmasi daya yang salah. Uji izin, autentikasi dan pekerjaan pada server ketika implementasi tersedia.

## Preferensi v47

Tema efektif selalu Night. PATCH dengan light ditolak 422. Preferensi lama tidak ditulis ulang saat dibaca. Saat memulihkan preferensi, samakan batas sesi lewat verifikasi di Pengaturan terlebih dahulu. Salinan lama disimpan terpisah. Muat ulang panel setelah pekerjaan selesai.
