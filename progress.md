# Home Labs · Catatan kelanjutan

## LANJUTKAN DI SINI

| Penanda | Posisi terakhir |
|---|---|
| Tahap | Rilis GitHub v1.1.24 · build internal 135 · 25 Desember 2026 |
| Fitur aktif | Video player Layar Rumah desain player.html pemilik: pure ikon tengah, auto-hide, fullscreen Android miring, panel episode berikutnya/film acak. |
| Status | [TASKS.md](TASKS.md), [UJI-v135](docs/UJI-v135.md), [UJI-v134](docs/UJI-v134.md), [UJI-v133](docs/UJI-v133.md), [UJI-v132](docs/UJI-v132.md), [UJI-v131](docs/UJI-v131.md), [UJI-v130](docs/UJI-v130.md), [UJI-v129](docs/UJI-v129.md), [UJI-v128](docs/UJI-v128.md), [UJI-v127](docs/UJI-v127.md), [UJI-v126](docs/UJI-v126.md), [UJI-v125](docs/UJI-v125.md), [UJI-v124](docs/UJI-v124.md), [UJI-v123](docs/UJI-v123.md), [UJI-v122](docs/UJI-v122.md), [UJI-v121](docs/UJI-v121.md), [UJI-v120](docs/UJI-v120.md), [UJI-v119](docs/UJI-v119.md), [UJI-v118](docs/UJI-v118.md), [UJI-v117](docs/UJI-v117.md), [UJI-v116](docs/UJI-v116.md), [UJI-v115](docs/UJI-v115.md), [UJI-v114](docs/UJI-v114.md), [UJI-v113](docs/UJI-v113.md), [UJI-v112](docs/UJI-v112.md), [NATIVE](docs/NATIVE.md). |
| Terakhir selesai | v135: FileBrowser Quantum folder data dibuka 0777 tidak bergantung ACL uid 1000 (simulasi Docker nyata image terpin: tanpa ACL gagal config tidak terbaca persis pemilik, folder terbuka sehat health 200), sebab asli log container tampil di terminal instalasi dengan kata sandi disaring. v134: Vaultwarden bisa dipakai lokal, proxy Visit khusus Vaultwarden HTTPS sertifikat lokal Home Labs (CA state panel kunci 0600 dipakai ulang, SAN IP LAN+localhost), Visit menunjuk https://IP-lokal:port, panduan peringatan sertifikat sekali di catatan form; FileBrowser Quantum deploy menulis config.yaml server.sources /folder dan readiness /health, akar Layanan belum siap.  v133: Vaultwarden kata sandi admin dari form, folder sisa gagal dipindah supaya bisa pasang ulang. v132: loop trafik tunnel klien Network Server diputus akarnya (Table/FwMark config impor dibuang dan config tersimpan disanitize ulang tiap connect, route host endpoint dipin lewat gateway asal bila tercakup AllowedIPs dan dicabut saat berhenti, pin OpenVPN dilewati bila default route lewat tunnel lain) plus pengaman loop mematikan tunnel otomatis bila unggah meledak tanpa unduhan dua jendela berturut-turut dan menghapus penanda aktif. v131: Network Server import WireGuard/OpenVPN konek nyata (installer+panel memasang wireguard-tools/openvpn, tunnel klien lewat execPriv sudo -n, error asli tampil tidak kosong) dan katalog semua aplikasi tombol Pasang nyata (digest bawaan default aktif tanpa HL_CATALOG, alasan terblokir spesifik). v130: Network Server khusus konek dipisah jelas dari VPN Manager di katalog (nama Network Server, port bawaan 8788, biner wgdash vs rumah-vpn, tes anti-tertukar) dan FileBrowser Quantum open source gratis masuk katalog Berkas (Docker stable terpin digest, port 80, data /home/filebrowser/data, berkas /folder, kata sandi admin dari form). v129: nama tampil VPN Manager diseragamkan di login dan dashboard. v128: player dropdown setting menyatu tanpa popup, switch Putar terus menerus, tombol kembali selalu tampil saat play, sambungan video-panel bawah rata tanpa lengkungan. v127: fullscreen player HTTP LAN fallback landscape CSS diputar 90 derajat tanpa pesan tidak didukung, tombol Acak lagi dihapus. v126: player Layar Rumah pure ikon auto-hide, seek ketuk dua kali, geser kecerahan/volume, fullscreen landscape, mode Fit/Fill/Stretch/Crop, panel episode berikutnya/film acak, tata letak Android/tablet/desktop. v125: deploy membuka ufw/firewalld/nftables/iptables port aplikasi (komentar homelabs, tujuan IP LAN, idempoten, instalasi lama dibuka saat panel mulai), gagal deploy ditutup lagi; katalog aplikasi terpasang ada Lepas aplikasi (data tetap, folder .dilepas) dan Hapus permanen (data terhapus) dengan konfirmasi ketik nama terikat mode, native bisa dilepas/dihapus, firewall ditutup. v123: build image Layar Rumah di luar batas container, serial hemat memori, sebab error asli, source.go backend File Manager ditambahkan. v121: menu Keluar akun keluarga Layar Rumah dan tombol Perbarui aplikasi untuk rebuild image lokal tanpa menghapus data. |
| Sebelumnya | v1.1.9: form install Layar Rumah meminta nama pengguna keluarga secara jelas (bawaan keluarga, boleh diganti, APP_USER, ringkasan menampilkan nama login); login nyata keluarga 200, salah 401, pilihan 200. |
| Sebelumnya | v119: Visit Projek, identitas aktivitas katalog, CPU dua sampel Docker. |
| Sebelumnya | v1.1.7: perbaikan pemeriksaan kesehatan Layar Rumah pada image Debian. |
| Sebelumnya | v1.1.6: akses Qucloud HTTP LAN, pemulihan instalasi setelah diminimalkan, riwayat gabungan dan status aktif native. |
| Sebelumnya | v1.1.5: form install Qucloud ada field path storage lokal opsional, kosong bawaan folder instalasi, terisi folder beserta subfolder objects/.uploads dibuat otomatis, migrasi .qcmig memindahkan storage hasil restore ke path pilihan. Sebelumnya v1.1.4: kartu daya hanya ikon petir + "Daya" + Watt, preset mini PC chassis_type 35/CPU seri T base 5 W efisiensi 87%. Sebelumnya v1.1.3: grafik jaringan kontinu tidak putus/reset, kartu daya polos tanpa ikon listrik dengan estimasi dinding jujur (psys tanpa base dobel; package+DRAM + base preset dibagi efisiensi PSU), ikon notifikasi profesional. Sebelumnya v1.1.2: aplikasi Docker Layar Rumah di katalog (source tertanam, image dibangun lokal saat pemasangan, form kata sandi keluarga+admin berbeda min 8, folder media HOME hanya-baca, logo asli); daya total asli (RAPL psys, atau package+DRAM, sensor board, baterai) di strip full-width bawah vital; ikon tema light dihapus (Night saja); notifikasi badge + dropdown daftar rapi. Sebelumnya: install.sh membuat `/HOME/Files`, mendaftarkan HOME sekali (verifikasi penanda lama, sebagian ditolak aman), menjalankan layanan dengan `-files`, memuat `drivetemp`; monitor menampilkan suhu drive hwmon drivetemp/NVMe; kartu Drive di Storage Manager yang partisinya terdaftar membuka Files. Installer dijalankan nyata di mesin sesi: HOME terdaftar, rerun idempoten, layanan aktif. Lanjutan: install.sh memasang dependensi apt (docker.io, Compose, util-linux, iproute2, curl, ca-certificates; HL_NO_DOCKER/HL_SKIP_DEPS untuk melewati), menjalankan docker, membuka port panel di ufw/firewalld aktif hanya ke alamat bind, menulis HL_DOCKER_SOCKET dan HL_CONTAINER_SHELL=1 pada unit; socket() kini juga menemukan /run/docker.sock sistem. Berikutnya: daya RAPL paket CPU (powerW) tampil di vital Suhu CPU beserta estimasi biaya harian tarif R-1 1300/2200 VA; SMART/kesehatan dan suhu drive dari smartctl (USB lewat sat) di tab Drive tanpa menu baru, probe latar dengan cache; ikon Files per jenis (pdf/gambar/video/audio/teks/arsip). Keputusan pemilik lokal: Files browse=1 menjelajahi akar volume terdaftar dengan salin/pindah/unggah (POST files/upload|copy|move, kontrak 122 rute), folder privat panel tetap dikunci; drive DATA mesin sesi didaftarkan sebagai volume data. | |
| Langkah berikutnya | Verifikasi login pemilik di panel produksi untuk kartu Storage, Files dan terminal container, bukti fisik/ARM64, suhu drive di perangkat sasaran, paket .qcmig produksi dengan passphrase pemilik, akun eksternal. Lihat sisa di UJI-v110. |
| Berkas utama | internal/httpapi/{layarrumah,fleet,routes}.go, internal/httpapi/layarrumah/frontend/src/{Family,Profiles,ui}.tsx, web/src/Modules.vue. |
| Berkas sebelumnya | internal/httpapi/layarrumah.go, layarrumah113_test.go, versi panel, installer dan Modules.vue. |
| Berkas sebelumnya | internal/httpapi/{native,nativeactivity,qucloudproxy,docker}.go, web/src/{Modules.vue,InstallProgress.vue,events.ts,controls.js}, install.sh. |
| Berkas sebelumnya | install.sh, internal/monitor/{drives.go,linux.go,drives_temp_test.go,power_test.go}, internal/httpapi/{browse.go,browse_test.go,server.go,docker.go,recipes104_test.go,v61c_test.go,integration_test.go}, web/src/{controls.js,events.ts,components/Resources.vue,dashboard.css}, MULAI.md, internal/httpapi/{native.go,qucloudproxy.go,native109_test.go}, cmd/homelabs/main.go, native/vpnmanager/{guard.go,wg.go,ovpn.go,openvpn-server.conf.example}, native/networkserver/{external.go,main.go,index.html}, docs/NATIVE.md, docs/UJI-v109.md. |
| Verifikasi | v121: Layar Rumah asli login keluarga 200, logout 204, cookie lama 401, login ulang 200; Chromium klik Keluar HP kembali login dan API 401; TestLayarRumahLogoutKeluarga121 + TestLayarRumahUpdate121 lulus. Sebelumnya v113: go vet + go test ./... penuh PASS, frontend build PASS, cek-komentar 433 berkas 0 komentar; Layar Rumah frontend+backend build nyata, biner jalan login keluarga/admin 200, compose config PASS; visual dashboard demo desktop/mobile + dropdown. Container Docker tidak bisa dieksekusi di VM sesi (setns ditolak), build image nyata menunggu server pemilik. Sebelumnya: Frontend build PASS; go vet ./... PASS; go test ./... penuh PASS dan native PASS sesudah adaptasi dua tes socket pada host ber-Docker; cek live mesin sesi: sda SATA SSD terbaca 48°C lewat drivetemp; install.sh nyata PASS dua kali (kedua idempoten), penanda HOME cocok, ExecStart memakai -files, HTTP 303. Docker 26.1.5 + Compose 2.26.1 terpasang lewat installer, instance uji terautentikasi terpisah: login, containers, drives (48°C), apps, deployments, events PASS; terminal lokal 403 by design pada layanan root. Berikutnya: frontend build PASS; go test -race monitor PASS termasuk TestParseSmart dan TestPowerRAPL; instance uji terautentikasi: drives menampilkan sda Sehat 48°C dan sdb USB Sehat 35°C lewat smartctl sat, events powerW naik sesudah sampel pertama. Berikutnya: TestBrowseFiles dan TestInventory (122 rute) PASS, go test httpapi penuh PASS, frontend build PASS; roots produksi terbaca home+data dengan database terkunci, drive-data bertahan sesudah install.sh. | |
| Kendala | Build image Layar Rumah perlu internet saat pemasangan dan belum terbukti di server fisik; daya total seakurat sensor (tanpa psys, disk/PSU/kipas di luar package+DRAM tidak terukur). Bukti fisik, akun eksternal, migrasi produksi oleh pemilik. wgdash klien/import saja. Daya RAPL hanya paket CPU, bukan total tembok; estimasi biaya memakai tarif R-1 1300/2200 VA nasional Q4 2026 sebagai asumsi. Terminal lokal hanya untuk panel non-root dengan akun PTY terpisah; layanan sistem root menolaknya. Browse Files dibatasi volume terdaftar dan folder privat panel tetap dikunci; filesystem root "/" dan direktori state panel tidak diekspos. Lalu lintas lama tetap baca-saja /HOME/Files. | |

