# Home Labs · Pemulihan setelah listrik padam

**Aturan wajib v27 · 19 Desember 2026.** Berlaku untuk penyimpanan, Docker, database dan pekerjaan latar.

## Sasaran pemulihan setelah listrik padam

Pulihkan layanan secara otomatis jika penyimpanan dan data terverifikasi. Jika kondisi belum aman, tahan penulisan dan jelaskan masalahnya. Jangan menyatakan data hilang hanya karena drive terlambat muncul. Tidak ada jaminan bebas kehilangan data akibat kegagalan listrik atau perangkat keras.

### Urutan penyalaan wajib

1. Setelah daya stabil dan perangkat menyala, baca identitas instalasi, status setup, daftar volume dan catatan pekerjaan dari penyimpanan persisten. Bila status setup hilang atau meragukan, tetap tutup Welcome dan pembuatan admin. Jalur diagnostik lokal tetap tersedia.
2. Periksa bahwa mount di `/HOME` dan setiap volume yang dibutuhkan benar-benar sesuai registri. Cocokkan sumber mount, identitas filesystem dan perangkat, tipe serta mode baca/tulis. Keberadaan folder saja tidak cukup. Jika memakai gabungan drive yang sudah dikonfigurasi di luar panel, periksa identitas gabungan, anggota dan status kesehatannya. Jangan menggabungkan, memformat, menginisialisasi ulang atau mengganti anggota otomatis.
3. Pastikan pemeriksaan terjadi sebelum Docker berkesempatan menyalakan container yang bergantung pada volume. Koordinasikan urutan boot host dengan kebijakan restart. Cegah pembuatan otomatis sumber bind yang hilang. Jangan menulis ke direktori kosong pada disk sistem jika drive data belum terpasang.
4. Jika mount terlambat, tampilkan **Menunggu penyimpanan**. Periksa kembali saat perangkat terdeteksi dan secara bertahap selama boot. Jika identitas berubah, volume rusak, hanya baca atau anggota hilang, tahan layanan terkait dan tampilkan **Perlu pemeriksaan**. Jangan menjalankan perbaikan destruktif, restore atau inisialisasi database otomatis. Layanan independen dapat berjalan jika dependensinya terverifikasi.
5. Cocokkan catatan pekerjaan persisten dengan kondisi nyata. Untuk deploy, impor, backup, pemulihan atau uninstall yang terputus, jangan mengulang efek samping tanpa pemeriksaan. Jangan melanjutkan penghapusan bila identitas atau kepemilikan meragukan. Pertahankan backup terakhir yang sudah diverifikasi.
6. Jalankan mesin database sesuai kebijakan. Tunggu pemulihan internal dan pemeriksaan kesiapan untuk data yang diharapkan. Jangan membuat database kosong pengganti. Jalankan aplikasi sesuai dependensi dan kebijakan restart. Hormati layanan yang sengaja dihentikan.
7. Verifikasi koneksi, lokasi data dan fungsi aplikasi. Tampilkan **Normal** hanya setelah layanan yang seharusnya aktif lolos pemeriksaan. Catat waktu kejadian, layanan terdampak dan tindakan berikutnya tanpa rahasia. Periksa ulang bila drive hilang saat sistem berjalan.

### Pencegahan dan pengujian sebelum produksi

- Pastikan perangkat mendukung menyala kembali setelah listrik pulih. Jika tersedia, gunakan UPS yang mencakup server dan daya drive eksternal, pemantauan baterai, serta penghentian teratur sebelum baterai habis.
- Pertahankan mekanisme durabilitas bawaan mesin. Tetapkan kebijakan persistensi Redis sesuai fungsi cache atau data penting. Simpan cadangan konsisten di perangkat terpisah dan uji pemulihan. Penyimpanan gabungan tidak menggantikan backup.
- Uji pada salinan terisolasi atau mesin virtual. Simulasikan boot normal, drive terlambat, sumber mount keliru, anggota gabungan hilang, mode hanya baca dan pemadaman selama penulisan atau deploy. Pastikan tidak ada folder pengganti, pekerjaan ganda, data tertimpa atau setup terbuka ulang.
- Sebelum menetapkan prosedur teknis, identifikasi tipe filesystem, susunan disk, metode penggabungan, lokasi data Docker, kebijakan restart, kemampuan perangkat dan UPS. Jangan berasumsi bahwa server menggunakan RAID atau jenis penyimpanan tertentu.

### Rujukan teknis

