## Perubahan v49

118 metode dan jalur dipertahankan. [Files](FILES-v49.md) menambah order dan q. [Custom](CUSTOM-v49.md) mendukung konfigurasi multipart. POST profil memerlukan endpointId yang sama dengan ID sumber saat tersambung kembali. PATCH berlaku pada profil aktif. Status yang tidak cocok menghasilkan 409. Statistik container menyertakan blockIO dari blkio_stats. Pelanggan SSE berbagi data storage per nomor urut. Pencabutan atau kedaluwarsa sesi membatalkan konteks permintaan aliran, PTY dan transfer privat.

# Kontrak API dan aliran data

**Database v26 · 19 Desember 2026.** [Keputusan Database](DATABASE.md) mengunci alur menu dan penyimpanan. Mesin mandiri baru memakai `/HOME/database/<NamaInstalasi>/`. SQLite mandiri memakai `/HOME/database/SQLite/<nama>.db`. Pertahankan lokasi instalasi lama dan data bawaan aplikasi. Tampilan Database v1.2 Night dan seluruh logo terbaru dikunci.

**Katalog v10.3 Night · dikunci 19 Desember 2026.** [Katalog v10.3](../Home-Labs-Katalog-v10.3-Night.html) menjadi acuan untuk 28 entri serta penanda Update di aplikasi dan container. Baca [daftar aplikasi dan aturan pemeriksaan](KATALOG.md). Untuk bagian lain, pertahankan acuan sebelumnya. Ikon proyek pribadi masih sementara. Gunakan GET `/_core/updates` untuk membaca status dan GET `/_core/events` untuk pemberitahuan perubahan. Format laporan lokal bukan kontrak API produksi.

**Rancangan implementasi · 19 Desember 2026**

[Pedoman proyek](../AGENTS.md) menetapkan teknologi dan perilaku antarmuka. [Standar penamaan API](PENAMAAN-API.md) menetapkan metode dan jalur wajib untuk seluruh backend. Daftar di sini membahas bagian yang telah memiliki rancangan teknis. Nama event, skema JSON dan pembagian modul masih berupa rancangan. Paket v30 berisi simulasi HTML, termasuk Glass v5 dan Container v2.3 Night. Endpoint ini belum dijalankan.

## Akses awal dan sesi

Ikuti [aturan autentikasi](AUTENTIKASI.md). Gunakan nama API resmi Opsi B. Alur dan pembatasan akses wajib diterapkan di server sebelum fallback ke aplikasi Vue.

| Permintaan | Respons yang diharapkan |
|---|---|
| `GET /welcome` atau `GET /setup` | Hanya tersedia selama izin awal lokal berlaku. Setelah setup atau dari jalur publik, kembalikan 404 tanpa formulir. |
| `POST /_core/setup` | Hanya sekali secara lokal. Setelah transaksi berhasil, kirim 303 ke `/login` tanpa sesi autentikasi. Permintaan berikutnya mendapat 404. |
| `POST /_core/login` | Terbitkan sesi baru hanya setelah semua faktor yang diperlukan berhasil. |
| `POST /_core/logout` | Cabut sesi di server, hapus cookie dan arahkan ke Login. |
| Dashboard dan layanan privat | Tanpa sesi, arahkan navigasi halaman ke Login setelah setup. Tolak API, SSE dan pembukaan WebSocket dengan 401 jika sesi tidak sah atau 403 jika izin kurang. |

Kirim `Cache-Control: no-store` untuk halaman autentikasi dan respons privat. Periksa ulang status ketika halaman dipulihkan dari riwayat browser. Jika status instalasi tidak dapat diverifikasi, hentikan alur dengan 503 tanpa membuka setup.

## 1. Saat dashboard dibuka

1. Ketika proses Go mulai, jalankan kolektor metrik. Simpan hasil terakhir beserta waktu sampel di RAM. Kolektor tetap bekerja walau belum ada browser.
2. Setelah server memvalidasi sesi, Vue menggambar tata letak dan membuka satu koneksi SSE untuk halaman dashboard. Tampilkan tanda `—` pada nilai yang belum tersedia.
3. Server memeriksa sesi, mendaftarkan pelanggan dan mengambil snapshot awal secara konsisten. Kirim snapshot segera, lalu lakukan flush. Hindari kehilangan perubahan di antara pembacaan snapshot dan pendaftaran pelanggan.
4. Setelah snapshot, hanya kirim kelompok data yang berubah. Pembacaan disk yang lambat tidak boleh menahan CPU, RAM atau jaringan.
5. Bila koneksi terputus, pertahankan nilai terakhir dengan penanda data lama. Saat tersambung kembali, server mengirim snapshot baru dan klien mengganti status lama.
6. Saat halaman ditutup, lepaskan pelanggan dan hentikan pengiriman. Batasi antrean per klien. Jika klien tertinggal, kirim snapshot segar agar penggunaan RAM tidak terus bertambah.

