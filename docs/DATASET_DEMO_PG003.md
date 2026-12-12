# Checkpoint RECOVERY-PG003 (12 Desember 2026 WIB)

**Status:** paket koreksi source dan paket data model privat disiapkan; acceptance Windows/browser dan import MongoDB aktual belum dilakukan. Ini bukan penutupan seluruh proyek.

## Baseline, keputusan dan bukti
- Baseline aktual `HKBP setelah kau ubah semuaanya.zip`, SHA256 `5e36344eb533eac147fbd1b01b62816f13d1e65b7bf5133fdcefd4dce8bcdee5`, 516 file setelah normalisasi nested ZIP. Acuan desain `HKBP bimbingan terakhir(1).zip`, SHA256 `5091f1f856a263f5b809186468103d97af5db20acd03c622d1f9c631684a257c`. Hasil audit lengkap disimpan di `docs/AUDIT_PERBANDINGAN_HKBP_PG003.md`; itu audit keadaan sebelum koreksi, bukan status lulus baru.
- Baseline S6 telah lulus acceptance otomatis di laptop PM: 131 tes utama Go +49 subtes, 1 legacy Mongo test skip, 151 JS/Vitest, 9 Python, Vite build, Mongo final integration dan tiga akun, `FINAL AUTOMATED SYSTEM ACCEPTANCE OK`. Log PM 603 baris. Bukti itu berlaku untuk baseline, bukan otomatis untuk perubahan ini.
- Tidak mengulang fondasi backend. Tetap final port 8082 / PG-003. Role Pusat HKBP dan Huria, scope server, 45/55 ordinary, 100/0 facility, kategori historis, minggu Senin-Minggu WIB dan H+3, anggaran pengeluaran/cadangan/kas, approval pusat setelah bulan lengkap, reopen/CAS, target Des-Nov, lifecycle akun dipertahankan. Tidak memakai API lama pada graf aktif. Tidak ada perubahan schema koleksi atau saldo awal.

## Pemulihan desain dan fungsi
- Pakai kembali sidebar/nav/login, design token, Card/Button/Table/KPI, ikon dan collapse/mobile, breadcrumb, refresh, bell, serta komponen chart dan EDA original. Hapus banner pengembangan global; tidak mengembalikan angka demo/fake legacy. New forms remain adapted to original components; visual equivalence requires browser review.
- Directory master memakai card/table/search/pagination dan URL drill-down distrik-resort-huria. Pusat reporting/target/akun memakai navigator card bertingkat plus filter. Bukan route detail penuh untuk semua form Pusat.
- Kelola kategori accordion/tambah anak; laporan tab pemasukan/pengeluaran, kelompok parent, deadline dan pengingat. Leaf historical introduction sesuai domain meski seluruh anak nonaktif. History refresh mengikuti versi. Dashboard Huria buka bulan laporan terakhir, Dashboard Pusat bulan sebelumnya. Notifikasi Huria berdasarkan bulan kini/sebelum dan 50 event terbaru; Pusat pengingat review bulan sebelumnya max50 owner. Notifikasi bukan sistem inbox lengkap.
- Data Tabel search/sort, Custom Export Excel memilih sheet dan kolom; snapshot divalidasi ulang, full server CSV/XLSX tetap tersedia. Studio dua panel, 12 tipe grafik, reuse chart original jika observasi lengkap; null gaps tidak diimputasi. Sankey Huria memakai stored local/central allocation pada pemasukan bruto; Pusat hanya central. Kategori focus server; drill-down periode membatasi tabel detail. Crossfilter seluruh chart belum lengkap. Target gap/delta dan pilihan siklus; bukan histori revisi immutable lengkap.
- Launcher start_backend sekarang final. Tiga dokumen S2-S3 yang hilang dipulihkan.

