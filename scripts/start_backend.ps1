$ErrorActionPreference = 'Stop'
$root = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path
Set-Location (Join-Path $root 'app\backend')
go run ./cmd/serve-final
if ($LASTEXITCODE -ne 0) { throw 'Backend final gagal.' }
