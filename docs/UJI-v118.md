# Home Labs v1.1.7 · build 118

Pada Debian slim, shell `/bin/sh` tidak mendukung `/dev/tcp`. Docker melaporkan unhealthy meskipun halaman utama mengembalikan HTTP 200. Resep Layar Rumah sekarang memanggil `/bin/bash -ec` secara eksplisit dan memeriksa respons HTTP 200. Compose meneruskan variabel status ke Bash melalui `$$`.

`go test ./...` dan build frontend lulus. Pada AMD64, container yang semula gagal dibuat ulang dengan image, port, batas sumber daya, media hanya baca dan data yang sama. `docker compose up --wait` berhasil dan Docker melaporkan healthy. Resep baru berlaku untuk instalasi baru; manifest lama tidak ditimpa otomatis. Login dan perangkat ARM64 belum diuji.
