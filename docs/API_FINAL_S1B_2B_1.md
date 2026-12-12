# API pembacaan dan analitik Huria final — S1B-2B-1

Tanggal 11 Desember 2026 (WIB). Kontrak PG-003. Paket ini menambahkan dua endpoint read model khusus Huria, tanpa mengubah formula, penyimpanan, skema, data atau UI. Server final `127.0.0.1:8082`; health stage `S1B-2B-1`, scope `identity-directory-huria-commands-reads`. Endpoint S1B-1 dan S1B-2A tetap tersedia. Semua nominal rupiah integer. S1B-2B-2 melengkapi histori revisi, CSV dan Custom Export Excel dengan projection yang sama, sebelum S1B-3 API Pusat.

## 1. Kontrak akses dan versi

Prefix `/api/keuangan/huria`, bearer token sesi final, role HURIA. ID Huria hanya dari sesi dan managed chain, tidak bisa diinput dari query, path atau body. Pusat 403, tanpa token 401, endpoint legacy tidak fallback (404). Baca `FinalStore.Read` melalui `ownHuriaFinance`; respon berisi DTO allow-list, bukan Finance/Head/Audit/Approval/Target. Kegagalan storage 503 generik. Tidak ada commit, perubahan versi, cache lintas owner, atau penulisan laporan pada GET dashboard maupun POST dataset. POST dipilih sebagai query read-only karena checklist hingga 300 ID tidak cocok untuk URL panjang. `Cache-Control: no-store` mengikuti runtime. Setiap respons berisi `id`, `version`, `today` (tanggal WIB) dan objek `dashboard` atau `dataset`. Perbandingan antarrespons harus memeriksa versi dan tanggal; jika berubah, muat ulang semua view terkait. Data adalah revisi AKTIF ketika dibaca, bukan rekonstruksi historis as-of. Tidak ada asumsi transfer bank. Tidak ada data Huria lain, target pemasukan lokal, atau basis rekomendasi Pusat.

## 2. Dashboard bulanan

`GET /api/keuangan/huria/dashboard?month=2026-11`

Tepat satu parameter `month` YYYY-MM dari bulan awal data sampai bulan berjalan; query lain/duplikat ditolak. `dashboard.month`:

| Field | Definisi |
|---|---|
| month | Bulan kalender menurut tanggal Minggu WIB |
| incomeCoverage, expenseCoverage | `{scheduled,expected,reported}`. Scheduled = semua Minggu dalam bulan yang berlaku sejak start, expected = Minggu yang telah berakhir (tanggal Minggu < today), reported = laporan aktif pada expected weeks. H+3 tercermin melalui status mingguan, bukan penghapusan expected |
| opening | Kas tercatat sebelum bulan (saldo awal + bagian lokal - pengeluaran sebelumnya) |
| recordedCash | Kas tercatat hingga cutoff cakupan, bukan saldo bank/historical as-of; missing history berarti catatan mungkin belum lengkap |
| gross, local, central, expense | Jumlah laporan yang tersedia pada cakupan; null jika belum ada laporan jenis itu, 0 jika ada laporan dan nilainya nol. Jika reported<expected, total parsial, jangan disebut total lengkap |
| facilityRelevant, facility? | Relevansi interval fasilitas dalam cakupan atau snapshot historis. Nilai berasal dari row facility aktual; field nominal absent jika tidak ada observasi, termasuk belum pernah aktif. Bagian fasilitas sudah termasuk gross dan local, bukan tambahan terhadap total |
| budget | Total plan pengeluaran aktif pada seluruh bulan (null jika belum ada plan) |
| remainingReserve | Sisa reserve per leaf anggaran dikurangi aktual seluruh bulan, minimum 0; 0 bila closed. Tidak diprorata untuk pembanding sebagian bulan |
| closed | Penutupan lokal, independen dari approval Pusat |
| weeks | `{week:{id,start,month,number,deadline},elapsed,incomeStatus,expenseStatus,gross,local,central,expense,facility?,recordedCash}`; Minggu belum berakhir tetap tampil sebagai jadwal, tidak menyumbang nominal |

`dashboard.balance` = `{cash,reserved,available}` aggregate terkini (seluruh laporan/plan aktif), bukan reserve historis pada cutoff dashboard. UI harus membedakan saldo terkini dan `recordedCash` periode. `dashboard.previous` = read model bulan sebelumnya pada cakupan pembanding, atau null. `comparison`:

- `FULL_MONTH`: dua bulan kalender berakhir penuh, masing-masing memakai seluruh Minggu kalender (jumlah Minggu bisa berbeda, tampilkan coverage). 
- `SAME_ELAPSED_WEEKS`: bulan berjalan dibanding N Minggu awal bulan sebelumnya, N adalah jumlah Minggu yang telah berakhir pada bulan berjalan. Tidak membandingkan satu minggu dengan sebulan penuh. Jika belum ada Minggu berakhir atau bulan sebelumnya tidak memiliki N Minggu, unavailable.
- `UNAVAILABLE`: tidak ada cakupan pembanding (termasuk bulan awal parsial dan sebelum onboarding).

