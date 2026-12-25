# Home Labs · Uji v61

Tanggal 23 Desember 2026, VM sandbox x86_64, Go 1.24.5, Node 24.

## v61 selesai

- Residu temp interupsi di luar state (#19/#18): `reconcile()` kini menyapu temp `.pack-/.part-/.restore-/.import-/.write-/.account-/.check-` berumur >24 jam bukan hanya di state, tetapi juga di folder backup/restore/database/SQLite yang sudah ada, target terdaftar valid (home dan NAS), root volume NAS terdaftar, dan root app terpasang yang catatannya cocok. Symlink dan berkas khusus tidak diikuti, folder temp hanya dihapus bila seluruh isinya tua dan semount, folder hilang tidak dibuat, data user di `Files`/root HOME/folder tak terdaftar tidak disentuh. TestSweepTemp61 lulus. Batas: `.part-` di dalam `restore/<nama>/` tidak disapu karena folder itu bisa berisi salinan lama user.
- Sesi habis menghentikan replikasi (#18): `backupTask.live()` dicek di writer salinan, `publishCopyJob`, dan `digestJob`; sesi habis di tengah salin menghentikan copy sebelum terbit, salinan lama utuh, job terjadwal tanpa sesi tetap jalan. TestWriterSessionExpiry61, TestPublishCopySessionExpiry61, TestReplicationSessionExpiry61 lulus.
- Kapasitas restore sebelum tulis (#19): ekstraksi, impor database, restore aplikasi, dan restore SQLite mengecek ruang untuk arsip+ekspansi (memakai maksimum metadata dan isi ZIP aktual, guard overflow) sebelum menulis apa pun, dan mengecek ulang sesudah antrean async. Ekspansi per entri dibatasi persis ukuran deklarasi ZIP. Gagal bersih tanpa stage/target parsial dan plan tidak hangus. TestCapacityTotal61b, TestExtractCapacity61b, TestSQLiteRestoreCapacity61b, TestApplyAppCapacity61b lulus di tmpfs kecil sungguhan.
- Epoch Docker rootless/socket (#14/#13): peer socket `SO_PEERCRED` didahulukan untuk semua path termasuk rootless `/run/user/*/docker.sock` dan socket standar symlink ke rootless; fallback `/run/docker.pid` hanya bila socket ter-resolve benar-benar standar. Proses wajib dockerd valid dari `/proc/<pid>/stat`. TestEpochPeer61c lulus.
- Statistik container dan error Engine bertipe (#05): `engine()` mempertahankan status HTTP dalam `engineError`; stats divalidasi JSON bertipe dengan bentuk respons UI tetap, error dibedakan 404 hilang, 409 tidak berjalan, 503 Engine mati, 502 respons rusak. TestEngineError61c dan TestStats61c lulus.
- Resume created/paused/hilang (#13): container `created`/`exited` di-start, `paused` di-unpause, hilang 404 dicatat sekali per epoch tanpa klaim sukses dan Boot tidak disimpan; layanan disabled yang hilang dianggap selesai, yang paused di-unpause lalu stop dan diverifikasi. TestResume61c lulus termasuk 11 subtes.
- Instalasi (#28): versi satu sumber 61, installer mengenal biner v60, upgrade v60 ke v61 dan rollback v60 terbukti (INSTALL61 OK).

## Bukti

- Tes baru v61a/v61b/v61c lulus; regresi terkait lama lulus.
- Frontend Vue/TypeScript/Vite lulus, `go vet ./...` bersih, suite Go penuh lulus (internal/files, internal/httpapi 100,7 detik, internal/monitor).
- Build panel dan wgdash AMD64+ARM64 lulus; biner AMD64 melaporkan Home Labs v61.

## Batas jujur

- Qucloud biner+installer resmi dan paket `.qcmig` nyata belum dijalankan.
- Paperless/Docker sungguhan terhalang sandbox; rootless, live-restore, statistik container terkelola sungguhan, dan impor database mesin sungguhan belum terbukti di Engine nyata, baru engine palsu/unit.
- `cek-komentar.sh` gagal lingkungan VM (Pygments tanpa lexer `vue`), bukan temuan komentar.
- USB fisik, Android/ARM64/UPS fisik, Cloudflare, Tailscale belum diuji.
