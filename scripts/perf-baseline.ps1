param(
    [string]$BenchTime = "1s",
    [string]$Count = "1",
    [string]$OutputPath = ".alaric/perf/latest.json"
)

$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $PSScriptRoot
Set-Location $root

$generatedAt = Get-Date
$goVersion = (go version) -join " "
$osDescription = [System.Runtime.InteropServices.RuntimeInformation]::OSDescription
$cpuName = ((Get-CimInstance Win32_Processor | Select-Object -First 1 -ExpandProperty Name) -replace "\s+", " ").Trim()

Write-Host "========================================"
Write-Host "Alaric Performance Baseline"
Write-Host "========================================"
Write-Host ("Date: " + ($generatedAt.ToString("yyyy-MM-dd HH:mm:ss zzz")))
Write-Host ("Go: " + $goVersion)
Write-Host ("OS: " + $osDescription)
Write-Host ("CPU: " + $cpuName)
Write-Host ""

$goArgs = @(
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

$output = & go @goArgs 2>&1
$exitCode = $LASTEXITCODE
$output | ForEach-Object { Write-Host $_ }

$benchmarks = @()
foreach ($lineObject in $output) {
    $line = [string]$lineObject
    if ($line -match '^(Benchmark\S+)\s+(\d+)\s+([0-9.]+)\s+ns/op(?:\s+([0-9.]+)\s+B/op)?(?:\s+([0-9.]+)\s+allocs/op)?') {
        $item = [ordered]@{
            name = $Matches[1]
            iterations = [int64]$Matches[2]
            ns_per_op = [double]$Matches[3]
            bytes_per_op = $null
            allocs_per_op = $null
            raw = $line
        }
        if ($Matches[4]) {
            $item.bytes_per_op = [double]$Matches[4]
        }
        if ($Matches[5]) {
            $item.allocs_per_op = [double]$Matches[5]
        }
        $benchmarks += [pscustomobject]$item
    }
}

$report = [ordered]@{
    generated_at = $generatedAt.ToString("o")
    go_version = $goVersion
    os = $osDescription
    cpu = $cpuName
    bench_time = $BenchTime
    count = $Count
    command = "go " + ($goArgs -join " ")
    exit_code = $exitCode
    benchmarks = $benchmarks
}

if ($OutputPath -ne "") {
    $outputFullPath = Join-Path $root $OutputPath
    $outputDir = Split-Path -Parent $outputFullPath
    if ($outputDir -ne "") {
        New-Item -ItemType Directory -Force -Path $outputDir | Out-Null
    }
    $report | ConvertTo-Json -Depth 6 | Set-Content -LiteralPath $outputFullPath -Encoding UTF8
    Write-Host ""
    Write-Host ("perf-baseline:json " + $OutputPath)
}

if ($exitCode -ne 0) {
    exit $exitCode
}
