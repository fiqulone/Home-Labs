# Home Labs · Uji v60

Tanggal 23 Desember 2026, VM sandbox x86_64, Go 1.24.5, Node 24.

## v60 selesai

- Files mount bersarang (#26): daftar tanpa urutan kini memakai pemeriksaan mount-id yang sama dengan daftar terurut. Folder mountpoint di dalam `Files/` tidak lagi tampil lalu gagal dibuka 403; kedua jalur menyembunyikannya, membuka langsung tetap 403, dan entri yang hilang di tengah daftar tidak lagi menggagalkan seluruh daftar (revisi folder memberi 409). TestNestedMount60 lulus dengan tmpfs sungguhan di user namespace (`unshare -rm`).
- SQLite kosong (#20): `validDB` menolak berkas di bawah 100 byte dan header bukan `SQLite format 3`. Sebelumnya berkas 0-byte lolos `integrity_check` sehingga backup bisa tercatat berhasil berisi database kosong. TestSQLiteEmpty60: 0/99 byte dan header palsu ditolak, `copyDB` tidak menerbitkan salinan, database asli tetap valid.
- Deadline tulis privat (#27): semua respons terautentikasi kini memasang write deadline bergeser 60 detik per potongan tulis dan `privateWriter` punya `Unwrap()` untuk ResponseController. Klien unduhan yang berhenti membaca tidak lagi menahan goroutine+fd tanpa batas; unduhan lambat sah tetap jalan. TestPrivateWriteDeadline60: klien membaca 1 byte lalu diam, handler kembali dengan error sesudah deadline uji 300 ms.
- API e2e (#29): `tests/e2e/api41.py` tidak lagi mengunci versi 51; versi dibaca dari biner `-version`.
- Instalasi (#28): versi satu sumber 60, installer mengenal biner v59, upgrade v59 ke v60 dan rollback v59 terbukti (INSTALL60 OK).

## Bukti

- TestNestedMount60, TestSQLiteEmpty60, TestPrivateWriteDeadline60 lulus.
- Frontend Vue/TypeScript/Vite lulus, `go vet ./...` bersih, suite Go penuh lulus (internal/files, internal/httpapi 94,5 detik, internal/monitor).
- Build panel dan wgdash AMD64+ARM64 lulus; biner AMD64 melaporkan Home Labs v60.

## Batas jujur

- Qucloud biner+installer resmi dan paket `.qcmig` nyata belum dijalankan.
- Paperless/Docker sungguhan terhalang sandbox (setns EPERM seccomp); OCR/Redis vendor dan docker exec sungguhan belum terbukti.
- USB fisik dicabut/diganti saat transfer, korupsi filesystem SQLite, izin editor, Android/ARM64/UPS fisik, Cloudflare, Tailscale belum diuji.