`dashboard.kpi` lima entri key cash/gross/local/central/expense. Cash = recordedCash vs recordedCash akhir cakupan pembanding; perlu kedua jenis laporan lengkap pada kedua cakupan, bukan klaim seluruh histori sejak awal lengkap. Gross/local/central perlu pemasukan lengkap; expense perlu pengeluaran lengkap. Setiap KPI `{key,current,previous,difference,percent,status}`. Nominal partial dapat tersedia, tetapi difference dan percent null ketika cakupan tidak sebanding/kurang lengkap. `COMPARABLE`: difference=current-previous dan percent=(difference/previous)*100. `ZERO_BASE`: difference sah, percent null. `NOT_COMPARABLE`: difference/percent null. Jangan ubah null menjadi 0 pada UI; gunakan N/A dengan alasan. Pengeluaran dibanding periode sebelumnya, budget terpisah untuk realisasi; tanpa target pemasukan/ML. Persentase dapat negatif atau positif dan bukan otomatis penilaian baik/buruk.

## 3. Dataset terfilter untuk Data Tabel, Studio Visualisasi dan ekspor berikutnya

`POST /api/keuangan/huria/dataset` (read-only). JSON wajib tepat field berikut, tanpa query:

```json
{"from":"2026-11-01","to":"2026-11-30","mode":"month","kind":"PEMASUKAN","basis":"local","categoryIds":["I-IBADAH","I-1A"]}
```

- from/to adalah tanggal kanonik YYYY-MM-DD inklusif berdasarkan **tanggal akhir Minggu** (bukan tanggal input/transaksi individual). From minimal hari pertama bulan awal onboarding, to maksimal today WIB. Minggu sebelum onboarding dikeluarkan. Month/year bucket kalender, bukan siklus target Des-Nov. Minggu yang belum berakhir tidak dianggap expected; Minggu hari ini belum berakhir. Rentang maksimal 10 tahun, maksimum 300 ID, 32 KiB body. `mode`: week/month/year. `kind`: PEMASUKAN/PENGELUARAN. `basis`: gross/local/central untuk pemasukan, gross saja untuk pengeluaran. Rentang tanpa hari Minggu menghasilkan periods kosong dan total null.
- `categoryIds` dihilangkan = semua root relevan; `[]` = tidak ada kategori dipilih, coverage laporan tetap ada, nominal total null. Null eksplisit, duplikasi (termasuk key JSON beda kapital), unknown/foreign/inactive-irrelevant ID, field yang tidak diizinkan, body trailing dan query tambahan ditolak 400. Simpan body filter asal di frontend; `dataset.request.categoryIds:null` pada response berarti field asal dihilangkan, jangan dikirim kembali sebagai null.
- `categories`: metadata current ID/name/group/parentId/facility?/hasChildren untuk kategori relevan terhadap tanggal yang dipilih. Kategori yang tidak pernah aktif pada range dan tanpa row historis tidak muncul. Fasilitas hanya muncul bila relevan secara historis. Nama filter dari master terkini; observasi memakai nama dan grup snapshot laporan, bukan label yang diubah belakangan.
- `selectedIds`: ID efektif setelah deduplikasi hierarkis. Parent yang dipilih mencakup anak dan row parent historis saat masih leaf. Memilih parent + child tidak membentuk dua seri overlapping. Child saja hanya child tersebut. Default all memakai root disjoint. Tidak melakukan sum parent subtotal + row anak kedua kali.
- `periods`: `{period,coverage,selected}`; period `YYYY-MM-DD`, `YYYY-MM`, atau `YYYY`, coverage report-level `{scheduled,expected,reported}` independen dari selection. `selected` bertipe point. `series`: satu per effective selected category, `{category,points}` pada periode yang sama. `total`: point gabungan period `TOTAL`.
- Point `{period,value,expectedCells,observedCells,complete}`. Cell = leaf kategori pada satu Minggu berakhir. Expected = leaf yang berlaku pada Minggu (periode aktif kategori, induk, fasilitas, historical direct leaf) union row snapshot yang benar-benar tersimpan. Observed = row tersimpan, termasuk checked=false/nol. Jika kategori baru dibackdate ke minggu yang sudah tersimpan dan row belum ada, nilainya tetap unknown, coverage incomplete, bukan zero. `value:null` jika tidak ada row observed pada pilihan, `0` jika row observed berjumlah nol. `complete` iff expectedCells>0 dan observedCells==expectedCells; bukan status persetujuan Pusat atau report-level lengkap. Partial sums boleh dipakai dengan coverage. Tidak ada observasi buatan dari report missing.
- `observations`: satu row per kategori-leaf/Minggu yang tersimpan `{week,period,seriesId,categoryId,name,parentId?,parentName?,group,facility?,checked,value}`. Tidak ada row subtotal di sini. Grain untuk histogram, mean/median, kategori contribution, drill/cross-filter, dan Sankey: **observasi kategori-minggu**, bukan transaksi individual atau jemaat. Nol merupakan kategori leaf dalam laporan tersimpan; UI boleh memfilter checked secara transparan, jangan menganggap row zero missing. Total series, periods, observations, total harus reconcile. Dataset bukan grafik yang sudah dirender; UI dan EDA narasi pada S2/S4.
- Batas 60.000 group-period points atau expected leaf-week cells. Jika melampaui, 400 minta persempit filter, bukan silent truncation. Ini batas defensif yang dipilih implementor, bukan hasil benchmark produksi. Storage saat ini membaca aggregate aktif; belum pagination/performance acceptance dataset besar. S1B-2B-2 ekspor harus reuse `DatasetFinal`, bukan rumus berbeda.

