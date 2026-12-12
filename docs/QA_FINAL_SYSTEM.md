# Rujukan aktif PG-003

Ringkasan yang berlaku untuk arsip penyerahan berada di docs/qa/HASIL.md dan docs/ACCEPTANCE_PG003.md. Angka pengujian dan cakupan di bawah berasal dari versi sebelumnya.

---

## Arsip sebelum penyerahan PG-003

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

# Acceptance stabilisasi sistem PG-003

## Prasyarat dan batasan

PM sudah mengonfirmasi replace S4. Gate live terakhir yang terbukti adalah S1B-2B-2; S1B-3A, S1B-FINAL, S2-S3 dan S4 acceptance Windows masih tertunda. Jangan deploy, import histori, mutate akun asli atau klaim PASS sebelum bukti. Backend lokal Go 1.25.6 sesuai go.mod, MongoDB running, master lokal, konfigurasi final existing; Node/npm sesuai lockfile, Python + openpyxl. Jangan reinitialize, drop DB atau ubah saldo awal. Hentikan server pada 8082/5173/4173; tidak membunuh proses lain sembarangan.

Dari root proyek PowerShell:

```powershell
python -m pip install -r etl/requirements-s4.txt
Set-ExecutionPolicy -Scope Process -ExecutionPolicy Bypass -Force
.\scripts\Test-HKBP-FinalSystem.ps1
```

Script memeriksa CSV/XLSX, tes ETL fixture, npm ci + Node/Vitest/build Vite, full Go test dengan URI/master explicit (fixture namespace unik), build final/legacy/data CLI, server runtime, Vite preview/index/proxy `/api/health`, smoke tiga akun. Proses yang diluncurkan script dihentikan dalam finally. Prompt sandi tersembunyi; jangan paste password atau token. Target: FINAL PROXY SMOKE OK, FINAL BACKEND ACCEPTANCE OK dan FINAL AUTOMATED SYSTEM ACCEPTANCE OK. Jika gagal, berhenti dan kirim output error pertama/stack tanpa rahasia. Log startup path dicetak; jangan commit log lokal. Backup/restore deployment belum diuji. Script tidak menulis laporan aktual, tidak mengimpor dataset, tidak melakukan valid mutation organisasi; fixture tests boleh menulis pada namespace test khusus.

## Browser acceptance setelah automated PASS

Jalankan backend di terminal 1 (`cd app/backend; go run ./cmd/serve-final`), frontend di terminal 2 (`cd app/frontend; npm run dev`). Buka http://127.0.0.1:5173. Gunakan akun existing; jangan mengisi transaksi asli untuk QA. Valid mutation diuji oleh integration fixture; QA browser mutasi membutuhkan lingkungan test terpisah atau keputusan dan backup eksplisit.

- [ ] Login tiga akun, loading/error, logout dan refresh sesi, browser DevTools Network hanya /api final, tanpa console exception.
- [ ] Balige dan Simaremare Jae: 8 menu masing-masing, owner/saldo/kategori sesuai, status kelengkapan, dataset periode/category selection/clear/missing vs zero, CSV/XLSX dan versi. Fasilitas OFF dan empty state wajar. Cek preview tanpa commit bila data kosong. Jangan simpan laporan untuk test di DB aktual.
- [ ] Pusat: 7 menu, review dan status sinkron, pending terpisah accepted, filter wilayah/canonical category, ekspor, target N/A bila basis belum lengkap, registry baca akun. Tidak melihat bruto/lokal/pengeluaran/fasilitas/kas Huria. Jangan approve/reset/enroll akun nyata untuk QA.
- [ ] Navigasi ulang, ukuran layar desktop/mobile, 12 mode chart, empty-state, tooltip/drill-down/fokus kategori ketika dataset tersedia. Perlu fixture/data yang disepakati untuk QA nonempty, bukan klaim dari tampilan kosong.
- [ ] Cek pesan gagal, tidak ada fallback legacy; data finance/saldo awal tetap sama. Dokumentasikan screenshot dan bug. Jangan menampilkan sandi/password sementara dalam bukti.

Automated PASS tidak membuktikan browser, full interaction, deployment publik, data historis, ML, atau submission. Setelah sistem stabil, lanjutkan CSV final dua Huria, import berprovenance/backup, ETL aktual, EDA/notebook, tiga algoritma ML/evaluasi/integrasi, QA akhir dan handoff.
