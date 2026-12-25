# Home Labs · Standar visual v29

## Acuan v29 · Settings v2 Night

Ikuti [HTML Pengaturan](Home-Labs-Settings-v2-Night.html) dan [aturan layar](docs/SETTINGS.md). Profil langsung di bawah header, lalu Preferensi, Server dan Sistem. Tanpa pencarian. Pertahankan teks menu 15 px, ikon 21 px, avatar 46 px dan pemisah sejajar teks. Tinggi minimum baris 54 px, 52 px pada HP dan 48 px pada layar HP pendek. Pertahankan lebar panel maksimal 608 px dan formulir maksimal 440 px.

## Acuan v28 · Backup v2 Night

Ikuti [HTML Backup](Home-Labs-Backup-v2-Night.html) dan [alur terkunci](docs/BACKUP.md). Hanya dua tab utama, Cadangan dan Jadwal. Tampilkan tanggal dan ukuran di baris, tanpa badge status berulang, grafik kapasitas, USB atau NAS di halaman utama. Tempatkan tujuan, retensi dan aktivitas di setelan Backup.

## Acuan khusus v27 · dikunci

Terminal Server v2.1 Night memenuhi area konten. Pertahankan warna Night, tipografi monospace, tiga titik berwarna, panel tindakan dan baris input sesuai [alur sesi](docs/TERMINAL.md). Langsung tampilkan prompt tanpa banner distro. Bedakan terminal host dari log instalasi dan shell container.

Setelah tombol Custom di katalog, ikuti Custom Install v2 Night hingga hasil instalasi. Pertahankan ikon 32 × 32, jarak formulir, slider, dropdown khusus, ringkasan dan terminal instalasi. Deploy v6 tetap berlaku untuk pemasangan biasa. Ikuti fokus keyboard yang terlihat, hindari hover menetap di layar sentuh dan pertahankan posisi input saat keyboard Android muncul.

**Database v26 · 19 Desember 2026.** [Keputusan Database](docs/DATABASE.md) mengunci alur menu dan penyimpanan. Mesin mandiri baru memakai `/HOME/database/<NamaInstalasi>/`. SQLite mandiri memakai `/HOME/database/SQLite/<nama>.db`. Pertahankan lokasi instalasi lama dan data bawaan aplikasi. Tampilan Database v1.2 Night dan seluruh logo terbaru dikunci.

**Katalog v10.3 Night · dikunci 19 Desember 2026.** [Katalog v10.3](Home-Labs-Katalog-v10.3-Night.html) menjadi acuan untuk 28 entri serta penanda Update di aplikasi dan container. Baca [daftar aplikasi dan aturan pemeriksaan](docs/KATALOG.md). Untuk bagian lain, pertahankan acuan sebelumnya. Ikon proyek pribadi masih sementara.

## Database v1.2 Night · dikunci 19 Desember 2026

Gunakan [HTML Database](Home-Labs-Database-v1.2-Night.html) sebagai acuan final untuk daftar, pencarian, urutan, filter dan jumlah, status, dropdown, detail sesuai mesin, formulir, konfirmasi serta hasil. Pertahankan tema Night, tipografi, warna, ikon, ukuran, jarak, fokus keyboard, interaksi sentuh dan posisi gulir. Pertahankan pengecualian SQLite tanpa tab akun atau endpoint jaringan. Nama, angka, hasil operasi dan status contoh berasal dari data simulasi.

## Logo Night v26 · dikunci

[Inventaris logo dan sidik berkas](docs/LOGO-NIGHT.md) mengikat aset yang disetujui. Gunakan varian yang sama pada seluruh kemunculan merek di produk. Jika HTML lama memperlihatkan logo berbeda, ikuti inventaris terbaru.

Acuan terbaru berupa [Database v1.2](Home-Labs-Database-v1.2-Night.html), [Katalog v10.3](Home-Labs-Katalog-v10.3-Night.html) dan [Container v2.3](Home-Labs-Container-v2.3-Night.html). Aturan ini menggantikan ukuran lama untuk logo aplikasi dan mesin pada ketiga pratinjau. Ikon navigasi dan tombol tetap mengikuti acuan sebelumnya.

