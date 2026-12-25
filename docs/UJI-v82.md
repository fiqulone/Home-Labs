# Home Labs v82 · Bukti uji

Dua jalur paralel tak tumpang tindih di salinan terisolasi, digabung berurutan, dites gabungan.

## Jalur A · residu temp salinan SQLite
- Temp `checkedDBCopy`/`markSQLite` (`<nama>.db-<rand26>`, `.db.owned-<rand26>`, `export-<rand26>-<rand26>`) sebelumnya tidak dikenali sapuan residu, jadi interupsi listrik/proses meninggalkan salinan DB penuh selamanya. Matcher ketat kini aktif hanya di state, `backup/database`, `database/SQLite`; guard >24 jam/bukan symlink/mount sama tetap, berkas sah dan residu segar tidak dihapus (TestCopyTempSweep82, gagal sebelum fix).

## Jalur B · TOTP toleransi geser jam
- TOTP kini menerima ±1 periode (RFC 6238) di login, reauth passkey, ganti kata sandi, enroll/disable 2FA. Anti-replay monoton: counter periode yang cocok disimpan sebagai Last, kode sama/periode lebih lama sesudahnya ditolak (TestTOTPClockSkew82, gagal sebelum fix; TestSecondFactor dan TestPBKDF2Lock57 regresi lulus).

## Bukti gabungan
- Frontend, go vet root+native, suite Go penuh kecuali TestReplicaCancelBundle57 timeout 90 dtk fase replikasi (prasebelum ada di sandbox CPU terbatas, terbukti v76/v77; paket files/monitor lulus, httpapi selain itu lulus), build panel+wgdash AMD64/ARM64, install82 upgrade v81→v82 + rollback v81, ekstrak ulang checksum+cek-progress lulus.

## Sisa jujur
- Qucloud resmi+.qcmig nyata, Paperless vendor Docker sungguhan, Android/ARM64/UPS fisik, Cloudflare, Tailscale belum terbukti.
