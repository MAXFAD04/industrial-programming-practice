param([switch]$Open)
$ErrorActionPreference='Stop'
Push-Location (Split-Path $PSScriptRoot -Parent)
try {
    & go test ./... -count=1 -coverprofile=coverage.out
    if($LASTEXITCODE -ne 0){throw 'Tests failed; coverage is not accepted'}
    & go tool cover -func=coverage.out
    if($LASTEXITCODE -ne 0){throw 'Coverage summary failed'}
    & go tool cover -html=coverage.out -o coverage.html
    if($LASTEXITCODE -ne 0){throw 'HTML generation failed'}
    & go run ./cmd/covercheck -profile coverage.out -min 70
    if($LASTEXITCODE -ne 0){throw 'Coverage threshold failed'}
    Write-Host 'Coverage threshold passed for mathx, stringsx and service; see coverage.html.'
    if($Open){Start-Process (Resolve-Path coverage.html).Path}
} finally {Pop-Location}
