# Uji v114 · Home Labs v1.1.3

- Grafik jaringan kontinu selebar kartu sejak sampel pertama dan riwayat tidak direset saat jeda sampel atau counter berubah; garis selalu ada dari tepi kiri ke kanan.
- Kartu daya polos tanpa ikon listrik; nilai diperbarui tiap detik dan nilai terakhir tetap tampil bila satu sampel sensor gagal.
- Ikon notifikasi lonceng profesional dengan badge tidak menutup ikon.
- Daya: terukur dari RAPL psys bila ada, jika tidak package+DRAM, AMD Esocket, sensor board, atau baterai. Estimasi dinding tidak dobel hitung: psys dibagi efisiensi PSU tanpa base tambahan; package+DRAM/sensor ditambah base preset (OptiPlex Micro 5 W dan efisiensi 87%, mesin lain 15 W dan 80%) lalu dibagi efisiensi. Label membedakan terukur dan estimasi dinding; kalibrasi watt meter tetap cara angka pasti.
- Tes: TestPowerKeepsLast114 dan TestWallEstimate114 PASS; frontend build dan visual demo dashboard.
