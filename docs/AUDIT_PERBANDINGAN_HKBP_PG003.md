# Audit ulang HKBP — kesesuaian PG-003 dan desain

## Ruang lingkup dan bukti

Audit ini hanya membaca dua arsip yang baru diberikan PM, membandingkan arsip penghubung HKBP(1).zip dan source hasil patch S6-STABILISASI, serta membaca spesifikasi aktif PG-003 dan log acceptance yang telah dikirim PM. Tidak ada perubahan source, MongoDB, Excel, Git atau konfigurasi. Tidak menjalankan ulang build maupun browser; hasil acceptance merupakan bukti dari log PM, bukan eksekusi baru.

| Arsip | SHA-256 | File setelah normalisasi |
|---|---|---:|
| HKBP bimbingan terakhir(1).zip | 5091f1f856a263f5b809186468103d97af5db20acd03c622d1f9c631684a257c | 357 |
| HKBP(1).zip | 64d045b1c0eb35f4ed51ebe5a29b40a3cb6f6a6fda4e2361d29308b2ba2ef56b | 411 |
| HKBP setelah kau ubah semuaanya.zip | 5e36344eb533eac147fbd1b01b62816f13d1e65b7bf5133fdcefd4dce8bcdee5 | 516 |

CRC outer dan nested ZIP lulus. Normalisasi menghilangkan folder pembungkus HKBP1 dan backend, serta membuka tiga arsip modul. Jumlah termasuk artefak build/cache yang memang terdapat di ZIP, bukan jumlah source murni.

| Bagian | Sama | Diubah | Baru | Hilang |
|---|---:|---:|---:|---:|
| app/frontend | 107 | 22 | 18 | 2 |
| app/backend | 65 | 9 | 60 | 0 |
| app/analytics | 101 | 1 | 0 | 0 |
| data | 4 | 2 | 4 | 0 |
| docs | 11 | 5 | 41 | 0 |
| etl | 3 | 1 | 9 | 0 |
| models | 3 | 1 | 0 | 0 |
| notebooks | 1 | 1 | 0 | 0 |
| scripts | 9 | 0 | 24 | 0 |
| warehouse | 4 | 1 | 2 | 0 |
| root | 0 | 2 | 3 | 0 |

Seluruh frontend 131 file pada arsip bimbingan terakhir identik dengan HKBP(1).zip. Source aplikasi ZIP terbaru identik dengan workspace hasil S6-STABILISASI; perbedaan adalah dist/index.html, penggantian dua aset dist lama oleh tiga aset dist baru, empat pyc hasil tes, dan tiga dokumen S2-S3 yang absen (docs/FRONTEND_FINAL_S2_S3.md, docs/continuity/S2-S3-MANIFEST.csv, docs/continuity/S2-S3-TEST_RESULTS.txt). Jangan menganggap dokumen sengaja dihapus; penyebab tidak dapat dipastikan dari arsip. ZIP mengandung file konfigurasi lokal, master privat dan database lama; jangan membagikan ZIP penuh ke repo/publik.

## Kesimpulan utama

Backend PG-003 memiliki fondasi dan business logic utama yang lulus automated acceptance. Frontend aktif tidak memenuhi syarat mempertahankan desain dan semua interaksi existing. Seluruh data historis final belum tersedia/import; ETL aktual, EDA, notebook dan ML final belum selesai. Tidak ada dasar mengklaim 100% sistem sesuai atau final submission siap. Desain referensi adalah frontend bimbingan terakhir; bukan berarti mengembalikan runtime lama, route berbahaya, data simulasi palsu, scope Pusat lama atau target lokal.

## Register keputusan PG-003

Status OK = ditemukan dalam source dan cakupan tes relevan; PARSIAL = backend/inti ada namun UI, kelengkapan atau validasi lebih lanjut belum; TUNDA = belum final sesuai roadmap. Status bukan jaminan bebas bug. Keputusan terbaru model data mengungguli kebijakan lama untuk pembagian skenario; provenance tetap dipertahankan.