- Pakai bidang 32 × 32 piksel CSS tanpa kartu. Tetapkan lebar, tinggi, batas minimum dan maksimum serta ukuran flex yang sama. Posisikan gambar di tengah dengan `object-fit: contain` dan batasi luapan. Jangan mengikuti tinggi intrinsik gambar. Siluet daun MongoDB tetap ramping.
- Gunakan satu varian per merek. MariaDB memakai anjing laut emas dan biru. MySQL memakai garis lumba-lumba biru yang dipertegas untuk Night tanpa filter pemutih. Redis memakai R merah. Qucloud tetap menggunakan awan Q sementara. Aset tertanam dalam HTML dan sumbernya tercantum sebelum `hlBrands`.
- Uji daftar, kisi, detail, pencarian dan dropdown pada 320, 360, 390, 768 dan 1366 piksel. Pastikan logo tidak memotong garis pembatas, menggeser nama atau memperkecil area ketuk. Jangan meregangkan logo untuk menyamakan luas bagian yang diwarnai.

## Aturan utama

Pertahankan tampilan HTML acuan sampai ke detail kecil. Dengan data uji, ukuran viewport, skala, tema, font dan keadaan interaksi yang sama, hasil implementasi harus terlihat sama. Jangan mengubah jarak, ukuran, bobot huruf, warna, ikon, radius, garis, urutan, posisi atau gerak tanpa persetujuan pemilik. Nama aplikasi, nama pengguna, data server, isi log, waktu dan nilai metrik boleh berbeda sesuai data nyata. Pertahankan posisi dan gaya setiap nilai.

## Acuan per layar

| Layar | File dan bagian yang diikuti |
|---|---|
| [Terminal Server v2.1 Night](Home-Labs-Terminal-Server-v2.1-Night.html) | Shell host Local PTY dan kontrol sesi |
| [Custom Install v2 Night](Home-Labs-Custom-Install-v2-Night.html) | Manual, impor Compose, konfigurasi per layanan dan progres instalasi |
| Welcome, Setup, Login setelah pembuatan akun | [Glass v5](Home-Labs-Welcome-Admin-Glass-v5.html) · `#welcome`, `#auth`, `#success` |
| Login mandiri | [Login Glass v5](Home-Labs-Login-Glass-v5.html) · `#auth` |
| Dashboard, Files, storage, riwayat | [Android v16](Home-Labs-Android.html) · `.dashboardBody`, `#fm`, `#sm`, `#deployHistory` |
| Database | [Database v1.2 Night](Home-Labs-Database-v1.2-Night.html) · seluruh menu Database |
| Katalog | [Katalog v10.3 Night](Home-Labs-Katalog-v10.3-Night.html) · `#apps`, `.entry`, `.direct`, `.installedLabel` |
| Akses Custom dan Container, klik baris terpasang | [Deploy v6](Home-Labs-Deploy-v6.html) · header katalog dan `.openApp` |
| Pemasangan katalog, ringkasan, terminal instalasi | [Deploy v6](Home-Labs-Deploy-v6.html) · `#launch.setup`, `.limits`, `.serverBudget`, `#launch.console` |
| Daftar dan detail per container | [Container v2.3 Night](Home-Labs-Container-v2.3-Night.html) · `.fleet`, `.unitLine`, `.dropList`, `.unitDetail` |
| Daftar instalasi dan detail aplikasi | [Deploy v6](Home-Labs-Deploy-v6.html) · `.statusRow`, `#launch.panel`, `.subnav`, `.meters` |

Jika sebuah layar muncul di beberapa file, gunakan baris tabel yang paling khusus. V6 meneruskan bentuk formulir v3 dan slider v5. Berkas di arsip hanya catatan perubahan. Jangan menggabungkan gaya dari beberapa revisi. Untuk detail yang belum tertulis, periksa DOM dan gaya terhitung pada HTML acuan, termasuk media query dan urutan CSS.

## Container v2.3 Night

Desain dikunci pada 19 Desember 2026. Gunakan acuan ini untuk menu Container dari Dashboard. Panel Aplikasi terpasang dan pengelolaan instalasi tetap mengikuti Deploy v6. Salinan layar lain dalam HTML Container hanya mendukung navigasi demo.

