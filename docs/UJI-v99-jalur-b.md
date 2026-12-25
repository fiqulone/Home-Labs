# Uji v99 jalur B · Compose, NAS, boot, UUID (emulasi VM)

Bukti emulasi dari VM sandbox, bukan Docker Compose sungguhan dan bukan
perangkat fisik. Batas sandbox yang terbukti persis: seccomp memblokir
`setns` (nsenter dan runc gagal `operation not permitted`), tanpa
CAP_NET_ADMIN/CAP_NET_RAW di namespace awal, tanpa /dev/loop, modul kernel
bridge/dummy/macvlan/ipvlan/vxlan/bond/vlan/wireguard tidak ada
(`Unknown device type`), nftables tidak bisa diinisialisasi
(`Failed to initialize nft: Operation not permitted`), tabel nat
iptables-legacy tidak ada, UDP `sendto` ditolak seccomp bahkan ke loopback,
connect ke IP non-loopback ditolak `EPERM` bahkan di netns sendiri, dan
cgroup v2 tanpa controller terdelegasi (`cgroup.controllers` kosong,
tidak ada `cpu.max`/`memory.max`, mount cgroup2 di user namespace ditolak).
Skrip yang bisa diulang ada di `tests/emu99/`.

## Compose bridge/DNS/port/healthcheck/limit/restart (#05, #12, #14)

- Bridge sungguhan mustahil (modul absen). Topologi setara dibangun nyata:
  user+net+mount namespace host, tiga netns layanan (app/database/redis)
  dihubungkan veth yang dipindah dengan netlink, proxy ARP + ip_forward di
  host, alamat 127.30.0.0/24 + `route_localnet` karena connect
  non-loopback ditolak sandbox. 16 PASS di `compose_emu.py`.
- DNS nama service: resolver tertanam tiruan setia di 127.30.0.1:53
  (TCP, karena UDP ditolak sandbox; Docker asli UDP+TCP 127.0.0.11).
  `database`→127.30.0.3, `redis`→127.30.0.4, nama tak dikenal NXDOMAIN,
  AAAA dijawab NODATA agar getaddrinfo lolos, app→database dan
  database→redis lewat nama lulus. Cadangan `/etc/hosts` hasil panel
  (bind mount per layanan, resolv.conf kosong) juga lulus.
- Port publish: DNAT mustahil (nft/legacy di atas). Proxy userspace
  setara docker-proxy 127.0.0.1:18081→app:8000 lulus, sesuai pola panel
  yang hanya publish ke 127.0.0.1.
- Healthcheck: probe /health 200→503→200 teramati dari host; exec di
  dalam netns+mountns layanan lulus lewat agen yang sudah di dalam,
  sedangkan `nsenter` (setns) ditolak persis. `docker exec` sungguhan
  tetap belum terbukti.
- runc 1.3.4 nyata (rootless di user ns maupun init ns, host-net maupun
  netns baru) selalu gagal membuat container:
  `join container mntns: setns: operation not permitted` dari thread
  mount-remapping. Containerd di atas runc yang sama tidak diulang.
- Limit cgroup mustahil (controller absen; unit systemd MemoryMax/CPUQuota
  terbaca sebagai properti tetapi berkas `memory.max`/`cpu.max` tidak ada
  di cgroup unit, jadi tidak ditegakkan). Bukti limit proses nyata:
  RLIMIT_AS 128 MiB menghentikan alokasi sesudah 108 MiB, RLIMIT_CPU 1
  detik membunuh busy-loop. Pemetaan panel `cpus`/`mem_limit` dan
  verifikasi NanoCPUs/Memory tetap hanya terbukti di tes engine palsu lama.
- Restart-persistence: layanan enabled yang dibunuh -9 dimulai ulang dan
  sehat; niat stop manual tersimpan di berkas intent dan layanan tetap
  mati. Ini meniru kontrak panel (container `restart: "no"`, resume plan
  Enabled), bukan restart policy Docker.

## NFS/SMB emulasi (#17)

