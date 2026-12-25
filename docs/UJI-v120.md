# Uji v120 · Home Labs v1.1.9

- Akar masalah: login Layar Rumah meminta nama pengguna + kata sandi, tetapi form Home Labs hanya menonjolkan kata sandi keluarga/admin. Nama pengguna bawaan paket adalah `keluarga` (APP_USER), jadi nama pribadi ditolak 401.
- Form install Layar Rumah sekarang meminta **Nama pengguna keluarga** secara jelas, terisi bawaan `keluarga`, boleh diganti (3–32 karakter huruf/angka/titik/garis bawah/strip, contoh Taufiqul). Nilai itu dikirim sebagai APP_USER; ringkasan pemasangan menampilkan login keluarga: nama pengguna terpilih. Tanpa nilai (klien lama) tetap `keluarga`.
- Kata sandi admin tetap untuk halaman admin sesudah login keluarga, tanpa nama pengguna terpisah.
- Bukti login nyata backend Layar Rumah: username salah 401, `keluarga` + kata sandi keluarga 200, username pilihan Taufiqul (APP_USER=Taufiqul) 200.
- Tes: TestLayarRumahUsername120 (bawaan, pilihan, penolakan, env, details, catatan katalog).
