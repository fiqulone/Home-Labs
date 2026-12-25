# Home Labs v48 · Audit modul dan resep

[Pengujian](UJI-v48.md) · [Matriks API](CAKUPAN-v48.md) · [Sisa pekerjaan](SISA-PEKERJAAN-v48.md)

## Perubahan terhadap tabel historis

| Modul | Hasil v48 | Cakupan tersisa |
|---|---|---|
| Autentikasi dan Settings | Glass, HTTPS lokal, passkey virtual, TOTP, perubahan sandi dan pencabutan dua sesi | Perangkat fisik, sertifikat LAN, tindakan host |
| Dashboard | Cache Linux, SSE dan pemeriksaan Chromium | Perangkat fisik dan paritas seluruh keadaan |
| Aplikasi, deploy dan katalog | 27 validasi Compose dan 31 pasangan manifest per arsitektur | Uji fungsi setiap layanan, retry dan residu |
| Custom Install | Formulir banyak layanan dan port, parsing, validasi dan konflik | Ikon, sebagian volume, pemilihan layanan utama dan kesesuaian penuh |
| Container dan daya | Identitas dockerd, pemeriksaan dependensi dan boot | Periksa catatan VM dan batas socket |
| Files dan Storage | Halaman 1.000 nama, uji 5.101 entri, cursor kedaluwarsa | Penggantian drive fisik, penggunaan RAM browser |
| Backup | Jalur asinkron SQLite, aplikasi dan impor. SQLite dan PostgreSQL dibaca ulang | Bukti pemulihan vendor, pembatalan selama utilitas native |
| SQLite | Buat, salin, pulihkan, verifikasi, tolak konflik dan hapus | Editor umum |
| PostgreSQL | Import asinkron, transfer dan data terbaca setelah restore | Kombinasi hak dan skema |
| MySQL dan MariaDB | Dua server nyata, pengguna, hak, ekspor, impor dan restore | Charset, variasi hak dan kondisi putus |
| MongoDB | Ekspor, impor, transfer dan pemulihan | Editor dokumen dan izin |
| Redis | Tiga tipe, TTL, transfer, ACL SAVE gagal setelah perubahan dan deteksi aturan usang | Rekonsiliasi manual dan cakupan ACL |
| Terminal | WS, WSS, Local PTY, pencabutan sesi | Keyboard Android dan shell tiap container |
| Installer | Upgrade resmi v47 pada AMD64 dan ARM64 QEMU | ARM64 fisik dan versi lama lain |
| API | 118 operasi pada dua arsitektur | Cakupan parsial untuk seluruh kontrak |
| Performa | [Pengukuran](PERFORMA-v48.md) | Beban panjang dan perangkat kecil |

## Dasar historis sampai v47

Baris berikut merekam keadaan sebelum perubahan v48. Gunakan tabel di atas untuk perubahan terbaru.

