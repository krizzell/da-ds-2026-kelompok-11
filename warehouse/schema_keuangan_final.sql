-- PG-003 local analytical snapshot. No credentials and no writes to MongoDB.
PRAGMA foreign_keys=ON;
CREATE TABLE metadata(key TEXT PRIMARY KEY, value TEXT NOT NULL);
CREATE TABLE dim_huria(huria_id TEXT PRIMARY KEY,nama_huria TEXT NOT NULL,ressort_id TEXT NOT NULL,nama_ressort TEXT NOT NULL,distrik_id TEXT NOT NULL,nama_distrik TEXT NOT NULL,managed INTEGER NOT NULL CHECK(managed IN(0,1)),source_row TEXT,source_duplicate INTEGER NOT NULL CHECK(source_duplicate IN(0,1)));
CREATE TABLE dim_kategori(huria_id TEXT NOT NULL REFERENCES dim_huria, kategori_id TEXT NOT NULL,nama TEXT NOT NULL,jenis TEXT NOT NULL CHECK(jenis IN('PEMASUKAN','PENGELUARAN')),kelompok TEXT NOT NULL,parent_id TEXT,fasilitas INTEGER NOT NULL CHECK(fasilitas IN(0,1)),berlaku_mulai TEXT NOT NULL,nonaktif_mulai TEXT,periode_lama_json TEXT NOT NULL,PRIMARY KEY(huria_id,kategori_id),FOREIGN KEY(huria_id,parent_id) REFERENCES dim_kategori(huria_id,kategori_id) DEFERRABLE INITIALLY DEFERRED);
CREATE TABLE dim_bulan(bulan TEXT PRIMARY KEY,tahun INTEGER NOT NULL,nomor_bulan INTEGER NOT NULL CHECK(nomor_bulan BETWEEN 1 AND 12),akhir_siklus INTEGER NOT NULL);
CREATE TABLE dim_minggu(minggu TEXT PRIMARY KEY,bulan TEXT NOT NULL REFERENCES dim_bulan,awal TEXT NOT NULL,akhir TEXT NOT NULL,nomor_minggu INTEGER NOT NULL,jatuh_tempo TEXT NOT NULL);
CREATE TABLE fact_saldo_awal(huria_id TEXT PRIMARY KEY REFERENCES dim_huria,mulai TEXT NOT NULL,saldo_awal_rp INTEGER NOT NULL CHECK(saldo_awal_rp>=0),versi INTEGER NOT NULL,saldo_tercatat_rp INTEGER NOT NULL,cadangan_rp INTEGER NOT NULL,kas_tersedia_rp INTEGER NOT NULL,provenance TEXT NOT NULL);
CREATE TABLE fact_pelaporan(huria_id TEXT NOT NULL REFERENCES dim_huria,minggu TEXT NOT NULL REFERENCES dim_minggu,jenis TEXT NOT NULL CHECK(jenis IN('PEMASUKAN','PENGELUARAN')),expected INTEGER NOT NULL CHECK(expected IN(0,1)),reported INTEGER NOT NULL CHECK(reported IN(0,1)),status TEXT NOT NULL,first_saved TEXT,updated TEXT,provenance TEXT NOT NULL,PRIMARY KEY(huria_id,minggu,jenis),CHECK(reported<=expected),CHECK((reported=0 AND first_saved IS NULL AND updated IS NULL) OR (reported=1 AND first_saved IS NOT NULL AND updated IS NOT NULL)));
CREATE TABLE fact_transaksi_mingguan(huria_id TEXT NOT NULL,minggu TEXT NOT NULL,jenis TEXT NOT NULL,kategori_id TEXT NOT NULL,nama_snapshot TEXT NOT NULL,parent_id_snapshot TEXT,parent_name_snapshot TEXT,kelompok_snapshot TEXT NOT NULL,fasilitas INTEGER NOT NULL CHECK(fasilitas IN(0,1)),checked INTEGER NOT NULL CHECK(checked IN(0,1)),nominal_rp INTEGER NOT NULL CHECK(nominal_rp>=0),huria_rp INTEGER NOT NULL CHECK(huria_rp>=0),pusat_rp INTEGER NOT NULL CHECK(pusat_rp>=0),provenance TEXT NOT NULL,PRIMARY KEY(huria_id,minggu,jenis,kategori_id),FOREIGN KEY(huria_id,minggu,jenis) REFERENCES fact_pelaporan,FOREIGN KEY(huria_id,kategori_id) REFERENCES dim_kategori, CHECK((jenis='PEMASUKAN' AND nominal_rp=huria_rp+pusat_rp) OR (jenis='PENGELUARAN' AND huria_rp=0 AND pusat_rp=0)), CHECK(fasilitas=0 OR pusat_rp=0));
CREATE TABLE fact_anggaran_bulanan(huria_id TEXT NOT NULL,bulan TEXT NOT NULL REFERENCES dim_bulan,kategori_id TEXT NOT NULL,nama_snapshot TEXT NOT NULL,anggaran_rp INTEGER NOT NULL CHECK(anggaran_rp>=0),realisasi_rp INTEGER NOT NULL CHECK(realisasi_rp>=0),cadangan_rp INTEGER NOT NULL CHECK(cadangan_rp>=0),ditutup INTEGER NOT NULL CHECK(ditutup IN(0,1)),updated TEXT NOT NULL,PRIMARY KEY(huria_id,bulan,kategori_id),FOREIGN KEY(huria_id,kategori_id) REFERENCES dim_kategori);
CREATE TABLE fact_validasi_bulanan(huria_id TEXT NOT NULL REFERENCES dim_huria,bulan TEXT NOT NULL REFERENCES dim_bulan,status TEXT NOT NULL,expected INTEGER NOT NULL,reported INTEGER NOT NULL,calendar_complete INTEGER NOT NULL,pusat_dilaporkan_rp INTEGER,pusat_diterima_rp INTEGER,sequence INTEGER NOT NULL,accepted_at TEXT,PRIMARY KEY(huria_id,bulan),CHECK(reported<=expected),CHECK((status='ACCEPTED' AND pusat_diterima_rp IS NOT NULL) OR (status<>'ACCEPTED' AND pusat_diterima_rp IS NULL)));
CREATE TABLE fact_target_tahunan(huria_id TEXT NOT NULL REFERENCES dim_huria,akhir_siklus INTEGER NOT NULL,sequence INTEGER NOT NULL,target_rp INTEGER NOT NULL CHECK(target_rp>=0),actual_rp INTEGER,basis_a_rp INTEGER,basis_b_rp INTEGER,rekomendasi_rp INTEGER,accepted_months INTEGER NOT NULL,complete INTEGER NOT NULL,method TEXT NOT NULL,set_at TEXT NOT NULL,PRIMARY KEY(huria_id,akhir_siklus));
CREATE INDEX ix_transaksi_periode ON fact_transaksi_mingguan(minggu,jenis);
CREATE INDEX ix_transaksi_kelompok ON fact_transaksi_mingguan(kelompok_snapshot,minggu);
CREATE INDEX ix_validasi_status ON fact_validasi_bulanan(status,bulan);
-- One row per owner/month; do not join monthly validation onto every leaf
-- row and sum it again. Missing income/expense remains NULL.
CREATE VIEW vw_keuangan_bulanan AS
WITH amounts AS (
 SELECT t.huria_id,w.bulan,
 sum(CASE WHEN t.jenis='PEMASUKAN' THEN t.nominal_rp END) bruto_rp,
 sum(CASE WHEN t.jenis='PEMASUKAN' THEN t.huria_rp END) huria_rp,
 sum(CASE WHEN t.jenis='PEMASUKAN' THEN t.pusat_rp END) pusat_rp,
 sum(CASE WHEN t.jenis='PENGELUARAN' THEN t.nominal_rp END) pengeluaran_rp
 FROM fact_transaksi_mingguan t JOIN dim_minggu w ON w.minggu=t.minggu GROUP BY t.huria_id,w.bulan
), budget AS (
 SELECT huria_id,bulan,sum(anggaran_rp) anggaran_rp,sum(cadangan_rp) cadangan_rp FROM fact_anggaran_bulanan GROUP BY huria_id,bulan
), coverage AS (
 SELECT p.huria_id,w.bulan,sum(CASE WHEN p.jenis='PEMASUKAN' THEN p.expected ELSE 0 END) income_expected,
 sum(CASE WHEN p.jenis='PEMASUKAN' THEN p.reported ELSE 0 END) income_reported,
 sum(CASE WHEN p.jenis='PENGELUARAN' THEN p.expected ELSE 0 END) expense_expected,
 sum(CASE WHEN p.jenis='PENGELUARAN' THEN p.reported ELSE 0 END) expense_reported
 FROM fact_pelaporan p JOIN dim_minggu w ON w.minggu=p.minggu GROUP BY p.huria_id,w.bulan
)
SELECT v.huria_id,v.bulan,a.bruto_rp,a.huria_rp,a.pusat_rp,a.pengeluaran_rp,b.anggaran_rp,b.cadangan_rp,v.status,v.pusat_diterima_rp,c.income_expected,c.income_reported,c.expense_expected,c.expense_reported
FROM fact_validasi_bulanan v LEFT JOIN amounts a ON a.huria_id=v.huria_id AND a.bulan=v.bulan LEFT JOIN budget b ON b.huria_id=v.huria_id AND b.bulan=v.bulan LEFT JOIN coverage c ON c.huria_id=v.huria_id AND c.bulan=v.bulan;
-- Pusat view has no local/bruto/expense/facility columns. SQLite itself is
-- private analytical storage, NOT an authorization boundary or public API.
CREATE VIEW vw_pusat_bulanan AS SELECT huria_id,bulan,status,expected,reported,calendar_complete,pusat_dilaporkan_rp,pusat_diterima_rp,sequence,accepted_at FROM fact_validasi_bulanan;
-- Shared monthly grain for DA/DS. No training claim: provenance and coverage
-- must be filtered explicitly, and future variables must never become features.
CREATE VIEW vw_ds_penerimaan_bulanan AS
WITH origins AS (
 SELECT p.huria_id,w.bulan,
 sum(CASE WHEN p.reported=1 AND p.provenance IN('DEMO_SYNTHETIC','DEMO_EDITED','MODEL_SCENARIO','MODEL_EDITED') THEN 1 ELSE 0 END) demo_weeks,
 sum(CASE WHEN p.reported=1 AND p.provenance='MANUAL_UNVERIFIED' THEN 1 ELSE 0 END) manual_unverified_weeks,
 sum(CASE WHEN p.reported=1 AND p.provenance='UNKNOWN_ORIGIN' THEN 1 ELSE 0 END) unknown_weeks
 FROM fact_pelaporan p JOIN dim_minggu w USING(minggu) WHERE p.jenis='PEMASUKAN' GROUP BY p.huria_id,w.bulan
)
SELECT v.huria_id,v.bulan,h.distrik_id,h.ressort_id,v.status,v.expected,v.reported,v.calendar_complete,v.pusat_dilaporkan_rp,v.pusat_diterima_rp,
 coalesce(o.demo_weeks,0) demo_weeks,coalesce(o.manual_unverified_weeks,0) manual_unverified_weeks,coalesce(o.unknown_weeks,0) unknown_weeks
