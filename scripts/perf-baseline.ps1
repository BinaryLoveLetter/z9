param(
    [string]$BenchTime = "1s",
    [string]$Count = "1"
)

$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $PSScriptRoot
Set-Location $root

Write-Host "========================================"
Write-Host "Alaric Performance Baseline"
Write-Host "========================================"
Write-Host ("Date: " + (Get-Date -Format "yyyy-MM-dd HH:mm:ss zzz"))
Write-Host ("Go: " + ((go version) -join " "))
Write-Host ("OS: " + [System.Runtime.InteropServices.RuntimeInformation]::OSDescription)
Write-Host ("CPU: " + ((Get-CimInstance Win32_Processor | Select-Object -First 1 -ExpandProperty Name) -replace "\s+", " ").Trim())
Write-Host ""

$args = @(
    "test",
    "-run", "^$",
    "-bench", ".",
    "-benchmem",
    "-benchtime", $BenchTime,
    "-count", $Count,
    "./internal/app",
    "./internal/db",
    "./internal/benchmark",
    "./internal/patch",
    "./internal/agent",
    "./internal/worktree"
)

& go @args
if ($LASTEXITCODE -ne 0) {
    exit $LASTEXITCODE
}
