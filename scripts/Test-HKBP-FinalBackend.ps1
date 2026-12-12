# Run once at the final acceptance gate, after applying all planned backend patches.
# Only the explicitly named isolated Go integration namespaces may receive fixture writes.
[CmdletBinding()]
param([ValidateRange(1024,65535)][int]$Port=8083, [switch]$FrontendPreview)
$ErrorActionPreference='Stop'
if ($Port -eq 8081) { throw 'Port legacy tidak diizinkan.' }
$root=(Resolve-Path (Join-Path $PSScriptRoot '..')).Path
$backend=Join-Path $root 'app\backend'
$frontend=Join-Path $root 'app\frontend'
if ($FrontendPreview) {

    if (Get-NetTCPConnection -LocalPort 4173 -State Listen -ErrorAction SilentlyContinue) { throw 'Hentikan Vite preview pada port 4173.' }
    if (-not (Test-Path -LiteralPath (Join-Path $frontend 'dist\index.html') -PathType Leaf)) { throw 'Build Vite belum tersedia.' }
}
$config=Get-Content -Raw (Join-Path $backend '.env.keuangan.final') | ConvertFrom-StringData
$master=Join-Path $root 'data\local\hierarchy.json'
if (-not (Test-Path -LiteralPath $master -PathType Leaf)) { throw 'Master lokal belum tersedia.' }
if ($env:HKBP_KEUANGAN_TEST_MONGO_URI) { throw 'Hapus env legacy HKBP_KEUANGAN_TEST_MONGO_URI dari sesi tes terlebih dahulu.' }
if (Get-NetTCPConnection -LocalPort $Port -State Listen -ErrorAction SilentlyContinue) { throw 'Hentikan backend yang menggunakan port final sebelum acceptance test.' }
$dir=Join-Path ([IO.Path]::GetTempPath()) ('hkbp-final-acceptance-'+[Guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $dir | Out-Null
$prevUri=$env:HKBP_FINAL_TEST_MONGO_URI; $prevMaster=$env:HKBP_FINAL_TEST_MASTER
$server=$null; $preview=$null
Push-Location -LiteralPath $backend
try {
    $env:HKBP_FINAL_TEST_MONGO_URI='mongodb://127.0.0.1:27017'
    $env:HKBP_FINAL_TEST_MASTER=$master
    go test -count=1 -v -timeout=8m ./...
    if ($LASTEXITCODE -ne 0) { throw 'Full Go acceptance gagal; jangan lanjut ke deployment.' }
    $exe=Join-Path $dir 'hkbp-final.exe'
    go build -o $exe ./cmd/serve-final
    if ($LASTEXITCODE -ne 0) { throw 'Build final gagal.' }
    $dataExe=Join-Path $dir 'hkbp-data-final.exe'
    go build -o $dataExe ./cmd/data-final
    if ($LASTEXITCODE -ne 0) { throw 'Build offline data S4 gagal.' }
    $server=Start-Process -FilePath $exe -ArgumentList @('-port',[string]$Port) -WorkingDirectory $backend -RedirectStandardOutput (Join-Path $dir 'server.stdout.txt') -RedirectStandardError (Join-Path $dir 'server.stderr.txt') -PassThru
    $ready=$false
    for ($i=0;$i -lt 60;$i++) {
        $server.Refresh(); if ($server.HasExited) { throw 'Runtime final berhenti; periksa log server.' }
        try { $h=Invoke-RestMethod "http://127.0.0.1:$Port/api/health" -TimeoutSec 2; if ($h.status -eq 'ok' -and $h.stage -eq 'S1B-FINAL' -and $h.database -eq $config.HKBP_FINAL_DB) { $ready=$true; break } } catch {}
        Start-Sleep -Seconds 1
    }
    if (-not $ready) { throw 'Runtime final belum READY.' }
    if ($FrontendPreview) {
        $node=(Get-Command node.exe -CommandType Application -ErrorAction Stop).Source
        $preview=Start-Process -FilePath $node -ArgumentList @('node_modules/vite/bin/vite.js','preview','--host','127.0.0.1','--port','4173','--strictPort') -WorkingDirectory $frontend -RedirectStandardOutput (Join-Path $dir 'vite.stdout.txt') -RedirectStandardError (Join-Path $dir 'vite.stderr.txt') -PassThru
        $proxyReady=$false
        for ($i=0;$i -lt 30;$i++) {
            $preview.Refresh(); if ($preview.HasExited) { throw 'Vite preview berhenti; periksa log.' }
            try {
                $h=Invoke-RestMethod 'http://127.0.0.1:4173/api/health' -TimeoutSec 2
                $index=Invoke-WebRequest -UseBasicParsing -Uri 'http://127.0.0.1:4173/' -TimeoutSec 2
                if ($h.status -eq 'ok' -and $h.stage -eq 'S1B-FINAL' -and $h.database -eq $config.HKBP_FINAL_DB -and $index.StatusCode -eq 200 -and $index.Content -match 'id="root"' -and $index.Content -match '/assets/') { $proxyReady=$true; break }
            } catch {}
            Start-Sleep -Seconds 1
        }
        if (-not $proxyReady) { throw 'Build frontend atau proxy /api belum READY.' }
        Write-Host 'FINAL PROXY SMOKE OK: Vite built index and same-origin final API.'
    }
    & (Join-Path $PSScriptRoot 'Test-HKBP-PusatFinal.ps1') -Port $Port
    Write-Host 'FINAL BACKEND ACCEPTANCE OK: full Go test, isolated MongoDB integration, builds final, three-account smoke.'
} finally {
    if ($null -ne $preview) { $preview.Refresh(); if (-not $preview.HasExited) { Stop-Process -Id $preview.Id -ErrorAction SilentlyContinue; $null=$preview.WaitForExit(5000) } }
    if ($null -ne $server) { $server.Refresh(); if (-not $server.HasExited) { Stop-Process -Id $server.Id -ErrorAction SilentlyContinue; $null=$server.WaitForExit(5000) } }
    if ($null -eq $prevUri) { Remove-Item Env:HKBP_FINAL_TEST_MONGO_URI -ErrorAction SilentlyContinue } else { $env:HKBP_FINAL_TEST_MONGO_URI=$prevUri }
    if ($null -eq $prevMaster) { Remove-Item Env:HKBP_FINAL_TEST_MASTER -ErrorAction SilentlyContinue } else { $env:HKBP_FINAL_TEST_MASTER=$prevMaster }
    foreach ($name in @('hkbp-final.exe','hkbp-legacy.exe','hkbp-data-final.exe')) { Remove-Item -LiteralPath (Join-Path $dir $name) -Force -ErrorAction SilentlyContinue }
    Pop-Location
    Write-Host "Log startup server: $dir (jangan commit log lokal)."
}
