# HKBP — Fase 1: pemisahan ruang kerja Pusat HKBP dan Huria

## Tujuan dan batas
Menggunakan HKBP (2).zip sebagai baseline, bukan HKBP.zip lama. Tahap ini memisahkan halaman, layout dan navigasi; tidak mengubah arsitektur React/Go/FastAPI/MongoDB/SQLite atau merombak database. Tidak menghapus Prediksi Pelean, tidak mengimpor Excel resmi, tidak mengubah aturan setoran 55%/H+3 dan tidak melatih ulang model. Semua itu menjadi tahap lanjutan setelah arahan dosen disepakati.

## Perbandingan
| Bagian | Sebelum | Sesudah |
|---|---|---|
| App | Satu MainApp untuk semua role | App sebagai pemilih workspace, dua layout mandiri |
| Nama role | SuperAdmin / Admin | Pusat HKBP / Huria; kode PUSAT_HKBP / HURIA |
| Halaman | Halaman analitik bersama | 9 file mandiri per workspace, tanpa impor lintas halaman |
| Menu | Satu Sidebar dengan filter role | Sidebar dan Navbar masing-masing |
| URL | /, /tabel, /wilayah, dst | /pusat/... dan /huria/... |
| URL role lain | Guard sebagian | Dialihkan ke dashboard workspace sendiri |
| Auth | Role lama dan cache | Normalisasi role lama dan baru, verifikasi sesi saat mount, akun tidak dikenal ditolak |
| Backend | Pemeriksaan role lama | Role canonical, kompatibilitas token lama, guard router dan service konsisten |
| DB users | Nilai lama | Akun baru memakai role canonical; akun lama tetap didukung; migrasi nilai role opsional |
| API/data | Endpoint lama | Tetap sama, agar perubahan halaman tidak merusak layanan |
| Halaman legacy | DistrikPage / PerbandinganPage tidak dirender | Dikeluarkan dari source aktif; backup tetap di luar proyek |

## Peta source
- `app/frontend/src/pages/pusat/`: DashboardPage, DataTabelPage, StudioVisualisasiPage, StorytellingPage, ModelPrediksiPage, MonitoringSetoranPage, WilayahLevelPage, HuriaDetailPage, KelolaWilayahPage.
- `app/frontend/src/pages/huria/`: delapan halaman umum yang disalin menjadi implementasi terpisah + ManajemenDataPage.
- `app/frontend/src/layouts/PusatHKBPLayout.jsx`, `HuriaLayout.jsx`: pengelola state, routing, fetch, page render dan navigasi yang mandiri.
- `app/frontend/src/components/pusat/` dan `components/huria/`: Sidebar.jsx dan Navbar.jsx.
- `app/frontend/src/pages/LoginPage.jsx`: login bersama, label Pusat HKBP dan Huria.
- `app/frontend/src/auth/roles.js`, `auth/roleRoutes.js`, `context/AuthContext.jsx`, `App.jsx`: pemetaan role, URL, dan auth.
- `app/frontend/src/components/charts/`, `components/ui/`, `components/wilayah/`, `hooks/`, `api/`, `lib/`, `utils/`: komponen/fungsi teknis yang masih dibagi. Jika perlu perubahan khusus role pada komponen bersama, pecah komponen atau tambahkan props yang sesuai; jangan mengubah perilaku role lain tanpa sengaja.
- Backend: `internal/domain/role.go` (canonical role); `internal/middleware/auth.go` (JWT dan RBAC); `internal/handler/auth_handler.go` (profil/token), `internal/router/router.go` (izin), `internal/service/wilayah_service.go` (login/otorisasi), `internal/repository/wilayah_mongo.go` (akun awal), `internal/handler/analytics_handler.go` (cek Pusat).
- `scripts/migrasi_role_hkbp.js`: migrasi role MongoDB opsional, default dry-run.

