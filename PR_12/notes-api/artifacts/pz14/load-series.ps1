param(
    [int]$Measured = 500,
    [int]$Warmup = 50,
    [int]$Concurrency = 16
)
$ErrorActionPreference = 'Stop'
Set-Location (Resolve-Path (Join-Path $PSScriptRoot '..\..'))
$env:DATABASE_URL = 'postgres://notes_lab:local_lab_only@127.0.0.1:55432/notes_lab?sslmode=disable'
$env:APP_ADDR = '127.0.0.1:18080'
$env:POOL_MAX = '20'
New-Item -ItemType Directory -Force -Path .\artifacts\pz14 | Out-Null

function Stop-Api {
    Get-Process notes-api -ErrorAction SilentlyContinue | Stop-Process -Force
    Start-Sleep -Milliseconds 400
}
function Start-Api {
    Stop-Api
    $script:api = Start-Process -FilePath (Resolve-Path .\bin\notes-api.exe) -WorkingDirectory (Get-Location) -WindowStyle Hidden -PassThru -RedirectStandardOutput .\artifacts\pz14\api-load.out.log -RedirectStandardError .\artifacts\pz14\api-load.err.log
    for ($i = 0; $i -lt 50; $i++) {
        if ($script:api.HasExited) { Get-Content .\artifacts\pz14\api-load.err.log; throw 'API завершился' }
        $body = curl.exe -s http://127.0.0.1:18080/debug/dbpool
        if ($body -match 'empty_acquire_count') { return }
        Start-Sleep -Milliseconds 200
    }
    throw 'API не ответил на 127.0.0.1:18080'
}
function Invoke-Psql([string]$Sql) {
    & docker compose -p notes-pz14 -f compose.pz14.yaml exec -T db psql -U notes_lab -d notes_lab -v ON_ERROR_STOP=1 -tA -c $Sql
    if ($LASTEXITCODE -ne 0) { throw "psql failed: $Sql" }
}
function Get-IndexNames {
    $raw = Invoke-Psql "SELECT coalesce(string_agg(indexname, ',' ORDER BY indexname), '') FROM pg_indexes WHERE tablename='notes';"
    return (($raw | Out-String).Trim())
}
function Invoke-Series([string]$Name, [string]$Url, [string]$OutFile) {
    Write-Host "WARMUP $Name n=$Warmup c=$Concurrency"
    .\bin\dbload.exe -url $Url -n $Warmup -c $Concurrency | Out-Null
    if ($LASTEXITCODE -ne 0) { throw "warmup failed: $Name" }
    Write-Host "MEASURE $Name n=$Measured c=$Concurrency"
    .\bin\dbload.exe -url $Url -n $Measured -c $Concurrency -out $OutFile | Out-Null
    if ($LASTEXITCODE -ne 0) { throw "measure failed: $Name" }
}

$offsetUrl = 'http://127.0.0.1:18080/api/v1/lab/offset?offset=90000&limit=50'
$searchUrl = 'http://127.0.0.1:18080/api/v1/lab/search?q=redis&limit=50'
$ids = (1..20) -join ','
$manyUrl = "http://127.0.0.1:18080/api/v1/lab/many?ids=$ids"
$batchUrl = "http://127.0.0.1:18080/api/v1/lab/batch?ids=$ids"
$files = [ordered]@{
    'OFFSET до' = '.\artifacts\pz14\before-offset.json'
    'OFFSET после' = '.\artifacts\pz14\indexed-offset.json'
    'Keyset после' = '.\artifacts\pz14\after-keyset.json'
    'FTS до' = '.\artifacts\pz14\before-search.json'
    'FTS после' = '.\artifacts\pz14\after-search.json'
    'Many' = '.\artifacts\pz14\before-many.json'
    'Batch' = '.\artifacts\pz14\after-batch.json'
}

try {
    Stop-Api
    Invoke-Psql "DROP INDEX IF EXISTS idx_notes_created_id; DROP INDEX IF EXISTS idx_notes_title_fts;" | Out-Null
    $script:indexesBefore = Get-IndexNames
    if ($script:indexesBefore -match 'idx_notes_') { throw "Lab-индексы не сняты: $script:indexesBefore" }
    Start-Api
    Invoke-Series 'OFFSET до' $offsetUrl $files['OFFSET до']
    Invoke-Series 'FTS до' $searchUrl $files['FTS до']
    Stop-Api
    .\scripts\pz14\sql.ps1 -File sql/pz14/04_indexes.sql 2>&1 | Out-Null
    $script:indexesAfter = Get-IndexNames
    if ($script:indexesAfter -notmatch 'idx_notes_created_id' -or $script:indexesAfter -notmatch 'idx_notes_title_fts') {
        throw "Индексы не созданы: $script:indexesAfter"
    }
    Start-Api
    $anchor = Invoke-RestMethod 'http://127.0.0.1:18080/api/v1/lab/anchor?offset=89999'
    if (-not $anchor.id) { throw 'Курсор keyset не получен' }
    if ($anchor.createdAt -is [datetime]) { $rawTime = $anchor.createdAt.ToUniversalTime().ToString('o') }
    elseif ($anchor.createdAt -is [datetimeoffset]) { $rawTime = $anchor.createdAt.ToUniversalTime().ToString('o') }
    else { $rawTime = [string]$anchor.createdAt }
    $script:keysetUrl = "http://127.0.0.1:18080/api/v1/lab/keyset?after_time=$([uri]::EscapeDataString($rawTime))&after_id=$($anchor.id)&limit=50"
    $script:anchorText = "$rawTime id=$($anchor.id)"
    $offIds = ((Invoke-RestMethod $offsetUrl) | ForEach-Object { $_.id }) -join ','
    $keyIds = ((Invoke-RestMethod $script:keysetUrl) | ForEach-Object { $_.id }) -join ','
    $script:samePage = ($offIds -eq $keyIds)
    if (-not $script:samePage) { throw "Страницы offset и keyset различаются" }
    Invoke-Series 'OFFSET после' $offsetUrl $files['OFFSET после']
    Invoke-Series 'Keyset после' $script:keysetUrl $files['Keyset после']
    Invoke-Series 'FTS после' $searchUrl $files['FTS после']
    Invoke-Series 'Many' $manyUrl $files['Many']
    Invoke-Series 'Batch' $batchUrl $files['Batch']
}
finally {
    Stop-Api
    .\scripts\pz14\sql.ps1 -File sql/pz14/04_indexes.sql 2>&1 | Out-Null
}

Write-Host ''
Write-Host "=== JSON n=$Measured c=$Concurrency warmup=$Warmup POOL_MAX=20 ==="
Write-Host "INDEXES_BEFORE $($script:indexesBefore)"
Write-Host "INDEXES_AFTER $($script:indexesAfter)"
Write-Host "ANCHOR $($script:anchorText)"
Write-Host "SAME_PAGE $($script:samePage)"
foreach ($name in $files.Keys) {
    Write-Host ''
    Write-Host "FILE $($files[$name])"
    Get-Content $files[$name] -Raw
}
$inv = [cultureinfo]::InvariantCulture
Write-Host 'SCENARIO             RPS        p95        p99  ERRORS  ERROR_RATE'
foreach ($name in $files.Keys) {
    $j = Get-Content $files[$name] -Raw | ConvertFrom-Json
    '{0,-16} {1,10} {2,10} {3,10} {4,7} {5,11}' -f $name, $j.rps.ToString('N2', $inv), $j.p95_ms_all_requests.ToString('N2', $inv), $j.p99_ms_all_requests.ToString('N2', $inv), $j.errors, $j.error_rate.ToString('N4', $inv)
}
