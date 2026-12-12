# API histori dan ekspor Huria final — S1B-2B-2

Tanggal 11 Desember 2026 (WIB). Ruleset PG-003. Melengkapi S1B-2A dan S1B-2B-1, bukan pengganti business logic. Runtime lokal tetap `http://127.0.0.1:8082`, health `stage:S1B-2B-2`, `scope:identity-directory-huria-commands-reads-history-export`. Seluruh endpoint sebelumnya dipertahankan. Belum ada API operasional Pusat atau cutover frontend. Tidak ada perubahan schema, collection, indeks, initializer, saldo awal, data, ETL, model atau konfigurasi privat.

## 1. Akses dan konsistensi

Semua endpoint di bawah berprefix `/api/keuangan/huria`, memakai bearer token final dengan role HURIA; owner hanya dari sesi dan managed chain. Tanpa token 401, Pusat 403, field owner dari client/query lain 400. Tidak ada fallback legacy. `Cache-Control: no-store`, `nosniff`, CORS lokal seperti sebelumnya. Tidak ada penulisan keuangan, perubahan versi, pembuatan file server atau pengiriman ke pihak ketiga. Kegagalan storage/encoding 503 generik, tanpa detail driver. Semua empat endpoint menerima header opsional `X-HKBP-Expected-Version` berupa integer desimal positif kanonik, batas JS safe integer, tanpa duplikat. Header salah 400; bila versi berbeda saat membaca head, 409 dan client wajib reload. Omit untuk membaca data terkini. Gunakan versi dari dataset/finance ketika ekspor, dan versi dari halaman histori pertama ketika meminta halaman berikutnya/snapshot. Satu head yang sudah terbaca menjadi snapshot immutable untuk proses baca; concurrent commit setelah baca tidak mengubah hasil yang dipin. Jangan menyamakan versi dengan waktu observasi bank. Tanggal dataset mengikuti WIB pada saat request; bandingkan `today` dataset dengan header `X-HKBP-Dataset-Day` bila request melewati tengah malam.

## 2. Histori dan snapshot

`GET /api/keuangan/huria/history?limit=50&beforeVersion=15`

- `limit` opsional default 50, 1–100. `beforeVersion` opsional, eksklusif; hilangkan untuk halaman terbaru. Hanya dua key ini; nilai kosong, duplikat, negatif, nonkanonik, unknown atau out-of-range ditolak. Tidak menerima revision ID, actor, Huria ID atau query bebas.
- FinalStore.HistoryPage membaca head publik sekali, mengikuti rantai `lastAudit` dan `before` immutable, memvalidasi owner, versi dan previous link. Tidak query audit langsung berdasarkan logical version karena staging yang gagal dapat menyisakan orphan. Mengembalikan event ringan, bukan raw Head. `FinalHistoryWindow=1000` revisi terbaru; `oldestVersion=max(1,currentVersion-1000)`. Limit window adalah keputusan defensif implementor untuk membatasi traversal, bukan kebijakan penghapusan/retensi; seluruh histori tetap disimpan. Akses lebih lama di luar window belum disediakan oleh API publik, dapat ditangani melalui pengembangan lanjutan/alat audit berizin. Bukan hasil benchmark. Deadline context runtime 30s tetap berlaku.
- Respons `{id,version,oldestVersion,olderHistoryRetained,nextBeforeVersion,events:[{version,action,at?,source?,reference?,reason?}]}`. Version awal 1 tidak memiliki event; events [] bukan null. `nextBeforeVersion:null` bila selesai pada window. Untuk halaman berikutnya kirim cursor itu sebagai `beforeVersion` dan header expected version. `olderHistoryRetained:true` jika terdapat versi lebih lama di luar window. Version awal dapat dibaca dari endpoint snapshot bila berada dalam window.
- Action lokal allow-list: category, rename, disable, reactivate, facility-toggle, facility-category, report, cancel-report, plan, cancel-plan, close, reopen. Event lokal yang dibuat oleh akun sesi dapat menampilkan timestamp UTC, `source:HURIA`, referensi kanonik jenis/periode/ID dan alasan lokal sendiri. Event sistem lokal ditandai `SISTEM` tanpa referensi atau alasan internal. Tidak mengembalikan email actor atau before raw. Keputusan central-approve/reopen menjadi `PENERIMAAN_DITERIMA`/`PENERIMAAN_DIBUKA_KEMBALI`, `source:PUSAT_HKBP`, timestamp dan bulan bila reference kanonik; tidak ada acceptedBy/reopenReason internal, review token, digest, nilai approval atau referensi laporan. Target/unknown internal event menjadi `PERUBAHAN_INTERNAL` dengan versi saja (tidak ada jenis target, nominal, basis, waktu, aktor atau alasan).

