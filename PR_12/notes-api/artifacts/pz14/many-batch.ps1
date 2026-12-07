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

function Stop-Api {
    Get-Process notes-api -ErrorAction SilentlyContinue | Stop-Process -Force
    Start-Sleep -Milliseconds 400
}
function Start-Api {
    Stop-Api
    $script:api = Start-Process -FilePath (Resolve-Path .\bin\notes-api.exe) -WorkingDirectory (Get-Location) -WindowStyle Hidden -PassThru -RedirectStandardOutput .\artifacts\pz14\api-many.out.log -RedirectStandardError .\artifacts\pz14\api-many.err.log
    for ($i = 0; $i -lt 50; $i++) {
        if ($script:api.HasExited) { Get-Content .\artifacts\pz14\api-many.err.log; throw 'API завершился' }
        $body = curl.exe -s http://127.0.0.1:18080/debug/dbpool
        if ($body -match 'empty_acquire_count') { return }
        Start-Sleep -Milliseconds 200
    }
    throw 'API не ответил на 127.0.0.1:18080'
}
function Get-Calls([ValidateSet('many','batch')][string]$Mode) {
    if ($Mode -eq 'many') {
        $sql = @'
SELECT COALESCE(sum(calls),0) FROM pg_stat_statements WHERE query NOT LIKE 'EXPLAIN%' AND query LIKE '%FROM notes WHERE id=$1' AND query NOT LIKE '%ANY%'
'@
    } else {
        $sql = @'
SELECT COALESCE(sum(calls),0) FROM pg_stat_statements WHERE query NOT LIKE 'EXPLAIN%' AND query LIKE '%FROM notes WHERE id=ANY($1%'
'@
    }
    $raw = & docker compose -p notes-pz14 -f compose.pz14.yaml exec -T db psql -U notes_lab -d notes_lab -tA -c $sql
    $nums = @($raw | ForEach-Object { "$_".Trim() } | Where-Object { $_ -match '^\d+$' })
    if ($nums.Count -lt 1) { throw "calls не прочитаны ($Mode): $raw" }
    return [int64]$nums[$nums.Count - 1]
}
function Get-QueryText([ValidateSet('many','batch')][string]$Mode) {
    if ($Mode -eq 'many') {
        $sql = @'
SELECT regexp_replace(query, '\s+', ' ', 'g') FROM pg_stat_statements WHERE query NOT LIKE 'EXPLAIN%' AND query LIKE '%FROM notes WHERE id=$1' AND query NOT LIKE '%ANY%' ORDER BY calls DESC LIMIT 1
'@
    } else {
        $sql = @'
SELECT regexp_replace(query, '\s+', ' ', 'g') FROM pg_stat_statements WHERE query NOT LIKE 'EXPLAIN%' AND query LIKE '%FROM notes WHERE id=ANY($1%' ORDER BY calls DESC LIMIT 1
'@
    }
    $raw = & docker compose -p notes-pz14 -f compose.pz14.yaml exec -T db psql -U notes_lab -d notes_lab -tA -c $sql
    return (($raw | Out-String).Trim())
}
function Get-Ids($items) {
    return (($items | ForEach-Object { $_.id }) -join ',')
}
function Invoke-Load([string]$Name, [string]$Url, [string]$Mode, [string]$OutFile) {
    Write-Host "$Name warmup $Warmup"
    .\bin\dbload.exe -url $Url -n $Warmup -c $Concurrency | Out-Null
    $before = Get-Calls $Mode
    Write-Host "$Name measure $Measured"
    $text = .\bin\dbload.exe -url $Url -n $Measured -c $Concurrency -out $OutFile | Out-String
    $after = Get-Calls $Mode
    $load = $text.Trim() | ConvertFrom-Json
    return [pscustomobject]@{
        Name = $Name
        Mode = $Mode
        Before = $before
        After = $after
        Delta = ($after - $before)
        N = $load.n
        C = $load.c
        RPS = [math]::Round($load.rps, 2)
        P95 = [math]::Round($load.p95_ms_all_requests, 2)
        P99 = [math]::Round($load.p99_ms_all_requests, 2)
        Errors = $load.errors
    }
}

$ids = (1..20) -join ','
$manyUrl = "http://127.0.0.1:18080/api/v1/lab/many?ids=$ids"
$batchUrl = "http://127.0.0.1:18080/api/v1/lab/batch?ids=$ids"
Start-Api
$demo = Invoke-RestMethod 'http://127.0.0.1:18080/api/v1/lab/many?ids=2,1,2,999999999'
$demoBatch = Invoke-RestMethod 'http://127.0.0.1:18080/api/v1/lab/batch?ids=2,1,2,999999999'
$many = Invoke-RestMethod $manyUrl
$batch = Invoke-RestMethod $batchUrl
$manyIds = Get-Ids $many
$batchIds = Get-Ids $batch
if ($manyIds -ne $ids -or $batchIds -ne $ids) { throw "Ответы не совпали с 1..20. many=$manyIds batch=$batchIds" }
$manyResult = Invoke-Load 'MANY' $manyUrl 'many' '.\artifacts\pz14\before-many.json'
$batchResult = Invoke-Load 'BATCH' $batchUrl 'batch' '.\artifacts\pz14\after-batch.json'
$manySql = Get-QueryText 'many'
$batchSql = Get-QueryText 'batch'
Stop-Api

cls
Write-Host "IDS $ids"
Write-Host "DEDUPE input=2,1,2,999999999 many=$(Get-Ids $demo) batch=$(Get-Ids $demoBatch)"
Write-Host "MATCH many=$manyIds"
Write-Host "MATCH batch=$batchIds"
Write-Host "SAME_PAGE $($manyIds -eq $batchIds)"
Write-Host ""
foreach ($r in @($manyResult, $batchResult)) {
    Write-Host "$($r.Name) HTTP n=$($r.N) c=$($r.C) rps=$($r.RPS) p95_ms=$($r.P95) p99_ms=$($r.P99) errors=$($r.Errors)"
    Write-Host "$($r.Name) SQL calls before=$($r.Before) after=$($r.After) delta=$($r.Delta)"
}
Write-Host ""
Write-Host "MANY SQL $manySql"
Write-Host "BATCH SQL $batchSql"
