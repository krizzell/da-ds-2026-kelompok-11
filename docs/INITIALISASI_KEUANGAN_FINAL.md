# Inisialisasi database final PG-003 — S1A-2B-2

Dokumen ini untuk checkpoint **sebelum cutover aplikasi**. Gunakan source yang sudah menerima S1A-1, S1A-2A, S1A-2B-1 dan patch ini. Jangan gunakan initializer legacy untuk target final.

## 1. Prasyarat dan data

- Go 1.25.6 sesuai `app/backend/go.mod`, Python >=3.9 untuk installer patch, MongoDB Server lokal berjalan (Compass hanya client).
- Master lokal `data/local/hierarchy.json` dari ZIP baseline `HKBP bimbingan terakhir.zip` (di dalam folder HKBP1). Jika belum ada, ekstrak **file tersebut saja** dari baseline; jangan membuat master dari sampel atau mengubah ID. Tidak disertakan dalam patch karena merupakan data lokal.
- Master asli raw SHA-256 `480c45b29f5b2748ae55b5812752e712cfa9d3a3dff543d7e1f0fb31843136c0`; fingerprint kanonis `edaf7c123c8d774aaa541ef77dd361e19192279a50261e2261a633a1729c4f13`. Kanonisasi mengurutkan setiap daftar berdasarkan ID dan serialisasi struct JSON; spasi format/order record/BOM tidak berpengaruh, isi nama termasuk spasi sumber tetap dipertahankan. 34 label distrik, 858 ressort, 3869 baris Huria. 2 flag duplikasi sumber dipertahankan; bukan sertifikasi identitas unik aktif. Namespace development final mengharuskan fingerprint kanonis tersebut, sehingga master sintetis fixture tidak bisa dipakai untuk membuat database final.
- Saldo awal adalah kondisi sebelum tanggal awal historis 1 Januari 2023. Field opening immutable pada storage yang sekarang. Ketahui saldo yang disetujui sebelum impor histori; untuk **skeleton demo kosong** boleh memilih 0 secara eksplisit, bukan klaim saldo historis asli. S4 harus merencanakan rekonsiliasi saldo, termasuk mekanisme koreksi opening yang diaudit bila diperlukan, sebelum cutover atau impor. Jangan memasukkan angka perkiraan sebagai bukti transaksi aktual. Simaremare Jae belum memiliki histori primer rinci.
- Tidak ada histori transaksi/anggaran/approval/target yang dibuat pada paket ini. Data real Balige dan pelengkap demonstrasi, sumber internal, dan rekonsiliasi historis adalah scope S4. Initializer membuat versi 1 kosong yang valid, tidak menyalin transaksi lama dan tidak memalsukan approval.

## 2. Tes dan pemasangan file

Stop aplikasi. Ekstrak ZIP di luar repo. Contoh PowerShell (ubah lokasi patch bila berbeda):

```powershell
$root = 'D:\Semester 5\WEEK 6\Proyek\HKBP'
$patch = 'D:\HKBP_PATCH\HKBP_S1A-2B-2_PATCH'
Set-Location -LiteralPath $root
Test-Path (Join-Path $root 'app\backend\go.mod')
python (Join-Path $patch 'scripts\apply_hkbp_s1a_2b_2.py') --project-root $root
# Hanya jika DRY-RUN OK:
python (Join-Path $patch 'scripts\apply_hkbp_s1a_2b_2.py') --project-root $root --apply
```

Gunakan path absolut setiap sesi. Stop jika konflik baseline. Simpan backup yang dihasilkan installer. Jalankan berikut **sebelum initializer sebenarnya**:

