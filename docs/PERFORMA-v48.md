# Home Labs v48 · Performa pada 21 Desember 2026

Panel Linux AMD64, Chromium headless dan volume lokal sementara. Nilai RSS hanya proses panel. CPU dihitung terhadap satu inti. Pengukuran singkat dalam lingkungan bersama dengan VM uji. Perbedaan CPU antarversi tidak cukup untuk menyimpulkan kenaikan kecepatan.

| Keadaan | Interval | RSS v47 | RSS v48 | CPU v47 | CPU v48 |
|---|---:|---:|---:|---:|---:|
| Idle | 6 s | 15,48 MiB | 15,29 MiB | 1,0% | 0,2% |
| Tiga SSE | 6 s | 15,85 MiB | 15,65 MiB | 0,5% | 0,3% |
| Sesudah SSE | 6 s | 16,75 MiB | 15,81 MiB | 0,3% | 0,5% |
| Tiga tab | 10 s | 18,42 MiB | 18,85 MiB | 2,4% | 0,3% |
| Browser ditutup | 6 s | 19,11 MiB | 18,93 MiB | 2,5% | 0,3% |

Startup dua kali 15 dan 24 ms. Tiga tab 360, 768 dan 1366 px menghasilkan 30 permintaan awal termasuk tiga SSE. Tidak ada permintaan baru dalam 10 detik pengamatan. Pesan pada SSE yang sudah terbuka tidak menambah hitungan permintaan. Thread proses dari 9 menjadi 10 sesudah browser ditutup. Sampel ini belum membuktikan bebas kebocoran.

14 berkas produksi berjumlah 1.218.056 byte, bertambah 5.288 byte dibanding v47. Gzip terpisah 553.448 byte dibanding 551.947 byte. Daftar 5.101 entri di sisi Go memerlukan 19,12 ms pada satu pengukuran. Browser mengumpulkan halaman untuk pencarian dan pengurutan. Penggunaan memori browser pada batas daftar masih perlu diukur.

Uji terpisah TestStreaming47 memakai 1.000 berkas kecil dan satu berkas acak 64 MiB. Backup 1,999 detik, restore 0,161 detik. Heap awal 1,71 MiB, sesudah backup 8,36 MiB, sesudah restore 4,39 MiB. Dua goroutine pada tiap titik. Nilai ini hanya sampel di batas fase. Puncak selama operasi, NAS lambat dan kestabilan beberapa hari masih terbuka.

```bash
HL_TABS47=1 python3 tests/e2e/persistence47.py
HL_TEST_STREAM47=1 go test -count=1 -run '^TestStreaming47$' -v ./internal/httpapi
go test -count=1 -run TestPages48 -v ./internal/files
```
