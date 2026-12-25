# Uji v105 · Skenario NFSv3 UDP/KDC/NLM dan audit akhir

Tanggal: 24 Desember 2026. Mesin sesi ini tidak memiliki Go,
Docker, QEMU, zlib kernel guest, `zip`, node_modules, atau
Pygments, dan pemasangan alat dilarang sesi ini. Karena itu
NFSv3 UDP klien, KDC/GSS sungguhan, dan konflik kunci NLM
dua klien tidak dibuktikan di sesi ini; yang dibuat adalah
skrip guest yang siap dijalankan pada mesin QEMU lengkap,
ditambah audit akhir statik atas seluruh pohon sumber.

## Yang dibuat sesi ini

- `tests/emu105/nfs105_kernel_emu.py`: turunan harness
  `tests/emu102/nfs3_kernel_emu.py` (41 PASS di v102) dengan
  blok HL105: deteksi `CONFIG_NFS_DISABLE_UDP_SUPPORT`
  dari `/proc/config.gz` guest (batas kernel dicatat apa
  adanya bila aktif, mount+tulis+hash UDP bila tidak),
  mount kedua export yang sama lalu konflik `flock`
  non-blocking antar-mount, dan deteksi biner KRB5 di
  rootfs. Sintaks INIT guest lulus `bash -n` di host;
  tanpa deb/QEMU skrip mencetak `SKIP debs/qemu/dpkg-deb`.
- `tests/emu105/krb5_guest.sh`: skenario realm
  `HL105.LOCAL` sisi guest (KDC lokal, principal nfs/host
  + keytab, `rpc.gssd`/`rpc.svcgssd`, export `sec=krb5p`,
  kinit, mount, tulis-baca) dengan kata sandi acak
  `/dev/urandom` guest mode 0700, bukan literal sumber.
  Lulus `bash -n`; belum terhubung otomatis ke harness dan
  belum dibuktikan di guest.
- `tests/emu105/audit_akhir.py`: katalog tepat 25 resep,
  Immich dan WireGuard container absen, Qucloud dan
  Network Server native (`wgdash`) ada, seluruh image
  berpinned amd64+arm64, depends valid, port tetap unik
  per protokol, tidak ada baris TASKS berstatus Selesai,
  versi seragam, dan `SHA256SUMS` cocok seluruh berkas.
  Audit ini menemukan satu pemeriksaan awalnya keliru
  (port Pi-hole/AdGuard 1053 udp dan tcp sah bersama) dan
  diperbaiki menjadi kunci port+protokol.

## Yang terbukti nyata sesi ini

- `audit_akhir.py` sebelum penulisan laporan ini:
  gagal pada laporan v105 yang belum ada dan entri SHA
  berkas emu105 baru, selain perbaikan kunci port di atas.
- Sesudah bump versi 105 dan pembuatan paket, audit akhir,
  audit103, dan audit104 dijalankan ulang; hasil akhirnya
  dicatat di laporan serah terima sesi (angka PASS/FAIL
  persis dari output mesin, bukan klaim guest).
- Harness emu105 tanpa QEMU/deb mencetak SKIP jujur dan
  keluar 0. Sintaks shell guest (INIT dan krb5_guest.sh)
  lulus `bash -n`.
- `bash tools/cek-progress.sh` sesuai snapshot sesudah
  pencatatan. `cek-komentar.sh` tetap tidak dapat berjalan
  tanpa Pygments yang tidak boleh dipasang sesi ini.

## Belum terbukti dan alasannya

- NFSv3 UDP klien: butuh guest kernel tanpa
  `CONFIG_NFS_DISABLE_UDP_SUPPORT=y` atau bukti batas
  yang sama dari harness baru; tidak ada QEMU di mesin ini.
- KDC/GSS sungguhan (`sec=krb5`/`krb5p` dengan rpc.gssd
  client dan rpc.svcgssd server): skrip realm ditulis,
  biner krb5kdc/gssd absen di mesin ini dan di rootfs
  emu102, jadi mount terproteksi belum dibuktikan.
- Konflik kunci NLM dua klien: skrip membuktikan konflik
  antar-mount dalam satu guest/kernel bila dijalankan;
  dua mesin/host fisik tetap belum teruji.
- Container nyata 25 resep di VM bersih, live-restore
  rootless, systemd user session PID 1, statistik rootless
  driver systemd: belum terbukti tanpa QEMU/Go/Docker.
- Fisik/Android/ARM64/UPS, boot/media/UUID fisik, LAN/NAS
  fisik, Cloudflare Tunnel, Tailscale, paket `.qcmig`
  produksi, bundel frontend dist resmi, pemantauan
  berhari-hari: tidak diklaim, sesuai aturan sesi.
- Baris TASKS tidak ditandai Selesai: kriteria kontraknya
  masih memuat bukti eksternal/fisik di atas.