## Data model dan provenance
- Pisahkan code ZIP dari paket data privat `HKBP_DATA_MODEL_PG003.zip`, ekstrak tiga file ke `data/local/model`. Tidak memasukkan warta mentah, private config/master, database atau cache ke patch source.
- Balige: 205 minggu 2023-01-01 sampai 2026-11-29, 410 laporan, 5.545 baris leaf snapshot. Dari 1.955 record sumber, 1.847 record pada 126 minggu kandidat dipakai bruto aslinya (53/41/32 minggu 2023/24/25), agregasi kategori menjadi 1.687 baris positif berlabel MODEL_SOURCE_PG003. Empat minggu konflik/tanggal (108 record) tidak dinyatakan valid; 79 minggu total dilengkapi model sintetis termasuk 48 minggu 2026. Semua pengeluaran sintetis. Sel kategori yang tidak ada di sumber menjadi unchecked 0 dalam skenario, bukan pernyataan historis lengkap. Fasilitas dipetakan sewa gedung/aset dan skenario interval aktif Jan2023-Ags2025, OFF kemudian; status historis nyata belum diketahui. Semua ordinary mengikuti PG-003, bukan pembagian historis terobservasi. Opening Rp300.000 per Huria tetap opening demonstrasi; kandidat saldo historis belum direkonsiliasi.
- Simaremare Jae: data sintetis S4 yang sudah ada tetap sama (205 minggu, 410 laporan, 2.050 baris). Total dua Huria 820 laporan/7.595 pos kategori-minggu (bukan semuanya transaksi nyata atau observasi independen ML). Balige bruto 8.529.037.000, local 4.158.073.150, central 4.370.963.850, pengeluaran 608.880.000. Simaremare bruto 1.424.344.000, local 640.954.800, central 783.389.200, pengeluaran 380.850.000. Ini total skenario, bukan saldo bank atau penerimaan disetujui.
- Model plan pinned SHA256 `7fdfc51000f038f5aba6a216050e9f2861cb638d9d690bb88de299bed815b2bd`. Domain Go yang menghasilkan CSV dan commit; workbook snapshot numeric, checked/zero/provenance dan seluruh sel sama. `etl/prepare_model_data.py` reproduksi plan dari workbook audit asli. Model importer membaca dan memverifikasi CSV, build aggregate domain, CAS satu owner, readback CSV; hanya pristine version1 atau identik v2 untuk resume. Tidak overwrite perubahan manual. Snapshot provenance MODEL_SCENARIO/MODEL_EDITED untuk laporan; sumber baris CSV lebih rinci. ETL mengenali label model.
- Import bukan otomatis saat replace. Setelah acceptance dan backup: `scripts/Import-HKBP-Model.ps1` preview, kemudian `-Apply -Confirm PG003-MODEL-SCENARIO`. MongoDB Database Tools mongodump dibutuhkan; hentikan seluruh writer termasuk server lama. Tidak membuat approval, plan, close atau target otomatis. Pusat dapat melihat pending; accepted sampai pengguna review/approve sesuai aturan. Jangan reset/reinit database untuk memaksa import. Rollback source tidak merestore data.

## Verifikasi dan pekerjaan terbuka
- Lihat `docs/continuity/RECOVERY-PG003-TEST_RESULTS.txt` untuk tes lokal aktual; full Go 1.25.6 dan Vite/Vitest/Windows/Mongo baru belum dijalankan di environment assistant. Installer checksum dan rollback diuji pada baseline. Browser 15 menu dan kedua akun Huria masih wajib diperiksa; tidak menjanjikan pixel-identical atau bebas bug. Setelah import, periksa dashboard/data tabel/visualisasi, saldo dan approval pada cakupan skenario.
- [x] Koreksi source UI dan fungsi yang dicantumkan di atas; siapkan data model dan panduan import.
- [ ] Acceptance otomatis baru dengan data pack privat + QA browser dibanding desain referensi.
- [ ] Import aktual setelah backup/preview; validasi penerimaan administratif skenario oleh Pusat bila diperlukan, bukan otomatis.
- [ ] Sisa gap audit: crossfilter penuh, seluruh histori keputusan/target, daftar gabungan detail kategori lintas Huria, perencanaan anggaran masa depan (backend masih membatasi bulan berjalan), parity detail layout/UX dan EDA Pusat. Jangan menandai semua 32 keputusan lulus.
- [ ] ETL aktual ke warehouse final, EDA/notebook, 3 model ML + evaluasi/model card/integrasi, deployment security dan submission. Growth target bukan ML terlatih. Jangan mengklaim data sintetis adalah data asli. Kontribusi tim harus nyata, bukan rekayasa histori commit.

Panduan aktif: `docs/RECOVERY_PG003.md`. Manifest: `docs/continuity/RECOVERY-PG003-MANIFEST.csv`. Riwayat dokumen di bawah checkpoint ini dipertahankan sebagai sejarah, bukan instruksi aktif jika bertentangan.

---

# Dataset demonstrasi PG-003 — S4-DEMO-V1

## Kontrak dan provenance

Pemasukan biasa 45% Huria dan 55% Pusat, fasilitas 100% Huria; pengeluaran mengurangi kas tanpa pembagian. Dataset demonstrasi ini memakai kategori awal (fasilitas OFF), bukan hasil fitting data asli. Tidak ada persetujuan, target, penutupan, anggaran atau tanggal pelaporan historis buatan. Opening Rp300.000 per Huria dipertahankan sebagai nilai demo terpisah. Periode diatribusikan pada Minggu WIB.

