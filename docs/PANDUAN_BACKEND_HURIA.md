# Panduan update Windows — backend dahulu (replace manual)

Gunakan source asli HKBP2(3).zip sebelum patch yang ditarik, bukan campuran dua patch. Paket ini berisi file lengkap yang berubah/baru, bukan pengganti semua isi folder HKBP. Tidak ada file React, CSS, Vite, atau frontend. Tidak perlu Apply-Huria.ps1. Jangan menjalankan frontend untuk menilai integrasi sampai tahap frontend selesai. Database HKBP dan hkbp_keuangan_dev dibiarkan.

## 1. Backup dan copy manual (File Explorer)
1. Hentikan backend/frontend/FastAPI dengan Ctrl+C. MongoDB Server boleh tetap berjalan.
2. Backup proyek lengkap ke folder lain, termasuk file lokal, dan catat branch Git. Jika masih memakai patch yang ditarik, pulihkan baseline asli terlebih dahulu dari backup/Git yang benar. Jangan menimpa perubahan anggota kelompok; jangan gunakan git reset --hard. Jika hanya memiliki ZIP HKBP2(3).zip, ekstrak dulu ke folder sementara; file app/backend.zip berisi folder backend. Kembalikan folder backend asli dari sumber tersebut sebelum merge patch. Frontend asli akan dipertahankan/digunakan pada tahap berikutnya. Jangan copy .env lama yang berisi kredensial secara publik.
3. Ekstrak ZIP paket tahap backend. Buka FILE_UPDATE, pilih seluruh isinya (Ctrl+A), Ctrl+C. Buka `D:\Semester 5\WEEK 6\Proyek\HKBP` (root berisi app, data, docs, scripts), Ctrl+V. Pilih Replace the files in the destination jika Windows meminta. Gabungkan folder, jangan hapus folder lama. Jangan paste folder FILE_UPDATE sebagai satu folder.
4. Buka VS Code -> File -> Open Folder -> root HKBP -> Terminal -> New Terminal (PowerShell).

## 2. Cek struktur dan versi
Semua perintah berikut menggunakan terminal VS Code di root kecuali dinyatakan lain.
```powershell
Set-Location 'D:\Semester 5\WEEK 6\Proyek\HKBP'
Test-Path '.\app\backend\go.mod'
Test-Path '.\app\backend\cmd\main.go'
Test-Path '.\app\backend\internal\repository\keuangan\store.go'
Test-Path '.\app\backend\internal\domain\keuangan\commands.go'
Test-Path '.\data\local\hierarchy.json'
Test-Path '.\scripts\Initialize-HKBP-Keuangan.ps1'
Test-Path '.\etl\build_keuangan_warehouse.py'
go version
```
Ketujuh Test-Path harus True, Go mengikuti go.mod asli (1.25.6). Jika False, periksa posisi folder. Tidak perlu mengganti go.mod atau go.sum; keduanya dipertahankan.

## 3. Jalankan pemeriksaan backend SEBELUM seed
```powershell
Set-Location 'D:\Semester 5\WEEK 6\Proyek\HKBP\app\backend'
go mod download
go test ./internal/domain/keuangan -v
go test ./...
```
Setiap perintah harus selesai tanpa error sebelum lanjut. Tes integrasi MongoDB di `go test ./...` memang skip tanpa environment opt-in. Lingkungan penyusun patch tidak bisa menjalankan build penuh karena Go 1.25.6/dependency tidak tersedia dan jaringan diblokir; hasil domain dan ETL terpisah telah diuji. Jangan mengabaikan error compile di laptop.

## 4. MongoDB dan konfigurasi
Kembali ke root:
```powershell
Set-Location 'D:\Semester 5\WEEK 6\Proyek\HKBP'
Test-NetConnection 127.0.0.1 -Port 27017
```
TcpTestSucceeded harus True. Jika False, nyalakan MongoDB Server di services.msc (atau metode Docker/mongod yang biasa dipakai). Buka Compass -> koneksi localhost:27017 -> Connect. Tidak klik Create database.

Buat konfigurasi baru dengan tiga baris pada template (jika sudah ada konfigurasi lama, simpan backup dulu):
```powershell
if (Test-Path '.\app\backend\.env.keuangan') {
    Copy-Item '.\app\backend\.env.keuangan' '.\app\backend\.env.keuangan.backup'
}
Copy-Item '.\app\backend\.env.keuangan.example' '.\app\backend\.env.keuangan' -Force
Get-Content '.\app\backend\.env.keuangan'
```
Hasil:
```
HKBP_KEUANGAN_MONGO_URI=mongodb://127.0.0.1:27017
HKBP_KEUANGAN_DB=hkbp_keuangan_huria_dev
HKBP_KEUANGAN_PORT=8081
```
Template juga memiliki baris komentar. Database baru berbeda dari hkbp_keuangan_dev yang lama. File .env lama jangan dihapus. Bila koneksi Mongo berbeda dari localhost, jangan timpa konfigurasi tanpa menyesuaikan URI; panduan ini khusus MongoDB lokal.

