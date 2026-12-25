4. TARGET UTAMA V49 DAN SETERUSNYA
==================================================

Kerjakan seluruh pekerjaan berikut dalam sesi yang sama selama masih memungkinkan.

Tidak perlu membatasi pekerjaan berdasarkan nomor versi.

PRIORITAS A — KESESUAIAN SELURUH UI/UX

Selesaikan implementasi Vue agar sesuai seluruh HTML terkunci.

- Autentikasi Glass v5.
- Dashboard v16 Night.
- Aplikasi v9 Night.
- Katalog v10.3 Night.
- Deploy v6 Night.
- Files sesuai keputusan terakhir.
- Storage Manager sesuai keputusan terakhir.
- Custom Install v2 Night.
- Container v2.3 Night.
- Database v1.2 Night.
- Terminal Server v2.1 Night.
- Backup v2 Night.
- Settings v2 Night.

Gunakan versi yang ditentukan dalam DESIGN.md apabila terdapat beberapa versi acuan.

Periksa satu per satu:

- Halaman utama dan detail.
- Modal dan popup.
- Dropdown.
- Formulir.
- Konfirmasi tindakan.
- Loading state.
- Empty state.
- Error state.
- Navigasi kembali.
- Pencarian.
- Filter.
- Sorting.
- Pagination.
- Notifikasi.
- Animasi dan transisi.
- Hover dan fokus.
- Responsivitas HP, tablet, laptop dan desktop.

Uji minimal pada lebar:

320, 360, 390, 412, 639, 640, 768, 834, 1024, 1366, 1440 dan 1920 piksel.

Bandingkan screenshot aktual dengan HTML acuan menggunakan kondisi data yang setara apabila memungkinkan.

Periksa perbedaan visual secara langsung. Jangan hanya mengandalkan angka perbedaan piksel.

Perbaiki seluruh perbedaan tanpa mendesain ulang.

Prioritaskan perbedaan Custom Install, Aplikasi, Katalog dan Deploy yang masih ditemukan pada v48.

Pastikan setiap tombol yang seharusnya aktif menjalankan fungsi nyata sampai backend.

Pertahankan aturan Android tanpa dropdown pada bagian yang sudah ditetapkan.

PRIORITAS B — DOCKER DAN SELURUH APLIKASI

Selesaikan seluruh implementasi 27 resep aplikasi.

- Periksa kembali 31 referensi image dan kedua arsitektur.
- Pertahankan digest yang disetujui.
- Jangan memperbarui qBittorrent, Pi-hole dan Vaultwarden secara otomatis.
- Selesaikan Cloudflare Tunnel dan Tailscale.
- Gunakan autentikasi resmi apabila kredensial tersedia.
- Uji ulang Immich dan Paperless-ngx dari instalasi bersih.
- Selesaikan aplikasi multi-container.
- Selesaikan Custom Install manual.
- Selesaikan impor Docker Compose sesuai batas keamanan proyek.
- Selesaikan pemilihan layanan utama.
- Selesaikan pengelolaan ikon sesuai desain.
- Selesaikan pengaturan beberapa layanan, port, volume, environment, CPU dan RAM.
- Selesaikan beberapa bind mount per layanan.
- Selesaikan pembatalan instalasi.
- Selesaikan penanganan instalasi gagal.
- Selesaikan retry.
- Selesaikan pemeriksaan residu instalasi.
- Selesaikan log real-time.
- Selesaikan statistik CPU, RAM, disk dan jaringan.
- Selesaikan healthcheck.
- Selesaikan terminal container interaktif.
- Selesaikan pengelolaan konflik port TCP dan UDP.
- Selesaikan UID/GID, permission dan kepemilikan data.
- Selesaikan persistensi volume.
- Selesaikan uninstall dengan pilihan mempertahankan data sesuai kontrak.
- Pastikan progres deploy bertahan setelah refresh browser.

Lakukan instalasi nyata secara bergantian menggunakan VM kosong dan disk sementara apabila kapasitas terbatas.

Untuk setiap aplikasi yang diuji:

1. Install dari kondisi bersih.
2. Periksa dependensi.
3. Periksa konfigurasi dan permission.
4. Tunggu aplikasi benar-benar siap.
5. Akses aplikasi melalui HTTP atau protokol resminya.
6. Jalankan fungsi utama aplikasi.
7. Buat data pengujian.
8. Restart container.
9. Restart Docker Engine.
10. Periksa persistensi data.
11. Jalankan backup.
12. Jalankan restore apabila didukung.
13. Periksa isi setelah restore.
14. Uninstall.
15. Periksa residu.

Jangan berhenti pada status Running atau Healthy.

Qucloud tetap Segera.

