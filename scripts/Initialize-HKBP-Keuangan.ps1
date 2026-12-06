# Run from project root. No database is dropped or overwritten.
$ErrorActionPreference = 'Stop'
$root = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path
$backend = Join-Path $root 'app\backend'
$master = Join-Path $root 'data\local\hierarchy.json'
$config = Join-Path $backend '.env.keuangan'
$template = Join-Path $backend '.env.keuangan.example'
if (-not (Test-Path -LiteralPath $master -PathType Leaf)) { throw "Master tidak ditemukan: $master" }
if (-not (Test-Path -LiteralPath $config -PathType Leaf)) { Copy-Item -LiteralPath $template -Destination $config; Write-Host 'Konfigurasi baru dibuat.' }
if (-not (Select-String -LiteralPath $config -Pattern '^HKBP_KEUANGAN_DB=hkbp_keuangan_huria_dev\s*$' -Quiet)) { throw 'Buka app/backend/.env.keuangan; ganti HKBP_KEUANGAN_DB menjadi hkbp_keuangan_huria_dev.' }
& go version
if ($LASTEXITCODE -ne 0) { throw 'Go tidak tersedia.' }
function Set-SeedPassword([string]$key,[string]$label) {
  while ($true) {
    $secret = Read-Host "$label (10-72 karakter ASCII, input disembunyikan)" -AsSecureString
    $ptr = [Runtime.InteropServices.Marshal]::SecureStringToBSTR($secret)
    try {
      $value = [Runtime.InteropServices.Marshal]::PtrToStringBSTR($ptr)
      if ($value.Length -ge 10 -and $value.Length -le 72 -and $value -cmatch '^[!-~]+$') {
        [Environment]::SetEnvironmentVariable($key,$value,'Process'); return
      }
      Write-Warning 'Password belum memenuhi syarat. Ketik ulang (10-72 karakter ASCII tanpa spasi).'
    } finally { [Runtime.InteropServices.Marshal]::ZeroFreeBSTR($ptr); $secret.Dispose(); $value = $null }
  }
}
try {
  Set-SeedPassword 'HKBP_KEUANGAN_BALIGE_PASSWORD' 'Kata sandi Balige'
  Set-SeedPassword 'HKBP_KEUANGAN_SIMAREMARE_PASSWORD' 'Kata sandi Simaremare Jae'
  Set-SeedPassword 'HKBP_KEUANGAN_PUSAT_PASSWORD' 'Kata sandi Pusat'
  Push-Location $backend
  try {
    & go run ./cmd -seed -hierarchy $master
    if ($LASTEXITCODE -ne 0) { throw "Seed gagal (exit $LASTEXITCODE). Jangan reset database lama." }
  } finally { Pop-Location }
} finally {
  foreach ($key in @('HKBP_KEUANGAN_BALIGE_PASSWORD','HKBP_KEUANGAN_SIMAREMARE_PASSWORD','HKBP_KEUANGAN_PUSAT_PASSWORD')) { [Environment]::SetEnvironmentVariable($key,$null,'Process') }
}
Write-Host 'Seed selesai. Database hkbp_keuangan_huria_dev siap diperiksa.'
