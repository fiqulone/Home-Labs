# Home Labs · Pedoman pengembangan

## Melanjutkan source v52

Sesudah membaca penanda awal progress.md, ikuti tugas aktif di TASKS.md. Gunakan status di sana untuk memilih pekerjaan. Baca hanya aturan, kontrak dan acuan visual yang relevan dengan perubahan. Gunakan laporan lama sebagai rujukan jika ada bukti yang kurang. Perbarui baris terdampak serta penanda dan riwayat singkat progress.md. Pertahankan pemeriksaan wajib berikut.

## Wajib setiap sesi · v30

Baca [progress.md](progress.md) bagian **LANJUTKAN DI SINI** terlebih dahulu. Periksa kondisi repositori dan jalankan `bash tools/cek-progress.sh`. Ikuti [aturan kode dan kelanjutan](docs/ATURAN-KODE.md). Jangan menambah komentar penjelas, catatan AI, TODO atau kode nonaktif di backend, frontend dan tes. Pertahankan direktif teknis yang diperlukan dan lisensi wajib.

Setelah perubahan, sebelum berhenti atau membuat ZIP, catat progres aktual, berkas utama, hasil uji, kendala dan langkah berikutnya. Jalankan `bash tools/cek-komentar.sh`, lalu `bash tools/cek-progress.sh --catat` dan `bash tools/cek-progress.sh`. Jika ada kendala, catat sebagai pekerjaan tertunda. Jangan menandai simulasi sebagai implementasi produksi.

## Keputusan v29 · wajib

Gunakan [Settings v2 Night](Home-Labs-Settings-v2-Night.html) dan [alur Pengaturan](docs/SETTINGS.md). Pertahankan tampilan tanpa pencarian dan urutan kelompok. Ikuti [11 tambahan](docs/ENDPOINT-Settings-v2.md) pada standar API Opsi B. Seluruh acuan sebelumnya untuk layar lain tetap berlaku.

## Keputusan v28 · wajib

Ikuti [Backup v2 Night](docs/BACKUP.md) dan [endpoint terkunci](docs/ENDPOINT-BACKUP-v2.md). Acuan ini mengungguli layar Backup parsial di demo lain. Lindungi /HOME/backup/ dari Files, uninstall dan rekursi backup. Semua acuan v27 lainnya tetap berlaku.

## Keputusan v27 · wajib

Ikuti [Terminal Local PTY](docs/TERMINAL.md), [Custom Install v2](docs/CUSTOM-INSTALL.md) dan [pemulihan listrik](docs/PEMULIHAN-LISTRIK.md). Gunakan dua HTML khusus v27 sesuai [standar desain](DESIGN.md). Pertahankan acuan sebelumnya untuk layar lain. Jangan gunakan arsip atau data simulasi sebagai kontrak produksi. Terapkan pemeriksaan mount sebelum layanan yang bergantung padanya dapat berjalan, termasuk saat Docker melakukan restart otomatis.

**Database v26 · 19 Desember 2026.** [Keputusan Database](docs/DATABASE.md) mengunci alur menu dan penyimpanan. Mesin mandiri baru memakai `/HOME/database/<NamaInstalasi>/`. SQLite mandiri memakai `/HOME/database/SQLite/<nama>.db`. Pertahankan lokasi instalasi lama dan data bawaan aplikasi. Tampilan Database v1.2 Night dan seluruh logo terbaru dikunci.

**Katalog v10.3 Night · dikunci 19 Desember 2026.** [Katalog v10.3](Home-Labs-Katalog-v10.3-Night.html) menjadi acuan untuk 28 entri serta penanda Update di aplikasi dan container. Baca [daftar aplikasi dan aturan pemeriksaan](docs/KATALOG.md). Untuk bagian lain, pertahankan acuan sebelumnya. Ikon proyek pribadi masih sementara.

**Berlaku untuk seluruh repositori · 19 Desember 2026 · Paket v30 · Container v2.3 Night · Autentikasi Glass v5 · Dashboard v16 · Aplikasi v9 · Deploy v6**

