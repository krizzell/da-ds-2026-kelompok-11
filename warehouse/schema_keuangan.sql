-- Warehouse keuangan Huria. Tidak digunakan untuk transaksi CRUD.
PRAGMA foreign_keys=ON;
CREATE TABLE metadata (key TEXT PRIMARY KEY, value TEXT NOT NULL);
CREATE TABLE dim_huria (
    huria_id TEXT PRIMARY KEY, nama_huria TEXT NOT NULL,
    resort_id TEXT NOT NULL, nama_resort TEXT NOT NULL,
    distrik_id TEXT NOT NULL, nama_distrik TEXT NOT NULL,
    nomor_sumber TEXT, baris_sumber TEXT, keterangan TEXT, duplikat_nama INTEGER NOT NULL
);
CREATE TABLE dim_kategori (
    huria_id TEXT NOT NULL REFERENCES dim_huria(huria_id),
    kategori_id TEXT NOT NULL, nama TEXT NOT NULL, jenis TEXT NOT NULL CHECK(jenis IN ('PEMASUKAN','PENGELUARAN')),
    kelompok TEXT NOT NULL, berlaku_mulai TEXT NOT NULL, nonaktif_mulai TEXT,
    PRIMARY KEY(huria_id,kategori_id)
);
CREATE TABLE dim_bulan (bulan TEXT PRIMARY KEY, tahun INTEGER NOT NULL, nomor_bulan INTEGER NOT NULL);
CREATE TABLE dim_minggu (
    minggu_id TEXT PRIMARY KEY, bulan TEXT NOT NULL REFERENCES dim_bulan(bulan),
    tanggal_awal TEXT NOT NULL, tanggal_akhir TEXT NOT NULL,
    minggu_ke INTEGER NOT NULL CHECK(minggu_ke BETWEEN 1 AND 5), tenggat TEXT NOT NULL
);
CREATE TABLE fact_saldo_awal (
    huria_id TEXT PRIMARY KEY REFERENCES dim_huria(huria_id), minggu_awal TEXT NOT NULL,
    saldo_awal INTEGER NOT NULL CHECK(saldo_awal>=0), versi_sumber INTEGER NOT NULL
);
CREATE TABLE fact_pelaporan (
    huria_id TEXT NOT NULL REFERENCES dim_huria(huria_id), minggu_id TEXT NOT NULL REFERENCES dim_minggu(minggu_id),
    jenis TEXT NOT NULL CHECK(jenis IN ('PEMASUKAN','PENGELUARAN')),
    status TEXT NOT NULL, pertama_simpan TEXT, terakhir_ubah TEXT,
    PRIMARY KEY(huria_id,minggu_id,jenis)
);
CREATE TABLE fact_keuangan_mingguan (
    huria_id TEXT NOT NULL, minggu_id TEXT NOT NULL, jenis TEXT NOT NULL, kategori_id TEXT NOT NULL,
    nama_saat_lapor TEXT NOT NULL, kelompok_saat_lapor TEXT NOT NULL,
    nominal INTEGER NOT NULL CHECK(nominal>=0), dicentang INTEGER NOT NULL CHECK(dicentang IN (0,1)),
    bagian_huria INTEGER NOT NULL CHECK(bagian_huria>=0), bagian_pusat INTEGER NOT NULL CHECK(bagian_pusat>=0),
    PRIMARY KEY(huria_id,minggu_id,jenis,kategori_id),
    FOREIGN KEY(huria_id,minggu_id,jenis) REFERENCES fact_pelaporan(huria_id,minggu_id,jenis),
    FOREIGN KEY(huria_id,kategori_id) REFERENCES dim_kategori(huria_id,kategori_id),
    CHECK(dicentang=1 OR nominal=0),
    CHECK((jenis='PEMASUKAN' AND nominal=bagian_huria+bagian_pusat) OR
          (jenis='PENGELUARAN' AND bagian_huria=0 AND bagian_pusat=0))
);
CREATE TABLE fact_rencana_bulanan (
    huria_id TEXT NOT NULL, bulan TEXT NOT NULL REFERENCES dim_bulan(bulan),
    jenis TEXT NOT NULL CHECK(jenis IN ('PEMASUKAN','PENGELUARAN')), kategori_id TEXT NOT NULL,
    nama_saat_rencana TEXT NOT NULL, kelompok_saat_rencana TEXT NOT NULL,
    nominal_rencana INTEGER NOT NULL CHECK(nominal_rencana>=0), dicentang INTEGER NOT NULL CHECK(dicentang IN (0,1)),
    terakhir_ubah TEXT NOT NULL, bulan_ditutup INTEGER NOT NULL CHECK(bulan_ditutup IN (0,1)),
    PRIMARY KEY(huria_id,bulan,jenis,kategori_id),
    FOREIGN KEY(huria_id,kategori_id) REFERENCES dim_kategori(huria_id,kategori_id),
    CHECK(dicentang=1 OR nominal_rencana=0)
);
CREATE INDEX ix_keuangan_periode ON fact_keuangan_mingguan(minggu_id,jenis);
CREATE INDEX ix_rencana_bulan ON fact_rencana_bulanan(bulan,jenis);
CREATE VIEW v_rekap_bulanan AS
SELECT k.huria_id, w.bulan, k.kategori_id, k.jenis,
       SUM(k.nominal) nominal, SUM(k.bagian_huria) bagian_huria, SUM(k.bagian_pusat) bagian_pusat,
       COUNT(*) jumlah_baris
FROM fact_keuangan_mingguan k JOIN dim_minggu w USING(minggu_id)
GROUP BY k.huria_id,w.bulan,k.kategori_id,k.jenis;
CREATE VIEW v_realisasi_rencana AS
SELECT p.*, CASE WHEN p.jenis='PEMASUKAN' THEN r.bagian_huria ELSE r.nominal END realisasi,
       CASE WHEN p.nominal_rencana>0 AND r.jumlah_baris IS NOT NULL THEN
           100.0 * (CASE WHEN p.jenis='PEMASUKAN' THEN r.bagian_huria ELSE r.nominal END)/p.nominal_rencana
       END persentase
FROM fact_rencana_bulanan p LEFT JOIN v_rekap_bulanan r
ON p.huria_id=r.huria_id AND p.bulan=r.bulan AND p.jenis=r.jenis AND p.kategori_id=r.kategori_id;
