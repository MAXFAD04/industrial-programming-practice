param([switch]$KeepDb,[switch]$Race)
$ErrorActionPreference='Stop'
Push-Location (Resolve-Path (Join-Path $PSScriptRoot '../..'))
$hadDsn=Test-Path Env:PZ16_TEST_DATABASE_URL
$previousDsn=$env:PZ16_TEST_DATABASE_URL
$project='notes-pz16-test'
$compose='compose.pz16.test.yaml'
try {
    & docker compose -p $project -f $compose up -d --wait
    if($LASTEXITCODE -ne 0){throw 'Test database did not become healthy'}
    $env:PZ16_TEST_DATABASE_URL='postgres://pz16_test:local_test_only@127.0.0.1:54321/notes_test_pz16?sslmode=disable'
    $goArgs=@('test','-tags=integration','./integration','-count=1','-parallel=4','-v')
    if($Race){$goArgs=@('test','-race','-tags=integration','./integration','-count=1','-parallel=4','-v')}
    & go @goArgs
    if($LASTEXITCODE -ne 0){throw 'Integration tests failed'}
    Write-Host 'Integration tests completed. Each test used and dropped its own temporary schema.'
} finally {
    if($hadDsn){$env:PZ16_TEST_DATABASE_URL=$previousDsn}else{Remove-Item Env:PZ16_TEST_DATABASE_URL -ErrorAction SilentlyContinue}
    if(-not $KeepDb){& docker compose -p $project -f $compose down}
    Pop-Location
}
