# Layar Rumah

## Jalankan

```bash
cp .env.example .env
nano .env
docker compose up -d --build
```

`APP_PASSWORD` dan `ADMIN_PASSWORD` wajib diisi, minimal 8 karakter, dan harus berbeda.

- Keluarga: `http://IP-HOMELAB:8080`
- Admin: `http://IP-HOMELAB:8080/admin`

Kalau server tidak punya `/dev/dri`, hapus bagian `devices` di `docker-compose.yml` dan kosongkan `HWACCEL`.

## Akses dari luar rumah

```bash
tailscale serve --bg 8080
```

Buka alamat HTTPS yang ditampilkan Tailscale, lalu ubah `COOKIE_SECURE=true` kalau semua perangkat memakai alamat itu (akses lewat http lokal tidak bisa login lagi).

## Endpoint

| Method | Path |
|---|---|
| POST | /api/auth/login, /api/auth/logout, /api/auth/admin |
| GET | /api/auth/me |
| GET | /api/profiles |
| POST | /api/profiles/{id}/select, /api/profiles/lock |
| PUT | /api/profiles/{id} |
| POST, PUT, DELETE | /api/admin/profiles |
| POST | /api/admin/leave, /api/admin/revoke |
| GET | /api/videos?profile= |
| PUT, DELETE | /api/favorites/{id}?profile= |
| PUT | /api/progress/{id}?profile= |
| POST | /api/watch/{id}?profile= |
| GET | /api/stream/{session} |
| GET | /api/covers/{id}/{poster,backdrop} |
| GET | /api/admin/files, /api/admin/frame, /api/admin/status |
| GET, POST, PUT, DELETE | /api/admin/videos |
| POST | /api/admin/videos/{id}/cover |

## Catatan

- File asli tidak disalin. File yang tidak bisa diputar browser (MKV, HEVC, dan lainnya) dikonversi sekali ke `data/converted`.
- Tombol unduh dan klik kanan dimatikan, tetapi ini tidak menahan IDM atau alat serupa.
- Akses video dicek di server: Umum, Anak, atau Private. Profil private wajib memakai password.
- Pasang password di profil dewasa, supaya anak tidak bisa memilihnya.
- Profil berpassword terkunci lagi setelah 30 menit tanpa aktivitas, atau saat aplikasi dibuka ulang.
- Belum ada: musik (v2) dan subtitle.
