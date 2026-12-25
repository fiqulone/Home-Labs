# Home Labs v90 · Bukti uji

Dua jalur paralel tak tumpang tindih di salinan terisolasi, digabung berurutan, dites gabungan.

## Jalur A · cursor Files sesudah cache evikt
- Cursor paginasi terurut hanya mengikat revisi direktori+urutan+pencarian; perubahan isi tanpa revisi (hardlink luar dilepas) sesudah cache satu-entri ter-evikt/kedaluwarsa diterima diam-diam, total berubah dan entri terulang/terlewat. Prefix cursor kini hash cacheKey+term+sidik jari seluruh baris hasil; cursor lama konflik 409 sekali, token tanpa prefix 400 (TestFilesCursorAfterCacheEviction90, gagal sebelum fix; internal/files 15/15 + race lulus).

## Jalur B · reservasi port native
- deployNative hanya Listen sesaat dan mengabaikan m.reserved, sehingga native bisa memakai port yang direservasi job container/native lain yang belum listening. Kini cek reservasi sebelum consume (409, plan utuh), port direservasi selama installNative dan dilepas sesudahnya (TestNativePortReserved90, gagal sebelum fix).

## Bukti gabungan
- Frontend, go vet root+native, suite Go penuh, build panel+wgdash AMD64/ARM64, install90 upgrade v89→v90 + rollback v89, ekstrak ulang checksum+cek-progress.

## Sisa jujur
- Qucloud resmi+.qcmig nyata, Paperless vendor Docker sungguhan, Android/ARM64/UPS fisik, Cloudflare, Tailscale belum terbukti.
