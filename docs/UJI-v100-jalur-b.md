# Uji v100 jalur B · QEMU, rootless, live-restore (emulasi VM)

Bukti dari VM sandbox tanpa `/dev/kvm`, seccomp memblokir `setns`, tanpa
CAP_NET_ADMIN/CAP_NET_RAW di namespace awal. Skrip berulang ada di
`tests/emu100/`. Ini bukan Docker Compose sungguhan dan bukan perangkat fisik.

## QEMU TCG guest kecil

Kernel Ubuntu 6.8.0-163-generic (paket `linux-image-6.8.0-163-generic`,
14,9 MB) + busybox-static 1.36.1, diunduh 15,9 MB dalam 89 detik
(179 kB/s). Panel statis dibangun dari source v99 dengan `web/dist`
placeholder 19 byte, jadi isi halaman bukan bukti frontend.

- `qemu_emu.py panel` lulus: guest boot uptime 4,60 detik, panel
  `-version` Home Labs v99, `-init`, HTTP 127.0.0.1:8787 membalas pada
  percobaan ke-2, poweroff bersih. Wall 8,8–11,8 detik, RAM guest 512 MB,
  initrd 16,5 MB.
- `qemu_emu.py systemd` lulus: systemd 255.4 sistem sebagai PID1
  (unit host disalin, wants host dibuang), `panel.service` started pada
  uptime guest 23,1 detik, probe HTTP lulus percobaan ke-2, poweroff lewat
  systemctl pada uptime 25,2 detik. Wall 28,7–29,1 detik, RAM guest
  768 MB, initrd 34,3 MB.
- Bug nyata ditemukan dari guest systemd: panel mati
  `neither $XDG_CONFIG_HOME nor $HOME are defined` walau `-state`
  eksplisit, termasuk `-version`, karena `os.UserConfigDir()` dipanggil
  sebelum flag dibaca dan unit sistem tidak selalu punya HOME.
  Perbaikan `stateDir()` di `cmd/homelabs/main.go`: state eksplisit tidak
  butuh HOME, state kosong tetap memakai UserConfigDir dan gagal jelas
  bila HOME absen. Tes gagal-dulu `TestStateDirExplicitWithoutHome100`
  (sebelum perbaikan biner membalas rc=1 untuk `-version` dan
  `-state ... -init` tanpa HOME; sesudahnya rc=0) dan guest systemd
  sesudah perbaikan lulus seperti di atas.
- Docker di guest belum masuk akal dibuktikan putaran ini: paket kernel
  di atas tidak membawa modul sama sekali. `qemu_emu.py modules` membuktikan
  persis di guest: bridge `Operation not supported`, veth
  `Operation not supported`, overlay `No such device`. Modul ada di
  `linux-modules-6.8.0-163-generic` 39,4 MB (belum termasuk
  modules-extra untuk sebagian driver), pada 179 kB/s sekitar 220 detik
  unduh saja, lalu rootfs dockerd/containerd/runc/iptables dan image
  harus masuk initrd/disk guest. TCG panel+systemd sendiri 29 detik wall.
  Sisa: guest dengan modul bridge/veth/overlay/nf_nat + Docker sungguhan
  (bridge, DNS, port, live-restore di dalam guest).

## Rootless dan live-restore

`live_restore_emu.py` lulus penuh (sekitar 9–12 detik) dan membersihkan
semua prosesnya.

- Rootless uid sungguhan mustahil persis: tidak ada user 1000, tidak ada
  `/etc/subuid`/`subgid`, tidak ada rootlesskit/slirp4netns, dan
  `setpriv --reuid=1000 unshare -Ur` gagal
  `write failed /proc/self/uid_map: Operation not permitted`.
  `dockerd --rootless` di user namespace root-mapped gagal
  `failed to create port driver client: $ROOTLESSKIT_STATE_DIR needs to be set`.
- Emulasi terdekat yang jalan: dockerd 29.1.3 di user+mount namespace
  root-mapped (`unshare -Urm`), socket gaya rootless
  `run/user/1000/docker.sock`, `--live-restore --bridge=none
  --iptables=false --storage-driver=vfs`, runtime crun 1.20 lewat wrapper
  (`--no-new-keyring`, buang cgroupsPath/resources/maskedPaths dan mount
  proc/sysfs/cgroup dari spec, saring capability ke bounding set sandbox).
  `docker info` membalas `live=true driver=vfs`. Epoch panel lewat
  SO_PEERCRED terbaca persis: peer comm `dockerd`, pid+starttime berubah
  sesudah restart dockerd (contoh 45310/451367 menjadi 45526/451702).
- Container lewat dockerd tetap mustahil persis, dua mode:
  `--network=none` gagal `failed to set into network namespace 29 while
  creating netlink socket: operation not permitted`, `--network=host`
  gagal `failed to create default sandbox: ... network namespace 24 ...
  operation not permitted`. Lapisan sebelumnya yang sudah dilewati wrapper
  dan tercatat: runc `join container mntns: setns`, crun keyring EPERM,
  sd-bus cgroup systemd, controller `io` cgroup absen, lo
  `ioctl(SIOCSIFFLAGS)` EPERM di namespace awal, proc mount EPERM di
  user namespace, capset EPERM untuk capability di luar bounding set.
- Live-restore setara shim terbukti nyata: container containerd 2.2.1 +
  crun host-net (snapshotter native, heartbeat bind-mount, HTTP health)
  tetap hidup dengan pid host, start timestamp, dan heartbeat yang sama
  selama dockerd mati, sesudah dockerd hidup lagi dengan epoch baru,
  selama containerd mati, dan sesudah containerd hidup lagi dan
  menyambung ulang ke shim yang sama (`tasks ls` RUNNING pid sama,
  heartbeat berlanjut). Ini mekanisme shim yang dipakai live-restore,
  tetapi containernya bukan dibuat dockerd dan bukan Compose.
- Sisa persis: rootless Docker uid non-root dengan rootlesskit, container
  dockerd/Compose sungguhan, dan live-restore dockerd atas container
  buatannya sendiri. Semua perlu mesin dengan `setns` diizinkan,
  uid_map non-root diizinkan, dan controller cgroup terdelegasi.
