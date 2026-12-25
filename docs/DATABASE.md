# Database · Keputusan Home Labs v26

**Dikunci pada 19 Desember 2026.** Struktur penyimpanan, pembagian fungsi, alur dan arah visual di bawah menjadi acuan. Tampilan Database v1.2 Night dan seluruh logo terbaru dikunci. Belum ada koneksi database produksi.

## Penyimpanan

Gunakan `/HOME/database/<NamaInstalasi>/` untuk setiap instalasi baru mesin mandiri. Huruf kapital pada HOME dan huruf kecil pada database wajib dipertahankan. Nama default mengikuti mesin. Nama instalasi kedua dapat diberi akhiran seperti MariaDB-2. Nama database logis yang dibuat di dalam server tidak menentukan folder host.

| Jenis | Contoh lokasi |
|---|---|
| MariaDB utama | `/HOME/database/MariaDB/` |
| MariaDB kedua | `/HOME/database/MariaDB-2/` |
| MySQL | `/HOME/database/MySQL/` |
| PostgreSQL | `/HOME/database/PostgreSQL/` |
| MongoDB | `/HOME/database/MongoDB/` |
| Redis | `/HOME/database/Redis/` |
| SQLite mandiri | `/HOME/database/SQLite/website.db` |
| Database bawaan Nextcloud | `/HOME/Nextcloud/data/db/` |
| SQLite bawaan Qucloud, contoh | `/HOME/Qucloud/data/qucloud.db` |
| Alat pengelola seperti Adminer | `/HOME/Adminer/` |

- Mesin dalam container memiliki `compose.yaml`, `config/` dan `data/` di bawah folder instalasinya. Mesin mengatur sendiri isi data. Membuat database qucloud dan wordpress pada MariaDB yang sama tidak membuat dua instalasi atau dua container.
- SQLite mandiri berupa berkas dalam folder SQLite yang dikelola Home Labs. Saat memilih Buat SQLite, isi nama, pratinjau lokasi, periksa duplikasi lalu buat berkas. Tanpa Compose, port, akun server atau password server. Cadangkan nama SQLite untuk folder ini.
- Pertahankan data bawaan di folder privat aplikasi pemilik. Database eksternal hanya memiliki profil koneksi. Tidak dibuat folder data lokal untuk server eksternal.
- Terapkan aturan pada instalasi baru yang teridentifikasi dari templat atau rencana deploy tervalidasi. Untuk Custom dan impor, pastikan jenis dan pemilik sebelum menentukan lokasi. Jangan mengandalkan nama tampilan. Lindungi seluruh pohon `/HOME/database/` dari Files, termasuk pencarian dan URL langsung. Cadangkan nama database pada akar HOME. Jangan ambil alih folder yang sudah ada atau mengikuti symlink.
- Pertahankan lokasi instalasi lama berdasarkan registri, tanpa migrasi otomatis. Saat uninstall hanya hapus milik instalasi terkait. Jangan hapus direktori induk, database bersama, SQLite mandiri atau backup independen. Jika mesin masih dipakai, tampilkan dependensi dan tahan penghapusan sampai hubungan diselesaikan.

## Pembagian menu

Aplikasi memasang mesin dan alat pengelola. Container mengatur proses, pembaruan, log dan sumber daya. Database mengatur koneksi, database logis, pengguna dan izin. Backup mengatur pencadangan serta pemulihan. Tautan lintas menu membawa konteks instalasi yang dipilih.

## Daftar utama

Ikuti [Container Night](../Home-Labs-Container-v2.3-Night.html) dan ikon [Katalog](../Home-Labs-Katalog-v10.3-Night.html). Buka dari ikon Database di Manajemen Server. Gunakan grafit #111419, pencarian #1b1f25, dropdown #252a31, biru #86b9ff, mint #5ed8b0 serta font, ukuran dan jarak acuan.

