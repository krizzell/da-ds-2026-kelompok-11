[CmdletBinding()]
param()
$ErrorActionPreference='Stop'
$root=(Resolve-Path (Join-Path $PSScriptRoot '..')).Path
$backend=Join-Path $root 'app/backend'
$frontend=Join-Path $root 'app/frontend'
$cfg=Get-Content -Raw -LiteralPath (Join-Path $backend '.env.keuangan.final') | ConvertFrom-StringData
$front=Get-Content -Raw -LiteralPath (Join-Path $frontend '.env.local') | ConvertFrom-StringData
$port=if($cfg.HKBP_BACKEND_PORT){[int]$cfg.HKBP_BACKEND_PORT}else{8083}
$ui=if($front.HKBP_FRONTEND_PORT){[int]$front.HKBP_FRONTEND_PORT}else{5174}
$env:HKBP_PYTHON=Join-Path $root '.venv/Scripts/python.exe'
foreach($n in @($port,$ui)){if(Get-NetTCPConnection -LocalPort $n -State Listen -ErrorAction SilentlyContinue){throw "Port $n sedang dipakai."}}
Start-Process -FilePath 'go' -ArgumentList @('run','./cmd/serve-final') -WorkingDirectory $backend
$ready=$false
for($i=0;$i -lt 120;$i++){
    try {$h=Invoke-RestMethod "http://127.0.0.1:$port/api/health" -TimeoutSec 2; if($h.database -ceq $cfg.HKBP_FINAL_DB -and $h.status -eq 'ok'){$ready=$true;break}} catch {}
    Start-Sleep -Seconds 1
}
if(-not $ready){throw 'API belum siap. Lihat terminal backend dan periksa status MongoDB.'}
Start-Process -FilePath 'npm.cmd' -ArgumentList @('run','dev') -WorkingDirectory $frontend
Write-Host "Buka http://127.0.0.1:$ui setelah Vite siap. Tekan Ctrl+C di masing-masing terminal untuk berhenti."
