[CmdletBinding()]
param([switch]$ImportScenario,[switch]$Refresh,[switch]$Train)
$ErrorActionPreference='Stop'
$root=(Resolve-Path (Join-Path $PSScriptRoot '..')).Path
$python=Join-Path $root '.venv/Scripts/python.exe'
function Check-Exit([string]$label){if ($LASTEXITCODE) {throw "$label gagal."}}
Push-Location $root
try {
    $model=Join-Path $root 'data/local/model'
    if ($ImportScenario) {
        & $python scripts/model_workbook.py --dir $model
        Check-Exit 'Workbook Balige'
        & $python scripts/demo_workbooks.py
        Check-Exit 'Workbook simulasi'
    }
    $run=Join-Path $root ('data/local/run-'+[Guid]::NewGuid().ToString('N'))
    New-Item -ItemType Directory -Path $run | Out-Null
    Push-Location app/backend
    try {
        if ($ImportScenario) {
            go run ./cmd/data-final -mode preview-model
            Check-Exit 'Preview'
            go run ./cmd/data-final -mode apply-model -confirm PG003-MODEL-SCENARIO
            Check-Exit 'Import'
            go run ./cmd/data-final -mode demonstrate -confirm PG003-DEMO
            Check-Exit 'Skenario akademik'
        }
        if ($Refresh -or $ImportScenario) {
            go run ./cmd/data-final -mode snapshot -out (Join-Path $run 'snapshot.json')
            Check-Exit 'Snapshot'
        }
    } finally {Pop-Location}
    if ($Refresh -or $ImportScenario) {
        & $python etl/prepare_final_sources.py --weekly data/local/sources/balige_ringkas.xlsx --detail data/local/sources/balige_detail.xlsx --national data/local/sources/pelean_nasional.xlsx --out (Join-Path $run 'staging.json')
        Check-Exit 'Audit sumber'
        & $python etl/run_etl.py --snapshot (Join-Path $run 'snapshot.json') --staging (Join-Path $run 'staging.json') --replace
        Check-Exit 'ETL'
        if ($ImportScenario){ & $python scripts/reconcile_pg003.py; Check-Exit 'Rekonsiliasi skenario' }
    }
    if ($Train) { & $python app/analytics/forecast.py --train; Check-Exit 'Pelatihan model' }
} finally { Pop-Location }
