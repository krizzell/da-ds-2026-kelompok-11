# Kontrak API untuk tahap frontend berikutnya

Base `http://127.0.0.1:8081/api`, Vite proxy `/api` dari frontend asli. JSON kecuali Excel. Semua request finansial menggunakan `Authorization: Bearer <token>` dari login. Scope Huria diambil dari akun, bukan request. Tidak menerima `huriaId` dari body. Error JSON `{"error":"..."}` (400 validasi, 401 login/sesi, 403 role, 409 versi, 503 data belum tersedia, 500 penyimpanan tidak terkonfirmasi). Refresh data setelah 409; jangan retry write otomatis. Semua tanggal WIB untuk kalender, simpan UTC. UI belum disentuh.

| Method | Path | Query/body dan hasil |
|---|---|---|
| GET | /health | status, database, version, schema |
| POST | /auth/login | {email,password} -> {user,token} |
| GET | /auth/me | {user} |
| POST | /auth/logout | {ok:true} |
| GET | /keuangan/hierarchy | {source,districts,resorts,huria}; Node id/name/parent |
| GET | /keuangan/finance | {finance,balance,today,currentWeek,source,reminders}; finance.id, version, start, opening, categories, reports, plans, closed |
| GET | /keuangan/month?month=2026-03 | {summary,version,currentBalance,source,targetEstimates} |
| GET | /keuangan/series | from,to YYYY-MM; mode week/month/year; kind PEMASUKAN/PENGELUARAN; basis gross/local/central; repeated categoryId; returns series,version,source |
| GET | /keuangan/history | 100 revisi commit terbaru (version,change) |
| POST | /keuangan/category | version,name,kind,week optional (default Minggu berjalan) |
| POST | /keuangan/rename | version,id,name |
| POST | /keuangan/disable | version,id |
| POST | /keuangan/report | version,week,kind,mode=create/update,rows,newCategories optional |
| POST | /keuangan/preview-report | sama, tanpa commit; ID kategori sementara dapat berubah pada commit |
| POST | /keuangan/cancel-report | version,week,kind,reason |
| POST | /keuangan/plan | version,month,kind,mode=create/update,rows |
| POST | /keuangan/preview-plan | sama, tanpa commit; balance adalah proyeksi kas/cadangan |
| POST | /keuangan/cancel-plan | version,month,kind,reason |
| POST | /keuangan/close | version,month |
| POST | /keuangan/reopen | version,month,reason |
| GET | /keuangan/export?period=2026-03&format=xlsx | Excel lengkap per bulan/tahun |
| POST | /keuangan/export | custom Excel, lihat contoh |
| GET | /keuangan/pusat?month=2026-03 | Pusat saja; rekap alokasi per Huria, nominal null jika belum lapor |

Contoh request laporan baru. Ganti version dengan versi dari GET /finance, week dengan Minggu berakhir yang belum dibuat, ID kategori dengan ID sebenarnya. Simpan semua satu kali; ID tmp baru dipetakan oleh backend.
```json
{"version":1,"week":"2026-12-06","kind":"PEMASUKAN","mode":"create","newCategories":[{"id":"tmp1","name":"Pelean Kegiatan Tambahan"}],"rows":[{"id":"I01","amount":1000000,"checked":true},{"id":"tmp1","amount":500000,"checked":true}]}
```
`rows` adalah replacement penuh; pada edit, kirim kembali seluruh nilai yang ingin dipertahankan; kategori berlaku yang tidak dikirim menjadi nol. Tidak boleh mengirim nominal nonzero untuk checked=false. Pada read, `Report.Rows` sudah termasuk snapshot nama dan alokasi. Tanggal laporan dibuat oleh server. Untuk form, gunakan category.from <= week < category.until (jika ada) + row historis yang sudah tersimpan; baca `closed` dan today. Tombol Create tersedia untuk minggu yang sudah berakhir, belum dilaporkan, dan bulan terbuka. Periode tutup: hanya Lihat, atau Buka kembali dengan alasan sebelum Edit. Jangan gunakan Edit yang ternyata terkunci. Semua mutation sukses mengembalikan financeResponse versi baru. Untuk preview, version tidak berubah; simpan payload asli, jangan gunakan ID baru dari preview. Rencana per bulan: kategori aktif pada salah satu minggu bulan itu + row historis. Anggaran preview memvalidasi seluruh kategori sekaligus; gunakan nilai `balance.available` untuk batas form. Max satu kategori = kas bebas saat ini + sisa cadangan kategori lama yang akan diganti + aktual kategori bulan itu - kenaikan cadangan kategori lain; tetap validasi server. Pengeluaran > anggaran dapat terjadi bila kas bebas cukup; tampilkan warning sebelum simpan.

