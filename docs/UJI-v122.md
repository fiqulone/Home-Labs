# Home Labs v1.1.11 · build 122

Tambah Video pada dashboard admin Layar Rumah menerima menu penyimpanan dari File Manager: `HOME` dan volume data terdaftar. Navigasi dimulai dari `/@files/{volume}/{folder}`, tidak melalui `/media` milik container. Video ekstensi MP4, M4V, MOV, MKV, WEBM, AVI dan TS ditampilkan. File di luar cakupan, symlink, folder aplikasi, database, backup, restore, Qucloud, `.qucloud-storage-*`, folder tersembunyi dan compose aplikasi ditolak.

Koneksi Home Labs ke Layar Rumah memakai socket Unix hanya dalam volume data aplikasi. Home Labs memeriksa nama volume, mount, symlink, folder privat dan penguncian volume sebelum mengirim satu file descriptor. Satu video dibuka hanya untuk pemrosesan, bukan akses tulis. FD ditutup setelah pemrosesan atau streaming. Layar Rumah tidak memperoleh bind langsung ke volume lain.

Tombol `File Manager` memulai pilihan volume; pencarian lokal memakai nama folder/video; tombol Kembali mempertahankan hierarki. Uji Docker nyata membuat MP4 uji, login keluarga ditolak pada endpoint admin, login admin membuat pratinjau, menambah dan menandai video sebagai koleksi. Kode Go, Vue dan Chromium 320–1920 lulus.