PRIORITAS C — BACKUP DAN RESTORE

Selesaikan seluruh fungsi Backup v2.

Prioritas utama adalah menjalankan pengujian restore vendor yang telah disiapkan v48 tetapi belum dijalankan.

Gunakan dan periksa:

- internal/httpapi/vendorrestore48_test.go
- internal/httpapi/vendor41_test.go
- internal/httpapi/content44_test.go
- tools/uji-resep.sh

Jalankan pengujian dengan konfigurasi yang sesuai:

HL_TEST_VENDOR_RESTORE=1
HL_TEST_PROCESSING=1

Untuk Paperless-ngx siapkan input OCR pengujian yang valid.

Selesaikan:

- Backup aplikasi multi-container nyata.
- Restore seluruh stack Immich.
- Restore seluruh stack Paperless-ngx.
- Pemulihan media, konfigurasi, database dan metadata.
- Verifikasi isi melalui aplikasi setelah restore.
- Penanganan UID/GID berbeda.
- Permission dan kepemilikan berkas.
- Backup multi-volume.
- Backup NFS dan SMB terautentikasi.
- Backup database mandiri.
- Backup database bawaan aplikasi.
- Backup pengaturan Home Labs.
- Jadwal otomatis.
- Retensi.
- Proteksi cadangan.
- Verifikasi integritas.
- Riwayat pekerjaan.
- Progres byte dan tahapan pekerjaan.
- Pembatalan aman.
- Restore asinkron untuk seluruh jenis yang memungkinkan.
- Pemulihan pekerjaan setelah restart panel.
- Penanganan arsip rusak.
- Tujuan penuh.
- NAS offline.
- Jaringan terputus saat transfer.
- NAS kembali online.
- Perlindungan cadangan terakhir yang terverifikasi.

Lanjutkan pengujian NAS v48.

Jika memungkinkan gunakan dua VM berbeda dengan jaringan virtual khusus untuk NFS dan SMB.

Uji koneksi putus lama, autentikasi ulang, filesystem penuh, read-only, mount hilang dan koneksi terputus saat fsync.

Jangan menimpa data aktif tanpa konfirmasi.

Pastikan kegagalan restore tidak menghilangkan data lama.

PRIORITAS D — PEMULIHAN MATI LISTRIK

Ikuti docs/PEMULIHAN-LISTRIK.md.

Gunakan kembali pengujian yang sudah tersedia:

- tests/vm47/
- tests/docker48/
- tests/power48/
- tests/nas48/
- tests/sql48/

Periksa dan perbaiki seluruh runner agar dapat dijalankan ulang secara mandiri.

Selesaikan pengujian:

- VM Linux dengan systemd PID 1 nyata.
- Autostart dengan Docker dan HOME aktif.
- Boot ketika HOME belum tersedia.
- Drive terlambat dipasang secara nyata.
- Perubahan identitas volume.
- Filesystem read-only.
- Penyimpanan penuh.
- Docker belum siap saat Home Labs mulai.
- Restart Docker Engine ketika aplikasi aktif.
- Restart Docker beberapa kali dalam boot yang sama.
- Docker live-restore.
- Docker rootless apabila didukung.
- Socket Docker khusus.
- Kesiapan database sebelum aplikasi berjalan.
- Urutan dependensi aplikasi multi-container.
- Container yang sengaja dihentikan.
- Penghentian container dari luar panel.
- Pencegahan database kosong pengganti.
- Pencegahan Docker menggunakan folder kosong ketika mount belum tersedia.
- Pemadaman saat deploy.
- Pemadaman saat uninstall.
- Pemadaman saat backup.
- Pemadaman saat restore.
- Pemadaman sebelum dan sesudah pertukaran direktori.
- Beberapa siklus reboot dan pemadaman berulang.

Periksa pesan I/O pada disk sistem sementara yang ditemukan dalam pengujian power v48.

Uji mekanisme pemulihan otomatis melalui loop produksi yang berjalan sebenarnya, termasuk kondisi setelah reboot.

Jangan hanya memanggil fungsi resume secara manual dan menganggap pemulihan otomatis selesai.

Jangan menganggap systemctl enable atau systemd-analyze verify sebagai bukti autostart berhasil.

PRIORITAS E — DATABASE

Selesaikan seluruh fungsi untuk:

- SQLite.
- PostgreSQL.
- MySQL.
- MariaDB.
- MongoDB.
- Redis.

Selesaikan:

