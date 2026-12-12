# API final PG-003 — S1B-1

Tanggal 11 Desember 2026. Paket ini hanya menyediakan runtime identitas dan direktori lokal. Jangan menggunakan frontend aktif dengan port baru sebelum seluruh API keuangan kompatibel. Database awal telah dibuat PM dan CheckOnly READY; data transaksi historis belum diimpor.

## Kontrak

- `cmd/serve-final` membaca `.env.keuangan.final` dengan `godotenv.Read`, hanya menerima `HKBP_FINAL_DB=hkbp_keuangan_final_dev`. Bind loopback 127.0.0.1, port default 8082 (8081 dilarang agar tidak tertukar dengan legacy). Tidak melakukan seed, migrasi, Create/Commit finance, atau penghapusan DB. Tidak menulis `.env.keuangan` ataupun mengubah command lama. Ctrl+C untuk menghentikan server. Konfigurasi dan URI privat tidak dikirim melalui respons/log startup.
- Runtime readiness berbeda dari `Initialize-HKBP-Final.ps1 -CheckOnly` yang memeriksa skeleton kosong. Sebelum listen, metadata PG-003/contract/schema/state READY/readyAt/master fingerprint awal dan start diverifikasi; parent dan managed membership seluruh master, akun Pusat aktif tunggal, satu akun per Huria terkelola, head tepat untuk setiap Huria terkelola serta aggregate FinalStore diperiksa. Tidak ada batas count awal di runtime. Managed distrik/ressort kosong diizinkan. Metadata awal tidak diganti oleh runtime; perubahan kontrak/fingerprint di masa depan memerlukan migrasi eksplisit. Health per request memeriksa marker, bukan scan seluruh aggregate setiap saat. Readiness startup tidak membuktikan aplikasi lengkap atau publik siap.
- Login strict JSON email/password, email trim+lowercase, password sesuai kebijakan initializer 10-72 ASCII nonspasi; bcrypt dan dummy verification saat akun tidak ditemukan, error generik. Token acak 256 bit hex, sesi tersimpan SHA256 token + email + expiry 12 jam. Lookup sesi valid dan account/scope di setiap request, token mentah hanya diberikan sekali pada respons login. Logout menghapus sesi itu saja. Role hanya HURIA atau PUSAT_HKBP; disabled=true atau managed chain tidak valid menolak akses. Nama profil Huria diambil dari master terkini. Tidak menerima role atau huriaId dari input login. Tidak ada akun distrik/ressort. Kebijakan rotasi sesi bila perubahan role/password, rate limiting, TLS/reverse proxy, konfigurasi deployment, dan pengujian abuse produksi merupakan pekerjaan lanjutan sebelum publik. Server saat ini sengaja hanya loopback.
- DTO allow-list profil dan direktori: tanpa passwordHash, raw session record, informasi saldo, laporan, bagian lokal/pusat, expense, anggaran/target. Full directory dapat dibaca kedua role; managed hanya Pusat. Master dibaca dari Mongo setiap request; perubahan managed hierarchy valid muncul tanpa hardcode, tetapi endpoint onboarding belum ada. Dua flag duplicate sumber dipertahankan, note sumber tidak disajikan. DTO tidak mengirim SourceNo/SourceRow. CORS hanya dua origin Vite lokal port 5173; no-store, nosniff, timeout, body login max 16 KiB. Semua endpoint lain 404, tidak fallback ke legacy. No new route finance until next patch.

| Method/path | Access | Result |
|---|---|---|
| GET /api/health | tanpa login lokal | status ok, database, schema, version, stage S1B-1, scope identity-directory; 503 marker invalid |
| POST /api/auth/login | tanpa token | {user,token}; 400 malformed, 401 invalid login, 503 storage error |
| GET /api/auth/me | kedua role dengan bearer | {user}; 401 invalid/expired, 503 unavailable |
| POST /api/auth/logout | kedua role dengan bearer | {ok:true}, hanya sesi sendiri |
| GET /api/keuangan/hierarchy?scope=full | kedua role | source,scope,districts,resorts,huria; default full |
| GET /api/keuangan/hierarchy?scope=managed | Pusat | master subset managed; Huria 403 |
| Semua route keuangan legacy | tidak tersedia | 404 |

