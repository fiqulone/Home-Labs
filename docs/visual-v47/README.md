# Perbandingan Chromium v47

Setiap pasangan memuat acuan dan Vue. Angka pada tautan Vue adalah selisih absolut rata-rata RGB dari 255. Jam, perangkat, akun, isi penyimpanan, status instalasi dan layanan aktif berbeda. Tidak ada ambang kelulusan berbasis piksel.

| Layar | 360 × 780 | 768 × 1024 | 1366 × 768 |
|---|---|---|---|
| welcome | [HTML](acuan-Welcome-Admin-Glass-v5-360.png) · [Vue 0.24](welcome-360.png) | [HTML](acuan-Welcome-Admin-Glass-v5-768.png) · [Vue 0.09](welcome-768.png) | [HTML](acuan-Welcome-Admin-Glass-v5-1366.png) · [Vue 0.07](welcome-1366.png) |
| setup | [HTML](acuan-setup-360.png) · [Vue 0.24](setup-360.png) | [HTML](acuan-setup-768.png) · [Vue 0.09](setup-768.png) | [HTML](acuan-setup-1366.png) · [Vue 0.17](setup-1366.png) |
| sukses | [HTML](acuan-sukses-360.png) · [Vue 0.24](sukses-360.png) | [HTML](acuan-sukses-768.png) · [Vue 0.09](sukses-768.png) | [HTML](acuan-sukses-1366.png) · [Vue 0.07](sukses-1366.png) |
| login | [HTML](acuan-Login-Glass-v5-360.png) · [Vue 0.24](login-360.png) | [HTML](acuan-Login-Glass-v5-768.png) · [Vue 0.09](login-768.png) | [HTML](acuan-Login-Glass-v5-1366.png) · [Vue 0.07](login-1366.png) |
| dashboard | [HTML](acuan-Android-360.png) · [Vue 3.74](dashboard-360.png) | [HTML](acuan-Android-768.png) · [Vue 13.43](dashboard-768.png) | [HTML](acuan-Android-1366.png) · [Vue 10.06](dashboard-1366.png) |
| aplikasi | [HTML](acuan-Katalog-v10.3-Night-360.png) · [Vue 15.65](aplikasi-360.png) | [HTML](acuan-Katalog-v10.3-Night-768.png) · [Vue 12.02](aplikasi-768.png) | [HTML](acuan-Katalog-v10.3-Night-1366.png) · [Vue 7.33](aplikasi-1366.png) |
| container | [HTML](acuan-Container-v2.3-Night-360.png) · [Vue 10.62](container-360.png) | [HTML](acuan-Container-v2.3-Night-768.png) · [Vue 4.87](container-768.png) | [HTML](acuan-Container-v2.3-Night-1366.png) · [Vue 3.7](container-1366.png) |
| database | [HTML](acuan-Database-v1.2-Night-360.png) · [Vue 7.21](database-360.png) | [HTML](acuan-Database-v1.2-Night-768.png) · [Vue 2.98](database-768.png) | [HTML](acuan-Database-v1.2-Night-1366.png) · [Vue 2.34](database-1366.png) |
| backup | [HTML](acuan-Backup-v2-Night-360.png) · [Vue 8.88](backup-360.png) | [HTML](acuan-Backup-v2-Night-768.png) · [Vue 4.23](backup-768.png) | [HTML](acuan-Backup-v2-Night-1366.png) · [Vue 2.92](backup-1366.png) |
| pengaturan | [HTML](acuan-Settings-v2-Night-360.png) · [Vue 4.19](pengaturan-360.png) | [HTML](acuan-Settings-v2-Night-768.png) · [Vue 3.08](pengaturan-768.png) | [HTML](acuan-Settings-v2-Night-1366.png) · [Vue 2.31](pengaturan-1366.png) |
| file | [HTML](acuan-file-360.png) · [Vue 11.22](file-360.png) | [HTML](acuan-file-768.png) · [Vue 6.03](file-768.png) | [HTML](acuan-file-1366.png) · [Vue 5.68](file-1366.png) |
| storage | [HTML](acuan-storage-360.png) · [Vue 8.7](storage-360.png) | [HTML](acuan-storage-768.png) · [Vue 5.86](storage-768.png) | [HTML](acuan-storage-1366.png) · [Vue 5.93](storage-1366.png) |
| custom | [HTML](acuan-Custom-Install-v2-Night-360.png) · [Vue 14.81](custom-360.png) | [HTML](acuan-Custom-Install-v2-Night-768.png) · [Vue 7.07](custom-768.png) | [HTML](acuan-Custom-Install-v2-Night-1366.png) · [Vue 4.33](custom-1366.png) |
| terminal | [HTML](acuan-Terminal-Server-v2.1-Night-360.png) · [Vue 2.32](terminal-360.png) | [HTML](acuan-Terminal-Server-v2.1-Night-768.png) · [Vue 1.11](terminal-768.png) | [HTML](acuan-Terminal-Server-v2.1-Night-1366.png) · [Vue 0.4](terminal-1366.png) |

## Tinjauan langsung

Pada HP, struktur Dashboard dan daftar Settings sejalan dengan contoh. Nilai volume, jaringan, nama pengguna dan indikator notifikasi berbeda. Katalog pada host tanpa Docker menampilkan Detail. Acuan memperagakan status Terpasang, Update dan Pasang. Backup dan Container menampilkan kesalahan lingkungan di atas daftar. Database hanya menampilkan sumber yang terdeteksi. Terminal tanpa akses shell tidak memperagakan prompt demo.

Pada Custom, judul, port sejajar dan tombol bawah kini lebih dekat ke acuan. Pemilih layanan, ikon, beberapa pemetaan dan susunan kontrol masih berbeda. Uji tidak menyamakan semua keadaan data. Tampilan Deploy, dialog, detail, fokus dan animasi belum disahkan seluruhnya. Tidak ditemukan laporan overflow dokumen dalam keluaran uji visual pada 42 pasangan.

Pada tablet, Welcome dan Login memiliki susunan sejalan. Files dan Storage menampilkan keadaan kosong karena volume belum terdaftar. Pada desktop, lebar isi Custom semula 700 px. Build akhir membatasi lebar ke 440 px atau 90% area tersedia sesuai Custom Install v2. Isi formulir dan bilah tombol masih memerlukan perbandingan dengan layanan aktif.
