# Perbandingan Chromium v48

Setiap pasangan memuat acuan dan Vue. Angka pada tautan Vue adalah selisih absolut rata-rata RGB dari 255. Jam, perangkat, akun, isi penyimpanan, status instalasi dan layanan aktif berbeda. Tidak ada ambang kelulusan berbasis piksel.

| Layar | 360 × 780 | 768 × 1024 | 1366 × 768 |
|---|---|---|---|
| welcome | [HTML](acuan-Welcome-Admin-Glass-v5-360.png) · [Vue 0.24](welcome-360.png) | [HTML](acuan-Welcome-Admin-Glass-v5-768.png) · [Vue 0.09](welcome-768.png) | [HTML](acuan-Welcome-Admin-Glass-v5-1366.png) · [Vue 0.07](welcome-1366.png) |
| setup | [HTML](acuan-setup-360.png) · [Vue 0.24](setup-360.png) | [HTML](acuan-setup-768.png) · [Vue 0.09](setup-768.png) | [HTML](acuan-setup-1366.png) · [Vue 0.17](setup-1366.png) |
| sukses | [HTML](acuan-sukses-360.png) · [Vue 0.24](sukses-360.png) | [HTML](acuan-sukses-768.png) · [Vue 0.09](sukses-768.png) | [HTML](acuan-sukses-1366.png) · [Vue 0.07](sukses-1366.png) |
| login | [HTML](acuan-Login-Glass-v5-360.png) · [Vue 0.24](login-360.png) | [HTML](acuan-Login-Glass-v5-768.png) · [Vue 0.09](login-768.png) | [HTML](acuan-Login-Glass-v5-1366.png) · [Vue 0.07](login-1366.png) |
| dashboard | [HTML](acuan-Android-360.png) · [Vue 3.84](dashboard-360.png) | [HTML](acuan-Android-768.png) · [Vue 13.67](dashboard-768.png) | [HTML](acuan-Android-1366.png) · [Vue 10.17](dashboard-1366.png) |
| aplikasi | [HTML](acuan-Katalog-v10.3-Night-360.png) · [Vue 15.63](aplikasi-360.png) | [HTML](acuan-Katalog-v10.3-Night-768.png) · [Vue 12.02](aplikasi-768.png) | [HTML](acuan-Katalog-v10.3-Night-1366.png) · [Vue 7.33](aplikasi-1366.png) |
| container | [HTML](acuan-Container-v2.3-Night-360.png) · [Vue 10.62](container-360.png) | [HTML](acuan-Container-v2.3-Night-768.png) · [Vue 4.87](container-768.png) | [HTML](acuan-Container-v2.3-Night-1366.png) · [Vue 3.7](container-1366.png) |
| database | [HTML](acuan-Database-v1.2-Night-360.png) · [Vue 7.21](database-360.png) | [HTML](acuan-Database-v1.2-Night-768.png) · [Vue 2.98](database-768.png) | [HTML](acuan-Database-v1.2-Night-1366.png) · [Vue 2.34](database-1366.png) |
| backup | [HTML](acuan-Backup-v2-Night-360.png) · [Vue 8.89](backup-360.png) | [HTML](acuan-Backup-v2-Night-768.png) · [Vue 4.23](backup-768.png) | [HTML](acuan-Backup-v2-Night-1366.png) · [Vue 2.93](backup-1366.png) |
| pengaturan | [HTML](acuan-Settings-v2-Night-360.png) · [Vue 4.19](pengaturan-360.png) | [HTML](acuan-Settings-v2-Night-768.png) · [Vue 3.08](pengaturan-768.png) | [HTML](acuan-Settings-v2-Night-1366.png) · [Vue 2.31](pengaturan-1366.png) |
| file | [HTML](acuan-file-360.png) · [Vue 11.22](file-360.png) | [HTML](acuan-file-768.png) · [Vue 6.03](file-768.png) | [HTML](acuan-file-1366.png) · [Vue 5.68](file-1366.png) |
| storage | [HTML](acuan-storage-360.png) · [Vue 8.7](storage-360.png) | [HTML](acuan-storage-768.png) · [Vue 5.86](storage-768.png) | [HTML](acuan-storage-1366.png) · [Vue 5.92](storage-1366.png) |
| custom | [HTML](acuan-Custom-Install-v2-Night-360.png) · [Vue 14.31](custom-360.png) | [HTML](acuan-Custom-Install-v2-Night-768.png) · [Vue 7.6](custom-768.png) | [HTML](acuan-Custom-Install-v2-Night-1366.png) · [Vue 4.55](custom-1366.png) |
| terminal | [HTML](acuan-Terminal-Server-v2.1-Night-360.png) · [Vue 2.32](terminal-360.png) | [HTML](acuan-Terminal-Server-v2.1-Night-768.png) · [Vue 1.11](terminal-768.png) | [HTML](acuan-Terminal-Server-v2.1-Night-1366.png) · [Vue 0.4](terminal-1366.png) |

## Tinjauan langsung

Glass mempertahankan susunan panel dan judul pada empat keadaan. Dashboard memakai waktu dan sistem lab. Isi kartu berubah dengan perangkat. Pada lebar 360 px, katalog Vue menampilkan Detail dan belum ada hasil pemeriksaan, sedangkan contoh memiliki status terpasang dan pembaruan. Pada Custom, contoh memakai ikon Navidrome, pemilih layanan dan ringkasan sumber daya. Vue membuka formulir kosong dengan tab manual dan impor serta peringatan prasyarat. Menyalin data contoh akan menyamarkan perbedaan itu.

Container, database, Files, Storage dan Backup membutuhkan pembandingan tambahan dengan isi layanan dan volume yang sama. Terminal masih memerlukan keyboard Android. Uji ini belum mencakup seluruh modal, fokus, transisi, Aplikasi v9 dan Deploy v6 sebagai layar terpisah. Berkas arsip tambahan hanya dokumentasi acuan. Tidak ada klaim paritas penuh.

Ulangi dari akar proyek dengan Chromium, Pillow dan Playwright menggunakan `HL_CAPTURE=docs/visual-v48 python3 tests/e2e/visual41.py`. Gunakan folder baru jika bukti lama perlu disimpan.
