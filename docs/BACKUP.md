# Backup v2 Night · dikunci dalam v28

Acuan utama adalah [HTML mandiri](../Home-Labs-Backup-v2-Night.html). Pertahankan ikon Backup dari Dashboard, logo aplikasi, daftar datar, tema Night, fokus keyboard dan dropdown khusus. Data contoh, waktu dan kapasitas tidak dikunci.

## Navigasi

- Dari Manajemen Server buka langsung daftar Cadangan. Header memuat kembali, Backup, Buat dan ikon setelan. Pertahankan pencarian, Urutan, dua tab Cadangan dan Jadwal, lalu ikon, nama, tanggal, ukuran dan tiga titik pada setiap baris. Filter tersedia melalui Urutan.
- Tidak ada grafik kapasitas atau nama perangkat di halaman utama. Pengaturan Backup menampung Tujuan penyimpanan, Retensi versi dan Riwayat aktivitas. Kapasitas tersedia di detail tujuan. USB dan NAS bersifat opsional. Pengaturan Backup berbeda dari Pengaturan global.
- Pilih aplikasi, database, folder, pengaturan, container atau semua sumber. Tinjau sumber, lokasi, estimasi dan opsi kompresi serta verifikasi sebelum mulai. Izinkan minimalkan progres, pantau tahap dan batalkan hanya bila aman. Unduhan HTML berupa manifest atau log JSON tanpa isi arsip.
- Jadwal harian, mingguan dan bulanan mendukung edit, jeda, aktifkan, jalankan sekarang dan hapus tanpa menghapus cadangan. Retensi awal tujuh versi untuk jadwal baru dapat diubah. Simulasi menggunakan WIB selama halaman terbuka. Jadwal produksi berjalan di server dengan zona waktu eksplisit.

## Kepemilikan dan pemulihan

Tujuan lokal awal adalah `/HOME/backup/`. Gunakan subfolder `applications/`, `database/`, `containers/`, `files/` dan `settings/`. Bedakan arsip database dari data aktif di `/HOME/database/`. Jangan ikut mencadangkan pohon tujuan atau menghitung ulang layanan bawaan. Lindungi arsip dari Files dan penghapusan instalasi. Penyimpanan lokal pada drive sumber tidak melindungi dari kerusakan drive. Pertahankan salinan terverifikasi di perangkat terpisah.

Tampilkan versi, integritas dan proteksi. Tahan penghapusan versi dilindungi atau versi terverifikasi terakhir. Bersihkan versi lama sesuai cakupan jadwal setelah versi baru lolos verifikasi. Uji kelayakan sebelum pemulihan. Utamakan salinan baru, jelaskan dampak timpa, minta konfirmasi nama dan validasi izin serta identitas volume di server. Jangan membuka kembali setup. Ikuti [pemulihan listrik](PEMULIHAN-LISTRIK.md) dan [kontrak Backup](ENDPOINT-BACKUP-v2.md). Data lokal hanya untuk demo.

## Uji penerimaan

Uji pencarian kosong, menu dekat tepi, fokus saat kembali, volume offline atau penuh, duplikasi jadwal, integritas gagal, pengguna tanpa izin, retensi dengan versi terlindungi, konfirmasi salah, pergantian mount dan mati listrik saat operasi. Uji pemulihan nyata di lingkungan terpisah sebelum produksi.

## Integrasi [Settings v2 Night](SETTINGS.md) · v29

Sakelar notifikasi global mengatur peringatan di Dashboard. Tujuan, retensi dan aktivitas tetap dikelola melalui Pengaturan Backup.

## Arsip v43

Cadangan ZIP Files dan aplikasi mempertahankan subfolder kosong. Arsip lama tanpa entri direktori tetap dapat dibaca. Pemeriksaan menolak duplikasi jalur, tabrakan antara nama folder dan berkas, symlink, jalur keluar, nama yang tidak dinormalisasi dan entri direktori berisi data. Saat verifikasi sebelum publikasi, permintaan pembatalan diperiksa untuk setiap entri dan selama penyalinan blok.

## Hari jadwal mingguan

Pilih Frekuensi, Mingguan lalu Hari. Semua nama hari dari Senin hingga Minggu tersedia. Jadwal lama tanpa hari tetap memakai Senin. Jam mengikuti WIB. Jadwal bulanan tetap pada tanggal 1. Server menolak pengulangan jadwal mingguan pada sumber, hari dan jam yang sama. Jeda tanpa perubahan jadwal tetap tersedia saat sumber tidak dapat dibaca. Aktivasi kembali memeriksa sumber.

## Pemulihan data aplikasi v44

