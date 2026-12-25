# Uji v104 · Pull retry, statistik rootless, socket sesi-user

Tanggal: 24 Desember 2026. Seperti v103, mesin sesi ini tidak
memiliki Go, Docker, QEMU, `zip`, node_modules, atau Pygments,
dan pemasangan alat dilarang sesi ini. Bukti sesi ini adalah
audit statik Python `tests/emu103/audit104.py` (9 FAIL sebelum
fix, 12 PASS sesudah fix) dan `audit_resep.py` v103 yang tetap
lulus. Tes Go baru `internal/httpapi/recipes104_test.go`
ditulis tetapi belum dijalankan karena Go absen.

## Perbaikan akar

- Pull registry transient EOF yang menggagalkan batch v102
  sesudah restart layanan sandbox (phpMyAdmin, Aria2, Nginx
  Proxy Manager, JDownloader2, Home Assistant): `pullCompose`
  kini mencoba 5 kali dengan `pullDelay` backoff 3/6/12/24
  detik yang menghormati context, menggantikan 3 percobaan
  dengan jeda 5/10 detik. Resep terkunci digest tetap
  `--policy missing`; custom tetap pull biasa.
- Statistik container pada Docker rootless: `containerStats`
  dulu menolak seluruh respons bila `memory_stats` kosong
  dan bungkam soal `pids_stats`, padahal pada rootless
  driver cgroup `none` CPU/jaringan terbaca sedangkan
  memori/pids nol di CLI dockerd (bukti v102 jalur C).
  Respons kini tetap lulus dengan CPU wajib, ditambah
  `memoryAvailable`, `pids`, dan `pidsAvailable`.
  `FleetDetail.vue` menampilkan `—` untuk RAM/PID yang tak
  tersedia mengikuti pola disk/jaringan yang sudah ada,
  bukan angka nol yang tampak nyata.
- Socket Docker sesi systemd user/rootless: `socket()`
  yang dulu hanya menerima `HL_DOCKER_SOCKET` absolut kini
  jatuh ke `$XDG_RUNTIME_DIR/docker.sock` bila env itu
  kosong atau relatif, sehingga panel di bawah
  `systemd --user` dengan `dockerd-rootless.service`
  menemukan socket bawaan rootless tanpa konfigurasi manual.
  Env absolut tetap didahulukan; tanpa keduanya tetap kosong.

## Yang terbukti nyata sesi ini

- `audit104.py`: 9 FAIL sebelum fix, 12 PASS sesudah fix;
  `audit_resep.py` v103 tetap 15 PASS pada versi 104.
- `py_compile tools/install.py` lulus; versi satu sumber
  104 seragam di panel, installer, UI, tes konsistensi.
- Tes v61c statistik diselaraskan: respons kini 7 kunci dan
  `memory_stats:{}` bukan lagi kasus 502, melainkan
  `memoryAvailable:false` (dilengkapi tes rootless baru).

## Belum terbukti dan alasannya

- Live-restore rootless: akar terbukti di v102 jalur C ada
  pada dockerd/rootlesskit (sandbox baru `isRestore=false`,
  konflik reservasi port), bukan pada panel. Panel tidak
  dapat mengadopsi container rootless yang dockerd baru
  nyatakan exited; klaim adopsi tidak dibuat. Bukti guest
  baru butuh QEMU/Go/registry yang absen di mesin ini.
- systemd user session sungguhan sebagai PID 1 guest,
  delegasi cgroup systemd, cgroup driver systemd, dan
  statistik mem/pids rootless dari driver systemd: belum
  dibuktikan; perbaikan sesi ini hanya jalur penemuan
  socket XDG dan tampilan tak-tersedia yang jujur.
- PASS container nyata 25 resep di VM bersih, termasuk
  resep yang gagal pull/fungsi di v102: belum ada bukti
  baru, menunggu mesin dengan QEMU, Go, Docker, registry.
- Fisik/Android/ARM64/UPS, Cloudflare Tunnel, Tailscale,
  `.qcmig` produksi, dist frontend resmi, pantau
  berhari-hari: tidak diklaim. Hash biner resmi v103 tidak
  tersedia (biner tidak dapat dibangun tanpa Go), sehingga
  daftar versi dikenal installer belum memuat v103; jalur
  upgrade dari v103 akan ditolak aman dan dipertahankan
  sampai hash resmi paket v103 tercatat.
