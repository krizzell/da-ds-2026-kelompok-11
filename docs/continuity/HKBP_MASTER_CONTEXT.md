# Konteks sistem · PG-003 R2 · 12 Desember 2026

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

# Konteks sistem aktif

Akun awal melayani Balige, Simaremare Jae dan Pusat. Master organisasi berisi 34 distrik, 858 ressort dan 3.869 Huria. API aktif dibatasi sesuai role. Snapshot database demo berisi 820 laporan dan 7.595 pos. Login dan Studio mempertahankan pola bimbingan, halaman/DTO Pusat menampilkan hanya bagian eligible. Gunakan README root untuk menjalankan aplikasi dan pengujian.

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

# S1A-2B-2 — Checkpoint aktif (11 Desember 2026)

PM mengonfirmasi S1A-2B-1: domain 35+4 PASS, repository 13/13 termasuk BSON PASS, full backend no-cache dan build tanpa error, live Mongo TestFinalMongoIntegration PASS 0.19s. Ini gate storage, bukan bukti final dev sudah dibuat. Baseline 386 file direkonstruksi dan cocok. Paket ini menyiapkan initializer saja; API dan UI aktif belum diubah, DB lama tetap utuh.

## Kontrak organisasi dan database awal

DB `hkbp_keuangan_final_dev`, metadata `_id=hkbp-keuangan-final`, contract PG-003-INITIAL-1, schema huria-revisi-pg003-1, ruleset PG-003. Seed state INITIALIZING -> READY setelah readback. Source fingerprint canonical edaf7c123c8d774aaa541ef77dd361e19192279a50261e2261a633a1729c4f13. Master 34/858/3869 + managed bool; dua jalur D-04/D-04-R003/H-520 dan D-11/D-11-R001/H-1657, selain itu false; dua flag duplicate sumber tetap. Users 3, hash bcrypt, email sebagai _id, no akun distrik/ressort. Sessions 0. Finance version1 start 2023-01-01; opening eksplisit (0 hanya skeleton demo kosong, immutable; rekonsiliasi sebelum import). Default 17 kategori per Huria, facility OFF, tidak ada histori. 21 collection: 10 finance + 11 master/users/rules/metadata; aturan_alokasi 2, aturan_klasifikasi 11, kelompok_kategori 14. Index parent+managed, users unique partial huriaId role HURIA, sessions TTL, FinalStore revision indexes. Claim unique marker, no overwrite/drop/reset/resume otomatis; CheckOnly read-only untuk initial empty checkpoint. Config terpisah `.env.keuangan.final`; cmd/initialize-final tidak menjalankan server. Runtime readiness/auth/central-only/API S1B, cutover S2, data import dan opening reconciliation S4.

Panduan: docs/INITIALISASI_KEUANGAN_FINAL.md. Jangan mengarahkan backend lama ke final DB.
## Status pengujian dan gate

35 domain +4 subtes, 9 storage core, 8 main seed +12 subtes PASS pada module isolasi Go1.23.2 termasuk real master; race/vet lulus, coverage 83.9/78.8/92.9. Full project membutuhkan 1.25.6, adapter driver/bcrypt/live/Windows/PowerShell/CLI build belum diuji di container. TestFinalSeedMongoIntegration tersedia. PM wajib apply, full test, build ./cmd dan ./cmd/initialize-final, master/live seed test, validate-only, initialize dan CheckOnly READY sebelum S1B. No app DB, code runtime, UI, data historis, ML, Git changes pada PC PM oleh assistant. Jangan klaim generated history atau growth rule sebagai ML.

Handover: baca pengembangan.md dan perbaikan.md bagian aktif. S1B belum dimulai; tunggu log PM termasuk READY dan build initializer. Semua A-E dan S7 tetap berlaku.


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

# Addendum aktif S1A-2A

Checkpoint S1A-2A — 11 Desember 2026. Baseline awal `HKBP bimbingan terakhir.zip`: SHA256 `5091f1f856a263f5b809186468103d97af5db20acd03c622d1f9c631684a257c`. CRC ZIP luar + 3 ZIP app lulus; 357 file source/payload asli dibanding byte-per-byte dengan rekonstruksi S1A-1, 0 selisih. Patch S1A-1: SHA256 `7d4d7df9c6068ac32f307dbb0d3644061309d2bf1576e5cc1034e897cc94b7cf`, 26 path diverifikasi terhadap manifest dan diterapkan ke rekonstruksi lokal. Dokumen PG-003/addendum dipertahankan utuh. Ini rekonstruksi baseline yang telah dikonfirmasi PM, bukan snapshot langsung disk Windows PM; dry-run hash wajib jika ada edit lokal lain.

**Bukti dari PM, bukan tes container:** `go version go1.25.6 windows/amd64`; `go test -count=1 -v ./internal/domain/keuangan`: 23/23 PASS, 1.170s; `go test -count=1 ./internal/repository/keuangan -run TestFinalRulesetCannotUseLegacyStore`: ok 1.028s; `go test ./...`: semua package dengan tes ok (sebagian cached, domain 1.152s, handler/keuangan 1.027s, repository/keuangan 1.029s); `go build -o "$env:TEMP\hkbp-s1a-1.exe" ./cmd`: prompt kembali tanpa error. PM menyatakan sudah menerapkan dan meminta lanjut. Tidak ada log live MongoDB, smoke browser, dry-run atau backup pada pesan ini; jangan mengklaim pengujian tersebut. Gate penerimaan S1A-1 code/test/build dipenuhi menurut log pengguna; validasi hash target laptop tetap dilakukan oleh installer S1A-2A.

S1A-2A selesai dalam cakupan domain persetujuan/target opt-in. 35/35 domain tests (23 sebelumnya + 12 baru, 4 subtes), race, 83,9% coverage, vet lulus di Go1.23.2 isolated. Full module terhalang Go>=1.25.6; repo guard baru belum dijalankan; tidak ada perubahan DB, API, UI, ETL, data, model, GitHub. S1A-2B adalah paket persistence/initializer DB final, menunggu konfirmasi PM. `pengembangan.md` dan `perbaikan.md` memuat spesifikasi, path, panduan, batasan. Struktur folder asli dan A–E tetap; handoff role sesudah stabil; deadline 13 Desember 2026 23.59 WIB.

Rancangan aktif PG-003: 8 menu Huria, 7 menu Pusat; kategori parent/optional child, facility default OFF 100% local, ordinary 45/55; Anggaran expense-only. Pusat central-only, approve bulan penuh, target tahunan Des-Nov. S1A-2A menambah MonthlyApproval, AnnualTarget, safe DTO, lock, reopen, basis snapshot. Domain belum aktif; store lama gate. Lihat kontrak S1A-2B di pengembangan.md. Data nyata Balige dan pelengkap demo harus provenance/disclosure; DASI training ditunda dan growth bukan ML.


---

# ARSIP CHECKPOINT SEBELUMNYA (UTUH)

# Addendum aktif S1A-1 — 11 Desember 2026

Baseline `HKBP bimbingan terakhir.zip` = `HKBP1.zip` (SHA256 5091f1f856a263f5b809186468103d97af5db20acd03c622d1f9c631684a257c). PG-003 disetujui, addendum aktif ada pada root `pengembangan.md`. Paket S1A-1: implementasi domain opt-in dalam `app/backend/internal/domain/keuangan`, kategori induk/subkategori, facility ON/OFF per Huria dengan 100% lokal, ordinary 45/55, expense-only budget, interval/history, atomic commands; store lama menolak ruleset final. Tidak ada perubahan DB fisik/seed/API/UI/ETL/model. Database lama tetap aktif. Full Go test terhalang Go1.23.2 vs module1.25.6; 23/23 domain tests, race dan vet lulus, 82,6% statement coverage, 1000 property scenarios. `perbaikan.md`, manifest dan TEST_RESULTS merupakan catatan aktual. Menunggu konfirmasi PM; S1A-2 berikutnya. Pertahankan struktur asli. Paket per sprint hanya changed/new lengkap, pemecahan lagi diizinkan, tunggu konfirmasi. Handoff final 5 role setelah stabil, review dan kontribusi nyata. Deadline 13 Des 2026 23.59 WIB.

Acuan bisnis PG-003: Huria 8 menu, Pusat 7 menu dengan Kelola Pelaporan. Approval bulanan central-only dan target tahunan belum diimplementasikan. Source dan data nyata tidak boleh tertukar dengan arsip lama.

---

# ARSIP HISTORIS CTX012 DAN SEBELUMNYA (UTUH)

# CTX012 — 6 Desember 2026
Sumber: `Setup Tracking GitHub.html` (riwayat percakapan, termasuk log terminal pengguna dan audit historis) serta konfirmasi pengguna bahwa perubahan telah diterapkan. Baseline aktif yang dikonfirmasi: `HKBP3.zip` (tanpa spasi), setelah paket backend/database dan frontend terbaru; baseline sebelum perubahan di riwayat: `HKBP2(3).zip`. Arsip HKBP3.zip sendiri tidak dilampirkan dalam giliran ini; audit source historis bukan verifikasi byte ulang pada sesi ini. CTX011 dan rancangan 8 collection bukan baseline aktif lagi.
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

# HKBP Kelompok 11 — Master Context

**Checkpoint aktif CTX-007 | 4 Desember 2026 WIB.** Status terbaru di bagian CTX-007 dan blueprint diutamakan; riwayat dipertahankan.

