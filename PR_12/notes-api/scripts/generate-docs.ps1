$ErrorActionPreference='Stop'
Push-Location (Split-Path $PSScriptRoot -Parent)
try {
    & go run -mod=mod github.com/swaggo/swag/cmd/swag init -g cmd/api/main.go -o docs --parseInternal --outputTypes go,json,yaml
    if($LASTEXITCODE -ne 0){throw 'swag init failed'}
    foreach($file in @('docs/docs.go','docs/swagger.json','docs/swagger.yaml')){
        if(-not(Test-Path $file)){throw "Generation did not produce $file"}
    }
    New-Item -ItemType Directory -Force -Path api | Out-Null
    Copy-Item docs/swagger.yaml api/swagger.yaml -Force
    & go run ./cmd/checkspec docs/swagger.json
    if($LASTEXITCODE -ne 0){throw 'Generated contract checks failed'}
    Write-Host 'Generated docs/docs.go, docs/swagger.json, docs/swagger.yaml; exported api/swagger.yaml.'
} finally {Pop-Location}
