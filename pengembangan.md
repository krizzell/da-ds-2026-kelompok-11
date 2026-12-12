# Alur bisnis aktif · PG-003 R2 · 12 Desember 2026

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

# Keputusan perubahan yang berlaku

Gunakan K01–K32 pada docs/ACCEPTANCE_PG003.md. Hanya Huria dan Pusat HKBP yang dapat login. Atribusi minggu mengikuti tanggal Minggu WIB, periode target Desember–November, anggaran hanya untuk pengeluaran. Persetujuan Pusat merupakan pengakuan administratif dengan audit revisi. Model nominal yang dilaporkan dan rekomendasi target memiliki basis berbeda. Data pelengkap serta persetujuan historis demonstrasi memiliki penanda asal.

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

# PENGEMBANGAN HKBP — ADDENDUM AKTIF S1A-2A

Checkpoint PG-003 / S1A-2A — 11 Desember 2026. PM mengonfirmasi penerapan S1A-1 dan memerintahkan lanjut. Scope fitur PG-003 tidak berubah; keputusan pelaksanaan paling baru ada di sini. Semua byte dokumen lama dipertahankan dalam arsip. Instruksi A–E, struktur folder asli, satu ZIP lengkap file terdampak per subpaket, tunggu konfirmasi, perbaikan.md, kontinuitas, dan handoff per role setelah stabil tetap wajib. Deadline 13 Desember 2026 23.59 WIB; jangan mengarang data, hasil ML, tes atau kontribusi.

Baseline awal `HKBP bimbingan terakhir.zip`: SHA256 `5091f1f856a263f5b809186468103d97af5db20acd03c622d1f9c631684a257c`. CRC ZIP luar + 3 ZIP app lulus; 357 file source/payload asli dibanding byte-per-byte dengan rekonstruksi S1A-1, 0 selisih. Patch S1A-1: SHA256 `7d4d7df9c6068ac32f307dbb0d3644061309d2bf1576e5cc1034e897cc94b7cf`, 26 path diverifikasi terhadap manifest dan diterapkan ke rekonstruksi lokal. Dokumen PG-003/addendum dipertahankan utuh. Ini rekonstruksi baseline yang telah dikonfirmasi PM, bukan snapshot langsung disk Windows PM; dry-run hash wajib jika ada edit lokal lain.

**Bukti dari PM, bukan tes container:** `go version go1.25.6 windows/amd64`; `go test -count=1 -v ./internal/domain/keuangan`: 23/23 PASS, 1.170s; `go test -count=1 ./internal/repository/keuangan -run TestFinalRulesetCannotUseLegacyStore`: ok 1.028s; `go test ./...`: semua package dengan tes ok (sebagian cached, domain 1.152s, handler/keuangan 1.027s, repository/keuangan 1.029s); `go build -o "$env:TEMP\hkbp-s1a-1.exe" ./cmd`: prompt kembali tanpa error. PM menyatakan sudah menerapkan dan meminta lanjut. Tidak ada log live MongoDB, smoke browser, dry-run atau backup pada pesan ini; jangan mengklaim pengujian tersebut. Gate penerimaan S1A-1 code/test/build dipenuhi menurut log pengguna; validasi hash target laptop tetap dilakukan oleh installer S1A-2A.

## Pembagian S1A-2

Untuk menjaga keamanan pengembangan database, S1A-2 dipecah menjadi S1A-2A (domain persetujuan/target) dan S1A-2B (persistence + initializer database final). Paket 2A tidak mengaktifkan DB atau API baru. Pemecahan ini diambil sesuai izin PM untuk membagi sprint; tidak mengubah roadmap tujuan akhir.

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


## Gate lanjut

35 tes domain utama (23 lama + 12 baru, 4 subtes tambahan), race detector, coverage 83,9%, go vet lulus di Go 1.23.2 isolated. Full backend/repository build masih perlu Go 1.25.6 PM. Lihat `perbaikan.md` dan `docs/continuity/S1A-2A-TEST_RESULTS.txt`. Tunggu konfirmasi penerapan + full test/build Windows sebelum S1A-2B. Riwayat S1A-1 di bawah adalah historis.


---

# ARSIP CHECKPOINT SEBELUMNYA (UTUH)

# PENGEMBANGAN HKBP — ADDENDUM AKTIF S1A-1

**Checkpoint:** PG-003 / S1A-1, 11 Desember 2026. **Status:** paket domain pertama dibuat dan diuji terisolasi; menunggu penerapan PM. Rancangan PG-003 tetap berlaku; bagian di bawah adalah addendum pelaksanaan, bukan perubahan scope fitur. Arsip PG-003, PG-002 dan PG-001 dipertahankan utuh di bawah. Instruksi "belum mulai" pada arsip berlaku untuk checkpoint historis, bukan status terbaru.

## 1. Perintah PM terbaru (berlaku permanen)

- Gunakan `HKBP bimbingan terakhir.zip` sebagai baseline awal S1A-1 (identik HKBP1.zip, SHA-256 `5091f1f856a263f5b809186468103d97af5db20acd03c622d1f9c631684a257c`). Setelah setiap penerapan, gunakan source aktual yang telah dikonfirmasi dan cek hash file terdampak. Jangan mencampur patch lama atau membuat folder versi baru.
- Ikuti seluruh ketentuan A–E PG-003. Selesaikan kode dengan lengkap dalam ruang lingkup paket yang dipilih; jangan kirim fragmen atau placeholder.
- Jika sprint terlalu besar, pecah lagi menjadi subpaket yang dapat diuji. Kirim satu ZIP per subpaket, hanya file baru/berubah dengan path relatif asli, manifest ADD/UPDATE/DELETE, dokumentasi, bukti tes, panduan update/rollback. Jangan mulai paket berikutnya sebelum PM menyatakan paket sebelumnya telah diterapkan dan menginstruksikan lanjut.
- Implementasi dilakukan terintegrasi di lokal PM terlebih dahulu; simpan checkpoint/hash/manifest, uji setiap paket. Setelah source final stabil, bandingkan baseline awal dengan source akhir dan buat paket ZIP lengkap file terdampak berdasarkan role. Tetapkan pemilik tunggal file bersama dan urutan integrasi. Anggota melakukan review, pengujian, dokumentasi/perbaikan yang nyata; catat bantuan AI sesuai kebijakan dosen, jangan mengarang kontribusi/commit. Integrasikan PR sebelum deadline 13 Desember 2026 23.59 WIB.

| Paket handoff setelah stabil | Penanggung jawab | Cakupan |
|---|---|---|
| 01_MICHAEL_PM.zip | Michael | Requirement, arsitektur, kontinuitas, acceptance/integrasi |
| 02_NOVI_DATA_ENGINEER.zip | Novi | Schema, penyimpanan, seeder/importer, ETL, DW, dictionary/DQ |
| 03_OCTAVIA_DATA_ANALYST.zip | Octavia | KPI, EDA, notebook, visualisasi/storytelling |
| 04_ELISABETH_ML_ENGINEER.zip | Elisabeth | Evaluasi rekomendasi, eksperimen ML yang layak, DASI |
| 05_KRISNA_APP_ENGINEER.zip | Krisna | Backend domain/API, UI, autentikasi, integrasi/deployment |

Pembagian final ditentukan dari diff aktual dan dependensi; paket nama di atas belum dibuat. Rekomendasi historis bukan ML terlatih. Jangan mengklaim capaian DASI penuh tanpa evaluasi dan integrasi model atau konfirmasi dosen.

## 2. Pemecahan sprint dan batas aktivasi

| Paket | Ruang lingkup | Status saat S1A-1 |
|---|---|---|
| S1A-1 | Domain opt-in PG-003: kategori/subkategori, fasilitas, alokasi, anggaran expense-only, histori interval, batch atomicity, gerbang storage lama | Dibuat, tes domain lulus; belum diterapkan PM |
| S1A-2 | Domain persetujuan bulanan/target dan keamanan revisi; storage Mongo head/revision, schema, index, seeder/initializer terpisah | Belum dikerjakan; pecah lagi jika diperlukan |
| S1B | API final, scope akses, onboarding dan integrasi database | Belum dikerjakan |
| S2 | Huria 8 menu dan cutover yang kompatibel | Belum dikerjakan |
| S3 | Pusat 7 menu, hierarki, pelaporan/approval | Belum dikerjakan |
| S4 | Import data nyata/pelengkap, ETL, DW, analitik | Belum dikerjakan |
| S5 | Target Des-Nov dan rekomendasi historis | Belum dikerjakan |
| S6 | QA, deployment, akademik | Belum dikerjakan |
| S7 | Handoff role, review, merge, code freeze | Belum dikerjakan |

Keputusan teknis S1A-1: pertahankan paket Go `internal/domain/keuangan`, gunakan `Ruleset=PG-003` hanya pada aggregate baru dari constructor `NewFinalFinance`. Existing `SeedFinance`, API dan DB aktif tetap menggunakan ruleset kosong/legacy. Store lama menolak persistensi final; tidak ada migrasi atau perubahan DB fisik. Usulan DB final tetap `hkbp_keuangan_final_dev`; jangan inisialisasi atau mengalihkan DB pada S1A-1. Fasilitas berlaku per minggu yang belum final, default OFF. Koreksi snapshot yang sudah ada boleh dipertahankan ketika OFF; input fasilitas baru tidak boleh ketika OFF. Kategori induk dengan anak tetap subtotal; transisi expense induk lama ke anak dimulai minggu pertama bulan, tidak merombak anggaran historis. Kategori aktif kembali menyimpan interval aktif terdahulu, bukan menghapus gap. Default master adalah contoh awal yang disetujui secara konseptual, bukan taksonomi resmi seluruh HKBP.

Rincian aktual, manifest, hasil tes dan batasan ada di `perbaikan.md`, `docs/continuity/S1A-1-MANIFEST.csv`, dan `docs/continuity/S1A-1-TEST_RESULTS.txt`. Integrasi Mongo, build seluruh backend, API 55%-only, UI, ETL, seed data nyata dan deployment belum diuji/diimplementasikan pada paket ini. Data historis khusus tetap ditahan untuk validasi; tidak mengubah atau mengimpor Excel saat ini.

## 3. Handover

Baca addendum ini, PG-003 dan `perbaikan.md` sebelum melanjutkan. Status implementasi S1A-1 tidak berarti DB baru/fitur web sudah aktif. Tunggu konfirmasi PM, audit file terpasang dan hasil `go test` lokal, lanjutkan hanya paket berikutnya. Jangan menimpa dokumentasi terdahulu tanpa verifikasi.

---

# ARSIP SPESIFIKASI PG-003 (UTUH)

# PENGEMBANGAN SISTEM KEUANGAN HKBP - KELOMPOK 11

**Checkpoint aktif: PG-003 - 11 Desember 2026, 11.12 WIB**  
**Pemilik keputusan:** Michael, Project Manager  
**Status:** DESAIN FUNGSIONAL DISETUJUI PM DENGAN KOREKSI PG-003; BELUM ADA IMPLEMENTASI.  
**Deadline:** Minggu, 13 Desember 2026, pukul 23.59 WIB, berdasarkan pengumuman dosen yang disampaikan PM. Tidak melakukan perubahan GitHub setelah tenggat; kelayakan presentasi/UAS ditentukan dosen.  
**Dokumen aktif:** `pengembangan.md` di root proyek. `perbaikan.md` adalah log eksekusi setiap sprint, tidak menghapus sejarah.

> **Instruksi untuk AI/chat baru dan seluruh tim:** Baca Bagian A PG-003 ini dahulu sampai selesai. Inilah spesifikasi aktif. Bagian B adalah salinan utuh PG-002 termasuk arsip PG-001 di dalamnya. Semua keputusan lama yang berkonflik dengan PG-003 tidak berlaku. PM menyatakan rancangan sebelumnya yang tidak dikoreksi dianggap disetujui; pertahankan fitur tersebut. Bedakan keputusan bisnis yang disetujui, keputusan teknis yang direkomendasikan, dan pekerjaan yang benar-benar lulus tes. Tidak ada source code, database, model, dataset atau GitHub yang diubah pada PG-003. Jangan mulai coding sebelum instruksi PM. Selanjutnya gunakan `perbaikan.md` dan ZIP patch per sprint, tunggu konfirmasi PM untuk lanjut. Jangan mengulangi desain dari nol atau menanyakan kembali hal yang telah diputuskan.

## A. SPESIFIKASI AKTIF PG-003

### A1. Baseline, sumber dan status yang dapat dibuktikan

| Sumber | Hasil / fungsi |
|---|---|
| `HKBP1.zip` | Baseline terakhir yang telah diverifikasi kembali pada PG-003. SHA-256 `5091f1f856a263f5b809186468103d97af5db20acd03c622d1f9c631684a257c`. ZIP luar 70 entri, CRC lulus. |
| `HKBP1/app/backend.zip` | 74 file, CRC lulus, wrapper `backend/`, rekonstruksi ke `app/backend/`. |
| `HKBP1/app/frontend.zip` | 131 file, CRC lulus, rootless, rekonstruksi ke `app/frontend/`. |
| `HKBP1/app/analytics.zip` | 102 file, CRC lulus, rootless, rekonstruksi ke `app/analytics/`. |
| `pengembangan.md` PG-002 | 137.443 byte; SHA-256 `a77938a413815959346a15544d0b861fa18c77a288e2b820a8d2b6bd5757539f`. Dibaca langsung; seluruh byte dipertahankan dalam arsip Bagian B. |
| `image(20261211-032126).webp` | Screenshot Kelola Keuangan Huria, 1918x982. Menunjukkan laporan pemasukan November 2026, 5/5 laporan, periode minggu, tenggat H+3, status ketepatan, total, Lihat/Edit/Batalkan dan Tutup bulan. Bukti UI yang ada, bukan bukti penerimaan uang Pusat. |
| `Deskripsi_Proyek_DA_DS (1)(1).pdf` dan `Tracking_Progress_Proyek_DA_DS(1).pdf` | Ketentuan yang telah dibaca pada checkpoint sebelumnya dan disalin di PG-001/002. Tidak dilakukan audit PDF baru di PG-003. |
| Excel ringkas Balige 2023-2025 | 1.955 record pemasukan, 19 atribut, 130 minggu kandidat; hasil audit terdahulu. Tidak mengimpor ulang pada PG-003. |
| Excel resmi nasional Jan 2023-Nov 2026 | 47 periode bulanan, 3.869 baris unit, 34 label distrik, 858 pasangan distrik-ressort. Master wilayah tetap dipakai; penggunaan nominal untuk ML nasional ditunda sesuai keputusan terbaru. |

**Source aktual yang dibaca ulang dari arsip pada PG-003:**

- `app/backend/internal/domain/keuangan/allocation.go`: `Allocate(rows []Row)` menghitung `Central` 55%, pembulatan largest remainder agar total mingguan tepat, dan `Local = Amount - Central`. Kode sekarang menerapkan alokasi seragam pada semua baris pemasukan. Belum mendukung fasilitas 100% lokal.
- `app/backend/internal/domain/keuangan/report.go`: `SaveReport` memvalidasi periode, menolak bulan lokal tertutup dan penyimpanan pada hari Minggu periode yang sama, menjalankan `Allocate` untuk pemasukan, menyimpan report dan `FirstSaved`/waktu update, memvalidasi kas. `Close` memerlukan laporan pemasukan dan pengeluaran lengkap untuk bulan lampau. `SavePlan` masih menerima jenis rencana pemasukan/pengeluaran.
- `app/backend/internal/repository/keuangan/store.go`: collection `keuangan_huria` (head), `kategori_keuangan`, `laporan_mingguan`, `rencana_bulanan`, `penutupan_bulanan`, `saldo_awal`, `riwayat_perubahan`. Revisi immutable terpisah, head refs memilih revisi aktif, CAS menerbitkan perubahan logis. Pertahankan prinsip tersebut.
- `app/backend/internal/handler/keuangan/server.go`: `GET /api/keuangan/pusat` sekarang mengembalikan `gross`, `local`, `central`, `reported`, `expected`, `closed`, `source: SIMULASI`; belum ada approval bulanan. Field gross/local harus dikeluarkan dari kontrak Pusat. Endpoint health masih mengharuskan metadata finance SIMULASI; perlu diperbarui agar readiness berdasarkan schema/integritas, bukan asal data. Role guard HURIA/PUSAT_HKBP sudah ada tetapi harus diperluas untuk kontrak baru.
- Kesimpulan: pengguna benar bahwa pembagian sudah dihitung dan tersimpan pada rincian laporan; approval Pusat dan ledger penerimaan tervalidasi adalah fungsi baru, bukan fitur yang sudah ada.
- Audit lama HKBP1: 14 Go domain terisolasi, 14 Node dan 2 ETL fixture lulus; bukan tes baru PG-003. Full build, Mongo live, browser, model, deployment belum diuji ulang. Model lama Pelean per sesi dan warehouse legacy tidak menjadi acuan analitik final.

**Struktur folder yang wajib dipertahankan:**

```text
HKBP/
  app/
    backend/
    frontend/
    analytics/
  data/
    local/
    processed/
    sample/
    synthetic/
  docs/
    proposal/
  etl/
  models/
  notebooks/
  paper/
  reports/
    weekly/
  scripts/
  warehouse/
  .gitignore
  README.md
  pengembangan.md
  perbaikan.md
```

Jika PM mengirim ZIP komponen baru, periksa hash dan struktur lalu gabungkan secara konseptual ke root yang sama. Jangan mengambil HKBP (3), HKBP2/HKBP3 atau patch lama sebagai baseline pengganti. Jangan membuat folder `v2`, root aplikasi tambahan, atau mengganti nama tanpa kebutuhan yang jelas. Semua langkah aktual harus disesuaikan ulang dengan baseline yang benar-benar diserahkan pada awal sprint.

### A2. Register keputusan aktif dan batas ruang lingkup

| ID | Keputusan | Status |
|---|---|---|
| PG3-K01 | Desain PG-002 yang tidak dikoreksi PM dipertahankan. PG-003 mengungguli konflik. | DISEPAKATI |
| PG3-K02 | Hanya dua role HURIA dan PUSAT_HKBP. Distrik/ressort hierarki, tanpa akun sendiri. | DISEPAKATI |
| PG3-K03 | Hierarki kategori induk dan subkategori opsional, kategori langsung tetap dapat diinput, accordion, tambah anak per induk. | DISEPAKATI |
| PG3-K04 | Rincian sesi pagi/siang ditunda. Tidak menghidupkan kembali kehadiran atau sesi lama, tidak menambah grain input sekarang. | DITUNDA |
| PG3-K05 | Pemasukan biasa 45% lokal dan 55% Pusat; fasilitas 100% lokal. Tidak ada selector alokasi bebas. | DISEPAKATI |
| PG3-K06 | Fasilitas Gereja menu opsional mandiri, default OFF per Huria; conditional input, tabel dan ekspor, histori tidak hilang. | DISEPAKATI |
| PG3-K07 | Dashboard Huria internal saja; KPI dibandingkan dengan histori Huria sendiri. | DISEPAKATI |
| PG3-K08 | Anggaran hanya pengeluaran bulanan; target/risk penerimaan Huria dihapus. Kas, reserve, closing tetap. | DISEPAKATI |
| PG3-K09 | Data Tabel Huria dan Pusat filter ringkas tanpa ruang kosong, fungsi filter relevan tetap. | DISEPAKATI |
| PG3-K10 | Huria 8 menu; Pusat 7 menu (tambahan Kelola Pelaporan). | DISEPAKATI |
| PG3-K11 | Pusat menerima laporan pemasukan mingguan otomatis setelah save berhasil; rincian hanya bagian Pusat. | DISEPAKATI |
| PG3-K12 | Pusat memilih distrik -> ressort -> Huria -> bulan, memeriksa daftar minggu, validasi satu kali untuk seluruh bulan setelah bulan berakhir dan laporan pemasukan lengkap. | DISEPAKATI |
| PG3-K13 | Approval mengubah status diterima dan menambah penerimaan/kas administrasi Pusat dari total 55% minggu yang sah; Huria memperoleh status/notifikasi. | DISEPAKATI; definisi kas administratif vs kas bank dijelaskan A5 |
| PG3-K14 | Approval harus idempotent, berdasarkan revisi yang disetujui, audit aktor/tanggal; koreksi setelah approval tidak boleh mengubah kas diam-diam. | DEFAULT TEKNIS PENGAMAN |
| PG3-K15 | Kelola Pelaporan menyimpan histori setiap bulan/Huria dan rincian minggu/kategori, menggunakan desain navigasi Wilayah & Huria. | DISEPAKATI |
| PG3-K16 | Dashboard, Data Tabel, Visualisasi dan target Pusat hanya menggunakan nominal central eligible. Tidak ada local, bruto, fasilitas, pengeluaran atau anggaran Huria pada API. | DISEPAKATI |
| PG3-K17 | Dashboard Pusat grafik tahunan kalender 2023-2026 dan EDA/storytelling khusus penerimaan Pusat; bedakan reported dengan approved. | DISEPAKATI; default analitik approved A6 |
| PG3-K18 | Filter wilayah checklist lama, kategori/subkategori union; tidak comparable disabled; fasilitas tidak memiliki nominal Pusat. | DISEPAKATI |
| PG3-K19 | Target khusus Pusat, per Huria per siklus Desember-November, histori dan pencapaian pada detail Huria; tidak ada pengeluaran. | DISEPAKATI |
| PG3-K20 | Rekomendasi target dari perbandingan dua siklus penerimaan bulanan tervalidasi yang lengkap, kenaikan/penurunan nominal dan persentase, formulir dapat diedit Pusat. | DISEPAKATI |
| PG3-K21 | Rumus pertumbuhan adalah analisis deterministik, bukan trained ML. Fokus implementasi sekarang pada rekomendasi target; model lintas Huria nasional ditunda ke roadmap, tidak membuat akun ribuan Huria. | DISEPAKATI / BATAS KLAIM |
| PG3-K22 | Form target tetap memuat A, B, growth, baseline, target final dan tabel target/realisasi/pencapaian; area ML hanya tampil jika model benar-benar tersedia. | DISEPAKATI |
| PG3-K23 | Kelola Wilayah & Huria: tambah distrik, tambah ressort, generate akun Huria pada ressort; login akun baru harus berfungsi. | DISEPAKATI |
| PG3-K24 | Satu master organisasi; managed subset awal dua jalur saja. Direktori lengkap tetap ada; tidak duplikasi master atau membuat ribuan akun. | DISEPAKATI |
| PG3-K25 | Penambahan hierarki/account otomatis terlihat di Kelola Pelaporan, Target dan filter wilayah analitik sesuai cakupan managed. | DISEPAKATI |
| PG3-K26 | MongoDB baru terpisah, DB lama tidak dihapus. `hkbp_keuangan_final_dev` nama usulan yang dipakai jika PM tidak memilih nama lain. | DISEPAKATI arah DB baru; nama DEFAULT TEKNIS |
| PG3-K27 | Data operasional detail nyata yang tersedia adalah pemasukan Balige; lengkapi Simaremare Jae, 2026, pengeluaran, saldo/anggaran dan histori demo sesuai kebutuhan. | DISEPAKATI untuk demo |
| PG3-K28 | UI keuangan tidak perlu menempel label pada setiap sel/angka; lingkungan demo dan provenance harus jujur. Tidak mengklaim generated/derived sebagai transaksi asli, approval nyata, atau validasi empiris ML. | BATAS INTEGRITAS DATA |
| PG3-K29 | ETL/warehouse keuangan terbaru, dukung hierarchy, fasilitas, approval, target, data real dan pelengkap; tidak bergantung schema legacy. | DISEPAKATI |
| PG3-K30 | Studio disetujui dosen menurut PM; tambah Sankey dan Small Multiples pada dropdown Tipe grafik lama, KPI komparatif, EDA, cross-filter/drill-down. | DISEPAKATI |
| PG3-K31 | Setiap sprint satu ZIP file lengkap yang terdampak, path asli, perbaikan.md, histori, daftar perubahan, tes aktual, panduan dan konfirmasi antar-paket. | DISEPAKATI |
| PG3-K32 | PG-003 dokumentasi/desain saja, mulai S1 setelah PM memberi instruksi. | DISEPAKATI |

**Supersession wajib:** PG-002 A5/A13 yang menyebut 6 menu Pusat diganti 7 menu. A3/A7/A9 yang hanya menyebut rekap tanpa approval diperluas dengan approval bulanan, snapshot dan kas administratif. A7.3 rancangan pelatihan panel nasional dipindahkan ke roadmap opsional; bukan syarat generate akun. Target lokal Huria dari PG-001/versi sebelumnya tetap dibatalkan. Penggunaan bruto/local/fasilitas di Pusat dan data sesi/kehadiran legacy tetap dilarang. Semua ketentuan akademik yang masih berlaku dipertahankan; menunda ML bukan berarti syarat DASI otomatis gugur. Istilah `Kelola Target`/`Target Tahunan` merujuk halaman sidebar `Target` yang sama, bukan dua menu. Sesi ibadah ditunda, tidak menunggu keputusan tersebut untuk mulai S1.

### A3. Kontrak bisnis lintas fitur

#### A3.1. Kepemilikan dan akses

| Data/aksi | Huria | Pusat HKBP |
|---|---|---|
| Pemasukan/pengeluaran, kas, saldo awal, reserve, anggaran | Baca/tulis hanya milik sendiri | Tidak dapat membaca/tulis |
| Master kategori dan subkategori lokal | Kelola milik sendiri | Hanya metadata kategori penerimaan eligible yang diperlukan untuk analitik |
| Fasilitas | Kelola sendiri, default OFF | Tidak mengelola/membaca nominal; jika opsi metadata ditampilkan harus disabled |
| Laporan mingguan | Input, lihat, koreksi/batal sesuai status; lihat status penerimaan bulan miliknya | Baca projection central, periksa bulan, approve/reopen terkontrol |
| Penerimaan Pusat tervalidasi | Lihat status laporan sendiri; tidak melihat kas Pusat total | Baca dan validasi sesuai semua Huria managed |
| Target tahunan | Tidak dapat membaca atau menulis, termasuk API/notification/export | Menetapkan dan memonitor |
| Perbandingan antar-Huria | Tidak | Ya, hanya nominal central |
| Master wilayah lengkap | Baca | Baca |
| Tambah distrik/ressort, generate akun | Tidak | Ya |

Peran dan scope harus ditegakkan server-side; jangan menyembunyikan saja di React. DTO Pusat tidak berisi `gross`, `local`, `facilityAmount`, `expense`, `cash`, `reserve`, local budget, identitas pemberi persembahan, dan nilai yang memungkinkan kebocoran dari endpoint lama. Jangan mengirim finance object penuh ke Pusat. Semua query, export, analytics, cache, notification, debug log dan future ML harus mematuhi scope. Otorisasi Huria harus berdasarkan token/session dan identity server, bukan parameter Huria dari client.

#### A3.2. Kalender dan pelaporan

- Senin-Minggu WIB; bulan dan siklus tahunan berdasarkan tanggal Minggu akhir pekan, bukan tanggal save atau publish warta.
- Minggu yang sudah selesai baru dapat disimpan sebagai laporan final mulai Senin berikutnya. Tenggat laporan H+3 (Rabu setelah Minggu), bukan tenggat pembayaran. Laporan terlambat boleh masuk dengan audit; ketepatan memakai waktu first save asli. Koreksi tidak mengubah first save.
- Satu laporan aktif per Huria, Minggu dan jenis PEMASUKAN/PENGELUARAN. Checkbox tak dipilih pada batch yang dikonfirmasi = nol; belum membuat batch = missing, bukan nol. Jangan menghitung minggu yang belum berakhir atau sebelum tanggal onboarding/start sebagai kewajiban. Untuk siklus target penuh, periode awal yang parsial ditandai.
- Penutupan bulan Huria lokal berbeda dari approval Pusat. `Tutup bulan` Huria tetap berhubungan dengan kelengkapan lokal dan cadangan anggaran. Pusat hanya memeriksa laporan pemasukan; jangan mensyaratkan pengeluaran lokal atau memperlihatkan nominalnya. Tidak otomatis menutup bulan Huria ketika Pusat approve. Perubahan setelah approval tunduk A5.5.

#### A3.3. Alokasi dan kas lokal

- Biasa: backend menghitung central 55% dari ordinary eligible dengan integer rupiah dan largest remainder untuk rekonsiliasi kategori dalam satu batch. Local = ordinary - central. Pertahankan aturan rounding existing, termasuk tie-break ID stabil. Fasilitas dihitung di luar basis 55%, central=0, local=nominal fasilitas.
- `gross = ordinary + facility`; `central = rounded55(ordinary)`; `local = ordinary - central + facility`. Tidak mengalokasikan 55% dari fasilitas. Parent subtotal dari anak tidak dihitung lagi sebagai transaksi.
- `kas_aktual_huria = saldo_awal + penerimaan_local - pengeluaran_aktual`. `kas_tersedia = kas_aktual - sisa_cadangan`. Cadangan anggaran pengeluaran bukan pengeluaran aktual. Target Pusat tidak pernah mengubah kas Huria. Approval tidak memotong lagi 45/55 dan tidak mengurangi kas Huria dua kali.
- Contoh uji (ilustrasi): ordinary Rp10.000.000, fasilitas Rp2.000.000, expense Rp3.000.000. Bruto Rp12.000.000, central Rp5.500.000, local Rp6.500.000, kenaikan kas Huria Rp3.500.000. Approval bulan hanya mencatat bagian central yang sudah dihitung sebelumnya.
- Pengecualian historis asli: 100% Huria nonfasilitas, transitori, campuran dan selisih sumber tidak boleh dipaksa menjadi fasilitas atau dialokasi 55% ulang. Simpan nominal asli di staging/arsip, validasi dan tahan impor operasional sampai mapping yang sah disetujui. Rancangan dua aturan operasional baru tidak mengubah fakta historis.

### A4. Spesifikasi final delapan menu Huria

Semua menu tetap mengikuti design system HKBP1 (sidebar navy, komponen shared yang relevan), mempertahankan fungsi yang sudah berjalan. Tidak menghidupkan halaman prediksi Pelean/monitoring setoran lama. Perubahan tampilan harus konsisten desktop dan mobile.

| Menu | Perilaku akhir |
|---|---|
| Dashboard | Analitik internal Huria sendiri: kas, bruto, lokal, alokasi Pusat, pengeluaran; tren mingguan/bulanan, histogram, distribusi, kategori, EDA dan storytelling. KPI pembanding antarperiode milik sendiri, tanpa target penerimaan dan perbandingan gereja lain. |
| Data Tabel | Rekap pemasukan/pengeluaran mingguan, bulanan, tahunan; filter periode, tanggal/bulan, kategori/subkategori, dasar nominal yang relevan, pencarian/sort, export CSV dan Custom Excel; layout ringkas, subtotal hierarki, fasilitas conditional. |
| Visualisasi | Pertahankan Studio yang disetujui dosen. Filter existing, kategori/subkategori, 10 grafik existing + Sankey/Small Multiples di dropdown Tipe grafik. Gunakan data scope sendiri, drill-down, cross-filter, tooltip, tidak menambah panel kosong. |
| Kelola Kategori | Master biasa pemasukan/pengeluaran dengan induk dan anak opsional, accordion, tambah/edit/nonaktifkan/aktifkan kembali secara aman, mapping canonical. Tidak memuat fasilitas. |
| Kelola Keuangan | Input satu batch mingguan per jenis, hierarchical checklist, nominal per leaf, tambah kategori inline, preview backend, histori Lihat/Edit/Batalkan, deadline H+3, status penerimaan bulanan Pusat, Tutup bulan lokal. Fasilitas tampil hanya jika aktif untuk input baru. |
| Anggaran | Hanya anggaran pengeluaran per bulan, cadangan, kas tersedia, realisasi, peringatan over-budget, pelepasan cadangan ketika ditutup. Tidak ada target pemasukan, risk/forecast target atau data target Pusat. |
| Fasilitas Gereja | Default OFF, toggle enable/disable mandiri, parent Fasilitas Gereja dan subkategori sewa gedung/bangku/properti sesuai kebutuhan. Semua nominal 100% lokal. Tidak ada booking, inventory atau payment gateway dalam scope. |
| Wilayah & Huria | Direktori lengkap resmi distrik, ressort, Huria, pencarian/navigasi. Baca saja, tidak generate akun dan tidak membuka data keuangan Huria lain. |

