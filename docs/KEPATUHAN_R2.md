# Matriks kepatuhan · HKBP PG-003 R2 · Kelompok 11

Audit pada 12 Desember 2026 WIB. T merujuk Tracking Progress Proyek DA DS dan D merujuk Deskripsi Proyek DA DS. PASS memerlukan bukti yang dapat diperiksa. PARTIAL berarti sebagian bukti ada, cakupan terbatas atau status eksternal belum terkonfirmasi. FAIL berarti keluaran yang diminta tidak ditemukan di bahan audit atau syarat nyata belum terpenuhi. Status ini menilai paket dan bukti yang tersedia. Riwayat GitHub dan LMS belum diakses.

| No. | Persyaratan | Status | Bukti, batas atau tindakan |
|---|---|---|---|
| 01 | T1.1 · root dan path relatif | PASS | README dan sembilan folder wajib. scripts tetap ada. Pemeriksaan SHA-256 dan rekonstruksi ada di panduan. |
| 02 | Distribusi tanpa folder nama anggota dalam proyek | PASS | 15 ZIP, tiga per orang. Manifest dan metadata distribusi di luar repositori. |
| 03 | T1.1 · peran dan langkah menjalankan | PASS | README, docs/INTEGRASI_R2.md dan pengaturan kedua role. |
| 04 | T1.1 · nama repo privat, akses dosen, lima akun dan email | PARTIAL | Tampilan menunjukkan da-ds-2026-kelompok-11 dan master. Verifikasi visibility, daftar collaborator serta email. |
| 05 | T1.1 · proteksi main, approval dan larangan push langsung | PARTIAL | Alur memakai master existing dan final-pg003-astra. Belum ada bukti branch protection atau persetujuan dosen atas penamaan setara main. |
| 06 | T1.1 · GitHub Projects, label, milestone | PARTIAL | Panduan berisi kolom dan label. Konfigurasi board CP1–CP5 belum diperiksa. |
| 07 | T1.3 · issue, assignee, branch, Conventional Commit, PR dan review | PARTIAL | Langkah dan contoh tersedia. Nomor issue dan PR aktual belum tersedia. |
| 08 | T1.3 · minimal dua commit bermakna tiap minggu mulai M3 | PARTIAL | Memerlukan riwayat per akun. Tiga paket per orang tidak membuktikannya. |
| 09 | T1 · porsi ≥15%, aktif ≥10 dari 13 minggu M3–M15 dan sebaran waktu | PARTIAL | Audit git shortlog dan tanggal aktual. Hindari penumpukan 48 jam terakhir. |
| 10 | T1 dan D3 · ≥6 PR merged per anggota termasuk DA dan DS | PARTIAL | Alokasi lintas disiplin tersedia. Tiga PR migrasi saja tidak cukup. Kontribusi dan review tidak dapat diberikan oleh ZIP. |
| 11 | T1 · satu reviewer lain per PR, tiap orang review ≥1 PR/minggu | PARTIAL | Reviewer diusulkan tiap tahap. Bukti approval dan frekuensinya belum ada. |
| 12 | T1 · tag v0.1-cp1 sampai v0.4-cp4 dan v1.0-final | PARTIAL | Periksa tag yang sudah ada. Tidak membuat bukti checkpoint lampau. |
| 13 | T2 · laporan Minggu 01–14 | PARTIAL | 14 draf di reports/weekly, dikelompokkan menurut agenda. Periode, status, jam, tautan, metrik dan rencana individu perlu diisi dengan bukti aktual. |
| 14 | T2 · Jumat 23.59 WIB, 1–2 halaman dan LMS | FAIL | Tidak ada bukti pengiriman 14 laporan atau feedback. |
| 15 | T3 dan D5 · CP1 proposal disetujui | FAIL | docs/proposal berisi petunjuk, proposal resmi belum ditemukan. |
| 16 | D3 · data tabular, waktu, kategori, lokasi dan target | PASS | Workbook Balige 1.955 baris, 19 kolom sumber, minggu, kategori dan bruto. Label numerik bulanan pada view DS. |
| 17 | D3 · ≥500 primer atau ≥5.000 publik, sumber non-Kaggle | PARTIAL | Ada 1.847 baris sumber terpilih dari warta. Ambang primer terlampaui jika status sumber primer diakui. 7.595 baris gabungan tidak boleh diklaim sebagai 7.595 observasi riil. |
| 18 | D3 dan D8 · izin mitra dan hak penggunaan | FAIL | Surat izin belum ditemukan. Jangan publikasi data asli, cuplikan privat, model atau hasil turunan di luar persetujuan. |
| 19 | T1 · sampel, akses data, batas ukuran | PARTIAL | data/sample, data/synthetic tersedia, semua file di bawah 50 MB. Tautan akses data lengkap yang diizinkan belum tersedia. |
| 20 | Pemisahan data lokal dari paket commit | PASS | Master, workbook asli, snapshot lokal, DB dan konfigurasi aktual terpisah. Hanya template env. Periksa riwayat dan file tracked sebelumnya. Repo tetap privat. |
| 21 | D4.1 · kamus dan laporan kualitas sebelum/sesudah | PASS | docs/KAMUS_DATA_PG003.md, SUMBER_R2.md, KUALITAS_R2.md dan kode staging. |
| 22 | D4.1 · EDA statistik, distribusi, korelasi, pencilan dan ≥5 temuan | PASS | notebooks/01_EDA.ipynb dijalankan. Enam temuan dan interpretasi korelasi di docs/EDA_TEMUAN.md. |
| 23 | D4.1 · DDL dan ERD, minimal satu fakta dan tiga dimensi | PASS | warehouse/schema_keuangan_final.sql dan ERD_KEUANGAN_FINAL.md. Empat dimensi, enam fakta. |
| 24 | D4.1 · pipeline berulang dan rekonsiliasi | PASS | Snapshot MongoDB, etl/run_etl.py, SQLite, 7.595 ID cocok. PRAGMA integrity_check ok, foreign_key_check 0. |
| 25 | D4 · arsitektur dashboard dan model dengan warehouse yang sama | PARTIAL | UI operasional membaca MongoDB melalui API. Model dan EDA memakai snapshot SQLite. Kesetaraan angka diperiksa saat impor. Perubahan berikutnya memerlukan refresh. |
| 26 | D4.2 · 10 visual dan ≥5 tipe lanjutan | PASS | Dua Studio masing-masing 12 pilihan termasuk heatmap, treemap, Sankey, small multiples dan box plot. Pilihan tipe diuji di Chromium. |
| 27 | D4.2 · filter, drill-down, tooltip dan cross-filter | PARTIAL | Rentang kalender dan navigasi hierarki diuji. Belum ada bukti untuk setiap pasangan chart, viewport dan tooltip. |
| 28 | D4.2 · ≥4 KPI dan pembanding | PASS | Empat kartu Pusat dan KPI Huria. Periode yang tidak sebanding diberi N/A. |
| 29 | D4.2 · halaman storytelling dan judul berbasis temuan | PARTIAL | Narasi EDA terintegrasi di dashboard Huria. Halaman aktif khusus dengan semua judul berupa temuan belum dibuktikan. |
| 30 | D4.2 · responsivitas dan uji 3–5 pengguna | PARTIAL | Uji Chromium desktop dan navigasi mobile. Pengujian pengguna sebenarnya belum ada. |
| 31 | D4.3 · regresi, baseline, target dan tolok ukur keberhasilan | PARTIAL | Target alokasi Pusat yang dilaporkan, MAE dan pembanding lag satu. Ambang yang disepakati dalam proposal belum ada. |
| 32 | D4.3 · ≥3 algoritma dan tuning | PASS | Linear Regression, Random Forest, Gradient Boosting dan pembanding lag satu. ParameterGrid serta hasil lipatan di models/metrics.json. |
| 33 | D4.3 · validasi temporal dan kebocoran | PASS | 72 sampel pengembangan dan 16 uji. Tiga lipatan waktu dan fitur tertunda. Tes perubahan target lulus. Cakupan adalah skenario retrospektif. |
| 34 | D4.3 · MAE, RMSE, MAPE, R² dan error | PASS | models/metrics.json, holdout.csv, docs/PREDIKSI_R2.md, notebook model. |
| 35 | D4.3 · model terbaik, model card, API dan input baru | PASS | models/forecast.joblib, MODEL_CARD.md, panel Pusat dan inference per Huria. Untuk laporan baru lakukan refresh snapshot. |
| 36 | Kesetaraan dengan Astra Windows | PARTIAL | Jalur aplikasi dipertahankan, port 8083 dan 5174, angka model sama. Revisi terdaftar terpisah. Linux lulus, acceptance Windows R2 belum dijalankan. |
| 37 | T4 · jurnal terbaru dan lembar target | PASS | paper/naskah-final.docx sama dengan naskah Astra (1) serta paper/jurnal-target.md. Ini status keberadaan file. |
| 38 | T4 · target jurnal sah, contoh artikel, bukti peringkat | PARTIAL | JPIT, profil SINTA, pedoman dan dua contoh tersedia. Periode SK, bukti tangkapan layar, batas halaman dan waktu review perlu dilengkapi. |
| 39 | T4 · template, struktur, ≥20 referensi, ≥80% artikel, kemutakhiran | PARTIAL | Daftar mencapai [26]. Validasi jenis, tahun, perangkat sitasi, template dan isi belum selesai. |
| 40 | T4 · semua anggota dan dosen sebagai penulis | FAIL | Draf memuat empat mahasiswa. Krisna dan dosen belum tercantum. Ejaan PM perlu dikonfirmasi. Jangan mengubah penulis tanpa kesepakatan. |
| 41 | T4 · kesesuaian nilai riset, novelty dan reproducibility | PARTIAL | Model konsisten. Perbarui gambar dan temuan mingguan menurut reports/REKONSILIASI_R2.md. |
| 42 | T4 · similarity ≤20% atau syarat jurnal yang lebih ketat | FAIL | Belum ada hasil cek. |
| 43 | T4 dan D8 · pernyataan data, AI, atribusi | PARTIAL | Draf docs/PERNYATAAN_AI.md. Anggota perlu menyatakan pemeriksaan masing-masing dan melengkapi naskah. |
| 44 | D6 · laporan Word/PDF 12–20 halaman dan template | PARTIAL | Laporan Astra (2) tersedia terpisah. Format, NIM, isi revisi R2 dan pengesahan masih perlu ditinjau. |
| 45 | D6 · aplikasi URL publik atau APK dan tautan LMS | FAIL | Yang diuji adalah localhost. URL penilaian dan akun demo aman belum ada. |
| 46 | D6 · slide 10–15 menit dan tanya jawab | FAIL | Tidak ada slide final atau bukti presentasi individu. |
| 47 | D6/D8 · logbook, asistensi dua mingguan dan peer assessment | FAIL | Tidak ditemukan catatan aktual dan formulir terisi. |
| 48 | T3/D5 · timeline, CP1–CP5 dan izin setelah freeze | PARTIAL | D menyebut penyerahan akhir M13. T menetapkan freeze M14 dan presentasi M15. Cek jadwal resmi dosen. Setelah freeze, pastikan perubahan mendapat persetujuan yang disyaratkan. |

Tidak ada status lulus keseluruhan. Anggota harus melengkapi bukti GitHub dan LMS. Submission jurnal adalah nilai tambah sesuai Tracking, bukan syarat artikel sudah diterima.
