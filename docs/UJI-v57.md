# Home Labs · Uji v57

Tanggal 23 Desember 2026, VM sandbox x86_64, Go 1.24.5, Node 24.

## Keputusan v56 tetap diterapkan

- Immich dihapus permanen dari katalog/backend; Qucloud native pengganti dengan setup nama/email/kata sandi admin sebelum install, storage otomatis lokal SQLite, dan migrasi `.qcmig` VPS ke lokal terverifikasi (verify lalu restore, paket asal utuh, `/healthz` wajib).
- WireGuard kontainer dihapus; Network Server proyek pengguna berjalan native (wgdash), setup meminta kata sandi admin, bukan kontainer.
- Bukti dan batasnya di [UJI-v56.md](UJI-v56.md) dan [NATIVE.md](NATIVE.md). Biner+installer Qucloud resmi dan paket `.qcmig` uji nyata tetap belum dijalankan.

## v57 selesai

- Versi satu sumber 57: panel, installer, UI, dan `-version` selaras. Installer mengenal upgrade v56 ke v57 dan rollback v56, memverifikasi biner paket terhadap SHA256SUMS sebelum menyentuh instalasi, dan gagal jelas (bukan traceback) bila checksum hilang/salah. Hash v52–v55 belum dikenal sehingga upgrade langsung dari versi itu ditolak dengan pesan jelas.
- Lock PBKDF2 persisten dan eskalasi: counter direservasi+disimpan sebelum verifikasi, restart tidak mereset, paralel terserialisasi, berkas rusak fail-closed, kunci 1/5/15/60 menit. Berlaku login, 2FA, reauth passkey, dan ganti kata sandi.
- Terminal: heartbeat ping/pong, snapshot proses turunan, pembersihan TERM→KILL termasuk proses lepas cepat-exit dan perlindungan PID terpakai ulang.
- Engine hilang: daftar/detail/log/stats/terminal/start membalas 503 pesan jelas, UI menampilkan peringatan + data terakhir + coba lagi, bukan blank/error mentah.
- Batal replikasi: transfer replica kini fase cancelable, tanpa parsial/orphan terbit, versi lokal dan versi baik sebelumnya utuh, job melaporkan cancelled.
- Retensi replica bundle dan SQLite: replica lama dihapus sesuai batas, terakhir baik dan salinan manual dipertahankan, protected/berubah/tak terjangkau ditunda.
- Tes visual: overflow horizontal kini assert, bukan hanya dicetak.

## Lulus

- Tes baru: TestVersionConsistency57, TestPanelUpdateVersion57, TestPBKDF2Lock57, TestTerminalHeartbeat57, TestTerminalDescendants57, TestTerminalQuickExit57, TestEngineMissing57, TestEngineMidway57, TestEventsHeartbeat57, TestReplicaCancelBundle57, TestReplicaCancelSQLite57, TestReplicaRetentionBundle57, TestReplicaRetentionSQLite57, tests/e2e/install57.py.
- Suite Go penuh lulus, `go vet ./...` bersih, frontend Vue/TypeScript+Vite lulus, build panel+wgdash AMD64/ARM64 lulus, biner mencetak Home Labs v57.
- `cek-komentar.sh` gagal lingkungan VM ini: Pygments tidak punya lexer `vue` (bukan temuan komentar).

## Belum terbukti

- Qucloud asli + `.qcmig` nyata, Paperless vendor sehat, terminal container di dalam container, PTY Android fisik, navigasi Engine hilang e2e browser, visual e2e (Playwright tidak ada di VM), ARM64/Android/UPS fisik, Cloudflare, Tailscale.
