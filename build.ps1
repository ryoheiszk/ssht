param([string]$Out = "dist/ssht.exe")
# [[SPEC-4]]
$ErrorActionPreference = "Stop"
Set-Location $PSScriptRoot
go build -trimpath -ldflags "-H windowsgui -s -w" -o $Out .
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
