# Uji v100 jalur C · Sertifikat LAN dan WebAuthn emulasi

Skrip berulang: `tests/emu100/https_passkey_emu.py` (52 PASS). Panel nyata
dijalankan di alias loopback `127.0.0.2` sebagai alamat LAN emulasi dengan
hostname `panel.home.arpa`; bukan LAN fisik, bukan sertifikat publik, bukan
authenticator fisik.

## Sertifikat LAN

- CA lokal berantai root → menengah → leaf (EC P-256, SAN
  `DNS:panel.home.arpa` + `IP:127.0.0.2`, EKU serverAuth). Setup admin lewat
  HTTP lokal dahulu, lalu panel HTTPS hostname tersebut.
- Klien memverifikasi CA: curl `--cacert` root 200; tanpa CA ditolak; CA
  salah ditolak; TLS 1.1 ditolak. Chromium memercayai root lewat NSS
  (`certutil`, tanpa `ignore_https_errors`) dan membuka halaman login;
  sertifikat CA lain ditolak `ERR_CERT_AUTHORITY_INVALID`.
- SAN IP terbukti di lapisan TLS, tetapi HTTP lewat IP dibalas 403 karena
  Host dipin ke hostname terkonfigurasi; passkey lewat IP ditolak 422.
- Panel menolak start: leaf kedaluwarsa, belum berlaku, hostname salah.
  Klien menolak sertifikat kedaluwarsa dan hostname salah dari server TLS
  mentah.
- Bug nyata gagal-dulu: panel sebelumnya jalan dengan leaf EKU clientAuth
  saja, rantai menengah kedaluwarsa, dan rantai putus (menengah bukan
  penandatangan leaf) padahal semua klien menolaknya. `validCertificate()`
  di `cmd/homelabs/main.go` kini memeriksa EKU leaf (serverAuth/any bila
  EKU ada), masa berlaku semua sertifikat yang disajikan, dan tanda tangan
  tiap mata rantai; ketiganya kini ditolak saat start. Sertifikat
  self-signed tanpa EKU tetap diterima.
- Rotasi: mengganti berkas tanpa restart tidak mengubah sertifikat yang
  disajikan (serial tetap lama); sesudah restart serial baru disajikan,
  passkey lama tetap bisa login. Rotasi CA: klien CA lama menolak, CA baru
  menerima; Chromium menolak sampai root baru diimpor ke NSS dan browser
  dimulai ulang.

## WebAuthn

- Authenticator virtual CDP Chromium di origin HTTPS hostname LAN:
  registrasi passkey lewat UI panel, logout, login passkey, cookie sesi
  Secure. Tanpa galat halaman.
- Authenticator perangkat lunak (ECDSA P-256, attestation `none`): registrasi
  dan login sah; origin clientData salah 422/401, RP ID salah 422/401,
  challenge salah 401, header Origin salah 403, tanpa user verification
  401, kredensial asing 401, challenge sekali pakai (kedua 403), replay
  counter 401 (deteksi klon), registrasi tanpa proof 403, duplikat 409,
  kredensial sinkron BE/BS registrasi dan login sah.
- Assertion sah perangkat lunak atas kredensial CDP menaikkan counter
  tersimpan melewati counter authenticator virtual, sehingga login CDP
  berikutnya kena deteksi klon; itu artefak dua penandatangan satu
  kredensial, bukan cacat panel.

## Sisa

- LAN fisik, DNS LAN nyata, kepercayaan CA di HP/Android, WebAuthn fisik
  dan passkey sinkron penyedia nyata belum diuji.
- Panel tidak dapat mendeteksi rantai tidak lengkap (leaf tanpa menengah)
  atau CA yang tidak dipercaya perangkat; itu tetap tanggung jawab operator.
- Sesi dalam memori hilang saat restart rotasi; pengguna login ulang.