| Fitur | Implementasi | Bukti kumulatif | Batas dan tindak lanjut |Bukti v46 | Verifikasi v47 |
|---|---|---|---|--- |---|
| Welcome, setup, login Glass v5 | Alur dasar berfungsi | Perbandingan empat keadaan Glass, setup tanpa sesi, login dan logout | Periksa semua pesan, autofill dan keyboard HP fisik |Chromium dan tiga lebar | Welcome dan Login pada Chromium, tiga ukuran |
| Sesi, 2FA dan passkey | Berfungsi di lab | Go, Chromium HTTPS lokal dan autentikator virtual | Sertifikat LAN tepercaya dan perangkat nyata belum diuji |Passkey virtual, HTTPS, TOTP dan pencabutan sesi | HTTPS lokal dan passkey virtual |
| Dashboard v16 | Sebagian | Data Linux, SSE, navigasi, lebar 320–1920 | Paritas seluruh widget dan animasi belum disahkan |Ruang meter saat HOME kosong, tiga lebar dan lima lebar tambahan | SSE dan 3 ukuran, belum seluruh widget |
| Dialog dan pilihan | Dialog Vue menggantikan prompt, confirm, alert produksi | Pembatalan hapus SQLite dan passkey, filter | Belum semua cabang modal, fokus, loading dan galat diperiksa |Konfirmasi Redis, pembatalan dialog | Chromium panel dan dialog ACL |
| Aplikasi v9, katalog v10.3 | Sebagian | 28 entri, pencarian, pengurutan, metadata registry | Detail dan kondisi terpasang perlu perbandingan menyeluruh |Panel Chromium, 27 konfigurasi dan 31 image | 31 image, dua arsitektur. Data contoh berbeda |
| Deploy v6 | Sebagian | Terminal instalasi, log SSE, reservasi port, kunci idempotensi, rencana sekali pakai, publikasi, jurnal, uninstall terkonfirmasi | Batas CPU/RAM dibaca kembali di Docker. Izin dan dependensi tiap image masih perlu verifikasi jangka panjang |Validasi Compose, belum semua alur deploy | Regresi Go dan validasi Paperless, tanpa instalasi vendor baru |
| Kegagalan deploy | Sebagian | TestStage41 memeriksa pembersihan aman sebelum up | Setelah up, pertahankan residu berisi data untuk rekonsiliasi manual |Regresi tahap persiapan | Regresi persiapan. Residu setelah up masih manual |
| Custom Install v2 | Sebagian | Pull dan uninstall konfigurasi manual serta Compose dua layanan | Variabel, beberapa port dan volume tersedia. Hanya subset Compose yang diizinkan |Regresi Go dan Chromium | Judul, port, aksi Batal dan Lanjut. Multi-layanan manual belum lengkap |
| Container v2.3 | Sebagian | Engine nyata, log, statistik, stop, start dan restart | Terminal interaktif, kesehatan tiap vendor dan jaringan LAN belum lengkap |Compose dua layanan di VM, belum semua fungsi panel | Docker 26.1.5, log, statistik CPU, restart, stop, start dan penghentian manual dipertahankan |
| SQLite | Alur berkas dan pemulihan berfungsi | Pencarian literal, urutan kolom, pratinjau paginasi, penolakan ekspor rusak, Chromium, tabel, cadangan, verifikasi, restore dan baca ulang | Editor baris umum belum tersedia |TestRecovery dan TestBrowser41 | SQLite, restore dan baca isi |
| PostgreSQL | Sebagian | Pratinjau public, menu koneksi, dump, restore, impor HTTP dan penolakan pengulangan | Perlu audit per hak akses dan antarmuka data |TestEngines dan Chromium | TestEngines dan Chromium 26 baris |
| MySQL dan MariaDB | Sebagian | Dua server berbeda, pratinjau tabel, ekspor privat, impor dan restore | Hapus katalog dibatasi, belum semua kombinasi pengguna dan grant |TestLab35SQL kedua server | Dua server loopback terpisah, TestLab35SQL |
| MongoDB | Sebagian | Pratinjau koleksi, ekspor privat, impor dan pemulihan | Hapus dan pengelolaan dokumen belum lengkap |TestMongoLab pada 7.0.14 | TestMongoLab dan Transfer42 |
| Redis | Sebagian | String, List, Set, TTL, transfer dan ACL | Hanya ACL lokal terkelola, satu nama key persis, GET dan SET. Belum mendukung seluruh tipe dan kebijakan |ACL lokal satu key, restart Redis dan Chromium | Koneksi lama, kegagalan tulis awal ACL, modifikasi eksternal, restart |
| Database mandiri dan bawaan | Sebagian | Profil dan nama terkelola dibatasi, lokasi lama dipertahankan | Belum semua stack bawaan diuji, editor umum tidak aktif |Regresi pemisahan dan profil, belum semua stack | Regresi profil, stack vendor belum diulang |
| Backup v2, jadwal, retensi | Sebagian | Preferensi retensi, versi rusak dan terlindungi, hitungan byte. TestWeekly43, TestSchedule, TestBackupQueue41, proteksi rusak dan salinan terakhir | Impor, SQLite dan pertukaran aplikasi masih sinkron |Restore ZIP ke folder baru dengan pekerjaan latar | TestDestinations47 dan TestStreaming47 |
| Aplikasi, container, Files, pengaturan | Sebagian | Dua layanan Compose, salinan data lama, penolakan konflik, Files dan preferensi dengan salinan | Pemulihan lintas instalasi, seluruh vendor dan pemutusan sebelum sinkronisasi stack vendor belum dibuktikan |TestStackRestore44 dua layanan dengan pemeriksaan isi | TestRestorePreferences47, TestRestore42 dan TestStackRestore44 pada dua layanan Docker |
| Multi-volume, NFS dan SMB | Berfungsi di lab | Arsip dan restore pada mount VM, putus proses SMB | NAS fisik, putus kabel dan offline berkepanjangan belum diuji |NFS 4.2 dan SMB 3.0, isi SQLite dan ZIP, penghentian proses salin SMB | TestExtraVolumes. NFS dan SMB hanya bukti lama |
| Daya dan boot | Sebagian | Pemutusan setelah pertukaran dan rekonsiliasi sinyal berhenti di VM v45. Identitas folder dan pemeriksaan HTTP setelah boot untuk dua aplikasi, uji terdahulu cut VM, reboot, marker, keterlambatan volume, disk penuh dan baca saja | UPS, kehilangan daya host fisik dan seluruh urutan stack belum diuji |QEMU ext4, TestPower41, TestCutArchive46 tiga fase, TestLateVolume dan TestFaults41 | systemd dan linger, 3 boot, pemeriksaan transaksi SQLite, volume penuh, hanya baca dan lepas. Integrasi boot stack belum tuntas |
| Files dan Storage | Baca sesuai batas desain | Daftar, pratinjau, unduh, rentang byte, penolakan area privat, volume kedua | Tidak mengaktifkan operasi tulis, format atau merge. Inventaris drive bergantung izin Linux |Files preview, unduh dan larangan akses | TestBrowser41, TestExtraVolumes |
| Terminal Local PTY | Sebagian | Tombol sentuh dan pencarian sesuai acuan, TestSessionPTY, koneksi ulang memulai sesi baru, konfirmasi tempel kontrol | Android, WSS LAN, sesi panjang dan fitur terminal container belum disahkan |WS dan WSS lokal dengan resize serta pencabutan | TestSessionPTY WS dan WSS, pencarian dan minimize |
| Settings v2 | Sebagian | Preferensi, profil, sesi dan autentikasi | Perubahan hostname, restart dan shutdown host langsung tidak dijalankan |Retensi, sesi dan preferensi setelah upgrade | Night, batas sesi, preferensi dan pencabutan |
| Installer dan uninstaller | Alur pengguna AMD64 dan ARM64 emulasi lulus | Upgrade langsung dari biner resmi v40 sampai v44, akun dan preferensi bertahan, penolakan konflik, dua boot | ARM64 fisik dan variasi distro belum diuji |Pemasangan baru dan upgrade dari v45 | v40 dan v46 asli, kedua arsitektur, v41–v45 historis |
| Pembaruan | Sebagian | Digest registry, manifest lokal atau HTTPS opsional, uji TLS lokal | Publikasi dan distribusi rilis jarak jauh belum tersedia. Tidak ada update otomatis |Versi 46, pengecekan registry tanpa update | Versi 47. Digest disetujui dipertahankan |
| API Opsi B | Sebagian | 118 pasangan dengan sesi sesuai konteks, 116 proteksi tanpa sesi | Belum ada uji positif lengkap setiap endpoint dan semua efek penyimpanan |118 pasangan pada dua arsitektur, bukti positif terbatas | 118 pasangan, dua arsitektur. Belum menyeluruh |