- Pertahankan kanvas grafit `#111419`, kolom pencarian `#1b1f25`, dropdown `#252a31`, aksen biru `#86b9ff` dan status berjalan mint `#5ed8b0`. Hanya Night, tanpa pemilih tema atau warna cadangan Light.
- Header memuat tombol kembali, ikon asli, judul Container dan akses Aplikasi. Pertahankan pencarian, Urutan dan filter Semua, Berjalan, Berhenti dengan jumlah masing-masing.
- Daftar rata dengan pemisah tipis. Tampilkan ikon, nama, image, informasi port jika tersedia, CPU, RAM, status dan tombol tiga titik. Pada HP, metrik berada di bawah keterangan. Pada layar lebar, metrik di kanan. Tidak ada grafik besar di daftar.
- Gunakan dropdown khusus dengan sudut 8 px, penempatan sesuai ruang, fokus keyboard, Escape dan ketuk di luar. Pilihan urutan meliputi Bawaan, Nama A–Z, Nama Z–A, CPU tertinggi, RAM tertinggi dan Terbaru.
- Menu tiga titik menyediakan detail, log, terminal, pengaturan dan aksi sesuai status. Aksi satu baris hanya berlaku pada container tersebut. Detail layar penuh memuat Ringkasan, Log, Terminal dan Pengaturan. Pertahankan grafik di Ringkasan, serta filter dan posisi gulir saat kembali.
- Uji status campuran dalam satu aplikasi, pencarian kosong, dropdown dekat tepi layar, perubahan urutan dan pembukaan dengan perangkat bertema terang. Data contoh dan jumlah layanan tidak dikunci.

## Autentikasi Glass v5

Desain dikunci pada 19 Desember 2026. Aturan berikut berlaku khusus untuk autentikasi.

- **Tema.** Hanya Night. Pertahankan latar grafit `#111419`, gradasi biru dan mint serta busur SVG `.orbit` di kanan bawah. Tanpa pegunungan, header atau pemilih tema.
- **Welcome.** Logo rumah dan sapaan Home Labs tampil tanpa kartu. Pertahankan tombol Mulai setup, animasi masuk singkat serta dukungan pengurangan gerak.
- **Setup.** Kartu dimulai langsung dengan Username, Kata sandi dan Konfirmasi kata sandi. Tanpa logo, judul atau deskripsi. Pertahankan tombol mata, validasi langsung serta Kembali dan Buat akun dalam satu baris.
- **Login.** Tanpa ikon rumah, judul atau deskripsi. Sertakan Username, Kata sandi dengan tombol mata, dan tombol Masuk selebar isian. Setelah setup, tampilkan pesan sukses di atas formulir kosong. Pertahankan umpan balik saat login gagal.
- **Ukuran.** Lebar maksimum kartu 400 px. Gunakan ruang samping responsif sesuai HTML. Kartu kaca biru transparan memakai blur 16 px dan saturasi 118% dengan warna pengganti sesuai CSS. Radius kartu, kolom dan tombol 8 px. Tinggi input 54 px dan tinggi minimum tombol aksi 54 px. Label dan tombol 17 px, isian 18 px. Pertahankan penyesuaian layar pendek dan sempit.
- **Interaksi.** Pertahankan fokus keyboard, indikator fokus tunggal, kontrol sentuh dan hover khusus mouse. Uji tampilan dengan keyboard Android terbuka serta kondisi sukses, gagal, kata sandi tersembunyi dan terlihat.

## Tema dan ukuran layar lain

- Night menjadi bawaan. Gunakan variabel asli. Kanvas `#111419`, permukaan `#1b1f25`, garis `#333942`, teks `#f2f3f5`, teks sekunder `#a8b0bc`, aksen `#86b9ff` dan mint `#5ed8b0`. Light memakai latar hangat dan aksen sesuai fallback setiap komponen. Pertahankan terminal gelap di kedua tema.
- Pertahankan urutan font dan fallback per layar, Manrope untuk angka jam dan monospace untuk log. Bandingkan pada perangkat yang memuat font sama. Pertahankan SVG asli, proporsi dan ketebalan garis.
- Form deploy memakai lebar maksimum 440 px dan lebar relatif 89%. Input 42 px, radius 8 px, tombol utama 40 px. Ikuti aturan layar pendek dan layar kecil dari v6. Panel kelola maksimum 720 px. Pertahankan ruang aman bawah dan area isi yang dapat digulir.

