# Home Labs v45 · Audit fitur

Bukti bersifat kumulatif. Pengujian VM untuk SMB/NFS, systemd, pemutusan daya sebelumnya dan terminal container diambil dari [v42](UJI-v42.md). Hanya skenario yang disebut di [uji v45](UJI-v45.md) yang diulang kali ini. Status berlaku untuk skenario pada kolom bukti. “Sebagian” berarti ada alur yang dapat digunakan dan masih ada pekerjaan implementasi. “Belum diuji” berarti tidak ada bukti untuk kondisi tersebut. Hasil rinci tersedia di [uji](UJI-v45.md) dan [API](CAKUPAN-v43.md).

| Fitur | Implementasi | Bukti dan regresi (lihat UJI-v45) | Batas dan tindak lanjut |
|---|---|---|---|
| Welcome, setup, login Glass v5 | Alur dasar berfungsi | Perbandingan empat keadaan Glass, setup tanpa sesi, login dan logout | Periksa semua pesan, autofill dan keyboard HP fisik |
| Sesi, 2FA dan passkey | Berfungsi di lab | Go, Chromium HTTPS lokal dan autentikator virtual | Sertifikat LAN tepercaya dan perangkat nyata belum diuji |
| Dashboard v16 | Sebagian | Data Linux, SSE, navigasi, lebar 320–1920 | Paritas seluruh widget dan animasi belum disahkan |
| Dialog dan pilihan | Dialog Vue menggantikan prompt, confirm, alert produksi | Pembatalan hapus SQLite dan passkey, filter | Belum semua cabang modal, fokus, loading dan galat diperiksa |
| Aplikasi v9, katalog v10.3 | Sebagian | 28 entri, pencarian, pengurutan, metadata registry | Detail dan kondisi terpasang perlu perbandingan menyeluruh |
| Deploy v6 | Sebagian | Terminal instalasi, log SSE, reservasi port, kunci idempotensi, rencana sekali pakai, publikasi, jurnal, uninstall terkonfirmasi | Batas CPU/RAM dibaca kembali di Docker. Izin dan dependensi tiap image masih perlu verifikasi jangka panjang |
| Kegagalan deploy | Sebagian | TestStage41 memeriksa pembersihan aman sebelum up | Setelah up, pertahankan residu berisi data untuk rekonsiliasi manual |
| Custom Install v2 | Sebagian | Pull dan uninstall konfigurasi manual serta Compose dua layanan | Variabel, beberapa port dan volume tersedia. Hanya subset Compose yang diizinkan |
| Container v2.3 | Sebagian | Engine nyata, log, statistik, stop, start dan restart | Terminal interaktif, kesehatan tiap vendor dan jaringan LAN belum lengkap |
| SQLite | Alur berkas dan pemulihan berfungsi | Pencarian literal, urutan kolom, pratinjau paginasi, penolakan ekspor rusak, Chromium, tabel, cadangan, verifikasi, restore dan baca ulang | Editor baris umum belum tersedia |
| PostgreSQL | Sebagian | Pratinjau public, menu koneksi, dump, restore, impor HTTP dan penolakan pengulangan | Perlu audit per hak akses dan antarmuka data |
| MySQL dan MariaDB | Sebagian | Dua server berbeda, pratinjau tabel, ekspor privat, impor dan restore | Hapus katalog dibatasi, belum semua kombinasi pengguna dan grant |
| MongoDB | Sebagian | Pratinjau koleksi, ekspor privat, impor dan pemulihan | Hapus dan pengelolaan dokumen belum lengkap |
| Redis | Sebagian | String, List, Set, TTL dan jumlah anggota melalui API dan Chromium. Ekspor, impor, backup dan restore, SET dan GET setelah restart container | Pemeriksaan ACL GET dan SET tersedia. Mutasi ACL dan tipe lain belum lengkap |
| Database mandiri dan bawaan | Sebagian | Profil dan nama terkelola dibatasi, lokasi lama dipertahankan | Belum semua stack bawaan diuji, editor umum tidak aktif |
| Backup v2, jadwal, retensi | Sebagian | Preferensi retensi, versi rusak dan terlindungi, hitungan byte. TestWeekly43, TestSchedule, TestBackupQueue41, proteksi rusak dan salinan terakhir | Pembatalan sebelum publikasi, restore masih sinkron |
| Aplikasi, container, Files, pengaturan | Sebagian | Dua layanan Compose, salinan data lama, penolakan konflik, Files dan preferensi dengan salinan | Pemulihan lintas instalasi, seluruh vendor dan pemutusan sebelum sinkronisasi belum dibuktikan |
| Multi-volume, NFS dan SMB | Berfungsi di lab | Arsip dan restore pada mount VM, putus proses SMB | NAS fisik, putus kabel dan offline berkepanjangan belum diuji |
| Daya dan boot | Sebagian | Pemutusan setelah pertukaran dan rekonsiliasi sinyal berhenti di VM v45. Identitas folder dan pemeriksaan HTTP setelah boot untuk dua aplikasi, uji terdahulu cut VM, reboot, marker, keterlambatan volume, disk penuh dan baca saja | UPS, kehilangan daya host fisik dan seluruh urutan stack belum diuji |
| Files dan Storage | Baca sesuai batas desain | Daftar, pratinjau, unduh, rentang byte, penolakan area privat, volume kedua | Tidak mengaktifkan operasi tulis, format atau merge. Inventaris drive bergantung izin Linux |
| Terminal Local PTY | Sebagian | Tombol sentuh dan pencarian sesuai acuan, TestSessionPTY, koneksi ulang memulai sesi baru, konfirmasi tempel kontrol | Android, WSS LAN, sesi panjang dan fitur terminal container belum disahkan |
| Settings v2 | Sebagian | Preferensi, profil, sesi dan autentikasi | Perubahan hostname, restart dan shutdown host langsung tidak dijalankan |
| Installer dan uninstaller | Alur pengguna AMD64 dan ARM64 emulasi lulus | Upgrade langsung dari biner resmi v40 sampai v44, akun dan preferensi bertahan, penolakan konflik, dua boot | ARM64 fisik dan variasi distro belum diuji |
| Pembaruan | Sebagian | Digest registry, manifest lokal atau HTTPS opsional, uji TLS lokal | Publikasi dan distribusi rilis jarak jauh belum tersedia. Tidak ada update otomatis |
| API Opsi B | Sebagian | 118 pasangan dengan sesi sesuai konteks, 116 proteksi tanpa sesi | Belum ada uji positif lengkap setiap endpoint dan semua efek penyimpanan |

## Resep aplikasi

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

## Registry dan metadata

Pada 21 Desember 2026 sebanyak 28 dari 31 tag cocok dengan digest terkunci pada masing-masing arsitektur. Tag qBittorrent, Pi-hole dan Vaultwarden berubah pada keduanya. Tidak ada pembaruan otomatis. Daftar ini mencatat pengguna yang dinyatakan image, port dan volume dari metadata. Izin bind aktual, keterjangkauan dari LAN dan perilaku proses memerlukan uji tersendiri.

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
