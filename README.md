# HKBP PG-003 · Keuangan dan analitik

Aplikasi ini memiliki dua ruang kerja. Huria mencatat keuangannya sendiri. Pusat HKBP memeriksa kelengkapan laporan, menerima bagian Pusat per bulan, dan menetapkan target tahunan. Distrik dan ressort adalah jenjang organisasi.

## Kelompok 11 · migrasi R2

Michael mengoordinasikan integrasi, Krisna menangani aplikasi, Novi menangani rekayasa data, Octavia menangani analitik dan Elisabeth menangani pemodelan. Ini pembagian tugas. Bukti pengerjaan ada pada issue, perubahan, review dan PR aktual. Source awal dibuat dengan bantuan Astra dan direvisi dengan Codex. Baca [matriks kepatuhan](docs/KEPATUHAN_R2.md), [hasil QA R2](docs/qa/R2.md), [asal data simulasi](docs/SUMBER_R2.md) dan [catatan laporan](reports/REKONSILIASI_R2.md).

Gunakan repositori privat. Arsip privat tidak ada di Git. Setup mempertahankan konfigurasi lokal yang telah ada. Pastikan HKBP_FINAL_DB memakai basis data kosong yang terisolasi sebelum initialize. Fitur laporan mingguan memilih bulan dari Minggu terakhir yang telah selesai, sedangkan dashboard memilih bulan dari laporan tersimpan terakhir.

## Menjalankan di Windows

1. Setelah 15 PR digabung di cabang integrasi, salin arsip privat R2 ke `data/PG003_DATA_PRIVAT.zip` secara lokal. Buka PowerShell di folder yang berisi README ini. Siapkan Go sesuai `app/backend/go.mod` (diuji dengan 1.25.6), Node.js 24 dan npm, Python 3.12 64-bit, serta MongoDB Community yang sedang berjalan di komputer lokal. Python, Go dan npm harus ada di PATH.
2. Pasang dependency dan buka paket data privat untuk penggunaan lokal.

   ```powershell
   Set-ExecutionPolicy -Scope Process Bypass
   .\scripts\Setup-PG003.ps1
   ```

3. Buat database untuk **skenario akademik**. Pilih sendiri tiga kata sandi saat diminta. Saldo awal Rp300.000 per Huria adalah parameter skenario. Jalankan perintah berikut sebelum membuka layanan.

   ```powershell
   .\scripts\Initialize-HKBP-Final.ps1 -BaligeOpening 300000 -SimaremareOpening 300000
   .\scripts\Data-PG003.ps1 -ImportScenario -Train
   .\.venv\Scripts\python.exe scripts/reconcile_pg003.py
   .\scripts\Test-PG003.ps1
   .\scripts\Start-PG003.ps1
   ```

4. Buka **http://127.0.0.1:5174** setelah Vite siap. Akun yang disediakan adalah `pusat@hkbp.test`, `balige@hkbp.test`, dan `simaremarejae@hkbp.test`. Gunakan kata sandi yang dimasukkan pada langkah 3. Untuk berhenti, tekan Ctrl+C pada masing-masing terminal layanan.

| Pengaturan | Lokasi | Nilai awal |
|---|---|---|
| Nama database dan URI MongoDB | `app/backend/.env.keuangan.final` | `hkbp_pg003_r2_dev`, MongoDB lokal port 27017 |
| Port API | `HKBP_BACKEND_PORT` di file yang sama | 8083 |
| Port antarmuka | `app/frontend/.env.local` | 5174 |
| Python inferensi | `HKBP_PYTHON` atau virtual environment proyek | `.venv/Scripts/python.exe` pada Windows |

