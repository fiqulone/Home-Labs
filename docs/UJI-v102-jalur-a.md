# Uji v102 jalur A — resep vendor lewat panel di Docker guest QEMU

Tanggal: 2026-12-23/24 (UTC/WIB). Salinan kerja `~/workspace/.hl102-a`
dari source v101; source asli tidak disentuh. Ini emulasi QEMU TCG
x86_64, bukan perangkat fisik, bukan ARM64, bukan Android/UPS/
Cloudflare/Tailscale akun asli.

## Cara uji

Guest sama dengan v101 jalur A: kernel Ubuntu 6.8.0-163-generic,
dockerd 29.1.3 overlay2, iptables legacy, rootfs ext4 virtio, panel
jalan di guest dengan `HL_DOCKER_SOCKET=/var/run/docker.sock` dan
`HL_CATALOG=1`. Skrip baru `tests/emu102/vendor_guest.py` +
`tests/emu102/probe.go`; QEMU di bawah flock
`~/workspace/.hl101-qemu.lock` yang sama dengan jalur lain. RAM guest
1024–2048 MB per batch, disk bersih 6–12 GB per boot.

Panel memasang resep asli lewat API panel (validate → deployments →
poll job), bukan `docker compose` manual. Lock file 25 resep ditulis
ke state guest dari pin digest katalog; empat resep yang memerlukan
nilai eksternal memakai dummy (token tunnel/authkey dummy, email
`admin@example.id`, host phpMyAdmin `127.0.0.1`), jadi fungsi
Cloudflare Tunnel dan Tailscale tidak diklaim.

Image ditarik panel dari registry di dalam guest lewat NAT user-net
(10.0.2.15/24, gateway 10.0.2.2). Egress langsung sandbox diblokir,
jadi proxy egress host diteruskan ke dockerd guest lewat forwarder
TCP host yang dijangkau guest di 10.0.2.2; URL proxy hanya lewat
cmdline kernel boot, tidak ditulis ke disk/source/log, dan env proxy
dihapus sebelum panel jalan. Bundle CA host disalin ke guest.

`docker save`/`docker load` dari cache host terbukti tidak cukup:
tar image pin yang di-load di guest hanya menghasilkan
`Loaded image ID: sha256:...` tanpa referensi RepoDigest, sehingga
compose `repo@digest` tetap menganggap image belum ada dan panel
tetap harus ke registry. Menyuntik digest ke `RepoTags` manifest tar
ditolak (`invalid tag`), anotasi OCI ref.name diabaikan docker load,
tar OCI tanpa manifest.json ditolak. Karena itu jalur bukti adalah
pull asli di guest.

Per resep mode batch membuktikan: job panel `ready`, container
berjalan dan terkelola panel, `docker compose config -q` di folder
instalasi guest, fungsi nyata aplikasi, stop/start lewat API panel,
HTTP sesudah start (non-database), uninstall lewat panel, dan residu
folder instalasi + `installed-`/`resume-`/`removing-` + container
proyek nol. PASS di bawah berarti semua tahap itu lulus dalam satu
boot guest bersih.

## Bug nyata dan perbaikan

Reinstall offline gagal sebelum perbaikan: Navidrome terpasang,
berfungsi, dilepas, lalu eth0 guest dimatikan dan pemasangan kedua
gagal `Pemasangan gagal. Periksa konfigurasi dan akses registry.`
padahal image pin persis sudah ada di cache dockerd guest. Akar
masalah: panel selalu `compose pull` policy bawaan, sehingga
registry tetap dihubungi walau image digest immutable sudah lokal.
Registry juga terbukti transient EOF (`auth.docker.io/token...
unexpected EOF`) di host dan guest.

Perbaikan `internal/httpapi/docker.go`: `pullCompose` memakai
`docker compose pull --policy missing` untuk resep terkunci digest,
pull biasa untuk custom/tag mutable, dan retry 3 percobaan jeda
5 lalu 10 detik menghormati context. Tes gagal-dulu
`TestPullCompose102` di `internal/httpapi/recipes102_test.go`
(docker palsu gagal 2 kali lalu sukses; resep terkunci memakai
`--policy missing`, custom tidak, context batal gagal) PASS 15,03
detik. Regresi `TestRecipeLifecycleAll100` PASS 25/25.

Sesudah perbaikan, mode reinstall Navidrome PASS penuh: install
ready, createAdmin 200, login 200, Subsonic ping 200 `ok=true`,
uninstall, eth0 down, install kedua ready tanpa registry, fungsi
lagi lulus, uninstall. Boot wall 257,6 detik.

## 25 resep install-ready dan validate di guest

Mode all25 satu boot bersih RAM 1024 MB, disk 6 GB, boot wall
46,2 detik: katalog 27, `ready=25 locked=25`, dua native
(networkserver, qucloud) false/false, validate panel 25/25 resep
container kode 200 dengan layanan/image pin/port persis katalog.
Ini bukti install-ready + validate di guest, bukan install nyata 25.

## Container nyata + fungsi + stop/start + uninstall residu nol

PASS penuh lewat panel di guest (install detik adalah waktu job
panel sampai ready termasuk pull):

