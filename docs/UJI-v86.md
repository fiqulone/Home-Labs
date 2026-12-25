# Home Labs v86 · Bukti uji

Dua jalur paralel tak tumpang tindih di salinan terisolasi, digabung berurutan, dites gabungan.

## Jalur A · penanda jadwal backup SQLite
- Backup SQLite terjadwal menulis penanda `.db.schedule` sesudah arsip terbit; kegagalan tulis penanda (disk/inode penuh) meninggalkan arsip yatim tanpa penanda yang tidak pernah dibersihkan retensi. Penanda kini ditulis dalam closure operasi yang sama dan kegagalannya membersihkan arsip+sidecar (TestScheduledArchiveMarkerFullNoOrphan86, tmpfs inode terbatas, gagal sebelum fix).

## Jalur B · pin image legacy qBittorrent
- Pin legacy `lscr.io/linuxserver/qbittorrent@sha256:…` yang diterima locks() tidak pernah diperiksa update-nya karena scanImages hanya menerima repo template ghcr.io; status selamanya Terkunci. Pemeriksaan kini menerima repo legacy persis dengan digest sah, repo mirip tetap ditolak (TestLegacyImageUpdateCheck86, gagal sebelum fix).

## Bukti gabungan
- Frontend, go vet root+native, suite Go penuh lulus (httpapi 100,5 dtk; jalan pertama gagal karena /tmp penuh, lulus sesudah dibersihkan), build panel+wgdash AMD64/ARM64, install86 upgrade v85→v86 + rollback v85, ekstrak ulang checksum+cek-progress.

## Sisa jujur
- Qucloud resmi+.qcmig nyata, Paperless vendor Docker sungguhan, Android/ARM64/UPS fisik, Cloudflare, Tailscale belum terbukti.