- Pembuatan database.
- Pengelolaan database.
- Pengelolaan pengguna.
- Penggantian password.
- Pemberian hak akses.
- Perubahan hak akses.
- Pencabutan hak akses.
- ACL Redis sesuai kontrak.
- Pengelolaan tabel.
- Pengelolaan koleksi.
- Pengelolaan data melalui UI sesuai desain dan kontrak.
- Pencarian dan pagination.
- Ekspor dan impor.
- Backup dan restore.
- Pemeriksaan isi setelah restore.
- Validasi tindakan sensitif.
- Konfirmasi tindakan destruktif.
- Pemisahan database mandiri dan database bawaan aplikasi.

Uji versi mesin yang digunakan dalam katalog Docker apabila memungkinkan.

Periksa khusus:

- SQLite WAL besar dan sidecar.
- PostgreSQL beberapa skema.
- MySQL dan MariaDB dengan variasi grant.
- MongoDB koleksi besar dan indeks.
- Redis ACL SAVE gagal setelah perubahan.
- Perubahan ACL eksternal secara bersamaan.
- CLIENT KILL ditolak.
- Rekonsiliasi ACL tanpa menimpa perubahan pihak lain.
- Koneksi pengguna yang masih aktif.
- Import gagal sebagian.
- Restore ke target berkonflik.

Pertahankan lokasi:

/HOME/database/<NamaInstalasi>/

/HOME/database/SQLite/<nama>.db

Jangan memindahkan data instalasi lama secara otomatis.

PRIORITAS F — FILES DAN STORAGE MANAGER

- Deteksi storage utama server.
- Deteksi HDD, SSD dan perangkat tambahan.
- Informasi kapasitas aktual.
- Identitas perangkat dan nomor seri apabila tersedia.
- Deteksi mount dan unmount.
- Multi-volume.
- Navigasi folder.
- Daftar berkas.
- Preview.
- Download.
- Transfer yang diizinkan.
- Perlindungan folder sistem.
- Perlindungan direktori database dan backup.
- Volume tidak tersedia.
- Perubahan volume ketika halaman sedang dibuka.
- Perubahan folder ketika pagination berlangsung.
- Mount bersarang.
- Optimasi folder dengan banyak berkas.

Tingkatkan pagination v48 agar browser tidak perlu mengumpulkan seluruh daftar jika dapat dihindari sesuai kontrak.

Uji folder 10.000, 50.000 dan mendekati 100.000 berkas serta ukur RAM browser dan backend.

Jangan mengaktifkan format disk, penggabungan storage, operasi tulis atau tindakan lain yang dilarang keputusan desain.

PRIORITAS G — TERMINAL SERVER DAN CONTAINER

Pertahankan Local PTY dan Terminal v2.1.

- Terminal server.
- Terminal container interaktif.
- WebSocket dan WSS.
- Resize terminal.
- Keyboard Android.
- Tombol kontrol HP.
- Copy dan paste.
- Pencarian.
- Minimize dan restore.
- Reconnect.
- Penutupan sesi.
- Penghentian proses.
- Koneksi terputus.
- Sesi kedaluwarsa.
- Pembatasan akses.
- Pencabutan sesi ketika terminal aktif.

Uji terminal container melalui Docker Engine nyata.

Pastikan tidak meninggalkan proses yang tidak semestinya setelah sesi berakhir.

PRIORITAS H — AUTENTIKASI, SETTINGS DAN KEAMANAN

- Setup administrator satu kali.
- Login dan logout.
- TOTP.
- Passkey.
- Pengelolaan sesi.
- Pencabutan sesi.
- Penggantian password.
- Profil pengguna.
- Pengaturan sistem.
- Preferensi persisten.
- Night Mode saja.
- HTTPS dengan hostname LAN dan sertifikat valid.
- Verifikasi ulang tindakan sensitif.
- Penutupan WebSocket, SSE dan koneksi privat setelah sesi dicabut atau kedaluwarsa.
- Perlindungan direktori privat.
- Penanganan kesalahan tanpa memperlihatkan rahasia.
- Perlindungan cookie dan validasi origin.

Setelah pembuatan administrator wajib menuju halaman Login.

Welcome tidak boleh muncul kembali setelah setup selesai.

2FA dan passkey hanya diaktifkan melalui Settings.

Lakukan pemeriksaan keamanan defensif menggunakan akun dan data sementara milik lingkungan pengujian.

PRIORITAS I — INSTALLER DAN UPGRADE

- Installer Linux AMD64.
- Installer Linux ARM64.
- Integrasi systemd pengguna.
- Autostart setelah reboot.
- Deteksi dependensi.
- Pemeriksaan arsitektur.
- Pemeriksaan versi.
- Pemeriksaan checksum.
- Upgrade langsung dari v48.
- Upgrade dari versi lama apabila biner autentik tersedia.
- Perlindungan data selama upgrade.
- Penanganan upgrade gagal.
- Pemulihan biner lama.
- Uninstaller dengan mempertahankan data.
- Mekanisme pembaruan sesuai dokumentasi.

