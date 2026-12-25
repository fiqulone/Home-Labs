# Audit v52

Tambahan v52 untuk Custom dan Container mencakup pembacaan batas CPU dan RAM per layanan, validasi total serta pemisahan formulir impor. Hasil versi terdahulu tetap dicatat sesuai versi pengujian. Lihat [hasil v52](UJI-v52.md).

Bukti kumulatif v50 dan v51. Lengkapnya lihat [pengujian](UJI-v52.md). Perubahan v52 juga mencakup ikon deployment dan tenggat Docker. Perubahan v51 terpusat pada deployment, status pekerjaan dan pemulihan setelah putus daya. Uji NAS khusus menggunakan dua guest terisolasi dengan biner uji v50. Gangguan transfer 128 MiB lulus untuk NFS 4.2 dan SMB 3.0.

| Modul | Bukti dan batas |
|---|---|
| Glass dan Settings | Setup, TOTP, passkey virtual dan preferensi. Sertifikat LAN dan perangkat fisik terbuka. |
| Dashboard | Snapshot storage bersama untuk SSE. Beban panjang terbuka. |
| Aplikasi, Katalog, Deploy | Filter, kisi, log, minimisasi dan progres memakai jurnal uji. Uji putus daya saat pull v51. Belum ada pemasangan ulang vendor. |
| Custom | v52 menampilkan ikon pada riwayat dan daftar aktif serta memisahkan batas Manual dan Impor. [Layanan, batas, ikon dan bind](CUSTOM-v49.md). Delapan layanan dan 16 bind diuji di VM. Batas CPU dan RAM mengikuti layanan saat pilihan utama diganti. Konflik port dibedakan menurut protokol. |
| Container | v52 membaca dan menyimpan batas per layanan. Statistik byte jaringan dan I/O disk kumulatif. Engine 26.1.5 diuji memakai socket khusus, dua restart, stop manual, log SSE dan perubahan batas. |
| Terminal | Pembatalan konteks WS dan penghentian PTY saat sesi dicabut. PTY akun terpisah dan Docker diuji melalui WebSocket di guest. |
| Files dan Storage | [Paginasi, filter, serial dan partisi](FILES-v49.md). Cabut USB fisik masih terbuka. |
| Backup | Backup dan ekstraksi Files dengan verifikasi hash serta pengukuran memori. Pemutusan paksa sebelum dan sesudah pertukaran direktori lulus. Restore aplikasi vendor masih terbuka. |
| SQLite | Uji lokal, sidecar dan pemulihan sesuai suite. WAL besar saat mati listrik masih terbuka. |
| Redis | Redis 8.0.2, profil, ACL dan kegagalan simpan. Perubahan admin bersamaan masih terbuka. |
| PostgreSQL | Transfer, ekspor, pratinjau dan pemulihan diuji pada v50. Skema dan impor parsial terbuka. |
| MySQL | Transfer, ekspor, pratinjau dan pemulihan diuji pada v50. Grant dan konflik target terbuka. |
| MariaDB | Transfer, ekspor, pratinjau dan pemulihan diuji pada v50. Grant dan migrasi terbuka. |
| MongoDB | Transfer, ekspor, pratinjau dan pemulihan diuji pada v50. Koleksi besar dan indeks terbuka. |
| Installer | Dua arsitektur, rollback biner. Unit aktif dan pemulihan state lengkap belum diuji. |

## Resep aplikasi · bukti historis hingga v45

Pada v50 seluruh 27 resep menjalani pemeriksaan struktur Compose dan referensi image. Tidak ada pemasangan ulang vendor dalam putaran ini.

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

## Registry v50

Delapan tag berbeda pada pemeriksaan ini. Pin tidak diubah. Pemeriksaan konfigurasi bukan pengujian fungsi aplikasi.