## 4. Gate Windows setelah apply

Hentikan server final (`Ctrl+C` di terminal backend, jangan hentikan MongoDB). Ekstrak ZIP di luar project; sesuaikan `$patch` dengan folder nyata.

```powershell
$root = "D:\Semester 5\WEEK 6\Proyek\HKBP"
$patch = "D:\HKBP_PATCH\HKBP_S1B-2B-1_PATCH"
python (Join-Path $patch "scripts\apply_hkbp_s1b_2b_1.py") --project-root $root
# Jika DRY-RUN OK dan tidak ada konflik:
python (Join-Path $patch "scripts\apply_hkbp_s1b_2b_1.py") --project-root $root --apply
Set-Location "D:\Semester 5\WEEK 6\Proyek\HKBP\app\backend"
go test -count=1 ./...
go build -o "$env:TEMP\hkbp-s1b-2b-1.exe" ./cmd/serve-final
go build -o "$env:TEMP\hkbp-legacy-s1b-2b-1.exe" ./cmd
```

Jalankan integration tests setelah full test/build lulus:

```powershell
Set-Location "D:\Semester 5\WEEK 6\Proyek\HKBP\app\backend"
$env:HKBP_FINAL_TEST_MONGO_URI = "mongodb://127.0.0.1:27017"
$env:HKBP_FINAL_TEST_MASTER = "D:\Semester 5\WEEK 6\Proyek\HKBP\data\local\hierarchy.json"
try {
    go test -count=1 -v -timeout=5m ./internal/handler/keuangan -run '^TestFinal(APIMongoIntegration|HuriaMongoIntegration)$'
    if ($LASTEXITCODE -ne 0) { throw "Integration test API gagal" }
} finally {
    Remove-Item Env:HKBP_FINAL_TEST_MONGO_URI -ErrorAction SilentlyContinue
    Remove-Item Env:HKBP_FINAL_TEST_MASTER -ErrorAction SilentlyContinue
}
```

Pastikan kedua tes PASS (bukan SKIP), termasuk `TestFinalHuriaMongoIntegration/read-models` PASS. Test fixture menggunakan database unik kosong yang dibersihkan setelah tes, tidak menyentuh database dev/legacy. Subtest read-models memeriksa hasil laporan MongoDB, parent/child dedup, gross/local/central, dashboard, role, versi, collection count dan snapshot sebelum/sesudah.

Terminal 1 (biarkan berjalan, jangan Ctrl+C sampai smoke selesai):

```powershell
Set-Location "D:\Semester 5\WEEK 6\Proyek\HKBP\app\backend"
go run ./cmd/serve-final
```

Terminal 2:

```powershell
Test-NetConnection 127.0.0.1 -Port 8082
Invoke-RestMethod "http://127.0.0.1:8082/api/health"
Set-Location "D:\Semester 5\WEEK 6\Proyek\HKBP"
Set-ExecutionPolicy -Scope Process -ExecutionPolicy Bypass -Force
.\scripts\Test-HKBP-HuriaReads.ps1
```

`TcpTestSucceeded : True`, stage `S1B-2B-1`, scope `identity-directory-huria-commands-reads`, status ok. Prompt password ketiga akun final (jangan kirim password/token). Script read-only untuk laporan; membuat dan mencabut sesi. Target `SMOKE HURIA READS OK: dashboard, dataset, ownership, rekonsiliasi, null dan read-only.` Jika server stopped, mulai ulang terminal 1; jangan reinit database. Script smoke identitas dan commands lama diperbarui agar mengenali stage baru. Bila ada error, berhenti, kirim log nonrahasia. Rollback file melalui installer `--rollback "PATH_BACKUP"` setelah stop server, bukan rollback MongoDB.

Tidak ada perubahan `.env.keuangan.final` atau `.env.keuangan`. Jangan commit secret/data sumber privat/cache/dependency/database/ZIP/backup. Tidak ada perubahan frontend atau cutover. Tunggu konfirmasi PM sebelum S1B-2B-2. Public deployment TLS, rate limit, performance, data historis, EDA aktual dan QA masih belum selesai.
