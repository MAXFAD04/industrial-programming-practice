$ErrorActionPreference='Stop'
Push-Location (Split-Path $PSScriptRoot -Parent)
try {
    New-Item -ItemType Directory -Force -Path artifacts | Out-Null
    & go test ./internal/work -run '^$' -bench '^BenchmarkFib(Fast)?$' -benchmem -benchtime=1s -count=5 -cpu=1 | Tee-Object -FilePath artifacts/bench.txt
    if($LASTEXITCODE -ne 0){throw 'Benchmarks failed'}
    Write-Host 'Both algorithms use n=30. HTTP n=38 is a separate measurement.'
} finally {Pop-Location}
