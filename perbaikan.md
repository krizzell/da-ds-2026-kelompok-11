# Checklist revisi · PG-003 R2 · 12 Desember 2026

Acuan runtime Astra (3) SHA-256 6e8d027bd977bb31a9a1501e7fcb3d02aaca5faa2c675f20c1d445e865dbb3a8. Pembanding repositori bimbingan (7) 5091f1f856a263f5b809186468103d97af5db20acd03c622d1f9c631684a257c. Kode aplikasi berbantuan AI. Integrasi dikerjakan bertahap melalui 15 PR. Status di sini menunjukkan verifikasi teknis pada salinan terisolasi.

- [x] Pisahkan data privat, gunakan namespace kosong hkbp_pg003_r2_dev tanpa menghapus DB lama. Schema MongoDB dan DDL warehouse tetap kompatibel.
- [x] Perbaiki generator skenario, pertahankan bruto sumber dan total pemasukan bulanan. Rincian pada docs/SUMBER_R2.md. Tambahkan statistik evaluasi dan korelasi. Arahkan etl/run_etl.py ke pipeline final.
- [x] Input mengikuti minggu terakhir selesai. Aktivasi bisa mencakup minggu terbuka sebelumnya, pengaturan tidak menulis ulang laporan. Fasilitas 100% lokal, penerimaan biasa 45% lokal dan 55% Pusat.
- [x] Rentang tanggal, bulan dan tahun mengikuti mode. Satu bulan/tahun otomatis dirinci mingguan. Dashboard Pusat membedakan diterima dan pending.
- [x] QA Linux di docs/qa/R2.md. Perubahan per file pada docs/qa/perubahan.csv dan manifest distribusi. Seluruh path aplikasi Astra dipertahankan. Arsip privat dipisah dari Git.
- [ ] Michael A1/A2/A3, Krisna B1/B2/B3, Novi C1/C2/C3, Octavia D1/D2/D3, Elisabeth E1/E2/E3 melakukan pemeriksaan, commit, PR, review dan pembuktian DA/DS. Urutan dan dependensi lihat docs/INTEGRASI_R2.md.
- [ ] Sesudah A3, uji Windows dari clone baru, cek izin dan bukti mingguan, revisi jurnal serta laporan dan lengkapi ketentuan dosen di docs/KEPATUHAN_R2.md. Hanya lanjut ke master setelah review.

---

## Catatan sebelumnya · acuan historis Astra

# Checklist penyerahan proyek PG-003

- [x] Basis bimbingan dan resolusi konflik desain/domain dicatat.
- [x] Delapan menu Huria dan tujuh menu Pusat berjalan lewat proxy dan akun aktual.
- [x] Kategori, pembagian, kas, cadangan, approval, reopen, target dan snapshot versi diuji.
- [x] Dua dataset Excel/CSV, staging warta dan master hierarki masuk ke alur impor terpisah.
- [x] Rekonsiliasi 7.595 pos transaksi serta integritas SQLite selesai.
- [x] Notebook EDA dan pemodelan berisi output aktual, model dapat dipanggil dari Dashboard Pusat.
- [x] Arsip lengkap, panduan PowerShell, matriks per keputusan dan bukti browser tersedia.
- [ ] Uji instalasi dari awal pada Windows milik tim dan review visual seluruh menu bersama PM.
- [ ] Konfirmasi data sumber yang ditahan dan kumpulkan histori riil untuk evaluasi eksternal.

**Checkpoint aktif, 12 Desember 2026.** Paket proyek lengkap HKBP_PG003_FINAL. Source tampilan berasal dari HKBP bimbingan terakhir(3).zip, SHA-256 5091f1f856a263f5b809186468103d97af5db20acd03c622d1f9c631684a257c. Domain dan hasil audit pada arsip perubahan AI dipakai sebagai referensi. Workspace ini memakai MongoDB hkbp_pg003_final_dev, API 8083 dan Vite 5174. Belum ada pekerjaan pada database laptop tim. Daftar file dibanding baseline ada di docs/qa/perubahan.csv, daftar isi paket beserta hash di docs/qa/manifest_berkas.csv. Matriks keputusan dan bukti terperinci ada di docs/ACCEPTANCE_PG003.md dan docs/qa/HASIL.md.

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


## CHECKPOINT AKTIF S6-STABILISASI | 11 Desember 2026

- PM telah konfirmasi replace S4. Baseline 500 file exact HKBP(1).zip + S1B-2A/2B-1/2B-2/3A/FINAL/S2-S3/S4; CRC dan byte pembanding S4 cocok. Gate live terakhir terbukti S1B-2B-2; Windows 3A/FINAL/UI/S4 masih DEFERRED. PM meminta paket besar, semua file terdampak lengkap dan acceptance manual gabungan; prioritas stabilisasi sistem sebelum data final/ML. Tidak menganggap replace = PASS.
- Kebijakan PG-003 final: pemasukan biasa 45% lokal/55% Pusat (termasuk hari besar dan Hamauliateon); fasilitas 100% lokal; expense tanpa pembagian. Nominal bruto ekstraksi warta dipertahankan, alokasi model bukan klaim split historis asli. Proyeksi Balige 1955 kandidat (1823 ordinary,132 kandidat sewa aset) telah dibuat terpisah; konflik, tanggal, duplikasi, saldo awal dan kelengkapan bukan persoalan persentase saja. Data sintetis Simaremare, pengeluaran dan periode pelengkap menjalani kontrak operasional yang sama, provenance tetap jelas. Dosen mengizinkan dummy menurut PM, tidak ada konfirmasi independen. Jangan mengklaim pengamatan historis palsu. Metodologi cukup profesional, tanpa riwayat percakapan. Original opening demo Rp300.000 masing-masing tidak diubah.
- S4-DEMO-V1 tetap sama, kini dua pasang CSV/XLSX di data/synthetic: Simaremare H-520 205 minggu/410 laporan/2050 leaf, Balige H-1657 48 minggu 2026/96 laporan/480 leaf, fasilitas OFF, checked zero dipertahankan, no approval/target/plan/close. Tidak mencakup Balige asli 2023-2025. Go DemoCSV dari BuildDemo, CLI export-demo-csv reproducible offline, verifier menolak perubahan CSV sebelum commit dan pada readback/identical v2. Workbook per tahun snapshot numeric, semua 2530 rows/20 cols cocok, Python verifier sebelum opt-in import dan acceptance. Tidak ada import aktual/DB schema/nominal/formula domain/config/lockfile/Git mutation. Simpan data warta privat; CSV gabungan final belum ada.
- Stabilisasi: login provisional token dicabut best-effort bila profil gagal/berubah, validasi identity lebih ketat, sesi tidak tersimpan. Login notice tidak mengklaim kondisi histori hardcoded. Test-HKBP-FinalSystem gabungkan parity workbook, ETL fixture, npm ci/Node/Vitest/build, Go full/live fixture, builds dan runtime+Vite preview same-origin proxy smoke serta smoke 3 akun; hanya proses milik script dihentikan. QA browser manual tetap perlu. README root dan 8 panduan modul diringkas; arsip lama byte-per-byte di docs/continuity/PANDUAN_ARSIP_S4.md. README_awal dan dokumen riwayat lain tetap; tidak delete file. Lihat docs/QA_FINAL_SYSTEM.md dan docs/DATASET_DEMO_PG003.md.
- Bukti lokal: 66 file Go exact stdlib-only, 109 main + 44 subtests PASS no skip (master asli), race/vet PASS; 30 Node tests PASS; static graph 35 source + 3 assets tanpa syntax/missing local imports; 9 Python DW tests PASS; dua workbook 5 sheets render/inspect dan semua sel diverifikasi, tamper ditolak, offline regenerate CSV byte-identik dan refusal overwrite. Full Go terhalang 1.25.6 (lokal1.23.2), npm ci offline ENOTCACHED zod-validation-error4.0.2. Live Mongo, PowerShell, build Vite/Vitest/browser dan proxy smoke Windows belum dijalankan. Jangan menganggap coverage subset sebagai seluruh sistem. Bukti manifest/test results.
- [x] S4 replace dilaporkan PM; [x] data demo CSV/XLSX parity; [x] source stabilisasi dan acceptance gabungan; [ ] PM apply patch S6-STABILISASI; [ ] jalankan Test-HKBP-FinalSystem.ps1 dan kirim hasil; [ ] browser QA/bugfix; [ ] finalisasi CSV dua Huria dan rekonsiliasi sumber/opening/import berprovenance; [ ] ETL aktual, DW, EDA dan notebook final; [ ] ML minimal 3 algoritma, validasi waktu/tuning/evaluasi/model card/integrasi (growth bukan trained ML); [ ] QA/deployment akademik; [ ] S7 handoff kontribusi nyata. Deadline 13 Desember 2026 23:59 WIB; tidak menjanjikan kelulusan tanpa bukti.

Bagian aktif ini menggantikan keputusan lama yang bertentangan; seluruh riwayat di bawah tetap dipertahankan.

---


## CHECKPOINT AKTIF S4 | 11 Desember 2026

- PM konfirmasi replace S2-S3; baseline 481 file dari HKBP(1).zip + S1B-2A/2B-1/2B-2/3A/FINAL/S2-S3, semua CRC dan hash patch cocok. S1B-3A/S1B-FINAL/S2-S3 Windows acceptance masih DEFERRED (bukan PASS). Instruksi PM: ZIP besar koheren, file lengkap terdampak saja, manual acceptance gabungan akhir, jangan banyak subpaket.
- S4 source audit actual: workbook Ringkas dibandingkan detail 1955 row/130 kandidat Minggu, 1369 exact ordinary, 307 100% lokal, 237 transitori, 39 khusus, 3 selisih, 3 minggu multi-report, 14 date mismatch. 0 minggu seluruh detail exact ordinary; semua HOLD sampai completeness, alokasi khusus, duplikasi dan tanggal diklarifikasi. 1489 monthly/791 expense/28 bulan, tanpa atribusi mingguan palsu. Kandidat saldo awal Balige Jan2023 berbeda dari Rp300.000 demo; immutable opening tidak diubah. National 3869 rows/47 months/545529 cells, definisi nominal belum terkonfirmasi, tidak masuk fact/train. Data asli tidak disertakan; tidak ada verifikasi ulang 149 Word.
- S4 code: `etl/prepare_final_sources.py` pinned workbooks + staging private; `cmd/data-final` dan `internal/datafinal` offline read-only snapshot/opt-in synthetic demo, exact pristine initial H-520 205 weeks 2023-Nov2026 & H-1657 48 weeks 2026-Nov2026, 506 reports/2530 leaf rows, 300000 opening each retained, deterministic hand-designed, no approval/target/plan/close fabricated. Audit version2 proof, per-owner CAS/readback, partial resume only identical v2, no overwrite of edited owner; no actual database changes by AI. History event + global UI demo banner. Stop all writers, port8082 lock only normal runtime. Backup `mongodump` before script's explicit demo import; no restore test claimed. Default script read-only. `S4 DATA PIPELINE OK` target not yet PM-run.
- Final SQLite `warehouse_keuangan.db` via validated snapshot/atomic refresh, four dims, six facts, 2 held staging tables + metadata; monthly aggregation preaggregates leaf grain; accepted/pending/missing/zero separate, parent/facility/provenance/target/approval, cash/budget/reconcile, private snapshot and hashes. DA/DS views same DW; real-source candidates not merged into facts. EDA actual source counts + synthetic fixture, 10 findings. Runtime Go/Mongo unchanged, old analytics/ML warehouse not final. No Mongo schema/index/new collection, no user data/config changes, no real-source publication or opening correction, no model training or Git actions.
- Local evidence: 45 exact Go files stdlib-only, 66 main/19 subtests PASS; race cov datafinal86.0%, domain85.8%, repo80.1%; vet exit0. 9 Python DW tests and 14 Node final tests PASS; actual workbook audit & independent Go fixture+actual master+staging SQLite (506 demo reports,2530 leaf rows,1955+1489 staging,3869 master,integrity ok,FK0). Full module Go1.25.6 blocked in local 1.23.2; actual adapter/CLI live, PowerShell, mongodump/restore, actual import, browser and build Vite not run. New isolated Mongo `TestFinalS4MongoIntegration` prepared. FinalSystem acceptance now includes CLI build and Python tests. Details `docs/S4_DATA_PIPELINE.md`, `warehouse/ERD_KEUANGAN_FINAL.md`, manifest/evidence.
- [x] PM replace S2-S3; [x] audit workbook; [x] S4 implementation/test subset; [ ] PM replace S4; [ ] acceptance Windows full backend/CLI/frontend/ETL; [ ] optional demo import after backup; [ ] real-source review and opening reconciliation; [ ] browser QA; [ ] academic ML three algorithms / decision; [ ] deployment & S7 actual team handoff. Next S5+S6 combined as feasible; true history, real ML and public deployment remain blockers. Deadline 13 Desember 2026 23:59 WIB. Keep all previous bytes, no private data/env/DB/backup/dependencies in ZIP or Git. Rollback source only, not DB restore.

---

## CHECKPOINT AKTIF S2-S3 | 11 Desember 2026

- PM telah mengonfirmasi replace S1B-FINAL; baseline exact 461 file. S1B-3A dan S1B-FINAL acceptance Windows masih DEFERRED atas instruksi PM (bukan PASS); S1B-2B-2 merupakan gate live terakhir yang diterima. Lanjut paket besar tanpa pengujian manual per subfitur.
- S2+S3: implementasi source workspace final terpadu 8 menu Huria dan 7 menu Pusat. Login dan forced password change, session memory-only, role route terpisah, proxy same-origin port 8082, no legacy fallback. Form kategori/fasilitas/pencatatan/anggaran/penutupan dan histori Huria; review/approve/reopen, target, org/enroll/reset/disable Pusat. Filter dan ekspor version/snapshot-aware, 12 grafik, missing != 0, central-only, real dataset, narasi deskriptif. Detail kontrak: `docs/FRONTEND_FINAL_S2_S3.md`.
- Keputusan: tidak menghapus source legacy, tetapi tidak berada di jalur aktif; tidak menambah dependency atau ubah lockfile. Browser refresh login ulang; batas defensif visual 20 kategori/120 periode/65 node. Target UI sudah terintegrasi; rekomendasi deterministik bukan ML. Tidak ada perubahan backend, schema, saldo awal, database, data, ETL, warehouse, model atau Git. Backup sebelum mutasi org/password, jangan downgrade backend setelah promosi kontrak.
- Bukti lokal: 28/28 Node tests (14 final + 14 regresi), import graph 35 JS/JSX/config + 3 aset tanpa parse/import/named-export/legacy error, Go fixture export PASS. 56 pemeriksaan render statis (30 halaman-kondisi, 24 mode grafik, 2 layout), 0 exception. Fixture response handler dengan fake repo, account shape manual sesuai DTO. Bukan React/browser test. npm ci offline ENOTCACHED, online timeout; Vitest React/Vite build/live/browser belum lulus atau dijalankan. Seluruh acceptance manual ditunda ke akhir. `scripts/Test-HKBP-FinalSystem.ps1` menggabungkan otomatisasi backend dan frontend; browser QA tetap wajib.
- [x] Kode S2+S3 siap paket; [ ] PM replace; [ ] acceptance backend gabungan; [ ] build Vite dan Vitest; [ ] QA browser role/flow/responsif; [ ] rekonsiliasi data S4; [ ] ML akademik dan deployment; [ ] handoff S7. Jangan klaim semua sistem selesai.
- Next: setelah PM replace, S4 data import/ETL/DW/EDA/provenance dan rekonsiliasi. Opening Rp300.000 masing-masing masih nilai demo, tidak diverifikasi historis. Jangan reinitialize/drop/edit opening manual. S5/S6 integrasi ML (syarat akademik belum terpenuhi), final QA/deploy, S7 kontribusi nyata/peer review. Deadline 13 Desember 2026 23:59 WIB. Tetap patch-only lengkap, manifest/checksum, dokumentasi continuity dan bukti pengujian jujur. Gunakan ZIP baru sebagai baseline setelah konfirmasi replace.

---

# CHECKPOINT AKTIF — S1B-FINAL (11 Desember 2026 WIB)

## Keputusan PM / gate
- S1B-2B-2 ACCEPTED: full test/build, live API 0,94s, Huria 1,24s (read-models 0,06s, history-exports 0,24s), smoke aktual SMOKE HURIA EXPORTS OK. S1B-3A sudah di-replace menurut PM, acceptance Windows belum tersedia. Jangan menandai PASS tanpa bukti.
- PM meminta percepatan: satu paket besar yang koheren, jangan terlalu banyak subpaket, semua file lengkap berubah/baru saja, acceptance manual digabung di akhir. Instruksi baru menggantikan gate manual setiap subpaket; tes lokal tetap dijalankan. S1B-3B/3C/3D digabung menjadi S1B-FINAL. Setelah apply dilaporkan, boleh lanjut UI tanpa menunggu acceptance Windows; semua bukti wajib dikumpulkan sebelum rilis. Tidak menjanjikan selesai malam ini atau bebas error tanpa tes.
- Baseline 446 file, exact HKBP(1).zip + S1B-2A + S1B-2B-1 + S1B-2B-2 + S1B-3A, CRC/byte check cocok. DB dev tetap terpisah, 2 opening Rp300.000 demo, tidak ada import histori atau seed ulang. Go full module 1.25.6 dibutuhkan; lingkungan AI 1.23.2.

## Implementasi
- API Pusat central-only: dataset accepted default, pending/reported terpisah, dashboard, scoped district/ressort/Huria, kelompok standar vs detail satu Huria, metadata comparability, missing != zero, snapshot token dan export CSV/XLSX. Reuse nominal tersimpan dan persetujuan aktif, tanpa gross/local/expense/facility/cash. 50 owners/10 tahun/60k cells defensif, belum benchmark.
- Target list/read/set: accepted basis Des-Nov, rekomendasi B^2/A hanya dua siklus lengkap, manual reason, CAS, audit, immutable basis. Bukan ML terlatih. Tidak mengubah laporan/saldo Huria.
- Onboarding node existing/new, akun demo unik, opening operator, kategori awal, fasilitas OFF, start Minggu onboarding, one-time temporary password, mandatory password change, disable/enable/reset, authVersion session revocation. Single instance local, intent durable metadata orgPending, stage/readback/publish/audit/replay, fail closed. Collection riwayat_organisasi dibuat oleh valid mutation; field authVersion/mustChangePassword/lastOrgRequest/passwordChangedAt dan sessions.authVersion kompatibel absent=0. Kontrak metadata PG-003-RUNTIME-ORG-1 dipromosikan sebelum valid org/password write; runtime lama tidak boleh digunakan sesudah promosi. Backup DB+source, jangan manual edit kontrak atau hapus intent. Source rollback aman sebelum promosi; sesudahnya butuh runtime compatible atau recovery backup terverifikasi. Tidak ada mutasi DB dev oleh AI.
- Detail request/response, keterbatasan, prosedur dan kontrak frontend ada di docs/API_FINAL_S1B_FINAL.md. File ADD/UPDATE/hash tercatat di docs/continuity/S1B-FINAL-MANIFEST.csv. Tidak ada delete. UI/ETL/data/model/Git tidak disentuh.

## Bukti dan checklist
- [x] S0, S1A, S1B-1, S1B-2A, S1B-2B-1, S1B-2B-2 accepted.
- [x] S1B-3A replace dilaporkan PM; [ ] acceptance 3A deferred.
- [x] S1B-3B/C/D code scope S1B-FINAL, 58 file Go exact subset stdlib-only, 103 tes utama + 40 subtes PASS, race/vet PASS. Coverage domain 85,8%; HTTP 81,5%; repo 80,1%; seed 92,9% pada subset. Full module blocked Go 1.25.6; live Mongo adapter/Windows PowerShell belum dijalankan. Bukti docs/continuity/S1B-FINAL-TEST_RESULTS.txt.
- [ ] PM apply ZIP S1B-FINAL (installer dry-run dan backup), konfirmasi. Windows acceptance boleh ditunda; jangan klaim pass.
- [ ] Acceptance gabungan scripts/Test-HKBP-FinalBackend.ps1 (full go test verbose explicit URI/master, semua live fixture namespace unik, build final/legacy, start port8082, smoke 3 akun aktual, logout). Subtes pusat-reporting, pusat-analytics-target, org-lifecycle. Dev smoke read-only finance/org; hanya sesi. Jangan deploy jika belum lulus.
- [ ] S2+S3 frontend terpadu, role code terpisah, final API dan forced password change, 8 menu Huria/7 Pusat, dashboard/charts/filters/export/status/target/onboarding, no legacy fallback. Target UI digabung S3 bila feasible.
- [ ] S4 data lineage, saldo opening reconciliation, Mongo/ETL/warehouse/EDA, real/demo transparan, quality gates; S5 keputusan eksperimen ML (growth rule bukan ML); S6 QA integrated, security, deployment dan akademik; S7 paket kontribusi nyata per anggota. Deadline 13 Desember 2026 23:59 WIB. Jangan fabricate commits/tests/data.

