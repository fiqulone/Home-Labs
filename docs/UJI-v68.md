# Home Labs v68 · Bukti uji

Dua jalur paralel tak tumpang tindih, digabung berurutan, dites gabungan penuh.

## Jalur 1 · Restore dan backup

- Batal/sesi habis kini menghentikan ekstraksi entri kecil, syncFolders, digest arsip, atribut stack, integrity_check dan VACUUM INTO.
- Restore aplikasi/import/preferensi/SQLite asinkron tidak lagi digest+verifikasi sinkron sebelum 202; arsip rusak menjadi job failed tanpa publikasi parsial.
- Seal menulis jurnal cancelable:false fase Menyelesaikan.
- Jadwal terputus reboot (Perlu pemeriksaan) diulang; Next rusak/0 pulih; sumber putus ulang sekali sesudah 1 jam; volume putus dikejar saat kembali; zona jadwal tetap WIB.
- 8 tes recovery68 lulus.

## Jalur 2 · Database bawaan dan API

- Nextcloud/Paperless: PostgreSQL superuser terpisah, peran app NOSUPERUSER pemilik database app saja, CONNECT PUBLIC dicabut, Redis requirepass rahasia sendiri; rahasia antar-stack berbeda.
- Gate dependensi container: start app sebelum database/Redis sehat dan stop dependensi saat app jalan ditolak 409 sebelum intent boot berubah.
- Preferensi tersimpan rusak dinormalkan saat baca; nama tampilan/username karakter kontrol ditolak.
- TestBundledStackSeparation68, TestBundledPostgresRights68 (PostgreSQL 16 nyata dua instance), TestContainerDependencyGate68, TestAPIEffectReread68 lulus; compose config lulus.

## Bukti gabungan

- Frontend, suite Go penuh, go vet, build panel+wgdash AMD64/ARM64, install68.py lulus; biner Home Labs v68.
- TestReplicaCancelBundle57 sempat gagal karena /tmp tmpfs penuh dan jurnal seal; sesudah dibersihkan dan fase seal Menyelesaikan, lulus tunggal dan dalam suite penuh.

## Sisa jujur

- Qucloud resmi+.qcmig nyata, Paperless/Nextcloud vendor Docker sungguhan belum terbukti.
- Fase commit restore tidak bisa dibatalkan; UI belum menampilkan pesan 409 gate dependensi; PATCH antar-tab last-write-wins.
- Android/ARM64/UPS fisik, Cloudflare, Tailscale tetap terbuka.
