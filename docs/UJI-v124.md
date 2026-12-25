# Home Labs v1.1.13 · build 124

Source Layar Rumah terbaru dari pemilik diterapkan ke katalog, digabung dengan integrasi panel yang tidak ada di zip: File Manager, menu Keluar keluarga, Dockerfile hemat memori. Admin Layar Rumah membuka tampilan File Manager untuk mencari video di semua storage: volume HOME terdaftar, root `/`, dan semua mount disk terdeteksi (ext/xfs/btrfs/vfat/exfat/ntfs/zfs/f2fs) termasuk `/data` dan `/mnt/...`, dengan folder sistem (`etc`, `proc`, `sys`, `dev`, `run`, `usr`, `var`, `opt`, docker) tetap tertutup.

Akar video tidak bisa ditambahkan: backend meneruskan path `/proc/self/fd/N` ke ffprobe/ffmpeg, tetapi fd bersifat close-on-exec sehingga proses anak tidak mewarisinya dan probe gagal. Flag close-on-exec kini dibersihkan sebelum path fd dipakai.

Aplikasi katalog yang sudah terpasang kini punya tombol Visit di kartu daftar/kisi, detail, container, aktivitas, dan selesai deploy; Visit membuka web project langsung. Bind port LAN/`0.0.0.0` diterima, dan bila port LAN sudah terbuka aplikasi langsung di-Visit tanpa proxy panel.

Bukti VM: backend+frontend Layar Rumah build nyata lulus; login keluarga 200, login admin 200, daftar folder/video 200, tambah video 201 status ready. Tes panel storage terdeteksi/root/video/Visit lulus. Build image Docker nyata di server pemilik tetap verdict akhir.