## 2. Pembagian jalur

| Metode dan jalur | Tanggung jawab |
|---|---|
| `GET /_core/events` | SSE untuk snapshot, perubahan metrik, volume dan aktivitas. |
| `GET /_core/storage` | Detail volume dan drive untuk Storage Manager. |
| `GET /_core/files` | Daftar isi berdasarkan ID volume dan jalur relatif yang diizinkan. |
| `GET /_core/files/preview` | Pratinjau berkas yang didukung dengan batas ukuran. |
| `GET /_core/files/download` | Unduhan setelah memeriksa ulang lokasi dan izin. |
| `GET /_core/deployments/history` | Hasil deploy terbaru, filter hasil, urutan menurun dan paginasi. |
| `GET /_core/deployments/active` | Proyek Docker berjalan dan layanan native terdaftar yang merespons pemeriksaan kesehatan. |
| `GET /_core/terminal/ws` | Upgrade ke WebSocket untuk sesi terminal yang diizinkan. Jalur tetap nonaktif sampai kontrol akses siap. |

Validasi sesi dan izin untuk setiap jalur. Bedakan permintaan tidak sah, lokasi tidak tersedia, dan sumber data yang gagal. Jangan kirim konfigurasi Compose, kredensial, isi environment, atau keluaran galat mentah ke antarmuka.

### Katalog Aplikasi v10.3 dan tampilan dasar v9

Tampilan mengikuti [Aplikasi v9](../Home-Labs-Aplikasi-v9.html). Gunakan metode dan jalur resmi di bawah. Mesin yang disetujui adalah Docker Engine dengan Compose. Lihat [keputusan deploy](DEPLOY.md).

| Permintaan | Perilaku yang diusulkan |
|---|---|
| `GET /_core/apps` | Kembalikan ID stabil, nama, ikon, kategori dan status pemasangan setiap aplikasi. |
| `GET /_core/deployments/options` | [Kontrak Custom Install v2](CUSTOM-INSTALL.md) untuk alamat bind, jaringan, perangkat dan batas ikon. Periksa izin pemasang dan gunakan `Cache-Control: no-store`. |
| `POST /_core/deployments/validate` | Normalisasi sumber katalog, custom atau impor. Periksa semua port dan folder. Kembalikan ringkasan aman dan ID rencana berumur pendek. |
| `POST /_core/deployments` | Pakai ID rencana dan kunci idempotensi. Validasi ulang sebelum eksekusi. |
| `GET /_core/installations/{id}/removal-plan` | Tampilkan cakupan penghapusan dan token konfirmasi singkat terikat sesi, ID dan manifest. |
| `DELETE /_core/installations/{id}` | Verifikasi izin, token dan nama. Gunakan ID internal untuk mencari lokasi. Tolak jalur dari klien. |
| `POST /_core/installations/{id}/update` | Khusus aplikasi image lokal Layar Rumah. Sinkronkan source tertanam panel, bangun image, buat ulang container, pertahankan data, konfigurasi, batas, dan maksud berjalan/berhenti. Kembalikan ID pekerjaan. |
| `GET /_core/jobs/{id}` | Kembalikan progres atau hasil akhir yang aman ditampilkan. |

Sesudah pekerjaan selesai, muat ulang status katalog. Tampilkan Terpasang hanya setelah server mengonfirmasi instalasi. Jika gagal, tampilkan alasan singkat dan izinkan percobaan ulang. Jika sumber status tidak tersedia, hindari menganggap aplikasi belum terpasang. Layanan yang berhenti tetap terpasang. Simulasi HTML tidak menjalankan permintaan ini.

### Kapasitas server

`GET /_core/resources` mengembalikan kapasitas server target. Untuk penyuntingan, kirim `installationId` agar server memperhitungkan kembali alokasi milik instalasi itu tanpa menghitungnya dua kali. Contoh berikut hanya untuk pengujian.