#### A4.1. Kategori dan subkategori

Contoh default biasa: Pelean Ibadah Umum -> Pelean 1A, 1B, II; Ibadah Sekolah Minggu -> Pelean Gereja dan pos sesuai Huria; Pelean Tahunan tanpa anak. Contoh bukan daftar resmi semua gereja. Pengeluaran juga menggunakan hierarki sesuai kebutuhan lokal. Semua ID stabil; kategori induk dan leaf harus satu pemilik, satu jenis dan relasi valid, bukan mapping grup canonical. Kategori tanpa anak adalah leaf sah; bila punya anak, nominal parent adalah subtotal derived, bukan input transaksi tambahan. Jika kategori lama yang pernah menerima pencatatan langsung diberi anak, pertahankan histori leaf lama dan effective date; jangan rewrite transaksi lama. Edit/nonaktifkan tidak menghapus histori. Grain anggaran mengikuti leaf aktif yang sah, subtotal parent dihitung dari anak, jangan reserve ganda. Jangan menjadikan nama jemaat sebagai subkategori. Rincian sesi pagi/siang ditunda; penambahan di masa depan harus menilai schema, API, UI dan ETL, tidak dijanjikan cukup satu kolom saja.

#### A4.2. Fasilitas ON/OFF

Status per Huria, bukan global. Fasilitas diaktifkan mandiri tanpa persetujuan Pusat; sediakan default parent dan pengelolaan subkategori. Ketika belum pernah aktif, jangan tampilkan kategori/kolom fasilitas di input, tabel/export atau filter. Ketika OFF setelah mempunyai histori, hentikan input baru; histori, saldo, laporan yang telah disimpan dan export periode historis yang relevan tetap utuh. Tampilan historis menampilkan fasilitas jika relevan agar total dapat direkonsiliasi; jangan menghilangkan saldo karena toggle. Effective dates diperlukan untuk koreksi histori dan keterbacaan periode. Fasilitas bukan penerimaan Pusat walaupun kedua Huria memilikinya.

#### A4.3. Anggaran dan penutupan lokal

Kas awal Rp10 juta, anggaran Rp5 juta => kas aktual Rp10 juta, reserve Rp5 juta, tersedia Rp5 juta. Setelah pengeluaran Rp2 juta sesuai anggaran => kas aktual Rp8 juta, reserve Rp3 juta, tersedia Rp5 juta. Overbudget hanya jika kas tersedia cukup dan diberi peringatan. Tolak transaksi atau revisi yang menyebabkan kas/cadangan tidak valid. Tutup bulan mengikuti kelengkapan lokal pemasukan dan pengeluaran; lepaskan sisa reserve, saldo aktual carry-forward. Reopen harus beralasan dan tidak membatalkan approval Pusat secara diam-diam. Hapus rencana jenis pemasukan dari schema, seeder, API, UI, export, notification dan warehouse, bukan hanya mengganti nama menu.

#### A4.4. KPI, EDA, layout filter

Pembanding minimal empat kartu: uang kas vs saldo akhir periode sebanding; bruto vs bruto periode sebelumnya; pemasukan lokal vs lokal sebelumnya; alokasi Pusat vs central sebelumnya; pengeluaran vs anggaran atau periode sebelumnya. Tidak menggunakan target Pusat sebagai pembanding. Untuk bulan berjalan bandingkan cakupan setara; jika pembanding nol/tidak tersedia, tampilkan N/A dan nominal, bukan persen palsu. Dashboard EDA existing (`components/huria/dashboard/`) memakai tren, mean/median histogram, kategori terbesar, net dan narasi otomatis; perbarui data hierarki dan fasilitas, label histogram sebagai observasi kategori-minggu jika memang itu grain. Insight diturunkan dari data, bukan hardcode. Data Tabel: pindahkan checklist ke dropdown/accordion compact dengan area scroll independen, susun field tanggal/mode/dasar nominal dalam grid responsif, rekap langsung di bawah filter. Tidak menghapus filter yang relevan. Status laporan Pusat tampil sebagai status bulanan, terpisah dari status ketepatan minggu dan penutupan bulan lokal.

### A5. Fitur baru Pusat: Kelola Pelaporan

#### A5.1. Tujuan dan alur final

Huria tidak mengirim data dua kali. Ketika `SaveReport` pemasukan berhasil dan revisi aktif diterbitkan, bagian central sudah tersedia bagi Pusat melalui projection server. Tidak perlu tombol kirim tambahan. Jika save gagal, tidak ada laporan Pusat baru. Pusat tidak membuat atau mengedit nominal pemasukan Huria. Pusat dapat membaca setiap minggu dan kategori eligible kapan saja, tetapi menyetujui satu bulan sekaligus hanya setelah bulan berakhir dan semua minggu pemasukan yang diwajibkan lengkap. Simpan status approval per Huria-bulan, bukan per baris kategori atau per minggu. Pusat membuka histori dari level Huria.

```text
Huria simpan laporan pemasukan mingguan
  -> hitung dan persist ordinary 45/55 + facility 100/0
  -> publish revisi aktif (satu batch)
  -> Pusat melihat bagian central per minggu/kategori, status belum diproses
  -> semua minggu expected telah tercatat + bulan sudah selesai
  -> Pusat membuka detail, review, klik centang validasi + konfirmasi
  -> server periksa ulang role, periode, kelengkapan, versi/revisi
  -> satu approval bulan aktif + snapshot rincian central + audit
  -> penerimaan Pusat tervalidasi tercatat satu kali
  -> Huria melihat status Diterima dan notifikasi (tanpa data lokal bocor)
  -> Dashboard/rekap/warehouse/target memakai approval aktif
```

#### A5.2. Navigasi dan rancangan UI

Gunakan pola Wilayah & Huria yang sudah disetujui: breadcrumb, daftar/card/cari/pagination konsisten, tidak membuat level akun baru.

1. Sidebar Kelola Pelaporan -> daftar distrik managed, indikator jumlah Huria/periode perlu diproses.
2. Klik distrik -> daftar ressort managed dalam distrik.
3. Klik ressort -> daftar Huria managed, status bulan terpilih dan jumlah laporan masuk/expected; hanya bagian central. Huria baru tampil meski belum memiliki laporan.
4. Klik Huria -> halaman detail dan histori bulan (pilih tahun/bulan). Header identitas, bulan, status, jumlah minggu masuk/expected, total central dilaporkan, total diterima. Tabel: Minggu, periode Senin-Minggu, tenggat, status ketepatan, jumlah central, lihat rincian kategori/subkategori eligible. Jangan mengirim nilai bruto/local/fasilitas/expense.
5. Histori setiap bulan menampilkan total, status, waktu/aktor persetujuan yang sesuai akses dan detail snapshot. Tombol centang Validasi bulan hanya enable jika server menyatakan siap. Konfirmasi menampilkan Huria, bulan, total dan jumlah minggu. Setelah sukses, tombol tidak bisa approve kedua kali, status menjadi Diterima. Bila konflik, tampilkan muat ulang.
6. Huria mendapatkan informasi Diterima pada halaman laporan/notification center; status terkait bulan dan versi approval, tidak dikirim sebagai klaim transfer bank. Gunakan notifikasi in-app yang sudah tersedia/diadaptasi; idempotent per event approval, tidak memerlukan WhatsApp/email.

Contoh UI/data fixture November 2026 (nominal ilustratif, bukan isi screenshot atau data asli):

| Minggu | Tanggal akhir | Central Rp | Status |
|---|---|---:|---|
| 1 | 1 Nov | 1.000.000 | Tercatat |
| 2 | 8 Nov | 1.100.000 | Tercatat |
| 3 | 15 Nov | 900.000 | Tercatat |
| 4 | 22 Nov | 1.200.000 | Tercatat |
| 5 | 29 Nov | 800.000 | Tercatat |
| Total | 5/5 | 5.000.000 | Siap validasi setelah bulan berakhir |

Jika minggu kelima belum masuk, tombol disabled, total reported hanya Rp4.200.000, tidak menambah penerimaan tervalidasi. Setelah kelima minggu lengkap dan approve berhasil, total diterima Rp5.000.000. Dua kali klik tetap Rp5.000.000. Tidak ada penghitungan 55% lagi terhadap Rp5.000.000.

#### A5.3. State machine dan makna kelengkapan (default teknis)

| State sistem (usulan enum) | Label UI | Kondisi | Validasi |
|---|---|---|---|
| NOT_REPORTED | Belum ada laporan | Belum ada batch pemasukan yang diwajibkan | Disabled |
| PENDING | Belum diproses | Sebagian/semua minggu masuk tetapi bulan belum berakhir atau ada minggu missing | Disabled |
| READY | Siap divalidasi | Bulan lampau, semua expected income weeks ada, periode dan versi sah | Enabled |
| ACCEPTED | Diterima | Approval aktif untuk snapshot revisi yang disetujui | Disabled |
| REOPENED | Perlu validasi ulang | Approval dibuka kembali dengan alasan/audit, perbaikan menunggu approval baru | Sesuai kelengkapan/akhir bulan |

`NOT_APPLICABLE` untuk bulan sebelum onboarding/di luar periode aktif, tidak dapat diapprove. Periode yang tidak memiliki minggu expected bukan bukti penerimaan nol. Explicit zero report dihitung sebagai laporan lengkap dan memiliki central nol. Minggu yang sudah lewat H+3 tetap boleh dilaporkan; approval dapat dilakukan segera setelah bulan selesai dan semua laporan tersedia, tidak perlu menunggu H+3 jika semua sudah masuk. Tanggal approval tidak mengganti tanggal periode penerimaan. `firstSavedAt` menentukan tepat waktu/terlambat; `ACCEPTED` bukan status ketepatan. `closed` lokal bukan status approval. Status READY/PENDING harus dihitung backend, bukan hanya dari warna tombol frontend.

#### A5.4. Penerimaan Pusat / kas administratif dan sumber kebenaran

Definisi yang diperlukan untuk mencegah salah klaim: klik centang memvalidasi laporan dan mengakui bagian Pusat secara administratif. PM meminta total tersebut masuk kas Pusat. Pada scope sekarang, belum ada bukti transfer atau rekonsiliasi rekening dan belum ada pengeluaran Pusat. Jadi implementasikan **Penerimaan Pusat Tervalidasi** (dapat dilabeli Kas Penerimaan Pusat pada demo dengan keterangan basis validasi laporan), bukan saldo bank atau bukti transfer nyata. Tidak membuat rekening, tanggal pembayaran, tunggakan, pembayaran aktual atau pengeluaran Pusat fiktif. Jika pihak HKBP menetapkan approval sekaligus konfirmasi pembayaran dengan bukti, kontrak pembayaran dapat dikembangkan secara terpisah. Dashboard tidak menyatakan uang fisik diterima tanpa bukti.

- Sumber laporan pending: revisi income aktif yang direferensikan head Huria, bukan seluruh dokumen revision lama.
- Sumber penerimaan diterima: approval bulan aktif yang memuat jumlah integer central, periode, daftar ref revisi laporan dan snapshot rincian eligible. Hitung jumlah accepted bulan satu kali. Tidak menambah nominal ke counter kas terpisah yang rawan duplikasi; total ledger berasal dari active approved records (atau materialisasi yang dapat dibangun ulang, bukan sumber kebenaran kedua).
- `reported_central(huria,month) = sum(active weekly central)`; `accepted_central(huria,month) = snapshot total bila approval ACCEPTED, selain itu tidak ada penerimaan tervalidasi untuk bulan tersebut`. Pending bukan nominal accepted=0 secara semantik; tampilkan status/missing terpisah. `central_receipts_total = sum(approved active month totals)`. Nilai target realisasi dan KPI default memakai accepted; pending dapat ditampilkan sebagai KPI terpisah dengan label jelas. Jangan menjumlah reported+accepted, atau week+month+annual sekaligus. Tidak mengurangi kas Huria pada approval.
- Tanggal data: periode kalender dari akhir minggu; tanggal approval digunakan audit dan, jika perlu, analitik waktu proses. Jangan memindahkan November ke Desember hanya karena diterima Desember. Target memakai periode Des-Nov.

#### A5.5. Revisi, keamanan dan atomicity

Default teknis yang disarankan: sebelum approval, Huria dapat edit/batal sesuai aturan lokal; Pusat selalu melihat revisi terbaru dan readiness dihitung ulang. Pada approve, gunakan expected head version dan refs income dari preview; server mengecek ulang semuanya. Jika data berubah sejak preview, respons konflik (409), Pusat wajib review ulang. Approval idempotent per Huria-bulan dan revision snapshot. Retry/network failure tidak membuat kredit kedua.

Setelah diterima, jangan izinkan edit/batal laporan pemasukan pada bulan tersebut sampai Pusat membuka kembali approval secara terkontrol dengan alasan (default kebijakan aman). Laporan pengeluaran/anggaran lokal tetap mengikuti aturan lokal, tidak terekspos Pusat. Jika Huria telah menutup bulan secara lokal, reopen lokal juga diperlukan untuk koreksi sesuai mekanisme existing. Reopen oleh Pusat mencatat histori reversal/invalidation approval; keluarkan approval lama dari total aktif secara atomik, lalu koreksi dan approve ulang. Simpan snapshot dan histori lama; jangan delete permanen. Contoh: approved Rp5 juta, koreksi setelah reopen menghasilkan Rp5,2 juta. Total final Rp5,2 juta, bukan Rp10,2 juta. Target final yang sudah ditetapkan tidak otomatis berubah; pencapaian/analitik diperbarui, basis saran tersimpan untuk audit.

**Rancangan storage:** pertahankan immutable revisions + CAS head yang ada. Tambah jenis revision/refs approval bulan dalam head yang sama (atau implementasi setara yang terbukti atomic); stage dokumen lengkap lalu publikasikan melalui satu CAS. Persetujuan dan penguncian income harus memakai head/state publikasi yang sama sehingga edit Huria tidak balapan dengan approve Pusat. Approval revision yang gagal CAS tidak terpublikasi, tidak dihitung oleh rekap/ETL. Jangan menulis counter pusat dan approval dalam dua operasi non-atomic yang bisa setengah sukses. Jika memilih transaction multi-document, perlu replica set nyata; jangan diam-diam mewajibkannya di Mongo standalone laptop. Audit aktor role, waktu, alasan, idempotency key/refs, before/after. Notifikasi diturunkan dari event/state yang committed; jangan mengirim sebelum approval sukses. Uji click ganda, konflik edit vs approve, retry, reopen, cancel, missing, zero, unauthorized.

### A6. Spesifikasi final tujuh menu Pusat HKBP

| Menu | Perilaku akhir |
|---|---|
| Dashboard | Grafik utama total penerimaan bagian Pusat per tahun kalender 2023-2026, per Huria/total managed scope; KPI komparatif dan EDA/storytelling. Pending dan accepted dibedakan. Tidak menampilkan bruto/local/pengeluaran/fasilitas. |
| Data Tabel | Rekap central eligible per wilayah, kategori, subkategori, periode; filter distrik-ressort-Huria checklist, compact, mingguan/bulanan/tahunan; export CSV/Excel central-only. |
| Visualisasi | Filter wilayah checklist seperti sistem lama, kategori/subkategori mengikuti Huria terpilih; noncomparable disabled; tipe grafik existing + advanced relevan; cross-filter/drill-down. Hanya nilai central. |
| Kelola Pelaporan | Fitur A5: navigasi organisasi, rincian mingguan, validasi satu bulan, status, histori dan penerimaan Pusat tervalidasi. |
| Target | Fitur A7: navigasi organisasi, detail per Huria, histori tahunan, rekomendasi pertumbuhan, target final editable, pencapaian. |
| Kelola Wilayah & Huria | Fitur A8: tambah distrik/ressort, generate akun Huria pada ressort, status managed dan login. |
| Wilayah & Huria | Direktori master organisasi lengkap, tanpa membuat akun otomatis. |

Pusat tidak memiliki Kelola Kategori, Kelola Keuangan, Fasilitas Gereja, Anggaran atau akses ke kas internal Huria. Tidak ada menu ML terpisah yang wajib. Halaman Target mengintegrasikan rekomendasi dan, di masa depan, model bila valid.

#### A6.1. Dashboard Pusat dan pertanyaan EDA

Pertahankan gaya Dashboard Huria. Default dataset finansial Dashboard/Data Tabel/Visualisasi Pusat adalah laporan bulan approved, termasuk rincian central pada snapshot. Kelola Pelaporan adalah tempat pending/detail masuk. Jika nanti diberi filter `Dilaporkan` vs `Diterima`, keduanya wajib diberi label, dipisah, dan tidak dijumlahkan. Default ini adalah keputusan teknis untuk konsistensi dengan kebutuhan target, bukan pembatasan atas hak melihat laporan masuk. Cash Pusat tidak dicampur dengan kas Huria. Penerimaan bagian Pusat dinyatakan berdasarkan validasi laporan, bukan transfer bank.

KPI: total penerimaan tervalidasi (vs periode sebanding sebelumnya), rata-rata per Huria yang valid (vs periode sebelumnya), target tahunan aggregate untuk cohort yang memiliki target (vs siklus sebelumnya bila ada), pencapaian (actual/target, gap), kelengkapan laporan (approved/expected atau reported/expected dengan label berbeda), pending amount sebagai informasi terpisah. Gunakan minimal 4 pembanding yang benar. Jangan memasukkan Huria tanpa target ke denominator attainment atau menganggap tanpa laporan nol. Scope chart tahunan 2023-2026 hanya managed Huria yang tersedia, bukan seluruh nasional; total 2026 sampai tanggal tersedia (tidak membuat laporan masa depan). Kalender Jan-Des berbeda dengan siklus target Des-Nov; label keduanya jelas.

| Grafik/pertanyaan | Analisis | Grain dan perlindungan |
|---|---|---|
| Total penerimaan setiap tahun? | Bar/line kalender 2023-2026, total dan tiap Huria, perubahan | Approved central, tahun belum lengkap diberi cakupan |
| Huria mana memberi kontribusi terbesar? | Horizontal bar/ranking, pangsa total | Dua demo Huria dulu; perluasan otomatis managed baru |
| Bagaimana fluktuasi bulanan? | Line/Small Multiples, bulan tertinggi/terendah, pola | Bulan missing bukan nol; skala sebanding |
| Kategori apa yang dominan? | Bar/Treemap/Donut dengan subtotal leaf | Canonical comparable, central eligible saja |
| Bagaimana pola periode dan wilayah? | Heatmap/Box Plot distribusi per Huria-bulan | Jumlah observasi dan periode lengkap |
| Apakah target tercapai? | Target vs realisasi, % dan gap | Siklus Des-Nov, target yang benar-benar ditetapkan |
| Bagaimana kelengkapan dan proses laporan? | Bar/status reported/approved per periode | Tidak mencampur nominal dan jumlah laporan |

Setiap grafik utama dapat diikuti pertanyaan bisnis, temuan angka dan kesimpulan otomatis ala Huria. Jangan menulis temuan aktual jika dataset belum tersedia. Analisis/statistik harus mencerminkan filter dan snapshot. Storytelling standalone sesuai rubrik dapat memakai subhalaman/tab dari Dashboard, tidak wajib menu tambahan bila dosen menerima bentuk existing. Histogram dan boxplot berdasarkan grain yang dijelaskan. Visualisasi advance Pusat jangan memakai Sankey 45/55 yang membocorkan local; gunakan aliran central dari wilayah ke kategori/total bila relevan. Huria dapat memakai Sankey alokasi sesuai akses. Small Multiples dapat dipakai kedua role.

#### A6.2. Filter kategori dan wilayah

Pakai shared selector hirarki berbasis satu master, scope managed untuk fitur finansial, scope penuh untuk direktori. Pilih distrik berarti pilih descendants managed yang tersedia; indeterminate state jika sebagian dipilih. Pencarian dan expand/collapse. Tidak ada ruang kosong panel besar. Pada satu Huria, tampilkan kategori eligible yang dimiliki pada periode. Pada beberapa Huria, union kategori untuk daftar, pilih hanya intersection yang definisinya comparable dan berlaku pada cakupan pilihan. Cocokkan canonical group/identity, bukan sekadar nama mirip; kategori lokal unik dapat ditampilkan disabled bila salah satu Huria tidak punya. Data missing berbeda dari kategori tidak dimiliki. Fasilitas bisa tampak disabled sebagai metadata jika disepakati, tanpa nominal; walaupun dua Huria ON tetap tidak eligible untuk central. Parent subtotal bukan leaf tambahan. Perubahan hierarki atau kategori me-refresh daftar dan membersihkan pilihan tidak valid tanpa menimpa histori. Export mengikuti filter dan kontrak akses yang sama, tidak ada hidden columns local/gross.

### A7. Target tahunan Pusat (scope implementasi sekarang)

#### A7.1. Alur bisnis dan sumber data

Pusat menetapkan target penerimaan tahunan untuk setiap Huria, berdasarkan **penerimaan bagian Pusat yang sudah disetujui bulanan**, bukan uang lokal atau pengeluaran. Alur: Kelola Pelaporan approve bulan -> rekap approved central -> agregasi 12 bulan Des-Nov -> banding dua siklus lengkap -> rekomendasi berdasarkan growth -> Pusat menentukan nilai final -> monitor realisasi accepted pada siklus target.

Navigasi Target sama seperti Kelola Wilayah & Huria: distrik -> ressort -> Huria -> detail. Daftar menampilkan status target/pencapaian hanya pada managed Huria. Klik Huria melihat histori per siklus, form menetapkan target, actual sampai periode tersedia, target, % pencapaian, gap, status dan audit. Penambahan akun baru otomatis muncul dan bisa ditetapkan target manual walaupun histori belum ada.

| Tahun akhir siklus | Periode | Peran contoh |
|---|---|---|
| TA 2024 | 1 Des 2023 - 30 Nov 2024 | Aktual A |
| TA 2025 | 1 Des 2024 - 30 Nov 2025 | Aktual B |
| TA 2026 | 1 Des 2025 - 30 Nov 2026 | Target contoh historis dari A dan B |
| TA 2027 | 1 Des 2026 - 30 Nov 2027 | Siklus berjalan pada 11 Des 2026 |

Gunakan cycleEndYear/tahun akhir sebagai key, satu target aktif per Huria-siklus, versi/histori untuk edit. Untuk rekomendasi TA 2027 gunakan A=TA2025, B=TA2026 jika keduanya lengkap. Jika pengguna membuka target TA2026 untuk evaluasi historis, jangan menggunakan aktual TA2026 saat membuat rekomendasi historis dari TA2024/2025. Snapshot/as-of diperlukan untuk membuktikan batas waktu informasi dan target yang ditetapkan. Jika laporan masuk terlambat setelah batas prediksi, bedakan rekap historis terkini vs yang diketahui saat target dibuat. Tidak mengklaim target yang diisi belakangan sebagai rencana asli pada masa lalu.

#### A7.2. Rumus rekomendasi (deterministik, disetujui secara konsep)

- `A = SUM(accepted_central)` selama 12 bulan siklus pembanding pertama yang lengkap.
- `B = SUM(accepted_central)` selama 12 bulan siklus terakhir yang lengkap.
- `delta = B - A`; `g = delta/A` jika A > 0, data lengkap dan sebanding.
- `saran_target = round(B * (1 + g))` dalam integer rupiah. Ini ekstrapolasi growth historis, bukan jaminan realisasi, bukan ML terlatih. Contoh A Rp100.000.000, B Rp120.000.000 -> delta Rp20.000.000, g 20%, saran Rp144.000.000. Pusat boleh menetapkan Rp145.000.000 atau nilai sah lainnya.
- Default teknis: jika pertumbuhan negatif, tampilkan saran penurunan dengan penjelasan, misal A100 juta B90 juta -> -10% dan saran81 juta; Pusat bebas mempertahankan/ubah. Jika A=0, tidak ada growth % yang valid; bila B=0 dan A>0, saran growth dapat nol tetapi beri konteks; jika belum lengkap, periode parsial, konflik, sumber tidak sebanding, tampilkan alasan dan manual tanpa mengarang nominal. Jika growth ekstrem, beri warning dan jangan otomatis menetapkan. Tidak menetapkan cap bisnis tanpa kebijakan resmi. Validasi integer nonnegatif dan batas nominal aman, hitung dengan aritmetika decimal/integer yang aman dari overflow; pembulatan akhir satu rupiah. Target 0 atau belum ditetapkan => pencapaian persen N/A, bukan divide-by-zero. Perlu dua siklus 12 bulan lengkap; sekadar punya dua angka tahunan bukan cukup jika coverage berbeda.
- `realisasi = SUM(approval aktif pada siklus target sampai as_of)`. `pencapaian = 100 * realisasi / target` jika target positif dan ada basis data; `gap = target - realisasi` (negatif berarti melampaui); target bukan 12 target bulanan yang dijumlah berulang. Periode belum selesai/missing diberi status sementara. Jangan menampilkan actual=0 sebagai klaim lengkap jika belum ada laporan.
- Pusat menyimpan target final, aktor/waktu, versi, siklus, basis dua siklus (ref approval/total/coverage, formula version, as-of), saran dan alasan override bila relevan. Target final tidak berubah otomatis jika approval berubah atau model retrain. Pusat dapat melakukan revisi terkontrol; simpan histori. Huria tidak menerima target atau saran melalui API.

Form (ilustrasi yang sudah disepakati): HKBP Balige -> siklus terpilih -> aktual A Rp100 juta; B Rp120 juta; delta +Rp20 juta; growth +20%; saran Rp144 juta; input target final Rp145 juta; simpan. Detail alasan: kenaikan nominal dan persen, basis periode, status kelengkapan. Tabel histori: siklus, target, realisasi, pencapaian %, gap, status, lihat/edit. Angka ilustrasi bukan hasil data atau model aktual. Pada scope sekarang, label bagian model adalah tidak tersedia/dihilangkan sampai benar-benar ada model tervalidasi. Jangan tampilkan angka Rp146,5 juta sebagai keluaran ML palsu.

#### A7.3. Keputusan ML terbaru dan dampak DASI

PM meminta fokus pada rekomendasi target tahunan dari histori penerimaan dua Huria yang terdaftar; pelatihan lintas ribuan Huria dari Excel nasional ditempatkan di roadmap, bukan scope implementasi awal. **Tidak perlu membuat akun Huria untuk setiap record training**: identitas organisasi historis dapat digunakan offline, terpisah dari akun login. Namun, untuk menjaga kesederhanaan, penggunaan nominal nasional untuk training/forecast ditunda. Tidak perlu memaksa integrasi semua Huria atau membuat target/data operasional ribuan akun.

Bedakan empat hal: statistik growth menghitung perubahan aktual; forecast heuristik memperkirakan nominal berdasarkan rumus; ML terlatih belajar parameter/pola dari dataset dan dievaluasi pada data yang belum dilihat; target adalah keputusan Pusat. Formula growth saja **bukan Machine Learning** dan tidak memenuhi syarat tiga algoritma, tuning, evaluasi, model card dan inference DASI. Fitur bisnis rekomendasi tetap dapat selesai walaupun model belum ada; status capaian DASI tidak boleh dicentang selesai. Dosen perlu mengonfirmasi bila ingin mengganti/mengurangi persyaratan ML; keputusan tidak diasumsikan dari persetujuan Studio atau data pelengkap.

Roadmap opsional setelah fondasi target: Elisabeth menilai feasibility prediksi central monthly dari seri yang valid, dengan minimal 3 model Linear Regression/Random Forest/Gradient Boosting dibanding baseline naif/growth, lag historis, rolling statistics, kalender, split berbasis waktu dan evaluasi horizon 12 bulan. Dua Huria dengan beberapa siklus memiliki terlalu sedikit observasi tahunan independen; jangan melatih model tahunan dari dua titik dan mengklaim akurat. Data nasional Jan2023-Nov2026 dapat dipakai offline di masa depan setelah definisi Total Input/Terima/Target, izin, ID, coverage disahkan; tidak memerlukan ribuan akun. Hanya dua akun demo terhubung UI. Jika menggunakan data generated untuk proof-of-concept, laporkan sebagai uji demo, bukan performa real. Jangan mengulang leakage TimeSeriesSplit legacy yang mengurutkan berdasarkan grup. Tidak ada training baru pada PG-003. Fitur ML opsional hanya diaktifkan bila data, evaluasi dan persetujuan memadai; perbandingan 3 algoritma tetap menjadi syarat akademik yang harus ditangani terpisah sebelum final bila dosen mewajibkan.

### A8. Satu hierarki organisasi, onboarding dan sinkronisasi

#### A8.1. Master vs managed subset

Satu canonical identity master `pusat`, `distrik`, `resort`, `huria`; satu Huria memiliki ressort valid dan distrik yang cocok. Gunakan ID stabil dari master (internal, bukan klaim ID resmi jika tidak ada bukti). Flag/membership managed pada node wilayah, bukan membuat dua master dengan nama sama. Direktori Wilayah & Huria menampilkan seluruh master 34 label distrik, 858 kombinasi ressort, 3.869 baris unit sumber (review identitas ganda); role kedua membaca direktori lengkap. Jangan otomatis menganggap semua unit akun aktif. Kelola Wilayah & Huria dan selector finansial awal hanya dua jalur managed:

| Distrik | Ressort | Huria | ID internal historis |
|---|---|---|---|
| Distrik IV Toba | Ressort HKBP Laguboti | HKBP Simaremare Jae | H-520 |
| Distrik XI Toba Hasundutan | Ressort HKBP Balige | HKBP Balige | H-1657 |

ID harus diperiksa saat seeding terhadap master aktual. Dua akun Huria dan satu Pusat; existing demo passwords yang PM sudah siapkan dimasukkan via konfigurasi lokal aman, tidak ditulis ke dokumen/source/ZIP/GitHub. Default fasilitas OFF setiap onboarding (seed demo Balige dapat diaktifkan secara eksplisit untuk skenario fasilitas; jangan mengubah default general). Tidak ada akun Distrik/Ressort.

#### A8.2. Alur Kelola Wilayah & Huria

Level pertama: daftar distrik managed + Tambah Distrik. Pilih node existing dari direktori (aktifkan membership) atau tambah node baru yang valid. Level kedua setelah klik distrik: daftar ressort dalam distrik + Tambah Ressort (existing/new dengan relasi benar). Level ketiga setelah klik ressort: daftar Huria + Tambah/Generate Akun Huria. Pilih existing Huria canonical bila sudah ada agar tidak membuat duplikat; jika baru, buat profil dengan parent valid. Form konfirmasi identitas, email default berbasis nama/slug unik (collision handling), password awal sementara aman, bcrypt/hash, role HURIA dan owner ID. Jangan menghasilkan password yang mudah ditebak dari nama untuk penggunaan publik. Default password demo yang sudah ada boleh dikonfigurasi lokal, jangan menjadi password bersama seluruh akun baru. Tampilkan credential sementara sekali melalui kanal aman, reset sesuai izin, tanpa logging plaintext. Akun baru harus segera login; buat head keuangan, kategori default, start date, fasilitas OFF dan metadata onboarding yang valid. Saldo awal/rencana tidak dibuat sebagai realisasi palsu. Provisioning harus idempotent/atomic logical: jangan aktifkan akun sebelum profil/head siap; jika gagal, retry aman. Uji duplicate slug, parent salah, user belum siap, login dan akses terbatas.

