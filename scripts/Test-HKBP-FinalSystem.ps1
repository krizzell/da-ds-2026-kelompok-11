# Consolidated automated acceptance. Run at the final gate, not after each patch.
# Requires local MongoDB, Go and the locked Node/npm toolchain. Browser acceptance remains manual.
[CmdletBinding()]
param()
$ErrorActionPreference = 'Stop'
$root = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path
$frontend = Join-Path $root 'app\frontend'
$config=Get-Content -Raw (Join-Path $root 'app/backend/.env.keuangan.final') | ConvertFrom-StringData
$apiPort=if ($config.HKBP_BACKEND_PORT){[int]$config.HKBP_BACKEND_PORT}else{8083}
foreach ($port in @($apiPort,4173)) {
    if (Get-NetTCPConnection -LocalPort $port -State Listen -ErrorAction SilentlyContinue) { throw "Hentikan server pada port $port sebelum acceptance." }
}
& python (Join-Path $root 'scripts\demo_workbooks.py')
if ($LASTEXITCODE -ne 0) { throw 'Pemeriksaan CSV/XLSX gagal. Pastikan dependency etl/requirements-s4.txt tersedia.' }
$model = Join-Path $root 'data\local\model'
if (-not (Test-Path -LiteralPath (Join-Path $model 'model_plan.json'))) { throw 'Ekstrak paket data model privat ke data/local/model terlebih dahulu.' }
& python (Join-Path $root 'scripts\model_workbook.py') --dir $model
if ($LASTEXITCODE -ne 0) { throw 'Pemeriksaan CSV/XLSX model gagal.' }
Push-Location -LiteralPath $root
try {
    & python -m unittest discover -s app/analytics -p test_forecast_r2.py -v
    if ($LASTEXITCODE -ne 0) { throw 'Pemeriksaan fitur model gagal.' }
    & python -m unittest discover -s etl -p test_final_warehouse.py -v
    if ($LASTEXITCODE -ne 0) { throw 'Regresi ETL/DW S4 gagal.' }
} finally { Pop-Location }
Push-Location -LiteralPath $frontend
try {
    npm.cmd ci --no-audit --no-fund
    if ($LASTEXITCODE -ne 0) { throw 'Dependency frontend belum siap. Jangan ubah lockfile atau gunakan --force.' }
    npm.cmd run test:final
    if ($LASTEXITCODE -ne 0) { throw 'Tes kontrak final gagal.' }
    npm.cmd run test:roles
    if ($LASTEXITCODE -ne 0) { throw 'Regresi role gagal.' }
    npm.cmd run test:keuangan
    if ($LASTEXITCODE -ne 0) { throw 'Regresi keuangan gagal.' }
    npm.cmd test
    if ($LASTEXITCODE -ne 0) { throw 'Vitest gagal.' }
    npm.cmd run build
    if ($LASTEXITCODE -ne 0) { throw 'Build Vite gagal.' }
} finally { Pop-Location }
$prevModel=$env:HKBP_MODEL_TEST_DIR
try {
    $env:HKBP_MODEL_TEST_DIR=$model
    & (Join-Path $PSScriptRoot 'Test-HKBP-FinalBackend.ps1') -Port $apiPort -FrontendPreview
} finally {
    if ($null -eq $prevModel) { Remove-Item Env:HKBP_MODEL_TEST_DIR -ErrorAction SilentlyContinue } else { $env:HKBP_MODEL_TEST_DIR=$prevModel }
}
Write-Host 'FINAL AUTOMATED SYSTEM ACCEPTANCE OK: demo file parity, backend, integration, smoke, ETL/DW, frontend tests, Vite build and proxy smoke.'
Write-Host 'Belum berarti browser acceptance, rekonsiliasi data, keamanan deployment atau submission akademik lulus. Jalankan checklist akhir.'