- smbd/ganesha/unfs3 tidak terpasang. SMB nyata userspace memakai server
  impacket (SMB2, NTLM) di loopback: kata sandi salah ditolak, auth benar
  lulus, publikasi temp+rename versi baik lulus, server dibunuh di tengah
  putFile 8 MiB (BrokenPipe), kredensial diganti: kata sandi lama ditolak,
  auth ulang kata sandi baru lulus, versi baik utuh hash sama, parsial
  `.part` tidak terpublikasi, publikasi ulang sesudah auth ulang lulus.
  9 PASS di `smb_emu.py`.
- NFS nyata userspace memakai server NFSv3 subset (ONC RPC/XDR, AUTH_SYS)
  di loopback: uid di luar export ditolak NFS3ERR_ACCES, uid sah mount +
  publikasi temp+rename lulus, server dibunuh di tengah WRITE 4 MiB,
  uid dicabut dari export ditolak, uid dipulihkan auth ulang lulus, versi
  baik utuh hash sama, parsial tidak terpublikasi, publikasi ulang lulus.
  9 PASS di `nfs_emu.py`. Mount kernel NFS/SMB tetap belum terbukti
  (tidak ada mount.nfs/cifs dan FUSE).
- Jalur panel nyata: `TestNASMountDetachMidCopy99` melepas bind mount di
  tengah `publishCopyJob` 28 MiB: publikasi ditolak, folder bawah tidak
  dikotori, versi baik utuh, parsial tidak terpublikasi, pasang ulang lalu
  salin ulang lulus; residu `.part-*` tertinggal di backing dan disapu
  reconcile target yang sudah ada. `TestNASReadOnlyReauth99`: remount
  read-only menolak publikasi tanpa mengubah versi baik, remount rw
  salin ulang lulus.

## Boot dan UUID (#13)

- systemd user manager manual nyata (`systemd_emu.py`): unit enabled
  mulai sesudah restart manager (emulasi reboot), unit disabled tetap
  mati, `Restart=on-failure` menghidupkan lagi sesudah SIGKILL, dan
  layanan yang menunggu media (`After=media.service` oneshot) mulai
  sesudah media siap. Dua batas persis: panel dengan
  `After=network.target docker.service` mulai sebelum docker siap
  (sock belum ada) karena After hanya mengurutkan start dan di user
  manager `docker.service` sistem tidak ada; panel mengandalkan
  recoverBoot yang mencoba ulang. Stop manual unit enabled hilang sesudah
  restart manager (unit mulai lagi), jadi niat stop harus disimpan panel
  seperti resume plan, bukan systemd.
- ext4 image nyata: UUID awal terbaca blkid, `tune2fs -U` mengubah UUID,
  isi marker utuh lewat debugfs, loop mount mustahil (tidak ada
  /dev/loop, mknod ditolak).
- Bug nyata ditemukan dan diperbaiki: stamp identitas volume panel
  memuat path device mount (`/dev/sda1`), jadi disk yang sama dengan
  enumerasi berubah sesudah reboot ditolak walau UUID, marker, dan inode
  sama, dan UUID filesystem tidak pernah dipakai. Sekarang sumber
  `/dev/...` dinormalkan ke `uuid:<uuid>` lewat `/dev/disk/by-uuid`,
  stamp lama berpath device diterima sekali lalu dimigrasi ke identitas
  kini, dan UUID berbeda tetap ditolak. Bukti:
  `TestStampSourceUUID99`, `TestRegisteredDeviceRename99`,
  `TestVolumeStampDeviceRename99` (gagal sebelum perbaikan).
  Batas: klon disk dengan UUID dan marker sama tidak bisa dibedakan;
  by-uuid yang hilang membuat sumber kembali path device dan stamp
  `uuid:` lama ditolak aman sebagai perlu pemeriksaan.

## Sisa persis

Compose bridge/DNS UDP/port DNAT/exec/healthcheck/limit cgroup/
restart policy di Docker sungguhan, mount kernel NFS/SMB dan auth ulang
di mount nyata, urutan boot systemd sistem + docker.service notify +
media fisik, UUID pada disk fisik yang dipasang ulang, rootless dan
live-restore Docker nyata. Semua perlu mesin dengan setns diizinkan,
modul bridge/nat, controller cgroup terdelegasi, atau perangkat fisik.