#### A8.3. Propagasi otomatis lintas menu

Semua fitur mengambil daftar hierarki dari service/query canonical yang sama, bukan array statis dua Huria di frontend. Setelah create/activate sukses, invalidate/refetch state/cache relevan. Distrik baru langsung tersedia pada Kelola Wilayah & Huria, Kelola Pelaporan dan Target; ressort baru berada di parent yang benar; setelah akun Huria baru selesai dibuat, Huria langsung muncul di Kelola Pelaporan, Target, Data Tabel dan Visualisasi filter dan direktori lengkap. Dashboard count/coverage mengikuti managed scope. Jika belum ada laporan: tampilkan Belum ada laporan, target belum ditetapkan, no data; tidak membuat transaksi nol otomatis. Pemilihan parent tanpa anak dapat ditampilkan sebagai kosong, bukan error. Direktori lengkap tidak kehilangan data asli. Jangan mengubah identitas historis laporan ketika nama berubah; simpan snapshot dan mapping ID. Pengarsipan/nonaktif akun tidak menghapus laporan/approval/target; status aktif vs histori dibedakan.

### A9. MongoDB baru, kontrak storage dan cutover

**Keputusan:** buat DB baru terisolasi. Rekomendasi nama `hkbp_keuangan_final_dev` (nama baru bukan nama folder versi). DB `hkbp_keuangan_huria_dev` dan DB terdahulu dipertahankan; backup sebelum perubahan. Tidak melakukan drop/reset pada DB lama. Gunakan konfigurasi URI/name lokal sesuai pola existing, contoh tanpa secret. Seed eksplisit ke DB baru dengan guard name/schema, dry-run dan konfirmasi destructive reset hanya jika benar-benar DB demo baru. Jangan memakai `SIMULASI` sebagai satu-satunya syarat readiness; validasi schema version, referensi, seed status dan permissions. Tidak ada migrasi live pada checkpoint desain.

| Collection/kelompok (rancangan, bukan BSON final) | Perubahan dan fungsi |
|---|---|
| `pusat`, `distrik`, `resort`, `huria` | Master canonical, relasi, managed membership dan status; direktori penuh. |
| `users`, `sessions` | Role 2, email unik, hash password/token; onboarding atomik logis dan reset aman. |
| `kategori_keuangan` | Revisi master/leaf, parentId opsional, kind, effective dates, canonical mapping, ordinary/facility marker; ID stabil. |
| `kelompok_kategori`, `aturan_klasifikasi` | Mapping semantik lintas Huria, review unknown/ambiguous. |
| `aturan_alokasi` | Dua kebijakan tetap ordinary 45/55 dan facility 100/0, versioned; bukan user-config arbitrary split. |
| Pengaturan fasilitas (nama sesuai implementasi) | Status per Huria, effective dates, revision/history. |
| `laporan_mingguan` | Revisi immutable; key Huria/week/kind; snapshot kategori parent/leaf, amount/local/central, checked, provenance, firstSaved/updated. |
| `keuangan_huria` | Head version dan refs; perluasan approval bulan agar publish atomic dan menjaga income lock. |
| `rencana_bulanan` | Expense budget only, parent subtotal, reserve/cash rules. |
| `saldo_awal`, `penutupan_bulanan`, `aturan_pelaporan` | Pertahankan konsep lokal, kalender/tenggat, closure/reopen. |
| `validasi_laporan_bulanan` (nama usulan) | Approval revision, huriaId, month, weekRefs, approved total central, category snapshot/ref, status, actor/time, reason, audit, idempotency; active ref dari head. |
| Penerimaan Pusat (derived ledger/view) | SUM approval aktif. Tidak membuat counter saldo mutable kedua; materialized cache hanya derived dan rebuildable. |
| `target_tahunan_pusat` (nama usulan) | Huria + cycleEndYear unik aktif, nilai, snapshot basis A/B, growth/formula, as_of, actor/time, history; tidak mempengaruhi kas. |
| `riwayat_perubahan`, `metadata` | Audit, schema version, source lineage, import/seed run, completeness, provenance; notif event yang committed. |

Jumlah koleksi/nama final ditentukan setelah analisis kode S1; tidak menjanjikan schema fisik di desain ini. Pertahankan current immutable revisions/head references/CAS jika dapat memenuhi semua transaksi logis; jangan merombak Go/Mongo hanya demi versi baru. Terapkan index identity/parent/scope, unique email normalized, unique logical key aktif, index `huriaId`, periode, kind dan ref query. Pastikan index tidak salah menganggap immutable revision historis sebagai duplikat active key. Gunakan decimal/integer money, timezone WIB, schema validation, race test. Hindari mengandalkan Mongo multi-document transaction pada standalone tanpa persetujuan konfigurasi replica set. State onboarding dan approval harus atomic secara logis, recovery retry dan audit. API contract domain-first: Huria finance/read/mutate, directory read, managed hierarchy and onboarding Pusat, central report list/detail/approve/reopen, target list/detail/save; route naming final mengikuti existing router. Semua write server-side validation; error 400/403/404/409 sesuai kasus.

### A10. Data awal, impor, demonstrasi dan integritas

PM menegaskan sumber transaksi detail nyata yang dimiliki adalah pemasukan Balige. Master nasional dari Pusat tetap tersedia; nominal nasional tidak dijadikan transaksi operasional untuk semua Huria. Simaremare Jae tidak mempunyai histori detail nyata yang tersedia. PM melaporkan dosen menyetujui/menganjurkan data pelengkap untuk demo. Gunakan data nyata tervalidasi dan data pelengkap terstruktur agar aplikasi dapat didemonstrasikan end-to-end, tetapi tidak menyamarkan data buatan sebagai transaksi yang benar-benar terjadi. UI operasional boleh polos tanpa label pada setiap nominal; beri konteks lingkungan demo yang jelas, metadata internal, penjelasan laporan/jurnal/presentasi. Jangan menulis approval demo seolah benar-benar disetujui HKBP. Jangan memakai data generated sebagai ground truth empiris real. Status schema readiness bukan label sumber.

| Data | Sumber dan perlakuan |
|---|---|
| Hierarki seluruh HKBP | Excel resmi, validasi ID/nama/parent, dua path managed, duplicate path review. |
| Pemasukan Balige 2023-2025 | 1.955 record staging (777/634/544), 19 kolom, 130 minggu kandidat. Re-map parent/subcategory dari arsip, pertahankan nominal dan sumber. Jangan import konflik/exception tanpa review. |
| Pemasukan Balige 2026 dan missing weeks | Data pelengkap untuk demo dengan seed deterministik dan provenance; jangan menimpa record nyata. |
| Pemasukan Simaremare Jae | Data generated untuk demo dengan kategori dan kalender valid, bukan pengukuran nyata. |
| Pengeluaran | Nominal sumber bulanan dari arsip bila layak (791 rincian pada audit terdahulu); bila minggu ditentukan sistem, tandai derived/generated dan pertahankan aggregate sumber; jangan klaim tanggal asli. |
| Saldo awal/anggaran | Sumber yang tervalidasi atau fixture demo konsisten; jangan membuat kas negatif/anggaran ganda. |
| Approval historis | Jika demo perlu histori accepted lengkap, seed approval administratif demo dari report refs yang valid untuk bulan selesai; bukan approval resmi/transfer bank. Pending untuk bulan berjalan, tidak ada approval sebelum bulan selesai. |
| Target | Histori target demo yang jelas provenance, target final yang ditetapkan Pusat; jangan pakai target buatan sebagai label realisasi ML. |
| Akun | Dua Huria managed dan Pusat; credential lokal, no secret. |

Status provenance internal yang disarankan: SOURCE_VERIFIED, SOURCE_REVIEW, DERIVED_DEMO, GENERATED_DEMO, APPROVAL_DEMO; nama enum final disesuaikan, bukan label yang harus ditempel pada setiap cell. Dataset real dan demo dapat berbagi struktur schema, tetapi scope penelitian dan evaluasi harus bisa memisahkannya. Simpan `source_id`, `laporan_id`, reference raw/lineage, transform version, effective date, run ID; jangan commit raw donor identities. Real original report allocations tidak dihitung ulang secara keliru. Konflik Jan14 2024 dan May4 2025, data duplikat, blank allocation dan tanggal kandidat harus diperiksa. Kategori 100% lokal nonfasilitas/transitori tetap staging jika belum ada aturan resmi; jangan memalsukan kategori fasilitas. Jangan memasukkan pengeluaran bulanan sebagai weekly actual palsu. Missing tidak sama dengan nol. Data seed per Minggu yang sudah selesai saja (as-of 11 Des 2026 terakhir 6 Des); tidak membuat transaksi final dari masa depan. Jangan overwrite data user setelah seed ulang, idempotent dan dry-run. Cek rekonsiliasi per week/month/annual, coverage, saldo/reserve, approval refs, no duplicate and role scope. Dashboard dan target harus mampu menampilkan tidak lengkap/N/A jika data memang tidak cukup. Persetujuan dosen mengenai demo berdasarkan penjelasan PM, bukan bukti izin untuk mengklaim data buatan asli.

### A11. ETL, warehouse dan kualitas data (DALIS)

MongoDB tetap sumber operasional untuk pencatatan/kas/approval. SQLite `data/processed/warehouse_keuangan.db` merupakan snapshot analitik, hasil ETL bukan sumber write. `warehouse/schema_keuangan.sql` dan `etl/build_keuangan_warehouse.py` existing adalah fondasi. Existing 4 dimensi (`dim_huria`, `dim_kategori`, `dim_bulan`, `dim_minggu`) dan 4 fakta (`fact_keuangan_mingguan`, `fact_rencana_bulanan`, `fact_pelaporan`, `fact_saldo_awal`) memenuhi minimal satu fakta/3 dimensi secara rancangan; warehouse terbaru belum terbukti dihasilkan/integrated. Perbarui dim_kategori parent/child/canonical dan effective dates, fact weekly alokasi ordinary/facility dan provenance, fact rencana hanya expense. Tambah fakta approval per Huria-bulan dan target per Huria-cycle (nama usulan `fact_validasi_bulanan`, `fact_target_tahunan`), projection/view central approved detail per leaf. Fact approval total jangan dijoin ke semua weekly category dan dijumlah berulang. Bedakan bulan laporan vs tanggal approval, cycle vs calendar. Jika official monthly national dataset digunakan offline di masa depan, separate fact grain/source dan jangan double count. Pusat hanya query DTO/view central eligible sesuai scope; akses SQLite internal bukan download raw warehouse publik.

ETL reproducible: extract snapshot head active refs (termasuk approval), transform, validate, reconcile, load ke file sementara, check integritas SQLite dan FK, publish atomic jika valid, pertahankan snapshot lama jika gagal. No uniform 55% all rows, no SIMULASI-only; validate ordinary 55% rounded, facility 0% central, accepted total matches pinned weekly refs, coverage, role visibility, target grain dan source lineage. Catat schema version, snapshot timestamp dan version/as-of, row count, rejected rows dan durasi; rerun input sama hasil sama secara semantik, no duplicates. Refresh manual script dahulu, optional auto/trigger setelah stabil; indikator freshness. Dashboard operasional Huria cash tetap MongoDB; analitik historis dan target/rekomendasi dapat membaca warehouse approved snapshot atau endpoint server canonical dengan freshness yang jelas; jangan mengambil stale approved values untuk write approval. Untuk memenuhi dosen, DA dan calon ML harus memanfaatkan warehouse yang konsisten. `etl/test_build_keuangan_warehouse.py` diperluas. `warehouse.db`, legacy `schema.sql`, `build_warehouse.py`, model per sesi hanya kandidat arsip, jangan hapus sebelum dependency/runtime check.

Data dictionary `docs/DATA_DICTIONARY_KEUANGAN.md` diperbarui seluruh tipe, key, grain, relasi, allowed null, alokasi, status approval, target owner, lineage. `docs/DATA_QUALITY_REPORT.md` lama tidak mencerminkan schema baru; buat hasil actual sebelum/sesudah cleaning (completeness, validity, consistency, uniqueness) dan bukti rekonsiliasi. Baseline audit real sebelumnya: 1.955 record, 1.559 subkategori blank, 129 local blank, 300 central blank, 3 label selisih sumber, 3 periode multi report ID; blank dapat sah, bukan otomatis salah. Tidak mengarang hasil setelah cleaning. Notebook `notebooks/01_eda.ipynb` dan `docs/EDA_TEMUAN.md` diperbarui dengan data keuangan baru, minimal 5 temuan tertulis berdasarkan dataset valid, bedakan real dan demo. Pertanyaan EDA: cakupan histori, kontribusi kategori, variasi Pelean, pertumbuhan periode, pengeluaran/anggaran lokal, kelengkapan/approval, kontribusi Huria dan pencapaian target Pusat. Korelasi 45/55 mekanis bukan insight kausal. Catat missing coverage dan statistik yang sah. Pertahankan 10 visual, tambah Sankey/Small Multiples dalam dropdown existing untuk 5 advance jelas (Heatmap, Treemap, Box Plot, Sankey, Small Multiples). Minimal 4 KPI comparative, global filters, drill-down, cross-filter, tooltip, storytelling; verifikasi browser responsif dan uji 3-5 pengguna.

### A12. Capaian akademik dan status jujur

Ketentuan dosen tetap tercatat lengkap dalam arsip PG-001/PG-002. Ringkasan status PG-003: rancangan/arah pengembangan, bukan bukti penyelesaian. Deadline pengumpulan 13 Desember 2026 23.59 WIB. Laporan akhir dan jurnal sedang dikerjakan menurut PM; belum diperiksa hasil finalnya.

| Capaian | Rencana / status |
|---|---|
| Dataset tabular >=500 primer atau >=5000 publik, >=10 atribut | Balige 1.955/19 secara ukuran memenuhi; data primer institusi menurut sumber; perlu validasi dan cakupan. Jumlah record kategori bukan jumlah periode independen. |
| Sumber dan izin | PM mengonfirmasi izin Pusat/Balige; dokumentasikan cakupan dan izin publikasi. |
| Data quality, dictionary, ERD, ETL reproducible | Ada fondasi, perlu schema baru, hasil real dan integrasi. |
| EDA notebook, >=5 temuan | Dashboard EDA existing, notebook lama; perbarui dengan dataset tervalidasi dan metode. |
| Warehouse >=1 fakta/3 dimensi | Existing schema 4/4; generate/integrasi/rekonsiliasi belum selesai. |
| >=10 visualisasi, >=5 advance, >=4 KPI komparatif | Studio approved menurut PM; adaptasi existing dan dua grafik tambahan, uji aktual. |
| Filter global, drill-down, cross-filter, tooltip, narasi | Adaptasi hierarki/approval, validasi interaktivitas. |
| DASI problem framing | Rekomendasi bisnis jelas; kandidat ML prediksi penerimaan central mendatang. |
| DASI target/feature/training 3 algoritma+tuning | Belum terpenuhi oleh formula growth. Model nasional ditunda; eksperimen yang layak atau persetujuan dosen atas perubahan scope diperlukan. |
| DASI evaluasi, error analysis, model artefak/card, input baru/inference, actual vs predicted/residual | Belum untuk model terbaru; jangan tampilkan prediksi model palsu. |
| Deployment online, demo, 3-5 user tests, responsive | Belum diverifikasi untuk desain baru; wajib final QA sesuai panduan. |
| Laporan 12-20 halaman, jurnal, 14 laporan mingguan, bukti GitHub, kontribusi, peer assessment, AI disclosure | Sedang dikerjakan/menunggu bukti; pertahankan detail tracking PG-001/002. |

Bobot resmi dari panduan yang telah dicatat: DALIS proposal/KPI 10%, data 10%, warehouse/ETL 20%, visualisasi 30%, storytelling 15%, kolaborasi/presentasi 15%; DASI problem 10%, feature 15%, algoritma/tuning 25%, evaluasi 15%, error analysis 10%, deployment 15%, reproduksi/model card 10%. Tracking checkpoint CP1 10%, CP2 10%, CP3 15%, CP4 15%, weekly 10%, CP5 25%, jurnal 15%. Tidak menilai atau menjamin kelayakan UAS. Jurnal target SINTA1-3/Scopus aktif, referensi 20/30 sesuai jalur (80% jurnal/prosiding), similarity <=20% atau aturan target lebih ketat, hasil konsisten dengan repo. Detail persyaratan GitHub/PR/commit/review dan laporan di arsip. Jangan memalsukan kontribusi, data, hasil model, pengujian atau tanggal pengerjaan. PM sebaiknya segera mengonfirmasi cakupan DASI karena batas waktu sangat dekat.

### A13. Tahap implementasi berikutnya dan prioritas

Tahap 0 (PG-003): konsolidasi desain selesai dibuat. Belum ada coding. Berikutnya **S1 - Fondasi backend dan database baru** setelah PM menginstruksikan mulai. Analisis dan verifikasi baseline terbaru serta dokumen; jangan langsung membuang DB lama. Rencana paket kecil untuk mencegah regresi:

| Sprint | Isi dan gate sebelum lanjut | PIC utama |
|---|---|---|
| S1 Fondasi | Audit jalur aktif, freeze domain contract, schema version, seeder DB baru isolated, hierarchy managed, kategori parent/leaf, facility settings, alokasi, expense-only budget, approval state/refs dan target cycle contract, central-only auth DTO. Implementasi dan tes unit/integration, migration/rollback. Backend baru diuji terpisah; belum mengganti sistem aktif jika frontend belum kompatibel. | Novi + Krisna, Michael review |
| S2 Huria dan cutover | 8 menu, category accordion, input & facility conditional, Anggaran tanpa target, status approval, compact table/export, KPI/visuals internal. Uji full backend+frontend terhadap DB baru; setelah lulus, cutover dev secara sadar, pertahankan DB lama. | Krisna + Octavia |
| S3 Pusat organisasi/pelaporan | 7 menu, managed navigation, generate akun login, daftar laporan, detail week/category, monthly approval/reopen, histori dan notifikasi. Sambungkan API S1; tes concurrent approval/edit, idempotency, akses dan propagation. | Krisna + Novi |
| S4 Data/analitik | Import nyata yang valid + seed demo terkontrol, DQ, schema warehouse/ETL, dashboard/table/visualization Pusat approved, EDA notebook/temuan, KPI dan advanced charts. | Novi + Octavia + Krisna |
| S5 Target | Detail Target per Huria, siklus Des-Nov, formula growth, manual final, histori, pencapaian dari approved months, coverage/as-of guard. Model ML nasional tidak diimplementasikan sekarang; evaluasi kebutuhan DASI terpisah dengan Elisabeth. | Krisna + Octavia + Elisabeth |
| S6 QA/final | Full tests, deployment online, user tests, docs/model evidence yang benar-benar ada, GitHub review, laporan/jurnal, freeze sebelum deadline. | Seluruh tim / Michael |

S1 dapat dipecah S1A (domain/storage/schema/seed/fundamental guards + tests) dan S1B (API approval/managed contracts serta integration) jika ukuran terlalu besar. Setiap paket harus lengkap pada scope-nya, tidak ada stub yang digunakan runtime. Gunakan branch/worktree terpisah untuk paket yang belum kompatibel, jangan jalankan frontend lama terhadap schema baru yang tidak sesuai; bila diperlukan, include minimal kompatibilitas dalam paket. Jangan switch active DB config secara default sebelum acceptance lintas layer. Nama file dan path aktual ditentukan setelah audit. Setelah ZIP S1 atau S1A diterima dan diterapkan, tunggu konfirmasi PM sebelum melanjutkan. Tidak menjamin semua sprint selesai sebelum deadline; prioritaskan integritas, approval/target yang terhubung, akademik dan deployment, jangan mengorbankan tes untuk banyak fitur. Anggota dapat bekerja paralel pada data, EDA, dokumen dan eksperimen setelah kontrak freeze tanpa bertabrakan file.

**Rincian pekerjaan pertama S1 yang akan diserahkan (belum dibuat):**

1. Verifikasi hash/manifest baseline dan file yang benar-benar aktif; tentukan schema existing yang dipertahankan. Catat skema baru, migration strategy, kunci unique, ref revision dan access matrix. Jangan memakai file ZIP lama sebagai fallback diam-diam.
2. Siapkan DB baru dengan script init yang memvalidasi hierarchy.json dan credential lokal; dry-run, aman untuk DB lama, seed repeatable. Bentuk master penuh dan managed subset; jangan generate 3.869 akun. Pastikan readiness schema dan metadata jelas.
3. Perbaiki domain kategori parent/child, facility 100/0, rounding biasa 45/55, laporan/anggaran expense-only, local cash, no double count. Target/risk lokal dihapus dari kontrak aktif.
4. Tetapkan penyimpanan approval revision dan state machine, protected month refs, audit serta idempotency. Tetapkan key target cycle, formula basis, source boundaries dan DTO central-only. Jangan klaim Pusat sudah menerima UI bila belum diintegrasi.
5. Uji domain, persistence, seed, auth, concurrency/reopen, existing calendar/cash/closure. S1A/B scope disesuaikan setelah audit supaya setiap paket tidak rusak dan semua file penuh. Bukti perintah dan hasil nyata. Backup/rollback dan PowerShell update guide. `perbaikan.md` dibuat atau dilanjutkan tanpa menghapus histori; update pengembangan dan continuity docs.
6. Serahkan satu ZIP patch per paket: hanya changed/new complete files, relative paths asli, no secret/data privat, manifest ADD/UPDATE/DELETE, panduan apply, status tes. PM review/konfirmasi sebelum S2. Jangan mengirim ZIP implementasi sekarang.

### A14. Acceptance tests dan checklist yang belum dilaksanakan

- [x] Rancangan PG-003 didokumentasikan; PG-002 dan PG-001 dipertahankan byte-for-byte dalam arsip. Ini bukan centang fitur selesai.
- [ ] Verifikasi baseline saat mulai sprint, kontrak domain/schema/API, folder asli.
- [ ] Mongo baru aman, DB lama utuh, init/dry-run/idempotent, no secret, schema readiness, master + dua managed account login.
- [ ] Tambah distrik -> tambah ressort -> generate Huria; login akun baru; shared directory dan semua selector managed otomatis update, no duplicate identities.
- [ ] Hierarki category leaf/parent, direct category, effective dates, inline sync, historical snapshots, expense budget no duplicate reserve.
- [ ] Facility OFF/ON/OFF setelah histori; input/export conditional, central selalu nol, histori/kas tetap.
- [ ] Ordinary rounding 55%, mixed ordinary+facility, zero, money limit, local cash/reserve; no target income Huria.
- [ ] Monday-Sunday, Sunday month attribution, H+3, late/correction, one batch, future/not applicable/missing/zero, closure/reopen lokal.
- [ ] Pusat menerima report central otomatis hanya setelah save berhasil; daftar minggu dan detail kategori benar; tidak membocorkan gross/local/expense/facility.
- [ ] Pusat approval tidak bisa bulan berjalan atau incomplete; akhir bulan dengan semua expected income valid dapat diterima; tidak mensyaratkan expense lokal; explicit zero valid.
- [ ] Approval mengunci snapshot/ref, click ganda/retry no double credit, concurrent edit vs approve 409, reversal/reapprove, notification once, no cash bank claim.
- [ ] Huria status Diterima/Perlu validasi ulang benar, tidak melihat target Pusat atau data Huria lain.
- [ ] Pusat accepted total sum tepat, reported/approved distinct, snapshot week/month/annual no double count; date approval tidak menggeser period.
- [ ] Dashboard Huria internal dan Pusat 55% approved; KPI 4+, periode sebanding, coverage; EDA narasi valid, no hardcoded findings.
- [ ] Data Tabel compact, filter hierarchy/category, disabled noncomparable/facility, export same scope, visualization 10+ dan 5 advance, cross-filter/drilldown/tooltip.
- [ ] Target per Huria Des-Nov, 2 full accepted cycles, growth positive/negative/zero/missing, as-of, round safe, manual override, target unchanged automatically, history/attainment no divide zero.
- [ ] Import real/derived/generated provenance, konflik hold, no fake actual, safe date, source amounts reconciled, demo approval marked internally/context.
- [ ] ETL new schema, snapshot atomic, consistency/foreign key, repeatable, approval + target facts, warehouse read integration, no legacy model path leak.
- [ ] Data quality before/after, data dictionary, EDA notebook >=5 actual findings, story requirement verified.
- [ ] DASI scope agreed with lecturer; if model required: 3 trained algorithms, tuning, temporal validation, error analysis, artifact/card, inference + evaluation visuals, disclose data limitations. Growth alone not pass.
- [ ] Full Go tests matching go.mod, Mongo live test, Node/Vitest/build, Python ETL/ML as applicable, authorization, browser E2E, responsive/performance/security, 3-5 user tests, deployment public demo.
- [ ] Laporan akhir, jurnal, weekly reports, GitHub PR/commits/issue, review/tag and code freeze before 13 Dec 23.59 WIB. Confirm deliverables with lecturer.
- [ ] PM confirms every package before next; no changes to repository after deadline.

### A15. Aturan pengerjaan permanen PM (A-E)

A. Baseline terbaru, analisis semua kode terkait, pertahankan fitur berjalan kecuali perubahan yang disepakati, file utuh siap run, tanpa placeholder/pseudocode/snippet, periksa import/dependency/database/business logic. Usahakan tidak error/warning/regression; tidak mengklaim nol error tanpa tes. Prioritaskan keamanan, performa, integritas dan stabilitas.

B. Satu ZIP per sprint/paket. Isi hanya file baru dan terdampak dengan kode lengkap dari awal sampai akhir, relative path asli siap copy/replace. Tidak memasukkan file unchanged, credential, secret, data pribadi, cache/dependency/build output. Jika perlu delete, sebut path, lokasi, alasan, manual deletion/verified script. Tidak membuat folder v2 tanpa izin, tidak menyertakan raw master/warta privat dalam GitHub patch. Jangan menghapus legacy sampai pengganti dan dependencies teruji.

C. Jika besar, bagi paket kecil lengkap. Serahkan paket pertama, tunggu konfirmasi PM sudah diterapkan sebelum mulai berikut. Tidak mengorbankan kelengkapan. Tidak mengubah DB lama atau GitHub tanpa instruksi. Pekerjaan dokumentasi PG-003 bukan paket implementasi.

D. `perbaikan.md` wajib di setiap ZIP implementasi; roadmap, checklist, tahap aktif, selesai, file ADD/UPDATE/DELETE, DB/business rules, keputusan/alasan, tes aktual, kendala dan next. Pertahankan histori lama. `pengembangan.md` menyimpan blueprint keputusan, sinkronkan dengan implementasi; update `HKBP_MASTER_CONTEXT.md`, `PROGRESS_TRACKER.md`, `DECISION_LOG.md`, `CHANGELOG.md`, `ROADMAP.md`, `AUDIT_EVIDENCE.md` pada lokasi existing yang disepakati, serta docs terkait. Jika dokumen perbaikan belum ada, buat saat S1; bila ada gunakan original. Jangan menandai selesai tanpa bukti.

E. Output setiap implementasi: 1) ZIP lengkap patch only; 2) perbaikan.md terbaru dalam ZIP dan doc terkait; 3) penjelasan fitur; 4) tabel before/after di chat; 5) daftar file ADD/UPDATE/DELETE; 6) hasil tes aktual dan limitasi; 7) panduan PowerShell/click backup, dry-run, copy/replace, init/update DB, build/run/rollback; 8) checklist pengujian; 9) status; 10) next sprint. Tunggu persetujuan PM untuk lanjut.

GitHub: jangan commit .env/.env.keuangan, credential, URI/token, actual passwords, raw hierarchy/warta/Excel privat tanpa izin, local DB/export, .venv, node_modules, dist, __pycache__, backup/ZIP. Gunakan template env, sample legal dan artefak model yang sah. Periksa tracked files (gitignore tidak otomatis untrack). Jangan ignore seluruh data/models/paper. Jangan force push/hapus histori. Jangan invent bukti kontribusi. Deadline resmi tetap berlaku.

### A16. Register keputusan teknis yang masih perlu dibuktikan atau dikonfirmasi tanpa mengulang desain

| Item | Default/rencana saat implementasi |
|---|---|
| DB name dan BSON/index final | Gunakan usulan hkbp_keuangan_final_dev; verifikasi schema dan lifecycle pada S1, review bila perlu penyesuaian nama. |
| Cash Pusat | Penerimaan administratif berbasis laporan approved, bukan saldo bank. Pembayaran nyata perlu kontrak/bukti terpisah jika diminta. |
| Approval ulang | Default lock income bulan approved, Pusat reopen dengan alasan dan histori reversal; bukan penghapusan data atau perubahan diam-diam. Uji atomicity. |
| Facility OFF histori | Stop input baru, histori dan export periode relevan tetap. |
| Kategori historis exception | Hold dan review, jangan ubah nominal asal; dua alokasi operasional baru tidak memalsukan data lama. |
| Target growth turun/nol/ekstrem | Saran saja, manual final, warning/N/A bila tidak layak; tidak menetapkan cap bisnis tanpa arahan. |
| Sesi ibadah | Ditunda sampai semua alur inti selesai; bukan blocker. |
| ML nasional | Roadmap, bukan S1-S5 mandatory implementation. Akun tidak prasyarat training. DASI wajib dikonfirmasi karena formula bukan ML. |
| Detail layout dan nama route | Ikuti design system/path baseline, verifikasi responsif. |
| Bukti akademik/deployment | Verifikasi hasil sebenarnya, jangan menganggap dokumen final sudah selesai. |

### A17. Log PG-003 dan instruksi handover

- 11 Desember 2026: PM menerima desain yang tidak dikoreksi, menunda sesi ibadah, mengunci monthly approval Pusat dan target dari histori accepted, auto-propagation master, DB baru, fokus formula rekomendasi; ML nasional ditunda. Tambah Kelola Pelaporan sehingga Pusat menjadi 7 menu.
- File diperbarui: `pengembangan.md` saja (dokumen desain). Tidak ada ADD/DELETE source, DB, seeding, training, model, dataset atau GitHub. `perbaikan.md` belum dibuat pada desain ini, wajib pada sprint pertama. Baseline archive dicek hash/CRC dan source allocation/report/store/handler dibaca; screenshot dibuka dan ukuran diverifikasi. Tidak menjalankan runtime test baru; bukti terdahulu bukan hasil S1.
- Langkah selanjutnya: PM simpan dokumen ini, berikan instruksi mulai S1 dan baseline terbaru bila ada perubahan. AI/chat baru membaca PG-003 aktif dan arsip sesuai kebutuhan, verifikasi actual baseline, jangan kembali ke desain lama. Lakukan S1 atau S1A sesuai scope, kirim patch only, tunggu konfirmasi. Dokumentasi selesai tidak berarti kode selesai.

---

## B. ARSIP PG-002 (SALINAN UTUH, TERMASUK PG-001)

Berikut byte asli PG-002, termasuk seluruh arsip PG-001 di dalamnya. Ketentuan PG-003 di Bagian A memiliki prioritas. Jangan mengikuti status enam menu Pusat, scope ML nasional aktif atau target lokal yang sudah digantikan. Riwayat dipertahankan untuk audit dan handover; baca keputusan terbaru dahulu.

# PENGEMBANGAN SISTEM KEUANGAN HKBP — KELOMPOK 11

**Checkpoint aktif: PG-002 — 10 Desember 2026, 23.54 WIB (diskusi PM)**  
**Pemilik keputusan:** Michael, Project Manager  
**Status:** RANCANGAN DAN KONSOLIDASI; BELUM ADA IMPLEMENTASI KODE/DB.  
**Deadline resmi berdasarkan pengumuman terbaru dosen yang disampaikan PM:** Minggu, 13 Desember 2026, pukul 23.59 WIB. Tidak mengubah GitHub setelah batas tersebut.  
**Dokumen:** `pengembangan.md` di root proyek, diperbarui setiap pembahasan; `perbaikan.md` di root dan dalam setiap ZIP implementasi menjadi log pekerjaan/roadmap eksekusi yang tidak boleh menghapus riwayat.

