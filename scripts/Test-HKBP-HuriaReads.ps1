# S1B-2B-1: local read-model smoke test using the three initial accounts.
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
    Check ($health.status -eq 'ok' -and $health.database -eq 'hkbp_pg003_final_dev' -and (($health.stage -eq 'S1B-2B-1' -and $health.scope -eq 'identity-directory-huria-commands-reads') -or ($health.stage -eq 'S1B-2B-2' -and $health.scope -eq 'identity-directory-huria-commands-reads-history-export') -or ($health.stage -eq 'S1B-3A' -and $health.scope -eq 'identity-directory-huria-commands-reads-history-export-pusat-reporting') -or ($health.stage -eq 'S1B-FINAL' -and $health.scope -eq 'identity-directory-huria-pusat-reporting-analytics-target-org'))) 'Server final dengan Huria reads (bukan legacy)'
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
    $prefix = '/keuangan/huria'
    Check ((Status 'GET' "$prefix/dashboard?month=2023-01" '') -eq 401) 'Dashboard tanpa token ditolak'
    Check ((Status 'GET' "$prefix/dashboard?month=2023-01" $tokens[2]) -eq 403) 'Pusat tidak dapat membaca dashboard privat'
    Check ((Status 'POST' "$prefix/dataset" $tokens[2] '{}') -eq 403) 'Pusat tidak dapat membaca dataset privat'
    Check ((Status 'GET' "$prefix/dashboard?month=2023-01&huriaId=H-520" $tokens[0]) -eq 400) 'Pemilihan owner dari query ditolak'
    for ($i = 0; $i -lt 2; $i++) {
        $token = $tokens[$i]
        $before = Request 'GET' "$prefix/finance" $token
        $month = ([string]$before.finance.start).Substring(0,7)
        $from = "$month-01"
        $end = [datetime]::ParseExact($from,'yyyy-MM-dd',[Globalization.CultureInfo]::InvariantCulture).AddMonths(1).AddDays(-1).ToString('yyyy-MM-dd',[Globalization.CultureInfo]::InvariantCulture)
        $to = if ($end -gt [string]$before.today) { [string]$before.today } else { $end }
        $d = Request 'GET' "$prefix/dashboard?month=$month" $token
        Check ($d.id -eq $accounts[$i].ID -and $d.version -eq $before.finance.version -and @($d.dashboard.kpi).Count -eq 5) "Dashboard sesuai owner $($accounts[$i].ID), 5 KPI"
        $beforeCash = [long]$before.balance.cash
        Check ([long]$d.dashboard.balance.cash -eq $beforeCash) 'Saldo dashboard sama dengan state'
        foreach ($case in @(
            @{Kind='PEMASUKAN'; Basis='gross'; Field='gross'},
            @{Kind='PEMASUKAN'; Basis='local'; Field='local'},
            @{Kind='PEMASUKAN'; Basis='central'; Field='central'},
            @{Kind='PENGELUARAN'; Basis='gross'; Field='expense'}
        )) {
            $query = @{ from=$from; to=$to; mode='month'; kind=$case.Kind; basis=$case.Basis }
            $body = $query | ConvertTo-Json -Compress
            $r = Request 'POST' "$prefix/dataset" $token $body
            Check ($r.id -eq $accounts[$i].ID -and $r.version -eq $before.finance.version) "Dataset owner dan versi ($($case.Basis)/$($case.Kind))"
            $expected = $d.dashboard.month.($case.Field)
            $actual = $r.dataset.total.value
            if ($null -eq $expected) { Check ($null -eq $actual) 'Data belum dilaporkan tetap null' }
            else { Check ($null -ne $actual -and [long]$actual -eq [long]$expected) 'Total dataset sama dengan ringkasan dashboard' }
            $observed = @($r.dataset.observations | Where-Object { $null -ne $_ })
            [long]$sum = 0
            foreach ($row in $observed) { $sum += [long]$row.value }
            Check ($observed.Count -eq $r.dataset.total.observedCells) 'Grain observasi kategori-minggu sesuai'
            if ($observed.Count -eq 0) { Check ($null -eq $actual) 'Tidak membuat observasi nol fiktif' }
            else { Check ($null -ne $actual -and $sum -eq [long]$actual) 'Observasi dan total tanpa double counting' }
            foreach ($key in @('approvals','targets','audit','reportRefs','passwordHash','reviewToken')) {
                Check ($key -notin $r.dataset.PSObject.Properties.Name) "Dataset tidak memuat field internal $key"
            }
            $query['categoryIds'] = @()
            $none = Request 'POST' "$prefix/dataset" $token ($query | ConvertTo-Json -Compress)
            Check ($null -eq $none.dataset.total.value -and @($none.dataset.selectedIds | Where-Object { $null -ne $_ }).Count -eq 0) 'Clear selection tidak berarti pilih semua'
        }
        $after = Request 'GET' "$prefix/finance" $token
        Check (($before.finance | ConvertTo-Json -Compress -Depth 20) -ceq ($after.finance | ConvertTo-Json -Compress -Depth 20)) 'Snapshot finance tidak berubah setelah analitik'
        Check (($before.balance | ConvertTo-Json -Compress) -ceq ($after.balance | ConvertTo-Json -Compress)) 'Saldo tetap identik setelah analitik'
    }
    foreach ($token in $tokens) {
        $null = Request 'POST' '/auth/logout' $token
        Check ((Status 'GET' '/auth/me' $token) -eq 401) 'Logout dan token dicabut'
    }
    Write-Host 'SMOKE HURIA READS OK: dashboard, dataset, ownership, rekonsiliasi, null dan read-only.'
} finally {
    foreach ($token in $tokens) { try { $null = Request 'POST' '/auth/logout' $token } catch { } }
    $tokens = @(); $token = $null; $login = $null; $before = $null; $after = $null
}
