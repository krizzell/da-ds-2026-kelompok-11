# Data dictionary MongoDB — tahap backend

Database development: `hkbp_keuangan_huria_dev`, terpisah dari `HKBP` dan `hkbp_keuangan_dev` (patch yang ditarik). Seluruh keuangan bertanda SIMULASI. ID H-1657 dan H-520 berasal dari nomor baris laporan, bukan ID resmi organisasi. 34 label distrik termasuk persiapan, 858 pasangan distrik/resort, 3869 baris unit; satu jalur nama ganda tetap dipisah dengan ID internal.

| Collection | Grain / primary key | Isi |
|---|---|---|
| pusat | `_id=P-HKBP` | name |
| distrik | `_id=D-...` | name, parent=P-HKBP |
| resort | `_id=R-...` | name, parent=distrik |
| huria | `_id=H-...` | name, parent=resort, sourceNo, sourceRow, note, duplicate |
| users | `_id=email` | passwordHash bcrypt, role HURIA/PUSAT_HKBP, huriaId dan label wilayah |
| sessions | `_id=SHA256(token)` | email, expires (TTL 0) |
| kelompok_kategori | `_id=kind/group` | kind, name |
| aturan_klasifikasi | `_id=R-...` | priority, kind, group, keywords |
| aturan_alokasi | `_id=standar` | huriaPercent 45, pusatPercent 55, metadata aturan |
| aturan_pelaporan | `_id=standar` | startDay, endDay, timezone, deadlineDays, monthBasis |
| saldo_awal | `_id=revisionID` | huriaId, key=opening, value rupiah |
| keuangan_huria | `_id=huriaId` | version, start (Minggu), openingRef, refs map collection->logical key->revisionID, lastAudit |
| kategori_keuangan | `_id=revisionID` | huriaId, key=categoryID, value{id,name,kind,group,from,until?} |
| laporan_mingguan | `_id=revisionID` | huriaId, key=week/kind, value{week,kind,rows,firstSaved,updated} |
| rencana_bulanan | `_id=revisionID` | huriaId, key=month/kind, value{month,kind,rows,updated} |
| penutupan_bulanan | `_id=revisionID` | huriaId, key=YYYY-MM, value=YYYY-MM |
| riwayat_perubahan | `_id=auditID` | huriaId, previous, version, change{at,actor,action,before,reason}, before (head lama) |
| metadata | `_id=hkbp-keuangan` | source, finance=SIMULASI, schema=huria-revisi-terpisah, seededAt, allocation, calendar, deadlineDays |

Row laporan/rencana: `categoryId` string, `name`, `group` snapshot label, `amount` int64 rupiah (>=0), `checked` boolean, `local`, `central` int64 (alokasi hanya untuk report PEMASUKAN; row plan `amount` adalah target/cadangan). `week` YYYY-MM-DD hari Minggu, start/end/deadline dihitung backend dengan aturan tetap. Waktu simpan UTC RFC3339Nano. Month YYYY-MM. `until` batas nonaktif eksklusif. Unique _id indeks MongoDB; kunci laporan aktif dan rencana unik di map head; revisi historis sengaja boleh berbagi logical key, sehingga jangan membuat unique index mentah pada huriaId+key. Index parent untuk drilldown, huriaId+key untuk inspeksi revisi. `sessions.expires` TTL.

## SQLite
`warehouse/schema_keuangan.sql` berisi 8 tabel analitik (plus metadata): dim_huria, dim_kategori, dim_bulan, dim_minggu, fact_saldo_awal, fact_pelaporan, fact_keuangan_mingguan, fact_rencana_bulanan. Grain fakta mingguan = Huria/minggu/jenis/kategori. Status pelaporan tersedia juga jika tidak ada transaksi; tidak ada baris keuangan palsu untuk laporan belum dibuat. Rencana per Huria/bulan/jenis/kategori. ETL memeriksa FK, integrity, alokasi, nilai bukan negatif, kategori tidak dicentang nol. Model tidak dilatih pada tahap ini.
