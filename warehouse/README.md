# Rujukan aktif PG-003

Warehouse aktif berada di data/processed/warehouse_keuangan.db setelah Setup-PG003. Definisi ada di schema_keuangan_final.sql dan ERD_KEUANGAN_FINAL.md. Gunakan docs/KAMUS_DATA_PG003.md untuk grain, provenance dan nilai kosong.

---

## Arsip sebelum penyerahan PG-003

# Warehouse final

`schema_keuangan_final.sql` adalah DDL PG-003 (4 dimensi, 6 fakta, staging terpisah). `ERD_KEUANGAN_FINAL.md` menjelaskan relasi. Warehouse `data/processed/warehouse_keuangan.db` dibangun dari snapshot tervalidasi melalui ETL S4, bukan dari file demo dengan mengabaikan MongoDB. Integrity/FK, reconciliation dan provenance diperiksa sebelum atomic refresh. Warehouse lama `schema.sql`/`warehouse.db` tidak menjadi sumber final. Panduan ../docs/S4_DATA_PIPELINE.md.
