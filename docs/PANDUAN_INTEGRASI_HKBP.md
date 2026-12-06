# Panduan integrasi HKBP — Backend + Frontend Huria

**Baseline:** HKBP2(3).zip (source sebelum patch lama ditarik). **Paket 1:** HKBP_BACKEND_DATABASE_HURIA.zip. **Paket 2:** HKBP_FRONTEND_HURIA.zip (ini). Pasang keduanya berurutan, jangan mencampur dengan HKBP_PATCH_KEUANGAN_HURIA.zip atau patch AI lain. Paket 2 hanya berisi file frontend baru/pengganti dan dokumentasi. Database: `hkbp_keuangan_huria_dev`. Semua nominal keuangan simulasi. Master hierarki berasal dari laporan sumber. Belum release produksi.

## 1. Backup dan replace manual (File Explorer)

1. Hentikan semua terminal server dengan Ctrl+C. MongoDB tetap berjalan. Backup proyek lengkap, termasuk konfigurasi lokal dan perubahan anggota tim. Jangan gunakan git reset --hard atau drop database.
2. Pastikan source asli pulih. Jika masih memakai patch yang ditarik, pulihkan dari backup/branch yang tepat. Bila memulihkan dari ZIP asli, ekstrak HKBP2(3).zip dan tiga ZIP bersarang di `app` ke folder sementara sehingga `app/backend/go.mod`, `app/frontend/package.json`, `app/analytics/requirements.txt` langsung berada pada path yang tepat. Jangan copy `.git` dari sumber lain atau hapus proyek kerja sebelum backup aman.
3. Ekstrak ZIP paket 1. Buka `FILE_UPDATE`; Ctrl+A, Ctrl+C. Buka root `D:\Semester 5\WEEK 6\Proyek\HKBP`; Ctrl+V; pilih Replace the files in the destination. Gabungkan folder, bukan hapus seluruh folder.
4. Ulangi langkah yang sama untuk ZIP paket 2. Jangan copy folder FILE_UPDATE sebagai folder tersendiri. Tidak perlu Apply-Huria.ps1. Jika Paket 1 sudah dipasang dan berhasil diuji, langsung pasang Paket 2. Jangan seed ulang.
5. Empat halaman legacy khusus Huria (`ManajemenDataPage.jsx`, `StorytellingPage.jsx`, `ModelPrediksiPage.jsx`, `MonitoringSetoranPage.jsx`) tidak lagi di-route. Boleh dibiarkan dalam source untuk histori atau dihapus manual **hanya** setelah memeriksa baseline; tidak wajib. `HuriaDetailPage.jsx` lama juga tidak aktif, detail master sekarang melalui MasterDirectory. Seluruh halaman legacy Pusat dipertahankan, tetapi tidak dijalankan dari workspace transisi. Jangan hapus komponen lama yang dipakai Pusat.
6. Buka VS Code > File > Open Folder > root HKBP > Terminal > New Terminal (PowerShell). Perintah berikut selalu mencantumkan lokasi. Jalankan satu per satu, stop jika error. Semua contoh output merupakan hasil yang diharapkan, bukan hasil pengujian laptop.

## 2. Pemeriksaan file dan backend

```powershell
Set-Location 'D:\Semester 5\WEEK 6\Proyek\HKBP'
Test-Path '.\app\backend\go.mod'
Test-Path '.\app\backend\internal\repository\keuangan\store.go'
Test-Path '.\scripts\Initialize-HKBP-Keuangan.ps1'
Test-Path '.\data\local\hierarchy.json'
Test-Path '.\app\frontend\package.json'
Test-Path '.\app\frontend\src\api\keuanganApi.js'
Test-Path '.\app\frontend\src\components\huria\keuangan\ReportForm.jsx'
Test-Path '.\app\frontend\src\pages\huria\AnggaranPage.jsx'
```
Semua True. Jika False, periksa ekstraksi dan penempatan file dahulu. Jika lokasi proyek berbeda, ubah path absolut pada semua langkah.

```powershell
Set-Location 'D:\Semester 5\WEEK 6\Proyek\HKBP\app\backend'
go version
go mod download
go test ./internal/domain/keuangan -v
go test ./...
```
Go mengikuti go.mod baseline (1.25.6). Jangan ubah go.mod agar memaksa kompatibilitas versi lama. Tes integrasi akan SKIP tanpa env opt-in. Hentikan jika build gagal.

