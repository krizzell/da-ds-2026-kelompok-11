# ERD warehouse keuangan final S4 (PG-003)

Sumber read-only FinalStore snapshot, bukan koleksi revision mentah. Output privat `data/processed/warehouse_keuangan.db`. Schema: `schema_keuangan_final.sql`. Legacy `schema_keuangan.sql` dan `warehouse.db` tetap untuk histori, tidak dipakai sebagai final.

| Tabel | Grain / kunci | Hubungan |
|---|---|---|
| dim_huria | huria_id | master distrik/ressort denormalisasi, managed dan source duplicate |
| dim_kategori | huria_id,kategori_id | FK Huria, parent composite nullable, snapshot label ada di fact |
| dim_bulan | bulan YYYY-MM | tahun kalender dan akhir siklus Des-Nov |
| dim_minggu | minggu Minggu WIB | FK dim_bulan, awal Senin, H+3 |
| fact_saldo_awal | huria_id | opening, versi snapshot, kas/cadangan/tersedia |
| fact_pelaporan | huria_id,minggu,jenis | FK Huria/minggu, coverage, timestamp, provenance; missing bukan zero |
| fact_transaksi_mingguan | huria_id,minggu,jenis,kategori_id | FK fact_pelaporan dan dim_kategori; leaf rows, nominal tersimpan |
| fact_anggaran_bulanan | huria_id,bulan,kategori_id | FK bulan/kategori; expense plan, realisasi, reserve, closed |
| fact_validasi_bulanan | huria_id,bulan | FK Huria/bulan; current reported and accepted, status, sequence |
| fact_target_tahunan | huria_id,akhir_siklus | FK Huria; target, basis A/B, suggested, actual accepted |
| stg_warta_mingguan | record_id | source extraction HOLD, FK Huria, raw observations; not fact |
| stg_warta_bulanan | record_id | source extraction HOLD, FK Huria; not attributed to a week |
| metadata | key | contract, source hashes, snapshot timestamp, status |

View `vw_keuangan_bulanan` preaggregates fact leaf/budget/coverage before joining month validation, so approval nominal is never repeated per leaf. `vw_pusat_bulanan` central-only (private SQLite not RBAC). `vw_ds_penerimaan_bulanan` one row per owner/month, accepted, coverage and provenance counts; future ML must explicitly filter/source and use temporal split. Never join/sum held staging into operational facts. Schema creation and output replace occur only after full validation and closure of SQLite file handles. Read-only refresh after changes; keep previous valid snapshot if build fails.
