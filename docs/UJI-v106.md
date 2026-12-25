# Uji v106 · Build nyata pertama v103–v105, tiga regresi diperbaiki

Tanggal: 24 Desember 2026. Mesin sesi ini memiliki Go 1.24.7
(`/usr/local/go/bin/go`), Node v26.15.1, Docker 29.10.2, dan
Pygments 2.17.2. Biner `qemu-system-*` tidak ada di PATH (hanya
completion shell), jadi bukti guest QEMU belum dihasilkan pada
checkpoint ini; jalurnya disiapkan sesudah checkpoint.

SHA-256 zip sumber v105 terverifikasi cocok dengan perintah
sesi: `159eb8374ffe11b153b7c96eb20e361327a9d0f70342098bf15bf3bed724d24d`.
`sha256sum -c SHA256SUMS` pada sumber v105: seluruh berkas
sumber OK; hanya dua baris `build/homelabs-linux-*` yang memang
tidak disertakan pada paket sumber ringan.

## Yang terbukti nyata sesi ini

- Frontend: `npm ci --no-audit --no-fund` di `web/` (52 paket,
  unduhan dependensi proyek di folder kerja) lalu
  `npm run build` lulus (vue-tsc + vite, 68 modul).
- `go vet ./...` root dan `native/networkserver`: EXIT 0.
- `go test ./...` pertama: merah pada tepat tiga tes
  (`TestRecipeLifecycleAll100/mysql`, `TestDataGrants103`,
  `TestEngineError61c`) di `internal/httpapi` (116 dtk).
  Sesudah tiga perbaikan akar di bawah, `go test ./...`
  penuh EXIT 0 (`internal/httpapi` 100,59 dtk, nol FAIL).
- Audit baseline v105 sebelum perubahan: `audit_resep.py`
  15 PASS, `audit104.py` 12 PASS, `audit_akhir.py` semua PASS.
- Build v105 dari sumber murni hasil ekstrak (sebelum fix):
  amd64 `66f2c285bc5cdc0879e5779fda78eb874c45d45721592fbe4a339e926604412d`,
  arm64 `e11a83fc74c8b96112f75d34529e32550a9102d0fcb09c1168b78e92faf60cab`.
  Build ulang amd64 menghasilkan hash persis sama (reproduktibel
  pada toolchain ini). Kedua hash ini **tidak sama** dengan dua
  baris `build/` di `SHA256SUMS` v105
  (`730d1308…`/`9a367bcb…`), yang ternyata sama persis dengan
  hash resmi v102 di `tools/install.py`: baris build v103–v105
  adalah salinan stale v102 karena biner v103–v105 belum pernah
  dibangun. Karena itu hash build nyata di atas dipakai sebagai
  v105 dikenal installer; salinan stale tidak dipakai.
- Hash v103/v104 tidak dapat direproduksi: snapshot sumber
  per-versi itu tidak tersedia (hanya kumulatif v105), jadi
  v103/v104 **tidak** dimasukkan ke `KNOWN_VERSIONS` installer
  dan upgrade dari v103/v104 tetap ditolak aman sampai hash
  resmi paketnya tercatat dari arsip lengkap.
- Versi satu sumber 106: `panelVersion`, `PANEL_VERSION`
  installer, label UI, dan tes konsistensi selaras.
  `KNOWN_VERSIONS` dan peta `versions` installer kini memuat
  v105 dengan hash build nyata di atas (pola v102 yang sama).
- `python3 tests/e2e/install106.py`: `INSTALL106 OK` — simulasi
  installer upgrade v105→v106 + rollback v105 + unit opt-in
  `HL_POWER`/`HL_HOSTNAME` lulus pada salinan temp.
- Biner v106 hasil build sesudah fix (panel + `wgdash`,
  amd64/arm64, `-trimpath -ldflags=-s -w`):
  panel amd64 `2b692bdbd91a21ace440c0315e5ffd2836bf4b8e6339f2972ca1e60ce8e725d8`,
  panel arm64 `626a14cdd10cf93b455e9d1371c71d762a0ca79b58a2bd18c57ee3a106d80fd9`,
  wgdash amd64 `7181412e26c3025ed83aa4f6b822cc8bc80209ca9824d5f0b68679d951d1eb1b`,
  wgdash arm64 `ec40b17d99184c4662234203f4bd04c5fdfc9db188a987c99ea262ec3877c7b3`
  (wgdash tak berubah dari build v105, sesuai tak ada perubahan
  kode native). Dua baris `build/homelabs-linux-*` pada
  `SHA256SUMS` paket v106 memuat hash panel v106 ini; berkas
  binernya sendiri tidak ikut zip sumber ringan.
