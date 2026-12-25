# Home Labs · Uji v59

Tanggal 23 Desember 2026, VM sandbox x86_64, Go 1.24.5, Node 24.

## v59 selesai

- Files paginasi (#26): halaman kedua kini punya token `previous` yang sah (terurut dan tanpa urutan) dan kembali persis ke halaman pertama; sebelumnya token hilang dan UI hanya kebetulan kembali lewat cursor kosong. Rename berkas saat paginasi ditolak 409 di kedua mode (TestFilesPagination59, 2.002 berkas).
- SQLite DSN (#20): DSN dibangun dengan URL ter-escape. Jalur berisi `?`, `#`, `%`, dan spasi kini bisa dibuat, dibaca hanya-baca, divalidasi, dan disalin tanpa membuat berkas liar dari DSN terpotong (TestSQLiteDSN59). Ini penting bila HOME/volume berada di folder berkarakter khusus.
- Aktivitas daya (#27): permintaan mulai ulang/matikan server dicatat ke riwayat aktivitas sebelum `systemctl` dijalankan, dan penolakan host dicatat sesudahnya; sebelumnya aksi daya tidak tercatat sama sekali (TestPowerActivity59).
- Instalasi (#28): versi satu sumber 59 (panel, installer, UI, `-version`). Peta versi dikenal installer diperbaiki memuat v57 dan v58; sebelumnya hash keduanya ada tetapi tidak terdaftar sehingga upgrade dari v57/v58 bisa ditolak sebagai biner tidak dikenal. Upgrade v58 ke v59 dan rollback v58 terbukti (tests/e2e/install57.py, INSTALL59 OK).

## Bukti

- Frontend Vue/TypeScript/Vite lulus, `go vet ./...` bersih, suite Go penuh lulus (internal/files, internal/httpapi 83,8 detik, internal/monitor).
- Build panel dan wgdash AMD64+ARM64 lulus; biner AMD64 melaporkan Home Labs v59.

## Batas jujur

- Qucloud biner+installer resmi dan paket `.qcmig` nyata belum dijalankan; checkout Qucloud lokal tidak memuat kode .qcmig, perlu source/installer rilis terbaru.
- Paperless/Docker sungguhan terhalang sandbox tanpa CAP_NET_ADMIN (setns EPERM seccomp); OCR/Redis vendor dan docker exec sungguhan belum terbukti.
- USB fisik, mount bersarang Files, korupsi filesystem SQLite, izin editor, Android/ARM64/UPS fisik, Cloudflare, Tailscale belum diuji.