> **Cara memakai dokumen:** Bagian A (PG-002) adalah spesifikasi aktif. Bagian B adalah salinan utuh PG-001 sebelumnya untuk audit dan kontinuitas; ketentuan lama yang berkonflik dengan Bagian A tidak berlaku. Keputusan PM yang dinyatakan jelas diberi status DISEPAKATI. Usulan rinci yang belum disetujui diberi USULAN/VERIFIKASI. Tidak ada fitur baru yang boleh dicentang selesai hanya karena sudah didokumentasikan. Jangan memulai patch sampai PM menyatakan rancangan siap.

## A. SPESIFIKASI AKTIF PG-002

### A1. Baseline, sumber, dan aturan kontinuitas

- Baseline source tunggal terakhir yang dapat diverifikasi: `HKBP1.zip`, SHA-256 `5091f1f856a263f5b809186468103d97af5db20acd03c622d1f9c631684a257c`. Pada checkpoint ini ZIP luar (70 entri) dan tiga ZIP bagian aplikasi lulus CRC; backend 74 file, frontend 131, analytics 102. Tidak menggunakan HKBP (3).zip, HKBP3.zip, HKBP2.zip, ataupun patch sebelumnya sebagai pengganti baseline aktif. Bila PM memberikan source terbaru, verifikasi ulang baseline dan jadikan versi yang dikonfirmasi sebagai acuan.
- ZIP `backend.zip` memiliki wrapper `backend/`; `frontend.zip` dan `analytics.zip` rootless. Rekonstruksi sesuai path `app/backend/`, `app/frontend/`, `app/analytics/`. Jangan membuat folder `v2`, root proyek tambahan, atau mengubah struktur arsitektur tanpa persetujuan.
- Dokumen yang dilanjutkan: PG-001, 65.212 byte, SHA-256 `1850acd1b29c4920b5094c24b955d31f95da202db0fe9bbfd95ca70b137ca6bd`; salinan asli byte-for-byte dipertahankan di Bagian B.
- Acuan akademik: `Deskripsi_Proyek_DA_DS (1)(1).pdf` dan `Tracking_Progress_Proyek_DA_DS(1).pdf`, telah dibaca pada checkpoint sebelumnya. Tetap berlaku persyaratan teknis, dokumen, kontribusi, dan penilaian yang dicatat di PG-001. Timeline tertulis 13/15 minggu tunduk pada pengumuman terbaru dosen yang disampaikan PM.
- Acuan keputusan terbaru: penjelasan PM 10 Desember 2026 tentang hasil bimbingan, menu Huria/Pusat, target, data dan aturan pengiriman; gambar `image(20261210-154613).webp` (subkategori/sesi, fokus tren internal Huria, pengeluaran, fasilitas mandiri) dan `image(20261210-155304).webp` (Data Tabel: panel filter memakan ruang vertikal sehingga tabel terdorong ke bawah). Kedua gambar dibuka ulang dari lampiran.
- Sumber data: Excel ringkas Balige 2023–2025 (1.955 baris, 19 kolom, 130 minggu kandidat), Excel lengkap/arsip warta untuk rincian pemasukan dan pengeluaran bulanan, dan `Laporan Pelean Per Distrik - 20261130050402 - Januari 2023 s.d November 2026.xlsx` (47 bulan, 3.869 baris unit, 34 label distrik, 858 pasangan distrik–ressort; identitas ganda perlu review). Izin mitra HKBP Pusat/Balige dan persetujuan data pelengkap oleh dosen dikonfirmasi PM; dokumen izin/cakupan distribusi tetap diperlukan untuk final submission.
- Keadaan teknis yang diperiksa kembali: dictionary `docs/DATA_DICTIONARY_KEUANGAN.md` mendokumentasikan 18 collection di `hkbp_keuangan_huria_dev`, revisi terpisah dan head refs; `kategori_keuangan` masih datar; `rencana_bulanan` masih menggabungkan jenis rencana pemasukan dan pengeluaran; `aturan_alokasi` standar 45/55. Layout Pusat transisi masih ada, demikian juga halaman Pusat lama. Jangan menganggap seluruh file lama merupakan jalur aktif atau aman untuk digunakan kembali tanpa adaptasi.

Struktur relatif dipertahankan:

```text
HKBP/
├── app/
│   ├── analytics/
│   ├── backend/
│   └── frontend/
├── data/{local,processed,sample,synthetic}/
├── docs/ (termasuk proposal/)
├── etl/
├── models/
├── notebooks/
├── paper/
├── reports/weekly/
├── scripts/
├── warehouse/
├── .gitignore
├── README.md
├── pengembangan.md
└── perbaikan.md (wajib dibuat/dilanjutkan pada sprint implementasi)
```

### A2. Register keputusan terbaru dan pengganti aturan lama

| ID | Keputusan | Status |
|---|---|---|
| PG2-K01 | Dua role saja: HURIA dan PUSAT_HKBP. Distrik/ressort adalah hierarki, tidak memiliki akun/role sendiri. | DISEPAKATI |
| PG2-K02 | Kategori induk + subkategori opsional; tambah kategori, tambah anak di induk masing-masing; form keuangan mengikuti hierarki. | DISEPAKATI |
| PG2-K03 | Pemasukan biasa 45% lokal/55% Pusat; Fasilitas Gereja 100% lokal. Tidak ada selector persentase bebas. | DISEPAKATI |
| PG2-K04 | Fasilitas Gereja modul Huria tersendiri, default nonaktif per Huria, aktivasi mandiri, conditional input/tabel/ekspor. | DISEPAKATI |
| PG2-K05 | Dashboard Huria hanya tren dan komparasi periode milik sendiri, bukan perbandingan antar-gereja. | DISEPAKATI |
| PG2-K06 | Anggaran & Target Huria berubah menjadi Anggaran; hanya anggaran pengeluaran, pertahankan reserve/kas/closing. Target penerimaan dan informasi target Pusat tidak dapat diakses Huria. | DISEPAKATI |
| PG2-K07 | Data Tabel Huria diperbaiki layout agar padat; semua filter yang masih relevan dipertahankan. | DISEPAKATI |
| PG2-K08 | Pusat memiliki Dashboard, Data Tabel, Visualisasi, Target, Kelola Wilayah & Huria, Wilayah & Huria; tanpa Kelola Kategori, Kelola Keuangan, Fasilitas dan Anggaran lokal. | DISEPAKATI (nama menu dirapikan dalam rancangan) |
| PG2-K09 | Pusat hanya memperoleh nominal penerimaan yang menjadi bagian Pusat (55% dari yang eligible), bukan 45%, kas, fasilitas 100%, pengeluaran atau anggaran Huria. | DISEPAKATI |
| PG2-K10 | Dashboard Pusat menggunakan grafik utama tahunan 2023–2026 dan analitik/storytelling khusus Pusat; data 2026 pelengkap untuk demo bila detail nyata tidak ada. | DISEPAKATI; desain grafik tambahan USULAN |
| PG2-K11 | Data Tabel/Visualisasi Pusat adaptasi filter checklist Distrik → Ressort → Huria dari sistem lama; UI ringkas, kategori/subkategori mengikuti pilihan Huria; hanya nilai bagian Pusat. | DISEPAKATI |
| PG2-K12 | Pada perbandingan, kategori yang tidak dimiliki/dapat dibandingkan oleh semua Huria terpilih dinonaktifkan. Fasilitas tidak memiliki alokasi Pusat, sehingga tidak pernah digunakan sebagai nilai komparasi Pusat. | DISEPAKATI; desain mapping/state rinci USULAN |
| PG2-K13 | Target tahunan per Huria ditetapkan Pusat; periode Desember–November; sistem memberi rekomendasi dari pertumbuhan dua periode lengkap sebelumnya dan ML yang relevan. Pusat menetapkan nilai final. | DISEPAKATI; formula dan horizon ML rinci USULAN |
| PG2-K14 | Pusat dapat menambah distrik pada level distrik, ressort pada level ressort, dan generate akun Huria pada level ressort terpilih. Akun hasil generate dapat login. | DISEPAKATI |
| PG2-K15 | Area Kelola Wilayah & Huria awal hanya memiliki dua jalur Huria yang disiapkan: D IV Toba → Laguboti → HKBP Simaremare Jae; D XI Toba Hasundutan → Balige → HKBP Balige. | DISEPAKATI |
| PG2-K16 | Direktori Wilayah & Huria tetap menampilkan seluruh master resmi; terpisah dari cakupan akun aktif/managed. Tidak membuat ribuan akun. | DISEPAKATI |
| PG2-K17 | Dua akun Huria awal menggunakan kredensial demo yang PM sudah siapkan lokal; akun baru mengikuti email berbasis identitas Huria. Tidak menyimpan atau mengirim password plaintext dalam source/ZIP/dokumen; mekanisme password awal aman perlu finalisasi. | DISEPAKATI untuk kebutuhan login; detail keamanan USULAN |
| PG2-K18 | Gunakan data nyata Balige dan Pusat serta data pelengkap Simaremare Jae, 2026 dan pengeluaran untuk demonstrasi. UI operasional normal; metadata provenance dan pengungkapan penelitian wajib. | DISEPAKATI untuk demo |
| PG2-K19 | PM mengusulkan database MongoDB baru. Rekomendasi teknis: DB terpisah baru, tanpa reset DB lama, seed/import sesuai schema final. | ARAH DISETUJUI SECARA KONSEP; nama/schema dan eksekusi menunggu PM |
| PG2-K20 | ETL/warehouse keuangan baru disempurnakan, bukan warehouse lama; dashboard analitik dan ML memanfaatkan warehouse yang sama; data dictionary/DQ/EDA terbaru. | DISEPAKATI |
| PG2-K21 | Studio disetujui dosen menurut PM; tambahan Sankey/Small Multiples di dropdown Tipe grafik existing; ≥4 KPI pembanding, EDA, drill-down/cross-filter dan storytelling sesuai panduan. | DISEPAKATI; rincian lokasi narasi/ML menunggu validasi |
| PG2-K22 | Implementasi bertahap; setiap sprint satu ZIP patch lengkap, `perbaikan.md`, uji aktual, instruksi apply dan daftar ADD/UPDATE/DELETE; tunggu konfirmasi PM sebelum paket berikutnya. | DISEPAKATI |
| PG2-K23 | Tidak ada implementasi sekarang; dokumen dahulu, PM review seluruh alur dan kontrak. | DISEPAKATI |

**Aturan yang secara eksplisit digantikan:** PG-001 K-02/Q-01 (desain Pusat belum dibahas) kini dirancang di A5–A8; K-15/Q-10 (belum ada tujuan ML) kini diarahkan ke target tahunan Pusat, dengan metode final belum dikunci. PG-001 §4.2/4.4/5.2/6.3/8.1/10/12/15 yang menyebut target pemasukan Huria, KPI lokal vs target, fasilitas sebagai target lokal, dan prediksi target di menu Huria **tidak berlaku**. Semua target penerimaan milik Pusat; anggaran Huria hanya pengeluaran. Rancangan Pusat yang menampilkan bruto 100%, 45% lokal, saldo, pengeluaran atau target kepada Huria diganti oleh pembatasan A3/A5. Rancangan pembagian 45/55 untuk seluruh penerimaan diganti oleh dua jenis alokasi A3. Kriteria akademik, aturan kas/pelaporan, dan histori terdahulu tetap berlaku bila tidak bertentangan.

### A3. Kontrak aturan bisnis, kepemilikan dan akses

| Informasi/aksi | Huria (milik sendiri) | Pusat HKBP |
|---|---|---|
| Pencatatan mingguan pemasukan/pengeluaran, koreksi, pembatalan | Baca/tulis | Tidak |
| Kategori lokal, subkategori, fasilitas | Kelola | Baca metadata kategori penerimaan eligible untuk analitik saja; bukan kelola |
| Penerimaan bruto, bagian lokal, saldo/kas, anggaran, pengeluaran | Baca/tulis sesuai fungsi | Tidak boleh diekspos |
| Penerimaan biasa bagian Pusat | Baca alokasi dari pencatatan sendiri | Baca dari seluruh Huria yang terdaftar dan melapor |
| Target penerimaan tahunan Pusat | Tidak baca/tulis | Baca/tulis |
| Perbandingan antar-Huria | Tidak | Ya, berdasarkan bagian Pusat |
| Direktori organisasi lengkap | Baca | Baca |
| Pengelolaan wilayah aktif dan akun Huria | Tidak | Ya |
| ML rekomendasi target | Tidak | Ya |

Backend wajib menyaring field yang diserialisasi ke Pusat (DTO/projection khusus), bukan hanya menyembunyikan di React. Pusat tidak menerima bruto, local, expense, facilityAmount, reserve, cash, rincian target/anggaran lokal atau nilai historis tersembunyi melalui API, CSV/Excel, tooltip, cache, response debug, atau endpoint model. Huria tidak dapat mengakses target, endpoint Pusat atau laporan Huria lain melalui perubahan ID/URL. Cakupan data master organisasi publik internal berbeda dengan cakupan data keuangan.

Aturan alokasi operasional tetap dua jenis:

- Penerimaan biasa: `pusat = alokasi 55% yang dihitung backend`; `huria = bruto_biasa - pusat`. Pertahankan pembulatan integer rupiah/rekonsiliasi yang sudah ada; lakukan tes angka ganjil dan batch. Jangan menghitung 55% dari gabungan fasilitas + biasa.
- Fasilitas: `huria_fasilitas = bruto_fasilitas`; `pusat_fasilitas = 0`.
- `bruto_total = bruto_biasa + bruto_fasilitas`; `penerimaan_lokal = bruto_biasa - pusat + bruto_fasilitas`.
- `kas_aktual = saldo_awal + seluruh penerimaan lokal yang sah - pengeluaran aktual`. `kas_tersedia = kas_aktual - cadangan_anggaran_tersisa`. Anggaran tidak mengurangi saldo kas aktual dua kali. Target Pusat tidak mengubah kas, cadangan atau transaksi Huria.
- Contoh uji: biasa Rp10.000.000, fasilitas Rp2.000.000, pengeluaran Rp3.000.000 → alokasi Pusat Rp5.500.000; lokal Rp6.500.000; perubahan kas lokal +Rp3.500.000; bruto Rp12.000.000. Pusat hanya melihat Rp5.500.000. Semua perhitungan uang dalam integer rupiah.
- Periode operasional Huria tetap Senin–Minggu, bulan berdasarkan hari Minggu, pelaporan H+3, satu batch per minggu/jenis, koreksi dan audit. Pusat merekap bulanan dari laporan aktif; target tahunan punya siklus khusus Desember–November. Jangan mengganti minggu operasional dengan periode tahunan target. Bedakan belum dilaporkan, dilaporkan nol, kategori tidak berlaku, dan periode belum berakhir.
- Kata “diterima Pusat” perlu dibedakan dari **alokasi bagian Pusat yang dilaporkan**. Tanpa bukti transfer/ledger pembayaran, tidak ada klaim uang sudah diterima, tunggakan atau tanggal setoran nyata. H+3 adalah tenggat laporan, bukan tenggat transfer. Monitoring pembayaran aktual bukan fitur baru yang diputuskan sekarang.
- Historis warta memuat 100% lokal non-fasilitas, transitori dan campuran; jangan memaksa semua menjadi fasilitas atau menghitung ulang nominal asli. Dua aturan operasional baru tetap; histori pengecualian dipertahankan dalam staging/read-only sampai mapping dan kebijakan sah dikonfirmasi (A9).

### A4. Workspace Huria — desain final secara fungsi

Menu: **Dashboard, Data Tabel, Visualisasi, Kelola Kategori, Kelola Keuangan, Anggaran, Fasilitas Gereja, Wilayah & Huria** (8 menu).

#### A4.1. Dashboard (internal saja)

Pertahankan gaya dan analitik Dashboard Huria existing, termasuk tren mingguan/bulanan, histogram nominal per kategori-minggu, horizontal bar kategori, dan insight/storytelling otomatis. Tidak membandingkan Balige vs Simaremare Jae di Huria. Komparasi terhadap periode milik sendiri tetap boleh dan diperlukan untuk KPI dosen. Perbaiki narasi yang membandingkan bulan parsial dengan bulan penuh; histogram bukan transaksi individual jika datanya agregat. Hapus seluruh target penerimaan, gap target, risk prediksi, dan indikator target Pusat dari UI/API/notifikasi/ekspor. Usulan KPI yang tetap menggunakan lima kartu existing:

| KPI | Pembanding tanpa target pemasukan |
|---|---|
| Uang Kas | Saldo akhir periode sebelumnya |
| Total Pemasukan | Bruto periode sebelumnya yang sebanding |
| Pemasukan Huria | Penerimaan lokal periode sebelumnya (termasuk fasilitas bila ada) |
| Alokasi Pusat | Alokasi periode sebelumnya |
| Pengeluaran | Anggaran pengeluaran yang ditetapkan atau periode sebelumnya |

Tampilkan N/A/periode belum lengkap/anggaran belum ditetapkan, jangan membuat persentase palsu bila pembagi nol. Judul tidak mengasumsikan 45%/55% dari keseluruhan bruto. Minimum empat kartu komparatif pada aplikasi; lima di Huria direncanakan. Narasi sesuai nilai terfilter, bukan hardcoded.

#### A4.2. Data Tabel — redesign layout, pertahankan fungsi

Screenshot menunjukkan panel kategori kiri tinggi, sementara parameter periode/dasar nominal kanan hanya mengisi beberapa baris. Akibatnya tabel rekap berada terlalu jauh di bawah. Perubahan bukan menambah filter. Gunakan compact toolbar: tab Pemasukan/Pengeluaran, Mode Periode, Dari Bulan/Sampai Bulan, Dasar Nominal (Bruto/Bagian Huria/Alokasi Pusat hanya jika relevan), tombol kategori (jumlah terpilih), pencarian, reset dan Sembunyikan Filter. Daftar kategori hierarkis bisa popover/drawer atau panel scroll dengan tinggi maksimum (usulan 220–280 px desktop); header ringkas, wrap responsif. Hapus fixed/min-height/ruang kosong yang tidak perlu; tabel langsung setelah filter; tidak ada horizontal overflow seluruh halaman. Pertahankan semua filter relevan, pilih semua/kosongkan, pencarian kategori, mode mingguan/bulanan/tahunan, Custom Export Excel/CSV, subtotal, sorting dan ringkasan saldo. Untuk fasilitas, kolom/item tersedia hanya ketika aktif atau periode historis yang sah sesuai kebijakan penonaktifan. Jangan mengubah cara hitung hanya untuk layout.

#### A4.3. Kelola Kategori dan Kelola Keuangan

Kategori induk + anak sesuai keputusan PG-001. Misalnya Pelean Ibadah Umum → Pelean 1A, 1B, II; Ibadah Sekolah Minggu → Pelean Gereja dan pos; Pelean Tahunan dapat dicatat langsung. Pemasukan/pengeluaran terpisah. Tombol tambah kategori umum dan per-induk tambah subkategori; edit, nonaktifkan, accordion; fasilitas tidak masuk master umum. Form input checklist induk/anak, subtotal dihitung otomatis; kategori tanpa anak dapat diisi langsung; unchecked aktif=0 saat laporan dikonfirmasi; missing laporan bukan 0. Backend memvalidasi kategori aktif, pemilik, period dan jenis. Pengeluaran memakai master pengeluaran dan validasi kas/cadangan. Tambah kategori/subkategori inline menyinkronkan master. Riwayat penamaan/parent/alokasi tetap snapshot.

Catatan bimbingan menyebut pemisahan Pelean 1A/1B menurut sesi pagi/siang. Ini harus tetap dicatat sebagai kebutuhan yang mungkin berguna. USULAN: jika memang diminta input sesi, jadikan rincian opsional di bawah item yang sama (atribut/rincian sesi dengan agregasi mingguan), bukan otomatis memaksa hierarki kategori ketiga atau menghidupkan data kehadiran/sesi legacy. Putuskan sebelum schema final apakah perlu rincian sesi atau cukup total subkategori mingguan, dan bagaimana inputnya; jangan menghasilkan nominal sesi fiktif.

#### A4.4. Anggaran (pengeluaran saja)

Ubah label sidebar dan halaman `Anggaran & Target` menjadi `Anggaran`, adaptasi `app/frontend/src/pages/huria/AnggaranPage.jsx`. Hapus tab/kolom/form target pemasukan, endpoint write target oleh Huria, indikator risiko target lama, dan dependensi target penerimaan di UI. Pertahankan logika anggaran bulanan pengeluaran: misal rencana pembangunan Rp5 juta, kas Rp10 juta, cadangan Rp5 juta, kas tersedia Rp5 juta; pengeluaran pembangunan Rp2 juta membuat kas aktual Rp8 juta, sisa cadangan Rp3 juta, kas tersedia Rp5 juta. Anggaran bukan transaksi kas. Jika melebihi alokasi, beri peringatan dan hanya izinkan bila kas tersedia cukup sesuai aturan existing; tutup bulan melepaskan cadangan tersisa, carry saldo aktual, audit reopen. Parent/child anggaran tidak boleh dihitung dua kali (grain final A12). Target Pusat benar-benar terpisah collection dan hak akses. Data target lokal lama tidak dimigrasikan menjadi target Pusat karena definisi dan periodenya berbeda.

#### A4.5. Fasilitas Gereja

Menu khusus tetap tersedia untuk mengaktifkan fitur. Default OFF per Huria; aktivasi mandiri tanpa Pusat, idempotent. Default induk Fasilitas Gereja; anak sewa gedung, bangku, properti dan dapat ditambah. Backend menetapkan 100/0 tanpa selector persentase; input fasilitas muncul dalam Kelola Keuangan jika ON, kolom/filter/tabel dan ekspor mengikuti status. Jika belum pernah aktif/tidak ada histori: jangan munculkan kategori/kolom. Usulan jika OFF setelah transaksi: hentikan pencatatan baru, pertahankan saldo/histori dan ekspor periode yang memang mempunyai transaksi; jangan menyembunyikan penerimaan historis sehingga total salah. PM perlu konfirmasi perilaku OFF dengan histori. Tidak menambah booking, tarif, kalender, pembayaran, atau inventaris fasilitas. Untuk demo, Balige dapat diaktifkan melalui konfigurasi seed yang disengaja agar skenario fasilitas terbukti; Simaremare Jae bisa tetap OFF; default akun baru tetap OFF. Pemilihan awal Balige ON masih usulan, bukan perubahan runtime sekarang.

#### A4.6. Visualisasi dan Wilayah & Huria

Studio Visualisasi disetujui dosen menurut PM; pertahankan filter existing, tambah Sankey/Small Multiples ke dropdown Tipe grafik, tanpa panel tambahan. Sankey Huria dapat menggambarkan biasa 45/55 + fasilitas 100 lokal dengan nominal benar; bukan klaim pembayaran. Drill-down kategori–subkategori, cross-filter pada grafik terkait (bukan sekadar mengganti dropdown), tooltip, histori valid. Wilayah & Huria tetap direktori master lengkap read-only; tidak menunjukkan data keuangan Huria lain atau form manajemen akun.

### A5. Workspace Pusat HKBP — dashboard dan rekap

Menu: **Dashboard, Data Tabel, Visualisasi, Target, Kelola Wilayah & Huria, Wilayah & Huria** (6 menu). Adaptasi pola UI Dashboard Huria dan pola filter hierarki Pusat lama, bukan menyalin sumber data/sesi/kehadiran/setoran lama. Jangan menyediakan Kelola Kategori, Kelola Keuangan, Anggaran, Fasilitas Gereja sebagai menu Pusat. Layanan analitik dan ML bukan alasan mengakses nominal lokal.

#### A5.1. Dashboard Pusat (usulan grafik dan narasi)

Grafik utama: **Total penerimaan bagian Pusat per tahun (2023, 2024, 2025, 2026)**. Basis tahun kalender untuk grafik ini (Jan–Des), berbeda dari siklus target Des–Nov. Gunakan bar/line tahunan dengan dua Huria yang terdaftar; opsi stacked bar Balige/Simaremare Jae bila ingin melihat kontribusi. Jumlahkan bagian Pusat saja dari revisi aktif; data tahunan 2025/2026 yang parsial tidak disetarakan sebagai tahun penuh. Jangan mengklaim angka demo dua Huria sebagai penerimaan seluruh HKBP. Jika ada analisis histori nasional resmi, gunakan dataset resmi dengan definisi nominal terkonfirmasi dan cakupan eksplisit, tidak digabungkan dengan rekap operasional dua Huria untuk menghindari double count. Data 2026 detail untuk demo dapat dilengkapi dari data pelengkap; Excel Pusat resmi sebenarnya tersedia hingga Nov 2026, jadi jangan mengganti data bulanan resmi dengan angka buatan.

Usulan 5 KPI Pusat (scope Huria terdaftar/terpilih dan periode jelas):

| KPI | Pembanding/definisi |
|---|---|
| Total penerimaan bagian Pusat | Periode kalender sebelumnya yang sebanding |
| Rata-rata penerimaan per Huria yang melapor | Rata-rata periode sebelumnya; denominator Huria dengan laporan sah |
| Total target tahunan Pusat | Total target siklus sebelumnya untuk Huria yang sama dan memiliki target |
| Pencapaian target | Penerimaan eligible vs target pada siklus Des–Nov yang dipilih; hanya Huria dengan target berlaku |
| Kelengkapan pelaporan | Jumlah/rasio laporan yang diharapkan vs diterima atau pembanding periode sebelumnya |

Tidak mencampur total kalender dan target siklus tanpa label. Untuk pencapaian target kolektif gunakan pembilang dan penyebut dari cakupan yang sama, jangan merata-ratakan persentase tiap Huria tanpa alasan. Jika belum ada target, tampilkan belum ditetapkan, bukan nol. Untuk bulan/tahun parsial gunakan periode sepadan dan penanda kelengkapan.

Usulan analisis di bawah grafik utama, mengikuti pola Dashboard Huria dengan pertanyaan → grafik → temuan/narasi otomatis:

| Pertanyaan pengguna Pusat | Grafik | Kesimpulan yang harus dihitung dari data |
|---|---|---|
| Bagaimana tren penerimaan dari tahun ke tahun? | Bar/line tahunan | Pertumbuhan/penurunan nominal; pembanding setara |
| Huria atau wilayah mana menyumbang paling besar? | Horizontal bar/stacked bar menurut Huria, ressort, distrik | Kontribusi dan peringkat hanya pada cakupan yang dipilih; tidak menyamakan kontribusi dengan kualitas pengelolaan |
| Kapan penerimaan meningkat/menurun? | Heatmap bulan × Huria atau line bulanan | Bulan tertinggi/terendah, periode missing, pola musiman jika data cukup |
| Kategori penerimaan apa paling berkontribusi ke Pusat? | Treemap/horizontal bar dan drill-down kategori/subkategori | Komposisi bagian Pusat pada kategori eligible; tidak menampilkan fasilitas |
| Bagaimana pencapaian target tahunan? | Grouped bar realisasi vs target per Huria | Gap, pencapaian, status target; label Des–Nov, target tahunan bukan target lokal |
| Bagaimana perbedaan pola kedua Huria? | Small Multiples atau box plot per Huria | Stabilitas dan distribusi nominal, hanya periode dan kategori yang dapat diperbandingkan |
| Apakah laporan lengkap untuk kesimpulan ini? | Ringkasan/heatmap kelengkapan bila status tersedia | Missing vs nol dan batas kesimpulan; tidak menafsirkan missing sebagai tidak membayar |

Prioritas MVP: grafik tahunan + perbandingan wilayah/Huria + tren/heatmap + kontribusi kategori + target/realisasi dan narasi terhitung. Tidak perlu memaksakan semua grafik menjadi kartu baru bila satu grafik melayani beberapa pertanyaan. Insight harus mendukung keputusan target dan monitoring penerimaan, bukan membahas kas/pengeluaran lokal. EDA dan storytelling Pusat wajib dihitung dari scope yang diizinkan. Untuk syarat tertulis satu halaman narasi, gunakan subhalaman/tab analisis mendalam dari Dashboard tanpa menambah menu utama, jika komponen narasi existing belum cukup menurut dosen. Ini usulan penempatan, bukan fitur yang sudah diputuskan dosen.

#### A5.2. Data Tabel Pusat

Filter compact memakai checklist tingkat Distrik → Ressort → Huria, pencarian, pilih semua/kosongkan, jumlah terpilih, tahun/rentang bulan, mode mingguan/bulanan/tahunan sesuai data yang ada, dan kategori/subkategori eligible. Usulan UI: toolbar periode/ekspor dan tombol filter wilayah/kategori membuka panel yang dapat di-scroll; ringkasan aktif tetap terlihat, tabel tidak terdorong jauh ke bawah. Adaptasi pola checklist lama yang dikenal PM; hindari fixed-height kosong besar.

Tabel: Distrik, Ressort, Huria, periode, kategori/subkategori jika dipilih, nominal bagian Pusat dan subtotal/total valid. Data resmi bulanan tidak boleh dipaksakan menjadi data mingguan atau rincian kategori; mode/kolom unavailable bila grain sumber tidak mendukung. Target dan pencapaian bila diminta hanya pada basis tahunan yang jelas (dapat tetap difokuskan di menu Target). CSV/Excel berdasarkan filter/kolom yang tersedia, tidak memuat bruto, bagian lokal, fasilitas, pengeluaran, saldo atau anggaran. Tidak perlu filter dasar nominal 100/45/55 seperti Huria, karena nominal Pusat hanya bagian Pusat. Data Tabel tidak menyediakan input transaksi.

### A6. Visualisasi Pusat dan kontrak perbandingan

1. Pilih wilayah secara hierarki; memilih distrik/ressort mencakup Huria yang memang terdaftar dalam cakupan dan dapat dibandingkan, bukan menciptakan transaksi untuk master tanpa akun. Pilih satu atau lebih Huria lewat checklist. Direktori lengkap tetap terpisah.
2. Setelah pemilihan Huria, muat kategori/subkategori penerimaan eligible yang dimiliki Huria terpilih dari backend. Jika satu Huria, tampilkan kategori dan anak yang tersedia milik Huria tersebut. Jika dua atau lebih, tampilkan daftar dengan indikator ketersediaan per Huria dan nonaktifkan kategori yang tidak dapat dibandingkan pada semua Huria. Kategori berbeda nama tetapi makna sama boleh dibandingkan hanya melalui mapping standar yang valid; jangan menganggap semua nama mirip identik. Jika induk sama tetapi child berbeda, parent total dapat dibandingkan dengan label cakupan definisi yang jelas; child tertentu hanya jika kompatibel di semua pilihan. Usulan union daftar + intersection pilihan valid (disable item yang hanya ada di sebagian), bukan memaksakan data missing menjadi nol.
3. Fasilitas Gereja: Balige ON dan Simaremare Jae OFF → opsi fasilitas tidak dapat dipilih. Karena seluruh fasilitas memiliki 0 alokasi Pusat, **meskipun kedua Huria ON tetap tidak ada nominal fasilitas yang berhak dibandingkan oleh Pusat**. Jika PM ingin contoh status disabled sesuai rancangan, tampilkan hanya label yang diizinkan (misal “Tidak termasuk penerimaan bagian Pusat” / “Tidak tersedia untuk seluruh Huria”), tanpa nominal/detail pribadi fasilitas; alternatif paling ketat adalah sembunyikan fasilitas dari endpoint finansial. Jangan kirim data 100% lokal agar frontend bisa meng-disable sendiri. PM perlu menyetujui batas metadata fasilitas, bukan batas uang (batas uang sudah pasti).
4. Filter periode dan chart type existing; hanya bandingkan data dengan grain, definisi kategori, dan periode yang setara. Status: AVAILABLE_REPORTED, AVAILABLE_ZERO, AVAILABLE_NOT_REPORTED, NOT_APPLICABLE/NOT_COMPARABLE. Nilai kosong tidak menjadi nol otomatis. Perubahan pilihan Huria membersihkan pilihan kategori yang tidak lagi sah; pesan empty-state jelas.
5. Chart perbandingan: bar/line/stacked bar, heatmap, treemap, small multiples, box plot, dan jenis yang relevan. Tambah advanced ke dropdown Tipe grafik yang ada, bukan filter baru. Pusat tidak membuat Sankey bruto→45/55 sebab melanggar scope; Sankey yang relevan jika diperlukan: bagian Pusat dari kelompok wilayah→Huria atau kategori→subtotal Pusat, tanpa bagian lokal. Drill-down distrik→ressort→Huria→kategori; cross-filter antar-grafik dengan shared state dan reset; tooltip hanya bagian Pusat. Jangan memakai proxy previewWilayahData yang menciptakan kehadiran, sesi, tanggal setoran, atau pembagian proporsional palsu.