## Posisi v51

| Penanda | Posisi terakhir |
|---|---|
| Tahap | v51 · 22 Desember 2026 · integrasi dari v50 |
| Status | Paket uji. [Audit](docs/AUDIT-FITUR-v51.md), [API](docs/CAKUPAN-v51.md), [uji](docs/UJI-v51.md), [performa](docs/PERFORMA-v51.md), [visual](docs/visual-v51/README.md). |
| Terakhir selesai | Pemulihan draf pra-eksekusi, pencocokan ID job dengan instalasi, pemberitahuan dan tes putus jaringan di dua VM. |
| Langkah berikutnya | [30 paket](docs/SISA-PEKERJAAN-v51.md). Utamakan pemulihan Immich dan Paperless, konflik NAS dan pengujian di perangkat fisik. |
| Berkas utama | internal/files, internal/monitor, internal/httpapi, web/src, tools/install.py, tests/e2e |
| Verifikasi | Periksa UJI-v51 untuk hasil dan batas. Simpan ZIP asli v50 untuk uji upgrade. |
| Kendala | Uji VM AMD64 tercatat di UJI-v51. Kredensial eksternal, mesin ARM fisik, UPS dan Android belum tersedia. |

## Posisi v50

| Penanda | Posisi terakhir |
|---|---|
| Tahap | v50 · 22 Desember 2026 · integrasi dari v49 |
| Status | Paket uji. [Audit](docs/AUDIT-FITUR-v50.md), [API](docs/CAKUPAN-v50.md), [uji](docs/UJI-v50.md), [performa](docs/PERFORMA-v50.md), [visual](docs/visual-v50/README.md). |
| Terakhir selesai | Dua sisi pertukaran, socket Docker khusus, batas per layanan, 12 bukti API, enam mesin database. |
| Langkah berikutnya | [30 paket](docs/SISA-PEKERJAAN-v50.md). Utamakan interupsi deploy, NAS, restore vendor dan modal. |
| Berkas utama | internal/files, internal/monitor, internal/httpapi, web/src, tools/install.py, tests/e2e |
| Verifikasi | Periksa UJI-v50 untuk hasil dan batas. Simpan ZIP asli v49 untuk uji upgrade. |
| Kendala | Uji VM AMD64 tercatat di UJI-v50. Kredensial eksternal, mesin ARM fisik, UPS dan Android belum tersedia. |