## Resep aplikasi · bukti historis hingga v45

Pada v48 seluruh 27 resep menjalani pemeriksaan struktur Compose dan referensi image. Tidak ada pemasangan ulang vendor dalam putaran ini.

Terdapat bukti pasang dan lepas untuk 25 dari 27 resep secara kumulatif. Delapan dari v41, lima belas tambahan di v42 dan dua di v43. Cloudflare Tunnel dan Tailscale belum melalui koneksi akun nyata. Hasil berasal dari beberapa tahap pengembangan. Setiap baris resep mempunyai konfigurasi Compose yang diperiksa. Bukti Docker di bawah berlaku untuk image AMD64 tersemat yang dipindahkan melalui registry loopback di VM. Status berjalan diperiksa pada saat pemasangan. Uji ini tidak menjamin kesiapan aplikasi untuk login, semua port LAN terbuka, atau kepemilikan berkas tetap benar dalam jangka panjang. Uji vendor menggunakan uninstall permanen pada data sekali pakai.

| ID | Layanan | Uji Docker AMD64 |
|---|---|---|
| jellyfin | app | Uji menuju v42 · pasang, berjalan, lepas |
| immich | app, redis, database, immich-machine-learning | v43 · dari disk kosong, empat layanan sehat, HTTP 200, terpasang tanpa restart, lepas terkonfirmasi, tanpa residu direktori · VM awal v44 lulus login, kirim PNG, unduh identik dan lepas · v45 uji ulang lulus dengan pratinjau JPEG serta pelepasan |
| navidrome | app | v41 · pasang, berjalan, lepas |
| nextcloud | app, database, redis | Uji menuju v42 · pasang, berjalan, lepas |
| syncthing | app | v41 · pasang, berjalan, lepas |
| paperlessngx | app, database, redis | v43 · data baru, tiga layanan sehat, HTTP 200, terpasang tanpa restart, lepas terkonfirmasi, tanpa residu direktori · VM awal v44 lulus login, indeks teks, unduh identik dan lepas · v45 lulus instalasi, teks, OCR PNG, dua unduhan identik dan pelepasan |
| cloudflaretunnel | app | Pull dan CLI saja, tanpa autentikasi eksternal |
| adguardhome | app | v41 · pasang, berjalan, lepas |
| uptimekuma | app | Uji menuju v42 · pasang, berjalan, lepas |
| tailscale | app | Pull dan CLI saja, tanpa autentikasi eksternal |
| wireguard | app | Uji menuju v42 · pasang, berjalan, lepas, wg0 mendengar pada UDP 51820 |
| nginxproxymanager | app | Uji menuju v42 · pasang, berjalan, lepas |
| pihole | app | Uji menuju v42 · pasang, berjalan, lepas, pemeriksaan DNS lokal |
| aria2ariang | app, aria2 | v41 · pasang, berjalan, lepas |
| qbittorrent | app | Uji menuju v42 · pasang, berjalan, lepas |
| jdownloader2 | app | Uji menuju v42 · pasang, berjalan, lepas |
| mysql | app | Uji menuju v42 · pasang, berjalan, lepas |
| mariadb | app | Uji menuju v42 · pasang, berjalan, lepas |
| postgresql | app | v41 · pasang, berjalan, lepas |
| redis | app | v41 · pasang, berjalan, lepas, data bertahan setelah restart |
| mongodb | app | Uji menuju v42 · pasang, berjalan, lepas |
| adminer | app | v41 · pasang, berjalan, lepas |
| phpmyadmin | app | Uji menuju v42 · pasang, berjalan, lepas |
| pgadmin4 | app | Uji menuju v42 · pasang, berjalan, lepas, UID 5050 dapat menulis, 1 CPU dan 512 MiB |
| gitea | app | Uji menuju v42 · pasang, berjalan, lepas |
| homeassistant | app | Uji menuju v42 · pasang, berjalan, lepas |
| vaultwarden | app | v41 · pasang, berjalan, lepas |
| Qucloud | — | Segera sesuai keputusan katalog |