## Dashboard
Gunakan `summary.cash` (saldo akhir periode terpilih), bukan `currentBalance.cash` untuk bulan historis. Lima KPI: Uang Kas, Total Pemasukan (`gross`), Pemasukan Huria (`local`), Alokasi Pusat (`central`), Pengeluaran (`expense`). Judul bulan dinamis. `summary.weeks`: week.id,start,number,deadline; gross/local/central/expense nullable; cash saldo kumulatif; incomeStatus/expenseStatus. Line Chart asli untuk tren. `summary.categories`: category, target, actual, percentage, difference, remainingReserve. Anggaran dan Target menampilkan `currentBalance` dan preview, bukan menumpuk kartu Dashboard. `null` = tidak ada observasi, 0 = tercatat nol; count expected vs reported untuk membedakan parsial. `reminders` untuk Navbar; tidak membuat notifikasi eksternal. `targetEstimates` hanya estimasi rata-rata sebelum minggu terakhir dilaporkan, bukan ML.

## Studio Visualisasi / Data Tabel
Pertahankan komponen asli dari HKBP2(3). Gunakan `series` per kategori (ID, name, group, points[{period,value,expected,reported}]). Rentang maksimal 120 bulan, month/year dapat parsial mengikuti rentang filter. Untuk Box Plot/Histogram gunakan observasi week yang tersedia, bukan jumlah tahunan; jangan mengimputasi null menjadi nol. Filter periode/rentang, checklist kategori per kelompok, jenis, basis; hilangkan kontrol agregasi Total/AVG/COUNT. Nama grafik bahasa Inggris, pakai chartRecommendations asli yang disesuaikan. Untuk table pivot Mingguan/Bulanan/Tahunan, gunakan series atau detail finance dan summary; export khusus berikut tidak mengunduh kategori lain jika filter ID dikirim.

## Custom Excel
```json
{"from":"2026-03","to":"2026-06","kind":"PEMASUKAN","categoryIds":["I01"],"tables":["mingguan","anggaran"],"columns":{"mingguan":["Periode","Minggu","Kategori","Nominal","Huria 45%","Pusat 55%"],"anggaran":["Periode","Kategori","Target atau anggaran","Realisasi","Persentase"]}}
```
`kind` kosong = semua jenis; `categoryIds` kosong = seluruh kategori dalam jenis; `columns` jika tabel tidak dicantumkan = semua kolom. Nama sheet `Informasi` selalu ada untuk provenance dan cakupan. `ringkasan` = uang kas seluruh kategori, tidak dipersempit karena kas bukan subtotal kategori. `pelaporan` dibatasi jenis, tidak kategori. `mingguan` dan `anggaran` menghormati filter kategori dan jenis. Sheet ekspor berupa baris tabular, bukan pivot UI; pivot UI dan pilihan export lebih kaya dikembangkan berikutnya. Nominal numeric, persentase numeric dalam satuan persen, kosong tidak nol.

| ID tabel | Kolom yang dapat dipilih (urutan bebas) |
|---|---|
| ringkasan | Periode; Sumber; Status; Saldo awal; Total pemasukan; Bagian Huria; Alokasi Pusat; Pengeluaran; Uang kas; Laporan pemasukan; Laporan pengeluaran; Minggu |
| mingguan | Periode; Minggu; Tanggal akhir; Jenis; ID kategori; Kategori; Kelompok; Nominal; Huria 45%; Pusat 55%; Status |
| anggaran | Periode; Jenis; ID kategori; Kategori; Kelompok; Target atau anggaran; Realisasi; Persentase; Selisih |
| pelaporan | Periode; Minggu; Awal; Akhir; Tenggat; Jenis; Status; Pertama disimpan |

## Frontend ditunda
Endpoint lama `/wilayah`, `/analytics`, `/dw`, `/ml` tidak diaktifkan melalui main baru. Jangan mencoba menilai tampilan frontend lama terhadap API baru. Tahap selanjutnya menyesuaikan halaman asli dengan contract ini tanpa mengganti design system, Sidebar, Navbar, tabel, modal, filter, chart, atau fitur wilayah yang baik. Login lama mungkin memerlukan penyesuaian auth/session. Tidak ada file frontend dalam paket tahap ini.
