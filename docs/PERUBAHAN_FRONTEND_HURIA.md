# Perubahan frontend Huria dan keputusan integrasi

Baseline: `HKBP2(3).zip` -> `app/frontend.zip`. Backend acuan: `HKBP_BACKEND_DATABASE_HURIA.zip`. Tidak mengubah Go/SQL/ETL/database dalam paket ini.

| Area | Sebelum | Sesudah |
|---|---|---|
| Desain | Sidebar, Navbar, design tokens, komponen UI/chart asli | CSS dan UI library asli byte-identik; Sidebar/ Navbar diadaptasi, ikon, collapse, mobile, profil tetap. Halaman data-dependent ditulis ulang menggunakan komponen tersebut; bukan klaim pixel-identik. |
| Auth | Akun dan quick-fill lama; logout lokal | Tiga email development baru, password dari seed; logout POST server lalu clear lokal; role route guard. |
| Routing | Menu lama Huria | 7 menu; subroute pemasukan/pengeluaran; browser back/forward; rute Storytelling/ML/Monitoring/Manajemen lama kembali dashboard. |
| Dashboard | KPI lama dari data nested legacy | 5 KPI periode terpilih, judul bulan dinamis, Line Chart asli (gaps pada null), status laporan dan ringkasan target. Cadangan hanya di halaman anggaran. |
| Data Tabel | Banyak tabel legacy dan custom CSV | Pivot kategori × minggu/bulan, mode tahunan per bulan, filter kategori & rentang, pencarian, urutan, pagination, rekap kas dan realisasi satu bulan. Custom Export Excel server (4 jenis sheet dengan kolom sesuai kontrak), CSV dihapus dari UI. |
| Visualisasi | Studio legacy, 10 mode grafik | Panel kiri checklist kelompok & kategori, parameter periode rentang dan dasar nominal, 10 mode Inggris dari komponen asli, tidak ada kontrol agregasi lama. Ringkasan observasi dan ekspor Excel. Pembatasan chart untuk nilai kosong dan seri terlalu banyak. |
| Kelola Kategori | Belum ada sebagai halaman khusus | Tambah, baca, edit, nonaktifkan, status, cari, pagination; kelompok ditetapkan backend. |
| Kelola Keuangan | CRUD lama nested | Landing 2 kartu, halaman laporan per jenis, tambah, baca, koreksi, pembatalan dengan alasan; preview server sebelum simpan, kategori inline atomik, versi konflik, modal, periode tutup/buka kembali. |
| Anggaran & Target | Belum ada | Daftar target/realisasi, form bulanan checklist, batas kas/cadangan dan preview, edit/pembatalan, estimasi sebelum minggu terakhir berdasarkan API (bukan ML). |
| Wilayah & Huria | Hierarki berbasis API lama dan komponen asli | Master resmi melalui API baru; komponen WilayahHeader, Card, Table, ListControls, Pagination tetap digunakan dengan mode direktori. Hilangkan kolom angka yang tidak didukung, bukan nol palsu. |
| Pusat HKBP | Halaman lama bergantung pada endpoint legacy yang tidak diaktifkan backend baru | Source Pusat legacy disimpan; App sementara mengaktifkan layout transisi Pusat dengan rekap alokasi dan direktori. Bukan implementasi penuh Pusat. |
| API state | Banyak pemanggilan endpoint lama | API client lama digunakan, keuanganApi + context data/versi + hooks, penanganan konflik tanpa retry write otomatis. Backend tetap otoritas nominal. |
| Analytics | FastAPI & model lama | Tidak dijalankan untuk operasional Huria; ETL paket 1 tetap digunakan. |

## File lama dan komponen yang dipertahankan

`src/index.css`, `src/components/ui/index.jsx`, `src/components/charts/AdvancedCharts.jsx`, `src/utils/excelExporter.js`, seluruh asset public, dependency lockfile asli, `src/layouts/PusatHKBPLayout.jsx`, `src/pages/pusat/*` tidak diubah. Komponen shared chart hanya diperbaiki untuk null pada Line/Grouped Bar/Histogram dan label tooltip tahun hard-coded. Wilayah Card/Table/ListControls punya flag `directoryOnly`; mode legacy dipertahankan. Halaman lama khusus Huria tidak digunakan lagi melalui rute; penghapusan fisik opsional setelah memastikan baseline. Tidak ada penghapusan otomatis. Bukan sekadar perubahan filter saja: halaman Studio dan Data Tabel perlu adapter/pengolahan baru karena grain dan kontrak API berubah. Seluruh fungsi legacy yang tidak relevan (jumlah jemaat, kehadiran, API ML, filter organisasi lain) tidak dipalsukan; desain belum diuji pixel regression.

## Batasan yang perlu diketahui

- Kontrak backend mendukung kategori standar berbasis aturan, bukan klasifikasi ML; kategori yang ambigu/pengecualian kebijakan resmi perlu dikaji.
- Laporan minggu berakhir baru boleh disimpan mulai Senin, periode yang ditutup harus dibuka kembali dengan alasan. Alokasi bukan pembayaran setoran. Data dummy saja.
- Grafik Histogram/Box Plot memakai observasi minggu; total parsial ditandai, Line Chart tidak menghubungkan melewati nilai null. Area Chart disyaratkan lengkap, Stacked Bar mengeluarkan periode yang mempunyai nilai null pada salah satu kategori. Maksimal 20 kategori yang digambar; pengguna dapat memilih lebih sedikit. Grafik komposisi memakai nilai tercatat.
- Custom Excel mengekspor tabel detail yang diizinkan kontrak, bukan pivot UI literal. Ringkasan kas selalu seluruh kategori; sheet status pelaporan mengikuti jenis, bukan kategori. Tidak ada filter row-level status pada custom export karena API belum mendukungnya.
- Data Tabel tahunan merupakan pivot per bulan, dan rekap target/anggaran ditampilkan khusus rentang satu bulan; untuk banyak bulan, gunakan sheet anggaran Excel. Tabel dan grafik menggunakan data seri API; label historis per laporan tetap berada pada rincian dan ekspor, seri menggunakan nama master saat ini.
- Pengingat dalam aplikasi, bukan notifikasi eksternal. Riwayat revisi disimpan backend; UI riwayat rinci belum dibuat. Pusat hanya transisi, model dan EDA lanjutan belum dikerjakan.
- Full npm install/build dan browser E2E belum dapat dijalankan pada lingkungan pembuat paket; jangan menyamakan static check dengan runtime verification. Perlu QA Windows dengan MongoDB baru.

Lihat `PANDUAN_INTEGRASI_HKBP.md` untuk pemasangan dan quality gate.
