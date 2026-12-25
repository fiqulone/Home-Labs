# Performa v49

RSS proses panel dalam MiB, CPU satu inti. Pengukuran singkat dalam lingkungan bersama. Angka v47 dan v48 dari laporan lama.

| Kondisi | v47 RSS / CPU | v48 RSS / CPU | v49 RSS / CPU |
|---|---|---|---|
| Idle | 15,48 / 1% | 15,29 / 0,2% | 15,87 / 0,5% |
| Tiga SSE | 15,85 / 0,5% | 15,65 / 0,3% | 16,28 / 0,3% |
| Tiga tab | 18,42 / 2,4% | 18,85 / 0,3% | 19,03 / 0,4% |
| Sesudah browser ditutup | 19,11 / 2,5% | 18,93 / 0,3% | 20,11 / 0,2% |

Startup 39 dan 23 ms dibanding 15 dan 24 ms pada v48. 30 permintaan awal, termasuk tiga SSE. Nol permintaan tambahan dalam 10 detik. Enam siklus tambahan masing-masing membuka dan menutup tiga tab. FD tetap 9, thread 9–10, RSS dari 19,18 ke 20,09 MiB. Perlu uji berhari-hari untuk menilai pertumbuhan. 14 aset, 1223007 byte dibanding 1.218.056 pada v48. Gzip per berkas 555175 byte.

| Entri | Halaman awal Go | Kedua | Heap Go | Heap JS |
|---:|---:|---:|---:|---:|
| 10.000 | 78,38 ms | 8,00 ms | 2,32 MiB | 3,81 MiB |
| 50.000 | 1.338,42 ms | 7,17 ms | 2,33 MiB | 3,86 MiB |
| 99.999 | 1.524,92 ms | 3,77 ms | 6,29 MiB | 3,81 MiB |

TestOrdered49 dan TestBrowser41 terpisah. Chromium 360 px, heap JS sesudah GC di halaman kedua, tidak termasuk memori native. Tes juga mencari nama terakhir. Pengurutan awal masih membaca semua nama. TestPages48 lama mencatat 30,37 ms untuk 5.101 entri dibanding 19,12 ms pada v48. Beban kompilasi bersamaan memengaruhi waktu.

TestStreaming47 terpisah dengan 1.000 berkas kecil dan 64 MiB acak. Backup 2,744 detik, restore 0,221 detik dibanding 1,999 dan 0,161 pada v48. Puncak RSS sampel 10 ms proses tes 25,46 dan 22,91 MiB, heap 19,84 dan 3,38 MiB. Dua goroutine di batas fase. Jumlah dan hash diverifikasi. Sampel bisa melewatkan puncak pendek.
