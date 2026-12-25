# Home Labs v81 · Bukti uji

Dua jalur paralel tak tumpang tindih di salinan terisolasi, digabung berurutan, dites gabungan.

## Jalur A · Escape pencarian modul
- Escape pada pencarian berisi di Aplikasi/Container/Database/SQLite/Backup/Jadwal kini membersihkan query tanpa menutup halaman; Escape kosong tetap kembali, IME diabaikan, Cari isi tabel SQLite memuat ulang tanpa filter. panel81.py Chromium PANEL81 OK, regresi PANEL80+PANEL67 OK.

## Jalur B · mountpoint drive
- lsblk MOUNTPOINTS: bind mount ganda tampil semua, [SWAP] diabaikan, path duplikat didedupe, fallback MOUNTPOINT lsblk lama (TestDriveMountpoints81, gagal sebelum fix).

## Bukti gabungan
- Frontend, go vet root+native, suite Go penuh, build panel+wgdash AMD64/ARM64, install81 upgrade v80→v81 + rollback v80, panel81 e2e.

## Sisa jujur
- Qucloud resmi+.qcmig nyata, Paperless vendor Docker sungguhan, fallback lsblk lama dan bind/swap Armbian fisik, Android/ARM64/UPS fisik, Cloudflare, Tailscale belum terbukti.
