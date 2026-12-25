# Home Labs v80 · Bukti uji

Dua jalur paralel tak tumpang tindih di salinan terisolasi, digabung berurutan, dites gabungan.

## Jalur A · e2e browser UI
- panel80.py Chromium: setup/login/dashboard, smoke modul, Files search dipertahankan sesudah refresh dengan hitungan benar (termasuk 0 hasil, folder 1006 item paginasi), terminal clear search/Escape/Ctrl+Shift+F membersihkan sorotan. PANEL80 OK 2x, panel67 regresi OK. PTY shell asli belum terbukti di sandbox (NoNewPrivs), UI terminal via WebSocket tiruan dinyatakan di tes.
- Bug UI diperbaiki: hitungan 0 hasil, Bersihkan layar ikut membersihkan sorotan, Ctrl+Shift+F menutup findbar dari input.

## Jalur B · ekspor yatim
- Ekspor database/SQLite tanpa metadata atau metadata rusak kini dibersihkan reconcile boot; ekspor valid, symlink, folder, nama tidak aman dipertahankan (TestExportOrphan80, gagal sebelum fix).

## Integrasi
- Urutan Files nama berchunk numerik nol diperbaiki natural compare (TestNaturalOrderZeroChunk80); collate.Numeric lama menaruh alpha-0000 sesudah alpha-1004.

## Bukti gabungan
- Frontend, go vet root+native, suite Go penuh, build panel+wgdash AMD64/ARM64, install80 upgrade v79→v80 + rollback v79.

## Sisa jujur
- Qucloud resmi+.qcmig nyata, Paperless vendor Docker sungguhan, PTY/Android/ARM64/UPS fisik, Cloudflare, Tailscale belum terbukti.
