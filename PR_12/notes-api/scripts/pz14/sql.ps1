param([Parameter(Mandatory=$true)][string]$File)
$ErrorActionPreference='Stop'
Push-Location (Resolve-Path (Join-Path $PSScriptRoot '../..'))
try {
    $resolved=(Resolve-Path $File).Path
    $id=(& docker compose -p notes-pz14 -f compose.pz14.yaml ps -q db).Trim()
    if(-not $id){throw 'Start the lab DB first'}
    & docker cp $resolved "${id}:/tmp/pz14.sql"
    if($LASTEXITCODE -ne 0){throw 'docker cp failed'}
    & docker compose -p notes-pz14 -f compose.pz14.yaml exec -T db psql -U notes_lab -d notes_lab -v ON_ERROR_STOP=1 -f /tmp/pz14.sql
    if($LASTEXITCODE -ne 0){throw 'SQL script failed'}
} finally {Pop-Location}