| Resep | Install | Fungsi terbukti |
|---|---:|---|
| Vaultwarden | — | `/alive` 200, `/api/config` 200, admin login 200, `/admin/users` 200 `[]` |
| Navidrome | 101,0 dtk | createAdmin 200, login 200, Subsonic ping 200 `ok=true` |
| AdGuard Home | 65,8 dtk | configure 200, login 200, status running, rewrite 200, query DNS UDP 1053 jawaban 1 |
| Syncthing | — | root 200, status API 200 myID ada, buat folder 200, baca folder 200 |
| Redis | 40,9 dtk | AUTH/PING `+PONG`, SET `+OK`, GET `nilai102` |
| Adminer | 60,7 dtk | root 200, UI Adminer + form login |
| Uptime Kuma | 465,0 dtk | root 200, `/api/entry-page` 200 |
| PostgreSQL | 161,6 dtk | psql di container: CREATE TABLE, INSERT 0 1, baca `nilai102` |
| MariaDB | 272,5 dtk | SQL di container baca kembali `nilai102` |

Total batch PASS di atas 9 resep. Adminer dan Uptime Kuma buktinya
HTTP/UI saja, lebih lemah dari resep lain; setup monitor Uptime
Kuma dan login database Adminer belum dibuktikan.

## Terpasang ready tetapi fungsi belum lulus

- Jellyfin: install ready 458,8–459,1 detik, 1 container
  running+managed, compose config ok, `/System/Info/Public` versi
  12.4.0, startup wizard selesai (startupUser 200, setUser 204,
  complete 204), tetapi AuthenticateByName membalas 400 sehingga
  token belum terbukti. Cleanup uninstall ok. Stop/start belum
  dibuktikan karena tahap fungsi gagal lebih dulu.
- Nextcloud: install ready 655,9 detik, 3 container
  running+managed (app+PostgreSQL+Redis), `status.php` 200 versi
  35.0.4 `installed:false`; setup awal POST melewati timeout klien
  30 detik di TCG dan WebDAV sesudahnya hanya membalas halaman
  setup, jadi fungsi file belum terbukti di v102. Cleanup uninstall
  ok. Percobaan ulang berikutnya gagal pull registry transient.
- Gitea: install ready 71,2 detik, container running+managed,
  compose config ok, lalu container berhenti sebelum API version
  menjawab (connection refused, exec admin: container not running).
  Cleanup uninstall ok.
- Pi-hole: install ready 81,1 detik, compose config ok, API auth/
  stats connection reset dan DNS UDP 1053 timeout. Cleanup ok.
- qBittorrent: install ready 101,5 detik, compose config ok, root
  dan login API 401 (password sementara tidak terbaca probe).
  Cleanup ok.
- MongoDB: install ready 598,8 detik, compose config ok, klien
  mongosh di container server selection timeout 2000 ms. Cleanup ok.

## Belum terpasang ready di guest v102

- Paperless-ngx: pull selesai dan masuk tahap menjalankan layanan,
  tetapi job melewati batas probe 31 menit (1864,5 detik) di RAM
  1536 MB TCG; belum ready, fungsi OCR v102 belum dibuktikan
  (bukti Paperless v98/v99 adalah konteks lama).
- MySQL: job gagal layanan belum siap sesudah 459,0 detik.
- pgAdmin 4: job melewati batas probe 842,7 detik; sesi panel juga
  kedaluwarsa pada batch panjang (validate berikutnya 401) — probe
  kini login ulang otomatis pada 401.
- phpMyAdmin: percobaan pertama kena sesi panel kedaluwarsa 401 di
  akhir batch panjang, percobaan ulang gagal pull registry.
- Aria2/AriaNg, Nginx Proxy Manager, JDownloader 2, Home
  Assistant, Cloudflare Tunnel, Tailscale: install gagal di tahap
  pull registry (`Pemasangan gagal. Periksa konfigurasi dan akses
  registry.`) pada percobaan guest. Sesudah restart layanan
  sandbox, pull registry lewat proxy egress memburuk menjadi EOF
  berulang (terbukti juga pull host busybox 6/6 gagal
  `unexpected EOF` walau curl registry/auth membalas 401/200),
  sehingga seluruh batch ulang sesudah titik itu gagal di pull
  sebelum fungsi dapat diuji lagi. Cloudflare Tunnel dan Tailscale
  selain itu memerlukan token/authkey asli untuk fungsi, jadi
  tidak diklaim.

Compose config guest terbukti untuk resep yang sampai tahap itu di
batch nyata; compose config 25/25 di guest belum dibuktikan (yang
25/25 di guest adalah ready+locked+validate; compose config 25
adalah bukti lifecycle host v100, bukan guest).

## Batas dan sisa persis

Sisa jalur A: ulangi resep yang gagal pull/fungsi di atas sampai
PASS penuh atau kegagalan akar terbukti (terutama Jellyfin auth,
Nextcloud setup+WebDAV, Gitea container berhenti, Pi-hole,
qBittorrent, MongoDB, MySQL, pgAdmin, phpMyAdmin, Aria2, Nginx
Proxy Manager, JDownloader 2, Home Assistant, Paperless), compose
config guest untuk sisa resep, dan fungsi Cloudflare Tunnel/
Tailscale hanya dengan akun/token asli. Semua angka di dokumen ini
dari guest QEMU TCG dengan CPU host berbagi jalur lain; waktu
install bukan patokan perangkat fisik.