## Posisi v49

| Penanda | Posisi terakhir |
|---|---|
| Tahap | v49 · 22 Desember 2026 · integrasi dari v48 |
| Status | Paket uji. [Audit](docs/AUDIT-FITUR-v49.md), [API](docs/CAKUPAN-v49.md), [uji](docs/UJI-v49.md), [performa](docs/PERFORMA-v49.md), [visual](docs/visual-v49/README.md). |
| Terakhir selesai | Paginasi terurut, Custom beberapa bind, sesi, profil database, installer dan rollback biner. |
| Langkah berikutnya | [30 paket](docs/SISA-PEKERJAAN-v49.md). Utamakan restore vendor, pemadaman, endpoint tanpa bukti dan perbandingan modal. |
| Berkas utama | internal/files, internal/monitor, internal/httpapi, web/src, tools/install.py, tests/e2e |
| Verifikasi | Periksa UJI-v49 untuk hasil dan batas. Simpan ZIP asli v48 untuk uji upgrade. |
| Kendala | VM lengkap belum diuji ulang. Kredensial eksternal, mesin ARM fisik, UPS dan Android belum tersedia. |

## Posisi v48

| Penanda | Posisi terakhir |
|---|---|
| Tahap | v48 · 21 Desember 2026 · pemulihan, konektivitas dan pengujian lintas modul |
| Status | Paket uji. [Modul](docs/AUDIT-FITUR-v48.md), [118 operasi](docs/CAKUPAN-v48.md), [uji](docs/UJI-v48.md), [performa](docs/PERFORMA-v48.md), [visual](docs/visual-v48/README.md). |
| Terakhir selesai | Files per halaman, beberapa layanan di Custom, restore aplikasi dan SQLite asinkron, impor latar, ACL Redis, deteksi restart dockerd, upgrade asli v47. |
| Langkah berikutnya | [30 pekerjaan](docs/SISA-PEKERJAAN-v48.md). Utamakan restore Immich dan Paperless dengan pemeriksaan lewat API, pemadaman saat deploy dan pertukaran, validasi operasi positif dan paritas modal. |
| Berkas utama | internal/files/share.go, internal/httpapi/{epoch,boot,local,bundles,apprestore,redisacl}.go, web/src/Modules.vue, tests/{vm47,power48,nas48,sql48,e2e}, tools/install.py |
| Verifikasi | NFS dan SMB putus saat transfer, pemadaman QEMU, Docker dua layanan, enam mesin, 27 konfigurasi, 31 referensi, Chromium, AMD64 dan ARM64 emulasi. Rincian dan kegagalan di UJI-v48. |
| Kendala | Akun vendor, perangkat fisik, sertifikat LAN dan uji panjang belum tersedia. Seluruh operasi masih parsial menurut audit lengkap. |