## 3. MongoDB dan konfigurasi (root proyek)

```powershell
Set-Location 'D:\Semester 5\WEEK 6\Proyek\HKBP'
Test-NetConnection 127.0.0.1 -Port 27017
```
Jika TcpTestSucceeded=False: Win+R > services.msc > MongoDB Server > Start (atau gunakan Docker/mongod yang biasa dipakai). Compass > koneksi `localhost:27017` > Connect. Tidak klik Create database. Database `HKBP` dan `hkbp_keuangan_dev` jangan dihapus.

Jika konfigurasi belum ada, buat dari template:

```powershell
if (!(Test-Path '.\app\backend\.env.keuangan')) {
    Copy-Item '.\app\backend\.env.keuangan.example' '.\app\backend\.env.keuangan'
}
Get-Content '.\app\backend\.env.keuangan'
```
Tiga pengaturan harus seperti di bawah. Jika berbeda, backup dulu lalu buka file dengan `notepad '.\app\backend\.env.keuangan'`, edit tiga pengaturan, Ctrl+S, tutup Notepad. Panduan ini memakai MongoDB lokal.

```dotenv
HKBP_KEUANGAN_MONGO_URI=mongodb://127.0.0.1:27017
HKBP_KEUANGAN_DB=hkbp_keuangan_huria_dev
HKBP_KEUANGAN_PORT=8081
```

## 4. Seed database baru (hanya sekali)

Pada root HKBP:

```powershell
Set-ExecutionPolicy -Scope Process -ExecutionPolicy Bypass
.\scripts\Initialize-HKBP-Keuangan.ps1
```
Masukkan tiga password berbeda (10–72 karakter ASCII tanpa spasi) untuk Balige, Simaremare Jae, dan Pusat. Script meminta ulang jika syarat panjang salah. Jangan kirim password atau token ke chat. `Seed baru berhasil...` dan `Seed selesai...` adalah tanda keberhasilan. Jika sudah pernah seed database baru, jangan ulangi. Seed menolak database berisi collection; tidak ada reset otomatis. Jika seed parsial, periksa error dan metadata, jangan drop sembarang database.

Compass > refresh koneksi localhost:27017 > klik `hkbp_keuangan_huria_dev`. Periksa `distrik` 34, `resort` 858, `huria` 3869 baris unit, `users` 3, `keuangan_huria` 2 head aktif. Koleksi kategori, laporan, rencana, saldo, closure, histori menyimpan revisi; jangan menjumlahkan semua dokumen sebagai transaksi aktif. Database asli tidak digunakan oleh backend baru.

## 5. Tes integrasi MongoDB (backend)

```powershell
Set-Location 'D:\Semester 5\WEEK 6\Proyek\HKBP\app\backend'
$env:HKBP_KEUANGAN_TEST_MONGO_URI = 'mongodb://127.0.0.1:27017'
go test ./internal/handler/keuangan -run '^TestMongoIntegration$' -count=1 -v
Remove-Item Env:HKBP_KEUANGAN_TEST_MONGO_URI -ErrorAction SilentlyContinue
```
Tes harus PASS (bukan SKIP). Test database `hkbp_keuangan_huria_test` harus kosong; test menolak database yang sudah berisi collection dan membersihkan database yang dibuatnya sendiri. Tidak menyentuh database dev.

## 6. Frontend: instalasi dan pengujian (terminal yang sama)

```powershell
Set-Location 'D:\Semester 5\WEEK 6\Proyek\HKBP\app\frontend'
node -v
npm -v
npm ci
npm run test:roles
npm run test:keuangan
npm test
npm run build
```
Gunakan Node yang kompatibel dengan Vite pada package-lock.json. `npm ci` mempertahankan versi dependency baseline. Jangan npm audit fix --force atau mengganti lockfile hanya untuk mengejar build. Jika PowerShell memblokir npm.ps1, jalankan `npm.cmd ci` dan gunakan `npm.cmd` untuk perintah npm lain. Unit test role dan keuangan berjumlah 14 gabungan (4 + 10). Full Vitest dan production build belum dapat diuji pada lingkungan pembuatan ZIP karena cache dependency kosong dan unduhan tidak berhasil; **wajib lakukan di laptop**.

