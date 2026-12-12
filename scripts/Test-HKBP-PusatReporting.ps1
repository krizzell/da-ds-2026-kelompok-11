# S1B-3A: read-only Pusat reporting smoke using three actual accounts.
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
function NoPrivate($Value) {
    $raw = $Value | ConvertTo-Json -Depth 30 -Compress
    foreach ($field in @('gross','local','opening','cash','balance','expense','plans','closed','facility','facilityPeriods','reportDigest','reportRefs','approvalRefs','targets','basis','passwordHash','audit','refs','head','finance')) {
        Check ($raw -notmatch ('"' + $field + '"\s*:')) "Respons Pusat tidak memuat $field"
    }
}
try {
    $health = Request 'GET' '/health'
    Check ($health.status -eq 'ok' -and $health.database -eq 'hkbp_pg003_final_dev' -and (($health.stage -eq 'S1B-3A' -and $health.scope -eq 'identity-directory-huria-commands-reads-history-export-pusat-reporting') -or ($health.stage -eq 'S1B-FINAL' -and $health.scope -eq 'identity-directory-huria-pusat-reporting-analytics-target-org'))) 'Server final S1B-3A'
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
    $p = '/keuangan/pusat/reporting'; $local = '/keuangan/huria'; $center = $tokens[2]
    $month = '2023-01'
    Check ((Status 'GET' "${p}?month=$month" '') -eq 401) 'Pelaporan tanpa token ditolak'
    Check ((Status 'GET' "${p}?month=$month" $tokens[0]) -eq 403) 'Huria tidak dapat membaca daftar Pusat'
    Check ((Status 'GET' "$p/review?huriaId=H-1657&month=$month" $tokens[1]) -eq 403) 'Huria tidak dapat melakukan review Pusat'
    Check ((Status 'GET' "$p/months?huriaId=H-1657&year=2023" $tokens[0]) -eq 403) 'Huria tidak dapat membaca histori bulan Pusat'
    foreach ($action in @('approve','reopen')) {
        Check ((Status 'POST' "$p/$action" $tokens[0] '{}') -eq 403) "Huria tidak dapat $action"
        Check ((Status 'POST' "$p/$action" $center '{}') -eq 400) "Pusat menolak input $action tidak lengkap"
    }
    Check ((Status 'GET' "$local/finance" $center) -eq 403) 'Pusat tetap tidak dapat membaca keuangan privat'
    Check ((Status 'GET' '/keuangan/pusat' $center) -eq 404) 'Tidak ada fallback API Pusat legacy'
    $directory = Request 'GET' '/keuangan/hierarchy?scope=managed' $center
    $all = @($directory.huria | Where-Object { $null -ne $_ })
    $page = Request 'GET' "${p}?month=$month&limit=50" $center
    Check ($page.totalManaged -eq $all.Count -and @($page.rows).Count -eq [Math]::Min(50,$all.Count)) 'Daftar pelaporan sesuai master terkelola'
    NoPrivate $page
    $full = Request 'GET' '/keuangan/hierarchy?scope=full' $center
    $managedIDs = @($all | ForEach-Object { $_.id })
    $unmanaged = @($full.huria | Where-Object { $_.id -notin $managedIDs } | Select-Object -First 1)
    if ($unmanaged.Count -gt 0) { Check ((Status 'GET' "$p/review?huriaId=$($unmanaged[0].id)&month=$month" $center) -eq 404) 'Huria belum terkelola ditolak' }
    for ($i=0; $i -lt 2; $i++) {
        $id = $accounts[$i].ID; $token = $tokens[$i]
        $before = Request 'GET' "$local/finance" $token
        $month = ([string]$before.finance.start).Substring(0,7)
        $detail = Request 'GET' "$p/review?huriaId=$id&month=$month" $center
        NoPrivate $detail
        Check ($detail.huria.huriaId -eq $id -and $detail.review.huriaId -eq $id -and $detail.review.version -eq $before.finance.version) "Review sesuai Huria dan versi $id"
        $reports = @($before.finance.reports | Where-Object { $null -ne $_ -and $_.kind -eq 'PEMASUKAN' -and ([string]$_.week).StartsWith($month+'-') })
        Check ($detail.review.reported -eq $reports.Count) 'Jumlah laporan mingguan cocok'
        [long]$total = 0
        foreach ($week in @($detail.review.weeks)) {
            $stored = @($reports | Where-Object { $_.week -eq $week.week })
            if ($stored.Count -eq 0) { Check ($null -eq $week.central -and @($week.rows | Where-Object { $null -ne $_ }).Count -eq 0) 'Minggu belum dilaporkan tetap null'; continue }
            $rows = @($stored[0].rows | Where-Object { $null -ne $_ -and -not $_.facility })
            Check (@($week.rows | Where-Object { $null -ne $_ }).Count -eq $rows.Count) 'Hanya kategori bagian Pusat'
            [long]$subtotal = 0
            foreach ($row in $rows) {
                $found = @($week.rows | Where-Object { $_.categoryId -eq $row.categoryId })
                Check ($found.Count -eq 1 -and [long]$found[0].amount -eq [long]$row.central) 'Rincian central sesuai alokasi tersimpan'
                $subtotal += [long]$row.central
            }
            Check ($null -ne $week.central -and [long]$week.central -eq $subtotal) 'Total minggu central cocok'
            $total += $subtotal
        }
        if ($reports.Count -eq 0) { Check ($null -eq $detail.review.reportedCentral -and -not $detail.review.canApprove) 'Belum ada laporan tidak dapat divalidasi' }
        else { Check ($null -ne $detail.review.reportedCentral -and [long]$detail.review.reportedCentral -eq $total) 'Total bagian Pusat cocok tanpa alokasi ulang' }
        if ($detail.review.status -eq 'ACCEPTED') { Check ($null -ne $detail.review.acceptedCentral -and [long]$detail.review.acceptedCentral -eq $total -and $detail.canReopen) 'Penerimaan aktif sesuai laporan' }
        else { Check ($null -eq $detail.review.acceptedCentral) 'Laporan belum diterima tidak diakui sebagai penerimaan' }
        $year = $month.Substring(0,4)
        $history = Request 'GET' "$p/months?huriaId=$id&year=$year" $center
        $entry = @($history.months | Where-Object { $_.month -eq $month })
        Check ($history.version -eq $before.finance.version -and $entry.Count -eq 1 -and $entry[0].status -eq $detail.review.status) 'Histori bulan sesuai review'
        $ownerStatus = Request 'GET' "$local/acceptance?month=$month" $token
        Check ($ownerStatus.version -eq $detail.review.version -and $ownerStatus.acceptance.status -eq $detail.review.status) 'Status penerimaan Huria sinkron'
        $after = Request 'GET' "$local/finance" $token
        Check (($before.finance | ConvertTo-Json -Compress -Depth 20) -ceq ($after.finance | ConvertTo-Json -Compress -Depth 20)) 'Snapshot finance tidak berubah'
        Check (($before.balance | ConvertTo-Json -Compress) -ceq ($after.balance | ConvertTo-Json -Compress)) 'Saldo tetap identik'
    }
    foreach ($token in $tokens) {
        $null = Request 'POST' '/auth/logout' $token
        Check ((Status 'GET' '/auth/me' $token) -eq 401) 'Logout dan token dicabut'
    }
    Write-Host 'SMOKE PUSAT REPORTING OK: managed scope, review central-only, histori bulan, status Huria dan read-only.'
} finally {
    foreach ($token in $tokens) { try { $null = Request 'POST' '/auth/logout' $token } catch { } }
    $tokens = @(); $token = $null; $center = $null; $login = $null; $before = $null; $after = $null
}
