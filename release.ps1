param([Parameter(Mandatory)][string]$Version)
# [[SPEC-8]]
$ErrorActionPreference = "Stop"
Set-Location $PSScriptRoot
$v = $Version.TrimStart("v")
if ((Get-Content mygo.json -Raw | ConvertFrom-Json).version -ne $v) { throw "mygo.json の version が $v でない" }
if (-not (Select-String -Path CHANGELOG.md -Pattern "^## $([regex]::Escape($v))$" -Quiet)) { throw "CHANGELOG.md に ## $v が無い" }
if (git status --porcelain) { throw "コミットしていない変更がある" }
git fetch --quiet origin main
if ((git rev-parse HEAD) -ne (git rev-parse origin/main)) { throw "HEAD と origin/main が違う。push してから出す" }
$published = gh release list --json tagName,isDraft | ConvertFrom-Json | Where-Object { $_.tagName -eq "v$v" -and -not $_.isDraft }
if ($published) { throw "v$v は公開済み" }
$env:MYGO_UPDATER_PRIVATE_KEY = Get-Content (Join-Path $env:APPDATA "mygo\update-keys\mygo-update.key") -Raw
try {
    go tool mygo build -upload
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
} finally {
    Remove-Item Env:MYGO_UPDATER_PRIVATE_KEY
}
gh release edit "v$v" --draft=false
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
