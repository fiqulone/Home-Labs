# Uji v100 · Bukti eksternal lanjutan dari VM

Rincian per jalur: [UJI-v100-jalur-a.md](UJI-v100-jalur-a.md),
[UJI-v100-jalur-b.md](UJI-v100-jalur-b.md),
[UJI-v100-jalur-c.md](UJI-v100-jalur-c.md). Skrip berulang di `tests/emu100/`.

## Recreate panel sesudah pindah lintas filesystem + 25 resep (#09, #07)

- Bug akar: salinan HOME mengubah inode; container hanya-baca dan start/stop ID lama
  maupun baru ditolak. Panel kini menandai `recoverable` hanya bila manifest cocok, data
  di bawah `appDir/data` saat ini se-mount HOME, dan bind inspect persis bind saat ini
  (atau ID lama dikenal). Mulai/Mulai ulang menjalankan `docker compose config -q` lalu
  `up -d --force-recreate`, memverifikasi bind semua layanan, memperbarui
  ID/path/inode/intent; bind asing/manifest beda/compose gagal tidak mengubah metadata.
  Tanpa endpoint baru. Tes gagal-dulu `TestRecreateMovedCrossFS100`,
  `TestStartStopNewIDReconcile100` lulus, termasuk rantai recreate → stop ID baru →
  restore arsip pra-pindah → start tanpa recreate kedua.
- `TestRecipeLifecycleAll100` lulus 25/25 resep: validate → install ready → owned →
  resume/bind/inode → data → `docker compose config --format json` nyata →
  removal-plan → DELETE 204 → residu nol. Engine pull/up/down dipalsukan setia;
  container nyata, fungsi utama, UID/GID, persistensi restart, VM bersih per kasus
  tetap sisa. Bila semua container proyek hilang, tidak ada pemicu recreate dari UI.

## QEMU, rootless, live-restore (#12, #14, #13)

- Bug nyata dari guest systemd: panel mati tanpa HOME walau `-state` eksplisit,
  termasuk `-version`. `stateDir()` diperbaiki; `TestStateDirExplicitWithoutHome100`
  gagal-dulu lalu lulus.
- QEMU TCG tanpa KVM: guest busybox panel HTTP lulus (boot 4,60 dtk); systemd 255.4
  PID1 menjalankan `panel.service`, probe HTTP lulus, poweroff bersih. Docker guest
  tidak masuk akal: paket kernel tanpa modul bridge/veth/overlay.
- Rootless uid sungguhan mustahil persis (uid_map EPERM, tanpa rootlesskit/subuid).
  dockerd `--live-restore` jalan di user+mount ns root-mapped, epoch berubah sesudah
  restart; container lewat dockerd tetap setns EPERM. Live-restore setara shim
  terbukti: container containerd+crun pid/heartbeat sama selama dockerd dan
  containerd mati lalu reconnect. Bukan container buatan dockerd/Compose.

## Sertifikat LAN + WebAuthn emulasi (#27, #01)

- Bug nyata: panel jalan dengan leaf EKU clientAuth saja, intermediate kedaluwarsa,
  atau rantai putus. `validCertificate()` kini memeriksa EKU serverAuth, masa berlaku
  semua sertifikat yang disajikan, dan tanda tangan tiap mata rantai.
- Emulasi 52 PASS: CA root→menengah→leaf SAN hostname+IP, curl/Chromium verifikasi
  CA via NSS, CA salah/kedaluwarsa/hostname salah ditolak, rotasi sertifikat dan CA,
  passkey lama tetap login sesudah rotasi. WebAuthn authenticator virtual CDP +
  perangkat lunak: registrasi/login sah; origin/RP/challenge salah, tanpa UV,
  replay counter, duplikat ditolak.
- Sisa: LAN/DNS fisik, kepercayaan CA di HP/Android, WebAuthn fisik, passkey sinkron
  penyedia nyata.

## Regresi v100

- Frontend Vue/TypeScript/Vite, go vet root+native, suite Go penuh (timeout pra-ada
  `TestReplicaCancelBundle57`/`TestReplicaCancelSQLite57` di sandbox CPU terbatas,
  terdokumentasi sejak v84; paket lain lulus), build panel+wgdash AMD64/ARM64, biner
  Home Labs v100, install100 upgrade v99→v100 + rollback v99.
- Fisik/Android/UPS/Cloudflare/Tailscale tidak diklaim.
