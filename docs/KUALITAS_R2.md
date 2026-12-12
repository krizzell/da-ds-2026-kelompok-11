# Audit kualitas sumber dan keluaran

| Dimensi | Staging workbook mingguan | Setelah aturan kelayakan dan ETL |
|---|---|---|
| Kelengkapan | 1.955 baris, 130 minggu kandidat. Bruto dan akhir minggu tanpa nilai kosong. | 126 minggu sumber dan 79 minggu pelengkap sampai 29 November 2026. Minggu tanpa laporan tetap kosong di luar cakupan. |
| Validitas | Tidak ada bruto nonpositif. Ada 14 perbedaan tanggal ibadah. | Keempat minggu yang harus ditinjau dikeluarkan dari proyeksi sumber. Validasi Go mensyaratkan Minggu, tanggal valid dan kecocokan jumlah. |
| Konsistensi | Pada 411 baris bruto berbeda dari jumlah dua kolom pembagian sumber, termasuk aturan khusus. Selisih tidak otomatis dinyatakan salah. | 1.847 baris diproyeksikan dari bruto, alokasi baru direkonsiliasi. Seluruh pemasukan memenuhi bruto = lokal + Pusat. Pusat dari fasilitas Rp0. |
| Keunikan | 1.955 ID unik tetapi tiga minggu mempunyai lebih dari satu laporan sumber. | 7.595 kunci Huria, minggu, jenis dan kategori unik. SQLite integrity_check ok, 0 pelanggaran foreign key. |

Minggu yang dipisahkan adalah 14 Januari 2024 (32), 5 Januari 2025 (14), 27 April 2025 (30) dan 4 Mei 2025 (32). Jangan mengklaim 7.595 baris sebagai ukuran data primer. Rekonsiliasi awal membandingkan dua CSV kanonik dengan warehouse hasil snapshot dari MongoDB. Uji dengan `python scripts/reconcile_pg003.py` sebelum transaksi baru. Setelah perubahan operasional, CSV awal memang dapat berbeda.

Kamus data berada di KAMUS_DATA_PG003.md, keputusan sumber di SUMBER_R2.md, DDL di warehouse/schema_keuangan_final.sql. Catatan audit staging lengkap tetap lokal.
