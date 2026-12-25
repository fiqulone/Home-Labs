**Paket source ringan** · [Bangun biner lebih dahulu](README-SOURCE.md) sebelum mengikuti langkah pemasangan.

# Home Labs v52 · Linux AMD64 dan ARM64

Gunakan akun Linux biasa. Ekstrak ke direktori baru yang privat dan jalankan dari akar hasil ekstraksi. Periksa integritas dengan `sha256sum -c SHA256SUMS`. Hentikan jika ada berkas yang gagal. Simpan salinan terpisah state, konfigurasi, volume dan cadangan database yang sudah diverifikasi.

## Pemasangan baru dengan systemd pengguna

```bash
python3 tools/install.py --unit
~/.local/bin/homelabs -init
systemctl --user daemon-reload
systemctl --user enable --now homelabs.service
systemctl --user status homelabs.service
```

Buka http://127.0.0.1:8787 pada host panel, selesaikan pembuatan administrator sekali dan masuk. Unit standar memakai loopback dan menonaktifkan Files. Ikuti bagian volume dan akses di bawah untuk mengaktifkan modul tambahan. Agar layanan tersedia tanpa login, administrator sistem perlu memeriksa kebijakan linger untuk akun tersebut. Tanpa systemd jalankan `./homelabs -init` sekali untuk instalasi baru lalu `./homelabs`.

## Upgrade dari v51, v50, v49, v48, v47, v46, v45, v44, v43, v42, v41 atau v40

Hentikan layanan dahulu. Periksa lokasi state dari argumen proses atau unit lama. Lokasi standar adalah `${XDG_CONFIG_HOME:-$HOME/.config}/homelabs`. Pastikan salinan privat sudah lengkap dan volume yang benar terpasang. Pertahankan identitas akun, lokasi dan seluruh parameter lama. Jangan ulangi inisialisasi atau registrasi volume.

```bash
systemctl --user stop homelabs.service
python3 tools/install.py --unit --upgrade
systemctl --user daemon-reload
systemctl --user start homelabs.service
systemctl --user status homelabs.service
```

Lanjutkan tiap perintah hanya bila langkah sebelumnya berhasil. Installer memeriksa digest biner resmi v51, v50, v49, v48, v47, v46, v45, v44, v43, v42, v41 atau v40, mempertahankan salinan sesuai versi di `~/.local/bin/homelabs.v51`, `~/.local/bin/homelabs.v50`, `~/.local/bin/homelabs.v49`, `~/.local/bin/homelabs.v48`, `~/.local/bin/homelabs.v47`, `~/.local/bin/homelabs.v46`, `~/.local/bin/homelabs.v45`, `~/.local/bin/homelabs.v44`, `~/.local/bin/homelabs.v43`, `~/.local/bin/homelabs.v42`, `~/.local/bin/homelabs.v41` atau `~/.local/bin/homelabs.v40` dan mengganti biner secara atomik. Jika unit dikelola sendiri, gunakan `--upgrade` tanpa `--unit` dan periksa ExecStart. Untuk versi portabel, hentikan proses lalu jalankan `./homelabs` dari direktori baru dengan opsi lama. Periksa akun, pengaturan, identitas HOME dan daftar layanan sebelum membuka akses. Jika gagal, hentikan layanan, simpan state terbaru terpisah, gunakan paket lama dan salinan state yang cocok di lingkungan terisolasi. Jangan timpa database aktif.

## Rollback v52 ke v51

Hentikan layanan. Simpan salinan terpisah state terbaru dan verifikasi bahwa versi lama dapat membaca state serta volume di lingkungan terisolasi. Jalankan `python3 tools/install.py --rollback v51` dari paket v52. Installer memeriksa digest dan menyimpan biner v52 di sebelah biner aktif. State, konfigurasi dan isi volume tidak dikembalikan. Jika kompatibel jalankan `systemctl --user start homelabs.service` dan periksa login, preferensi, mount dan layanan. Jika ada konflik salinan, jangan menghapus salinan tersebut tanpa verifikasi.

Setelah rollback, versi lama tidak memahami catatan batas per layanan v52. Periksa nilai aktif di Docker dan hindari penyuntingan batas dengan dua versi bergantian. Batas aktif mengikuti container saat restart. Pembuatan ulang dari Compose tetap memakai konfigurasi instalasi awal.

## Instalasi terputus sejak v51

Setelah menyalakan ulang panel, buka Aplikasi pada browser yang sama. Bila pemulihan berhasil sebelum fase menjalankan layanan, draf lama ada di direktori privat `.interrupted-<job>` pada HOME terdaftar. Isi Compose dapat memuat rahasia. Jangan publikasikan folder itu. Periksa pesan dan validasi ulang formulir untuk memasang. Pengiriman kembali kunci lama tetap merujuk pekerjaan lama. Panel tidak mengulangi instalasi secara otomatis.

Jika isi berubah atau eksekusi layanan sudah dimulai, periksa Docker, folder dan riwayat dahulu. Jangan menimpa data atau mengulang perintah pelepasan tanpa memeriksa identitas. Pemulihan draf belum mencakup subfolder mesin database atau pohon dengan ACL tambahan. Pengguna v49 dapat menjalankan upgrade langsung ke v52 dengan salinan terpisah. Pengujian upgrade berurutan memakai v49, v50 dan v52 di lingkungan uji terpisah.

