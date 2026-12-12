# Temuan EDA PG-003 · 12 Desember 2026

Sumber perhitungan adalah snapshot SQLite di paket data privat. H-1657 adalah Balige dan H-520 adalah Simaremare Jae. Sumbu waktu menggunakan minggu penutup dan bulan kalender. Nominal dalam rupiah. Enam bagian di notebook 01_EDA menyertakan tabel perhitungan dan grafik.

1. **Kelengkapan.** Per 12 Desember, setiap pasangan Huria–jenis mencatat 205 dari 206 minggu wajib (99,51%). Minggu kosong disimpan sebagai missing. Denominator mencakup minggu Desember yang telah selesai, sedangkan dataset contoh berakhir pada November.
2. **Nilai sumber Balige.** Sebanyak 126 dari 205 minggu pemasukan memakai agregat bruto sumber Balige. Sisanya 79 minggu sintetis. Seluruh 205 minggu Simaremare Jae merupakan skenario. Perbandingan antargereja hanya menggambarkan komposisi dataset ini.
3. **Fasilitas.** Jumlah nominal yang masuk ke bagian Pusat dari seluruh baris pemasukan fasilitas adalah Rp0. Total bruto fasilitas pada baris tercatat adalah Rp581.830.000. Pembagian tersimpan per kategori dan tidak diterapkan ulang saat agregasi.
4. **Pencilan.** Pada pemasukan positif, terdapat 58 baris Balige dan 0 baris Simaremare Jae di atas Q3 + 1,5 × IQR masing-masing. Pencilan Balige tetap disertakan dalam total dan ringkasan distribusi.
5. **Kontribusi.** Kelompok bagian lokal terbesar di Balige adalah Persembahan ibadah (Rp2.337.566.670). Untuk Simaremare Jae, kelompok terbesar adalah Persembahan ibadah (Rp566.704.800). Perbandingan kelompok menggunakan rupiah bagian lokal untuk mencakup fasilitas.
6. **Pengakuan Pusat.** Pada 96 bulan–Huria dalam snapshot terdapat 71 diterima, 23 siap ditinjau dan 2 belum dilaporkan. Total aktif yang diterima dalam skenario adalah Rp3.565.127.280. Jumlah target dan realisasi dihitung per Huria per siklus Desember–November.

Korelasi Pearson antarkedua deret alokasi Pusat bulanan lengkap adalah −0,038. Korelasi lag satu bulan Balige 0,491 dan Simaremare Jae −0,041. Ini deskripsi skenario, tanpa kesimpulan kausal.

Riwayat waktu impor, lama persetujuan, keterlambatan organisasi dan pola musiman dalam data simulasi memiliki keterbatasan. Waktu impor merekam pembentukan skenario. Kesimpulan sebab-akibat atau perilaku aktual pengurus membutuhkan data observasi tambahan.

---

## Arsip sebelum penyerahan PG-003


## CHECKPOINT AKTIF S4 | 11 Desember 2026

- PM konfirmasi replace S2-S3; baseline 481 file dari HKBP(1).zip + S1B-2A/2B-1/2B-2/3A/FINAL/S2-S3, semua CRC dan hash patch cocok. S1B-3A/S1B-FINAL/S2-S3 Windows acceptance masih DEFERRED (bukan PASS). Instruksi PM: ZIP besar koheren, file lengkap terdampak saja, manual acceptance gabungan akhir, jangan banyak subpaket.
- S4 source audit actual: workbook Ringkas dibandingkan detail 1955 row/130 kandidat Minggu, 1369 exact ordinary, 307 100% lokal, 237 transitori, 39 khusus, 3 selisih, 3 minggu multi-report, 14 date mismatch. 0 minggu seluruh detail exact ordinary; semua HOLD sampai completeness, alokasi khusus, duplikasi dan tanggal diklarifikasi. 1489 monthly/791 expense/28 bulan, tanpa atribusi mingguan palsu. Kandidat saldo awal Balige Jan2023 berbeda dari Rp300.000 demo; immutable opening tidak diubah. National 3869 rows/47 months/545529 cells, definisi nominal belum terkonfirmasi, tidak masuk fact/train. Data asli tidak disertakan; tidak ada verifikasi ulang 149 Word.
- S4 code: `etl/prepare_final_sources.py` pinned workbooks + staging private; `cmd/data-final` dan `internal/datafinal` offline read-only snapshot/opt-in synthetic demo, exact pristine initial H-520 205 weeks 2023-Nov2026 & H-1657 48 weeks 2026-Nov2026, 506 reports/2530 leaf rows, 300000 opening each retained, deterministic hand-designed, no approval/target/plan/close fabricated. Audit version2 proof, per-owner CAS/readback, partial resume only identical v2, no overwrite of edited owner; no actual database changes by AI. History event + global UI demo banner. Stop all writers, port8082 lock only normal runtime. Backup `mongodump` before script's explicit demo import; no restore test claimed. Default script read-only. `S4 DATA PIPELINE OK` target not yet PM-run.
- Final SQLite `warehouse_keuangan.db` via validated snapshot/atomic refresh, four dims, six facts, 2 held staging tables + metadata; monthly aggregation preaggregates leaf grain; accepted/pending/missing/zero separate, parent/facility/provenance/target/approval, cash/budget/reconcile, private snapshot and hashes. DA/DS views same DW; real-source candidates not merged into facts. EDA actual source counts + synthetic fixture, 10 findings. Runtime Go/Mongo unchanged, old analytics/ML warehouse not final. No Mongo schema/index/new collection, no user data/config changes, no real-source publication or opening correction, no model training or Git actions.
- Local evidence: 45 exact Go files stdlib-only, 66 main/19 subtests PASS; race cov datafinal86.0%, domain85.8%, repo80.1%; vet exit0. 9 Python DW tests and 14 Node final tests PASS; actual workbook audit & independent Go fixture+actual master+staging SQLite (506 demo reports,2530 leaf rows,1955+1489 staging,3869 master,integrity ok,FK0). Full module Go1.25.6 blocked in local 1.23.2; actual adapter/CLI live, PowerShell, mongodump/restore, actual import, browser and build Vite not run. New isolated Mongo `TestFinalS4MongoIntegration` prepared. FinalSystem acceptance now includes CLI build and Python tests. Details `docs/S4_DATA_PIPELINE.md`, `warehouse/ERD_KEUANGAN_FINAL.md`, manifest/evidence.
- [x] PM replace S2-S3; [x] audit workbook; [x] S4 implementation/test subset; [ ] PM replace S4; [ ] acceptance Windows full backend/CLI/frontend/ETL; [ ] optional demo import after backup; [ ] real-source review and opening reconciliation; [ ] browser QA; [ ] academic ML three algorithms / decision; [ ] deployment & S7 actual team handoff. Next S5+S6 combined as feasible; true history, real ML and public deployment remain blockers. Deadline 13 Desember 2026 23:59 WIB. Keep all previous bytes, no private data/env/DB/backup/dependencies in ZIP or Git. Rollback source only, not DB restore.

