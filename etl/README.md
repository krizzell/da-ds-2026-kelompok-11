# Pipeline PG-003 R2

Jalankan `scripts/Data-PG003.ps1 -Refresh` setelah inisialisasi. Ekstraksi menggunakan cmd/data-final. Audit sumber menghasilkan staging lokal, lalu `python etl/run_etl.py --snapshot data/local/.../snapshot.json --staging data/local/.../staging.json --replace` memanggil build_final_warehouse.py. Cek `python etl/run_etl.py --check-existing`. Entry point lama yang mengimpor analytics/etl sudah diganti. File legacy lainnya hanya disimpan sebagai referensi kompatibilitas. Gunakan test_final_warehouse.py untuk pipeline ini.