```json
{
  "totalCpu": 4,
  "allocatableCpu": 3,
  "totalRamMiB": 8192,
  "allocatableRamMiB": 4608,
  "allowUnlimited": true,
  "revision": "demo-01"
}
```

- Hitung CPU efektif dan RAM yang dapat digunakan proses pada host dengan memperhatikan batas sistem. Bedakan kapasitas total, pemakaian sesaat, serta plafon alokasi sesuai kebijakan server. Hitung ruang untuk sistem, layanan pendamping dan alokasi aktif. Jangan menyimpulkan kuota dari persentase idle, RAM kosong semata, jumlah core HP atau angka contoh.
- Batasi maksimum pilihan pada nilai terkecil antara total dan plafon alokasi. Bulatkan ke bawah dalam langkah 0,25 vCPU dan 128 MiB. Tampilkan RAM dalam GiB bila sesuai. Satu GiB sama dengan 1.024 MiB.
- Muat saat form dibuka dan sebelum menjalankan perubahan. Jika nilai tidak diketahui, tampilkan tanda pisah dan opsi mencoba lagi. Jika tidak ada alokasi, tampilkan Tidak tersedia. Nonaktifkan tindakan terkait. Jangan menafsirkan kedua kondisi itu sebagai izin tanpa batas.
- Usulan permintaan validasi dan perubahan pengaturan membawa `cpuMax`, `ramMaxMiB`, `revision` dan identitas layanan utama. Gunakan null eksplisit untuk tanpa batas hanya jika server mengizinkannya. Nilai 0 pada slider HTML adalah posisi UI. Jangan mengirim 0 sebagai besaran resource.
- Validasi kembali di bawah kunci alokasi. Bila kapasitas berubah dan pilihan tidak lagi berlaku, kembalikan konflik beserta kapasitas terbaru. Pertahankan nilai lama untuk ditinjau pengguna. Jangan memotong pilihan otomatis. Simpan perubahan melalui `PATCH /_core/installations/{id}/resources` dan kembalikan nilai efektif.
- Profil demo HTML statis memakai contoh di atas. Produksi wajib mengambil respons nyata, memeriksa izin pengguna dan menghapus semua ketergantungan pada profil demo.

## 3. Format SSE

Gunakan tipe respons `text/event-stream`. Pisahkan setiap event dengan satu baris kosong. Angka di bawah adalah contoh format dan tidak boleh menjadi cadangan ketika server gagal mengirim nilai.

```text
id: 41
event: snapshot
data: {"seq":41,"at":1800000000,"cpu":{"percent":24},"memory":{"usedBytes":3435973837,"totalBytes":8589934592},"temperature":{"celsius":46},"uptimeSec":132120,"network":{"id":"eth0","rxBps":19456,"txBps":179200},"storage":null,"deploy":null}

id: 42
event: storage
data: {"seq":42,"at":1800000001,"volumes":[{"id":"home","name":"HOME","usedBytes":12000000000,"totalBytes":30000000000,"availableBytes":18000000000}]}

id: 43
event: metrics
data: {"seq":43,"at":1800000002,"cpu":{"percent":25},"network":{"id":"eth0","rxBps":20480,"txBps":163840}}

```

| Medan | Makna |
|---|---|
| `seq` | Urutan event dalam satu sesi aliran. Setelah reconnect, terima snapshot baru walau nomor urut kembali kecil. |
| `at` | Waktu sampel dalam detik Unix. Format tanggal dan jam mengikuti perangkat pengguna. |
| `rxBps`, `txBps` | Byte per detik untuk unduh dan unggah. Gunakan selisih penghitung byte dibagi selang waktu aktual. |
| `usedBytes`, `totalBytes`, `availableBytes` | Byte mentah. Frontend bertanggung jawab atas format satuan tampilan. |
| `percent`, `celsius`, `uptimeSec` | Persentase 0–100, suhu dalam °C dan waktu aktif dalam detik. |

Snapshot mengganti seluruh status. Pada event pembaruan, kelompok yang tidak dikirim mempertahankan nilai lama. Nilai `null` menandakan data belum tersedia. Angka nol adalah hasil pengukuran yang sah. Untuk jaringan, buang selisih negatif jika penghitung direset dan mulai ulang sampel saat antarmuka berubah. Batasi data grafik pada satu menit terakhir.

## 4. Deploy dan penyimpanan

