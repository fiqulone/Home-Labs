# Home Labs v83 · Bukti uji

Dua jalur paralel tak tumpang tindih di salinan terisolasi, digabung berurutan, dites gabungan.

## Jalur A · container paused
- Container yang di-pause dari luar panel sebelumnya terkunci: start/stop/restart ditolak Docker 409 dan panel tidak punya unpause. Kontrol kini unpause dulu lalu aksi utama, balapan unpause pihak lain tidak menggagalkan, intent boot mengikuti hasil (TestPausedContainerControl83 start/stop/restart, gagal sebelum fix, fake Engine meniru Docker).

## Jalur B · pencarian katalog images[]
- Pencarian Aplikasi kini memeriksa `images[]` layanan katalog, bukan hanya `image` tunggal baris Container. Cari `postgres:16-alpine`, `redis:7`, `jellyfin/jellyfin`, dan multi-kata `berkas postgres` menemukan aplikasinya (panel83.py Chromium PANEL83 OK, gagal sebelum fix).

## Bukti gabungan
- Frontend, go vet root+native, suite Go penuh kecuali timeout lama TestReplicaCancelBundle57 di sandbox CPU terbatas, build panel+wgdash AMD64/ARM64, install83 upgrade v82→v83 + rollback v82, panel83 e2e, ekstrak ulang checksum+cek-progress.

## Sisa jujur
- Qucloud resmi+.qcmig nyata, Paperless vendor Docker sungguhan, Docker paused sungguhan, Android/ARM64/UPS fisik, Cloudflare, Tailscale belum terbukti.