## CTX-003 — Status role dan arah perubahan
Baseline tetap HKBP (2).zip (CTX-002). Dua role aktif yang dikenali AuthContext: `SuperAdmin` (pusat) dan `Admin` (Admin Huria). Satu MainApp, satu login, satu sidebar/navbar, satu backend dan database. Masing-masing memiliki 8 menu; 7 bersama (Dashboard, Data tabel, Visualisasi, Storytelling, Prediksi Pelean, Monitoring Setoran, Wilayah & Huria), 1 khusus (Kelola Wilayah pusat; Kelola Data Huria lokal). Detail Huria komponen bersama dengan tab berbeda. 87,5% hanya kesamaan menu, bukan persentase kode.
Dashboard/Data Tabel/Visualisasi terutama scope client; Storytelling melalui API scoped; Monitoring filter lokal serta validasi backend per Huria; hierarki global dapat dijelajah kedua role. Backend GetAll wilayah mengembalikan seluruh tree, sehingga batas UI bukan batas data. Backend memperbolehkan pusat mengubah transaksi operasional meski UI menyatakan read-only; ML lama tidak scoped. Risiko pencocokan nama/prefix dan default scope. Rincian dan baris terverifikasi di AUDIT_EVIDENCE.md.
Usulan (belum disetujui): pertahankan satu codebase, pisahkan container/page spesifik role hanya bila alur berbeda; gunakan komponen bersama, policy izin per action dan scope per ID di backend, endpoint ringkasan publik-internal vs detail lokal, tes matriks akses. Pengguna akan memberikan arahan perubahan role; jangan mengasumsikan matriks final. Tidak ada perubahan aturan bisnis, database, aplikasi, model maupun repo.

---

## Arsip CTX-002 dan CTX-001

# HKBP Kelompok 11 — Master Context

**Versi 1.1 — CTX-002 | 4 Desember 2026 WIB.** Bagian terbaru diutamakan atas status historis yang bertentangan.

## CTX-002 — Audit source terbaru, 4 Desember 2026 WIB
**Status:** audit read-only selesai dalam ruang lingkup yang disebutkan; implementasi V2 belum dimulai.
- Baseline kandidat: `HKBP (2).zip`, root `HKBP/`, branch `master`, HEAD dan origin/master lokal `b438e025528753660d141497ae178b97ffd36f2c`, merge PR #19 (Memperbaiki fitur StoryTelling). 224 blob tracked di HEAD tersedia dan cocok dengan hash Git (byte asli atau normalisasi CRLF ke LF); bukan verifikasi remote live. 41.657 entri, 276.006.729 byte terkompresi, CRC seluruh arsip OK. 230 file non-generated menurut filter audit (abaikan .git, node_modules, .venv, venv, __pycache__, dist, .pytest_cache, .vite, site-packages).
- TERVERIFIKASI: implementasi Monitoring Setoran dan Storytelling patch ada di baseline ini. Tidak perlu overlay patch lama secara buta. Perbandingan CRC file non-generated dengan ZIP dasar (12 ZIP internal, koreksi jumlah sebelumnya yang tertulis 11): 219 → 230 file, 13 tambah, 19 berbeda, 2 tidak ada lagi (BAT). Rincian di AUDIT_EVIDENCE.
- SQLite: quick_check OK, foreign_key_check nol temuan, 8 dimensi, 7 fakta; ETL 26 Nov 2026 03:29:15 UTC sumber mongo, 138.402 baris dimensi/fakta. fact_kewajiban_setoran 8.792; fact_pembayaran_alokasi 18.073. Seluruh 8.792 kewajiban berstatus BELUM_ADA_JADWAL/BELUM_DIVERIFIKASI, label NULL, layak_untuk_dataset_nyata=0, is_synthetic=0 (flag bukan bukti data resmi). Snapshot bukan MongoDB live.
- Bug Sankey kini terbukti di AdvancedCharts.jsx:44 (floor 0.001); R4 berpotensi false positive lintas periode (routers/anomaly.py:27–37; services/anomaly.py:99–107,194); filter 500 ID masih ada (loader.py:91–97). Backend masih nested (wilayah_mongo.go:96,118,133,163); jadwal manual bulanan dan default 0.55 belum sama dengan kewajiban otomatis H+3. Model Prediksi Pelean masih aktif.
- Keamanan: tiga .env dan tiga .env.example ada tetapi tidak tracked di HEAD. Isi .env tidak diperiksa/dibuka untuk audit. Password dibanding langsung di wilayah_service.go:728; perlu hashing dan audit hak akses sebelum deployment. ZIP berisi .git, .venv, node_modules; jangan bagikan arsip utuh berisi secret.
- V2: belum ditemukan importer laporan resmi, collection laporan/staging, warehouse V2, dan model risiko baru. Modul dosen asli dan database live belum tersedia. Data resmi Excel dan audit CTX-001 tetap berlaku; tidak dihitung ulang di CTX-002.
- Pengujian baru: CRC, hash tracked, quick_check/FK, AST Python 58 file, node --check 30 JS lulus. Go test terhalang Go 1.23.2 vs 1.25.6; pytest collection terhalang pymongo; Vitest dan Vite build terhalang binding native Rolldown Linux. Tidak ada pengujian end-to-end, training, migrasi, seed atau perubahan kode/DB.
- Langkah berikutnya: konfirmasi baseline lokal/remote dan lakukan smoke test Windows; konfirmasi definisi laporan dan aturan; preprocessing aman, desain V2, baru implementasi. Audit source terbaru tidak mengesahkan seluruh rubrik akademik.

---

## Arsip dokumentasi CTX-001 (historis; pertahankan informasi yang masih berlaku)

**Pembaruan:** 4 Desember 2026 WIB | **Checkpoint internal:** CTX-001 (bukan nomor issue GitHub) | **Versi dokumen:** 1.0

## Cara menggunakan
Baca ringkasan status terbaru di bawah, lalu handover historis lengkap pada lampiran. Baca `PROGRESS_TRACKER.md`, `DECISION_LOG.md`, `CHANGELOG.md`, `ROADMAP.md` dan `AUDIT_EVIDENCE.md` sebelum membuat perubahan. Apabila informasi historis berbeda dengan bukti baru, utamakan bukti terbaru yang sesuai versi kode; jangan menghapus riwayat. Seluruh file kontinuitas ini adalah versi awal yang dibuat pada sesi ini, bukan pengganti diam-diam file di repository.

## Aturan kontinuitas yang ditetapkan pengguna
Setiap pekerjaan selesai, perbarui kelima dokumen dan dokumentasi teknis lain yang benar-benar terdampak. Catat sepuluh hal: pekerjaan selesai, file ditambah/diubah/dihapus, perubahan struktur database, perubahan aturan bisnis, keputusan dan alasan, pengujian nyata, hasil dan keterbatasan, masalah terbuka, status roadmap, dan langkah selanjutnya. Pertahankan informasi lama; tandai keputusan yang digantikan beserta penggantinya dan tanggal. Jika tidak ada perubahan pada suatu aspek, tulis “tidak ada”. Bedakan TERVERIFIKASI (bukti langsung), BERDASARKAN HANDOVER, RENCANA, PERLU KONFIRMASI, TIDAK DAPAT DIAKSES. Jangan menandai tes yang belum dilakukan sebagai lulus. Simpan perubahan dokumentasi bersama patch pada akhir pekerjaan jika memungkinkan. Gunakan nomor issue/commit nyata jika tersedia.

## Titik lanjut terkini
- Proyek terintegrasi DASI/DALIS di Institut Teknologi Del; judul, anggota dan role, rubrik, serta prosedur GitHub tercantum lengkap di lampiran. Ejaan nama anggota dan rubrik asli masih perlu dicocokkan dengan sumber resmi tim.
- Arsitektur dipertahankan: React/Vite → Go/Gin → MongoDB operasional; ETL MongoDB → SQLite warehouse; FastAPI menyajikan analitik/model melalui Go. Warehouse adalah snapshot, bukan sumber transaksi kedua.
- Source yang tersedia: HKBP.zip dasar dengan 11 ZIP modul. CRC semua arsip lulus. Storytelling dasar ada; file khusus patch Monitoring Setoran dan dua fakta tambahan tidak ada pada snapshot dasar. Checkout terbaru, kedua patch dan dua PDF modul belum tersedia untuk pemeriksaan langsung. Riwayat keberhasilan patch bukan bukti integrasi di ZIP ini.
- Snapshot SQLite diperiksa dalam memori; quick_check = ok; 8 dimensi, 5 fakta, 2 tabel metadata, 1 view, 111.640 baris tabel. Bukan MongoDB live. Detail tabel dan kolom di AUDIT_EVIDENCE.md.
- Excel resmi: satu sheet, 3.871 × 146 termasuk dua header; 3.869 baris sumber, 47 bulan (Jan 2023–Nov 2026), 34 nama distrik, 858 pasangan distrik-resort, 3.868 kombinasi hierarki. Potensi 181.843 catatan long, 545.529 nominal integer, tanpa nominal negatif/kosong pada pembacaan ini. Input Rp1.684.604.166.897; Terima Rp1.681.726.437.244; selisih Rp2.877.729.653. Target raw dijumlah hanya sebagai checksum sumber, bukan target bisnis. Detail kualitas di AUDIT_EVIDENCE.md.
- Satu hierarki ganda (no 2528/2529) harus dipertahankan sampai ID resmi dikonfirmasi. Nilai nol bukan bukti tidak aktif. Selisih bukan bukti terlambat/tunggakan. Tidak ada tanggal ibadah/pembayaran dan rincian kategori pada Excel ini.
- Aturan 55% dan H+3 berasal dari laporan wawancara pengguna. Cakupan, basis, waktu efektif, hari kerja/kalender, pembulatan dan pengecualian belum dikonfirmasi. Backend menghitung kewajiban/tenggat, ML hanya prediksi risiko dari histori dan label valid.
- V2 masih rancangan: staging long, import batches, master dengan identitas/histori, database HKBP_V2 dan warehouse_v2.db terpisah. Belum ada migrasi, perubahan aplikasi, training atau penghapusan Prediksi Pelean. Pisahkan data asli/simulasi dan cegah penghitungan ganda transaksi/laporan.
- Bug Sankey dilaporkan pada patch, bukan identik dengan ZIP dasar: AdvancedCharts.jsx baris 40 menggunakan Math.min tanpa floor 0.001. R4 lintas periode masih perlu uji. Loader max_ids=500 dikonfirmasi pada source dasar.
- Langkah terdekat: fase 0 sinkronisasi baseline; fase 1 audit/preprocessing yang aman. Detail definisi data/aturan dapat dikonfirmasi paralel. Jangan melakukan implementasi sampai pengguna mengarahkan.

