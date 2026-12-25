# Files dan Storage v49

## Navigasi dan urutan

`GET /_core/files?volume=home&path=Files&order=asc&q=laporan` mengurutkan folder lebih dahulu dan mencari bagian nama dalam direktori aktif. Bahasa pengurutan Indonesia dengan pembandingan numerik. Urutan `desc` membalik urutan nama dalam tiap kelompok. Klien lama yang tidak mengirim kedua parameter tetap menggunakan perilaku v48.

Respons berisi entries, total hasil dan offset mulai dari nol. Gunakan next atau previous sebagai cursor dengan parameter lain tetap sama. Kembali dari halaman kedua ke halaman pertama dengan cursor kosong. Perubahan filter, urutan, lokasi atau revisi folder membuat cursor lama ditolak dengan 409. Cursor cacat dan arah urutan keliru menghasilkan 400. Folder dengan lebih dari 100.000 nama menghasilkan 413 dalam mode terurut.

Browser menyimpan satu halaman maksimal 1.000 entri. Tampilkan lainnya menambah 150 baris per ketukan sampai halaman habis. Sebelumnya dan Berikutnya meminta halaman baru. Pencarian menunggu 250 ms dan membatalkan permintaan lama.

## Batas dan verifikasi

Server menyimpan satu indeks nama dan jenis. Indeks dibangun ulang setelah satu menit saat diminta, ketika konteks direktori berubah atau urutan diganti. Semua nama dibaca untuk membangun indeks awal. Sebelum mengirim setiap halaman, server memeriksa kembali tipe, tautan keras, mount, metadata, izin akses volume dan revisi direktori. Pencarian memindai nama pada indeks. Isi file tidak diindeks. Pembacaan folder yang sangat besar atau penyimpanan lambat masih bisa melampaui batas waktu browser.

Tab Drive memakai SERIAL, ROTA dan partisi bertingkat dari lsblk saat tersedia. SATA atau NVMe nonrotasi ditampilkan sebagai SSD. USB nonrotasi dapat berupa media lain. Inventaris drive dibaca juga saat HOME tidak tersedia. Daftar tidak mengaktifkan format, penggabungan atau penulisan.

Jalankan `HL_LARGE49=1 go test -count=1 -v ./internal/files ./internal/monitor` untuk mengukur halaman pertama dan kedua serta heap backend pada 10.000, 50.000 dan 99.999 entri. TestOrdered49 memeriksa tiga halaman, pencarian, arah dan cursor lama. TestNestedDrive49 memeriksa parsing data perangkat. Uji ini tidak mengukur RAM browser dan tidak menggantikan cabut-pasang USB fisik atau mount bertingkat nyata.