## Hasil VM v45

Kedua instalasi pada data baru lulus tanpa restart manual, termasuk verifikasi API, unggah, pengolahan, unduh asli dan pelepasan terkonfirmasi. Immich lulus pada uji ulang terpisah dengan cache setelah proses VM awal terhenti. Uji berikutnya perlu memeriksa berkas media besar, model pembelajaran mesin dan pemulihan seluruh volume. Lihat [batas uji](docs/UJI-v45.md).

## Hasil VM v43

Immich lulus instalasi tanpa restart dari disk baru, empat layanan sehat, HTTP 200 dan pelepasan terkonfirmasi. Paperless-ngx lulus tanpa restart pada data baru, tiga layanan sehat, HTTP 200 dan pelepasan terkonfirmasi. Total bukti pasang dan lepas 25 dari 27 resep lintas v41–v43. Lihat [laporan v43](docs/UJI-v43.md) untuk pemisahan percobaan, kondisi awal dan batas verifikasi.

## Riwayat VM v42

Immich gagal pada percobaan pertama karena DNS dan pada percobaan kedua saat pemeriksaan awal. Setelah waktu inisialisasi diperpanjang, VM berhenti sebelum pengujian selesai. Disk yang sama dibuka kembali dan Compose dijalankan manual dengan --pull never --no-recreate. Proses API keluar dengan kode 1 pada akses ke tabel futo_backups_jobs yang tidak ada. Tidak ada perubahan skema manual. Pada boot berikutnya migrasi bawaan FUTO Backups berhasil, Immich 4.0.0 membuka port 2283 di container dan keempat layanan berstatus healthy bersamaan. Akses dari klien LAN belum diuji. Compose down berhasil. Siklus tanpa interupsi hingga uninstall melalui panel masih perlu diuji. Paperless-ngx selesai migrasi dan pembuatan administrator, tetapi masa awal 240 detik beserta percobaan tambahan habis sebelum layanan web siap dalam emulasi. Setelah boot ulang manual tiga layanan sehat. HTTP internal mengembalikan 200. Compose down berhasil. Masa awal di resep akhir menjadi 480 detik. Pemeriksaan HTTP tetap diwajibkan. Perubahan ini lulus validasi Compose, belum diulang dari volume kosong hingga uninstall melalui panel.

## Peta pekerjaan

- [x] Acuan Dashboard, Files dan Storage Manager terkumpul di HTML Android.
- [x] Autentikasi Glass v5, Katalog v10.3, Deploy v6, Custom Install v2, Container v2.3, Database v1.2, Terminal v2.1, Backup v2 dan Settings v2 terdokumentasi.
- [x] Standar penamaan Opsi B dengan awalan `/_core/` disetujui. Router v33 mencakup 118 pasangan metode dan jalur.
- [x] Fondasi web dan Dashboard Vue dengan data demo terpisah.
- [x] Layanan Go, aset dan autentikasi lokal dengan akun persisten.
- [x] TOTP, ganti kata sandi dan pencabutan sesi.
- [x] Passkey dengan localhost dan autentikator virtual.
- [ ] Validasi passkey perangkat fisik dan HTTPS LAN.
- [x] Monitoring Linux dan SSE dasar, kapasitas HOME dan Files terbatas.
- [x] Beberapa volume terdaftar untuk kapasitas, Files dan backup SQLite.
- [ ] USB fisik, volume gabungan dan integrasi aplikasi lintas drive.
- [x] Fondasi Docker, SQLite, Terminal, backup SQLite dan Pengaturan.
- [ ] Fungsi produksi lengkap sesuai inventaris dan panduan.
- [ ] Pengujian Android, desktop, Armbian ARM64 dan pemulihan listrik.
- [ ] Verifikasi systemd pada perangkat sasaran dan pembaruan versi.

## Cara memperbarui

Pertahankan satu penanda utama di atas. Ganti isinya sesuai keadaan aktual, lalu tambah satu entri riwayat per tahap atau serah terima. Catat perubahan pengguna yang relevan. Tandai pekerjaan parsial dan pengujian yang belum dijalankan. Jangan mencatat kata sandi, token atau kunci privat. Ikuti [aturan kerja](docs/ATURAN-KODE.md). Dua sidik di akhir diperbarui oleh alat.

