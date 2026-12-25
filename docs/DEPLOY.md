# Home Labs · Keputusan deploy v27

Untuk pemasangan manual dan impor Compose, ikuti [Custom Install v2](CUSTOM-INSTALL.md) termasuk `GET /_core/deployments/options`. Sebelum melanjutkan pekerjaan terputus, terapkan [urutan pemulihan listrik](PEMULIHAN-LISTRIK.md). Refresh browser hanya menyambungkan kembali tampilan ke pekerjaan yang sudah ada.

**Database v26 · 19 Desember 2026.** [Keputusan Database](DATABASE.md) mengunci alur menu dan penyimpanan. Mesin mandiri baru memakai `/HOME/database/<NamaInstalasi>/`. SQLite mandiri memakai `/HOME/database/SQLite/<nama>.db`. Pertahankan lokasi instalasi lama dan data bawaan aplikasi. Tampilan Database v1.2 Night dan seluruh logo terbaru dikunci.

**Katalog v10.3 Night · dikunci 19 Desember 2026.** [Katalog v10.3](../Home-Labs-Katalog-v10.3-Night.html) menjadi acuan untuk 28 entri serta penanda Update di aplikasi dan container. Baca [daftar aplikasi dan aturan pemeriksaan](KATALOG.md). Untuk bagian lain, pertahankan acuan sebelumnya. Ikon proyek pribadi masih sementara.

## Keputusan yang dikunci

- Jalankan Docker Engine Linux di Armbian. Gunakan plugin Docker Compose melalui backend Go untuk siklus proyek, dan Engine API dari Go untuk status dan event. Jangan berikan akses socket ke browser. Tidak perlu memasang panel tambahan.
- Sediakan tiga pintu masuk. Pasang dari katalog mengisi templat. Custom menerima image dan pengaturan manual. Impor menerima berkas Compose atau teks YAML. Ketiganya melalui pemeriksaan dan tinjauan yang sama.
- Semua data persisten milik instalasi berada di bawah satu folder privat di volume /HOME. Uninstall permanen mencakup direktori itu. Pertahankan instalasi lama tanpa migrasi otomatis.

## Acuan layar dan alur

[Pratinjau](../Home-Labs-Deploy-v6.html) memakai layar penuh dalam tema v9. Jangan tampilkan indikator teks tiga tahap. Ikuti [DESIGN.md](../DESIGN.md). Dashboard tetap menampilkan riwayat sesuai v16. Jangan membuat deretan aplikasi di atas Dashboard.

1. **Konfigurasi** — tampilkan nama, image, port host dan tujuan, protokol, folder serta kebijakan restart. Dalam produksi, tampilkan semua layanan dan volume dari templat, termasuk variabel wajib serta kolom rahasia kosong. Jangan minta port untuk layanan tanpa publikasi.
2. **Lanjut** — server memeriksa dukungan arsitektur, izin, ruang, volume, nama, sumber image, konfigurasi dan konflik port. Validasi port 1–65535 untuk setiap pemetaan, duplikasi dalam rencana, alamat bind termasuk wildcard, IPv4/IPv6 dan TCP/UDP, layanan host serta publikasi Docker. Jangan menghentikan layanan yang memakai port. Tawarkan alternatif yang sudah dicek. Pertahankan isian saat terjadi kesalahan.
3. **Ringkasan instalasi** — tampilkan ringkasan layanan, pemetaan, akses jaringan dan seluruh lokasi persisten. Perubahan masukan membatalkan pemeriksaan. Tombol Pasang menjalankan pekerjaan setelah validasi ulang di bawah kunci instalasi dan port. Hasil cek pertama tidak menjamin port tetap bebas. Jika bind gagal, kembalikan pengguna ke konfigurasi tanpa menimpa data.
4. **Progres** — sediakan halaman tersendiri untuk unduhan, persiapan, pembuatan dan pemeriksaan kesiapan. Minimalkan ke katalog. Buka lagi dari Container atau indikator progres katalog. Gunakan ID pekerjaan persisten dan event SSE untuk pemulihan setelah koneksi putus. Tampilkan Terpasang hanya setelah server mengonfirmasi. Bedakan gagal, siap, dan terpasang tetapi berhenti.

## CPU dan RAM

