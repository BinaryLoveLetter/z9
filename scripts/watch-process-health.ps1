param(
    [string]$Url = "http://127.0.0.1:9876",
    [int]$DurationMinutes = 240,
    [int]$IntervalSeconds = 600,
    [int]$MaxSamples = 0,
    [string]$OutputPath = "",
    [switch]$CheckOnly
)

$ErrorActionPreference = "Stop"

$scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$repoRoot = Resolve-Path (Join-Path $scriptDir "..")

function Write-Step {
    param([string]$Message)
    Write-Host "[process-health] $Message"
}

function ConvertTo-AbsolutePath {
    param([string]$Path)
    if ([System.IO.Path]::IsPathRooted($Path)) {
        return $Path
    }
    return Join-Path $repoRoot $Path
}

function Get-Number {
    param($Value)
    if ($null -eq $Value) {
        return 0
    }
    return [double]$Value
}

if ($DurationMinutes -le 0) {
    throw "DurationMinutes must be greater than 0"
}
if ($IntervalSeconds -le 0) {
    throw "IntervalSeconds must be greater than 0"
}
if ($MaxSamples -lt 0) {
    throw "MaxSamples must be 0 or greater"
}
if ($Url -notmatch "^https?://") {
    throw "Url must start with http:// or https://"
}

$baseUrl = $Url.TrimEnd("/")
$statusUrl = "$baseUrl/api/status"

if ([string]::IsNullOrWhiteSpace($OutputPath)) {
    $stamp = Get-Date -Format "yyyyMMdd-HHmmss"
    $OutputPath = "tmp_process_health_$stamp.json"
}
$outputFullPath = ConvertTo-AbsolutePath $OutputPath

Write-Step "status url: $statusUrl"
Write-Step "duration: $DurationMinutes minute(s)"
Write-Step "interval: $IntervalSeconds second(s)"
if ($MaxSamples -gt 0) {
    Write-Step "max samples: $MaxSamples"
}
Write-Step "output: $outputFullPath"

if ($CheckOnly) {
    Write-Step "check only complete"
    exit 0
}

$startedAt = Get-Date
$deadline = $startedAt.AddMinutes($DurationMinutes)
$samples = [System.Collections.Generic.List[object]]::new()

while ((Get-Date) -lt $deadline) {
    $now = Get-Date
    try {
        $status = Invoke-RestMethod -Uri $statusUrl -Method Get -TimeoutSec 15
        $health = $status.process_health
        if ($null -eq $health) {
            throw "response does not include process_health"
        }

        $sample = [ordered]@{
            at = $now.ToString("o")
            uptime_seconds = [int64](Get-Number $health.uptime_seconds)
            goroutines = [int](Get-Number $health.goroutines)
            heap_alloc_bytes = [int64](Get-Number $health.heap_alloc_bytes)
            alloc_bytes = [int64](Get-Number $health.alloc_bytes)
            recent_error_count = [int](Get-Number $health.recent_error_count)
            history_count = [int](Get-Number $health.history_count)
            goroutine_delta = [int](Get-Number $health.goroutine_delta)
            heap_alloc_delta = [int64](Get-Number $health.heap_alloc_delta)
            status = [string]$health.status
            trend_summary = [string]$health.trend_summary
        }
        $samples.Add([pscustomobject]$sample)
        Write-Step ("sample {0}: uptime={1}s goroutines={2} heap={3:n1}MB errors={4}" -f $samples.Count, $sample.uptime_seconds, $sample.goroutines, ($sample.heap_alloc_bytes / 1MB), $sample.recent_error_count)
    } catch {
        $sample = [ordered]@{
            at = $now.ToString("o")
            error = $_.Exception.Message
        }
        $samples.Add([pscustomobject]$sample)
        Write-Host "[process-health] sample $($samples.Count) failed: $($_.Exception.Message)" -ForegroundColor Yellow
    }

    if ($MaxSamples -gt 0 -and $samples.Count -ge $MaxSamples) {
        break
    }
    if ((Get-Date).AddSeconds($IntervalSeconds) -ge $deadline) {
        break
    }
    Start-Sleep -Seconds $IntervalSeconds
}

$validSamples = @($samples | Where-Object { $null -eq $_.error })
$first = $validSamples | Select-Object -First 1
$last = $validSamples | Select-Object -Last 1
$summary = [ordered]@{
    started_at = $startedAt.ToString("o")
    finished_at = (Get-Date).ToString("o")
    status_url = $statusUrl
    requested_duration_minutes = $DurationMinutes
    interval_seconds = $IntervalSeconds
    sample_count = $samples.Count
    valid_sample_count = $validSamples.Count
    error_sample_count = $samples.Count - $validSamples.Count
    goroutine_delta = if ($first -and $last) { [int]$last.goroutines - [int]$first.goroutines } else { 0 }
    heap_alloc_delta = if ($first -and $last) { [int64]$last.heap_alloc_bytes - [int64]$first.heap_alloc_bytes } else { 0 }
    recent_error_count_delta = if ($first -and $last) { [int]$last.recent_error_count - [int]$first.recent_error_count } else { 0 }
}

$result = [ordered]@{
    summary = [pscustomobject]$summary
    samples = @($samples)
}

$outputDir = Split-Path -Parent $outputFullPath
if (-not [string]::IsNullOrWhiteSpace($outputDir)) {
    New-Item -ItemType Directory -Force -Path $outputDir | Out-Null
}
$result | ConvertTo-Json -Depth 8 | Set-Content -LiteralPath $outputFullPath -Encoding UTF8

Write-Step "wrote: $outputFullPath"
Write-Step ("summary: samples={0}, valid={1}, goroutine_delta={2}, heap_delta={3:n1}MB, error_delta={4}" -f $summary.sample_count, $summary.valid_sample_count, $summary.goroutine_delta, ($summary.heap_alloc_delta / 1MB), $summary.recent_error_count_delta)