Simpan salinan biner v48 asli dari ZIP sebelum melakukan build ulang.

Gunakan biner asli untuk pengujian upgrade.

Jangan membuat bukti upgrade palsu hanya dengan mengganti nomor versi.

PRIORITAS J — AUDIT SELURUH 118 ENDPOINT

Gunakan docs/CAKUPAN-v48.md sebagai baseline.

Prioritaskan 17 operasi yang belum memiliki bukti positif individual.

Kemudian selesaikan 81 operasi yang implementasinya masih sebagian dan 20 operasi yang pengujiannya belum lengkap.

Periksa setiap pasangan metode dan jalur API berdasarkan:

- Autentikasi.
- Otorisasi.
- Validasi input.
- Respons sukses.
- Respons kesalahan.
- Perubahan state.
- Efek penyimpanan.
- Persistensi setelah restart.
- Penanganan konflik.
- Konfirmasi tindakan sensitif.
- Integrasi frontend.
- Hasil operasi yang dapat dibaca kembali.

Tambahkan pengujian positif dan negatif untuk setiap endpoint yang belum memiliki bukti memadai.

Pengujian restart dan shutdown host hanya dilakukan dalam VM khusus sekali pakai.

Buat matriks status:

- Selesai dan teruji menyeluruh.
- Implementasi selesai tetapi pengujian sebagian.
- Implementasi sebagian.
- Belum dapat diverifikasi.

Jangan menganggap endpoint selesai hanya karena memberikan respons HTTP.

Jangan mengubah kategori status tanpa bukti implementasi dan hasil pengujian yang mendukung.

Pertahankan standar API /_core/.

Tambahkan endpoint baru hanya apabila benar-benar diperlukan dan diizinkan keputusan proyek.

PRIORITAS K — OPTIMASI PERFORMA

- RAM dan CPU idle.
- RAM ketika beberapa halaman dibuka.
- CPU ketika monitoring aktif.
- Ukuran frontend produksi.
- Jumlah permintaan jaringan.
- Frekuensi polling dan SSE.
- Penggunaan goroutine.
- Pembersihan koneksi browser.
- Penggunaan memori ketika backup besar.
- Penggunaan memori ketika restore.
- Folder berisi banyak berkas.
- Waktu startup.
- Pengujian kebocoran memori.
- Pembersihan pekerjaan dan proses yang selesai.
- Pengujian stabilitas jangka panjang apabila memungkinkan.

Uji pembukaan dan penutupan banyak tab secara berulang.

Ukur penggunaan memori puncak selama backup dan restore.

Uji lingkungan RAM terbatas apabila memungkinkan.

Bandingkan hasil dengan docs/PERFORMA-v47.md dan docs/PERFORMA-v48.md.

Jangan mengorbankan integritas data atau keamanan demi performa.

==================================================
5. PENGUJIAN WAJIB
==================================================

Lakukan seluruh pengujian yang memungkinkan secara mandiri:

- Go test seluruh paket.
- Go race test.
- Go vet.
- Vue dan TypeScript type checking.
- Build frontend produksi.
- Build Linux AMD64 dan ARM64.
- Chromium E2E desktop, tablet dan mobile.
- Pengujian API positif dan negatif.
- Autentikasi dan persistensi.
- Docker Engine dan Docker Compose nyata.
- Keenam mesin database nyata.
- Backup dan restore dengan pemeriksaan isi.
- Aplikasi multi-container.
- SMB, NFS dan multi-volume.
- Gangguan jaringan.
- Pemadaman dan reboot VM.
- systemd PID 1 nyata.
- Installer, upgrade dan uninstall.
- Regresi fitur sebelumnya.
- Perbandingan visual HTML terkunci.
- Pengukuran performa nyata.

Gunakan lingkungan pengujian terisolasi.

Jika Docker langsung tidak tersedia, gunakan QEMU Linux seperti pengujian v47 dan v48.

Jika kapasitas disk terbatas, gunakan disk virtual terpisah, sparse disk, snapshot dan pengujian bergantian.

Jika RAM terbatas, jalankan pengujian berat secara bergantian.

Jika dependensi belum tersedia, cari dan pasang dependensi yang diperlukan di lingkungan pengujian.

Jangan langsung menyerah apabila satu metode gagal. Diagnosis penyebabnya dan gunakan alternatif yang memungkinkan.

Jangan menghitung tes yang dilewati sebagai tes lulus.

Apabila perangkat fisik atau layanan eksternal tidak tersedia, tetap selesaikan implementasi yang memungkinkan dan sediakan tes integrasi siap dijalankan.

