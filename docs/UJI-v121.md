# Home Labs v1.1.10 · build 121

Layar Rumah kini punya menu **Keluar** untuk akun keluarga di navigasi utama desktop dan HP, serta pada pemilih profil. Tombol memanggil `POST /api/auth/logout`, sesi dihapus di server, cookie dibersihkan, dan tampilan kembali ke login. Admin tetap punya Keluar di halaman admin.

Detail katalog Layar Rumah yang sudah terpasang kini punya tombol **Perbarui aplikasi**. `POST /_core/installations/{id}/update` khusus Layar Rumah mengembalikan ID pekerjaan, menyinkronkan source tertanam panel ke folder instalasi, membangun ulang image lokal, membuat ulang container, lalu memverifikasi identitas, bind data/media, dan batas layanan. Data, `compose.yaml`, kata sandi, port, folder media, dan maksud berjalan/berhenti dipertahankan. Bila build gagal, container lama tidak dibuat ulang.

Bukti VM: frontend Layar Rumah `tsc` + Vite lulus; backend Go vet + build lulus; aplikasi asli dijalankan lokal, login `keluarga` 200, profil 200, logout 204, cookie lama sesudah logout 401, login ulang 200. Chromium mengklik Keluar dari navigasi HP dan kembali ke login, API profil sesudahnya 401. Tes panel `TestLayarRumahLogoutKeluarga121` dan `TestLayarRumahUpdate121` lulus: source lama diganti source panel, data dan manifest compose tetap, urutan compose `config -q`, `build app`, `up -d --wait --force-recreate --no-deps app`, ID container baru tercatat dan instalasi tetap terkelola. Frontend panel Vue lulus build.

Batas: build image nyata dan tombol Perbarui aplikasi pada container pemilik belum diuji di server fisik; pemasangan pertama sesudah update panel membuktikannya. Build ulang memerlukan internet seperti pemasangan awal.