Tujuan proyek adalah membangun satu panel server yang ringan untuk Armbian, dapat dipakai dari HP hingga desktop, dan menampilkan data server segera setelah dashboard dibuka. Pertahankan tampilan yang telah disetujui saat memindahkan implementasi ke Go dan Vue.

## Keputusan v26 Final

Untuk logo, prioritaskan [Database v1.2](Home-Labs-Database-v1.2-Night.html), Katalog v10.3 dan Container v2.3 sesuai DESIGN.md. Gunakan ulang satu pemetaan aset merek. Tampilan Database v1.2 Night, [seluruh logo terbaru](docs/LOGO-NIGHT.md) dan [35 endpoint Database](docs/PENAMAAN-API.md#database) sudah disetujui. Pertahankan metode dan jalur termasuk 33 tambahan. Perubahan selanjutnya memerlukan persetujuan pemilik. Jaga pemisahan akses Home Labs, profil pengelola dan pengguna aplikasi.

## 1. Keputusan final

**Penamaan backend Opsi B dikunci.** Baca [PENAMAAN-API.md](docs/PENAMAAN-API.md) sebelum membuat atau mengubah layanan Go, klien Vue, tes maupun dokumentasi. Semua endpoint REST, SSE dan WebSocket harus menggunakan `/_core/` beserta metode dan jalur terdaftar. Jangan membuat awalan lain atau memasukkan nomor versi ke URL. Untuk operasi baru, ikuti prosedur persetujuan dan pencatatan dalam dokumen tersebut.

| Bagian | Keputusan | Penggunaan |
|---|---|---|
| Backend | Go | Menyajikan UI, menjalankan kolektor, memeriksa izin dan menyediakan API. |
| Frontend | Vue 3 dan TypeScript | Komponen antarmuka, navigasi, status tampilan dan tipe data. |
| Build frontend | Vite | Pengembangan lokal dan pembuatan aset produksi. |
| Tampilan | CSS native | Gunakan variabel warna, ukuran, ikon SVG, tipografi dan tata letak responsif v16. |
| Monitoring | Server-Sent Events (SSE) dan cache RAM | Satu aliran per halaman dashboard untuk status awal dan pembaruan. |
| Terminal | WebSocket | Komunikasi dua arah dalam sesi terminal yang dibuka pengguna. |
| Operasi aplikasi | REST API | Files, Storage Manager, pengelolaan aplikasi dan riwayat deploy. |
| Target | Armbian / Linux | Satu program Go menyajikan frontend dan API dari alamat yang sama. |

Keputusan di atas serta tampilan v16 dan katalog Aplikasi v9 telah disetujui pemilik proyek. Jika perubahan membutuhkan penggantian stack atau desain, jelaskan dampaknya dan minta keputusan pemilik sebelum mengganti acuan. Gunakan dokumen ini untuk keputusan terbaru jika arsip lama masih menyebut frontend belum dipilih.

**Stack container dikunci, opsi A.** Gunakan Docker Engine Linux, plugin Docker Compose dan backend Go. Ikuti [kontrak deploy](docs/DEPLOY.md) untuk katalog, Custom, impor, validasi port dan uninstall permanen. Ikuti [DESIGN.md](DESIGN.md) sebagai aturan wajib untuk semua layar. [Deploy v6](Home-Labs-Deploy-v6.html) menjadi acuan terpadu untuk pemasangan dan pengelolaan. Pertahankan detail visual termasuk perubahan kecil. Pisahkan nama dan data contoh dari tampilan produksi.

**Autentikasi.** Ikuti [aturan autentikasi](docs/AUTENTIKASI.md). Pembuatan admin mengunci setup dan mengarah ke Login tanpa sesi otomatis. Lindungi Dashboard dan seluruh layanan privat di server. Desain Welcome, Setup dan Login terkunci pada Glass v5 sesuai [standar visual](DESIGN.md). Perubahan memerlukan persetujuan pemilik.

**Status saat ini.** `Home-Labs-Android.html` adalah pratinjau interaktif dengan data contoh untuk semua ukuran layar. Prototipe server terdahulu memakai Python. Paket ini berisi acuan dan pedoman. Implementasi Go, Vue, SSE dan WebSocket masih harus dibangun.

## 2. Cara memulai pekerjaan

1. Ikuti penanda kelanjutan di atas. Baca bagian yang berkaitan dengan tugas. Periksa kode dan perubahan pengguna yang sudah ada sebelum mengedit.
2. Buka `Home-Labs-Android.html` sebagai pembanding. Gunakan [Aplikasi v9](Home-Labs-Aplikasi-v9.html) khusus untuk katalog. Buka juga [Deploy v6](Home-Labs-Deploy-v6.html). Untuk autentikasi, periksa [Welcome dan Setup](Home-Labs-Welcome-Admin-Glass-v5.html) serta [Login](Home-Labs-Login-Glass-v5.html). Untuk daftar dan detail per layanan, ikuti [Container v2.3 Night](Home-Labs-Container-v2.3-Night.html). Pertahankan seluruh HTML acuan apa adanya. Kerjakan komponen baru di direktori sumber.
3. Kerjakan perubahan sekecil yang diperlukan. Pisahkan perubahan tampilan, logika bisnis dan akses sistem agar mudah diuji.
4. Jika mengubah kontrak data, perbarui tipe TypeScript, struktur Go, contoh respons dan pengujian dalam perubahan yang sama.
5. Laporkan berkas yang diubah, pemeriksaan yang benar-benar dijalankan, hasil dan keterbatasan. Bedakan simulasi dari pengujian pada perangkat fisik.

## 3. Struktur repositori yang dituju

Paket memuat `docs/PENAMAAN-API.md`, `README.md`, `AGENTS.md`, `docs/KONTRAK-API.md`, `Home-Labs-Android.html` dan `SHA256SUMS`. Tabel di bawah adalah rencana penempatan kode. Buat direktori ketika mulai mengimplementasikan bagian terkait.

| Lokasi | Tanggung jawab |
|---|---|
| `cmd/homelabs/` | Titik masuk program, konfigurasi, startup dan shutdown. |
| `internal/httpapi/` | Rute REST, sesi, pemeriksaan izin, validasi permintaan dan respons. |
| `internal/monitor/` | Kolektor Linux untuk CPU, memori, suhu, uptime dan antarmuka jaringan. |
| `internal/events/` | Snapshot dalam RAM, nomor urut, pelanggan SSE dan pemulihan koneksi. |
| `internal/storage/` | Deteksi drive, partisi, mount, kapasitas dan perubahan perangkat USB. |
| `internal/files/` | Batas akses volume, daftar berkas, pratinjau dan unduhan. |
| `internal/deploy/` | Docker Engine dan Compose, proyek aktif dan riwayat persisten. |
| `internal/terminal/` | Sesi terminal, WebSocket, batas waktu dan pembersihan proses. |
| `web/src/views/` | Dashboard, Files, Aplikasi, Container, riwayat deploy dan halaman modul. |
| `web/src/components/` | Header, jam, kartu status, ikon menu, dropdown dan daftar aktivitas. |
| `web/src/composables/` | Siklus hidup SSE, pemilihan jaringan, volume dan navigasi UI. |
| `web/src/api/` dan `web/src/types/` | Klien REST dan tipe kontrak bersama. |
| `web/src/styles/` dan `web/src/assets/` | CSS native, tema, font dan SVG yang digunakan ulang. |
| `web/dist/` dan `web/embed.go` | Hasil build Vite dan penyematan aset ke program Go. |
| `tests/e2e/` dan `docs/` | Uji browser lintas ukuran dan dokumentasi integrasi. |

Struktur ini dapat disesuaikan dengan repositori nyata. Versi toolchain, pustaka routing, pengelola state, kerangka HTTP Go dan basis data belum dikunci. Hindari penambahan dependensi tanpa kebutuhan yang jelas.

## 4. Ketentuan tampilan

### Container v2.3 Night

- Tampilan Container dari Dashboard terkunci pada v2.3 Night. Pertahankan warna Night di halaman daftar, detail, menu dan pencarian sekalipun tema perangkat terang. Tema layar lain tetap mengikuti acuan masing-masing.
- Jangan tambahkan grafik besar pada daftar atau pemilih bawaan Android. Ikuti aturan Container dalam DESIGN.md.
- Bedakan tindakan satu container dari pengelolaan instalasi Compose. Penguncian UI tidak menambah endpoint. Untuk operasi yang belum tercantum dalam PENAMAAN-API.md, ikuti prosedur perubahan API.

### Autentikasi Glass v5

- Gunakan Night saja untuk Welcome, Setup dan Login. Ikuti ukuran dan perilaku khusus autentikasi pada DESIGN.md. Pertahankan pilihan tema pada layar lain.
- Gunakan Dashboard v16 asli sebagai acuan Dashboard. Salinan Dashboard di dalam demo autentikasi hanya memperagakan tujuan setelah login.
- Pisahkan akun uji, penyimpanan lokal demo dan kontrol simulasi dari implementasi produksi.

### Dashboard

- Tema **Night** menjadi bawaan. Pertahankan pilihan Light dan simpan pilihan pengguna. Pada Night gunakan grafit, biru dan hijau mint sesuai v16.
- Pertahankan header, jam Manrope, sapaan dan tanggal. Header HP menempatkan uptime di kiri, kecepatan unduh dan unggah dalam dua baris tetap di tengah, serta tombol tema dan notifikasi di kanan. Gunakan angka dengan lebar stabil.
- Pada lebar di bawah 640 piksel CSS, susun Storage, Jaringan, Manajemen Server dan Aktivitas deploy secara vertikal. Mulai 640 piksel, susun Storage di atas Jaringan di kiri, serta menu di atas aktivitas di kanan. Pertahankan jarak responsif di bawah jam.
- Gunakan judul **Manajemen Server** dan delapan ikon berwarna dengan label, tanpa bingkai kartu tambahan. Urutannya Aplikasi, Container, Database, Files, Terminal, Storage, Backup dan Pengaturan.
- Dashboard tidak memiliki kolom pencarian. Files tetap memiliki pencarian. Lebar dropdown mengikuti tombol pemicu. Pertahankan fokus keyboard yang jelas tanpa garis hitam tebal pada ketukan.
- Gunakan ikon dan aset yang sudah disetujui. Hindari menyalin ikon, merek, atau latar CasaOS.

### Aplikasi v9

Gunakan [v9](Home-Labs-Aplikasi-v9.html) untuk tata letak dasar. Katalog v10.3 Night menjadi acuan akhir untuk logo, daftar aplikasi, kategori dan pembaruan. Pertahankan v16 untuk Dashboard, Files, Storage Manager dan riwayat deploy.

- Tampilkan ikon berwarna dan nama tanpa bingkai kartu atau deskripsi. Pertahankan pemisah tipis, tema Night dan Light, serta pilihan daftar dan kisi.
- Tampilkan **＋ Pasang** langsung di kanan baris atau di bawah ikon dan nama dalam kisi, termasuk pada Android. Jangan sembunyikan aksi di balik ketukan, dropdown atau popup.
- Gunakan centang dalam lingkaran dan teks **Terpasang** di atas latar mint lembut. Sejajarkan ukuran dengan tombol Pasang. Status tetap berlaku ketika layanan berhenti. Ketuk baris aplikasi terpasang untuk membuka detail sesuai v6.
- Pertahankan pencarian dengan satu indikator fokus, menu Urutan ringkas, serta kategori Semua, Media, Berkas dan Jaringan. Batasi hover pada mouse. Saat membuka halaman lewat sentuhan, hindari fokus otomatis pada tombol kembali. Pertahankan indikator fokus keyboard.
- Tempatkan status berjalan, pemakaian sumber daya dan kontrol layanan di menu Container. Pisahkan hasil deploy dari status pemasangan.
- Kunci hanya desain. Daftar contoh, angka dan perubahan status lokal merupakan bagian demo. Dalam produksi, perbarui status berdasarkan hasil yang dikonfirmasi server.

### Aktivitas deploy

- Gunakan daftar rata tanpa kartu dengan pemisah halus. Dashboard menampilkan maksimal tiga entri tanpa area gulir internal.
- **Terbaru** menampilkan hasil percobaan dan waktu relatif. **Aktif** menampilkan proyek berjalan beserta jumlah container. Jangan menyamakan hasil deploy dengan status layanan saat ini.
- **Lihat semua** membuka riwayat layar penuh. Sediakan filter Semua, Berhasil, Gagal dan Aktif, sepuluh entri per halaman, serta navigasi kembali. Pulihkan posisi dan fokus pengguna setelah halaman ditutup.
- Pertahankan 20 hasil deploy terakhir sebagai perilaku awal versi 16. Catat nama proyek, waktu selesai dan hasil saja. Simpan secara persisten agar riwayat tetap ada setelah restart.

### Storage dan Files

- Gunakan `/HOME` dengan huruf kapital sebagai lokasi data utama. Bedakan dari `/home`. Kapasitas HOME merujuk pada volume tempat direktori itu berada.
- Kartu Storage memakai bar dengan radius 3 px. Tampilkan HOME sebagai pilihan awal dan hanya volume data nyata yang tersedia. Abaikan filesystem semu dan mount duplikat. Detail perangkat berada di Storage Manager.
- Ketuk ilustrasi disk untuk langsung membuka Files pada volume terpilih. Tombol gerigi membuka Storage Manager dengan tab Storage dan Drive.
- Ikon Files membuka `Root › HOME` dalam layar penuh. Pertahankan pencarian, pengurutan, tampilan kisi atau daftar, pratinjau dan navigasi kembali. Root menampilkan lokasi sesuai izin akun server.
- Pertahankan Files dalam mode hanya baca. Pembuatan dan penggabungan storage tetap terkunci. Jangan menambahkan format disk, mount otomatis atau eject langsung dari dashboard. Deteksi USB tidak memberi izin untuk mengubah disk.

### Deploy dan pengelolaan

- Pertahankan desain layar penuh, slider CPU dan RAM, terminal instalasi, panel kelola serta pemulihan progres di [Deploy v6](Home-Labs-Deploy-v6.html).
- Baca kapasitas dan batas alokasi dari backend server target. Periksa ulang sebelum pemasangan dan penyimpanan pengaturan. Terapkan aturan [kontrak kapasitas](docs/KONTRAK-API.md#kapasitas-server). Jangan mengambil angka dari perangkat pengguna.
- Pertahankan proses instalasi di backend walau browser ditutup. Rekonstruksi berdasarkan waktu lokal hanya untuk demo.

## 5. Monitoring yang responsif

Jalankan kolektor di Go sejak server menyala. Gunakan satu cache bersama untuk seluruh pelanggan. Ketika halaman dibuka, kirim snapshot terbaru lewat SSE tanpa menunggu siklus berikutnya. Jika sebagian sumber belum siap, tampilkan data yang tersedia lebih dulu.

| Data | Target awal |
|---|---|
| CPU, RAM dan trafik jaringan | Sampel setiap 1 detik. |
| Suhu CPU | Periksa setiap 3 detik jika sensor tersedia. |
| Uptime | Ambil nilai server saat tersambung, perbarui per detik di browser dan sinkronkan kembali. |
| Kapasitas storage | Periksa setiap 10 detik dan setelah perubahan volume. |
| USB | Dengarkan perubahan melalui udev lalu periksa ulang status mount. |
| Aktivitas deploy | Kirim setelah ada perubahan dan sinkronkan saat koneksi pulih. |

- Hindari satu koneksi SSE per kartu dan polling terus-menerus dari setiap komponen. Tutup koneksi saat halaman dilepas.
- Jangan tampilkan angka contoh untuk menutupi kegagalan server. Gunakan `—` jika belum ada nilai, bedakan nilai nol dari data kosong, dan tandai data lama saat koneksi putus.
- Pisahkan mode demo secara eksplisit. Kegagalan API produksi tidak boleh mengaktifkan demo.
- Lihat `docs/KONTRAK-API.md` untuk kontrak endpoint, event, satuan dan skenario pengujian.

## 6. Data dan izin

- Tempatkan mesin database mandiri baru di `/HOME/database/<NamaInstalasi>/` dan deployment aplikasi lainnya di `/HOME/<NamaInstalasi>/` dengan `compose.yaml`, `config/` dan `data/`. Pertahankan awalan proyek Compose `homelabs-`. Jangan memindahkan instalasi lama secara otomatis.
- Jaga seluruh `/HOME/database/`, semua folder instalasi terdaftar dan direktori lama `/HOME/Deployments` tetap privat dari Files. Periksa izin dan batas volume pada server setiap kali mengakses berkas. Tolak navigasi keluar dari cakupan izin, termasuk lewat tautan simbolis. Hentikan operasi jika identitas mount berubah.
- Jangan membuka terminal atau kontrol container tanpa autentikasi, otorisasi dan pembatasan sesi. Pakai hak minimum. Hindari menaruh kredensial, token dan isi konfigurasi rahasia di frontend, event atau log.
- Jika mesin container atau sensor gagal diakses, tampilkan status sumber tersebut secara terpisah. Jangan menghentikan seluruh dashboard.

## 7. Tahapan implementasi

1. Pindahkan dashboard v16 ke komponen Vue dengan data demo terpisah. Bandingkan hasil sebelum menghubungkan backend.
2. Bangun layanan Go, penyajian aset Vite, autentikasi dan batas akses. Target produksi adalah satu program Go yang menyajikan UI dan API tanpa server Node.js terpisah.
3. Sambungkan kolektor Linux, cache bersama dan satu koneksi SSE. Uji koneksi pertama, koneksi ulang dan kegagalan sebagian sumber.
4. Migrasikan Storage Manager, Files hanya baca, katalog Aplikasi v9, aktivitas deploy dan integrasi Docker Engine dan Compose secara bertahap. Jaga kompatibilitas data yang sudah ada.
5. Aktifkan terminal WebSocket setelah pemeriksaan akses dan pengujian siklus sesi selesai.

## 8. Kriteria penerimaan

- [ ] Cocokkan setiap rute backend dan setiap pemanggil dengan [daftar resmi](docs/PENAMAAN-API.md). Uji bahwa jalur API yang tidak dikenal tidak ditangani fallback Vue.

- [ ] Jalankan [uji autentikasi](docs/AUTENTIKASI.md#uji-penerimaan-untuk-implementasi) pada implementasi produksi sebelum rilis.

- [ ] Ikuti matriks pembanding di [DESIGN.md](DESIGN.md). Lampirkan bukti Night untuk autentikasi serta Container dan bukti Night serta Light untuk layar lain yang diubah.
- [ ] Uji server dengan jumlah CPU dan RAM berbeda, kapasitas menyusut, sumber tidak tersedia, batas nol dan dua pekerjaan yang bersaing. Periksa bahwa batas lama tidak terpotong diam-diam.


- [ ] Uji konflik port, dua permintaan bersamaan, impor tidak valid, restart, kegagalan sebagian, mount berubah dan penghapusan pada data uji terisolasi. Verifikasi folder lain tetap utuh.

- [ ] Di Android, uji Pasang langsung di daftar dan kisi, centang Terpasang, pencarian, urutan dan ketukan berulang tanpa hover tertinggal.

- [ ] Bandingkan tampilan dengan v16 dan katalog dengan v9 pada HP 360 × 780, tablet 768 × 1024 dan 1024 × 768, laptop 1366 × 768 serta desktop 1920 × 1080. Uji juga lebar 320, 639 dan 640 piksel CSS.
- [ ] Periksa tema, angka jaringan panjang, dropdown, navigasi keyboard, rotasi layar dan ketiadaan gulir horizontal.
- [ ] Pastikan daftar dashboard dibatasi tiga entri dan riwayat lengkap dapat difilter serta dipindah halaman.
- [ ] Pastikan pilihan volume membuka lokasi yang tepat, Root menghormati izin dan operasi storage yang dikunci tidak dijalankan.
- [ ] Uji SSE dengan cache siap, data awal kosong, sensor hilang, beberapa klien dan koneksi terputus. Pastikan nilai pulih tanpa memuat ulang halaman.
- [ ] Setelah sumber tersedia, jalankan pengujian Go, pemeriksaan tipe TypeScript, build frontend, pengujian browser dan uji pada Armbian. Catat bagian yang belum bisa diverifikasi.

Jika hanya mengubah dokumentasi, periksa tautan, contoh kontrak, keutuhan HTML dan isi arsip. Jangan mengklaim aplikasi produksi sudah berjalan berdasarkan pengujian demo.