## Cakupan audit sesi terakhir
Pemeriksaan langsung arsip, inventaris file, beberapa fungsi inti, snapshot SQLite dan seluruh nilai nominal Excel; bukan audit manual semua baris, pengujian end-to-end, pengujian akses live, atau eksperimen ML. HTML menyimpan pembahasan handover; bukan seluruh room lama. File panduan verifikasi tambahan telah dibaca; cakupan audit yang belum lengkap (misalnya seluruh endpoint, semua domain MongoDB, fungsi tiap file, ERD final dan rubrik PDF asli) tetap terbuka. Tidak ada kode, database, Excel, repo atau dokumen asli yang diubah.

## Lampiran historis — handover 3 Desember 2026 (dipertahankan utuh)
Bagian berikut merupakan arsip informasi sebelumnya, bukan klaim bahwa semua rencana sudah diimplementasikan atau diverifikasi ulang. Ringkasan checkpoint di atas menentukan status terbaru.

# HANDOVER PROYEK HKBP KELOMPOK 11
## Konteks lengkap untuk melanjutkan pekerjaan dengan AI lain

**Pembaruan konteks:** 3 Desember 2026, WIB.  
**Status:** Sistem lama sudah berjalan pada pengujian pengguna; integrasi data resmi dan pengembangan V2 masih dalam perencanaan.  
**Cara menggunakan:** Lampirkan dokumen ini bersama source code terbaru, laporan asli (jika izin mengizinkan), dan modul dosen ke AI baru. Dokumen ini bukan pengganti source code, database live, atau aturan resmi HKBP.

## 1. Instruksi untuk AI penerus

Bertindaklah sebagai software engineer senior, data engineer, data analyst, ML engineer, dan mentor proyek mahasiswa. Baca seluruh dokumen ini dan sumber yang dilampirkan sebelum memberi rekomendasi atau mengubah kode. Ini adalah kelanjutan proyek, bukan proyek baru.

- Gunakan bahasa Indonesia yang sederhana, natural, jelas, rinci, dan bertahap. Jelaskan alasan setiap keputusan serta cara kerja sistem, bukan hanya kode.
- Ikuti modul dosen dan ketentuan proyek. Jangan mengarang data, hasil eksperimen, nomor baris, struktur file, aturan HKBP, atau keberhasilan pengujian.
- Bedakan fakta terverifikasi dari hasil audit lama, laporan pengguna, rancangan, dan asumsi yang belum dikonfirmasi. Periksa source terbaru sebelum menyebut nama fungsi atau nomor baris definitif.
- Jangan meminta pengguna mengulang informasi yang sudah ada di dokumen ini. Bila ada ketidakpastian yang benar-benar menghalangi implementasi, jelaskan secara spesifik; kerjakan bagian yang tidak terhalang terlebih dahulu.
- Saat diminta implementasi, jangan membuat ulang seluruh sistem. Pertahankan fungsi yang masih relevan. Berikan tabel sebelum/sesudah, daftar file ditambah/diubah/dihapus, kode lengkap setiap file terdampak dalam satu ZIP jika memungkinkan, dan instruksi PowerShell dari root proyek. Jalankan pengujian yang tersedia dan laporkan yang benar-benar dijalankan; jangan menjanjikan bebas error tanpa bukti.
- Jangan menghapus database lama, menjalankan seeder/reset, menimpa warehouse, atau melakukan migrasi destruktif tanpa persetujuan, backup, dan rencana rollback. Jangan commit data resmi atau rahasia tanpa izin.

## 2. Identitas proyek dan tim

- Kampus: Institut Teknologi Del, D-IV Teknologi Rekayasa Perangkat Lunak, proyek terintegrasi Data Analitik (DALIS) dan Data Science (DASI), Kelompok 11.
- Judul: **Analisis dan Visualisasi Interaktif Data Keuangan (Kolekte Minggu, Iuran Tahunan, dan Hamuliateon) Gereja HKBP Berbasis Dashboard Dinamis**.
- Repository tim terakhir diketahui: `https://github.com/krizzell/da-ds-2026-kelompok-11`. Repo milik App Engineer, bukan PM. Branch default pada screenshot lama `master`; modul meminta `main`. Periksa kondisi aktual sebelum memberi perintah Git.
- Peran: Michael Gokma Tua Hutajulu (PM), Novi Windyani Simanjuntak (Data Engineer), Octavia M. Sidabutar (Data Analyst), Elisabet/Elisabeth Putri Panggabean (ML Engineer), Krisna Putra Immanuel Lumbantoruan (App Engineer). Verifikasi ejaan nama dari README tim sebelum membuat dokumen resmi. Nama bukan keharusan untuk personalisasi.
- Pengguna utama sistem: pengurus Kantor Pusat dan pengurus wilayah/Huria sesuai hak akses. Data dipakai untuk analisis keuangan dan dukungan keputusan, bukan penetapan sanksi otomatis.

## 3. Sumber dan urutan versi

| Sumber | Fungsi |
|---|---|
| `Deskripsi_Proyek_DA_DS (3)(1).pdf` | Ketentuan dan rubrik akademik |
| `Tracking_Progress_Proyek_DA_DS(1).pdf` | Ketentuan GitHub, kontribusi, milestone |
| `HKBP.zip` | Source dasar 25 November 2026, ZIP bertingkat |
| `HKBP_UPDATE_SETORAN_KELOMPOK_11.zip` | Patch 26 November, 20 file |
| `HKBP_UPDATE_STORYTELLING_KELOMPOK_11.zip` | Patch 26 November, 15 file |
| `Laporan Pelean Per Distrik - 20261130050402 - Januari 2023 s.d November 2026.xlsx` | Laporan resmi yang diterima tim |
| `HKBP_Rekap_Hierarki_Distrik_Resort_Huria.xlsx` | Rekap master wilayah dari laporan resmi |
| `HKBP_Dashboard_Hierarki_Interaktif.html` | Prototipe offline drill-down wilayah, bukan React produksi |
| `HKBP_AUDIT_25_NOV_2026.md` | Audit sumber dasar |
| `AUDIT_MENDALAM_HKBP_DAN_BLUEPRINT_PREDIKSI_KEHADIRAN.md` | Audit dan rancangan prediksi lama |

Jika tidak ada checkout GitHub lebih baru, rekonstruksi versi dengan ekstraksi ZIP dasar lalu overlay patch Setoran dan terakhir patch Storytelling. `HKBP.zip` berisi `HKBP1/` dan arsip modul `app/analytics.zip`, `app/backend.zip`, `app/frontend.zip`, `data.zip`, `warehouse.zip`, dll. Ekstrak ke struktur logis, hindari folder rangkap. Jika checkout terbaru sudah tersedia, jadikan checkout tersebut acuan utama dan bandingkan patch; jangan menimpanya secara buta.

**Peringatan:** ZIP dasar lama mengandung `.env`, cache, dan build. Sebelum mengirim ke AI eksternal, bersihkan rahasia, JWT secret, URI berkredensial, data akun, dan data sensitif. Gunakan `.env.example` dengan placeholder; jangan sertakan data resmi jika izin HKBP tidak mengizinkan pengiriman ke pihak ketiga. File hasil ekspor sebelumnya bukan MongoDB live.

## 4. Arsitektur sistem lama

| Lapisan | Teknologi dan fungsi |
|---|---|
| Frontend | React + Vite, port 5173 |
| Backend | Go + Gin, port 8081 |
| Operasional | MongoDB lokal, DB dikonfigurasi melalui `.env` |
| Analytics | Python + FastAPI, port 8000 |
| Warehouse | SQLite `data/processed/warehouse.db` |
| ETL | Python, mengubah MongoDB menjadi dimensi dan fakta |
| ML lama | Regresi pelean, artefak `.joblib` |

MongoDB adalah sumber kebenaran operasional. SQLite adalah snapshot turunan untuk analitik, bukan sumber transaksi independen. Backend Go dan Analytics harus menggunakan instance/DB yang sama. ETL lama membaca collection `HKBP`, default CLI dapat memilih JSON; tombol refresh Storytelling secara eksplisit menjalankan `etl.run("mongo", ...)`. File JSON lama untuk seed/demo; bukan otomatis sumber runtime. `warehouse_demo.db` terpisah dan tidak boleh dianggap data resmi.