Bagian aktif ini supersedes jadwal lama bila konflik. Seluruh riwayat di bawah dipertahankan.

---

# Checkpoint aktif S1B-3A - 11 Desember 2026 WIB

## 1. Gate PM dan baseline

- S1B-2B-2 ACCEPTED. PM mengirim full `go test -count=1 ./...` semua OK/no test files, build `./cmd/serve-final` dan `./cmd` tanpa error, `TestFinalAPIMongoIntegration` PASS 0.94s, `TestFinalHuriaMongoIntegration` PASS 1.24s (`read-models` 0.06s, `history-exports` 0.24s), package 2.215s. Server final READY. Log lampiran `Teks yang ditempel (1)(2).txt` 175 baris: TCP 8082 True, health status ok final DB schema huria-revisi-pg003-1 version PG-003 stage S1B-2B-2, tiga login/scope; RBAC, snapshot histori, empat basis/jenis ekspor untuk kedua owner; CSV/XLSX row/value/null/version cocok, 4 worksheet, tanpa formula Data Tabel, stale version ditolak, clear selection hanya header, finance/saldo tetap, logout tiga akun; `SMOKE HURIA EXPORTS OK` (baris 174). Bukti log PM, bukan akses langsung laptop/Git/DB oleh assistant. Browser, deployment, backup/installer aktual PM belum dibuktikan.
- Baseline direkonstruksi dari HKBP(1).zip SHA256 `64d045b1c0eb35f4ed51ebe5a29b40a3cb6f6a6fda4e2361d29308b2ba2ef56b`, 411 file normalisasi outer + 3 nested. Overlay S1B-2A `117f73573a2929618943f328af04a86dff933e64b56ed7a21eac4632d6449323`, S1B-2B-1 `c6f011179a0c2778d34a499352bf44d92ec0dcc601967ecdf1169a7abdf08de0`, S1B-2B-2 `b3a1b9c1558fbbae14e7c24789c4638b6dece26d7139251c6a69a3746331d147`. CRC seluruh arsip pass, hasil 439 file. File .env aktual, README_awal.md dan master lokal dipertahankan byte-per-byte; tidak masuk payload. Database final READY dengan opening Rp300.000 masing-masing H-1657 dan H-520 (demo, belum rekonsiliasi historis); jangan reinit/drop/ubah opening manual/ubah env legacy.

## 2. Roadmap aktif dan pembagian

| Tahap | Status |
|---|---|
| S0 | PG-003 accepted |
| S1A | Domain, repository, initializer, DB READY accepted |
| S1B-1 | Runtime/auth/directory accepted |
| S1B-2A | API operasional Huria accepted |
| S1B-2B-1 | Dashboard/dataset accepted |
| S1B-2B-2 | Histori/ekspor accepted, SMOKE HURIA EXPORTS OK |
| S1B-3A | API Kelola Pelaporan Pusat: code scope selesai, menunggu tes Windows |
| S1B-3B | Berikutnya: API Dashboard, Data Tabel, Visualisasi, ekspor central-only |
| S1B-3C | API target tahunan; rekomendasi growth, bukan trained ML |
| S1B-3D | Kelola Wilayah & Huria, onboarding akun terkontrol |
| S2 | 8 menu Huria dan kompatibilitas/cutover terkontrol |
| S3 | 7 menu Pusat dan notifikasi status in-app |
| S4 | Histori Balige asli, data pelengkap transparan, saldo awal, DQ/ETL/warehouse/EDA |
| S5 | UI target dan monitoring, growth deterministic; kewajiban akademik ML perlu konfirmasi dosen |
| S6 | QA E2E, deploy, dokumen akademik, code freeze (deadline 13 Desember 2026 23:59 WIB) |
| S7 | ZIP per role, review/test/kontribusi nyata dan Git PR; jangan fabrikasi kontribusi |

Pembagian S1B-3 menjadi 3A/3B/3C/3D merupakan keputusan implementasi sesuai otorisasi PM untuk memecah paket besar. Jika subpaket berikut terlalu besar, pecah lagi dan tunggu konfirmasi PM pada setiap gate. Scope PG-003 tidak diubah. Jangan menggabungkan dengan S1B-3B sebelum 3A diterima.

## 3. Kontrak dan keputusan teknis S1B-3A

- Tambah lima endpoint role PUSAT_HKBP only, prefix `/api/keuangan/pusat/reporting`. GET root `?month=YYYY-MM&limit=50&afterHuriaId=...` daftar managed Huria per bulan (limit 1-50 default50, cursor ID eksklusif urut leksikografis, totalManaged jumlah directory, nextAfterHuriaId hanya jika lanjut). Tiap row hierarki ID/nama distrik, ressort, Huria dan summary bulan; no cross-Huria atomic snapshot atau total moneter lintas halaman. GET `/months?huriaId=...&year=2023` status bulanan sampai bulan sekarang, satu aggregate/version, no future periods. GET `/review?huriaId=...&month=2023-01` detail CentralMonthReview, weekly status/central/eligible rows, CanReopen dan latest decision (actor/time/reopen reason untuk Pusat). Historical months show current published decisions, bukan rekonstruksi as-of atau seluruh histori revisi keputusan. Internal immutable audit/snapshot retained. Full audit UI belum dibuat.
- Directory managed divalidasi tiap request, bukan hardcode dua ID atau membaca semua master keuangan. Unmanaged/unknown 404 sebelum membaca aggregate, invalid chain/financial read 503 generic. Role auth existing, unauth401/Huria403; old /api/keuangan/pusat tetap404. Pusat tetap403 pada finance/commands/export privat Huria. Query strict, malformed/unknown/duplicate/empty rejected; year/month canonical, future rejected, ID format existing, body max16KiB strict exact four fields, duplicate case-insensitive/unknown/null/trailing rejected.
- Pusat response menggunakan CentralMonthReview positive allow-list, ringkasan sendiri dan decision DTO; tidak serialisasi Finance, gross/local/cash/opening/expense/budget/facility master/rows, raw audit, target/basis/refs/ReportDigest, credentials. ReviewToken only ready Pusat for stale-review guard, bukan autentikasi. Review menggunakan stored central share, tidak mengalikan 55% ulang. Facility rows tidak diproyeksikan bahkan jika aktif. Unreported total null vs explicit zero numeric. Approval only month ended + all expected weekly income, tidak perlu expense/close. CalendarComplete membedakan partial onboarding vs 12 full months. `reportedCentral` vs `acceptedCentral` berbeda: only active accepted recognized, not bank transfer proof. UI Pusat/S3 dan notifikasi tampilan Huria masih belum dibuat; status `/huria/acceptance` dan safe history existing mencerminkan committed decisions.
- POST `/approve` body `{huriaId,month,version,reviewToken}`; POST `/reopen` body `{huriaId,month,version,reason}` (trim nonempty <=500 bytes). Server actor dari sesi, timestamp WIB period/UTC audit, no caller amount/actor. Review token canonical 64 lowercase hex. Reuse `Finance.ReviewCentralMonth`, `ApproveCentralMonth`, `ReopenCentralMonth`, `ValidateFinalFinance`, `FinalStore.Commit`. Clone aggregate, domain check, version+1, audit action central-approve/central-reopen, Before month, reason reopen. Exact accepted retry returns `changed:false` no commit/version bump; concurrent CAS loser409, reread and exact retry allowed. Other stale/incomplete/unapproved reopen409. Unconfirmed persistence503 generic, reload before retry. Accepted income locked, expense independent, reopening clears active recognition, corrected reapproval replaces amount and pins new immutable revisions; old approval retained. No new schema/index/config/formula/import/frontend/ETL/ML/Git change.
- Health stage S1B-3A scope `identity-directory-huria-commands-reads-history-export-pusat-reporting`, port8082, legacy unchanged. Prior four smoke scripts accept new stage. New `Test-HKBP-PusatReporting.ps1` actual three accounts, checks role, managed list, unknown scope, history/month detail, central reconciliation against owner fixture/state, null and status-only Huria synchronization, snapshot/balance unchanged, logout. Only invalid mutations sent (cannot commit). No valid approve/reopen on actual dev DB. Real write tests isolated unique test DB: existing TestFinalHuriaMongoIntegration uses real HTTP approve instead of domain fixture; new `pusat-reporting` subtest reopens/corrects/reapproves, verifies 5.5m -> revoked -> 6.6m, old version 5.5m, other owner unchanged. Keep read-models/history-exports subtests.

## 4. Perbandingan dan pengujian

| Sebelum | Sesudah S1B-3A |
|---|---|
| Pusat hanya login dan direktori | Daftar bulanan, histori tahun dan review eligible central-only |
| Approval hanya domain/repository fixture | API approve dengan token dan version, CAS/audit |
| Reopen belum tersedia melalui API | Reopen wajib reason/current version |
| Penerimaan hanya internal domain | Reported dan accepted nominal terpisah di response per Huria |
| Legacy Pusat menampilkan privat | Final route allow-list; no legacy fallback |
| Huria status endpoint tersedia | Sinkron dengan persetujuan nyata yang committed |
| Target/UI/analitik Pusat | Tetap pending paket berikut |

Actual isolated exact-source Go 1.23.2: 92 main/40 subtests PASS (45 domain, 28 HTTP, 11 repo core, 8 seeder incl local master), +5 HTTP tests. Race detector PASS, coverage domain85.6%, HTTP87.6%, repo80.1%, seeder92.9%, vet exit0. New tests scope/query/paging, zero and current month, mixed allocation facility exclusion, lifecycle, stale/retry/lock/correction/reaccept, bad JSON, store conflict/error, concurrent approval. Full module `GOTOOLCHAIN=local go test ./...` blocked: go.mod requires >=1.25.6 running1.23.2. Mongo driver compile/full module/live updated tests/PowerShell/Windows/browser/performance/public deployment not run by assistant. 50 rows/page and 16KiB body defensive limits, not benchmark. Mongo queries sequential per page, future large managed scopes require performance evaluation. No actual DB changes by assistant.

## 5. Gate instalasi dan handover

- Stop server final; extract ZIP outside project; `python <patch>/scripts/apply_hkbp_s1b_3a.py --project-root <root>` dry-run; `--apply` backup; `--rollback <backup>` restores only source, no DB rollback. Manifest names all changed files, no unchanged or secrets. Test evidence `docs/continuity/S1B-3A-TEST_RESULTS.txt`.
- Windows path `D:\Semester 5\WEEK 6\Proyek\HKBP\app\backend`: `go test -count=1 ./...`; `go build -o "$env:TEMP\hkbp-s1b-3a.exe" ./cmd/serve-final`; `go build -o "$env:TEMP\hkbp-legacy-s1b-3a.exe" ./cmd`. Live test set HKBP_FINAL_TEST_MONGO_URI=mongodb://127.0.0.1:27017 and HKBP_FINAL_TEST_MASTER absolute data/local/hierarchy.json; `go test -count=1 -v -timeout=5m ./internal/handler/keuangan -run '^TestFinal(APIMongoIntegration|HuriaMongoIntegration)$'` expect both PASS incl read-models/history-exports/pusat-reporting, remove env in finally. No production namespace writes. Terminal1 backend `go run ./cmd/serve-final` stay running; terminal2 TCP8082 & health; root `Set-ExecutionPolicy -Scope Process -ExecutionPolicy Bypass -Force` only if needed then `.\scripts\Test-HKBP-PusatReporting.ps1`, expect `SMOKE PUSAT REPORTING OK`. No secrets/tokens output. Do not reinitialize/alter env or frontend. Keep legacy DB intact.
- New chat: read active checkpoint pengembangan.md, perbaikan.md, docs/continuity/HKBP_MASTER_CONTEXT.md then docs/API_FINAL_S1B_3A.md, manifest and test results; archives retain prior bytes and earlier superseded decisions must not override active PG-003. Confirm user applied 3A and supplied live/smoke logs. Next 3B central-only dashboard/dataset/exports with accepted default, pending distinct, coverage/null, canonical category availability across Huria, no facility/gross/local/expense/cash/budget. If larger split again. Patch A-E remains: only complete changed/new files in original relative paths, ADD/UPDATE/DELETE inventory, before/after, install/test/build/rollback/Git safety, actual evidence + honest limits, preserve six continuity docs + pengembangan/perbaikan. S7 role handoff plans retained; proposed owner is assignment, not proof of individual implementation. Deadline and prior decisions retained.

Installer QA: dry-run, exact 28-file apply, idempotence, rollback conflict, exact rollback, baseline conflict, missing prior documentation and tampered payload: 8/8 PASS on reconstructed Linux baseline copy. No Windows installer result asserted.

## 6. Inventaris file patch

28 path (7 ADD, 21 UPDATE, 0 DELETE); post-apply 446 file. Semua path relatif asli.

| Tindakan | Path |
|---|---|
| ADD | `app/backend/internal/handler/keuangan/final_pusat_reporting.go` |
| ADD | `app/backend/internal/handler/keuangan/final_pusat_reporting_test.go` |
| ADD | `docs/API_FINAL_S1B_3A.md` |
| ADD | `docs/continuity/S1B-3A-MANIFEST.csv` |
| ADD | `docs/continuity/S1B-3A-TEST_RESULTS.txt` |
| ADD | `scripts/Test-HKBP-PusatReporting.ps1` |
| ADD | `scripts/apply_hkbp_s1b_3a.py` |
| UPDATE | `README.md` |
| UPDATE | `app/backend/cmd/serve-final/main.go` |
| UPDATE | `app/backend/internal/handler/keuangan/final_api.go` |
| UPDATE | `app/backend/internal/handler/keuangan/final_api_mongo.go` |
| UPDATE | `app/backend/internal/handler/keuangan/final_api_test.go` |
| UPDATE | `app/backend/internal/handler/keuangan/final_huria_mongo_test.go` |
| UPDATE | `docs/API_KEUANGAN_HURIA.md` |
| UPDATE | `docs/ARSITEKTUR_KEUANGAN_HURIA.md` |
| UPDATE | `docs/DATA_DICTIONARY_KEUANGAN.md` |
| UPDATE | `docs/continuity/AUDIT_EVIDENCE.md` |
| UPDATE | `docs/continuity/CHANGELOG.md` |
| UPDATE | `docs/continuity/DECISION_LOG.md` |
| UPDATE | `docs/continuity/HKBP_MASTER_CONTEXT.md` |
| UPDATE | `docs/continuity/PROGRESS_TRACKER.md` |
| UPDATE | `docs/continuity/ROADMAP.md` |
| UPDATE | `pengembangan.md` |
| UPDATE | `perbaikan.md` |
| UPDATE | `scripts/Test-HKBP-FinalAPI.ps1` |
| UPDATE | `scripts/Test-HKBP-HuriaAPI.ps1` |
| UPDATE | `scripts/Test-HKBP-HuriaExports.ps1` |
| UPDATE | `scripts/Test-HKBP-HuriaReads.ps1` |

---

# Checkpoint aktif S1B-2B-2 — histori revisi dan ekspor Huria PG-003

Tanggal 11 Desember 2026 WIB. Bagian aktif ini supersede status progres lama, bukan aturan bisnis PG-003. S1B-2B-1 ACCEPTED. S1B-2B-2 code scope dan tes terisolasi selesai; menunggu penerapan, full Go Windows, Mongo integration dan smoke aktual. S1B-3 belum dimulai.

## 1. Baseline, bukti PM dan keputusan

- PM mengirim `TcpTestSucceeded: True`, health `database:hkbp_keuangan_final_dev`, schema `huria-revisi-pg003-1`, scope `identity-directory-huria-commands-reads`, stage S1B-2B-1, status ok, version PG-003. `Test-HKBP-HuriaReads.ps1`: login ketiga akun, RBAC, dashboard 5 KPI dan owner kedua Huria, saldo dashboard/state cocok, gross/local/central pemasukan dan gross pengeluaran, dataset version/owner, missing tetap null tanpa observasi nol fiktif, grain kategori-minggu, no internal approvals/targets/audit/reportRefs/passwordHash/reviewToken, clear selection != all, kedua snapshot dan saldo tetap sama, logout/revoke 3 akun; `SMOKE HURIA READS OK: dashboard, dataset, ownership, rekonsiliasi, null dan read-only.` Full `go test -count=1 ./...` semua ok/no tests; build final dan legacy tanpa error; `TestFinalAPIMongoIntegration` PASS 0.78s; `TestFinalHuriaMongoIntegration` PASS 1.14s, subtest read-models PASS 0.10s; package 1.957s; final server READY. Ini bukti PM, bukan eksekusi assistant pada laptop. S1B-2B-1 gate complete. Aktual dev masih tanpa laporan pada smoke, fixture integration membuktikan nonempty read. Tidak ada bukti browser/deployment, backup/installer PM tidak dilog.
- Reopen HKBP(1).zip 5,882,743 bytes SHA256 `64d045b1c0eb35f4ed51ebe5a29b40a3cb6f6a6fda4e2361d29308b2ba2ef56b`, outer+3 nested CRC PASS normalisasi 411 file. Overlay eksak S1B-2A SHA256 `117f73573a2929618943f328af04a86dff933e64b56ed7a21eac4632d6449323` (347523 bytes), S1B-2B-1 SHA256 `c6f011179a0c2778d34a499352bf44d92ec0dcc601967ecdf1169a7abdf08de0` (403992 bytes); CRC pass; 428 file cocok byte-per-byte dengan previous worktree. Local .env.keuangan.final, data/local, README_awal.md retained, no secrets/private data in payload. Tidak ada akses langsung ke laptop/Git, gunakan manifest checksum.
- Final DB READY sejak S1A; saldo awal Rp300.000 masing-masing H-1657/H-520 pilihan demo PM, bukan saldo historis terverifikasi. Rekonsiliasi S4 sebelum import/cutover, jangan reinit/drop/reset/edit opening. Legacy DB/env tetap utuh. Pekerjaan S1B-2B-2 tidak perlu split lagi karena 1 scope coherent, tes lulus, file lengkap. Keputusan teknis: page 1–100 event, default50, akses UI histori terbaru 1000 revisi (data lama tidak dihapus), expected-version optional header, CSV rectangular group-period, XLSX empat sheet dan large integer text exact. Batas defensif bukan benchmark/retention policy.

## 2. Roadmap aktif

| Tahap | Status |
|---|---|
| S0 | Rancangan PG-003 accepted |
| S1A | ACCEPTED domain, repository, initializer dan DB READY |
| S1B-1 | ACCEPTED runtime/auth/directory, smoke 3 akun |
| S1B-2A | ACCEPTED API operasional Huria, SMOKE HURIA OK |
| S1B-2B-1 | ACCEPTED dashboard/dataset, SMOKE HURIA READS OK |
| S1B-2B-2 | Code scope selesai + ZIP, menunggu Windows acceptance |
| S1B-3 | Berikutnya: API Pusat central-only, persetujuan/reopen, target, kelola organisasi dan generate akun; split sesuai kompleksitas |
| S2 | 8 menu workspace Huria, kompatibilitas, cutover terkontrol |
| S3 | 7 menu Pusat |
| S4 | Data asli Balige + pelengkap transparan, provenance/DQ/ETL/warehouse/EDA/analitik |
| S5 | Target UI dan rekomendasi pertumbuhan, bukan trained ML; cek kewajiban DASI/ML dengan dosen |
| S6 | QA E2E, deploy, dokumen akademik/code freeze (deadline 13 Des 2026 23:59 WIB) |
| S7 | Handoff patch ZIP per role, review/test dan kontribusi nyata, Git PR |