Periksa `.env` frontend: `VITE_API_URL=/api`. Jika masih diarahkan ke server lama, backup dan edit dengan `notepad .env` pada folder frontend. Jika belum ada, `Copy-Item .env.example .env`. Vite proxy kini memakai `127.0.0.1:8081`, strict port 5173 supaya tidak diam-diam berpindah port dan ditolak oleh CORS.

## 7. Jalankan server (2 terminal VS Code)

Terminal 1:

```powershell
Set-Location 'D:\Semester 5\WEEK 6\Proyek\HKBP\app\backend'
go run ./cmd
```
Biarkan terminal hidup. Browser: http://127.0.0.1:8081/api/health. Harus status ok, database `hkbp_keuangan_huria_dev`, schema `huria-revisi-terpisah`. Bila 503, cek seed/config. Jangan lanjut ke frontend jika health tidak berhasil.

Terminal 2: klik + di panel Terminal VS Code.

```powershell
Set-Location 'D:\Semester 5\WEEK 6\Proyek\HKBP\app\frontend'
npm run dev
```
Buka URL yang tampil, seharusnya http://localhost:5173. Jika port 5173 atau 8081 dipakai, hentikan server lama dengan Ctrl+C. Jangan jalankan FastAPI lama untuk sistem Huria baru. Bila sesi lama tersimpan, gunakan jendela Incognito atau logout. Login email `balige@hkbp.test`, `simaremarejae@hkbp.test`, `pusat@hkbp.test`, password yang ditentukan saat seed. Klik akun development hanya mengisi email; tidak ada password hard-coded.

## 8. QA browser (jangan hanya menilai screenshot halaman awal)

1. Login Balige. Dashboard: bulan Maret 2026 dan Juni 2026 (jika seed mencakup bulan itu) memiliki histori. Uang Kas mengikuti saldo akhir bulan, bukan saldo terkini. Cek bruto = bagian Huria + alokasi Pusat; kas akhir = kas awal + bagian Huria − pengeluaran. Nilai `—` bukan Rp0. Bulan berjalan mungkin belum ada laporan; grafik empty state tidak berarti database rusak.
2. Data Tabel: filter jenis, kategori, periode; periksa minggu/bulan/tahun, pencarian, urutan, pagination, jumlah hasil filter. Tahunan menampilkan kolom bulanan, pilih Januari–Desember. Bulanan satu bulan menampilkan realisasi target/anggaran. Klik Custom Export Excel > pilih tabel, kolom, kategori, periode > Unduh Excel > buka file, cek nilai numerik. Ringkasan kas tidak dibatasi kategori, status hanya dibatasi jenis. Tidak ada CSV pada UI baru.
3. Visualisasi: coba Line Chart, Bar Chart, Horizontal Bar Chart, Pie Chart, Stacked Bar Chart, Histogram, Box Plot, Area Chart, Treemap, Heatmap. Histogram/Box Plot menggunakan data minggu. Data kosong tidak diisi nol. Area membutuhkan nilai lengkap, stacked hanya periode yang tersedia untuk seluruh kategori; sebagian periode dapat parsial. Maks 20 seri untuk keterbacaan; filter untuk mempersempit. Ekspor Excel.
4. Kelola Kategori: tambah kategori uji pemasukan, lihat kelompok sistem, edit nama, nonaktifkan (bukan hapus histori). Pastikan akun lain tidak melihat kategori tersebut. Nama nonoperasional tertentu ditolak karena aturan sentralisasinya belum disepakati.
5. Kelola Keuangan: pilih kartu Pemasukan atau Pengeluaran. Bulan lampau tertutup: tombol Lihat (baca saja), Buka kembali bulan dengan alasan sebelum koreksi. Bulan terbuka: tombol Input Mingguan jika ada minggu berakhir tanpa laporan. Pada fixture seed 6 Des 2026, Simaremare Jae pengeluaran minggu berakhir 29 Nov 2026 belum diisi; pilih November 2026, klik Input Mingguan. Jika seed tanggal berbeda, cari minggu yang belum lapor dari Pengingat. Minggu berakhir 6 Des baru bisa diisi mulai 7 Des. Jangan mengubah tanggal sistem. 
6. Form input: centang beberapa kategori, isi nominal; tambah kategori baru jika perlu. Klik Periksa & hitung (server preview), periksa pembagian 45%/55% dan kas; klik Simpan seluruh laporan. Kategori baru harus muncul pada Kelola Kategori setelah commit; kategori tidak dicentang tersimpan nol. Klik Lihat, Edit, Periksa & hitung, Simpan. Periksa saldo berubah hanya sebesar selisih. Uji Batalkan dengan alasan jika ingin membatalkan laporan uji; audit tetap ada. Simpan hanya ketika periode terbuka. Pembatalan dapat ditolak jika kas menjadi tidak cukup; jangan memaksa.
7. Anggaran & Target: pilih bulan terbuka (misalnya Desember 2026), Pemasukan > Tetapkan/Edit target > isi checklist > Periksa rancangan > Simpan semua. Target tidak mencadangkan uang. Pengeluaran > Edit/Tetapkan anggaran > coba nominal > lihat batas maks. per kategori dan sisa kas > Periksa rancangan > Simpan semua. Uang kas tidak berubah saat rencana dibuat. Setelah catat pengeluaran, kas turun sebesar realisasi; cadangan berkurang sesuai realisasi. Pembatalan rencana memerlukan alasan, transaksi aktual tidak dihapus. Estimasi target hanya muncul jika prasyarat backend terpenuhi sebelum laporan terakhir; belum ML.
8. Wilayah & Huria: klik Distrik > Resort > Huria, ganti card/table, cari, pindah halaman, gunakan breadcrumb dan ekspor master. Status aktif, pimpinan, jumlah jemaat, dan finansial gereja lain tidak direka dari master. ID internal tidak sama dengan ID resmi.
9. Logout, login Simaremare Jae. Pastikan data finansial dan kategori Balige tidak muncul. Pusat hanya workspace transisi: rekap bulanan dan direktori; fitur lama Pusat tetap di source, tidak aktif pada API baru. Jangan menilai Pusat sebagai sudah selesai.
10. Catat screenshot/hasil tes actual. Jika error 409 atau jaringan tidak stabil setelah simpan, tutup form, refresh, periksa apakah commit sudah terjadi sebelum ulangi. Jangan reset database untuk memperbaiki UI.

