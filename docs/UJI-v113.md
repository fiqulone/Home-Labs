# Uji v113 · rilis v1.1.2

## Layar Rumah di katalog

- Aplikasi Docker baru `layarrumah` (Media) dengan logo asli paket
  (`icon.svg`). Tidak ada image registry: source frontend+backend tertanam
  di panel (`internal/httpapi/layarrumah/`, tanpa node_modules/dist/data),
  diekstrak ke `source/` di folder instalasi saat pemasangan, dan panel
  menjalankan `docker compose build` lokal (image `homelabs-layarrumah:local`)
  menggantikan pull. Berkas backend disimpan `.go.txt`/`go.mod.txt` agar tidak
  ikut modul panel; nama dipulihkan saat ekstraksi.
- Form setup: port pilihan, kata sandi keluarga, kata sandi admin (wajib
  berbeda, minimal 8 karakter), folder media relatif terhadap HOME (bawaan
  `Files`, harus ada, bukan folder privat/aplikasi, tanpa symlink, satu mount
  dengan HOME) dipasang hanya-baca ke `/media`. Data di `data/app` → `/data`.
  Env `APP_USER=keluarga`, `COOKIE_SECURE=false`; `HWACCEL=vaapi` +
  `/dev/dri` hanya bila render node ada. Kata sandi di compose.yaml izin 0600,
  tanda dolar di-escape untuk interpolasi Compose.
- Bind media absolut di luar `data/` diizinkan terbatas (khusus Layar Rumah,
  target `/media`, di dalam HOME) pada capture/resume/restore/recreate.
  Gagal sebelum launch: stage termasuk `source/` dapat dibuang aman untuk retry.

## Daya total

- Meter daya tidak lagi paket CPU saja. Urutan sumber: RAPL `psys` (total
  platform), lalu jumlah semua `package-*` + `dram` (core/uncore subset
  dikecualikan agar tidak dobel), AMD `Esocket`, sensor hwmon `power*_input`,
  terakhir baterai yang sedang discharge. API metrik membawa `powerW`,
  `powerSource`, `powerParts`.
- Tampilan: strip "Daya total" full-width di bawah vital CPU/RAM/Suhu di kartu
  Storage, nilai Watt besar, sumber, dan estimasi biaya harian. Tidak lagi
  sempit di bawah Suhu CPU.
- Ikon tema light dihapus dari TopBar; panel Night saja.
- Notifikasi: badge jumlah di lonceng, dropdown rapi berisi daftar terbaru
  (maksimal 8, aksi, nama, waktu relatif), keadaan kosong/gagal, footer sesi
  dengan tombol Keluar.

## Bukti

- Tes baru `TestLayarRumah113`, `TestPowerTotal113` (package+dram=12 W, core
  dikecualikan), `TestPowerPsys113` (psys 18 W menang), `TestPowerSensor113`.
- `go vet ./...` PASS, `go test ./...` penuh PASS, frontend build PASS,
  `tools/cek-komentar.sh` 433 berkas 0 komentar.
- Nyata di VM: frontend Layar Rumah `npm ci` + build PASS; backend Go build
  PASS; biner dijalankan dengan env panel: `GET /` 200, login keluarga 200,
  `/api/auth/me` 200, elevate admin 200, `/api/admin/files` 200.
- `docker compose config` atas compose.yaml hasil expand panel PASS
  (build context `./source`, media hanya-baca, healthcheck).
- Visual dashboard demo (desktop, dropdown notifikasi terbuka, mobile):
  strip Daya total, tanpa ikon light, badge + dropdown rapi.

## Batas jujur

- Build image + container Layar Rumah belum terbukti di VM sesi: daemon Docker
  jalan dan pull berhasil, tetapi eksekusi container ditolak sandbox VM
  (`setns: operation not permitted`), termasuk hello-world. Bukti pengganti di
  atas; pemasangan nyata pertama di server pemilik yang membuktikan build.
- Build image saat pemasangan memerlukan internet (npm, Go module, apt ffmpeg).
- Daya total seakurat sensor yang ada: tanpa psys, disk/PSU/kipas di luar
  package+DRAM tidak terukur; label sumber ditampilkan apa adanya.
- Versi rilis 1.1.2, build internal 113.
