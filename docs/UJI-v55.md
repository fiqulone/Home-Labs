# Home Labs · Uji v55

Tanggal 23 Desember 2026, VM sandbox x86_64, Go 1.24.5, Node 24.

## Lulus

- Checksum source awal 386 berkas dan `bash tools/cek-progress.sh`.
- Build frontend Vue/TypeScript dan Vite.
- Suite Go dasar seluruh paket sebelum perubahan; `go vet ./...` sesudah perubahan.
- `TestPartialRemoval54`: aplikasi empat layanan terputus sebelum metadata, compose down pertama gagal sebagian, data dan bukti resume utuh, retry tuntas 204 tanpa residu folder, resume, jurnal, atau metadata.
- `TestRemovalResidueWithoutJournal54`: folder asing tanpa bukti kepemilikan/jurnal ditolak 409 dan data utuh.
- `TestFullNAS54`: tujuan tmpfs 1 MiB penuh, publikasi salinan 2 MiB gagal, versi baik utuh, tidak ada berkas parsial.
- `TestVolumeIdentityChanged54`: penanda identitas volume berubah membuat volume tidak terdaftar.

## Perbaikan

- Uninstall tidak lagi menimpa resume plan menjadi kosong; identitas layanan dipertahankan dengan status nonaktif.
- Jurnal `removing-<id>` mencatat inode, manifest, digest metadata, dan fase sebelum compose down.
- Aplikasi yang terputus sesudah Compose up tetapi sebelum metadata kini dapat dihapus melalui removal-plan/DELETE bila manifest, inode bind, mount, dan container cocok dengan catatan resume.
- Retry sesudah down sebagian, folder hilang, atau metadata/resume tersisa dapat dituntaskan; container asing dalam proyek yang sama menghentikan penghapusan.
- Error pembersihan akhir tidak lagi menghasilkan sukses palsu.

## Tambahan v55

- Layanan yang sengaja dihentikan tetapi Docker menjalankannya lagi kini di-inspect saat resume boot dan diminta stop; plan tidak ditandai selesai selama masih running.
- Kegagalan POST start membersihkan Attempt sehingga percobaan berikutnya dapat mengulang, bukan terkunci satu boot.
- publishCopy mengadopsi tujuan yang sudah terbit dengan hash sama sesudah putus fsync/rename, menolak menimpa isi berbeda, dan fallback link hanya untuk error rename tak didukung.
- Reconcile menyapu staging `.pack-/.part-/.restore-/.import-/.write-` berumur lebih dari 24 jam di direktori state.
- Kegagalan mencatat replica sesudah salinan terbit dicatat sebagai salinan gagal, bukan menggagalkan seluruh backup.
- Expanded bundle diisi untuk semua jenis dan urutan retensi bundle deterministik saat timestamp sama.
- TestPublishAdopt55 dan TestReconcileStaging55 lulus.

## Belum terbukti

- Restore Immich dan Paperless-ngx dengan image vendor asli belum selesai di VM ini: Docker dipasang di VM dan image Paperless-ngx, PostgreSQL, Redis, Immich ML, serta Immich PostgreSQL berhasil ditarik; immich-server kena rate limit registry. Uji Paperless TestVendor41 dengan restore berjalan 331 detik tetapi gagal kesehatan layanan pada daemon sandbox bridge=none, container dibersihkan, restore belum terbukti. #08 dan #09 tetap terbuka.
- Down multi-layanan vendor sungguhan, mount NAS lepas, putus saat fsync, autentikasi ulang NFS/SMB, UUID filesystem, urutan boot systemd, media database fisik, perangkat ARM/Android/UPS, Cloudflare Tunnel, dan Tailscale tetap terbuka sesuai TASKS.md.