Gunakan [kapasitas server](KONTRAK-API.md#kapasitas-server) pada formulir dan Pengaturan. Tampilkan total, jumlah yang bisa dialokasikan dan nilai yang dipilih. Pertahankan slider CPU dengan langkah 0,25 vCPU dan RAM dengan langkah 128 MiB. Tombol minus dan plus mengikuti langkah yang sama. Tampilkan batas di ringkasan dan log. Kiri berarti Tanpa batas jika kebijakan server mengizinkan. Batas eksplisit berlaku pada container utama. Perhitungkan layanan pendamping secara terpisah.

Sesudah pengguna menyimpan, periksa penerapan batas aktual melalui backend sebelum mengubah status. Pulihkan nilai sebelumnya jika perubahan gagal. Riwayat instalasi dan statistik penggunaan tidak berubah hanya karena nilai slider berubah.

## Identitas dan lokasi

Untuk instalasi mesin mandiri, gunakan akar privat `/HOME/database/<NamaInstalasi>/` yang memuat compose.yaml, config/ dan data/. Cadangkan nama database di akar HOME dan SQLite di bawah database. Validasi setiap segmen dan kepemilikan induk. Jangan hapus induk bersama atau data milik aplikasi lain. Tahan uninstall jika masih ada aplikasi yang bergantung pada mesin. Ketentuan ini berlaku pula untuk Custom dan impor setelah jenis instalasi dipastikan.

Usulan penamaan memakai nama yang mudah dibaca dan UUID internal unik per instalasi. Jangan gunakan waktu Unix atau nama tampilan sebagai bukti kepemilikan. Contoh struktur host untuk Nextcloud berikut belum menentukan versi image atau mount internal.

    /HOME/Nextcloud/
      compose.yaml
      config/
      data/
        nextcloud/
        db/

Gunakan /HOME persis seperti itu, berbeda dari /home dan /Home. Hindari data/data. Catat UUID, nama proyek homelabs-<id>, identitas volume, direktori dan manifest sumber daya dalam registri server. Nama folder berupa satu segmen yang tervalidasi. Tolak folder yang sudah ada, nama sistem, duplikasi, tautan simbolis dan volume yang berubah. Tawarkan nama baru untuk instalasi kedua. Jangan mengambil alih data pengguna. Sembunyikan direktori privat dari Files.

Gunakan bind mount eksplisit di bawah akar instalasi untuk semua data persisten termasuk database. Peta tujuan di container mengikuti kontrak image. Periksa volume implisit image. Tolak konfigurasi yang menyimpan data persisten di luar cakupan. Image bersama, cache Docker, metadata mesin dan riwayat ringkas panel dikelola terpisah.

## Impor dan penghapusan

- Parse YAML secara terstruktur di server. Tampilkan pratinjau hasil normalisasi sebelum deploy. Jangan menjalankan berkas mentah dari pengguna. Tolak opsi yang tidak didukung, mount host eksternal, akses socket, mode privileged, sumber berkas di luar proyek dan referensi eksternal yang tidak disetujui. Jangan mengabaikan opsi diam-diam. Simpan rahasia terpisah dengan izin minimum. Jangan menampilkannya dalam log.
- Dari Container, tampilkan nama, folder absolut, data dan layanan yang akan dihapus. Minta pengguna mengetik nama lalu memilih Hapus permanen. Validasi ulang otorisasi, identitas instalasi dan volume. Hentikan proses jika kepemilikan tidak pasti atau terdapat mount bersarang.
- Hentikan dan hapus container, jaringan serta volume eksklusif yang tercatat. Sesudah pelepasan terverifikasi, bersihkan seluruh direktori instalasi termasuk berkas tersembunyi tanpa mengikuti symlink atau melintasi filesystem. Jangan menghapus /HOME, folder lain, image bersama atau backup independen. Jangan mengandalkan compose down untuk membersihkan bind mount.
- Verifikasi tidak ada residu instalasi di /HOME sebelum menyatakan berhasil. Jika ada kegagalan, pertahankan catatan kepemilikan dan tampilkan Pembersihan belum selesai dengan opsi coba lagi. Hapus registrasi aktif setelah sukses. Pertahankan riwayat 20 hasil deploy sesuai v16 tanpa data aplikasi.

## Integrasi [Backup v2 Night](BACKUP.md) · v28

Cadangkan nama backup pada akar HOME. Jangan menghapus /HOME/backup/ atau cadangan independen saat uninstall.

## Pemeriksaan startup v43

Untuk dua resep tersemat, gunakan batas keseluruhan 32 menit termasuk pengambilan image. Compose memeriksa PostgreSQL dan Redis sebelum aplikasi. Setelah Compose selesai, periksa respons HTTP 200 pada port loopback pilihan. Gunakan /api/server/ping untuk Immich dan / untuk Paperless-ngx. Hanya Paperless-ngx boleh mengikuti pengalihan HTTP ke host dan port yang sama, maksimal empat lompatan. Pemeriksaan ulang saat boot tidak memulai layanan yang sengaja dinonaktifkan.

Jika Compose gagal saat instalasi baru Immich, periksa empat layanan, label proyek dan layanan, jalur Compose, image, sumber dan tujuan mount, identitas folder, kondisi database serta Redis. Hanya proses utama yang keluar dengan kode 1 tanpa penanda OOM dan pola log yang cocok dapat dimulai ulang sekali. Dua pola yang dikenali adalah kegagalan akses tabel futo_backups_jobs disertai keluarnya API dan kegagalan pemuatan native binding disertai keluarnya microservices serta penghentian API. Periksa ulang setelah jeda. Gunakan ID container yang sama. Jangan membuat ulang container, mengubah skema, memulai ulang pendamping atau menghapus data. Tahan status Terpasang hingga pemeriksaan kesehatan dan HTTP selesai.

Kata sandi awal admin Paperless-ngx dikirim saat pemeriksaan dan konfirmasi. Jangan tampilkan kembali dalam ringkasan atau menyimpan kata sandi di penyimpanan peramban. Untuk klien lama tanpa parameter ini, gunakan rahasia acak seperti v42. Dokumen Compose di folder instalasi privat memuat rahasia dan perlu dilindungi.


Pada Paperless-ngx Docker memberi masa awal 900 detik untuk server lambat. Pemeriksaan tetap dilakukan selama masa awal. Status sehat dapat diterima segera setelah HTTP siap. Timeout curl 30 detik lebih singkat dari timeout Docker 35 detik. Port internal 8000 diperiksa melalui IPv4 loopback, lalu panel memeriksa port publikasi loopback dari sisi host.
