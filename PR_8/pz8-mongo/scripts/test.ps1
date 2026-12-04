$ErrorActionPreference="Stop"
Push-Location (Split-Path $PSScriptRoot -Parent)
$previous=$env:TEST_MONGO_URI
try {
    if(-not (Test-Path '.env')){throw 'Create .env first with scripts/setup-env.ps1'}
    $line=Get-Content '.env' | Where-Object {$_ -like 'MONGO_URI=*'} | Select-Object -First 1
    if(-not $line){throw 'MONGO_URI is missing in .env'}
    $env:TEST_MONGO_URI=$line.Substring('MONGO_URI='.Length)
    & go test ./... -v
    if($LASTEXITCODE -ne 0){throw 'Go tests failed'}
} finally {
    if($null -eq $previous){Remove-Item Env:TEST_MONGO_URI -ErrorAction SilentlyContinue}else{$env:TEST_MONGO_URI=$previous}
    Pop-Location
}