## Perubahan operasional v46

- Biarkan HL_REDIS_ACL tidak diisi jika hanya perlu melihat hak. Untuk membuat akun, ikuti [panduan Redis](docs/DATABASE.md#acl-redis-v46). Siapkan salinan aclfile dan state panel sebelum perubahan.
- Untuk memulihkan Files, pilih arsip yang sudah diverifikasi, folder baru dan konfirmasi ID. Pantau fase sampai selesai. Jika koneksi putus, buka kembali Backup pada browser yang sama. Periksa folder tujuan dan riwayat sebelum mengulang pekerjaan terputus.
- Jika boot Cloudflare Tunnel atau Tailscale belum dikonfirmasi, periksa autentikasi layanan dan port lokal. Jangan mengganti volume atau menghapus akun untuk mengulang pemeriksaan.
- Untuk melepas instalasi standar, hentikan dan nonaktifkan layanan dengan `systemctl --user disable --now homelabs.service`, lalu jalankan `python3 tools/install.py --remove --unit` dan `systemctl --user daemon-reload`. Biner lama, konfigurasi, state dan volume tetap disimpan.

## Instalasi baru Immich dan Paperless-ngx

1. Pastikan HOME terdaftar dan cocok dengan volume asli, Docker Engine dan plugin Compose tersedia, serta akun layanan memiliki akses ke socket yang benar. Pertahankan nilai HL_DOCKER_SOCKET sesuai host. Jangan membuka daemon melalui TCP. Opsi HL_CATALOG=1 mengaktifkan digest bawaan jika belum ada lock resep. Untuk menyiapkan secara terpisah, jalankan perintah berikut hanya untuk aplikasi yang belum memiliki berkas recipes/ID.lock. Sesuaikan --state bila memakai lokasi berbeda.

```bash
python3 tools/prepare-app.py immich --bundled
python3 tools/prepare-app.py paperlessngx --bundled
```

2. Buka Aplikasi, pilih aplikasi, tentukan port lokal kosong di atas 1023 dan periksa kebutuhan memori. Hindari batas memori terlalu kecil saat migrasi. Untuk Paperless-ngx simpan kata sandi awal akun admin di pengelola kata sandi. Gunakan 12–128 karakter ASCII cetak tanpa spasi atau tanda dolar. Jaga akses ke berkas Compose, Docker dan arsip privat.
3. Tinjau pemetaan, tekan Pasang satu kali dan tunggu status Terpasang. Panel memberi waktu hingga 32 menit termasuk pull. Boleh minimalkan layar progres. Jangan menghentikan atau menjalankan ulang layanan saat migrasi. Status gagal tetap memerlukan pemeriksaan jurnal.
4. Buka port aplikasi melalui loopback pada server atau terowongan SSH privat. Buat administrator pertama Immich sebelum memberi akses ke jaringan lain. Untuk Paperless-ngx masuk dengan nama admin dan kata sandi awal, lalu ganti kata sandi di aplikasi. Uji unggah dan unduh sebelum memindahkan data penting. Pada instalasi awal Immich, impor data lokasi bisa masih berjalan setelah HTTP siap. Tunggu pemrosesan latar belakang dan periksa pratinjau. Pada Paperless-ngx cek hasil pengindeksan dan teks hasil OCR, lalu cocokkan berkas asli yang diunduh.

Upgrade panel tidak mengubah Compose milik instalasi lama. Bila v42 meninggalkan folder atau container setelah gagal, simpan salinan dan periksa identitas, log serta kesehatan masing-masing layanan terlebih dahulu. Jangan menghapus volume atau mendaftarkan ulang sebagai instalasi kosong. Pemulihan otomatis saat instalasi baru tidak memproses ulang pekerjaan lama.

## Fungsi baru v45

Gunakan Pengaturan Backup untuk memilih retensi awal. Baca [pemulihan listrik](docs/PEMULIHAN-LISTRIK.md) bila proses berhenti saat dua folder dipertukarkan. Jika ada penanda pemulihan tertahan, jangan beralih ke biner lama atau menghapus penanda. Periksa kedua folder dan simpan state terlebih dahulu. Perubahan tidak mengganti image Docker.

## Fungsi dari v44

Baca [pemulihan data aplikasi](docs/BACKUP.md) sebelum memakai cadangan aplikasi yang baru. Cadangan lama tetap dapat diekstrak terpisah. Untuk pratinjau server lihat [Database](docs/DATABASE.md). Upgrade panel tidak mengganti image vendor.

## Opsi yang dipertahankan
 
- Pada Terminal instalasi, angka menunjukkan tahap yang selesai. Minimalkan untuk kembali ke katalog, lalu buka indikator pekerjaan aktif dari Aplikasi atau Container. Unduh log sebelum menutup hasil. Batalkan hanya tersedia saat persiapan yang dapat dihentikan. Bila layanan sudah dibuat dan inisialisasi gagal, periksa container dan volume sebelum memasang ulang.

- Periksa kesesuaian kapasitas dan pilih batas CPU serta RAM sebelum memasang. Batas berlaku pada layanan utama. Tanpa pilihan baru, konfigurasi bawaan tetap berlaku. Untuk Custom, masukkan variabel satu per baris dalam bentuk NAMA=nilai. Nilai ditulis ke berkas Compose privat di volume. Amankan arsip aplikasi yang memuat berkas ini.
- Pada pgAdmin 4 direktori data baru harus mendukung ACL POSIX untuk UID 5050. Periksa izin, jangan membuka akses seluruh pengguna. WireGuard memerlukan dukungan kernel, konfigurasi jaringan dan izin eksplisit. Port aplikasi tetap terikat ke loopback.
- Ekspor profil database lokal memerlukan utilitas mesin dan izin tujuan di HL_DB_ENDPOINTS. Tautan unduh berlaku sepuluh menit untuk sesi dan profil asal. Impor otomatis memakai ID cadangan terdaftar dari profil asal, HL_DB_RESTORE=1, nama baru berawalan hl_ dan konfirmasi. Ekspor yang diunduh dapat digunakan terpisah dengan alat mesin.
- Dalam Backup, pilih arsip Files dan Pulihkan ke Files untuk membuat folder baru. Untuk preferensi panel, pilih Terapkan preferensi, beri nama salinan dan ketik ID cadangan. Preferensi sebelumnya disimpan sebagai preferences-before-NAMA di direktori state jika sebelumnya ada. Jadwal, kredensial, tujuan dan akun tidak diganti. Bila perlu kembali, hentikan panel, salin state sekarang ke lokasi privat dan pulihkan hanya berkas preferences dari salinan tersebut sebelum memulai ulang.
- Pemeriksaan pembaruan memakai release.json di direktori state. Untuk sumber jarak jauh, tetapkan HL_RELEASE_URL ke URL HTTPS tepercaya milik operator yang memberi objek JSON dengan properti version berupa bilangan bulat positif. URL berisi kredensial atau query serta pengalihan ditolak. Tidak ada layanan rilis publik yang disediakan oleh paket. Pemeriksaan tidak mengunduh biner.
- Lihat [uji integrasi](docs/UJI-v45.md) untuk pengujian pada VM, tanpa menggunakan data produksi.

## Melepas pemasangan

```bash
systemctl --user disable --now homelabs.service
python3 tools/install.py --unit --remove
systemctl --user daemon-reload
```

Akun, data, state dan salinan biner lama tetap ada. Untuk instalasi tanpa unit, hentikan proses dan gunakan `--remove` saja. Lihat [batas pengujian v45](docs/UJI-v45.md). Panduan lama berikut berlaku untuk konfigurasi modul. Dahulukan langkah versi ini untuk instalasi dan upgrade.

# Home Labs v40 · Uji lokal Linux

Paket berisi dua program mandiri untuk Linux ARM64 dan AMD64. Skrip homelabs memilih program sesuai arsitektur. Tidak perlu Node.js, Go atau Docker untuk mencoba paket yang sudah dibangun.

## Jika sudah menggunakan v31, v32, v33, v34, v35, v36, v37, v38 atau v39

Hentikan proses lama. Ekstrak v40 ke direktori baru dan gunakan akun Linux serta lokasi state yang sama. Simpan salinan privat direktori state terlebih dahulu. Jalankan `./homelabs` tanpa -init. Jangan menjalankan v31 lagi dengan akun yang sudah mengaktifkan 2FA karena versi lama tidak memeriksa faktor kedua.

## Instalasi, HTTPS dan Pengaturan v40

Ikuti [panduan v40](docs/UJI-v40.md) dan [panduan resep, NAS dan pemulihan](docs/UJI-v39.md). Gunakan data uji dan simpan salinan terpisah.

## Volume tambahan

Jika HOME sudah terdaftar dan berfungsi pada v34, pertahankan state serta penanda yang sama. Jangan mengulangi -init, -register-home atau -verify-home.

Gunakan drive yang telah dipasang oleh sistem, memiliki filesystem berbeda dari HOME, dan dapat ditulis oleh akun panel. Direktori mount harus absolut, tanpa symlink, terpisah dari HOME dan state. Panel tidak memformat atau memasang disk. Periksa sumber aktual. Contoh ini menggunakan nama arsip dan mount /mnt/arsip.

```bash
findmnt -T /mnt/arsip
./homelabs -register-volume arsip=/mnt/arsip
./homelabs
```

Pasang drive secara permanen sebelum pendaftaran, misalnya dengan entri fstab berdasarkan UUID ke jalur tetap (`defaults,nofail,...`) dan `systemctl daemon-reload`, agar mount tersedia sejak boot tanpa sesi desktop. Jalur automount sesi pengguna (`/media/<pengguna>/<label>`) hilang saat logout dan tidak terpasang sebelum login; bila jalur itu yang didaftarkan, volume hanya tersedia selama sesi tersebut hidup. Jalankan pendaftaran sekali saat panel berhenti. Gunakan opsi -state yang sama jika sebelumnya disesuaikan. Registrasi membuat direktori privat HomeLabsBackup dan penanda pada drive. Jangan gunakan folder pendaftaran lama untuk drive lain. Setiap drive tambahan memerlukan nama unik. Pemetaan memeriksa sumber, tipe, ID filesystem, penanda dan inode. Perubahan nama perangkat bisa menahan akses sampai diperiksa operator. Volume berbeda masih bisa berada di perangkat fisik yang sama.

Buka Backup → Pengaturan Backup. Pilih volume, beri nama tujuan, tekan Tambah dan Uji. Drive yang belum tersedia tidak bisa dipilih. Backup berikutnya menulis salinan utama ke HOME dan salinan terverifikasi ke setiap tujuan aktif. Jeda menghentikan salinan baru. Lepas menghapus profil dari daftar tanpa menghapus isi drive. Salinan tambahan memiliki nama tujuan di daftar Cadangan. Pilih Verifikasi atau Pulihkan salinan lalu masukkan nama database baru. HOME harus tersedia sebagai lokasi pemulihan. Panel tidak menghapus salinan tambahan secara otomatis. Periksa kapasitas secara berkala. Kegagalan salinan tambahan menahan retensi jadwal meskipun arsip utama sudah dibuat.

Tampilan Files panel menjelajahi akar volume terdaftar (HOME dan drive terdaftar) dengan salin, pindah, dan unggah; folder privat panel tetap dikunci dan nama tujuan yang sudah ada ditolak. Lalu lintas baca lama tetap dibatasi ke direktori Files. Sediakan folder Files terpisah di akar drive yang hendak dibaca lewat lalu lintas lama. Hanya bagikan volume pilihan. Contoh berikut mengaktifkan HOME serta arsip.

```bash
./homelabs -files -share-volumes arsip
```

Untuk beberapa volume, pisahkan nama dengan koma. Gunakan argumen yang sama di ExecStart jika memakai systemd. Direktori HomeLabsBackup tidak dibagikan. Perubahan status volume dapat dilihat di panel dan riwayat aktivitas.

## Pemulihan setelah boot

Untuk volume yang sudah terdaftar pada v33 atau lebih lama, hentikan panel, salin state secara privat, lalu periksa sumber dan mode mount dengan `findmnt -T /HOME`. Hanya jika drive asli sudah terpasang dan dapat ditulis, jalankan `./homelabs -verify-home` sekali dengan akun dan opsi -state yang sama. Perintah ini mencocokkan dua penanda lama dan menyimpan identitas filesystem. Tidak ada penimpaan identitas lama. Jika gagal, periksa volume dan state. Jangan menghapus penanda untuk memaksa pemasangan.

Panel dapat dibuka saat drive terlambat muncul, termasuk dengan -files. Saat volume belum terverifikasi, Files ditahan, jadwal menunggu dan instalasi tidak dimulai. Pemeriksaan menggunakan penanda, inode, ID dan tipe filesystem, akar serta sumber dari mountinfo dan mode baca/tulis. Perubahan nama perangkat juga dapat menahan layanan. Pemeriksaan tidak menjamin kesehatan anggota RAID atau gabungan drive.

Untuk menjalankan panel saat boot dengan systemd pengguna, gunakan akun Linux biasa. Selesaikan setup terlebih dahulu. Contoh unit memakai direktori `~/Home-Labs`, state bawaan dan mengaktifkan Files. Sesuaikan WorkingDirectory dan ExecStart dalam salinan unit jika perlu. Hapus -files bila akses Files tidak diinginkan. Variabel opsional seperti HL_DOCKER_SOCKET dibaca dari `~/.config/homelabs/panel.env` dengan satu pengaturan per baris. Gunakan izin 0600. Hentikan panel manual sebelum memulai unit.

```bash
install -Dm644 tools/homelabs.service ~/.config/systemd/user/homelabs.service
systemctl --user daemon-reload
systemctl --user enable --now homelabs.service
systemctl --user status homelabs.service
loginctl show-user "$USER" -p Linger
```

Jika Linger tidak aktif, layanan pengguna umumnya menunggu login. Administrator host dapat mengaktifkan linger untuk akun panel setelah meninjau layanan pengguna lain. Unit tidak mengaktifkan daya perangkat, memasang drive atau menjalankan Docker sendiri.

Instalasi baru sejak v34 menyimpan identitas container, urutan dependensi, inode data dan status yang diminta melalui panel. Compose memakai restart no dan create_host_path false. Saat ID boot berubah, panel menunggu HOME, memeriksa manifest, container lama, satu bind yang diharapkan, direktori data tidak kosong dan kebijakan restart. Dependensi harus berjalan dan lulus healthcheck bila tersedia. Panel mencatat percobaan sebelum meminta start, maksimal satu permintaan per layanan per boot. Setelah 16 putaran pemeriksaan yang tidak tuntas, lihat aktivitas dan periksa layanan secara manual. Jika status meragukan, periksa isi data dan log sebelum memulai ulang.

Instalasi v33 tetap memakai kontrol manual. Gunakan tombol Stop panel untuk mencatat keputusan berhenti. Perubahan langsung lewat CLI Docker tidak tercatat. Panel tidak membuat ulang container, tidak memperbaiki database dan tidak melanjutkan penghapusan terputus. Pemeriksaan folder tidak memvalidasi isi database. Jadwal yang tertunda menunggu volume. Jurnal impor, backup dan restore SQLite yang tertinggal dalam status running ditandai interrupted. Periksa data dan cadangan sebelum mencoba kembali. Sesi terminal lama tidak dipulihkan.

## Jalankan pertama kali

Ekstrak ZIP di direktori pribadi di luar /HOME. Gunakan akun Linux biasa pada komputer yang Anda percaya. Dari direktori hasil ekstraksi jalankan perintah berikut.

```bash
sha256sum -c SHA256SUMS
chmod +x homelabs build/homelabs-linux-*
./homelabs -init
./homelabs
```

Buka [Home Labs](http://localhost:8787) di komputer yang menjalankan program. Tekan **Mulai setup**, buat admin, lalu masuk kembali. Menu lonceng berisi **Keluar**. Hentikan dengan Ctrl+C. Untuk menjalankan lagi, cukup pakai `./homelabs`. Jika port sibuk, gunakan `./homelabs -port 8790` dan sesuaikan alamat.

Jalankan inisialisasi sekali saja dan segera selesaikan setup. Selama setup terbuka, pengguna lokal lain yang dapat mengakses port juga dapat membuat akun pertama. Program hanya mendengarkan 127.0.0.1 dengan Host localhost atau 127.0.0.1 dan port yang sama. Jangan pasang proxy publik atau meneruskan port ke LAN. Pada Armbian tanpa layar, buka sesi SSH dari komputer Anda dengan penerusan lokal berikut. Ganti nama akun dan alamat server sesuai perangkat.

```bash
ssh -N -L 127.0.0.1:8787:127.0.0.1:8787 pengguna@alamat-server
```

Biarkan sesi SSH aktif, lalu gunakan http://localhost:8787 di browser komputer Anda. Di Android gunakan fitur penerusan port lokal klien SSH dengan port dan tujuan yang sama.

## Daftarkan volume sebelum menggunakan data

Pastikan /HOME sudah terpasang pada drive yang dikehendaki dan hanya dapat diubah operator tepercaya. Periksa dengan `findmnt -T /HOME`. Setelah inisialisasi akun dan saat layanan berhenti, jalankan sekali dari akun Linux yang sama.

```bash
./homelabs -register-home
./homelabs
```

Pendaftaran menulis penanda .homelabs-volume ke /HOME dan volume ke direktori state. Jangan jalankan saat drive terlambat terpasang. Bila identitas berubah, hentikan layanan, periksa drive, lalu jalankan kembali setelah volume asli kembali. Tanpa pendaftaran, login, Dashboard dan katalog tetap dapat digunakan. Gunakan volume uji tersendiri. Jangan memakai data produksi.

## Data dan akses

- Direktori akun Linux mengikuti XDG_CONFIG_HOME/homelabs atau ~/.config/homelabs. Opsi -state menerima direktori privat lain. Gunakan akun OS dan lokasi yang sama setiap menjalankan program. Jangan hapus atau timpa direktori tersebut. Jika hilang atau rusak, pulihkan dari cadangan tepercaya sebelum menjalankan kembali. Startup biasa akan gagal jika berkas akun tidak valid.
- Kata sandi disimpan sebagai hash PBKDF2-SHA256 dengan salt acak. Sesi disimpan di RAM selama maksimal delapan jam dan berakhir saat proses berhenti. Cookie lokal memakai HttpOnly dan SameSite Strict. HTTPS opsional menggunakan cookie Secure. Batas tidak aktif bawaan 30 menit. Belum ada pemulihan akun lewat web.
- CPU, RAM, uptime, suhu dan trafik dibaca dari Linux jika tersedia. Suhu SSD/HDD diambil dari hwmon kernel (`drivetemp` untuk SATA, `nvme` untuk NVMe) bila tersedia. Tanpa /HOME, kapasitas volume akan kosong. Program tidak membuat atau memasang volume, tetapi installer sistem `install.sh` membuat `/HOME/Files` dan mendaftarkan HOME sekali bila penanda belum ada.
- Files nonaktif secara bawaan pada program manual. Untuk mengujinya, sediakan direktori /HOME/Files pada mount yang sama dengan /HOME khusus untuk berkas biasa yang boleh dilihat admin. Jalankan `./homelabs -files` pada Linux dengan openat2 dan STATX_MNT_ID. Installer sistem menjalankan layanan dengan `-files` secara bawaan; atur `HL_NO_FILES=1` pada `install.sh` untuk mematikannya. Jangan tempatkan konfigurasi, data instalasi, cadangan, rahasia atau perangkat di folder tersebut. Direktori lain di /HOME tidak dibagikan. Maksimal 5.000 entri per folder dan 128 KiB untuk pratinjau teks. Dukungan pelepasan media saat transfer belum lengkap.

## Cakupan dan pengembangan

Versi pengembangan untuk akses lokal. Lihat [inventaris 118 rute](docs/CAKUPAN-v40.md). HTML asli tetap merupakan simulasi dan acuan visual. Layar modul Vue baru menggunakan sebagian gaya serta logo dari acuan. Detail visual dan interaksi belum seluruhnya sesuai.

| Modul | Cara mencoba dan batas |
|---|---|
| Aplikasi | Jelajahi 28 entri, cari nama, pilih kategori, urutan atau kisi. Logo dimuat saat katalog dibuka. 27 templat uji, termasuk proyek dengan beberapa layanan. Qucloud tetap Segera. |
| Container | Log, statistik, operasi layanan, batas CPU dan RAM pada container yang dipilih, serta pelepasan instalasi beridentitas sejak v33. Status, log, statistik dan operasi dasar diuji pada Engine 27.5.1. |
| Database | SQLite lokal, daftar tabel, impor ke nama baru, ekspor dan penghapusan berkas milik panel. Buka Sumber untuk koneksi eksternal. Lihat cakupan mesin di bawah. |
| Backup | Salinan SQLite, proteksi, retensi, aktivitas, verifikasi, pemulihan ke nama baru dan jadwal. Salinan tambahan tersedia di HOME atau drive terdaftar. NAS melalui mount Linux, ZIP Files, pengaturan, aplikasi, manifest dan lima mesin database. Ekstraksi ZIP atau impor database lokal ke nama baru. |
| Pengaturan | Profil, notifikasi terbaru, tema, identitas host, waktu, jaringan, sesi, TOTP, passkey, manifest versi lokal dan permintaan daya opsional. Belum ada pemasangan pembaruan otomatis. |
| Storage | Kapasitas HOME dan inventaris dasar lsblk tiap 10 detik jika tersedia, termasuk suhu drive dari hwmon bila tersedia. Installer sistem membuat dan mendaftarkan `/HOME` sekali. Kartu volume dan kartu drive yang partisinya terdaftar sebagai volume membuka Files; drive lain hanya inventaris sampai didaftarkan sebagai volume dan dibagikan dengan `-share-volumes`. Akses berkas terbatas pada izin di atas. Volume tambahan mendukung kapasitas, Files dan backup. Belum ada penggabungan atau pemasangan otomatis. |
| Terminal | Antarmuka xterm.js, PTY WebSocket, pencarian, minimalkan dan layar penuh. Perlu pemetaan OS di bawah. Bash lokal diuji melalui PTY. Tersedia ukuran huruf, pencarian dua arah dan tombol sentuh. |

### Keamanan akun

Di Pengaturan → Keamanan, masukkan kata sandi saat ini, pilih Aktifkan 2FA, simpan kunci manual secara privat di aplikasi autentikator lalu konfirmasi kode. Gunakan kode enam digit terbaru. Setiap kode hanya berlaku satu periode 30 detik. Jam server dan telepon harus sinkron. Tidak ada kode pemulihan otomatis. Lindungi direktori state dan salinannya karena menyimpan kunci TOTP. Penggantian kata sandi mengakhiri semua sesi.

### Passkey dan daya

Gunakan http://localhost:8787 dari awal. Sesi browser untuk alamat IP terpisah. Di Pengaturan → Keamanan, isi kata sandi dan kode baru jika TOTP aktif, lalu pilih Tambah passkey. Gunakan browser yang mendukung WebAuthn dan konversi JSON bawaan. Pendaftaran serta penghapusan memerlukan verifikasi ulang. Login passkey menggunakan verifikasi pengguna pada autentikator. Simpan salinan privat seluruh direktori state, termasuk passkeys, connections dan connections.key.

Aksi daya nonaktif secara bawaan. Installer memasangnya hanya bila diminta eksplisit: `python3 tools/install.py --unit --power` menulis Environment=HL_POWER=1 pada unit (tanpa opsi itu tidak ada baris HL_POWER; --no-power menulis =0 eksplisit yang mengalahkan panel.env; pilihan lama dipertahankan saat upgrade dan rollback). Begitu pula `--hostname`/`--no-hostname` untuk HL_HOSTNAME. HL_POWER=1 mengizinkan permintaan ke systemctl tanpa dialog host. Akun layanan tetap harus memiliki izin OS. Jangan mengaktifkannya di server bersama. Sistem meminta verifikasi ulang dan konfirmasi hostname. Pemeriksaan versi membandingkan versi 33 dengan berkas release.json milik operator di direktori state, misalnya `{"version":33}`. Tidak ada unduhan atau eksekusi paket.

### Sumber database

Tentukan HL_DB_ENDPOINTS sebelum menjalankan panel. Formatnya daftar dipisahkan koma. Contoh untuk mesin pengujian lokal berikut memakai port bawaan.

```bash
HL_DB_ENDPOINTS='postgresql@127.0.0.1:5432,redis@127.0.0.1:6379' ./homelabs
```

Gunakan Database → Sumber → Hubungkan server. Gunakan akun terpisah dengan izin minimum dan sumber khusus uji. Koneksi selain loopback memakai TLS. Nama yang dapat diubah dibatasi ke awalan hl_ diikuti huruf kecil, angka atau garis bawah. Jangan menggunakan awalan itu untuk objek yang tidak dikelola panel. Profil pengelola disimpan terenkripsi dengan kunci lokal yang berada dalam direktori state yang sama. Orang yang dapat membaca seluruh state bisa mengakses keduanya.

| Mesin | Lingkup v40 |
|---|---|
| postgresql | Katalog logis, role login terbatas, CONNECT, TEMPORARY, CREATE, ganti kata sandi, cabut akses. Belum mengelola hak per tabel. |
| redis | Halaman SCAN untuk hl_*, string baru dan TTL, metadata serta hapus satu key setelah konfirmasi. Tombol muat berikutnya, detail ukuran dan TTL. |
| mysql, mariadb | Tes koneksi, daftar dan pembuatan database utf8mb4. Akun hl_ pada 127.0.0.1, ganti sandi dan izin SELECT atau SELECT, INSERT, UPDATE, DELETE. Metadata charset, collation, tabel, ukuran dan izin akun lokal. Penghapusan katalog diblokir. |
| mongodb | Tes koneksi dengan authSource admin, daftar dan pembuatan database melalui koleksi home_labs. Pengguna bertanda profil, izin read atau readWrite, cabut dan ganti sandi. Penghapusan katalog diblokir. |
| sqlite | Lokasi /HOME/database/SQLite. Impor berkas sampai 64 MiB. Unduhan ekspor terikat sesi selama 10 menit. |

Administrasi pengguna MySQL dan MariaDB memerlukan profil lokal IPv4 dan izin administrasi yang sesuai. Kata sandi aplikasi SQL 12–128 karakter ASCII dari huruf, angka dan simbol !@#$%^&*+=._?-. Gunakan nama akun maksimal 32 karakter. MySQL memerlukan dukungan partial_revokes. Operasi DDL SQL terpisah dapat gagal sebagian. Periksa grant aktual sebelum menggunakan akun. Gunakan mesin uji khusus.

Backup berjalan di server selama panel aktif. Jadwal harian, Senin atau tanggal 1 menggunakan WIB. Retensi bawaan tujuh versi per jadwal. Versi terlindungi dilewati. Arsip lama tanpa metadata sumber tidak dapat dihapus lewat panel. Tujuan pada HOME memakai /HOME/backup/targets/ dan ikut terdampak jika drive utama rusak. Melepas tujuan mempertahankan isi. Jangan menjadikan salinan lokal sebagai satu-satunya cadangan.

### Docker dan Custom

Installer sistem `install.sh` memasang dependensi melalui apt pada Debian/Ubuntu: Docker Engine (`docker.io`), plugin Compose (`docker-compose-v2` atau `docker-compose`), `util-linux`, `iproute2`, `curl`, `ca-certificates` dan `smartmontools`, lalu menjalankan layanan docker, menunggu `/run/docker.sock`, dan menulis `HL_DOCKER_SOCKET=/run/docker.sock` pada unit panel. Bila ufw atau firewalld aktif, installer membuka port panel hanya menuju alamat bind yang dipilih. Atur `HL_NO_DOCKER=1` untuk melewati pemasangan Docker, `HL_SKIP_DEPS=1` untuk melewati semua dependensi, atau `HL_DOCKER_SOCKET=<jalur absolut>` untuk memakai socket lain; jangan membuka daemon melalui TCP. Pada program manual, socket dicari berurutan dari `HL_DOCKER_SOCKET`, socket rootless `$XDG_RUNTIME_DIR/docker.sock`, lalu `/run/docker.sock` sistem. Akses Docker dapat memberi kewenangan luas setara root pada host. Docker CLI dan plugin Compose dengan dukungan up --wait diperlukan. Lingkungan uji terisolasi tetap memakai socket terpisah.

Untuk resep lama satu layanan yang sudah diperiksa sendiri, buat recipes/ID.json di direktori state. ID mengikuti internal/httpapi/apps.json. Isi bidang Image dengan nama image beserta @sha256 dan digest lengkap, Port dengan angka port internal, Data dengan direktori absolut di dalam container. Verifikasi arsitektur, hak akses, folder dan kebutuhan aplikasi sebelum mengaktifkan resep. Kategori database dan Qucloud dikecualikan. Tombol Pasang hanya muncul untuk konfigurasi yang tersedia.

Custom memerlukan HL_CUSTOM=1. Manual mendukung satu layanan. Impor menerima satu hingga delapan layanan dengan image terkunci memakai digest, depends_on dalam bentuk daftar dan satu volume per layanan. Gunakan ./data:/lokasi untuk satu layanan atau ./data/nama-layanan:/lokasi untuk beberapa layanan. Boleh satu port per layanan, wajib ada setidaknya satu port dalam proyek. Format port HOST:CONTAINER dengan bind lokal 127.0.0.1. Kunci YAML di luar skema ditolak. Tidak ada pemasangan otomatis untuk proyek yang terputus. Saat proses dimulai lagi, periksa pekerjaan berstatus interrupted sebelum mencoba ulang. Restart Docker disetel no. Aksi batal hanya saat persiapan atau pull. Batas sumber daya dapat diterapkan langsung pada container yang dipilih, belum persisten saat container dibuat ulang.

Uninstall memerlukan registrasi v33 yang cocok dengan inode dan sidik manifest, nama instalasi serta token singkat. Instalasi lama yang belum memiliki penanda tidak boleh dihapus otomatis. Periksa dan cadangkan data sebelum menyetujui penghapusan. Pembatasan mount tidak menggantikan isolasi OS. Jangan mengubah mount atau direktori instalasi saat pekerjaan sedang berjalan.

### Terminal lokal

Secara bawaan terminal tertutup. HL_TERMINAL_USER harus menunjuk akun Linux terbatas yang berbeda dari proses panel, dengan grup privat tunggal, tanpa akses Docker, state, data sensitif atau hak admin. Proses panel menolak berjalan sebagai root untuk PTY. Backend membutuhkan kebijakan sudo lokal yang sudah dikonfigurasi untuk menjalankan hanya /bin/bash --noprofile --norc -i sebagai akun tersebut tanpa permintaan kata sandi. Jangan berikan akses sudo umum. Satu sesi per proses, maksimal 30 menit dan batas tanpa input 10 menit. Hindari perintah yang meninggalkan proses latar. Pembersihan seluruh proses turunan belum tervalidasi. Jangan aktifkan pada lingkungan bersama.

Terminal container memerlukan HL_CONTAINER_SHELL=1, verifikasi ulang dan container terkelola dengan /bin/sh yang dapat dipakai UID 65534. Installer sistem menetapkan HL_CONTAINER_SHELL=1 pada unit panel bila Docker aktif; program manual tetap memerlukan variabel itu secara eksplisit. Daya dan terminal lokal tidak diaktifkan otomatis.

### Verifikasi

Lihat [hasil uji v35](docs/UJI-v35.md) untuk skenario Docker Engine, MySQL, MariaDB, dua volume data dan pemadaman VM. Pengujian fisik ARM64 masih diperlukan. Jangan gunakan sebagai satu-satunya tempat menyimpan data penting.

Build diuji memakai Go 1.24.6 dan Node.js 24.24.0. Gunakan toolchain yang sesuai, npm dan akses unduhan dependensi. Dari akar proyek jalankan `bash tools/build.sh`. Untuk pengujian tambahan gunakan `go test -race ./...` pada Linux AMD64 dengan toolchain C dan `python3 tests/e2e/panel.py` dengan Playwright dan Chromium. Variabel CHROMIUM dan HL_BINARY dapat diarahkan ke program yang diuji. Untuk demo Vue jalankan `cd web && npm ci && npm run dev`. Data contoh ada di web/src/demo.js. Build standar Vite mengecualikan modul contoh.

## Rincian integrasi

POST /_core/setup dan /_core/login menerima JSON dengan username serta password. Origin wajib cocok dengan alamat lokal. Setup sukses mengirim 303 ke /login, login sukses memberi 204 beserta cookie. GET /_core/session memberi {"authenticated":true} atau 401. POST /_core/logout mencabut sesi lalu mengirim 303. Semua jalur privat memeriksa sesi.

GET /_core/events mengirim snapshot awal dan metrics tiap detik. Snapshot baru juga dikirim saat kapasitas volume berubah. Kolom tambahan interfaces berisi daftar dengan name, state, bytesRecv, bytesSent, time dalam detik dan laju byte per detik jika tersedia. Contoh saat sensor dan volume belum tersedia mengikuti bentuk di bawah ini.

```json
{"seq":2,"at":1800000000,"cpu":{"percent":12},"memory":{"usedBytes":1000000000,"totalBytes":4000000000},"temperature":null,"uptimeSec":42,"interfaces":[],"network":null,"storage":{"drives":null,"volumes":[{"id":"home","name":"home","ready":false,"status":"Belum terdaftar"}]},"deploy":null}
```

GET /_core/files?volume=home&path=Files menampilkan entries dengan name, folder, bytes dan date dalam milidetik. GET /_core/files/preview dan GET /_core/files/download menerima parameter yang sama dengan nama berkas pada akhir path relatif.

## Pemeriksaan v47

Untuk unit pengguna yang perlu aktif sebelum login, aktifkan linger pada akun layanan sesuai kebijakan host dengan `loginctl enable-linger "$USER"`. Periksa `loginctl show-user "$USER" -p Linger`. Uji boot dari klien terpisah sebelum membuka sesi interaktif. Kode 401 pada GET /_core/session tanpa cookie menunjukkan panel menjawab. Periksa juga identitas penyimpanan dan kondisi setiap layanan. Jangan gunakan -init saat upgrade.

Bila upgrade gagal sebelum penggantian, periksa biner aktif dan salinan berdasarkan SHA256SUMS paket lama. Bila biner baru sudah terpasang dan gagal mulai, hentikan unit, amankan state terbaru, lalu uji biner salinan bersama salinan state sebelum upgrade di lokasi terpisah. Jangan menghapus file konflik, melakukan registrasi ulang atau menjalankan dua panel terhadap data yang sama. [Lihat cakupan](docs/UJI-v47.md).

## Operasi v48

Gunakan petunjuk pemasangan dan upgrade di awal halaman. Setelah upgrade, periksa nomor v48 di Tentang Home Labs dan GET /_core/updates dengan sesi admin. Pastikan layanan yang sengaja dihentikan tetap berhenti. Periksa kesehatan penyimpanan sebelum mengaktifkan Docker. Jangan menginisialisasi HOME yang belum terpasang. Setelah restore aplikasi, data lama berada di /HOME/restore dan container tetap berhenti. [Uji](docs/UJI-v48.md) dan [pekerjaan tersisa](docs/SISA-PEKERJAAN-v48.md) membatasi cakupan paket ini.