| Halaman | Sumber lama |
|---|---|
| Dashboard, Data Tabel, Visualisasi | MongoDB via Go, banyak agregasi di React |
| Storytelling A–E | MongoDB → ETL → SQLite → FastAPI → Go → React |
| Storytelling F | MongoDB via FastAPI (korelasi, pemeriksaan anomali) |
| Monitoring Setoran | MongoDB via Go |
| Wilayah & Huria, Detail Huria, Kelola Wilayah, Manajemen Data | API Go / MongoDB |
| Prediksi Pelean | Model lama dan data pendukung warehouse |

Perubahan MongoDB tidak otomatis mengubah snapshot SQLite. Refresh/ETL dibutuhkan. Laporan harus menunjukkan sumber dan waktu snapshot.

## 5. Database lama dan masalah struktural

Snapshot SQLite dari ZIP dasar berisi 8 dimensi, 5 fakta, 2 tabel metadata, 1 view. Patch menambah 2 fakta. Angka ini adalah snapshot lama, bukan jumlah record MongoDB terkini.

| Tabel | Baris snapshot dasar | Fungsi |
|---|---:|---|
| dim_distrik | 6 | Distrik |
| dim_resort | 14 | Resort |
| dim_huria | 56 | Huria, statistik profil |
| dim_waktu | 7.890 | Tanggal |
| dim_kategori | 8 | Kategori pemasukan |
| dim_jenis_pelean | 4 | Jenis pelean |
| dim_sesi | 98 | Sesi |
| dim_peruntukan | 2 | Peruntukan |
| fact_kehadiran | 7.940 | Kehadiran |
| fact_pelean | 31.760 | Rincian pelean |
| fact_pemasukan | 18.341 | Pemasukan |
| fact_alokasi | 36.682 | Alokasi |
| fact_setoran | 8.736 | Setoran |
| dq_report | 102 | Kualitas data |
| etl_run | 1 | Metadata ETL |
| v_huria (view) | 56 | Hierarki |
| fact_kewajiban_setoran (patch) | belum ada di snapshot dasar | Kewajiban per Huria-bulan |
| fact_pembayaran_alokasi (patch) | belum ada di snapshot dasar | Relasi pelunasan dan alokasi |

Total tabel dasar 111.640 baris (di luar view). JSON `backend/wilayah.json` lama mencakup 30 Huria, bukan snapshot 56 Huria; jangan menggabungkan dua sumber seolah-olah semua data unik. Sebagian besar data operasional lama adalah simulasi. Snapshot warehouse yang terlihat di browser setelah patch memiliki 8 dimensi dan 7 fakta, tetapi DB live tidak tersedia langsung untuk AI.

MongoDB lama memiliki collection `HKBP` berisi satu dokumen pusat dengan array Distrik → Resort → Huria → sesi/pemasukan/alokasi/setoran. Source juga sudah memiliki master `distrik`, `resort`, `huria` terpisah, dan mekanisme sinkronisasi tree. Belum tentu semua collection transaksi terpisah terisi live. `FindHuria()` lama bergantung pada `FindAll()`, `SaveAll()` mengelola satu dokumen pusat. Hindari memperbesar satu dokumen hingga batas BSON 16 MiB; ukur ukuran aktual, jangan mengklaim telah melampaui batas jika belum diukur. Frontend lama sering memuat keseluruhan tree dan melakukan filter lokal. V2 harus menggunakan query langsung, referensi ID, indeks, pagination, dan agregasi server-side.

## 6. Riwayat perubahan yang sudah dikerjakan

### 25 November: audit dan struktur

Source dasar sudah mencakup ekspor XLSX frontend, filter organisasi, React/Go/FastAPI. Audit lama menemukan `.env` dalam ZIP, launcher BAT dengan path hardcoded, dokumentasi README/link repository yang perlu dirapikan, dan dependensi Python yang perlu diperiksa. Jangan menganggap seluruh test telah lulus.

### 26 November: Monitoring Setoran

Patch menambah jadwal tenggat manual per Huria/periode, status belum jatuh tempo/terlambat/lunas, pelunasan sebagian, pembatasan data sintetis, schema warehouse, endpoint dan UI Monitoring Setoran. `fact_kewajiban_setoran` memiliki PK `(huria_key, periode)`; `fact_pembayaran_alokasi` menyimpan rincian pembayaran per alokasi.

Pengguna berhasil menjalankan `scripts/bangun_warehouse_demo.ps1` setelah `Set-ExecutionPolicy -Scope Process -ExecutionPolicy Bypass`. Output demo: 120 jadwal sintetis pada 12 Huria; 30 Huria pada keseluruhan warehouse demo, 120 kewajiban, 924 rincian pembayaran alokasi. Skrip `verifikasi_kewajiban_demo.py` melaporkan PASS 7 skenario. Ini hasil uji demo, bukan performa data resmi. Halaman Monitoring Setoran berhasil tampil. Tenggat pada data utama waktu itu belum terverifikasi.

### 26 November: Storytelling

Filter hierarki, tahun, bulan, kategori dirapikan. KPI: pemasukan, kewajiban pusat, sisa, ketepatan waktu terverifikasi. Bagian A tren pemasukan/pelunasan; B Sankey; C heatmap; D small multiples; E temuan/tindak lanjut; F anomali dan korelasi. Metadata sumber dan kesegaran data. Screenshot pengguna menunjukkan 56 Huria, 560 kewajiban tahun 2026, 56 belum lunas, ETL melaporkan 138.402 baris tabel, sumber mongo. Ini bukti tampilan lama, bukan validasi semua transaksi.

**Bug terbuka:**
- `app/frontend/src/components/charts/AdvancedCharts.jsx`, `SankeyChart`: faktor skala `Math.max(0.001, ...)` menyebabkan tinggi node melampaui kanvas untuk nominal miliaran. Perbaiki skala proporsional tanpa floor tersebut, uji node/aliran/label/zero/Top N; perbaikan belum dikirim dalam patch lanjutan.
- `app/analytics/app/services/anomaly.py` dan `app/data/loader.py`: R4 dapat menghasilkan false positive ketika alokasi asal tahun sebelumnya tidak dimuat tetapi pembayaran masuk periode filter. Screenshot 548 temuan; jangan menganggap semuanya rusak. Validasi ID terhadap referensi yang relevan lintas periode, baru filter hasil.
- Korelasi screenshot Pearson 0,999994; Spearman 0,997474; 41 periode. Sangat tinggi, mungkin akibat generator simulasi; bukan kesimpulan tentang HKBP nyata atau sebab-akibat.
- Oktober 2026 pada data lama berpotensi parsial. Perjelas metadata periode dan kelengkapan; sumbu Y grafik tren, legenda heatmap, ekspor anomali, dan waktu WIB juga dapat diperbaiki.
- Loader analitik lama pernah diaudit dengan batas 500 ID Huria; jangan sekadar menaikkan batas. Gunakan filter wilayah di server.

**Prediksi Pelean lama:** rencana dihapus karena dosen mempertanyakan manfaat. Pada screenshot terakhir menu masih ada. Jangan menganggap sudah dihapus. Hapus hanya jalur khusus model pelean, bukan ETL/FastAPI/analisis pelean historis. Tidak ada training baru yang telah selesai.

## 7. Data resmi: hasil audit ulang 3 Desember 2026

Satu sheet `Laporan Pelean Per Distrik`. Dua baris header. Kolom tetap: `No`, `Distrik`, `Resort`, `Huria`, `Keterangan`. Tiap bulan memiliki `Total Input`, `Total Terima`, `Target`. Periode Januari 2023 sampai November 2026.

| Pemeriksaan | Hasil |
|---|---:|
| Baris fisik termasuk header | 3.871 |
| Baris data | 3.869 |
| Kolom | 146 |
| Nama Distrik/persiapan Distrik | 34 |
| Kombinasi Distrik-Resort | 858 |
| Kombinasi Distrik-Resort-Huria unik | 3.868 |
| Periode bulanan | 47 |
| Catatan setelah unpivot (sebelum validasi) | 181.843 |
| Sel nominal | 545.529 |
| Keterangan tidak kosong (perpindahan menurut audit sebelumnya) | 96 |
| Total Input nol | 13.898 |
| Total Terima nol | 14.158 |
| Target nol | 5.839 |
| Semua nominal nol | 5.310 |
| Catatan Input > Terima | 2.823 |
| Total Input mentah | Rp1.684.604.166.897 |
| Total Terima mentah | Rp1.681.726.437.244 |
| Selisih mentah | Rp2.877.729.653 |

Jumlah baris adalah catatan sumber, tidak otomatis jumlah gereja aktif unik. Ada Pos Pelayanan dan catatan perubahan wilayah. Nama Resort/Huria tidak unik secara global. Satu kombinasi hierarki ganda: Distrik XXI Banten, Resort HKBP Tangerang Kota, Huria HKBP Jayanti (Parm), nomor laporan 2528/2529. Nominal berbeda; pertahankan keduanya dalam staging, konfirmasi ID resmi. Jangan deduplikasi berdasarkan nama.

Audit sebelumnya menemukan target yang berulang antarbulan dan nilai nol yang tidak diketahui maknanya. Jangan menjumlah target tahunan yang berulang setiap bulan. Jangan menyimpulkan nol berarti tidak aktif, atau selisih berarti tunggakan/keterlambatan. Arti `Total Input` dan `Total Terima` belum didefinisikan resmi dalam percakapan. Tidak diketahui apakah Input adalah pelean bruto atau nilai setoran yang sudah dihitung. Keterangan perpindahan di laporan unit gereja tidak otomatis berarti perpindahan individu jemaat.

