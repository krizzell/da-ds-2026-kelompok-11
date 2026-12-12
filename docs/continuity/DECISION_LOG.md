# Keputusan teknis · PG-003 R2 · 12 Desember 2026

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

# Keputusan teknis aktif

Gunakan nama database dan port dari prompt penyerahan agar instalasi dapat berdampingan. Pertahankan ID, alokasi serta revisi sumber pada seluruh jalur baca. Entri final menghindari API legacy. Gunakan Python satu proses per permintaan prediksi untuk instalasi localhost. Model hanya membaca warehouse snapshot. Scope Pusat membatasi pemilihan Huria. Angka rekomendasi target B²/A memerlukan dua siklus lengkap dan basis positif. Gunakan bulan sebagai unit split ML agar kedua Huria tidak melintasi batas waktu train/test. Skenario validasi/anggaran/target diberikan aktor tersendiri dan memakai operasi revisi.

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

# Decision checkpoint S1B-2A (11 Desember 2026)
S1B2A-D01: Use HKBP(1).zip actual baseline; preserve .env actual and README_awal. D02: Separate owner-scoped Huria namespace with explicit 14 commands +2 reads, no legacy fallback, owner/actor server-side. D03: Require version/mode/explicit row values; reject unknown/duplicate/missing/null/forged fields; preview and save use identical domain and structural validation. D04: Preview no persistence, temporary IDs not permanent, no-op no revision, stale/ambiguous commit reload. D05: Acceptance status only; approved income locked, local expense independent. D06: Full state active read now, query/history/series/export next; do not add unvalidated analytics. D07: Test writes isolated namespace, actual smoke read+preview only. D08: No schema/import/cutover; opening300000 each retained demo basis pending S4. D09: Prior stage accepted by PM logs, not direct access; S1B-2A needs gate. D10: Same A-E and S7 genuine handoff. Contract docs/API_FINAL_S1B_2A.md.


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

# S1A-2B-2 — Checkpoint aktif (11 Desember 2026)

PM mengonfirmasi S1A-2B-1: domain 35+4 PASS, repository 13/13 termasuk BSON PASS, full backend no-cache dan build tanpa error, live Mongo TestFinalMongoIntegration PASS 0.19s. Ini gate storage, bukan bukti final dev sudah dibuat. Baseline 386 file direkonstruksi dan cocok. Paket ini menyiapkan initializer saja; API dan UI aktif belum diubah, DB lama tetap utuh.

## Kontrak organisasi dan database awal

DB `hkbp_keuangan_final_dev`, metadata `_id=hkbp-keuangan-final`, contract PG-003-INITIAL-1, schema huria-revisi-pg003-1, ruleset PG-003. Seed state INITIALIZING -> READY setelah readback. Source fingerprint canonical edaf7c123c8d774aaa541ef77dd361e19192279a50261e2261a633a1729c4f13. Master 34/858/3869 + managed bool; dua jalur D-04/D-04-R003/H-520 dan D-11/D-11-R001/H-1657, selain itu false; dua flag duplicate sumber tetap. Users 3, hash bcrypt, email sebagai _id, no akun distrik/ressort. Sessions 0. Finance version1 start 2023-01-01; opening eksplisit (0 hanya skeleton demo kosong, immutable; rekonsiliasi sebelum import). Default 17 kategori per Huria, facility OFF, tidak ada histori. 21 collection: 10 finance + 11 master/users/rules/metadata; aturan_alokasi 2, aturan_klasifikasi 11, kelompok_kategori 14. Index parent+managed, users unique partial huriaId role HURIA, sessions TTL, FinalStore revision indexes. Claim unique marker, no overwrite/drop/reset/resume otomatis; CheckOnly read-only untuk initial empty checkpoint. Config terpisah `.env.keuangan.final`; cmd/initialize-final tidak menjalankan server. Runtime readiness/auth/central-only/API S1B, cutover S2, data import dan opening reconciliation S4.

Panduan: docs/INITIALISASI_KEUANGAN_FINAL.md. Jangan mengarahkan backend lama ke final DB.

Keputusan teknis: fingerprint master pinned agar tidak salah sumber; preserve raw source; explicit opening untuk mencegah saldo palsu; isolated command dan fail-closed partial seed supaya tidak merusak legacy/overwrite. Recovery eksplisit setelah inspect, bukan reset otomatis.


---

# ARSIP CHECKPOINT SEBELUMNYA (dipertahankan persis; status aktif di atas)

# Keputusan aktif S1A-2B-1

D-2B1-01: Pisahkan persistence engine dari initializer (PM mengizinkan pemecahan). FinalStore opt-in DB `hkbp_keuangan_final_dev`, namespace test unik; legacy gate dipertahankan/diperketat. Tidak melakukan cutover.
D-2B1-02: Reuse immutable revision/head CAS dengan schemaVersion/ruleset, fasilitas sebagai satu revision, approval/target masing-masing keyed month/endYear. Approval pin report IDs, target pin approval IDs; reopen mempertahankan pin lama. Satu central mutation replay, audit actor/waktu cocok. No counter kas terpisah, approval administratif bukan payment.
D-2B1-03: Acknowledged majority writes, primary reads, readback sebelum CAS. Orphans tidak dipublish atau dihapus otomatis; ambiguous network outcome perlu reload. Guard BSON 8/12 MiB dan cumulative safe integer. Create empty initial state; historis melalui validated commits. ReadVersion exact version, bukan as-of time.
D-2B1-04: No secret/no data pribadi, no DB init, no legacy API switch. Live test hanya DB acak kosong dan cleanup DB tersebut. Auth, provenance, init, onboarding dan performance tuning tetap pending.