## 3. Implementasi dan keputusan teknis

- Repository `final_history.go`: HistoryPage dan HistoryVersion dipanggil melalui FinalStore (existing `History`/`ReadVersion` untuk internal tidak diubah). Published head pinned sekali, optional expected version; follow immutable audit chain dengan validasi owner, versi, previous refs, context cancellation. Tidak mengambil logical version dari collection secara langsung (orphan staging dapat punya versi sama). Page default50 max100, cursor beforeVersion eksklusif, 1000 revisi terbaru, oldestVersion=max(1,head-1000), olderHistoryRetained flag, nextBeforeVersion nullable. Hanya bounded UI access, bukan hapus histori lama. Version1 tanpa event. Historical aggregate read from exact refs, not date/as-of and not restore; no writes. Fail closed pada corrupt chain/foreign owner/out-of-range/version conflict. Batas ini chosen defensive, belum benchmark.
- GET `/api/keuangan/huria/history` optional limit,beforeVersion; GET `/api/keuangan/huria/history/version?version=...`. Owner dari sesi, HURIA only, strict query. Response safe allow-list: page id/current version/oldest/retention flag/cursor/events; event lokal action, timestamp, source, referensi dan reason lokal akun sendiri saja, tanpa raw actor email/before/heads/refs; sistem lokal tanpa reason/ref; approval/reopen hanya status transition, waktu, PUSAT_HKBP, bulan kanonik, tanpa reason/actor/internal snapshot; target/unknown internal menjadi generic PERUBAHAN_INTERNAL+version only. Snapshot returns id, current version, snapshotVersion, readOnly:true, local finance DTO, balance at stored version; no internal approvals/targets/audit/digest/basis, no writes/restores. Jangan gunakan historical snapshot untuk mutation UI.
- POST `/api/keuangan/huria/export/csv` dan `/export/xlsx` read-only. Reuse exact `decodeFinalDataset` dan `Finance.DatasetFinal` dari S1B-2B-1; date grain Minggu WIB, week/month/year, kind, basis, hierarchy disjoint IDs; omitted all relevant roots, [] none, null invalid, no fake missing=0. Nominal diambil dari dataset, bukan hitung ulang 45/55/100%. Batas 10 tahun, 300 ID, 32KiB body dan 60.000 points/cells tetap. CSV UTF8 BOM 20 columns, same group-period points as Data Tabel sheet, no redundant total/subtotal rows, missing blank/explicit zero numeric text, coverage repeated per period for context not sum across groups. CSV leading formula/control/whitespace/BOM/fullwidth risky texts prefix apostrophe; raw exact decimal integer, spreadsheet auto-conversion caveat (import as text or XLSX). XLSX OOXML four sheets Ringkasan/Periode/Data Tabel/Observasi; summary metadata+nullable total; period-level totals; same disjoint group-period rows; category-week raw stored observations with historical labels. Do not sum across grains/sheets. Inline string text not formula, no macros/external links; typed integer <=15 digits, larger exact integer stored as text to avoid Excel rounding; blank cells remain blank. Header bold black, width, freeze header/filter. No external Go dependency new; no files written by server. Empty selection CSV/Data Tabel/Observasi header-only, summary/coverage retained XLSX. Output safe generated attachment name, MIME, Content-Length, version/day response headers; optional X-HKBP-Expected-Version for all 4 endpoints; strict integer/duplicate header, stale 409. CORS exposes Content-Disposition/version/day, permits expected-version header. Client compare both version and day to previously loaded dataset, reload on mismatch. No role bypass, unauth401 Pusat403 invalid400 unavailable503, no legacy fallback.
- Health stage S1B-2B-2 scope identity-directory-huria-commands-reads-history-export, port8082 unchanged. Existing identity, commands, dashboard and dataset preserved; old smoke scripts recognize stage. New smoke Test-HKBP-HuriaExports.ps1 uses actual three accounts, read-only finance, login/logout session writes, temporary downloads in unique TEMP directory cleaned in finally. New live subtest `history-exports` within TestFinalHuriaMongoIntegration uses same unique test DB and fixture, verifies two pages, pinned historic snapshots incl approval projection, role/owner, CSV/XLSX all 4 bases/kinds, stale, none, unchanged states and all financial collection counts. Full live adapter/PowerShell still gate on Windows.
- No schema/collection/index, DB contents, initializer, credentials, business formula, frontend, analytics, ETL, ML, dataset, git or public deployment change by assistant. Backend remains localhost-only; browser, performance, public rate-limit/TLS and deploy acceptance pending. API Huria code scope complete after acceptance; Pusat endpoints not yet implemented. S4 provenance, saldo opening reconciliation and actual histori still pending. Do not claim all project done.

## 4. Inventaris dan perbandingan

ADD 11: `app/backend/internal/domain/keuangan/{final_export.go,final_export_test.go}`, `app/backend/internal/repository/keuangan/{final_history.go,final_history_test.go}`, `app/backend/internal/handler/keuangan/{final_huria_history_export.go,final_huria_history_export_test.go}`, `scripts/{Test-HKBP-HuriaExports.ps1,apply_hkbp_s1b_2b_2.py}`, `docs/API_FINAL_S1B_2B_2.md`, `docs/continuity/{S1B-2B-2-MANIFEST.csv,S1B-2B-2-TEST_RESULTS.txt}`. UPDATE 22: `app/backend/cmd/serve-final/main.go`, `app/backend/internal/repository/keuangan/final_store.go`, `app/backend/internal/handler/keuangan/{final_api.go,final_api_mongo.go,final_api_test.go,final_huria_test.go,final_huria_mongo_test.go}`, `scripts/{Test-HKBP-FinalAPI.ps1,Test-HKBP-HuriaAPI.ps1,Test-HKBP-HuriaReads.ps1}`, README.md, pengembangan.md, perbaikan.md, docs/API_KEUANGAN_HURIA.md, docs/ARSITEKTUR_KEUANGAN_HURIA.md, docs/DATA_DICTIONARY_KEUANGAN.md, six continuity markdown. DELETE 0. Total33 paths, post-apply expected439 files. Manifest complete paths, before/after checksums and proposed owner; no secrets/data. All unchanged files retained.

| Before | After |
|---|---|
| Repository internal History/ReadVersion only | Bounded published-chain owner-scoped history API + read-only version snapshot |
| Raw audit potentially private | Explicit event projection, target and unknown generic; central approval status only |
| Dataset JSON only | CSV and 4-sheet XLSX from exactly same query, same hierarchy and null/zero rules |
| Export version not pinned | Optional expected-version header, 409 stale, download version/day metadata |
| Legacy export semantics/unsafe spreadsheet typing not suitable | Separate final writer typed cells, safe text, exact large integer, no target legacy or formula |
| Health reads only | Stage S1B-2B-2 includes history/export, previous endpoints remain |
| Browser/DB acceptance | Integration fixture and actual smoke prepared, must run on Windows |

## 5. Bukti pengujian aktual dan limit

Actual Go1.23.2 isolated module 49 Go source files verified byte-identical to patched tree. `go test -count=1 -v ./...` 87 main +40 subtests PASS (45 domain,23 HTTP,11 repo core,8 initializer; +9 main/+4 sub from previous), including actual local master verification. Race+cover PASS: domain85.6%, HTTP88.9%, repository80.1%, initializer92.9%. `go vet ./...` exit0. New tests owner/cursor/snapshot/no writes, orphan/foreign/corrupt chain, cap/stale, central projection, all 4 kind/basis exports, missing/zero, parent dedup, formula text, exact >15 digit, empty selection, CORS and invalid input. Independent openpyxl two Go-generated fixture workbooks PASS (4 worksheets, types, blank, header/freeze/filter, no formulas); Python CSV read PASS. Synthetic precision fixture not actual financial record. Full module GOTOOLCHAIN=local blocked Go>=1.25.6, container 1.23.2; auto toolchain download DNS refused. No real Mongo adapter compile or live integration/PowerShell execution by assistant; previous PM tests are previous stage only. No browser, Excel desktop, benchmark or deploy claim. Installer 8 scenarios verified on final ZIP (see test results log). No guarantee entire app error-free before actual acceptance.

## 6. Gate dan handover

See docs/API_FINAL_S1B_2B_2.md for complete contracts, PowerShell commands, backup and rollback. PM stop old server, dryrun/apply, full Go no-cache and build final+legacy; run live tests in app/backend with HKBP_FINAL_TEST_MONGO_URI and MASTER, regex `^TestFinal(APIMongoIntegration|HuriaMongoIntegration)$`, PASS incl read-models and history-exports, cleanup env. Terminal1 `go run ./cmd/serve-final` leave running; Terminal2 TCP8082/health stage S1B-2B-2, root Process-only policy if needed and `.\scripts\Test-HKBP-HuriaExports.ps1`, expect SMOKE HURIA EXPORTS OK. No real reports created by smoke, session only and temp files cleanup. No reinitialize/drop/config/URL cutover. Stop on failures or checksum conflict. Rollback files only, no DB reset. Next after PM confirms S1B-2B-2: S1B-3 Pusat (split if needed), safe central-only read models plus approve/reopen/target decisions and managed org onboarding; use FinalStore, same CAS, no gross/local/facility/expense leakage, no legacy fallback. Then S2/S3 UI, S4 data, S5 target growth not trained ML, S6 QA/deploy, S7 role handoff.

For AI on new chat: read active pengembangan.md, perbaikan.md, docs/continuity/HKBP_MASTER_CONTEXT.md, archived PG-003 and latest API doc/manifest/evidence. Reopen exact HKBP(1).zip plus S1B-2A, S1B-2B-1 and S1B-2B-2 ZIP (or actual newer snapshot verified); do not use older baseline. Read PM acceptance logs and confirm gate. Preserve A-E rules: one complete changed/new-file-only ZIP per substage with original paths, explicit DELETE list, no fragments/secrets, manifest/checksums, actual tests and limits, PowerShell apply/test/build/run/rollback, before/after table, update all docs, wait PM confirmation; split large stage when necessary. S7 proposed member packages Michael PM, Novi DE, Octavia DA, Elisabeth ML, Krisna App Engineer; single owner shared files, actual review/test/contribution not fabricated commits or tests. Roles HURIA/PUSAT_HKBP; no district/ressort accounts. Deadline 13 Des 2026 23:59 WIB. No duplicate implementation, no background promise.

---

# Arsip sebelum checkpoint S1B-2B-2 (isi historis)

# Checkpoint aktif S1B-2B-1 — API Dashboard dan dataset Huria PG-003

Tanggal 11 Desember 2026 (WIB). Rancangan PG-003 tetap berlaku. Bagian aktif ini supersede status progres lama; histori di bawah dipertahankan byte-per-byte. S1B-2A ACCEPTED. S1B-2B-1 kode dan tes terisolasi selesai, menunggu pemasangan, full Go Windows, Mongo integration dan smoke aktual. S1B-2B-2 belum dimulai.

## 1. Baseline, bukti PM, keputusan

- PM menyatakan patch S1B-2A telah diterapkan: `go test -count=1 ./...` semua package ok/no tests, build `./cmd/serve-final` dan `./cmd` tanpa error, MongoDB Running, `TestFinalAPIMongoIntegration` PASS 0.88s, `TestFinalHuriaMongoIntegration` PASS 0.86s, package 1.774s. Server READY port8082, health `database:hkbp_keuangan_final_dev`, schema `huria-revisi-pg003-1`, scope `identity-directory-huria-commands`, stage S1B-2A, status ok, version PG-003. Smoke awal gagal koneksi karena server belum berjalan, bukan hasil assertion; diselesaikan dengan terminal backend terpisah. PM kemudian mengirim `TcpTestSucceeded: True`, health valid, login semua 3 akun, RBAC/owner benar, foreign query ditolak, legacy tidak fallback, tanpa token ditolak, DTO finance tidak memuat approvals/targets/audit/reportRefs/basis/passwordHash/reviewToken, acceptance tidak memuat reviewToken/acceptedBy/weeks/total/reportRefs/basis, preview nol tanpa commit, snapshot dan saldo identik sebelum/sesudah pada kedua Huria, logout/revoke 3 token. Output `SMOKE HURIA OK: ownership, RBAC, state, status penerimaan, preview tanpa penulisan laporan.` Bukti PM, bukan eksekusi assistant di laptop. Gate S1B-2A ACCEPTED. Tidak ada bukti browser/production/data import, backup/installer PM tidak dilog.
- Reopen HKBP(1).zip (5,882,743 bytes; SHA256 `64d045b1c0eb35f4ed51ebe5a29b40a3cb6f6a6fda4e2361d29308b2ba2ef56b`), outer + tiga nested CRC PASS; normalisasi struktur 411 file. Apply overlay eksak HKBP_S1B-2A_PATCH.zip (347,523 bytes; SHA256 `117f73573a2929618943f328af04a86dff933e64b56ed7a21eac4632d6449323`), CRC PASS, hasil 419 file cocok byte-per-byte dengan worktree checkpoint S1B-2A. Tidak ada akses langsung ke laptop/Git, gunakan manifest checksum untuk menolak source berbeda. Local `.env.keuangan.final` dan README_awal.md tidak diubah, tidak ada data privat/credential di payload.
- Final DB sudah READY sejak S1A, saldo awal Rp300.000 masing-masing H-1657/H-520 (demo, bukan saldo historis terverifikasi). Pertahankan legacy DB dan env; jangan reinitialize/reset/drop/edit opening; rekonsiliasi S4 sebelum import/cutover. User mengizinkan subpaket bila scope besar. S1B-2B dipecah menjadi S1B-2B-1 read model dan S1B-2B-2 histori revisi + CSV/Custom Excel. Tidak mengubah scope rancangan. Keputusan teknis baru: read-only POST dataset untuk checklist panjang; batas 10 tahun/60.000 cells/32KiB untuk mencegah response berlebihan; compare full calendar months atau same elapsed weeks; tidak mengklaim hasil benchmark.

## 2. Roadmap aktif

| Tahap | Status |
|---|---|
| S0 | PG-003 disetujui |
| S1A | ACCEPTED: domain, repository, initializer, DB READY, live test |
| S1B-1 | ACCEPTED: identity/directory/runtime, source audit, smoke 3 akun |
| S1B-2A | ACCEPTED: command API Huria, full build/live/SMOKE HURIA OK |
| S1B-2B-1 | Kode read model selesai; menunggu apply dan gate |
| S1B-2B-2 | Berikutnya setelah gate: histori revisi owner-scoped, CSV, Custom Export Excel satu dataset |
| S1B-3 | API operasional Pusat central-only, approved analytics, approval/reopen, target, managed onboarding; split jika perlu |
| S2 | 8 menu workspace Huria, UI kompatibel, cutover terkontrol |
| S3 | 7 menu Pusat |
| S4 | Import asli Balige dan pelengkap, provenance, DQ/ETL/warehouse/EDA/analitik |
| S5 | Target UI dan rekomendasi pertumbuhan; kebutuhan DASI/ML dengan dosen |
| S6 | QA E2E, deploy, dokumen akademik dan code freeze (deadline 13 Des 2026 23:59 WIB) |
| S7 | Handoff patch ZIP per role, review, test dan kontribusi nyata, Git PR |

## 3. Implementasi dan aturan baru

- `app/backend/internal/domain/keuangan/final_read.go` menyediakan Finance.DashboardFinal dan Finance.DatasetFinal untuk ruleset PG-003 saja. Baca aggregate aktif, tidak mutate, tidak mengubah rumus, tidak menggunakan `Series`/summary legacy yang memiliki semantik kategori atau target lama. Full implementation di domain dipakai API dan harus direuse pada ekspor berikutnya. DTO allow-list, no target/approval/audit/head/reference/digest. Setiap response `id,version,today` untuk sinkronisasi; jika version/today berbeda antarview, reload. Bukan historical as-of reconstruction.
- GET `/api/keuangan/huria/dashboard?month=YYYY-MM`: monthly read, scheduled/expected (elapsed Sunday)/reported income dan expense, weekly statuses, gross/local/central/expense nullable, cash opening dan recordedCash dalam cakupan, facility relevance/observed amount opsional, budget expense + reserve leaf (whole month, bukan prorata), closed lokal, global current balance terpisah. KPI cash,gross,local,central,expense vs prior comparable; full months boleh beda jumlah Minggu kalender, current month first N elapsed Sundays previous month. N=0, unavailable range atau partial onboarding => tidak sebanding. KPI income perlu income coverage lengkap kedua periode; expense perlu expense lengkap; cash perlu keduanya. `NOT_COMPARABLE` diff/percent null; `ZERO_BASE` diff sah percent null; `COMPARABLE` diff/percent dihitung. Partial reported sum boleh tampil dengan coverage; cash tercatat bukan klaim saldo bank/histori lengkap. Tidak ada target pemasukan atau forecast lokal.
- POST `/api/keuangan/huria/dataset`: read-only query; strict body from/to inklusif berdasarkan tanggal akhir Minggu WIB YYYY-MM-DD, mode week/month/year (kalender), kind PEMASUKAN/PENGELUARAN, basis gross/local/central (expense gross saja), optional categoryIds. To<=today, from>=awal bulan start, range <10-year anniversary, 300 IDs, 32KiB. CategoryIds omitted=all relevant roots, []=none, null/unknown/duplicate/foreign/irrelevant ditolak. Query tambahan/unknown body/duplicate keys/trailing/null required ditolak. `categories` relevant master metadata, `selectedIds` disjoint root/child grouping, `periods` report coverage dan selected point, `series` per selected group, `observations` row snapshot leaf/minggu, `total` gabungan. Parent mencakup historical direct leaf dan anak sesuai ID; pilih parent+child dedup; series/period/row total reconcile. Facility never active & no history in range hidden; history saat ON tetap terbaca setelah OFF. Names master current pada filter, historical snapshot name,parentName,group pada observation. Cell expected=eligible leaf-week union persisted row; observed=actual stored row including zero/unchecked; not reported/missing category row tidak dibuat nol. Value null jika tidak ada observed row, 0 jika observed sum nol. Complete iff expectedCells>0 and observed==expected; berbeda dari report coverage. Limit 60.000 points/cells, 400 jika besar, tanpa silent truncation. Histogram/EDA input adalah kategori-minggu, bukan transaksi individual. Tidak ada chart UI/EDA finding palsu. Request echo categoryIds null artinya omitted; client reuse body asli, bukan response request null.
- `final_huria_read.go` route registration in final_api, role HURIA dan owner dari sesi `ownHuriaFinance`, 401/403, invalid filter400, 503 generic storage, no fallback legacy. Health stage S1B-2B-1 scope identity-directory-huria-commands-reads; port8082 unchanged, legacy8081 unchanged. POST read tidak memanggil commit. Reuse command/storage/auth. No new collection/schema/index, formula, initializer, env, frontend, ETL, ML, source data or Git change. TLS/rate limiting/public deployment/performance acceptance belum selesai. Pusat private nominal tetap tidak tersedia.

## 4. Inventaris, before/after dan tes

ADD 9: `app/backend/internal/domain/keuangan/{final_read.go,final_read_test.go}`, `app/backend/internal/handler/keuangan/{final_huria_read.go,final_huria_read_test.go}`, `scripts/{Test-HKBP-HuriaReads.ps1,apply_hkbp_s1b_2b_1.py}`, `docs/API_FINAL_S1B_2B_1.md`, `docs/continuity/{S1B-2B-1-MANIFEST.csv,S1B-2B-1-TEST_RESULTS.txt}`. UPDATE 18: `app/backend/cmd/serve-final/main.go`, `app/backend/internal/handler/keuangan/{final_api.go,final_api_test.go,final_huria_mongo_test.go}`, `scripts/{Test-HKBP-FinalAPI.ps1,Test-HKBP-HuriaAPI.ps1}`, README.md, pengembangan.md, perbaikan.md, docs/API_KEUANGAN_HURIA.md, docs/ARSITEKTUR_KEUANGAN_HURIA.md, docs/DATA_DICTIONARY_KEUANGAN.md, 6 continuity markdown. DELETE 0. Total 27 paths, post-apply expected 428 files. Manifest full paths + old/new checksums + proposed owner. All unchanged files retained; no local .env, DB or dataset in ZIP.

