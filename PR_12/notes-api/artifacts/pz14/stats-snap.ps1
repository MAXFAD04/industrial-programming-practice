param([int]$Measured = 100)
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
    $script:api = Start-Process -FilePath (Resolve-Path .\bin\notes-api.exe) -WorkingDirectory (Get-Location) -WindowStyle Hidden -PassThru -RedirectStandardOutput .\artifacts\pz14\api-stats.out.log -RedirectStandardError .\artifacts\pz14\api-stats.err.log
    for ($i = 0; $i -lt 50; $i++) {
        if ($script:api.HasExited) { Get-Content .\artifacts\pz14\api-stats.err.log; throw 'API завершился' }
        $body = curl.exe -s http://127.0.0.1:18080/debug/dbpool
        if ($body -match 'empty_acquire_count') { return }
        Start-Sleep -Milliseconds 200
    }
    throw 'API не ответил на 127.0.0.1:18080'
}
function Invoke-Psql([string]$Sql) {
    & docker compose -p notes-pz14 -f compose.pz14.yaml exec -T db psql -U notes_lab -d notes_lab -P pager=off -c $Sql
    if ($LASTEXITCODE -ne 0) { throw 'psql failed' }
}
function Get-BatchCalls {
    $sql = @'
SELECT COALESCE(sum(calls),0) FROM pg_stat_statements WHERE query NOT LIKE 'EXPLAIN%' AND query LIKE '%FROM notes WHERE id=ANY($1%'
'@
    $raw = & docker compose -p notes-pz14 -f compose.pz14.yaml exec -T db psql -U notes_lab -d notes_lab -tA -c $sql
    $nums = @($raw | ForEach-Object { "$_".Trim() } | Where-Object { $_ -match '^\d+$' })
    if ($nums.Count -lt 1) { throw "calls не прочитаны: $raw" }
    return [int64]$nums[$nums.Count - 1]
}

$top = @'
SELECT calls,
       round(total_exec_time::numeric, 2) AS total_exec_time,
       round(mean_exec_time::numeric, 3) AS mean_exec_time,
       rows,
       left(regexp_replace(query, '\s+', ' ', 'g'), 68) AS query
FROM pg_stat_statements
WHERE dbid = (SELECT oid FROM pg_database WHERE datname = current_database())
ORDER BY total_exec_time DESC
LIMIT 8;
'@
$batchRow = @'
SELECT calls,
       round(total_exec_time::numeric, 2) AS total_exec_time,
       round(mean_exec_time::numeric, 3) AS mean_exec_time,
       rows,
       left(regexp_replace(query, '\s+', ' ', 'g'), 78) AS query
FROM pg_stat_statements
WHERE query NOT LIKE 'EXPLAIN%'
  AND query LIKE '%FROM notes WHERE id=ANY($1%';
'@

Write-Host '=== SETTINGS ==='
Invoke-Psql "SHOW shared_preload_libraries; SHOW compute_query_id; SELECT extname, extversion FROM pg_extension WHERE extname='pg_stat_statements'; SELECT attname FROM pg_attribute WHERE attrelid='pg_stat_statements'::regclass AND attname IN ('total_exec_time','mean_exec_time','total_time','mean_time') AND NOT attisdropped ORDER BY 1;"
Write-Host '=== BEFORE ==='
Invoke-Psql $top
Write-Host '--- batch statement ---'
Invoke-Psql $batchRow
.\scripts\pz14\sql.ps1 -File sql/pz14/06_stats.sql | Out-File .\artifacts\pz14\statements-before.txt -Encoding utf8
$before = Get-BatchCalls
$ids = (1..20) -join ','
$batchUrl = "http://127.0.0.1:18080/api/v1/lab/batch?ids=$ids"
Write-Host "=== SERIES $Measured HTTP batch, pg_stat_statements_reset NOT called ==="
Start-Api
.\bin\dbload.exe -url $batchUrl -n $Measured -c 16 | Out-Host
Stop-Api
$after = Get-BatchCalls
Write-Host '=== AFTER ==='
Invoke-Psql $top
Write-Host '--- batch statement ---'
Invoke-Psql $batchRow
.\scripts\pz14\sql.ps1 -File sql/pz14/06_stats.sql | Out-File .\artifacts\pz14\statements-after.txt -Encoding utf8
Write-Host '=== DELTA batch SQL, reset was not used ==='
Write-Host "calls_before=$before calls_after=$after delta=$($after - $before) http_requests=$Measured"
Write-Host 'mean_exec_time is SQL execution only, not HTTP latency'
