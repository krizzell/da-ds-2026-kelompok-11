# Kamus data warehouse keuangan

Semua nominal operasional adalah bilangan bulat rupiah. Kolom bulan berbentuk YYYY-MM, kolom minggu memakai tanggal Minggu penutup. Nama kategori yang tersimpan dalam fakta adalah nama ketika laporan disimpan. Definisi SQL lengkap berikut primary key, foreign key dan CHECK tersedia di warehouse/schema_keuangan_final.sql.

| Tabel | Satu baris mewakili | Penggunaan |
|---|---|---|
| dim_huria | Satu Huria pada master | huria_id, nama, rantai ressort dan distrik, managed, duplikasi sumber. Gunakan ID untuk join. |
| dim_kategori | Satu kategori per Huria | Induk opsional, kelompok, jenis, fasilitas dan masa berlaku. |
| dim_bulan / dim_minggu | Satu bulan kalender / satu Minggu | Hubungan minggu ke bulan, awal–akhir, tenggat H+3 serta tahun akhir siklus. |
| fact_saldo_awal | Satu Huria | Saldo pembuka, saldo tercatat, cadangan, kas tersedia dan revisi snapshot. |
| fact_pelaporan | Huria, Minggu, jenis | expected dan reported menentukan kelengkapan per batch. |
| fact_transaksi_mingguan | Huria, Minggu, jenis, pos | nominal_rp, huria_rp, pusat_rp dan checked; satu baris mewakili pos eligible dalam batch. Penjumlahan dua bagian hanya pada pemasukan. |
| fact_anggaran_bulanan | Huria, bulan, kategori pengeluaran | Anggaran, realisasi, sisa cadangan, tanda tutup. |
| fact_validasi_bulanan | Huria, bulan | Nilai dilaporkan serta diterima aktif, status, minggu expected/reported, versi. Pengakuan ulang mengganti penerimaan aktif. |
| fact_target_tahunan | Huria, akhir siklus | Target aktif, basis A dan B, rekomendasi, realisasi, jumlah bulan diterima dan metode. Histori keputusan lengkap mengikuti revisi MongoDB. |
| stg_warta_mingguan / stg_warta_bulanan | Satu baris dokumen sumber | ID sumber, laporan, lembar, nomor baris, tanggal, angka teramati dan informasi pemeriksaan. Jangan gabungkan nominal staging dengan fakta operasional. |
| vw_pusat_bulanan | Huria, bulan | Proyeksi bagian Pusat serta cakupan. |
| vw_ds_penerimaan_bulanan | Huria, bulan | Basis fitur lag dan label pusat_dilaporkan_rp. Model menggunakan bulan lengkap. |

Nilai NULL menandakan pengamatan belum tersedia. Angka nol dapat berasal dari pos eligible tanpa nominal pada batch yang disimpan. Kondisi fasilitas OFF tidak menghapus laporan lama. Ketika membandingkan kategori lintas Huria, gunakan kelompok standar dan periksa ketersediaan. Warehouse bersifat privat untuk tim data. Aplikasi hanya memaparkan proyeksi yang diizinkan lewat backend.
