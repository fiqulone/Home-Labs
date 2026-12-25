# Home Labs v111 · install.sh satu perintah

25 Desember 2026. Pemilik meminta installer seperti video CasaOS, tetapi banner
nama Home Labs, bawahnya by bangfiqul, dan warna/nama/cara dibedakan supaya
tidak terlihat mengikuti.

## Yang dibuat

- `install.sh` di akar paket: banner ASCII biru HOME LABS, by bangfiqul,
  bahasa Indonesia, cek arsitektur/sistem/distribusi/memori/disk/alamat LAN
  dengan penanda [ OK ], langkah [ INFO ], kegagalan [ GAGAL ].
- Sumber biner: folder paket hasil ekstrak (`build/homelabs-linux-<arch>`),
  `HL_PACKAGE` zip/tar.gz lokal, atau `HL_DOWNLOAD_URL` zip/tar.gz/biner.
- Pasang ke `/opt/homelabs`, data `/var/lib/homelabs`, layanan systemd
  `homelabs.service`, perintah `homelabs-uninstall` di `/usr/local/bin`.
- Akhir tampil alamat IP panel dan perintah lepas.
- Panel: flag baru `-allow-lan-http` mengizinkan HTTP hanya di IP privat
  jaringan lokal (setup pertama dari LAN), Host loopback tetap diterima.
  Tanpa flag itu perilaku lama tidak berubah: HTTP hanya loopback, LAN wajib TLS.
- Port bawaan 8787, bisa diganti `HL_PORT`; alamat bisa dipaksa `HL_BIND`.
- Data lama dipertahankan saat pasang ulang; uninstall tidak menghapus data.

## Bukti

- VM: frontend build PASS, biner amd64+arm64 PASS, `homelabs -version`
  Home Labs v111.
- Installer terisolasi VM (prefix /tmp, tanpa systemd): banner dan semua
  langkah tampil, panel membalas 303, uninstall menghentikan panel.
- Oracle `laboratoriu` terisolasi (prefix /tmp, port 18787, bind IP privat
  10.0.0.176, tanpa systemd): installer exit 0, panel LAN 303, versi v111,
  uninstall bersih, qcloud.my.id 200 dan labs.fiqul.id 200 sesudahnya,
  disk tetap 8,8 GB kosong. Produksi tidak disentuh.
- Akar gagal pertama ditemukan dan diperbaiki: folder state tidak boleh
  dibuat installer sebelum `-init`; cek disk membaca folder leluhur yang ada.

## Sisa belum terbukti

- Jalur systemd sistem (`sudo ./install.sh` di mesin sendiri) belum dijalankan
  di Oracle supaya produksi tidak disentuh; unit ditulis installer dan
  dibuktikan bentuknya, enable/start menunggu mesin pemilik.
- Unduhan dari URL publik menunggu alamat rilis pemilik; jalur HL_DOWNLOAD_URL
  dan HL_PACKAGE tersedia.
- Bukti fisik/ARM64 dan akun eksternal tetap menunggu pemilik.