```powershell
Set-Location 'D:\Semester 5\WEEK 6\Proyek\HKBP\app\backend'
go version
go test -count=1 ./...
go build -o "$env:TEMP\hkbp-s1a-2b-2.exe" ./cmd
go build -o "$env:TEMP\hkbp-initialize-final.exe" ./cmd/initialize-final
$env:HKBP_FINAL_TEST_MASTER = 'D:\Semester 5\WEEK 6\Proyek\HKBP\data\local\hierarchy.json'
try {
    go test -count=1 -v ./internal/seeder -run '^TestFinalSeedLocalMaster$'
    if ($LASTEXITCODE -ne 0) { throw 'Master test gagal' }
} finally { Remove-Item Env:HKBP_FINAL_TEST_MASTER -ErrorAction SilentlyContinue }
Get-Service *Mongo*
$env:HKBP_FINAL_TEST_MONGO_URI = 'mongodb://127.0.0.1:27017'
try {
    go test -count=1 -v -timeout=5m ./internal/seeder -run '^TestFinalSeedMongoIntegration$'
    if ($LASTEXITCODE -ne 0) { throw 'Mongo initializer integration test gagal' }
} finally { Remove-Item Env:HKBP_FINAL_TEST_MONGO_URI -ErrorAction SilentlyContinue }
```

URI test harus menunjuk server lokal yang boleh membuat/menghapus DB uji. Test menggunakan namespace acak `hkbp_keuangan_final_test_<32hex>`, memeriksa kosong sebelum menulis, membersihkan DB uji saja, memakai master fixture dan password khusus tes (bukan akun pengguna). `SKIP` bukan bukti live. Jangan bagikan URI bercredential atau password di chat. Jika tes gagal, berhenti sebelum seed.

## 3. Validasi master, konfigurasi dan seed

```powershell
Set-Location 'D:\Semester 5\WEEK 6\Proyek\HKBP'
.\scripts\Initialize-HKBP-Final.ps1 -ValidateOnly -BaligeOpening 0 -SimaremareOpening 0
```

Perintah validasi ini tidak menghubungi MongoDB dan tidak membuat konfigurasi. Saldo 0 pada validasi hanya menguji kontrak, tidak menetapkan saldo aktual. Output `MASTER OK` dengan counts/fingerprint di atas. Jika eksekusi script diblokir, gunakan `Set-ExecutionPolicy -Scope Process -ExecutionPolicy Bypass` hanya pada terminal ini; jangan ubah kebijakan sistem permanen.

Untuk Mongo standar lokal, script initializer membuat `app/backend/.env.keuangan.final` dari template jika belum ada. Bila koneksi memakai autentikasi, salin template secara lokal dan edit URI terlebih dahulu; nama `HKBP_FINAL_DB` wajib `hkbp_keuangan_final_dev`. Tidak ada password akun dalam config. Jangan mengubah `.env.keuangan` atau `.env` legacy.

```powershell
Set-Location 'D:\Semester 5\WEEK 6\Proyek\HKBP'
.\scripts\Initialize-HKBP-Final.ps1
```

Script meminta saldo awal Balige dan Simaremare Jae jika belum disuplai (integer rupiah 0 sampai MaxMoney), memvalidasi master, lalu tiga password melalui input tersembunyi. Pilih nilai awal yang benar; untuk kondisi awal demo kosong, 0 dapat digunakan dengan batasan di atas. Password 10–72 byte ASCII tanpa spasi. Akun demo lokal boleh memakai password yang telah disepakati PM; untuk penggunaan publik gunakan password kuat dan berbeda. Tidak memasukkan password di command line, source, template, dokumen atau ZIP. Env password proses dibersihkan dalam `finally`; CLI juga menghapus env password sebelum operasi DB. Hash bcrypt default cost disimpan dalam DB. Tidak ada password default tertanam. Login final baru diaktifkan di S1B/S2; jangan mencoba mengarahkan backend lama ke DB ini.

Hasil yang diharapkan `INITIALIZE OK: hkbp_keuangan_final_dev READY (belum ada histori keuangan).`

```powershell
.\scripts\Initialize-HKBP-Final.ps1 -CheckOnly
```

Hasil `CHECK OK: database final READY; initial empty checkpoint terverifikasi.` Check-only read-only dan sengaja khusus state awal sebelum pengguna/ETL menambahkan transaksi atau akun. Rerun initializer pada state awal READY dengan master/saldo sama hanya memverifikasi, tidak mengganti password. Setelah transaksi atau onboarding, checker awal bisa menolak karena state bukan lagi skeleton; readiness runtime S1B harus menggunakan kontrak berbeda, bukan checker awal ini.

## 4. Pemeriksaan di Compass

