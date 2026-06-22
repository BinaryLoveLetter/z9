param(
    [string[]]$Packages = @("./internal/agent", "./internal/app"),
    [switch]$Run
)

$ErrorActionPreference = "Stop"
$repoRoot = Split-Path -Parent $PSScriptRoot
Set-Location $repoRoot

function Write-RaceSkip {
    param([string]$Reason)
    Write-Host ("race-env:skipped " + $Reason)
    exit 0
}

if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    Write-RaceSkip "go is not available on PATH"
}

$goos = (& go env GOOS).Trim()
$goarch = (& go env GOARCH).Trim()
$cgoEnabled = (& go env CGO_ENABLED).Trim()
$cc = (& go env CC).Trim()

if ($cgoEnabled -ne "1") {
    Write-RaceSkip ("CGO_ENABLED=" + $cgoEnabled + "; set `$env:CGO_ENABLED = '1' before running Go race tests")
}

$compilerCommand = $cc
if ($compilerCommand -match "\s") {
    $compilerCommand = ($compilerCommand -split "\s+")[0]
}
if ([string]::IsNullOrWhiteSpace($compilerCommand)) {
    $compilerCommand = "gcc"
}

if (-not (Get-Command $compilerCommand -ErrorAction SilentlyContinue)) {
    Write-RaceSkip ("C compiler '" + $compilerCommand + "' is not available on PATH; install a Windows gcc toolchain such as MSYS2 mingw-w64")
}

Write-Host ("race-env:ready GOOS=" + $goos + " GOARCH=" + $goarch + " CGO_ENABLED=" + $cgoEnabled + " CC=" + $cc)
Write-Host ("race-env:command go test -count=1 -race " + ($Packages -join " "))

if ($Run) {
    & go test -count=1 -race @Packages
    exit $LASTEXITCODE
}
