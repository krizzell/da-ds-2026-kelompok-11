# Kontrak API operasional Huria final — S1B-2A

Tanggal 11 Desember 2026 (WIB). PG-003 tetap berlaku. API ini merupakan paket operasional backend, bukan perubahan UI atau cutover. Server opt-in `go run ./cmd/serve-final` di `127.0.0.1:8082` menggunakan `hkbp_keuangan_final_dev`, konfigurasi `.env.keuangan.final`. Legacy tetap di 8081. Tidak ada perubahan nama DB, koleksi, schema, initializer, saldo awal, password, ETL atau model. Jangan seed ulang, reset, drop, edit opening langsung, atau ganti URL frontend sebelum S2 siap.

## 1. Identitas dan kontrak HTTP

Endpoint identity/directory S1B-1 dipertahankan. GET `/api/health` melaporkan stage `S1B-2A`, scope `identity-directory-huria-commands`, version `PG-003`. Semua endpoint di bawah prefix `/api/keuangan/huria` memerlukan `Authorization: Bearer <token>` dan role HURIA. ID aggregate berasal hanya dari akun dan managed chain yang diperiksa setiap request, tidak dari path/query/body pengguna. Pusat mendapat 403; token kosong/kedaluwarsa mendapat 401. Endpoint legacy dan Pusat operasional yang belum terdaftar tetap 404. Tidak ada fallback.

### Pembacaan

| Method | Path relatif terhadap `/api/keuangan/huria` | Respons |
|---|---|---|
| GET | `/finance` | State privat Huria sendiri, version, saldo, periode WIB, status fasilitas, ruleset |
| GET | `/acceptance?month=YYYY-MM` | `{version,acceptance:{month,status,sequence,acceptedAt?}}`, status saja |

GET finance tidak menerima query parameter. GET acceptance wajib tepat satu month valid, tidak di masa depan; bulan sebelum onboarding dapat menghasilkan NOT_APPLICABLE. Status NOT_REPORTED, PENDING, READY, ACCEPTED, REOPENED mengikuti domain PG-003. Tidak ada nominal keputusan, basis target, ID revisi, digest, reviewToken, aktor Pusat atau private target pada respons acceptance. Tidak menyediakan notifikasi push; UI nanti membaca status/acceptedAt. Tidak ada akses untuk mengubah approval.

Respons finance/mutation/preview:

```json
{
  "finance": {
    "id": "H-1657", "version": 1, "opening": 300000,
    "start": "2023-01-01", "categories": [], "reports": [],
    "plans": [], "closed": [], "facilityPeriods": []
  },
  "balance": {"cash": 300000, "reserved": 0, "available": 300000},
  "today": "2026-12-11", "currentWeek": "2026-12-13",
  "facilityActive": false, "ruleset": "PG-003", "preview": false, "changed": false
}
```

Contoh hanya bentuk respons; array kategori pada database awal sebenarnya berisi 17 entri. Kategori, laporan, rencana dan closed diurutkan. FacilityPeriods berisi interval Minggu `[from,until)`, akhir kosong berarti masih aktif. Kategori fasilitas tetap ada di master untuk pengaturan modul; S2 menyembunyikan kategori fasilitas yang tidak berlaku dari form dan menampilkan histori yang sah. Huria dapat membaca bruto, lokal, central dari laporannya sendiri; private target/approval/audit/head tidak diserialisasi. Snapshot finance saat ini memuat histori aktif seluruhnya; endpoint analitik/filter/histori revisi dan ekspor khusus adalah cakupan S1B-2B. Benchmark untuk dataset panjang belum dilakukan.

## 2. Perintah operasional

Semua path berikut menggunakan POST `/api/keuangan/huria/commands/<action>` dan body JSON dengan `version` (integer positif versi aggregate terakhir). `reason` opsional (maks 500 byte), wajib nonkosong pada cancel dan reopen. Hanya field yang disebut di tabel dan `version`, `reason` yang diterima. Query tidak diperbolehkan. Waktu dan actor diisi server. Maks body 256 KiB, maksimum 300 rows dan 20 newCategories per laporan, kategori total maksimum 300 (batas storage). JSON field tak dikenal, kunci ganda (termasuk beda kapital), field required kosong/null, data trailing, nominal pecahan/negatif/tidak sesuai flag, dan identitas/alokasi buatan klien ditolak. Nilai per row <= MaxMoney Rp1 triliun; total state mengikuti batas integer aman repository. Semua tanggal Minggu harus format YYYY-MM-DD kanonik; bulan YYYY-MM.

