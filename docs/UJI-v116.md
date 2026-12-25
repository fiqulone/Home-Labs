# Uji v116 · Home Labs v1.1.5

- Form install Qucloud menambah field Path storage lokal (opsional), contoh /data/qucloud/storage.
- Kosong memakai bawaan folder instalasi (storage di /HOME/qucloud). Terisi jalur absolut: folder beserta subfolder objects dan .uploads dibuat otomatis bila belum ada, STORAGE_LOCAL_DIR menunjuk path itu, ringkasan validasi menampilkan Storage: lokal (path pilihan).
- Jalur relatif, akar /, dan folder sistem (/etc, /usr, /proc, dan sejenisnya) ditolak; path yang sudah ada sebagai berkas ditolak.
- Migrasi .qcmig dengan path pilihan: folder tujuan wajib kosong, storage hasil restore dipindahkan ke path pilihan.
- Tes: TestQucloudStoragePath116 (default, custom, penolakan, pembuatan folder+subfolder, pemindahan storage, env).