- Dashboard menampilkan tiga entri. Di halaman lengkap, gunakan contoh permintaan `GET /_core/deployments/history?result=all&page=1&pageSize=10`. Filter hasil sebelum menghitung jumlah dan memotong halaman. Nilai filter riwayat yang diusulkan ialah `all`, `success`, dan `failed`.
- Filter **Aktif** memakai daftar proyek berjalan. Contoh permintaan `GET /_core/deployments/active?page=1&pageSize=10`. Hasil deploy terakhir dan keadaan container saat ini merupakan dua informasi berbeda.
- Contoh entri native aktif: `{"name":"qucloud","native":true,"count":1,"containers":0}`. UI menampilkan “Layanan native”. Jika Docker tidak tersedia, layanan native sehat tetap ditampilkan. Riwayat menyimpan maksimal 20 hasil gabungan, misalnya `{"name":"qucloud","ok":true,"at":1800000000}`. Layanan yang berhenti tetap memiliki riwayat.
- Gunakan urutan stabil untuk waktu yang sama. Setelah pengguna mengganti filter, kembali ke halaman pertama. Jika halaman tidak lagi tersedia setelah pembaruan, pindah ke halaman terakhir yang valid.
- Event deploy memberi tahu UI bahwa data berubah. Muat ulang hanya daftar yang relevan. Riwayat disimpan secara persisten, sedangkan cache RAM hanya memuat data terakhir untuk tampilan.
- Setelah menerima perubahan perangkat melalui udev, periksa ulang daftar mount. Terbitkan volume yang dapat dibuka setelah siap. Bila volume yang sedang dilihat terlepas, batalkan pembacaan dan tampilkan status tidak tersedia.

Contoh isi respons riwayat untuk satu hasil.

```json
{
  "page": 1,
  "pageSize": 10,
  "total": 1,
  "items": [
    { "id": "d-42", "name": "galeri", "at": 1800000001, "ok": true }
  ]
}
```

## 5. Terminal

Gunakan [opsi A · Local PTY](TERMINAL.md) pada `GET /_core/terminal/ws`. Periksa sesi admin, izin Terminal dan Origin sebelum upgrade. Tutup PTY saat akses berakhir. Pisahkan kanal host, terminal container dan log deploy.

Satu sesi terminal yang diizinkan memakai satu WebSocket. Pisahkan pesan input, output, perubahan ukuran dan penutupan. Periksa identitas, izin dan origin saat koneksi dibuka. Batasi umur sesi serta ukuran pesan. Saat koneksi berakhir, bersihkan proses terminal dan sumber dayanya. Jangan memulai terminal otomatis saat dashboard dibuka.

## 6. Pemeriksaan integrasi

| Skenario | Hasil yang diharapkan |
|---|---|
| Server sudah memiliki cache | Snapshot pertama tampil tanpa menunggu interval pembacaan berikutnya. |
| Server baru menyala | Metrik siap tampil lebih dulu. CPU atau laju jaringan yang menunggu dua sampel menunjukkan `—`. |
| Sensor suhu tidak tersedia | Hanya suhu yang kosong. Kartu lain dan koneksi SSE tetap bekerja. |
| Dua browser terhubung | Keduanya menerima pembaruan dari kolektor yang sama tanpa menggandakan pekerjaan kolektor. |
| Browser lambat atau tersambung ulang | Memori tetap terbatas, snapshot pulih dan grafik tidak menggandakan titik. |
| Mesin container tidak tersedia | Tampilkan keterangan tersendiri. Riwayat yang tersimpan tetap dapat dibaca. |
| Pengguna tidak memiliki izin | Server menolak permintaan sebelum membaca berkas atau membuka terminal. |

## Database v26

**Disetujui 19 Desember 2026.** Pertahankan seluruh 35 pasangan metode dan jalur, fungsi serta batas izin di daftar resmi. Contoh JSON menggambarkan komunikasi yang diharapkan. Nilai contoh tidak menjadi konfigurasi server.