| Action | Field wajib selain version | Field opsional selain reason | Perilaku |
|---|---|---|---|
| category | name, kind | parentId, week | Tambah kategori biasa/subkategori; ID acak server, week default Minggu berjalan |
| facility-toggle | enabled (boolean) | - | ON/OFF untuk Minggu berjalan; retry state sama tidak commit |
| facility-category | name | week | Tambah anak Fasilitas Gereja ketika aktif |
| rename | id, name | - | Ubah nama master; snapshot laporan tetap |
| disable | id | - | Nonaktif efektif Minggu berikutnya, induk harus bebas anak aktif |
| reactivate | id | - | Aktifkan kembali dengan histori interval |
| preview-report | week, kind, mode, rows | newCategories | Validasi, alokasi, saldo hipotetis; tanpa commit |
| report | week, kind, mode, rows | newCategories | Simpan atau koreksi laporan; domain dan storage melakukan validasi |
| cancel-report | week, kind, reason | - | Batalkan laporan yang belum dikunci; audit |
| preview-plan | month, kind, mode, rows | - | Validasi anggaran pengeluaran tanpa commit |
| plan | month, kind, mode, rows | - | Buat/edit anggaran pengeluaran |
| cancel-plan | month, kind, reason | - | Batalkan anggaran pengeluaran jika bulan terbuka |
| close | month | - | Tutup bulan lokal lengkap setelah bulan berakhir |
| reopen | month, reason | - | Buka kembali bulan lokal, validasi kas/cadangan |

`kind`: PEMASUKAN/PENGELUARAN; plan/cancel-plan hanya PENGELUARAN. `mode`: create/update wajib untuk report/plan dan preview; create untuk data baru, update untuk yang sudah ada. `rows`: array eksplisit `{id,amount,checked}`. `amount` dan `checked` harus ada, termasuk nol/false. `rows:[]` menyimpan laporan nol eksplisit dengan default leaf yang berlaku, bukan laporan hilang. Omitted/null rows ditolak. `newCategories` opsional berupa array `{id,name,parentId?}`: `id` sementara hanya referensi body, bukan ID storage; parent baru harus muncul sebelum anak. Nama/parent, jenis, histori serta aturan fasilitas memakai ApplyChange/domain final. `I-IBADAH` merupakan contoh induk; `I-1A` adalah leaf default. Induk yang memiliki anak bukan row tambahan.

Contoh preview (fixture, bukan data asli):

```json
{"version":1,"week":"2023-01-01","kind":"PEMASUKAN","mode":"create","rows":[{"id":"I-1A","amount":1000000,"checked":true}]}
```

Preview menggunakan versi sama, clone aggregate, `preview:true`, tanpa persist/commit. Bila kemudian menyimpan, kirim body asli ke `report` dengan version yang sama (selama belum berubah), **bukan hasil preview**. ID sementara dari newCategories tetap dipakai; ID yang dihasilkan preview tidak dijamin sama dengan commit. Tidak perlu melakukan preview terlebih dahulu jika validasi final dilakukan saat save. Semua write memakai ApplyChange, cek state repository (`ValidateFinalFinance`), version+1, audit dan FinalStore.Commit. Perintah tanpa perubahan state (mis. toggle ON saat sudah ON) tidak menaikkan version. Successful write: `preview:false, changed:true` versi baru; no-op `changed:false` versi tetap. Preview dapat mengembalikan `changed:true` tanpa menulis. Validasi domain/preview tidak menjamin CAS atau ketersediaan MongoDB pada commit. Tidak ada retry tulis otomatis; reload setelah 409/503 untuk memastikan hasil aktual. Pending/accepted ditentukan oleh approval yang aktif, bukan pembayaran bank. Laporan pemasukan accepted tidak bisa diedit/dibatalkan; buka kembali lokal tidak membuka approval Pusat. Pengeluaran tetap independen dari approval Pusat.

## 3. Error contract