## Registry v48

Hasil pemeriksaan manifest dan konfigurasi aktual. Tag qBittorrent, Pi-hole dan Vaultwarden berubah. Pin tetap memakai nilai v47.

```text
adguard/adguardhome:latest amd64 cocok ["default", ["3000/tcp", "3000/udp", "443/tcp", "443/udp", "53/tcp", "53/udp", "5443/tcp", "5443/udp", "6060/tcp", "67/udp", "68/udp", "80/tcp", "853/tcp", "853/udp"], []], arm64 cocok ["default", ["3000/tcp", "3000/udp", "443/tcp", "443/udp", "53/tcp", "53/udp", "5443/tcp", "5443/udp", "6060/tcp", "67/udp", "68/udp", "80/tcp", "853/tcp", "853/udp"], []]
adminer:latest amd64 cocok ["adminer", ["8080/tcp"], []], arm64 cocok ["adminer", ["8080/tcp"], []]
cloudflare/cloudflared:latest amd64 cocok ["65532:65532", [], []], arm64 cocok ["65532:65532", [], []]
deluan/navidrome:latest amd64 cocok ["default", ["4533/tcp"], ["/data", "/music"]], arm64 cocok ["default", ["4533/tcp"], ["/data", "/music"]]
dpage/pgadmin4:latest amd64 cocok ["5050", ["443/tcp", "80/tcp"], ["/var/lib/pgadmin"]], arm64 cocok ["5050", ["443/tcp", "80/tcp"], ["/var/lib/pgadmin"]]
ghcr.io/home-assistant/home-assistant:stable amd64 cocok ["default", [], []], arm64 cocok ["default", [], []]
ghcr.io/immich-app/immich-machine-learning:release amd64 cocok ["default", [], []], arm64 cocok ["default", [], []]
ghcr.io/immich-app/immich-server:release amd64 cocok ["default", ["2283/tcp"], ["/data"]], arm64 cocok ["default", ["2283/tcp"], ["/data"]]
ghcr.io/immich-app/postgres:14-vectorchord0.4.3-pgvectors0.2.0 amd64 cocok ["default", ["5432/tcp"], ["/var/lib/postgresql/data"]], arm64 cocok ["default", ["5432/tcp"], ["/var/lib/postgresql/data"]]
ghcr.io/linuxserver/qbittorrent:latest amd64 tag berubah ["default", ["6881/tcp", "6881/udp", "8080/tcp"], ["/config"]], arm64 tag berubah ["default", ["6881/tcp", "6881/udp", "8080/tcp"], ["/config"]]
ghcr.io/linuxserver/wireguard:latest amd64 cocok ["default", ["51820/udp"], []], arm64 cocok ["default", ["51820/udp"], []]
ghcr.io/paperless-ngx/paperless-ngx:latest amd64 cocok ["default", ["8000/tcp"], ["/usr/src/paperless/consume", "/usr/src/paperless/data", "/usr/src/paperless/export", "/usr/src/paperless/media"]], arm64 cocok ["default", ["8000/tcp"], ["/usr/src/paperless/consume", "/usr/src/paperless/data", "/usr/src/paperless/export", "/usr/src/paperless/media"]]
gitea/gitea:latest amd64 cocok ["default", ["22/tcp", "3000/tcp"], ["/data"]], arm64 cocok ["default", ["22/tcp", "3000/tcp"], ["/data"]]
jc21/nginx-proxy-manager:latest amd64 cocok ["default", ["443/tcp", "80/tcp", "81/tcp"], ["/data"]], arm64 cocok ["default", ["443/tcp", "80/tcp", "81/tcp"], ["/data"]]
jellyfin/jellyfin:latest amd64 cocok ["default", ["8096/tcp"], ["/cache", "/config"]], arm64 cocok ["default", ["8096/tcp"], ["/cache", "/config"]]
jlesage/jdownloader-2:latest amd64 cocok ["default", ["3129/tcp", "5800/tcp", "5900/tcp"], ["/config", "/output"]], arm64 cocok ["default", ["3129/tcp", "5800/tcp", "5900/tcp"], ["/config", "/output"]]
louislam/uptime-kuma:1 amd64 cocok ["default", ["3001/tcp"], ["/app/data"]], arm64 cocok ["default", ["3001/tcp"], ["/app/data"]]
mariadb:11.4 amd64 cocok ["default", ["3306/tcp"], ["/var/lib/mysql"]], arm64 cocok ["default", ["3306/tcp"], ["/var/lib/mysql"]]
mongo:8.0 amd64 cocok ["default", ["27017/tcp"], ["/data/configdb", "/data/db"]], arm64 cocok ["default", ["27017/tcp"], ["/data/configdb", "/data/db"]]
mysql:8.4 amd64 cocok ["default", ["3306/tcp", "33060/tcp"], ["/var/lib/mysql"]], arm64 cocok ["default", ["3306/tcp", "33060/tcp"], ["/var/lib/mysql"]]
nextcloud:apache amd64 cocok ["default", ["80/tcp"], ["/var/www/html"]], arm64 cocok ["default", ["80/tcp"], ["/var/www/html"]]
p3terx/aria2-pro:latest amd64 cocok ["default", ["6800/tcp", "6888/tcp", "6888/udp"], ["/config", "/downloads"]], arm64 cocok ["default", ["6800/tcp", "6888/tcp", "6888/udp"], ["/config", "/downloads"]]
p3terx/ariang:latest amd64 cocok ["default", ["6880/tcp"], []], arm64 cocok ["default", ["6880/tcp"], []]
phpmyadmin:latest amd64 cocok ["root", ["80/tcp"], []], arm64 cocok ["root", ["80/tcp"], []]
pihole/pihole:latest amd64 tag berubah ["default", ["123/udp", "443/tcp", "53/tcp", "53/udp", "67/udp", "80/tcp"], []], arm64 tag berubah ["default", ["123/udp", "443/tcp", "53/tcp", "53/udp", "67/udp", "80/tcp"], []]
postgres:16-alpine amd64 cocok ["default", ["5432/tcp"], ["/var/lib/postgresql/data"]], arm64 cocok ["default", ["5432/tcp"], ["/var/lib/postgresql/data"]]
postgres:17-alpine amd64 cocok ["default", ["5432/tcp"], ["/var/lib/postgresql/data"]], arm64 cocok ["default", ["5432/tcp"], ["/var/lib/postgresql/data"]]
redis:7-alpine amd64 cocok ["default", ["6379/tcp"], ["/data"]], arm64 cocok ["default", ["6379/tcp"], ["/data"]]
syncthing/syncthing:latest amd64 cocok ["default", ["21027/udp", "22000/tcp", "22000/udp", "8384/tcp"], ["/var/syncthing"]], arm64 cocok ["default", ["21027/udp", "22000/tcp", "22000/udp", "8384/tcp"], ["/var/syncthing"]]
tailscale/tailscale:stable amd64 cocok ["default", [], []], arm64 cocok ["default", [], []]
vaultwarden/server:latest amd64 tag berubah ["default", ["80/tcp"], ["/data"]], arm64 tag berubah ["default", ["80/tcp"], ["/data"]]
```
