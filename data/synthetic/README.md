# Dataset demonstrasi S4-DEMO-V1

`simaremarejae_demo_2023_2026.csv/.xlsx` (2050 baris, 205 minggu), `balige_demo_2026.csv/.xlsx` (480 baris, 48 minggu). Semua nominal merupakan skenario sintetis deterministik, bukan pengamatan historis asli. Sheet Excel per tahun, semua sel sama dengan CSV; expense tidak dibagi (kolom huria/pusat nol mengikuti domain). Fasilitas OFF. Opening Rp300.000 per owner adalah input demonstrasi terpisah, bukan baris transaksi.

Generator: `app/backend/cmd/export-demo-csv` dan `internal/datafinal/BuildDemo`; verifikasi: `scripts/demo_workbooks.py` dan Go `TestBundledDemoCSV`. Import opsional S4 memeriksa CSV sebelum commit dan setelah readback. Jangan import sekarang atau mengedit file tanpa mengganti kontrak data yang disetujui. Panduan: ../../docs/DATASET_DEMO_PG003.md.