- Header kembali, ikon, Database, + Tambah. Sediakan Instal mesin, Hubungkan server dan Buat SQLite. Instal mesin membuka kategori Database di Aplikasi.
- Pencarian, Urutan dan filter Semua, Terhubung, Terputus dengan jumlah. Tampilkan mesin terdeteksi yang belum diautentikasi sebagai Perlu koneksi di Semua. SQLite lokal berstatus Tersedia di Semua. Berikan petunjuk jika daftar kosong, hasil pencarian kosong atau koneksi gagal.
- Satu baris per instalasi atau koneksi. Kelompokkan berkas SQLite mandiri dalam satu baris. Tampilkan ikon, nama unik, mesin atau pemilik, jumlah database atau berkas jika diketahui, status dan tiga titik. Jangan tampilkan angka nol saat jumlah belum diketahui. Tanpa kartu berulang atau grafik CPU dan RAM.
- Ketuk baris untuk detail penuh. Menu tiga titik memuat Kelola, Informasi koneksi, Uji koneksi, Buka Container dan Pengaturan sesuai kemampuan. Hilangkan tindakan yang tidak berlaku. Gunakan dropdown khusus bersudut 8 px, dukung Escape, ketuk luar, navigasi keyboard dan fokus kembali. Jaga posisi gulir dan filter saat kembali. Pada HP gunakan dua baris informasi, label status tetap terbaca. Hindari hover menetap pada layar sentuh.

## Detail dan alur MariaDB

1. Deteksi instalasi dari registri. Pisahkan status proses dari keberhasilan autentikasi. Jika perlu, minta koneksi pengelola dan uji terlebih dahulu. Bedakan akun Home Labs, akun pengelola mesin dan akun aplikasi.
2. **Database** menjadi tab awal. Tampilkan nama, ukuran, jumlah pengguna dan pemilik. Sediakan + Database, informasi, kelola pengguna, koneksi, ekspor, impor, pintasan Backup dan hapus. Lindungi database sistem. Untuk hapus, tampilkan dampak dan cocokkan nama yang diketik.
3. **Buat database** memakai layar ringkas berurutan. Isi nama seperti qucloud. Simpan charset dan collation di Lanjutan khusus mesin yang mendukung. Pilih buat pengguna baru, gunakan yang ada atau atur nanti. Untuk akun baru tawarkan qucloud_user, generator password, tampil atau sembunyikan, salin dan akses internal. Pilih Baca saja, Baca dan tulis, Kelola database ini atau Kustom. Batasi izin ke sasaran. Tinjau, buat, lalu tampilkan hasil koneksi dan tindakan Salin konfigurasi, Uji koneksi, Selesai. Tangani nama ganda dan kegagalan tanpa melaporkan keberhasilan palsu.
4. **Pengguna** menampilkan akun, cakupan dan izin. Tambah, ubah hak, reset password dan cabut akses dengan konfirmasi. Rahasia baru tampil hanya saat dibuat atau direset. Setelah itu gunakan placeholder pada salinan ENV dan URI. Jangan simpan rahasia di browser, URL halaman, riwayat atau log.
5. **Koneksi** menampilkan host, port, database, username, format ENV atau URI dan uji koneksi. Default Internal Docker, misalnya mariadb:3306 jika jaringan bersama tersedia. Tampilkan LAN, Tailscale atau eksternal hanya bila dikonfigurasi. Jangan membuka port otomatis. Bedakan alamat layanan dari rute REST Home Labs.
6. **Pengaturan** memuat identitas, pemilik, lokasi baca saja, pengaturan profil koneksi dan pintasan Container atau alat terpasang yang kompatibel. Memutus profil tidak menghapus data.

## Perbedaan mesin dan integrasi