| ID | Status | Bukti dan kekurangan |
|---|---|---|
| K01 | PARSIAL | Desain wajib dipertahankan; App.jsx, Shell.jsx, final.css mengganti design system aktif tanpa persetujuan. |
| K02 | OK | final_api.go, finalRoutes.js, role layouts; hanya HURIA/PUSAT_HKBP; live RBAC. |
| K03 | PARSIAL | final_policy.go: induk/leaf opsional, effective dates dan histori; KelolaKategoriPage dan FinanceEditor memakai tabel/dropdown, bukan accordion/checklist bertingkat sesuai desain. |
| K04 | OK | Jalur aktif tidak menggunakan sesi pagi/siang atau attendance; legacy source retained inactive. |
| K05 | OK | allocation.go dan final_policy.go, TestFinalMixedAllocationAndCash, TestFinalLargestRemainderProperty; 45/55 biasa, 100/0 fasilitas. |
| K06 | PARSIAL | Default OFF, toggle/histori/conditional input via backend dan FasilitasGerejaPage; UI belum berdesain original, fasilitas demo belum terisi. |
| K07 | PARSIAL | DashboardFinal lima KPI lokal, pembanding periode dan scope owner; dashboard histogram, chart lama, storytelling lengkap hilang dari jalur aktif. |
| K08 | PARSIAL | SavePlan expense-only, kas/reserve/closing; UI rekap tahunan ada, warning dan visualisasi realisasi lama perlu dilengkapi; batas plan sampai bulan sekarang perlu review kebutuhan planning. |
| K09 | PARSIAL | Filter ada, checklist scroll dan rentang tanggal; tabel pencarian/sort dan layout compact original tidak dipertahankan. |
| K10 | OK | finalRoutes.js: 8 menu Huria, 7 menu Pusat. |
| K11 | OK | central_reporting.go memakai laporan aktif yang sudah disimpan; tidak ada submit ulang. |
| K12 | PARSIAL | Review/approve, bulan lampau lengkap teruji; UI dropdown/filter satu halaman, bukan navigasi bertingkat. |
| K13 | PARSIAL | Recognition dan status Huria tersedia, tidak ada notifikasi in-app idempotent di navbar aktif. |
| K14 | OK | Approve/Reopen/CAS/immutable revisions dan audit, live pusat-reporting. |
| K15 | PARSIAL | Histori status tiap bulan dan detail mingguan tersedia; histori revisi approval lengkap dan navigasi original belum ada. |
| K16 | OK | Central DTO allow-list, RBAC/export; tidak mengirim field privat lokal. Ini pembatasan field, bukan jaminan bahwa bruto tidak pernah dapat diperkirakan dari rasio tetap. |
| K17 | PARSIAL | Kalender 2023-2026 (hingga tahun berjalan), total annual/accepted vs pending; EDA/dashboard original dan per-Huria tahunan, grafik target, analisis lengkap perlu dilengkapi. |
| K18 | PARSIAL | Backend canonical group, detail satu Huria, comparability dan scope; UI tidak menampilkan union detail lintas Huria sebagaimana rancangan, dan selector bukan pohon bertingkat asli. |
| K19 | PARSIAL | Target Pusat Des-Nov per Huria, list/read/set; detail gap dan histori seluruh siklus/revisi belum ditampilkan lengkap. |
| K20 | OK | central_target.go, complete two cycles B^2/A, manual reason, versioning. Rekomendasi sekarang berdasarkan active accepted; true historical as-of tidak direkonstruksi. |
| K21 | OK / TUNDA | Growth tidak diklaim trained ML; eksperimen nasional ditunda, kebutuhan akademik ML final belum selesai. |
| K22 | PARSIAL | API memiliki delta, gap, basis; TargetEditor menunjukkan A/B/growth/suggested, tetapi tidak menampilkan delta/gap eksplisit dan tabel histori lintas siklus. |
| K23 | PARSIAL | org node/enroll/reset/state/password dan integration org-lifecycle lulus; form single-page bukan drill-down, browser onboarding belum diuji. |
| K24 | OK | Master 34/858/3869; managed awal H-1657/H-520; tiga akun. |
| K25 | PARSIAL | Query backend dynamic canonical; frontend refetch ketika membuka ulang halaman/aksi, belum dibuktikan seluruh propagasi dalam browser. |
| K26 | OK | Database final terpisah, legacy tetap ada. |
| K27 | TUNDA | Data demo 2530 baris ada; Balige historis final dan import aktual belum; opening demo 300000 belum direkonsiliasi. |
| K28 | PARSIAL | Provenance benar, tetapi banner internal development panjang pada Shell melanggar preferensi UI ringkas. Data sintetis tidak boleh diklaim historis asli. |
| K29 | PARSIAL | Pipeline/schema baru dan fixture ETL lulus; warehouse aktual masih legacy dan analytics runtime belum diadaptasi. |
| K30 | PARSIAL | 12 opsi grafik, beberapa tooltip/drill-down/focus; Studio existing diganti, tidak sekadar tambah 2 grafik; crossfilter lengkap tidak terbukti; Sankey Huria kelompok->kategori->total, bukan alokasi Huria/Pusat. |
| K31 | PARSIAL | Patch-only dan dokumen histori/manifest; ada tiga dokumen S2-S3 absen dari ZIP baru, acceptance terbaru belum dicatat di dokumen aktif. PM kemudian mengizinkan paket besar dan pengujian gabungan. |
| K32 | OK | Pengembangan dimulai setelah arahan PM; histori desain dipertahankan. |

