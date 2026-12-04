# Hasil pengujian fase pemisahan role

Basis: HKBP (2).zip (unggahan terbaru). Tidak ada data live yang ditulis.

| Pemeriksaan | Hasil aktual |
|---|---|
| Parse Babel JS/JSX dan resolusi import relatif seluruh frontend | Lulus: 90 file, 0 masalah |
| Unit test Node `npm run test:roles` | Lulus: 4 test, 0 gagal |
| Unit test Go normalisasi role (`GO111MODULE=off go test role.go role_test.go`) | Lulus |
| Format/sintaks file Go terdampak (`gofmt -w`) | Lulus |
| Smoke test React Chromium | Lulus: 20 pemeriksaan (16 navigasi menu, 2 cek ruang kerja/menu, 2 cek page errors) |
| Build Vite dan Vitest penuh | Belum dijalankan: archive berisi binding native Windows; lingkungan audit Linux, dependency tidak dipasang ulang |
| Go `go test ./...` | Terblokir: go.mod mensyaratkan Go 1.25.6; environment audit Go 1.23.2 |
| Middleware test baru / MongoDB live / FastAPI live | Belum dapat dijalankan penuh |
| Script PowerShell update | Disertakan, belum dieksekusi pada Windows pengguna |

Smoke test memakai kode React yang ditranspilasi dengan TypeScript, library React/Lucide dari archive, Chromium, fixture kecil dari `app/backend/wilayah.json`, dan API serta history/storage tiruan. Tidak menggunakan Vite production build, CSS production, autentikasi HTTP nyata, database asli, atau prediksi model nyata. Seluruh 8 menu setiap ruang kerja diuji navigasinya; URL role lain diuji dengan history mock; tidak ada `pageerror` pada skenario tersebut. Ini bukan pengujian seluruh transaksi CRUD, fitur visual, atau keamanan end-to-end.

Dua masalah awal layout (referensi `isAuthenticated` tersisa dan rute belum diprefix) ditemukan saat smoke test, diperbaiki, dan pengujian diulang. Hasil di atas merupakan hasil versi akhir yang diuji.

Detail smoke test:
- PUSAT_HKBP — workspace redirect and own menu: PASS
- PUSAT_HKBP — Data tabel: PASS
- PUSAT_HKBP — Visualisasi: PASS
- PUSAT_HKBP — Storytelling: PASS
- PUSAT_HKBP — Prediksi Pelean (ML): PASS
- PUSAT_HKBP — Monitoring Setoran: PASS
- PUSAT_HKBP — Wilayah & Huria: PASS
- PUSAT_HKBP — Kelola Wilayah: PASS
- PUSAT_HKBP — Dashboard: PASS
- PUSAT_HKBP — page errors: PASS
- HURIA — workspace redirect and own menu: PASS
- HURIA — Data tabel: PASS
- HURIA — Visualisasi: PASS
- HURIA — Storytelling: PASS
- HURIA — Prediksi Pelean (ML): PASS
- HURIA — Monitoring Setoran: PASS
- HURIA — Wilayah & Huria: PASS
- HURIA — Kelola Data Huria: PASS
- HURIA — Dashboard: PASS
- HURIA — page errors: PASS

## Pemeriksaan ulang paket patch-only
- Source aplikasi yang dipaketkan sama dengan versi FASE1 sebelumnya; dua file pages/legacy yang tidak dirender dikeluarkan.
- Pemeriksaan resolusi import relatif pada seluruh source frontend yang tersisa: tidak ada import relatif yang tidak ditemukan.
- Node role/routing test dijalankan ulang: 4/4 lulus.
- Go unit test normalisasi role dijalankan ulang: lulus.
- Hash payload dan daftar perubahan diperiksa ulang terhadap manifest paket FASE1.
- Arsip HKBP (2).zip yang tersedia saat pemeriksaan ulang tidak dapat dibaca sebagai ZIP utuh; daftar baseline menggunakan manifest FASE1 sebelumnya, bukan diff independen baru terhadap arsip asal.
- Smoke test di atas adalah hasil versi FASE1 sebelumnya; tidak diulang pada repackaging ini.
- PowerShell Windows, build Vite penuh, full Go test, MongoDB live, dan CRUD live masih belum diuji pada tahap ini.
