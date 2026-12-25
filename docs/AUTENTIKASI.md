# Home Labs · Autentikasi v21

**Alur dikunci pada 19 Desember 2026.** Dokumen ini menetapkan perilaku produksi. Alur v20 tetap berlaku. Desain Welcome, Setup dan Login dikunci pada Glass v5 sesuai [DESIGN.md](../DESIGN.md).

## Batas simulasi

- [Welcome dan Setup](../Home-Labs-Welcome-Admin-Glass-v5.html) menyimulasikan akun pertama dan perpindahan ke Login tanpa masuk otomatis. Akun demo dapat bertahan saat refresh di tab yang sama jika browser mengizinkan penyimpanan sesi.
- [Login mandiri](../Home-Labs-Login-Glass-v5.html) memakai akun contoh terpisah. Hapus kredensial demo, label simulasi dan Dashboard tertanam dalam implementasi produksi.
- Validasi minimal delapan karakter adalah perilaku demo. HTML ini tidak menerapkan penguncian permanen, izin lokal, sesi server atau proteksi API. Aturan server dan uji penerimaan di bawah tetap wajib.

## Nama API di v22

Ikuti [standar penamaan backend](PENAMAAN-API.md). Gunakan `POST /_core/setup`, `POST /_core/login`, `GET /_core/session` dan `POST /_core/logout`. Jalur halaman `/welcome`, `/setup` dan `/login` tetap terpisah dari API. Awalan baru tidak mengubah izin atau urutan autentikasi.

## Perjalanan admin pertama

1. Pada instalasi baru yang sah, buka Welcome dari akses lokal tepercaya. Lanjutkan ke pembuatan akun administrator.
2. Minta username, kata sandi dan konfirmasi kata sandi. Konfirmasi hanya untuk mencocokkan input. Jangan meminta email, 2FA atau passkey.
3. Setelah server berhasil menyimpan akun dan mengunci setup, arahkan ke **Login** dengan pesan “Akun administrator berhasil dibuat. Silakan masuk.” Bersihkan formulir dan ganti entri riwayat setup. Jangan menerbitkan sesi login, mengirim ulang kredensial secara otomatis atau membuka Dashboard.
4. Admin memasukkan kredensial di Login. Hanya setelah autentikasi lengkap berhasil boleh server menerbitkan sesi baru dan membuka Dashboard.
5. Admin dapat mengaktifkan 2FA atau passkey di **Dashboard → Pengaturan → Keamanan** setelah login. Minta verifikasi ulang sebelum mengubah pengaturan keamanan. Jika 2FA sudah aktif, selesaikan faktor kedua pada login dengan kata sandi sebelum memberikan akses.
6. Saat logout atau sesi berakhir, cabut akses, tutup koneksi privat dan kembali ke Login. Setup tetap terkunci.

## Aturan server

| Kondisi | Keputusan |
|---|---|
| Instalasi baru | Installer memberi izin setup satu kali secara eksplisit pada jalur lokal tepercaya. Jangan membuka setup melalui domain publik atau Cloudflare Tunnel. |
| Validasi gagal | Jangan simpan akun parsial. Izinkan koreksi selama izin awal masih sah. |
| Penyimpanan berhasil | Dalam satu transaksi, periksa dan konsumsi izin satu kali, simpan admin pertama dan tandai setup selesai secara persisten. Hanya satu permintaan dapat berhasil. |
| Sudah selesai | Tutup halaman Welcome dan Setup serta seluruh API pembuatan admin awal. Jangan menyediakan registrasi publik atau reset setup melalui web. |
| Status hilang, rusak atau meragukan | Tolak setup dan akses privat. Wajibkan pemulihan oleh operator lokal. Jangan membuat database baru secara otomatis atau menyimpulkan instalasi baru dari tabel pengguna kosong. |

Simpan status di server di luar direktori aplikasi yang dapat dihapus. Setelah instalasi selesai, izin awal tidak boleh diterbitkan ulang saat startup atau pemulihan cadangan. Kehilangan akun admin memerlukan pemulihan akses lokal yang mempertahankan kunci setup. Cookie, penyimpanan browser dan parameter URL tidak menentukan status instalasi.

Gunakan hash kata sandi dengan salt unik. Jangan mencatat kata sandi atau token sesi. Batasi percobaan login dan lindungi operasi perubahan data terhadap CSRF. Gunakan HTTPS untuk domain publik dan cookie sesi Secure, HttpOnly serta SameSite. Tetap verifikasi sesi Home Labs di server saat memakai tunnel.

## Uji penerimaan untuk implementasi

- [ ] Dua perangkat mengirim setup bersamaan. Hanya satu akun awal tersimpan. Pengiriman ulang setelah respons terputus juga tidak membuat akun kedua.
- [ ] Setelah sukses, browser berada di Login tanpa sesi terautentikasi. Membuka Dashboard langsung tetap meminta login dan API privat menolak akses.
- [ ] Tombol Kembali, refresh, tab lama, mode privat, perangkat baru dan restart server tidak membuka ulang setup. Uji URL langsung dan pengiriman formulir lama.
- [ ] Sebelum dan sesudah setup, domain publik tidak menyajikan Welcome atau menerima pembuatan admin awal.
- [ ] Jika database hilang, rusak atau akun admin terhapus, server tidak menawarkan pendaftaran baru.
- [ ] Login gagal tidak membuka Dashboard. Login berhasil membuka Dashboard. Logout mencabut sesi dan menutup SSE serta WebSocket privat.
- [ ] Pengaturan 2FA dan passkey hanya tersedia setelah login. Setup pertama tetap tanpa langkah tambahan.

## Pemulihan v27

Ikuti [pemeriksaan setelah listrik padam](PEMULIHAN-LISTRIK.md). Kegagalan membaca penyimpanan atau status instalasi tidak boleh memicu setup ulang atau pembuatan database pengganti.

## Akses Terminal Server

[Local PTY](TERMINAL.md) memerlukan sesi admin Home Labs dan izin Terminal yang masih berlaku. Akun panel tidak otomatis menjadi akun Linux. Jangan meminta password SSH. Akhiri sesi terminal saat logout atau pencabutan akses. Setup awal tetap memakai username dan password, lalu menuju Login. Pengaturan 2FA dan passkey tetap terpisah.

## Integrasi [Backup v2 Night](BACKUP.md) · v28

Pemulihan pengaturan atau cadangan lengkap tidak boleh membuka setup kembali. Verifikasi izin dan sesi untuk seluruh operasi.

## Integrasi [Settings v2 Night](SETTINGS.md) · v29

Kelola faktor dan sesi hanya setelah login serta verifikasi ulang. Ikuti [rute keamanan](ENDPOINT-Settings-v2.md). Pencabutan sesi harus menutup akses privat terkait. Setup tetap terkunci.
