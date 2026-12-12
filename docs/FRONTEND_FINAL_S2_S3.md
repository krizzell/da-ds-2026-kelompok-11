# S2-S3 - Workspace final Huria dan Pusat HKBP

Checkpoint 11 Desember 2026, setelah PM mengonfirmasi replace S1B-FINAL. Baseline 461 file hasil rekonstruksi exact; acceptance Windows S1B-3A dan S1B-FINAL ditunda atas arahan PM, bukan dianggap lulus. Satu paket UI terpadu; source backend tidak diubah, schema/isi MongoDB, saldo awal, ETL, model ML, file env dan lockfile tidak diubah.

## Runtime dan batas peran

- Entry `src/main.jsx` -> `App.jsx` -> `FinalSessionProvider` -> `HuriaLayout` atau `PusatHKBPLayout`. Navigasi aktif independen; semua route asing kembali ke dashboard role. Source legacy tetap disimpan untuk riwayat, tidak diimpor sebagai client/API atau halaman aktif.
- Vite dev 127.0.0.1:5173 dan preview 127.0.0.1:4173, `/api` diproxy ke 127.0.0.1:8082. Tidak ada fallback ke port 8081 atau env legacy. Client memeriksa health database, stage S1B-FINAL, schema dan ruleset sebelum login. Produksi memerlukan reverse proxy same-origin/TLS dan QA; jangan membuka port dev ke publik.
- Token bearer hanya di memori, tidak disalin ke storage legacy; refresh harus login kembali. Auth memeriksa `/auth/me`, logout mencabut sesi jika jaringan tersedia; 401 mengakhiri sesi yang relevan. Wajib ganti password sebelum workspace. Tidak ada password default dalam source. Otorisasi utama tetap backend, bukan menu.
- Pusat hanya memanggil API central-only dan direktori. Huria hanya membaca finance sendiri. Pemisahan scope dan role diuji backend sebelumnya, perlu acceptance gabungan terbaru.

## Delapan menu Huria

| Menu | Route aktif | Kontrak dan perilaku |
|---|---|---|
| Dashboard | /huria | finance, dashboard, acceptance, dataset; 5 KPI, kelengkapan, tren, kontribusi, kas tercatat bukan bank, temuan aktual |
| Data Tabel | /huria/tabel | dataset, filter jenis/basis/periode/kategori dan ekspor versi yang sama |
| Visualisasi | /huria/studio-visualisasi | dataset dengan 12 tipe grafik, fokus kategori, drill-down periode dan narasi deskriptif |
| Kelola Kategori | /huria/kategori | category, rename, disable, reactivate, hierarki induk/anak dan histori |
| Kelola Keuangan | /huria/keuangan | preview-report/report/cancel-report, close/reopen, acceptance, history dan snapshot |
| Anggaran | /huria/anggaran | preview-plan/plan/cancel-plan expense-only, rekap tahunan, realisasi dan cadangan |
| Fasilitas Gereja | /huria/fasilitas | toggle, kategori fasilitas dan histori 100% Huria; tanpa booking/pembayaran |
| Wilayah & Huria | /huria/wilayah | hierarchy read-only, pencarian dan filter |

Report/plan: form checklist leaf dan rupiah integer; kategori tidak dipilih nol eksplisit sesuai kontrak. Inline kategori maksimum 20 pada laporan. Preview dari server, perubahan input membatalkan preview, simpan mengirim ulang body asli dan expected version. Tidak ada kalkulasi pembagian di client. Sukses menampilkan state server, konflik/503 meminta muat ulang, tidak auto-retry. Bulan tutup dan penerimaan Pusat mengunci sesuai aturan. Histori snapshot read-only dan versi lama tetap disimpan sesuai batas API. Onboarding yang belum memasuki bulan aktif menampilkan state jelas.

## Tujuh menu Pusat

| Menu | Route aktif | Kontrak dan perilaku |
|---|---|---|
| Dashboard | /pusat | dashboard accepted dan pending terpisah, 5 KPI, tren, kontribusi, pencapaian target |
| Data Tabel | /pusat/tabel | dataset central-only, filter scope dan kategori; accepted default, pending/reported eksplisit |
| Visualisasi | /pusat/studio-visualisasi | 12 grafik, tidak mengekspos bruto/lokal/pengeluaran/fasilitas |
| Kelola Pelaporan | /pusat/pelaporan | reporting/months/review/approve/reopen, version dan reviewToken, konfirmasi, alasan koreksi |
| Target | /pusat/target | target/list, target, target/set; Des-Nov, rekomendasi deterministik, manual dengan alasan, basis dan progress |
| Kelola Wilayah & Huria | /pusat/kelola-wilayah | node/enroll/account/state/reset, master existing/baru, opening eksplisit, password sementara sekali |
| Wilayah & Huria | /pusat/wilayah | hierarchy full read-only |

