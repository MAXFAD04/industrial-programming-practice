param([ValidateSet("run", "build", "test", "bench")][string]$Task="run")
$ErrorActionPreference="Stop"
Push-Location (Split-Path $PSScriptRoot -Parent)
try {
    switch ($Task) {
        "run" { & go run . }
        "build" { New-Item -ItemType Directory -Force -Path ./bin | Out-Null; & go build -o ./bin/pz5-db.exe . }
        "test" { & go test ./... -v }
        "bench" { & go run . -bench -bench-out pool-results.csv }
    }
    if ($LASTEXITCODE -ne 0) { throw "Go command failed: $LASTEXITCODE" }
} finally { Pop-Location }
