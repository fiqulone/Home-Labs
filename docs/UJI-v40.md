# Home Labs v40 · Pengaturan, HTTPS dan instalasi

Gunakan [MULAI](../MULAI.md) untuk upgrade, registrasi volume, Docker dan hak akses. Baca [panduan katalog v39](UJI-v39.md) serta [pemulihan v37](UJI-v37.md) sebelum memakai data uji. Tetap simpan cadangan terpisah.

## Memasang pada akun Linux

Ekstrak paket di direktori privat. Dari akar paket tepercaya, jalankan sebagai pengguna biasa yang akan menjalankan panel. Contoh ini memakai Python 3, Linux AMD64 atau ARM64 dan systemd pengguna. Hilangkan --unit jika tidak memakai systemd.

```bash
python3 tools/install.py --unit
```

Installer memeriksa checksum biner lokal dan memasangnya sebagai ~/.local/bin/homelabs. Unit ditulis ke konfigurasi systemd pengguna tanpa diaktifkan. Installer menolak mengganti biner atau unit yang berbeda. Untuk upgrade, hentikan layanan dan arsipkan biner atau unit lama terlebih dahulu. Simpan paket sumber untuk mengelola resep. Akun dan state tidak dipindahkan.

Untuk pemasangan baru saja, jalankan ~/.local/bin/homelabs -init sekali. Instalasi lama harus memakai direktori state yang sama tanpa inisialisasi ulang. Jalankan ~/.local/bin/homelabs, buka http://localhost:8787 dan selesaikan setup. Berhentikan proses manual sebelum menggunakan unit.

```bash
systemctl --user daemon-reload
systemctl --user enable --now homelabs.service
```

Unit installer menjalankan panel pada loopback dengan Files nonaktif. Unit contoh lama di tools/homelabs.service merupakan alternatif untuk hasil ekstraksi dengan lokasi tetap dan Files aktif. Pilih satu metode. Gunakan override ExecStart jika memerlukan argumen tambahan. Untuk melepas instalasi yang dibuat oleh installer v40, gunakan paket yang sama.

```bash
systemctl --user disable --now homelabs.service
python3 tools/install.py --unit --remove
systemctl --user daemon-reload
```

Perintah ini mempertahankan state, /HOME, container, cadangan dan override buatan pengguna. Jika unit bukan dari installer ini, jangan gunakan opsi --unit. Installer tidak mengubah konfigurasi login atau linger.

## HTTPS

Tanpa argumen, panel memakai HTTP pada 127.0.0.1. Untuk menggunakan HTTPS pada LAN, selesaikan setup lokal dahulu. Siapkan alamat privat milik host, nama DNS yang mengarah ke alamat tersebut, rantai sertifikat PEM yang dipercaya perangkat dan kunci privat yang hanya dapat dibaca akun layanan. Ganti semua nilai contoh berikut.

```bash
~/.local/bin/homelabs -listen-ip 192.168.1.20 -hostname panel.home.arpa -port 8787 -tls-cert "$HOME/certs/panel.pem" -tls-key "$HOME/certs/panel.key"
```

Buka https://panel.home.arpa:8787 sesuai nama sertifikat. Batasi akses jaringan ke perangkat tepercaya. Panel memeriksa pasangan kunci, masa berlaku, nama sertifikat, Host dan Origin. Mode LAN memerlukan IP privat spesifik dan TLS. Permintaan melalui proxy dengan header penerusan ditolak. Restart setelah memperbarui sertifikat. Sertifikat dan pengaturan DNS tidak disediakan dalam paket.

Passkey mengikuti nama domain tempat pendaftaran. Passkey localhost tidak otomatis pindah ke nama LAN baru. Pertahankan akses kata sandi dan faktor kedua yang berfungsi. Gunakan DNS yang tetap. Parameter -hostname memilih nama akses panel, terpisah dari hostname sistem operasi.

## Pengaturan

- Profil menyimpan nama tampilan. Username tetap sama. Pengaturan disimpan dalam state akun. Format tema lama tetap terbaca.
- Batas tidak aktif bawaan 30 menit. Pilihan 15 menit, 30 menit, satu jam atau empat jam. Perubahan memerlukan verifikasi ulang. Interaksi pengguna mengirim pembaruan paling sering sekali per 30 detik. Pemantauan otomatis tidak memperpanjang sesi. Batas mutlak delapan jam dan sesi berakhir jika panel berhenti.
- Notifikasi menyaring Dashboard berdasarkan kategori. Riwayat backup tetap disimpan. Tersedia peringatan volume tidak siap dan sisa kapasitas di bawah 10 persen.
- Satuan suhu, zona waktu dan format jam berlaku untuk tampilan Dashboard. Jadwal backup tetap WIB. Jam host tidak diubah.
- Nama server adalah label di panel. Hostname OS hanya dapat diubah jika HL_HOSTNAME=1 dan akun layanan sudah mendapat izin hostnamectl. Memerlukan verifikasi ulang dan konfirmasi. Perubahan hostname dapat memengaruhi DNS atau akses jaringan. Aksi daya tetap memerlukan HL_POWER=1. Keduanya nonaktif secara bawaan.
- Pemeriksaan versi membaca release.json di state. Tidak memasang pembaruan.

## Verifikasi dan batas

Chromium dengan sertifikat sementara dan autentikator virtual menguji HTTPS localhost, penolakan Origin salah, cookie Secure setelah login kata sandi dan passkey, serta penyimpanan profil, notifikasi, suhu dan zona waktu setelah muat ulang. Uji mengizinkan sertifikat buatan sendiri hanya pada konteks browser uji. Kepercayaan sertifikat LAN, autentikator fisik dan penggantian hostname OS belum diuji. Tidak ada restart atau pemadaman host nyata.

Tes unit memeriksa migrasi preferensi, batas waktu, validasi input dan sesi kedaluwarsa. Uji installer berjalan dalam direktori pengguna sementara. Systemd aktif dan boot perangkat fisik belum diuji.

VM Linux menguji SMB 3.1.1 dengan NTLMSSP. Saat penulisan berkas sementara berukuran target 32 MiB sedang berlangsung, proses penyalin dihentikan paksa. Pemeriksaan berikutnya menemukan jurnal interrupted, berkas tujuan akhir belum diterbitkan dan salinan sebelumnya tetap utuh. Berkas sementara bisa tertinggal dan perlu diperiksa sebelum dibersihkan. Pengujian ini tidak mencakup pemadaman NAS fisik, kabel terputus atau UPS. Uji pemadaman VM sebelumnya ada di laporan v37.

Fokus visual v40 adalah Pengaturan. Kesesuaian setiap layar dan pengoperasian penuh 27 aplikasi vendor masih perlu diperiksa pada perangkat sasaran.