---

# ARSIP SEBELUMNYA

# Addendum aktif S1A-2A

Checkpoint S1A-2A — 11 Desember 2026. Baseline awal `HKBP bimbingan terakhir.zip`: SHA256 `5091f1f856a263f5b809186468103d97af5db20acd03c622d1f9c631684a257c`. CRC ZIP luar + 3 ZIP app lulus; 357 file source/payload asli dibanding byte-per-byte dengan rekonstruksi S1A-1, 0 selisih. Patch S1A-1: SHA256 `7d4d7df9c6068ac32f307dbb0d3644061309d2bf1576e5cc1034e897cc94b7cf`, 26 path diverifikasi terhadap manifest dan diterapkan ke rekonstruksi lokal. Dokumen PG-003/addendum dipertahankan utuh. Ini rekonstruksi baseline yang telah dikonfirmasi PM, bukan snapshot langsung disk Windows PM; dry-run hash wajib jika ada edit lokal lain.

**Bukti dari PM, bukan tes container:** `go version go1.25.6 windows/amd64`; `go test -count=1 -v ./internal/domain/keuangan`: 23/23 PASS, 1.170s; `go test -count=1 ./internal/repository/keuangan -run TestFinalRulesetCannotUseLegacyStore`: ok 1.028s; `go test ./...`: semua package dengan tes ok (sebagian cached, domain 1.152s, handler/keuangan 1.027s, repository/keuangan 1.029s); `go build -o "$env:TEMP\hkbp-s1a-1.exe" ./cmd`: prompt kembali tanpa error. PM menyatakan sudah menerapkan dan meminta lanjut. Tidak ada log live MongoDB, smoke browser, dry-run atau backup pada pesan ini; jangan mengklaim pengujian tersebut. Gate penerimaan S1A-1 code/test/build dipenuhi menurut log pengguna; validasi hash target laptop tetap dilakukan oleh installer S1A-2A.

S1A-2A selesai dalam cakupan domain persetujuan/target opt-in. 35/35 domain tests (23 sebelumnya + 12 baru, 4 subtes), race, 83,9% coverage, vet lulus di Go1.23.2 isolated. Full module terhalang Go>=1.25.6; repo guard baru belum dijalankan; tidak ada perubahan DB, API, UI, ETL, data, model, GitHub. S1A-2B adalah paket persistence/initializer DB final, menunggu konfirmasi PM. `pengembangan.md` dan `perbaikan.md` memuat spesifikasi, path, panduan, batasan. Struktur folder asli dan A–E tetap; handoff role sesudah stabil; deadline 13 Desember 2026 23.59 WIB.

D-S1A2A-01: pecah S1A-2 menjadi 2A domain dan 2B storage/init untuk mengurangi risiko cutover. D-02: satu keputusan aktif per Huria-bulan, version+token, sequence, pinned digest; retry no-op; store harus pin revision IDs aktual. D-03: lock income accepted, reopen beralasan, local close independen. D-04: missing null vs explicit zero, partial onboarding bukan full month untuk target. D-05: growth B^2/A exact half-up, target manual/revisi beralasan, cap teknis safe JS, basis immutable, periode berjalan+1 maksimum. D-06: tidak expose private fields; role check, CAS, notification committed masih pending. D-07: tidak mengaktifkan DB baru; database lama tetap utuh.


---

# ARSIP CHECKPOINT SEBELUMNYA (UTUH)

# Addendum aktif S1A-1 — 11 Desember 2026

Baseline `HKBP bimbingan terakhir.zip` = `HKBP1.zip` (SHA256 5091f1f856a263f5b809186468103d97af5db20acd03c622d1f9c631684a257c). PG-003 disetujui, addendum aktif ada pada root `pengembangan.md`. Paket S1A-1: implementasi domain opt-in dalam `app/backend/internal/domain/keuangan`, kategori induk/subkategori, facility ON/OFF per Huria dengan 100% lokal, ordinary 45/55, expense-only budget, interval/history, atomic commands; store lama menolak ruleset final. Tidak ada perubahan DB fisik/seed/API/UI/ETL/model. Database lama tetap aktif. Full Go test terhalang Go1.23.2 vs module1.25.6; 23/23 domain tests, race dan vet lulus, 82,6% statement coverage, 1000 property scenarios. `perbaikan.md`, manifest dan TEST_RESULTS merupakan catatan aktual. Menunggu konfirmasi PM; S1A-2 berikutnya. Pertahankan struktur asli. Paket per sprint hanya changed/new lengkap, pemecahan lagi diizinkan, tunggu konfirmasi. Handoff final 5 role setelah stabil, review dan kontribusi nyata. Deadline 13 Des 2026 23.59 WIB.

Keputusan: ruleset opt-in dan guard storage mencegah cutover prematur; facility current-week interval; expense parent transition konservatif; tetap CAS head existing untuk rancangan tahap selanjutnya. Tidak mengubah struktur root.

