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
        return [System.IO.Path]::GetFullPath($Path)
    }
    return [System.IO.Path]::GetFullPath((Join-Path $repoRoot $Path))
}

function Test-PathInsideRepo {
    param([string]$Path)

    $root = [System.IO.Path]::GetFullPath($repoRoot.Path).TrimEnd('\', '/')
    $target = [System.IO.Path]::GetFullPath($Path).TrimEnd('\', '/')
    return $target.Equals($root, [System.StringComparison]::OrdinalIgnoreCase) -or
        $target.StartsWith($root + [System.IO.Path]::DirectorySeparatorChar, [System.StringComparison]::OrdinalIgnoreCase)
}

function Get-RelativeRepoPath {
    param([string]$Path)

    $rootUri = [System.Uri](([System.IO.Path]::GetFullPath($repoRoot.Path).TrimEnd('\', '/') + [System.IO.Path]::DirectorySeparatorChar))
    $targetUri = [System.Uri]([System.IO.Path]::GetFullPath($Path))
    return [System.Uri]::UnescapeDataString($rootUri.MakeRelativeUri($targetUri).ToString()).Replace("\", "/")
}

function Test-GitIgnored {
    param([string]$RelativePath)

    git check-ignore -q -- $RelativePath
    return $LASTEXITCODE -eq 0
}

function Assert-SafeOutputPath {
    param([string]$Path)

    if (-not (Test-PathInsideRepo $Path)) {
        return
    }

    $relativePath = Get-RelativeRepoPath $Path
    if (-not (Test-GitIgnored $relativePath)) {
        throw "OutputPath inside repository must be ignored by git: $(ConvertTo-SafeReportText $relativePath @() "[redacted]")"
    }
}

function Get-ReportStatusUrl {
    param([string]$Url)

    $uri = [System.Uri]$Url
    $builder = [System.UriBuilder]::new($uri.Scheme, $uri.Host, $uri.Port, "/api/status")
    return $builder.Uri.AbsoluteUri
}

function ConvertTo-SafeReportText {
    param(
        [string]$Text,
        [string[]]$SensitiveValues,
        [string]$Replacement
    )

    $safeText = $Text
    foreach ($value in ($SensitiveValues | Where-Object { -not [string]::IsNullOrWhiteSpace($_) } | Sort-Object Length -Descending)) {
        if ([string]::IsNullOrWhiteSpace($value)) {
            continue
        }
        $safeText = $safeText -replace [System.Text.RegularExpressions.Regex]::Escape($value), $Replacement
    }
    $safeText = $safeText -replace '(?i)(api[_-]?key|token|bearer|password|secret)\s*[:=]\s*[^,\s;''"]+', '$1=[redacted]'
    $safeText = $safeText -replace '(?i)bearer\s+[a-z0-9._~+/=-]+', 'Bearer [redacted]'
    $safeText = $safeText -replace '(?i)sk-[a-z0-9][a-z0-9_-]{7,}', 'sk-[redacted]'
    $safeText = $safeText -replace '(?i)github_pat_[a-z0-9_]{8,}', 'github_pat_[redacted]'
    $safeText = $safeText -replace '(?i)gh[pousr]_[a-z0-9_]{8,}', 'gh[redacted]'
    $safeText = $safeText -replace '(?i)ya29\.[a-z0-9._-]+', 'ya29.[redacted]'
    $safeText = $safeText -replace '(?i)xox[baprs]-[a-z0-9-]+', 'xox[redacted]'
    return $safeText
}

function Get-SafeDisplayPath {
    param([string]$Path)

    if (Test-PathInsideRepo $Path) {
        return ConvertTo-SafeReportText (Get-RelativeRepoPath $Path) @() "[redacted]"
    }
    return ConvertTo-SafeReportText $Path @() "[redacted]"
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
$reportStatusUrl = Get-ReportStatusUrl $statusUrl
Assert-SafeOutputPath $outputFullPath
$outputInsideRepo = Test-PathInsideRepo $outputFullPath
$outputGitIgnored = $false
if ($outputInsideRepo) {
    $outputGitIgnored = Test-GitIgnored (Get-RelativeRepoPath $outputFullPath)
}

Write-Step "status url: $reportStatusUrl"
Write-Step "duration: $DurationMinutes minute(s)"
Write-Step "interval: $IntervalSeconds second(s)"
if ($MaxSamples -gt 0) {
    Write-Step "max samples: $MaxSamples"
}
Write-Step ("output: " + (Get-SafeDisplayPath $outputFullPath))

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
        $safeError = ConvertTo-SafeReportText $_.Exception.Message @($Url, $baseUrl, $statusUrl) $reportStatusUrl
        $sample = [ordered]@{
            at = $now.ToString("o")
            error = $safeError
        }
        $samples.Add([pscustomobject]$sample)
        Write-Host "[process-health] sample $($samples.Count) failed: $safeError" -ForegroundColor Yellow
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
    status_url = $reportStatusUrl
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
    schema_version = 1
    summary = [pscustomobject]$summary
    samples = @($samples)
    sensitive_policy = [ordered]@{
        stores_secret_value = $false
        stores_full_output  = $false
        output_inside_repo  = $outputInsideRepo
        output_git_ignored  = $outputGitIgnored
    }
}

$outputDir = Split-Path -Parent $outputFullPath
if (-not [string]::IsNullOrWhiteSpace($outputDir)) {
    New-Item -ItemType Directory -Force -Path $outputDir | Out-Null
}
$result | ConvertTo-Json -Depth 8 | Set-Content -LiteralPath $outputFullPath -Encoding UTF8

Write-Step ("wrote: " + (Get-SafeDisplayPath $outputFullPath))
Write-Step ("summary: samples={0}, valid={1}, goroutine_delta={2}, heap_delta={3:n1}MB, error_delta={4}" -f $summary.sample_count, $summary.valid_sample_count, $summary.goroutine_delta, ($summary.heap_alloc_delta / 1MB), $summary.recent_error_count_delta)
