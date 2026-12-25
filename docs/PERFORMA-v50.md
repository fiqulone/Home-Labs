# Performa v50

Pengukuran singkat dengan persistence47.py pada AMD64 Linux bersama beban QEMU. Ini pengukuran sebelum perbaikan pengalihan batas pada formulir Custom. Pengujian tidak membuka formulir itu.

| Kondisi | RSS MiB | CPU | Thread |
|---|---:|---:|---:|
| Idle | 19,96 | 0,0% | 10 |
| Tiga SSE | 20,88 | 0,5% | 10 |
| Sesudah SSE | 20,94 | 0,0% | 10 |
| Tiga tab | 23,65 | 0,3% | — |
| Sesudah browser ditutup | 24,35 | 0,5% | 10 |

Dua kali startup 14 ms. Tiga tab membuka 30 permintaan termasuk tiga SSE. Tidak ada permintaan tambahan selama 10 detik. Pada enam siklus buka tutup tab, RSS naik dari 23,75 ke 24,27 MiB. Tetap 9 deskriptor dan 10 thread. Pengukuran perlu diulang beberapa hari sebelum menyimpulkan stabilitas memori.

Build akhir memiliki 14 aset sebesar 1223998 byte dan 555552 byte bila setiap aset dikompresi gzip. Hasil v49 tersedia di [laporan lama](PERFORMA-v49.md).

## Files

| Entri | Halaman pertama | Berikutnya | Heap Go MiB | Heap JS MiB |
|---|---:|---:|---:|---:|
| 10.000 | 28,76 ms | 4,70 ms | 2,32 | 3,81 |
| 50.000 | 104,80 ms | 2,77 ms | 2,85 | 3,77 |
| 99.999 | 357,94 ms | 4,35 ms | 4,00 | 3,80 |

TestOrdered49 dan TestBrowser41 berjalan terpisah. Waktu halaman diukur pada Go dengan berkas sementara. Heap JS adalah sampel Chromium. Pengukuran ini tidak mencakup HDD fisik dan NAS.
