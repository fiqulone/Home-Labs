# Home Labs v1.1.24 · build 135

FileBrowser Quantum masih gagal "Layanan belum siap" sekitar 8 detik sesudah v1.1.23 di server pemilik.

Simulasi install Docker nyata dengan image terpin digest yang sama dan compose persis panel (folder data mode 0700 milik pengguna panel, config panel, kata sandi admin dari form) membuktikan container uid 1000 tidak bisa membaca folder data bila ACL uid 1000 tidak efektif di filesystem HOME pemilik: log asli `FATAL config file /home/filebrowser/data/config.yaml does not exist`, container keluar dan `compose up --wait` gagal. Dengan ACL yang efektif install yang sama sehat dan `/health` 200, jadi ketergantungan pada ACL itu akarnya.

Sekarang deploy FileBrowser Quantum membuka folder `data/app` dan `data/app-1` mode 0777 dan config mode 0644, tidak lagi bergantung ACL. Folder induk instalasi tetap 0700 milik panel, jadi pengguna lokal lain tetap tidak bisa masuk dari host; yang terbuka hanya isi bind mount untuk container. Simulasi ulang tanpa ACL sama sekali: container sehat, `/health` 200, root 200.

Kegagalan `compose up --wait` sekarang juga mengambil log container dan menampilkan sebab asli baris FATAL/ERROR terakhir di terminal instalasi, dengan kata sandi awal disaring, bukan pesan generik saja.

Bukti: tes baru TestFilebrowser135 lulus (folder data 0777, config 0644, grant tidak menghalangi, sebab asli tampil tanpa rahasia), TestFilebrowserConfig134 dan TestVersionConsistency57 lulus, go vet lulus. Simulasi Docker nyata di Oracle terisolasi dengan image terpin: tanpa ACL dan folder 0700 gagal persis seperti pemilik, folder terbuka sehat health 200. Verdict di server pemilik ditunggu: update panel ke v1.1.24 lalu pasang ulang FileBrowser Quantum.