## 5. Generate database baru
Tetap di root:
```powershell
Set-ExecutionPolicy -Scope Process -ExecutionPolicy Bypass
.\scripts\Initialize-HKBP-Keuangan.ps1
```
Script meminta tiga password berbeda (10-72 karakter ASCII tanpa spasi). Jika panjang salah, script akan meminta ulang tanpa menghentikan proses. Jangan menulis password di chat, log atau Git. Akun: `balige@hkbp.test`, `simaremarejae@hkbp.test`, `pusat@hkbp.test`.
Jika berhasil: `Seed baru berhasil...` dan `Seed selesai...`. Refresh koneksi localhost di Compass, klik database hkbp_keuangan_huria_dev. 34 distrik, 858 resort, 3869 baris unit, 3 users, 2 head keuangan. Collection kategori/laporan/rencana memuat banyak revisi terpisah. Jangan membuat, mengubah atau menghitung semua dokumen revisi langsung sebagai data aktif. Data keuangan SIMULASI, bukan data asli Balige/Simaremare Jae.
Jika database sudah berisi collection, seed menolak menimpa. Jangan drop database. Jika metadata siap dan health berhasil, langsung lanjut; bila seed parsial, dokumentasikan output dan periksa dulu. Script tidak menyediakan reset otomatis.

## 6. Tes integrasi sungguhan (MongoDB lokal)
Di backend:
```powershell
Set-Location 'D:\Semester 5\WEEK 6\Proyek\HKBP\app\backend'
$env:HKBP_KEUANGAN_TEST_MONGO_URI = 'mongodb://127.0.0.1:27017'
go test ./internal/handler/keuangan -run '^TestMongoIntegration$' -count=1 -v
Remove-Item Env:HKBP_KEUANGAN_TEST_MONGO_URI -ErrorAction SilentlyContinue
```
Tes menggunakan database `hkbp_keuangan_huria_test` kosong; menolak bila sudah berisi collection dan menghapus database test yang dibuatnya saat cleanup. Tidak menyentuh dev. Pastikan PASS (bukan SKIP). Ini memeriksa seed, login, batas role, koreksi/pembatalan/pembuatan laporan, version conflict, query rekap, export, logout. Jika FAIL, hentikan; kirim output tanpa password/token.

## 7. Jalankan backend (Terminal 1)
Masih di folder app/backend:
```powershell
go run ./cmd
```
Biarkan berjalan. Buka browser http://127.0.0.1:8081/api/health. Hasil yang diharapkan adalah JSON status ok, database hkbp_keuangan_huria_dev, schema huria-revisi-terpisah. Jangan menjalankan seed lagi setiap kali start. Untuk saat ini **jangan menjalankan frontend lama sebagai uji hasil akhir**; tahap frontend akan mengubah API binding dan mempertahankan desain asli. FastAPI lama juga tidak perlu start.

## 8. Uji login API menggunakan PowerShell tanpa menampilkan token (Terminal 2)
Klik + pada panel Terminal VS Code. Jalankan:
```powershell
$base = 'http://127.0.0.1:8081/api'
$cred = Get-Credential -UserName 'balige@hkbp.test' -Message 'Masukkan password akun Balige hasil seed'
$body = @{ email=$cred.UserName; password=$cred.GetNetworkCredential().Password } | ConvertTo-Json
$login = Invoke-RestMethod -Uri "$base/auth/login" -Method Post -ContentType 'application/json' -Body $body
Remove-Variable body,cred
$headers = @{ Authorization = "Bearer $($login.token)" }
$login.user | Format-List nama,role,idHuria,namaHuria,namaResort,namaDistrik
$result = Invoke-RestMethod -Uri "$base/keuangan/month?month=2026-03" -Headers $headers
$result.summary | Select-Object month,opening,cash,gross,local,central,expense,expected,reportedIncome,reportedExpense,closed
Invoke-RestMethod -Uri "$base/auth/logout" -Method Post -Headers $headers
Remove-Variable login,headers,result
```
Nominal mengikuti seed yang baru, tidak harus sama dengan screenshot patch ditarik. Jika seed dibuat sebelum Maret 2026, pilih bulan historis yang tersedia. Jangan tampilkan $login.token. Perintah Get-Credential membuka prompt kredensial.

## 9. ETL (opsional setelah integrasi lulus)
Di Terminal 2, kembali root. Hentikan input saat mengambil snapshot; backend boleh hidup. Tidak perlu FastAPI.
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
ETL akan mengganti warehouse_keuangan.db yang lama jika sukses, tetapi tidak menyentuh warehouse.db asli. Simpan backup warehouse_keuangan.db bila perlu. Periksa status ok dan jumlah row, bukan hanya keberadaan file.

## 10. Git
Jangan push ke branch utama sebelum QA. `git status --short`, `git diff --stat`, periksa file yang ditandai pada MANIFEST.csv. `data/local/hierarchy.json` adalah master asli yang perlu izin publikasi, jangan commit. `.env.keuangan`, `.env.keuangan.backup`, .env lama, password, file SQLite hasil ETL, cache, dump, folder backup, node_modules, .venv tidak ikut commit. .gitignore tidak menghapus file yang sudah tracked, cek `git ls-files`. Commit hanya source, template, tests, schema, docs, script dan .gitignore. Master file dibagikan secara internal melalui cara yang berizin; anggota kelompok tidak bisa menjalankan seed hanya dari Git jika file master belum tersedia.

Selesai tahap backend ketika compile, domain test, integration test MongoDB, health, login/read, dan ETL (jika dijalankan) berhasil. Tahap frontend belum dikerjakan. Jangan menyatakan website lengkap atau push rilis final sebelum frontend dan QA selesai.