## 9. ETL warehouse (terminal 3; opsional untuk operasional, diperlukan untuk analitik)

Hentikan input saat snapshot. Tidak perlu start Uvicorn.

```powershell
Set-Location 'D:\Semester 5\WEEK 6\Proyek\HKBP'
if (!(Test-Path '.\app\analytics\.venv\Scripts\python.exe')) {
    python -m venv app/analytics/.venv
}
.\app\analytics\.venv\Scripts\python.exe -m pip install pymongo python-dotenv
.\app\analytics\.venv\Scripts\python.exe -m unittest discover -s etl -p 'test_build_keuangan_warehouse.py' -v
.\app\analytics\.venv\Scripts\python.exe etl/build_keuangan_warehouse.py
Test-Path '.\data\processed\warehouse_keuangan.db'
```
Periksa output status ok, jumlah baris. Warehouse lama tidak ditimpa. Backup file warehouse_keuangan.db bila diperlukan. FastAPI lama tidak sinkron dengan schema baru; baru jalankan setelah tahap analitik berikutnya menyesuaikannya. Tidak mengklaim model ML sudah dibuat.

## 10. Git dan pekerjaan sehari-hari

Setelah seluruh QA lulus, dari root: `git status --short`, `git diff --stat`. Jangan commit `.env`, `.env.keuangan`, `.env.keuangan.backup`, master `data/local/hierarchy.json` tanpa izin, database/dump, backup, node_modules, dist, .venv, cache, data ekspor. Cek tracked files (`git ls-files`); ignore tidak menghentikan tracked file. Stage hanya path source dan docs dari manifest masing-masing paket. Jangan `git add .` tanpa pemeriksaan. Pilih branch pengembangan kelompok, commit sesuai kontribusi, push, buat PR dan review.

Pemakaian berikutnya cukup nyalakan MongoDB, buka VS Code, Terminal 1 `Set-Location 'D:\Semester 5\WEEK 6\Proyek\HKBP\app\backend'; go run ./cmd`, Terminal 2 `Set-Location 'D:\Semester 5\WEEK 6\Proyek\HKBP\app\frontend'; npm run dev`. Tidak perlu seed, npm ci, go mod download atau ETL tiap kali start.

**Status pengujian:** package dependency, browser E2E, MongoDB langsung, Go 1.25.6 dan Windows belum terverifikasi oleh penyusun paket. Gunakan checklist di atas sebagai quality gate, bukan jaminan tidak ada error.