**Tidak terdapat dalam laporan ini:** tanggal ibadah, jumlah hadir, jumlah jiwa/KK, transaksi individual, rincian kategori Kolekte Minggu/Iuran Tahunan/Hamuliateon, rincian alokasi, tanggal pembayaran, rincian pelunasan, tenggat aktual, data pembangunan. Judul tiga kategori perlu dukungan rincian data atau persetujuan penyesuaian judul. Jangan mengarang kolom tersebut.

## 8. Keputusan desain V2 yang diusulkan

Tidak meniru bentuk Excel wide (3 kolom baru setiap bulan). Lakukan unpivot ke long format: satu catatan sumber unit gereja per bulan per batch. 3.869 × 47 = 181.843 catatan sebelum validasi. Nominal integer 64-bit rupiah, bukan float. Periode YYYY-MM. Tambah batch, nomor laporan, baris Excel, nama asli, status validasi, dan referensi master. Jangan membuang data mentah; buat proses impor idempotent dan rekonsiliasi. `No` adalah nomor urut laporan, bukan ID permanen Huria. ID sementara dapat digunakan jika ditandai dan tidak menggantikan ID resmi.

### MongoDB V2 (usulan, belum diimplementasikan)

| Collection | Rencana |
|---|---|
| distrik, resort, huria | Gunakan kembali master terpisah; tambah identitas resmi/sumber/validasi, atribut profil nullable |
| HKBP (nested) | Arsipkan sebagai legacy, tidak jadi jalur utama V2 |
| staging_laporan_pelean | Data mentah long, pertahankan baris ganda |
| laporan_pelean_bulanan | Laporan tervalidasi, IdHuria (jika terpetakan), IdResortLaporan, IdDistrikLaporan, Periode, TotalInput, TotalTerima, TargetRaw, IdImportBatch, NoLaporan, BarisExcel |
| import_batches | Checksum, nama sumber/sheet, waktu, jumlah record, hasil validasi, versi impor |
| riwayat_perubahan_wilayah | Tanggal efektif, induk lama/baru setelah konfirmasi; catatan asli tetap ada |
| sesi_ibadah, kategori_pemasukan, pemasukan_jemaat, alokasi_transaksi | Pertahankan kemampuan transaksi operasional; jangan isi dari laporan bulanan palsu |
| aturan_setoran | Aturan persentase, basis, kategori, tenggat, jenis hari, versi/tanggal berlaku, sumber, pengecualian |
| kewajiban_setoran | Grain per ibadah/kelompok alokasi bertenggat sama, ID kewajiban dan aturan |
| setoran_pusat, rincian_setoran_pusat | Pembayaran aktual dan relasi ke kewajiban; dukung parsial |
| statistik_jemaat | Riwayat agregat jiwa/KK jika diperoleh |
| pembangunan_gereja, bantuan_pembangunan, perpindahan_jemaat_agregat | Opsional, tunggu data dan definisi resmi |
| users | Pertahankan autentikasi; pemetaan cakupan wilayah dan password hashing |

Gunakan database development terpisah `HKBP_V2` dan `warehouse_v2.db`, backup legacy. Indeks pada ID/induk/periode; unique staging (batch, baris sumber, periode). Unique Huria+periode baru boleh diterapkan setelah grain bisnis dan identitas terverifikasi. Simpan wilayah sebagaimana dilaporkan agar perpindahan tidak memindahkan histori keuangan lama secara keliru. Gunakan versi impor aktif agar impor ulang tidak menggandakan agregat. Jangan mencampur laporan resmi dengan simulasi. Jangan menjumlah laporan historis dengan transaksi yang merepresentasikan nominal sama; tentukan periode cutover dan rekonsiliasi sumber.

### SQLite dan ETL

Pertahankan star/snowflake warehouse. `dim_distrik`, `dim_resort`, `dim_huria` disesuaikan; `dim_waktu` untuk tanggal asli, tambah `dim_periode` untuk laporan bulanan. Pertahankan dimensi kategori, sesi, jenis pelean dan peruntukan untuk dataset yang sesuai. Tambah `fact_laporan_pelean_bulanan`; fakta lama tidak dipaksa terisi oleh laporan bulanan. Ubah grain `fact_kewajiban_setoran` menjadi ID kewajiban, revisi FK pembayaran; agregasi per bulan dibuat lewat query. `dq_report` dan `etl_run` ditambah metadata batch/sumber/versi. Pipeline Excel → staging/validasi → MongoDB → ETL → SQLite → API/analitik. Audit jumlah baris dan nominal sebelum/sesudah, log koreksi, cek FK, dan uji impor ulang.

## 9. Aturan setoran baru dari wawancara (laporan pengguna)

Pengguna menyampaikan pihak Kantor Pusat mengatakan **setoran pusat 55% dan tenggat maksimal 3 hari setelah ibadah; Minggu → Rabu**. Ini dasar kebutuhan bisnis, bukan hasil verifikasi dokumen resmi. Yang belum pasti: kategori yang tercakup, dasar nominal bruto/neto, peruntukan sisa 45%, periode mulai berlaku, hari kalender/hari kerja, jam batas, hari libur, waktu setor yang diakui (transfer/terima/validasi), penggabungan sesi, pengecualian, aturan pembulatan, koreksi/pembatalan transaksi dan sanksi.

**Tenggat bukan prediksi ML.** Backend menghitung kewajiban = basis pelean yang memenuhi aturan × 55%, dan tanggal jatuh tempo = tanggal ibadah + 3 hari sesuai versi aturan. Jangan mengalikan 55% ke Total Input bulanan jika belum diketahui bahwa itu basis yang benar. Jangan menerapkan aturan secara retroaktif tanpa konfirmasi periode berlaku.

Contoh ilustrasi: ibadah Minggu 29 November 2026, pelean yang memenuhi aturan Rp10 juta, kewajiban Rp5,5 juta, batas Rabu 2 Desember 2026. Jika asumsi hari kalender dan batas akhir hari WIB benar, sisa setelah akhir Rabu dinilai lewat tenggat. Simpan ID kewajiban, tanggal ibadah, sumber alokasi, versi aturan, nominal, tenggat, pembayaran kumulatif, waktu pelunasan. Jika 2 pembayaran Rp2 juta dan Rp3,5 juta, status lunas terjadi pada pembayaran yang membuat kumulatif mencapai Rp5,5 juta. Status dihitung pada `as_of`, jangan hanya mengandalkan field status statis. Gunakan integer/decimal yang aman dan pembulatan yang disepakati.

**Alur CRUD/import transaksi:** validasi input → baca aturan yang berlaku → buat alokasi dan kewajiban otomatis dalam satu operasi konsisten/idempotent → catat pembayaran dengan referensi kewajiban → hitung status dan riwayat → ETL. Hindari pembuatan kewajiban ganda jika sesi juga memicu pemasukan. Pembayaran, edit, delete, reversal harus memiliki aturan koreksi/audit. Jika data masuk lewat impor laporan bulanan, tidak boleh dibuat kewajiban per ibadah fiktif.

Kode lama `AddPemasukan()` punya default 0.55 apabila input persentase tidak valid, bukan aturan wajib berdasarkan kategori. `AddSesiIbadah()` belum otomatis membentuk tenggat H+3. Patch jadwal manual ber-grain Huria-bulan; empat ibadah dalam satu bulan bisa memiliki tenggat berbeda, termasuk lintas bulan. Refactor ke ID kewajiban individual atau kelompok kewajiban bertenggat sama.

## 10. Cakupan akademik yang wajib dipenuhi

Mengacu pada PDF Deskripsi Proyek, bagian 3.3, 4.1–4.3 dan 7.1 (diperiksa kembali).

- Data tabular bukan Kaggle/klasik; minimum 500 baris data primer atau 5.000 data publik, ≥10 atribut numerik/kategorikal, minimal dimensi waktu/wilayah/hierarki, target klasifikasi/regresi, izin dan anonimisasi. Banyak kolom wide yang berulang tidak otomatis memenuhi kualitas fitur ML; validasi dengan dosen bahwa atribut long dan fitur bermakna memenuhi ketentuan. Data harus melalui pemeriksaan kualitas; jangan sengaja mengotori data.
- DALIS: data dictionary, sumber/izin, kualitas sebelum-sesudah (completeness, validity, consistency, uniqueness), EDA statistik/distribusi/korelasi/outlier, minimal 5 temuan tertulis; warehouse star/snowflake minimal 1 fakta dan 3 dimensi, ETL reproducible. Minimal 10 visualisasi dengan minimal 5 jenis visual lanjutan, filter global, drill-down, cross-filter, tooltip, minimal 4 KPI dengan pembanding, satu halaman storytelling dan desain responsif.
- DASI: problem framing, target, baseline, minimal 3 algoritma termasuk Linear/Logistic Regression dan model lanjutan (Random Forest/XGBoost/LightGBM atau sesuai modul), tuning tercatat, train/validation/test atau CV tanpa leakage, metrik sesuai tugas, error analysis, deployment model yang menerima input baru, model card 1 halaman. Clustering hanya pendukung, bukan tugas ML utama. Model dan dashboard gunakan warehouse yang sama sesuai rancangan modul.

| Rubrik DALIS | Bobot |
|---|---:|
| A1 Proposal/pertanyaan/KPI | 10% |
| A2 Pengumpulan/kualitas/dokumentasi | 10% |
| A3 Warehouse/ETL | 20% |
| A4 Visualisasi advance/dashboard | 30% |
| A5 Storytelling/insight | 15% |
| A6 Manajemen/kolaborasi/presentasi | 15% |