---
# EDA & Temuan Awal

Dibuat otomatis oleh `etl/eda.py` dari data warehouse.

## 1. Statistik deskriptif

**Kehadiran per sesi (jiwa)**

|       |   nilai |
|:------|--------:|
| count |   7.94  |
| mean  |   2.656 |
| std   |   2.644 |
| min   |  87     |
| 25%   | 400     |
| 50%   |   1.83  |
| 75%   |   4.37  |
| max   |  15.455 |

**Pelean per sesi (Rp)**

|       | nilai       |
|:------|:------------|
| count | 7.940       |
| mean  | 42.854.622  |
| std   | 42.722.147  |
| min   | 1.876.000   |
| 25%   | 9.453.250   |
| 50%   | 29.424.500  |
| 75%   | 63.697.000  |
| max   | 319.335.000 |

**Nominal transaksi pemasukan (Rp)**

|       | nilai       |
|:------|:------------|
| count | 18.341      |
| mean  | 31.794.240  |
| std   | 37.594.840  |
| min   | 296.000     |
| 25%   | 6.207.000   |
| 50%   | 16.720.000  |
| 75%   | 44.768.000  |
| max   | 358.112.000 |

## 2. Korelasi (kehadiran, pelean, jemaat)

|               |   hadir |   pelean |   jumlah_jemaat |
|:--------------|--------:|---------:|----------------:|
| hadir         |   1     |    0.93  |           0.469 |
| pelean        |   0.93  |    1     |           0.475 |
| jumlah_jemaat |   0.469 |    0.475 |           1     |

## 3. Temuan (≥ 5)

1. **Pelean hampir berbanding lurus dengan kehadiran** (Pearson r = 0.930); rata-rata pelean per jemaat hadir Rp 19.069 (simpangan baku Rp 5.554).
2. **Skala Huria sangat timpang**: rata-rata pelean per sesi HKBP Medan Kota (Rp 96.088.299) adalah 8.7x Tanding (Rp 11.081.617); analisis lintas Huria harus dinormalisasi (per jemaat / per hadir).
3. **Perbedaan antar sesi ibadah**: kehadiran rata-rata 'Ibadah Minggu' 321 jiwa vs 'Ibadah Minggu Tahun Baru' 412 jiwa (selisih 2%).
4. **Pemasukan memuncak pada 2024-03** sebesar 4.0x rata-rata bulanan (terendah 2005-05: 0.0x; bulan berjalan 2026-10 tidak dihitung) - pola musiman pesta/hari raya.
5. **Konsentrasi kategori**: 'Pelean Minggu' menyumbang 58% total pemasukan, diikuti 'Iuran Taon (Guguan)' (17%).
6. **Aturan alokasi stabil**: 55.0% pemasukan dialokasikan ke Setoran Pusat dan 45.0% ke Kas Huria; 99.7% alokasi pusat sudah dilunasi (sisanya adalah bulan yang belum jatuh tempo).
7. **Cakupan data tidak merata**: hanya 56 dari 56 Huria memiliki data operasional; Huria lain tidak dapat dianalisis/diprediksi sampai datanya dicatat.
8. **Outlier**: 34 sesi (dari 7940) keluar dari batas IQR per Huria; contoh terbesar HKBP Medan Kota pada 2026-04-05 - bertepatan dengan hari raya.