| Before | After S1B-2B-1 |
|---|---|
| Finance state only | Monthly dashboard DTO, weekly schedule/status, expense budget and reserve |
| No final KPI comparative | 5 KPI with complete comparable coverage / zero base guards |
| Legacy series inappropriate for final hierarchy | Unified date-filtered dataset by week/month/year, stable IDs, parent/child disjoint selection |
| Missing vs zero ambiguous in legacy read | Report coverage + category-week cell coverage, null vs observed zero |
| Facility master exposed for settings | Analytics filters only relevant facility periods/rows, old snapshots preserved |
| Histori category name risk on rename | Current filter metadata separate from stored labels/groups |
| No final analytic endpoint | Two owner-scoped endpoints, no commit, no Pusat leakage |
| Smoke commands | Additional read-only dashboard/dataset smoke, earlier smoke stage accepted |
| Histori revision/export | Deferred to S1B-2B-2, not claimed ready |

Actual container Go1.23.2 exact-source isolated subset verified all .go byte-identical: 78 main +36 subtests PASS (42 domain incl7 new; 19 HTTP incl3 new; 9 repo core; 8 initializer; 9 new basis/grain subtests). Master actual test PASS. Race PASS coverage domain85.8%, HTTP88.3%, repo78.6%, seeder92.9%. go vet exit0. Full module attempted with local toolchain: go.mod requires >=1.25.6; no full compile/actual Mongo adapter/PowerShell test in container. Test fixture limit first chosen range below cap; corrected test range and verified cap for month and week, not hidden failing assertion. New live subtest `TestFinalHuriaMongoIntegration/read-models` verifies stored data, version, role, three nominal bases, collection counts and snapshot before/after. Actual smoke `Test-HKBP-HuriaReads.ps1` read-only for finances, session login/logout only. Not run here. No actual DB mutation, browser, performance benchmark or deployment. Installer 8 scenarios checked after packaging, actual log in evidence. No guarantees full software error-free before Windows acceptance.

## 5. Gate, next action dan handover

See docs/API_FINAL_S1B_2B_1.md for complete API shapes, example request, PowerShell blocks, backup and rollback. PM: stop old server; dry-run then apply ZIP; full `go test -count=1 ./...`; builds `./cmd/serve-final` and `./cmd`; set HKBP_FINAL_TEST_MONGO_URI and HKBP_FINAL_TEST_MASTER only in backend terminal and run `go test -count=1 -v -timeout=5m ./internal/handler/keuangan -run '^TestFinal(APIMongoIntegration|HuriaMongoIntegration)$'`; both PASS including read-models subtest; clear env. Terminal1 `go run ./cmd/serve-final` leave running; Terminal2 TCP8082, health stage S1B-2B-1 and root `Test-HKBP-HuriaReads.ps1` (Process-only execution policy as needed). Expect `SMOKE HURIA READS OK: dashboard, dataset, ownership, rekonsiliasi, null dan read-only.` No actual financial writes in smoke. No restart or reinit DB; don't cutover frontend yet. If error send log, do not bypass manifest conflict. Rollback installer --rollback backup stops server first, files only. No unverified passwords/tokens in chat. Preserve gitignore and no private data commit. 

Next after PM confirmation: S1B-2B-2 expose owner-scoped revision history from FinalStore.History/ReadVersion with safe DTO, never raw Head or internal approvals/targets. Bound query, filter, pagination/cap, no private actor leakage beyond local policy. CSV/Custom Excel use same DatasetFinal filter/rows/coverage, preserve missing vs zero, stable hierarchy, no duplicate subtotal and no formula injection. Test export rows/total/version and filenames/content-type. Split further if too large. After that S1B-3 Pusat central-only and managed onboarding, then S2/S3 UI, S4 data, S5 target growth not ML model, S6 QA/deploy, S7 role handoff. 

For a new chat: read active prefix of pengembangan.md, perbaikan.md, docs/continuity/HKBP_MASTER_CONTEXT.md, then archived PG-003 decisions and latest API doc/manifest/evidence. Reopen actual baseline HKBP(1).zip + S1B-2A + this exact patch (or newer PM source verified against these) and user acceptance logs. Don't use earlier ZIP as current. Preserve all A-E patch rules: one complete changed/new-file-only ZIP per substage with original relative paths, explicit DELETE list, no fragments, no secrets, manifest before/after checksums, test evidence and limits, PowerShell apply/build/run/rollback and before/after table, update all docs, wait PM confirmation. S7 proposed member packages Michael PM, Novi DE, Octavia DA, Elisabeth ML, Krisna App Engineer, one owner shared files; actual member review/test/real contribution, not fabricate commits or test results. Keep roles PUSAT_HKBP/HURIA, no district or ressort account. Deadline 13 Des 2026 23:59 WIB per PM. No duplicate implementation, no promise work in background.

---

# Arsip sebelum checkpoint S1B-2B-1 (isi historis)

# Checkpoint aktif S1B-2A — API operasional Huria PG-003

Tanggal 11 Desember 2026 (WIB). Rancangan PG-003 tidak berubah. Bagian aktif ini memperbarui progres dan keputusan teknis; arsip lama di bawah tetap utuh. Paket S1B-2A selesai dalam lingkup kode, **menunggu penerapan dan gate Windows/MongoDB aktual**. S1B-2B belum dimulai.

## 1. Baseline dan gate sebelumnya

- PM mengonfirmasi S1B-1: `go test -count=1 ./...` semua package berstatus ok/no tests; build `./cmd/serve-final` dan `./cmd` tanpa error. `TestFinalAPIMongoIntegration` PASS 0.88s (package 0.912s). Server `FINAL API READY` pada 127.0.0.1:8082, health `status:ok`, `database:hkbp_keuangan_final_dev`, `schema:huria-revisi-pg003-1`, `scope:identity-directory`, `stage:S1B-1`, `version:PG-003`. Smoke 3 akun berhasil: login/profil/role/scope, passwordHash tidak dikirim, sesi berbeda, direktori lengkap 34/858/3869, managed 2/2/2, Huria managed ditolak, legacy tidak fallback, tanpa token ditolak, 3 logout/revoke. Output akhir `SMOKE OK: tiga akun final, profil, direktori, RBAC, logout. Tidak ada perubahan laporan.` Bukti dari PM, bukan inspeksi live laptop oleh assistant. Gate S1B-1 ACCEPTED.
- Baseline aktif `HKBP(1).zip` (5,882,743 byte, SHA-256 `64d045b1c0eb35f4ed51ebe5a29b40a3cb6f6a6fda4e2361d29308b2ba2ef56b`). Reopen ZIP, CRC outer+3 nested PASS, ekstrak app/backend, app/frontend, app/analytics dengan struktur asli. 411 file aktual (100 backend,131 frontend,102 analytics,78 lainnya). Cocokkan kembali seluruh 409 file hasil kerja S1B-1 yang direkonstruksi sebelumnya; 409/409 sama persis. Extra README_awal.md dan .env.keuangan.final lokal, tidak diubah. Gunakan baseline aktual ini, bukan ZIP awal. Source aktual di laptop hanya dibuktikan melalui log dan arsip PM; tidak ada akses langsung ke PC/Git.
- DB final sudah READY sejak S1A-2B-2 dengan opening Rp300.000 masing-masing H-1657/H-520, metadata PG-003, dua managed Huria dan satu Pusat. Tidak ada klaim saldo asli. CheckOnly adalah verifier skeleton awal, bukan checker runtime setelah pencatatan. Jangan menjalankan initializer ulang, drop, edit opening langsung, atau mengganti .env.keuangan. S4 perlu rekonsiliasi saldo awal dan import historis dengan provenance.

## 2. Roadmap aktif

| Tahap | Status |
|---|---|
| S0 | PG-003 disetujui |
| S1A-1/2A/2B-1/2B-2 | ACCEPTED: domain, revision storage, initializer, Mongo live, DB final READY |
| S1B-1 | ACCEPTED: identity/directory/runtime, source 409/409, live smoke 3 akun |
| S1B-2A | Kode API operasional Huria dan tes terisolasi selesai, menunggu apply/full build/live/smoke |
| S1B-2B | Berikutnya setelah gate: read model/summary/history/series/export, kategori hierarkis dan data pendukung analitik |
| S1B-3 | API operasional Pusat central-only, reporting/approve/reopen, annual target dan managed onboarding; boleh dipecah lagi |
| S2 | Workspace Huria kompatibel (8 menu), cutover terkontrol |
| S3 | Workspace Pusat (7 menu), review/target/kelola wilayah |
| S4 | Data engineering, import Balige dan pelengkap, DQ/ETL/warehouse/EDA/analitik |
| S5 | Target UI dan rekomendasi pertumbuhan; evaluasi kebutuhan DASI/ML dengan dosen |
| S6 | QA end-to-end, deployment, dokumen akademik, code freeze |
| S7 | Paket role setelah stabil: review, tes, kontribusi nyata, Git PR |

## 3. Implementasi S1B-2A dan keputusan teknis

- Namespace baru `/api/keuangan/huria`: GET `/finance` (state privat owner sendiri), GET `/acceptance?month=YYYY-MM` (status saja), 14 POST `/commands/{action}` terdaftar eksplisit: category, facility-toggle, facility-category, reactivate, rename, disable, preview-report, report, preview-plan, plan, cancel-report, cancel-plan, close, reopen. Tidak ada dispatch action arbitrary. Auth S1B-1 dan managed chain dipakai setiap request; role Pusat ditolak 403; unauth 401; URL/JSON/query tidak dapat memilih owner, actor, revisi, pembagian nominal atau target. Endpoint lama dan Pusat belum terdaftar tetap 404. Base API final port8082; stage health S1B-2A, scope identity-directory-huria-commands. Legacy8081 dan frontend tetap tidak diubah.
- `final_huria.go`: DTO positif allow-list, tidak serialize Finance/Head/audit/approval/target/basis/digest. State berisi id/version/opening/start/categories/reports/plans/closed/facilityPeriods, balance, today/currentWeek WIB, facilityActive/ruleset/preview/changed. List diurutkan. GET acceptance mengembalikan version dan month/status/sequence/acceptedAt? saja; bulan di masa depan ditolak. Belum ada push notification, UI S2 membaca status. Fasilitas master termasuk saat OFF untuk pengaturan; UI harus menyembunyikan input yang tidak berlaku sambil mempertahankan histori. State saat ini memuat seluruh histori aktif; read models khusus dan filter/paging/performance S1B-2B/S4.
- Setiap command body strict JSON dengan `version` wajib, mode create/update wajib report/plan, reason wajib cancel/reopen. Field action-specific allow-list; unknown, duplicate (termasuk variasi kapital), null field wajib, trailing JSON, extra query ditolak. Maks body 256KiB, 300 row, 20 inline categories, 500 byte alasan, 300 total kategori, integer rupiah per row <=1 triliun, total safe integer sesuai storage. Minggu tanggal Minggu kanonik YYYY-MM-DD, month YYYY-MM, row id/amount/checked wajib. `rows:[]` eksplisit berarti laporan nol, bukan missing. Temporary IDs untuk newCategories diresolve server; parent lebih dulu. ID baru crypto/rand, bukan ID permanen yang disediakan client.
- Reuse `keuangan.ApplyChange` dan FinalStore; tidak rewrite formula. Preview clone/validate, versi tetap, `preview:true`, tidak commit. Kirim request awal/temporary IDs yang sama ke save, bukan ID hasil preview. `store.ValidateFinalFinance` wrapper checks yang sama dengan `validateFinalState` untuk mencegah preview state melampaui limit repository. Tidak menjamin CAS/Mongo availability. Save memakai version+1, audit actor sesi, time UTC, reason, FinalStore.Commit dan readback staged revision. No-op state sama (toggle berulang) tidak commit. 409 stale/CAS/approved income; reload sebelum mencoba ulang. 503 kegagalan/hasil commit belum terkonfirmasi; tidak bocorkan driver error dan tidak auto retry. Pusat-approved income tetap terkunci; local expense/close/reopen independen. API Pusat approve belum dibuat, fixture pengujian approval hanya di test DB melalui domain/repository. Role/disable dicek pada auth tiap request; operasi authorized yang sedang berjalan bukan revocation barrier. TLS/rate limiting dan public deployment hardening belum selesai.
- Aturan bisnis tetap: ordinary income 45/55, facility 100% local 0% Pusat, kategori induk subtotal/leaf-only input, status fasilitas per Huria dan histori, anggaran pengeluaran saja, kalender Senin-Minggu & H+3, simpan setelah akhir minggu, local close lengkap dan setelah akhir bulan, status penerimaan terpisah. Target tahunan Pusat Des-Nov dari accepted monthly; formula growth bukan trained ML. No legacy fake data or local target forecast. Pusat final tidak mendapatkan gross/local/expense/facility/cash/budget; nanti projection central-only. Semua role/menu dan rancangan PG-003 tetap.

## 4. Inventaris dan sebelum/sesudah

ADD (8): `app/backend/internal/handler/keuangan/{final_huria.go,final_huria_test.go,final_huria_mongo_test.go}`, `scripts/{Test-HKBP-HuriaAPI.ps1,apply_hkbp_s1b_2a.py}`, `docs/API_FINAL_S1B_2A.md`, `docs/continuity/{S1B-2A-MANIFEST.csv,S1B-2A-TEST_RESULTS.txt}`. UPDATE (18): `app/backend/cmd/serve-final/main.go`, `app/backend/internal/handler/keuangan/{final_api.go,final_api_mongo.go,final_api_test.go}`, `app/backend/internal/repository/keuangan/final_store_core.go`, `scripts/Test-HKBP-FinalAPI.ps1`, README.md, pengembangan.md, perbaikan.md, docs/API_KEUANGAN_HURIA.md, docs/ARSITEKTUR_KEUANGAN_HURIA.md, docs/DATA_DICTIONARY_KEUANGAN.md, keenam dokumen kontinuitas .md. DELETE 0. Total 26 path. Lihat manifest untuk path lengkap, PIC dan hash before/after. Tidak ada modifikasi DB schema/collection/index, konfigurasi aktual, initializers, domain formula, frontend, ETL, model, dataset atau Git. Tidak ada private data di payload.

| Komponen | Before S1B-2A | After S1B-2A |
|---|---|---|
| Runtime | Identity/directory only | Tambah endpoint Huria, health stage baru |
| Finance scope | Belum tersedia | Owner dari sesi, Pusat 403, foreign query/body 400 |
| Kategori | Domain dan repository saja | API tambah/rename/disable/reactivate, parent/child |
| Fasilitas | Domain/storage saja | API toggle/subcategory, no-op tanpa revisi |
| Laporan | Belum ada API final | Preview/create/update/cancel, inline category, alokasi backend |
| Anggaran | Domain expense-only | Preview/save/cancel expense plan, kas/cadangan |
| Tutup/buka bulan | Domain saja | API close/reopen dan audit |
| Status Pusat untuk Huria | Domain saja | DTO status-only, income accepted lock |
| Input dan versi | Auth JSON dasar | Body command strict, CAS, state validation sebelum preview/save |
| Analitik dan ekspor | Belum ada API final | Tetap S1B-2B, tidak diklaim selesai |
| Smoke | Identitas | Script smoke read/preview tanpa pencatatan pada DB dev |

## 5. Pengujian dan gate

Actual container Go1.23.2 isolated module exact source subset: 68 tes utama +27 subtes PASS (35 domain +4 sub; 9 repo core; 8 initializer +12 sub; 16 HTTP +11 sub, termasuk 9 tes Huria baru). TestFinalSeedLocalMaster dijalankan dengan master asli. Race detector PASS; coverage domain83.9%, repo core78.6%, seeder92.9%, HTTP core87.0%; go vet exit0. Full Go test proyek gagal karena go.mod requires >=1.25.6, bukan kegagalan assertion. Driver Mongo/bcrypt/real adapter dan cmd baru tidak dikompilasi di container; Go1.25.6 Windows diperlukan. PowerShell tidak tersedia di sini; script belum dieksekusi pada Windows. Tidak ada Mongo live yang dijalankan assistant, tidak ada mutation actual dev, login aktual, browser, benchmark besar atau deployment. Test evidence berisi output asli.

9 tes HTTP baru: ownership/allowlist, strict input, category lifecycle, mixed allocation/facility, inline preview/revision, expense budget/closure, acceptance and lock, CAS/failure, preview storage limit. Fixture time advancement re-login karena sesi 12h (test harness diperbaiki; bukan perubahan expiry production). Integration opt-in `TestFinalHuriaMongoIntegration` menulis fixture ke namespace unik `hkbp_keuangan_final_test_<32hex>`, verifies readback/approval fixture/audit/lock/other Huria isolation, cleanup namespace itu saja. Uji regresi `TestFinalAPIMongoIntegration`. `scripts/Test-HKBP-HuriaAPI.ps1`: tiga login aktual, RBAC, state, status, preview tanpa commit, bandingkan state dan balance sebelum/sesudah, logout. Script lama identity smoke menerima stage S1B-1 maupun S1B-2A. Tidak ada perubahan data aktual kecuali sesi login/logout bila PM menjalankan smoke.

Checklist:
- [x] Gate PM S1B-1 dan re-audit baseline 411 file.
- [x] Implementasi API owner-scoped, all 14 commands + 2 reads.
- [x] Tes domain/repo/seed/HTTP isolated, race/vet.
- [x] Paket file lengkap, manifest dan dokumentasi kontinuitas.
- [ ] PM dry-run/apply dan backup.
- [ ] Full test Go1.25.6 no cache, build final dan legacy.
- [ ] Opt-in TestFinalAPIMongoIntegration dan TestFinalHuriaMongoIntegration PASS.
- [ ] Health S1B-2A dan SMOKE HURIA OK pada DB final dev.
- [ ] PM konfirmasi; baru lanjut S1B-2B.

Panduan lengkap: `docs/API_FINAL_S1B_2A.md`. Gunakan root absolut `D:\Semester 5\WEEK 6\Proyek\HKBP`, backend di `app\backend`; jangan menjalankan go test dari root. Stop server sebelumnya; ekstrak patch luar proyek; `python .../scripts/apply_hkbp_s1b_2a.py --project-root ROOT` dry-run; tambah `--apply`; simpan backup. Rollback source `--rollback PATH_BACKUP` setelah stop server. Tidak ada rollback/drop otomatis DB. Jangan ganti `.env.keuangan`/frontend URL. Jangan jalankan initializer ulang.

## 6. Handover dan ketentuan permanen

Untuk AI/chat baru: gunakan `HKBP(1).zip` exact baseline dan overlay S1B-2A hanya setelah PM mengonfirmasi pemasangan; idealnya gunakan source aktual terbaru yang telah disepakati. Baca bagian aktif pengembangan.md, perbaikan.md, enam dokumen kontinuitas dan manifest/test results. Jangan mengulang paket accepted. Lanjut S1B-2B setelah gate: ringkasan bulanan/weekly statuses, compare period, history (sanitized owner), hierarchical category aggregation without double count, missing vs zero, filter mode/basis/date/category, CSV/custom Excel, no local income target, facility visibility and historical snapshots. Pilih subpaket tambahan bila kode terlalu besar; jangan memulai S1B-3 sebelum 2B accepted. A-E permanen: satu ZIP tiap subpaket, hanya file ADD/UPDATE lengkap di path asli, daftar DELETE eksplisit, checksum, tanpa secrets/unchanged/private data, update roadmap/checklist/perbaikan/pengembangan/6 docs preserve history, before/after, actual tests and limits, Windows apply/build/run/rollback and Git guidance. Tunggu konfirmasi PM tiap paket. Setelah terintegrasi stabil S7: diff awal-akhir dan ZIP role Michael PM, Novi DE, Octavia DA, Elisabeth ML, Krisna App; shared owner, genuine reviews/tests/contributions and honest attribution AI, no fabricated commits. Jangan commit `.env` aktual, private hierarchy/source Excel, DB, ZIP/backup/build/cache/dependencies. Deadline 13 Des 2026 23:59 WIB. DASI rubric gap: historical growth bukan trained ML, jangan klaim telah memenuhi training/3 algorithms; diskusikan scope dengan dosen. Data pelengkap presentasi harus punya provenance, disclosure demo/akademik, tidak diperlakukan sebagai transaksi asli atau bukti riset.


