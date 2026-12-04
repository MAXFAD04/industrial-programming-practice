param(
    [ValidateSet("run", "build", "test")]
    [string]$Task = "run"
)
$ErrorActionPreference = "Stop"
Push-Location (Split-Path $PSScriptRoot -Parent)
try {
    switch ($Task) {
        "run" { & go run ./cmd/server; if ($LASTEXITCODE -ne 0) { throw "go run failed" } }
        "build" {
            New-Item -ItemType Directory -Force -Path ./bin | Out-Null
            & go build -o ./bin/server.exe ./cmd/server
            if ($LASTEXITCODE -ne 0) { throw "go build failed" }
        }
        "test" {
            & go vet ./...
            if ($LASTEXITCODE -ne 0) { throw "go vet failed" }
            & go test ./... -v
            if ($LASTEXITCODE -ne 0) { throw "go test failed" }
        }
    }
} finally { Pop-Location }