`GET /api/keuangan/huria/history/version?version=2`

- Wajib tepat satu versi positif kanonik dalam window dan tidak melebihi head. FinalStore.HistoryVersion mengikuti rantai publik yang sama sampai versi tersebut, lalu membaca aggregate dari immutable refs. Tidak ada restore otomatis atau commit, tidak membaca orphan. Respons `{id,version:currentVersion,snapshotVersion,readOnly:true,finance,balance}`. Finance menggunakan proyeksi lokal allow-list yang sama seperti S1B-2A (ID, version, opening, start, categories, reports, plans, closed, facilityPeriods); balance berdasarkan aggregate pada versi tersebut, bukan saldo bank atau rekonstruksi as-of berdasarkan tanggal. Tidak mengirim field internal approvals, targets, audit, head, refs, digest atau basis. UI jangan gunakan snapshot sebagai form aktif atau menimpa data terbaru. Bila pengguna ingin koreksi, kembali ke finance aktif dan lakukan command dengan version saat ini serta aturan persetujuan/penutupan.

## 3. CSV dan Custom Export Excel

`POST /api/keuangan/huria/export/csv` dan `POST /api/keuangan/huria/export/xlsx`. Kedua read-only, memakai request body yang **sama persis** dengan POST dataset (lihat API_FINAL_S1B_2B_1.md). Contoh:

```json
{"from":"2026-11-01","to":"2026-11-30","mode":"month","kind":"PEMASUKAN","basis":"local","categoryIds":["I-IBADAH","I-1A"]}
```

Strict decodeFinalDataset + Finance.DatasetFinal, tidak menghitung ulang persentase, tidak memanggil legacy export. Range <=10 tahun menurut kontrak sebelumnya, 300 ID, 32KiB, 60.000 group-period points/expected category-week cells. Omitted categoryIds berarti semua root relevan; [] tidak memilih apa pun; null invalid. Parent+child dedup menggunakan ID dan histori yang sama seperti tabel. Minggu belum berakhir/missing tidak dibuat nol. Mode week/month/year, basis gross/local/central untuk income, gross untuk expense. Semua nominal rupiah integer. Kirim ulang filter asli, bukan request echo yang mungkin berisi categoryIds:null. Versi dari response dataset menjadi header expected version untuk menghindari unduhan versi berbeda dari tabel.

Response binary `200`, CSV `text/csv; charset=utf-8`, XLSX `application/vnd.openxmlformats-officedocument.spreadsheetml.sheet`, `Content-Disposition: attachment` nama aman `HKBP_<id>_<mode>_<from>_<to>_v<version>.<format>`, `X-HKBP-Finance-Version`, `X-HKBP-Dataset-Day`, `Content-Length`. CORS mengizinkan expected-version header dan mengekspos tiga header download (Content-Disposition, version, day). Frontend mendatang: fetch with bearer, cek response status, version/day, buat blob dan object URL, unduh, revoke URL; 409 reload tanpa download, 400 validasi filter. Jangan taruh token pada URL/file name.

### CSV dan worksheet Data Tabel

CSV UTF-8 BOM, rectangular, satu row per kelompok efektif-periode, sama dengan worksheet Data Tabel. Tidak ada baris subtotal tambahan atau baris TOTAL sehingga kolom nominal dapat dijumlahkan satu kali. Header 20 kolom:

`huria_id,versi,tanggal_awal,tanggal_akhir,mode,jenis,dasar_nominal,periode,id_kategori,nama_kategori,kelompok,id_induk,fasilitas,nominal_rp,sel_diharapkan,sel_tercatat,lengkap,minggu_dijadwalkan,minggu_selesai,minggu_dilaporkan`

Blank nominal berarti null (no observed rows/no selection), string `0` berarti observed zero. Metadata category current, observasi nama snapshot tersedia pada sheet Observasi. Coverage laporan diulang per row kategori-periode untuk konteks, **jangan dijumlahkan antar kategori**. Coverage sel/nominal dapat reconcile karena group disjoint. Explicit none menghasilkan CSV header-only, Data Tabel header-only, Observasi header-only; XLSX masih memuat Ringkasan dan coverage Periode. CSV tidak memiliki tipe data spreadsheet; integer tetap utuh pada bytes CSV, tetapi jika Excel melakukan auto-conversion, leading zeros pada ID dan angka >15 digit dapat dibulatkan. Untuk angka tepat, import CSV sebagai teks pada kolom yang relevan atau gunakan XLSX. Text cell yang berisiko formula injection (leading = + - @, varian fullwidth, leading whitespace/control/BOM/format characters) diberi prefix apostrof pada CSV, numeric cells tidak diubah. CSV parser dapat melihat apostrof tersebut; bukan perubahan nama pada database. Tidak ada formula dari input pengguna pada XLSX.

