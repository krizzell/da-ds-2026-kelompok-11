# Arsip panduan sampai S4 (bukan panduan aktif)

Gunakan README.md root dan checkpoint terbaru. Isi lama dipertahankan byte-per-byte per file.


---

## Arsip: README.md (SHA256 df2764fa3fe1afc21090647e145646ff89e28ae59a1b2ccdc4d688a4961e9d2d)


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

# Status aktif S1B-2A (11 Desember 2026)
S1A dan S1B-1 accepted berdasarkan log PM. Runtime final port8082 membaca .env.keuangan.final dan database final READY. Tambah 2 GET dan 14 POST owner-scoped `/api/keuangan/huria`; lihat docs/API_FINAL_S1B_2A.md untuk kontrak, penerapan, full test, live Mongo dan smoke tanpa write laporan. Health stage S1B-2A. Legacy/FE tidak berubah. Jangan cutover/seed ulang. S1B-2A menunggu gate PM, selanjutnya S1B-2B read models/analitik/ekspor. Baseline HKBP(1).zip 411 file. Baca bagian aktif perbaikan.md/pengembangan.md dan docs/continuity.


---

# ARSIP CHECKPOINT SEBELUMNYA (dipertahankan persis; status aktif di atas)

# Status aktif S1B-1 (11 Desember 2026)

S1A telah selesai berdasarkan log PM, final DB READY dengan opening 300000 tiap Huria. Runtime final lokal baru `go run ./cmd/serve-final` pada port 8082 membaca `.env.keuangan.final`; identitas dan direktori saja, tidak fallback ke API legacy. Belum cutover, tidak ada perubahan collection/schema. Panduan kontrak/tes: `docs/API_FINAL_S1B_1.md`; roadmap dan bukti: `perbaikan.md`, `pengembangan.md`, `docs/continuity/`. Dokumentasi lama di bawah bersifat historis/legacy, bukan kontrak runtime final.


---

# ARSIP CHECKPOINT SEBELUMNYA (dipertahankan persis; status aktif di atas)

# S1A-2B-2 — Checkpoint aktif (11 Desember 2026)

PM mengonfirmasi S1A-2B-1: domain 35+4 PASS, repository 13/13 termasuk BSON PASS, full backend no-cache dan build tanpa error, live Mongo TestFinalMongoIntegration PASS 0.19s. Ini gate storage, bukan bukti final dev sudah dibuat. Baseline 386 file direkonstruksi dan cocok. Paket ini menyiapkan initializer saja; API dan UI aktif belum diubah, DB lama tetap utuh.

**Panduan instalasi checkpoint ini:** [docs/INITIALISASI_KEUANGAN_FINAL.md](docs/INITIALISASI_KEUANGAN_FINAL.md). Pakai `scripts/Initialize-HKBP-Final.ps1` setelah tes lulus. Jangan pakai script seed legacy untuk database final. Runtime tetap legacy sampai cutover teruji.


---

# ARSIP CHECKPOINT SEBELUMNYA (dipertahankan persis; status aktif di atas)

# HKBP — Dashboard Analitik Keuangan dan Prediksi Pelean Ibadah

Proyek Terintegrasi Data Analitik & Data Science — Kelompok 11  
Institut Teknologi Del | Semester Ganjil 2026/2027  
Dosen pengampu: Oppir Hutapea, M.Kom.

## 1. Deskripsi proyek

Sistem ini mengintegrasikan dashboard analitik keuangan dan kehadiran ibadah HKBP dengan modul machine learning untuk memprediksi total pelean (persembahan) pada sesi ibadah. Aplikasi dirancang untuk membantu bendahara Huria dan pengurus Resort, Distrik, serta Pusat dalam memantau kondisi keuangan, membandingkan wilayah, dan merencanakan kebutuhan kas serta setoran berdasarkan data.

