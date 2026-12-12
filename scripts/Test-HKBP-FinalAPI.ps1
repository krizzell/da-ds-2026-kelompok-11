# S1B-1: local smoke test of the final API using the three initial accounts.
# No output of passwords or bearer tokens. Does not create reports or accounts.
[CmdletBinding()]
param([ValidateRange(1024,65535)][int]$Port = 8083)
$ErrorActionPreference = 'Stop'
if ($Port -eq 8081) { throw 'Port legacy tidak diizinkan.' }
$base = "http://127.0.0.1:$Port/api"
$tokens = @()
function Check([bool]$Condition,[string]$Label) {
    if (-not $Condition) { throw "CHECK GAGAL: $Label" }
    Write-Host "PASS: $Label"
}
function Request([string]$Method,[string]$Path,[string]$Token = '',[string]$Body = '') {
    $headers = @{}
    if ($Token) { $headers['Authorization'] = "Bearer $Token" }
    $params = @{ Uri = "$base$Path"; Method = $Method; Headers = $headers; TimeoutSec = 30; ErrorAction = 'Stop' }
    if ($Body) { $params['ContentType'] = 'application/json'; $params['Body'] = $Body }
    Invoke-RestMethod @params
}
function Status([string]$Method,[string]$Path,[string]$Token) {
    try { $null = Request $Method $Path $Token; return 200 }
    catch { if ($null -ne $_.Exception.Response) { return [int]$_.Exception.Response.StatusCode }; throw 'Server final tidak dapat diakses.' }
}
function Login([string]$Email) {
    $secure = Read-Host "Kata sandi $Email (input tersembunyi)" -AsSecureString
    $ptr = [Runtime.InteropServices.Marshal]::SecureStringToBSTR($secure)
    try {
        $password = [Runtime.InteropServices.Marshal]::PtrToStringBSTR($ptr)
        $body = @{ email = $Email; password = $password } | ConvertTo-Json -Compress
        try { $result = Request 'POST' '/auth/login' '' $body }
        catch { throw "Login gagal untuk $Email. Periksa kata sandi akun final dan server." }
        return $result
    } finally {
        [Runtime.InteropServices.Marshal]::ZeroFreeBSTR($ptr)
        $secure.Dispose()
        $password = $null
        $body = $null
    }
}
try {
    $health = Request 'GET' '/health'
    Check ($health.status -eq 'ok' -and $health.database -eq 'hkbp_pg003_final_dev' -and $health.stage -in @('S1B-1','S1B-2A','S1B-2B-1','S1B-2B-2','S1B-3A','S1B-FINAL')) 'Server final dengan identity-directory (bukan legacy)'
    $accounts = @(
        @{ Email = 'balige@hkbp.test'; Role = 'HURIA'; ID = 'H-1657' },
        @{ Email = 'simaremarejae@hkbp.test'; Role = 'HURIA'; ID = 'H-520' },
        @{ Email = 'pusat@hkbp.test'; Role = 'PUSAT_HKBP'; ID = '' }
    )
    foreach ($a in $accounts) {
        $login = Login $a.Email
        if ($login.token) { $tokens += [string]$login.token }
        Check ($login.token.Length -eq 64 -and $login.user.email -eq $a.Email -and $login.user.role -eq $a.Role -and ([string]$login.user.idHuria) -eq $a.ID) "Login $($a.Email) dan role/scope"
        $me = Request 'GET' '/auth/me' $login.token
        Check ($me.user.email -eq $a.Email -and $me.user.role -eq $a.Role -and ([string]$me.user.idHuria) -eq $a.ID) "Profil $($a.Email)"
        Check ($null -eq $me.user.passwordHash) 'Hash password tidak ada pada respons'
    }
    Check ($tokens[0] -ne $tokens[1] -and $tokens[0] -ne $tokens[2] -and $tokens[1] -ne $tokens[2]) 'Sesi masing-masing akun terpisah'
    $full = Request 'GET' '/keuangan/hierarchy' $tokens[0]
    Check ($full.scope -eq 'full' -and $full.districts.Count -eq 34 -and $full.resorts.Count -eq 858 -and $full.huria.Count -eq 3869) 'Direktori lengkap 34/858/3869'
    $managed = Request 'GET' '/keuangan/hierarchy?scope=managed' $tokens[2]
    Check ($managed.scope -eq 'managed' -and $managed.districts.Count -eq 2 -and $managed.resorts.Count -eq 2 -and $managed.huria.Count -eq 2) 'Direktori terkelola 2/2/2'
    Check ((Status 'GET' '/keuangan/hierarchy?scope=managed' $tokens[0]) -eq 403) 'Huria tidak dapat membuka cakupan pengelolaan Pusat'
    Check ((Status 'GET' '/keuangan/pusat' $tokens[2]) -eq 404) 'Tidak ada fallback endpoint Pusat legacy'
    Check ((Status 'GET' '/auth/me' '') -eq 401) 'Akses tanpa token ditolak'
    foreach ($token in $tokens) {
        $null = Request 'POST' '/auth/logout' $token
        Check ((Status 'GET' '/auth/me' $token) -eq 401) 'Logout dan token dicabut'
    }
    Write-Host 'SMOKE OK: tiga akun final, profil, direktori, RBAC, logout. Tidak ada perubahan laporan.'
} finally {
    # Also revoke sessions if a check failed partway through. No other account
    # or session is touched. Expired/revoked sessions are harmless.
    foreach ($token in $tokens) { try { $null = Request 'POST' '/auth/logout' $token } catch { } }
    $tokens = @(); $token = $null; $login = $null; $me = $null
}
