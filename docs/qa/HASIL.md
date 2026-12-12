# Riwayat uji

Hasil terbaru ada di [R2](R2.md). Seluruh tabel dan screenshot di bawah merujuk Astra awal. Jangan gunakan angka historis sebagai bukti penerimaan Windows R2.

---

## Catatan sebelumnya · acuan historis Astra

# Hasil verifikasi penyerahan PG-003

Dijalankan pada Linux dengan Go 1.25.6, MongoDB 7.0.16, Node 24, Python 3.12 dan Chromium headless. Sambungan HTTP pada uji browser melewati proxy Vite menuju API Go dan MongoDB lokal. Uji ini memakai nama database terpisah dari instalasi pengguna.

| Pemeriksaan | Hasil aktual | Reproduksi atau bukti |
|---|---|---|
| Go seluruh paket | 133 test utama dan 49 subtest lulus. 0 gagal. 1 test integrasi handler lama dilewati. Test integrasi MongoDB jalur final, penyimpanan dan API berjalan. | go.csv. Dari app/backend, gunakan go test -count=1 -v ./... dengan HKBP_FINAL_TEST_MONGO_URI, HKBP_FINAL_TEST_MASTER dan HKBP_MODEL_TEST_DIR seperti pada skrip QA. |
| Frontend | 121 Vitest pada 11 berkas dan 33 tes Node (19 final, 4 role, 10 keuangan) lulus. Vite production build berhasil. Vite memberi peringatan ukuran chunk utama melebihi 500 kB. | Dari app/frontend, jalankan npm test, npm run test:final, npm run test:roles, npm run test:keuangan dan npm run build. |
| Chromium | 69 pemeriksaan lulus, 0 gagal. Semua menu, 12 pilihan grafik per role, navigasi berjenjang, pencarian, unduh CSV, workbook pilihan dibaca kembali, inferensi dan menu seluler. Empat interaksi tambahan di Balige membuktikan tooltip saat hover, cross-filter dari 16 seri ke satu seri, drill-down minggu dan preview koreksi dari API. | browser.csv dan gambar di direktori ini. Pilihan grafik yang tidak mempunyai observasi menunjukkan keadaan data yang tersedia. |
| E2E tulis via HTTP | Lima minggu × Rp100.000 memberi kas lokal Rp525.000 dari saldo awal Rp300.000. Pusat menerima Rp275.000. Approval berulang tidak menggandakan penerimaan, dan perubahan pemasukan ditolak saat terkunci. Setelah reopen dan satu koreksi ke Rp120.000, kas lokal Rp534.000, pengakuan aktif Rp286.000. Riwayat tetap menampilkan Rp275.000 untuk revisi lama. Target Rp750.000 tersimpan. | scripts/test_pg003_flow.py mengulang uji pada server MongoDB sementara. Uji HTTP membuktikan mutasi dan kepemilikan, sementara uji browser meliputi navigasi dan pembacaan detail laporan. |
| Dataset dan pipeline | 5.545 baris Balige dan 2.050 Simaremare Jae cocok pada workbook dan CSV. Impor domain memeriksa ulang snapshot MongoDB dengan CSV. 7.595 ID, alokasi, nominal dan flag centang sesuai pada warehouse. PRAGMA integrity_check = ok dan foreign_key_check kosong. | scripts/model_workbook.py, scripts/demo_workbooks.py, scripts/reconcile_pg003.py, etl/prepare_model_data.py. |
| ETL | 9 pengujian warehouse lulus. Warehouse aktual berisi 820 batch dilaporkan, 1.955 baris staging mingguan, 1.489 staging bulanan serta 71 keputusan diterima aktif. | python -m unittest discover -s etl -p test_final_warehouse.py -v. |
| Idempotensi | Pengulangan inisialisasi, impor skenario dan pengisian keputusan mengenali revisi sumber dan mempertahankan revisi lanjutan yang sah. | scripts/Initialize-HKBP-Final.ps1, scripts/Data-PG003.ps1 -ImportScenario; uji dilakukan via CLI Go terhadap MongoDB. |
| Notebook dan model | Sel kode dua notebook dijalankan berurutan menggunakan Python dan output disimpan. Tiga estimator dan baseline lag-1 dibandingkan. Model terpilih diuji melalui endpoint Pusat dari browser. | notebooks, models/metrics.json, models/holdout.csv, models/MODEL_CARD.md. Antarmuka Jupyter serta instalasi Windows belum diuji pada komputer tim. |
| PowerShell | 15 skrip .ps1 paket diparse menggunakan PowerShell 7.4.6 di Linux. | README root memberi perintah setup, init, import, refresh, serve dan test. Eksekusi Windows penuh belum diverifikasi. |

## Pemeriksaan desain

Source frontend ZIP bimbingan dikompilasi ulang untuk pembandingan. Login dan Studio Huria dibandingkan pada 1440 × 900. UI bimbingan untuk Studio dijalankan dengan adaptor uji yang menyajikan angka sebanding, sementara final mengambil data dari MongoDB lewat HTTP. Keduanya menampilkan Rp73.080.000 pada pilihan bruto November 2026. Perbedaan yang disengaja meliputi jenis grafik tambahan, rincian kategori per minggu dan kontrol versi ekspor.

Pada ZIP bimbingan, App.jsx mengarahkan Pusat ke PusatTransisiLayout. Source DashboardPage dan komponen UI lengkap Pusat juga tersedia di dalam arsip. Penyerahan memakai struktur kartu, tata letak, toolbar tabel dan gaya halaman yang tersedia itu pada alur Pusat yang disetujui. Screenshot Pusat bimbingan memperlihatkan layout transisi dan route tabel dengan fixture kosong. Screenshot Pusat final menggunakan dua Huria skenario. Pasangan gambar Pusat hanya menjadi bukti pembandingan tata letak. Cakupan angka dan jumlah menu antara dua versi berbeda.

Perbandingan menyeluruh setiap halaman, kondisi hover, seluruh interaksi pointer, semua breakpoint dan persetujuan dosen masih terbuka. Data real tambahan diperlukan untuk evaluasi ML eksternal. Berkas historis di docs/continuity menyimpan hasil pada versinya masing-masing.

## Pemeriksaan paket dari direktori kosong

Kedua ZIP lolos CRC. Seluruh file terdaftar dicocokkan dengan SHA-256 manifest. Baris privat ada pada media data/PG003_DATA_PRIVAT.zip. Manifest tidak memuat hash dirinya sendiri. Catatan perubahan membandingkan source yang dapat didistribusikan dengan baseline bimbingan dan mengabaikan konfigurasi rahasia, dependensi terpasang serta cache/build.

Pada salinan baru hasil ekstraksi, unpack_inputs.py berhasil dua kali berturut-turut. Pemeriksaan Excel/CSV, 7.595 baris warehouse, sembilan tes ETL, dan prediksi Desember 2026 berhasil. Semua paket Go dikompilasi. npm ci memasang dependency dari lockfile, build Vite dan 121 pengujian Vitest berhasil di salinan ini.
