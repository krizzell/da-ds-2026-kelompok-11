# S1B-2A: local smoke test of Huria API using the three initial accounts.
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
function Status([string]$Method,[string]$Path,[string]$Token,[string]$Body = '') {
    try { $null = Request $Method $Path $Token $Body; return 200 }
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
    Check ($health.status -eq 'ok' -and $health.database -eq 'hkbp_pg003_final_dev' -and (($health.stage -eq 'S1B-2A' -and $health.scope -eq 'identity-directory-huria-commands') -or ($health.stage -eq 'S1B-2B-1' -and $health.scope -eq 'identity-directory-huria-commands-reads') -or ($health.stage -eq 'S1B-2B-2' -and $health.scope -eq 'identity-directory-huria-commands-reads-history-export') -or ($health.stage -eq 'S1B-3A' -and $health.scope -eq 'identity-directory-huria-commands-reads-history-export-pusat-reporting') -or ($health.stage -eq 'S1B-FINAL' -and $health.scope -eq 'identity-directory-huria-pusat-reporting-analytics-target-org'))) 'Server final dengan Huria commands (bukan legacy)'
    $accounts = @(
        @{ Email = 'balige@hkbp.test'; Role = 'HURIA'; ID = 'H-1657' },
        @{ Email = 'simaremarejae@hkbp.test'; Role = 'HURIA'; ID = 'H-520' },
        @{ Email = 'pusat@hkbp.test'; Role = 'PUSAT_HKBP'; ID = '' }
    )
    foreach ($a in $accounts) {
        $login = Login $a.Email
        if ($login.token) { $tokens += [string]$login.token }
        Check ($login.token.Length -eq 64 -and $login.user.role -eq $a.Role -and ([string]$login.user.idHuria) -eq $a.ID) "Login $($a.Email) dan scope"
    }
    $path = '/keuangan/huria/finance'
    $command = '/keuangan/huria/commands/'
    Check ((Status 'GET' $path '') -eq 401) 'Finance tanpa token ditolak'
    Check ((Status 'GET' $path $tokens[2]) -eq 403) 'Pusat tidak dapat membaca finance privat Huria'
    Check ((Status 'POST' ($command + 'report') $tokens[2] '{}') -eq 403) 'Pusat tidak dapat mengubah laporan Huria'
    Check ((Status 'GET' ($path + '?huriaId=H-520') $tokens[0]) -eq 400) 'Pemilihan owner dari query ditolak'
    Check ((Status 'GET' '/keuangan/finance' $tokens[0]) -eq 404) 'Tidak ada fallback finance legacy'
    for ($i = 0; $i -lt 2; $i++) {
        $token = $tokens[$i]
        $before = Request 'GET' $path $token
        Check ($before.finance.id -eq $accounts[$i].ID -and $before.finance.version -ge 1 -and $before.ruleset -eq 'PG-003') "Finance sesuai owner $($accounts[$i].ID)"
        $private = @('approvals','targets','audit','reportRefs','basis','passwordHash','reviewToken')
        foreach ($key in $private) { Check ($key -notin $before.finance.PSObject.Properties.Name) "Tidak ada field internal $key"
        }
        $month = ([string]$before.today).Substring(0,7)
        $status = Request 'GET' "/keuangan/huria/acceptance?month=$month" $token
        Check ($status.version -eq $before.finance.version -and $status.acceptance.month -eq $month -and ($status.acceptance.status -in @('NOT_APPLICABLE','NOT_REPORTED','PENDING','READY','ACCEPTED','REOPENED'))) 'Status penerimaan tersedia'
        foreach ($key in @('reviewToken','acceptedBy','weeks','total','reportRefs','basis')) {
            Check ($key -notin $status.acceptance.PSObject.Properties.Name) "Status tidak memuat $key"
        }
        # Preview only, never save. The initial empty checkpoint has a free
        # first Sunday. Later checkpoints may have a report/closed month there.
        $week = [string]$before.finance.start
        $monthOfWeek = $week.Substring(0,7)
        $exists = @($before.finance.reports | Where-Object { $_.week -eq $week -and $_.kind -eq 'PEMASUKAN' }).Count -gt 0
        if ($week -lt [string]$before.today -and -not $exists -and $monthOfWeek -notin @($before.finance.closed)) {
            $payload = @{ version = $before.finance.version; week = $week; kind = 'PEMASUKAN'; mode = 'create'; rows = @() } | ConvertTo-Json -Compress -Depth 8
            $pv = Request 'POST' ($command + 'preview-report') $token $payload
            Check ($pv.preview -eq $true -and $pv.changed -eq $true -and $pv.finance.version -eq $before.finance.version -and $pv.finance.id -eq $before.finance.id) 'Preview laporan nol tanpa commit'
        } else {
            Write-Host 'SKIP: preview minggu pertama tidak tersedia pada checkpoint ini.'
        }
        $after = Request 'GET' $path $token
        Check (($before.finance | ConvertTo-Json -Compress -Depth 20) -ceq ($after.finance | ConvertTo-Json -Compress -Depth 20)) 'Snapshot finance tetap identik setelah preview'
        Check (($before.balance | ConvertTo-Json -Compress) -ceq ($after.balance | ConvertTo-Json -Compress)) 'Saldo tetap identik setelah preview'
    }
    foreach ($token in $tokens) {
        $null = Request 'POST' '/auth/logout' $token
        Check ((Status 'GET' '/auth/me' $token) -eq 401) 'Logout dan token dicabut'
    }
    Write-Host 'SMOKE HURIA OK: ownership, RBAC, state, status penerimaan, preview tanpa penulisan laporan.'
} finally {
    foreach ($token in $tokens) { try { $null = Request 'POST' '/auth/logout' $token } catch { } }
    $tokens = @(); $token = $null; $login = $null; $before = $null; $after = $null; $pv = $null
}
