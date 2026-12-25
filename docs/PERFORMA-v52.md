# Performa v52

Uji singkat AMD64 dengan persistence47.py, tiga tab dan empat kali buka tutup saat QEMU juga berjalan. Pengukuran dilakukan sesudah penambahan batas per layanan dan sebelum penambahan ikon dashboard. Waktu startup 37 dan 73 ms.

| Tahap | RSS MiB | CPU |
|---|---:|---:|
| Diam | 16,14 | 0,2% |
| Tiga SSE | 16,43 | 0,2% |
| SSE ditutup | 17,29 | 0,3% |
| Tiga tab | 19,55 | 0,6% |
| Tab ditutup | 20,30 | 0,2% |

Tiga tab memakai 30 permintaan awal termasuk tiga SSE dan nol tambahan selama sepuluh detik. Pada empat siklus, RSS 19,72 / 19,95 / 20,17 / 20,21 MiB. Setiap siklus mencatat 10 thread dan 9 deskriptor berkas. Belum ada bukti kestabilan beberapa hari. Pada data lama tanpa identitas layanan, pembacaan pertama memerlukan satu pemeriksaan Docker per layanan sampai tersimpan dalam format baru.

Build akhir memuat 14 aset dengan total 1.225.007 byte atau 555.871 byte jika tiap file dikompresi gzip. Lihat [pengukuran terdahulu](PERFORMA-v50.md).