Nama database yang dapat dipilih berawalan `hkbp_pg003_`. Backend mendengarkan pada loopback. Perintah setup mempertahankan konfigurasi lokal yang sudah ada. Initializer memeriksa database yang sudah siap. Impor memeriksa nilai CSV dan revisi awal masing-masing Huria. Pengisian persetujuan/target demonstrasi hanya berlaku pada data impor yang terverifikasi dan menghentikan proses jika sudah ada perubahan oleh pengguna. Jalankan skenario pada kalender setelah November 2026. Untuk instalasi kosong, lewati `-ImportScenario`. Pada instalasi kosong, lakukan refresh warehouse sebelum memakai analitik dari data lokal.

## Mencoba alur utama

- **Huria Balige.** Buka Kelola Keuangan → Pemasukan. Pilih November 2026 untuk melihat lima laporan, nominal, status dan tenggat. Pada Data Tabel dan Studio gunakan bulan, jenis dan dasar nominal yang sama untuk mencocokkan total.
- **Pusat HKBP.** Buka Kelola Pelaporan → Distrik XI Toba Hasundutan → Resort HKBP Balige → Huria HKBP Balige → November 2026. Bulan ini sengaja tersedia untuk validasi. Setelah diterima, periksa notifikasi dan kunci pemasukan pada akun Huria. Pembukaan kembali memerlukan alasan.
- **Target dan model.** Pada Target Tahunan pilih Huria dan siklus. Rekomendasi target memakai B²/A jika dua siklus lengkap. Tombol **Hitung prediksi** di Dashboard Pusat menjalankan model regresi dari warehouse. Tanggal cakupan data dan bulan prediksi ditampilkan bersama hasilnya.

## Menyegarkan analitik dan menjalankan QA

Hentikan backend dan frontend sebelum pemeliharaan atau pengujian gabungan. Warehouse adalah snapshot. Untuk memuat perubahan terbaru dari MongoDB dan melatih ulang model, jalankan perintah pertama. Perintah kedua menjalankan tes Go termasuk MongoDB uji terpisah, ETL, tes frontend dan build, serta meminta kata sandi akun lokal untuk smoke test.

```powershell
.\scripts\Data-PG003.ps1 -Refresh -Train
.\scripts\Test-PG003.ps1
```

Kedua notebook dapat dibuka dengan Jupyter dan kernel Python environment proyek. Gunakan `.\.venv\Scripts\python.exe -m pip install jupyterlab ipykernel` lalu `.\.venv\Scripts\python.exe -m jupyterlab`. Notebook model menulis artefak hasil pelatihan ke `models/`.

## Data dan dokumentasi aktif

- `data/PG003_DATA_PRIVAT.zip` berisi master asli, workbook sumber, data Balige final, dan snapshot warehouse skenario. Simpan ZIP proyek serta hasil ekstraksi privat di lingkungan tim. Gunakan `.gitignore` saat menyiapkan repo yang akan dibagikan.
- [Arsitektur, data dan deployment lokal](docs/IMPLEMENTASI_PG003.md) · [ERD](warehouse/ERD_KEUANGAN_FINAL.md) · [Evaluasi model](models/MODEL_CARD.md).
- [Matriks keputusan dan penerimaan](docs/ACCEPTANCE_PG003.md) · [Bukti pengujian](docs/continuity/AUDIT_EVIDENCE.md) · [Checklist](perbaikan.md). Direktori bukti menyertakan gambar perbandingan dan hasil aktual.
- Dokumen checkpoint lama disimpan untuk riwayat. Untuk menjalankan paket ini, ikuti perintah pada halaman ini. Publikasi, penerbitan akun produksi, artikel dan laporan akhir dosen merupakan pekerjaan terpisah.

Untuk mengulang uji tulis dari pelaporan sampai persetujuan ulang tanpa menyentuh database operasional, jalankan perintah berikut. Skrip membuat instance MongoDB sementara pada port bebas, menjalankan API final, dan menghapus direktori uji ketika selesai. Opsi `--mongod` menerima path lengkap jika direktori MongoDB belum ada di PATH.

```powershell
.\.venv\Scripts\python.exe scripts/test_pg003_flow.py --mongod (Get-Command mongod.exe).Source
```
