# Home Labs v1.1.12 · build 123

Deploy Layar Rumah gagal generik pada tahap membangun image lokal diperbaiki dari akar. Batas 1 vCPU/1024 MiB adalah batas container saat berjalan, bukan batas build; image kini dibangun langsung dengan `docker build` di luar compose service sehingga `cpus`/`mem_limit` tidak ikut. Dockerfile dibuat serial (frontend, backend, lalu apt final tidak paralel), Node dibatasi heap 512 MiB, Go `-p 1`/`GOMAXPROCS=1`/`GOMEMLIMIT=512MiB`, cache npm/Go/apt dipakai ulang, timeout pemasangan/pembaruan 45 menit, dan kegagalan jaringan sementara dicoba ulang maksimal tiga kali.

Sebab asli dari log build kini ditampilkan pada terminal instalasi (disk penuh, OOM, izin, atau baris error terakhir Docker/npm), bukan pesan generik konfigurasi/internet. Baris berisi kata sandi/token/secret disaring.

Backend Layar Rumah v122 ternyata belum lengkap: `manager`, `source`, dan `openVideo` yang dipakai fitur File Manager tidak terdefinisi sehingga `go build` di dalam image gagal. Berkas `backend/source.go.txt` ditambahkan sesuai protokol socket panel `.files.sock` (daftar volume dan file descriptor video), jalur media biasa tetap lewat folder media.

Bukti VM: build frontend+backend Layar Rumah berurutan di 1 CPU (`taskset -c 0`) lulus, RSS puncak 314 MiB; tes sebab error/retry/Dockerfile/perintah build tanpa batas container lulus. Build image Docker nyata di server pemilik tetap verdict akhir.
