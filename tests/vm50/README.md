# Laboratorium v50

Semua guest memakai disk ext4 sementara. Jalankan runner sebagai pengguna biasa. Jangan menjalankan init atau skrip guest di host. Tidak ada disk fisik yang diteruskan. Runner menggunakan QEMU TCG x86_64, Python dengan pexpect, cpio, mke2fs dan BusyBox statis. Tes daya memakai SIGKILL pada proses QEMU setelah penanda dari guest. Uji systemd memakai snapshot sementara untuk /usr. Dua mesin NAS dihubungkan hanya dengan socketpair.

Siapkan direktori lab di luar proyek. Ekstrak paket Debian trixie AMD64 di sana menggunakan dpkg-deb -x beserta pustaka dinamis. Gunakan kernel cloud 6.12.117+deb13-cloud-amd64, modul .ko.xz sesuai kernel, busybox-static, qemu-system-x86, seabios, qemu-system-data, util-linux, Docker Engine 26.1.5, containerd, runc, docker-cli, Compose 2.26.1, docker-registry, mariadb-server-core, mariadb-client, mariadb-server, bash, sudo, PAM dan systemd 257. Salin hasil dekompresi modul llc, stp, bridge dan veth ke usr/modules dengan ekstensi .ko. Pastikan hanya satu kernel ada di boot. Tempatkan qemu-system-x86_64, cpio dan mke2fs pada PATH host.

```bash
CGO_ENABLED=0 go test -c -o "$LAB/check" ./internal/httpapi
mke2fs -q -F -t ext4 -d "$LAB/usr" "$LAB/tools.img" 1G
for mode in power before exchange docker registry system maria; do
  python3 tests/vm50/run.py "$LAB" "$mode" || exit 1
done
```

Buat tools.img hanya di lab kosong. Untuk MySQL, sediakan mysql.img ext4 berisi bin/mysql, bin/mysqld, bin/mysqldump, share dan lib dari MySQL Community 8.4.5 minimal serta lib/libaio.so.1. Jalankan mode mysql. Registry membuat image BusyBox terpisah dari katalog. Perubahan tag publik tidak memengaruhi tes tersebut. Untuk tes NAS sediakan nas.img ext4 dengan isi usr yang mencakup kmod, modul terindeks depmod, bash, nfs-kernel-server, nfs-common, ksmbd-tools dan cifs-utils beserta pustaka dan salinan /etc/netconfig di share/netconfig. Gunakan python3 tests/vm50/pair.py "$LAB". Biarkan satu pasangan aktif dan tunggu sebelum menjalankan beban lain bila RAM terbatas.

## Tambahan v51

Gunakan versi check yang dibangun dari v51. Jalankan dua mode berikut secara terpisah di lab yang sama. Setiap mode membuat disk uji kosong.

```bash
python3 tests/vm50/run.py "$LAB" pull51
python3 tests/vm50/run.py "$LAB" installed51
```

Mode pull51 menunggu koneksi Docker ke listener registry yang sengaja menahan respons di loopback guest. Setelah pemutusan QEMU, boot kedua memeriksa sidik draf yang dipindahkan dan keadaan job. Mode installed51 memasang BusyBox lewat registry lokal. Tes mengembalikan baris job ke fase pemeriksaan akhir untuk mereproduksi keterlambatan pencatatan setelah metadata instalasi tersimpan. Runner memutus guest, memeriksa satu container berjalan, memulai pelepasan, memutus lagi setelah penanda disabled dan mengulang konfirmasi setelah boot. Hanya gunakan disk uji yang dibuat runner.

## Tambahan v52

Mode registry dan installed51 memulai containerd secara terpisah di guest untuk menghindari batas waktu startup bawaan dockerd pada CPU emulasi. Sediakan paket containerd lengkap. Mode registry memeriksa GET dan PATCH batas setelah instalasi, termasuk penolakan total berlebih serta migrasi metadata lama. Mode installed51 memeriksa unggahan multipart PNG sampai pembacaan ikon pada dashboard melalui kedua handler setelah boot ulang. Uji tampilan gambar terpisah ada di tests/e2e/panel.py.