## Riwayat

- 25 Desember 2026 · v122: Menu Tambah Video Layar Rumah terhubung ke HOME dan volume terdaftar tanpa symlink atau jalur privat. Go, Vue, Docker/MP4 uji, Chrome 320–1920, HP/desktop lulus. Hasil server fisik belum diuji.

- 25 Desember 2026 · v121: menu Keluar keluarga Layar Rumah dan Perbarui aplikasi. Login/logout nyata, Chromium desktop/HP, tes update panel, build frontend panel dan Layar Rumah lulus. Build image pada server pemilik tertunda.

- 25 Desember 2026 · v119: Go test, vet, build Vue dan aktivitas Chromium simulasi lulus. Docker AMD64 mendeteksi 0% saat idle. Uji login LAN lain dan ARM64 fisik tertunda.

- 25 Desember 2026 · v118: pemeriksaan HTTP Layar Rumah melalui Bash. Go, build Vue, Compose nyata dan status healthy lulus. Uji login dan ARM64 fisik tertunda.

- 25 Desember 2026 · v117: Qucloud LAN dan aktivitas deploy native. Uji Go terarah, build Vue dan dua arsitektur, simulasi Chromium serta verifikasi LAN dari server lulus. Uji login pemilik dan perangkat LAN kedua tertunda.

- Rilis v1.1.0 · install.sh, tools/release.sh, README dan workflow memakai versi semantik. Uji sintaks, penolakan tag berbeda, ZIP, arsitektur ELF dan checksum lokal lulus. Publikasi dan unduhan publik perlu diverifikasi setelah push. Berikutnya v1.1.1.

- v111 lanjutan · 25 Desember 2026 · Persiapan GitHub: repo git lokal commit 62bf02c + tag v111, remote origin fiqulone/Home-Labs, tools/release.sh membuat zip amd64/arm64 + SHA256SUMS (teruji lewat HL_PACKAGE dan unduhan HL_RELEASE_BASE via stdin), workflow release.yml pada tag v*, default HL_RELEASE_BASE di install.sh menunjuk release repo. Push menunggu login gh pemilik (interaktif browser); sesudah push tag, workflow membuat rilis.
- v111 lanjutan · 25 Desember 2026 · Mount permanen drive data mesin sesi: entri fstab UUID sdb1 ke jalur yang sama /media/kangqull/DATA (nofail, uid/gid 1000), unit generator fstab aktif, registrasi volume data tetap sah tanpa daftar ulang (panel: data Tersedia 500105736192 byte). Dibuktikan dengan reboot nyata 25 Des 2026 16:04: pencatat boot sementara menulis DATA terpasang pada uptime 17 detik, homelabs+docker active, panel 303; sesudahnya volume home dan data keduanya Tersedia, pencatat dilepas.
- v111 lanjutan · 25 Desember 2026 · Files browse volume terdaftar (browse=1): daftar/pratinjau/unduh akar HOME dan drive terdaftar, POST upload/copy/move dengan folder privat terkunci dan anti-timpa, UI tombol Unggah/Tempel dan aksi Salin/Pindah per baris; kontrak API 121 rute. Drive DATA (/media/kangqull/DATA) didaftarkan sebagai volume data di mesin sesi. Lalu lintas lama Files tetap baca-saja.
- v111 lanjutan · 25 Desember 2026 · Daya CPU RAPL di dashboard (vital Suhu CPU: watt + estimasi Rp/hari tarif R-1 1300/2200 VA Q4 2026, label paket CPU saja), SMART dari smartmontools pada kartu Drive (sda Sehat 48°C, sdb USB via sat Sehat 35°C di mesin sesi; probe latar cache 5 menit agar probing USB lambat tidak menahan storage), ikon Files per ekstensi (pdf/gambar/video/audio/teks/arsip). Files tetap baca-saja /HOME/Files; akses root penuh dan upload/copy/pindah tidak ditambahkan.
- v111 lanjutan · 25 Desember 2026 · Dependensi otomatis di install.sh sistem: apt memasang Docker Engine + Compose + util-linux/iproute2/curl/ca-certificates, docker dijalankan dan ditunggu socketnya, port panel dibuka di ufw/firewalld aktif hanya ke bind, unit menulis HL_DOCKER_SOCKET=/run/docker.sock dan HL_CONTAINER_SHELL=1; socket() menemukan /run/docker.sock setelah env dan rootless. Dua tes socket disesuaikan untuk host ber-Docker. Terpasang nyata di mesin sesi (Docker 26.1.5, Compose 2.26.1); instance uji terautentikasi: containers/drives/apps/events PASS, terminal lokal 403 by design pada panel root. go test ./... penuh dan native PASS.
- v111 lanjutan · 25 Desember 2026 · Storage HOME otomatis di install.sh (buat /HOME/Files, register/verify sekali, layanan -files, HL_HOME/HL_NO_FILES), suhu SSD/HDD dari hwmon drivetemp/NVMe pada drives, kartu Drive terdaftar bisa dibuka ke Files. Terpasang dan terverifikasi di mesin sesi (sda 48°C); drive USB dan SMART tetap tidak tersedia tanpa sensor kernel. Program manual tetap tidak membuat volume.
- v109 · 25 Desember 2026 · Perbaikan FAIL Oracle v108 (UI Qucloud proxy port pilihan, .env fresh+export, SSRF resolusi DNS, metering VPN sebelum cabut, template OpenVPN+OVPN_SUBNET+guard prefix instance, external-down konfirmasi/allowlist, label wgdash klien/import). Tes asli Oracle UI/login/TOTP/file/export PASS. Lihat docs/UJI-v109.md.

