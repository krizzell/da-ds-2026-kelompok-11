# Rujukan aktif PG-003

Hasil PG-003 terbaru mencakup 7.595 pos, integritas relasi dan pembandingan sumber. Lihat docs/qa/HASIL.md, docs/IMPLEMENTASI_PG003.md, docs/EDA_TEMUAN.md serta label asal data. Bagian setelah garis adalah hasil historis.

---

## Arsip sebelum penyerahan PG-003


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
# Laporan Kualitas Data & Hasil ETL

- Dibuat otomatis oleh `etl/build_warehouse.py` pada 2026-11-26 03:29 UTC
- Sumber data: **mongo (MongoDB)**
- Huria terdaftar: **56**, Huria yang memiliki data operasional: **56**

## 1. Jumlah baris di warehouse

| Tabel | Jumlah baris |
|---|---:|
| `dim_waktu` | 7.890 |
| `dim_distrik` | 6 |
| `dim_resort` | 14 |
| `dim_huria` | 56 |
| `dim_kategori` | 8 |
| `dim_jenis_pelean` | 4 |
| `dim_sesi` | 98 |
| `dim_peruntukan` | 2 |
| `fact_kehadiran` | 7.940 |
| `fact_pelean` | 31.760 |
| `fact_pemasukan` | 18.341 |
| `fact_alokasi` | 36.682 |
| `fact_setoran` | 8.736 |
| `fact_kewajiban_setoran` | 8.792 |
| `fact_pembayaran_alokasi` | 18.073 |

## 2. Kualitas data sebelum vs sesudah pembersihan

Nilai = persen baris yang lolos aturan (100% = tidak ada masalah).

| Tabel | Dimensi | Aturan | Sebelum | Sesudah | Masalah (sebelum) |
|---|---|---|---:|---:|---:|
| huria | completeness | id_huria terisi | 100.00% | 100.00% | 0 |
| huria | completeness | nama_huria terisi | 100.00% | 100.00% | 0 |
| huria | completeness | nama_resort terisi | 100.00% | 100.00% | 0 |
| huria | completeness | nama_distrik terisi | 100.00% | 100.00% | 0 |
| huria | completeness | jumlah_jemaat terisi | 100.00% | 100.00% | 0 |
| huria | uniqueness | kunci unik (id_huria) | 100.00% | 100.00% | 0 |
| kategori | completeness | id_huria terisi | 100.00% | 100.00% | 0 |
| kategori | completeness | id_kategori terisi | 100.00% | 100.00% | 0 |
| kategori | completeness | nama_kategori terisi | 100.00% | 100.00% | 0 |
| kategori | uniqueness | kunci unik (id_huria, id_kategori) | 100.00% | 100.00% | 0 |
| sesi | completeness | id_sesi terisi | 100.00% | 100.00% | 0 |
| sesi | completeness | nama_sesi terisi | 100.00% | 100.00% | 0 |
| sesi | completeness | tanggal terisi | 100.00% | 100.00% | 0 |
| sesi | completeness | jumlah_hadir terisi | 100.00% | 100.00% | 0 |
| sesi | validity | tanggal format YYYY-MM-DD | 100.00% | 100.00% | 0 |
| sesi | validity | jumlah_hadir numerik >= 0 | 100.00% | 100.00% | 0 |
| sesi | uniqueness | kunci unik (id_huria, id_sesi) | 100.00% | 100.00% | 0 |
| pelean | completeness | id_sesi terisi | 100.00% | 100.00% | 0 |
| pelean | completeness | jenis terisi | 100.00% | 100.00% | 0 |
| pelean | completeness | nominal terisi | 100.00% | 100.00% | 0 |
| pelean | validity | nominal numerik >= 0 | 100.00% | 100.00% | 0 |
| pelean | uniqueness | kunci unik (id_huria, id_sesi, jenis) | 100.00% | 100.00% | 0 |
| pemasukan | completeness | id_transaksi terisi | 100.00% | 100.00% | 0 |
| pemasukan | completeness | tanggal terisi | 100.00% | 100.00% | 0 |
| pemasukan | completeness | nominal terisi | 100.00% | 100.00% | 0 |
| pemasukan | completeness | id_kategori terisi | 100.00% | 100.00% | 0 |
| pemasukan | validity | tanggal format YYYY-MM-DD | 100.00% | 100.00% | 0 |
| pemasukan | validity | nominal numerik >= 0 | 100.00% | 100.00% | 0 |
| pemasukan | uniqueness | kunci unik (id_huria, id_transaksi) | 100.00% | 100.00% | 0 |
| alokasi | completeness | id_alokasi terisi | 100.00% | 100.00% | 0 |
| alokasi | completeness | id_transaksi terisi | 100.00% | 100.00% | 0 |
| alokasi | completeness | peruntukan terisi | 100.00% | 100.00% | 0 |
| alokasi | completeness | nominal terisi | 100.00% | 100.00% | 0 |
| alokasi | validity | nominal numerik >= 0 | 100.00% | 100.00% | 0 |
| alokasi | uniqueness | kunci unik (id_huria, id_alokasi) | 100.00% | 100.00% | 0 |
| setoran | completeness | id_setoran terisi | 100.00% | 100.00% | 0 |
| setoran | completeness | tanggal_setor terisi | 100.00% | 100.00% | 0 |
| setoran | completeness | total_setoran terisi | 100.00% | 100.00% | 0 |
| setoran | validity | tanggal_setor format YYYY-MM-DD | 100.00% | 100.00% | 0 |
| setoran | validity | total_setoran numerik >= 0 | 100.00% | 100.00% | 0 |
| setoran | uniqueness | kunci unik (id_huria, id_setoran) | 100.00% | 100.00% | 0 |
| rincian | completeness | id_rincian terisi | 100.00% | 100.00% | 0 |
| rincian | completeness | id_setoran terisi | 100.00% | 100.00% | 0 |
| rincian | completeness | id_alokasi terisi | 100.00% | 100.00% | 0 |
| rincian | completeness | nominal_dilunasi terisi | 100.00% | 100.00% | 0 |
| rincian | validity | nominal_dilunasi numerik >= 0 | 100.00% | 100.00% | 0 |
| rincian | uniqueness | kunci unik (id_huria, id_rincian) | 100.00% | 100.00% | 0 |
| pemasukan | consistency | total alokasi = nominal transaksi | 100.00% | 100.00% | 0 |
| setoran | consistency | total setoran = jumlah rincian | 100.00% | 100.00% | 0 |
| alokasi | consistency | alokasi menunjuk transaksi yang ada | 100.00% | 100.00% | 0 |
| pelean | consistency | pelean menunjuk sesi yang ada | 100.00% | 100.00% | 0 |

## 3. Perbaikan yang dilakukan ETL

Tidak ada baris yang perlu dibuang atau diperbaiki pada sumber ini.

## 4. Catatan penting

- 0 dari 56 Huria belum memiliki data operasional (sesi ibadah, pemasukan, setoran). Huria tersebut tetap ada di `dim_huria` namun tidak punya fakta.
- Aturan *consistency* mengikuti aturan bisnis keuangan HKBP: total alokasi harus sama dengan nominal transaksi, dan total setoran harus sama dengan jumlah rincian pelunasan.