## Cara update — paket perubahan saja
Gunakan ZIP HKBP_FASE1_PATCH_ONLY.zip untuk baseline HKBP (2).zip sebelum pemisahan atau versi FASE1 yang kami distribusikan sebelumnya (struktur pages/pusat dan pages/huria). Jangan gunakan di CTX-004 dari AI lain (struktur roles/pusat dan roles/huria). Jangan campur paket.
- FILE_UPDATE berisi hanya file ADD/UPDATE lengkap; tidak ada source yang tidak berubah.
- CHANGE_MANIFEST.csv adalah daftar path relatif root proyek dan checksum. DELETE hanya file lama yang ditentukan, termasuk dua file legacy bila sudah terpasang pada versi FASE1 terdahulu.
- Update-HKBP.ps1: dry-run default, -Apply setelah pemeriksaan berhasil. Jika ada konflik baseline, berhenti dan bandingkan dahulu. Backup setiap file yang akan diubah/disingkirkan.
- Setelah update, hapus folder pages/legacy hanya bila kosong. Jangan hapus pages, components, api, hooks, lib, utils, database atau model.
- Panduan lengkap dan daftar semua path terdapat pada BACA_DULU.md, DAFTAR_FILE.md.
- Paket ini bukan instalasi baru yang dapat dijalankan sendiri. Ia harus diterapkan di atas source HKBP yang sesuai.

## Jalankan aplikasi (Windows PowerShell, dari root project)
1. Backup dan buat branch, hentikan proses frontend/backend/analytics sebelum replace.
2. Gunakan Node dan Go sesuai versi package/go.mod (Go minimal 1.25.6; Node 22.12+ atau sesuai engine Vite). Konfigurasi MongoDB, JWT secret, internal analytics key dan warehouse seperti sebelumnya; jangan reset seeder.
3. Tes frontend:
   ```powershell
   Push-Location app/frontend
   npm ci
   npm run test:roles
   npm test
   npm run build
   Pop-Location
   ```
4. Tes backend:
   ```powershell
   Push-Location app/backend
   go version
   go test ./...
   Pop-Location
   ```
5. Jalankan tiga terminal dari root project (satu per perintah):
   ```powershell
   .\scripts\start_analytics.ps1
   .\scripts\start_backend.ps1
   .\scripts\start_frontend.ps1
   ```
6. Buka http://localhost:5173; logout dahulu jika sesi lama tersimpan. Login Pusat HKBP dengan akun pusat yang sudah ada, kemudian login Huria dengan akun lokal yang sudah ada. Cek `/pusat`, `/huria`, menu khusus, navigasi browser, refresh, deep link, ekspor, dan CRUD yang sudah ada. Cek bahwa mengetik URL workspace lain tidak membuka workspace tersebut.
7. Uji `/api/auth/me` dengan token sah masing-masing dan coba endpoint master dengan role Huria: seharusnya 403 sesuai guard. Jangan lakukan uji destruktif pada database produksi.

## Migrasi role opsional
Tidak perlu untuk menjalankan versi baru karena role lama dinormalisasi. Jika ingin nilai di collection users benar-benar berubah, buat backup, buka mongosh yang terhubung ke database yang benar (lihat MONGO_DB pada .env), lalu dari root proyek:
```javascript
load("scripts/migrasi_role_hkbp.js")
```
Periksa database target dan jumlah akun. Jika benar dan sudah backup:
```javascript
globalThis.HKBP_APPLY_ROLE_MIGRATION = true
load("scripts/migrasi_role_hkbp.js")
```
Role tidak dikenal tidak otomatis dikonversi. Login ulang. Tidak ada perubahan password, email, ID Huria, data keuangan atau schema warehouse. Nama profil akun lama (bukan role) tidak otomatis diubah.

## Keterbatasan dan tindak lanjut
- Pemisahan UI bukan jaminan isolasi data. Endpoint legacy GET /api/wilayah masih mengirim seluruh tree; pembatasan detail Huria lain, fallback nama, dan endpoint ML lama belum diperbaiki. Kebijakan Pusat untuk CRUD operasional dan pengaturan jadwal belum ditetapkan ulang. Jangan anggap tahap ini sebagai security hardening penuh atau deploy ke produksi tanpa audit.
- Tampilan sebagian besar sengaja sama, karena fase berikutnya akan menetapkan fitur dan desain tiap role.
- Tidak mengubah model ML, ETL, schema atau rubrik akademik pada tahap ini.
- Verifikasi hasil aktual dan batas pengujian: docs/HASIL_UJI_PEMISAHAN_ROLE.md. Tidak ada klaim bebas error pada semua kondisi.
