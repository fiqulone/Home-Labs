# Home Labs v73 · Bukti uji

Dua jalur paralel tak tumpang tindih di salinan terisolasi, digabung berurutan, dites gabungan penuh.

## Jalur A · Boot
- Layanan nonaktif yang container-nya berlabel project/service asing kini tidak di-stop saat resume boot; sebelumnya label tidak diperiksa pada jalur nonaktif sehingga container asing bisa dimatikan. TestDisabledForeignContainer73 gagal sebelum fix (aksi /stop), lulus sesudahnya; TestResume61c tetap lulus.

## Jalur B · Editor database/API/UI/performa
- Downgrade editor MySQL/MariaDB mencabut semua privilege tulis database/tabel/kolom/prosedur termasuk GRANT OPTION; privilege global/role/dynamic memblokir 409. Daftar izin menampilkan semua privilege + grant kolom/prosedur.
- PostgreSQL: daftar pengguna menyertakan roles; downgrade mencabut grant tulis tabel/kolom/sequence/fungsi/skema dan menolak 409 bila pengguna memiliki objek.
- body() menolak JSON ganda/ekor sampah; pencarian katalog per-field; kunci peran unik; DeepEqual storage dilewati bila pointer sama.
- TestSQLDowngradePartialWrite73, TestPGDowngradePartialWrite73, TestBodyTrailingJSON73, TestEventFramesStorage73 lulus MariaDB 10.11 + PostgreSQL 16 nyata.

## Bukti gabungan
- Frontend dibangun ulang, suite Go penuh lulus (httpapi 101,2 dtk), go vet bersih, build panel+wgdash AMD64/ARM64, install73 upgrade v72→v73 + rollback v72 lulus, biner Home Labs v73. Peta versions installer v72 yang hilang diperbaiki.

## Sisa jujur
- Qucloud resmi+.qcmig nyata, Paperless vendor Docker sungguhan, MySQL 8 untuk perubahan editor ini, Android/ARM64/UPS fisik, Cloudflare, Tailscale belum terbukti. Decoder JSON di luar body() masih menerima ekor JSON.