```text
adguard/adguardhome:latest amd64 tag berubah ["default", ["3000/tcp", "3000/udp", "443/tcp", "443/udp", "53/tcp", "53/udp", "5443/tcp", "5443/udp", "6060/tcp", "67/udp", "68/udp", "80/tcp", "853/tcp", "853/udp"], []], arm64 tag berubah ["default", ["3000/tcp", "3000/udp", "443/tcp", "443/udp", "53/tcp", "53/udp", "5443/tcp", "5443/udp", "6060/tcp", "67/udp", "68/udp", "80/tcp", "853/tcp", "853/udp"], []]
adminer:latest amd64 cocok ["adminer", ["8080/tcp"], []], arm64 cocok ["adminer", ["8080/tcp"], []]
cloudflare/cloudflared:latest amd64 cocok ["65532:65532", [], []], arm64 cocok ["65532:65532", [], []]
deluan/navidrome:latest amd64 cocok ["default", ["4533/tcp"], ["/data", "/music"]], arm64 cocok ["default", ["4533/tcp"], ["/data", "/music"]]
dpage/pgadmin4:latest amd64 cocok ["5050", ["443/tcp", "80/tcp"], ["/var/lib/pgadmin"]], arm64 cocok ["5050", ["443/tcp", "80/tcp"], ["/var/lib/pgadmin"]]
ghcr.io/home-assistant/home-assistant:stable amd64 cocok ["default", [], []], arm64 cocok ["default", [], []]
ghcr.io/immich-app/immich-machine-learning:release amd64 tag berubah ["default", [], []], arm64 tag berubah ["default", [], []]
ghcr.io/immich-app/immich-server:release amd64 tag berubah ["default", ["2283/tcp"], ["/data"]], arm64 tag berubah ["default", ["2283/tcp"], ["/data"]]
ghcr.io/immich-app/postgres:14-vectorchord0.4.3-pgvectors0.2.0 amd64 cocok ["default", ["5432/tcp"], ["/var/lib/postgresql/data"]], arm64 cocok ["default", ["5432/tcp"], ["/var/lib/postgresql/data"]]
ghcr.io/linuxserver/qbittorrent:latest amd64 tag berubah ["default", ["6881/tcp", "6881/udp", "8080/tcp"], ["/config"]], arm64 tag berubah ["default", ["6881/tcp", "6881/udp", "8080/tcp"], ["/config"]]
ghcr.io/linuxserver/wireguard:latest amd64 cocok ["default", ["51820/udp"], []], arm64 cocok ["default", ["51820/udp"], []]
ghcr.io/paperless-ngx/paperless-ngx:latest amd64 tag berubah ["default", ["8000/tcp"], ["/usr/src/paperless/consume", "/usr/src/paperless/data", "/usr/src/paperless/export", "/usr/src/paperless/media"]], arm64 tag berubah ["default", ["8000/tcp"], ["/usr/src/paperless/consume", "/usr/src/paperless/data", "/usr/src/paperless/export", "/usr/src/paperless/media"]]
gitea/gitea:latest amd64 cocok ["default", ["22/tcp", "3000/tcp"], ["/data"]], arm64 cocok ["default", ["22/tcp", "3000/tcp"], ["/data"]]
jc21/nginx-proxy-manager:latest amd64 cocok ["default", ["443/tcp", "80/tcp", "81/tcp"], ["/data"]], arm64 cocok ["default", ["443/tcp", "80/tcp", "81/tcp"], ["/data"]]
jellyfin/jellyfin:latest amd64 cocok ["default", ["8096/tcp"], ["/cache", "/config"]], arm64 cocok ["default", ["8096/tcp"], ["/cache", "/config"]]
jlesage/jdownloader-2:latest amd64 cocok ["default", ["3129/tcp", "5800/tcp", "5900/tcp"], ["/config", "/output"]], arm64 cocok ["default", ["3129/tcp", "5800/tcp", "5900/tcp"], ["/config", "/output"]]
louislam/uptime-kuma:1 amd64 cocok ["default", ["3001/tcp"], ["/app/data"]], arm64 cocok ["default", ["3001/tcp"], ["/app/data"]]
mariadb:11.4 amd64 cocok ["default", ["3306/tcp"], ["/var/lib/mysql"]], arm64 cocok ["default", ["3306/tcp"], ["/var/lib/mysql"]]
mongo:8.0 amd64 cocok ["default", ["27017/tcp"], ["/data/configdb", "/data/db"]], arm64 cocok ["default", ["27017/tcp"], ["/data/configdb", "/data/db"]]
mysql:8.4 amd64 tag berubah ["default", ["3306/tcp", "33060/tcp"], ["/var/lib/mysql"]], arm64 tag berubah ["default", ["3306/tcp", "33060/tcp"], ["/var/lib/mysql"]]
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