FROM fact_validasi_bulanan v JOIN dim_huria h USING(huria_id) LEFT JOIN origins o ON o.huria_id=v.huria_id AND o.bulan=v.bulan;
-- Source staging, deliberately outside the operational fact/view join graph.
-- These are candidates from the supplied extraction, not verified transactions.
CREATE TABLE stg_warta_mingguan(record_id TEXT PRIMARY KEY,huria_id TEXT NOT NULL REFERENCES dim_huria,source_id TEXT NOT NULL,laporan_id TEXT NOT NULL,sheet TEXT NOT NULL,source_row INTEGER NOT NULL,week_candidate TEXT NOT NULL,source_date TEXT,warta_date TEXT,kind TEXT NOT NULL,category_candidate TEXT,group_candidate TEXT,sub_category TEXT,gross_observed INTEGER,local_observed INTEGER,central_observed INTEGER,transitori_observed INTEGER,allocation_label TEXT,source_status TEXT,ordinary_exact INTEGER NOT NULL CHECK(ordinary_exact IN(0,1)),disposition TEXT NOT NULL CHECK(disposition='HOLD_WEEK_REVIEW'),flags_json TEXT NOT NULL,raw_json TEXT NOT NULL);
CREATE TABLE stg_warta_bulanan(record_id TEXT PRIMARY KEY,huria_id TEXT NOT NULL REFERENCES dim_huria,source_id TEXT NOT NULL,laporan_id TEXT NOT NULL,sheet TEXT NOT NULL,source_row INTEGER NOT NULL,month_candidate TEXT NOT NULL,warta_date TEXT,kind TEXT NOT NULL,category_candidate TEXT,group_candidate TEXT,gross_observed INTEGER,local_income_observed INTEGER,local_expense_observed INTEGER,central_income_observed INTEGER,central_expense_observed INTEGER,source_status TEXT,disposition TEXT NOT NULL CHECK(disposition='HOLD_MONTHLY_NO_WEEKLY_ATTRIBUTION'),raw_json TEXT NOT NULL);
CREATE INDEX ix_stg_warta_minggu ON stg_warta_mingguan(week_candidate,source_status);
CREATE INDEX ix_stg_warta_bulan ON stg_warta_bulanan(month_candidate,kind);
