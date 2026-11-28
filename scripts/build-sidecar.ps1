param(
    [string]$TargetTriple = ""
)

$ErrorActionPreference = "Stop"

if ([string]::IsNullOrWhiteSpace($TargetTriple)) {
    $rustcInfo = rustc -vV | Select-String "host:"
    $TargetTriple = ($rustcInfo -replace "host:\s*", "").Trim()
}

$ext = if ($TargetTriple -like "*windows*") { ".exe" } else { "" }
$outDir = Join-Path $PSScriptRoot "..\apps\desktop\src-tauri\binaries"
New-Item -ItemType Directory -Force -Path $outDir | Out-Null
$outPath = Join-Path $outDir "agentdropd-$TargetTriple$ext"

$env:CGO_ENABLED = "0"
go build -trimpath -ldflags="-s -w" -o $outPath ./cmd/agentdropd
if ($LASTEXITCODE -ne 0) {
    exit $LASTEXITCODE
}

Write-Host "Built sidecar: $outPath"
