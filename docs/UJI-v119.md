# Home Labs v1.1.8 · build 119

`GET /_core/deployments/history` dan `GET /_core/deployments/active` menambahkan nama katalog, misalnya `{"name":"homelabs-layarrumah","displayName":"Layar Rumah","containers":1,"count":1,"visitUrl":"http://192.168.1.10:8981"}` untuk proyek aktif. `visitUrl` opsional pada daftar aktif. Aktivitas menggunakan logo katalog atau ikon custom. Visit Projek tersedia pada hasil berhasil dengan proyek aktif, detail dan daftar aktif. Basis data mandiri, layanan tanpa port web yang dikenali dan container di luar panel tidak mendapat akses otomatis.

Mode HTTP LAN memakai IP privat panel dan port instalasi. Docker tetap terikat ke loopback. Saat daftar aktif diminta, panel membuka proksi untuk layanan yang memenuhi syarat. Proksi memeriksa sesi panel, alamat, identitas layanan dan memisahkan cookie aplikasi. Qucloud memakai origin sendiri. Panel dengan domain TLS memerlukan alamat aplikasi tersendiri. Port custom harus melayani web HTTP agar tautan berfungsi.

`GET /_core/containers/{id}/stats` menambah `cpuPercent` opsional, misalnya `{"cpuPercent":0}` sebagai cuplikan. Delta dua sampel Docker dikalikan jumlah CPU daring. Nol sah. Jika sampel sebelumnya belum valid, daftar menunggu pembacaan berikutnya.

Go test, vet, vue-tsc dan Vite lulus. Chromium dengan respons simulasi: aktivitas, tautan, logo dan pemulihan instalasi, tema Night/Light pada lebar 320, 360, 639, 640, 768, 1024, 1366 dan 1920. Docker AMD64 nyata: Layar Rumah teridentifikasi, sampel CPU idle 0%. Tautan Qucloud dan Layar Rumah terbentuk. Login pengguna lewat perangkat LAN lain, ARM64 fisik dan kompatibilitas tiap aplikasi belum diuji.
