param(
    [string]$BenchTime = "1s",
    [string]$Count = "1",
    [string]$OutputPath = ".alaric/perf/latest.json",
    [string]$ComparePath = "",
    [double]$RegressionThresholdPercent = 30,
    [switch]$NoCompare,
    [switch]$ValidateOutputPathOnly
)

$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $PSScriptRoot
Set-Location $root

function Test-PathInsideRepo {
    param([string]$Path)

    $repoRoot = [System.IO.Path]::GetFullPath($root).TrimEnd('\', '/')
    $target = [System.IO.Path]::GetFullPath($Path).TrimEnd('\', '/')
    return $target.Equals($repoRoot, [System.StringComparison]::OrdinalIgnoreCase) -or
        $target.StartsWith($repoRoot + [System.IO.Path]::DirectorySeparatorChar, [System.StringComparison]::OrdinalIgnoreCase)
}

function Get-RelativeRepoPath {
    param([string]$Path)

    $rootUri = [System.Uri](([System.IO.Path]::GetFullPath($root).TrimEnd('\', '/') + [System.IO.Path]::DirectorySeparatorChar))
    $targetUri = [System.Uri]([System.IO.Path]::GetFullPath($Path))
    return [System.Uri]::UnescapeDataString($rootUri.MakeRelativeUri($targetUri).ToString()).Replace("\", "/")
}

function ConvertTo-SafeText {
    param([string]$Text)

    if ([string]::IsNullOrWhiteSpace($Text)) {
        return ""
    }
    $safe = $Text
    $safe = $safe -replace '(?i)(api[_-]?key|token|bearer|password|secret)\s*[:=]\s*[^,\s;''"]+', '$1=[redacted]'
    $safe = $safe -replace '(?i)bearer\s+[a-z0-9._~+/=-]+', 'Bearer [redacted]'
    $safe = $safe -replace '(?i)sk-[a-z0-9][a-z0-9_-]{7,}', 'sk-[redacted]'
    $safe = $safe -replace '(?i)github_pat_[a-z0-9_]{8,}', 'github_pat_[redacted]'
    $safe = $safe -replace '(?i)gh[pousr]_[a-z0-9_]{8,}', 'gh[redacted]'
    $safe = $safe -replace '(?i)ya29\.[a-z0-9._-]+', 'ya29.[redacted]'
    $safe = $safe -replace '(?i)xox[baprs]-[a-z0-9-]+', 'xox[redacted]'
    if ($safe.Length -gt 240) {
        return $safe.Substring(0, 240) + "..."
    }
    return $safe
}

function Resolve-OutputPath {
    param([string]$Path)

    if ([System.IO.Path]::IsPathRooted($Path)) {
        return [System.IO.Path]::GetFullPath($Path)
    }
    return [System.IO.Path]::GetFullPath((Join-Path $root $Path))
}

function Assert-SafeOutputPath {
    param([string]$Path)

    if (-not (Test-PathInsideRepo $Path)) {
        return
    }

    $relativePath = Get-RelativeRepoPath $Path
    git check-ignore -q -- $relativePath
    if ($LASTEXITCODE -ne 0) {
        throw "OutputPath inside repository must be ignored by git: $(ConvertTo-SafeText $relativePath)"
    }
}

$outputFullPath = ""
$outputInsideRepo = $false
if (-not [string]::IsNullOrWhiteSpace($OutputPath)) {
    $outputFullPath = Resolve-OutputPath $OutputPath
    Assert-SafeOutputPath $outputFullPath
    $outputInsideRepo = Test-PathInsideRepo $outputFullPath
}

$effectiveComparePath = ""
$compareFullPath = ""
$compareInsideRepo = $false
if (-not $NoCompare) {
    $effectiveComparePath = $ComparePath
    if ([string]::IsNullOrWhiteSpace($effectiveComparePath) -and -not [string]::IsNullOrWhiteSpace($OutputPath)) {
        $effectiveComparePath = $OutputPath
    }
    if (-not [string]::IsNullOrWhiteSpace($effectiveComparePath)) {
        $compareFullPath = Resolve-OutputPath $effectiveComparePath
        Assert-SafeOutputPath $compareFullPath
        $compareInsideRepo = Test-PathInsideRepo $compareFullPath
    }
}

if ($ValidateOutputPathOnly) {
    if ([string]::IsNullOrWhiteSpace($OutputPath)) {
        Write-Host "perf-baseline:output-path-disabled"
    } else {
        $displayPath = if ($outputInsideRepo) { Get-RelativeRepoPath $outputFullPath } else { $outputFullPath }
        Write-Host ("perf-baseline:output-path-ok " + (ConvertTo-SafeText $displayPath))
    }
    if (-not [string]::IsNullOrWhiteSpace($compareFullPath)) {
        $displayComparePath = if ($compareInsideRepo) { Get-RelativeRepoPath $compareFullPath } else { $compareFullPath }
        Write-Host ("perf-baseline:compare-path-ok " + (ConvertTo-SafeText $displayComparePath))
    }
    return
}

$baselineReport = $null
$baselineReadError = ""
$baselineDisplayPath = ""
if (-not [string]::IsNullOrWhiteSpace($compareFullPath)) {
    $baselineDisplayPath = if ($compareInsideRepo) { Get-RelativeRepoPath $compareFullPath } else { $compareFullPath }
    if (Test-Path -LiteralPath $compareFullPath) {
        try {
            $baselineReport = Get-Content -LiteralPath $compareFullPath -Raw -Encoding UTF8 | ConvertFrom-Json
        } catch {
            $baselineReadError = ConvertTo-SafeText $_.Exception.Message
        }
    }
}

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

$benchmarkSamples = @()
$currentPackage = ""
foreach ($lineObject in $output) {
    $line = [string]$lineObject
    if ($line -match '^pkg:\s+(.+)$') {
        $currentPackage = ConvertTo-SafeText ($Matches[1].Trim())
        continue
    }
    if ($line -match '^(Benchmark\S+)\s+(\d+)\s+([0-9.]+)\s+ns/op(?:\s+([0-9.]+)\s+B/op)?(?:\s+([0-9.]+)\s+allocs/op)?') {
        $item = [ordered]@{
            package       = $currentPackage
            name          = $Matches[1]
            iterations    = [int64]$Matches[2]
            ns_per_op     = [double]$Matches[3]
            bytes_per_op  = $null
            allocs_per_op = $null
            raw           = $line
        }
        if ($Matches[4]) {
            $item.bytes_per_op = [double]$Matches[4]
        }
        if ($Matches[5]) {
            $item.allocs_per_op = [double]$Matches[5]
        }
        $benchmarkSamples += [pscustomobject]$item
    }
}

function Get-MedianNumber {
    param([object[]]$Values)

    $numbers = @($Values | Where-Object { $null -ne $_ } | ForEach-Object { [double]$_ } | Sort-Object)
    if ($numbers.Count -eq 0) {
        return $null
    }
    $middle = [int][math]::Floor($numbers.Count / 2)
    if ($numbers.Count % 2 -eq 1) {
        return [double]$numbers[$middle]
    }
    return [double](($numbers[$middle - 1] + $numbers[$middle]) / 2)
}

function New-AggregatedBenchmarkRecords {
    param([object[]]$Samples)

    $records = @()
    foreach ($group in @($Samples | Where-Object { $null -ne $_ } | Group-Object -Property package, name)) {
        $items = @($group.Group)
        if ($items.Count -eq 0) {
            continue
        }
        $first = $items[0]
        $nsValues = @($items | ForEach-Object { [double]$_.ns_per_op })
        $bytesValues = @($items | Where-Object { $null -ne $_.bytes_per_op } | ForEach-Object { [double]$_.bytes_per_op })
        $allocValues = @($items | Where-Object { $null -ne $_.allocs_per_op } | ForEach-Object { [double]$_.allocs_per_op })
        $nsMedian = Get-MedianNumber $nsValues
        if ($null -eq $nsMedian) {
            continue
        }
        $records += [pscustomobject][ordered]@{
            package            = ConvertTo-SafeText ([string]$first.package)
            name               = ConvertTo-SafeText ([string]$first.name)
            iterations         = [int64]($items | Measure-Object -Property iterations -Sum).Sum
            sample_count       = $items.Count
            aggregation        = if ($items.Count -gt 1) { "median" } else { "single" }
            ns_per_op          = [double]$nsMedian
            min_ns_per_op      = [double](@($nsValues | Sort-Object)[0])
            max_ns_per_op      = [double](@($nsValues | Sort-Object)[-1])
            bytes_per_op       = Get-MedianNumber $bytesValues
            allocs_per_op      = Get-MedianNumber $allocValues
            raw                = ConvertTo-SafeText ([string]$first.raw)
        }
    }
    return @($records | Sort-Object -Property package, name)
}

$benchmarks = @(New-AggregatedBenchmarkRecords @($benchmarkSamples))

$packageSummaries = @(
    $benchmarks |
        Group-Object -Property package |
        ForEach-Object {
            $items = @($_.Group)
            $slowest = @($items | Sort-Object -Property ns_per_op -Descending | Select-Object -First 1)[0]
            $packageName = if ([string]::IsNullOrWhiteSpace($_.Name)) { "unknown" } else { $_.Name }
            [pscustomobject][ordered]@{
                package           = $packageName
                benchmark_count   = $items.Count
                max_ns_per_op     = [double]$slowest.ns_per_op
                slowest_benchmark = $slowest.name
            }
        }
)

$slowestBenchmarks = @(
    $benchmarks |
        Sort-Object -Property ns_per_op -Descending |
        Select-Object -First 15 |
        ForEach-Object {
            [pscustomobject][ordered]@{
                package       = $_.package
                name          = $_.name
                ns_per_op     = $_.ns_per_op
                bytes_per_op  = $_.bytes_per_op
                allocs_per_op = $_.allocs_per_op
            }
        }
)

function Get-BenchmarkKey {
    param([object]$Item)

    if ($null -eq $Item) {
        return ""
    }
    $packageName = ConvertTo-SafeText ([string]$Item.package)
    $name = ConvertTo-SafeText ([string]$Item.name)
    if ([string]::IsNullOrWhiteSpace($name)) {
        return ""
    }
    return $packageName + "::" + $name
}

function New-PerfComparison {
    param(
        [object]$Baseline,
        [object[]]$CurrentBenchmarks,
        [string]$BaselinePath,
        [string]$ReadError,
        [double]$ThresholdPercent,
        [bool]$Disabled
    )

    $comparison = [ordered]@{
        enabled = -not $Disabled
        status = "skipped"
        failure_category = "not_applicable"
        baseline_path = ConvertTo-SafeText $BaselinePath
        baseline_generated_at = ""
        threshold_percent = $ThresholdPercent
        compared_count = 0
        missing_baseline_count = 0
        regression_count = 0
        improvement_count = 0
        regressions = @()
        improvements = @()
        reason = ""
    }

    if ($Disabled) {
        $comparison.reason = "comparison disabled"
        return [pscustomobject]$comparison
    }
    if ([string]::IsNullOrWhiteSpace($BaselinePath)) {
        $comparison.reason = "comparison path unavailable"
        return [pscustomobject]$comparison
    }
    if (-not [string]::IsNullOrWhiteSpace($ReadError)) {
        $comparison.failure_category = "validation_failed"
        $comparison.reason = "baseline read failed: $ReadError"
        return [pscustomobject]$comparison
    }
    if ($null -eq $Baseline) {
        $comparison.reason = "baseline missing"
        return [pscustomobject]$comparison
    }

    $comparison.baseline_generated_at = ConvertTo-SafeText ([string]$Baseline.generated_at)
    $baselineBenchmarks = @(New-AggregatedBenchmarkRecords @($Baseline.benchmarks))
    if ($baselineBenchmarks.Count -eq 0) {
        $comparison.reason = "baseline has no benchmarks"
        return [pscustomobject]$comparison
    }
    if (@($CurrentBenchmarks).Count -eq 0) {
        $comparison.failure_category = "validation_failed"
        $comparison.reason = "current run has no benchmarks"
        return [pscustomobject]$comparison
    }

    $baselineByKey = @{}
    foreach ($item in $baselineBenchmarks) {
        $key = Get-BenchmarkKey $item
        if ($key -eq "") {
            continue
        }
        $ns = [double]$item.ns_per_op
        if ($ns -gt 0) {
            $baselineByKey[$key] = $item
        }
    }

    $regressions = @()
    $improvements = @()
    foreach ($item in $CurrentBenchmarks) {
        $key = Get-BenchmarkKey $item
        if ($key -eq "" -or -not $baselineByKey.ContainsKey($key)) {
            $comparison.missing_baseline_count++
            continue
        }
        $previous = $baselineByKey[$key]
        $previousNs = [double]$previous.ns_per_op
        $currentNs = [double]$item.ns_per_op
        if ($previousNs -le 0 -or $currentNs -le 0) {
            continue
        }
        $comparison.compared_count++
        $deltaPercent = (($currentNs - $previousNs) / $previousNs) * 100
        $entry = [pscustomobject][ordered]@{
            package = ConvertTo-SafeText ([string]$item.package)
            name = ConvertTo-SafeText ([string]$item.name)
            baseline_ns_per_op = $previousNs
            current_ns_per_op = $currentNs
            delta_percent = [math]::Round($deltaPercent, 2)
        }
        if ($deltaPercent -ge $ThresholdPercent) {
            $regressions += $entry
        } elseif ($deltaPercent -le (-1 * $ThresholdPercent)) {
            $improvements += $entry
        }
    }

    $comparison.regressions = @($regressions | Sort-Object -Property delta_percent -Descending | Select-Object -First 15)
    $comparison.improvements = @($improvements | Sort-Object -Property delta_percent | Select-Object -First 15)
    $comparison.regression_count = @($regressions).Count
    $comparison.improvement_count = @($improvements).Count
    if ($comparison.regression_count -gt 0) {
        $comparison.status = "review"
        $comparison.failure_category = "performance_regression"
        $comparison.reason = "one or more benchmarks exceeded regression threshold"
    } else {
        $comparison.status = "pass"
        $comparison.failure_category = "none"
        $comparison.reason = "no benchmark exceeded regression threshold"
    }
    return [pscustomobject]$comparison
}

$comparison = New-PerfComparison -Baseline $baselineReport -CurrentBenchmarks @($benchmarks) -BaselinePath $baselineDisplayPath -ReadError $baselineReadError -ThresholdPercent $RegressionThresholdPercent -Disabled ([bool]$NoCompare)

$report = [ordered]@{
    schema_version = 1
    status = if ($exitCode -eq 0) { "pass" } else { "fail" }
    failure_category = if ($exitCode -eq 0) { "none" } else { "test_failed" }
    generated_at = $generatedAt.ToString("o")
    go_version = $goVersion
    os = $osDescription
    cpu = $cpuName
    bench_time = $BenchTime
    count = $Count
    command = "go " + ($goArgs -join " ")
    exit_code = $exitCode
    benchmark_count = @($benchmarks).Count
    benchmark_sample_count = @($benchmarkSamples).Count
    benchmark_aggregation = "median_by_package_and_name"
    package_summaries = $packageSummaries
    slowest_benchmarks = $slowestBenchmarks
    comparison = $comparison
    benchmarks = $benchmarks
    sensitive_policy = [ordered]@{
        stores_secret_value = $false
        stores_full_output  = $false
        stores_machine_profile = $true
        stores_baseline_content = $false
        output_inside_repo = $false
        output_git_ignored = $false
    }
}

if (-not [string]::IsNullOrWhiteSpace($OutputPath)) {
    $report.sensitive_policy.output_inside_repo = $outputInsideRepo
    $report.sensitive_policy.output_git_ignored = $outputInsideRepo
    $outputDir = Split-Path -Parent $outputFullPath
    if ($outputDir -ne "") {
        New-Item -ItemType Directory -Force -Path $outputDir | Out-Null
    }
    $report | ConvertTo-Json -Depth 8 | Set-Content -LiteralPath $outputFullPath -Encoding UTF8
    $displayPath = if ($outputInsideRepo) { Get-RelativeRepoPath $outputFullPath } else { $outputFullPath }
    Write-Host ""
    Write-Host ("perf-baseline:json " + (ConvertTo-SafeText $displayPath))
}

Write-Host ("perf-baseline:comparison status={0} regressions={1} improvements={2} compared={3} threshold_percent={4}" -f $comparison.status, $comparison.regression_count, $comparison.improvement_count, $comparison.compared_count, $comparison.threshold_percent)

if ($exitCode -ne 0) {
    exit $exitCode
}
