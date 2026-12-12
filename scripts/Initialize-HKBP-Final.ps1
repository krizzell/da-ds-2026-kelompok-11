# PG-003: explicit isolated initialization. Never changes legacy config or DB.
[CmdletBinding(DefaultParameterSetName='Initialize')]
param(
    [Parameter(ParameterSetName='Validate')][switch]$ValidateOnly,
    [Parameter(ParameterSetName='Check')][switch]$CheckOnly,
    [long]$BaligeOpening = -1,
    [long]$SimaremareOpening = -1,
    [string]$MasterPath = ''
)
$ErrorActionPreference = 'Stop'
$root = (Resolve-Path -LiteralPath (Join-Path $PSScriptRoot '..')).Path
$backend = Join-Path $root 'app\backend'
if ([string]::IsNullOrWhiteSpace($MasterPath)) { $MasterPath = Join-Path $root 'data\local\hierarchy.json' }
if (-not (Test-Path -LiteralPath $MasterPath -PathType Leaf)) { throw 'Master tidak ditemukan. Ambil data/local/hierarchy.json dari ZIP baseline asli, bukan contoh sintetis.' }
$master = (Resolve-Path -LiteralPath $MasterPath).Path
$config = Join-Path $backend '.env.keuangan.final'
$template = Join-Path $backend '.env.keuangan.final.example'
$keys = @('HKBP_FINAL_BALIGE_PASSWORD','HKBP_FINAL_SIMAREMARE_PASSWORD','HKBP_FINAL_PUSAT_PASSWORD')
function Read-Opening([long]$number,[string]$label) {
    while ($number -lt 0 -or $number -gt 1000000000000) {
        $raw = Read-Host "$label sebelum 1 Januari 2023 (rupiah; 0 hanya untuk kondisi awal demo kosong)"
        $parsed = [long]0
        if ([long]::TryParse($raw,[ref]$parsed) -and $parsed -ge 0 -and $parsed -le 1000000000000) { return $parsed }
        Write-Warning 'Masukkan integer rupiah 0-1000000000000.'
    }
    return $number
}
function Set-FinalPassword([string]$key,[string]$label) {
    while ($true) {
        $secret = Read-Host "$label (10-72 karakter ASCII tanpa spasi; input tersembunyi)" -AsSecureString
        $ptr = [Runtime.InteropServices.Marshal]::SecureStringToBSTR($secret)
        try {
            $value = [Runtime.InteropServices.Marshal]::PtrToStringBSTR($ptr)
            if ($value.Length -ge 10 -and $value.Length -le 72 -and $value -cmatch '^[!-~]+$') {
                [Environment]::SetEnvironmentVariable($key,$value,'Process')
                return
            }
            Write-Warning 'Kata sandi tidak memenuhi aturan. Ketik ulang.'
        } finally {
            [Runtime.InteropServices.Marshal]::ZeroFreeBSTR($ptr)
            $secret.Dispose()
            $value = $null
        }
    }
}
Push-Location -LiteralPath $backend
try {
    & go version
    if ($LASTEXITCODE -ne 0) { throw 'Go tidak tersedia.' }
    if ($CheckOnly) {
        if (-not (Test-Path -LiteralPath $config -PathType Leaf)) { throw 'Konfigurasi final belum ada. Check tidak membuat konfigurasi atau database.' }
        & go run ./cmd/initialize-final -mode check -hierarchy $master -config $config
        if ($LASTEXITCODE -ne 0) { throw 'CHECK gagal; jangan jalankan ulang seed atau menghapus database.' }
        return
    }
    $BaligeOpening = Read-Opening $BaligeOpening 'Saldo awal Balige'
    $SimaremareOpening = Read-Opening $SimaremareOpening 'Saldo awal Simaremare Jae'
    & go run ./cmd/initialize-final -mode validate -hierarchy $master -balige-opening $BaligeOpening -simaremare-opening $SimaremareOpening
    if ($LASTEXITCODE -ne 0) { throw 'Validasi master/saldo gagal. Belum ada perubahan MongoDB.' }
    if ($ValidateOnly) { return }
    if (-not (Test-Path -LiteralPath $config -PathType Leaf)) {
        Copy-Item -LiteralPath $template -Destination $config
        Write-Host 'Konfigurasi final lokal dibuat; konfigurasi legacy tetap utuh.'
    }
    Write-Host 'Target sesuai HKBP_FINAL_DB dalam namespace hkbp_pg003_. Saldo awal bersifat immutable pada storage saat ini.'
    Write-Host 'Tidak ada histori laporan yang dibuat. Input kata sandi baru atau kata sandi demo lokal yang sudah disepakati.'
    Set-FinalPassword $keys[0] 'Balige'
    Set-FinalPassword $keys[1] 'Simaremare Jae'
    Set-FinalPassword $keys[2] 'Pusat'
    & go run ./cmd/initialize-final -mode initialize -hierarchy $master -config $config -balige-opening $BaligeOpening -simaremare-opening $SimaremareOpening
    if ($LASTEXITCODE -ne 0) { throw 'Initializer gagal. Jangan drop database atau memaksa reset; catat pesan dan periksa metadata.' }
} finally {
    foreach ($key in $keys) { [Environment]::SetEnvironmentVariable($key,$null,'Process') }
    Pop-Location
}