- [Kebijakan restart Docker](https://docs.docker.com/engine/containers/start-containers-automatically/)
- [Konfigurasi volume Compose](https://docs.docker.com/reference/compose-file/services/#volumes)
- [Ketahanan penyimpanan PostgreSQL](https://www.postgresql.org/docs/current/wal-reliability.html)
- [Pemantauan dan penghentian melalui UPS](https://networkupstools.org/docs/man/upsmon.html)

## Bukti penerimaan

Simpan identitas operasi, target volume, tahap terakhir dan hasil verifikasi secara persisten. Setiap tahap yang boleh diulang harus idempoten. Bila jurnal tidak terbaca, tahan operasi terkait sampai operator memeriksa keadaan sebenarnya. Jangan menghidupkan kembali sesi PTY setelah reboot.

Untuk setiap skenario uji, catat identitas mount, status layanan sebelum dan sesudah, hasil pemeriksaan integritas data, serta bukti bahwa layanan yang dihentikan manual tetap mati. Uji juga kehilangan status setup dan pemadaman saat uninstall. Ulangi boot untuk memastikan pemulihan tidak menggandakan operasi.

## Integrasi [Backup v2 Night](BACKUP.md) · v28

Verifikasi ulang identitas volume, manifest dan tahap terakhir setelah gangguan. Tahan retensi dan pemulihan sampai keadaan pasti.

## Integrasi [Settings v2 Night](SETTINGS.md) · v29

Mulai ulang dan pemadaman melalui Pengaturan memerlukan konfirmasi hostname. Setelah boot tetap periksa volume dan pekerjaan. Jangan menganggap permintaan yang terputus otomatis gagal.


## Implementasi v43

Untuk Immich, direktori cache kosong dapat diterima hanya pada jalur layanan immich-machine-learning dengan tujuan /cache, volume dan inode yang sesuai. Pemeriksaan penanda database tetap berlaku. Jika layanan utama aktif dalam rencana, catatan boot lengkap untuk Immich dan Paperless-ngx menunggu pemeriksaan HTTP lokal. Percobaan tunggal untuk kegagalan migrasi awal atau pemuatan modul native Immich hanya berjalan selama deploy baru. Jangan gunakan mekanisme tersebut untuk memutar ulang pekerjaan terputus.

## Pertukaran data yang terputus pada v45

Sebelum menukar folder, Home Labs menyimpan catatan exchange- dalam direktori state privat. Catatan mengikat nama instalasi, cadangan, volume, identitas folder, metadata dua pohon data dan sidik rencana layanan sebelum serta sesudah pertukaran. Catatan ini tidak memuat isi Compose. Selama masih ada catatan, panel tidak mengizinkan instalasi diperlakukan sebagai siap kelola.

Saat Docker serta volume sudah siap, pemeriksaan boot membaca catatan tersebut. Jika data aktif masih asli, panel mempertahankan susunan lama dan tidak melanjutkan pemulihan. Jika folder telah ditukar dan identitas cocok, panel hanya memperbarui catatan layanan. Kedua jalur memerlukan semua container milik instalasi tetap berhenti. Panel tidak menjalankan Compose, menghapus isi atau mengulangi pertukaran pada tahap ini.

Lihat Pengaturan Backup lalu Riwayat aktivitas. Jika pemeriksaan tertahan, amankan salinan state, /HOME/<aplikasi>/data dan /HOME/restore/<nama>/data secara terpisah. Pastikan volume asli dapat ditulis, Docker tersedia, label serta ID layanan sesuai dan konfigurasi tidak berubah. Jangan menghapus penanda, menimpa folder atau memaksa startup. Sidik metadata mendeteksi perubahan identitas dan atribut, sedangkan checksum ZIP memeriksa arsip. Keduanya tidak menggantikan pemeriksaan konsistensi aplikasi. Pastikan hasil sebelum menyalakan dependensi lalu layanan utama.

## Pemeriksaan v46

Cloudflare Tunnel dan Tailscale mengikuti pemeriksaan endpoint kesiapan loopback sesudah layanan aktif. Status boot belum lengkap bila port instalasi tidak valid atau endpoint belum menjawab 200. Ketentuan layanan yang sengaja dihentikan tetap berlaku. Jurnal berjalan yang ditemukan saat startup menjadi interrupted dan tidak dapat dibatalkan. Periksa salinan sementara dan hasil penerbitan sebelum tindakan manual. Uji rekonsiliasi direktori sementara tidak setara dengan pemutusan listrik.

## Pengaman boot v47

Sebelum menerima kesiapan dependensi atau menyalakan layanan yang berhenti saat boot, panel memeriksa HOME, integritas bind utama dan ekstra, mode tulis, blok tersedia dan inode jika dilaporkan. Pemeriksaan diulang sesudah jurnal percobaan disimpan sebelum POST start. Jika prasyarat belum terpenuhi, panel menahan dependensi. Hasil statfs sesaat tidak menjamin kapasitas transaksi berikutnya. Perintah start yang sudah dikirim dengan hasil ambigu tidak otomatis diulang. Restart Engine dalam boot yang sama dan penghentian manual eksternal belum sepenuhnya dapat dibedakan.

## Identitas Docker v48

Untuk socket lokal /run/docker.sock dan /var/run/docker.sock, panel membaca /run/docker.pid dan waktu mulai proses dockerd di /proc. PID yang sama dengan waktu mulai berbeda menghasilkan pemeriksaan baru. Pemeriksaan ulang tidak memulai layanan dengan Enabled false atau dependensi belum siap. Saat pertama kali beralih dari rencana yang hanya berisi ID boot yang sama, panel mencatat identitas proses tanpa memaksa start. Bila /proc disembunyikan, nama proses tidak dikenali atau socket berbeda, deteksi terbatas pada boot Linux. Perubahan melalui CLI lain tidak tercatat sebagai niat pengguna di panel. Periksa layanan yang dikelola di luar panel sebelum menggunakan pemulihan otomatis.
