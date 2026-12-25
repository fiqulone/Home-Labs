# Katalog v10.3 Night dan pembaruan container

**Database v26 · 19 Desember 2026.** [Keputusan Database](DATABASE.md) mengunci alur menu dan penyimpanan. Mesin mandiri baru memakai `/HOME/database/<NamaInstalasi>/`. SQLite mandiri memakai `/HOME/database/SQLite/<nama>.db`. Pertahankan lokasi instalasi lama dan data bawaan aplikasi. Tampilan Database v1.2 Night dan seluruh logo terbaru dikunci.

**Dikunci 19 Desember 2026.** Acuan untuk daftar aplikasi dan penanda Update adalah [Katalog v10.3](../Home-Labs-Katalog-v10.3-Night.html). Tata letak tetap mengikuti Aplikasi v9, Deploy v6 dan Container v2.3 Night. Pertahankan daftar dan kisi, pencarian, urutan, fokus keyboard, serta tab kategori yang dapat digeser.

## Daftar yang disetujui

| Kategori | Aplikasi |
|---|---|
| Media | Jellyfin, Layar Rumah, Navidrome |
| Berkas | Nextcloud, Syncthing, Paperless-ngx |
| Jaringan | Cloudflare Tunnel, AdGuard Home, Uptime Kuma, Tailscale, WireGuard, Nginx Proxy Manager, Pi-hole |
| Unduhan | Aria2 + AriaNg, qBittorrent, JDownloader 2 |
| Database | MariaDB, MySQL, PostgreSQL, Redis, MongoDB, Adminer, phpMyAdmin, pgAdmin 4 |
| Produktivitas | Gitea |
| Rumah | Home Assistant |
| Keamanan | Vaultwarden |
| Pribadi | Qucloud |

Layar Rumah (v1.1.2) tidak memakai image registry: source tertanam di panel, diekstrak ke folder instalasi, dan image dibangun lokal saat pemasangan. Folder media dipilih relatif terhadap HOME dan dipasang hanya-baca; kata sandi keluarga dan admin wajib berbeda minimal 8 karakter.

Qucloud adalah satu-satunya proyek pribadi. Pertahankan awan Q dan status Segera. Ikon pengganti sementara ini termasuk dalam [inventaris yang dikunci](LOGO-NIGHT.md) sampai pemilik menyetujui penggantinya. Sumber logo dicatat dalam HTML sesuai ketersediaan. Logo pihak ketiga tetap milik masing-masing merek. Nama, port, image, data contoh dan jumlah layanan pada simulasi tidak menjadi resep instalasi produksi. Verifikasi dukungan arsitektur, dependensi, izin, port, persistensi dan kredensial untuk setiap templat sebelum menerbitkannya. Aplikasi database mandiri tetap terpisah dari layanan bawaan aplikasi lain.

## Perilaku yang dikunci

- Periksa perubahan image secara otomatis. Jangan memasang, memulai ulang, menarik image penuh atau memigrasikan data secara otomatis.
- Tampilkan ↑ Update biru pada container yang terdeteksi berubah. Aplikasi induk mendapat satu penanda jika sedikitnya satu layanan berubah. Pertahankan Terpasang mint dan status Berjalan atau Berhenti. Kelompokkan berdasarkan identitas instalasi, bukan kemiripan nama.
- Contoh di HTML menggunakan MariaDB milik Nextcloud dan Cloudflare. Tab Update memfilter simulasi. Laporan Docker menampilkan hasil berkas yang dipilih secara terpisah. Jangan gabungkan data demonstrasi dengan hasil nyata.
- Produksi memakai GET /_core/updates serta SSE GET /_core/events sesuai PENAMAAN-API.md. Hanya server yang memeriksa registry. Periksa saat awal, setelah deploy, serta berkala dengan cache dan jeda ulang saat gagal. Kirim status dan waktu pemeriksaan terakhir ke UI. Jangan anggap galat sebagai status terkini. Jangan mengubah tag yang dipilih pengguna.
- Tag yang berubah bisa berarti build ulang atau rollback. Update di sini berarti konfigurasi image tujuan berbeda dari image container. Tidak ada pencarian versi mayor di luar tag. Digest tetap diberi status Terkunci. Periksa kompatibilitas dan cadangan sebelum memutuskan pembaruan, terutama database.

## Pemeriksaan nyata opsional

Jalankan di Linux dengan Bash 4+, jq, GNU timeout, Docker CLI dan Buildx. Gunakan akun yang sudah memiliki akses Docker serta registry terkait. Opsi --all memeriksa semua container pada konteks Docker aktif, termasuk yang berhenti dan yang memakai registry privat. Pastikan seluruh referensi registry dapat dipercaya. Simpan laporan secara privat karena memuat nama proyek, container, image dan digest.

Dari direktori hasil ekstraksi, jalankan sekali untuk menghasilkan laporan.

```bash
umask 077
mkdir -p "$HOME/hl-reports"
bash tools/cek-update.sh --all > "$HOME/hl-reports/cek.json"
```

Untuk pemeriksaan segera dan setiap enam jam selama proses berjalan, gunakan perintah berikut. Hentikan dengan Ctrl+C. Proses ini tidak terpasang sebagai layanan saat boot.

```bash
bash tools/pantau-update.sh --all "$HOME/hl-reports"
```

Pindahkan cek.json atau update.json terbaru secara privat ke perangkat yang dipakai. Buka Katalog v10.3 → Laporan Docker → pilih JSON. Lihat waktu pemeriksaan sebelum membaca hasil. Buka ulang laporan untuk memuat perubahan. Browser offline tidak terhubung langsung ke Docker.

Pemeriksa membandingkan ID image container dengan digest konfigurasi dari manifest tag di registry untuk Linux amd64 atau arm64. Untuk indeks multiarsitektur, hanya satu kecocokan OS dan arsitektur yang diterima. Manifest tunggal dibandingkan langsung tanpa verifikasi kompatibilitas platform tujuan. Status Sesuai tag berarti digest konfigurasi sama. Perubahan metadata manifest saja dapat terlewat. Tag privat yang gagal dibaca, indeks ambigu dan platform lain menjadi Belum diketahui. Laporan mengelompokkan menurut proyek Compose, atau nama container bila label proyek kosong. Container yang hilang saat proses dapat membatalkan seluruh putaran. Pemantau menyimpan hasil putaran lengkap terakhir.

Pemeriksa ini utilitas opsional di luar stack produksi. Uji lokal memakai respons Docker tiruan. Uji lanjutan pada Armbian, Docker nyata dan Android masih diperlukan.

## Integrasi [Backup v2 Night](BACKUP.md) · v28

Aplikasi yang terpasang dapat menjadi sumber terdaftar. Backup independen tetap terlindungi saat aplikasi dihapus.

## Integrasi [Settings v2 Night](SETTINGS.md) · v29

Pengaturan dapat menampilkan status dan meminta pemeriksaan versi. Pengelolaan image tetap di Container.