- v107 final: prom.txt memuat langkah untuk dua tes Qucloud asli. Hasil tetap 107/109 SKIP terverifikasi terpisah. Arsip awal dipertahankan.

- Lanjutan v107: PostgreSQL 21, MariaDB 9 dan MongoDB 10 lulus, Redis ACL, terminal turunan, NFS101, simulasi Nginx Proxy Manager dan streaming berhasil. Harness: tests/emu102/db107.py, vendor_guest.py, tests/emu105/nfs105_kernel_emu.py dan tests/vm50.
- Lanjutan v107: vm107-before dan vm107-exchange lulus. db107.py dan postgres44.py menguji ACL Redis dengan aclfile, pratinjau PostgreSQL serta retensi, semuanya lulus. native98_test.go menggunakan sandi acak dan membatasi keluaran saat gagal. Vet dan Go lokal lulus, dua tes Qucloud asli tetap SKIP.
- Lanjutan v107: vm107-system3 dan vm107-installed51 lulus. PTY UID 1002, restart dan shutdown pada dua boot VM, serta pemulihan instalasi dan penghapusan dalam tiga boot. Hak daya produksi dan live-restore Docker rootless tetap terpisah.
- Lanjutan v107: moved99-107b lulus untuk pemindahan dan pemulihan Paperless dengan dokumen teks, PostgreSQL dan Redis di guest. API Docker tiruan; gambar OCR tidak disertakan dalam putaran pindah folder.
- Lanjutan v107: TestBeforeMetadata53 lulus sesudah pemutusan dan boot kedua. Browser PostgreSQL dan Redis mencapai pemeriksaan ACL; mode edit perlu HL_REDIS_ACL=1 di proses panel uji. Pengulangan dijadwalkan di db107.py.
- Lanjutan v107: unit107-1 lulus lima tahap installer pada systemd pengguna di VM AMD64. Layanan dihentikan sebelum penggantian biner. HTTP, identitas biner dan keutuhan penanda volume lulus.
- Lanjutan v107: local107-4 lulus 10 pengulangan terminal sesudah transisi UID serta proses turunan, ACL Redis dan subtes Nginx Proxy Manager. TestEngines PostgreSQL 16 dan Redis lulus dengan ekspor dan pemulihan aktif di engines107-3. Pengulangan 21 tes PostgreSQL juga lulus.
- Lanjutan v107: power107-2 lima boot lulus, MariaDB lulus ulang seluruhnya, manifest registry vendor lulus. Uji konflik WS/WSS di boot_test.go lulus 10 kali dengan -race. Tes daya systemd mendapat 503 dan ekspor Paperless gagal; keduanya diuji ulang di guest.
- Lanjutan v107: -race modul utama 353 PASS, 109 SKIP, 0 FAIL; native 6/6. Streaming dan browser dengan -race lulus terpisah sesudah batas waktu khusus Chromium 35 detik. Putaran normal volume41 tetap lulus pada 6,5 detik per langkah.
- Lanjutan v107: MySQL 8.4 tujuh tes lulus di guest vendor. Upgrade41 dengan akun dan preferensi, tiga tab SSE, engine58 tiruan serta gabungan volume41 dan panel80 lulus. db107.py mode browser menyiapkan PostgreSQL dan Redis sementara dalam guest dengan port loopback khusus tes.
- Lanjutan v107: 192 pemeriksaan lebar layar serta panel, panel67, panel81, panel83 dan passkeys lulus di Chromium. Mode HL_BROWSER80 memakai volume sementara. Mode HL107_INSTALL menguji instalasi, aktivasi unit, upgrade, rollback dan pelepasan di guest systemd.
- Lanjutan v107: NFSv3 47/47. Kedua subtes TestLab35SQL lulus terpisah. db107.py memakai setpriv eksplisit untuk PostgreSQL. Tes terminal kini memeriksa UID proses aktif dan diulang sepuluh kali di guest.
- Lanjutan v107: tests/vm50/pair.py lulus tujuh eksekusi NFS 4.2 dan SMB 3.0 di dua VM. Browser dengan 99.999 berkas, HTTPS, 118 rute API, lima tes Docker dan pemutusan saat pull lulus.
- Lanjutan v107: `TestRootlessGuest107` memeriksa pemulihan otomatis via recoverBoot dan status layanan nonaktif. Mode penyimpanan lulus dua kali. Daftar SKIP diperbarui.
- Sesudah paket v107: restart penuh biasa dengan start manual 17/17, daemon saja 17/17, layanan penuh live-restore 15/17. Tes socket kembali lulus. Tidak ada perubahan arsip.
- v107: Compose 25/25, NFS 44/44, Kerberos sec=krb5p dan verifikasi SHA-256 lulus. NAS lokal 30 kali per tes. Redis offline, Paperless OCR dan persistensi sesudah restart lulus. Docker 23/23 berlabel v107 termasuk Vaultwarden dan enam pengulangan; tabel per ID di UJI-v107. Rootless khusus restart dockerd dengan RootlessKit tetap aktif dan pelepasan port uji: 17/17 dua kali. Restart layanan penuh masih gagal pada exec dan HTTP. Perincian di docs/UJI-v107.md.

- v106 · 24 Desember 2026 · Build nyata pertama (frontend, vet, test penuh), 3 fix akar dari test merah, biner amd64/arm64+hash, installer kenal v105 build nyata, v103/v104 jujur tak direproduksi. Lihat docs/UJI-v106.md.