Contoh login menggunakan password lokal yang sudah dipilih PM; jangan kirim password/token di chat. Tidak ada akun atau credential pengguna yang disertakan. Fixture test-only bukan credential deployment.

## Windows acceptance gate

1. Terapkan patch di root project dengan installer checksum. Hentikan proses server yang hendak diganti. Jangan jalankan ulang initializer atau mengganti opening 300000/300000. Jangan mengganti `.env.keuangan` maupun frontend API base URL.
2. `Set-Location "D:\Semester 5\WEEK 6\Proyek\HKBP\app\backend"`; `go test -count=1 ./...`; `go build -o "$env:TEMP\hkbp-s1b-1.exe" ./cmd/serve-final`; `go build -o "$env:TEMP\hkbp-legacy-s1b-1.exe" ./cmd`.
3. Opt-in live test: set `HKBP_FINAL_TEST_MONGO_URI=mongodb://127.0.0.1:27017` dan `HKBP_FINAL_TEST_MASTER=D:\Semester 5\WEEK 6\Proyek\HKBP\data\local\hierarchy.json`; `go test -count=1 -v -timeout=5m ./internal/handler/keuangan -run '^TestFinalAPIMongoIntegration$'`; hapus kedua env setelah test. Test membangun namespace acak hkbp_keuangan_final_test_<32hex> yang diperiksa kosong sebelum seed dan membersihkan hanya namespace itu. Tidak mengubah development/legacy DB. Test memeriksa seed+runtime, auth/scope/directory, hashed sessions, 404 legacy, dynamic district, expiry/logout, orphan head, metadata partial, no finance writes. SKIP bukan PASS.
4. Di backend jalankan `go run ./cmd/serve-final`, tunggu pesan FINAL API READY pada port 8082. Biarkan terminal server berjalan; buka terminal kedua, root project, `Set-ExecutionPolicy -Scope Process -ExecutionPolicy Bypass -Force` jika diperlukan. Jalankan `.\scripts\Test-HKBP-FinalAPI.ps1`. Script meminta 3 password via secure prompt, tidak mencetak password/token, memeriksa login/profil, full 34/858/3869, managed 2/2/2, 403, 404, 401, logout; menghapus sesi test pada akhirnya. Counts smoke test khusus kondisi awal, bukan runtime fixed counts. Expected SMOKE OK. Ini benar-benar menggunakan akun pada final dev; tidak mengubah laporan. Jika error, kirim pesan tanpa credential; jangan reset DB. Stop final server Ctrl+C setelah tes.
5. Belum cutover, masih jalankan aplikasi lama seperti biasa. CheckOnly initializer hanya valid pada skeleton kosong (session test dibuat/dicabut). Jangan gunakan sebagai runtime check setelah onboarding/import.

## Rollback

Stop serve-final. Installer --rollback ke lokasi backup dari --apply. Tidak ada auto reset/drop DB. Source legacy tetap kompatibel. Akun dan opening sudah ada sebelum patch, tidak diganti. Sesi smoke test direvoke; jika gagal cleanup, sesi kedaluwarsa 12 jam; jangan hapus seluruh collection sessions. Environment process-only execution policy berakhir ketika terminal ditutup.

## Keterbatasan

Container hanya Go 1.23.2; proyek 1.25.6. Unit test HTTP pure + regression domain/repo/seed dijalankan pada module isolasi exact files. Adapter Mongo/bcrypt/BSON, command serve-final, full Go build, PowerShell, live integration dan smoke akun aktual belum dijalankan oleh assistant; wajib gate PM sebelum S1B-2. Database final READY berasal dari log PM, bukan akses langsung oleh assistant. Tidak ada perubahan database/data/model/ETL/Git/user PC oleh assistant.