## Perilaku yang harus sama

- Pertahankan delapan menu Dashboard dan garis pemisah halus. Jangan menambahkan deretan aplikasi atau kolom pencarian ke Dashboard.
- Katalog menyatu dengan latar. Ikon tanpa kartu, tanpa deskripsi. Pasang langsung terlihat dalam daftar dan kisi. Pertahankan centang mint Terpasang. Seluruh baris terpasang dapat membuka detail. Status itu sendiri bukan tombol hapus atau penghenti layanan.
- Tampilkan satu indikator fokus pada pencarian. Jangan memberi fokus otomatis yang terlihat pada tombol kembali saat halaman dibuka lewat sentuhan. Hentikan efek tekan saat jari dilepas. Tampilkan hover hanya untuk mouse dan pertahankan fokus keyboard.
- Form layar penuh tanpa indikator tiga tahap. Port sejajar. Tampilkan alokasi dan kapasitas total server, dua slider, tombol −/+, restart, folder dan tombol bawah. Jangan mengganti slider dengan dropdown. Pertahankan isian ketika pemeriksaan gagal atau pengguna kembali dari ringkasan.
- Tampilkan keluaran instalasi berurutan, jam relatif, progres, ikuti log, unduh dan minimalkan. Saat refresh, pulihkan pekerjaan yang sama. Jangan memulai instalasi kedua. Daftar aplikasi tetap dapat dibuka dari Container.
- Detail aplikasi memakai Ringkasan, Log, Terminal dan Pengaturan. Tampilkan pemakaian aktual terpisah dari batas yang dikonfigurasi. Pertahankan konfirmasi nama sebelum hapus permanen.

## Pemisahan data

Tempatkan contoh di penyedia data demo terpisah. Gunakan komponen visual yang sama untuk data demo dan produksi. Produksi mengambil data dari server. Hilangkan penanda Demo dan teks khusus simulasi di produksi tanpa menggeser tombol lain. Jangan pakai angka contoh sebagai cadangan ketika server gagal. Nama panjang boleh membungkus tanpa menutupi kontrol. Tampilkan satuan dan pemisah desimal sesuai lokal Indonesia.

## Pemeriksaan sebelum diterima

1. Gunakan data uji identik, waktu dan grafik yang dibekukan, browser, zoom, skala piksel serta font yang sama untuk HTML dan hasil Vue.
2. Ambil tangkapan layar Night untuk autentikasi, Database, Katalog Night dan Container serta Night dan Light untuk layar lainnya pada 320, 360 × 780, 390 × 844, 639, 640, 650, 651, 768 × 1024, 1024 × 768, 1366 × 768 dan 1920 × 1080. Untuk angka tunggal, gunakan lebar CSS tersebut. Uji juga Android dengan keyboard terbuka.
3. Bandingkan berdampingan dan tumpang tindih pada skala 100%. Periksa tepi, baseline teks, posisi ikon dan tombol, ketebalan garis, ukuran slider serta titik perubahan tata letak. Selisih geometri sekecil 1 px harus ditinjau. Bedakan efek rasterisasi font dari perubahan CSS.
4. Ulangi untuk fokus, sentuhan berulang, daftar dan kisi, port konflik, batas minimum/maksimum, loading, data kosong, server putus, instalasi selesai, pemulihan refresh dan konfirmasi hapus. Uji nama panjang tanpa gulir horizontal.
5. Simpan bukti perbandingan dan catat selisih. Ubah implementasi jika menyimpang. Jangan mengubah HTML acuan agar pengujian tampak lulus. Pemeriksaan checksum hanya membuktikan integritas berkas.

## Penerapan Night v47

Keputusan pemilik membatasi panel ke Night. Pertahankan ikon tema di header dalam posisi asal dengan kontrol nonaktif. Abaikan pilihan Light dari localStorage dan tampilkan Night pada Settings. Formulir Custom menempatkan port server, container dan protokol berdampingan. Mode manual menggunakan TCP. [Bukti dan perbedaan](docs/visual-v47/README.md).
