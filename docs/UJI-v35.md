# Home Labs v35 · Hasil uji 20 Desember 2026

## Lingkungan dan hasil

| Pengujian | Hasil yang diamati |
|---|---|
| Mesin virtual Linux x86-64 | QEMU 10.0.13 dengan TCG, kernel 6.12.115-0-virt, tanpa kartu jaringan eksternal, tiga disk virtio berformat ext4 untuk sistem, HOME dan vault |
| Docker Engine 27.5.1 | Daemon dan socket Unix asli, storage driver vfs, image BusyBox lokal, jaringan none. Pembacaan status, bind data, log, statistik, stop, restart, start dan penghormatan stop manual lulus. |
| MySQL 8.4.13 dan MariaDB 10.11.18 | Pembuatan database, hitung tabel, daftar grant dan pengguna, baca, penolakan tulis, pemberian dan penurunan hak, ganti sandi, cabut akses dan uji koneksi target lulus. |
| PostgreSQL, Redis dan MongoDB | Tes koneksi dan operasi yang dicakup TestEngines dan TestMongoLab lulus pada mesin lokal sementara. |
| SQLite | Salinan, checksum, pembatasan direktori, pemulihan ke nama baru, penolakan salinan rusak dan retensi saat media tidak cocok diuji. |
| Web | Build Vue, Chromium 390 dan 1366 piksel, alur akun, autentikator virtual, SQLite, uji tujuan backup, jadwal, pengaturan 2FA dan pembukaan terminal. Uji PTY Bash terpisah menggunakan WebSocket. |
| Go | Pengujian unit dan integrasi, race detector, vet, pemeriksaan 118 rute dan 116 penolakan sesi. Kedua arsitektur Linux dibangun. |

## Pemadaman virtual

Pengujian terisolasi memakai handler dan worker Go serta mesin asli dalam VM. Instalasi Docker uji dibentuk dengan CLI, label Compose dan satu bind. Pengujian melewati proses pengunduhan image dari registri. Sistem berkas runtime /run, /var/run dan /tmp menggunakan tmpfs pada putaran akhir. Pada putaran awal, direktori runtime persisten menyisakan PID Docker dan lock socket MySQL setelah pemadaman. Periksa pengelola layanan dan log host jika daemon tidak tersedia. Panel tidak menghapus lock daemon.

1. Daftarkan HOME dan vault. Simpan nilai 35 di SQLite, buat backup dan verifikasi adanya salinan kedua. Jalankan dua container beridentitas panel. Hentikan satu melalui panel.
2. Pada setiap mesin InnoDB, simpan nilai 35 dan biarkan penambahan 77 dalam transaksi terbuka. Siapkan catatan pekerjaan berstatus running. Sinkronkan data yang sudah ditulis lalu hentikan proses VM secara paksa tanpa shutdown tamu.
3. Nyalakan kembali VM menggunakan disk yang sama. Jalankan MySQL dan MariaDB melalui skrip boot tamu. Keduanya menghasilkan SUM(id) sebesar 35. Pemulihan transaksi dikerjakan oleh InnoDB.
4. Jalankan rekonsiliasi dan worker boot sebelum kedua drive data terpasang. Catatan berpindah ke interrupted. Status kedua volume Menunggu penyimpanan. Percobaan meminta folder saat HOME belum tersedia ditolak.
5. Pasang HOME, lalu pasang vault hanya baca. Akses tujuan ditolak sampai vault kembali baca/tulis. Pulihkan dari salinan vault ke nama baru. Nilai SQLite hasil pemulihan sebesar 35.
6. Periksa status melalui Engine. Container online berjalan, paused tetap exited. Nama paused adalah identitas instalasi yang dihentikan manual.

| Bukti | Sebelum gangguan | Setelah boot |
|---|---|---|
| ID boot | 1d8da500-29d6-4abf-b86b-46f541682fb9 | 4539b8de-6b1e-4838-8348-4989b0da7bcb |
| ID mount HOME | 33 | 33 |
| ID mount vault | 32 | 34 |
| Status pekerjaan uji | running | interrupted |
| Container online dan paused | running dan exited | running dan exited |

Hasil ini tidak mengukur kerusakan fisik atau hilangnya cache tulis perangkat. Belum diuji pemutusan fisik daya, USB saat transfer, UPS, gabungan RAID, kerusakan sektor, interupsi di tengah setiap tahap uninstall dan deploy, Docker rootless, jaringan bridge, seluruh resep, maupun ARM64 fisik. Tidak ada perbaikan data atau penggantian drive otomatis.

## Mengulang tes integrasi pilihan

Gunakan mesin uji kosong yang terisolasi. Jangan gunakan profil produksi. Pengujian TestLab35SQL membutuhkan dua layanan loopback pada port 59434 untuk MariaDB dan 59435 untuk MySQL dengan akun tester dan rahasia sementara dari HL_LAB_SQL. Tes membuat dan membersihkan objek dengan nama acak. TestLab35Engine memakai HL_LAB_DOCKER=1, HL_DOCKER_SOCKET, CLI docker dan image lokal homelabs-test:local berisi /bin/busybox. Tes mengelola container sementara. Tanpa pengaturan tersebut tes pilihan dilewati.

```bash
go test -buildvcs=false -count=1 -v ./internal/httpapi -run 'TestLab35|TestExtraVolumes|TestLateVolume'
```

Tes ini tidak mematikan mesin. Prosedur gangguan VM di atas dijalankan terpisah. Paket rilis tidak memuat image VM, image Docker, daemon, akun uji atau kredensial.
