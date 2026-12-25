# Home Labs v89 · Bukti uji

Dua jalur paralel tak tumpang tindih di salinan terisolasi, digabung berurutan, dites gabungan.

## Jalur A · port bind spesifik
- Container asing publish di IP spesifik non-loopback sebelumnya memblokir instalasi panel di 127.0.0.1. portsFree kini membaca IP bind; wildcard/loopback/IP tak valid tetap memblokir (TestPortsFreeBindAddress89, gagal sebelum fix).

## Jalur B · banjir challenge passkey
- 64 begin login passkey tanpa auth sebelumnya memblokir login+registrasi passkey sah. Pool login/registrasi dipisah 32+32, begin login meng-evict tertua alih-alih 429 (TestPasskeyChallengeFlood89, gagal sebelum fix).

## Bukti gabungan
- Frontend, go vet root+native, suite Go penuh, build panel+wgdash AMD64/ARM64, install89 upgrade v88→v89 + rollback v88, ekstrak ulang checksum+cek-progress.

## Sisa jujur
- Qucloud resmi+.qcmig nyata, Paperless vendor Docker sungguhan, Android/ARM64/UPS fisik, Cloudflare, Tailscale belum terbukti.
