# Uji v101 jalur B · Mount kernel NFS/SMB di QEMU guest (#17, #13, #18)

Bukti emulasi sungguhan, bukan NAS fisik dan bukan jaringan LAN: satu
QEMU TCG guest (RAM 1536 MB, 2 vCPU, `-nic none`) menjalankan kernel
Ubuntu 6.8.0-163-generic dengan modul `sunrpc`, `grace`, `lockd`,
`nfs_acl`, `auth_rpcgss`, `netfs`, `nfs`, `nfsv3`, `nfsv4`, `nfsd`,
`cifs_md4`, `cifs_arc4`, `nls_ucs2_utils`, `ccm`, `cmac`, `md4`,
`libarc4`, `cifs` dari `linux-modules-6.8.0-163-generic` (di-`insmod`
satu per satu, `.ko.zst` dibuka di host). Server dan klien di guest
yang sama lewat loopback: `rpc.mountd` + `rpc.nfsd -N 3 -V 4
--host 127.0.0.1 --port 2049 --no-udp` (4 thread) dan `smbd` Samba
4.19.5; klien `mount -t nfs` (NFSv4.2) dan `mount -t cifs`
(SMB 3.1.1) kernel. Skrip berulang: `tests/emu101/nas_kernel_emu.py`,
cara jalan di `tests/emu101/README.md`. Hasil akhir jalan penuh:
**54 PASS, 0 FAIL**, uptime guest 287,95 detik, wall QEMU 290,6 detik
di bawah kontensi TCG jalur lain, initrd 72.819.629 byte dari 26 .deb.
Panel yang diuji dibangun dari source salinan ini; biner tes
`internal/httpapi` ikut masuk guest.

## Yang terbukti

- Mount nyata terbaca di `/proc/mounts`: `127.0.0.1:/ /mnt/nfs nfs4
  rw,vers=4.2,hard,proto=tcp,sec=sys` dan `//127.0.0.1/nas /mnt/smb
  cifs rw,vers=3.1.1,soft,username=nasuser,echo_interval=2`.
  Baca versi baik 4 MiB dan tulis 32 MiB di kedua mount, hash SHA-256
  sama persis sesudah `sync`.
- Panel di mount nyata: `-register-home`, lalu `-register-nas` untuk
  mount NFS dan SMB diterima (`NAS terdaftar`), direktori lokal
  ditolak. `TestNASRealMount101` di guest: `medium()` mengenali NFS
  dan SMB dari magic statfs, `publishCopy` pertama, adopsi tujuan
  yang sudah ada, dan publish kedua utuh hash sama di kedua mount,
  tanpa residu `.part-*`. Jadi jalur `renameat2(RENAME_NOREPLACE)`
  dan fallback-nya bekerja di NFSv4.2 maupun CIFS 3.1.1.
- Hanya baca: export NFS subdirektori `ro` (filesystem tmpfs
  terpisah di bawah pseudo-root) menolak tulis `Read-only file
  system`; share SMB `read only = yes` menolak `Permission denied`;
  versi baik utuh di keduanya.
- Penuh: export/share di tmpfs 6 MiB, tulis 32 MiB gagal
  `No space left on device` di NFS dan SMB, versi baik 4 MiB utuh.
- Autentikasi ulang SMB: password salah ditolak `mount error(13)`;
  sesudah password diganti `smbpasswd`, password lama ditolak dan
  password baru mount + baca hash utuh. Catatan persis: tanpa opsi
  `nosharesock`, mount kedua ke server/share/user yang sama memakai
  ulang sesi SMB yang sudah ada sehingga password lama sempat
  diterima; penolakan di atas dibuktikan dengan `nosharesock`.
- Autentikasi NFS: mount `sec=krb5` tanpa GSS ditolak, lalu
  `sec=sys` mount dan tulis hash utuh. Pembatasan klien per-export
  dan unexport tidak terbukti menolak mount baru di topologi
  pseudo-root satu guest ini (mount subdirektori dan mount sesudah
  `exportfs -u` tetap diterima), jadi tidak diklaim.
- Putus tengah salin SMB: `smbd` di-`kill -9` di tengah salin
  bersegmen 32 MiB dengan `conv=fsync` per MiB; salin gagal
  `Host is down`, hasil parsial tidak terpublikasi, versi baik utuh.
  Mount soft yang lama tidak menyambung sendiri sesudah `smbd`
  hidup lagi (`cp: can't stat ... Host is down`); sesudah
  `umount -l` + mount ulang dengan password baru, tulis dan
  republish 32 MiB utuh hash sama.
- Putus tengah salin NFS hard mount: `rpc.nfsd 0` di tengah salin
  bersegmen membuat salin menunggu (tidak gagal, tidak selesai);
  `rpc.nfsd` dihidupkan lagi, salin selesai dan republish utuh,
  versi baik utuh.
- Mount lepas tengah salin panel: `TestNASRealDetach101` di guest
  melepas mount (`MNT_DETACH`) di tengah `publishCopy` ±108 MiB pada
  mount NFS kedua dan mount SMB kedua; publikasi ditolak di
  keduanya, folder bawah mount tidak dikotori, `result.db` tidak
  terpublikasi, versi baik utuh hash sama.
- `umount` bersih kedua mount, mount ulang, hash versi baik dan
  hasil republish tetap sama.

## Temuan selama pengerjaan

- Tidak ada bug panel yang terbukti; tidak ada perubahan kode panel.
  Satu-satunya kode baru adalah tes gated-env
  `internal/httpapi/nas101_test.go` (skip di host tanpa
  `HL101_NAS_NFS`/`HL101_NAS_SMB`/`HL101_DETACH_DIR`) dan skrip
  emulasi. Dugaan awal publikasi diterima sesudah mount CIFS lepas
  ternyata balapan tes (salin 36 MiB selesai sebelum `umount`);
  tes diperbesar dan memeriksa salin belum selesai sebelum melepas.
- `rpcbind` tidak bisa start di rootfs minimal guest: foreground
  keluar rc=1 tanpa log, daemon tidak ada di `ps`, tidak ada
  listener port 111. Akibatnya `rpc.nfsd` dengan NFSv3 gagal persis:
  `svc: failed to register nfsdv3 RPC service (errno 111)` dan
  `writing fd to kernel failed: errno 111`. NFSv4.2 saja
  (`-N 3 -V 4 --host 127.0.0.1 --port 2049 --no-udp`) jalan tanpa
  rpcbind. Mount NFSv3 karena itu belum terbukti.
- Export subdirektori di filesystem yang sama dengan pseudo-root
  tidak menegakkan `ro`/pembatasan klien; keduanya baru berlaku
  sesudah subdirektori menjadi filesystem tmpfs terpisah (untuk
  `ro`). Ini perilaku server/export, bukan panel.

## Sisa persis

Mount NFSv3 (perlu rpcbind yang hidup + mountd terdaftar), NFS
`sec=krb5` dengan KDC/GSS sungguhan, pembatasan klien per-export
yang menolak mount baru, putus jaringan LAN/NIC dan NAS fisik,
server dan klien di mesin berbeda, serta pemadaman guest di tengah
salin. Semua di luar bukti guest loopback ini.