Connect server lokal yang sama; refresh daftar database. Buka **hkbp_keuangan_final_dev** saja. Di `metadata` filter `{ "_id": "hkbp-keuangan-final" }`; pastikan `contract=PG-003-INITIAL-1`, `schema=huria-revisi-pg003-1`, `ruleset=PG-003`, `seedState=READY`, `finance=DEMO_PREPARATION_EMPTY`, master fingerprint, seededAt/readyAt, start dan opening sesuai input. Ini marker inisialisasi, bukan bukti data historis sudah valid atau pembayaran Pusat sudah diterima.

| Collection | Jumlah awal yang diharapkan |
|---|---:|
| pusat | 1 |
| distrik | 34 (managed=true: 2) |
| resort | 858 (managed=true: 2) |
| huria | 3869 (managed=true: 2) |
| users | 3 |
| sessions | 0 |
| aturan_alokasi | 2 |
| aturan_klasifikasi | 11 |
| kelompok_kategori | 14 (hasil union rules + kategori default; lihat hasil aktual) |
| aturan_pelaporan | 1 |
| keuangan_huria | 2 |
| kategori_keuangan | 34 revisi awal (17 per Huria) |
| saldo_awal | 2 |
| pengaturan_fasilitas | 2 revisi awal OFF |
| laporan_mingguan, rencana_bulanan, penutupan_bulanan | masing-masing 0 |
| validasi_laporan_bulanan, target_tahunan_pusat, riwayat_perubahan | masing-masing 0 |
| metadata | 1 |

Total 21 collection. Gunakan filter `{ "managed": true }` pada distrik/resort/huria. Jalur: D-04 / D-04-R003 / H-520, D-11 / D-11-R001 / H-1657. Email `balige@hkbp.test`, `simaremarejae@hkbp.test`, `pusat@hkbp.test`. Jangan screenshot atau bagikan passwordHash. Users `_id=email`; unique partial `huriaId` untuk role HURIA; sessions TTL expires; organisasi index parent+managed; revisions owner+logical key non-unique, audit owner+version non-unique. Seed memeriksa pembuatan index, verify membaca ulang semua master/rules/users/aggregate, jumlah collection dan revisi awal. Checker awal tidak menggantikan audit index/runtime setelah perubahan.

## 5. Kegagalan dan pemulihan aman

Sebelum menulis, seluruh master, fingerprint, saldo, password dan hash diperiksa. Target namespace harus kosong. Klaim metadata unik `INITIALIZING` mencegah dua initializer bersamaan melanjutkan seed. Setelah data, index dan readback berhasil, CAS metadata mempublikasikan READY. Mongo tidak memiliki transaksi menyeluruh lintas semua collection pada standalone; kegagalan tengah proses dapat meninggalkan data partial. Tidak ada drop, reset, overwrite, resume otomatis atau pembersihan orphan. Database berisi collection tanpa metadata yang dikenal ditolak. Jika gagal setelah claim, buka metadata di Compass, catat pesan (tanpa rahasia), backup database baru bila perlu, kirim hasil pemeriksaan; kita tentukan pemulihan eksplisit berdasarkan data yang ada. Jangan menghapus database lama atau menjalankan command drop. Jika hasil koneksi ambigu, coba `-CheckOnly` untuk membedakan READY dan INITIALIZING. Rollback patch hanya memulihkan file source, **tidak membatalkan isi MongoDB**; database final yang telah dibuat tetap terisolasi. Tidak ada perintah reset destruktif dalam paket ini.

## 6. Git dan tahap berikut

Jangan commit `.env.keuangan.final`, `.env.keuangan`, `.env`, data/local/hierarchy.json, Excel privat, DB/exports, ZIP/backup/exe, cache/deps. Template `.env.keuangan.final.example` boleh commit. `.gitignore` S1A-1 sudah mendukungnya. Tidak perlu menambah folder v2 atau menghapus legacy. S1B membuat API/hak akses final central-only dan runtime readiness; S2 compatible cutover Huria; S3 Pusat; S4 data/warehouse/analitik; S5 target; S6 QA/deploy; S7 role handoff. Jangan lanjut sebelum PM menyatakan patch diterapkan dan memberikan hasil build, integration test dan initializer/check (tanpa password). Deadline dosen 13 Des 2026 23:59 WIB. Growth recommendation belum ML; dokumentasikan batas DASI. Data pelengkap tidak diklaim sebagai observasi primer asli.