- MariaDB dan MySQL memakai database, akun dan hak akses. PostgreSQL memakai database, schema, role dan kepemilikan. MongoDB memakai database, koleksi, database autentikasi dan role. Redis memakai key, ACL, memori dan persistensi. Jangan memaksakan form SQL yang sama.
- SQLite memakai daftar berkas, lokasi, pemilik, tabel, impor dan ekspor. Tampilkan berkas bawaan terdaftar dengan pemiliknya dan lindungi dari penghapusan bebas. Sembunyikan tab pengguna dan endpoint jaringan.
- Jika templat mendukung, tawarkan mesin kompatibel yang ada, mesin terpisah atau server eksternal. Untuk mesin bersama, buat database dan akun unik per aplikasi dengan hak minimum setelah tinjauan. Gunakan Adminer, phpMyAdmin atau pgAdmin 4 yang sudah terpasang untuk tugas lanjutan sesuai mesin.
- Gunakan [nama endpoint](PENAMAAN-API.md#database) dan [kontrak teknis](KONTRAK-API.md#database-v26). HTML hanya mensimulasikan operasi.

## Alur v26

Buka [Database v1.2 Night](../Home-Labs-Database-v1.2-Night.html). Daftar utama memuat **sumber**. Satu sumber dapat berupa mesin terdaftar, profil eksternal atau kumpulan berkas SQLite. Tab Database menampilkan objek di dalam sumber itu.

1. **Temukan mesin.** Backend membaca registri instalasi. Proses berjalan tidak menjamin akses. Jika belum terhubung, uji akun pengelola mesin lalu simpan profil bila berhasil. Pasang lewat Aplikasi hanya jika perlu mesin baru.
2. **Buat database logis.** Pilih MariaDB yang sudah terhubung → + Database baru → masukkan `qucloud`. Lanjutan mengatur charset dan collation. Server memeriksa nama, kemampuan mesin, akses dan konflik.
3. **Tentukan akun.** Buat `qucloud_user` dengan password sendiri atau generator, pilih pengguna yang tersedia, atau atur nanti. Akses awal Internal Docker dengan jaringan bersama. Batasi hak baca/tulis ke `qucloud`. Akun lama tidak direset. Jika memilih nanti, jangan membuat akun atau menyatakan koneksi aplikasi siap.
4. **Tinjau dan buat.** Periksa mesin, target, akun, jalur akses dan hak. Konfirmasi sekali. Cek hasil sebelum memperbarui jumlah. Nama ganda atau kegagalan izin tidak boleh menghasilkan pesan sukses. Jika sebagian langkah berhasil, tampilkan apa yang tersisa dan langkah pemulihan.
5. **Hubungkan aplikasi.** Salin ENV atau URI dari hasil, lalu uji sebagai pengguna aplikasi. Setelah Selesai, hanya tampilkan placeholder. Contoh alamat layanan adalah `mariadb:3306` di jaringan Docker bersama. LAN, Tailscale dan eksternal masing-masing memiliki alamat dan port sesuai konfigurasi yang sudah ada.
6. **Bedakan dampak.** Memutus profil hanya melepas kredensial tersimpan. Mencabut akses hanya menghapus hak pada target. Menghapus database logis memerlukan konfirmasi nama dan pemeriksaan dependensi. Uninstall mesin tetap melalui instalasi dengan rencana penghapusan terpisah.

Dalam contoh ini `/HOME/database/MariaDB/` tetap sama. Mesin mengatur isi `data/`. Tidak ada folder host `/HOME/database/qucloud/`, port tambahan atau container kedua. MariaDB yang dibundel Nextcloud tetap di `/HOME/Nextcloud/data/db/`.

### Batas kemampuan

| Mesin | Objek dan izin |
|---|---|
| MariaDB, MySQL | Database, akun, cakupan host, charset, collation dan hak pada satu target |
| PostgreSQL | Database, schema, role dan pemilik yang diverifikasi |
| MongoDB | Database, koleksi awal, database autentikasi dan role |
| Redis | Key, tipe, TTL dan ACL berbatas pola key. Tidak menjalankan pembuatan database SQL |
| SQLite | Berkas mandiri, tabel dan pemilik. Tanpa profil jaringan, port, username atau password server. Berkas bawaan terlindungi |

### Pemeriksaan penerimaan

Uji nama ganda, dua permintaan bersamaan, pengulangan setelah putus koneksi, kegagalan pemberian hak, reset password, akses lintas sumber, proteksi database sistem, pemulihan backup dan larangan pembukaan port otomatis. Uji juga pembuatan SQLite tanpa Docker. Kriteria produksi ini belum diuji terhadap server nyata.

## Verifikasi sebelum produksi

**Keputusan v26 Final.** Tampilan [Database v1.2 Night](../Home-Labs-Database-v1.2-Night.html), [logo](LOGO-NIGHT.md) dan [35 endpoint](PENAMAAN-API.md#database) dikunci pada 19 Desember 2026. Cakupan saat ini tidak memerlukan endpoint baru. Backup, pemulihan, pemantauan pekerjaan dan kontrol container menggunakan jalur lintas menu yang sudah ada.

| Kelompok | Jumlah | Batas |
|---|---:|---|
| Daftar dan detail sumber | 2 | GET yang sudah ada |
| Deteksi, profil dan uji koneksi | 8 | Termasuk daftar alamat layanan |
| Database logis | 6 | Validasi, pembuatan, baca dan penghapusan |
| Akun dan hak akses | 6 | Termasuk pencabutan dan reset |
| Berkas SQLite | 5 | Data mandiri dan perlindungan data bawaan |
| Key Redis | 5 | Operasi sesuai mesin |
| Impor dan ekspor | 3 | Termasuk unduhan privat |
| **Total** | **35** | **2 lama + 33 tambahan** |

### Skenario uji integrasi

Gunakan data fiktif pada instalasi uji terisolasi. Daftar ini adalah kriteria penerimaan untuk backend mendatang.

- [ ] Buat `qucloud` dan `qucloud_user`. Pastikan jumlah database bertambah satu dan jumlah container, port serta lokasi instalasi tetap sama. Uji pengguna yang sudah ada dan pilihan Atur nanti.
- [ ] Ulangi permintaan setelah koneksi putus. Pastikan tidak ada duplikasi. Uji juga dua klien yang memesan nama sama.
- [ ] Simulasikan kegagalan saat pemberian hak. Periksa hasil parsial, pastikan akun lama tetap ada dan UI tidak menampilkan sukses.
- [ ] Pastikan pengguna aplikasi hanya memperoleh akses ke target. Cabut akses pada satu database dan pastikan hak pada database lain tidak berubah. Periksa bahwa rahasia tidak tercatat dalam log, URL, riwayat atau penyimpanan browser.
- [ ] Coba putus profil dan sambungkan kembali. Data harus tetap utuh. Pastikan penghapusan yang terhalang dependensi, database sistem atau berkas bawaan ditolak.
- [ ] Pulihkan backup ke lingkungan uji dan cocokkan isi dengan data asal. Pastikan backup independen tetap tersedia sesudah penghapusan target uji.
- [ ] Uji tiap mesin sesuai kemampuan dan ulangi pemeriksaan tampilan di Android fisik, termasuk keyboard terbuka serta daftar yang digulir.

## Pemulihan v27

Ikuti [pemeriksaan setelah listrik padam](PEMULIHAN-LISTRIK.md). Kegagalan membaca penyimpanan atau status instalasi tidak boleh memicu setup ulang atau pembuatan database pengganti.

## Integrasi [Backup v2 Night](BACKUP.md) · v28

Pintasan Backup meneruskan identitas sumber terpilih. Gunakan snapshot konsisten sesuai mesin dan hindari duplikasi database bawaan.

## Pratinjau SQLite v43

Buka berkas mandiri, pilih tabel, masukkan potongan teks lalu tekan Cari. Klik nama kolom untuk mengurutkan, lalu klik lagi untuk membalik urutan. Hasil dibatasi 25 baris setiap halaman, hingga 32 kolom dan 256 karakter tampilan per nilai. Pencarian melewati BLOB. Tabel internal SQLite dikecualikan. Lihat [parameter API](CAKUPAN-v43.md).

## Pratinjau jaringan v44

Pilih menu tiga titik sumber terhubung, Kelola, lalu Tabel atau Koleksi pada database hl_. Pilih Pratinjau. Gunakan Sebelumnya dan Berikutnya untuk berpindah halaman. Hak akses mengikuti profil pengelola. Daftarkan hanya sumber tepercaya.

PostgreSQL mendukung tabel skema public. MySQL dan MariaDB memakai skema database yang dipilih. Transaksi hanya baca membatasi tampilan hingga 32 kolom dan 256 karakter per nilai. Data biner tertentu diberi label. Urutan SQL tanpa kunci tetap dapat berubah. MongoDB mengurutkan menurut _id dan menampilkan paling banyak 2048 karakter Extended JSON per dokumen. Dokumen di atas 64 KiB hanya diberi label. View dan koleksi system.* tidak didukung dalam pratinjau. Tidak ada kueri bebas atau penyuntingan data lewat jalur ini.

## Redis v45

Pada profil Redis yang terhubung pilih String, List atau Set. Gunakan nama hl_ yang valid dan nilai awal. TTL nol berarti tanpa kedaluwarsa. String memakai SET NX. List dan Set memakai WATCH serta transaksi Redis untuk menolak benturan dan memasang TTL jika dipilih. Tombol Detail memuat kembali jenis, TTL, ukuran serialisasi dan jumlah anggota bila didukung. Tampilan ukuran bukan konsumsi RAM server. Pengelolaan ACL Redis dan penyuntingan semua elemen belum lengkap.

Pilih Detail pada key lalu Periksa ACL untuk menanyakan izin GET dan SET kepada Redis. Pemeriksaan ini tidak membaca nilai, mengubah isi atau mencoba login. Hanya akun aplikasi hl_ yang ditampilkan. Hasil membatasi cakupan perintah dan key. Hasil itu tidak menjamin akun aktif, kata sandi benar atau tipe key cocok dengan GET. Gunakan pengelola yang sudah berizin ACL USERS dan ACL DRYRUN. Jika tidak tersedia, panel menampilkan kesalahan. Pembuatan dan perubahan akun ACL masih belum tersedia.

## ACL Redis v46

Gunakan Redis lokal khusus yang mendukung ACL DRYRUN dan clearselectors. Uji memakai 7.2.7. Aktifkan aclfile persisten yang dapat ditulis oleh Redis dan gunakan satu pengelola ACL eksklusif. Simpan cadangan aturan terlebih dahulu. ACL SAVE menulis seluruh aturan yang aktif di server. Jangan mengedit aclfile atau ACL dari klien lain selama perubahan. Redis dan state panel tidak mempunyai transaksi bersama.

Daftarkan endpoint loopback melalui HL_DB_ENDPOINTS, misalnya `redis@127.0.0.1:6379`. Tambahkan `HL_REDIS_ACL=1` pada lingkungan proses panel dan mulai ulang. Pengelola memerlukan ACL LIST, USERS, SAVE, SETUSER, DRYRUN dan izin koneksi yang sesuai. Buka sumber Redis lalu ACL. Isi sandi administrator panel dan kode 2FA bila aktif. Isi nama akun aplikasi, nama key persis, izin dan kata sandi aplikasi sepanjang 12–512 byte. Untuk mengubah atau mencabut, isi kembali target yang sama. Setelah pencabutan, Beri akses dapat memilih key baru. Penggantian sandi berlaku untuk koneksi baru. Tutup koneksi lama secara terpisah bila perlu.

Akun baru hanya memiliki PING dan GET, ditambah SET jika memilih tulis. Gunakan key String. Hak SET dapat mengganti tipe data. Tidak tersedia wildcard, perintah admin, beberapa target atau pengambilalihan akun yang sudah ada. Panel menyimpan sidik aturan bersama target dalam state. Bila aturan berbeda, mutasi ditolak. Jika penyimpanan gagal setelah perintah dijalankan, periksa aturan aktif, aclfile dan catatan panel secara manual sebelum mengulang. Jangan memuat ulang aturan lama tanpa meninjau perubahan lain.

## Koneksi ACL v47

Sesudah SETUSER untuk cabut akses atau ganti sandi, panel meminta Redis memutus klien pengguna terkelola dengan CLIENT KILL USER. Akun pengelola harus berwenang menjalankannya. Panel meneruskan tahap penyimpanan dengan waktu terbatas bila pemohon menutup koneksi. Kegagalan pemutusan atau penyimpanan dilaporkan. Periksa ulang koneksi, ACL aktif, aclfile dan catatan panel sebelum mengulang. Perubahan eksternal serentak dan kegagalan setelah SETUSER masih memerlukan rekonsiliasi. Tidak ada rollback otomatis yang menimpa aturan pihak lain.

## ACL Redis v48

Setelah pemeriksaan awal dan verifikasi admin, panel mengirim LIST, perubahan, pemutusan klien bila perlu, LIST dan SAVE dalam MULTI/EXEC. Panel memeriksa tanda tangan sebelum dan sesudah dengan pembacaan ulang. Tanda tangan lokal baru hanya diterbitkan sesudah sukses. Redis tidak membatalkan efek perintah sebelumnya bila SAVE gagal. Perubahan eksternal sebelum EXEC bisa terdeteksi setelah perubahan aktif terjadi. Pada 503 hentikan perubahan akun, periksa ACL aktif, klien tersambung, aclfile dan state panel secara lokal. Jangan menjalankan ACL LOAD atau menimpa berkas secara otomatis. Bandingkan salinan terakhir terverifikasi dan pastikan admin lain tidak sedang mengubah aturan.
