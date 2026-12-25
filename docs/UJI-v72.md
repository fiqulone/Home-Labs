# Home Labs v72 · Bukti uji

Dua jalur paralel tak tumpang tindih di salinan terisolasi, digabung berurutan, dites gabungan penuh.

## Jalur A · MongoDB
- View, timeseries, dan clustered kini didukung dump/restore nyata; bundle lama tetap jalan.
- View direstore sesudah koleksi sumber dengan viewOn+pipeline utuh; bundle view rusak ditolak sebelum target dibuat.
- TestMongoViewRestore72, TestMongoTimeseriesClustered72, TestMongoViewBundleReject72 lulus MongoDB asli.

## Jalur B · Daya dan hostname
- Penolakan polkit/izin systemctl/hostnamectl tidak lagi tercatat sebagai sukses; gagal jelas, state tidak berubah, pesan profesional.
- Sukses mengonsumsi bukti verifikasi segar; perintah host yang menggantung dibatasi timeout.
- TestPowerDenied72, TestPowerSuccessConsumesProof72, TestHostnameDenied72, TestHostCommandTimeout72 lulus fake systemctl.

## Bukti gabungan
- Frontend, suite Go penuh, go vet, build panel+wgdash AMD64/ARM64, install72.py lulus; biner Home Labs v72.

## Sisa jujur
- Qucloud resmi+.qcmig nyata, Paperless vendor Docker sungguhan belum terbukti.
- Izin daya unit pengguna biasa pada OS/polkit nyata belum dibuktikan; baru fake systemctl.
- Android/ARM64/UPS fisik, Cloudflare, Tailscale tetap terbuka.
