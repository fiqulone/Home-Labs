# Home Labs · Tes yang belum lulus atau dilewati setelah paket v107

Paket sumber final 24 Desember 2026. Arsip awal v105, v106 dan v107 tetap utuh. [Instruksi uji Qucloud](../prom.txt).

## Gagal dan perlu ditindaklanjuti

Restart penuh layanan Docker rootless dengan live-restore: 15/17 (percobaan 13). Proses tetap hidup dan Docker mengenali identitas container. `exec` gagal saat setns dan HTTP port 18080 tidak pulih. Log juga menunjukkan kegagalan masuk ke namespace jaringan lama. Jangan mengandalkan layanan tanpa jeda pada konfigurasi ini.

## Hasil alternatif yang terpisah

- Restart penuh biasa, live-restore mati (percobaan 14, 138,5 detik): 17/17. Unit dan proses berhenti. Unit baru aktif, status container exited, kemudian `docker start` dijalankan oleh alat uji. ID tetap, waktu mulai berbeda, data bind dan volume cocok, exec dan HTTP lulus. Ada jeda layanan. Pengujian ini memakai start manual.
- Restart dockerd saja, RootlessKit tetap aktif dengan pelepasan port uji (percobaan 15, 109,8 detik): 17/17. Konfigurasi khusus guest, tidak dipasang oleh installer.

- Percobaan 16 dan 17 (147,4 dan 148,2 detik): restart penuh biasa 17/17 dua kali. `TestRootlessGuest107` memakai fungsi `recoverBoot` panel dan socket Docker nyata. Sesudah unit aktif, container berstatus exited. Panel memulai kembali layanan aktif, ID tetap, waktu mulai berubah, isi bind mount cocok, HTTP dan exec pulih. Layanan yang ditandai berhenti tetap exited. Alat uji menyusun metadata dan label lalu memanggil fungsi pemulihan; belum mencakup reboot perangkat atau seluruh alur installer.
- Penyimpanan sementara: 26/26 tes lulus dua kali di QEMU (60,0 dan 59,4 detik). Meliputi tmpfs dan bind mount guest, kapasitas, file sementara saat ruang penuh, lepas volume, SQLite dan pendaftaran ulang. Tidak menggunakan disk fisik.

## Bukti yang masih memerlukan akses terpisah

Koneksi Cloudflare Tunnel dan Tailscale dengan akun, Qucloud native dengan biner asli serta migrasi `.qcmig` produksi, Android, perangkat ARM64, UPS, boot dan UUID media fisik, LAN dan NAS fisik, serta pemantauan beberapa hari. NFS dan Kerberos yang sudah lulus di QEMU menggunakan guest lokal. Untuk pekerjaan lintas modul lihat [TASKS](../TASKS.md).

## Seluruh SKIP Go pada putaran lokal terbaru

`go test -json -count=1 -buildvcs=false ./...`: 353 PASS, 109 SKIP, 0 FAIL termasuk subtes. Dari 109 SKIP lokal, 107 nama tes memiliki bukti lulus terpisah di guest atau dengan prasyarat lokal. Untuk 2 lainnya belum ada bukti lulus tes yang sama pada putaran ini. Tanda — menunjukkan kelompok tersebut. Compose, socket rootless, NFSv3 mount/detach dan siklus Nginx Proxy Manager memiliki bukti terpisah di guest. Pengujian database khusus memakai biner server riil. Hasil per nama dibedakan dari instalasi aplikasi. Lokasi relatif terhadap akar sumber kerja.