1. Hentikan layanan pemakai sebelum dependensi melalui Container. Buat cadangan aplikasi ketika semua layanan berhenti dari panel. Cadangan container hanya menyimpan konfigurasi.
2. Pilih Pulihkan data aplikasi. Berikan nama baru untuk salinan, misalnya `sebelum_pulih`. Siapkan ruang untuk ZIP lokal dan hasil ekstraksi. Hindari perubahan data, mount atau status Docker dari proses lain.
3. Periksa tujuan, ketik ID cadangan dan verifikasi ulang administrator. Rencana berlaku dua menit. Panel memeriksa ulang sesi sebelum pertukaran. Arsip besar dapat melampaui masa verifikasi dan dibatalkan sebelum perubahan.
4. Periksa `/HOME/<aplikasi>/data` serta `/HOME/restore/sebelum_pulih/data`. Hanya isi data yang dipertukarkan. Konfigurasi aktif dipertahankan. Mulai dependensi dahulu kemudian layanan utama setelah memeriksa hasil. Jaga kerahasiaan kedua salinan dan arsip.

Syarat penerapan langsung mencakup instalasi yang sama, ID container, label, konfigurasi Compose, lokasi bind, catatan pemulihan serta volume yang cocok. Sistem berkas harus mendukung RENAME_EXCHANGE. Mode biasa dan pemilik numerik disimpan. Hak khusus, tautan keras, atribut tambahan, UID/GID yang tidak dapat diterapkan, instalasi database mandiri dan arsip lama tidak memenuhi syarat penerapan langsung. Tautan simbolik ditolak saat pencadangan. Ekstraksi terpisah tetap tersedia untuk ZIP yang valid.

Bila listrik terputus antara penukaran direktori dan pencatatan identitas baru, jangan menyalakan layanan atau mengulang operasi secara otomatis. Amankan kedua direktori. Cocokkan isi, pemilik, volume, manifest dan jurnal sebelum menentukan salinan yang benar. Pemulihan transaksi terputus masih perlu operator.

## Retensi dan riwayat v45

Di Pengaturan Backup pilih Tujuan penyimpanan, Retensi versi atau Riwayat aktivitas. Perubahan jumlah versi awal berlaku untuk jadwal baru. Jadwal lama bisa dibuka satu per satu tanpa mengubah yang lain. Nilai awal instalasi lama tetap tujuh. Proteksi manual dan salinan dengan checksum berbeda berada di luar jatah versi sehat. Salinan yang berubah tetap memerlukan pemeriksaan manual dan dapat memakai ruang penyimpanan.

Saat menyalin dan memeriksa ZIP, panel dapat memperlihatkan hitungan byte per tahap. SQLite dan ekspor server yang berukuran belum diketahui tetap menampilkan tahap saja. Tahap publikasi tidak bisa dibatalkan. Panel tidak mengganti cadangan yang sedang dipakai.

Untuk pemulihan data aplikasi yang terputus lihat [prosedur v45](PEMULIHAN-LISTRIK.md). Catatan identitas yang cocok sekarang dapat diperbaiki tanpa pertukaran ulang.

## Pemulihan folder v46

Mode files dan ekstraksi ZIP terpisah menerima Prefer respond-async. Volume tujuan harus cukup untuk menampung salinan ZIP beserta hasil ekstraksi. Server memverifikasi salinan privat, menolak konflik jalur, menyinkronkan berkas dan direktori anak lebih dahulu lalu menerbitkan folder tanpa mengganti tujuan yang ada. Pembatalan diperiksa selama penyalinan dan ekstraksi serta sebelum penerbitan. Pemeriksaan digest yang sedang berlangsung dapat menunda pembatalan. Jika jurnal terputus, periksa folder tujuan dan direktori .restore- dalam restore. Jangan menghapus data atau mengulangi otomatis. Impor database, pemulihan SQLite, preferensi dan pertukaran data aplikasi masih sinkron.

## Pekerjaan dan tujuan v47

Pemulihan preferensi mendukung antrean seperti Files dengan Prefer: respond-async. Periksa status akhir sebelum memuat ulang. Pembatalan hanya berlaku sebelum fase penerapan. Batas sesi berbeda perlu disamakan melalui Settings, dan nilai Light warisan dikonversi ke Night. Salinan sebelumnya tetap berada di state privat. Aksi uji tujuan memeriksa tulis, sinkronisasi, baca dan penghapusan berkas sementara. Penggantian nama ke nama yang sudah dipakai ditolak tanpa membedakan huruf besar dan kecil. Penghapusan versi ZIP lokal menyinkronkan direktori sesudah melepas arsip dan metadata yang tidak memiliki salinan lain. Jika sinkronisasi gagal, periksa isi aktual sebelum mengulang.

## Pemulihan v48

SQLite memerlukan nama baru tanpa berkas utama, penanda kepemilikan atau sidecar yang sudah ada. Jalur asinkron memeriksa sesi dan sumber sebelum publikasi. VACUUM INTO berjalan sampai tahap pemeriksaan berikutnya. Impor database menyalin arsip terverifikasi ke direktori privat, memeriksa profil dan sesi kembali sebelum memanggil mesin. Bila mesin menolak sebagian operasi, periksa target baru sebelum mencoba lagi.

Pemulihan aplikasi memerlukan layanan berhenti dan verifikasi admin yang masih berlaku menjelang pertukaran. Salinan lama berada di /HOME/restore sesuai nama konfirmasi. Setelah pekerjaan selesai periksa isi dan nyalakan layanan dari panel. Status interrupted meminta pemeriksaan manual. Jangan mengulang pertukaran direktori atau impor hanya berdasarkan status jurnal.
