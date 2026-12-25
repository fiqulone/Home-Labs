# Uji v99 · Bukti eksternal lanjutan dari VM

## Restore Paperless pindah folder lewat panel (#09)

- Bug nyata: sesudah HOME dipindah (`mv home-lama home-baru`) dan container dibuat ulang di bind
  baru (ID baru), `restore-plan` panel membalas 409 permanen. Akar: resume plan menyimpan path
  absolut + ID container lama, dan fingerprint `bundle.Stack` mengikat ID lama.
- Perbaikan: `movedStack()` merekonsiliasi identitas hanya bila compose saat ini (manifest sama,
  instalasi owned) menurunkan bind persis di bawah `appDir/data` saat ini, engine menunjukkan
  tepat layanan plan berlabel project/service benar, bind inspect cocok, inode/mount benar, dan
  jalur restore semua exited + intent berhenti; bind menyimpang tidak menulis apa pun.
  `bundleCompose()` menerima arsip pra-pindah hanya bila hash zip = `bundle.Hash` dan
  compose.yaml di dalam zip berdigest persis manifest saat ini; compose/rahasia berbeda ditolak.
  Resume boot merekonsiliasi plan basi dengan aturan sama.
- Tes gagal-dulu: `TestRestoreMovedFolder99` 409 sebelum fix, lulus sesudahnya;
  `TestRestoreMovedFolderBindMismatch99` dan `TestRestoreMovedFolderComposeMismatch99` tetap 409.
- Bukti stack nyata `TestPaperlessMovedReal99` lulus 352,72 dtk: Paperless 3.6.2 + PostgreSQL
  16.16 + Redis 7.4.12 rootfs pin v98, container crun host-net (API engine Docker untuk panel
  dipalsukan setia label/ID/mount/exited; Compose bridge/DNS tidak diklaim). Unggah teks + PNG
  OCR, status DB/Redis/Celery/index OK, backup lewat panel (zip 8.715.849 byte), penanda,
  HOME dipindah, stack dibuat ulang, restore-plan+restore lewat panel, jalan lagi: login admin
  lama, indeks+pencarian dua dokumen, unduhan asli persis byte, Redis persisten, penanda hilang.
  Container/proses dibersihkan, terverifikasi mati.
- Sisa: container sesudah pindah masih dibuat ulang dari luar panel (panel belum punya aksi
  recreate), tombol start/stop per container sebelum rekonsiliasi belum menangani ID baru,
  pindah salin lintas filesystem (inode berubah) belum didukung.

## Pasang/lepas resep representatif (#07)

- `TestRecipeLifecycle99/{vaultwarden,navidrome,nextcloud}` lulus: pola tunggal, multi-volume,
  multi-layanan DB+Redis; deploy validate→install ready, owned, resume/bind per layanan benar,
  `docker compose config -q` nyata lulus untuk compose hasil panel, data ditulis, removal-plan
  tidak terblokir, DELETE 204, residu nol, data ikut terhapus. Engine/CLI Docker untuk up/down
  dipalsukan (image tidak di cache); container nyata ketiganya tidak diklaim.
- Sisa: pasang/lepas 25 resep per kasus VM bersih Compose sungguhan.

## Compose/DNS/port/healthcheck/limit/restart emulasi (#05, #12, #14)

Rincian dan skrip berulang: [UJI-v99-jalur-b.md](UJI-v99-jalur-b.md), `tests/emu99/`.

- Bridge mustahil persis: `Unknown device type`, modul bridge/dummy/macvlan absen; DNAT nft
  `Operation not permitted`, nat legacy absen; runc 1.3.4 nyata selalu gagal
  `join container mntns: setns: operation not permitted`; limit cgroup mustahil
  (`cgroup.controllers` kosong, tanpa cpu.max/memory.max).
- Topologi setara nyata lulus 16 PASS: 3 netns layanan veth+proxy ARP+forward, DNS service TCP
  127.30.0.1:53 (nama benar, NXDOMAIN, AAAA NODATA, antar-layanan lewat nama; UDP ditolak
  seccomp), fallback /etc/hosts bind-mount, port publish proxy setara docker-proxy,
  healthcheck 200→503→200, exec di dalam namespace, restart sesudah kill -9 dan niat stop
  manual tersimpan. RLIMIT_AS/CPU terbukti menegakkan batas proses.
- Sisa: Compose bridge/DNS UDP/DNAT/exec/healthcheck/limit cgroup/restart policy Docker
  sungguhan di mesin setns diizinkan.

## NFS/SMB emulasi (#17)

- SMB2 userspace impacket 9 PASS dan NFSv3 userspace RPC/XDR 9 PASS: password/uid salah
  ditolak, putus tengah transfer 8 MiB/4 MiB, kredensial diganti (lama ditolak, auth ulang baru
  lulus), versi baik utuh hash sama, parsial tidak terpublikasi, republish lulus.
- Jalur panel `TestNASMountDetachMidCopy99` (lepas bind mount tengah publishCopy 28 MiB
  ditolak, bawah tidak dikotori, versi baik utuh, pasang ulang lulus) dan
  `TestNASReadOnlyReauth99` lulus.
- Sisa: mount kernel NFS/SMB dan auth ulang mount nyata (smbd/ganesha/unfs3 tidak terpasang).

## Boot/UUID (#13)

- Bug nyata: stamp identitas volume memuat path device (`/dev/sda1`); disk sama enumerasi
  berubah sesudah reboot ditolak walau UUID/marker/inode sama. Fix: sumber /dev dinormalkan ke
  `uuid:<uuid>` via /dev/disk/by-uuid, stamp lama diterima sekali lalu dimigrasi, UUID berbeda
  tetap ditolak, berlaku HOME dan volume backup. `TestStampSourceUUID99`,
  `TestRegisteredDeviceRename99`, `TestVolumeStampDeviceRename99` gagal sebelum, lulus sesudah.
  Batas: klon UUID+marker sama tak bisa dibedakan; by-uuid hilang menolak stamp uuid lama aman.
- systemd user manager manual nyata: enabled mulai sesudah restart manager, disabled tetap
  mati, Restart=on-failure sesudah SIGKILL, After=media menunggu; panel After=docker terbukti
  hanya urutan start sehingga recoverBoot retry yang menanggung; niat stop manual wajib di panel.
- ext4 image UUID berubah via tune2fs terbaca blkid, isi utuh debugfs; loop mount mustahil.
- Sisa: boot systemd sistem, docker notify, media/UUID disk fisik pasang ulang.

## Regresi v99

- Frontend Vue/TypeScript/Vite, go vet root+native, suite Go penuh (skip timeout pra-ada
  `TestReplicaCancelBundle57`), build panel+wgdash AMD64/ARM64, biner Home Labs v99,
  install99 upgrade v98→v99 + rollback v98 lulus.
- Fisik/Android/UPS/Cloudflare/Tailscale tidak diklaim.