- H-520 Simaremare Jae: 205 minggu 2023-01-01 s.d. 2026-11-29, 205 laporan pemasukan + 205 pengeluaran; 1230 leaf pemasukan dan 820 leaf pengeluaran.
- H-1657 Balige: 48 minggu 2026-01-04 s.d. 2026-11-29, 48+48 laporan; 288 leaf pemasukan dan 192 leaf pengeluaran.
- 2530 baris total; `nominal_rp` adalah gross pemasukan atau nominal pengeluaran. Untuk expense, `huria_rp`/`pusat_rp` = 0 sesuai Row domain, bukan berarti pengeluaran nol. `checked=true` dengan nilai 0 adalah input eksplisit. Tidak ada fasilitas aktif pada skenario awal ini.
- `record_id` unik (owner/week/kind/category). Nama dan metadata kategori dari snapshot report. `versi_import=2` adalah versi publikasi awal skenario, bukan versi data yang akan selalu berlaku setelah koreksi. `sumber_data=DEMO_SYNTHETIC`. File ini snapshot numerik, tanpa formula Excel yang menghitung ulang hasil domain.

## File dan hash

- `simaremarejae_demo_2023_2026.csv` (2050 baris; {'2023': 530, '2024': 520, '2025': 520, '2026': 480}); SHA256 `ece49555ff52d282343ce17b5be2616fe4394b1a8f1baf8d35bb2757a7ac88a6`; `simaremarejae_demo_2023_2026.xlsx` SHA256 `bfec8799b1467b0b73ba60bc208f1cdb8fd4bb87d79b6f9285acc425b3b62a7a`.
- `balige_demo_2026.csv` (480 baris; {'2026': 480}); SHA256 `988d02e95a21a4b7ed18c9295f611211fbc115033187776043a3f029cf18a3ce`; `balige_demo_2026.xlsx` SHA256 `e3dc08c97b3bedac2b4594b5ae9476587b74562113ce143cbe97bfe0fedfb30e`.

## Reproducibility dan import

`BuildDemo` adalah generator tunggal. `DemoCSV` memproyeksikan aggregate tersebut secara deterministik (waktu commit nyata tidak masuk CSV). Dari `app/backend`, `go run ./cmd/export-demo-csv -out <folder-baru-yang-sudah-ada>` menghasilkan dua CSV baru, menolak overwrite. Dari root, `python scripts/demo_workbooks.py --dir <folder-baru> --create` menghasilkan XLSX tahunan dari CSV, lalu memverifikasi semua sel. Default `python scripts/demo_workbooks.py` hanya memeriksa paket asli; memerlukan openpyxl dari etl/requirements-s4.txt. Go `TestBundledDemoCSV` membandingkan semua field termasuk nilai nol, provenance dan ID terhadap generator; perbedaan newline/BOM Windows diterima, perubahan isi ditolak.

`Run-HKBP-S4.ps1` memverifikasi pasangan CSV/XLSX sebelum preview/import demo; CLI `data-final` mengecek kedua CSV terhadap calon aggregate sebelum write, memeriksa ulang versi2 yang sudah ada dan readback. Tidak membaca angka lain dari workbook. Semua perubahan nominal/file yang tidak cocok ditolak sebelum commit (kecuali perubahan concurrent oleh pihak lain di luar kontrol script; jangan edit file atau pakai writer lain selama maintenance). Import memerlukan backup dan konfirmasi eksplisit S4-DEMO-NOT-REAL; hanya pristine aggregate awal. Tidak ada import otomatis, tidak ada approval dibuat, tidak ada reset data existing. Live MongoDB integration disiapkan, belum dijalankan di Windows setelah paket ini. Snapshot yang dikoreksi kemudian boleh berbeda; provenance tetap DEMO_EDITED.

## Balige dari warta

Proyeksi 1955 baris 2023-2025 dengan nominal bruto ekstraksi warta dan alokasi PG-003 sudah dibuat terpisah pada checkpoint keputusan data. Bukan file CSV demo Balige 2026, bukan input audit mentah checksum-pinned, dan belum merupakan import final. Deduplikasi, tanggal, kelengkapan, transitori, saldo awal serta klasifikasi fasilitas perlu diselesaikan secara terpisah; jangan menutupi perbedaan sumber. Dataset gabungan kedua Huria dan CSV final untuk DA/DS dibuat sesudah stabilisasi sistem. Data sintetis dapat memakai kontrak operasional yang sama, tidak dianggap pengamatan asli. ETL, EDA, notebook, ML terlatih dan evaluasi final tetap di roadmap.