Contoh perbandingan (ilustrasi, bukan data asli):

| Kategori | Balige | Simaremare Jae | State checklist |
|---|---|---|---|
| Pelean Ibadah Umum / 1A | Ada | Ada | Bisa dipilih |
| Pelean Ibadah Umum / 1B | Ada | Ada | Bisa dipilih |
| Ibadah Sekolah Minggu / pos tertentu | Ada | Tidak memiliki | Disabled |
| Pelean Tahunan | Ada | Ada | Bisa dipilih jika definisi sama |
| Fasilitas Gereja | Aktif | Nonaktif | Disabled/tidak masuk scope; tidak ada nominal Pusat |

Jika kategori ada tetapi satu laporan minggu belum masuk, kategorinya tidak otomatis hilang dari master; data periode itu missing dan analisis menampilkan keterbatasannya. Ini berbeda dengan kategori tidak dimiliki. Jika hanya satu Huria dipilih, kategori unik eligible boleh divisualisasikan; fitur fasilitas tetap bukan pendapatan Pusat.

### A7. Target tahunan Pusat — alur bisnis dan Machine Learning

#### A7.1. Siklus target, definisi dan contoh

Target hanya untuk penerimaan bagian Pusat per Huria (bukan bruto, 45% lokal, kas, pengeluaran, fasilitas atau anggaran). Periode tahunan Desember tahun sebelumnya sampai November tahun berikutnya. Gunakan ID `tahun_akhir`/cycleEndYear (usulan):

| Siklus | Tanggal awal–akhir inklusif | Kegunaan |
|---|---|---|
| TA 2024 | 01 Des 2023 – 30 Nov 2024 | Aktual pembanding A |
| TA 2025 | 01 Des 2024 – 30 Nov 2025 | Aktual terbaru B |
| TA 2026 | 01 Des 2025 – 30 Nov 2026 | Target periode berikut berdasarkan A dan B |
| TA 2027 | 01 Des 2026 – 30 Nov 2027 | Target berikut pada waktu sekarang bila data TA2026 sudah lengkap dan sah |

Contoh PM TA2024→TA2025→TA2026 merupakan contoh perhitungan historis. Pada 10 Desember 2026, TA2026 sudah berakhir, sehingga target prospektif saat ini adalah TA2027; jangan menyebut prediksi TA2026 sebagai forecast baru jika aktualnya sudah diketahui. Evaluasi retrospektif hanya memakai data yang tersedia sebelum siklus target dimulai.

Usulan baseline rekomendasi pertumbuhan (bukan model ML terlatih):

- A = total bagian Pusat pada siklus pembanding yang lengkap.
- B = total bagian Pusat pada siklus terakhir yang lengkap.
- g = (B − A) / A, jika A > 0 dan cakupan/kelengkapan sebanding.
- Rekomendasi pertumbuhan dasar = B × (1 + g). Contoh A Rp100 juta; B Rp120 juta; naik 20%; rekomendasi Rp144 juta untuk periode berikut. Jika turun, contoh A Rp100 juta, B Rp90 juta, g −10%, baseline Rp81 juta. Keputusan penurunan target, batas kenaikan, pembulatan, dan basis B vs target lama adalah kebijakan Pusat; usulan default memakai aktual B, bukan target lama. PM/Pusat menyetujui kebijakan sebelum implementasi.
- Bila A nol, A/B belum lengkap, cakupan berubah, atau histori terlalu sedikit, jangan membagi nol/menampilkan rekomendasi palsu. Tampilkan alasan, baseline sederhana jika layak, dan izinkan Pusat menentukan target manual. Jangan menutup kekosongan laporan dengan nol. Kelengkapan historis dihitung berdasarkan definisi data, bukan hanya ada sebuah file.
- Target final tidak otomatis berubah saat laporan baru masuk atau ML retrain. Pusat memilih nilai, menyimpan dengan waktu, aktor, basis rekomendasi, versi model dan alasan perubahan, lalu revisi bila diperlukan sesuai audit. Target adalah rencana, bukan transaksi/pembayaran; tidak dapat diakses Huria.

#### A7.2. Rancangan form Target (usulan UI)

Pilih Distrik/Ressort/Huria → pilih siklus Des–Nov → tampilkan dua siklus aktual lengkap, pertumbuhan Rp/% dan status data → tampilkan saran pertumbuhan baseline + saran model ML bila tersedia dan valid → field target tahunan yang dapat diedit → simpan target dan histori. Tabel target per Huria menampilkan siklus, target, realisasi bagian Pusat, pencapaian %, gap target, status, tindakan lihat/edit sesuai periode. Realisasi sampai tanggal tertentu, target tahunan tidak dijumlah ulang sebagai 12 target bulanan. Tidak wajib menetapkan target per kategori atau target per bulan karena PM meminta target tahunan per Huria. Hindari mengunci target otomatis dari ML. Form memilih data/histori input baru yang valid dan dapat menjalankan inferensi; bila dosen meminta input eksplisit, sediakan form skenario dengan fitur yang memang digunakan model dan validasi.

#### A7.3. DASI — bedakan analisis pertumbuhan dan model terlatih

Problem framing yang paling sesuai: **prediksi total penerimaan bagian Pusat pada siklus Desember–November berikutnya, sebagai masukan penetapan target tahunan tiap Huria**. Regresi numerik, bukan klasifikasi yang dipaksakan. Prediksi penerimaan dan target kebijakan berbeda: model memperkirakan nominal aktual mendatang; Pusat menggunakan perkiraan dan pertumbuhan sebagai saran untuk target yang disetujui manusia. Model tidak boleh belajar target buatan sebagai ground truth aktual, atau menyatakan formula g sebagai ML.

Data nyata Balige memiliki 130 minggu kandidat dan cakupan tidak lengkap; dua akun demo saja menghasilkan sangat sedikit siklus tahunan independen. Data resmi Pusat 47 bulan (Jan2023–Nov2026) menghasilkan tiga siklus penuh Dec2023–Nov2024, Dec2024–Nov2025, Dec2025–Nov2026 untuk unit yang lengkap; Jan–Nov2023 adalah siklus parsial. Jumlah baris besar tidak menjamin cukup observasi tahunan per Huria. Jangan melatih model per Huria dengan dua angka tahunan saja atau mengklaim 1.955 baris Balige sebagai 1.955 tahun. Simaremare Jae dan sebagian data pengeluaran/2026 yang dibuat untuk demo bukan label penelitian nyata.

Usulan pilihan metode utama (perlu PM/Elisabeth menyepakati setelah validasi sumber): latih model panel lintas Huria pada grain bulanan menggunakan data resmi Pusat yang sudah diverifikasi sebagai nominal bagian Pusat/kolom target yang tepat; prediksi 12 bulan ke depan pada awal siklus Des–Nov dengan fitur point-in-time, direct horizon atau recursive forecasting yang diuji. Jumlahkan 12 prediksi bulanan menjadi forecast tahunan. Alternatif: model panel tahunan jika jumlah siklus/coverage/validasi memadai, tetapi data tahunan terbatas sehingga bulanan lebih realistis. Jangan memakai data bulanan resmi sebagai breakdown kategori jika tidak tersedia. Jika makna `Total Input`, `Total Terima` dan `Target` belum dikonfirmasi, jangan menyamakan salah satunya dengan alokasi 55% atau mengalikan kembali 55%. Tahan penggunaan sebagai label sampai definisi jelas; bila tidak layak, minta persetujuan dosen untuk problem alternatif (forecast mingguan/bulanan dengan data valid) dan gunakan baseline pertumbuhan di form Target sementara, jujur bahwa DASI belum selesai.

Kontrak eksperimen:

| Kebutuhan | Rencana |
|---|---|
| Target | Nominal aktual bagian Pusat bulan mendatang / jumlah siklus mendatang, sesuai data terverifikasi |
| Feature | ID/encoding Huria, distrik, ressort, bulan, lag 1/2/3/12, rolling mean/std, histori siklus lengkap, tren dan cakupan yang diketahui saat cutoff; evaluasi fitur tidak tersedia |
| Baseline statistik | Last comparable period, seasonal naive atau pertumbuhan A→B; formula A7.1 tetap sebagai pembanding |
| Minimal 3 algoritma | Linear Regression, Random Forest Regressor, Gradient Boosting Regressor (atau model lanjutan sah yang setara) |
| Tuning | Grid/Random Search dengan fold berdasarkan cutoff tanggal global |
| Validasi | Split temporal seluruh Huria per tanggal, bukan random row split; rolling-origin backtest sesuai horizon 12 bulan; fit transform hanya pada train; jangan memakai aktual masa depan atau revisi yang baru diketahui setelah cutoff |
| Metrik | MAE, RMSE, R² dan MAPE dengan aturan nol yang transparan; evaluasi bulanan dan agregasi tahunan, coverage, baseline comparison; jangan menjanjikan akurasi |
| Error analysis | Residual terbesar, bias wilayah/ukuran nominal/periode, data kurang lengkap, keterbatasan horizon; aktual vs prediksi pada holdout |
| Model final | Pipeline + artefak aman `.joblib`/format sesuai dosen, versi/model card, parameter, data cutoff/hash/feature schema, perintah reproducible |
| Integrasi | FastAPI internal dipanggil Go setelah otorisasi Pusat; hasil pada menu Target; form input baru, grafik actual vs predicted dan residual/metrik model |
| Fallback | Model unavailable/warehouse stale/data tidak cukup: rekomendasi deterministik bila sah, status jelas, target manual tetap berfungsi; tidak mengaku hasil ML |

Target tahunan untuk Huria baru tanpa histori: bisa ditetapkan manual, jangan paksa model; model lintas Huria untuk cold-start hanya bila dilatih dan diuji untuk kondisi tersebut. Satu tugas regresi valid memenuhi jenis tugas utama DASI; klasifikasi risiko/Deep Learning/XAI tidak perlu dipaksakan. Evaluasi model pada data nyata terpisah dari demonstrasi data generated. Model lama per sesi Pelean tidak cocok; adaptasi pipeline/API/visual evaluasi, latih ulang dan jangan memakai metrik lama sebagai hasil baru.

### A8. Kelola Wilayah & Huria, pembuatan akun, dan direktori

#### A8.1. Dua ruang data yang berbeda

- **Wilayah & Huria** = direktori master organisasi lengkap, read-only di kedua role. Pertahankan data resmi 34 label distrik, 858 pasangan distrik–ressort, 3.869 baris unit dari sumber (bukan klaim jumlah gereja aktif unik resmi). Tandai duplikat identitas untuk review. Menampilkan struktur sampai Huria tanpa mengharuskan akun. Data keuangan/credential tidak ditampilkan. Entitas baru yang dibuat Pusat dapat ditambahkan ke direktori tanpa menggandakan entitas resmi; sumber dan status verifikasi dicatat.
- **Kelola Wilayah & Huria** = ruang onboarding/manajemen akun oleh Pusat, hanya jalur yang sudah dimasukkan ke cakupan pengelolaan. Default dua jalur di bawah. Tidak perlu meng-generate semua akun dari master lengkap. USULAN teknis: satu master canonical distrik/ressort/huria plus status/membership onboarding `managed/enrolled`, bukan dua master identitas yang bertentangan. Query berbeda untuk direktori lengkap dan pengelolaan. Entitas yang sudah ada di master dapat dipilih/diaktifkan dalam ruang managed; tambah baru jika benar-benar belum ada. Distrik/ressort managed boleh belum punya anak; akun hanya untuk Huria.

```text
PUSAT HKBP — Kelola Wilayah & Huria (seed awal)
├── Distrik IV Toba
│   └── Ressort HKBP Laguboti
│       └── HKBP Simaremare Jae (H-520, ID internal dari sumber)
└── Distrik XI Toba Hasundutan
    └── Ressort HKBP Balige
        └── HKBP Balige (H-1657, ID internal dari sumber)
```

Pastikan label resmi dan parent sesuai file master yang dimiliki PM; ID H-520/H-1657 bukan ID resmi HKBP. Direktori tetap memiliki distrik/ressort/huria lain tanpa akun. Tabel Pusat operasional hanya mencakup Huria yang memang punya data/terdaftar, bukan seluruh 3.869 unit sebagai nol.

#### A8.2. Alur UI level demi level

| Level yang dibuka | Isi | Tombol utama |
|---|---|---|
| Pusat / daftar distrik | Distrik managed, awal dua | Tambah Distrik |
| Distrik terpilih | Ressort managed pada distrik tersebut | Tambah Ressort |
| Ressort terpilih | Huria/akun managed pada ressort tersebut | Tambah Huria / Generate Akun Huria |
| Akun Huria | Nama, email, status, parent, tindakan manajemen | Lihat status / reset sandi / nonaktifkan (usulan) |

Breadcrumb Pusat > Distrik > Ressort > Huria, kembali ke level sebelumnya, pencarian dan jumlah anak, validasi parent. Contoh alur baru: Tambah Distrik Michael (contoh saja) → masuk distrik → tambah ressort baru → masuk ressort → pilih/tambah Huria → generate akun. Tidak membuat user Distrik/Ressort, tidak memberi hak akses finansial berdasarkan level organisasi. Jika Huria sudah ada di direktori resmi, gunakan identitas itu agar tidak duplikat. Jika akun sudah ada, tampilkan akun yang sama/kelola, jangan membuat akun kedua tanpa alasan. Akun baru wajib memiliki profil, scope owner Huria, kategori default, status fasilitas OFF, saldo awal sesuai proses onboarding dan dapat login melalui autentikasi normal; saldo/rencana/laporan tidak otomatis diisi angka fiktif kecuali seed demo eksplisit.

#### A8.3. Kredensial dan keamanan (usulan teknis)

- PM menyebut dua akun seed telah diberi sandi demo lokal. Pertahankan kemampuan login dua akun dengan kredensial yang dimasukkan PM pada seed, jangan mencatat nilai sandi di dokumen, source, ZIP, README publik atau log. Akun Pusat juga disiapkan lewat konfigurasi lokal aman. Jangan gunakan password demo lemah bersama pada deployment publik berisi data nyata.
- Email default diturunkan dari nama Huria (slug normalisasi + suffix/domain konfigurasi), collision case antarwilayah ditangani secara deterministik/konfirmasi sebelum simpan. Gunakan email yang benar-benar dapat menjadi login unik; jangan mengarang alamat email institusi yang diklaim resmi. PM dapat menentukan domain demo lokal. Password awal harus disediakan/generate secara aman (unik, sementara, random atau input lokal oleh Pusat; perubahan wajib pada login awal untuk produksi, usulan). Password yang mudah ditebak dari nama tidak layak untuk produksi. Hanya hash bcrypt/algoritme password existing yang aman tersimpan; tidak dapat melihat kembali plaintext. Sandi awal dapat ditampilkan sekali kepada Pusat setelah generate dan disampaikan melalui kanal aman; reset tanpa membaca sandi lama. Rate limit, sesi TTL, role scope dan audit account creation.
- Onboarding harus atomik secara logis/idempotent: reservasi identitas/email, buat profil dan default state, buat user, audit. Bila gagal jangan meninggalkan akun dapat login tanpa profil; rollback/compensation atau transaksi sesuai dukungan deployment MongoDB. Validasi duplikasi dan parent server-side; concurrent creation tidak membuat akun ganda. Nonaktifkan user tanpa menghapus histori laporan; logout/revoke session bila perlu. Tidak menambah role Distrik/Ressort.

### A9. Database MongoDB baru dan strategi data

#### A9.1. Rekomendasi reset terisolasi, bukan menghapus DB lama

PM mengusulkan database baru supaya schema, alur dan data sesuai hasil bimbingan. Rekomendasi: setujui secara konsep, dengan nama usulan `hkbp_keuangan_final_dev` (bukan nama final sampai PM menyetujui). Tetap MongoDB; tidak mengubah Go/Gin, React/Vite, Python/FastAPI dan SQLite. DB lama `hkbp_keuangan_huria_dev` dipertahankan sebagai backup/read-only untuk audit dan rollback. Tidak menggunakan kembali DB `HKBP`, `hkbp_keuangan_dev`, `hkbp_v2_dev`, atau data simulasi legacy tanpa mapping. Tidak menjalankan dropDatabase atau reset produksi. DB baru dapat di-seed dari master resmi, dua akun demo, kategori/subkategori, fasilitas, data nyata/derived/generated yang diberi provenance. Pusat baru dan Huria baru menggunakan schema yang sama; satu DB operasional, bukan dua database terpisah untuk role.

Urutan cutover: (1) simpan backup DB lama dan source, catat versi; (2) finalisasi kontrak schema/index/API; (3) buat seeder/importer idempotent yang menolak nama DB lama, dry-run, konfigurasi .env lokal dan readiness marker schema; (4) import master/dua managed path dan akun; (5) seed data demo dan import data asli tervalidasi ke staging/collection yang sesuai; (6) cek jumlah, identitas, kas, pembagian, histori, scope dan FK warehouse; (7) jalankan backend/frontend sesuai versi yang cocok pada DB baru; (8) generate warehouse, model dan uji end-to-end; (9) switch konfigurasi setelah PM menerima; rollback menggunakan pasangan source/config/DB lama, jangan campur frontend baru dengan backend schema lama. Seed harus mencegah overwrite transaksi pengguna dan tidak menghapus DB lama. Untuk standalone Mongo, pertahankan pola revision head/CAS yang sudah bekerja atau gunakan transaksi bila replica set terkonfirmasi; jangan menambah dependensi deployment tanpa alasan.

#### A9.2. Rancangan collection konseptual (nama existing dipertahankan bila cocok; belum DDL final)

| Domain / collection | Rancangan dan perubahan |
|---|---|
| `pusat`, `distrik`, `resort`, `huria` | Master canonical, relasi parent, sumber resmi/internal, status managed/enrolled terpisah dari master lengkap; indeks parent, identitas internal stabil, duplikasi nama terverifikasi |
| `users`, `sessions` | Dua role; email unik, bcrypt hash, owner Huria, status, TTL session; bootstrap Pusat; generate akun Huria |
| `kelompok_kategori`, `aturan_klasifikasi` | Standardisasi untuk analitik antar-Huria; mapping semantic per induk/anak, tidak sama dengan master lokal |
| `kategori_keuangan` | Tambah parent/optional subkategori pada revisi master; node id/parent id, kind, classification key, snapshot, masa aktif; sumber ordinary vs facility dipaksa backend |
| `aturan_alokasi` | Dua kebijakan fixed ordinary 45/55 dan facility 100/0, bukan form persentase bebas |
| Pengaturan fasilitas per Huria (field head atau collection baru) | enabled, masa aktif, referensi induk fasilitas; idempotent; keputusan exact schema sebelum coding |
| `aturan_pelaporan`, `saldo_awal`, `keuangan_huria` | Pertahankan kalender/owner/head refs/version/start/saldo awal; schemaVersion baru dan validasi |
| `laporan_mingguan` | Revisi aktif per Huria/minggu/jenis; row leaf/induk langsung, kategori & parent snapshot, bruto/local/central, jenis alokasi, provenance internal, optional rincian sesi hanya jika disetujui; revision audit |
| `rencana_bulanan` | Hanya anggaran pengeluaran Huria; tidak menerima target pemasukan. Rencana legacy pemasukan tidak otomatis diubah menjadi target Pusat |
| Target Pusat (nama usulan `target_tahunan_pusat`) | Grain Huria + cycleEndYear, nilai target, periode awal/akhir, revisi, input/basis rekomendasi, versi model, aktor Pusat, audit. Tidak dapat diakses Huria |
| `penutupan_bulanan`, `riwayat_perubahan` | Pertahankan closing/reopen, before/after, histori fitur, category, report, onboarding; audit akses target Pusat sesuai kebutuhan |
| Staging/import histori (nama usulan, final saat schema) | Rekap sumber Balige dan Pusat, record/laporan/sumber ID, grain, periode kandidat, nominal sumber, exception/validasi/provenance; tidak otomatis menjadi transaksi aktif |
| `metadata` | schemaVersion, ready marker, seed/import version, source lineage, calendar, timestamps; tidak menolak hanya karena bukan SIMULASI; tanpa rahasia |

Pertahankan logical key revisi active head (unique secara logis). Jangan membuat unique index mentah `huriaId+key` pada semua revisi jika histori memang berbagi key. Tambah indeks sesuai lookup parent, scope Huria, periode dan target tahunan aktif; referensi valid server-side. Simpan nominal sebagai integer rupiah, waktu UTC dengan atribusi kalender WIB. Exact BSON field/collection/index/API dan migrasi harus direview sebelum sprint pertama; tabel ini bukan schema siap deploy. Jangan membuat jumlah collection tertentu sekadar mengejar jumlah.

#### A9.3. Sumber data, demo dan import

| Sumber | Pemakaian | Larangan/validasi |
|---|---|---|
| Master resmi Pusat | Direktori penuh; identitas dua managed Huria | Tidak membuat akun untuk seluruh master; identitas duplikat diverifikasi |
| Excel Balige ringkas 2023–2025 | Histori penerimaan kategori-minggu kandidat (1.955 baris) | Pemetaan parent/subkategori, validasi sumber, konflik dan alokasi; jangan menganggap semua baris valid final |
| Warta asli & workbook lengkap Balige | Rincian kategori/pos dan 791 baris rincian pengeluaran bulanan sebelum review | Jangan menggandakan laporan mingguan dengan rekap bulanan; tidak menebak sesi/nominal |
| Data Simaremare Jae | Data pelengkap demonstrasi dua Huria karena data rinci tidak tersedia (diizinkan dosen menurut PM) | Jangan mengklaim sebagai transaksi asli atau ground truth penelitian |
| Detail Balige 2026 dan pengeluaran | Data pelengkap untuk demo; nominal sumber pengeluaran dapat dipakai sebagai dasar jika tersedia | Jika waktu/kategori atau angka disintesis, tandai internal; jangan mengubah catatan bulanan asli menjadi tanggal mingguan faktual |
| Excel Pusat Jan2023–Nov2026 | Analitik histori resmi/ML bila definisi target 55% dan grain valid | `Total Input`, `Total Terima`, `Target` perlu konfirmasi; jangan menghitung ulang 55%, klaim utang, atau menumpuk dengan transaksi demo |

PM meminta UI biasa tidak diberi kata dummy/simulasi pada setiap angka. Terapkan UI operasional yang bersih dalam lingkungan demonstrasi yang jelas, tetapi jangan menyamarkan data generated sebagai fakta gereja. Simpan `source_type`/lineage dan atribut actual/derived/generated secara internal, dataset manifest, seed deterministik, metode distribusi dan periode; dokumentasikan secara jujur pada laporan penelitian, jurnal, EDA/model card dan konteks demo. Pengujian UI boleh memakai data pelengkap untuk membuat kedua Huria dapat dibandingkan; evaluasi model dan klaim empiris pada data nyata harus dipisahkan. Penerimaan 100% lokal non-fasilitas, transitori/campuran dan selisih sumber jangan dipindahkan ke fasilitas hanya agar lolos aturan. Konflik warta yang diketahui (14 Jan 2024, 4 Mei 2025; kemungkinan multi-report lain) perlu review. Balige 2025 belum sepanjang tahun; 2024 ada gap. Untuk seed 2026, jangan mengganti data resmi Pusat 2026 yang sudah tersedia dengan data buatan. Semua import memakai dry-run, ID sumber unik, rekonsiliasi dan repeat-run tanpa duplikasi. Tidak mempublikasikan nama penyumbang/dokumen privat; distribusi sesuai izin.

### A10. ETL, warehouse, EDA, visualisasi, dan capaian akademik

#### A10.1. Fondasi data

Pertahankan `etl/build_keuangan_warehouse.py`, `etl/test_build_keuangan_warehouse.py`, `warehouse/schema_keuangan.sql` sebagai fondasi. SQLite hasil baru tetap `warehouse_keuangan.db` (path existing `data/processed/`), bukan warehouse.db legacy. Saat baseline schema tersedia 4 dimensi dan 4 fakta + metadata; belum ada file hasil baru di arsip sebelumnya. Sesuaikan dim_huria (master dan managed status), dim_kategori (parent/child, standard key, allocation type dan snapshot), dim_minggu, dim_bulan (cycleEndYear atau dim_siklus jika perlu), fact_keuangan_mingguan, fact_rencana_bulanan (anggaran saja), fact_pelaporan, fact_saldo_awal. Tambah fakta target tahunan Pusat dengan grain Huria×siklus dan fakta histori resmi Huria×bulan jika dibutuhkan ML; jangan join target tahunan ke tiap minggu lalu dijumlah. Views terpisah untuk Huria lokal/Pusat central-only; lindungi data lokal pada endpoint dan ekspor. Integrasi analitik/machine learning menggunakan warehouse yang sama, MongoDB untuk transaksi dan saldo live. Snapshot freshness terlihat, cache invalidation setelah perubahan; ETL gagal tidak merusak snapshot valid. Tombol ETL Pusat opsional bukan menu wajib; script manual reproducible cukup untuk MVP bila terbukti. Hapus batas SIMULASI-only dan validasi uniform 55%, ganti schema validation, allocation-type reconciliation dan source-type policy. Test source berbeda, active revision, duplicate, parent-child, facility ON/OFF, target cycle boundary, missing/zero, atomic snapshot, FK/integrity, row counts dan nominal.

#### A10.2. Data dictionary, kualitas, EDA

- `docs/DATA_DICTIONARY_KEUANGAN.md`: update seluruh collection, grain, tipe, relasi, logical keys/revision, scope akses, kategori/subkategori, fasilitas, target Des–Nov dan provenance; ERD Mongo/SQLite. Jangan mengklaim ID internal sebagai ID resmi.
- `docs/DATA_QUALITY_REPORT.md`: ukur sebelum/sesudah cleaning untuk completeness, validity, consistency, uniqueness; missing vs nol, periode, kategori langsung tanpa child, konflik, sumber, alokasi biasa/fasilitas/exception, rekonsiliasi saldo, duplicate master/report, coverage per cycle. Hasil sesudah diisi hanya setelah cleaning benar-benar dijalankan; tidak ada angka hasil fiktif.
- `notebooks/01_eda.ipynb` dan `docs/EDA_TEMUAN.md`: perbarui dari sesi/kehadiran legacy menjadi keuangan terbaru; baca warehouse, deskriptif mean/median/std/kuartil, distribusi, korelasi relevan (jangan membuktikan hubungan matematis 45/55 sebagai insight), outlier IQR, tren, cakupan, perbandingan wilayah pada bagian Pusat, analisis pertumbuhan TA. Minimal 5 temuan tertulis berdasar angka valid dengan periode, cakupan, metode dan implikasi; pisahkan data nyata dan demo. Gunakan temuan awal PG-001 sebagai bahan bukan klaim final. Outlier tidak otomatis fraud.
- Huria: analisis internal kas/pemasukan/pengeluaran, fluktuasi, top kategori, distribusi, realisasi anggaran; Pusat: tren tahunan/bulanan, kontribusi dan perbandingan Huria, pencapaian target, kelengkapan laporan. Storytelling sesuai pertanyaan pengguna dan scope. Tidak menghidupkan target pemasukan lokal.

#### A10.3. Checklist DALIS dan DASI yang masih berlaku

| Komponen wajib | Status pada PG-002 / bukti yang diperlukan |
|---|---|
| Dataset tabular non-Kaggle, ≥500 primer atau ≥5.000 publik, ≥10 atribut, dimensi analitik dan target yang layak | Balige 1.955 baris staging/19 kolom cukup secara ukuran sebelum validasi; Pusat resmi tersedia. Validasi final, izin/anonimisasi dan provenance |
| Data dictionary, sumber/izin, DQ sebelum/sesudah | Ada dictionary/DQ generasi lama; update dan hasil aktual |
| EDA statistik, distribusi, korelasi, outlier, ≥5 temuan tertulis | Dashboard memiliki EDA; notebook/temuan final dari warehouse terbaru belum selesai |
| Warehouse skema bintang/snowflake ≥1 fakta & 3 dimensi + ETL reproducible | Fondasi 4+4 ada; schema update, generate, rekonsiliasi, pakai bersama DA/ML |
| ≥10 visualisasi, ≥5 jenis advanced | 10 tipe existing dan persetujuan Studio dari dosen menurut PM; 3 advance jelas sesuai contoh; tambah Sankey/Small Multiples melalui dropdown yang ada dengan scope tepat |
| Filter global, drill-down, cross-filter antar-chart, tooltip | Filter existing; verifikasi interaksi lintas grafik dan hierarki baru |
| ≥4 KPI dengan pembanding | Tambah pembanding pada kartu Huria dan rancangan Pusat, tanpa target lokal |
| Halaman storytelling dengan temuan/pertanyaan keputusan | Komponen narasi existing; sediakan subhalaman/tab jika diperlukan sesuai ketentuan dosen; tidak menambah menu utama tanpa kebutuhan |
| Responsif, pengujian 3–5 calon pengguna | Lakukan setelah fitur stabil, catat bukti |
| DASI: problem framing/target/fitur/baseline | Fokus forecast penerimaan Pusat untuk rekomendasi target tahunan, finalisasi definisi sumber |
| ≥3 algoritma termasuk Linear/Logistic baseline + model lanjutan; tuning | Regresi 3 algoritma A7, tuning aktual |
| Validasi tanpa leakage, metrik, error analysis, model terbaik | Temporal global, holdout dan backtest horizon tahunan, metrik aktual, residual |
| Artefak model, model card, form input baru, API/inferensi dan grafik evaluasi | Integrasi pada Target Pusat, model card terbaru, actual vs predicted/residual untuk regresi |
| Deployment publik, akun demo, URL | Belum terbukti; konfigurasi host/port/CORS/secrets, cek login dan inferensi end-to-end |

Bobot DALIS: A1 10%, A2 10%, A3 20%, A4 30%, A5 15%, A6 15%. DASI: S1 10%, S2 15%, S3 25%, S4 15%, S5 10%, S6 15%, S7 10%. Checkpoint Tracking: CP1 10%, CP2 10%, CP3 15%, CP4 15%, laporan mingguan 10%, CP5 25%, jurnal 15%. Tidak ada estimasi nilai atau jaminan kelayakan UAS. Fokus pemenuhan wajib, bukan menambah fitur yang tidak sesuai. Detail sumber halaman dan ketentuan lengkap ada di arsip PG-001 Bagian B.

