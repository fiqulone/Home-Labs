# Custom Install v49

Formulir mendukung satu sampai delapan layanan dan hingga 16 bind setiap layanan. Pada satu layanan dengan satu bind gunakan `./data`. Untuk beberapa layanan atau bind, gunakan `./data/<layanan>` lalu `./data/<layanan>-1`, `-2` dan seterusnya. Tujuan di dalam container harus unik per layanan. Host tetap di loopback.

Pilih layanan dengan port sebagai utama. Kolom impor Compose menerima nama layanan utama opsional. Jika kosong, urutan nama menentukan layanan berport pertama. Layanan yang ditandai untuk dimulai lebih dahulu menjadi dependensi layanan utama. Periksa kembali pilihan dan batas ketika mengganti layanan utama.

GET `/_core/deployments/options` menghasilkan revision. POST validasi dan pemasangan menerima JSON lama atau multipart dengan config JSON, compose opsional dan icon opsional. Formulir mengirim optionsRevision dan primaryService. limits berlaku untuk layanan utama. serviceLimits memetakan nama pendamping ke cpuMax, ramMaxMiB dan revision. Server memeriksa total batas eksplisit dan membaca ulang batas Docker sebelum menyimpan identitas. Layanan tanpa batas eksplisit tetap memakai bawaan. Parser menolak parameter Compose di luar subset.

Ikon PNG atau JPEG maksimum 1 MiB dan 2048 × 2048 piksel. Backend menormalisasi PNG 32 × 32, mengikatnya ke rencana dan menyimpannya bersama metadata instalasi. GET detail instalasi mengembalikan icon dan primaryService. Draf ikon tidak disimpan setelah refresh.

TestCustom49 memeriksa delapan layanan, 16 direktori, kapasitas gabungan dan konflik bind. TestCustomIcon49 memeriksa multipart dan gambar rusak. panel.py mencakup pemilihan layanan dan folder pada draf uji. Lihat UJI-v49 untuk hasil eksekusi. Instalasi penuh delapan layanan, kepemilikan data vendor, galat per kolom, ikon katalog, tampilan detail dan kesetaraan visual tetap perlu diuji atau dilengkapi.
