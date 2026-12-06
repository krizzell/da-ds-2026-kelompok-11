# Model data operasional dan warehouse

```mermaid
flowchart TD
 P[Pusat] --> D[Distrik]
 D --> R[Resort]
 R --> H[Huria]
 H --> U[Users]
 H --> V[Head versi aktif]
 V --> C[Revisi kategori]
 V --> L[Revisi laporan mingguan]
 V --> B[Revisi rencana bulanan]
 V --> O[Saldo awal]
 V --> T[Penutupan bulan]
 V --> A[Audit dan head sebelumnya]
 C --> L
 C --> B
 K[Kelompok dan aturan klasifikasi] --> C
 L --> E[ETL resolve head aktif]
 B --> E
 O --> E
 T --> E
 E --> W[SQLite dimensi dan fakta]
```

Kardinalitas Pusat 1:N Distrik, Distrik 1:N Resort, Resort 1:N Huria, Huria 1:N kategori/laporan/rencana, 1 head aktif per Huria yang mempunyai data simulasi. Rincian laporan ter-embed per laporan (bukan seluruh histori di dokumen Huria). ERD fisik SQLite: lihat `schema_keuangan.sql`. Kalender dan mutasi kas diturunkan dari periode dan transaksi, bukan diinput ulang.