| Rubrik DASI | Bobot |
|---|---:|
| S1 Problem framing/eksperimen | 10% |
| S2 Preprocessing/feature engineering | 15% |
| S3 ≥3 algoritma/tuning | 25% |
| S4 Evaluasi/validasi | 15% |
| S5 Error analysis/pemilihan model | 10% |
| S6 Deployment/integrasi | 15% |
| S7 Reproducibility/kode/model card | 10% |

EDA secara formal tercantum sebagai fondasi Data Analitik, juga mendukung Data Science. Preprocessing tetap diperlukan walau data bersih: transformasi grain, penggabungan, fitur, encoding/scaling sesuai algoritma, pemisahan data.

## 11. EDA dan ML dari data lama versus data resmi

### Hasil bimbingan dosen (catatan pengguna)

Analisis/prediksi kehadiran minggu berikutnya; hubungan jumlah umat/jiwa dengan pelean; tren tiap Huria/Resort/Distrik; prediksi terlambat setor; kriteria alokasi/bantuan dan histori pembangunan; status/prosedur perpindahan gereja; pencatatan/sanksi/prosedur. Jangan mengumpulkan gaji atau data pribadi sensitif. Isi rekaman suara dalam screenshot tidak diketahui.

### Data lama (simulasi): pekerjaan eksploratif

1. Distribusi hadir dan pelean (mean, median, kuartil, standar deviasi, histogram).
2. Hubungan hadir–pelean, jiwa–pelean, KK–pemasukan (Pearson/Spearman, scatter; statistik jiwa/KK harus sepadan waktunya; bukan kausalitas).
3. Tren Huria, Resort, Distrik (MoM/YoY, rolling average, periode sebanding), pola hari besar dan sesi jika tersedia.
4. Kontribusi kategori, rasio alokasi, histori pelunasan, IQR outlier per grup sebanding. Outlier bukan otomatis salah; IQR=Q3−Q1, batas Q1−1,5 IQR dan Q3+1,5 IQR.
5. K-Means pendukung (rata-rata hadir/pemasukan, variasi, rasio, jiwa/KK jika sesuai waktu); standardisasi, Elbow/Silhouette, interpretasi kelompok tanpa stigma.
6. Prediksi kehadiran: audit lama mencatat 4.480 rekap triwulan 2005–2024, 672 rekap bulanan 2025, 2.788 sesi 2026; 41 minggu × 56 Huria = 2.296 catatan Huria-minggu setelah agregasi. Gunakan hanya grain mingguan untuk eksperimen; jangan pecah rekap lama menjadi minggu palsu. Total hadir lintas sesi bukan individu unik. Lag/rolling, kalender yang diketahui sebelumnya; Linear Regression, Random Forest, Gradient Boosting; banding baseline minggu terakhir; MAE, RMSE, R², MAPE bila denominator valid. Belum ada hasil model baru, dan data simulasi tidak mendukung klaim HKBP nyata.

### Data resmi saat ini: bisa langsung dikerjakan

- Preprocessing wide-to-long, data dictionary, audit nominal/identitas/nilai nol/perpindahan, rekonsiliasi, status kelengkapan.
- EDA statistik Input/Terima, distribusi dan outlier, korelasi Input–Terima, tren bulanan/musiman, kontribusi wilayah, MoM/YoY, stabilitas, frekuensi/nominal selisih, konsentrasi, clustering pendukung. Target hanya dianalisis setelah definisi periode dikonfirmasi. Tahun 2026 baru Jan–Nov, bandingkan periode setara.
- Feature engineering: selisih = Input−Terima; rasio Terima/Input jika Input>0; fitur waktu; lag 1/3 bulan; rolling mean 3/6 bulan, std, growth, frekuensi selisih historis. Hitung per identitas valid atau ID baris sumber sementara yang terdokumentasi. Hindari leakage dan data revisi yang belum diketahui pada waktu prediksi.
- Kandidat ML alternatif: klasifikasi risiko **selisih Input–Terima bulan berikutnya**, bukan keterlambatan. Label 1 jika Input>Terima, 0 jika sama dan data lengkap. 2.823/181.843 (~1,55%) positif sebelum validasi; baseline mayoritas bisa sekitar 98,45% accuracy tanpa mendeteksi satu pun positif. Ukur precision, recall, F1, PR-AUC, ROC-AUC, confusion matrix. Temporal split 2023–24 train, 2025 val, 2026 test adalah usulan, bukan hasil eksperimen. Logistic Regression, Random Forest, XGBoost/Gradient Boosting; tuning pada train/validation, class weights/threshold; resampling hanya train. Cek periode ditutup dan snapshot as-of; definisi selisih perlu konfirmasi agar target bermanfaat. Alternatif lain regresi nominal selisih atau perubahan penerimaan, bukan fokus utama yang disepakati.

### Kandidat utama DASI setelah data tambahan: prediksi risiko keterlambatan setoran

Aturan H+3 dipakai untuk membentuk ground truth dari histori asli, bukan diprediksi model. Label 0 jika lunas tepat waktu; 1 jika masih bersisa saat akhir tenggat; null jika belum bisa diamati atau data tidak lengkap. Lunas setelah tenggat tetap label 1. Pilih titik prediksi konsisten, misalnya segera setelah ibadah tercatat; fitur hanya informasi tersedia pada titik itu. Gunakan nominal kewajiban, histori keterlambatan yang sudah diketahui, rasio pelunasan sebelumnya, saldo kewajiban terdahulu saat prediksi, tren pemasukan, kalender. Jangan memakai pembayaran/label masa depan atau pelunasan akhir kewajiban target. Banding Logistic Regression, Random Forest, Gradient Boosting/XGBoost, baseline mayoritas/histori; split waktu, evaluasi imbalance, error analysis, kalibrasi bila menyajikan probabilitas. Deployment lewat FastAPI, Go, React; model card, reproducibility.

**Belum layak dilatih dari Excel saat ini:** tidak ada tanggal ibadah, pembayaran atau detail pelunasan. Aturan H+3 saja tidak menciptakan histori label. Jangan membagi nominal bulanan menjadi minggu fiktif. Jika data rinci tidak diperoleh, pilih alternatif DASI berbasis selisih dengan persetujuan dosen. Prediksi kehadiran perlu histori mingguan asli, hubungan jumlah jiwa perlu statistik historis, pembangunan perlu data pengajuan/biaya/keputusan.

## 12. Rencana perubahan halaman

| Halaman | Lama | V2 yang diusulkan |
|---|---|---|
| Dashboard | Pemasukan/alokasi/hadir | Input, Terima, selisih, KPI pembanding; target jika jelas; rekap operasional terpisah |
| Data Tabel | Transaksi individual | Laporan bulanan server-side, pagination, filter/ekspor; tab transaksi operasional terpisah |
| Visualisasi | Grafik data simulasi | Tren, treemap, heatmap, box/violin, small multiples, scatter, Sankey hierarki, dll |
| Storytelling A | Pemasukan/pelunasan | Input vs Terima per bulan |
| Storytelling B | Wilayah→kategori→peruntukan | Distribusi nominal Distrik→Resort→Huria (bukan aliran transfer) |
| Storytelling C/D | Heatmap/tren lama | Heatmap dan tren resmi |
| Storytelling E/F | Insight kewajiban/anomali/korelasi | Temuan rekonsiliasi, tren, kualitas laporan; korelasi jiwa setelah data ada |
| Wilayah & Huria | 56 Huria lama | Drill-down seluruh cakupan laporan, daftar server-side, status identitas |
| Detail Huria | Profil, ibadah, pemasukan, lunggu, warta | Profil dan histori bulanan, histori wilayah, tab transaksi sesuai data |
| Kelola Wilayah/Manajemen Data | CRUD tree | CRUD master/riwayat wilayah, impor dan validasi, input transaksi rinci |
| Monitoring Setoran | Jadwal manual bulanan | H+3 otomatis per kewajiban; jangan samakan dengan selisih bulanan |
| Prediksi Pelean | Model regresi lama | Hapus secara terkontrol; jangan hapus pipeline analitik umum |
| EDA/Clustering | Analisis terbatas | Notebook dan ringkasan website, opsional tab terpisah |
| Prediksi baru | Belum ada | Risiko keterlambatan jika data cukup, alternatif risiko selisih |

DALIS: minimal 4 KPI dengan pembanding valid (misal Input, Terima, selisih, proporsi catatan berselisih; bukan target belum jelas), 10 visual dan 5 jenis lanjutan yang bermakna. Jangan mengada-adakan peta koordinat/kategori/peruntukan jika tidak tersedia. EDA dan training tidak harus menjadi halaman terpisah; notebook adalah artefak utama eksperimen, website menyajikan hasil yang relevan.

## 13. Peta file yang terdampak (acuan versi lama, periksa ulang)

