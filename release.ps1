param([Parameter(Mandatory)][string]$Version)
$ErrorActionPreference = "Stop"
Set-Location $PSScriptRoot
$out = "dist/$Version"
Remove-Item -Recurse -Force $out -ErrorAction SilentlyContinue
New-Item -ItemType Directory -Force $out | Out-Null
& ./build.ps1 -Out "$out/ssht.exe"
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
$zip = "$out/ssht-$Version-windows-amd64.zip"
Compress-Archive -Path "$out/ssht.exe" -DestinationPath $zip
$hash = (Get-FileHash $zip -Algorithm SHA256).Hash.ToLower()
"$hash  $(Split-Path $zip -Leaf)" | Set-Content -Encoding ascii "$out/SHA256SUMS.txt"
gh release create $Version $zip "$out/SHA256SUMS.txt" --title $Version --generate-notes
