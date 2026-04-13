$ErrorActionPreference = "Stop"

Push-Location $PSScriptRoot\..
try {
    go test ./...
} finally {
    Pop-Location
}

