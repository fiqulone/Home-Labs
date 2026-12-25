# Home Labs · Uji v56

Tanggal 23 Desember 2026, VM sandbox x86_64, Go 1.24.5, Node 24.

## Keputusan diterapkan

- Immich dihapus permanen dari katalog, resep, digest, ikon, healthcheck, retry startup, connector, dan jalur restore khusus. Tidak ada lagi image Immich yang ditarik.
- Qucloud masuk katalog Media sebagai aplikasi native pengganti. Setup sebelum pemasangan meminta nama admin, email admin, dan kata sandi admin minimal 15 karakter; storage otomatis lokal (SQLite + folder storage di volume HOME). Admin dibuat lewat `qucloud admin bootstrap` dengan kata sandi stdin.
- Migrasi VPS ke lokal: setup menerima jalur paket `.qcmig`; panel menjalankan installer Qucloud `--verify-migration` lalu `--restore-migration` ke tujuan binary+SQLite+storage lokal, paket asal tidak diubah, dan sukses mensyaratkan database tujuan, konfigurasi hasil restore, dan `/healthz` 200.
- WireGuard kontainer dihapus (resep, digest, NET_ADMIN, cap_add). Penggantinya proyek Network Server kiriman pengguna di `native/networkserver`, dibangun native menjadi wgdash AMD64/ARM64, bukan kontainer. Setup meminta kata sandi admin sebelum pemasangan dan menjalankannya lewat `wgdash passwd` stdin.
- Kontrak native dan batas buktinya di [NATIVE.md](NATIVE.md).

## Lulus

- `TestCatalogNative56`: katalog 27 aplikasi, 25 resep kontainer, Qucloud+Network Server native tanpa resep, Immich/WireGuard kontainer tidak ada.
- `TestQucloudNative56`: setup nama/email/kata sandi, env storage lokal+SQLite, bootstrap admin stdin, unit systemd, layanan merespons, penanda terpasang. Kata sandi pendek ditolak.
- `TestNetworkServerNative56`: kata sandi admin tersimpan lewat jalur passwd, layanan merespons, penanda terpasang.
- `TestQucloudMigration56`: verify+restore .qcmig, paket asal utuh, database tujuan ada, layanan merespons.
- Source Network Server asli dibangun dan diuji langsung: `wgdash passwd` menyimpan hash mode 600, dashboard GET 200, login password benar 200.
- `TestHomeMountDetach56` dan `TestVolumeMountDetach56`: mount HOME/volume lepas ditolak sebagai Menunggu penyimpanan, folder bawah tidak dikotori, remount kosong dan penanda palsu ditolak.
- `TestSystemdUnit56`: unit installer dan tools selaras After network+docker, Restart, TimeoutStopSec.
- `TestSQLiteForeignKey56`: pelanggaran foreign key ditolak validDB. `TestSQLiteMarkCleanup56`: kegagalan penanda kepemilikan membersihkan berkas yatim.
- Frontend Vue/TypeScript+Vite lulus. Suite Go penuh lulus. `go vet ./...` lulus. Cek komentar 191 berkas, 0 komentar.
- Build panel dan wgdash AMD64+ARM64 lulus.
- Aset hashed `/assets/` kini cache immutable, HTML/API tetap no-store. Autofill login/setup memakai username/current-password/new-password. Container unhealthy tampil Tidak sehat. Backup asinkron memeriksa sesi aktif seperti restore.

## Belum terbukti

- Qucloud asli: biner+installer resmi dan paket .qcmig uji nyata belum dijalankan di VM ini; tes panel memakai biner/installer palsu untuk alur dan gerbangnya. Jangan nyatakan migrasi data produksi terbukti sebelum paket uji nyata lulus hitung user/file/share.
- Paperless-ngx vendor: image ditarik ulang pada putaran ini; restore vendor tetap terbuka sampai uji Docker selesai sehat.
- Autentikasi ulang NFS/SMB nyata, UUID filesystem fisik, ARM64/Android/UPS fisik, Cloudflare Tunnel, dan Tailscale tetap terbuka sesuai TASKS.md.