Repositori: [da-ds-2026-kelompok-11](https://github.com/michaelhutajulu/da-ds-2026-kelompok-11).

**Status:** pengembangan dan validasi akademik. Aplikasi publik dan sumber data yang disetujui dosen belum dikonfirmasi. Hasil model yang tersedia berasal dari data simulasi, bukan bukti kinerja pada data riil HKBP.

## 2. Anggota kelompok dan pembagian peran

| Nama | NIM | Peran utama | Tanggung jawab |
|---|---|---|---|
| Mihael Gokma Tua Hutajulu | 41424012 | Project Manager | Timeline, issue, logbook, koordinasi, review, evaluasi kebutuhan dan pengujian |
| Novi Windyani Simanjuntak | 41424055 | Data Engineer | Akuisisi, kualitas data, ETL, data dictionary dan data warehouse |
| Octavia M. Sidabutar | 41424053 | Data Analyst / Viz Designer | EDA, KPI, visualisasi advance, interaktivitas dan storytelling |
| Elisabeth Putri Panggabean | 41424031 | ML Engineer | Feature engineering, regresi, tuning, evaluasi dan model card |
| Krisna Putra Immanuel Lumbantoruan | 41424024 | App / Deployment Engineer | Frontend, backend, integrasi API, testing, keamanan dan deployment |

Setiap anggota berkontribusi pada sisi Data Analitik (DA) dan Data Science (DS), melakukan commit dengan akun masing-masing, serta saling mereview pull request.

## 3. Tujuan dan cakupan

Pertanyaan analitik yang dituju:

- Bagaimana perkembangan kehadiran, pelean, pemasukan, alokasi dan setoran menurut periode dan hierarki wilayah?
- Bagaimana hubungan kehadiran dengan pelean dan pemasukan?
- Wilayah atau periode mana yang menunjukkan perubahan atau anomali yang perlu ditinjau?
- Berapa estimasi total pelean pada sesi ibadah berikutnya berdasarkan data historis?

Target modelling: regresi dengan target numerik `total_pelean` (rupiah per sesi ibadah). Hasil digunakan sebagai estimasi perencanaan, bukan satu-satunya dasar keputusan keuangan.

## 4. Fitur dan teknologi

| Modul | Fitur yang tersedia pada source |
|---|---|
| Data Analitik | Dashboard, data tabel, eksplorasi Distrik–Resort–Huria, studio visualisasi, filter organisasi/periode, storytelling, analitik korelasi dan tren |
| Data Science | Prediksi pelean, perbandingan model regresi, API prediksi dan visual evaluasi |
| Pengelolaan aplikasi | Login, akses Huria/Pusat HKBP, pengelolaan wilayah dan data Huria, integrasi layanan melalui backend |

Daftar ini menggambarkan fitur pada source code, bukan klaim bahwa seluruh fitur telah lulus pengujian end-to-end.

| Komponen | Teknologi | Alamat lokal |
|---|---|---|
| Frontend | React, Vite, Tailwind CSS | http://localhost:5173 |
| Backend | Go, Gin | http://localhost:8081 |
| Analytics dan ML | Python, FastAPI, pandas, scikit-learn | http://127.0.0.1:8000 |
| Database operasional | MongoDB | URI sesuai `.env` |
| Data warehouse | SQLite | `data/processed/warehouse.db` |

```mermaid
flowchart LR
    M[MongoDB] --> E[ETL Python]
    E --> W[(SQLite warehouse)]
    W --> A[FastAPI Analytics]
    W --> T[Training model]
    T --> J[Model joblib]
    J --> A
    M --> G[Go/Gin Backend]
    A --> G
    G --> F[React/Vite Dashboard dan Prediksi]
```

## 5. Data dan model

Snapshot warehouse yang tersedia mencakup 56 Huria, 8 tabel dimensi dan 5 tabel fakta. Laporan ETL mencatat 7.940 baris fakta kehadiran dan 18.341 baris fakta pemasukan. Dataset regresi yang dilaporkan terdiri dari 2.384 observasi, 12 fitur, dan pemisahan kronologis train/validation/test (1.364/476/544 baris).

Tiga algoritma yang dibandingkan: Linear Regression (baseline), Random Forest dan Gradient Boosting. Model terpilih pada artefak saat ini adalah Random Forest.

| Metrik uji Random Forest | Hasil historis pada data simulasi |
|---|---:|
| MAE | Rp286.128 |
| RMSE | Rp383.595 |
| MAPE | 3,89% |
| R² | 0,9880 |

Sumber angka: [metrics.json](models/metrics.json) dan [Model Card](models/MODEL_CARD.md). Baca [dokumentasi data](data/README.md), [laporan kualitas](docs/DATA_QUALITY_REPORT.md) dan [temuan EDA](docs/EDA_TEMUAN.md).

**Batasan data:** model card menyatakan data merupakan seed/simulasi. Sumber asli, izin pemakaian, kesesuaian bentuk tabular, ukuran dataset, atribut dan persetujuan dosen harus diverifikasi. JSON backend dan snapshot SQLite tidak memiliki populasi yang sama. Jangan menjalankan ulang ETL ke warehouse utama atau melatih ulang model sebelum memastikan data resmi dan membuat backup. Jangan memasukkan data sensitif atau data nyata tanpa izin.

## 6. Struktur repository

```text
da-ds-2026-kelompok-11/
├── README.md
├── PANDUAN_MENJALANKAN_WINDOWS.md
├── data/                       # sampel dan snapshot warehouse
├── etl/                        # entrypoint ETL
├── warehouse/                  # schema.sql dan dokumentasi ERD
├── notebooks/                  # notebook EDA
├── models/                     # model.joblib, metrics.json, model card
├── app/
│   ├── frontend/               # React/Vite
│   ├── backend/                # Go/Gin dan MongoDB
│   └── analytics/              # FastAPI, ETL dan ML
├── paper/                      # jurnal (perlu dilengkapi)
├── reports/weekly/             # laporan mingguan M1–M14
├── docs/                       # proposal, data quality, EDA, dokumentasi
└── scripts/                    # launcher dan verifikasi
```

Dependensi Python tercatat di `app/analytics/requirements.txt`, frontend di `app/frontend/package.json` dan `package-lock.json`, serta backend di `app/backend/go.mod` dan `go.sum`.

## 7. Cara menjalankan di Windows / VS Code

Panduan lengkap dan troubleshooting: [PANDUAN_MENJALANKAN_WINDOWS.md](PANDUAN_MENJALANKAN_WINDOWS.md).

### Prasyarat

- Git, Windows PowerShell dan VS Code.
- Node.js yang kompatibel dengan Vite 8 (disarankan 22.12+ sesuai panduan dalam arsip).
- Go yang kompatibel dengan `go.mod` (1.25.6 atau lebih baru yang sesuai).
- Python yang kompatibel dengan versi paket terpin (panduan arsip menyarankan 3.13).
- MongoDB Server aktif dan database development yang diizinkan.

### Instalasi

```powershell
git clone https://github.com/michaelhutajulu/da-ds-2026-kelompok-11.git
cd da-ds-2026-kelompok-11
```

Jika sudah memiliki clone, gunakan folder yang ada. Dari root repository, buat `.env` bila belum tersedia (jangan menimpa konfigurasi yang sudah benar):

```powershell
if (!(Test-Path .\app\backend\.env)) { Copy-Item .\app\backend\.env.example .\app\backend\.env }
if (!(Test-Path .\app\analytics\.env)) { Copy-Item .\app\analytics\.env.example .\app\analytics\.env }
```

Edit konfigurasi lokal: samakan `MONGO_URI` dan `MONGO_DB` pada dua backend, samakan `ANALYTICS_INTERNAL_KEY` (Go) dengan `INTERNAL_KEY` (FastAPI), dan gunakan `JWT_SECRET` acak yang kuat. Jangan commit `.env` atau kredensial. Frontend menggunakan proxy `/api` secara default.

```powershell
Set-Location .\app\analytics
py -3.13 -m venv .venv
.\.venv\Scripts\python.exe -m pip install -r requirements.txt
Set-Location ..\..
Set-Location .\app\backend
go mod download
Set-Location ..\..
Set-Location .\app\frontend
npm ci
Set-Location ..\..
```

Pastikan MongoDB berjalan. Migrasi/seeder bukan langkah startup rutin; gunakan hanya pada database development setelah backup dan persetujuan yang sesuai.

### Menjalankan tiga layanan

Buka tiga terminal terpisah dari root repository.

```powershell
# Terminal 1
.\scripts\start_analytics.ps1
```

```powershell
# Terminal 2
.\scripts\start_backend.ps1
```

```powershell
# Terminal 3
.\scripts\start_frontend.ps1
```

Periksa `http://127.0.0.1:8000/health`, `http://localhost:8081/api/health`, lalu akses `http://localhost:5173`.

### Pengujian

```powershell
# Dari root repository
py -3.13 .\scripts\verifikasi_struktur.py
Set-Location .\app\analytics
.\.venv\Scripts\python.exe -m pip install -r requirements-dev.txt
.\.venv\Scripts\python.exe -m pytest -q
Set-Location ..\backend
go test ./...
Set-Location ..\frontend
npm run test
npm run build
```

Hasil verifikasi sebelumnya dan batasannya: [HASIL_VERIFIKASI.md](docs/HASIL_VERIFIKASI.md). Pengujian end-to-end dengan MongoDB aktif, login, frontend, Go dan FastAPI serta deployment publik masih harus dibuktikan oleh tim. Audit autentikasi, password dan pembatasan akses sebelum deployment publik.

## 8. Alur kolaborasi GitHub

- Repository privat dengan akses dosen dan lima anggota melalui akun masing-masing.
- `main` sebagai branch utama; tidak boleh push langsung ke `main`.
- Satu tugas = satu issue = satu branch tugas. Contoh `data/12-validasi-etl`, sesuai nomor issue yang sebenarnya.
- Setiap issue memiliki assignee, label (`DA`, `DS`, `Jurnal`, `Bug`, `Docs`), milestone (`CP1`–`CP5`) dan status Projects.
- Status board: `Backlog` → `To Do` → `In Progress` → `Review` → `Done`.
- Commit bermakna dengan format `<tipe>: <perubahan> (#nomor-issue)`, contoh `docs: tambah data dictionary (#12)`.
- Push branch, buat pull request ke `main`, tulis ringkasan perubahan dan `Closes #12`. Minimal satu anggota lain mereview dan menyetujui sebelum merge.
- Mulai M3 minimal dua commit bermakna per anggota setiap minggu; minimal satu review PR per anggota per minggu; target minimal enam PR di-merge per anggota mencakup DA dan DS. Jaga sebaran kontribusi, porsi commit minimal 15% per anggota dan aktif minimal 10 dari 13 minggu M3–M15.

Tautan: [Issues](https://github.com/michaelhutajulu/da-ds-2026-kelompok-11/issues) · [Projects](https://github.com/michaelhutajulu/da-ds-2026-kelompok-11/projects) · [Milestones](https://github.com/michaelhutajulu/da-ds-2026-kelompok-11/milestones) · [Pull Requests](https://github.com/michaelhutajulu/da-ds-2026-kelompok-11/pulls).

## 9. Checkpoint dan dokumentasi

Timeline mengikuti panduan Tracking Progress terbaru (M1–M15).

| Milestone | Minggu | Target | Tag rilis |
|---|---:|---|---|
| CP1 | 2 | Proposal dan problem framing | `v0.1-cp1` |
| CP2 | 5 | Data readiness, EDA, ETL dan warehouse | `v0.2-cp2` |
| CP3 | 8 | Dashboard v1 dan baseline model | `v0.3-cp3` |
| CP4 | 11 | Prototipe dashboard dan model terintegrasi | `v0.4-cp4` |
| CP5 | 15 | Presentasi akhir dan seluruh deliverable | `v1.0-final` (M14) |

Laporan mingguan disimpan pada `reports/weekly/minggu-XX.md` (M1–M14) dan tautannya dikumpulkan setiap Jumat pukul 23.59 WIB di LMS. Setiap anggota mencatat kontribusi dan bukti sendiri. Jurnal target dipilih mulai M3, draf lengkap M13, revisi M14, dan naskah siap submit M15. Code freeze berlaku pada M14; hanya bug kritis dengan izin dosen yang boleh di-merge setelahnya.

### Pekerjaan yang masih perlu diverifikasi/dilengkapi

- [ ] Persetujuan topik, sumber dan izin dataset serta pemenuhan syarat data dosen.
- [ ] Proposal, data dictionary, ERD final dan validasi laporan kualitas data.
- [ ] Konsistensi MongoDB, SQLite, data dashboard dan input/artefak ML.
- [ ] Audit minimal 10 visualisasi dengan 5 jenis advance, 4 KPI dengan pembanding, interaktivitas dan storytelling.
- [ ] Validasi eksperimen tiga model, error analysis dan model card pada dataset yang disetujui.
- [ ] Pengujian end-to-end, keamanan, deployment publik dan uji kegunaan oleh 3–5 pengguna.
- [ ] Jurnal target, naskah jurnal, laporan final, 14 laporan mingguan dan bukti kontribusi GitHub yang nyata.

Centang hanya setelah pekerjaan dan bukti benar-benar diverifikasi. Lihat [catatan migrasi struktur](docs/MIGRASI_STRUKTUR.md) untuk informasi pemindahan file sebelumnya.


## Pembaruan fase pemisahan ruang kerja

Ruang kerja Pusat HKBP (`PUSAT_HKBP`) dan Huria (`HURIA`) sekarang memiliki layout, Sidebar, Navbar dan file halaman masing-masing. Rute utama adalah `/pusat` dan `/huria`. Akun lama dengan role `SuperAdmin`, `SUPER_ADMIN`, dan `Admin` dinormalisasi ketika login dan token diperiksa. Data akun tidak dihapus.

Lihat `docs/PEMISAHAN_ROLE_HKBP.md` untuk cara update, peta folder dan pengujian. Perubahan ini belum mengimplementasikan database V2, aturan H+3, penghapusan model pelean, atau kebijakan hak akses operasional baru.


---

## Arsip: app/frontend/README.md (SHA256 ce152ad191698bcf0e57f439bad589ac4f446153fb3f4f4b6e683302720dcf75)


## CHECKPOINT AKTIF S2-S3 | 11 Desember 2026

- PM telah mengonfirmasi replace S1B-FINAL; baseline exact 461 file. S1B-3A dan S1B-FINAL acceptance Windows masih DEFERRED atas instruksi PM (bukan PASS); S1B-2B-2 merupakan gate live terakhir yang diterima. Lanjut paket besar tanpa pengujian manual per subfitur.
- S2+S3: implementasi source workspace final terpadu 8 menu Huria dan 7 menu Pusat. Login dan forced password change, session memory-only, role route terpisah, proxy same-origin port 8082, no legacy fallback. Form kategori/fasilitas/pencatatan/anggaran/penutupan dan histori Huria; review/approve/reopen, target, org/enroll/reset/disable Pusat. Filter dan ekspor version/snapshot-aware, 12 grafik, missing != 0, central-only, real dataset, narasi deskriptif. Detail kontrak: `docs/FRONTEND_FINAL_S2_S3.md`.
- Keputusan: tidak menghapus source legacy, tetapi tidak berada di jalur aktif; tidak menambah dependency atau ubah lockfile. Browser refresh login ulang; batas defensif visual 20 kategori/120 periode/65 node. Target UI sudah terintegrasi; rekomendasi deterministik bukan ML. Tidak ada perubahan backend, schema, saldo awal, database, data, ETL, warehouse, model atau Git. Backup sebelum mutasi org/password, jangan downgrade backend setelah promosi kontrak.
- Bukti lokal: 28/28 Node tests (14 final + 14 regresi), import graph 35 JS/JSX/config + 3 aset tanpa parse/import/named-export/legacy error, Go fixture export PASS. 56 pemeriksaan render statis (30 halaman-kondisi, 24 mode grafik, 2 layout), 0 exception. Fixture response handler dengan fake repo, account shape manual sesuai DTO. Bukan React/browser test. npm ci offline ENOTCACHED, online timeout; Vitest React/Vite build/live/browser belum lulus atau dijalankan. Seluruh acceptance manual ditunda ke akhir. `scripts/Test-HKBP-FinalSystem.ps1` menggabungkan otomatisasi backend dan frontend; browser QA tetap wajib.
- [x] Kode S2+S3 siap paket; [ ] PM replace; [ ] acceptance backend gabungan; [ ] build Vite dan Vitest; [ ] QA browser role/flow/responsif; [ ] rekonsiliasi data S4; [ ] ML akademik dan deployment; [ ] handoff S7. Jangan klaim semua sistem selesai.
- Next: setelah PM replace, S4 data import/ETL/DW/EDA/provenance dan rekonsiliasi. Opening Rp300.000 masing-masing masih nilai demo, tidak diverifikasi historis. Jangan reinitialize/drop/edit opening manual. S5/S6 integrasi ML (syarat akademik belum terpenuhi), final QA/deploy, S7 kontribusi nyata/peer review. Deadline 13 Desember 2026 23:59 WIB. Tetap patch-only lengkap, manifest/checksum, dokumentasi continuity dan bukti pengujian jujur. Gunakan ZIP baru sebagai baseline setelah konfirmasi replace.

---

# React + Vite

This template provides a minimal setup to get React working in Vite with HMR and some ESLint rules.

Currently, two official plugins are available:

- [@vitejs/plugin-react](https://github.com/vitejs/vite-plugin-react/blob/main/packages/plugin-react) uses [Oxc](https://oxc.rs)
- [@vitejs/plugin-react-swc](https://github.com/vitejs/vite-plugin-react/blob/main/packages/plugin-react-swc) uses [SWC](https://swc.rs/)

## React Compiler

The React Compiler is not enabled on this template because of its impact on dev & build performances. To add it, see [this documentation](https://react.dev/learn/react-compiler/installation).

## Expanding the ESLint configuration

If you are developing a production application, we recommend using TypeScript with type-aware lint rules enabled. Check out the [TS template](https://github.com/vitejs/vite/tree/main/packages/create-vite/template-react-ts) for information on how to integrate TypeScript and [`typescript-eslint`](https://typescript-eslint.io) in your project.


---

## Arsip: app/analytics/README.md (SHA256 e6f1007eedc4fcc9cb351e53b85a210e83a9d05e69511e6b9bcd48d20a43986c)


## CHECKPOINT AKTIF S4 | 11 Desember 2026

- PM konfirmasi replace S2-S3; baseline 481 file dari HKBP(1).zip + S1B-2A/2B-1/2B-2/3A/FINAL/S2-S3, semua CRC dan hash patch cocok. S1B-3A/S1B-FINAL/S2-S3 Windows acceptance masih DEFERRED (bukan PASS). Instruksi PM: ZIP besar koheren, file lengkap terdampak saja, manual acceptance gabungan akhir, jangan banyak subpaket.
- S4 source audit actual: workbook Ringkas dibandingkan detail 1955 row/130 kandidat Minggu, 1369 exact ordinary, 307 100% lokal, 237 transitori, 39 khusus, 3 selisih, 3 minggu multi-report, 14 date mismatch. 0 minggu seluruh detail exact ordinary; semua HOLD sampai completeness, alokasi khusus, duplikasi dan tanggal diklarifikasi. 1489 monthly/791 expense/28 bulan, tanpa atribusi mingguan palsu. Kandidat saldo awal Balige Jan2023 berbeda dari Rp300.000 demo; immutable opening tidak diubah. National 3869 rows/47 months/545529 cells, definisi nominal belum terkonfirmasi, tidak masuk fact/train. Data asli tidak disertakan; tidak ada verifikasi ulang 149 Word.
- S4 code: `etl/prepare_final_sources.py` pinned workbooks + staging private; `cmd/data-final` dan `internal/datafinal` offline read-only snapshot/opt-in synthetic demo, exact pristine initial H-520 205 weeks 2023-Nov2026 & H-1657 48 weeks 2026-Nov2026, 506 reports/2530 leaf rows, 300000 opening each retained, deterministic hand-designed, no approval/target/plan/close fabricated. Audit version2 proof, per-owner CAS/readback, partial resume only identical v2, no overwrite of edited owner; no actual database changes by AI. History event + global UI demo banner. Stop all writers, port8082 lock only normal runtime. Backup `mongodump` before script's explicit demo import; no restore test claimed. Default script read-only. `S4 DATA PIPELINE OK` target not yet PM-run.
- Final SQLite `warehouse_keuangan.db` via validated snapshot/atomic refresh, four dims, six facts, 2 held staging tables + metadata; monthly aggregation preaggregates leaf grain; accepted/pending/missing/zero separate, parent/facility/provenance/target/approval, cash/budget/reconcile, private snapshot and hashes. DA/DS views same DW; real-source candidates not merged into facts. EDA actual source counts + synthetic fixture, 10 findings. Runtime Go/Mongo unchanged, old analytics/ML warehouse not final. No Mongo schema/index/new collection, no user data/config changes, no real-source publication or opening correction, no model training or Git actions.
- Local evidence: 45 exact Go files stdlib-only, 66 main/19 subtests PASS; race cov datafinal86.0%, domain85.8%, repo80.1%; vet exit0. 9 Python DW tests and 14 Node final tests PASS; actual workbook audit & independent Go fixture+actual master+staging SQLite (506 demo reports,2530 leaf rows,1955+1489 staging,3869 master,integrity ok,FK0). Full module Go1.25.6 blocked in local 1.23.2; actual adapter/CLI live, PowerShell, mongodump/restore, actual import, browser and build Vite not run. New isolated Mongo `TestFinalS4MongoIntegration` prepared. FinalSystem acceptance now includes CLI build and Python tests. Details `docs/S4_DATA_PIPELINE.md`, `warehouse/ERD_KEUANGAN_FINAL.md`, manifest/evidence.
- [x] PM replace S2-S3; [x] audit workbook; [x] S4 implementation/test subset; [ ] PM replace S4; [ ] acceptance Windows full backend/CLI/frontend/ETL; [ ] optional demo import after backup; [ ] real-source review and opening reconciliation; [ ] browser QA; [ ] academic ML three algorithms / decision; [ ] deployment & S7 actual team handoff. Next S5+S6 combined as feasible; true history, real ML and public deployment remain blockers. Deadline 13 Desember 2026 23:59 WIB. Keep all previous bytes, no private data/env/DB/backup/dependencies in ZIP or Git. Rollback source only, not DB restore.

---
# HKBP Analytics

Layanan FastAPI untuk analitik dashboard HKBP.

## Menjalankan

```powershell
Set-Location "D:\HKBP\app\analytics"
.\.venv\Scripts\Activate.ps1
uvicorn app.main:app --host 127.0.0.1 --port 8000 --reload
```

`GET /health` dapat diakses tanpa kunci. Endpoint analitik lainnya memerlukan
header `X-Internal-Key` yang sesuai dengan `INTERNAL_KEY`.

## Korelasi kehadiran dan pemasukan

`POST /correlation` menghitung korelasi Pearson dan Spearman antara jumlah
kehadiran dan nominal pemasukan pada periode mingguan atau bulanan.

Contoh body:

```json
{
  "idHuria": ["id-huria"],
  "granularitas": "mingguan",
  "minimumPeriode": 8
}
```

Respons juga menyertakan `data` per periode untuk kebutuhan scatter plot.
Jika periode yang beririsan kurang dari `minimumPeriode`, respons memakai
status `data_tidak_cukup` dan tidak mengarang nilai korelasi.

Backend Go meneruskan fitur ini melalui `/api/analytics/forecast`,
`/api/analytics/anomaly`, dan `/api/analytics/correlation`. Konfigurasikan
`ANALYTICS_URL` dan `ANALYTICS_INTERNAL_KEY` pada environment backend agar
frontend dapat mengakses layanan Python tanpa memanggil Python secara langsung.
Nilai `ANALYTICS_INTERNAL_KEY` (atau `ANALYTICS_KEY` pada konfigurasi backend
lama) harus sama persis dengan `INTERNAL_KEY` pada layanan Python. Backend Go
menerima ketiga nama tersebut untuk kompatibilitas konfigurasi.

Laporan penurunan pemasukan tersedia melalui `POST /drop` dan diteruskan
frontend sebagai `POST /api/analytics/drop`. Endpoint ini otomatis
membandingkan pemasukan terbaru dengan periode sebelumnya untuk setiap Huria
pada skala mingguan, bulanan, dan tahunan.

## Tes

```powershell
pytest -q
```


---

## Arsip: data/README.md (SHA256 fb86a74095d1c3c29d5d62c6995cea773753235d5ff3aa15a4b76e079a6cb37c)


## CHECKPOINT AKTIF S4 | 11 Desember 2026

- PM konfirmasi replace S2-S3; baseline 481 file dari HKBP(1).zip + S1B-2A/2B-1/2B-2/3A/FINAL/S2-S3, semua CRC dan hash patch cocok. S1B-3A/S1B-FINAL/S2-S3 Windows acceptance masih DEFERRED (bukan PASS). Instruksi PM: ZIP besar koheren, file lengkap terdampak saja, manual acceptance gabungan akhir, jangan banyak subpaket.
- S4 source audit actual: workbook Ringkas dibandingkan detail 1955 row/130 kandidat Minggu, 1369 exact ordinary, 307 100% lokal, 237 transitori, 39 khusus, 3 selisih, 3 minggu multi-report, 14 date mismatch. 0 minggu seluruh detail exact ordinary; semua HOLD sampai completeness, alokasi khusus, duplikasi dan tanggal diklarifikasi. 1489 monthly/791 expense/28 bulan, tanpa atribusi mingguan palsu. Kandidat saldo awal Balige Jan2023 berbeda dari Rp300.000 demo; immutable opening tidak diubah. National 3869 rows/47 months/545529 cells, definisi nominal belum terkonfirmasi, tidak masuk fact/train. Data asli tidak disertakan; tidak ada verifikasi ulang 149 Word.
- S4 code: `etl/prepare_final_sources.py` pinned workbooks + staging private; `cmd/data-final` dan `internal/datafinal` offline read-only snapshot/opt-in synthetic demo, exact pristine initial H-520 205 weeks 2023-Nov2026 & H-1657 48 weeks 2026-Nov2026, 506 reports/2530 leaf rows, 300000 opening each retained, deterministic hand-designed, no approval/target/plan/close fabricated. Audit version2 proof, per-owner CAS/readback, partial resume only identical v2, no overwrite of edited owner; no actual database changes by AI. History event + global UI demo banner. Stop all writers, port8082 lock only normal runtime. Backup `mongodump` before script's explicit demo import; no restore test claimed. Default script read-only. `S4 DATA PIPELINE OK` target not yet PM-run.
- Final SQLite `warehouse_keuangan.db` via validated snapshot/atomic refresh, four dims, six facts, 2 held staging tables + metadata; monthly aggregation preaggregates leaf grain; accepted/pending/missing/zero separate, parent/facility/provenance/target/approval, cash/budget/reconcile, private snapshot and hashes. DA/DS views same DW; real-source candidates not merged into facts. EDA actual source counts + synthetic fixture, 10 findings. Runtime Go/Mongo unchanged, old analytics/ML warehouse not final. No Mongo schema/index/new collection, no user data/config changes, no real-source publication or opening correction, no model training or Git actions.
- Local evidence: 45 exact Go files stdlib-only, 66 main/19 subtests PASS; race cov datafinal86.0%, domain85.8%, repo80.1%; vet exit0. 9 Python DW tests and 14 Node final tests PASS; actual workbook audit & independent Go fixture+actual master+staging SQLite (506 demo reports,2530 leaf rows,1955+1489 staging,3869 master,integrity ok,FK0). Full module Go1.25.6 blocked in local 1.23.2; actual adapter/CLI live, PowerShell, mongodump/restore, actual import, browser and build Vite not run. New isolated Mongo `TestFinalS4MongoIntegration` prepared. FinalSystem acceptance now includes CLI build and Python tests. Details `docs/S4_DATA_PIPELINE.md`, `warehouse/ERD_KEUANGAN_FINAL.md`, manifest/evidence.
- [x] PM replace S2-S3; [x] audit workbook; [x] S4 implementation/test subset; [ ] PM replace S4; [ ] acceptance Windows full backend/CLI/frontend/ETL; [ ] optional demo import after backup; [ ] real-source review and opening reconciliation; [ ] browser QA; [ ] academic ML three algorithms / decision; [ ] deployment & S7 actual team handoff. Next S5+S6 combined as feasible; true history, real ML and public deployment remain blockers. Deadline 13 Desember 2026 23:59 WIB. Keep all previous bytes, no private data/env/DB/backup/dependencies in ZIP or Git. Rollback source only, not DB restore.

---
# Data HKBP

- `sample/wilayah_sample.json`: **subset dari data yang dikirim** (bukan data baru buatan asisten), contoh hierarki untuk pemahaman format.
- `processed/warehouse.db`: snapshot SQLite ASLI yang disertakan dalam ZIP pengguna.
- `../app/backend/wilayah.json`: JSON asli lengkap dari ZIP backend, digunakan seeder/migrasi Go.

**PENTING:** SQLite bawaan dan JSON asli tidak berisi populasi data yang sama.
Warehouse bawaan berasal dari sumber MongoDB yang lebih besar, sedangkan JSON backend lebih kecil.
Jika menjalankan ETL `--source json` dengan output default, warehouse lama ditimpa
oleh hasil JSON tersebut dan statistik dashboard/model yang lama bisa tidak cocok.
Jangan memasukkan data gereja nyata ke repo privat tanpa memastikan izin dan privasi.


---

## Arsip: data/synthetic/README.md (SHA256 058c39c79a37960045931c6ed7a2b6ce403a278520993905ce152183c00aa3ad)

# Data simulasi tenggat setoran

Folder ini digunakan untuk file JSON **sintetis** hasil `scripts/buat_data_simulasi_setoran.py`.
File JSON demo diabaikan oleh Git. Jangan mengisi tanggal jatuh tempo resmi HKBP secara spekulatif.


---

## Arsip: etl/README.md (SHA256 8baf429664a1aaa25093252e46c7dc4026699aa72e1b33d3978254a7ab11e82f)


## CHECKPOINT AKTIF S4 | 11 Desember 2026

- PM konfirmasi replace S2-S3; baseline 481 file dari HKBP(1).zip + S1B-2A/2B-1/2B-2/3A/FINAL/S2-S3, semua CRC dan hash patch cocok. S1B-3A/S1B-FINAL/S2-S3 Windows acceptance masih DEFERRED (bukan PASS). Instruksi PM: ZIP besar koheren, file lengkap terdampak saja, manual acceptance gabungan akhir, jangan banyak subpaket.
- S4 source audit actual: workbook Ringkas dibandingkan detail 1955 row/130 kandidat Minggu, 1369 exact ordinary, 307 100% lokal, 237 transitori, 39 khusus, 3 selisih, 3 minggu multi-report, 14 date mismatch. 0 minggu seluruh detail exact ordinary; semua HOLD sampai completeness, alokasi khusus, duplikasi dan tanggal diklarifikasi. 1489 monthly/791 expense/28 bulan, tanpa atribusi mingguan palsu. Kandidat saldo awal Balige Jan2023 berbeda dari Rp300.000 demo; immutable opening tidak diubah. National 3869 rows/47 months/545529 cells, definisi nominal belum terkonfirmasi, tidak masuk fact/train. Data asli tidak disertakan; tidak ada verifikasi ulang 149 Word.
- S4 code: `etl/prepare_final_sources.py` pinned workbooks + staging private; `cmd/data-final` dan `internal/datafinal` offline read-only snapshot/opt-in synthetic demo, exact pristine initial H-520 205 weeks 2023-Nov2026 & H-1657 48 weeks 2026-Nov2026, 506 reports/2530 leaf rows, 300000 opening each retained, deterministic hand-designed, no approval/target/plan/close fabricated. Audit version2 proof, per-owner CAS/readback, partial resume only identical v2, no overwrite of edited owner; no actual database changes by AI. History event + global UI demo banner. Stop all writers, port8082 lock only normal runtime. Backup `mongodump` before script's explicit demo import; no restore test claimed. Default script read-only. `S4 DATA PIPELINE OK` target not yet PM-run.
- Final SQLite `warehouse_keuangan.db` via validated snapshot/atomic refresh, four dims, six facts, 2 held staging tables + metadata; monthly aggregation preaggregates leaf grain; accepted/pending/missing/zero separate, parent/facility/provenance/target/approval, cash/budget/reconcile, private snapshot and hashes. DA/DS views same DW; real-source candidates not merged into facts. EDA actual source counts + synthetic fixture, 10 findings. Runtime Go/Mongo unchanged, old analytics/ML warehouse not final. No Mongo schema/index/new collection, no user data/config changes, no real-source publication or opening correction, no model training or Git actions.
- Local evidence: 45 exact Go files stdlib-only, 66 main/19 subtests PASS; race cov datafinal86.0%, domain85.8%, repo80.1%; vet exit0. 9 Python DW tests and 14 Node final tests PASS; actual workbook audit & independent Go fixture+actual master+staging SQLite (506 demo reports,2530 leaf rows,1955+1489 staging,3869 master,integrity ok,FK0). Full module Go1.25.6 blocked in local 1.23.2; actual adapter/CLI live, PowerShell, mongodump/restore, actual import, browser and build Vite not run. New isolated Mongo `TestFinalS4MongoIntegration` prepared. FinalSystem acceptance now includes CLI build and Python tests. Details `docs/S4_DATA_PIPELINE.md`, `warehouse/ERD_KEUANGAN_FINAL.md`, manifest/evidence.
- [x] PM replace S2-S3; [x] audit workbook; [x] S4 implementation/test subset; [ ] PM replace S4; [ ] acceptance Windows full backend/CLI/frontend/ETL; [ ] optional demo import after backup; [ ] real-source review and opening reconciliation; [ ] browser QA; [ ] academic ML three algorithms / decision; [ ] deployment & S7 actual team handoff. Next S5+S6 combined as feasible; true history, real ML and public deployment remain blockers. Deadline 13 Desember 2026 23:59 WIB. Keep all previous bytes, no private data/env/DB/backup/dependencies in ZIP or Git. Rollback source only, not DB restore.

---
# ETL HKBP

`etl/run_etl.py` adalah pintu masuk ETL dari akar repositori.
Implementasi ETL ASLI berada di `app/analytics/etl/build_warehouse.py` supaya
import Python FastAPI, test, dan fungsi refresh tetap dapat digunakan.

```powershell
# Jalankan dari root HKBP, dengan .venv app/analytics aktif
python etl/run_etl.py --source json --json-path app/backend/wilayah.json
# Jika MongoDB sudah berisi dokumen koleksi HKBP dan ingin memakai sumber yang sama:
python etl/run_etl.py --source mongo
```

**PENTING:** ETL membangun ulang `data/processed/warehouse.db` dan akan MENGGANTI
snapshot warehouse semula. Jika datamu bersumber dari MongoDB yang lebih lengkap,
jangan jalankan ETL `--source json` pada warehouse utama tanpa backup dahulu.
Gunakan `--db` dan `--report` ke path sementara untuk eksperimen.


---

## Arsip: warehouse/README.md (SHA256 43330d4634efef43f341751ec5aba5c9abadb1f39211c9758439ff02e2873b5e)


## CHECKPOINT AKTIF S4 | 11 Desember 2026

- PM konfirmasi replace S2-S3; baseline 481 file dari HKBP(1).zip + S1B-2A/2B-1/2B-2/3A/FINAL/S2-S3, semua CRC dan hash patch cocok. S1B-3A/S1B-FINAL/S2-S3 Windows acceptance masih DEFERRED (bukan PASS). Instruksi PM: ZIP besar koheren, file lengkap terdampak saja, manual acceptance gabungan akhir, jangan banyak subpaket.
- S4 source audit actual: workbook Ringkas dibandingkan detail 1955 row/130 kandidat Minggu, 1369 exact ordinary, 307 100% lokal, 237 transitori, 39 khusus, 3 selisih, 3 minggu multi-report, 14 date mismatch. 0 minggu seluruh detail exact ordinary; semua HOLD sampai completeness, alokasi khusus, duplikasi dan tanggal diklarifikasi. 1489 monthly/791 expense/28 bulan, tanpa atribusi mingguan palsu. Kandidat saldo awal Balige Jan2023 berbeda dari Rp300.000 demo; immutable opening tidak diubah. National 3869 rows/47 months/545529 cells, definisi nominal belum terkonfirmasi, tidak masuk fact/train. Data asli tidak disertakan; tidak ada verifikasi ulang 149 Word.
- S4 code: `etl/prepare_final_sources.py` pinned workbooks + staging private; `cmd/data-final` dan `internal/datafinal` offline read-only snapshot/opt-in synthetic demo, exact pristine initial H-520 205 weeks 2023-Nov2026 & H-1657 48 weeks 2026-Nov2026, 506 reports/2530 leaf rows, 300000 opening each retained, deterministic hand-designed, no approval/target/plan/close fabricated. Audit version2 proof, per-owner CAS/readback, partial resume only identical v2, no overwrite of edited owner; no actual database changes by AI. History event + global UI demo banner. Stop all writers, port8082 lock only normal runtime. Backup `mongodump` before script's explicit demo import; no restore test claimed. Default script read-only. `S4 DATA PIPELINE OK` target not yet PM-run.
- Final SQLite `warehouse_keuangan.db` via validated snapshot/atomic refresh, four dims, six facts, 2 held staging tables + metadata; monthly aggregation preaggregates leaf grain; accepted/pending/missing/zero separate, parent/facility/provenance/target/approval, cash/budget/reconcile, private snapshot and hashes. DA/DS views same DW; real-source candidates not merged into facts. EDA actual source counts + synthetic fixture, 10 findings. Runtime Go/Mongo unchanged, old analytics/ML warehouse not final. No Mongo schema/index/new collection, no user data/config changes, no real-source publication or opening correction, no model training or Git actions.
- Local evidence: 45 exact Go files stdlib-only, 66 main/19 subtests PASS; race cov datafinal86.0%, domain85.8%, repo80.1%; vet exit0. 9 Python DW tests and 14 Node final tests PASS; actual workbook audit & independent Go fixture+actual master+staging SQLite (506 demo reports,2530 leaf rows,1955+1489 staging,3869 master,integrity ok,FK0). Full module Go1.25.6 blocked in local 1.23.2; actual adapter/CLI live, PowerShell, mongodump/restore, actual import, browser and build Vite not run. New isolated Mongo `TestFinalS4MongoIntegration` prepared. FinalSystem acceptance now includes CLI build and Python tests. Details `docs/S4_DATA_PIPELINE.md`, `warehouse/ERD_KEUANGAN_FINAL.md`, manifest/evidence.
- [x] PM replace S2-S3; [x] audit workbook; [x] S4 implementation/test subset; [ ] PM replace S4; [ ] acceptance Windows full backend/CLI/frontend/ETL; [ ] optional demo import after backup; [ ] real-source review and opening reconciliation; [ ] browser QA; [ ] academic ML three algorithms / decision; [ ] deployment & S7 actual team handoff. Next S5+S6 combined as feasible; true history, real ML and public deployment remain blockers. Deadline 13 Desember 2026 23:59 WIB. Keep all previous bytes, no private data/env/DB/backup/dependencies in ZIP or Git. Rollback source only, not DB restore.

---
# Warehouse HKBP

- `schema.sql` adalah DDL ASLI yang dipindahkan dari `analytics/etl/schema.sql`.
- Snapshot data warehouse SQLite ada pada `../data/processed/warehouse.db`.
- ERD final belum ada di arsip sumber; buat `ERD.md` atau gambar ERD setelah verifikasi skema.

Skema adalah model dimensional dengan tabel dimensi dan fakta, bukan MongoDB operasional.


---

## Arsip: models/README.md (SHA256 6671c22d197b50dc5e0433bafd316791bcd2e461a37de24efc4efc60ab0ff052)


## CHECKPOINT AKTIF S4 | 11 Desember 2026

- PM konfirmasi replace S2-S3; baseline 481 file dari HKBP(1).zip + S1B-2A/2B-1/2B-2/3A/FINAL/S2-S3, semua CRC dan hash patch cocok. S1B-3A/S1B-FINAL/S2-S3 Windows acceptance masih DEFERRED (bukan PASS). Instruksi PM: ZIP besar koheren, file lengkap terdampak saja, manual acceptance gabungan akhir, jangan banyak subpaket.
- S4 source audit actual: workbook Ringkas dibandingkan detail 1955 row/130 kandidat Minggu, 1369 exact ordinary, 307 100% lokal, 237 transitori, 39 khusus, 3 selisih, 3 minggu multi-report, 14 date mismatch. 0 minggu seluruh detail exact ordinary; semua HOLD sampai completeness, alokasi khusus, duplikasi dan tanggal diklarifikasi. 1489 monthly/791 expense/28 bulan, tanpa atribusi mingguan palsu. Kandidat saldo awal Balige Jan2023 berbeda dari Rp300.000 demo; immutable opening tidak diubah. National 3869 rows/47 months/545529 cells, definisi nominal belum terkonfirmasi, tidak masuk fact/train. Data asli tidak disertakan; tidak ada verifikasi ulang 149 Word.
- S4 code: `etl/prepare_final_sources.py` pinned workbooks + staging private; `cmd/data-final` dan `internal/datafinal` offline read-only snapshot/opt-in synthetic demo, exact pristine initial H-520 205 weeks 2023-Nov2026 & H-1657 48 weeks 2026-Nov2026, 506 reports/2530 leaf rows, 300000 opening each retained, deterministic hand-designed, no approval/target/plan/close fabricated. Audit version2 proof, per-owner CAS/readback, partial resume only identical v2, no overwrite of edited owner; no actual database changes by AI. History event + global UI demo banner. Stop all writers, port8082 lock only normal runtime. Backup `mongodump` before script's explicit demo import; no restore test claimed. Default script read-only. `S4 DATA PIPELINE OK` target not yet PM-run.
- Final SQLite `warehouse_keuangan.db` via validated snapshot/atomic refresh, four dims, six facts, 2 held staging tables + metadata; monthly aggregation preaggregates leaf grain; accepted/pending/missing/zero separate, parent/facility/provenance/target/approval, cash/budget/reconcile, private snapshot and hashes. DA/DS views same DW; real-source candidates not merged into facts. EDA actual source counts + synthetic fixture, 10 findings. Runtime Go/Mongo unchanged, old analytics/ML warehouse not final. No Mongo schema/index/new collection, no user data/config changes, no real-source publication or opening correction, no model training or Git actions.
- Local evidence: 45 exact Go files stdlib-only, 66 main/19 subtests PASS; race cov datafinal86.0%, domain85.8%, repo80.1%; vet exit0. 9 Python DW tests and 14 Node final tests PASS; actual workbook audit & independent Go fixture+actual master+staging SQLite (506 demo reports,2530 leaf rows,1955+1489 staging,3869 master,integrity ok,FK0). Full module Go1.25.6 blocked in local 1.23.2; actual adapter/CLI live, PowerShell, mongodump/restore, actual import, browser and build Vite not run. New isolated Mongo `TestFinalS4MongoIntegration` prepared. FinalSystem acceptance now includes CLI build and Python tests. Details `docs/S4_DATA_PIPELINE.md`, `warehouse/ERD_KEUANGAN_FINAL.md`, manifest/evidence.
- [x] PM replace S2-S3; [x] audit workbook; [x] S4 implementation/test subset; [ ] PM replace S4; [ ] acceptance Windows full backend/CLI/frontend/ETL; [ ] optional demo import after backup; [ ] real-source review and opening reconciliation; [ ] browser QA; [ ] academic ML three algorithms / decision; [ ] deployment & S7 actual team handoff. Next S5+S6 combined as feasible; true history, real ML and public deployment remain blockers. Deadline 13 Desember 2026 23:59 WIB. Keep all previous bytes, no private data/env/DB/backup/dependencies in ZIP or Git. Rollback source only, not DB restore.

---
# Model Machine Learning

- `model.joblib`: artefak model ASLI dari arsip pengguna.
- `metrics.json`: metrik ASLI dari arsip pengguna.
- `MODEL_CARD.md`: model card ASLI dari arsip pengguna.

Model tidak dilatih ulang oleh proses reorganisasi. Jalankan pelatihan hanya jika
menyadari bahwa model akan diperbarui dan membutuhkan kesesuaian data warehouse.


---

## Arsip: notebooks/README.md (SHA256 007001385052a0962e2e64d4521fb0996db1209b6fda12d17462a9d9a4b193b7)


## CHECKPOINT AKTIF S4 | 11 Desember 2026

- PM konfirmasi replace S2-S3; baseline 481 file dari HKBP(1).zip + S1B-2A/2B-1/2B-2/3A/FINAL/S2-S3, semua CRC dan hash patch cocok. S1B-3A/S1B-FINAL/S2-S3 Windows acceptance masih DEFERRED (bukan PASS). Instruksi PM: ZIP besar koheren, file lengkap terdampak saja, manual acceptance gabungan akhir, jangan banyak subpaket.
- S4 source audit actual: workbook Ringkas dibandingkan detail 1955 row/130 kandidat Minggu, 1369 exact ordinary, 307 100% lokal, 237 transitori, 39 khusus, 3 selisih, 3 minggu multi-report, 14 date mismatch. 0 minggu seluruh detail exact ordinary; semua HOLD sampai completeness, alokasi khusus, duplikasi dan tanggal diklarifikasi. 1489 monthly/791 expense/28 bulan, tanpa atribusi mingguan palsu. Kandidat saldo awal Balige Jan2023 berbeda dari Rp300.000 demo; immutable opening tidak diubah. National 3869 rows/47 months/545529 cells, definisi nominal belum terkonfirmasi, tidak masuk fact/train. Data asli tidak disertakan; tidak ada verifikasi ulang 149 Word.
- S4 code: `etl/prepare_final_sources.py` pinned workbooks + staging private; `cmd/data-final` dan `internal/datafinal` offline read-only snapshot/opt-in synthetic demo, exact pristine initial H-520 205 weeks 2023-Nov2026 & H-1657 48 weeks 2026-Nov2026, 506 reports/2530 leaf rows, 300000 opening each retained, deterministic hand-designed, no approval/target/plan/close fabricated. Audit version2 proof, per-owner CAS/readback, partial resume only identical v2, no overwrite of edited owner; no actual database changes by AI. History event + global UI demo banner. Stop all writers, port8082 lock only normal runtime. Backup `mongodump` before script's explicit demo import; no restore test claimed. Default script read-only. `S4 DATA PIPELINE OK` target not yet PM-run.
- Final SQLite `warehouse_keuangan.db` via validated snapshot/atomic refresh, four dims, six facts, 2 held staging tables + metadata; monthly aggregation preaggregates leaf grain; accepted/pending/missing/zero separate, parent/facility/provenance/target/approval, cash/budget/reconcile, private snapshot and hashes. DA/DS views same DW; real-source candidates not merged into facts. EDA actual source counts + synthetic fixture, 10 findings. Runtime Go/Mongo unchanged, old analytics/ML warehouse not final. No Mongo schema/index/new collection, no user data/config changes, no real-source publication or opening correction, no model training or Git actions.
- Local evidence: 45 exact Go files stdlib-only, 66 main/19 subtests PASS; race cov datafinal86.0%, domain85.8%, repo80.1%; vet exit0. 9 Python DW tests and 14 Node final tests PASS; actual workbook audit & independent Go fixture+actual master+staging SQLite (506 demo reports,2530 leaf rows,1955+1489 staging,3869 master,integrity ok,FK0). Full module Go1.25.6 blocked in local 1.23.2; actual adapter/CLI live, PowerShell, mongodump/restore, actual import, browser and build Vite not run. New isolated Mongo `TestFinalS4MongoIntegration` prepared. FinalSystem acceptance now includes CLI build and Python tests. Details `docs/S4_DATA_PIPELINE.md`, `warehouse/ERD_KEUANGAN_FINAL.md`, manifest/evidence.
- [x] PM replace S2-S3; [x] audit workbook; [x] S4 implementation/test subset; [ ] PM replace S4; [ ] acceptance Windows full backend/CLI/frontend/ETL; [ ] optional demo import after backup; [ ] real-source review and opening reconciliation; [ ] browser QA; [ ] academic ML three algorithms / decision; [ ] deployment & S7 actual team handoff. Next S5+S6 combined as feasible; true history, real ML and public deployment remain blockers. Deadline 13 Desember 2026 23:59 WIB. Keep all previous bytes, no private data/env/DB/backup/dependencies in ZIP or Git. Rollback source only, not DB restore.

---
# Notebook penelitian

`01_eda.ipynb` dipindah dari `analytics/notebooks/01_eda.ipynb` dengan penyesuaian satu baris Python import path.
Output lama pada notebook berasal dari eksekusi sebelum migrasi; lakukan Run All
untuk mendapatkan hasil dari warehouse aktif saat ini.
Notebook baseline dan perbandingan model terpisah belum ada di ZIP; eksperimen
sebenarnya ada dalam `app/analytics/app/ml/train.py` dan test terkait.
Tambahkan notebook baru hanya jika diminta/dibutuhkan, jangan mengklaim sudah tersedia.