- v105 · 24 Desember 2026 · Skenario guest NFSv3 UDP/NLM/KRB5 + audit akhir. Lihat docs/UJI-v105.md.

- v104 · 24 Desember 2026 · Pull retry, statistik rootless, socket sesi-user. Lihat docs/UJI-v104.md.

- v103 · 24 Desember 2026 · Akar resep gagal v102 (grant uid data, healthcheck MySQL/MongoDB, retry probe). Lihat docs/UJI-v103.md.

- v102 · 24 Desember 2026 · Resep vendor panel guest, NFSv3/rpcbind, rootless uid non-root. Lihat docs/UJI-v102.md.

- v101 · 23 Desember 2026 · Docker+Compose guest, mount kernel NFS/SMB, live-restore dockerd. Lihat docs/UJI-v101.md.

- v98 · 23 Desember 2026 · Bukti eksternal VM: Qucloud asli .qcmig migrasi/fresh lewat HomeLabs, Paperless OCR + Nextcloud WebDAV container nyata. Lihat docs/UJI-v98.md.

- v97 · 23 Desember 2026 · Audit akhir lokal: PostgreSQL SELECT PUBLIC large object/sequence dan startNative tanpa instance kedua. Lihat docs/UJI-v97.md.

- v96 · 23 Desember 2026 · Edit jadwal nonaktif tanpa sumber dan kredensial OpenVPN native lama. Lihat docs/UJI-v96.md.

- v95 · 23 Desember 2026 · Files nama non-UTF8 dan PostgreSQL SELECT PUBLIC kolom/default. Lihat docs/UJI-v95.md.

- v94 · 23 Desember 2026 · Backup aplikasi nama backslash dan PostgreSQL SELECT PUBLIC. Lihat docs/UJI-v94.md.

- v93 · 23 Desember 2026 · Body TOTP lambat dan backup nama backslash. Lihat docs/UJI-v93.md.

- v92 · 23 Desember 2026 · Nama backslash Files dan body login passkey lambat. Lihat docs/UJI-v92.md.

- v87 · 23 Desember 2026 · Dump Redis kosong ditolak dan prompt TOTP tidak mengunci. Lihat docs/UJI-v87.md.

- v86 · 23 Desember 2026 · Penanda jadwal SQLite anti-yatim dan pemeriksaan update pin legacy. Lihat docs/UJI-v86.md.

- v85 · 23 Desember 2026 · Cadangan kapasitas backup dan laporan image Engine gagal. Lihat docs/UJI-v85.md.

- v84 · 23 Desember 2026 · Retensi target dijeda dan hitungan sesi kedaluwarsa. Lihat docs/UJI-v84.md.

- v76 · 23 Desember 2026 · PostgreSQL hak baca dan registrasi HOME. Lihat docs/UJI-v76.md.

- v75 · 23 Desember 2026 · MySQL 8 editor dan registrasi volume. Lihat docs/UJI-v76.md.

- v70 · 23 Desember 2026 · Redis konsisten sesudah balapan admin, monitor/SSE tahan sumber hilang dan churn tab. Rincian docs/UJI-v70.md.

- v69 · 23 Desember 2026 · Revision preferensi, pesan 409 UI, rekonsiliasi eksternal Docker dan socket hilang. Rincian docs/UJI-v69.md.

- v66 · 23 Desember 2026 · Mongo indeks/validator dump-restore, interupsi insert, BSON, editor read/readWrite, PG PUBLIC fail-closed. Rincian docs/UJI-v66.md.

- v63 · 23 Desember 2026 · Sesi MongoDB, grant parsial database, HL_POWER/HL_HOSTNAME installer opt-in, fault autentikasi NAS, cache sharedStorage. Rincian dan sisa di TASKS.md dan docs/UJI-v63.md.

- v55 · 23 Desember 2026 · Tegakkan stop saat boot, retry start, adopsi salinan NAS, sapu staging, catat replica gagal. Lihat docs/UJI-v55.md.

- v54 · 23 Desember 2026 · Jalur hapus aplikasi pra-metadata, jurnal removing, retry uninstall sebagian, NAS penuh dan identitas volume. Lihat docs/UJI-v55.md.

- v56 · 23 Desember 2026 · Immich dihapus, Qucloud+Network Server native, mount lepas, SQLite FK. Lihat docs/UJI-v56.md.

- v57 · 23 Desember 2026 · Versi satu sumber, lock PBKDF2, terminal/Engine, batal+retensi replica. Lihat docs/UJI-v57.md.

- v56 · 23 Desember 2026 · Immich/WireGuard kontainer dihapus, Qucloud+Network Server native. Lihat docs/UJI-v56.md.

- v62 · 23 Desember 2026 · Adopsi replica lengkap, revoke sesi DB aktif, SSE bersama, katalog sekali-hitung, ikon rasio, gerbang daya, installer v61. Lihat docs/UJI-v62.md.
- v61 · 23 Desember 2026 · Residu temp luar state, sesi habis replikasi, kapasitas restore, epoch rootless, statistik/error bertipe, resume created/paused/hilang, installer v60. Lihat docs/UJI-v61.md.
- v60 · 23 Desember 2026 · Mount bersarang Files, SQLite kosong, deadline tulis, installer v59. Lihat docs/UJI-v60.md.

- v59 · 23 Desember 2026 · Paginasi Files, DSN SQLite, aktivitas daya, installer v58. Lihat docs/UJI-v59.md.

