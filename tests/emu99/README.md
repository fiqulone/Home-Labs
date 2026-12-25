# Emulasi eksternal jalur B v99

Skrip bukti yang bisa diulang di VM sandbox tanpa Docker Compose sungguhan,
tanpa `setns`, tanpa CAP_NET_ADMIN di namespace awal, dan tanpa /dev/loop.
Hasil persis dan batasnya dicatat di `docs/UJI-v99-jalur-b.md`.
Jalankan satu per satu; RAM terbatas. Semua skrip membersihkan prosesnya.

```bash
unshare -Urnm python3 tests/emu99/compose_emu.py
python3 tests/emu99/limits_emu.py
python3 tests/emu99/systemd_emu.py
python3 tests/emu99/nfs_emu.py
python3 -m pip install --target tests/emu99/pylibs impacket
python3 tests/emu99/smb_emu.py
```

`runc_emu.py` memerlukan rootfs berisi biner statis `srv` (server HTTP
`/health`, mode `alloc`) di `tests/emu99/rootfs/srv`, lalu:

```bash
unshare -Urnm python3 tests/emu99/runc_emu.py
```

Di sandbox ini runc selalu gagal `join container mntns: setns: operation not
permitted`; itu bukti batasnya, bukan kegagalan skrip. Baris FAIL pada
bridge, nsenter, iptables DNAT, dan cgroup adalah batas sandbox yang
tercatat, bukan target lulus. Artefak jalan (`.run-compose`, `nfs-export`,
`smb-share`, `systemd-emu`, `pylibs`, log) bukan bagian source.
