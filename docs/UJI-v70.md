# Home Labs v70 · Bukti uji

Dua jalur paralel tak tumpang tindih, digabung berurutan, dites gabungan penuh.

## Jalur A · Redis

- Balapan admin sesudah EXEC, sesudah berkas panel, sesudah CLIENT KILL, dan saat rekonsiliasi kini berakhir konsisten: Redis = aclfile, berkas panel lama utuh, operasi panel ditolak 409 jelas, delta admin utuh; admin mencabut deltanya lalu percobaan ulang berhasil tanpa rekonsiliasi manual.
- Kata sandi admin sesudah EXEC dipertahankan sendirian; pengguna yang dihapus admin tidak dibangkitkan; pembuatan balapan menyisakan cangkang off tanpa kata sandi panel.
- Pengguna lama tanda tangan mentah pasca-restart yang hanya permutasi token termigrasi ke kanonik dan tidak terkunci 409; beda nyata tetap 409.
- 12 tes redis70 lulus Redis 7.0.15 asli, count=3 dan race lulus.

## Jalur B · Monitor dan SSE

- Publish nil/komponen hilang tidak lagi mengosongkan snapshot baik terakhir; kosong sah dari sumber sehat tetap mengganti; startup dingin tidak mengarang nilai.
- Pelanggan lambat dan 5.000 publish tidak menahan sampler; 60 tab konkuren, churn Start/cancel, goroutine kembali baseline; race monitor lulus.
- Sesi SSE habis alami membersihkan streams/sessions/maximum tanpa membunuh sesi baru bertoken sama; churn 60 tab + 41 sesi lulus race.
- Keluaran lsblk dibatasi 8 MiB, JSON rusak/terlalu dalam ditolak, volume underflow dicegah.

## Bukti gabungan

- Frontend Vue/TypeScript/Vite, suite Go penuh (httpapi 99,4 dtk), go vet, build panel+wgdash AMD64/ARM64, install70.py lulus; biner Home Labs v70.
- cek-komentar.sh gagal lingkungan VM (Pygments tanpa lexer vue), bukan temuan komentar.

## Sisa jujur

- Qucloud resmi+.qcmig nyata, Paperless vendor Docker sungguhan belum terbukti.
- Redis hanya 7.0.15 dibuktikan; admin berubah terus melewati 4 putaran rekonsiliasi atau aclfile rusak berujung 503.
- Bukan pantau berhari-hari/ARM fisik; sumber hilang permanen menampilkan nilai terakhir sampai sumber sehat melaporkan kosong.
- Android/ARM64/UPS fisik, Cloudflare, Tailscale tetap terbuka.
