# Home Labs v67 · Bukti uji

## Perubahan

- Files: identitas mount memakai fsid statfs selain mnt_id/dev/ino; Open memakai openat2 RESOLVE_BENEATH|NO_SYMLINKS|NO_XDEV dan valid menolak symlink. USB diganti di path sama tidak lagi tertipu ID yang dipakai ulang.
- SQLite: baca read-only memakai immutable=1 hanya tanpa sidecar panas; preview dan daftar tabel melewati quick_check dan menolak database korup 422; preview tidak membuat sidecar.
- Terminal: PTY nonblocking dengan antrean input terbatas; banjir input tidak mengunci slot. Reconnect sesi sama mem-probe pong dan mengambil alih koneksi putus-diam; sesi dicabut tidak menghalangi reconnect.
- Keamanan: SSE, unduhan, pratinjau, dan terminal berhenti serentak saat sesi berakhir; canary token/input tidak masuk jurnal/log.
- Antarmuka: autofill tanpa event input disinkronkan sebelum validasi; fokus dan aria-invalid sesudah login/OTP salah; jam dashboard selaras batas menit; pencarian katalog mencakup kategori/state/image/id dan query ter-trim; Custom manual/multi/impor payload setara.
- Versi 67 satu sumber; installer mengenal upgrade v66 ke v67 dan rollback v66.

## Bukti

- TestFilesUSBSwapPreview67, TestFilesUSBSwapDownload67, TestFilesRenameSwap67 lulus tmpfs nyata; internal/files 11/11.
- Lima TestSQLite*67 lulus termasuk tmpfs read-only, WAL panas, korupsi.
- TestTerminalReconnectSameSession67, TestTerminalReconnectAfterRevoke67, TestTerminalInputFlood67, TestStreamTimeoutTogether67 lulus termasuk race subset.
- panel67.py PANEL67 OK di Chromium lokal sebelum integrasi akhir; frontend dibangun ulang sesudah integrasi.
- Frontend, suite Go penuh, go vet, build panel+wgdash AMD64/ARM64, install67.py lulus; biner melaporkan Home Labs v67.

## Sisa jujur

- Qucloud biner/installer resmi + .qcmig nyata dan Paperless vendor sehat belum terbukti.
- USB, Android, ARM64, UPS fisik, sertifikat LAN, WebAuthn fisik, Cloudflare, Tailscale tetap terbuka.
- Klon USB identik fsid+marker tidak bisa dibedakan; korupsi isi sel SQLite tanpa checksum tidak terdeteksi.