Deliverable: README dan requirements, proposal, sampel data legal/tautan privat sesuai izin, ERD dan dictionary/DQ, ETL/schema, notebook EDA/baseline/eksperimen, model/card, source, URL publik dengan akun demo, laporan akhir 12–20 halaman Word/PDF, naskah jurnal template jurnal target SINTA 1–3 atau Scopus aktif, lembar jurnal-target, checklist author guidelines, similarity ≤20% atau lebih ketat sesuai jurnal, ≥20/30 referensi menurut jalur, ≥80% jurnal/prosiding, etika/provenance/AI, slide 10–15 menit + Q&A, logbook/peer assessment, 14 laporan mingguan, bukti uji pengguna dan GitHub. Laporan/jurnal sedang dikerjakan menurut PM, belum diperiksa hasil final. Naskah siap submit, tidak harus accepted. Kontribusi tiap anggota DA dan DS, PR + minimal 1 review, issue/assignee/label/milestone, commit bermakna dan histori nyata, tag checkpoint/final; jangan memalsukan bukti. Faktor individu Tracking GitHub40%, peer30%, Q&A30%. Pertahankan semua ketentuan rinci PG-001 dan panduan asli.

### A11. Rencana sprint berurutan, checkpoint penerimaan dan pembagian tim

**Belum dimulai.** Satu sprint/paket diselesaikan, diverifikasi, diberi ZIP patch-only, lalu PM konfirmasi penerapan sebelum paket berikutnya. Batas scope dibuat kecil; bila paket terlalu besar pecah A/B secara eksplisit dan jangan mengirim keduanya sekaligus tanpa konfirmasi. Karena deadline sangat dekat, komponen data/ML/dokumen dapat dikerjakan anggota secara paralel setelah kontrak disetujui, tetapi pengiriman integrasi tetap berurutan. Jangan mengklaim target waktu pasti tercapai. Jika scope tak mungkin, konsultasi ke dosen dan prioritaskan persyaratan wajib; jangan melewati freeze.

| Paket | Lingkup | Output/penerimaan sebelum lanjut |
|---|---|---|
| PG-002 (sekarang) | Dokumentasi dan keputusan | PM review A1–A13, selesaikan keputusan terbuka; tidak ada perubahan runtime |
| S1 — Kontrak backend & database | Finalisasi schema, role/DTO scope, kategori/subkategori, alokasi, fasilitas, anggaran pengeluaran, target annual contract, master+managed, akun, seeder baru, backup/dry-run | Backend dan DB baru siap diuji terisolasi, Go unit/integration dan seed consistency lulus atau batasan transparan; jangan cutover frontend lama terhadap schema baru. Jika perlu pecah S1A domain/repo/test dan S1B init/import/API setelah konfirmasi |
| S2 — Huria | Adaptasi 8 menu, kategori/subkategori, input keuangan, fasilitas, Anggaran tanpa target, KPI internal, compact filter/tabel/ekspor, drill-down | Login dua akun, alur input/revisi/closing valid, fasilitas per-Huria, tidak ada target leakage; Node/Vitest/build/browser dan test backend terkait |
| S3 — Pusat organisasi | Kelola Wilayah & Huria level-by-level, onboarding/generate akun, direktori master lengkap, layout 6 menu dengan fitur hanya bila implementasi siap | Tambah distrik/ressort/Huria baru → akun login, scope owner, tidak ada akun distrik/ressort, managed initial dua, direktori lengkap; endpoint negative tests |
| S4 — Data & analitik Pusat | Import/seed sesuai provenance, ETL/warehouse final, rekap central-only, Dashboard/tabel/filter/visualisasi hierarkis, KPI/narasi EDA | Rekonsiliasi 55% ordinary dan 0 facility, missing vs zero, export field whitelist, daftar kategori comparable, 10/5 visual dan 4 KPI, query warehouse aktual, notebook/DQ/ERD |
| S5 — Target tahunan + ML | Form Target Pusat, growth baseline, save/manual/audit, eksperimen model, API, grafik evaluasi dan rekomendasi | Des–Nov boundary, target tidak bocor ke Huria, baseline A/B, ≥3 algoritma+tuning/holdout, inferensi input baru, model card. Manual target berfungsi walau ML unavailable |
| S6 — Integrasi akhir | E2E, responsif, deployment publik, uji pengguna, dokumentasi dan pengumpulan, audit legacy dan GitHub | Full test dan QA, URL & akun demo, review deliverable, no secret, final tag dan freeze sebelum 13 Des 23.59 WIB |

S1–S3 boleh menggunakan lingkungan test DB terpisah; master/data fixture dapat disiapkan Novi paralel, EDA dan ML eksperimen paralel dengan data resmi setelah definisi disahkan, sehingga S4/S5 tidak harus menunggu semua UI. Jangan memberikan file stub/placeholder dengan klaim fitur selesai; bila menu belum diimplementasikan jangan mengaktifkan route kosong. S1 cutover hanya ketika paket frontend/backend yang kompatibel sudah diterapkan dan disetujui; dokumentasikan cara menjalankan/test parsial. Pembagian paket dapat disederhanakan oleh PM untuk tenggat, namun aturan kualitas dan konfirmasi tetap berlaku.

| Anggota | Fokus terbaru |
|---|---|
| Novi — Data Engineer | Schema, master vs managed, import dan data provenance, ETL/warehouse, annual cycle, DQ, ERD/dictionary, dataset sah untuk ML; koordinasi akun/scope dengan Krisna |
| Octavia — Data Analyst | EDA terbaru dua role, KPI komparatif tanpa target lokal, pertanyaan/narasi Pusat, grafik tahunan/advanced, perbandingan setara, validasi hasil filter/ekspor |
| Elisabeth — ML Engineer | Definisi forecast bagian Pusat, evaluasi sumber dan leakage, model bulanan→tahunan, 3 algoritma/tuning, baseline growth, artefak/card/API dan metrik |
| Krisna — Application/Deployment Engineer | Backend/API/otorisasi, UI dua role, kategori/fasilitas/anggaran, onboarding, integrasi DA/ML, testing/deployment; tidak expose data lokal ke Pusat |
| Michael — PM | Review keputusan, sumber/izin, target policy, koordinasi sprint/PR, acceptance, bukti akademik, freeze, laporan/jurnal/presentasi |

### A12. Keputusan terbuka untuk review PM sebelum implementasi

| ID | Hal yang masih perlu dikunci | Rekomendasi sementara |
|---|---|---|
| PG2-Q01 | Nama DB baru dan cutover | `hkbp_keuangan_final_dev` terpisah; backup dan tidak drop DB lama |
| PG2-Q02 | Rincian sesi ibadah pada screenshot | Opsional detail di bawah subkategori, bukan wajib level ketiga/kehadiran lama; total mingguan tetap |
| PG2-Q03 | Default kategori/subkategori per Huria dan mapping canonical | Seed dari warta yang sah; direct leaf vs parent subtotal, hindari duplikasi |
| PG2-Q04 | OFF fasilitas setelah ada histori | Tolak input baru, pertahankan transaksi/saldo/ekspor historis; never-active hidden |
| PG2-Q05 | Metadata fasilitas pada visual Pusat | Disabled dengan label noneligible jika diizinkan, tanpa nominal; alternatif hide. Semua 100% lokal tetap di luar analitik Pusat |
| PG2-Q06 | Target growth policy | B aktual × (1+g), negative growth, rounding/cap, zero/missing, target prior sebagai pembanding; Pusat menyetujui manual |
| PG2-Q07 | Arti kolom resmi Pusat dan definisi 'diterima' | Konfirmasi apakah Input/Terima memang bagian Pusat; jangan mengklaim pembayaran tanpa bukti |
| PG2-Q08 | Model final dan dataset training | Forecast panel bulanan→siklus 12 bulan, validasi horizon; data riil terpisah demo; alternatif bila tidak layak |
| PG2-Q09 | Kebijakan histori khusus/transitori/non-fasilitas 100% | Staging hold, pertahankan nilai asli, konfirmasi klasifikasi, jangan paksa aturan baru ke masa lalu |
| PG2-Q10 | Grain anggaran parent/child | Pilih satu grain sah atau subtotal anak, jangan double count; konfirmasi cadangan |
| PG2-Q11 | Default email/domain dan sandi awal/reset | Email slug unik, kredensial lokal, temporary secure password; tidak plaintext/tebak nama di produksi |
| PG2-Q12 | Cakupan analitik dashboard tahunan dan seed periode | Dua managed Huria untuk demo; chart kalender 2023–2026, target Des–Nov; official national history terpisah; coverage eksplisit |
| PG2-Q13 | Storytelling standalone, layout akhir dan uji responsif | Subhalaman/tab jika dibutuhkan rubrik; compact filter dan test browser |
| PG2-Q14 | Mekanisme ETL refresh dan deployment | Script reproducible, snapshot aman; opsi jadwal/tombol kemudian, deploy auth dan internal services |
| PG2-Q15 | Preservasi akses histori/reopen/account deactivate | Revision audit, role checks dan restore; tidak menghapus catatan lama |

Resolusi Q lama PG-001: Q01 desain menu/scope kini terjawab; Q02 alokasi 55% dilaporkan, pembayaran tidak diputuskan; Q03 fasilitas lokal di luar nilai Pusat, metadata pending; Q04 exception masih pending; Q05 histori OFF pending; Q06 mapping pending; Q07 target lokal dibatalkan, grain anggaran pending; Q08 DB baru arah konsep, nama/schema pending; Q09 definisi sumber pending; Q10 problem ML diarahkan ke target Pusat, metode final pending; Q11 storytelling pending; Q12 refresh/deploy pending. Ini bukan pertanyaan yang harus dijawab ulang dari awal; hanya rincian yang belum diberi keputusan.

### A13. Aturan implementasi, dokumentasi, QA, dan pengiriman — instruksi PM yang berlaku permanen

#### A. Aturan pengerjaan kode

1. Gunakan source code terbaru sebagai baseline pengerjaan; checksum/manifest actual. Analisis seluruh file terkait dan alur data sebelum implementasi.
2. Pertahankan fitur yang sudah berjalan kecuali penghapusan/perubahan yang secara eksplisit disetujui pada Bagian A (misalnya target lokal).
3. Tulis seluruh file lengkap dari awal hingga akhir, konsisten, siap dijalankan; tidak memberi snippet sebagai patch, placeholder, pseudocode atau file belum selesai.
4. Periksa imports, dependensi, API, database, relasi antarfile, business logic dan regresi. Utamakan stabilitas, keamanan, integritas, performa. Usahakan tidak ada error/warning/konflik; laporkan hasil nyata dan limitasi, tidak menjamin nol error tanpa bukti.

#### B. Aturan ZIP per sprint

Satu ZIP hanya file baru dan file yang benar-benar berubah, lengkap, path relatif asli, siap copy/replace. Tidak mengirim file unchanged, credential, secret, data pribadi, cache/dependency hasil generate. Daftar eksplisit ADD/UPDATE/DELETE (path dan alasan). Penghapusan file/direktori manual melalui panduan dan verifikasi baseline; jangan memasukkan dummy file kosong untuk menghapus. Tidak menghapus legacy sebelum dependency/runtime/test check dan pengganti terbukti. ZIP menyertakan `perbaikan.md` terbaru dan `pengembangan.md` bila diperbarui serta continuity docs yang terdampak.

#### C. Pembagian pengerjaan

Jika besar, bagi paket kecil berurutan agar file lengkap; selesaikan paket pertama, serahkan ZIP dan tunggu konfirmasi PM bahwa sudah diterapkan sebelum lanjut. Jangan mulai paket selanjutnya tanpa konfirmasi. Pengerjaan anggota paralel hanya mengikuti kontrak yang disepakati. Tidak mengorbankan kualitas demi semua fitur sekaligus. Checkpoint sekarang dokumentasi saja, tidak membuat ZIP patch implementasi.

#### D. Dokumentasi wajib

`perbaikan.md` berisi roadmap keseluruhan, checklist, tahap aktif, selesai, ADD/UPDATE/DELETE file, perubahan DB/aturan bisnis, keputusan teknis dan alasan, hasil tes aktual, kendala/pekerjaan belum selesai, langkah berikut. Pertahankan semua riwayat sebelumnya (append atau versioned decisions, tandai superseded). `pengembangan.md` tetap dokumen keputusan/blueprint utama, sinkronkan keduanya. Pada setiap sprint implementasi HKBP, perbarui juga `HKBP_MASTER_CONTEXT.md`, `PROGRESS_TRACKER.md`, `DECISION_LOG.md`, `CHANGELOG.md`, `ROADMAP.md`, `AUDIT_EVIDENCE.md` pada lokasi existing yang disepakati dan dokumen terkait. Tidak membuat folder versi aplikasi baru. Bila `perbaikan.md` sudah ada pada baseline berikutnya, gunakan isinya dan jangan menimpa histori; jika belum ada buat pada S1. Pada checkpoint ini hanya memperbarui `pengembangan.md` sesuai permintaan PM.

#### E. Output setiap pengerjaan implementasi

1. Satu ZIP berisi file baru/terdampak lengkap.
2. `perbaikan.md` terbaru di dalam ZIP, serta dokumen keputusan yang berubah.
3. Penjelasan perubahan dan fitur yang benar-benar diimplementasikan.
4. Tabel sebelum/sesudah di chat (file/fungsi, perilaku, alasan/manfaat).
5. Daftar path ADD/UPDATE/DELETE dan file/folder yang harus dihapus.
6. Bukti tes aktual (perintah, versi, exit code, jumlah/hasil) dan batasan.
7. Panduan Windows PowerShell/click: backup, dry-run, copy/replace, update DB, install/build/run, cara rollback dan stage GitHub.
8. Checklist pengujian dan acceptance.
9. Status pengembangan terbaru dengan bukti.
10. Tahap berikut yang belum dimulai sampai konfirmasi PM.

#### F. Checklist penerimaan teknis PG-002 (belum dicentang implementasi)

- [ ] PM menyetujui kontrak A3–A12, nama DB/seed dan scope paket pertama; baseline final diverifikasi.
- [ ] MongoDB baru terpisah, DB lama aman, seeder repeat-run idempotent, backup/rollback siap, konfigurasi lokal tanpa secret.
- [ ] Direktori lengkap dan managed subset benar; dua akun seed dapat login; account generate alur distrik→ressort→Huria bekerja dan tidak membuat role lain.
- [ ] Kategori induk/subkategori, default dan custom, parent/child, kategori langsung, inline add/edit, nonaktif/histori, negative tests owner; tidak ada double count.
- [ ] Fasilitas default OFF, toggle per Huria, alokasi 100/0, conditional input/tabel/ekspor, histori OFF aman.
- [ ] Ordinary 45/55, facility 100/0, rounding integer, zero, batch campuran, kas, anggaran, revisi, closing/reopen dan kalender/H+3 lulus.
- [ ] Huria menu Anggaran hanya pengeluaran; target lokal dan akses target Pusat dihapus dari UI dan API; tidak bocor via export/notifikasi.
- [ ] Dashboard Huria internal, lima kartu pembanding tanpa target pemasukan, narasi dan grafik benar; filter/tabel compact desktop/mobile, semua filter relevan tetap ada.
- [ ] Pusat 6 menu; Dashboard chart tahunan 2023–2026, narasi/EDA, cakupan data jelas, nilai hanya 55% eligible, tidak mengungkap lokal/fasilitas/pengeluaran/saldo.
- [ ] Pusat Data Tabel/Visualisasi checklist hierarki, kategori union/intersection valid, disabled tidak comparable, missing ≠ nol, drill-down/cross-filter/tooltips, export central-only.
- [ ] Target Pusat siklus Des–Nov, growth baseline dan manual override, audit, nol/parsial, target tidak menulis kas, target lama tidak dianggap target baru, ML fallback aman.
- [ ] Import real/derived/generated terpisah provenance, konflik hold, validasi nominal/warta, tidak double count, tidak menyamarkan demo sebagai data penelitian riil.
- [ ] ETL baru reproducible, integritas/FK/rekonsiliasi dan atomic snapshot; warehouse yang sama dipakai DA/ML, scope aman, freshness jelas.
- [ ] DALIS: EDA notebook terbaru, ≥5 temuan tertulis, DQ sebelum/sesudah, ERD/dictionary, 10 visual/5 advanced, 4 KPI pembanding, storytelling dan interaktivitas.
- [ ] DASI: problem/target/feature valid, 3 algoritma+tuning, temporal holdout tanpa leakage, metrik aktual/error analysis, artefak/card, API dan form input baru, actual vs predicted/residual.
- [ ] Full Go tests versi proyek + Mongo live integration, Node/Vitest/build, Python ETL/ML tests, browser E2E dua Huria/Pusat, authorization negative, no secret, audit dependency/performance; catat bukti dan limitasi.
- [ ] Deployment URL publik, demo safe, test 3–5 pengguna, laporan/jurnal/logbook/peer assessment, GitHub PR/issue/contribution, tag dan freeze sebelum tenggat.
- [ ] PM menerima setiap paket dan konfirmasi sebelum paket berikutnya.

GitHub exclusions: `.env`, `.env.keuangan`, secret/token/URI/password lokal, `data/local/hierarchy.json` dan warta/Excel privat jika tidak diizinkan, database/ekspor privat, `.venv/`, `node_modules/`, `dist/`, `__pycache__/`, backup/ZIP. Gunakan config contoh non-rahasia dan sampel legal; jangan ignore seluruh `data/`, `models/`, `paper/`. File yang sudah tracked perlu pemeriksaan tersendiri; jangan menghapus histori Git atau force push sembarangan. Pastikan artefak model final yang aman dan reproduksi dapat diserahkan. Jangan commit data asli dengan identitas jemaat. File kandidat legacy dari PG-001 tetap kandidat, bukan daftar DELETE final.

### A14. Bukti checkpoint dan log perubahan

| Item | Hasil PG-002 |
|---|---|
| Baseline | SHA-256 cocok dengan PG-001; CRC ZIP luar dan 3 ZIP aplikasi lulus; daftar file domain/backend handler/halaman/layout dan dictionary dibaca kembali |
| Gambar bimbingan dan UI | Kedua lampiran dibuka, kebutuhan sesi opsional dan ruang kosong Data Tabel tercatat |
| Dokumentasi | PG-002 dibuat di depan arsip PG-001 lengkap; register keputusan, scope, alokasi, target, database, data provenance, sprint, aturan patch dan acceptance diperbarui |
| Source/DB/model/data/GitHub | Tidak ada perubahan; belum ada implementasi, migrasi, generate akun, training, pengujian runtime atau deployment baru |
| Bukti tes sebelumnya | Audit HKBP1: 14 Go domain terisolasi, 14 Node, 2 ETL fixture lulus; warehouse legacy integrity/FK lulus. Full Go versi lingkungan, Vitest/build frontend, Mongo live, browser/deploy belum diuji ulang pada checkpoint audit. Tidak mengklaim bukti baru |
| Status | Menunggu review PM dan keputusan teknis terbuka, lalu S1 setelah instruksi mulai |

---

## B. ARSIP PG-001 (SALINAN UTUH; BAGIAN A BERLAKU JIKA BERKONFLIK)

Berikut dokumen asli PG-001 dipertahankan byte-for-byte untuk histori, termasuk keputusan/tugas yang kemudian digantikan. Jangan membaca status TUNDA/target lokal/ruang lingkup Pusat dari arsip sebagai keputusan aktif. Cek crosswalk A2 dan A12.

# PENGEMBANGAN SISTEM KEUANGAN HKBP — KELOMPOK 11

**Dokumen keputusan, spesifikasi pengembangan, roadmap, dan checklist pemenuhan DASI–DALIS**  
**Checkpoint:** PG-001 — 10 Desember 2026, setelah bimbingan dan sebelum pembahasan lengkap Pusat HKBP  
**Penanggung jawab:** Michael — Project Manager  
**Status:** Rancangan; belum diterapkan ke source code, database, atau GitHub.

> Dokumen ini menjadi acuan pembahasan berikutnya. Keputusan bisnis yang telah disetujui tidak boleh diganti diam-diam. Usulan teknis, hal yang belum disepakati, dan bukti pengujian dicatat secara terpisah. Jika terdapat konflik dengan keputusan lama, gunakan keputusan terbaru yang disetujui PM. Jangan menganggap checklist selesai hanya karena rancangannya sudah ditulis.

## 1. Acuan resmi, ruang lingkup, dan batas waktu

- Baseline aktif: `HKBP1.zip`, bukan HKBP3.zip, HKBP2.zip, atau paket patch V2 sebelumnya. SHA-256: `5091f1f856a263f5b809186468103d97af5db20acd03c622d1f9c631684a257c`. Pemeriksaan ulang 10 Desember: 70 entri ZIP luar; CRC ZIP luar dan tiga ZIP aplikasi lulus. Backend 74 file, frontend 131 file, analytics 102 file (termasuk file pendukung).
- Panduan dosen: `Deskripsi_Proyek_DA_DS (1)(1).pdf` (terutama hlm. 2–5, 6–10), `Tracking_Progress_Proyek_DA_DS(1).pdf` (terutama hlm. 1–4, 6–10). Deskripsi menggunakan 13 minggu; Tracking menyesuaikan menjadi 15 minggu dan code freeze minggu 14. Instruksi dosen yang lebih baru dari PM: **pengumpulan seluruh komponen GitHub paling lambat Minggu, 13 Desember 2026 pukul 23.59 WIB; perubahan setelah tenggat tidak diperbolehkan untuk presentasi.** Konfirmasi kepada dosen jika ada konflik jadwal, jangan mengandalkan kelonggaran lama.
- Data Balige: `HKBP_Balige_Keuangan_2023_2025(1).xlsx` (versi ringkas 3 sheet), arsip Excel lengkap, warta dalam `War2023-2025.zip`, dan contoh `10.doc` (Warta 10 Desember 2023, laporan ibadah 3 Desember; hlm. 7–10).
- Data Pusat: `Laporan Pelean Per Distrik - 20261130050402 - Januari 2023 s.d November 2026.xlsx`.
- Sumber keputusan: diskusi PM mengenai hasil bimbingan, termasuk rancangan tulisan tangan kategori/subkategori, persetujuan Studio Visualisasi, dan arahan terbaru Fasilitas Gereja.
- Fokus dokumen sekarang: menuntaskan keputusan Huria, fondasi data, dan capaian akademik. Desain lengkap Pusat, schema final, migrasi, dan pilihan tugas ML masih menunggu pembahasan berikutnya. Jangan melakukan refactor besar sebelum kontrak lintas role disepakati.

### 1.1. Cara membaca status

| Status | Arti |
|---|---|
| DISEPAKATI | Keputusan bisnis/fitur telah disetujui PM; belum berarti kode baru selesai. |
| ADA | Fitur/kode ditemukan pada audit baseline, bukan otomatis lulus seluruh uji runtime. |
| RENCANA | Pekerjaan yang perlu dikerjakan dan diuji. |
| USULAN | Rancangan teknis yang belum dikunci; perlu persetujuan bila mengubah perilaku. |
| TUNDA | Menunggu keputusan lain; jangan diimplementasikan lebih dahulu. |
| VERIFIKASI | Memerlukan bukti kode, data, tes, atau konfirmasi. |

## 2. Keputusan terbaru yang dikunci

| ID | Keputusan | Status |
|---|---|---|
| K-01 | Pertahankan struktur folder HKBP1. ZIP komponen yang dikirim terpisah adalah bagian dari proyek yang sama. | DISEPAKATI |
| K-02 | Role aplikasi tetap Huria dan Pusat HKBP; pembahasan fitur Pusat dilakukan setelah konsolidasi ini. | DISEPAKATI |
| K-03 | Kelola Kategori memakai kategori induk dan subkategori opsional. Ada tombol tambah kategori dan tambah subkategori pada induk masing-masing, serta daftar yang dapat dibuka/tutup. | DISEPAKATI |
| K-04 | Kategori boleh tidak mempunyai subkategori dan tetap dapat menerima pencatatan langsung. Struktur baru digunakan konsisten di seluruh halaman Huria. | DISEPAKATI |
| K-05 | Dua jenis penerimaan operasional: penerimaan biasa memakai alokasi 45% Huria dan 55% Pusat; penerimaan Fasilitas Gereja memakai alokasi tetap 100% Huria dan 0% Pusat. | DISEPAKATI |
| K-06 | Fasilitas Gereja adalah fitur/sidebar tersendiri, bukan kategori yang dikelola melalui Kelola Kategori umum. Default nonaktif untuk setiap Huria; Huria mengaktifkan secara mandiri bila memiliki fasilitas. | DISEPAKATI |
| K-07 | Default kategori Fasilitas Gereja; pengelolaan subkategori fasilitas, misalnya sewa gedung, bangku, dan properti gereja, berada di modul tersebut. | DISEPAKATI |
| K-08 | Saat fasilitas aktif, Kelola Keuangan dapat mencatat penerimaannya; Data Tabel dan ekspor CSV/Excel menampilkan data/kolom yang relevan. Jika belum aktif dan tidak ada riwayat, fasilitas tidak muncul pada fitur keuangan tersebut. | DISEPAKATI |
| K-09 | Tidak ada dropdown pemilihan alokasi bebas atau input persentase pembagian saat membuat kategori. Backend menetapkan alokasi berdasarkan jenis penerimaan. | DISEPAKATI |
| K-10 | Data demonstrasi Balige dan Simaremare Jae dapat menggunakan nominal yang tersedia dan data pelengkap; berdasarkan penjelasan PM, dosen mengizinkan data pelengkap untuk gereja yang datanya belum tersedia dan pengeluaran. | DISEPAKATI untuk demo; jaga provenance |
| K-11 | Studio Visualisasi dinyatakan cocok oleh dosen pada bimbingan menurut PM. Pertahankan; penambahan grafik masuk pilihan `Tipe grafik` yang ada, bukan panel filter baru. | DISEPAKATI |
| K-12 | Lengkapi KPI Dashboard yang sudah ada dengan pembanding; sesuaikan penamaan dan rumus karena tidak semua penerimaan dibagi 45/55. | DISEPAKATI; formula rinci di §8 |
| K-13 | Sempurnakan database, ETL dan warehouse baru, bukan kembali ke skema sesi ibadah, kehadiran, dan setoran lama. Empat fakta dan empat dimensi yang tersedia menjadi fondasi. | DISEPAKATI |
| K-14 | HKBP Pusat dan Balige telah memberi izin penggunaan data menurut PM. Simpan bukti tertulis dan pastikan cakupan publikasi/anonimisasi. Laporan akhir dan jurnal sedang dikerjakan tim. | DIKONFIRMASI PM; bukti akhir perlu dicek |
| K-15 | Target ML final ditentukan setelah rancangan Pusat jelas; jangan memaksakan model lama atau banyak model dengan masalah bisnis berbeda. | TUNDA |

**Perubahan keputusan lama:** usulan pilihan alokasi bebas 45/55, 100% lokal, transitori pada setiap kategori **tidak diterapkan** pada form umum. Hanya dua jalur operasional yang kini disepakati. Usulan menghidupkan menu Prediksi Pelean lama belum disetujui. Rancangan tujuh menu Huria tetap dipertahankan, dengan penambahan satu modul Fasilitas Gereja. Tidak ada persetujuan menghapus catatan historis atau menganggap dana titipan sebagai kas bebas.

## 3. Baseline dan struktur folder wajib dipertahankan

```text
HKBP/
├── app/
│   ├── analytics/
│   ├── backend/
│   └── frontend/
├── data/
│   ├── local/
│   ├── processed/
│   ├── sample/
│   └── synthetic/
├── docs/
│   └── proposal/
├── etl/
├── models/
├── notebooks/
├── paper/
├── reports/
│   └── weekly/
├── scripts/
├── warehouse/
├── .gitignore
├── README.md
└── pengembangan.md            # Dokumen roadmap ini (usulan lokasi root)
```

Backend Go/Gin dan MongoDB tetap menjadi sistem operasional; React/Vite tetap frontend; Python/FastAPI dan SQLite menjadi layanan analitik dan ML. Tidak membuat folder `v2`, workspace alternatif, proyek baru, atau mengubah framework tanpa alasan dan persetujuan. Jika menerima `backend.zip`, `frontend.zip`, atau `analytics.zip`, pastikan wrapper ZIP terlebih dahulu, lalu petakan ke `app/backend/`, `app/frontend/`, atau `app/analytics/`. Jangan menimpa bagian proyek lain.

Database saat baseline: `hkbp_keuangan_huria_dev`, 18 collection. Schema dan nama DB final belum ditentukan untuk perubahan berikutnya. Backup sumber dan database sebelum perubahan, lalu pilih migrasi atau seed DB baru setelah PM menyetujui desain. Jangan melakukan reset terhadap database lama secara otomatis.

### 3.1. Kondisi teknis baseline yang relevan

| Komponen | Kondisi audit HKBP1 |
|---|---|
| Huria | Tujuh halaman aktif: Dashboard, Data Tabel, Studio Visualisasi, Kelola Kategori, Kelola Keuangan, Anggaran & Target, Wilayah & Huria. |
| Backend | `app/backend/cmd/main.go` memakai router keuangan aktif; domain keuangan, revisi laporan dan alokasi standar tersedia. |
| Kategori | Kategori lokal masih datar, dengan kelompok standar. Belum ada relasi kategori induk/subkategori yang diperlukan. |
| Pusat | `PusatTransisiLayout.jsx` aktif; rekap transisi menggunakan sebagian preview struktur lama. Bukan rancangan Pusat final. |
| EDA | `dashboardEda.js` serta komponen insight, histogram dan horizontal bar sudah aktif di Dashboard. |
| Visualisasi | 10 tipe; Heatmap, Treemap dan Box Plot jelas termasuk daftar advanced panduan. Studio telah disetujui saat bimbingan menurut PM. |
| Warehouse | `warehouse/schema_keuangan.sql`, ETL keuangan dan tes tersedia; file hasil `warehouse_keuangan.db` belum ada di ZIP. Warehouse lama masih ada. |
| ML | Model Pelean per sesi, artefak dan FastAPI lama tersedia; belum terhubung ke router aktif. Estimasi target sekarang berbasis rata-rata, bukan ML terlatih. |
| Dokumen | Data dictionary keuangan tersedia; EDA, DQ, model card dan README lama perlu diselaraskan. Laporan akhir/jurnal dilaporkan sedang dikerjakan. |

Bukti audit sebelumnya: 14 tes domain Go terisolasi, 14 tes Node dan 2 tes ETL fixture lulus; integritas SQLite lama dan FK lulus. Full backend test terhalang perbedaan Go, Vitest tambahan/build frontend baru, MongoDB live, browser, dan deployment belum diverifikasi ulang. Pemeriksaan ZIP dalam pembuatan dokumen ini tidak sama dengan menjalankan aplikasi.

## 4. Paket fitur 1 — Kategori dan subkategori Huria

### 4.1. Tujuan dan UI yang disepakati

Kategori induk mewakili jenis keuangan yang bermakna; subkategori menjelaskan rinciannya. Huria bebas menambah kategori/subkategori sesuai kebutuhan tanpa kehilangan kemampuan perbandingan lintas gereja. Tampilkan daftar pemasukan/pengeluaran dalam accordion atau dropdown per kategori. Tombol `Tambah Kategori` berada pada halaman utama; `Tambah Subkategori` berada di dalam kartu kategori yang dipilih. Edit dan nonaktifkan data yang sudah digunakan dengan menjaga histori. Nama, parent, status aktif, serta kelompok standar dapat terlihat sesuai kebutuhan. Jangan tampilkan pilihan persentase alokasi pada form tersebut.

Contoh default dari warta dan catatan bimbingan (daftar final diverifikasi sebelum seed):