Org: konfirmasi backup sebelum tindakan; requestId tetap sama untuk retry hasil ambigu (penanda hanya memori halaman; pindah halaman/refresh menghilangkannya, periksa keadaan server dahulu). Password sementara tidak masuk storage atau log UI. Setelah mutasi org/password pertama kontrak PG-003-RUNTIME-ORG-1 dapat terpromosi; backend sebelum S1B-FINAL tidak kompatibel. Rollback UI tidak mengembalikan database. Disable mempertahankan histori; reset mencabut sesi. Target pertumbuhan B^2/A bukan ML terlatih.

## Dataset dan visualisasi

Global filter tanggal/mode/jenis/dasar nominal atau status/scope/categoryMode. Kategori parent/child menggunakan ID, bukan kesamaan nama. Clear selection eksplisit [], default semua field omitted; scope Pusat maksimal 50 Huria. Rincian kategori Pusat satu Huria; kategori tidak sebanding tidak dapat dipilih eksplisit lintas-Huria. Unduhan menggunakan filter identik dan header expected-version (Huria) atau snapshot-token (Pusat). Konflik ditolak backend. Null bukan nol; observasi kategori-minggu, bukan transaksi individual. Agregasi menggunakan nominal tersimpan; tidak merekonstruksi 55%. Pagination UI tabel 30 baris.

12 pilihan: line, grouped bar, horizontal bar, donut, stacked bar, histogram, box plot, area, treemap, heatmap, Sankey, small multiples. Line memutus garis pada missing; stacked bar menolak periode berlubang; histogram/box menggunakan observasi kategori-minggu; Sankey Pusat kategori -> distrik -> Huria, Huria kelompok standar -> kategori -> nominal terpilih. Fokus kategori memicu request baru dan filter ekspor; drill-down periode menyaring tabel detail (bukan mengubah filter ekspor). Tooltip native SVG/table dan komponen chart existing. Batas render defensif 20 kategori, 120 periode, 65 node Sankey; tabel/ekspor tetap tersedia. Temuan deskriptif hanya dari observasi aktual. Ini implementasi UI, belum pengujian visual/browser akademik.

## Pengujian aktual dan limit

Node 22.16.0/npm 10.9.2: 28/28 tes Node (14 final + 14 legacy route/finance) lulus. TypeScript parser/import graph dari main.jsx dan vite.config.js: 35 file JS/JSX/config, 3 aset, 0 parse/import/named export/legacy graph errors. Go isolated fixture TestUIFixtureExport lulus dengan handler S1B-FINAL dan fake repository. Render harness ringan tanpa React DOM: 15 halaman x 2 kondisi (empty dan populated), 24 mode grafik dua role, 2 root layout; 56 pemeriksaan tanpa exception, 16122 kunjungan elemen. Fixture account shape manual sesuai DTO; fixture lainnya dari handler; mode stack pada data berlubang dapat menampilkan pesan validasi, bukan chart. Harness tidak menguji browser/efek hook/event lifecycle, CSS, aksesibilitas, perilaku layout atau interaksi nyata. Fixture/harness tidak masuk patch.

Dependency install offline gagal karena paket zod-validation-error-4.0.2.tgz belum tercache; online timeout. Karena itu npm ci sukses, Vitest React, Vite build, browser dan acceptance live Windows belum terverifikasi. Tidak menambah dependency atau mengubah lockfile untuk mengakali masalah. `scripts/Test-HKBP-FinalSystem.ps1` menyatukan backend acceptance, npm ci, tes Node dan Vitest, build. Jalankan pada gate akhir, lalu cek browser login/logout, navigasi 8/7 menu, refresh, mobile, missing vs zero, preview/commit, approve/reopen, target, ekspor dan onboarding pada fixture/DB test terpisah; jangan membuat transaksi palsu di DB development untuk smoke. Backup sebelum mutasi akun aktual.

## Cara menjalankan setelah siap (opsional, bukan gate antara paket)

Terminal backend: `Set-Location "D:\Semester 5\WEEK 6\Proyek\HKBP\app\backend"`; `go run ./cmd/serve-final`. Biarkan berjalan. Terminal frontend: `Set-Location "D:\Semester 5\WEEK 6\Proyek\HKBP\app\frontend"`; `npm ci --no-audit --no-fund` jika dependency belum siap; `npm run dev`. Akses http://127.0.0.1:5173. Jangan gunakan legacy runtime 8081. Login akun final existing. Database kosong berarti dashboard belum ada histori; tidak menampilkan angka fiktif.

## Next

S4 data/ETL/warehouse/EDA: audit input real, rekonsiliasi alokasi, saldo awal demo, staging konflik/missing, provenance simulasi terpisah, refresh DW dan validasi. S5/S6 ML akademik masih gap (rumus pertumbuhan bukan 3 algoritma terlatih), integrasi, acceptance dan deployment. S7 pembagian kontribusi yang benar-benar dilakukan dan direview, bukan rekayasa commit. Deadline akademik 13 Desember 2026 23:59 WIB; target PM selesai malam ini tidak berarti semua gate lulus.