## Audit alur dan desain per halaman

### Shell dan login
- Before App.jsx memakai AuthProvider, login existing, HuriaLayout, PusatTransisiLayout. PusatTransisiLayout adalah jalur aktif transisi, bukan semua halaman Pusat lama sudah aktif dan benar.
- After App.jsx memakai FinalSessionProvider, final layouts, Shell.jsx, final.css. LoginPage baru dengan kf-login dan informasi development. Sidebar original berikon/collapse dan navbar breadcrumb, pengingat, refresh dan profil tidak dipakai. Route lama /huria/keuangan/pemasukan dan /huria/wilayah/distrik/... tidak dicocokkan oleh finalRoutes.js sehingga kembali dashboard. Token kini memory-only (refresh perlu login) sebagai keputusan teknis keamanan, bukan syarat bisnis PM; pertahankan keamanan bila memperbaiki UX.
- Komponen original banyak masih identik. Pemulihan sebaiknya adaptasi komponen dan layout asli pada client API final, bukan revert App lama atau reintroduce AuthContext lama tanpa penyesuaian.

| Workspace/menu | Before source | After source | Temuan |
|---|---|---|---|
| Huria Dashboard | 19481 B/410 baris | 4035 B/9 baris | Backend KPI dan coverage ada; original KPI berikon, tren, histogram, InsightsAndStorytelling tidak lagi dipakai. |
| Huria Data Tabel | 16129 B/391 baris | 2550 B/10 baris | Filter jenis/basis/waktu, server dataset, CSV/XLSX ada; search baris, sort, bentuk pivot dan custom export pilihan kolom tidak dipertahankan. |
| Huria Studio | 9430 B/113 baris | 120 B/2 baris wrapper | Studio lama diganti shared DatasetPanel/Visuals, 12 grafik tersedia tapi layout asli tidak dipertahankan. |
| Huria Kelola Kategori | 6055 B/82 baris | 3931 B/8 baris | CRUD nonhapus, mapping otomatis dan hierarchy; belum accordion dan tombol tambah anak per induk. |
| Huria Kelola Keuangan | 8965 B/108 baris | 5841 B/11 baris + FinanceEditor | Operasi preview/save/cancel/close/reopen/history ada; tab/route lama diganti dropdown/tabel; tanggal deadline tersedia backend namun tidak ditampilkan pada tabel utama. |
| Huria Anggaran | 9675 B/150 baris | 3244 B/7 baris + FinanceEditor | Expense-only benar, budget vs actual/annual total ada; desain existing dan warning/presentation perlu dipulihkan. |
| Huria Fasilitas Gereja | baru | 1687 B/7 baris | Toggle, kategori dan histori ada; gunakan design system original. |
| Huria Wilayah & Huria | 162 B/4 baris wrapper | 139 B/3 baris wrapper | MasterDirectory lama diganti Directory, daftar flat + filter; drill-down, card/viewtoggle/breadcrumb hilang. |
| Pusat Dashboard | 29158 B/685 baris | 4878 B/8 baris | Accepted-only default, pending terpisah, KPI dan total annual ada; desain dan kelengkapan EDA belum sesuai. |
| Pusat Data Tabel | 98572 B/2195 baris | 3486 B/11 baris | Backend scoped benar, desain/filter/ekspor lama tidak dipertahankan; hapus semantik sesi/attendance lama secara sah. |
| Pusat Studio | 55744 B/1296 baris | 120 B/2 baris wrapper | 12 opsi shared, bukan Studio yang disetujui dosen. |
| Pusat Kelola Pelaporan | baru | 6545 B/10 baris | Review, histori bulan, approve/reopen; perlu alur distrik -> ressort -> Huria -> detail dengan pola original dan notifikasi. |
| Pusat Target | baru | 5328 B/9 baris | Set target/growth, current basis tersedia; tidak ada histori lengkap dan tampilan delta/gap eksplisit. |
| Pusat Kelola Wilayah & Huria | 51381 B/1168 baris | 8574 B/13 baris | Backend org lifecycle lebih aman; navigasi bertingkat diganti form/dropdown. |
| Pusat Wilayah & Huria | 8147 B/279 baris | 139 B/3 baris wrapper | Komponen direktori flat yang sama dengan Huria; navigasi lama hilang. |