- v64 · 23 Desember 2026 · Mongo revoke kosong, PG default privileges/tipe, MySQL host lain/non-ASCII/konflik restore, retry bundle NAS. Lihat docs/UJI-v64.md.

- v65 · 23 Desember 2026 · PG large object, Redis ACL sebelum EXEC/FILE, retry bundle reconcile. Rincian docs/UJI-v65.md.

- v81 · 23 Desember 2026 · Escape pencarian modul, mountpoint drive. Lihat docs/UJI-v81.md.
- v80 · 23 Desember 2026 · e2e browser UI, ekspor yatim, urutan Files natural. Lihat docs/UJI-v80.md.
- v53 · 23 Desember 2026 · Uji pemulihan batas Docker dan deploy di QEMU, backup, empat mesin database serta Files pada data sementara. Rincian dan sisa di TASKS.md.

- v52 source agen · Tambah TASKS.md dengan 29 tugas terbuka dan ganti prompt lama dengan Prompt-Hemat-v53.txt. Tidak ada perubahan status pengujian aplikasi.
 
- v52 source ringan · Kode aplikasi sama dengan paket lengkap. Tambahan panduan, prompt, rincian kriteria dan skrip build dengan checksum lokal.
 
- v52 · Batas per layanan, kompatibilitas catatan lama, nilai slider dan ikon pada dashboard. Lihat docs/UJI-v52.md.

- v51 · Pemulihan deploy dan pengujian NAS. Lihat docs/UJI-v51.md.

- v50 · Uji QEMU daya, systemd, Docker, Custom, database dan dua sisi pertukaran. Lihat docs/UJI-v50.md.

- 22 Desember 2026 · v49. Integrasi dari ZIP v48, pengujian lintas modul dan upgrade. Lihat [laporan](docs/UJI-v49.md).

| Paket | Hasil |
|---|---|
| v27 | Terminal, Custom Install dan pemulihan listrik disetujui. |
| v28 | Backup v2 Night dan 18 endpoint tambahan dikunci. |
| v29 | Settings v2 Night dan 11 endpoint tambahan dikunci. |
| v30 | Aturan kode bersih dan kelanjutan AI ditambahkan. Dua skrip pemeriksaan tersedia di tools. Seluruh HTML acuan v29 dipertahankan. |
| v31 | Aplikasi lokal awal dan pengujian tersedia. Seluruh acuan v30 dipertahankan. |
| v32 | Modul awal untuk seluruh ikon dan inventaris API. Cakupan aktual dicatat di MULAI.md. |
| v33 | 68 rute tambahan dan pengujian integrasi. Cakupan fungsi tercatat di docs/CAKUPAN-v33.md. |
| v34 | Pemeriksaan boot, kontrol PTY, akun database dan jurnal. Migrasi volume v33 ada di MULAI.md. |
| v35 | Docker, MySQL dan MariaDB nyata di VM. Backup lintas volume dan uji pemadaman. |
| v36 | 27 templat, salinan NAS, backup lima mesin dan arsip berkas. Pengujian dan batas pemulihan tercatat di docs/UJI-v36.md. |
| v37 | Impor lima mesin, pengujian SMB dan pemadaman VM, persiapan katalog dan tinjauan di panel. |
| v38 | Pemeriksaan image, katalog dan laporan Docker. Uji SMB terautentikasi dan validasi pra-instalasi di VM. |
| v39 | Container, digest tambahan dan pengujian pemasangan hingga penghapusan melalui registry VM. |
| v40 | HTTPS, pengaturan persisten, installer dan uji transfer SMB terputus. |
| v41 | Pemantauan backup, pemeriksaan data dan volume, navigasi database, upgrade v40, pengujian dua arsitektur dan VM. |
| v42 | Uji 15 siklus vendor tambahan, pemeriksaan dua konektor, penyelarasan empat keadaan Glass, kontrol Deploy, database, pemulihan dan pembaruan lokal dari v41. |
| v43 | Pemeriksaan kesiapan dua stack, perlindungan folder, backup, SQLite, terminal, migrasi biner v42, pembaruan matriks 118 operasi dan regresi enam mesin. |
| v44 | Uji isi dua vendor, pemulihan multi-container, pemeriksaan metadata, pratinjau jaringan dan upgrade v43. |
| v45 | Catatan pertukaran data tahan gangguan, uji mati VM, retensi, indikator byte, pemeriksaan ACL Redis dan OCR Paperless-ngx. Uji Chromium menunggu angka ukuran serialisasi sebelum memeriksa jumlah anggota. Pemeriksaan izin GET dan SET, dokumen teks dan OCR PNG Paperless-ngx serta pratinjau JPEG Immich lulus. |
| v46 | ACL Redis, antrean restore ZIP, verifikasi sesi PTY, upgrade dari v45, empat uji gangguan VM dan pembacaan hasil pemulihan pada dua container. Perbaikan persiapan sumber uji pemadaman dan waktu TOTP. Lihat UJI-v46 untuk batas pengujian. |
| v47 | Pemulihan preferensi latar, perlindungan tujuan, ACL Redis, Night, deteksi kapasitas boot, verifikasi biner, uji systemd dan matriks per operasi. |
| v48 | Paginasi, Custom beberapa layanan, pemulihan latar, ACL, deteksi restart Docker, pengujian putus jaringan dan pemadaman bertahap. |

## Sidik pemeriksaan

Proyek `cb9d8fd3b3cee0f68d9cb9a909a3838b9bc12c9708ec3852c8be986816201a7a`

Catatan `46d149822801f59b6605d3e89041f0771d8b4fda353c1aa55b2a36e017175472`
