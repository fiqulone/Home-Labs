# Home Labs · Linux AMD64 dan ARM64

[Rilis terbaru](https://github.com/fiqulone/Home-Labs/releases/latest) menyediakan ZIP per arsitektur dan SHA256SUMS. Installer mendeteksi arsitektur server. Gunakan hanya di LAN tepercaya.

Untuk rilis perbaikan, naikkan `RELEASE_VERSION` di `install.sh` (misalnya `1.1.0` → `1.1.1`), commit, lalu kirim tag yang sesuai (`v1.1.1`). GitHub Actions memeriksa kecocokan tag dan membuat kedua ZIP. Nomor build internal panel tetap terpisah.

## Catatan lama v56 · Paket uji Linux

Immich dihapus permanen. Qucloud native menggantikannya dengan setup nama/email/kata sandi admin, storage otomatis lokal, dan migrasi .qcmig dari VPS. WireGuard berjalan native dari proyek Network Server, bukan kontainer. Lihat [NATIVE.md](docs/NATIVE.md) dan [UJI-v56](docs/UJI-v56.md).

# Home Labs v52 · Paket uji Linux

[Pemasangan](MULAI.md) · [Uji](docs/UJI-v52.md) · [Modul dan 27 resep](docs/AUDIT-FITUR-v52.md) · [118 operasi](docs/CAKUPAN-v52.md) · [Performa](docs/PERFORMA-v52.md) · [Visual](docs/visual-v52/README.md) · [30 pekerjaan](docs/SISA-PEKERJAAN-v52.md)

Batas CPU dan RAM dibaca per layanan. Saat kembali ke versi lama, periksa ulang batas lewat Docker karena versi lama hanya membaca satu pasangan nilai. Gunakan lingkungan terisolasi.

# Home Labs v51 · Paket uji Linux

[Pemasangan](MULAI.md) · [Uji](docs/UJI-v51.md) · [Modul dan 27 resep](docs/AUDIT-FITUR-v51.md) · [118 operasi](docs/CAKUPAN-v51.md) · [Performa](docs/PERFORMA-v51.md) · [Visual](docs/visual-v51/README.md) · [30 pekerjaan](docs/SISA-PEKERJAAN-v51.md)

Pemulihan draf yang terputus sebelum menjalankan layanan. Draf lama disimpan terpisah bila identitasnya sesuai. Uji ulang di lingkungan terisolasi sebelum penggunaan operasional.

# Home Labs v50 · Paket uji Linux

[Pemasangan](MULAI.md) · [Uji](docs/UJI-v50.md) · [Modul dan 27 resep](docs/AUDIT-FITUR-v50.md) · [118 operasi](docs/CAKUPAN-v50.md) · [Performa](docs/PERFORMA-v50.md) · [Visual](docs/visual-v50/README.md) · [30 pekerjaan](docs/SISA-PEKERJAAN-v50.md)

Pemulihan Docker melalui socket khusus, batas per layanan Custom dan penanda konflik port. Uji dengan data sementara. [Cara mengulang uji VM](tests/vm50/README.md). Versi sebelumnya dicatat sebagai riwayat.

# Home Labs v49 · Paket uji Linux

[Pemasangan](MULAI.md) · [Uji](docs/UJI-v49.md) · [Modul dan 27 resep](docs/AUDIT-FITUR-v49.md) · [118 operasi](docs/CAKUPAN-v49.md) · [Performa](docs/PERFORMA-v49.md) · [Visual](docs/visual-v49/README.md) · [30 pekerjaan](docs/SISA-PEKERJAAN-v49.md)

Lanjutan v48 untuk lingkungan uji terisolasi. Files mencari dan mengurutkan nama di server. Custom menerima beberapa bind, layanan utama dan ikon. Installer mendukung pemulihan biner lama. Digest tetap. Riwayat sebelum v49 ada di bawah.

# Home Labs v48 · Paket uji Linux

[Pemasangan dan upgrade](MULAI.md) · [Uji](docs/UJI-v48.md) · [Modul dan 27 resep](docs/AUDIT-FITUR-v48.md) · [118 operasi](docs/CAKUPAN-v48.md) · [Performa](docs/PERFORMA-v48.md) · [42 perbandingan](docs/visual-v48/README.md) · [30 pekerjaan terbuka](docs/SISA-PEKERJAAN-v48.md)

Pembaruan dari v47 menambahkan paginasi Files, formulir beberapa layanan, pemulihan asinkron, pemeriksaan ACL Redis dan pendeteksian restart Docker lokal. HTML acuan dan digest tetap. Gunakan data terpisah di lingkungan uji. Pemulihan seluruh stack vendor, kesetaraan tampilan dan perangkat fisik belum terverifikasi. Bagian versi sebelumnya merupakan riwayat.

# Home Labs v47 · Paket uji Linux

[Pemasangan dan upgrade](MULAI.md) · [Hasil uji](docs/UJI-v47.md) · [Audit modul dan resep](docs/AUDIT-FITUR-v47.md) · [118 operasi](docs/CAKUPAN-v47.md) · [Performa](docs/PERFORMA-v47.md) · [Perbandingan visual](docs/visual-v47/README.md)

Lanjutan v46 dengan Go, Vue dan API Opsi B. Panel memakai Night, termasuk saat browser atau state lama menyimpan Light. Perubahan mencakup pemeriksaan kapasitas sebelum pemulihan container, pemutusan koneksi ACL Redis, pemulihan preferensi di latar, pengujian tulis tujuan cadangan dan upgrade dari v46. Digest Docker dan HTML terkunci tetap sama. Gunakan pada lingkungan uji dengan cadangan terpisah. Pengujian belum mencakup semua operasi produksi.

# Home Labs v46 · Paket uji Linux

[Pemasangan dan upgrade](MULAI.md) · [Pengujian](docs/UJI-v46.md) · [Matriks fitur](docs/AUDIT-FITUR-v46.md) · [118 operasi](docs/CAKUPAN-v46.md)

Paket ini meneruskan v45. Gunakan biner sesuai arsitektur dan uji dengan data terpisah dahulu. Pengelolaan ACL Redis lokal perlu diaktifkan secara eksplisit. Pemulihan arsip ke folder baru dapat dipantau dan dibatalkan sebelum penerbitan. Status boot konektor menunggu pemeriksaan HTTP. Panel mempertahankan ruang indikator kapasitas ketika HOME belum tersedia. Baca batas validasi sebelum menggunakan server utama.

## Riwayat paket

# Home Labs · v45

Paket uji lanjutan dari v44 untuk Linux AMD64 dan ARM64. [Panduan pemasangan dan upgrade](MULAI.md) · [pengujian](docs/UJI-v45.md) · [matriks fitur](docs/AUDIT-FITUR-v45.md) · [118 operasi](docs/CAKUPAN-v45.md) · [perbandingan layar](docs/visual-v45/README.md).

Pemulihan data aplikasi kini menyimpan identitas kedua folder sebelum pertukaran. Setelah gangguan, pemeriksaan hanya memperbaiki catatan bila susunannya dikenali. Layanan tetap berhenti. Pengaturan Backup memisahkan tujuan, riwayat dan jumlah versi jadwal baru. Redis mendukung pembuatan String, List dan Set dari panel. Baca batas pengujian sebelum menggunakan data aktif.

## Versi sebelumnya

# Home Labs · v44

Paket uji dari v43 untuk Linux AMD64 dan ARM64. Baca [MULAI](MULAI.md), [hasil uji](docs/UJI-v44.md), [matriks](docs/AUDIT-FITUR-v44.md), [118 operasi API](docs/CAKUPAN-v44.md) dan [layar](docs/visual-v44/README.md).

Versi ini menambahkan pemulihan data aplikasi yang dihentikan melalui panel, menu koneksi dan pratinjau tabel atau koleksi pada empat mesin. Pengujian vendor memeriksa login, unggah dan unduh asli untuk Immich serta Paperless-ngx. Kedua instalasi awal berhasil tanpa restart manual di VM. Batas uji setiap fitur tercatat dalam matriks. Jangan menganggap paket ini telah terverifikasi penuh di server produksi.

## Riwayat versi sebelumnya

# Home Labs · v43

Paket uji lanjutan dari v42 untuk Linux AMD64 dan ARM64. Periksa [panduan instalasi dan upgrade](MULAI.md) serta [hasil uji](docs/UJI-v43.md) sebelum digunakan. [Matriks fitur](docs/AUDIT-FITUR-v43.md) membedakan hasil lama dan baru untuk 27 resep. Qucloud tetap Segera.

Dalam VM AMD64, Immich dan Paperless-ngx lulus pemasangan baru tanpa restart manual, pemeriksaan HTTP 200, kesehatan seluruh layanan serta pelepasan terkonfirmasi. Bukti pasang dan lepas terkumpul untuk 25 dari 27 resep sepanjang v41–v43. Cloudflare Tunnel dan Tailscale masih perlu koneksi akun uji.

Panel menunggu kesehatan layanan dan respons HTTP Immich serta Paperless-ngx. Saat gangguan migrasi awal atau pemuatan modul native Immich teridentifikasi, panel dapat memulai kembali layanan utama sekali. Paperless-ngx menerima kata sandi awal administrator di formulir. Perubahan lain meliputi pemeriksaan identitas saat deploy, pencarian dan urutan SQLite, pilihan hari untuk jadwal mingguan, pemulihan folder kosong, tombol sentuh terminal dan upgrade dari v42.

Lihat [118 operasi API](docs/CAKUPAN-v43.md) dan [perbandingan layar](docs/visual-v43/README.md). Kesiapan produksi seluruh fitur belum disahkan. Panduan versi lama berikut merupakan riwayat.

# Home Labs · v42

Paket uji Linux AMD64 dan ARM64, dikembangkan dari v41. Jalankan dari direktori hasil ekstraksi. Gunakan [MULAI](MULAI.md) untuk memasang atau memperbarui dan periksa [status 27 resep](docs/AUDIT-FITUR-v42.md), [hasil pengujian](docs/UJI-v42.md), [kontrak dan respons API](docs/CAKUPAN-v42.md) serta [progres](progress.md).

Perubahan mencakup terminal instalasi dengan jurnal dan unduhan log, pemeriksaan koneksi Cloudflare Tunnel dan Tailscale, pengaturan sumber daya Docker, validasi Compose, izin volume pgAdmin, ekspor privat database, impor dari cadangan terdaftar, pratinjau SQLite dan pemulihan ke folder Files baru. Panel tidak memasang pembaruan otomatis. Semua HTML tetap menjadi acuan desain.

## Hasil laboratorium v42

15 dari 19 resep tersisa lulus siklus pemasangan, pemeriksaan status layanan dan pelepasan di VM. Bersama delapan hasil v41, terdapat bukti untuk 23 dari 27 resep sepanjang dua versi. Immich dan Paperless-ngx belum lulus siklus lengkap panel. Cloudflare Tunnel dan Tailscale hanya diuji sampai eksekusi CLI. [Perbandingan layar](docs/visual-v42/README.md).

## Riwayat panduan

# Home Labs · v41

Paket uji Linux AMD64 dan ARM64. Mulai dari [instalasi dan upgrade](MULAI.md), [status fitur dan resep](docs/AUDIT-FITUR-v41.md), [hasil pengujian](docs/UJI-v41.md) dan [cakupan 118 operasi](docs/CAKUPAN-v41.md). Gunakan data uji terpisah. Panel memakai Go, Vue dan awalan API `/_core/`. Biner menyertakan frontend produksi. Perubahan v41 mencakup dialog, koneksi database, backup di latar belakang, perlindungan saat boot dan upgrade lokal dari v40.

## Dokumentasi versi sebelumnya

# Home Labs · v40

Lihat [installer, HTTPS, Pengaturan dan hasil uji](docs/UJI-v40.md). Mulai dengan [panduan menjalankan aplikasi Linux](MULAI.md). Periksa [cakupan implementasi](docs/CAKUPAN-v40.md) dan registrasi HOME sebelum menggunakan data. Kode dan biner lokal tersedia di paket ini. Bagian v30 berikut dipertahankan untuk pratinjau desain dan dokumentasi awal.

# Home Labs · Paket proyek v30

## Mulai di sini · v30

Baca [progress.md](progress.md) untuk posisi terakhir dan langkah berikutnya, lalu ikuti [AGENTS.md](AGENTS.md) dan [aturan kode](docs/ATURAN-KODE.md). Gunakan [pemeriksa komentar](tools/cek-komentar.sh) dan [pemeriksa progres](tools/cek-progress.sh) saat mengembangkan proyek. Alat hanya membantu verifikasi. Tidak ada instalasi otomatis atau perubahan arsitektur produksi.

## Baru di v29 · 19 Desember 2026

Buka [Settings v2 Night](Home-Labs-Settings-v2-Night.html) untuk mencoba Pengaturan tanpa pencarian. [Desain dan alur](docs/SETTINGS.md) serta [11 endpoint tambahan](docs/ENDPOINT-Settings-v2.md) sudah dikunci. Seluruh pratinjau tetap memakai data simulasi. Gunakan data dummy saja.

## Baru di v28 · 19 Desember 2026

Buka [Backup v2 Night](Home-Labs-Backup-v2-Night.html) untuk simulasi cadangan dan jadwal. [Aturan Backup](docs/BACKUP.md) dan [18 endpoint tambahan](docs/ENDPOINT-BACKUP-v2.md) telah disetujui.

## Yang dikunci pada 19 Desember 2026

Ekstrak ZIP lalu buka HTML pilihan di tabel acuan utama. Setiap pratinjau berjalan sendiri dengan data simulasi. Paket ini berisi desain dan spesifikasi. Terminal HTML tidak menjalankan perintah di server.

- [Terminal Server v2.1 Night](docs/TERMINAL.md) memakai opsi A, Local PTY. Pengguna yang berizin masuk lewat sesi Home Labs tanpa login SSH.
- [Custom Install v2](docs/CUSTOM-INSTALL.md) menjadi acuan untuk pemasangan manual dan impor Compose. Satu rute tambahan disetujui, `GET /_core/deployments/options`.
- [Pemulihan setelah listrik padam](docs/PEMULIHAN-LISTRIK.md) menetapkan urutan pemeriksaan penyimpanan, pekerjaan, database dan aplikasi. Pengujian pada host diperlukan sebelum produksi.

## Keputusan sebelumnya

**Database v26 · 19 Desember 2026.** [Keputusan Database](docs/DATABASE.md) mengunci alur menu dan penyimpanan. Mesin mandiri baru memakai `/HOME/database/<NamaInstalasi>/`. SQLite mandiri memakai `/HOME/database/SQLite/<nama>.db`. Pertahankan lokasi instalasi lama dan data bawaan aplikasi. Tampilan Database v1.2 Night dan seluruh logo terbaru dikunci.

## Mulai dari Database

Buka [Database v1.2 Night](Home-Labs-Database-v1.2-Night.html) setelah mengekstrak ZIP. Pilih MariaDB → + Database baru → ketik `qucloud` → Lanjut → periksa `qucloud_user` → Buat password → Lanjut → Buat. Salin ENV atau URI sebelum menekan Selesai. Gunakan data fiktif. Tidak ada container baru, koneksi nyata atau penyimpanan permanen.

[Baca alur operasional](docs/DATABASE.md#alur-v26), [daftar endpoint](docs/PENAMAAN-API.md#database) dan [contoh permintaan](docs/KONTRAK-API.md#database-v26). **35 endpoint Database dikunci** termasuk dua GET lama dan 33 tambahan. Seluruh nama serta metode sudah disetujui. Lihat [inventaris logo](docs/LOGO-NIGHT.md) dan [uji penerimaan](docs/DATABASE.md#verifikasi-sebelum-produksi). HTML dapat dicoba tanpa backend. Semua pratinjau berdiri sendiri dan tidak berbagi status.

**Katalog v10.3 Night · dikunci 19 Desember 2026.** [Katalog v10.3](Home-Labs-Katalog-v10.3-Night.html) menjadi acuan untuk 28 entri serta penanda Update di aplikasi dan container. Baca [daftar aplikasi dan aturan pemeriksaan](docs/KATALOG.md). Untuk bagian lain, pertahankan acuan sebelumnya. Ikon proyek pribadi masih sementara. Buka tab Update untuk simulasi atau Laporan Docker untuk membaca JSON dari alat opsional di folder tools.

**Container v2.3 Night · dikunci 19 Desember 2026.** Buka [Container](Home-Labs-Container-v2.3-Night.html) untuk mencoba pencarian, filter status, Urutan dan menu tiga titik. Ketuk satu layanan untuk membuka detail. Pilih Aplikasi terpasang untuk mengelola instalasi secara keseluruhan. Data, kontrol layanan dan terminal hanya simulasi. Seluruh HTML lama tetap utuh.

**Standar API Opsi B · 19 Desember 2026.** Awalan resmi backend adalah `/_core/` untuk REST, SSE dan WebSocket. Baca [daftar metode dan jalur wajib](docs/PENAMAAN-API.md) sebelum implementasi. Contoh halaman Login adalah `/login` dan formulir mengirim `POST /_core/login`. Nama rute versi sebelumnya telah diselaraskan. Standar penamaan v22 tetap berlaku.

**Glass v5 disetujui pada 19 Desember 2026.** Versi v21 mengunci desain Welcome, pembuatan akun administrator dan Login. [Alur autentikasi](docs/AUTENTIKASI.md) dari v20 tetap berlaku. Semua acuan HTML terdahulu tetap utuh.

## Pratinjau autentikasi

1. Ekstrak ZIP dan buka [Welcome dan Setup Administrator](Home-Labs-Welcome-Admin-Glass-v5.html) di browser. Tekan **Mulai setup** dan buat akun contoh. Setelah pesan sukses muncul, masukkan kembali username dan kata sandi di Login untuk membuka Dashboard demo.
2. Untuk menguji Login secara terpisah, buka [Login mandiri](Home-Labs-Login-Glass-v5.html). Gunakan akun demo `admin` dengan kata sandi `HomeLabs20`. Akun yang dibuat pada langkah pertama hanya berlaku dalam simulasi pertama.

Gunakan data fiktif. Kedua HTML berfungsi tanpa backend. Penyimpanan sesi browser hanya membantu simulasi. Penguncian setup permanen wajib diterapkan di server saat produksi.

## Pratinjau aplikasi dan deploy

**Untuk simulasi pemasangan, mulai dari [Home-Labs-Deploy-v6.html](Home-Labs-Deploy-v6.html).** Ekstrak ZIP dan buka HTML tersebut di browser. Pada pembukaan pertama, formulir Jellyfin menampilkan kapasitas server contoh di atas slider CPU dan RAM. Gunakan Batal untuk melihat katalog.

| Acuan utama | Cakupan |
|---|---|
| [Settings v2 Night](Home-Labs-Settings-v2-Night.html) | Profil, Preferensi, Server dan Sistem |
| [Backup v2 Night](Home-Labs-Backup-v2-Night.html) | Cadangan, jadwal, tujuan, aktivitas dan pemulihan |
| [Terminal Server v2.1 Night](Home-Labs-Terminal-Server-v2.1-Night.html) | Shell host Local PTY dan kontrol sesi |
| [Custom Install v2 Night](Home-Labs-Custom-Install-v2-Night.html) | Manual, impor Compose, konfigurasi per layanan dan progres instalasi |
| [Database v1.2 Night](Home-Labs-Database-v1.2-Night.html) | Sumber, akun, hak akses, koneksi dan SQLite |
| [Katalog v10.3 Night](Home-Labs-Katalog-v10.3-Night.html) | Katalog 28 aplikasi dan logo Night |
| [Home-Labs-Android.html](Home-Labs-Android.html) | Dashboard, Files, Storage Manager dan riwayat v16 |
| [Welcome dan Setup Glass v5](Home-Labs-Welcome-Admin-Glass-v5.html) | Instalasi pertama, validasi, Login setelah setup |
| [Login Glass v5](Home-Labs-Login-Glass-v5.html) | Login mandiri dan pesan gagal |
| [Home-Labs-Aplikasi-v9.html](Home-Labs-Aplikasi-v9.html) | Acuan dasar daftar dan status sebelum revisi logo |
| [Container v2.3 Night](Home-Labs-Container-v2.3-Night.html) | Daftar dan detail per container, dropdown dan tindakan cepat |
| [Home-Labs-Deploy-v6.html](Home-Labs-Deploy-v6.html) | Alur terpadu dari katalog ke deploy, log, Container dan pengaturan |

Folder `arsip/` berisi iterasi lama untuk penelusuran perubahan. Jangan gunakan versi lama sebagai dasar implementasi.

## Coba alurnya

1. Geser batas CPU dan RAM. Perhatikan nilai yang bisa dialokasikan dan kapasitas total. Contoh ini memakai 3 dari 4 vCPU dan 4,5 dari 8 GiB. Server sebenarnya akan menentukan angka tersebut.
2. Coba port server 8081 untuk melihat konflik. Gunakan 8096 untuk Jellyfin, tekan Lanjut lalu Pasang. Muat ulang saat terminal instalasi berjalan untuk mencoba pemulihan progres.
3. Buka Container atau ketuk baris yang berstatus Terpasang. Coba Ringkasan, Log, Terminal dan Pengaturan. Untuk impor, pilih Custom dan Isi contoh di katalog.

HTML bersifat simulasi. Data profil, nama contoh, log, waktu, sensor dan grafik tidak mengukur perangkatmu. Status simulasi dapat bertahan saat refresh jika browser mengizinkan penyimpanan. Beberapa browser membatasi penyimpanan pada file lokal. Terminal hanya menerima perintah demo. Impor YAML hanya membaca pola contoh satu layanan dengan satu port TCP. Tidak ada akses Docker, penghapusan disk atau koneksi backend. Katalog v9 mandiri memakai simulasi lama. Gunakan v6 untuk interaksi lengkap.

## Panduan implementasi

Baca [AGENTS.md](AGENTS.md) dan [DESIGN.md](DESIGN.md) sebelum mengubah UI. Lanjutkan ke [keputusan deploy](docs/DEPLOY.md) dan [kontrak API](docs/KONTRAK-API.md). Stack yang disetujui mencakup Go, Vue 3, TypeScript, Vite, CSS native, Docker Engine dan Compose. Implementasi produksi belum termasuk.

Untuk memeriksa integritas setelah ekstraksi, jalankan `sha256sum -c SHA256SUMS` dari direktori ini. Semua entri harus menghasilkan OK.
