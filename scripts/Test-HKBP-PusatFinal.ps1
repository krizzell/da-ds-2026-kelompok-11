# Final backend smoke. One prompt per actual initial account. Read-only finance
# and organization; fixture writes are covered by the separate Go integration.
[CmdletBinding()]
param([ValidateRange(1024,65535)][int]$Port = 8083)
$ErrorActionPreference = 'Stop'
if ($Port -eq 8081) { throw 'Port legacy tidak diizinkan.' }
$base = "http://127.0.0.1:$Port/api"
$config=Get-Content -Raw (Join-Path $PSScriptRoot '../app/backend/.env.keuangan.final') | ConvertFrom-StringData
$tokens = @()
function Check([bool]$Condition,[string]$Label) { if (-not $Condition) { throw "CHECK GAGAL: $Label" }; Write-Host "PASS: $Label" }
function Request([string]$Method,[string]$Path,[string]$Token = '',[string]$Body = '') {
    $headers = @{}; if ($Token) { $headers.Authorization = "Bearer $Token" }
    $p = @{ Uri = "$base$Path"; Method = $Method; Headers = $headers; TimeoutSec = 40; ErrorAction = 'Stop' }
    if ($Body) { $p.ContentType = 'application/json'; $p.Body = $Body }; Invoke-RestMethod @p
}
function Status([string]$Method,[string]$Path,[string]$Token,[string]$Body = '') {
    try { $null = Request $Method $Path $Token $Body; return 200 }
    catch { if ($null -ne $_.Exception.Response) { return [int]$_.Exception.Response.StatusCode }; throw 'Server final tidak dapat diakses.' }
}
function Login([string]$Email) {
    $secure = Read-Host "Kata sandi $Email (input tersembunyi)" -AsSecureString
    $ptr = [Runtime.InteropServices.Marshal]::SecureStringToBSTR($secure)
    try {
        $pw = [Runtime.InteropServices.Marshal]::PtrToStringBSTR($ptr)
        $body = @{ email = $Email; password = $pw } | ConvertTo-Json -Compress
        try { return (Request 'POST' '/auth/login' '' $body) } catch { throw "Login gagal: $Email" }
    } finally { [Runtime.InteropServices.Marshal]::ZeroFreeBSTR($ptr); $secure.Dispose(); $pw = $null; $body = $null }
}
function NoPrivate($value) {
    $raw = $value | ConvertTo-Json -Depth 80 -Compress
    foreach ($key in @('gross','local','opening','cash','balance','expense','plans','closed','facility','facilityPeriods','reportDigest','reportRefs','approvalRefs','passwordHash','audit','refs','head','finance','temporaryPassword')) {
        if ($raw -match ('"' + $key + '"\s*:')) { throw "Field privat Pusat: $key" }
    }
}
function Download([string]$path,[string]$token,[string]$body,[hashtable]$extra,[string]$file) {
    $headers = @{ Authorization = "Bearer $token" }; foreach ($k in $extra.Keys) { $headers[$k] = $extra[$k] }
    Invoke-WebRequest -UseBasicParsing -Uri "$base$path" -Method Post -Headers $headers -ContentType 'application/json' -Body $body -OutFile $file -TimeoutSec 40 -ErrorAction Stop
    Check ((Test-Path -LiteralPath $file) -and (Get-Item -LiteralPath $file).Length -gt 0) 'File ekspor tersedia'
}
function CheckWorkbook([string]$path) {
    $z = [IO.Compression.ZipFile]::OpenRead($path)
    try {
        $entry = $z.GetEntry('xl/workbook.xml'); Check ($null -ne $entry) 'Workbook XML tersedia'
        $reader = New-Object IO.StreamReader($entry.Open()); try { [xml]$book = $reader.ReadToEnd() } finally { $reader.Dispose() }
        $names = @($book.SelectNodes('//*[local-name()="sheet"]') | ForEach-Object { $_.GetAttribute('name') })
        Check ($names.Count -eq 4 -and 'Data Tabel' -in $names -and 'Observasi' -in $names) 'Empat worksheet valid'
    } finally { $z.Dispose() }
}
$dir = Join-Path ([IO.Path]::GetTempPath()) ('hkbp-final-smoke-' + [Guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $dir | Out-Null
Add-Type -AssemblyName System.IO.Compression.FileSystem
try {
    $health = Request 'GET' '/health'
    Check ($health.status -eq 'ok' -and $health.database -eq $config.HKBP_FINAL_DB -and $health.stage -eq 'S1B-FINAL') 'Runtime final'
    $accounts = @(@{ email='balige@hkbp.test'; role='HURIA'; id='H-1657' },@{ email='simaremarejae@hkbp.test'; role='HURIA'; id='H-520' },@{ email='pusat@hkbp.test'; role='PUSAT_HKBP'; id='' })
    foreach ($a in $accounts) { $login = Login $a.email; if ($login.token) { $tokens += [string]$login.token }; Check ($login.token.Length -eq 64 -and $login.user.role -eq $a.role -and ([string]$login.user.idHuria) -eq $a.id -and -not $login.user.mustChangePassword) "Login $($a.email)" }
    $p = $tokens[2]; $local = '/keuangan/huria'; $center = '/keuangan/pusat'
    $managed = Request 'GET' '/keuangan/hierarchy?scope=managed' $p
    $full = Request 'GET' '/keuangan/hierarchy?scope=full' $tokens[0]
    Check (@($full.huria).Count -ge @($managed.huria).Count) 'Direktori lengkap dan managed konsisten'
    Check ((Status 'GET' '/keuangan/hierarchy?scope=managed' $tokens[0]) -eq 403) 'Scope Pusat dilindungi'
    Check ((Status 'GET' "$local/finance" '') -eq 401) 'Tanpa token ditolak'
    Check ((Status 'GET' "$local/finance" $p) -eq 403) 'Finance privat terlindungi'
    $baseline = @(); $month='2023-01'; $from='2023-01-01'; $to='2023-01-31'
    for ($i=0; $i -lt 2; $i++) {
        $t = $tokens[$i]; $id = $accounts[$i].id; $f = Request 'GET' "$local/finance" $t; $baseline += ($f | ConvertTo-Json -Depth 80 -Compress)
        Check ($f.finance.id -eq $id) "Finance owner $id"
        $dash = Request 'GET' "$local/dashboard?month=$month" $t; Check ($dash.id -eq $id -and @($dash.dashboard.kpi).Count -eq 5) "Dashboard $id"
        $q = @{ from=$from; to=$to; mode='month'; kind='PEMASUKAN'; basis='central' } | ConvertTo-Json -Compress
        $d = Request 'POST' "$local/dataset" $t $q; Check ($d.id -eq $id -and $d.version -eq $f.finance.version) "Dataset $id"
        $history = Request 'GET' "$local/history?limit=5" $t; Check ($history.id -eq $id) "Histori $id"
        $snap = Request 'GET' "$local/history/version?version=$($f.finance.version)" $t; Check ($snap.id -eq $id -and $snap.readOnly) "Snapshot $id"
        $v = Request 'GET' "$local/acceptance?month=$month" $t; Check ($null -ne $v.acceptance.status) "Status penerimaan $id"
        $out = Join-Path $dir "$id.xlsx"; Download "$local/export/xlsx" $t $q @{'X-HKBP-Expected-Version'=[string]$d.version} $out; CheckWorkbook $out
        Check ((Status 'POST' "$local/commands/report" $p '{}') -eq 403) 'Pusat tidak dapat mengubah laporan lokal'
        $account = Request 'GET' "$center/org/account?huriaId=$id" $p; NoPrivate $account; Check ($account.huriaId -eq $id -and $account.enabled) "Pengelolaan akun $id"
        $detail = Request 'GET' "$center/reporting/review?huriaId=$id&month=$month" $p; NoPrivate $detail; Check ($detail.review.huriaId -eq $id -and $detail.review.status -eq $v.acceptance.status) "Review dan status sinkron $id"
    }
    $scope = @('H-1657','H-520'); $body = @{from=$from;to=$to;mode='month';huriaIds=$scope} | ConvertTo-Json -Compress
    Check ((Status 'POST' "$center/dataset" $tokens[0] $body) -eq 403) 'Dataset Pusat dilindungi'
    $d = Request 'POST' "$center/dataset" $p $body; NoPrivate $d
    Check ($d.request.status -eq 'accepted' -and @($d.owners).Count -eq 2 -and $d.snapshotToken.Length -eq 64) 'Dataset accepted default, dua Huria'
    $pendingBody = @{from=$from;to=$to;mode='month';status='pending';huriaIds=$scope} | ConvertTo-Json -Compress
    $pend = Request 'POST' "$center/dataset" $p $pendingBody; NoPrivate $pend; Check ($pend.request.status -eq 'pending') 'Pending terpisah'
    $emptyBody = @{from=$from;to=$to;mode='month';huriaIds=@()} | ConvertTo-Json -Compress
    $empty = Request 'POST' "$center/dataset" $p $emptyBody; Check (@($empty.owners).Count -eq 0 -and @($empty.rows).Count -eq 0) 'Clear scope tidak berarti semua'
    $csv = Join-Path $dir 'pusat.csv'; Download "$center/export/csv" $p $body @{'X-HKBP-Snapshot-Token'=[string]$d.snapshotToken} $csv
    $rows = @(Import-Csv -LiteralPath $csv); Check ($rows.Count -eq @($d.rows).Count) 'CSV jumlah baris sesuai dataset'
    $book = Join-Path $dir 'pusat.xlsx'; Download "$center/export/xlsx" $p $body @{'X-HKBP-Snapshot-Token'=[string]$d.snapshotToken} $book; CheckWorkbook $book
    $now = [DateTime]::UtcNow.AddHours(7); $year=$now.Year; if ($now.Month -eq 12) {$year++}
    $dashboard = Request 'POST' "$center/dashboard" $p (@{period=$month;endYear=$year;huriaIds=$scope} | ConvertTo-Json -Compress); NoPrivate $dashboard
    Check ($dashboard.accepted.request.status -eq 'accepted' -and $dashboard.pending.request.status -eq 'pending' -and $dashboard.target.endYear -eq $year) 'Dashboard central-only dan siklus target'
    $target = Request 'POST' "$center/target/list" $p (@{endYear=$year;huriaIds=$scope}|ConvertTo-Json -Compress); NoPrivate $target; Check (@($target.rows).Count -eq 2 -and $target.summary.endYear -eq $year) 'Daftar target tahunan'
    foreach ($action in @('node','enroll','state','reset')) { Check ((Status 'POST' "$center/org/$action" $tokens[0] '{}') -eq 403) "RBAC organisasi $action"; Check ((Status 'POST' "$center/org/$action" $p '{}') -eq 400) "Input organisasi $action ditolak" }
    Check ((Status 'POST' "$center/target/set" $p '{}') -eq 400) 'Input target tidak lengkap ditolak'
    for ($i=0;$i -lt 2;$i++) { $after = Request 'GET' "$local/finance" $tokens[$i] | ConvertTo-Json -Depth 80 -Compress; Check ($after -ceq $baseline[$i]) "Finance tidak berubah $($accounts[$i].id)" }
    foreach ($t in $tokens) { $null=Request 'POST' '/auth/logout' $t; Check ((Status 'GET' '/auth/me' $t) -eq 401) 'Token dicabut' }
    $tokens=@(); Write-Host 'SMOKE FINAL BACKEND OK: Huria, Pusat, reporting, analytics, export, target, org read-only.'
} finally {
    foreach ($t in $tokens) { try { $null = Request 'POST' '/auth/logout' $t } catch {} }
    if (Test-Path -LiteralPath $dir) { Remove-Item -LiteralPath $dir -Recurse -Force }
}
