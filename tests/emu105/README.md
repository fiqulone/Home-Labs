# Uji emu105 · NFSv3 UDP, kunci NLM, Kerberos/GSS

Hasil uji dan keterbatasan ada di `docs/UJI-v107.md`.
Jalankan hanya pada mesin dengan
toolchain lengkap, di bawah flock QEMU yang sama dengan
emu101/emu102, dan catat hasil apa adanya.

## NFSv3 UDP klien dan kunci NLM dua mount

`nfs105_kernel_emu.py` adalah turunan harness
`tests/emu102/nfs3_kernel_emu.py` (rootfs, modul, panel yang
sama) dengan blok HL105 tambahan:

- UDP: membaca `CONFIG_NFS_DISABLE_UDP_SUPPORT` dari
  `/boot/config-$(uname -r)` dari paket kernel guest. Konfigurasi
  yang tidak ditemukan menggagalkan pemeriksaan. Bila kernel menonaktifkannya,
  mount UDP wajib ditolak dan dicatat sebagai batas kernel.
  Bila tidak, mount `vers=3,proto=udp,sec=sys` dilakukan dan
  berkas ditulis serta di-hash sebelum umount.
- NLM: export yang sama dimount dua kali di guest yang sama
  (`/mnt/v3` dan `/mnt/v3b`). Proses pertama memegang
  `flock -x`, contender non-blocking pada mount kedua wajib
  gagal, lalu wajib berhasil sesudah pemegang melepas.
  Ini membuktikan konflik kunci yang terlihat antar-mount
  pada satu guest/kernel, bukan dua mesin fisik.

Contoh jalan pada mesin lengkap:

```bash
CGO_ENABLED=0 go test -c -o "$HL_PANEL_TEST" ./internal/httpapi
python3 tests/emu105/nfs105_kernel_emu.py
python3 tests/emu105/krb5_kernel_emu.py
```

Tanpa deb cache atau `qemu-system-x86_64`, skrip mencetak
`SKIP debs/qemu/dpkg-deb` dan keluar 0, bukan PASS.

## KDC/GSS sungguhan

`krb5_guest.sh` adalah skenario sisi-guest mandiri untuk
rootfs yang sudah memuat `krb5kdc`, `kdb5_util`, `kadmin.local`,
`ktutil`, `kinit`, `rpc.gssd`, dan `rpc.svcgssd`: membuat
realm `HL105.LOCAL` dengan kata sandi acak dari
`/dev/urandom` guest, principal `nfs/` dan `host/` dengan
keytab, KDC lokal, `sec=krb5p`, kinit pengguna, mount,
tulis-baca, perbandingan SHA-256 sumber, mount dan export lokal,
lalu umount. `krb5_kernel_emu.py` menjalankan skrip ini di guest.
Direktori kata sandi sementara di guest memakai mode 0700.