| Lokasi | Bagian / rencana |
|---|---|
| app/backend/internal/domain/{distrik,resort,huria,wilayah}.go | Model master, identitas, sesi, jadwal, kewajiban, relasi |
| app/backend/internal/repository/wilayah_mongo.go | FindAll/SaveAll/FindHuria/UpdateHuria; hilangkan ketergantungan tree |
| app/backend/internal/repository/wilayah_sync.go, wilayah_bootstrap.go | Sinkronisasi/bootstrapping legacy |
| app/backend/internal/repository/{distrik,resort,huria}_mongo.go | Query master dan indeks, cascade yang menjaga histori |
| app/backend/internal/service/{distrik,resort,huria}_service.go | Validasi master dan penghapusan |
| app/backend/internal/service/wilayah_service.go | AddPemasukan (audit lama ~104–125), AddSesiIbadah (~236–265), AddSetoranPusat (~429 dst) |
| app/backend/internal/service/kewajiban_setoran.go | Ringkasan kewajiban dan UpsertJadwalSetoran, grain H+3 |
| app/backend/internal/handler/kewajiban_setoran.go | Endpoint monitoring |
| app/backend/internal/handler/analytics_handler.go | Proxy, scope, hapus ML lama saja |
| app/backend/internal/router/router.go | Route CRUD, analitik, ML, V2 |
| app/backend/cmd/migrate/main.go | Migrasi/index; periksa unique nama Huria |
| app/backend/cmd/main.go, internal/config/config.go | Inisialisasi dan konfigurasi |
| app/analytics/etl/build_warehouse.py | load_documents/extract/assess/clean/load/run; ubah collection dan grain |
| app/analytics/etl/kewajiban.py | Kewajiban, label, pembayaran |
| app/analytics/etl/eda.py | Analisis baru |
| app/analytics/app/data/loader.py | Nested loader dan filter scope |
| app/analytics/app/warehouse/queries.py | Query KPI/tren/kategori/kewajiban/aliran |
| app/analytics/app/routers/dw.py | Refresh MongoDB dan query; hapus opsi latih model pelean |
| app/analytics/app/services/anomaly.py, correlation.py | Perbaiki R4, analisis sesuai data |
| app/analytics/app/config.py, app/warehouse/db.py | Warehouse dan DB V2 |
| warehouse/schema.sql | DDL, dim/fact, metadata, FK/index |
| app/frontend/src/App.jsx | Global state, routing, fetch, props |
| app/frontend/src/components/Sidebar.jsx, Navbar.jsx | Menu, scope, hapus menu ML lama |
| app/frontend/src/pages/{DashboardPage,DataTabelPage,StudioVisualisasiPage,StorytellingPage}.jsx | KPI, filter, grafik, data laporan |
| app/frontend/src/pages/{WilayahLevelPage,HuriaDetailPage,KelolaWilayahPage,ManajemenDataPage}.jsx | Drill-down, profil, CRUD |
| app/frontend/src/pages/MonitoringSetoranPage.jsx | Kewajiban per ibadah, status, pembayaran |
| app/frontend/src/api/{wilayahApi,analyticsApi,wilayahExplorerApi,masterWilayahApi,organisasiApi}.js | Kontrak API, scope, pagination |
| app/frontend/src/hooks/{useWilayahExplorer,useOrganisasiFilter}.js | State hierarki |
| app/frontend/src/components/{OrganisasiFilterBar,FilterControls}.jsx | Filter global |
| app/frontend/src/lib/storytelling.js | Agregasi dan insight |
| app/frontend/src/components/charts/AdvancedCharts.jsx | Bug Sankey |
| app/frontend/src/utils/excelExporter.js | Ekspor laporan filter penuh |
| app/analytics/app/ml/ | Dataset/features/train/predict baru setelah target disepakati |
| docs/, notebooks/, reports/, warehouse/ERD.md, README.md | Dokumentasi, EDA, ERD, model card, laporan kualitas |

File baru yang diusulkan: `internal/domain/laporan_pelean.go`, repository/service/handler laporan bulanan, `app/analytics/etl/import_laporan_pelean.py`, schema dan migrasi V2, API laporan V2, test terkait. Nama file ini belum pasti/ada. API yang mungkin: GET `/api/v2/laporan-pelean`, `/ringkasan`, `/tren`, `/ranking`, `/selisih`, `/api/v2/huria/:id/laporan-pelean`; desain kontrak dan cakupan dulu.

### Penghapusan model pelean (belum dikerjakan)

Periksa `app/frontend/src/pages/ModelPrediksiPage.jsx`, App.jsx, Sidebar.jsx, `api/analyticsApi.js`, Go router dan analytics handler, `app/analytics/app/main.py`, `app/analytics/app/routers/ml.py`, `app/analytics/app/ml/{dataset,train,predict}.py`, `app/analytics/start.sh`, `app/analytics/app/routers/dw.py` (opsi `latih`), `models/model.joblib`, `models/metrics.json`, `models/MODEL_CARD.md`, test ML, `scripts/verifikasi_struktur.py`, README. Arsipkan model lama, jangan hapus test warehouse/endpoint umum. Periksa forecast lain yang mungkin masih terpakai, termasuk PythonAnalyticsPanel. Setelah cleanup lakukan pencarian referensi, test/build, dan uji refresh ETL.

## 14. Data tambahan yang diminta ke HKBP

Prioritas: kamus Total Input/Terima/Target; ID resmi wilayah; rincian tiga kategori sesuai judul; tanggal ibadah dan nominal per kategori; tanggal pembayaran diakui, nominal dan relasi kewajiban; dokumen aturan 55%/H+3, periode berlaku/pengecualian; status penutupan laporan dan histori revisi. Kemudian kehadiran mingguan, histori jiwa dan KK, agregat perpindahan jemaat dan prosedur, histori/rencana pembangunan, kriteria bantuan, anggaran dan realisasi nonsensitif. Jangan meminta identitas individu atau gaji. Data yang belum diperoleh tetap dicatat sebagai keterbatasan.

## 15. Urutan pengerjaan yang harus dilanjutkan

| Fase | Deliverable dan syarat selesai |
|---|---|
| 0. Sinkronisasi sumber | Source terbaru, cek git status, branch, versi patch, konfigurasi tanpa membocorkan secret, backup |
| 1. Audit data | Kamus kolom, audit kualitas, raw immutable, daftar ketidakpastian, hasil unpivot dapat direproduksi |
| 2. Desain V2 | ERD, grain, identitas, skema MongoDB/SQLite, kontrak API, rekonsiliasi, aturan H+3 dan test cases |
| 3. Impor MongoDB | HKBP_V2 terpisah, staging dan mapping, indeks, idempotensi dan rollback |
| 4. ETL | warehouse_v2.db, SQL fakta/dimensi, DQ dan rekonsiliasi dengan sumber |
| 5. Backend | Repository/service/handler, pagination, scope, CRUD setoran otomatis, uji integrasi |
| 6. Frontend | Perbarui halaman/visual, drill-down, metadata, ekspor, perbaiki Sankey, uji responsive |
| 7. DASI | Notebook EDA, fitur, konfirmasi target, 3 model, tuning, evaluasi, deployment, model card |
| 8. QA dan dokumentasi | Pengujian lintas lapisan, data reconciliation, security, performa, user acceptance, README/ERD/paper/weekly reports |

Gate kualitas: jumlah 181.843 hasil unpivot dan total mentah Input/Terima harus cocok sebelum koreksi; semua perubahan tercatat. Jangan klaim KPI final sebelum validasi identitas/definisi. Tidak ada kode migrasi V2 atau training baru yang dilakukan dalam percakapan terakhir. **Langkah paling dekat adalah menyepakati rencana scope dan data model, lalu kerjakan fase audit/preprocessing yang aman.** Jika pengguna meminta langsung implementasi, mulai dari bagian yang dipilih, bukan semua fase sekaligus.

## 16. Menjalankan sistem lama di Windows

Root terakhir: `D:\Semester 5\WEEK 6\Proyek\HKBP`. Sesuaikan dengan checkout aktual. Jika sudah pull melalui GitHub Desktop, tidak perlu pull lagi tanpa alasan. Periksa `git status`, `git branch --show-current`, `git remote -v`, `git log -1 --oneline`. Cek `Test-Path .\app\analytics\.venv\Scripts\python.exe`; dari root gunakan path tersebut, bukan dari dalam `app\analytics` dengan prefix root berulang. Gunakan `py -0p` untuk versi Python yang benar; jangan menghapus venv tanpa alasan.

Terminal terpisah dari root:

```powershell
Set-ExecutionPolicy -Scope Process -ExecutionPolicy Bypass
.\scripts\start_analytics.ps1
```

```powershell
Set-ExecutionPolicy -Scope Process -ExecutionPolicy Bypass
.\scripts\start_backend.ps1
```

```powershell
Set-ExecutionPolicy -Scope Process -ExecutionPolicy Bypass
.\scripts\start_frontend.ps1
```

Jika skrip belum ada atau dependensi belum siap, dari masing-masing folder: frontend `npm ci`, `npm test`, `npm run build`, `npm run dev`; backend `go mod download`, `go test ./...`, `go run ./cmd`; analytics gunakan interpreter `.venv\Scripts\python.exe -m pip install -r requirements.txt` dan `-m uvicorn app.main:app --host 127.0.0.1 --port 8000 --reload`, tes pytest sesuai dependensi. Periksa versi Go/Python/Node sesuai repo terbaru. Health: `Invoke-RestMethod http://127.0.0.1:8000/health`, `Invoke-RestMethod http://localhost:8081/api/health`. MongoDB `Test-NetConnection 127.0.0.1 -Port 27017`. Jangan menjalankan BAT hardcoded atau kill semua node/go. Jangan rebuild warehouse utama sebelum memastikan sumber mongo dan backup. Periksa kesamaan nama DB pada backend dan analytics tanpa menampilkan secret.

## 17. Alur GitHub sesuai modul tracking

