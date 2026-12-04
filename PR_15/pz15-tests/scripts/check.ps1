$ErrorActionPreference='Stop'
Push-Location (Split-Path $PSScriptRoot -Parent)
try {
    & go vet ./...
    if($LASTEXITCODE -ne 0){throw 'go vet failed'}
    & go test ./... -count=1 -shuffle=on
    if($LASTEXITCODE -ne 0){throw 'Tests failed'}
    & go test ./internal/... -count=5
    if($LASTEXITCODE -ne 0){throw 'Repeated tests failed'}
    & (Join-Path $PSScriptRoot 'coverage.ps1')
} finally {Pop-Location}