Ukuran dan jumlah baris hanya menunjukkan pergantian implementasi, bukan metrik kualitas; source baru ditulis banyak baris panjang dan komponen bersama.

## Temuan teknis tambahan
1. `scripts/start_backend.ps1` masih `go run ./cmd` (legacy). README aktif memakai `./cmd/serve-final`; ubah launcher default atau tandai legacy agar tidak salah start. Jangan menghapus legacy sebelum migration aman.
2. `DataTable` pada `components/final/Shared.jsx` hanya pagination. `DatasetPanel.jsx` mengunduh empat sheet tetap, bukan custom pilihan kolom/worksheet sebagaimana dialog lama. Export backend tetap lebih aman (versi/snapshot, typed XLSX, scope) dan harus dipertahankan; kembalikan kemampuan custom melalui kontrak aman.
3. `Visuals.jsx`: Trend custom SVG, horizontal summary custom, reuse donut/treemap/histogram/boxplot lama, SankeyChart, small multiples custom. Period selection hanya menyaring tabel detail; category focus memicu request. Tidak membuktikan cross-filter dua arah seluruh grafik. Sankey Huria hanya kelompok-kategori-total. Perbaiki sesuai basis yang memang diizinkan.
4. `central_target.go` AnnualActual menyatakan tidak merekonstruksi state historis; target basis disimpan saat keputusan. Jangan menggunakan hasil sekarang sebagai prediksi as-of masa lalu. UI hanya selected cycle; repository revision disimpan tetapi belum endpoint publik histori target lengkap.
5. Histori Huria `History` memakai `version` hanya sebagai initial state snapshot. Query history tidak berubah otomatis ketika aggregate version berubah; risiko daftar lama setelah commit sampai reload. Perlu invalidasi dan uji browser. Status penerimaan page query tersedia tetapi tidak ada polling/event notification global.
6. Pusat review data membawa `start`, `deadline`, status dan keputusan; UI tidak menampilkan semua tanggal/aktor yang tersedia. Histori keputusan lama tetap immutable di repository.
7. Data actual: CSV Simaremare 2050 baris, Balige 2026 480 baris, plus dua XLSX. No Balige 2023-25 final CSV di ZIP, no complete combined final dataset. Demo generator menolak aggregate nonpristine, tidak import otomatis, tidak membuat approval/target/plan/close, fasilitas OFF. FirstSaved = waktu import aktual, bukan waktu historis yang direkonstruksi. Import demo sekarang juga berpotensi menghalangi bulk import final yang membutuhkan kondisi awal pristine.
8. `data/processed/warehouse.db` identik byte-for-byte dengan arsip sebelum. SQLite integrity OK; berisi dim_sesi/fact_pelean/fact_kehadiran/fact_setoran dan schema legacy. `warehouse_keuangan.db` final tidak ada di ZIP. `app/analytics` 101/102 file sama, hanya README berubah. `models/model.joblib`, metrics, card dan `notebooks/01_eda.ipynb` tidak berubah. Python config masih mengarah warehouse.db. Pipeline ETL baru tidak berarti actual warehouse/EDA/ML final selesai.
9. Acceptance PM: 131 Go main PASS,49 sub PASS,1 legacy SKIP,0 FAIL;151 JS/Vitest PASS,9 ETL PASS,2530 CSV/XLSX parity; Vite build, final MongoDB integrations, proxy dan three-account smoke lulus. Log tidak membuktikan kualitas visual, seluruh workflow browser, deployment, final dataset atau academic deliverables.
10. Dokumen aktif S6 masih menyebut last live gate S1B-2B-2; perlu catat acceptance terbaru dan audit ini. Tiga dokumen S2-S3 absen, README masih link ke salah satunya. Jangan menghapus histori atau menandai data/ML selesai.