Satu repo privat tim, semua akun pribadi, issue dengan assignee/label/milestone, branch per tugas, Conventional Commits + nomor issue, PR `Closes #<nomor aktual>`, minimal satu review sebelum merge, jangan direct push ke default. Label DA, DS, Jurnal, Bug, Docs; board Backlog/To Do/In Progress/Review/Done; milestone CP1–CP5. Minimal dua commit bermakna per anggota per minggu sejak M3, minimal satu review per minggu, minimum 6 merged PR per anggota lintas DA/DS, kontribusi minimal 15% commit dan aktif minimal 10 dari 13 minggu M3–M15. Tag checkpoint sesuai tracking dan weekly report minggu-01 sampai minggu-14. Modul Deskripsi punya timeline 13 minggu, Tracking menggunakan rentang 15 minggu; konfirmasi ke dosen jika perlu. Struktur wajib root `data/`, `etl/`, `warehouse/`, `notebooks/`, `models/`, `app/`, `paper/`, `reports/weekly/`, `docs/`, README. Cek nomor issue asli, jangan gunakan nomor contoh sebagai nomor nyata. Jangan push rahasia/data resmi tanpa izin.

## 18. Kriteria jawaban AI berikutnya

Pertama, ringkas pemahamanmu atas konteks, beri status yang sudah selesai/belum, identifikasi sumber yang benar-benar berhasil dibuka dan versi kode yang digunakan. Setelah itu tanggapi instruksi terbaru pengguna. Jika belum ada instruksi spesifik untuk coding, berikan rencana langkah terdekat dan keputusan yang harus dikonfirmasi, tanpa mengubah file. Saat menulis tabel rencana gunakan kolom: komponen/file, sebelumnya, masalah, perubahan, alasan, dependensi, pengujian, status. Jangan memulai training atau mengubah database sebelum data dan target sesuai.

**Prinsip utama:** satu sumber operasional MongoDB, warehouse SQLite sebagai turunan; laporan bulanan asli dipertahankan pada grain bulanan; transaksi rinci tidak dibuat-buat; backend menghitung aturan 55% dan H+3, EDA menganalisis histori, DALIS menyajikan visualisasi, DASI memprediksi risiko jika data dan label valid.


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


## CTX-007 — Arah pengembangan baru (4 Des 2026)
Baseline tetap HKBP (3).zip. Fokus Huria-first: kebutuhan baru dan rancangan rinci berada di BLUEPRINT_HURIA_CTX007.md, wajib dibaca. Arah lama V2 per ibadah dan H+3 tidak langsung diimplementasikan; aturan pelaporan bulanan terbaru berbeda dari tenggat pembayaran, yang perlu konfirmasi. Tidak ada perubahan source atau database. Keputusan dan fakta historis tetap disimpan, bukan status aktif yang mengalahkan kebutuhan baru.


---

# CTX-008 — Kesimpulan desain Huria V2
Sumber: Setup Tracking GitHub Pemula1.html, dibaca dari HTML lokal (1.360.545 byte), termasuk pesan koreksi pengguna, jawaban desain 20 bagian, dan dua pesan akhir pengguna yang menyetujui rancangan dan meminta implementasi. Tanggal checkpoint: 6 Desember 2026. Baseline kode terakhir yang telah ditetapkan: HKBP (3).zip / FASE1. Tidak ada bukti patch implementasi baru di bagian akhir HTML; hanya permintaan dan awal pemeriksaan. Referensi HTML hierarki disebut sebagai HKBP_Dashboard_Hierarki_Interaktif(1).html dan (2).html; isi sumber hierarki tersebut tidak diverifikasi pada sesi ini. Jangan menyamakan nama akun dengan ID resmi yang belum dicocokkan.
## Keputusan pengguna dan rancangan yang disetujui
- Buat database MongoDB baru, tanpa transaksi/dummy lama; data master hierarki asli Pusat > Distrik > Resort > Huria. Akun Huria awal hanya HKBP Balige dan HKBP Simaremare Jae (Laguboti); cocokkan ID dari master resmi. Pembuatan akun oleh Pusat ditunda. Jangan hapus database legacy; jaga kompatibilitas Pusat selama transisi. Nama DB hkbp_v2_dev/test/production masih usulan.
- Kategori pemasukan/pengeluaran detail dinamis per Huria, kelompok standar otomatis dengan aturan/kamus; belum dikenal tetap bisa dicatat dan ditandai. Penambahan kategori dari form langsung disimpan ke master yang sama, tetap terdaftar meski laporan belum disimpan. Jangan backfill kategori baru menjadi nol pada masa sebelum aktif.
- Dua laporan mingguan per Huria (satu pemasukan dan satu pengeluaran), unik per huria_id + periode_minggu_id + jenis. Checklist; yang tidak dicentang menjadi nol saat simpan; kategori belum berlaku dan laporan belum dibuat bukan nol. Edit laporan yang sama dengan histori dan versi; hanya delta atau agregasi ulang memengaruhi kas.
- Pemasukan bruto 100%; backend mengalokasikan 55% Pusat dan 45% kas Huria setiap minggu; pengeluaran tidak mengurangi basis bruto. Pengecualian dana khusus/transitori/transfer internal belum dipastikan. Rekomendasi pembulatan: hitung 55% dari total mingguan, bulatkan ke rupiah, 45% sebagai sisa, rekonsiliasi rincian. Alokasi bukan bukti pembayaran.
- Satu saldo kas lokal untuk MVP: saldo awal + bagian Huria - pengeluaran aktual. Kas tersedia = kas aktual - seluruh sisa cadangan aktif. Target pemasukan tidak menambah kas; anggaran pengeluaran mencadangkan kas, tidak mengurangi kas aktual. Sisa cadangan kategori = max(anggaran - realisasi, 0) selama aktif. Validasi backend atas saldo tersedia dan konkurensi; jangan mengurangi kas dua kali. Pengeluaran aktual melebihi anggaran: peringatan, penyesuaian dan validasi kas; pencatatan kejadian nyata perlu mekanisme pengecualian/audit. Rekomendasi tutup bulan: lepas sisa cadangan, saldo kas diteruskan, anggaran tidak otomatis dibawa.
- Ganti anggaran tahunan rancangan CTX007 menjadi rencana bulanan: target pemasukan dan anggaran pengeluaran manual per kategori, batch checklist default nol saat simpan. Target pemasukan menggunakan bagian Huria 45% sebagai default rancangan yang disetujui secara umum; label basis eksplisit dan skema dapat mendukung bruto nanti. Target nol/belum ditetapkan tidak sama. Anggaran tidak disimpan berarti belum ditetapkan, bukan nol. Persentase realisasi terhadap rencana hanya jika denominator positif.
- Kalender pelaporan: H+3 setelah akhir minggu, bukan tenggat setoran Pusat. Default desain Senin–Minggu, tenggat Rabu 23:59:59 zona waktu lokal, bulan atribusi berdasarkan akhir minggu; kedua kebijakan adalah rekomendasi desain yang disetujui umum, bukan kebijakan resmi HKBP. Contoh 30 Nov–6 Des 2026 tenggat 9 Des, terlambat mulai 10 Des. Minggu 28 Des–3 Jan masuk Januari dalam prototipe; jika Pusat butuh bulan kalender akurat perlu tanggal/rincian nominal. Simpan tanggal awal/akhir/acuan, deadline dan waktu pelaporan pertama permanen, updated_at terpisah; pilih minggu yang belum dilaporkan, bukan berdasarkan tanggal simpan saja. Status pemasukan/pengeluaran independen; notifikasi dalam aplikasi saat dibuka untuk MVP.
- Menu Huria: Dashboard, Data Tabel, Visualisasi, Kelola Kategori, Kelola Keuangan, Anggaran & Target, Wilayah & Huria. Visualisasi checklist kategori dinamis tanpa pilihan metrik agregasi; rekap mingguan/bulanan/tahunan, Excel multi-sheet dan CSV, tandai periode belum lengkap. Storytelling/Prediksi Pelean keluar khusus Huria, Monitoring Setoran ditunda/sementara disembunyikan, Kelola Data Huria diganti. Pusat belum dirombak.
- Kandidat ML utama: prediksi risiko target pemasukan bulanan tidak tercapai sebelum minggu terakhir, setelah data valid; baseline estimasi rata-rata bukan ML. Label 1 bila realisasi akhir bulan < target, 0 bila mencapai; eksklusi target nol/tidak ada dan periode belum lengkap, cegah leakage. DASI/DALIS tetap berlaku. Dummy keuangan sintetis dipisahkan dari data resmi, hasil ML dummy tidak boleh diklaim nyata.
## Rancangan collection konseptual (nama belum final)
users, pusat, distrik, resort, huria, kelompok_kategori, aturan_klasifikasi, kategori_keuangan, periode_mingguan, laporan_mingguan, rencana_bulanan, saldo_awal_kas, mutasi_kas, aturan_alokasi, aturan_pelaporan, penutupan_bulanan, riwayat_perubahan. Rencana unik per Huria/kategori/bulan/jenis. ID akun menentukan scope server; bilangan bulat rupiah; referensi sumber mutasi, versi, audit. Transaksi lintas dokumen bergantung konfigurasi MongoDB, perlu rancangan konsistensi sebelum implementasi.
## Batasan dan prioritas
Data hierarki asli belum dibaca dalam sesi ini; usulan lama 3 distrik/6 resort/30 Huria simulasi bukan master final setelah permintaan terbaru. Skala histori keuangan dummy belum ditentukan final, 2024–2026 hanya usulan. Cakupan 55% dana khusus, kebijakan akhir bulan, tenggat pembayaran Pusat, definisi target pusat, strategi konkurensi dan ID resmi perlu verifikasi. Tahapan: (1) desain ERD/dictionary dan DB baru/seed/validasi, (2) backend + fitur inti, (3) dashboard/tabel/visual/ekspor, (4) QA dan ETL/DASI/DALIS, (5) Pusat. Pertahankan React/Vite, Go/Gin, MongoDB, FastAPI, SQLite. Jangan mengklaim implementasi atau tes runtime selesai.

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