---

# ARSIP CHECKPOINT SEBELUMNYA (dipertahankan persis; status aktif di atas)

# Checkpoint aktif S1B-1 — Runtime, autentikasi dan direktori final

Tanggal 11 Desember 2026 (WIB). PG-003 tetap berlaku; bagian ini menggantikan status historis, bukan mengubah rancangan bisnis.

## 1. Gate PM dan baseline

PM mengonfirmasi S1A-2B-2: `go test -count=1 ./...` semua package ok/no tests; build ./cmd dan ./cmd/initialize-final tanpa error; master TestFinalSeedLocalMaster PASS 0.01s, fingerprint edaf7c123c8d774aaa541ef77dd361e19192279a50261e2261a633a1729c4f13, counts 34/858/3869, duplicate flags 2. Service MongoDB Running. TestFinalSeedMongoIntegration PASS 1.12s (package 1.149s). Error awal `cannot find main module` karena menjalankan Go di root, selesai dengan cd app/backend; execution policy unsigned script ditangani Bypass Scope Process, ValidateOnly berhasil. PM memasukkan opening 300000 rupiah untuk masing-masing H-1657 dan H-520, password via prompt tersembunyi, konfigurasi .env.keuangan.final dibuat tanpa mengubah legacy; `INITIALIZE OK: hkbp_keuangan_final_dev READY (belum ada histori keuangan).` dan `CHECK OK: database final READY; initial empty checkpoint terverifikasi.` Bukti log PM, bukan akses langsung ke DB/PC. S1A selesai. Opening immutable dan nilai awal demo, bukan saldo asli yang telah diverifikasi; rekonsiliasi dan mekanisme koreksi yang diaudit jika dibutuhkan sebelum import S4. Jangan reinitialize, drop, edit opening manual atau switch .env.keuangan.

Rekonstruksi exact baseline `HKBP bimbingan terakhir.zip` SHA256 5091f1f856a263f5b809186468103d97af5db20acd03c622d1f9c631684a257c, 357 files, CRC outer+3 nested pass, overlay S1A-1 (7d4d7df9c6068ac32f307dbb0d3644061309d2bf1576e5cc1034e897cc94b7cf;26), S1A-2A (4b7172edd5f5942a61bbb2786f085a5ed456ebf548c3516f6d747c46490ff544;23), S1A-2B-1 (c415d20e1784afecd3a0f2343c13f4583e7b2dd1408fe2eab96bfbdaf3e97142;20), S1A-2B-2 (aa7e2b52922248be8ce7ceccd6cd159173b96774124472995b2c89765bdd2606;24). All ZIP CRC, 399 final files byte-identical with reconstructed work tree; actual laptop files not inspected. Use checksum installer.

## 2. Status roadmap

| Tahap | Status |
|---|---|
| S0 | PG-003 disetujui |
| S1A-1/2A/2B-1/2B-2 | Diterapkan PM, domain, storage, full build, live Mongo, initializer final READY lulus |
| S1B-1 | Runtime identity-directory final terpisah, kode selesai/tes pure lulus; menunggu apply, full Go/BSON, live API dan smoke PM |
| S1B-2 | API operasional Huria, category/facility, report/expense budget, status dan export, CAS/authorization; belum dimulai |
| S1B-3 | API Pusat central-only, review/approve/reopen, target/rekomendasi dan managed onboarding; belum dimulai; pecah lagi jika perlu |
| S2 | UI Huria kompatibel, cutover terkontrol, belum dimulai |
| S3 | UI Pusat 7 menu, hierarchy reporting/target/onboarding, belum dimulai |
| S4 | Import Balige dan data pelengkap berprovenance, rekonsiliasi opening, warehouse/ETL/EDA dan analitik, belum dimulai |
| S5 | Target tahunan UI dan rekomendasi pertumbuhan; evaluasi DASI/ML yang layak, belum dimulai |
| S6 | QA, deploy, akademik/code freeze, belum dimulai |
| S7 | Handoff ZIP per role setelah stabil, review, kontribusi nyata dan Git PR, belum dimulai |

## 3. Kontrak S1B-1

- `app/backend/cmd/serve-final/main.go` command opt-in lokal port8082, membaca .env.keuangan.final saja, fixed DB final, bind 127.0.0.1, port legacy8081 dilarang, graceful Ctrl+C. No seed/migration/data writes except login/logout sessions. Legacy cmd/main.go, router dan frontend tidak berubah; jangan arahkan UI lama ke server baru.
- `internal/handler/keuangan/final_api.go`: pure HTTP core, allow-list FinalIdentity/directory, strict login JSON max16KiB, email normalize, policy 10-72 ASCII nonspasi, bcrypt adapter dummy verify, token crypto/rand32byte hex, SHA256 digest persisted, TTL12h, login/logout/me, metadata gate, per-request account and managed-chain verification, disabled account denied, RBAC, CORS allowlist localhost/127.0.0.1:5173, timeout/no-store/nosniff, generic errors. No raw token persisted, no passwordHash output. API health identity-directory only. GET hierarchy default full for both, scope managed Pusat only; parent linkage validated without hardcoded counts. No other finance routes registered; 404, no fallback to legacy gross/local payload. Local-only; rate limits, TLS, secure production config, revocation on future role/password changes and deploy hardening required before public use.
- `final_api_mongo.go` explicit final namespace/unique test namespace, reads primary/writes majority. Ready startup verifies seed metadata PG-003 INITIAL-1 schema/ruleset/READY/readyAt/source/master fingerprint and start; full directory consistency, one active Pusat, managed Huria/account/head bijection, valid bcrypt hashes, FinalStore.Read for aggregate. No requirement initial empty report/session counts; runtime distinct from CheckOnly. Marker checked every request, health not full DB scan. Canonical profile names via current managed parents. Existing DB untouched aside from sessions created by future smoke. `final_api_mongo_test.go` BSON and opt-in live test using exact local master in isolated test namespace, not actual final dev. `scripts/Test-HKBP-FinalAPI.ps1` three initial account secure-prompt smoke, no secrets shown, checks role/profile/full+managed dirs, no legacy fallback/unauth, logout; local count expectations only for initial state.
- `docs/API_FINAL_S1B_1.md` contract and instructions. New script `scripts/apply_hkbp_s1b_1.py`, manifest and test results. Existing README/API/architecture/dictionary and six continuity docs updated, preserving historical bytes. No DB collection/schema changes at this sprint; no import, data, model, frontend, Git change.

## 4. Acceptance and tests

Actual isolated Go1.23.2 module exact source subset: 7 HTTP main +11 subtests; previous 35 domain+4 subtests, 9 repository core, 8 seed pure+12 subtests, all 59 main+27 subtests pass; race coverage domain83.9%, HTTP core89.7%, repository78.8%, seed92.9%, vet exit0. Full Go blocked by version1.25.6; adapter Mongo/driver/bcrypt/BSON, new command build, PowerShell, live API smoke not executed by assistant. See S1B-1-TEST_RESULTS.txt for installer evidence. PM: run full go test, build legacy and serve-final, opt-in TestFinalAPIMongoIntegration with env HKBP_FINAL_TEST_MONGO_URI and HKBP_FINAL_TEST_MASTER, then run go run ./cmd/serve-final and scripts/Test-HKBP-FinalAPI.ps1 in second terminal. Wait for explicit PASS/SMOKE OK before next subpackage. No actual account passwords sent or embedded. Full source application still needs integration, no claim full features ready.

## 5. Handover and guardrails

Use newest applied source plus all four prior patches and S1B-1 only after PM confirms applied. Always read pengembangan.md/perbaikan.md active sections and six continuity docs. Maintain PG-003 two roles, Huria8 and Pusat7 menus, category/subcategory, facility100% local, expense-only budget, central-only data, approve completed month, annual Dec-Nov accepted receipts, shared master and generation. Pusat current legacy API still exposes gross/local but is not part of final runtime; never use it as fallback. S1B-2 next only after gate, implement finance API in coherent subpackage with CAS and ownership; S1B-3 for Pusat and onboarding may split. A-E permanent: one patch ZIP complete changed/new relative paths only, no credentials/private data/unchanged files, explicit ADD/UPDATE/DELETE, docs history preserved, actual tests/limits, Windows absolute paths, rollback, await PM each subpackage. Final handoff S7 Michael/Novi/Octavia/Elisabeth/Krisna by diff and actual reviews/contributions, no fabricated commits, attribution AI. Deadline 13 Dec 2026 23:59 WIB. Rule growth not trained ML; DASI rubric gap needs coordination. Generated demo data not real evidence; internal provenance and academic disclosure mandatory. No code/data/DB changes on PC except PM's stated init/apply. No commit or push by assistant.

## 6. Inventory dan prosedur apply

ADD (10): `app/backend/cmd/serve-final/main.go`, `app/backend/internal/handler/keuangan/{final_api.go,final_api_mongo.go,final_api_test.go,final_api_mongo_test.go}`, `docs/API_FINAL_S1B_1.md`, `scripts/{Test-HKBP-FinalAPI.ps1,apply_hkbp_s1b_1.py}`, `docs/continuity/{S1B-1-MANIFEST.csv,S1B-1-TEST_RESULTS.txt}`. UPDATE (12): README.md, pengembangan.md, perbaikan.md, docs/API_KEUANGAN_HURIA.md, docs/ARSITEKTUR_KEUANGAN_HURIA.md, docs/DATA_DICTIONARY_KEUANGAN.md, keenam docs/continuity .md. DELETE 0. Total 22. Manifest path lengkap, before/after SHA dan PIC. Existing source files tidak diganti; command/handlers baru berdampingan. Perubahan DB fisik: tidak ada; hanya sesi login/logout ketika tes PM dijalankan, bukan data keuangan.

| Before | After S1B-1 |
|---|---|
| Final DB READY tanpa runtime | Runtime final opt-in port 8082 |
| Login hanya melalui aplikasi legacy | Final login/me/logout via API baru |
| Checker skeleton harus kosong | Startup runtime memeriksa integritas tanpa fixed seed count |
| Master lengkap di legacy | Directory full dan managed, dynamic reads dengan role guard |
| Legacy Pusat mengirim gross/local | Final runtime tidak membuka endpoint legacy atau keuangan |
| Belum ada API final test | Unit HTTP, BSON, live integration, smoke 3 akun |

Checklist: [x] S1A-2B-2 PM full/master/live seed/init/READY; [x] exact base rebuild; [x] runtime/identity/RBAC/directory/test source; [x] isolated unit/race/vet; [ ] PM apply/checksum; [ ] full Go/BSON/build; [ ] live API integration; [ ] smoke 3 akun real final dev; [ ] PM konfirmasi sebelum S1B-2. Panduan apply/dry-run/rollback di `docs/API_FINAL_S1B_1.md`. Script patch dieksekusi dari folder hasil ekstrak di luar proyek; `python .../scripts/apply_hkbp_s1b_1.py --project-root "D:\Semester 5\WEEK 6\Proyek\HKBP"` (dry-run), tambah `--apply`, rollback `--rollback PATH_BACKUP` setelah stop server. Jangan stage .env aktual/master privat/ZIP/database/cache. Gunakan path absolut setiap terminal. Semua hasil asli di test results, jangan klaim PASS pada tes yang belum dijalankan.


---

# ARSIP CHECKPOINT SEBELUMNYA (dipertahankan persis; status aktif di atas)

# Checkpoint aktif S1A-2B-2 — Initializer MongoDB final PG-003

Tanggal 11 Desember 2026 (WIB). Seluruh keputusan PG-003 dan sejarah sprint tetap berlaku; bagian aktif ini memperbarui implementasi/status, bukan mengganti desain. Seluruh isi sebelumnya di bawah separator dipertahankan persis.

## 1. Baseline dan gate penerapan

- ZIP awal `HKBP bimbingan terakhir.zip`: SHA-256 `5091f1f856a263f5b809186468103d97af5db20acd03c622d1f9c631684a257c`, 357 file setelah normalisasi root HKBP1 dan tiga ZIP app; CRC empat arsip lulus. S1A-1 `7d4d7df9c6068ac32f307dbb0d3644061309d2bf1576e5cc1034e897cc94b7cf` (26 path), S1A-2A `4b7172edd5f5942a61bbb2786f085a5ed456ebf548c3516f6d747c46490ff544` (23 path), S1A-2B-1 `c415d20e1784afecd3a0f2343c13f4583e7b2dd1408fe2eab96bfbdaf3e97142` (20 path). Rekonstruksi ulang ke 386 file dan cocok byte-per-byte dengan checkpoint work terakhir. Source laptop tidak dapat diinspeksi langsung; installer memverifikasi file yang akan diganti.
- PM menyatakan semua S1A-2B-1 sudah direplace. Bukti terminal Windows dari PM: `go test -count=1 -v ./internal/domain/keuangan` 35 tes utama + 4 subtes PASS, 0.195s; `go test -count=1 -v ./internal/repository/keuangan -run 'Test(FinalStorage|FinalRuleset|CentralState|FinalFields)'` 13/13 PASS, termasuk BSON, 1.060s; `go test -count=1 ./...` seluruh package yang mempunyai tes ok (tanpa cache), `go build -o "$env:TEMP\hkbp-s1a-2b-1.exe" ./cmd` tanpa error. MongoDB Server Running; opt-in `TestFinalMongoIntegration` PASS 0.19s (package 0.226s), env test dibersihkan. Bukti dari pengguna, bukan eksekusi container. Ini memenuhi gate persistence S1A-2B-1. Tidak ada log installer/backup/browser atau query DB final dev dari PM, jangan menyatakan sudah dilakukan. Tes live menggunakan namespace unik test; bukan berarti final dev sudah dibuat.

## 2. Roadmap aktif

| Paket | Status |
|---|---|
| S0 PG-003 | Disetujui |
| S1A-1 | PM applied, tes Windows PASS |
| S1A-2A | PM applied, tes Windows PASS |
| S1A-2B-1 | PM applied, full Go/BSON/live Mongo PASS |
| S1A-2B-2 | Initializer, plan organisasi, akun, metadata, index dan checker dibuat; paket ini, tes murni/installer PASS; menunggu PM apply, build, integration test, initialize + CheckOnly |
| S1B | Backend API final, auth/RBAC, onboarding, readiness runtime dan kontrak integrasi; belum dimulai |
| S2 | Huria UI + cutover kompatibel; belum dimulai |
| S3 | Pusat UI, approval/history, generate akun, target navigation; belum dimulai |
| S4 | Import data aktual/pelengkap, provenance, ETL/warehouse, EDA/DA dan analitik Pusat; belum dimulai |
| S5 | Target tahunan dan rekomendasi pertumbuhan; eksperimen ML opsional sesuai kelayakan/rubrik; belum dimulai |
| S6 | QA, deploy, akademik, code freeze; belum dimulai |
| S7 | Diff baseline-final dan handoff ZIP per anggota, review/kontribusi nyata/PR; belum dimulai |

## 3. Kontrak implementasi baru

- `internal/seeder/final_plan.go` membentuk plan final sebelum koneksi DB. Master harus 34/858/3869, ID unik global, parent sesuai tipe, sourceNo/sourceRow unik pada Huria, nama/identitas dua jalur awal benar, tidak menerima managed dari input. Mempertahankan dua flag duplikasi sumber; tidak deduplikasi berdasarkan nama. 67 nama dengan whitespace tepi dipertahankan persis (2 distrik, 4 ressort, 61 Huria). Raw master SHA `480c45b29f5b2748ae55b5812752e712cfa9d3a3dff543d7e1f0fb31843136c0`, canonical SHA `edaf7c123c8d774aaa541ef77dd361e19192279a50261e2261a633a1729c4f13` (urut ID per list + marshal typed JSON); namespace final dev hanya menerima fingerprint canonical yang diverifikasi. Test namespace memakai fixture artificial, bukan master asli. Master tetap di `data/local/hierarchy.json`, tidak dikirim dalam patch. ID merupakan identitas internal berdasar sumber, bukan jaminan ID resmi.
- Master canonical tunggal; tambah `managed` bool pada `pusat`, `distrik`, `resort`, `huria`. True pada root P-HKBP, D-04 / D-04-R003 / H-520 dan D-11 / D-11-R001 / H-1657; false pada semua node lain. Full directory tetap 34/858/3869. Pusat managed tree mengambil node managed, tidak membuat akun distrik/ressort, tidak membuat ribuan akun. S1B harus mengelola membership dan akun menggunakan data ini, bukan daftar hardcode per UI. Onboarding wilayah baru/login final belum dibuat.
- Akun awal: `balige@hkbp.test`, `simaremarejae@hkbp.test` role HURIA, `pusat@hkbp.test` role PUSAT_HKBP tanpa huriaId. Shape BSON kompatibel dengan User lama, _id=email, nama/parent snapshot dari master. Hash bcrypt default cost, input 10–72 byte ASCII tanpa spasi dari prompt SecureString, env proses dibersihkan; tidak ada password pengguna dalam kode/ZIP/config. Akun dibuat tapi login aplikasi final belum aktif. Pusat tidak boleh memakai API lama yang masih mengirim bruto/local; S1B wajib central-only dan RBAC.
- `NewFinalFinance` version 1, start `2023-01-01`, 17 kategori per Huria, total 34 revisi awal, facility OFF (2 revisi pengaturan), tanpa histori laporan/plan/closure/approval/target/audit. Saldo awal dipilih eksplisit oleh PM sebelum create, bukan diambil dari simulasi legacy. Opening immutable pada repository saat ini. Nilai 0 adalah pilihan skeleton demo kosong, bukan klaim saldo asli. Sebelum impor/cutover S4 harus menetapkan saldo yang tepat dan jika perlu menyediakan mekanisme koreksi opening yang diaudit (belum ada); jangan mengedit BSON manual. Tidak menghasilkan data historis, target, approval, pembayaran fiktif. Data real Balige, data pelengkap Simaremare/2026/pengeluaran dengan provenance internal serta disclosure akademik, dan kasus transitori/nonfacility 100% hold untuk S4.
- `final_flow.go` mengatur urutan inspect -> claim -> stage -> verify -> ready, mode check-only tidak menulis. `final_initializer.go` adapter Mongo majority writes/primary reads, namespace `hkbp_keuangan_final_dev` (test namespace acak juga untuk tes), sebelum penulisan plan dan password/hash seluruhnya valid. Empty DB saja boleh diklaim dengan metadata _id `hkbp-keuangan-final`, `seedState=INITIALIZING`, `contract=PG-003-INITIAL-1`, `schema=huria-revisi-pg003-1`, `ruleset=PG-003`, `source`, `masterSHA256`, `openings`, `start`, `finance=DEMO_PREPARATION_EMPTY`, `seededAt`. Klaim insert unique _id; dua initializer tidak dapat sama-sama menang. Stage master/users/rules, index, create via FinalStore; readback semua master/rules/user identity/hash cost, exact collection/count, read aggregate version1/category/opening/OFF; publish READY melalui update filter state+contract+hash dan readyAt. Initializer tidak menggunakan transaction lintas collection yang mensyaratkan replica set. Jika crash/partial, marker tetap INITIALIZING; **fail closed**, tidak resume, drop, reset, overwrite atau purge otomatis. Periksa metadata dan backup sebelum tindakan recovery terpisah; jika hasil jaringan ambigu, CheckOnly. Rerun READY dengan master/saldo sama adalah verifikasi read-only dan tidak mengganti password. CheckOnly sengaja untuk skeleton sebelum cutover, bukan readiness runtime setelah onboarding/transaction. Tidak boleh menggunakan untuk memutuskan runtime health di S1B tanpa adaptasi.
- 21 collection awal: 10 finance (keuangan_huria 2, kategori_keuangan 34, saldo_awal 2, pengaturan_fasilitas 2, laporan_mingguan/rencana_bulanan/penutupan_bulanan/validasi_laporan_bulanan/target_tahunan_pusat/riwayat_perubahan 0); 11 lainnya pusat 1, distrik 34, resort 858, huria 3869, users 3, sessions 0, aturan_alokasi 2 (standar 45/55, fasilitas 100/0), aturan_klasifikasi 11, kelompok_kategori 14 (union klasifikasi + default + fallback), aturan_pelaporan 1 (Senin-Minggu/WIB/H+3/END_DATE/finalAfterEnd/Des-Nov), metadata 1. Index parent+managed pada organisasi, unique partial huriaId untuk role HURIA, TTL expires sesi; index revisions dari FinalStore tetap nonunique logical key. Pembuatan index diperiksa error; pemeriksaan ulang checker awal berfokus pada state/count, bukan audit spesifikasi index setelah perubahan. Semua counts merupakan expected contract, bukan hasil query live final dev di container.
- `app/backend/cmd/initialize-final/main.go` command tersendiri (bukan root folder v2). Mode validate tanpa koneksi, initialize eksplisit, check read-only. `.env.keuangan.final.example` berisi URI localhost dan nama fixed final, copy ke `.env.keuangan.final` lokal melalui `scripts/Initialize-HKBP-Final.ps1`. `godotenv.Read` khusus final, tidak membaca/mengubah env legacy. URI tidak dicetak; password dibersihkan. Tidak mengubah `cmd/main.go`, router, frontend, repo lama, DB lama, ETL, model atau GitHub. S1B/S2 baru mengaktifkan runtime yang kompatibel. `docs/INITIALISASI_KEUANGAN_FINAL.md` memuat panduan lengkap Windows, Compass, acceptance, failure recovery, rollback dan batasan.

