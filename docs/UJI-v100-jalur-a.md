# Uji v100 jalur A · Recreate sesudah HOME pindah dan 25 resep

## Recreate container dari panel sesudah HOME pindah lintas filesystem (#09, #05)

- Bug nyata: salinan HOME di filesystem lain mengubah inode folder instalasi dan
  folder data. `installed-<id>` dan resume plan masih memuat inode, path bind,
  dan ID container lama, sehingga container tampil hanya-baca dan
  start/stop/restart ID lama maupun ID baru hasil recreate eksternal ditolak
  sebelum rekonsiliasi v99 sempat berjalan.
- Perbaikan tanpa endpoint baru: daftar container menandai `recoverable` hanya
  bila manifest compose cocok dengan catatan instalasi, data di bawah
  `appDir/data` saat ini utuh dan se-mount dengan HOME, dan container adalah ID
  lama yang dikenal atau ID baru yang bind inspect-nya persis bind saat ini.
  UI Container menampilkan Mulai/Hentikan/Mulai ulang untuk container tersebut.
- Mulai/Mulai ulang pada bind lama atau layanan hilang menjalankan
  `docker compose config -q` lalu `up -d --force-recreate` dari folder instalasi
  saat ini, memverifikasi semua layanan berjalan dengan bind saat ini, lalu
  memperbarui ID, path, inode, dependensi, dan intent resume serta inode
  `installed-<id>`; layanan non-dependensi yang intent-nya mati dihentikan lagi.
  Hentikan pada container lama hanya merekonsiliasi identitas tanpa compose,
  dan Mulai berikutnya tetap recreate karena bind container masih lama.
  ID baru hasil recreate eksternal diadopsi tanpa compose pada start/stop.
  Bind asing, manifest berbeda, atau compose gagal tidak mengubah metadata.
  Boot dan restore-plan mengadopsi identitas ID baru/inode baru tanpa
  auto-recreate; recreate tetap aksi panel yang disengaja.
- Tes gagal-dulu: `TestRecreateMovedCrossFS100` dan
  `TestStartStopNewIDReconcile100` gagal sebelum perbaikan (container tidak
  `recoverable`), lulus sesudahnya. HOME disalin berkas-per-berkas sehingga
  inode berubah, HOME lama dihapus, stamp filesystem diikat ulang seperti
  sesudah migrasi, engine dan CLI Docker dipalsukan setia label/ID/mount/state.
  Rantai terbukti: recreate dari panel, stop ID baru semua layanan,
  restore-plan dan restore arsip pra-pindah, start ID baru tanpa recreate
  kedua. `TestStopOldThenStartRecreates100`,
  `TestRecreateMissingService100`,
  `TestRecreateComposeFailureKeepsIdentity100`, dan
  `TestMovedForeignBindRejected100` lulus; regresi paused/dependensi/socket
  v83/v69 dan restore pindah folder v99 lulus.
- Batas: container sungguhan dan Compose bridge/DNS tetap belum terbukti di
  sandbox (seccomp setns); bukti ini engine/CLI palsu setia. HOME baru harus
  sudah terdaftar/terikat ulang dan siap. Bila semua container proyek sudah
  hilang tidak ada baris container sebagai pemicu recreate dari UI. Boot tidak
  auto-recreate bind lama. Healthcheck aplikasi utama tidak ditunggu sesudah
  recreate; dependensi sehat tetap ditegakkan Compose saat `up`.

## Pasang/lepas 25 resep (#07)

- `TestRecipeLifecycleAll100` lulus 25/25 resep katalog: validate, install
  ready, owned, resume/bind dan inode per layanan, data ditulis per layanan,
  `docker compose config --format json` nyata memvalidasi image pin, bind,
  target, dan port ter-render termasuk port tetap, removal-plan tidak
  terblokir, DELETE 204, residu folder/metadata/container nol. Engine dan CLI
  Docker untuk pull/up/down dipalsukan setia label/ID/mount/state/health;
  probe konektor cloudflaretunnel/paperlessngx/tailscale dijawab listener
  HTTP lokal sesudah `up` palsu. Port tetap yang sedang dipakai proses lain
  membuat subtes terkait skip, bukan lulus.
- Batas: image tidak diunduh dan container nyata 25 resep tidak diklaim;
  fungsi utama, UID/GID di dalam container, persistensi lintas restart
  Docker, dan VM bersih per kasus Compose sungguhan tetap sisa. Dua native
  (Qucloud, Network Server) di luar tes ini.
