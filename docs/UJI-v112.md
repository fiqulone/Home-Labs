# Uji v112 · rilis v1.1.1

## Masalah

Qucloud di katalog tampil "Segera" dan tidak bisa dipasang dari panel hasil
install.sh: paket rilis Home Labs hanya membawa biner panel, wgdash, dan
rumah-vpn. Biner + bundel web Qucloud tidak ikut, sehingga katalog menandai
Qucloud belum siap dan deploy ditolak "biner native belum tersedia".
Logo Qucloud dan VPN Manager juga belum ada di katalog.

## Perbaikan

- Katalog: Qucloud siap dipasang selama volume HOME aktif; badge "Segera"
  dihapus, tampil "＋ Pasang" seperti aplikasi lain.
- Deploy Qucloud tanpa biner lokal: panel mengunduh rilis resmi terbaru
  Qucloud dari GitHub (repo privat) memakai token GitHub yang diisi di form,
  memilih aset `qucloud-<versi>-linux-<arch>.tar.gz`, memverifikasi SHA-256
  dari aset `.sha256`, mengekstrak aman (tolak traversal, batas ukuran/jumlah
  berkas, hanya berkas reguler/folder) ke `native/qucloud-bundle` di state
  panel, lalu memasang seperti biasa. Bundel tersimpan dipakai ulang pada
  pemasangan berikutnya. Tanpa token dan tanpa biner, validasi menolak dengan
  pesan jelas mengisi token.
- Token yang sama tetap disimpan aman untuk auto update seperti sebelumnya.
- Logo Qucloud asli (tiga lingkaran, dari favicon resmi Qucloud) dan logo
  VPN Manager ditambahkan ke katalog.
- Versi rilis 1.1.1, build internal 112.

## Bukti

- Tes baru `TestFetchQucloudBundle112`: GitHub palsu, header Authorization
  Bearer, checksum diverifikasi, bundel terekstrak, biner executable,
  `nativeBinary` menemukan bundel, pemakaian ulang tanpa token.
- `TestExtractQucloudBundleRejectsTraversal112`: arsip `../` ditolak.
- `TestQucloudBundleMissing109` diperbarui: tanpa token 422 pesan token,
  dengan token validasi 200 dan rencana menyebut unduh otomatis.
- Bukti nyata di VM: deploy Qucloud lewat panel tanpa biner lokal, token
  GitHub pemilik, rilis Qucloud v0.3.16 terunduh, checksum cocok, terpasang,
  UI port pilihan 200 berisi Qucloud, `/healthz` 200, admin bootstrap lulus.
  Tes sementara bukti nyata dihapus sesudah PASS.
- Frontend build PASS, `go vet ./...` PASS.

## Batas

- Unduhan memerlukan jaringan ke GitHub dan token dengan akses repo Qucloud.
- Bukti fisik/ARM64 dan verdict pemilik di server sendiri menunggu pemilik.