[Rute, parameter dan hasil per operasi](PENAMAAN-API.md#database) · [Alur pengguna](DATABASE.md#alur-v26)

### Identitas dan alamat

- `GET /_core/databases` memuat sumber. Kueri opsional `q`, `status`, `sort`, `page` dan `pageSize`. Hasil 200 memuat `items`, `total` dan `counts` untuk semua, terhubung dan terputus setelah pencarian. Kondisi `needsConnection` dan `available` hanya masuk Semua. Nilai jumlah yang belum diketahui adalah null.
- `GET /_core/databases/{id}` memuat sumber yang dipilih. Contoh respons 200 untuk instalasi mandiri sebelum membuat Qucloud diberikan di bawah. `id` selalu ID sumber. `catalogId` menunjuk database logis di sumber itu. ID anak selalu diperiksa terhadap induk dan sesi. Jangan memakai nama sebagai ID.
- Rute panel mengendalikan layanan. Alamat seperti `mariadb:3306` dipakai oleh aplikasi pada jaringan bersama. Hanya tampilkan pilihan yang dikonfigurasi. Jangan mengekspos port saat menghubungkan profil atau membuat database.

```json
{"id":"src-01","installationId":"inst-42","name":"MariaDB","engine":"mariadb","status":"connected","process":"running","databaseCount":2,"path":"/HOME/database/MariaDB/","capabilities":["catalogs","users","endpoints","imports","exports"]}
```

### Contoh MariaDB sampai Qucloud siap

1. GET sumber. Jika belum terhubung, uji calon profil lalu hubungkan akun pengelola. Profil baru dan perubahan wajib diuji ulang di server sebelum disimpan. Kegagalan penggantian tidak menimpa profil lama. Gunakan referensi rahasia privat untuk penyimpanan server. Hasil uji memuat `ok`, `latencyMs` dan `code` tanpa kredensial.
2. Kirim POST `/_core/databases/src-01/catalogs/validate` dengan contoh berikut. `new` memerlukan username unik. Untuk `existing`, kirim userId dan izin tanpa password. Untuk `later`, hilangkan semua bidang akun selain mode.

```json
{"name":"qucloud","charset":"utf8mb4","collation":"utf8mb4_unicode_ci","account":{"mode":"new","username":"qucloud_user","scope":"internal","rights":"readWrite"}}
```

3. Validasi menghasilkan 200 dengan planId berumur singkat, terikat sesi, sumber, konfigurasi dan izin efektif. Jangan menyimpan password di rencana. Hak pilihan adalah `readOnly`, `readWrite`, `manageTarget` atau `custom` dengan daftar izin terbatas pada mesin dan sasaran. Gunakan role atau ACL yang sesuai untuk mesin lain. Bila pemohon tidak boleh mengelola akun, tolak opsi new dan existing.
4. Setelah pengguna menyetujui ringkasan, kirim POST `/_core/databases/src-01/catalogs` dengan header `Idempotency-Key` unik. Contoh berikut memakai penanda pengganti. Kata sandi hanya dikirim dalam badan permintaan terlindungi.

```json
{"planId":"plan-27","password":"<PASSWORD>"}
```

5. Periksa ulang rencana, izin dan nama di bawah penguncian sumber. Buat database, buat atau pilih akun jika diminta, terapkan hak lalu verifikasi. Kembalikan 201 hanya jika seluruh langkah yang dipilih berhasil.

```json
{"catalogId":"cat-03","name":"qucloud","userId":"usr-04","grantId":"grant-06","endpointId":"ep-01","status":"created"}
```

6. Baca ulang daftar dan jumlah dari server. GET `/_core/databases/src-01/endpoints` dapat mengembalikan `[{"endpointId":"ep-01","kind":"docker","host":"mariadb","port":3306,"available":true}]`. Klien menyusun ENV atau URI, mengodekan komponen URI dan mengganti rahasia dengan placeholder setelah pengguna selesai. Generator, tampil/sembunyi dan salin tidak membutuhkan rute tersendiri.
7. POST `/_core/databases/src-01/connection-tests` memakai `accountType` manager atau application. Untuk application sertakan endpointId, targetId, userId dan password saat diperlukan. Jangan menganggap tes profil sebagai bukti izin pengguna aplikasi. Kegagalan tes setelah pembuatan tidak mengulangi pembuatan.

### Izin dan transport

Gunakan REST satu origin, HTTPS untuk akses jaringan, JSON kecuali unggahan dan unduhan. Wajibkan sesi, izin per sumber, pemeriksaan kepemilikan, perlindungan CSRF untuk perubahan dan `Cache-Control: no-store`. Hak panel terpisah dari GRANT mesin. Setiap izin pada tabel berlaku hanya pada target terkait.

- **baca** untuk metadata yang diizinkan. **uji** untuk pengujian endpoint terdaftar. **kelola** untuk registri dan profil. Penemuan hanya membaca registri terkelola. Batasi server eksternal ke tujuan yang diizinkan administrator dan verifikasi TLS sesuai konfigurasi.
- **buat** untuk target baru. **akun** untuk akun, reset dan pemberian hak. Saat mereset, jelaskan dampak pada seluruh koneksi akun. Minta verifikasi ulang sebelum reset dan tindakan destruktif.
- **hapus** untuk rencana dan penghapusan. Periksa dependensi dan perlindungan ulang. Kirim nama yang diketik dengan header `X-Confirm-Name` dalam bentuk persen UTF-8. Saat rencana diperlukan, kirim juga `X-Confirmation-Token` berumur pendek dan sekali pakai, terikat sesi, target serta revisi. Jangan menerbitkan token jika target dilindungi. Cabut grant hanya pada cakupan yang dipilih.
- **impor** dan **ekspor** diperiksa terpisah. Batasi ukuran, jenis dan isi. Penggantian target memerlukan tinjauan dan konfirmasi nama. Gunakan pekerjaan privat. Periksa hak unduh kembali, batasi masa simpan dan jangan sertakan rahasia dalam log.
- Gunakan 200 untuk pembacaan, uji, validasi dan pembaruan. Gunakan 201 untuk objek baru, 204 untuk tindakan tanpa isi dan 202 untuk pekerjaan asinkron. Terapkan idempotensi pada permintaan pembuatan. Pengulangan identik mengembalikan hasil sebelumnya. Isi berbeda dengan kunci sama menghasilkan 409.

### Perbedaan dan integrasi

`catalogs` mencakup MariaDB, MySQL, PostgreSQL dan MongoDB. PostgreSQL menambah schema dan role, MongoDB memakai koleksi dan authDatabase. Redis menggunakan keys dan ACL terbatas pola. SQLite hanya menerima nama berkas relatif tervalidasi, tanpa host atau kredensial. Server menentukan lokasi, menolak traversal, symlink, duplikasi, operasi di luar kemampuan dan penghapusan data bawaan. Jangan menyertakan akun atau password SQLite.

Pertahankan `POST /_core/backups` dengan sourceId dan targetId, `GET /_core/backups` dan `POST /_core/backups/{id}/restore` dengan konfirmasi. Gunakan ID backup saat restore. `GET /_core/jobs/{id}` dan `GET /_core/jobs/{id}/events` memantau pekerjaan. Ekspor selesai menghasilkan exportId. Proses mesin tetap memakai rute Container. Instalasi hanya lewat deploy. Tidak ada rute uninstall mesin pada menu Database.

### Galat dan konsistensi

Gunakan 400 untuk format salah, 401 untuk sesi hilang, 403 untuk izin, 404 untuk objek yang tidak tersedia, 409 untuk nama ganda, dependensi atau rencana kedaluwarsa, 422 untuk konfigurasi atau kemampuan tidak sesuai, 429 untuk batas percobaan dan 503 untuk mesin tidak tersedia. Contoh 409 diberikan di bawah.

```json
{"code":"nameConflict","field":"name","message":"Nama database sudah digunakan."}
```

Jangan menjanjikan transaksi lintas langkah DDL dan GRANT. Jika gagal sebagian, balikkan hanya perubahan milik operasi yang aman dibatalkan. Jangan hapus objek lama. Jika masih ada perubahan, kembalikan 500 dengan `code: partialFailure`, operationId, langkah selesai dan tindakan pemulihan tanpa rahasia. Sinkronkan ulang status sebelum mencoba lagi.

## Backup v2 Night · kontrak v28

Gunakan [18 tambahan dan rute yang diwarisi](ENDPOINT-BACKUP-v2.md) serta [alur](BACKUP.md). Permintaan validasi memeriksa sourceId, targetId dan kapasitas. POST pembuatan menggunakan ID tersebut. Verifikasi, pembuatan, eksekusi jadwal dan pemulihan dapat mengembalikan 202 beserta jobId. Pantau lewat GET /_core/jobs/{id} dan SSE yang sudah ada. Ikat persetujuan timpa dan hapus pada rencana yang belum kedaluwarsa. Pembatalan berlaku pada job yang dapat dihentikan. Status operasi terputus harus direkonsiliasi sebelum pengulangan. Metode dan jalur telah disetujui, rincian payload masih rancangan.

## Pengaturan v2 · kontrak v29

Ikuti [metode dan jalur Settings](ENDPOINT-Settings-v2.md). Nama dan fungsi 11 tambahan telah dikunci. Skema data rinci tetap menjadi bagian tahap implementasi. Gunakan rute profil dan preferensi yang ada. Konfigurasi jaringan hanya dibaca. Gunakan kembali rute sesi untuk melihat dan mencabut akses.

- Verifikasi ulang pengguna sebelum perubahan keamanan dan operasi daya. Ikat otorisasi pada sesi, tindakan dan batas waktu. Pendaftaran faktor baru harus selesai diverifikasi sebelum aktif. Jangan merekam rahasia dalam log.
- Pemeriksaan pembaruan terpisah dari pemasangan. Mulai ulang dan matikan host memerlukan izin dan konfirmasi hostname. Bedakan dari restart container. Gunakan pemantauan pekerjaan yang sudah tersedia untuk operasi asinkron. Jika sambungan terputus, periksa status sebelum mengulang tindakan.


## Penambahan kompatibel v43

Lihat [parameter v43](CAKUPAN-v43.md) untuk filter q, sort dan dir pada pratinjau SQLite, initialPassword untuk pemasangan Paperless-ngx serta pembaruan jumlah tahap instalasi Immich. Metode dan jalur Opsi B tetap sama. Rahasia pemasangan hanya untuk konfigurasi layanan terkait dan tidak boleh muncul pada respons, log atau ringkasan.

Jadwal mingguan pada POST dan PATCH jadwal backup menerima properti day berupa nama hari bahasa Indonesia. Bila tidak ada nilainya, hari awal adalah Senin. Pada GET jadwal, klien harus membaca jadwal lama yang tidak memiliki day. Nilai day diabaikan di luar frekuensi Mingguan.

## Perubahan v44

- GET `/_core/backups` menandai arsip pendukung dengan appRestore. Kelayakan diperiksa ulang ketika merencanakan dan menjalankan pemulihan.
- POST `/_core/backups/{id}/restore-plan` menerima `{"mode":"application","name":"sebelum_pulih"}`. POST `/_core/backups/{id}/restore` memerlukan nilai yang sama, planId sekali pakai, confirmName sesuai ID cadangan serta verifikasi ulang administrator. Hasil sukses menyatakan verified, applied dan stopped bernilai benar. Status 403 untuk verifikasi ulang, 409 untuk konflik, 422 untuk format yang tidak didukung.
- GET `/_core/databases/{id}/catalogs/{catalogId}?objects=1&offset=0&object=sample&schema=public&start=0` memeriksa objek pada halaman katalog yang ditunjuk. Offset metadata kelipatan 50 dan start data kelipatan 25 sampai 100000. Hasil memuat columns, rows, start dan more. Gunakan nama database sebagai schema untuk MySQL atau MariaDB dan kosongkan untuk MongoDB. Nama database harus berawalan hl_ dan profil tetap dibatasi daftar tujuan operator.
- GET `/_core/updates` melaporkan versi 44. Semua jalur lama dipertahankan.

## Perubahan v45

- GET dan PATCH `/_core/settings` menyediakan preferences.backupRetention pada respons. Kirim `{"backupRetention":14}` untuk mengubah nilai awal jadwal baru. Pilihan 3, 5, 7, 14 atau 30. Nilai lain ditolak 422.
- POST `/_core/backups/schedules` tanpa retention atau dengan angka 0 memakai preferensi. PATCH jadwal yang ada mempertahankan jumlah sebelumnya jika tidak diisi. Nilai per jadwal secara eksplisit tetap dapat memakai 1 hingga 365.
- GET `/_core/jobs/{id}` dan aliran peristiwa dapat membawa processedBytes dan totalBytes selama penyalinan atau verifikasi ZIP dengan ukuran diketahui. Hitungan dimulai lagi pada fase baru. Jangan menghitung persentase seluruh pekerjaan dari satu fase.
- GET `/_core/backups/activities` memperlihatkan pemulihan yang tertahan. GET `/_core/notifications` mengikuti preferensi peringatan pengguna. Identitas belum cocok menahan kontrol instalasi sampai pemeriksaan berhasil.
- POST `/_core/databases/{id}/keys` menerima type string, list atau set dengan name, value dan ttlSeconds. Tipe tanpa nilai tetap berarti string. Untuk list dan set masukkan satu nilai awal. Detail key dapat mengembalikan count. Nilai ttl -1 berarti tanpa kedaluwarsa. Kursor daftar yang salah ditolak 400.
- GET `/_core/databases/{id}/users` untuk Redis menampilkan akun dengan nama terkelola hl_ di luar pengelola. Isi targetId dengan nama key terkelola untuk memeriksa hak perintah GET dan SET melalui ACL DRYRUN. Respons items memuat userId, name dan rights bila ada target. Batas 100 akun. Kegagalan membaca izin menghasilkan 503. Tidak ada password atau hash dalam respons.
- GET `/_core/databases/{id}/keys` menerima pageSize 1–100 sebagai petunjuk COUNT untuk SCAN. Tetap gunakan nextCursor sampai 0 meskipun satu kelompok kosong.
- GET `/_core/updates` mengembalikan versi 45. Tidak ada rute baru.

## Perubahan v46

- GET /_core/updates memberi current 46. Tidak ada perubahan awalan atau jumlah rute.
- POST /_core/backups/{id}/restore dengan Prefer: respond-async dan mode files atau ekstraksi ZIP terpisah memberi 202 dan jobId setelah validasi rencana serta konfirmasi. Pantau GET /_core/jobs/{id} atau /events. kind restore, state running, ready, cancelled, failed atau interrupted. POST /_core/jobs/{id}/cancel hanya sebelum tahap penerbitan. Periksa hasil akhir meskipun permintaan awal diterima. Tanpa Prefer perilaku sinkron dipertahankan.
- GET /_core/databases/{id}/users untuk Redis menambah editable, managed, targetId dan access. Mutasi lokal memerlukan HL_REDIS_ACL=1 dan bukti reautentikasi sesi selama dua menit. POST users menerima username, password, targetId dan rights berisi satu nilai read atau readWrite. Balasan memuat userId, grantId dan rights. POST users/{userId}/grants untuk akun yang sudah dicabut. PATCH dan DELETE users/{userId}/grants/{grantId} memakai nama key persis sebagai grantId. Semua perubahan akun yang ada memerlukan confirmName. POST users/{userId}/password-reset menerima newPassword. Reset dan cabut mengembalikan 204. Penolakan izin 403, konflik 409, input salah 422, kegagalan Redis atau penyimpanan 502 atau 503. Periksa keadaan aktif jika hasil ambigu.

## Perubahan v47

Tidak ada rute baru. PATCH /_core/settings hanya menerima tema night. POST /_core/backups/{id}/restore untuk mode preferences dengan Prefer: respond-async mengembalikan 202 dan jobId setelah konfirmasi serta konsumsi rencana. Cek GET /_core/jobs/{id} hingga ready, cancelled, failed atau interrupted. Tanpa header, respons sinkron tetap tersedia. Ketidaksesuaian batas sesi ditolak 422. PATCH /_core/backups/targets/{id} menolak duplikasi nama dengan 409. POST /_core/backups/targets/{id}/test menolak kegagalan verifikasi tulis dengan 503. Reset sandi dan pencabutan ACL Redis dapat menghasilkan 503 saat penyimpanan atau pemutusan koneksi belum terkonfirmasi. Lihat [matriks v47](CAKUPAN-v47.md).

## Perubahan v48

Metode dan jalur tetap berjumlah 118. GET /_core/files pada direktori Files mengembalikan maksimal 1.000 nama mentah per halaman, sebelum penyaringan tautan dan tipe khusus. Bila ada halaman berikutnya, kirim kembali nilai `next` sebagai parameter `cursor` bersama volume dan path yang sama. Halaman boleh kosong. Berhenti saat next tidak ada. Cursor rusak menghasilkan 400. Bila identitas atau waktu perubahan direktori berbeda, buang hasil dan muat ulang dari awal setelah 409. Perubahan isi berkas yang tidak mengubah direktori tidak membentuk snapshot. Vue membatasi pemuatan hingga sekitar 100.000 nama dan menggambar 150 baris per kelompok.

POST /_core/backups/{id}/restore menerima Prefer respond-async juga untuk SQLite, impor database lokal dan aplikasi. Setelah validasi rencana dan nama, 202 berisi jobId. Baca jobs/{id} atau jobs/{id}/events. Hanya ready menandai penyelesaian. Tanpa preferensi, bentuk hasil sinkron tetap dipertahankan. Pembatalan berhenti tersedia sebelum publikasi, impor native atau pertukaran direktori. Pemeriksaan rencana, hash awal dan pemindaian data aplikasi bisa memakan waktu sebelum 202. Pekerjaan asinkron tetap menggunakan kunci modul yang sama.
