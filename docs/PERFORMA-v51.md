# Performa v51

Build v51 memiliki 14 aset, 1224016 byte dan 555547 byte dengan gzip per berkas. Pengambilan sidik draf membaca metadata pohon sebelum pull dan saat pemulihan. Sebelum menjalankan layanan, pohon berisi konfigurasi dan direktori bind. Tidak dilakukan pemindaian terhadap layanan aktif untuk membandingkan draf.

[Pengukuran v50](PERFORMA-v50.md) mencatat waktu halaman Files, heap, RSS, FD, jumlah thread dan startup. Pengukuran itu dilakukan pada build sebelumnya. Belum ada hasil pemantauan selama beberapa hari.