---

# ARSIP HISTORIS CTX012 DAN SEBELUMNYA (UTUH)

# CTX012 — 6 Desember 2026
Sumber: `Setup Tracking GitHub.html` (riwayat percakapan, termasuk log terminal pengguna dan audit historis) serta konfirmasi pengguna bahwa perubahan telah diterapkan. Baseline aktif yang dikonfirmasi: `HKBP3.zip` (tanpa spasi), setelah paket backend/database dan frontend terbaru; baseline sebelum perubahan di riwayat: `HKBP2(3).zip`. Arsip HKBP3.zip sendiri tidak dilampirkan dalam giliran ini; audit source historis bukan verifikasi byte ulang pada sesi ini. CTX011 dan rancangan 8 collection bukan baseline aktif lagi.
## Keputusan
Baseline HKBP3 dan database 18 collection menggantikan CTX011/8 collection. CSV UI dihapus; 10 grafik dan design system asli dipertahankan. Folder keuangan yang sudah terpasang dipertahankan. Tidak reset DB; review bertahap.
## Arsitektur dan data
React/Vite port 5173, Go/Gin 8081; Gin meneruskan /api/*path ke handler keuangan; MongoDB operasional `hkbp_keuangan_huria_dev`; ETL Python root `etl/build_keuangan_warehouse.py` -> `data/processed/warehouse_keuangan.db` (belum ditemukan dalam ZIP menurut audit historis). FastAPI/ML lama tidak menjadi alur aktif. Struktur aktual yang dilaporkan: internal/domain/keuangan, internal/repository/keuangan/store.go, internal/handler/keuangan, components/huria/keuangan/ReportForm.jsx, KeuanganContext, pages/huria, PusatTransisiLayout, components/wilayah/MasterDirectory.jsx. Gunakan struktur terpasang ini, bukan memaksakan struktur CTX011 atau menambahkan folder versi paralel.
18 collection: pusat, distrik, resort, huria, users, sessions, kelompok_kategori, aturan_klasifikasi, aturan_alokasi, aturan_pelaporan, keuangan_huria (penunjuk revisi aktif), kategori_keuangan, laporan_mingguan, rencana_bulanan, saldo_awal, penutupan_bulanan, riwayat_perubahan, metadata. Master 34 label distrik, 858 resort, 3869 baris unit; dua akun Huria Balige H-1657 dan Simaremare Jae H-520, satu Pusat. Nominal dummy sintetis, bukan keuangan resmi. Seed fixture: kategori 17/11, laporan 304/303, rencana 72/72, bulan ditutup 34/34; saldo 71261314/36921454, cadangan 2955588/2523573, kas bebas 68305726/34397881. Bukan saldo live.
## Fitur dan ketentuan
- Dashboard lima KPI sederhana, PeriodHeader dinamis, summary.cash sesuai bulan, SvgLineChart, missing null, cadangan di Anggaran & Target.
- Data Tabel weekly/monthly/yearly, checklist kategori, nominal 100/45/55, pencarian/sort/pagination/filter total, custom Excel empat tabel (ringkasan kas, rincian mingguan, target/anggaran, status pelaporan), pilihan kolom, CSV di UI dihapus; Excel detail belum pivot Parbubu.
- Visualisasi 10 grafik (line, bar, horizontal bar, pie, stacked bar, histogram, box plot, area, treemap, heatmap); histogram/box dari observasi mingguan; selector agregasi dihapus.
- Kategori dinamis, rule-based, belum terkelompok jika tak cocok; nonaktif bukan hapus permanen, reaktivasi belum.
- Laporan pemasukan/pengeluaran terpisah, daftar/lihat/tambah/edit/batalkan dengan alasan, backend preview, tambah inline tersimpan ke master saat save, unchecked nol, missing berbeda dari nol, satu laporan aktif per minggu/arah, histori revisi, kas dihitung kembali.
- Target bulanan basis bagian Huria 45%; anggaran bulanan mencadangkan kas, tidak mengurangi kas aktual sampai pengeluaran. Preview, tetapkan/edit/batalkan, penutupan melepas sisa. Bruto 100%, alokasi Pusat 55% bukan pembayaran. Kalender Senin–Minggu, bulan mengikuti Minggu, final setelah akhir minggu, H+3 Rabu adalah tenggat pencatatan bukan transfer.
- Wilayah: master bertingkat, pencarian/sort/card/table/pagination/ekspor, tidak mengada-adakan data jemaat/pimpinan/keuangan. Detail legacy tidak aktif. Pusat transisi rekap dan direktori; generate akun/pembayaran/monitoring/analitik penuh ditunda.
## Bukti pengujian dari riwayat
Log pengguna: Go 1.25.6; domain 14/14, go test ./... lulus, TestMongoIntegration PASS (1.06s), server berjalan. npm ci berhasil, routing 4/4, utilitas 10/10, Vitest 116/116 (total 130 eksekusi), build Vite 8.3.4 2018 modul, dev aktif. Audit historis: 43/45 backend cocok (README dan .gitignore berbeda), 35/35 frontend cocok; rerun 14 Go domain, 14 Node, 2 ETL fixture lulus. Integration test historis: tiga login, scope antar-Huria, 401 tanpa token, 403 lintas role, 409 revisi usang, identitas injeksi ditolak, logout token tak berlaku. bcrypt, token hash 12 jam. Tidak ada pengujian ulang kode/DB pada sesi CTX012.
## Pending dan risiko
npm audit: 5 kerentanan (3 moderate, 1 high, 1 critical); jalankan npm audit dan npm audit --omit=dev, jangan force fix tanpa tinjauan. Vite EBUSY public.zip: pindahkan arsip backup keluar, jangan hapus public/. localStorage warning dan Gin debug bukan penghambat build. Root .gitignore masih lama menurut audit, tambahkan **/.env.keuangan, **/.env.keuangan.backup, /data/local/*, !/data/local/.gitignore, /data/processed/warehouse_keuangan.db, /data/processed/.warehouse-keuangan-*, /data/exports/; cek tracked files. README/model/notebook/EDA/schema/ETL lama jangan dianggap representasi sistem baru. Belum ada bukti push GitHub, ETL live, semua skenario browser, keamanan produksi/skala, atau ML terlatih. Jangan reset DB. 
## Next
Review Dashboard dulu, lalu Data Tabel/Excel, 10 grafik, CRUD kategori dan laporan (termasuk pembatalan, nol/missing, koreksi), anggaran, direktori. Audit dependency dan gitignore sebelum push. Generate warehouse terbaru dengan root ETL, EDA, ML risiko target; Pusat setelah Huria stabil. Estimasi rata-rata mingguan adalah baseline statistik, bukan ML. Pertahankan desain asli CSS/UI/AdvancedCharts/lockfile. Setiap implementasi patch-only file lengkap ADD/REPLACE/DELETE, baseline aktual, panduan Windows/Git, sebelum/sesudah, tes aktual, dokumentasi kontinuitas.


---

# Histori sebelum CTX012 (keputusan terbaru di atas berlaku jika bertentangan)

> Status terbaru: CTX-011 (patch belum terpasang). Catatan checkpoint sebelumnya adalah histori; jika berbeda, CTX-011 di bagian akhir berlaku.

# Decision Log — HKBP Kelompok 11

**Checkpoint aktif CTX-007 | 4 Desember 2026 WIB.** Status terbaru di bagian CTX-007 dan blueprint diutamakan; riwayat dipertahankan.

## CTX-003 — Keputusan dan usulan
| ID | Keputusan/usulan | Alasan | Status |
|---|---|---|---|
| D-CTX003-01 | Tidak menggandakan aplikasi secara otomatis | 7 menu bersama, biaya maintenance | Usulan; tunggu desain pengguna |
| D-CTX003-02 | Definisikan matriks izin dan scope server sebelum UI role dipisah | UI tidak menegakkan kerahasiaan payload | Usulan |
| D-CTX003-03 | Gunakan exact ID sebagai scope, gagal tertutup bila tidak tersedia | Nama/prefix berpotensi ambigu | Usulan V2 |
| D-CTX003-04 | Tidak mengubah role atau aturan setoran pada audit ini | Pengguna meminta analisis dahulu | Berlaku untuk sesi ini |
Tidak ada keputusan lama yang diganti secara substantif. CTX-003 menambah bukti dan risiko terhadap baseline CTX-002.

---

## Arsip CTX-002 dan CTX-001

# Decision Log — HKBP Kelompok 11

**Versi 1.1 — CTX-002 | 4 Desember 2026 WIB.** Bagian terbaru diutamakan atas status historis yang bertentangan.

## CTX-002 — Keputusan audit (4 Desember 2026)
| ID internal | Keputusan | Alasan | Status |
|---|---|---|---|
| D-CTX002-01 | Jadikan HKBP (2).zip kandidat baseline; jangan overlay kedua patch lama | Commit lokal b438e02 dan bukti kode/warehouse | Menggantikan acuan ZIP dasar CTX-001; remote/tes Windows belum diverifikasi |
| D-CTX002-02 | Jangan pakai label dari snapshot kewajiban sebagai histori nyata | Semua 8.792 label NULL, 0 layak | Berlaku |
| D-CTX002-03 | Pisahkan pemeriksaan integritas dari kelulusan test | Runtime terhalang versi/dependensi | Berlaku |
| D-CTX002-04 | Jangan langsung menghapus .env/dependensi/legacy | Audit read-only; konfigurasi lokal dibutuhkan; distribusi harus disanitasi | Rekomendasi |
| D-CTX002-05 | Pertahankan arah V2 dari handover | Data resmi belum terintegrasi, H+3 belum otomatis | Berlaku |
Tidak ada keputusan perubahan bisnis 55%/H+3 atau schema baru yang disahkan pada sesi ini.

---

## Arsip dokumentasi CTX-001 (historis; pertahankan informasi yang masih berlaku)
**4 Desember 2026 WIB | CTX-001**

Status: berlaku = prinsip kerja/arah yang disampaikan pengguna; usulan = desain belum disetujui final; historis = keputusan/implementasi lama; digantikan = arah lama tidak menjadi rancangan V2, tidak berarti kode sudah dihapus.

| ID | Keputusan / status | Alasan dan konsekuensi |
|---|---|---|
| D-001 | Pertahankan React/Vite, Go/Gin, MongoDB, Python/FastAPI, SQLite — berlaku | Evolusi sistem, lindungi pekerjaan lama. |
| D-002 | MongoDB sumber operasional; SQLite turunan ETL — berlaku | Satu sumber kebenaran; metadata snapshot. |
| D-003 | Wide-to-long bulanan, raw immutable, integer rupiah — berlaku sebagai arah | Grain sumber dipertahankan; tanpa transaksi mingguan fiktif. |
| D-004 | Staging ber-ID batch/baris/periode; mapping master resmi — usulan | Nomor laporan bukan ID permanen; duplikasi tidak dihapus tanpa bukti. |
| D-005 | Database HKBP_V2 dan warehouse_v2.db terpisah — usulan | Backup, rollback, pengujian aman. Belum dibuat. |
| D-006 | Nested tree legacy sebagai jalur utama V2 — arah lama digantikan oleh usulan collection terpisah (D-004/D-007) | Skala resmi lebih besar; legacy belum dihapus. |
| D-007 | Query server-side, indeks, pagination dan scope — usulan | Hindari fetch seluruh tree dan sekadar menaikkan max_ids. |
| D-008 | Jadwal manual per Huria-bulan — historis, arah V2 digantikan oleh D-009 | Tenggat antaribadah berbeda; patch belum diperiksa. |
| D-009 | Backend hitung kewajiban 55% dan H+3 — berlaku sebagai kebutuhan wawancara; detail aturan perlu konfirmasi | Deterministik, rule version, grain per kewajiban, pembayaran parsial dan audit. Tidak diterapkan retroaktif tanpa bukti. |
| D-010 | Prediksi Pelean lama — arah digantikan oleh D-011; penghapusan terkontrol masih rencana | Manfaat model lama dipertanyakan; pertahankan ETL/analitik umum. |
| D-011 | ML risiko keterlambatan hanya jika label aktual valid — berlaku | Tidak ada tanggal ibadah/pembayaran di Excel; tidak melatih sekarang. |
| D-012 | Risiko selisih bulan berikutnya sebagai alternatif — usulan | Definisi selisih harus disetujui; evaluasi imbalance/temporal split; bukan model keterlambatan. |
| D-013 | Pisahkan simulasi/asli dan cegah agregasi ganda — berlaku | Validitas akademik dan operasional; cutover harus disepakati. |
| D-014 | Tidak menjalankan perubahan destruktif tanpa persetujuan/backup — berlaku | Lindungi data dan sistem lama. |
| D-015 | Dokumentasi kontinuitas setiap selesai pekerjaan — ditetapkan pengguna 4 Des 2026 | Lima dokumen + dokumen terdampak; catat 10 aspek, bukti, keterbatasan dan keputusan superseded. |
| D-016 | Audit sesi ini read-only; dokumentasi baru saja — berlaku pada checkpoint CTX-001 | Instruksi pengguna tidak mengubah aplikasi/DB; modul asli dan baseline terbaru belum ada. |

## Keputusan yang belum boleh dianggap final
Basis 55%, cakupan kategori, peruntukan sisa, jenis hari/jam batas, tanggal berlaku, pengecualian; arti Input/Terima/Target dan nol; ID resmi, grain unik Huria-periode; cutover; target DASI dan judul proyek; kontrak API dan ERD final. Jangan mengubah status tanpa sumber dan tanggal.

## Format keputusan baru
ID, tanggal, status, konteks, opsi, keputusan, alasan, dampak, bukti, pengujian, dan ID keputusan yang digantikan (jika ada). Simpan keputusan lama; jangan menimpa riwayat.


---

# CTX-006 — Baseline HKBP (3).zip — 4 Desember 2026

**Keputusan pengguna:** HKBP (3).zip menjadi acuan source aktual untuk perubahan berikutnya. Ini menggantikan baseline HKBP (2).zip, CTX-004/005 dan paket FASE1 sebagai sumber kode utama. Paket FASE1 tetap referensi riwayat. Jangan menyalin patch CTX004/005 ke struktur ini.

## Bukti langsung
- Arsip 276.119.143 byte, 41.686 entri, 37.424 file; CRC seluruh arsip OK.
- SHA-256: 915f0013acf990ac8b959da54cba1788e063eb73c68eea784ae5cfc34d7e4906.
- Seluruh 50 payload FILE_UPDATE paket FASE1 identik byte-per-byte dengan HKBP (3).zip. Semua 16 path DELETE manifest tidak ada. Dibanding HKBP (2), non-cache/non-dependensi/non-Git/non-build: 33 tambahan, 17 berubah, 14 hilang (dua path DELETE lainnya sejak awal tidak ada). File .env tidak dibandingkan.
- Git HEAD: branch `michael/pemisahan-role-pusat-huria`, commit `b438e025528753660d141497ae178b97ffd36f2c`; perubahan FASE1 ada pada isi arsip, belum tercermin di commit HEAD. Tidak memeriksa staging atau remote live.
- Frontend `src/App.jsx` Workspace memilih `layouts/PusatHKBPLayout.jsx` atau `layouts/HuriaLayout.jsx`. Role `PUSAT_HKBP` dan `HURIA`; akun lama dinormalisasi; Huria tanpa idHuria tidak dapat masuk workspace. URL `/pusat/...` dan `/huria/...` lewat `src/auth/roleRoutes.js`. `src/context/AuthContext.jsx` memeriksa /auth/me melalui getMeApi.
- 9 file halaman per role dalam `src/pages/pusat/` dan `src/pages/huria/`, sidebar/navbar masing-masing dalam `src/components/pusat/` dan `src/components/huria/`. Login, API, chart, CSS, hooks, FilterControls dan utilities masih bersama. Tidak memakai struktur src/roles CTX004/005.
- Backend `app/backend/internal/domain/role.go` NormalizeRole (RolePusatHKBP, RoleHuria), middleware/auth.go menolak role tidak dikenal dan token Huria tanpa ID. `scripts/migrasi_role_hkbp.js` opsional, tidak dijalankan.
- SQLite `data/processed/warehouse.db`, `warehouse/schema.sql`, `models/model.joblib`, `models/metrics.json` identik byte dengan HKBP (2). 8 dimensi, 7 fakta; 56 Huria, 8.792 kewajiban BELUM_ADA_JADWAL/BELUM_DIVERIFIKASI; 18.073 pembayaran alokasi. Bukan bukti MongoDB live atau data resmi.

## Pengujian CTX-006 yang benar-benar dijalankan
CRC, perbandingan payload/manifest dan file lama, pemeriksaan metadata Git, inspeksi source statis; Node v22.16.0 `node --test src/auth/roleRoutes.node-test.mjs` 4/4 lulus; Go 1.23.2 `GO111MODULE=off go test role.go role_test.go` lulus; SQLite read-only quick_check ok, foreign_key_check 0. Tidak melakukan full Go/Vite/Vitest, smoke browser baru, login nyata, MongoDB/FastAPI live, migrasi atau training. Go project 1.25.6. Hasil smoke test 20 pemeriksaan dari docs/HASIL_UJI_PEMISAHAN_ROLE.md adalah riwayat FASE1 (mock), bukan pengujian baru.

## Masalah terbuka
- GetAll (wilayah_service.go 22–26) tetap FindAll tanpa scope; validateAdminAccess (51–65) mengizinkan Pusat; hak akses data rinci dan CRUD perlu keputusan kebutuhan. Password langsung dibandingkan pada baris 728. Endpoint ML lama analytics_handler.go 181–183 proxy scope false.
- Sankey AdvancedCharts.jsx:44 floor 0.001 masih ada; R4 lintas periode backlog; loader.py:91 max_ids=500.
- V2 resmi, H+3, penghapusan model lama, ML baru belum dilakukan pada FASE1. Definisi laporan dan ketentuan bisnis masih memerlukan konfirmasi. Modul PDF asli belum diperiksa.
- Arsip menyertakan .env, .venv, node_modules, .git; jangan sebar rahasia. Source runtime Windows belum dikonfirmasi.

## Penutupan dan langkah selanjutnya
Tidak ada file aplikasi ditambah/diubah/dihapus oleh audit ini; tidak ada perubahan schema/database, aturan bisnis, Git, atau data. Enam dokumen kontinuitas dibuat sebagai salinan versi CTX003 yang dipertahankan dengan addendum CTX006; informasi lama mengenai satu halaman bersama dan baseline lama digantikan untuk kondisi aktif. FASE1 pilihan pengguna menggantikan CTX004/005 yang tidak dipasang sebagai acuan. Lanjut dari arahan perubahan masing-masing role; verifikasi scope dan matriks hak akses, lalu integrasi V2 bertahap. Semua implementasi berikutnya berupa patch-only dengan kode lengkap file terdampak, daftar ADD/UPDATE/DELETE, tabel sebelum/sesudah, panduan PowerShell, hasil tes aktual dan dokumentasi kontinuitas.


## CTX-007 — Keputusan kebutuhan dan usulan
D007-1 (pengguna): prioritaskan Huria, kategori dinamis, input mingguan lengkap, rekap bulanan Pusat, anggaran tahunan lokal. Menggantikan rancangan yang berpusat pada transaksi ibadah sebagai UI utama; tidak menghapus histori. D007-2 (pengguna): hapus Storytelling/Prediksi Pelean dari Huria, ganti Kelola Data Huria dengan Kelola Kategori dan Kelola Keuangan, pertahankan Dashboard/Tabel/Visualisasi/Wilayah. D007-3 (usulan): collection kategori dinamis bukan collection per kategori; mapping baku berversi dengan review, batch unik per minggu/arah, nol final berbeda dari missing. D007-4 (usulan): DB dev terpisah, pertahankan Pusat/legacy, provenance dan cutover. D007-5 (perlu konfirmasi): cakupan 55%, H+3, kalender, target pusat dan Monitoring Setoran. Lihat blueprint lengkap.


---

# CTX-008 — Keputusan terbaru
Keputusan CTX007 tentang anggaran tahunan digantikan rencana bulanan; saldo aktual tunggal MVP + cadangan dan kas tersedia. Kalender default Senin–Minggu dengan H+3 untuk pelaporan, bukan pembayaran; atribusi akhir minggu bersifat default desain, bukan aturan HKBP resmi. Database baru dengan hierarki asli dan dua akun Huria awal menggantikan usulan master simulasi. Ketentuan kategori dinamis, nol vs missing, scope, rekap dan pemisahan role tetap berlaku. Detail lihat BLUEPRINT_HURIA_CTX008.md. Dana khusus, tenggat pembayaran, kebijakan akhir bulan dan ID asli masih perlu validasi.

---

## CTX-009 — 6 Desember 2026 | Implementasi kandidat Huria V2 diperbaiki
Pengguna menyetujui CTX-008 secara eksplisit. Database MongoDB baru hkbp_v2_dev/test, master wilayah dari Excel riil, data keuangan sintetis baru untuk dua Huria Balige dan Simaremare Jae; Pusat transisi. Source HKBP (3).zip pada sesi ini terpotong (tanpa central directory); rekonstruksi pembanding dari HKBP.zip dan HKBP_FASE1_PATCH_ONLY.zip, ditambah .gitignore yang berhasil dipulihkan dan CRC cocok dari HKBP (3).zip. Tidak menganggap source lokal penuh identik; dry-run SHA256 wajib.
Patch kandidat pengguna diaudit dan diperbaiki: snapshot nama/kelompok pada koreksi, klasifikasi ambigu, nama kategori valid/ID unik, cek tipe parent dan identitas akun saat seed, kata sandi berbeda, marker kesiapan DB untuk API, reset hanya host lokal plus konfirmasi, inline kategori langsung dipilih, missing vs nol pada total tabel/grafik, KPI anggaran dashboard, rentang bulan visualisasi, reload form setelah refresh, perlindungan sesi logout, proxy IPv4.
Database: 8 collection, satu dokumen agregat keuangan per Huria dengan version CAS, bukan 17 collection konseptual. Batas 300 kategori dan 12 MiB, belum layak skala produksi tanpa pemisahan dan QA. Alokasi 55% hanya penerimaan operasional; dana transitori/khusus masih belum didukung. H+3 pelaporan, bukan pembayaran. Saldo awal simulasi, target basis 45%, anggaran bulanan sebagai cadangan, close/reopen. Backend V2 menggunakan Go net/http (keputusan dari kandidat, bukan Gin aktif); paket Gin legacy tidak dihapus, ETL/FastAPI/SQLite lama tidak digunakan. Pusat transisi hanya rekap dan direktori; fitur penuh Pusat ditunda. Baseline estimasi target bukan ML.
Uji aktual: 10 fungsi pure Go core lulus dengan -race (Go 1.23.2, GO111MODULE=off), 6 Node lulus, parser 92 file JS/JSX dan 165 import relatif pada rekonstruksi tanpa masalah. Full Go test diblokir kebutuhan >=1.25.6, Vite build exit 127 Permission denied, mongod/mongosh/pwsh tidak tersedia; belum uji live Mongo, HTTP, browser, PowerShell. Master 3869 baris cocok persis berdasarkan No dengan Excel sumber (34 label distrik, 858 kombinasi resort, dua jalur ganda tetap ada; urutan HTML berbeda pada bagian akhir). ID internal bukan ID resmi. Tidak melakukan perubahan MongoDB aktual, tidak commit/push, tidak mengubah repo pengguna.
Langkah berikut: dry-run lokal, backup, apply, seed MongoDB baru melalui prompt, full Go/Vite build, uji penerimaan 2 akun dan Pusat, rekonsiliasi DB/ekspor, kemudian ETL SQLite V2 dan DASI/DALIS (validasi akademik), penentuan kebijakan dana khusus, perancangan Pusat. Jangan menetapkan baseline produksi sampai lolos.

## CTX-010 — 6 Desember 2026 | Implementasi ulang dari HKBP2.zip

- Pengguna menolak/mengonfirmasi belum menerapkan CTX-009. Baseline aktif sebelum update: HKBP2.zip (SHA256 `04d0cb05752c867004b39529515c3085d3b3df0397a01581727822ae3b7dc1e5`), dibuka langsung, 56 entri outer; 3 arsip internal CRC OK (backend 58, frontend 135, analytics 124 entri). Backend memiliki folder `backend/` di dalam arsip, frontend dan analytics berisi isi folder masing-masing. Jalur kanonik `app/backend`, `app/frontend`, `app/analytics`. Tidak ada rekonstruksi dari versi lain. `.env.v2.example` sudah ada dan identik, tidak masuk patch; `cmd/main.go` berbeda dari pembanding CTX009. Tidak menggunakan manifest CTX009.
- Seluruh kesepakatan bisnis CTX008 tetap menjadi acuan. Implementasi CTX009 adalah referensi kode yang diaudit dan disesuaikan ulang terhadap baseline aktual, bukan di-overlay ke proyek pengguna. Perubahan: Gin sebagai router aktif V2 (menggantikan keputusan net/http-only CTX009), tetap Go driver MongoDB v2 dan React/Vite; HTTP server wrapper menjaga timeout. Rute legacy tidak dipasang; Pusat sementara rekap bulanan/direktori, file legacy dipertahankan. `hkbp_v2_dev` dibuat saat seed; tidak ada migrasi atau baca transaksi lama.
- Database 8 collection dengan agregat per Huria, CAS dan batas ukuran; desain konseptual 17 collection diganti untuk MVP. Master 3869/3869 nama/relasi/catatan cocok persis Excel tanpa trimming; 34 distrik, 858 resort, ID internal H-1657/H-520. Password akun dibuat lokal (bcrypt); ketiga email development seperti CTX009.
- Seed sekarang membuat rencana untuk bulan berjalan juga (72 per Huria pada 6 Des 2026), laporan hanya setelah minggu selesai. Periode H+3 pelaporan; koreksi menjaga waktu pertama; semua nol meminta konfirmasi. Form pilih semua/kosongkan, pengingat periode terlama yang belum diisi. Ekspor membedakan belum dilaporkan dari nol, menampilkan hitungan kelengkapan. UI diformat ulang, tes rute baru, startup backend eksplisit `.env.v2`; skrip smoke test live read-only selain sesi.
- ETL SQLite V2 baru `app/analytics/etl/build_warehouse_v2.py`: snapshot terpisah `warehouse_v2.db` dengan dimensi organisasi/kategori/minggu, fakta realisasi dan rencana (grain berbeda), fakta kelengkapan dan metadata SIMULASI. Tidak menimpa warehouse.db. Belum terhubung ke FastAPI aktif; ML tetap baseline rata-rata, belum model terlatih.
- Pengujian aktual: 13 fungsi Go v2core -race lulus (GO111MODULE=off, Go 1.23.2), 7 Node lulus, 92 JS/JSX/MJS dan 165 referensi import lokal lolos parse/resolusi, unit test warehouse fixture lulus. Go seed menghasilkan 304/303 laporan, 72/72 rencana, 34 bulan ditutup per Huria. Go seed -> SQLite fixture: 3178 realisasi, 756 rencana, 612 kelengkapan, 23 kategori, 3869 master; integrity OK dan FK 0; bruto 341550886 = lokal 153697890 + pusat 187852996. Excel hasil Go dibuka openpyxl (5 sheet). Go full test diblokir >=1.25.6; npm ci offline gagal ENOTCACHED, Vite build permission denied; belum live MongoDB, browser, PowerShell atau runtime Gin. Tidak ada klaim aplikasi bebas error. Uji Windows wajib.
- Belum dilakukan: pembayaran Pusat dan generate akun, kebijakan dana khusus, deployment produksi, full QA, model ML aktual dan evaluasi akademik. Tidak ada DB pengguna, repository, atau GitHub yang diubah. Source/DB lama dipertahankan; checkpoint CTX010 adalah patch belum diterapkan. Berikutnya dry-run, backup, apply, test build, seed, smoke test, browser acceptance, ETL live, baru lanjut Pusat/ML.


## CTX-011 — Koreksi struktur folder (6 Desember 2026)
Arahan pengguna: ikuti struktur HKBP2.zip, jangan membuat folder paralel v2core/v2server/pages/huria/v2/components/v2. CTX010 bukan baseline yang diasumsikan sudah terpasang. CTX011 adalah patch pengganti langsung terhadap HKBP2.zip; 297 file baseline telah dicocokkan byte-per-byte dengan arsip dan arsip internal. Tidak ada direktori source baru. Semua nama file lengkap ada pada CHANGE_MANIFEST.csv.
- Domain: internal/domain/keuangan.go dan keuangan_akses.go, invariant saldo, kalender, kategori, laporan, rencana, model sesi/master.
- Repository: internal/repository/keuangan_mongo.go, query MongoDB, CAS, TTL, metadata readiness.
- Service: internal/service/keuangan_service.go dan keuangan_export.go, perubahan dan histori, ekspor.
- Handler: internal/handler/keuangan_handler.go dan keuangan_export.go; routing Gin internal/router/keuangan.go; cmd/main.go menghubungkan repository/router/seeder.
- Seeder: internal/seeder/keuangan_dummy.go dan keuangan_mongo.go. Kode uji ditempatkan pada package yang diuji.
- Frontend: pages/huria tetap untuk halaman; components/huria/KeuanganWidgets.jsx, components/wilayah/WilayahDirectory.jsx, lib/keuangan.js, api/keuanganApi.js. Tidak ada folder v2.
- ETL: app/analytics/etl/build_warehouse_keuangan.py, tests/test_warehouse_keuangan.py. Master lokal data/hierarchy_hkbp.json (jangan commit), dokumen di docs/ langsung.
- Aturan bisnis, skema database hkbp_v2_dev, akun, konfigurasi .env.v2 dan kontrak endpoint /api/v2 tidak berubah dari rancangan CTX010; versi pada nama DB/API bukan folder source. Tidak ada migrasi DB atau perubahan data pengguna. Pusat tetap transisi, legacy tidak di-mount. CTX010 digantikan untuk distribusi.
- Pengujian aktual CTX011: 14 test Go -race pada salinan terisolasi file baru domain/service/seeder tanpa driver Mongo/Gin; termasuk tes baru ApplyKeuanganChange. 7 Node test; parser 92 JS/JSX/MJS dan 165 import lokal lulus. ETL unit fixture lulus. Full Go/Gin gagal mulai karena Go 1.23.2 vs go.mod >=1.25.6. Tidak ada verifikasi runtime Mongo, Windows, browser atau build Vite baru. Pengujian lama tercatat sebagai histori, bukan bukti runtime CTX011.
- Risiko terbuka: full compile dan live acceptance, data dana khusus/transitori, batas agregat MVP, FastAPI V2 dan ML terlatih, Pusat lengkap. Langkah berikut: dry-run terhadap HKBP2, backup, apply, go test ./..., npm ci/build, seed Mongo lokal, smoke test, acceptance dan ETL live; jangan hapus legacy.
