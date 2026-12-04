param(
    [Parameter(Mandatory=$true)][ValidateSet('slow','fast')][string]$Label,
    [string]$BaseUrl='http://127.0.0.1:8080',
    [ValidateRange(10,60)][int]$Seconds=30,
    [ValidateRange(1,32)][int]$Concurrency=8
)
$ErrorActionPreference='Stop'
$root=Split-Path $PSScriptRoot -Parent
Push-Location $root
$load=$null
try {
    New-Item -ItemType Directory -Force -Path artifacts | Out-Null
    if(-not(Test-Path bin/load.exe)){throw 'Build bin/load.exe first'}
    if(-not(Test-Path bin/pprof-lab.exe)){throw 'Build bin/pprof-lab.exe first'}
    $duration=($Seconds+10).ToString()+'s'
    $load=Start-Process -FilePath (Join-Path $root 'bin/load.exe') -WorkingDirectory $root -ArgumentList @('-duration',$duration,'-c',$Concurrency,'-url',"$BaseUrl/work",'-out',"artifacts/$Label-load.json") -PassThru -NoNewWindow
    Start-Sleep -Seconds 1
    & curl.exe -f -sS --max-time ($Seconds+30) -o "artifacts/$Label-cpu.pprof" "$BaseUrl/debug/pprof/profile?seconds=$Seconds"
    if($LASTEXITCODE -ne 0){throw 'CPU capture failed'}
    $load.WaitForExit()
    & curl.exe -f -sS -o "artifacts/$Label-heap.pprof" "$BaseUrl/debug/pprof/heap?gc=1"
    if($LASTEXITCODE -ne 0){throw 'Heap capture failed'}
    & curl.exe -f -sS -o "artifacts/$Label-goroutine.pprof" "$BaseUrl/debug/pprof/goroutine"
    if($LASTEXITCODE -ne 0){throw 'Goroutine capture failed'}
    & go tool pprof -top bin/pprof-lab.exe "artifacts/$Label-cpu.pprof" | Out-File "artifacts/$Label-cpu-top.txt" -Encoding utf8
    if($LASTEXITCODE -ne 0){throw 'CPU analysis failed'}
    & go tool pprof -top -sample_index=inuse_space bin/pprof-lab.exe "artifacts/$Label-heap.pprof" | Out-File "artifacts/$Label-heap-inuse.txt" -Encoding utf8
    if($LASTEXITCODE -ne 0){throw 'Heap analysis failed'}
    Get-Content "artifacts/$Label-load.json"
    Write-Host 'Label names output files only. Verify MODE and FIB_N in server startup log.'
} finally {
    if($load -and -not $load.HasExited){Stop-Process -Id $load.Id -Force}
    Pop-Location
}