`{"error":"..."}`. 400 input/domain/state tidak valid, 401 sesi, 403 role, 404 endpoint tidak tersedia, 409 stale version/CAS atau income accepted, 503 DB/data/hasil penyimpanan belum terkonfirmasi. Tidak meneruskan pesan driver MongoDB, URI, BSON atau credential. Tidak ada perubahan schema. Batas versi aman untuk JS. Audit actor dari sesi dan timestamp UTC. Uji role/digest/session tetap regresi S1B-1. Sebelum deploy publik, TLS/rate limiting/secure production configuration tetap diperlukan.

## 4. Pemasangan dan gate Windows

Hentikan server final Ctrl+C. Ekstrak `HKBP_S1B-2A_PATCH.zip` di luar project. Di PowerShell, jalankan:

```powershell
$root = "D:\Semester 5\WEEK 6\Proyek\HKBP"
$patch = "D:\HKBP_PATCH\HKBP_S1B-2A_PATCH"
python (Join-Path $patch "scripts\apply_hkbp_s1b_2a.py") --project-root $root
# jika DRY-RUN OK
python (Join-Path $patch "scripts\apply_hkbp_s1b_2a.py") --project-root $root --apply
Set-Location "D:\Semester 5\WEEK 6\Proyek\HKBP\app\backend"
go test -count=1 ./...
go build -o "$env:TEMP\hkbp-s1b-2a.exe" ./cmd/serve-final
go build -o "$env:TEMP\hkbp-legacy-s1b-2a.exe" ./cmd
```

Jangan lanjut jika perintah gagal. Tes integrasi menggunakan namespace test unik, bukan DB final dev. MongoDB lokal harus Running. Jalankan dalam folder backend:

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

Target kedua test PASS (bukan SKIP). Integration test baru menulis fixture pada DB test unik, memeriksa preview tidak menulis, round-trip report dan anggaran, audit, scope, lock approval dan runtime nonempty, lalu membersihkan DB test. Tidak pernah menulis histori ke DB final dev. Jika gagal, kirim log tanpa URI/password/token.

Terminal 1: `Set-Location "D:\Semester 5\WEEK 6\Proyek\HKBP\app\backend"`; `go run ./cmd/serve-final` (port 8082). Terminal 2:

```powershell
Invoke-RestMethod "http://127.0.0.1:8082/api/health"
Set-Location "D:\Semester 5\WEEK 6\Proyek\HKBP"
Set-ExecutionPolicy -Scope Process -ExecutionPolicy Bypass -Force
.\scripts\Test-HKBP-HuriaAPI.ps1
```

Masukkan password ketiga akun secara tersembunyi. Smoke aktual hanya login/logout, GET, dan preview (tidak melakukan save). Jika minggu pertama sudah ada report/closed, preview bisa SKIP; pada checkpoint awal kosong seharusnya preview berhasil. Memeriksa finance/balance sebelum dan sesudah identik. Target `SMOKE HURIA OK`. Jangan menjalankan mutation contoh pada DB dev hanya untuk tes. Identity smoke lama kompatibel dengan stage S1B-1 dan S1B-2A. Hentikan server setelah selesai jika diperlukan. Kode live adapter/PowerShell/actual dev smoke belum dijalankan oleh assistant; user perlu mengonfirmasi. Jika perlu rollback, stop server dan `python (Join-Path $patch "scripts\apply_hkbp_s1b_2a.py") --project-root $root --rollback "PATH_BACKUP"` dengan path aktual dari installer. Rollback source tidak mengubah MongoDB. Gunakan checksum installer dan backup; jangan paksa replace konflik.

## 5. Gate berikutnya

S1B-2A hanya dianggap accepted setelah PM menerapkan patch, full build/test, integration kedua test, runtime health S1B-2A dan smoke aktual. Lanjut S1B-2B: read models ringkasan/histori/series/ekspor, parent-child aggregation, missing vs explicit zero, status/availability, no income target local; kemudian S1B-3 untuk API Pusat central-only, approval/reopen/target/onboarding. S2/S3 frontend terpisah. S4 import provenance dan rekonsiliasi opening, ETL/analytics; S5 target tahunan deterministic growth bukan ML terlatih, DASI rubrik masih gap; S6 QA/deploy/akademik; S7 pembagian patch role dengan kontribusi nyata. Jangan commit secrets/private data/DB/ZIP. Semua roadmap dan A-E tetap berlaku. Deadline 13 Desember 2026 23:59 WIB.
