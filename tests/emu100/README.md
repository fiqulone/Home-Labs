# Emulasi eksternal v100

Bukti QEMU TCG, rootless/live-restore, sertifikat LAN, dan WebAuthn dari VM
sandbox. Hasil persis dan batasnya di `docs/UJI-v100-jalur-b.md` dan
`docs/UJI-v100-jalur-c.md`. Semua skrip membersihkan prosesnya.

```bash
HL_CRUN=/path/crun HL_GO=/path/go python3 tests/emu100/live_restore_emu.py
HL_KERNEL=/path/vmlinuz HL_BUSYBOX=/path/busybox HL_PANEL=/path/panel \
  python3 tests/emu100/qemu_emu.py panel
HL_KERNEL=/path/vmlinuz HL_BUSYBOX=/path/busybox HL_PANEL=/path/panel \
  python3 tests/emu100/qemu_emu.py systemd
HL_KERNEL=/path/vmlinuz HL_BUSYBOX=/path/busybox \
  python3 tests/emu100/qemu_emu.py modules
python3 -m pip install --target tests/emu100/pylibs playwright==1.49.1 cryptography
python3 tests/emu100/https_passkey_emu.py
```

Panel guest dibangun statis dari source; `web/dist` harus ada saat build.
Kernel contoh Ubuntu 6.8.0-163-generic dan busybox-static dari paket distro.
Baris `BOUND` adalah batas sandbox yang tercatat, bukan target lulus.
Skrip HTTPS memerlukan biner panel di `build/homelabs-linux-amd64` (atau
`HL_BINARY`), Chromium Playwright 1148 (atau `CHROMIUM`), `curl`, dan
`certutil`. `pylibs` bukan bagian source.
