# S1B-2B-2: read-only history/export smoke using the three initial accounts.
# No output of passwords or bearer tokens. Does not create reports or accounts. Temporary downloads are removed.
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
function VersionRequest([string]$Method,[string]$Path,[string]$Token,[long]$Version,[string]$Body = '') {
    $params = @{ Uri="$base$Path"; Method=$Method; Headers=@{Authorization="Bearer $Token"; 'X-HKBP-Expected-Version'=[string]$Version}; TimeoutSec=40; ErrorAction='Stop' }
    if ($Body) { $params['Body']=$Body; $params['ContentType']='application/json' }
    Invoke-RestMethod @params
}
function VersionStatus([string]$Method,[string]$Path,[string]$Token,[long]$Version,[string]$Body = '') {
    try { $null=VersionRequest $Method $Path $Token $Version $Body; return 200 }
    catch { if ($null -ne $_.Exception.Response) { return [int]$_.Exception.Response.StatusCode }; throw 'Server final tidak dapat diakses.' }
}
function Download([string]$Path,[string]$Token,[long]$Version,[string]$Body,[string]$Output) {
    $params=@{Uri="$base$Path";Method='POST';Headers=@{Authorization="Bearer $Token";'X-HKBP-Expected-Version'=[string]$Version};Body=$Body;ContentType='application/json';TimeoutSec=40;ErrorAction='Stop';OutFile=$Output;UseBasicParsing=$true}
    $null=Invoke-WebRequest @params
    Check ((Test-Path -LiteralPath $Output -PathType Leaf) -and (Get-Item -LiteralPath $Output).Length -gt 0) 'Unduhan lokal sementara tersedia'
}
function CellText($Cell) {
    if ($null -eq $Cell) { return '' }
    $node=$Cell.SelectSingleNode("./*[local-name()='v']")
    if ($null -ne $node) { return [string]$node.InnerText }
    $node=$Cell.SelectSingleNode("./*[local-name()='is']/*[local-name()='t']")
    if ($null -ne $node) { return [string]$node.InnerText }
    return ''
}
function CheckWorkbook([string]$Path,$Dataset,[string]$ID,[long]$Version) {
    $archive=[System.IO.Compression.ZipFile]::OpenRead($Path)
    try {
        $entry=$archive.GetEntry('xl/workbook.xml'); Check ($null -ne $entry) 'Workbook XLSX valid (package XML)'
        $reader=[System.IO.StreamReader]::new($entry.Open())
        try { [xml]$workbook=$reader.ReadToEnd() } finally { $reader.Dispose() }
        $names=@($workbook.SelectNodes("//*[local-name()='sheet']") | ForEach-Object {$_.GetAttribute('name')})
        Check (($names -join '|') -ceq 'Ringkasan|Periode|Data Tabel|Observasi') 'Empat worksheet sesuai kontrak'
        $entry=$archive.GetEntry('xl/worksheets/sheet3.xml'); Check ($null -ne $entry) 'Worksheet Data Tabel tersedia'
        $reader=[System.IO.StreamReader]::new($entry.Open())
        try { [xml]$xml=$reader.ReadToEnd() } finally { $reader.Dispose() }
        $rows=@($xml.SelectNodes("//*[local-name()='sheetData']/*[local-name()='row']"))
        $points=@(); foreach($series in @($Dataset.series | Where-Object {$null -ne $_})) { foreach($point in @($series.points | Where-Object {$null -ne $_})) {$points+=@{Category=$series.category.id;Point=$point}} }
        Check ($rows.Count -eq $points.Count+1) 'Jumlah baris XLSX sama dengan dataset'
        for($k=0;$k -lt $points.Count;$k++) {
            $cells=@($rows[$k+1].SelectNodes("./*[local-name()='c']"));$point=$points[$k].Point
            $value=CellText $cells[13];$expected=if($null -eq $point.value){''}else{[string]$point.value}
            if ($cells.Count -ne 20 -or (CellText $cells[0]) -ne $ID -or (CellText $cells[1]) -ne [string]$Version -or (CellText $cells[7]) -ne $point.period -or (CellText $cells[8]) -ne $points[$k].Category -or $value -ne $expected) {throw 'CHECK GAGAL: isi XLSX tidak sesuai dataset'}
        }
        Check ($xml.SelectNodes("//*[local-name()='f']").Count -eq 0) 'Data Tabel XLSX tidak memuat formula'
        Write-Host 'PASS: Nilai, owner, versi, dan null XLSX cocok dengan dataset'
    } finally { $archive.Dispose() }
}
$tempDir=$null
try {
    $health=Request 'GET' '/health'
    Check ($health.status -eq 'ok' -and $health.database -eq 'hkbp_pg003_final_dev' -and (($health.stage -eq 'S1B-2B-2' -and $health.scope -eq 'identity-directory-huria-commands-reads-history-export') -or ($health.stage -eq 'S1B-3A' -and $health.scope -eq 'identity-directory-huria-commands-reads-history-export-pusat-reporting') -or ($health.stage -eq 'S1B-FINAL' -and $health.scope -eq 'identity-directory-huria-pusat-reporting-analytics-target-org'))) 'Server final dengan histori/ekspor (bukan legacy)'
    Add-Type -AssemblyName System.IO.Compression.FileSystem
    $tempDir=Join-Path ([IO.Path]::GetTempPath()) ('hkbp-export-smoke-'+[guid]::NewGuid().ToString('N'))
    $null=New-Item -ItemType Directory -Path $tempDir
    $accounts=@(
        @{Email='balige@hkbp.test';Role='HURIA';ID='H-1657'},
        @{Email='simaremarejae@hkbp.test';Role='HURIA';ID='H-520'},
        @{Email='pusat@hkbp.test';Role='PUSAT_HKBP';ID=''}
    )
    foreach($a in $accounts){
        $login=Login $a.Email; if($login.token){$tokens += [string]$login.token}
        Check ($login.token.Length -eq 64 -and $login.user.role -eq $a.Role -and ([string]$login.user.idHuria) -eq $a.ID) "Login $($a.Email) dan scope"
    }
    $prefix='/keuangan/huria'
    Check ((Status 'GET' "$prefix/history" '') -eq 401) 'Histori tanpa token ditolak'
    Check ((Status 'GET' "$prefix/history" $tokens[2]) -eq 403) 'Pusat tidak dapat membaca histori privat'
    Check ((Status 'GET' "$prefix/history/version?version=1" $tokens[2]) -eq 403) 'Pusat tidak dapat membaca snapshot privat'
    Check ((Status 'GET' "$prefix/history?huriaId=H-520" $tokens[0]) -eq 400) 'Owner dari query ditolak'
    foreach($format in @('csv','xlsx')){
        Check ((Status 'POST' "$prefix/export/$format" '' '{}') -eq 401) "Ekspor $format tanpa token ditolak"
        Check ((Status 'POST' "$prefix/export/$format" $tokens[2] '{}') -eq 403) "Pusat tidak dapat mengekspor data privat $format"
    }
    for($i=0;$i -lt 2;$i++){
        $token=$tokens[$i];$before=Request 'GET' "$prefix/finance" $token;[long]$version=$before.finance.version;$id=$accounts[$i].ID
        $history=VersionRequest 'GET' "$prefix/history?limit=2" $token $version
        Check ($history.id -eq $id -and $history.version -eq $version -and $history.oldestVersion -ge 1) "Histori sesuai owner $id"
        $events=@($history.events | Where-Object {$null -ne $_})
        Check ($events.Count -le 2) 'Halaman histori dibatasi'
        foreach($event in $events){foreach($key in @('actor','before','reportRefs','targets','approvals','basis','passwordHash','reviewToken')){Check ($key -notin $event.PSObject.Properties.Name) "Histori tidak memuat $key"}}
        $oldest=[long]$history.oldestVersion
        $snapshot=VersionRequest 'GET' "$prefix/history/version?version=$oldest" $token $version
        Check ($snapshot.id -eq $id -and $snapshot.version -eq $version -and $snapshot.snapshotVersion -eq $oldest -and $snapshot.readOnly -eq $true -and $snapshot.finance.version -eq $oldest) 'Snapshot historis read-only'
        if($oldest -eq 1){Check (@($snapshot.finance.reports | Where-Object {$null -ne $_}).Count -eq 0) 'Versi awal tidak mempunyai laporan'}
        $current=VersionRequest 'GET' "$prefix/history/version?version=$version" $token $version
        Check (($current.finance | ConvertTo-Json -Compress -Depth 20) -ceq ($before.finance | ConvertTo-Json -Compress -Depth 20)) 'Snapshot versi aktif sama dengan finance'
        Check ((VersionStatus 'GET' "$prefix/history" $token ($version+1)) -eq 409) 'Versi histori berbeda ditolak'
        if($null -ne $history.nextBeforeVersion){$next=VersionRequest 'GET' "$prefix/history?limit=2&beforeVersion=$($history.nextBeforeVersion)" $token $version;Check ($next.version -eq $version -and $next.id -eq $id) 'Pagination histori konsisten'}
        $month=([string]$before.finance.start).Substring(0,7);$from="$month-01"
        $end=[datetime]::ParseExact($from,'yyyy-MM-dd',[Globalization.CultureInfo]::InvariantCulture).AddMonths(1).AddDays(-1).ToString('yyyy-MM-dd',[Globalization.CultureInfo]::InvariantCulture)
        $to=if($end -gt [string]$before.today){[string]$before.today}else{$end}
        foreach($case in @(@{Kind='PEMASUKAN';Basis='gross'},@{Kind='PEMASUKAN';Basis='local'},@{Kind='PEMASUKAN';Basis='central'},@{Kind='PENGELUARAN';Basis='gross'})){
            $query=@{from=$from;to=$to;mode='week';kind=$case.Kind;basis=$case.Basis};$body=$query|ConvertTo-Json -Compress
            $r=Request 'POST' "$prefix/dataset" $token $body
            Check ($r.id -eq $id -and $r.version -eq $version) "Dataset sumber $($case.Kind)/$($case.Basis)"
            $csvPath=Join-Path $tempDir 'check.csv';$xlsxPath=Join-Path $tempDir 'check.xlsx'
            Download "$prefix/export/csv" $token $version $body $csvPath
            $csv=@(Import-Csv -LiteralPath $csvPath -Encoding UTF8 | Where-Object {$null -ne $_})
            $points=@();foreach($series in @($r.dataset.series | Where-Object {$null -ne $_})){foreach($point in @($series.points | Where-Object {$null -ne $_})){$points+=@{Category=$series.category.id;Point=$point}}}
            Check ($csv.Count -eq $points.Count) 'Jumlah baris CSV sesuai dataset'
            for($k=0;$k -lt $points.Count;$k++){
                $row=$csv[$k];$point=$points[$k].Point;$expected=if($null -eq $point.value){''}else{[string]$point.value}
                if($row.huria_id -ne $id -or $row.versi -ne [string]$version -or $row.periode -ne $point.period -or $row.id_kategori -ne $points[$k].Category -or $row.nominal_rp -ne $expected -or $row.sel_diharapkan -ne [string]$point.expectedCells -or $row.sel_tercatat -ne [string]$point.observedCells){throw 'CHECK GAGAL: isi CSV tidak cocok dataset'}
            }
            Write-Host 'PASS: Nilai, owner, versi, dan null CSV cocok dengan dataset'
            Download "$prefix/export/xlsx" $token $version $body $xlsxPath
            CheckWorkbook $xlsxPath $r.dataset $id $version
            Check ((VersionStatus 'POST' "$prefix/export/csv" $token ($version+1) $body) -eq 409) 'Ekspor versi berbeda ditolak'
            $query['categoryIds']=@();$none=$query|ConvertTo-Json -Compress
            Download "$prefix/export/csv" $token $version $none $csvPath
            Check (@(Import-Csv -LiteralPath $csvPath -Encoding UTF8 | Where-Object {$null -ne $_}).Count -eq 0) 'Clear selection CSV hanya header'
        }
        $after=Request 'GET' "$prefix/finance" $token
        Check (($before.finance | ConvertTo-Json -Compress -Depth 20) -ceq ($after.finance | ConvertTo-Json -Compress -Depth 20)) 'Snapshot finance tidak berubah'
        Check (($before.balance | ConvertTo-Json -Compress) -ceq ($after.balance | ConvertTo-Json -Compress)) 'Saldo tetap identik'
    }
    foreach($token in $tokens){$null=Request 'POST' '/auth/logout' $token;Check ((Status 'GET' '/auth/me' $token) -eq 401) 'Logout dan token dicabut'}
    Write-Host 'SMOKE HURIA EXPORTS OK: histori, snapshot, CSV, XLSX, owner, versi dan read-only.'
} finally {
    foreach($token in $tokens){try{$null=Request 'POST' '/auth/logout' $token}catch{}}
    if($tempDir -and (Test-Path -LiteralPath $tempDir)){Remove-Item -LiteralPath $tempDir -Recurse -Force -ErrorAction SilentlyContinue}
    $tokens=@();$token=$null;$login=$null;$before=$null;$after=$null
}
