# Arsitektur, alur dan data PG-003

## Komponen

React/Vite memakai komponen UI dan grafik dari ZIP bimbingan. Browser memanggil `/api` melalui proxy Vite. Go mengautentikasi sesi dan memilih proyeksi data sesuai role. MongoDB menyimpan master dan head aktif per Huria. Perintah yang mengubah keuangan memeriksa versi head dan memublikasikan revisi yang lolos validasi. Snapshot per minggu menyimpan nama kategori, aturan dan alokasi rupiah pada waktu pencatatan. Mutasi yang mengacu versi kedaluwarsa perlu memuat ulang data.

| Alur | Jalur aktif |
|---|---|
| Login, shell dan navigasi | `app/frontend/src/App.jsx`, `context/FinalSession.jsx`, `components/final/Shell.jsx`, layout Huria dan Pusat |
| Daftar dan edit laporan Huria | `pages/huria/KelolaKeuanganPage.jsx`, `components/final/FinanceEditor.jsx`, API `/api/keuangan/huria/commands/*` |
| Tabel dan Studio | Halaman terpisah pada masing-masing role, `components/final/StudioData.jsx`, `/dataset`, `/export/csv`, `/export/xlsx` pada scope role |
| Review/approval Pusat | `/api/keuangan/pusat/reporting/months`, `/review`, `/approve`, `/reopen` pada prefix reporting |
| Keputusan tahunan | `/api/keuangan/pusat/target`, `/target/set`, `/target/cycles`, `/decision-history`, `/decision-revision` |
| Model dan inference | `GET /api/keuangan/pusat/forecast?huriaId=…`, proses Python lokal, SQLite via `vw_ds_penerimaan_bulanan`, model dari `models/forecast.joblib` |
| Direktori dan pengelolaan | `/api/keuangan/hierarchy` untuk master, `?scope=managed` untuk akun terkelola, perintah melalui `/api/keuangan/pusat/org/*` |

## Aturan yang memengaruhi angka

- Pemasukan biasa mengikuti alokasi tersimpan 45% lokal dan 55% pusat. Fasilitas adalah 100% lokal. Pembulatan pada batch menjaga jumlah bagian sama dengan bruto. Saldo kas adalah saldo awal ditambah pemasukan lokal dikurangi pengeluaran. Cadangan anggaran mengurangi kas tersedia.
- Satu batch untuk Huria, jenis dan Minggu penutup. Kalender Senin–Minggu WIB. Input dapat disimpan setelah Minggu berakhir, dengan H+3 sebagai batas tepat waktu. Pos eligible yang tidak dicentang menjadi nol pada laporan tersimpan. Minggu tanpa laporan dipertahankan kosong.
- Pusat hanya memperoleh pos dengan definisi bagian Pusat. Approval memerlukan bulan lampau dan seluruh pemasukan mingguan yang wajib. Approval tidak memerlukan pengeluaran atau penutupan lokal. Reopen mengubah penerimaan aktif, lalu Huria dapat mengoreksi apabila bulan lokal terbuka.
- Target tiap Huria menggunakan Desember–November. Alokasi, target dan proyeksi ML memiliki tabel, satuan waktu dan sumber yang berbeda. Keputusan target menyimpan basis rekomendasi dan versi. Layanan histori membatasi akses interaktif sesuai jendela versi repository.

## Sumber dan transformasi

| Tahap | Bukti dan perlakuan |
|---|---|
| Ringkasan warta Balige dan workbook detail | 1.955 baris sumber dalam 130 kandidat minggu. Empat minggu dengan konflik/tanggal berisi 108 baris dikarantina. 1.847 baris pada 126 minggu memenuhi kriteria agregasi. Nilai bruto sumber dipertahankan. |
| Pelengkap Balige | Dari 205 minggu, 79 minggu memakai pelengkap sintetis. Pengeluaran merupakan skenario. Baris model menyimpan label asal. Asal pelaporan, nol struktural dan nominal hasil model dapat ditelusuri di CSV dan plan. |
| Simaremare Jae | 205 minggu sintetis, 410 batch pemasukan/pengeluaran. Bentuk data sama dengan Balige. |
| Workbook pelean nasional | 47 bulan diperiksa sebagai sumber struktur/metadata. Nominal nasional tidak digabung ke histori kedua Huria atau dijadikan label prediksi lokal. |
| Excel dan CSV final | Balige di `data/local/model/`, Simaremare Jae di `data/synthetic/simaremarejae_demo_2023_2026.*`. Pasangan `balige_demo_2026.*` adalah fixture regresi lama dan tidak digabung lagi. |
| MongoDB → warehouse | CLI Go menghasilkan snapshot tervalidasi, Python membangun SQLite atomik. Fakta pelaporan dan pos kategori–minggu memakai grain berbeda. Tabel staging mingguan/bulanan berdiri sendiri. Gunakan [schema](../warehouse/schema_keuangan_final.sql) dan [ERD](../warehouse/ERD_KEUANGAN_FINAL.md). |
| Demonstrasi | Saldo awal Rp300.000 tiap Huria. Aktor `PG003-DEMO` menyimpan keputusan validasi/target contoh dengan audit terpisah. Oktober 2026 ditutup lokal, November Balige disisakan untuk dicoba. Tanggal pembuatan skenario bukan tanggal keputusan historis gereja. |

## Menjalankan di lingkungan lain

Contoh konfigurasi berada di masing-masing aplikasi. Tidak diperlukan port Python terpisah. `serve-final` menjalankan inference per permintaan yang lolos autentikasi Pusat dan scope Huria. Untuk instalasi lokal ini, mulai backend dari `app/backend`. Jaga akses ke model, data privat dan backup di filesystem lokal. Snapshot bawaan disediakan untuk mereproduksi notebook sebelum Mongo diisi. Refresh warehouse setelah perubahan operasional untuk memperoleh inferensi atas data terkini. Setup lokal belum dipublikasikan sebagai layanan akademik.

## Peran akademik

Michael bertindak sebagai Project Manager, Novi memilih Data Engineer, Octavia memilih Data Analyst, dan Elisabeth memilih ML Engineer sesuai percakapan tim. Penanggung jawab App Engineer belum terkonfirmasi pada bukti yang dilampirkan. Pemetaan peran dipakai untuk serah terima, dan tidak membuktikan kontribusi commit atau pelaksanaan tugas individu.
