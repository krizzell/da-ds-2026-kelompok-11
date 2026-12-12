# Migrasi PG-003 R2

Gunakan cabang final-pg003-astra dari master di repositori privat kelompok. Simpan metadata Git dan histori. Pulihkan dahulu working tree jika Ctrl+A tadi hanya menghapus file secara lokal. Jangan mengirim commit kosong. Ikuti panduan distribusi 00_PANDUAN di luar repositori. Tahap A1 memindahkan hanya file legacy sesuai daftar dan checksum ke cadangan lokal. Nama notebook lama di Windows harus bersih sebelum 01_EDA.ipynb masuk.

Distribusi berisi 15 ZIP dengan satu pemilik per path, dan satu arsip input lokal terpisah. Metadata, instruksi, manifest, file cadangan dan ZIP tidak masuk Git. Source Astra adalah kode berbantuan AI. Anggota memeriksa, menguji dan memperbaiki pekerjaan yang diintegrasikannya. Atribusi mengikuti PR dan bukti aktual.

Bagian keuangan menggunakan MongoDB. Snapshot ETL menjadi sumber SQLite untuk EDA dan model. Parameter PG-003 tidak berubah. Database kosong untuk R2 menggunakan hkbp_pg003_r2_dev. Periksa konfigurasi yang sudah ada karena Setup tidak menimpanya. Jangan gunakan basis data lama untuk impor ini.
