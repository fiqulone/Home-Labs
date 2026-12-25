# Home Labs v47 · Pengukuran 21 Desember 2026

Lingkungan Linux AMD64 6.18.64, AMD EPYC 9V74, sembilan CPU logis terlihat, MemTotal 10.206.448 KiB. Go 1.24.6, Node 24.24.0 dan Chromium Headless 156.0.8078.79. Beban lain, kompilasi dan emulasi VM berbagi mesin ini. Pengukuran runtime memakai biner sebelum penyelarasan terakhir lebar formulir Custom. Ukuran aset memakai build akhir. Angka berasal dari satu putaran pada loopback dan tidak memprediksi performa Armbian.

## Proses panel

Jalankan `CHROMIUM=/lokasi/chromium HL_TABS47=1 python3 tests/e2e/persistence47.py` dengan Playwright dan psutil. RSS hanya untuk biner panel. Angka CPU memakai satu inti sebagai 100%. Server berjalan tanpa HOME dan Docker. Idle diukur setelah login. Waktu mulai sampai permintaan sesi memperoleh 401 adalah 15 ms saat pertama dan 39 ms pada restart, dengan interval pemeriksaan 10 ms.

| Kondisi | Durasi | RSS akhir | CPU selama interval |
|---|---:|---:|---:|
| Idle | 6 s | 15,48 MiB | 1,0% |
| Tiga SSE HTTP terbuka | 6 s | 15,85 MiB | 0,5% |
| SSE ditutup | 6 s | 16,75 MiB | 0,3% |
| Dashboard pada 360, 768 dan 1366 px | 10 s | 18,42 MiB | 2,4% |
| Chromium ditutup | 6 s | 19,11 MiB | 2,5% |

Playwright mencatat 30 permintaan awal pada tiga tab, termasuk tiga sambungan SSE. Tidak ada permintaan tambahan selama 10 detik setelah ketiga meter RAM terisi. Pesan pada SSE yang sudah terbuka tidak dihitung sebagai permintaan baru. Proses mencatat 11 thread pada sampel HTTP. RSS dan CPU belum turun ke nilai awal enam detik setelah browser ditutup. Perlu pengukuran lebih panjang dengan tab berulang sebelum menyimpulkan ada atau tidak ada kebocoran.

## Backup dan restore

`HL_TEST_STREAM47=1 go test -count=1 -run '^TestStreaming47$' -v ./internal/httpapi` menulis 64 MiB byte acak dan 1.000 berkas kecil ke volume lokal sementara. Setelah ekstraksi, tes memeriksa 1.001 entri dan hash berkas besar. Sampel runtime Go pada pengujian tunggal sebelum perbaikan terakhir pemeriksaan tujuan dan penghapusan versi menunjukkan dua goroutine, heap awal 1,74 MiB, akhir backup 2,27 MiB setelah 3,815 detik dan akhir restore 3,96 MiB setelah 0,287 detik. Pada putaran gabungan terakhir, heap tercatat 67,74 MiB sebelum operasi, 8,01 MiB setelah backup 2,389 detik dan 6,84 MiB setelah restore 0,275 detik. Pengumpulan sampah dan pengujian sebelumnya memengaruhi heap. Sampel akhir tidak mengukur puncak atau jumlah goroutine server.

## Aset

14 berkas produksi berjumlah 1.212.768 byte, atau 551.947 byte bila masing-masing dikompresi gzip secara terpisah. Ukuran ini mencakup modul yang dimuat sesuai kebutuhan. Transfer pertama aktual dan penggunaan RAM browser di Android masih perlu diukur.
