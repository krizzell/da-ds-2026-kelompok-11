# Model card · Prediksi bagian Pusat bulanan

**Tujuan.** Memperkirakan nominal bagian Pusat yang dilaporkan satu Huria untuk bulan berikutnya. Unit evaluasi adalah satu pasangan Huria–bulan lengkap, dalam rupiah. Dua Huria dalam skenario menjadi cakupan model ini. Target tahunan tetap merupakan keputusan Pusat berbasis siklus Desember–November.

**Data dan fitur.** Sumber tunggal adalah view SQLite `vw_ds_penerimaan_bulanan`. Hanya bulan yang selesai, dengan jumlah laporan sama dengan jumlah minggu wajib, yang dapat menjadi label. Kalender bulanan diindeks ulang per Huria sebelum membentuk lag 1–3, rata-rata tiga bulan, sinus/kosinus bulan, dan jumlah hari Minggu kalender pada bulan prediksi. Baris yang kehilangan salah satu lag tidak dipakai.

**Validasi.** Dari 88 sampel April 2023–November 2026, 72 mendahului holdout dan 16 masuk holdout April–November 2026. Tiga jendela validasi berurutan masing-masing empat bulan memilih parameter dan algoritma berdasarkan MAE. Pada evaluasi satu langkah, informasi laporan bulan sebelumnya diasumsikan sudah tersedia. Fit produksi dilakukan ulang pada seluruh 88 sampel setelah evaluasi. Seed 11.

| Model | MAE validasi rata-rata (Rp) | MAE holdout (Rp) | RMSE holdout (Rp) |
|---|---:|---:|---:|
| Linear Regression | 16.379.669 | 10.660.037 | 13.095.344 |
| Random Forest | 12.943.006 | 4.229.160 | 5.133.129 |
| Gradient Boosting | 11.680.434 | 3.070.810 | 4.436.155 |
| Acuan nilai bulan sebelumnya | — | 5.931.255 | 6.973.952 |

**Kesalahan dan pemakaian.** Gradient Boosting dipilih melalui validasi, dengan 90 estimator dan kedalaman 2. MAE holdout Balige Rp3.984.859 dan Simaremare Jae Rp2.156.762. Lihat `holdout.csv` untuk periode dengan selisih terbesar, `metrics.json` untuk semua lipatan, dan notebook kedua untuk grafik error. Data Balige mencampur bruto dari ekstraksi warta dengan pelengkap serta alokasi model. Data Simaremare Jae sintetis. Delapan bulan uji dan dua gereja membatasi kesimpulan tentang kemampuan model pada penerimaan gereja yang sesungguhnya. Tidak ada evaluasi prospektif atas waktu laporan benar-benar tersedia.

**Reproduksi.** Jalankan `python app/analytics/forecast.py --train` dari root menggunakan environment proyek, lalu `python app/analytics/forecast.py --owner H-1657`. Halaman Dashboard Pusat mengirimkan ID Huria terpilih ke endpoint inference. Jika data atau riwayat tiga bulan terakhir tidak cukup, aplikasi menampilkan status ketersediaan.


**Evaluasi R2.** MAPE 11,4128% untuk 16 target bukan nol. R² 0,620956. ParameterGrid dan MAE tiap kombinasi tersimpan di metrics.json. Seluruh periode uji mencakup data simulasi. Lihat docs/PREDIKSI_R2.md untuk residual terbesar. Model hanya untuk demonstrasi. Muat joblib yang tepercaya atau latih ulang dari source.
