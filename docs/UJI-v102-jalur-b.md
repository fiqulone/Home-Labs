# Uji v102 jalur B · NFSv3 + rpcbind di QEMU guest

Bukti emulasi sungguhan, bukan NAS fisik dan bukan jaringan LAN: satu
QEMU TCG guest (RAM 1024 MB, 2 vCPU, `-nic none`) menjalankan kernel
Ubuntu 6.8.0-163-generic dengan modul `sunrpc`, `grace`, `lockd`,
`nfs_acl`, `auth_rpcgss`, `netfs`, `nfs`, `nfsv3`, `nfsv4`, `nfsd`
dari `linux-modules-6.8.0-163-generic` (di-`insmod` satu per satu,
`.ko.zst` dibuka di host). Server dan klien di guest yang sama lewat
loopback: `rpcbind -w`, `rpc.statd -L`, `rpc.mountd --foreground`,
`rpc.nfsd -u -t -N 4 -V 3 --host 127.0.0.1 --port 2049` (4 thread,
versi kernel terbaca `+3 -4 -4.0 -4.1 -4.2`), klien `mount -t nfs
vers=3` kernel. Skrip berulang: `tests/emu102/nfs3_kernel_emu.py`,
cara jalan di `tests/emu102/README.md`. Hasil akhir jalan penuh:
**41 PASS, 0 FAIL**, uptime guest 65,18 detik, wall QEMU 69,5 detik
di bawah `flock ~/workspace/.hl101-qemu.lock`, initrd 57.081.341 byte
dari 26 .deb cache. Panel yang diuji dibangun dari source salinan
ini; biner tes `internal/httpapi` ikut masuk guest. Proses guest
terverifikasi mati sesudah jalan.

## Akar rpcbind tidak hidup di v101

Diagnosis tiga tahap di guest yang sama, invokasi sama
(`rpcbind -w`, tunggu 2 detik, `rpcinfo -p 127.0.0.1`, `pidof`):

- Tahap A, rootfs persis v101 (user `rpc:x:101:65534` di
  `/etc/passwd`, tanpa user `_rpc`, tanpa `libnss_files.so.2`,
  `/run/rpcbind` milik 101:65534 mode 755, `/run` 1777): rpcbind
  tidak hidup, tidak ada proses, `rpcinfo` membalas
  `RPC: Remote system error - Connection refused`. Ini mereproduksi
  kegagalan v101 persis.
- Tahap B, hanya menambah
  `_rpc:x:101:65534:rpc:/run/rpcbind:/usr/sbin/nologin` ke
  `/etc/passwd`: rpcbind hidup (pid terbaca), `rpcinfo` membalas
  portmapper 100000 vers 2/3/4 tcp+udp port 111.
- Tahap C, menambah `libnss_files.so.2` ke
  `/usr/lib/x86_64-linux-gnu` dan `/lib/x86_64-linux-gnu`: tetap
  hidup sama.

Jadi akar tunggalnya adalah user `_rpc` yang absen: biner rpcbind
Ubuntu 1.2.6-7ubuntu2 menurunkan hak ke user `_rpc` (string `_rpc`,
`getpwnam`, `setuid` di biner), sedangkan rootfs v101 hanya menyediakan
user bernama `rpc`. `libnss_files` bukan syarat (tahap B hidup
tanpa itu), `/run/rpcbind` dan user `statd` bukan penyebab. Sesudah
rpcbind hidup, kepemilikan `/run/rpcbind` dinormalkan ke
`_rpc:root` 755 mengikuti skrip init paket rpcbind. Kegagalan ini
senyap karena pesan hanya ke syslog dan `/dev/log` tidak ada di
rootfs minimal.

Catatan terkait: `rpc.nfsd` tanpa `-u` hanya membuka socket TCP
(log `Created AF_INET TCP socket`, tidak ada registrasi nfs udp di
rpcinfo); `-u -t` eksplisit wajib untuk registrasi UDP.

## Yang terbukti

- Registrasi RPC lengkap di `rpcinfo -p 127.0.0.1`: portmapper
  100000 v2/3/4 tcp+udp 111, status 100024 v1 tcp+udp (statd),
  mountd 100005 v1/2/3 tcp+udp, nfs 100003 v3 tcp+udp 2049,
  nfs_acl 100227 v3 tcp+udp 2049, nlockmgr 100021 v1/3/4 tcp+udp.
  `showmount -e 127.0.0.1` menampilkan kelima export.
- Mount nyata terbaca di `/proc/mounts`: `127.0.0.1:/srv/v3 /mnt/v3
  nfs rw,relatime,vers=3,rsize=131072,wsize=131072,namlen=255,hard,
  proto=tcp,timeo=600,retrans=2,sec=sys,mountaddr=127.0.0.1,
  mountvers=3,mountproto=tcp,local_lock=none,addr=127.0.0.1`.
  Baca versi baik 4 MiB dan tulis 32 MiB, hash SHA-256 sama persis
  sesudah `sync`.
