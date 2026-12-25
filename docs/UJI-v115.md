# Uji v115 · Home Labs v1.1.4

- Kartu daya hanya ikon petir, teks "Daya", dan nilai Watt; teks estimasi dinding, terukur, base, efisiensi, dan biaya dihapus dari kartu.
- Preset daya mini PC diperbaiki mengikuti script mini-monitor: nama OptiPlex Micro, chassis_type 35, atau CPU seri T memakai base 5 W dan efisiensi 87%; mesin lain 15 W dan 80%. Akar salah sebelumnya hanya memeriksa kata "optiplex" dan "micro" bersamaan di product_name, padahal OptiPlex Micro dapat terbaca hanya "OptiPlex 7010" sehingga jatuh ke preset umum.
- Tes: TestPowerPreset115 untuk chassis 35, CPU seri T, dan preset umum; frontend build dan visual dashboard.