```text
PEMASUKAN BIASA (45% Huria / 55% Pusat)
├── Pelean Ibadah Umum
│   ├── Pelean 1A
│   ├── Pelean 1B
│   └── Pelean II
├── Ibadah Sekolah Minggu
│   ├── Pelean Gereja
│   └── Pelean Pos ... (sesuai kebutuhan Huria)
├── Pelean Tahunan (dapat langsung diisi; subkategori opsional)
├── Pelean Bulanan (dapat langsung diisi)
├── Perpuluhan
├── Pelean Kasual
│   ├── Persembahan Natal / kegiatan
│   └── Subkategori kegiatan lain
└── Hamuliateon (aturan historis khusus perlu review sebelum impor)

PENGELUARAN (contoh, bukan daftar final)
├── Biaya Operasional
│   ├── Listrik
│   ├── Air
│   └── Internet
├── Kegiatan Huria
│   └── Subkategori kegiatan
└── Pemeliharaan
```

Nama pemberi persembahan pada Pelean Tahunan adalah rincian transaksi/dokumen, bukan master subkategori. Gunakan total kategori untuk analitik; anonimisasi identitas pribadi.

### 4.2. Aturan teknis yang diusulkan

- ID kategori dan subkategori stabil; jangan memakai nama tampilan sebagai primary key. Simpan referensi induk, pemilik Huria, jenis pemasukan/pengeluaran, masa aktif dan kelompok analitik standar. Kelompok standar lintas Huria **berbeda** dari kategori induk lokal; jangan menggabungkan keduanya tanpa mapping.
- Kategori tanpa anak dapat menjadi item pencatatan. Kategori dengan anak menampilkan subtotal otomatis; jangan menyimpan subtotal tersebut sebagai penerimaan tambahan. Jika kategori memiliki riwayat pencatatan langsung lalu mendapat anak, histori langsung tetap valid. Usulan untuk pencatatan baru: gunakan item anak saat anak aktif, kecuali ada aturan eksplisit mengenai item langsung yang belum terklasifikasi. Putuskan sebelum implementasi.
- Nama unik dalam cakupan pemilik, jenis dan induk yang relevan; subkategori tidak boleh berpindah ke induk berbeda secara diam-diam, tidak ada siklus, tidak boleh mengakses kategori Huria lain. Maksimal dua tingkat untuk fase ini (usulan pembatasan). Pengubahan nama/pemetaan tidak menulis ulang snapshot laporan lama.
- Nonaktif bukan hapus fisik; status efektif menurut periode. Kategori nonaktif tidak ditampilkan untuk laporan baru, tetapi histori tetap terbaca. Aktivasi ulang masih perlu keputusan detail.
- Kontrak target/anggaran: gunakan grain kategori langsung atau subkategori yang jelas; induk dapat menjumlahkan rencana anak. Jangan menghitung target induk dan target anak sebagai dua rencana untuk uang yang sama. Mekanisme pilih tingkat rencana dan migrasi rencana lama dikunci saat schema final.

### 4.3. Contoh nyata dari warta Balige

Warta 10 Desember 2023, hlm. 7–8: laporan Ibadah Umum 3 Desember 2023 memuat tiga jenis Pelean. Hasil agregasi sesi per jenis:

| Kategori/subkategori | Bruto (Rp) | Huria (Rp) | Pusat (Rp) |
|---|---:|---:|---:|
| Pelean Ibadah Umum (subtotal) | 28.184.000 | 12.682.800 | 15.501.200 |
| Pelean 1A | 8.456.000 | 3.805.200 | 4.650.800 |
| Pelean 1B | 8.456.000 | 3.805.200 | 4.650.800 |
| Pelean II | 11.272.000 | 5.072.400 | 6.199.600 |
| Ibadah Sekolah Minggu (subtotal) | 2.579.000 | 1.160.550 | 1.418.450 |
| Pelean Gereja | 1.739.000 | 782.550 | 956.450 |
| Seluruh pos (agregat ilustrasi) | 840.000 | 378.000 | 462.000 |
| Pelean Tahunan 2023 (langsung) | 4.050.000 | 1.822.500 | 2.227.500 |

Subtotal hanya untuk tampilan/rekonsiliasi. Penjumlahan transaksi menghitung daun/item langsung satu kali. Excel ringkas sebelumnya sebagian sudah mengagregasikan pos; untuk detail pos yang diperlukan, ekstrak kembali dari warta, bukan menebak pembagiannya.

### 4.4. Dampak terhadap fitur lain

| Halaman | Perubahan wajib |
|---|---|
| Kelola Kategori | CRUD, dropdown induk, daftar anak, tambah subkategori, validasi dan status aktif. Fasilitas Gereja tidak dikelola di sini. |
| Kelola Keuangan | Checklist induk/anak, nominal daun atau kategori langsung, subtotal, preview backend, input inline yang mengikuti parent. |
| Dashboard | Agregasi induk/anak konsisten, tren, insight, rumus alokasi baru. |
| Data Tabel | Tampilan hierarki, rekap mingguan/bulanan/tahunan, pencarian dan filter; subtotal tidak digandakan. |
| Studio Visualisasi | Parameter kategori yang sudah ada mendukung induk dan anak, termasuk drill-down. |
| Anggaran & Target | Rencana sesuai tingkat kategori yang dipilih; persentase berdasarkan penerimaan lokal aktual. |
| Wilayah & Huria | Tetap; pastikan pemilik kategori dan fitur opsional sesuai identitas Huria. |
| Pusat | Pemetaan kelompok standar lintas Huria; kontrak rekap mengikuti desain Pusat yang belum dibahas lengkap. |

## 5. Paket fitur 2 — Fasilitas Gereja (modul opsional)

### 5.1. Keputusan dan batas ruang lingkup

Tambahkan menu **Fasilitas Gereja** pada sidebar Huria. Default belum aktif untuk setiap Huria, tetapi menu aktivasi tetap dapat diakses. Gereja yang tidak mempunyai fasilitas tidak perlu mengaktifkannya. Gereja yang mempunyai fasilitas dapat mengaktifkannya sendiri. Modul ini mengelola kategori khusus `Fasilitas Gereja` dengan subkategori, contoh Sewa Gedung, Sewa Bangku, Sewa Properti Gereja, dan tambahan sesuai kebutuhan. Nama default rinci dipastikan pada desain final. Kategori ini tidak muncul sebagai master yang dapat diedit di Kelola Kategori biasa.

Fasilitas Gereja **bukan** sistem reservasi gedung, kalender peminjaman, pembayaran daring, tarif per jam, inventaris, atau booking. Hal-hal tersebut belum diminta. Fokusnya mengatur sumber pendapatan fasilitas yang masuk 100% ke kas Huria.

### 5.2. Alur pengguna

```text
Huria login
  -> Sidebar Fasilitas Gereja
  -> Jika nonaktif: informasi singkat + Aktifkan Fitur
  -> Setelah aktif: daftar subkategori fasilitas dan Tambah Subkategori
  -> Kelola Keuangan: item fasilitas tersedia pada pemasukan
  -> Simpan laporan mingguan dengan nominal fasilitas
  -> Backend menghitung 100% lokal; alokasi Pusat untuk fasilitas = 0
  -> Dashboard, target (bila ditetapkan), Data Tabel, grafik dan ekspor mengikuti hasil yang sama
```

Aktivasi harus idempotent: klik ulang tidak membuat kategori induk atau subkategori default ganda. Aktivasi Huria Balige tidak mengaktifkan fitur Huria Simaremare Jae, dan sebaliknya. Penolakan akses/API saat nonaktif harus diterapkan di backend, bukan hanya menyembunyikan frontend.

### 5.3. State fitur dan perilaku tampilan

| Kondisi | Kelola Kategori | Kelola Keuangan | Data Tabel / CSV / Excel | Perhitungan |
|---|---|---|---|---|
| Belum aktif, tidak ada histori | Tidak menampilkan fasilitas | Tidak ada pilihan fasilitas | Tidak menambah kolom/section fasilitas | Tidak ada penerimaan fasilitas |
| Aktif | Tetap dikelola di menu khusus | Item fasilitas muncul | Muncul sesuai jenis laporan/filter/kolom ekspor | Nominal fasilitas 100% Huria |
| Pernah aktif lalu dinonaktifkan | Tetap terpisah | Tidak dapat menambah penerimaan fasilitas baru | USULAN: histori pada periode terkait tetap bisa dibaca/diambil, walaupun input baru nonaktif | Saldo dan histori sebelumnya tetap utuh |

**Keputusan yang perlu dikonfirmasi:** apakah penonaktifan dibolehkan setelah ada transaksi? Saya menyarankan membolehkan nonaktif untuk transaksi baru, bukan menghapus histori. Untuk memenuhi permintaan kolom hilang saat nonaktif, fitur yang tidak pernah aktif tidak mempunyai kolom/section; ketika ada histori, laporan historis harus tetap dapat menampilkan penerimaan tersebut agar total tidak kehilangan uang. Alternatif: larang nonaktif jika masih ada histori yang harus ditampilkan sampai mekanisme arsip disetujui. Jangan implementasikan penghilangan transaksi lama secara destruktif.

### 5.4. Rancangan penyimpanan dan API (usulan, bukan nama schema final)

| Kebutuhan | Kontrak konseptual |
|---|---|
| Pengaturan per Huria | Status aktif, waktu aktivasi/nonaktif, identitas pelaku, versi perubahan |
| Kategori fasilitas | ID khusus milik Huria, tidak dapat diubah menjadi kategori normal |
| Subkategori fasilitas | ID, parent, nama, status, histori |
| Alokasi | Tipe sistem `STANDARD` atau `FACILITY_LOCAL` (nama enum usulan); ditentukan backend, bukan client |
| Laporan | Snapshot nama kategori/anak, jenis alokasi, nominal bruto, lokal, Pusat, revisi dan provenance |
| API | Baca pengaturan, aktifkan, kelola subkategori; endpoint mutasi harus terotorisasi sesuai Huria |

Jika nanti kategori fasilitas menggunakan collection yang sama dengan master kategori, bedakan jenis sistem serta batas akses/endpoint. Jika menggunakan collection khusus, gunakan kontrak pelaporan yang tetap konsisten. Pilihan fisik collection diputuskan bersama desain Pusat. Tidak perlu membuat koleksi baru hanya demi penamaan.

## 6. Aturan keuangan, kas dan kalender

### 6.1. Dua alokasi operasional yang disepakati

| Jenis | Bruto (contoh) | Huria | Pusat |
|---|---:|---:|---:|
| Pemasukan biasa | Rp1.000.000 | Rp450.000 | Rp550.000 |
| Fasilitas Gereja | Rp500.000 | Rp500.000 | Rp0 |
| Total | Rp1.500.000 | Rp950.000 | Rp550.000 |

Rumus: `total_bruto = pemasukan_biasa + pemasukan_fasilitas`; `alokasi_pusat = 55% * pemasukan_biasa`; `pemasukan_huria = 45% * pemasukan_biasa + pemasukan_fasilitas`. Pada nominal integer rupiah, pertahankan metode pembulatan deterministik backend yang sudah berlaku untuk bagian biasa dan pastikan `bruto = lokal + pusat`. Fasilitas tidak ikut basis pembagian atau pembulatan 55%.

`Alokasi Pusat` adalah nominal pembagian pencatatan, **bukan bukti pembayaran atau setoran aktual**. Pembayaran menjadi pembahasan Pusat selanjutnya.

### 6.2. Pengecualian historis yang harus dijaga

Warta asli memiliki penerimaan 100% lokal di luar sewa, dana transitori, dan pembagian campuran. Contoh pada `10.doc` hlm. 9–10: Pelean Tahunan 2022 Rp1.050.000 masuk lokal 100%, Gedung Serbaguna Rp1.530.000 masuk lokal 100%, dan Hamauliateon memiliki beberapa peruntukan. Total laporan Rp77.373.500 mencakup Rp29.959.400 Huria, Rp28.452.600 Pusat, dan Rp18.961.500 dana transitori.

Keputusan dua jalur berlaku untuk model operasional baru. **Tidak berarti seluruh penerimaan historis non-45/55 boleh dipindahkan ke Fasilitas Gereja.** Jangan mengubah nominal asli, memaksa transitori menjadi kas bebas, atau menganggap semua penerimaan 100% lokal adalah sewa. Baris yang tidak sesuai dua jenis masuk staging/arsip historis dengan status perlu review, sampai PM dan pihak HKBP menentukan cakupannya. Jika PM memilih hanya bagian data yang kompatibel untuk demo, dokumentasikan seleksinya. Kebijakan dana transitori/mixed dan saldo khusus masih TUNDA.

### 6.3. Aturan kas, anggaran, target yang dipertahankan

- `kas_aktual = saldo_awal + total_penerimaan_lokal - pengeluaran_aktual`; penerimaan lokal mencakup bagian 45% biasa dan 100% fasilitas. Pusat tidak menambah kas lokal. Anggaran dan target tidak menambah saldo.
- `cadangan_sisa = total sisa anggaran aktif yang dicadangkan` (per rencana, tidak negatif). `kas_tersedia = kas_aktual - cadangan_sisa`. Saat pengeluaran terjadi, kurangi kas aktual sekali; kurangi cadangan terkait sesuai realisasi. Pengeluaran melebihi anggaran dapat diberi peringatan dan diizinkan jika kas tersedia cukup; jangan izinkan kas bebas negatif sesuai aturan sebelumnya.
- Target bulanan menggunakan penerimaan lokal yang benar, bukan bruto. Target fasilitas dapat diatur jika fitur aktif; apakah target fasilitas wajib/opsional dan apakah rekap target global mencakup fasilitas perlu dikonfirmasi dalam desain Anggaran & Target. Tidak boleh membuat target hanya dari realisasi masa depan.
- Penutupan bulan setelah kelengkapan laporan sesuai aturan; lepaskan sisa cadangan saat penutupan, bawa kas aktual ke bulan berikutnya, bukan membawa anggaran otomatis. Buka kembali dengan audit, hitung ulang efek revisi.
- Minggu Senin–Minggu; tanggal Minggu menjadi atribusi bulan untuk sistem operasional. Tenggat pencatatan H+3 (Rabu); laporan terlambat tetap dapat dicatat dengan histori. Ini tenggat **pelaporan**, bukan tenggat pembayaran Pusat. Identitas laporan unik per Huria, minggu dan jenis. Simpan timestamp pencatatan pertama, revisi aktif, pembatalan, dan alasan.
- Checkbox tidak dipilih dapat menjadi nol setelah laporan valid disimpan; bedakan laporan belum tersedia, laporan nol yang dikonfirmasi, dan kategori tidak aktif. Jangan mengisi data hilang secara otomatis.

### 6.4. Contoh perhitungan lintas fitur (fixture usulan)

Saldo awal Rp2.000.000, pemasukan biasa Rp1.000.000, fasilitas Rp500.000, anggaran pengeluaran Rp800.000, pengeluaran aktual terhadap anggaran Rp300.000. Hasil: bruto Rp1.500.000; lokal Rp950.000; Pusat Rp550.000; kas aktual Rp2.650.000; sisa cadangan Rp500.000; kas tersedia Rp2.150.000. Hasil ini harus cocok pada API, Dashboard, Data Tabel, ekspor dan warehouse. Fixture bukan transaksi aktual gereja.

## 7. Data, impor, dan kebijakan integritas akademik

### 7.1. Sumber yang tersedia

| Dataset | Isi dan jumlah | Status |
|---|---|---|
| Excel Balige ringkas | 1.955 baris, 19 kolom, 2023: 777; 2024: 634; 2025: 544. 130 minggu kandidat (53/42/35). Seluruh baris bertipe pemasukan. | Tersedia, staging; belum impor final |
| Arsip Excel Balige lengkap | 149 warta Word utama; 135 laporan mingguan sumber, 29 tabel bulanan/28 periode berbeda. 791 baris rincian pengeluaran bulanan (297/242/252). | Tersedia untuk rekonstruksi; perlu validasi |
| Excel resmi Pusat | 3.869 baris unit, 34 label distrik, 858 kombinasi distrik-ressort, 47 bulan Januari 2023–November 2026; 181.843 kandidat Huria-bulan. | Data riil; definisi nominal dan identitas perlu konfirmasi |
| HKBP Simaremare Jae, Laguboti | Data keuangan rinci belum diperoleh; PM mengonfirmasi pengisian pelengkap untuk demonstrasi perbandingan dua Huria. | Belum ada data rinci aktual |

ID `H-1657` Balige dan `H-520` Simaremare Jae mengikuti mapping proyek yang perlu diverifikasi pada schema master final; bukan klaim ID resmi HKBP. Tahun 2025 Balige pada Excel ringkas hanya sampai kandidat ibadah 31 Agustus. Jangan menyatakan seluruh tahun lengkap. Konflik sumber (14 Januari 2024, 4 Mei 2025) dan periode multipel perlu ditinjau; sumber typo tanggal Januari 2025 juga perlu verifikasi. Jangan memasukkan semua versi sebagai transaksi berbeda.

Jumlah 1.955 baris dengan 19 atribut melampaui minimum 500 baris primer dan 10 kolom secara jumlah; warta dari mitra merupakan sumber primer institusional untuk konteks proyek. Kelengkapan, validitas record, atribut yang bermakna, dan kecocokan target ML harus dibuktikan. Ini tidak berarti 1.955 observasi independen untuk ML, atau seluruh data sudah bersih. Data resmi Pusat juga tersedia untuk analisis sesuai definisi `Total Input`, `Total Terima`, `Target`; selisih keduanya bukan otomatis tunggakan.

### 7.2. Data pelengkap untuk demonstrasi

Keputusan PM: penggunaan data pengeluaran dan data Simaremare Jae yang dibuat untuk kelengkapan sistem diizinkan menurut arahan dosen; boleh memakai nominal dari warta/laporan bulanan sebagai dasar penyusunan data agar struktur sama dengan transaksi normal. UI bendahara tidak perlu menampilkan label 'dummy' atau 'simulasi' pada setiap baris, tombol, kategori, atau komponen; gunakan penamaan keuangan biasa, tidak menambah gangguan UI.

**Batas yang wajib dijaga:** izin membuat data pelengkap untuk demonstrasi bukan izin menyatakan tanggal, nominal, atau transaksi rekaan sebagai catatan asli HKBP. Pertahankan metadata asal data internal dan pemisahan lingkungan/dataset demonstrasi dari operasional sungguhan; jelaskan komposisi data dalam README/panduan demo, EDA, model card, laporan akhir dan jurnal. Jangan mengeluarkan laporan demo sebagai laporan resmi gereja. Jangan menghapus provenance, melabel ulang record rekaan sebagai aktual, atau memakai data rekaan untuk mengklaim performa model pada data nyata. Apabila demo dibuka publik, gunakan akun demo/penjelasan konteks yang jelas tanpa mengotori setiap komponen keuangan. Data pribadi, kredensial dan identitas pemberi persembahan tidak ikut publikasi.

Usulan penanda internal: `OBSERVED`, `DERIVED`, `GENERATED_DEMO` (nama final belum ditentukan), beserta referensi dokumen, periode sumber, metode transformasi dan versi generator. Penanda ini dapat berada pada metadata/audit, tidak harus tampil per record di UI. Distribusi pengeluaran bulanan ke minggu adalah hasil penyesuaian, bukan tanggal transaksi asli; pertahankan total bulanan yang sudah divalidasi bila digunakan untuk distribusi. Jangan mengisi nilai yang tidak diketahui dengan klaim aktual. Pisahkan EDA dan pengujian model data asli dari eksperimen demo.

### 7.3. Rencana importer dan generator

- [ ] Tetapkan mapping kategori/subkategori, kelompok standar, jenis alokasi, pemilik dan tanggal periode; gunakan master yang valid, bukan nama bebas.
- [ ] Rekonsiliasi semua nominal asli yang akan dipakai, identifikasi duplikasi, subtotal, konflik dan record yang tidak kompatibel.
- [ ] Buat import idempotent dengan ID sumber, validasi, dry-run, laporan diterima/ditolak/ditahan. Jangan menimpa laporan aktif tanpa prosedur revisi dan backup.
- [ ] Pisahkan histori bulanan resmi Pusat dan laporan mingguan lokal agar tidak dijumlahkan ganda; jangan membagi nominal bulanan Pusat menjadi transaksi mingguan yang diklaim asli.
- [ ] Buat seed data pelengkap yang reproducible (seed tetap, periode, aturan, jumlah, provenance) dengan struktur yang sama seperti pencatatan biasa. Jangan mengasumsikan Simaremare Jae memiliki fasilitas; status awal default nonaktif. Skenario pengujian boleh mengaktifkannya secara terkontrol.
- [ ] Simpan dataset valid untuk EDA/ML, izin pemakaian dan bukti sumber yang telah dianonimkan sesuai batas izin.

## 8. DALIS — penyempurnaan Dashboard dan visualisasi

### 8.1. KPI komparatif (minimal empat; gunakan lima kartu yang tersedia)

| Kartu saat ini | Rancangan kartu terbaru | Pembanding |
|---|---|---|
| Uang Kas | Saldo kas aktual (pisahkan dari kas tersedia) | Saldo pada akhir periode lalu yang setara |
| Total Pemasukan | Total bruto biasa + fasilitas | Bruto periode pembanding |
| Pemasukan Huria | Seluruh penerimaan lokal termasuk fasilitas | Target penerimaan lokal (atau periode lalu jika target tidak tersedia dan label jelas) |
| Alokasi Pusat | Hanya bagian Pusat dari pemasukan biasa | Alokasi periode pembanding |
| Pengeluaran | Total pengeluaran aktual | Anggaran periode yang sama |

Usulan tampilan: angka utama besar dan satu teks pembanding pendek, tanpa menambah kartu baru. Misal `Rp950.000 — 95% dari target Rp1.000.000`. Hapus label tetap `(45%)` / `(55%)` pada KPI total karena komposisi sudah berubah; persentase tetap tepat pada rincian alokasi biasa. Rumus perubahan `(aktual - pembanding) / pembanding × 100%`, gunakan selisih rupiah untuk pembanding nol/negatif yang tidak cocok bagi rasio; ketika pembanding tidak ada, tampilkan informasi tidak tersedia. Target/anggaran nol berbeda dari belum ditetapkan. Bulan berjalan dibandingkan pada cutoff minggu setara atau diberi keterangan parsial; jangan menganggap minggu kosong = nol. Saldo kas dibandingkan dengan tanggal snapshot setara, bukan menjumlahkan saldo setiap minggu. Ketentuan dosen tidak menetapkan jumlah baris khusus per KPI; diperlukan data pembanding yang valid dan sesuai scope.

### 8.2. Studio Visualisasi

Pertahankan 10 tipe aktif: Line, Bar, Horizontal Bar, Donut, Stacked Bar, Histogram, Box Plot, Area, Treemap, Heatmap. Studio sudah disetujui dosen saat bimbingan menurut PM. Secara konservatif untuk rubrik tertulis, tiga jenis jelas advance (Heatmap, Treemap, Box Plot). Tambahkan **Sankey Diagram** dan **Small Multiples** pada dropdown `Tipe grafik` yang sudah ada, tidak membuat filter baru. Dengan demikian target 12 tipe dan minimal 5 advance eksplisit, setelah implementasi diuji. Gunakan/adaptasi `app/frontend/src/components/charts/AdvancedCharts.jsx`; bukan menghidupkan seluruh halaman legacy.

Sankey: tampilkan aliran bruto biasa ke Huria/Pusat, dan fasilitas 100% Huria apabila tersedia. Tidak mengklaim pembayaran aktual, tidak mengubah skala nominal atau membuat aliran nol semu. Jangan tampilkan Sankey alokasi pemasukan untuk dataset pengeluaran tanpa pesan yang jelas. Small Multiples: tren kategori/subkategori, skala periode/nominal sebanding, pembatas jumlah panel/pagination jika banyak kategori. Gunakan data aktual yang lolos validasi dan status fitur.

Filter kategori yang sudah ada dikembangkan menjadi hierarki, bukan panel terpisah. Drill-down membuka kategori induk menjadi anak. Cross-filtering berarti klik grafik A mengubah grafik B atau tampilan lain yang memang relevan; sekadar mengganti tipe grafik bukan cross-filtering. Usulan minimal: interaksi batang kategori pada Dashboard memfilter grafik tren/rincian terkait, dengan reset selection. Studio tetap menggunakan dropdown dan filter existing. Tooltip menyebut nominal, satuan, kategori, periode, cakupan; filter, chart dan tabel harus konsisten. Storytelling sudah terdapat di Dashboard, tetapi panduan hlm. 4 meminta satu halaman narasi dengan judul chart berupa temuan. Gunakan kembali komponen insight pada subhalaman analitik apabila dosen belum menganggap implementasi saat ini memenuhi; jangan menambah menu utama tanpa persetujuan PM.

### 8.3. EDA yang tersedia dan pengembangan

Baseline: `app/frontend/src/components/huria/dashboard/dashboardEda.js`, `InsightsAndStorytelling.jsx`, `CategoryHorizontalBarChart.jsx`, `TransactionHistogramCard.jsx`, `dashboardEda.test.js`. Sudah tersedia tren mingguan/bulanan, persentase perubahan, periode ekstrem, kategori dominan, histogram, mean/median, surplus/defisit dan delapan insight otomatis. Histogram menggunakan agregat kategori-minggu; jangan menyebut setiap batang sebagai distribusi transaksi individual. Perbandingan bulan parsial perlu diperbaiki.

Notebook `notebooks/01_eda.ipynb` dan `docs/EDA_TEMUAN.md` masih memakai data lama. Perbarui dengan sumber warehouse keuangan final: pemahaman data, kualitas sebelum/sesudah, statistik deskriptif (mean, median, std, kuartil), distribusi, korelasi bermakna, outlier IQR, tren/seasonality, kontribusi, perbandingan periode/wilayah, pencapaian rencana bila tersedia, dan temuan tertulis. Hindari korelasi tautologis bruto vs 45%/55% yang ditentukan rumus. Pertahankan outlier yang sah; tandai untuk review, bukan tuduhan kecurangan. Insight dinamis dapat diterapkan di aplikasi; notebook adalah bukti penelitian yang reproducible.

Lima temuan awal dari pemeriksaan Balige sebelumnya (bukan kesimpulan final):

| Temuan | Bukti awal | Tindak lanjut |
|---|---|---|
| Cakupan tahun tidak setara | 53/53 minggu 2023; 42/52 2024; 35 kandidat sampai Agustus 2025 | Perbandingan periode setara, catat kekosongan |
| Alokasi beragam | 1.369 label 45/55; 307 lokal 100%; 237 transitori/campuran; 39 campuran/khusus; 3 selisih sumber | Jangan paksa alokasi historis menjadi 55% seragam |
| Kontribusi subkategori | Pelean II Rp11.272.000 dari Rp28.184.000 Ibadah Umum (sekitar 40%) pada 3 Des 2023 | Perlu analisis lintas periode untuk generalisasi |
| Variasi Pelean II | 52 minggu kandidat 2023 dengan satu record standar per minggu; mean bruto Rp11.014.154, median Rp11.350.000, min Rp4.936.000, max Rp13.762.000 | Validasi sumber, dokumentasikan seleksi |
| Rata-rata per minggu berbeda | Pelean II Februari 2023 rata-rata Rp8.912.750 (4 observasi), Oktober Rp12.073.800 (5); sekitar 35,5% lebih tinggi | Perlu periode sebanding dan uji pola lebih luas |

Octavia harus menghasilkan minimal 5 temuan akhir dari data yang benar-benar digunakan, lengkap dengan bukti angka/grafik, scope, metode dan implikasi keputusan. Temuan di atas tidak menggantikan eksekusi notebook final.

## 9. Data Engineering — ETL, warehouse, data dictionary dan kualitas

### 9.1. Arsitektur tujuan

```text
Excel/warta asli -> staging & validasi -> import yang disetujui
                                              |
Pencatatan Huria -> Go/Gin -> MongoDB operasional
                                              |
                                ETL keuangan (Python/SQL)
                                              |
                              SQLite warehouse keuangan
                                   /                   \
                        Analitik Huria/Pusat         EDA & ML
                                   \                   /
                           React + API Go/FastAPI
```

MongoDB adalah sumber kebenaran transaksi operasional, saldo dan revisi. Warehouse adalah snapshot analitik yang dibangun dari sumber tervalidasi. Modul analitik dan modelling memakai warehouse konsisten sesuai Deskripsi hlm. 4; saldo/input yang harus aktual tetap dari MongoDB. Tampilkan waktu snapshot dan tangani stale data secara jelas. ETL bukan fitur yang wajib memiliki menu pada Pusat; tombol refresh/admin status opsional, keputusan ditunda hingga desain Pusat.

### 9.2. Fondasi warehouse sudah ada

`warehouse/schema_keuangan.sql` memiliki empat dimensi dan empat fakta, ditambah metadata dan views. Minimum satu fakta dan tiga dimensi terpenuhi **pada rancangan**, belum bukti warehouse baru dihasilkan, terisi, dan dipakai bersama oleh kedua modul.

| Tabel yang ada | Pengembangan berikutnya |
|---|---|
| `dim_huria` | Pertahankan hierarki Pusat–Distrik–Ressort–Huria; identitas valid |
| `dim_kategori` | Tambahkan hierarki kategori/subkategori, jenis fasilitas/normal, histori efektif dan kelompok standar |
| `dim_bulan` | Pertahankan kalender bulanan |
| `dim_minggu` | Pertahankan minggu Senin–Minggu dan hubungan bulan |
| `fact_keuangan_mingguan` | Grain Huria × minggu × jenis × item tercatat/revisi aktif; bruto, lokal, Pusat, alokasi, sumber; cegah subtotal ganda |
| `fact_rencana_bulanan` | Grain Huria × bulan × item rencana × jenis; target dan anggaran terpisah dari realisasi |
| `fact_pelaporan` | Status laporan aktif, kelengkapan, tepat waktu/terlambat, nol yang dikonfirmasi |
| `fact_saldo_awal` | Saldo awal tervalidasi, tidak dihitung sebagai pemasukan |
| `metadata` | Versi schema, snapshot/as-of, jumlah data, sumber, kualitas |
| `v_rekap_bulanan`, `v_realisasi_rencana` | Perbarui agregasi serta join grain agar tidak terjadi fan-out |

Usulan tambahan setelah Pusat: fakta rekap resmi Huria-bulan dengan grain berbeda, atau staging terpisah jika data tersebut belum digunakan. Jangan menyatukan fakta Pusat dan lokal secara sembarangan. Tidak wajib membuat `dim_distrik` dan `dim_ressort` terpisah bila hierarki pada `dim_huria` sudah memadai; pilih sesuai query yang disepakati dan ERD.

### 9.3. Penyempurnaan ETL reproducible

File yang ditemukan: `etl/build_keuangan_warehouse.py`, `etl/test_build_keuangan_warehouse.py`, `warehouse/schema_keuangan.sql`. ETL sudah memiliki fondasi validasi integritas, FK dan penggantian snapshot; tetapi saat audit masih membatasi sumber ke label `SIMULASI` dan mengasumsikan 55% untuk semua pemasukan. Ini tidak sesuai keputusan terbaru.

- [ ] Baca konfigurasi DB keuangan aktif dan data tervalidasi; dukung sumber asli, turunan dan demo dengan metadata yang benar, bukan gate `SIMULASI` saja.
- [ ] Ambil laporan aktif saja untuk aktual; simpan lineage dan histori waktu ketersediaan untuk ML bila diperlukan. Jangan menghitung revisi dibatalkan atau subtotal dua kali.
- [ ] Validasi 45/55 hanya untuk pemasukan biasa, 100/0 untuk fasilitas, pengeluaran tanpa alokasi; tangani data historis khusus yang belum didukung dengan status hold, bukan pemaksaan formula.
- [ ] Transformasi kategori/subkategori, waktu, status fitur dan nominal sesuai schema baru; validasi parent, FK, cakupan pemilik, status periode, nominal rupiah integer.
- [ ] Bangun snapshot baru pada file sementara, lakukan `PRAGMA integrity_check`/`foreign_key_check`, uniqueness, rekonsiliasi jumlah record dan nilai, baru publikasikan snapshot valid. Jika gagal, pertahankan snapshot terakhir dan log kesalahan.
- [ ] Ulangi ETL untuk snapshot sumber yang sama dan pastikan hasil data konsisten/idempotent (metadata waktu proses boleh berbeda). Simpan versi source, schema, konfigurasi dan log.
- [ ] Generate `data/processed/warehouse_keuangan.db`; selaraskan konfigurasi FastAPI, notebook, model, README dan runner ke warehouse ini, bukan default `warehouse.db` lama.
- [ ] Integrasikan dashboard analitik, EDA dan ML dengan warehouse yang sama; operasional tetap dari MongoDB. Refresh manual melalui script dahulu; otomatisasi/status refresh berikutnya bila dibutuhkan.