### XLSX empat worksheet

| Sheet | Grain dan isi |
|---|---|
| Ringkasan | Identitas, versi, tanggal WIB, filter, pilihan efektif, total nominal nullable, coverage sel, catatan grain dan presisi |
| Periode | Total terpilih per periode, coverage sel dan laporan |
| Data Tabel | 20 kolom dan satu row per kelompok-periode, sama dengan CSV |
| Observasi | Satu row per kategori-minggu tersimpan, snapshot nama/induk/grup, fasilitas/checked dan nominal sesuai basis |

Gunakan salah satu grain saat menjumlahkan; jangan menjumlahkan total lintas sheet. XLSX ditulis sebagai ZIP OOXML standar dengan inlineStr eksplisit, numeric cells untuk integer <=15 digit, integer lebih panjang disimpan sebagai teks exact (jumlah perlu parsing tepat, bukan SUM Excel secara langsung). Blank cell tetap blank; tidak ada formula, macro, external link atau file XML mentah sebagai output. Header bold hitam, lebar kolom, freeze row 1 dan autofilter jika terdapat data. Tidak bergantung pada package Go eksternal baru. QA openpyxl independen berhasil membuka dua workbook fixture dan memeriksa cell types, empat sheet, freeze/filter, header, angka, missing dan formula. Ini bukan tes Excel aplikasi desktop atau benchmark data produksi.

## 4. Gate Windows

Hentikan server final lama dengan Ctrl+C. Ekstrak ZIP ke luar project; sesuaikan lokasi patch. Jangan hentikan MongoDB, jalankan initializer ulang, ganti .env atau ubah frontend URL.

```powershell
$root = "D:\Semester 5\WEEK 6\Proyek\HKBP"
$patch = "D:\HKBP_PATCH\HKBP_S1B-2B-2_PATCH"
python (Join-Path $patch "scripts\apply_hkbp_s1b_2b_2.py") --project-root $root
# Hanya lanjut bila DRY-RUN OK tanpa konflik
python (Join-Path $patch "scripts\apply_hkbp_s1b_2b_2.py") --project-root $root --apply
Set-Location "$root\app\backend"
go test -count=1 ./...
go build -o "$env:TEMP\hkbp-s1b-2b-2.exe" ./cmd/serve-final
go build -o "$env:TEMP\hkbp-legacy-s1b-2b-2.exe" ./cmd
```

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

Harus PASS, termasuk subtests `read-models` dan `history-exports`. Test memakai namespace unik yang dibuat dan dihapus, bukan database dev. Terminal1:

```powershell
Set-Location "D:\Semester 5\WEEK 6\Proyek\HKBP\app\backend"
go run ./cmd/serve-final
```

Biarkan server berjalan. Terminal2:

```powershell
Test-NetConnection 127.0.0.1 -Port 8082
Invoke-RestMethod "http://127.0.0.1:8082/api/health"
Set-Location "D:\Semester 5\WEEK 6\Proyek\HKBP"
Set-ExecutionPolicy -Scope Process -ExecutionPolicy Bypass -Force
.\scripts\Test-HKBP-HuriaExports.ps1
```

Prompt password ketiga akun; tidak menampilkan password/token. Smoke memeriksa RBAC, owner, halaman dan snapshot versi, empat basis/jenis CSV/XLSX per Huria dibanding dataset, null, clear-selection CSV, 409, finance dan balance sebelum/sesudah, logout; file unduhan ke folder TEMP ber-GUID lalu dibersihkan, tidak menyimpan transaksi. Target `SMOKE HURIA EXPORTS OK: histori, snapshot, CSV, XLSX, owner, versi dan read-only.` Bila koneksi gagal, cek terminal1 jangan menghentikan server, TCP8082 dan health. Jangan lanjut jika ada tes gagal atau skip live. Rollback source dengan installer `--rollback` backup nyata setelah hentikan server; tidak merubah MongoDB. Pemasangan menolak checksum konflik. Data final tetap terisolasi; no legacy cutover. Lanjut S1B-3 setelah PM acceptance.