- UDP: server terdaftar nfs v3 udp 2049 di rpcinfo, tetapi mount
  klien `vers=3,proto=udp` ditolak `mount.nfs: an incorrect mount
  option was specified` karena kernel guest dibangun dengan
  `CONFIG_NFS_DISABLE_UDP_SUPPORT=y` (terbaca di
  `config-6.8.0-163-generic` paket linux-image). `mountproto=udp`
  dengan data TCP juga diabaikan mount.nfs dan terbaca
  `mountproto=tcp` di `/proc/mounts` pada jalan antara. Jadi NFSv3
  UDP klien tidak bisa dibuktikan dengan kernel Ubuntu ini; itu
  batas kernel, bukan panel dan bukan server.
- Panel di mount NFSv3 nyata: `-register-home`, lalu
  `-register-nas nfs3nas=/mnt/v3` diterima (`NAS terdaftar`),
  direktori lokal ditolak. `TestNASRealMount102` di guest:
  `medium()` mengenali NFS dari magic statfs, `publishCopy` pertama,
  adopsi tujuan yang sudah ada, dan publish kedua utuh hash sama,
  tanpa residu `.part-*`. Jadi jalur publikasi backup panel
  (`renameat2(RENAME_NOREPLACE)` dan fallback-nya) bekerja di NFSv3.
- Hanya baca: export `ro` di tmpfs terpisah menolak tulis
  `Read-only file system`, versi baik utuh.
- Pembatasan klien per-export: export `/srv/v3deny` hanya untuk
  `192.0.2.10` menolak mount dari 127.0.0.1 dengan
  `mount.nfs: access denied by server while mounting
  127.0.0.1:/srv/v3deny` sementara rpcbind tetap membalas. Ini
  menutup sisa v101 untuk topologi NFSv3; di pseudo-root NFSv4 v101
  pembatasan itu tidak terbukti menolak.
- Autentikasi/host: export `root_squash,anonuid=65534,anongid=65534`
  menerima tulis root klien tetapi berkas di server dimiliki uid
  65534; mount `sec=krb5` tanpa GSS ditolak `access denied by
  server`, mount `sec=sys` jalan (mount utama).
- Penuh: export di tmpfs 6 MiB, tulis 32 MiB gagal
  `No space left on device`, versi baik 4 MiB utuh.
- Putus tengah salin hard mount: `rpc.nfsd 0` di tengah salin
  bersegmen 32 MiB membuat salin menunggu (tidak gagal, tidak
  selesai); `rpc.nfsd -u -t -N 4 -V 3` dihidupkan lagi, salin
  selesai dan republish utuh hash sama, versi baik utuh.
- Mount lepas tengah salin panel: `TestNASRealDetach102` di guest
  melepas mount NFSv3 kedua (`MNT_DETACH`) di tengah `publishCopy`
  ±72 MiB; publikasi ditolak, folder bawah mount tidak dikotori,
  `result.db` tidak terpublikasi, versi baik utuh hash sama.
- `umount` bersih, mount ulang, hash versi baik dan hasil republish
  tetap sama.
- rpcbind mati: sesudah mountd dan rpcbind dimatikan, mount NFSv3
  baru gagal (`mount.nfs: rpc.statd is not running but is required
  for remote locking`, rc 32); sesudah rpcbind + mountd +
  `exportfs -ra` + nfsd dihidupkan lagi, mount baru dan baca hash
  versi baik berhasil.

## Temuan selama pengerjaan

- Tidak ada bug panel yang terbukti; tidak ada perubahan kode panel.
  Kode baru hanya tes gated-env `internal/httpapi/nas102_test.go`
  (skip di host tanpa `HL102_NAS_NFS3`/`HL102_DETACH_DIR`, terbukti
  SKIP di host) dan skrip emulasi `tests/emu102/`.
- Jalan antara yang gagal dan akar perbaikannya: rpcbind tahap B
  sempat dinilai gagal karena invokasi `-f` berbeda dari tahap C;
  invokasi disamakan (`-w` + tunggu + rpcinfo + pidof) dan tahap B
  terbukti hidup. `rpc.nfsd` tanpa `-u` tidak mendaftarkan UDP.
  Tes detach sempat gagal di penulisan sumber 108 MiB karena RAM
  guest 768 MB habis oleh rootfs RAM; sumber diperkecil ke ±72 MiB
  dan RAM guest 1024 MB.

## Sisa persis

NFSv3 UDP klien (perlu kernel tanpa
`CONFIG_NFS_DISABLE_UDP_SUPPORT`), NFS `sec=krb5` dengan KDC/GSS
sungguhan (`rpc.gssd`/`rpc.svcgssd` + KDC), penguncian NLM lintas
klien (nlockmgr terdaftar dan statd hidup, tetapi konflik kunci dua
klien belum dibuktikan), putus jaringan LAN/NIC dan NAS fisik,
server dan klien di mesin berbeda, serta pemadaman guest di tengah
salin. Semua di luar bukti guest loopback ini.
