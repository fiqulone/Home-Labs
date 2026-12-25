# Home Labs v75 · Bukti uji

Dua jalur paralel tak tumpang tindih di salinan terisolasi, digabung berurutan, dites gabungan penuh.

## Jalur A · MySQL 8 editor
- Downgrade editor MySQL 8.4 sebelumnya gagal 409 separuh jalan: REVOKE privilege tabel ikut mencabut privilege kolom bernama sama sehingga REVOKE kolom berikutnya error 1147. Perbaikan: cabut kolom dulu, baru tabel, lalu GRANT OPTION tabel.
- TestMySQL8DowngradePartialWrite75 (partial_revokes ON), TestMySQL8DowngradePartialRevokesOff75, TestMySQL8ShadowSession75 lulus MySQL 8.4.7 nyata: sesi aktif+bayangan mati saat downgrade, tulis/grant ditolak, residu hanya SELECT+SHOW VIEW, global/role/dynamic 409, reset kata sandi ditolak selama bayangan ada.
- Resep katalog MySQL kini command --partial-revokes=ON sesuai syarat MULAI.md.

## Jalur B · Registrasi volume
- RegisterVolume gagal sesudah folder+marker dibuat (mis. state penuh) sebelumnya meninggalkan residu sehingga retry selamanya EEXIST. Kini rollback folder baru (marker+inode/mount diverifikasi, non-rekursif), dan atomicWrite yang gagal di sync tetapi berkas utuh tidak menghancurkan registrasi.
- TestRegisterVolumeRetryAfterStateFull75 gagal sebelum fix, lulus sesudahnya (tmpfs penuh nyata).

## Bukti gabungan
- Frontend, go vet, suite Go penuh, build panel+wgdash AMD64/ARM64, install75 upgrade v74→v75 + rollback v74 lulus, biner Home Labs v75. Rincian hasil jalan gabungan dicatat di progress/TASKS.

## Sisa jujur
- Qucloud resmi+.qcmig nyata, Paperless vendor Docker sungguhan, Android/ARM64/UPS fisik, Cloudflare, Tailscale belum terbukti. Putus daya persis di tengah registrasi volume masih bisa meninggalkan residu operator.
