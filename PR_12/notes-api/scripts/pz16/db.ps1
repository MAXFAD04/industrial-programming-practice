param([Parameter(Mandatory=$true)][ValidateSet('up','ps','logs','down')][string]$Action)
$ErrorActionPreference='Stop'
Push-Location (Resolve-Path (Join-Path $PSScriptRoot '../..'))
try {
    $base=@('compose','-p','notes-pz16-test','-f','compose.pz16.test.yaml')
    switch($Action){
        'up'{& docker @base up -d --wait}
        'ps'{& docker @base ps}
        'logs'{& docker @base logs --tail 100}
        'down'{& docker @base down}
    }
    if($LASTEXITCODE -ne 0){throw "docker compose $Action failed"}
} finally {Pop-Location}