Tidak perlu menambah Kafka, Spark, Airflow atau layanan ETL kompleks untuk sekadar memenuhi panduan. Yang wajib adalah script dapat dijalankan ulang dan bukan pembersihan manual di spreadsheet. Deployment harus menentukan cara refresh snapshot dan akses file yang konsisten; jangan menggunakan file SQLite lokal pada laptop sebagai satu-satunya sumber aplikasi publik.

### 9.4. Data dictionary dan data quality

`docs/DATA_DICTIONARY_KEUANGAN.md` sudah mendokumentasikan database keuangan (18 collection saat audit) dan SQLite. Perbarui setelah schema final, sertakan tipe, required/nullable, enum, satuan, PK/FK/unique, relasi, scope, grain, versi, sumber, definisi nominal dan contoh. Tambahkan atribut parent/subkategori, jenis alokasi, status fasilitas, waktu efektif, histori dan provenance. Nama field final mengikuti source, bukan nama ilustrasi dalam dokumen ini.

`docs/DATA_QUALITY_REPORT.md` ada tetapi masih menggunakan dataset/warehouse lama (56 Huria, sesi, kehadiran dan setoran). Gunakan metode yang sama untuk data baru. Contoh baseline pemeriksaan awal Excel Balige: 1.955 ID unik, 1.559 subkategori kosong, 129 bagian Huria kosong, 300 bagian Pusat kosong, 3 record berlabel selisih sumber, 3 periode dengan lebih dari satu ID laporan. Kolom kosong tidak selalu salah; periksa makna nilai kosong dan tidak berlaku, dan bedakan versi laporan dari duplikasi. Jangan mengisi hasil setelah cleaning sebelum benar-benar menjalankan pipeline.

| Dimensi kualitas | Sebelum cleaning | Sesudah cleaning yang harus dilaporkan |
|---|---|---|
| Completeness | Hitung field wajib terisi per jenis; minggu hilang, status fasilitas | Ukur ulang, sertakan denominator dan alasan missing/not applicable |
| Validity | Tipe tanggal/ID/nominal, enum, alokasi | Record valid, ditolak, ditahan dan alasan |
| Consistency | Rekonsiliasi bruto, lokal, Pusat, saldo; parent/kind/owner; sumber vs target | Selisih yang diselesaikan, selisih belum selesai, hasil invariant |
| Uniqueness | ID sumber, revisi aktif, grain | Duplikat teratasi atau ditahan, jangan hapus konflik tanpa bukti |

Sertakan sumber, izin, metode cleaning, tabel before/after (jumlah dan persentase), log eksekusi, rekonsiliasi MongoDB–SQLite dan batas penggunaan. Buat hasil yang dapat diulang dari script dan input. Tidak wajib menambah UI Data Quality Engine; laporan JSON/Markdown dan tes sudah memadai.

## 10. DASI — desain Machine Learning (belum dipilih)

### 10.1. Mengapa tidak langsung memakai model lama?

Model `models/model.joblib`, `models/metrics.json` dan `models/MODEL_CARD.md` lama memakai prediksi Pelean per sesi dengan data simulasi lama, 2.384 observasi/56 Huria/12 fitur. Hasil yang tersimpan (RF MAE Rp286.128, RMSE Rp383.595, MAPE 3,89%, R² 0,988) belum divalidasi ulang; bukan performa sistem sekarang. Audit lama menemukan empat fold TimeSeriesSplit memiliki overlap tanggal global karena baris diurut per kelompok, sehingga perlu perbaikan validasi. Backend aktif tidak mendaftarkan API ML legacy; baseline target saat ini bertanda `RATA_RATA_MINGGU_TERCATAT_BUKAN_ML`.

Metode, struktur notebook, artefak, API, serta komponen `ActualVsPredicted`/`ResidualChart` boleh menjadi referensi. Jangan melatih ulang tanpa menentukan target baru, atau menampilkan angka model lama seolah hasil model baru. Estimasi statistik Huria tetap dapat dipertahankan sebagai baseline, bukan disebut ML terlatih.

### 10.2. Kandidat masalah yang cocok — tunggu desain Pusat

| Kandidat | Pengguna dan target | Data/kelebihan | Keterbatasan |
|---|---|---|---|
| A | Huria: prediksi penerimaan minggu berikutnya per kategori atau total | Warta Balige riil, tidak perlu target historis | 130 minggu kandidat, satu Huria riil, konflik dan missing |
| B | Pusat: prediksi nominal penerimaan bulan berikutnya per Huria | Excel resmi Pusat 47 bulan, cakupan luas | Konfirmasi arti Total Input/Total Terima dan ID; keputusan Pusat belum lengkap |
| C | Huria: prediksi penerimaan akhir bulan/risiko tidak mencapai target | Relevan untuk Anggaran & Target | Target historis nyata dan revisi/as-of belum lengkap; data rekaan tidak membuktikan akurasi dunia nyata |

Rekomendasi sementara B karena cakupan histori resmi, tetapi **belum menjadi keputusan final**. Pilih satu tugas modelling utama setelah PM menjelaskan Pusat dan menyetujui problem framing bersama dosen bila diperlukan. A adalah alternatif. C dapat tetap sebagai estimasi baseline jika data target tidak memadai. Tidak wajib ketiga model, clustering sebagai tugas utama, XAI, deep learning, atau kedua jenis regresi dan klasifikasi sekaligus.

### 10.3. Kontrak eksperimen yang wajib dipenuhi

| Persyaratan DASI | Rencana kerja dan bukti penerimaan |
|---|---|
| Problem framing | Pengguna, pertanyaan keputusan, target numerik/kategori, waktu prediksi, metrik sukses dan baseline disetujui |
| Feature engineering | Data bersih, fitur tersedia saat prediksi, encoding/imputasi/scaling sesuai algoritma, lag/rolling historis; dokumentasikan rumus |
| Minimal 3 algoritma | Untuk regresi: Linear Regression, Random Forest Regressor, Gradient Boosting Regressor (atau model lanjutan relevan). Untuk klasifikasi: Logistic Regression dan dua pembanding relevan. Historical average/last period pembanding tambahan |
| Validasi | Train/validation/test temporal atau grouped date folds; setiap fold train berakhir sebelum val mulai. Semua Huria pada target bulan sama diperlakukan konsisten. Fit preprocessing hanya train; tidak memakai nilai/revisi masa depan |
| Tuning | Grid/Random Search atau Optuna, log parameter, fold dan metrik; test tidak dipakai memilih model |
| Evaluasi | Regresi: MAE, RMSE, MAPE dengan perlakuan aktual nol dan R². Klasifikasi: accuracy, precision, recall, F1, ROC-AUC bila sesuai, class imbalance |
| Error analysis | Residual terbesar atau kasus salah klasifikasi, segmen/waktu, dugaan yang diuji; jangan mengarang penyebab |
| Model terbaik | Pilih berdasar validation dan baseline; laporkan test independen; tidak menjanjikan akurasi tinggi |
| Artefak & reproducibility | Pipeline preprocess/model, versi dataset, seed, versi library, notebook training/inferensi, metrics, model card (1–2 halaman sesuai deliverable) |
| Integrasi & form input | API FastAPI aktif, backend Go memvalidasi cakupan role, React menerima input baru/seleksi valid dan menampilkan inferensi aktual; error state, versi dan freshness |
| Visual evaluasi | Actual vs Predicted dan Residual untuk regresi; confusion matrix/ROC untuk klasifikasi sesuai jenis model; grafik dari hasil test aktual |
| Deployment | Layanan model dapat diakses melalui aplikasi publik, autentikasi aman, smoke test input baru berhasil |

Contoh kandidat B (usulan): prediksi target bulan berikutnya dari lag_1/2/3, rolling_mean/std_3, lag_12, kalender dan hierarki valid; target didefinisikan setelah arti nominal resmi dikonfirmasi. Pembagian contoh train target 2023–2024, validation 2025, test 2026; fitur lag mengurangi jumlah observasi efektif. Jangan memakai target bulanan yang baru ditetapkan kemudian, data aktual bulan yang diprediksi, atau laporan terlambat yang belum tersedia pada cutoff. Jika klasifikasi risiko menggunakan rencana, pastikan rencana benar-benar tersedia pada waktu prediksi.

## 11. Checklist seluruh capaian akademik

Tabel ini memisahkan syarat minimum, status awal, dan bukti yang diperlukan. Semua kotak penerimaan di bawah masih perlu dibuktikan terhadap versi final, walaupun fondasinya ada. Sumber: Deskripsi hlm. 2–5, 6–10; Tracking hlm. 2–4, 6–9. Persetujuan langsung dosen yang disampaikan PM dicatat, bukan pengganti bukti implementasi. Jika suatu teknik opsional tidak relevan, tidak perlu dipaksakan; syarat wajib hanya dapat dikecualikan dengan konfirmasi dosen.

### 11.1. DALIS (A1–A6)

| ID | Persyaratan | Status awal | Bukti final / PIC |
|---|---|---|---|
| A1 | Proposal, pengguna, pertanyaan analitik, KPI, persetujuan topik | Fondasi tersedia; selaraskan scope | Proposal/pertanyaan dan KPI terbaru / PM, DA |
| A2a | Tabular, sumber asli bukan Kaggle/dataset latihan, >=500 primer atau >=5.000 publik, >=10 atribut campuran, dimensi waktu/wilayah/hierarki, target | Balige memenuhi jumlah; data Pusat tersedia; target final pending | Dataset valid, data dictionary, definisi target / DE, ML |
| A2b | Sumber, izin, anonim, kualitas sebelum/sesudah | Izin dikonfirmasi PM, laporan lama ada | Bukti izin, DQ baru, data lineage / DE, PM |
| A2c | EDA statistik deskriptif, distribusi, korelasi, outlier, >=5 temuan tertulis | Dashboard insight ada; notebook perlu diperbarui | Notebook dan minimal 5 temuan nyata / DA |
| A3 | Star/snowflake >=1 fakta dan >=3 dimensi, ETL repeatable, warehouse terhubung | Schema 4+4 ada; ETL perlu update, snapshot belum ditemukan | DDL+ERD, ETL log, tes, snapshot dan integrasi / DE, AE |
| A4a | >=10 visual dan >=5 tipe advanced | 10 tersedia; 3 eksplisit; studio disetujui dosen | 12 pilihan termasuk 5 advance setelah tambahan diuji / DA, AE |
| A4b | Global filter, drill-down, cross-filter antar-chart, tooltip | Filter biasa tersedia; interaksi lintas chart belum terbukti | Uji alur filter dan tooltip / DA, AE |
| A4c | >=4 kartu KPI dengan pembanding | 5 kartu ada, pembanding belum lengkap | Perhitungan dan tampilan diuji / DA, AE |
| A4d | Hierarki visual, responsif | UI tersedia, belum uji akhir | Browser/mobile QA / AE |
| A5 | Satu halaman narasi, judul chart berupa temuan, insight keputusan | Storytelling dalam Dashboard ada | Konfirmasi dosen atau subhalaman narasi; uji temuan / DA, AE |
| A6 | Kolaborasi, pengujian 3–5 pengguna, presentasi | Belum ada bukti final pada baseline | Catatan uji nyata, feedback, laporan, PR dan demo / PM, semua |

Bobot komponen DALIS: A1 10%, A2 10%, A3 20%, A4 30%, A5 15%, A6 15%. Bobot ini bukan nilai yang sudah diperoleh.

### 11.2. DASI (S1–S7)

| ID | Persyaratan | Status awal | Bukti final / PIC |
|---|---|---|---|
| S1 | Problem framing, target, metrik sukses, eksperimen | Tugas lama tidak sesuai; menunggu Pusat | Problem statement dan target valid / PM, ML |
| S2 | Preprocessing, feature engineering | Kode lama ada | Dataset point-in-time, pipeline, fitur baru / ML, DE |
| S3 | >=3 algoritma, baseline Linear/Logistic, lanjutan, tuning | Eksperimen lama ada | Notebook eksperimen baru, parameter dan hasil / ML |
| S4 | Evaluasi dan validasi tanpa leakage | Split lama perlu diperbaiki | Bukti split temporal, metrik aktual / ML |
| S5 | Error analysis dan pemilihan model | Belum pada model baru | Residual/diagnosis, alasan pemilihan / ML |
| S6 | Model disimpan, aplikasi menerima input baru, prediksi atau kelas/probabilitas, visual performa, deployment | Artefak lama ada tetapi tidak aktif | API+UI dan uji publik model baru / ML, AE |
| S7 | Reproducibility, kode, model card | Model card lama | Model card, requirements, model final dan panduan reproduksi / ML, PM |

Bobot komponen DASI: S1 10%, S2 15%, S3 25%, S4 15%, S5 10%, S6 15%, S7 10%. Tidak ada kewajiban XAI, deep learning, maupun model regresi dan klasifikasi sekaligus. Teknik tambahan hanya bila bermanfaat.

### 11.3. Deliverable dan administrasi

- [ ] Satu aplikasi ter-deploy yang dapat diakses publik selama penilaian (URL dan akun demo jika login), dua modul Data Analytics dan Data Science terhubung. Uji input baru dan 3–5 pengguna sungguhan. Pengujian responsif dan pengguna ditunda hingga inti stabil, bukan dihapus.
- [ ] GitHub dengan README (judul, anggota, peran, cara menjalankan, URL publik, konfigurasi contoh, dataset/sample/tautan sesuai izin), dependency requirements, struktur wajib §3; jangan commit file >50 MB menurut Tracking hlm. 2. Tidak perlu memasukkan raw privat atau DB lokal untuk memenuhi folder; sertakan sampel/tautan sah dan cara reproduksi.
- [ ] Dokumen data: data dictionary, data quality sebelum/sesudah, ERD warehouse, sumber/izin dan bukti anonimisasi.
- [ ] Notebook EDA, >=5 temuan tertulis, baseline, eksperimen/model final; model card dan artefak model yang bisa direproduksi.
- [ ] Laporan akhir Word/PDF 12–20 halaman mengikuti template dosen (PM menyatakan sedang dikerjakan); pastikan hasil terbaru dan lampiran penggunaan AI mencantumkan alat, kegunaan, bagian diverifikasi manual.
- [ ] Naskah jurnal siap submit (sedang dikerjakan); bukan harus accepted. `paper/jurnal-target.md` memuat jurnal, scope, peringkat, tautan dan screenshot verifikasi, template, gaya sitasi, biaya dan lama review, contoh artikel, urutan penulis. Jalur nasional SINTA 1–3 akreditasi aktif, minimal 20 referensi; internasional Scopus aktif Q1–Q4, minimal 30 referensi, bahasa Inggris. >=80% artikel jurnal/prosiding, sebagian besar 5 tahun terakhir, Mendeley/Zotero. Naskah mengikuti template/author guidelines, research gap dan kontribusi jelas, metode bisa diulang, angka sama dengan repo/aplikasi, semua anggota dan dosen pengampu sesuai panduan, etika data/AI dan data availability. `paper/naskah-final.docx` atau tautan Overleaf, checklist author guidelines, similarity <=20% atau batas jurnal lebih ketat, bukti verifikasi target. Submission merupakan bonus, bukan syarat accepted.
- [ ] `reports/weekly/minggu-01.md` sampai `minggu-14.md` (Tracking), masing-masing 1–2 halaman, target/capaian, kontribusi+bukti+jam, metrik, progres jurnal, kendala, rencana; dikirim melalui LMS dengan tautan. Batas rutinnya Jumat 23.59 WIB, final mengikuti pengumuman terbaru. Rekonstruksi laporan hanya dari riwayat nyata, tanpa klaim/tautan fiktif.
- [ ] Slide PDF/PPTX (presentasi 10–15 menit + Q&A), logbook, peer assessment, latihan penjelasan kode dan model per anggota. Asistensi sesuai panduan, minimal 1 kali per 2 minggu.
- [ ] Audit GitHub: akun/email sendiri; minimal 2 commit bermakna per anggota per minggu mulai M3; Conventional Commits dengan nomor issue; PR menautkan issue, minimal 1 approval, tidak push langsung ke main; setiap anggota review minimal 1 PR/minggu; assignee, label DA/DS/Jurnal/Bug/Docs, milestone CP1–CP5 dan board Backlog/To Do/In Progress/Review/Done. Kontribusi di DA dan DS; batas wajar >=15% commit, aktif >=10 dari 13 minggu, >=6 merged PR per anggota (indikator panduan). Gunakan co-author sesuai kontribusi nyata. Jangan memanipulasi histori atau membuat commit/PR fiktif untuk memenuhi angka.
- [ ] Checkpoint tags `v0.1-cp1`, `v0.2-cp2`, `v0.3-cp3`, `v0.4-cp4`, `v1.0-final`; verifikasi status aktual, jangan backdate bukti. Final repository dan tag sebelum deadline terbaru, tidak mengubah setelah tenggat tanpa arahan dosen.

Tracking hlm. 8–9 menggantikan bobot checkpoint: CP1 10%, CP2 10%, CP3 15%, CP4 15%, laporan mingguan 10%, CP5 25%, jurnal 15%. Faktor individu 0,6–1,0: GitHub 40%, peer assessment 30%, Q&A individu 30%. Bobot komponen DALIS/DASI tetap berlaku. Keputusan kelayakan presentasi/UAS milik dosen.

## 12. Rencana implementasi, dependensi dan pembagian pekerjaan

Tidak ada implementasi dalam dokumen ini. Semua tahapan berikut adalah backlog; tahap dengan dependensi Pusat tidak boleh dijalankan sebelum keputusan bisnis disetujui. Pekerjaan independen (dokumen, audit data, persiapan notebook/tes) dapat paralel.

| Tahap | Tugas dan urutan | PIC utama | Kriteria keluar |
|---|---|---|---|
| PG-0 | Konsolidasi keputusan ini, kumpulkan bukti baseline | Michael | Dokumen tersedia, PM mereview |
| PG-1 | Bahas Pusat, scope data/akses/rekap, alokasi historis khusus dan target ML | Michael + tim | Kontrak bisnis dan schema final disetujui |
| PG-2 | Database, kategori/subkategori, status fasilitas, alokasi, revision history, importer/seed baru | Novi + Krisna | Migration/seed dry-run, tes domain dan DB lulus; tidak merusak DB lama |
| PG-3 | UI Huria (Kelola Kategori, menu Fasilitas, Kelola Keuangan, Anggaran & Target, Data Tabel/ekspor) | Krisna | Skenario aktif/nonaktif, 45/55 dan 100/0, histori, validasi, isolasi akses lulus |
| PG-4 | ETL/schema warehouse final, import terverifikasi, DQ dan data dictionary | Novi | Warehouse valid, repeatable, rekonsiliasi dan dokumentasi |
| PG-5 | KPI, EDA, dua grafik tambahan di dropdown, drill-down, cross-filter, storytelling | Octavia + Krisna | Perhitungan, grafik dan min. capaian DALIS terbukti |
| PG-6 | Implementasi Pusat mengikuti desain yang disetujui, tanpa data preview fiktif sebagai aktual | Krisna + Novi + Octavia | Rekap dan akses valid; detail TBD |
| PG-7 | Satu tugas ML baru, training 3 algoritma, validasi, evaluasi, model card dan inferensi | Elisabeth + Novi + Krisna | Model reproducible, input baru, visual evaluasi dan integrasi |
| PG-8 | Uji akhir, deployment publik, uji pengguna, jurnal/laporan dan GitHub | Seluruh tim; Michael acceptance | Semua bukti dan deliverable final, freeze sebelum deadline |

Prioritas karena waktu terbatas: kontrak data/aturan keuangan → integrasi warehouse → satu ML yang valid → KPI/visualisasi wajib → deployment/QA/dokumen. Hindari memperluas Pusat menjadi banyak fitur yang tidak diperlukan sebelum persyaratan wajib aman. Jika waktu tidak cukup, koordinasikan scope dan kekurangan kepada dosen, bukan mengklaim selesai. PM dapat menetapkan code freeze internal sebelum 13 Desember pukul 18.00 WIB sebagai usulan buffer; batas resmi tetap pukul 23.59 WIB.

### 12.1. Tanggung jawab setiap anggota (langsung untuk delegasi)

| Anggota | Paket tugas |
|---|---|
| Novi — Data Engineer | Audit schema dan mapping, rancang kategori/subkategori dan fasilitas bersama AE, importer, provenance, generator data pelengkap, ETL/warehouse, rekonsiliasi, ERD/data dictionary/DQ, dataset untuk DA/ML |
| Octavia — Data Analyst | Validasi definisi KPI, notebook EDA/temuan nyata, analisis kas dan kategori, Sankey/Small Multiples, drill-down/cross-filter, narasi, format ekspor; desain analitik Pusat setelah scope jelas |
| Elisabeth — ML Engineer | Evaluasi kelayakan kandidat ML, finalisasi problem framing setelah Pusat, point-in-time features, baseline/3 algoritma+tuning, split temporal, error analysis/model card, FastAPI dan uji inferensi |
| Krisna — Application/Deployment Engineer | Implementasi aturan backend dan UI, fasilitas dan kategori, integrasi analitik/ML, proteksi scope, ekspor, pengujian dan deployment; Pusat setelah keputusan final |
| Michael — PM | Menetapkan scope, verifikasi izin dan definisi data, keputusan pending, review kontrak antarrole, mengatur GitHub/sprint, acceptance, laporan/jurnal/presentasi bersama tim |

Semua anggota tetap berkontribusi pada sisi DA dan DS sesuai panduan, bukan membuat silo terpisah.

## 13. Kriteria penerimaan teknis sebelum patch dinyatakan selesai

- [ ] Master: default kategori dibuat sekali, parent/child valid, kategori langsung bisa diinput, tambah anak tidak merusak histori, nama duplikat ditolak sesuai scope; user A tidak bisa mengakses kategori user B.
- [ ] Fasilitas: default nonaktif, sidebar menyediakan aktivasi, aktivasi mandiri/idempotent, subkategori hanya dikelola di modul khusus; API menolak input baru saat nonaktif. Ketika fitur belum aktif tanpa histori, kolom fasilitas tidak muncul pada Data Tabel maupun CSV/Excel; ketika aktif, seluruh tampilan dan hasil ekspor sesuai. Uji penonaktifan dengan histori setelah kebijakan disepakati.
- [ ] Alokasi: penerimaan biasa 45/55, fasilitas 100/0, nol, nominal ganjil/rounding, laporan campuran; formula cocok pada seluruh API/UI/warehouse; perhitungan kas §6.4 lulus, target/anggaran tidak mengubah kas secara langsung.
- [ ] Kalender: lintas bulan/tahun, Senin–Minggu, H+3, bulan 4/5 minggu, laporan kosong vs nol, revisi/pembatalan, duplikasi, penutupan/reopen, perubahan kategori setelah laporan disimpan; audit trail terjaga.
- [ ] Import: dry-run dan rekonsiliasi, ID sumber unik, ulang import tidak menggandakan, konflik di-hold, histori bulanan tidak dihitung ganda dengan mingguan; data pelengkap terpisah provenance/lingkungan, data asli tidak berubah.
- [ ] ETL: idempotent, schema/foreign key/integrity valid, log dan perbandingan MongoDB–SQLite, kegagalan tidak merusak snapshot terakhir, dashboard/ML membaca versi warehouse yang sama. Uji sumber berbeda dan fasilitas nonaktif/aktif.
- [ ] DA: min. 4 KPI komparatif (target 5), pembanding valid/zero handling, minimal 10 visual dan 5 advance setelah verifikasi, existing dropdown tanpa filter baru, drill-down/cross-filter/tooltip, histori lengkap/parsial jelas, EDA dan narasi didukung angka.
- [ ] ML: tiga algoritma dan tuning, validasi temporal tanpa leakage, baseline dan evaluasi aktual, model/version/pipeline dapat di-load dari artefak tepercaya, form input baru dan hasil inferensi, actual vs predicted/residual sesuai jenis, kegagalan ML tidak mengganggu transaksi Huria.
- [ ] Backend/frontend: Go versi proyek, `go test ./...` termasuk Mongo integration; `npm ci`, Node/Vitest dan `npm run build`; ETL/Python tests; jalankan browser E2E seluruh halaman dan uji hak akses dua Huria/Pusat; keamanan dependency, responsif dan kinerja yang relevan. Simpan perintah, versi, exit code, hasil dan limitasi, bukan klaim tanpa bukti.
- [ ] Deployment: konfigurasi env produksi aman, binding/port/CORS/proxy sesuai platform, backend/API tidak bocor rahasia, login dan scope berfungsi, URL publik dapat digunakan dosen, akun demo nonprivat, uji input baru, 3–5 calon pengguna dan catatan feedback.

## 14. Ketentuan patch, GitHub dan dokumentasi kontinuitas

Untuk setiap tahap implementasi setelah PM menyetujui, serahkan **satu ZIP patch-only** berisi file baru/berubah lengkap dengan path relatif asli; bukan potongan kode, bukan seluruh source yang tidak berubah, tidak ada rahasia. Sediakan manifest ADD/UPDATE/DELETE dan prosedur hapus manual bila diperlukan; file legacy belum boleh dihapus hanya berdasarkan tidak terjangkau dari static import. Verifikasi baseline aktual dan SHA sebelum apply, backup, dry-run dan uji; beri langkah Windows PowerShell/click yang jelas, tabel sebelum/sesudah per fitur/file, hasil tes aktual dan batasan.

Catat perubahan di `pengembangan.md` (ID, tanggal, keputusan, status, PIC, bukti tes, blocker, langkah berikut). Sinkronkan `HKBP_MASTER_CONTEXT.md`, `PROGRESS_TRACKER.md`, `DECISION_LOG.md`, `CHANGELOG.md`, `ROADMAP.md`, `AUDIT_EVIDENCE.md` pada lokasi existing atau lokasi dokumentasi yang disepakati. Jangan menghapus histori keputusan; tandai superseded. Jangan membuat folder versi aplikasi baru.

Kandidat legacy dari audit: lima halaman Huria `HuriaDetailPage.jsx`, `ManajemenDataPage.jsx`, `ModelPrediksiPage.jsx`, `MonitoringSetoranPage.jsx`, `StorytellingPage.jsx` tidak aktif; `PusatHKBPLayout.jsx` dan sejumlah halaman Pusat lama tidak aktif. `PusatTransisiLayout.jsx` masih memakai `pages/pusat/DataTabelPage.jsx`. `AdvancedCharts.jsx` dapat digunakan kembali; warehouse/model lama arsipkan setelah pengganti lolos uji. Audit referensi runtime dan tests sebelum penghapusan. Pembersihan akhir belum disetujui; jangan membuang aset yang diperlukan untuk pengembangan Pusat.

GitHub: jangan commit `.env`, `.env.keuangan`, password/token/URI asli, `data/local/hierarchy.json` tanpa izin distribusi, Excel privat, ekspor privat, database hasil generate yang privat, `node_modules/`, `.venv/`, `dist/`, `__pycache__/`, ZIP backup. Lindungi `.env` di semua aplikasi dan output warehouse baru melalui `.gitignore`; file yang sudah tracked perlu diperiksa terpisah, `.gitignore` tidak otomatis menghapus histori. Jangan ignore seluruh `data/`, `models/` atau `paper/`; sampel data legal, contoh config, schema, kode, artefak model final yang layak dibagikan, dan deliverable tetap disertakan. Jaga distribusi data sesuai izin HKBP dan jangan publikasi identitas jemaat.

## 15. Keputusan yang belum final — daftar untuk diskusi Pusat berikutnya

| ID | Pertanyaan yang perlu dijawab | Alasan |
|---|---|---|
| Q-01 | Menu, alur, hak akses dan kebutuhan informasi Pusat HKBP yang sebenarnya | Menentukan kontrak API/DB dan analitik; tidak menebak fitur Pusat |
| Q-02 | Apakah Pusat hanya membaca alokasi atau juga memonitor pembayaran aktual, serta definisi/tenggatnya? | Alokasi berbeda dengan pembayaran; H+3 sebelumnya pelaporan |
| Q-03 | Apakah Pusat melihat pemasukan fasilitas 100% lokal, dan sejauh mana? | Privasi, rekap nasional, aturan 55% |
| Q-04 | Bagaimana memperlakukan transitori, penerimaan non-fasilitas 100% lokal, dan campuran pada histori? | Dua jenis operasional baru belum cukup untuk seluruh warta lama |
| Q-05 | Bagaimana menonaktifkan Fasilitas Gereja setelah punya histori dan cara kolom ekspor historis tampil? | Hindari hilangnya transaksi/kas; §5.3 adalah usulan |
| Q-06 | Default kategori/subkategori final per Huria, mapping kelompok standar dan aturan kategori langsung jika sudah mempunyai anak | Cegah duplikasi dan jaga analisis lintas gereja |
| Q-07 | Grain target/anggaran: induk vs anak, target fasilitas, dan perbandingan KPI saat periode tidak lengkap | Rekonsiliasi rencana dan realisasi |
| Q-08 | Nama/struktur MongoDB final, strategi migrasi/seed, periode demo, saldo awal, mapping identitas resmi | Belum disepakati; backup wajib |
| Q-09 | Definisi kolom resmi `Total Input`, `Total Terima`, `Target`; identitas duplikat dan mapping wilayah | Data Pusat dan pemodelan yang valid |
| Q-10 | Pilih satu masalah ML, scope dan target, sumber dan protokol evaluasi | Jangan melatih model yang tidak berguna; data asli dan demo dibedakan |
| Q-11 | Apakah komponen Storytelling Dashboard telah disetujui sebagai satu halaman narasi? | Syarat tertulis vs persetujuan bimbingan |
| Q-12 | Mekanisme refresh warehouse (manual/terjadwal/tombol Pusat), deployment dan bukti penggunaan data publik | Implementasi yang proporsional dan aman |

## 16. Catatan perubahan dan status akhir checkpoint PG-001

| Tanggal | Hasil | Status |
|---|---|---|
| 10 Desember 2026 | Konsolidasi keputusan kategori/subkategori, Fasilitas Gereja opsional, dua jenis alokasi, dampak UI/DB, ETL/warehouse, EDA, KPI, visualisasi, ML dan capaian dosen | Dokumen selesai dibuat; menunggu review PM |
| 10 Desember 2026 | Verifikasi ulang CRC empat ZIP dan SHA baseline; baca kembali Deskripsi/Tracking | Bukti pemeriksaan dokumen/arsip tersedia; bukan tes implementasi baru |
| Tahap selanjutnya | Diskusi lengkap Pusat; review Q-01–Q-12; finalisasi schema/kontrak dan rencana patch | BELUM DILAKSANAKAN |

**Yang belum berubah:** tidak ada source code, folder aplikasi, database, dataset, model, deployment atau GitHub yang dimodifikasi. Tidak ada eksperimen/training ML atau tes runtime baru dalam checkpoint dokumentasi ini. `pengembangan.md` adalah satu-satunya artefak baru; keputusan yang disetujui dan rancangan yang belum disetujui sengaja dibedakan.
