# Asal data dan simulasi PG-003 R2

Balige memakai workbook mingguan 2023–2025 yang dikirim tim. SHA-256 `efd772f2697bfdf6019dc6061bed24e479dadea51b6fb97162bfa393124b80fb` cocok dengan balige_ringkas.xlsx. Rincian bulanan dipakai untuk audit, bukan transaksi tambahan. Workbook nasional tidak diperlakukan sebagai warta mingguan.

Dari 1.955 baris dan 130 kandidat minggu, 1.847 baris dari 126 minggu dipetakan dengan bruto tetap. Empat minggu dikeluarkan dari bagian sumber karena konflik atau perbedaan tanggal. Sebanyak 79 minggu pemasukan Balige termasuk seluruh 2026, semua pemasukan Simaremare Jae dan seluruh pengeluaran adalah simulasi. Baris Balige yang menggunakan bruto sumber berlabel MODEL_SOURCE_PG003. Alokasi adalah hasil kebijakan PG-003. Nilai lain memakai MODEL_SYNTHETIC atau DEMO_SYNTHETIC. Pelengkap tidak dapat disebut transaksi aktual.

## Mengapa grafik lama datar

Pada banyak minggu penambahan satu unit musiman diimbangi penurunan satu unit pada sisa pembagian 37i + 11 modulo 19. Pada November 2026 kelima minggu Balige menghasilkan Rp6.577.200 lokal dan biaya Rp3.150.000 yang sama. Generator R2 menggunakan P10, P25, P40, P60 dan P75 dari jumlah bruto per minggu sumber dibagi mediannya, dibulatkan menjadi 82, 89, 97, 104 dan 113 persen. Urutan bobot tergantung bulan, Huria dan arah arus. Pembulatan kumulatif Rp200 menjaga total bulanan pemasukan dan aritmetika pembagian. Batas biaya Balige sebesar 70% penerimaan lokal per minggu tetap berlaku. Dua minggu simulasi lintas bulan, 27 April dan 4 Mei 2025, memiliki pemasukan sama karena masing-masing hanya satu minggu pelengkap pada bulannya. Tidak ada pemaksaan beda nominal pada data warta.

| Minggu November 2026 | Lokal Balige | Biaya Balige | Lokal Simaremare Jae | Biaya Simaremare Jae |
|---|---:|---:|---:|---:|
| 01 | 7.661.655 | 3.150.000 | 4.400.460 | 1.781.250 |
| 08 | 6.034.581 | 2.662.875 | 5.126.301 | 2.259.750 |
| 15 | 7.051.698 | 3.377.250 | 4.037.148 | 1.933.500 |
| 22 | 5.560.866 | 2.890.125 | 4.718.358 | 2.455.500 |
| 29 | 6.577.200 | 3.669.750 | 3.720.033 | 2.107.500 |

Jangan menggabungkan balige_demo_2026.csv dengan balige_model_2023_2026.csv. File demo pertama adalah fixture uji. Data lengkap hanya melalui penanggung jawab kelompok bagi pihak yang berizin. Belum ada surat izin publikasi atau tautan berbagi yang terverifikasi.