- `bash tools/cek-progress.sh` baseline: sesuai snapshot.
  `bash tools/cek-komentar.sh`: **tidak dapat berjalan** —
  Pygments 2.17.2 sistem tidak memiliki lexer `vue`
  (`no lexer for alias 'vue' found`), dan pemasangan paket
  sistem dilarang. Pemeriksaan komentar resmi belum lulus.

## Perbaikan akar dari `go test` merah

- MySQL: healthcheck v103 `-p"$MYSQL_ROOT_PASSWORD"`
  diinterpolasi Compose di host menjadi kosong (peringatan
  compose + `-p""`), dan `TestRecipeLifecycleAll100/mysql`
  gagal membaca render JSON. Kini ditulis
  `-p"$$MYSQL_ROOT_PASSWORD"` agar Compose meneruskan literal
  `$MYSQL_ROOT_PASSWORD` untuk dikembangkan shell di dalam
  container. `audit_resep.py` diselaraskan ke bentuk `$$`.
- `grantDataUID`: pemeriksaan `mode&077` menolak grant kedua
  karena ACL pertama mengubah mode dir menjadi 0770 (mask).
  Retry produksi pun akan gagal. Kini bila ACL yang ada sudah
  persis berisi grant yang diminta (user-obj rwx, named-user
  rwx, group-obj 0, mask rwx, other 0, dibaca lewat
  `Fgetxattr`), grant dinyatakan lulus secara idempoten;
  pemeriksaan mode privat tetap berlaku untuk grant pertama.
- `socket()`: fallback XDG v104 mengembalikan path socket
  walau berkasnya tidak ada, sehingga engine mencoba dial
  dan membocorkan error mentah (bukan 503 “Docker belum
  diaktifkan”). Kini kandidat XDG hanya dipakai bila
  `stat` membuktikan socket nyata; tanpa itu tetap kosong.
  `TestSocketXDG104` diselaraskan memakai socket unix nyata
  pada `TempDir` dan kasus XDG tanpa socket harus kosong.

## Belum terbukti dan alasannya

- NFSv3 UDP/NLM dan realm KRB5 guest (`tests/emu105/`):
  biner `qemu-system-x86_64` absen di PATH mesin ini; harness
  akan dijalankan dengan QEMU hasil unduhan deb yang
  diekstrak di folder kerja (bukan install host) pada
  putaran berikutnya. Belum ada klaim PASS guest.
- Resep vendor lewat panel guest 25/25, live-restore
  rootless + `systemctl --user` + statistik cgroup driver
  systemd: menunggu QEMU guest yang sama; belum dibuktikan.
- `cek-komentar.sh` resmi: lexer `vue` absen pada Pygments
  2.17.2 (di atas).
- ARM64 fisik: biner arm64 dibangun dan di-hash, tetapi tidak
  dijalankan pada perangkat/emulasi ARM64 di checkpoint ini.
- Fisik/Android/ARM64/UPS, boot/media/UUID fisik, LAN/NAS
  fisik, Cloudflare Tunnel, Tailscale, paket `.qcmig`
  produksi, pemantauan berhari-hari: tidak diklaim.
- Ruang disk host sempat 91% (40/45 GB) karena
  `/home/lab/.local/share/containers` 18 GB; atas izin
  pemilik sesi direktori itu dihapus (21 GB bebas).
  Direktori lain di luar folder kerja tidak diubah.

## Sisa persis sesudah v106

Jalankan emu105 (UDP capability + flock dua mount, KRB5
sec=krb5p di rootfs lengkap), vendor guest 25 resep via
panel sampai PASS penuh, rootless systemd-user PID 1, lalu
audit akhir seluruh TASKS dan paket rilis resmi.