## Rencana koreksi tanpa desain baru

1. Kunci source UI original dari bimbingan terakhir; buat inventaris komponen/layout dan fitur yang harus dipertahankan. Adaptasi auth, navbar, sidebar, theme, routing, old component structure ke API final, jangan kembali ke runtime lama. Hapus banner teknis panjang; sediakan penjelasan provenance singkat dalam konteks informasi data dan metodologi.
2. Selesaikan 15 menu dengan 8/7 role. Pulihkan notifikasi, hierarki, tab, pencarian/sort, custom export, EDA dan Studio existing + 2 grafik, target history, validasi dan invalidasi state. Perubahan tampilan hanya untuk kebutuhan PG-003 yang disepakati. Uji regression dan actual browser dengan test DB non-destructive.
3. Finalisasi CSV kedua Huria secara terpisah dari data asli, preserving gross sumber dan calculated allocation PG003, hanya facility 100%, expense unshared. Pelengkap sintetis diberi provenance. Selesaikan duplicate/date/cakupan/opening dan mapping fasilitas; verifikasi file/commit/readback identik; backup sebelum import. Jangan membuat penerimaan bank/histori approval asli fiktif; gunakan skenario demo jelas bila diperlukan.
4. Setelah import, uji dashboard kedua role dengan data nyata/derived/demo yang tersedia dan accepted/pending yang benar. Bangun warehouse aktual, data quality/EDA, notebook dan eksperimen minimal 3 algoritma sesuai rubrik, model card dan integrasi. Deployment, user tests, dokumentasi akademik dan kontribusi anggota masih tahap akhir.
5. Gunakan satu patch besar terukur, exact relative paths, manifest dan evidence, update pengembangan/perbaikan/6 continuity, dan acceptance akhir. Audit ini bukan patch, belum ada source atau database yang diubah.