## 4. Pengujian paket ini dan acceptance

- Actual container Go1.23.2: module isolasi exact domain + repository core + final_plan/flow + tests; 35 domain +4 subtes, 9 core storage, 8 main seed test +12 subtes (termasuk master asli explicit env), semua lulus. `go test -race -count=1 -cover ./...` domain 83.9%, core 78.8%, plan/flow 92.9%; vet module isolasi exit 0. Cakupan ini bukan adapter MongoDB. Uji `.gitignore` lokal 3 path lulus. Master raw dan canonical terverifikasi; 2 flags duplicate preserved. Kegagalan awal validasi whitespace diperbaiki dan regression test ditambahkan. 14 group/17 default/11 rules dihitung dari domain aktual.
- Full project tidak dapat dijalankan di container karena Go1.25.6 diperlukan (lokal Go1.23.2; dependensi Mongo tidak tersedia). Driver adapter baru, bcrypt/BSON inline, index/initializer live, CLI build, PS script Windows belum dijalankan di container. `TestFinalSeedMongoIntegration` disediakan (namespace test unik, fixture, memeriksa no-write invalid password, gate legacy, create+verify, bcrypt, retry tidak ganti hash, mismatch saldo, unique account, partial refusal, cleanup); perlu log PASS dari PM, SKIP tidak cukup. Tes 2B-1 PM tidak membuktikan initializer baru.
- Paket patch hanya changed/new full files, manifest/hash/installer dry-run + backup/rollback. Tidak ada deletion. Pengujian pemasangan salinan Linux dicatat di `docs/continuity/S1A-2B-2-TEST_RESULTS.txt`. Detail path dan PIC ada manifest. `README.md` ditambah pointer panduan aktif; seluruh dokumen lama di bawah separator dipertahankan.
- Checklist: [x] gate PM S1A-2B-1; [x] plan/seed/CLI/script/config/index/readback/metadata dan test sources; [x] tes murni/race/vet; [ ] PM apply+full backend + build CLI; [ ] master dan live seed test PASS; [ ] validate-only; [ ] initialize final secara eksplisit dan CheckOnly READY; [ ] konfirmasi sebelum S1B. Jangan ganti `.env.keuangan` atau jalankan initializer legacy.

## 5. Panduan handover/aturan permanen

Baca bagian aktif `pengembangan.md`, `perbaikan.md`, keenam docs/continuity dan `docs/INITIALISASI_KEUANGAN_FINAL.md`. Rekonstruksi baseline + patch S1A-1 + S1A-2A + S1A-2B-1 + S1A-2B-2 hanya setelah PM mengonfirmasi apply; cek hash/file, bukti log. Jika belum konfirmasi READY, bantu selesaikan gate dulu. Next S1B, pecah lagi jika besar, jangan mulai otomatis. Semua A-E: satu ZIP per subpaket full changed/new original paths, no secret/data private/cache, ADD/UPDATE/DELETE eksplisit, update seluruh sejarah dokumen, before-after, aktual tes/limit, Windows path absolut, rollback, wait confirmation. S7 setelah stabil: diff baseline-final, paket Michael PM, Novi DE, Octavia DA, Elisabeth ML, Krisna App; review/test/kontribusi nyata dan atribusi AI; satu owner shared files, tidak fabrikasi histori. Deadline dosen 13 Des 2026 23:59 WIB. Tidak ada commit/push. ML growth rule bukan trained ML, DASI belum terpenuhi dan harus koordinasi dosen. Data pelengkap demo tetap transparan dan tidak diklaim sebagai fakta. Panduan langkah detail di `docs/INITIALISASI_KEUANGAN_FINAL.md`.


---

# ARSIP CHECKPOINT SEBELUMNYA (dipertahankan persis; status aktif di atas)

# Checkpoint aktif S1A-2B-1 — Repository final PG-003

Tanggal: 11 Desember 2026 (WIB). Rancangan PG-003 tetap berlaku. Bagian aktif ini mengoreksi status pengerjaan, bukan mengubah kesepakatan fitur. Seluruh isi dokumen sebelumnya di bawah separator dipertahankan byte demi byte. Jangan menafsirkan checklist historis sebagai status aktif.

## 1. Baseline dan gate yang sudah tercapai

- `HKBP bimbingan terakhir.zip` SHA-256 `5091f1f856a263f5b809186468103d97af5db20acd03c622d1f9c631684a257c`; 357 file original setelah normalisasi tiga ZIP app ke path `app/backend`, `app/frontend`, `app/analytics`. CRC semua empat arsip lulus. Tidak ada perubahan struktur folder.
- `HKBP_S1A-1_PATCH.zip` SHA-256 `7d4d7df9c6068ac32f307dbb0d3644061309d2bf1576e5cc1034e897cc94b7cf`; 26 file. PM telah menyatakan diterapkan; log Go1.25.6 Windows 23 tes domain, repository guard, full test dan build lulus.
- `HKBP_S1A-2A_PATCH.zip` SHA-256 `4b7172edd5f5942a61bbb2786f085a5ed456ebf548c3516f6d747c46490ff544`; 23 file. PM menyatakan semua file sudah direplace, memberikan log 35 tes utama + 4 subtes PASS (1.188s), 2 guard repository PASS (1.029s), `go test -count=1 ./...` semua package yang diuji ok (tanpa cache), `go build -o "$env:TEMP\hkbp-s1a-2a.exe" ./cmd` tanpa error. Dua error Set-Location berasal dari `$root` salah/kosong, bukan Go; gunakan path absolut pada awal setiap sesi. Tidak ada log live Mongo, browser, dry-run atau backup; tidak diklaim sudah diuji. Seluruh gate kode S1A-2A diterima untuk melanjutkan.
- Baseline pekerjaan direkonstruksi dari tiga ZIP tepat di atas: 378 file, bukan dari snapshot yang tidak diketahui atau kode alternatif. Semua payload patch terverifikasi; installer memeriksa checksum laptop. Source fisik laptop tidak diperiksa langsung.

## 2. Pembagian sprint dan status aktif

| Tahap | Status |
|---|---|
| S0 PG-003 | Disetujui |
| S1A-1 | PM applied + tes Windows lulus |
| S1A-2A | PM applied + tes Windows lulus |
| S1A-2B-1 | Repository engine final + adapter MongoDB, kode selesai, paket ini; tes inti lulus; tunggu PM apply, full build, BSON dan live Mongo |
| S1A-2B-2 | Initializer database final, master organisasi 34/858/3869, managed subset dua Huria, akun aman, metadata dan indeks organisasi; belum dimulai |
| S1B | API final, otorisasi, login dan onboarding, central-only, compatibility; belum dimulai |
| S2 | Seluruh UI Huria dan compatible cutover; belum dimulai |
| S3 | UI Pusat, Kelola Pelaporan, Kelola Wilayah, histori/notifikasi; belum dimulai |
| S4 | Import data nyata dan pelengkap, ETL, warehouse baru, DA/EDA dan visualisasi; belum dimulai |
| S5 | UI target tahunan dan rekomendasi pertumbuhan; eksperimen ML hanya jika layak dan disetujui; belum dimulai |
| S6 | QA, deployment, laporan, jurnal, GitHub code freeze; belum dimulai |
| S7 | Diff baseline-final, ZIP anggota, review/kontribusi nyata/PR, finalisasi repo; belum dimulai |

S1A-2B dibagi lagi karena perubahan durable storage dan seed organisasi sebaiknya diuji terpisah. Hanya 2B-1 diberikan sekarang. Jangan mulai 2B-2 sebelum PM mengonfirmasi. Jika 2B-2 terlalu besar, pecah lagi dengan gate yang sama. Deadline dosen Minggu 13 Desember 2026 23:59 WIB; jangan mengorbankan ketepatan bukti, pengujian dan integritas data. Risiko integrasi/deployment/DASI masih terbuka.

## 3. Kontrak storage yang diimplementasikan

- `FinalStore{DB: db}` di package existing `internal/repository/keuangan`, bukan folder versi baru. Menyediakan Create, Read, Commit, History, ReadVersion, EnsureIndexes. Terpisah dari Store legacy. DB final eksplisit `hkbp_keuangan_final_dev`, plus namespace test `hkbp_keuangan_final_test_<32 hex>`. Head `schemaVersion=huria-revisi-pg003-1`, `ruleset=PG-003`. Tidak ada koneksi, initializer, env baru, atau pengalihan otomatis dari konstruktor. Store legacy menolak namespace final, head bertanda final, dan state hierarki/fasilitas/approval/target termasuk ketika marker hilang. Nama DB lama `hkbp_keuangan_huria_dev` tidak dihapus atau diubah.
- Satu engine storage yang sama digunakan oleh adapter Mongo dan memory adapter pengujian deterministik. Memory adapter bukan MongoDB dan tidak membuktikan BSON atau driver. Driver menggunakan primary reads, acknowledged majority writes, immutable revision IDs random 128-bit, dan index `_id` bawaan. Index `(huriaId,key)` NON-UNIQUE pada collection revisi (karena histori), `(huriaId,version)` NON-UNIQUE pada audit. Jangan membuat unique pada logical key lintas revisi atau query seluruh collection sebagai transaksi.
- `Head` mempertahankan `_id`, `version`, `start`, `openingRef`, `refs`, `lastAudit`; menambah `schemaVersion` dan `ruleset`. `refs` mempunyai tepat 7 grup: `kategori_keuangan` key category ID; `laporan_mingguan` key `YYYY-MM-DD/PEMASUKAN|PENGELUARAN`; `rencana_bulanan` key `YYYY-MM/PENGELUARAN`; `penutupan_bulanan` key `YYYY-MM`; `pengaturan_fasilitas` key `facility`; `validasi_laporan_bulanan` key `YYYY-MM`; `target_tahunan_pusat` key tahun akhir siklus. `saldo_awal` disimpan sebagai openingRef. Dokumen revisi menggunakan `_id`, `huriaId`, `key`, `value`. Pengaturan fasilitas dipersist sebagai satu revision value array WeekRange (null/empty untuk OFF), bukan flag yang menghapus histori. Indexes() mencakup 7 collection refs + opening + audit; Heads menggunakan `_id`.
- `ApprovalRevision.value.approval` berisi MonthlyApproval snapshot (status, sequence, central-only rows, digest internal, waktu/aktor, reason); `value.reportRefs` memetakan key laporan pemasukan ke ID revisi asli. Pada accepted, refs harus sama dengan active head, digest diperiksa dengan canonical row ordering. Saat reopen, refs asli dipertahankan dan snapshot sebelumnya diverifikasi dari laporan lama, walau laporan aktif telah dikoreksi. Reapproval menghasilkan revision baru. Tidak ada penghitungan 55% kedua atau counter kas terpisah; hanya accepted aktif yang diakui administratif, bukan bukti bank.
- `TargetRevision.value.target` berisi AnnualTarget dan basis keputusan, `value.approvalRefs` memetakan bulan accepted pada kedua siklus basis ke ID approval revision saat penetapan. Saat approval kemudian dibuka kembali, target dan pin sebelumnya tetap; read memeriksa referensi target historis (owner/key/sequence/total/acceptedAt). Tidak ada training ML baru, tidak mengklaim growth formula sebagai ML. Scope nasional offline tetap ditunda. Rekomendasi B^2/A hanya dua siklus lengkap, manual jika data tidak cukup.
- Commit reload published head dan state, membandingkan versi + before-state aktual; next.Version harus before.Version+1, ID/start/opening/ruleset immutable. Menolak penghapusan keputusan dan >1 central decision per CAS. Untuk central action, replay domain operation terhadap state publikasi dan cocokkan seluruh hasil + audit actor/waktu/alasan, sehingga caller tidak bisa menyisipkan perubahan laporan/local sekaligus dengan approval. Action untuk API kelak: `central-approve`, `central-reopen`, `central-target`; audit.At dan waktu keputusan harus menggunakan timestamp UTC RFC3339Nano yang sama (server clock). Retry approval changed=false tidak boleh commit. Auth/RBAC masih wajib di S1B.
- Stage immutable changed entities, baca ulang revisi dan validasi snapshot/basis sebelum publish. Insert audit record dengan `before` head, previous audit ref, version, change. CAS ReplaceOne menggunakan _id+version+ruleset+schemaVersion+lastAudit. Hanya satu pemenang untuk edit versus approval. Kegagalan staging/readback/CAS meninggalkan head sebelumnya, kecuali hasil jaringan ambigu setelah server memproses CAS; untuk itu caller harus reload dan verifikasi sebelum retry. Orphan revision tidak dibaca dari active head, tidak dipurge otomatis. Tidak ada transaksi multi-document yang mensyaratkan replica set. Batas head BSON 8 MiB, revision/audit 12 MiB; jumlah uang agregat state dibatasi integer aman JS (9.007.199.254.740.991) secara konservatif untuk cegah overflow. Belum benchmark skala produksi; readback penuh dan histori pinned checks menambah biaya I/O, optimisasi kemudian. Mongo permissions dan autentikasi API tetap perlu.
- Read memvalidasi owner/key, missing/duplicate refs, aturan kategori/fasilitas, kalender/jenis/nominal, cash, snapshot approval dan basis target. Category/row parent ID dan fasilitas harus cocok; nama snapshot tetap independen dari nama kategori sekarang. History mengikuti rantai audit head, ReadVersion merekonstruksi versi tepat (bukan query as-of timestamp). Create hanya aggregate awal version 1 tanpa reports/plans/closed/approvals/targets/audit; seed historis/import harus menggunakan domain dan commit tervalidasi. Seeder belum dibuat. Jika create bertabrakan atau gagal staging, orphan mungkin tertinggal; initializer harus menolak DB berisi collection tak dikenal/partial dan tidak drop otomatis. Source provenance untuk data impor/pelengkap masih S4; jangan claim data generated actual.

## 4. Batas dan gate berikutnya

Belum ada database final atau akun yang dibuat. Tidak ada perubahan frontend, route API, ML, ETL, warehouse, data asli atau GitHub. Pusat transisi lama masih mengirim gross/local, jadi bukan final security contract. Aplikasi tetap menggunakan database lama sampai S1B/S2 kompatibel. Jangan jalankan initializer lama, ubah `.env.keuangan`, atau menghapus MongoDB. Pada S1A-2B-2 buat initializer final yang benar-benar isolated, master canonical + managed membership, dua akun awal dan Pusat dengan password prompt/bcrypt, metadata readiness/seed state, organization indexes, recovery partial seed eksplisit tanpa drop, baseline awal dari NewFinalFinance. Balige actual pemasukan 2023–2025 berasal dari Excel/warta; sumber nyata dan generated supplements untuk Simaremare Jae/2026/pengeluaran disimpan provenance internal, demonstrasi normal tetapi laporan penelitian transparan. Kasus nonfacility 100% dan transitori tetap hold/review, tidak dipaksa ke aturan biasa. Import data historis, ETL dan analitik S4; jangan menghasilkan approval histori palsu sebagai pembayaran nyata.

- [x] Catat bukti penerapan S1A-2A dari PM.
- [x] Implementasi repository engine final dan adapter Mongo.
- [x] Persist refs kategori, fasilitas, laporan, anggaran, penutupan, approval, target, opening, audit.
- [x] Uji core storage via adapter memory: 9 tes, domain regression 35 tes utama + 4 subtes; race/vet lulus.
- [ ] Uji full project Go 1.25.6 Windows, BSON round-trip, gate legacy baru, dan opt-in live MongoDB.
- [ ] PM konfirmasi penerapan; baru lanjut S1A-2B-2.

## 5. Bukti pengujian

Container Go 1.23.2: copy paket domain aktual + `revision_types.go`, `final_store_core.go`, `final_store_core_test.go` ke module isolasi sementara Go1.23.2 (tidak mengubah go.mod/sum proyek). 9/9 tes repository core; race coverage domain 83.9%, repository core 78.8%; `go vet ./...` modul isolasi exit 0. 35 tes domain yang sudah ada lulus kembali; fixture 1000 alokasi tetap diuji. Bukan coverage driver. Full repo `GOTOOLCHAIN=local go test -count=1 ./...` exit 1 karena go.mod requires >=1.25.6; download toolchain gagal DNS. Tidak ada mongod/driver dependencies tersedia. Test `TestFinalStorageBSON`, `TestFinalFieldsCannotUseLegacyStore`, dan `TestFinalMongoIntegration` tersedia tapi belum dieksekusi di container; driver compile, Windows installer, live Mongo, frontend build/browser belum diverifikasi. Detail `docs/continuity/S1A-2B-1-TEST_RESULTS.txt`. Jangan menjanjikan bebas error. Pengujian PM sebelumnya hanya membuktikan baseline 2A, bukan paket baru.

## 6. Panduan penerapan dan acceptance di Windows

Stop backend/frontend/analytics. Ekstrak patch di luar repo, misalnya `D:\HKBP_PATCH\HKBP_S1A-2B-1_PATCH`. Awali setiap sesi PowerShell dengan path absolut (jangan mengandalkan variabel sesi sebelumnya):

```powershell
$root = 'D:\Semester 5\WEEK 6\Proyek\HKBP'
$patch = 'D:\HKBP_PATCH\HKBP_S1A-2B-1_PATCH'
Set-Location -LiteralPath $root
Test-Path (Join-Path $root 'app\backend\go.mod')
python (Join-Path $patch 'scripts\apply_hkbp_s1a_2b_1.py') --project-root $root
# Hanya jika DRY-RUN OK:
python (Join-Path $patch 'scripts\apply_hkbp_s1a_2b_1.py') --project-root $root --apply
Set-Location -LiteralPath (Join-Path $root 'app\backend')
go version
go test -count=1 -v ./internal/domain/keuangan
go test -count=1 -v ./internal/repository/keuangan -run 'Test(FinalStorage|FinalRuleset|CentralState|FinalFields)'
go test -count=1 ./...
go build -o "$env:TEMP\hkbp-s1a-2b-1.exe" ./cmd
```

Khusus live Mongo test: pastikan MongoDB Server lokal running (Compass bukan server), URI lokal dan hak membuat/drop database uji. Tidak menggunakan DB dev lama atau final dev. Test memilih nama acak baru, memeriksa kosong, cleanup hanya DB acak tersebut. `SKIP` bukan PASS live.

