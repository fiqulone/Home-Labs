# Home Labs v1.1.6 · build 117

- Qucloud HTTP memakai IP privat panel jika HTTP LAN diaktifkan. HTTPS domain dan panel loopback mempertahankan akses lokal. Proxy menolak alamat publik. API internal tetap di loopback.
- Riwayat menggabungkan hingga 20 hasil Docker dan native. Saat pertama kali dijalankan, panel membaca bukti pekerjaan sukses instalasi native lama dan memakai waktu perubahan berkas pekerjaan. Startup berikutnya tidak menggandakan hasil. Aktif memeriksa identitas folder dan respons layanan.
- Tombol instalasi yang diminimalkan tersedia di dashboard, Aplikasi dan Container, termasuk setelah muat ulang di browser yang sama. Hasil disimpan sampai ditutup atau ada pemasangan baru.
- Uji Go terarah: versi, instalasi Qucloud pada port uji dinamis, batas alamat LAN, impor sekali, batas riwayat dan pemisahan layanan berhenti dari riwayat. Build Vue dengan pemeriksaan tipe serta kompilasi Linux AMD64 dan ARM64 berhasil.
- Simulasi Chromium 360 × 780 dengan respons API uji: Terbaru, Aktif, minimalkan, selesai, muat ulang, buka hasil dan tutup lulus.
- Server AMD64: halaman masuk Qucloud tampil di Chromium lewat IP LAN, health 200, aktivitas native dan riwayat terkonfirmasi. Unit Qucloud terpisah dikonfigurasi pada server uji dan tetap berjalan saat panel dimulai ulang. Pemasangan unit sistem ini merupakan konfigurasi lokal. Login pemilik, perangkat kedua dan eksekusi ARM64 belum diuji.
