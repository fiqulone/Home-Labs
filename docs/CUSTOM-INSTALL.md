# Home Labs · Custom Install v2 Night

**Dikunci v27 · 19 Desember 2026.** Gunakan [HTML Custom Install v2](../Home-Labs-Custom-Install-v2-Night.html) untuk seluruh alur setelah pengguna memilih Custom. Ikuti [aturan deploy](DEPLOY.md) dan [pemulihan setelah listrik padam](PEMULIHAN-LISTRIK.md).

## Alur

1. Pilih manual atau impor Compose dari berkas atau teks. Atur nama instalasi, ikon 32 × 32 dan layanan utama.
2. Periksa pengaturan setiap layanan dan total alokasi slider CPU serta RAM terhadap kapasitas server. Tampilkan konflik pada isian terkait.
3. Saat pengguna menekan Lanjut, validasi rencana dan port. Setelah ringkasan disetujui, mulai satu pekerjaan. Tampilkan keluaran instalasi tanpa menerima perintah shell.
4. Setelah refresh, sambungkan kembali ke pekerjaan yang sama. Tampilkan hasil terpasang hanya setelah status dikonfirmasi.

## Endpoint tambahan

| Metode | Jalur | Fungsi | Izin |
|---|---|---|---|
| GET | `/_core/deployments/options` | Menyediakan pilihan yang diizinkan untuk formulir Custom di server aktif | Sesi valid dan izin memasang aplikasi |

Panggil saat formulir dibuka. Respons hanya berisi pilihan yang dapat digunakan pemohon, tanpa kredensial atau inventaris mentah host. Tidak ada perubahan keadaan. Gunakan `Cache-Control: no-store`. Nama, metode dan fungsi dikunci. Penambahan bersifat kompatibel dengan rute v26.

### Contoh respons 200

```json
{
  "revision": "opts-17",
  "bindAddresses": ["0.0.0.0", "127.0.0.1", "192.168.1.24", "::", "::1"],
  "networkDrivers": ["bridge"],
  "devices": [
    {"id": "video-0", "label": "Kamera USB", "source": "/dev/video0", "access": ["r", "rw"]}
  ],
  "icon": {"maxBytes": 1048576, "formats": ["png", "jpeg", "webp"]}
}
```

Gunakan 401 untuk sesi tidak valid, 403 untuk izin kurang dan 503 bila inventaris tidak tersedia. Daftar kosong berarti tidak ada opsi yang diizinkan. Jangan mengisi data produksi dengan contoh dari HTML. Periksa lagi ID, hak dan revisi saat validasi serta pemasangan. Bila pilihan berubah, kembalikan 409, muat ulang opsi dan pertahankan isian yang kompatibel.

## Rute v26 yang digunakan kembali

| Operasi | Jalur | Perilaku |
|---|---|---|
| Kapasitas | `GET /_core/resources` | Ambil total dan alokasi CPU/RAM server. Hitung semua layanan. |
| Periksa dan normalisasi | `POST /_core/deployments/validate` | Terima formulir manual atau Compose. Kembalikan rencana terbatas waktu, ringkasan aman, konflik per layanan dan alternatif port. |
| Pasang | `POST /_core/deployments` | Kirim ID rencana dan kunci idempotensi. Periksa ulang izin, folder, sumber daya, perangkat dan port di bawah penguncian. |
| Pulihkan progres | `GET /_core/jobs/{id}` | Ambil status terakhir setelah refresh. |
| Terminal instalasi | `GET /_core/jobs/{id}/events` | Lanjutkan SSE dari event terakhir yang diterima. Pisahkan log aman dari terminal interaktif. |
| Terpasang | `GET /_core/installations/{id}` | Periksa status dan metadata instalasi setelah pekerjaan selesai. |

### Masukan validasi

- Pertahankan permintaan JSON saat ini. Untuk unggahan baru, dukung multipart dengan bagian konfigurasi, berkas Compose opsional dan ikon opsional. Ikon katalog memakai ID. Periksa jenis, ukuran dan isi gambar di server. Ikat aset sementara ke sesi dan rencana. Bersihkan aset ketika rencana dibatalkan atau kedaluwarsa.
- Sertakan nama instalasi, jenis, layanan utama, URL Web UI, revisi pilihan, jaringan, dependensi, batas layanan, port, variabel, folder, ID perangkat, command, entrypoint dan kebijakan restart. URL Web UI adalah metadata. Jangan membuka port baru atau mengunjungi URL otomatis.
- Validasi sesuai kepemilikan. Gunakan `/HOME/<NamaInstalasi>/` untuk aplikasi beserta database bawaannya dan `/HOME/database/<NamaInstalasi>/` untuk mesin mandiri terverifikasi. Jangan menentukan pemilik hanya dari nama atau image. Tolak sumber eksternal, symlink, socket, mode privileged dan parameter yang tidak didukung. Jangan pernah menjalankan YAML mentah.
- Gunakan kode 422 untuk isian tidak valid dan 409 untuk konflik. Kaitkan kesalahan dengan layanan dan bidang. Jangan mengembalikan nilai rahasia dalam ringkasan, log, URL, penyimpanan browser atau event.
- Pembuatan jaringan bridge privat dan pemetaan perangkat termasuk dalam rencana deploy. Tidak perlu endpoint terpisah per baris formulir atau pemeriksaan port.

## Batas pratinjau

HTML menggunakan js-yaml yang tertanam untuk membaca subset Compose. Contoh memuat Gitea dan PostgreSQL. Dukungan mencakup beberapa layanan, bentuk pendek port dan mount, environment, devices yang diizinkan, jaringan bridge, depends_on berupa daftar, command, entrypoint, restart, cpus dan mem_limit. Konfigurasi di luar cakupan dapat ditolak. Gunakan hanya data fiktif. Tombol YAML menghasilkan pratinjau dengan placeholder untuk nilai yang dikenali sebagai rahasia. Periksa kembali sebelum menyalin.

Simulasi tidak memeriksa registri, jaringan, perangkat, kapasitas atau port server nyata. Pemulihan terminal lokal mengandalkan metadata progres di localStorage bila tersedia dan waktu perangkat. Draf, ikon unggahan dan kredensial tidak dipertahankan setelah refresh. Implementasi produksi harus memakai status pekerjaan backend.

## Implementasi v47

Judul Pasang custom, kelompok port manual TCP dan aksi Batal serta Lanjut mengikuti acuan. Lanjut meminta validasi backend. Formulir manual masih terbatas pada satu publikasi port. Impor Compose tetap menggunakan subset tervalidasi.

## Manual v48

Formulir mendukung app dan tujuh pendamping. Layanan tambahan menerima nama unik, image dengan digest, satu bind data, variabel, port opsional dan ketergantungan app. Port pertama app menggunakan TCP, port tambahan dapat beralih TCP atau UDP. Tombol Hapus hanya mengubah draf. Host tetap 127.0.0.1. Satu port dapat dipakai untuk dua protokol berbeda. Review memakai rencana dari server. Formulir menyusun subset Compose yang sama sehingga validasi backend tetap berlaku.

Batas saat ini mencakup satu volume per layanan di formulir, pemilihan layanan utama berdasarkan urutan nama yang memiliki port pada parser Compose dan alokasi resource untuk layanan utama. Untuk layanan dengan nama sebelum app dan port terpublikasi, periksa layanan utama pada ringkasan. Belum ada pemilih ikon produksi dan belum semua keadaan visual cocok.