```powershell
$root = 'D:\Semester 5\WEEK 6\Proyek\HKBP'
Set-Location -LiteralPath (Join-Path $root 'app\backend')
$env:HKBP_FINAL_TEST_MONGO_URI = 'mongodb://127.0.0.1:27017'
try {
    go test -count=1 -v -timeout=5m ./internal/repository/keuangan -run '^TestFinalMongoIntegration$'
} finally {
    Remove-Item Env:HKBP_FINAL_TEST_MONGO_URI -ErrorAction SilentlyContinue
}
Set-Location -LiteralPath $root
```

Jangan menaruh URI bercredential di chat/GitHub; jika Mongo lokal butuh auth, gunakan konfigurasi lokal aman. Jalankan smoke aplikasi lama dari root dengan `scripts/start_backend.ps1`, `scripts/start_frontend.ps1` jika perlu. Tidak ada perubahan tampilan. Untuk rollback, hentikan aplikasi dan pakai script yang sama `--project-root $root --rollback 'PATH_BACKUP'` (backup dari installer). Installer menolak baseline konflik dan rollback jika file sudah berubah. Tidak mengubah DB. Simpan log test Windows dan hasil live. Jika ada error, stop, kirim error lengkap tanpa password; jangan lanjut ke paket lain.

## 7. Ketentuan permanen, Git dan handoff

Semua A–E tetap berlaku: satu ZIP setiap subpaket, hanya complete ADD/UPDATE, path asli, DELETE eksplisit, no placeholder/cache/credentials/private datasets, checksum/dry-run/backup/rollback, update pengembangan.md + perbaikan.md + enam continuity docs dengan sejarah. Tunggu konfirmasi per paket. Jika scope terlalu besar pecah lagi (2B-1/2B-2 sekarang). Setelah sistem stabil, buat diff baseline-final, bagi ZIP terpisah menurut role Michael PM, Novi DE, Octavia DA, Elisabeth ML, Krisna App; tentukan satu pemilik file bersama, review/test/kontribusi nyata dan atribusi AI sesuai aturan. Jangan fabrikasi commit atau bukti. Jangan commit `.env`, `.env.keuangan`, hierarchy.json privat, Excel asli, DB lokal, exports, cache/deps, backup/ZIP/exe; jangan abaikan seluruh models/data yang diwajibkan. Tidak ada push/commit pada checkpoint ini. Deadline 13 Desember 23:59 WIB.

## 8. Prompt handover jika chat berganti

Baca bagian aktif terbaru pengembangan.md, perbaikan.md, dan docs/continuity/HKBP_MASTER_CONTEXT.md, PROGRESS_TRACKER.md, DECISION_LOG.md, CHANGELOG.md, ROADMAP.md, AUDIT_EVIDENCE.md. Verifikasi ZIP source terbaru yang benar-benar applied atau rekonstruksi dari baseline `HKBP bimbingan terakhir.zip` + S1A-1 + S1A-2A + S1A-2B-1 setelah PM menyatakan berhasil. Periksa manifest dan log Windows, jangan asumsi semua patch terpasang. Pahami PG-003 (8 menu Huria, 7 Pusat, central 55% only, fasilitas default OFF 100% lokal, anggaran expense-only, approval bulanan, target Des-Nov growth bukan ML, hierarchy canonical, dua akun awal). Tahap 2B-1 repository engine sudah dibuat; live Mongo/driver test menunggu bukti PM. Tahap berikutnya 2B-2 initializer isolated, bukan S1B langsung. Jangan membuat folder v2, jangan mengubah DB lama. Gunakan instruksi A-E, satu ZIP changed-only, sejarah dokumen utuh. Jika belum ada bukti penerapan, bantu selesaikan gate dahulu. Baca dokumen lama sebagai arsip, bukan keputusan terbaru. Jangan mengarang test, hasil ML, data nyata, atau kontribusi.

## 9. Daftar file dan perbandingan sebelum/sesudah

| Aksi | Path |
|---|---|
| ADD | `app/backend/internal/repository/keuangan/revision_types.go` |
| ADD | `app/backend/internal/repository/keuangan/final_store.go` |
| ADD | `app/backend/internal/repository/keuangan/final_store_core.go` |
| ADD | `app/backend/internal/repository/keuangan/final_store_core_test.go` |
| ADD | `app/backend/internal/repository/keuangan/final_store_mongo_test.go` |
| UPDATE | `app/backend/internal/repository/keuangan/store.go` |
| UPDATE | `app/backend/internal/repository/keuangan/store_gate_test.go` |
| UPDATE | `docs/ARSITEKTUR_KEUANGAN_HURIA.md` |
| UPDATE | `docs/DATA_DICTIONARY_KEUANGAN.md` |
| UPDATE | `docs/continuity/HKBP_MASTER_CONTEXT.md` |
| UPDATE | `docs/continuity/PROGRESS_TRACKER.md` |
| UPDATE | `docs/continuity/DECISION_LOG.md` |
| UPDATE | `docs/continuity/CHANGELOG.md` |
| UPDATE | `docs/continuity/ROADMAP.md` |
| UPDATE | `docs/continuity/AUDIT_EVIDENCE.md` |
| UPDATE | `pengembangan.md` |
| UPDATE | `perbaikan.md` |
| ADD | `scripts/apply_hkbp_s1a_2b_1.py` |
| ADD | `docs/continuity/S1A-2B-1-MANIFEST.csv` |
| ADD | `docs/continuity/S1A-2B-1-TEST_RESULTS.txt` |

Total 20 file: 8 ADD, 12 UPDATE, 0 DELETE. Tidak ada folder yang perlu dihapus. Semua path relatif tetap pada proyek asli.

| Sebelum | Sesudah paket ini |
|---|---|
| Head/store legacy tidak dapat menyimpan state PG-003 | FinalStore tersedia secara opt-in, legacy tetap terpisah |
| FacilityPeriods/approval/target hanya domain | Kontrak persistence typed immutable revisions dan pins tersedia |
| Approval digest domain | Digest + exact stored report revision references |
| Target basis nominal dan sequence | Ditambah exact accepted approval revision references |
| Belum ada read historical head final | ReadVersion mengikuti audit chain |
| Belum ada pengujian storage final | 9 core tests, driver/BSON/live test disediakan |
| Belum ada initializer final | Tetap pending S1A-2B-2 |

Artefak tes dan manifest menggunakan relative paths. Self-hash manifest tidak diisikan karena circular; ZIP hash diberikan saat delivery.


---

# ARSIP CHECKPOINT SEBELUMNYA (bukan status aktif)

# PERBAIKAN HKBP — S1A-2A (checkpoint aktif, 11 Desember 2026)

**Status:** S1A-1 penerapan terkonfirmasi PM, S1A-2A domain selesai dan diuji di container, belum diterapkan. Paket 2A sengaja terisolasi agar storage dan initializer dapat diuji sebagai paket 2B tanpa cutover prematur.

## 1. Baseline dan hasil PM

Baseline awal `HKBP bimbingan terakhir.zip`: SHA256 `5091f1f856a263f5b809186468103d97af5db20acd03c622d1f9c631684a257c`. CRC ZIP luar + 3 ZIP app lulus; 357 file source/payload asli dibanding byte-per-byte dengan rekonstruksi S1A-1, 0 selisih. Patch S1A-1: SHA256 `7d4d7df9c6068ac32f307dbb0d3644061309d2bf1576e5cc1034e897cc94b7cf`, 26 path diverifikasi terhadap manifest dan diterapkan ke rekonstruksi lokal. Dokumen PG-003/addendum dipertahankan utuh. Ini rekonstruksi baseline yang telah dikonfirmasi PM, bukan snapshot langsung disk Windows PM; dry-run hash wajib jika ada edit lokal lain.

**Bukti dari PM, bukan tes container:** `go version go1.25.6 windows/amd64`; `go test -count=1 -v ./internal/domain/keuangan`: 23/23 PASS, 1.170s; `go test -count=1 ./internal/repository/keuangan -run TestFinalRulesetCannotUseLegacyStore`: ok 1.028s; `go test ./...`: semua package dengan tes ok (sebagian cached, domain 1.152s, handler/keuangan 1.027s, repository/keuangan 1.029s); `go build -o "$env:TEMP\hkbp-s1a-1.exe" ./cmd`: prompt kembali tanpa error. PM menyatakan sudah menerapkan dan meminta lanjut. Tidak ada log live MongoDB, smoke browser, dry-run atau backup pada pesan ini; jangan mengklaim pengujian tersebut. Gate penerimaan S1A-1 code/test/build dipenuhi menurut log pengguna; validasi hash target laptop tetap dilakukan oleh installer S1A-2A.

## 2. Roadmap/checklist

| Paket | Status aktual |
|---|---|
| S0 | PG-003 disetujui |
| S1A-1 | Diterapkan menurut PM; domain, guard repo, full test dan build lulus berdasarkan log Windows PM |
| S1A-2A | Domain Kelola Pelaporan dan Target selesai dalam cakupan paket; tes terisolasi lulus; menunggu pemasangan PM |
| S1A-2B | Berikutnya: persistence final, schema/index, isolated seeder/initializer MongoDB baru, pengujian round-trip/CAS; jangan mulai sebelum konfirmasi |
| S1B | API final, otorisasi, onboarding, compatibility; belum dimulai |
| S2 | Workspace Huria, cutover hanya jika kompatibel; belum dimulai |
| S3 | Workspace Pusat, approval dan notifikasi committed; belum dimulai |
| S4 | Data engineering, impor nyata/pelengkap, ETL/DW, analytics; belum dimulai |
| S5 | UI target tahunan, rekomendasi, histori; eksperimen DASI bila disetujui; belum dimulai |
| S6 | QA, deployment, dokumen akademik; belum dimulai |
| S7 | Diff baseline-final, handoff ZIP per role, review, integrasi Git; belum dimulai |

- [x] Audit ulang baseline + patch S1A-1.
- [x] Catat bukti PM full Go test/build S1A-1.
- [x] Domain proyeksi central-only dan status bulanan.
- [x] Approval snapshot/version/token, retry no-op, lock income, reopen/reapproval.
- [x] Target Des-Nov, growth, manual decision, basis immutable, achievement.
- [x] Uji domain baru dan regression lama, race, vet, coverage.
- [x] Perluas gate store legacy; test repo disediakan, belum dieksekusi di container.
- [ ] PM dry-run, apply, full test/build S1A-2A dan smoke legacy.
- [ ] S1A-2B: schema/persist/initializer MongoDB final, round-trip/CAS.
- [ ] S1B–S7: lanjut sesuai roadmap; tidak ada fitur web/DB final diklaim aktif.

## 3. Perubahan teknis, DB, dan aturan

## Kontrak domain S1A-2A (aktif hanya pada `PG-003`)

- `ReviewCentralMonth(month, now)` menghitung expected Sundays >= start, proyeksi central-only dari revisi pemasukan aktif; `NOT_APPLICABLE`, `NOT_REPORTED`, `PENDING`, `READY`, `ACCEPTED`, `REOPENED`. Minggu tanpa laporan mempunyai central null, laporan nol memiliki nilai 0; status tepat waktu dihitung terpisah. Bulan harus telah selesai WIB dan semua minggu pemasukan expected ada agar approve. Pengeluaran dan tutup bulan lokal tidak menjadi prasyarat approve. Bulan onboarding parsial boleh diterima sesuai expected, tetapi bukan bulan kalender penuh untuk rekomendasi tahunan.
- `CentralRow` allow-list id/nama/group/parent/amount (amount = central). Fasilitas tidak dikirim; tidak mengirim bruto, local, kas, pengeluaran, target lokal, digest internal atau aktor Pusat. Domain mengecek rekonsiliasi alokasi dengan salinan `Allocate`, tetapi output memakai central yang sudah dihitung, bukan 55% ulang. `HuriaAcceptance` hanya status, bulan, sequence dan acceptedAt; notifikasi dan auth belum diaktifkan. `Finance.Approvals` dan `Finance.Targets` disembunyikan dari JSON Finance.
- `ApproveCentralMonth(month, expectedVersion, token, actor, now)` memerlukan review siap, versi head dan token cocok. Snapshot central rows/total/tanggal/aktor/sequence plus digest laporan penuh internal. Token dibentuk dari proyeksi aman + identitas/version/sequence, bukan password/auth atau hash yang mengungkap field privat. Retry token dan versi asal yang sama pada approval aktif mengembalikan `changed=false` (jangan commit lagi). `ErrCentralConflict` dipetakan ke 409 nanti di service. Snapshot aktif diverifikasi terhadap laporan aktif; korupsi/duplikat ditolak, bukan diperbaiki diam-diam.
- `SaveReport` dan `CancelReport` menolak perubahan pemasukan pada bulan accepted (`ErrIncomeApproved`); ruleset legacy tetap berlaku. `ReopenCentralMonth` memerlukan expectedVersion dan alasan, increment sequence, menyimpan snapshot lama dalam state REOPENED namun tidak mengakui penerimaan tersebut. Reapprove menghasilkan satu snapshot aktif yang baru. `RecognizedCentral` menjumlahkan approval aktif satu kali; tidak ada counter kas bank atau transfer. Koreksi pemasukan yang juga telah ditutup lokal membutuhkan reopen lokal terpisah. Tidak mengubah kas Huria karena approve/reopen Pusat. Perubahan kategori/histori S1A-1 tetap dipertahankan.
- `AnnualActual(endYear, now)` mengagregasi 12 bulan Desember tahun sebelumnya sampai November tahun akhir, hanya accepted; actual null bila belum ada, coverage/fullMonths/complete terpisah. `RecommendAnnualTarget` memakai A=endYear-2 dan B=endYear-1 saja, keduanya 12 bulan kalender lengkap. `GrowthMethod=PERTUMBUHAN_HISTORIS_V1_BUKAN_ML`; saran B^2/A, rounded half-up satu rupiah dengan math/big (bukan float money). Delta/percent diberikan saat sah, A=0 atau incomplete tidak memberi saran; B=0 dapat saran nol, penurunan diberi konteks, growth >=100% diberi warning, tidak auto menetapkan cap bisnis. Batas target/saran teknis 9.007.199.254.740.991 rupiah (integer aman JS). Jika melampaui batas, manual. Seluruh contoh/fixture adalah data pengujian, bukan hasil asli gereja.
- `SetAnnualTarget(endYear, amount, expectedVersion, actor, reason, now)` hanya final, satu target aktif/Huria/siklus, sequence dan basis keputusan (A/B months dengan accepted amount/sequence/acceptedAt, coverage, asOf, method, saran). Alasan wajib saat manual, override atau revisi. Pilihan teknis: siklus tidak boleh seluruhnya sebelum onboarding, maksimal siklus berjalan+1; target historis boleh dicatat dengan waktu penetapan sekarang, tidak dibackdate. `TargetProgress` memakai aktual accepted terkini; gap = target-aktual, attainment N/A tanpa aktual atau target positif. Target final dan basis tersimpan tidak ikut berubah ketika approval dibuka kembali. Rekap historis dari head sekarang bukan backtest as-of masa lalu; untuk itu perlu load revision head historis. Tidak ada training atau klaim ML baru.
- Semua metode keputusan Pusat adalah domain methods terpisah dari `ApplyChange` generik Huria. Domain belum merupakan boundary otorisasi; S1B wajib memeriksa role/scope dan menggunakan jam server. Domain tidak menaikkan version sendiri; service harus Clone -> mutate -> increment Version -> CAS. `Clone` dan projection menyalin snapshot/target basis agar consumer tidak mengubah keputusan tersimpan.

## Batas integrasi dan kontrak S1A-2B (belum diimplementasikan)

1. Database baru terisolasi `hkbp_keuangan_final_dev`; `hkbp_keuangan_huria_dev` tetap aktif dan tidak dihapus. Store legacy menolak ruleset/interval/approval/target (termasuk ketika flag ruleset hilang), tidak boleh memotong field. Jangan menjalankan initializer lama atau mengganti env pada paket ini.
2. Reuse `internal/repository/keuangan`, struktur collection lama dan head CAS. Tambah `ruleset`, `facilityPeriods` dan ref map approval bulan (`validasi_laporan_bulanan`, key YYYY-MM), target (`target_tahunan_pusat`, key tahun akhir). Physical names masih usulan sampai kode S1A-2B. Approval revision memuat daftar referensi report revision IDs aktual dari head yang ditinjau; domain digest bukan pengganti ref Mongo. Target basis pin approval revision IDs/sequence. Keep old revision/audit chain; reopened/new approval adalah revision baru, bukan overwrite revision lama. CAS publish bersama report/approval/target pada head yang sama, race edit vs approve harus satu pemenang. Tidak membaca semua dokumen revision sebagai transaksi.
3. Validate identity, schema, source provenance, one canonical hierarchy dan managed subset. Seeder baru aman/idempotent; hanya database nama final yang eksplisit, jangan drop lama, password prompt/hash dan no credentials in patch. Import real Balige dan supplements direncanakan S4; seed demo yang dipakai wajib provenance internal dan disclosure penelitian. Jangan klaim nominal demo sebagai data nyata atau approval bank.
4. Gate round-trip domain fields dan approval/target basis, concurrent CAS tests, failure staging/orphan safe, idempotent approval retry, rejection on legacy DB, init isolated, master/profile/auth consistency. S1B menambah projection endpoints 55%-only, hak akses, status/readiness, scope managed dan error codes. S2/S3 baru aktif UI dan notifikasi. ETL/warehouse membaca active approved refs, bukan riwayat ganda. Tidak ada perubahan endpoint, DB, schema fisik, data sumber atau UI pada S1A-2A; API Pusat transisi lama masih berisi gross/local dan bukan kontrak final.


## 4. File terdampak

| Aksi | Path |
|---|---|
| ADD | `app/backend/internal/domain/keuangan/central_reporting.go` |
| ADD | `app/backend/internal/domain/keuangan/central_reporting_test.go` |
| ADD | `app/backend/internal/domain/keuangan/central_target.go` |
| ADD | `app/backend/internal/domain/keuangan/central_target_test.go` |
| UPDATE | `app/backend/internal/domain/keuangan/types.go` |
| UPDATE | `app/backend/internal/domain/keuangan/commands.go` |
| UPDATE | `app/backend/internal/domain/keuangan/report.go` |
| UPDATE | `app/backend/internal/domain/keuangan/management.go` |
| UPDATE | `app/backend/internal/repository/keuangan/store.go` |
| UPDATE | `app/backend/internal/repository/keuangan/store_gate_test.go` |
| UPDATE | `docs/ARSITEKTUR_KEUANGAN_HURIA.md` |
| UPDATE | `docs/DATA_DICTIONARY_KEUANGAN.md` |
| UPDATE | `docs/continuity/HKBP_MASTER_CONTEXT.md` |
| UPDATE | `docs/continuity/PROGRESS_TRACKER.md` |
| UPDATE | `docs/continuity/DECISION_LOG.md` |
| UPDATE | `docs/continuity/CHANGELOG.md` |
| UPDATE | `docs/continuity/ROADMAP.md` |
| UPDATE | `docs/continuity/AUDIT_EVIDENCE.md` |
| UPDATE | `pengembangan.md` |
| UPDATE | `perbaikan.md` |
| ADD | `scripts/apply_hkbp_s1a_2a.py` |
| ADD | `docs/continuity/S1A-2A-MANIFEST.csv` |
| ADD | `docs/continuity/S1A-2A-TEST_RESULTS.txt` |

7 ADD / 16 UPDATE / 0 DELETE. Tidak mengirim ulang file unchanged, data privat, credentials, dependency/cache/binary. Manifest adalah sumber path dan hash (hash diri manifest kosong secara desain). Hash aktual disk Windows belum diverifikasi, installer menolak konflik.

## 5. Bukti tes aktual

Container Go1.23.2: `GO111MODULE=off GOTOOLCHAIN=local go test -count=1 -v .` pada domain: 35/35 main tests + 4 subtests PASS (23 lama, 12 baru). `go test -race -coverprofile=...`: PASS 83,9% statements. `go vet .`: exit 0. Seed legacy fixture H-1657 reports304 plans72 closed34 cash71261314 reserved2955588; H-520 reports303 plans72 closed34 cash36921454 reserved2523573, sama dengan S1A-1 log PM; bukan hasil DB live. Full module `GOTOOLCHAIN=local go test ./...` gagal prerequisite Go>=1.25.6, bukan kegagalan unit test domain; repository guard baru, build, live Mongo, API, UI, ETL dan deployment belum diuji. Tes version conflict domain meniru kenaikan version CAS, bukan uji race Mongo. Bukti detail di TEST_RESULTS. Installer diuji di Linux, belum di Windows.

