[CmdletBinding()]
param()
$ErrorActionPreference='Stop'
$root=(Resolve-Path (Join-Path $PSScriptRoot '..')).Path
$previous=$env:Path
try {
    $env:Path=(Join-Path $root '.venv/Scripts')+';'+$env:Path
    & (Join-Path $PSScriptRoot 'Test-HKBP-FinalSystem.ps1')
} finally { $env:Path=$previous }
