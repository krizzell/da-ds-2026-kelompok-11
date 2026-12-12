[CmdletBinding()]
param()
$ErrorActionPreference='Stop'
$root=(Resolve-Path (Join-Path $PSScriptRoot '..')).Path
Push-Location $root
try {
    foreach ($tool in @('go','python','npm.cmd')) { Get-Command $tool -ErrorAction Stop | Out-Null }
    python -c "import sys; assert (3,11)<=sys.version_info[:2]<=(3,13), 'Gunakan Python 3.11, 3.12, atau 3.13'"
    if ($LASTEXITCODE) { throw 'Versi Python belum sesuai.' }
    python scripts/unpack_inputs.py
    if ($LASTEXITCODE) { throw 'Data privat belum siap.' }
    if (-not (Test-Path .venv/Scripts/python.exe)) {
        python -m venv .venv
        if ($LASTEXITCODE) { throw 'Gagal membuat virtual environment.' }
    }
    & ./.venv/Scripts/python.exe -m pip install -r app/analytics/requirements.txt
    if ($LASTEXITCODE) { throw 'Instalasi paket Python gagal.' }
    foreach ($pair in @(@('app/backend/.env.keuangan.final.example','app/backend/.env.keuangan.final'),@('app/frontend/.env.example','app/frontend/.env.local'))) {
        if (-not (Test-Path -LiteralPath $pair[1])) { Copy-Item -LiteralPath $pair[0] -Destination $pair[1] }
    }
    Push-Location app/backend
    try { go mod download; if ($LASTEXITCODE) {throw 'Unduhan modul Go gagal.'} } finally { Pop-Location }
    Push-Location app/frontend
    try { npm.cmd ci; if ($LASTEXITCODE) {throw 'Instalasi frontend gagal.'} } finally { Pop-Location }
    Write-Host 'Setup selesai. Lanjutkan inisialisasi MongoDB sesuai README.'
} finally {Pop-Location}