## 6. Panduan penerapan Windows (jangan ganti database)

1. Hentikan backend/frontend/analytics dengan Ctrl+C. Jangan drop/reset Mongo atau ubah `.env.keuangan`. Simpan backup source/DB seperti biasa. Ekstrak `HKBP_S1A-2A_PATCH.zip` ke luar project, mis. `D:\HKBP_PATCH\HKBP_S1A-2A_PATCH`.
2. Buka terminal di root HKBP. `$root = (Get-Location).Path`; `$patch = 'D:\HKBP_PATCH\HKBP_S1A-2A_PATCH'` (sesuaikan). `git status`; `python --version` (>=3.9).
3. `python (Join-Path $patch 'scripts/apply_hkbp_s1a_2a.py') --project-root $root` -> DRY-RUN OK. Jika KONFLIK BASELINE, berhenti, kirim hasil terminal; jangan force. Jika cocok, ulang dengan `--apply`. Simpan path backup yang dicetak. Semua file adalah complete replacements; hanya gunakan isi root patch, tidak menambah folder versi di dalam repo.
4. `Set-Location "$root\app\backend"`; `go version`; `go test -count=1 -v ./internal/domain/keuangan` (35 main + 4 subtes); `go test -count=1 -v ./internal/repository/keuangan -run 'Test(FinalRulesetCannotUseLegacyStore|CentralStateCannotUseLegacyStore)'`; `go test -count=1 ./...`; `go build -o "$env:TEMP\hkbp-s1a-2a.exe" ./cmd`; `Set-Location $root`.
5. Jalankan `./scripts/start_backend.ps1` dan `./scripts/start_frontend.ps1` dari root di terminal terpisah jika ingin smoke legacy. Tidak ada menu Pusat baru/DB baru yang diharapkan. Jangan lakukan uji mutasi pada data nyata. API transisi lama masih bukan final; jangan deploy produksi dengan kontrak lama.
6. Rollback bila perlu: stop layanan, `python (Join-Path $patch 'scripts/apply_hkbp_s1a_2a.py') --project-root $root --rollback 'PATH_BACKUP'`. Tidak mengubah DB. Rollback menolak file yang telah diubah setelah patch. Jangan rollback jika subpaket selanjutnya sudah terpasang tanpa audit.
7. Kirim log penerapan, full test dan build. Baru lanjut S1A-2B setelah konfirmasi PM.

## 7. GitHub/handoff

Tetap lokal sampai stabil. Seluruh aturan A–E dan pembagian 5 role pada pengembangan.md berlaku. Jangan commit `.env*` aktual (contoh env tanpa rahasia boleh), `data/local/hierarchy.json`, Excel privat, backup, `data/processed/warehouse_keuangan.db`, `data/exports/`, `node_modules/`, `.venv/`, `dist/`, cache, exe, ZIP. `.gitignore` S1A-1 tetap berlaku. Periksa `git ls-files`; tidak ada Git operation pada paket ini. Peran owner manifest hanya usulan handoff, bukan klaim siapa yang menulis kode. S1A-2A tidak mengganti dataset atau membuat approval/target sungguhan.

## 8. Next gate

S1A-2B menyelesaikan schema head+revision final, refs approval/target, storage round-trip, init database baru, seeder minimal, test Mongo standalone, provenance. DB lama tetap utuh. Apabila perlu subpaket lanjutan, satu ZIP per paket dan tunggu konfirmasi. Tidak memulai S1B atau UI lebih dulu.


---

# ARSIP CHECKPOINT SEBELUMNYA (UTUH)

# PERBAIKAN HKBP — LOG IMPLEMENTASI

**Checkpoint aktif: S1A-1 / PG-003 — 11 Desember 2026**  
**Status:** paket pertama dibuat dan diuji pada domain; menunggu PM menerapkan dan mengonfirmasi. Belum cutover, belum ada database baru aktif.  
**Baseline:** `HKBP bimbingan terakhir.zip`, identik `HKBP1.zip`, SHA-256 `5091f1f856a263f5b809186468103d97af5db20acd03c622d1f9c631684a257c`. Empat ZIP (luar + backend/frontend/analytics) CRC lulus; 74/131/102 file nested. Struktur root dipertahankan. Dokumen sebelumnya `pengembangan.md` PG-003 SHA-256 `f7223753ccf92b8c10066c7e1d029f40a7395d241557f55c3705534826043774` dipertahankan utuh setelah addendum aktif.

**Baca bersama:** `pengembangan.md`, `docs/continuity/S1A-1-MANIFEST.csv`, `docs/continuity/S1A-1-TEST_RESULTS.txt`. Riwayat enam dokumen kontinuitas CTX012 dipertahankan sebagai arsip; kondisi terbaru di addendum dan PG-003, bukan baseline HKBP3 lama. Tidak ada `perbaikan.md` pada baseline ZIP. Jika PM punya versi lokal lain, jangan timpa tanpa penggabungan histori.

## 1. Roadmap dan batas paket

- [x] S0 — rancangan PG-003 disetujui PM.
- [x] S1A-1 — kode domain final dalam package existing; 23 tes domain lulus secara terisolasi.
- [ ] S1A-1 — pemasangan PM, full Go test dan smoke test legacy; belum dikonfirmasi.
- [ ] S1A-2 — domain approval bulanan, target tahunan, storage revisi, schema/index/seeder/initializer MongoDB baru; pecah lagi bila terlalu besar. Mulai hanya setelah konfirmasi PM.
- [ ] S1B — API final, scope 55%-only, autentikasi/onboarding, integrasi; pengujian live.
- [ ] S2 — Huria 8 menu, kategori/subkategori, fasilitas, Anggaran, compact filters, status persetujuan, KPI dan ekspor; cutover hanya setelah kontrak lengkap kompatibel.
- [ ] S3 — Pusat 7 menu, navigasi, generate akun, validasi bulanan, notifikasi, histori.
- [ ] S4 — import tervalidasi, data pelengkap berprovenance, ETL/DW, EDA, KPI, 12 grafik, drill-down/cross-filter, storytelling.
- [ ] S5 — target Des–Nov, rekomendasi historis, monitoring target; eksperimen ML nasional ditunda sesuai PG-003, konfirmasi kewajiban DASI.
- [ ] S6 — QA, deployment publik, uji pengguna, laporan/jurnal, dokumen akademik.
- [ ] S7 — bandingkan baseline awal vs final, manifest pemilik file, ZIP per role, review nyata, commit/PR dan code freeze sebelum 13 Desember 2026 23.59 WIB.

## 2. Pekerjaan yang dilakukan

| No | Perubahan | Bukti |
|---|---|---|
| 1 | Verifikasi ZIP baseline asli, baca PG-003, inspeksi domain/store/handler dan script initialize | SHA-256, CRC, source langsung |
| 2 | `Ruleset=PG-003` hanya melalui `NewFinalFinance`, master default 17 entri (13 biasa, 4 fasilitas) | Tes defaults/per-Huria, tanpa transaksi dan tanpa akun |
| 3 | Parent dan subkategori dua tingkat opsional; parent subtotal; nama dan ID valid per scope; tolak parent beda jenis/modul, anak tingkat 3, kategori khusus yang dikenal pada modul biasa | Tes hierarchy, transition, validation |
| 4 | `FacilityPeriods` default kosong/OFF, toggle per Huria, interval efektif minggu, subkategori fasilitas fixed, tidak menulis ulang histori | Tes on/off/reactivation/correction |
| 5 | Ordinary 55% central dengan largest remainder existing; facility 100% local terpisah; snapshot alokasi server | Tes nilai Rp10 jt + Rp2 jt, 1000 skenario angka deterministik |
| 6 | Expense-only `SavePlan` dan `CancelPlan`, `TargetEstimates` final kosong; reserve/available, close/reopen existing | Tes kas, reserve, closing dan penolakan target lokal |
| 7 | Snapshot parent/name/group/flag dan interval kategori aktif; reaktivasi tidak mengisi gap; firstSaved tetap dipertahankan oleh SaveReport | Tes sejarah dan koreksi |
| 8 | Perintah domain kategori/subkategori, toggle, inline dan reaktivasi; batch rollback in-memory jika gagal | Tes atomicity; belum endpoint API |
| 9 | Store lama menolak aggregate final (guard Create/Commit); test guard tersedia, belum dijalankan karena toolchain | Source dan test, bukan uji Mongo |
| 10 | .gitignore konfigurasi keuangan, master privat, DW dan ekspor; contoh env/model tetap boleh dilacak | git check-ignore disposable repo |
| 11 | Panduan dan installer dry-run berbasis manifest, backup di luar repo, rollback terkontrol | Lihat log installer dalam TEST_RESULTS |

## 3. Aturan bisnis dan keputusan teknis

- Tidak memodifikasi `SeedFinance` atau memindahkan `cmd/main.go`/router ke DB baru. Kode yang berjalan masih legacy. `NewFinalFinance` adalah domain constructor final, bukan script create database. Gerbang store mencegah state final dipersist ke head yang belum menyimpan Ruleset/interval. Tidak ada perubahan fisik MongoDB, collection, index, data maupun konfigurasi aktif pada S1A-1.
- Nama usulan database baru `hkbp_keuangan_final_dev`; database existing `hkbp_keuangan_huria_dev` dipertahankan. S1A-2 mendefinisikan schema fisik dan isolasi, bukan reuse data lama tanpa validasi.
- Tanggal efektif adalah Minggu akhir pekan WIB. Toggle fasilitas berlaku pada minggu berjalan yang belum final, toggle berulang dalam minggu dikonsolidasikan. Bila OFF, input baru fasilitas ditolak; koreksi historis mempertahankan snapshot baris yang sudah tercatat. Penonaktifan kategori individual berlaku Minggu berikutnya, aktivasi kembali menyimpan interval lama/gap.
- Leaf biasa dapat langsung dicatat. Induk yang memiliki anak tidak menjadi baris input lagi; setelah semua anak nonaktif tetap subtotal. Bila direct leaf sebelumnya digunakan, anak baru tidak berlaku surut ke baris historis. Transisi induk pengeluaran lama dilakukan pada minggu pertama bulan dan ditolak bila sudah ada rencana induk yang bertentangan. Ini keputusan konservatif untuk mencegah reserve ganda; perbaikan UI/ETL hierarki menunggu paket berikutnya.
- Perintah input nominal hanya ID dan amount/checked. Facility flag dan label hierarki berasal dari master/snapshot. Ordinary rounding tie-break ID stabil. Default master merupakan contoh awal, dapat diperluas per gereja; bukan aturan resmi klasifikasi HKBP. Transitori/nonfasilitas 100% historis masih harus ditinjau; tidak dipaksa ke fasilitas atau 55%.
- Untuk data presentasi kelak, asal data asli vs pelengkap tetap disimpan internal dan konteks demonstrasi/riset dijelaskan. Tidak ada data Balige, Simaremare atau histori approval yang dibuat/import pada paket ini.
- Cakupan API existing Pusat masih dapat memuat bruto/local dan belum mempunyai approval; S1B harus menutupnya. Jangan deploy sistem lama sebagai PG-003 final.

## 4. Hasil pengujian aktual

| Pengujian | Hasil |
|---|---|
| Baseline domain Go (standard library, GO111MODULE=off) | 14/14 lulus |
| Patch domain Go | 23/23 lulus (14 lama + 9 baru) |
| Randomized property scenarios, seed 42 | 1.000/1.000 dalam satu test |
| Race + statement coverage domain | Exit 0; 82,6% |
| go vet domain | Exit 0, tanpa diagnostic |
| Legacy seed fixture | 2 Huria, jumlah reports/plans/closed dan cash/reserved identik dengan baseline |
| Git ignore checks | 4 protected paths ignored; 4 example/model paths unignored |
| Full `go test ./...` | Terhalang Go1.23.2 vs module 1.25.6; exit 1; bukan bukti error source |
| Installer pada salinan baseline | 7/7 skenario lulus: dry run, apply, idempotensi, rollback, konflik, PG-003 belum ada, payload rusak |
| Store guard test | Ditulis, belum dijalankan karena full toolchain |
| MongoDB live, API, frontend build/browser, ETL, ML | Belum diuji; tidak diubah pada paket ini |
| Database/data/GitHub | Tidak dimodifikasi |

Bukti detail di `docs/continuity/S1A-1-TEST_RESULTS.txt`. Tidak mengubah go.mod/go.sum, tidak menurunkan versi Go agar tes penuh tampak lulus. Installer diuji pada salinan baseline, bukan PC PM.

## 5. Langkah update dan acceptance PM

1. Stop backend/frontend/analytics. Jalankan `git status` dari root proyek, simpan perubahan lokal dan backup. Jangan drop DB lama atau menjalankan script initializer lama.
2. Ekstrak ZIP ke folder terpisah di luar repo. Root ZIP berisi `app`, `docs`, `scripts`, `.gitignore`, `pengembangan.md`, `perbaikan.md`; jangan membuat folder versi di dalam proyek.
3. Pada PowerShell dari root repo, simpan `$root=(Get-Location).Path`; sesuaikan `$patch` dengan folder ekstrak. Python 3.9+ (venv yang sudah ada bisa dipakai). Jalankan `python (Join-Path $patch 'scripts/apply_hkbp_s1a_1.py') --project-root $root` tanpa `--apply`. Jika KONFLIK BASELINE, berhenti, jangan force; kirim pesan dan source terkait. File identik dilewati. `pengembangan.md` dapat belum ada atau harus cocok PG-003. File ADD yang berbeda ditolak untuk melindungi histori.
4. Jika `DRY-RUN OK`, jalankan perintah sama dengan `--apply`. Catat path backup yang dicetak. Tidak ada DELETE dalam paket. Installer hanya menyalin file manifest. Alternatif copy manual hanya setelah hash preflight berhasil dan backup dibuat.
5. Dari root repo: `Push-Location .\app\backend`; `go version`; `go test -count=1 -v ./internal/domain/keuangan`; `go test -count=1 ./internal/repository/keuangan -run TestFinalRulesetCannotUseLegacyStore`; `go test ./...`; `go build -o "$env:TEMP\hkbp-s1a-1.exe" ./cmd`; `Pop-Location`. Gunakan Go yang sesuai go.mod (1.25.6 atau kompatibel). Jangan commit hasil build. Jika ada error, jangan lanjut paket berikutnya.
6. Jalankan kembali server lama melalui `scripts/start_backend.ps1` dan `scripts/start_frontend.ps1` seperti biasa. Gunakan DB lama. Cek health, login dua role, dashboard/rekap, kategori dan laporan pada lingkungan test/backup. Tidak ada perubahan UI baru yang diharapkan. Jangan melakukan mutasi data nyata untuk smoke test.
7. Rollback (bila dibutuhkan, stop layanan): `python (Join-Path $patch 'scripts/apply_hkbp_s1a_1.py') --project-root $root --rollback 'PATH_BACKUP_YANG_DICETAK'`. Rollback menolak jika file sesudah patch telah berubah; backup tetap tersedia. Tidak menyentuh database. Jangan rollback dokumen/kode setelah paket berikutnya diterapkan tanpa audit.
8. Kirim hasil terminal dan status penerapan kepada PM/AI. Baru lanjut S1A-2 setelah konfirmasi.

### Checklist lokal

- [ ] Dry run cocok dengan baseline; backup tercatat.
- [ ] Apply sukses dan semua hash cocok.
- [ ] Domain tests 23/23 lulus.
- [ ] Store guard test lulus dengan Go proyek.
- [ ] Full test dan build berhasil.
- [ ] Aplikasi legacy masih berjalan dengan DB lama; tidak ada cutover.
- [ ] Tidak ada data/credential yang ikut patch atau commit.
- [ ] Konfirmasi penerapan sebelum S1A-2.

## 6. GitHub dan handoff

Pekerjaan terintegrasi dilakukan lokal PM. Setelah sistem stabil, diff baseline awal vs final, buat satu paket per role sesuai `pengembangan.md` addendum. File bersama satu pemilik integrasi. Semua member review/uji/dokumentasikan pekerjaan nyata dan catat kontribusi/AI sesuai panduan. Tidak ada push pada paket ini. Manifest punya kolom owner usulan, bukan atribusi kontribusi yang telah dilakukan.

Jangan commit `app/backend/.env`, `app/backend/.env.keuangan`, `app/backend/.env.keuangan.final` (jika dibuat kelak), `app/analytics/.env`, `app/frontend/.env`, `data/local/hierarchy.json`, data finansial privat, warehouse lokal/generated exports, cache/deps, binary, ZIP/backup. Contoh env tanpa secret, code, schema, model final yang diizinkan, dokumentasi boleh masuk. `.gitignore` tidak menghapus file yang sudah tracked: periksa `git ls-files` dan koordinasi penghapusan tracking/rotasi credential bila diperlukan. Jangan mengabaikan seluruh `models/` atau `data/`.

## 7. Riwayat dan langkah berikutnya

S1A-1 merupakan subpaket pertama, bukan seluruh S1A selesai. Tidak ada kode terpotong: file lengkap dalam cakupan domain. Next S1A-2 harus membaca hasil aktual ini, menyusun approval bulanan snapshot + CAS, target per-Huria Des-Nov, persistensi Ruleset/interval, schema/index, seeder/initializer database terisolasi. Bila ruang lingkup terlalu besar, pecah lagi dan tunggu konfirmasi. S1B/S2 memeriksa semua endpoint dan UI, bukan mengaktifkan fitur sebelum siap. Ketentuan akademik PG-003 tetap berlaku. Deadline tidak menjadi alasan memalsukan tes, model, data atau kontribusi.

## 8. Inventaris file

Manifest `docs/continuity/S1A-1-MANIFEST.csv` memuat semua path, action, SHA sebelum/sesudah, owner usulan. Manifest tidak dapat memuat hash dirinya sendiri (kolom sha_after kosong untuk baris manifest); installer menghitung hash manifest ketika menyalin. Semua file lain hash penuh. Tidak ada penghapusan. Daftar rinci berikut dibangun dari perbandingan file aktual dengan baseline.

| Aksi | File |
|---|---|
| UPDATE | `.gitignore` |
| UPDATE | `app/backend/internal/domain/keuangan/allocation.go` |
| UPDATE | `app/backend/internal/domain/keuangan/category.go` |
| UPDATE | `app/backend/internal/domain/keuangan/commands.go` |
| UPDATE | `app/backend/internal/domain/keuangan/commands_test.go` |
| ADD | `app/backend/internal/domain/keuangan/final_policy.go` |
| ADD | `app/backend/internal/domain/keuangan/final_policy_test.go` |
| UPDATE | `app/backend/internal/domain/keuangan/insights.go` |
| UPDATE | `app/backend/internal/domain/keuangan/management.go` |
| UPDATE | `app/backend/internal/domain/keuangan/report.go` |
| UPDATE | `app/backend/internal/domain/keuangan/types.go` |
| UPDATE | `app/backend/internal/repository/keuangan/store.go` |
| ADD | `app/backend/internal/repository/keuangan/store_gate_test.go` |
| UPDATE | `docs/ARSITEKTUR_KEUANGAN_HURIA.md` |
| UPDATE | `docs/DATA_DICTIONARY_KEUANGAN.md` |
| ADD | `docs/continuity/AUDIT_EVIDENCE.md` |
| ADD | `docs/continuity/CHANGELOG.md` |
| ADD | `docs/continuity/DECISION_LOG.md` |
| ADD | `docs/continuity/HKBP_MASTER_CONTEXT.md` |
| ADD | `docs/continuity/PROGRESS_TRACKER.md` |
| ADD | `docs/continuity/ROADMAP.md` |
| ADD | `docs/continuity/S1A-1-MANIFEST.csv` |
| ADD | `docs/continuity/S1A-1-TEST_RESULTS.txt` |
| UPDATE | `pengembangan.md` |
| ADD | `perbaikan.md` |
| ADD | `scripts/apply_hkbp_s1a_1.py` |