| Tes | Lokasi | Alasan lokal | Bukti tes yang sama |
|---|---|---|---|
| `TestApplyAppCapacity61b` | `internal/httpapi/v61b_test.go:192` | mount tmpfs tidak tersedia | Lulus QEMU 2× |
| `TestArchiveMetadataFullNoOrphan77` | `internal/httpapi/backup77_test.go:64` | mount tmpfs tidak tersedia | Lulus QEMU 2× |
| `TestBeforeMetadata53` | `internal/httpapi/recovery53_test.go:261` | SKIP tanpa pesan; lihat prasyarat di lokasi tes. | vm107-premeta53 |
| `TestBootExchange45` | `internal/httpapi/exchange45_test.go:84` | Memerlukan VM terisolasi sesudah pemadaman | vm107-before dan vm107-exchange |
| `TestBrowser41` | `internal/httpapi/browser41_test.go:16` | SKIP tanpa pesan; lihat prasyarat di lokasi tes. | browser107-3 |
| `TestBundledPostgresRights68` | `internal/httpapi/v68_test.go:263` | PostgreSQL tidak tersedia | QEMU · pg107-full |
| `TestCapacityTotal61b` | `internal/httpapi/v61b_test.go:53` | mount tmpfs tidak tersedia | Lulus QEMU 2× |
| `TestComposeGuest107` | `internal/httpapi/guest107_test.go:17` | khusus guest vendor | Lulus Compose |
| `TestContainerTerminalDescendant58` | `internal/httpapi/terminal58_test.go:23` | perlu root untuk proses nobody | QEMU · local107-2 |
| `TestCutArchive46` | `internal/httpapi/power46_test.go:16` | VM terisolasi | power107-2 |
| `TestDrives50` | `internal/httpapi/engine50_test.go:33` | SKIP tanpa pesan; lihat prasyarat di lokasi tes. | power107-2 |
| `TestEngines` | `internal/httpapi/integration_test.go:59` | Memerlukan mesin uji khusus | engines107-3 |
| `TestExtractCapacity61b` | `internal/httpapi/v61b_test.go:72` | mount tmpfs tidak tersedia | Lulus QEMU 2× |
| `TestFaults41` | `internal/httpapi/power41_test.go:74` | SKIP tanpa pesan; lihat prasyarat di lokasi tes. | power107-2 |
| `TestFilesUSBSwapDownload67` | `internal/files/usbswap67_test.go:105` | mount tidak diizinkan: operation not permitted | Lulus QEMU 2× |
| `TestFilesUSBSwapPreview67` | `internal/files/usbswap67_test.go:42` | mount tidak diizinkan: operation not permitted | Lulus QEMU 2× |
| `TestFullNAS54` | `internal/httpapi/recovery54_test.go:122` | mount tmpfs tidak tersedia | Lulus QEMU 2× |
| `TestGuest50` | `internal/httpapi/system50_test.go:19` | SKIP tanpa pesan; lihat prasyarat di lokasi tes. | vm107-system3 |
| `TestHomeMountDetach56` | `internal/httpapi/recovery56_test.go:14` | mount tmpfs tidak tersedia | Lulus QEMU 2× |
| `TestInstalled51` | `internal/httpapi/deploy_recovery_test.go:157` | SKIP tanpa pesan; lihat prasyarat di lokasi tes. | vm107-installed51 |
| `TestLab35Engine` | `internal/httpapi/live_test.go:114` | SKIP tanpa pesan; lihat prasyarat di lokasi tes. | QEMU · engine107-1 |
| `TestLab35SQL` | `internal/httpapi/live_test.go:19` | SKIP tanpa pesan; lihat prasyarat di lokasi tes. | Dua subtes terpisah: maria107-3 dan mysql107-4 (8.0) |
| `TestLinkLoss47` | `internal/httpapi/nas47_test.go:17` | Memerlukan VM dan NAS uji pada NIC terpisah | pair107-1 |
| `TestLocalRegistry39` | `internal/httpapi/install_test.go:22` | SKIP tanpa pesan; lihat prasyarat di lokasi tes. | QEMU · engine107-1 |
| `TestMongoEditorRole66` | `internal/httpapi/v66_mongo_test.go:229` | MongoDB tidak tersedia | QEMU · MongoDB |
| `TestMongoIndexRestore66` | `internal/httpapi/v66_mongo_test.go:29` | MongoDB tidak tersedia | QEMU · MongoDB |
| `TestMongoLab` | `internal/httpapi/mongo_test.go:18` | SKIP tanpa pesan; lihat prasyarat di lokasi tes. | QEMU · MongoDB |
| `TestMongoRestoreInterrupted66` | `internal/httpapi/v66_mongo_test.go:145` | MongoDB tidak tersedia | QEMU · MongoDB |
| `TestMongoRevokeEmpty64` | `internal/httpapi/v64_test.go:19` | MongoDB tidak tersedia | QEMU · MongoDB |
| `TestMongoSession63` | `internal/httpapi/v63db_test.go:72` | MongoDB tidak tersedia | QEMU · MongoDB |
| `TestMongoShadowAuthSourceBlocks79` | `internal/httpapi/db79_test.go:274` | MongoDB tidak tersedia | QEMU · MongoDB |
| `TestMongoTimeseriesClustered72` | `internal/httpapi/mongo72_test.go:174` | MongoDB tidak tersedia | QEMU · MongoDB |
| `TestMongoViewBundleReject72` | `internal/httpapi/mongo72_test.go:288` | MongoDB tidak tersedia | QEMU · MongoDB |
| `TestMongoViewRestore72` | `internal/httpapi/mongo72_test.go:90` | MongoDB tidak tersedia | QEMU · MongoDB |
| `TestMultiRegistry41` | `internal/httpapi/install_test.go:22` | SKIP tanpa pesan; lihat prasyarat di lokasi tes. | QEMU · engine107-1 |
| `TestMySQL8CatalogPartial63` | `internal/httpapi/v63db_test.go:341` | MySQL tidak tersedia | mysql84-107 |
| `TestMySQL8DowngradePartialRevokesOff75` | `internal/httpapi/editor75_test.go:119` | MySQL tidak tersedia | mysql84-107 |
| `TestMySQL8DowngradePartialWrite75` | `internal/httpapi/editor75_test.go:115` | MySQL tidak tersedia | mysql84-107 |
| `TestMySQL8HostOther64` | `internal/httpapi/v64_test.go:371` | MySQL tidak tersedia | mysql84-107 |
| `TestMySQL8RestoreConflict64` | `internal/httpapi/v64_test.go:435` | MySQL tidak tersedia | mysql84-107 |
| `TestMySQL8ShadowSession75` | `internal/httpapi/editor75_test.go:310` | MySQL tidak tersedia | mysql84-107 |
| `TestMySQL8WildcardProxyBlocksDowngrade79` | `internal/httpapi/db79_test.go:233` | MySQL tidak tersedia | mysql84-107 |
| `TestNASMountDetachMidCopy99` | `internal/httpapi/nas99_test.go:25` | bind mount tidak tersedia | Lulus QEMU 2× |
| `TestNASReadOnlyReauth99` | `internal/httpapi/nas99_test.go:90` | mount tmpfs tidak tersedia | Lulus QEMU 2× |
| `TestNASRealDetach101` | `internal/httpapi/nas101_test.go:55` | HL101_DETACH_DIR tidak diset | QEMU · NFSv3 |
| `TestNASRealDetach102` | `internal/httpapi/nas102_test.go:50` | HL102_DETACH_DIR tidak diset | Lulus NFSv3 |
| `TestNASRealMount101` | `internal/httpapi/nas101_test.go:48` | HL101_NAS_NFS/HL101_NAS_SMB tidak diset | QEMU · NFSv3 |
| `TestNASRealMount102` | `internal/httpapi/nas102_test.go:16` | HL102_NAS_NFS3 tidak diset | Lulus NFSv3 |
| `TestNFS36` | `internal/httpapi/nas_test.go:15` | SKIP tanpa pesan; lihat prasyarat di lokasi tes. | pair107-1 |
| `TestNestedMount60` | `internal/files/nested60_test.go:20` | mount tidak diizinkan: operation not permitted | Lulus QEMU 2× |
| `TestPGCreateExistingUserNoStrip78` | `internal/httpapi/pg78_test.go:6` | PostgreSQL tidak tersedia | QEMU · pg107-full |
| `TestPGDefaultPublicSelectBlocksRead95` | `internal/httpapi/db95_test.go:90` | PostgreSQL tidak tersedia | QEMU · pg107-full |
| `TestPGDefaultPublicWriteBlocksRead77` | `internal/httpapi/pg77_test.go:6` | PostgreSQL tidak tersedia | QEMU · pg107-full |
| `TestPGDefaultType64` | `internal/httpapi/v64_test.go:113` | PostgreSQL tidak tersedia | QEMU · pg107-full |
| `TestPGDowngradeOwnedObjects78` | `internal/httpapi/pg78_test.go:38` | PostgreSQL tidak tersedia | QEMU · pg107-full |
| `TestPGDowngradePartialWrite73` | `internal/httpapi/editor73_test.go:142` | PostgreSQL tidak tersedia | QEMU · pg107-full |
| `TestPGForeignTablespaceDowngrade79` | `internal/httpapi/db79_test.go:15` | PostgreSQL tidak tersedia | QEMU · pg107-full |
| `TestPGLargeObject65` | `internal/httpapi/v65_pg_test.go:62` | PostgreSQL tidak tersedia | QEMU · pg107-full |
| `TestPGLargeObjectGrantor65` | `internal/httpapi/v65_pg_test.go:238` | PostgreSQL tidak tersedia | QEMU · pg107-full |
| `TestPGParameterGrant78` | `internal/httpapi/pg78_test.go:89` | PostgreSQL tidak tersedia | QEMU · pg107-full |
| `TestPGPartialGrant63` | `internal/httpapi/v63db_test.go:415` | PostgreSQL tidak tersedia | QEMU · pg107-full |
| `TestPGPostGrantReadRevokesDatabaseWrite88` | `internal/httpapi/pg88_test.go:6` | PostgreSQL tidak tersedia | QEMU · pg107-full |
| `TestPGPublicColumnSelectBlocksRead95` | `internal/httpapi/db95_test.go:28` | PostgreSQL tidak tersedia | QEMU · pg107-full |
| `TestPGPublicExcess66` | `internal/httpapi/v66_mongo_test.go:303` | PostgreSQL tidak tersedia | QEMU · pg107-full |
| `TestPGPublicLargeObjectSequenceSelectBlocksRead97` | `internal/httpapi/db97_test.go:29` | PostgreSQL tidak tersedia | QEMU · pg107-full |
| `TestPGPublicViewSelectBlocksRead94` | `internal/httpapi/db94_test.go:9` | PostgreSQL tidak tersedia | QEMU · pg107-full |
| `TestPGPublicWriteBlocksReadPatch76` | `internal/httpapi/pg76_test.go:116` | PostgreSQL tidak tersedia | QEMU · pg107-full |
| `TestPGReadPatchCleansPartialWrite76` | `internal/httpapi/pg76_test.go:80` | PostgreSQL tidak tersedia | QEMU · pg107-full |
| `TestPGRevokeSession62` | `internal/httpapi/v62db_test.go:192` | PostgreSQL tidak tersedia | QEMU · pg107-full |
| `TestPGSecurityDefinerPublicBlocksRead91` | `internal/httpapi/db91_test.go:9` | PostgreSQL tidak tersedia | QEMU · pg107-full |
| `TestPackCapacityReserve85` | `internal/httpapi/backup85_test.go:15` | mount tmpfs tidak tersedia | Lulus QEMU 2× |
| `TestPackMetadataFullNoOrphan77` | `internal/httpapi/backup77_test.go:119` | mount tmpfs tidak tersedia | Lulus QEMU 2× |
| `TestPaperlessMovedReal99` | `internal/httpapi/real99_test.go:300` | SKIP tanpa pesan; lihat prasyarat di lokasi tes. | moved99-107b |
| `TestPower41` | `internal/httpapi/power41_test.go:15` | SKIP tanpa pesan; lihat prasyarat di lokasi tes. | power107-2 |
| `TestPublishAdoptFull62` | `internal/httpapi/replica62_test.go:61` | mount tmpfs tidak tersedia | Lulus QEMU 2× |
| `TestPullCut51` | `internal/httpapi/deploy_recovery_test.go:83` | SKIP tanpa pesan; lihat prasyarat di lokasi tes. | vm107-pull51 |
| `TestQucloudFreshReal98` | `internal/httpapi/native98_test.go:52` | Biner atau masukan Qucloud riil belum tersedia. | — |
| `TestQucloudReal98` | `internal/httpapi/native98_test.go:31` | Biner atau masukan Qucloud riil belum tersedia. | — |
| `TestReadOnlyNAS53` | `internal/httpapi/recovery53_test.go:379` | SKIP tanpa pesan; lihat prasyarat di lokasi tes. | pair107-1 |
| `TestRecipeLifecycleAll100/nginxproxymanager` | `internal/httpapi/recipes100_test.go:48` | port tetap TCP 8080 dipakai proses lain | QEMU · simulasi panel |
| `TestRedisACL46` | `internal/httpapi/redisacl_test.go:21` | Perlu HL_TEST_REDIS_BIN | QEMU · local107-2 |
| `TestRegisterHomeRetryAfterFilesystemFull76` | `internal/httpapi/storage76_test.go:59` | mount tmpfs tidak tersedia | Lulus QEMU 2× |
| `TestRegisterHomeRetryAfterHomeFull76` | `internal/httpapi/storage76_test.go:97` | mount tmpfs tidak tersedia | Lulus QEMU 2× |
| `TestRegisterHomeRetryAfterStateFull76` | `internal/httpapi/storage76_test.go:28` | mount tmpfs tidak tersedia | Lulus QEMU 2× |
| `TestRegisterVolumeRetryAfterStateFull75` | `internal/httpapi/volumes75_test.go:13` | mount tmpfs tidak tersedia | Lulus QEMU 2× |
| `TestRegisteredDeviceRename99` | `internal/httpapi/storage99_test.go:37` | mount tmpfs tidak tersedia | Lulus QEMU 2× |
| `TestReplicaAdoptFull62` | `internal/httpapi/replica62_test.go:111` | mount tmpfs tidak tersedia | Lulus QEMU 2× |
| `TestRootlessGuest107` | `internal/httpapi/guest107_test.go:52` | khusus guest rootless | Lulus rootless |
| `TestSMBInterrupt40` | `internal/httpapi/nas_test.go:72` | SKIP tanpa pesan; lihat prasyarat di lokasi tes. | pair107-1 |
| `TestSQLDeletedUserNotResurrected79` | `internal/httpapi/db79_test.go:156` | MariaDB tidak tersedia | QEMU · maria107-full |
| `TestSQLDowngradePartialWrite73` | `internal/httpapi/editor73_test.go:47` | MariaDB tidak tersedia | QEMU · maria107-full |
| `TestSQLHostOther64` | `internal/httpapi/v64_test.go:367` | MariaDB tidak tersedia | QEMU · maria107-full |
| `TestSQLPartialGrant63` | `internal/httpapi/v63db_test.go:159` | MariaDB tidak tersedia | QEMU · maria107-full |
| `TestSQLPostGrantReadCleansWrite79` | `internal/httpapi/db79_test.go:336` | MariaDB tidak tersedia | QEMU · maria107-full |
| `TestSQLProxyGlobalPrivBlocksDowngrade79` | `internal/httpapi/db79_test.go:192` | MariaDB tidak tersedia | QEMU · maria107-full |
| `TestSQLRestoreConflict64` | `internal/httpapi/v64_test.go:431` | MariaDB tidak tersedia | QEMU · maria107-full |
| `TestSQLRevokeSession62` | `internal/httpapi/v62db_test.go:283` | MariaDB tidak tersedia | QEMU · maria107-full |
| `TestSQLWildcardGrantBlocksDowngrade79` | `internal/httpapi/db79_test.go:107` | MariaDB tidak tersedia | QEMU · maria107-full |
| `TestSQLiteHotWALReadOnlyFS67` | `internal/httpapi/sqlite67_test.go:158` | mount tidak diizinkan: operation not permitted | Lulus QEMU 2× |
| `TestSQLiteReadOnlyWAL67` | `internal/httpapi/sqlite67_test.go:51` | mount tidak diizinkan: operation not permitted | Lulus QEMU 2× |
| `TestSQLiteRestoreCapacity61b` | `internal/httpapi/v61b_test.go:132` | mount tmpfs tidak tersedia | Lulus QEMU 2× |
| `TestScheduledArchiveMarkerFullNoOrphan86` | `internal/httpapi/backup86_test.go:17` | mount tmpfs tidak tersedia | Lulus QEMU 2× |
| `TestStackRestore44` | `internal/httpapi/apprestore44_test.go:32` | Memerlukan Docker laboratorium kosong | QEMU · engine107-1 |
| `TestStreaming47` | `internal/httpapi/performance47_test.go:16` | SKIP tanpa pesan; lihat prasyarat di lokasi tes. | Lokal · STREAM47 |
| `TestTerminalQuickExit57` | `internal/httpapi/terminal57_test.go:311` | perlu root untuk setpriv ke uid terminal | local107-4 |
| `TestVendor41` | `internal/httpapi/vendor41_test.go:21` | SKIP tanpa pesan; lihat prasyarat di lokasi tes. | QEMU · engine107-1 |
| `TestVendorRegistry39` | `internal/httpapi/updates_test.go:55` | SKIP tanpa pesan; lihat prasyarat di lokasi tes. | moved99-107 |
| `TestVolumeMountDetach56` | `internal/httpapi/recovery56_test.go:58` | mount tmpfs tidak tersedia | Lulus QEMU 2× |
| `TestVolumeStampDeviceRename99` | `internal/httpapi/storage99_test.go:69` | mount tmpfs tidak tersedia | Lulus QEMU 2× |
