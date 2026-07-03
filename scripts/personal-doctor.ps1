param(
    [switch]$Json,
    [string]$OutputPath = "",
    [string[]]$Ports = @("9876"),
    [int]$ReuseHealthReportsSeconds = 0
)

$ErrorActionPreference = "Stop"

$scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$repoRoot = Resolve-Path (Join-Path $scriptDir "..")
$script:RepoRootFullPath = [System.IO.Path]::GetFullPath($repoRoot.Path).TrimEnd('\', '/')
$script:RepoRootPrefix = $script:RepoRootFullPath + [System.IO.Path]::DirectorySeparatorChar
$script:DoctorStopwatch = [System.Diagnostics.Stopwatch]::StartNew()
$script:LastCheckElapsedMs = 0
$script:GitIgnoreCache = @{}
$script:GitIgnoreVerifiedFalse = @{}
$script:DoctorCommandInfoCache = @{}
$script:ParallelHealthReportRefreshSources = @{}

function New-Check {
    param(
        [string]$Id,
        [string]$Status,
        [string]$Message,
        [string]$Detail = "",
        [int64]$ElapsedMs = 0,
        [int64]$DurationMs = 0
    )
    [pscustomobject]@{
        id = $Id
        status = $Status
        message = ConvertTo-SafeText $Message
        detail = ConvertTo-SafeText $Detail
        duration_ms = $DurationMs
        elapsed_ms = $ElapsedMs
    }
}

function Add-Check {
    param(
        [System.Collections.Generic.List[object]]$Checks,
        [string]$Id,
        [string]$Status,
        [string]$Message,
        [string]$Detail = ""
    )
    $elapsedMs = [int64]$script:DoctorStopwatch.ElapsedMilliseconds
    $durationMs = $elapsedMs - [int64]$script:LastCheckElapsedMs
    if ($durationMs -lt 0) {
        $durationMs = 0
    }
    $script:LastCheckElapsedMs = $elapsedMs
    $Checks.Add((New-Check $Id $Status $Message $Detail $elapsedMs $durationMs)) | Out-Null
}

function Test-CommandAvailable {
    param([string]$Name)
    return $null -ne (Get-CommandInfo $Name)
}

function Get-CommandInfo {
    param([string]$Name)

    if ([string]::IsNullOrWhiteSpace($Name)) {
        return $null
    }
    if ($script:DoctorCommandInfoCache.ContainsKey($Name)) {
        return $script:DoctorCommandInfoCache[$Name]
    }

    $commandInfo = @(Get-Command $Name -ErrorAction SilentlyContinue | Select-Object -First 1)
    $result = if ($commandInfo.Count -gt 0 -and $null -ne $commandInfo[0]) { $commandInfo[0] } else { $null }
    $script:DoctorCommandInfoCache[$Name] = $result
    return $result
}

function Invoke-TextCommand {
    param(
        [string]$FilePath,
        [string[]]$Arguments
    )

    $previousErrorActionPreference = $ErrorActionPreference
    try {
        $ErrorActionPreference = "Continue"
        $output = & $FilePath @Arguments 2>&1
        $exitCode = $LASTEXITCODE
    } finally {
        $ErrorActionPreference = $previousErrorActionPreference
    }
    $matchOutput = ($output -join "`n").Trim()
    return [pscustomobject]@{
        exit_code = $exitCode
        output = ConvertTo-SafeText ((($output | Select-Object -First 12) -join "`n").Trim())
        match_output = ConvertTo-SafeText -Text $matchOutput -MaxLength 0
    }
}

function Format-ProcessArgument {
    param([string]$Value)

    if ([string]::IsNullOrEmpty($Value)) {
        return '""'
    }
    if ($Value -match '^[A-Za-z0-9_./:\\-]+$') {
        return $Value
    }
    return '"' + ($Value -replace '"', '\"') + '"'
}

function Join-ProcessArguments {
    param([string[]]$Arguments)

    return (($Arguments | ForEach-Object { Format-ProcessArgument ([string]$_) }) -join " ")
}

function Start-HealthReportRefreshProcess {
    param(
        [string]$Name,
        [string]$ScriptPath,
        [string]$OutputPath
    )

    $startInfo = [System.Diagnostics.ProcessStartInfo]::new()
    $startInfo.FileName = "powershell"
    $startInfo.Arguments = Join-ProcessArguments @("-NoProfile", "-ExecutionPolicy", "Bypass", "-File", $ScriptPath, "-Json", "-OutputPath", $OutputPath)
    $startInfo.WorkingDirectory = $repoRoot.Path
    $startInfo.UseShellExecute = $false
    $startInfo.RedirectStandardOutput = $true
    $startInfo.RedirectStandardError = $true
    $startInfo.CreateNoWindow = $true
    $process = [System.Diagnostics.Process]::Start($startInfo)

    [pscustomobject]@{
        name        = $Name
        output_path = $OutputPath
        process     = $process
        stopwatch   = [System.Diagnostics.Stopwatch]::StartNew()
    }
}

function Start-StaleHealthReportRefreshes {
    param([object[]]$Reports)

    if ($ReuseHealthReportsSeconds -le 0) {
        return @()
    }

    $jobs = [System.Collections.Generic.List[object]]::new()
    foreach ($report in @($Reports)) {
        if ($null -eq $report) {
            continue
        }
        $name = [string]$report.name
        $scriptPath = [string]$report.script
        $outputPath = [string]$report.output
        if ([string]::IsNullOrWhiteSpace($name) -or
            [string]::IsNullOrWhiteSpace($scriptPath) -or
            [string]::IsNullOrWhiteSpace($outputPath) -or
            -not (Test-Path $scriptPath -PathType Leaf) -or
            (Test-FreshReport $outputPath $ReuseHealthReportsSeconds)) {
            continue
        }

        try {
            Assert-SafeReportPath (Resolve-DoctorReportPath $outputPath)
            $jobs.Add((Start-HealthReportRefreshProcess $name $scriptPath $outputPath)) | Out-Null
        } catch {
            # Leave the existing sequential fallback to report the concrete failure.
        }
    }

    return @($jobs)
}

function Complete-HealthReportRefreshes {
    param([object[]]$Jobs)

    $results = [System.Collections.Generic.List[object]]::new()
    foreach ($job in @($jobs)) {
        try {
            $process = $job.process
            $null = $process.StandardOutput.ReadToEnd()
            $null = $process.StandardError.ReadToEnd()
            $process.WaitForExit()
            $job.stopwatch.Stop()
            if ($process.ExitCode -eq 0 -and (Test-FreshReport ([string]$job.output_path) $ReuseHealthReportsSeconds)) {
                $script:ParallelHealthReportRefreshSources[[string]$job.name] = [ordered]@{
                    source      = "refreshed_parallel"
                    duration_ms = [int64]$job.stopwatch.ElapsedMilliseconds
                }
                $results.Add([ordered]@{
                    name        = ConvertTo-SafeText ([string]$job.name)
                    status      = "refreshed_parallel"
                    duration_ms = [int64]$job.stopwatch.ElapsedMilliseconds
                }) | Out-Null
            } else {
                $results.Add([ordered]@{
                    name        = ConvertTo-SafeText ([string]$job.name)
                    status      = "fallback"
                    duration_ms = [int64]$job.stopwatch.ElapsedMilliseconds
                }) | Out-Null
            }
        } catch {
            $durationMs = 0
            if ($null -ne $job.stopwatch) {
                $job.stopwatch.Stop()
                $durationMs = [int64]$job.stopwatch.ElapsedMilliseconds
            }
            $results.Add([ordered]@{
                name        = ConvertTo-SafeText ([string]$job.name)
                status      = "fallback"
                duration_ms = $durationMs
            }) | Out-Null
            # Sequential fallback below still handles missing or stale reports.
        } finally {
            if ($null -ne $job.process) {
                $job.process.Dispose()
            }
        }
    }
    return @($results)
}

function Invoke-StaleHealthReportRefreshes {
    param([object[]]$Reports)

    $jobs = @(Start-StaleHealthReportRefreshes $Reports)
    return @(Complete-HealthReportRefreshes $jobs)
}

function Format-HealthReportRefreshDetail {
    param(
        [object[]]$Results,
        [int]$ReuseWindowSeconds
    )

    $attempted = @($Results).Count
    if ($attempted -eq 0) {
        return "reuse_window_seconds=$ReuseWindowSeconds attempted=0"
    }

    $refreshed = 0
    $fallback = 0
    $parts = [System.Collections.Generic.List[string]]::new()
    foreach ($result in @($Results)) {
        $status = [string]$result.status
        if ($status -eq "refreshed_parallel") {
            $refreshed++
        } else {
            $fallback++
        }
        $parts.Add(("{0}:{1}:{2}ms" -f (ConvertTo-SafeText ([string]$result.name)), (ConvertTo-SafeText $status), [int64]$result.duration_ms)) | Out-Null
    }
    return "reuse_window_seconds=$ReuseWindowSeconds attempted=$attempted refreshed_parallel=$refreshed fallback=$fallback " + ([string]::Join(",", $parts.ToArray()))
}

function Get-HealthReportSource {
    param(
        [string]$Name,
        [string]$DefaultSource
    )

    if ($script:ParallelHealthReportRefreshSources.ContainsKey($Name)) {
        return [string]$script:ParallelHealthReportRefreshSources[$Name].source
    }
    return $DefaultSource
}

function Get-GitList {
    param([string[]]$Arguments)
    $output = & git @Arguments
    if ($LASTEXITCODE -ne 0) {
        throw "git $($Arguments -join ' ') failed with exit code $LASTEXITCODE"
    }
    return @($output | Where-Object { $_ })
}

function Test-TrackedPathMatchesPattern {
    param(
        [string]$Path,
        [string]$Pattern
    )

    $normalizedPath = ([string]$Path).Replace("\", "/")
    $normalizedPattern = ([string]$Pattern).Replace("\", "/")
    if ([string]::IsNullOrWhiteSpace($normalizedPath) -or [string]::IsNullOrWhiteSpace($normalizedPattern)) {
        return $false
    }
    if ($normalizedPattern.IndexOfAny([char[]]@("*", "?", "[")) -ge 0) {
        return $normalizedPath -like $normalizedPattern
    }
    return $normalizedPath.Equals($normalizedPattern, [System.StringComparison]::OrdinalIgnoreCase) -or
        $normalizedPath.StartsWith($normalizedPattern.TrimEnd("/") + "/", [System.StringComparison]::OrdinalIgnoreCase)
}

function Select-TrackedPathsByPatterns {
    param(
        [string[]]$Paths,
        [string[]]$Patterns
    )

    $matches = [System.Collections.Generic.List[string]]::new()
    foreach ($path in @($Paths)) {
        foreach ($pattern in @($Patterns)) {
            if (Test-TrackedPathMatchesPattern $path $pattern) {
                $matches.Add([string]$path) | Out-Null
                break
            }
        }
    }
    return @($matches.ToArray() | Sort-Object -Unique)
}

function Test-GitIgnored {
    param([string]$Path)
    $normalizedPath = $Path.Replace("\", "/")
    if ($script:GitIgnoreCache.ContainsKey($normalizedPath)) {
        if ([bool]$script:GitIgnoreCache[$normalizedPath]) {
            return $true
        }
        if ($script:GitIgnoreVerifiedFalse.ContainsKey($normalizedPath)) {
            return $false
        }
    }
    git check-ignore -q -- $Path
    $isIgnored = $LASTEXITCODE -eq 0
    $script:GitIgnoreCache[$normalizedPath] = $isIgnored
    if ($isIgnored) {
        $script:GitIgnoreVerifiedFalse.Remove($normalizedPath)
    } else {
        $script:GitIgnoreVerifiedFalse[$normalizedPath] = $true
    }
    return $isIgnored
}

function Initialize-GitIgnoreCache {
    param([string[]]$Paths)

    $normalizedPaths = @($Paths |
        Where-Object { -not [string]::IsNullOrWhiteSpace($_) } |
        ForEach-Object { $_.Replace("\", "/") } |
        Sort-Object -Unique)
    if ($normalizedPaths.Count -eq 0) {
        return
    }

    $startInfo = [System.Diagnostics.ProcessStartInfo]::new()
    $startInfo.FileName = "git"
    $startInfo.Arguments = "check-ignore --stdin"
    $startInfo.WorkingDirectory = $repoRoot.Path
    $startInfo.UseShellExecute = $false
    $startInfo.RedirectStandardInput = $true
    $startInfo.RedirectStandardOutput = $true
    $startInfo.RedirectStandardError = $true
    $startInfo.CreateNoWindow = $true
    $process = $null
    try {
        $process = [System.Diagnostics.Process]::Start($startInfo)
        $process.StandardInput.NewLine = "`n"
        foreach ($path in $normalizedPaths) {
            $process.StandardInput.WriteLine($path)
        }
        $process.StandardInput.Close()
        $output = $process.StandardOutput.ReadToEnd()
        $null = $process.StandardError.ReadToEnd()
        $process.WaitForExit()
        if ($process.ExitCode -ne 0 -and $process.ExitCode -ne 1) {
            return
        }
        foreach ($path in $normalizedPaths) {
            $script:GitIgnoreCache[$path] = $false
            $script:GitIgnoreVerifiedFalse.Remove($path)
        }
        $ignoredPaths = @($output -split '\r?\n' | Where-Object { -not [string]::IsNullOrWhiteSpace($_) })
        foreach ($path in $ignoredPaths) {
            $normalized = ([string]$path).Replace("\", "/")
            if (-not [string]::IsNullOrWhiteSpace($normalized)) {
                $script:GitIgnoreCache[$normalized] = $true
                $script:GitIgnoreVerifiedFalse.Remove($normalized)
            }
        }
    } finally {
        if ($null -ne $process) {
            $process.Dispose()
        }
    }
}

function Test-PathInsideRepo {
    param([string]$Path)

    $target = [System.IO.Path]::GetFullPath($Path).TrimEnd('\', '/')
    return $target.Equals($script:RepoRootFullPath, [System.StringComparison]::OrdinalIgnoreCase) -or
        $target.StartsWith($script:RepoRootPrefix, [System.StringComparison]::OrdinalIgnoreCase)
}

function Get-RelativeRepoPath {
    param([string]$Path)

    $target = [System.IO.Path]::GetFullPath($Path)
    if ($target.Equals($script:RepoRootFullPath, [System.StringComparison]::OrdinalIgnoreCase)) {
        return ""
    }
    if ($target.StartsWith($script:RepoRootPrefix, [System.StringComparison]::OrdinalIgnoreCase)) {
        return $target.Substring($script:RepoRootPrefix.Length).Replace("\", "/")
    }

    $rootUri = [System.Uri]($script:RepoRootPrefix)
    $targetUri = [System.Uri]($target)
    return [System.Uri]::UnescapeDataString($rootUri.MakeRelativeUri($targetUri).ToString()).Replace("\", "/")
}

function ConvertTo-SafeText {
    param(
        [string]$Text,
        [int]$MaxLength = 240
    )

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
    if ($MaxLength -gt 0 -and $safe.Length -gt $MaxLength) {
        return $safe.Substring(0, $MaxLength) + "..."
    }
    return $safe
}

function Read-Utf8JsonFile {
    param([string]$Path)

    $jsonText = [System.IO.File]::ReadAllText($Path, [System.Text.Encoding]::UTF8)
    return $jsonText | ConvertFrom-Json
}

function Read-Utf8Text {
    param([string]$Path)

    return [System.IO.File]::ReadAllText($Path, [System.Text.Encoding]::UTF8)
}

function Test-LocalWorkflowRunnerCatalog {
    param([string]$Path)

    $absolutePath = Resolve-DoctorReportPath $Path
    $tokens = $null
    $parseErrors = $null
    [System.Management.Automation.Language.Parser]::ParseFile($absolutePath, [ref]$tokens, [ref]$parseErrors) | Out-Null
    if ($null -ne $parseErrors -and $parseErrors.Count -gt 0) {
        return [pscustomobject]@{
            exit_code    = 1
            output       = ConvertTo-SafeText "workflow runner parse failed: $($parseErrors[0].Message)"
            match_output = ""
        }
    }

    $sourceText = Read-Utf8Text $absolutePath
    $requiredWorkflows = @(
        "agent-context",
        "change-gate",
        "quick-check",
        "security-boundary",
        "maintenance-health",
        "race-check",
        "performance-baseline",
        "provider-connection",
        "provider-models",
        "worktree-review",
        "session-snapshot",
        "session-revert-plan",
        "acp-readonly-capabilities",
        "wake-summary"
    )

    $missing = [System.Collections.Generic.List[string]]::new()
    if ($sourceText -notmatch "function\s+Get-LocalWorkflows" -or
        $sourceText -notmatch "function\s+Write-WorkflowList" -or
        $sourceText -notmatch "local-workflow:list") {
        $missing.Add("workflow-list-functions") | Out-Null
    }
    foreach ($workflowName in $requiredWorkflows) {
        $workflowPattern = '(?m)^\s*"' + [regex]::Escape($workflowName) + '"\s*='
        if ($sourceText -notmatch $workflowPattern) {
            $missing.Add($workflowName) | Out-Null
        }
    }

    if ($missing.Count -gt 0) {
        return [pscustomobject]@{
            exit_code    = 1
            output       = ConvertTo-SafeText ("workflow runner missing catalog marker(s): " + ($missing -join ", "))
            match_output = ""
        }
    }

    $catalogText = "local-workflow:list`n" + (($requiredWorkflows | ForEach-Object { " - $_" }) -join "`n")
    return [pscustomobject]@{
        exit_code    = 0
        output       = ConvertTo-SafeText $catalogText
        match_output = ConvertTo-SafeText -Text $catalogText -MaxLength 0
    }
}

function Assert-SafeReportPath {
    param([string]$Path)

    if (-not (Test-PathInsideRepo $Path)) {
        return
    }

    $relativePath = Get-RelativeRepoPath $Path
    if (-not (Test-GitIgnored $relativePath)) {
        throw "OutputPath inside repository must be ignored by git: $(ConvertTo-SafeText $relativePath)"
    }
}

function Get-SummaryReportPath {
    param([string]$Path)

    if ([string]::IsNullOrWhiteSpace($Path)) {
        return ""
    }
    $fullPath = [System.IO.Path]::GetFullPath($Path)
    $directory = Split-Path -Parent $fullPath
    $fileName = [System.IO.Path]::GetFileNameWithoutExtension($fullPath)
    $extension = [System.IO.Path]::GetExtension($fullPath)
    if ([string]::IsNullOrWhiteSpace($extension)) {
        $extension = ".json"
    }
    return [System.IO.Path]::Combine($directory, ($fileName + "-summary" + $extension))
}

function ConvertTo-CheckSummary {
    param([object]$Check)

    [ordered]@{
        id          = [string]$Check.id
        status      = [string]$Check.status
        message     = ConvertTo-SafeText ([string]$Check.message)
        detail      = ConvertTo-SafeText ([string]$Check.detail)
        duration_ms = [int64]$Check.duration_ms
        elapsed_ms  = [int64]$Check.elapsed_ms
    }
}

function Test-FreshReport {
    param(
        [string]$Path,
        [int]$MaxAgeSeconds
    )

    if ($MaxAgeSeconds -le 0 -or -not [System.IO.File]::Exists($Path)) {
        return $false
    }
    $age = (Get-Date) - ([System.IO.FileInfo]::new($Path)).LastWriteTime
    return $age.TotalSeconds -le $MaxAgeSeconds
}

function Get-ReportAgeSeconds {
    param([string]$Path)

    if (-not [System.IO.File]::Exists($Path)) {
        return -1
    }
    $age = (Get-Date) - ([System.IO.FileInfo]::new($Path)).LastWriteTime
    return [int][Math]::Max(0, [Math]::Round($age.TotalSeconds))
}

function Resolve-DoctorReportPath {
    param([string]$Path)

    if ([string]::IsNullOrWhiteSpace($Path)) {
        return ""
    }
    if ([System.IO.Path]::IsPathRooted($Path)) {
        return [System.IO.Path]::GetFullPath($Path)
    }
    return [System.IO.Path]::GetFullPath((Join-Path $repoRoot $Path))
}

function Test-KnownIgnoredDoctorReportPath {
    param([string]$Path)

    if ([string]::IsNullOrWhiteSpace($Path)) {
        return $false
    }
    $normalizedPath = $Path.Replace("\", "/")
    while ($normalizedPath.StartsWith("./", [System.StringComparison]::Ordinal)) {
        $normalizedPath = $normalizedPath.Substring(2)
    }
    return $normalizedPath.StartsWith(".alaric/", [System.StringComparison]::OrdinalIgnoreCase)
}

function Read-PreviousDoctorReport {
    param([string]$Path)

    if ($ReuseHealthReportsSeconds -le 0 -or [string]::IsNullOrWhiteSpace($Path)) {
        return $null
    }
    if (-not (Test-PathInsideRepo $Path)) {
        return $null
    }
    $relativePath = Get-RelativeRepoPath $Path
    $summaryPath = Get-SummaryReportPath $Path
    $summaryRelativePath = if ([string]::IsNullOrWhiteSpace($summaryPath) -or -not (Test-PathInsideRepo $summaryPath)) { "" } else { Get-RelativeRepoPath $summaryPath }
    $relativePathKnownIgnored = Test-KnownIgnoredDoctorReportPath $relativePath
    $summaryRelativePathKnownIgnored = Test-KnownIgnoredDoctorReportPath $summaryRelativePath
    if (-not ($relativePathKnownIgnored -and ([string]::IsNullOrWhiteSpace($summaryRelativePath) -or $summaryRelativePathKnownIgnored))) {
        Initialize-GitIgnoreCache @($relativePath, $summaryRelativePath)
    }
    if (-not ($relativePathKnownIgnored -or (Test-GitIgnored $relativePath))) {
        return $null
    }
    if (-not (Test-FreshReport $Path $ReuseHealthReportsSeconds)) {
        return $null
    }
    if (-not [string]::IsNullOrWhiteSpace($summaryPath) -and
        -not [string]::IsNullOrWhiteSpace($summaryRelativePath) -and
        ($summaryRelativePathKnownIgnored -or (Test-GitIgnored $summaryRelativePath)) -and
        (Test-FreshReport $summaryPath $ReuseHealthReportsSeconds)) {
        try {
            $summaryReport = Read-Utf8JsonFile $summaryPath
            if ($summaryReport.schema_version -eq 1 -and
                [string]$summaryReport.summary_of -eq $relativePath -and
                $null -ne $summaryReport.generated_at -and
                $null -ne $summaryReport.reusable_checks -and
                $summaryReport.sensitive_policy.stores_secret_value -eq $false -and
                $summaryReport.sensitive_policy.stores_full_output -eq $false) {
                return [pscustomobject]@{
                    summary = [pscustomobject]@{
                        generated_at = [string]$summaryReport.generated_at
                    }
                    checks  = @($summaryReport.reusable_checks)
                }
            }
        } catch {
            # Fall back to the full report when the compact sidecar is stale or from an older schema.
        }
    }
    try {
        return Read-Utf8JsonFile $Path
    } catch {
        return $null
    }
}

function Get-ReusablePreviousDoctorCheck {
    param(
        [object]$Report,
        [string]$CheckId,
        [string]$DependencyPath
    )

    if ($null -eq $Report) {
        return $null
    }
    $check = @($Report.checks | Where-Object { [string]$_.id -eq $CheckId } | Select-Object -First 1)
    if ($check.Count -eq 0 -or [string]$check[0].status -ne "pass") {
        return $null
    }
    try {
        $generatedAt = [datetime]::Parse([string]$Report.summary.generated_at)
        $dependencyAbsolute = Resolve-DoctorReportPath $DependencyPath
        if ([string]::IsNullOrWhiteSpace($dependencyAbsolute) -or -not [System.IO.File]::Exists($dependencyAbsolute)) {
            return $null
        }
        $dependencyModifiedAt = ([System.IO.FileInfo]::new($dependencyAbsolute)).LastWriteTime
        if ($dependencyModifiedAt -gt $generatedAt) {
            return $null
        }
        return $check[0]
    } catch {
        return $null
    }
}

function Get-CommandIdentityFingerprint {
    param(
        [string]$Name,
        [object]$CommandInfo
    )

    if ($null -eq $CommandInfo) {
        return ""
    }

    $source = [string]$CommandInfo.Source
    $path = [string]$CommandInfo.Path
    if ([string]::IsNullOrWhiteSpace($path)) {
        $path = $source
    }

    $modifiedTicks = 0
    $length = 0
    if (-not [string]::IsNullOrWhiteSpace($path) -and [System.IO.File]::Exists($path)) {
        $item = [System.IO.FileInfo]::new($path)
        $modifiedTicks = [int64]$item.LastWriteTimeUtc.Ticks
        $length = [int64]$item.Length
    }

    $identityText = "name=$Name`nsource=$source`npath=$path`nmodified_ticks=$modifiedTicks`nlength=$length"
    $bytes = [System.Text.Encoding]::UTF8.GetBytes($identityText)
    $hashBytes = [System.Security.Cryptography.SHA256]::Create().ComputeHash($bytes)
    return [System.BitConverter]::ToString($hashBytes).Replace("-", "").ToLowerInvariant()
}

function Get-DoctorStatePathLine {
    param([string]$Path)

    $absolutePath = Resolve-DoctorReportPath $Path
    $relativePath = if (Test-PathInsideRepo $absolutePath) { Get-RelativeRepoPath $absolutePath } else { ConvertTo-SafeText $Path 0 }
    if ([System.IO.File]::Exists($absolutePath)) {
        $item = [System.IO.FileInfo]::new($absolutePath)
        return "path`t$relativePath`tfile`t$([int64]$item.Length)`t$([int64]$item.LastWriteTimeUtc.Ticks)"
    }
    if ([System.IO.Directory]::Exists($absolutePath)) {
        $item = [System.IO.DirectoryInfo]::new($absolutePath)
        return "path`t$relativePath`tdirectory`t0`t$([int64]$item.LastWriteTimeUtc.Ticks)"
    }
    return "path`t$relativePath`tmissing`t0`t0"
}

function Get-DoctorStateFingerprint {
    param(
        [string]$Branch,
        [string]$Upstream,
        [string]$UpstreamCounts,
        [string[]]$StatusLines
    )

    $parts = [System.Collections.Generic.List[string]]::new()
    $parts.Add("algorithm=sha256:doctor-state-v1") | Out-Null
    $parts.Add("branch=$Branch") | Out-Null
    $parts.Add("upstream=$Upstream") | Out-Null
    $parts.Add("upstream_counts=$UpstreamCounts") | Out-Null
    $parts.Add("status") | Out-Null
    foreach ($line in @($StatusLines)) {
        $parts.Add([string]$line) | Out-Null
    }
    $parts.Add("paths") | Out-Null
    foreach ($path in @(
            "scripts/personal-doctor.ps1",
            "scripts/run-local-workflow.ps1",
            "scripts/check-local-config.ps1",
            "scripts/check-local-upgrade.ps1",
            "scripts/check-go-race-env.ps1",
            ".alaric/config/latest.json",
            ".alaric/upgrade/latest.json",
            ".alaric/race/latest.json",
            "frontend/package.json",
            "frontend/node_modules"
        )) {
        $parts.Add((Get-DoctorStatePathLine $path)) | Out-Null
    }
    $parts.Add("commands") | Out-Null
    foreach ($command in @("git", "go", "node", "npm", "powershell")) {
        $parts.Add("command`t$command`t$(Get-CommandIdentityFingerprint $command (Get-CommandInfo $command))") | Out-Null
    }

    $identityText = (@($parts.ToArray()) -join "`n")
    $bytes = [System.Text.Encoding]::UTF8.GetBytes($identityText)
    $sha256 = [System.Security.Cryptography.SHA256]::Create()
    try {
        $hashBytes = $sha256.ComputeHash($bytes)
        return [System.BitConverter]::ToString($hashBytes).Replace("-", "").ToLowerInvariant()
    } finally {
        $sha256.Dispose()
    }
}

function Get-DoctorCheckDetailField {
    param(
        [string]$Detail,
        [string]$Name
    )

    if ([string]::IsNullOrWhiteSpace($Detail) -or [string]::IsNullOrWhiteSpace($Name)) {
        return ""
    }
    $pattern = "(^|\s)" + [regex]::Escape($Name) + "=([^\s]+)"
    $match = [regex]::Match($Detail, $pattern)
    if (-not $match.Success) {
        return ""
    }
    return [string]$match.Groups[$match.Groups.Count - 1].Value
}

function Format-ReusedDoctorCheckDetail {
    param(
        [string]$Detail,
        [int]$AgeSeconds
    )

    $normalized = [string]$Detail
    $normalized = [regex]::Replace($normalized, "\s+source=reused\b", "")
    $normalized = [regex]::Replace($normalized, "\s+age_seconds=\d+\b", "")
    $normalized = $normalized.Trim()
    if ([string]::IsNullOrWhiteSpace($normalized)) {
        return "source=reused age_seconds=$AgeSeconds"
    }
    return "$normalized source=reused age_seconds=$AgeSeconds"
}

function Get-ReusablePreviousToolCheck {
    param(
        [object]$Report,
        [string]$CommandName,
        [string]$Identity
    )

    if ($null -eq $Report -or [string]::IsNullOrWhiteSpace($Identity)) {
        return $null
    }
    $checkId = "tool.$CommandName"
    $check = @($Report.checks | Where-Object { [string]$_.id -eq $checkId } | Select-Object -First 1)
    if ($check.Count -eq 0 -or [string]$check[0].status -ne "pass") {
        return $null
    }
    $previousIdentity = Get-DoctorCheckDetailField ([string]$check[0].detail) "identity"
    if ($previousIdentity -ne $Identity) {
        return $null
    }
    return $check[0]
}

function ConvertTo-RaceRunHealthSummary {
    param([object]$RaceRun)

    if ($null -eq $RaceRun) {
        return $null
    }

    $exitCode = $null
    if ($null -ne $RaceRun.exit_code) {
        $exitCode = [int]$RaceRun.exit_code
    }
    $exists = $true
    $existsProperty = $RaceRun.PSObject.Properties["exists"]
    if ($null -ne $existsProperty -and $null -ne $existsProperty.Value) {
        $exists = [bool]$existsProperty.Value
    }

    [ordered]@{
        exists             = $exists
        executed           = [bool]$RaceRun.executed
        status             = ConvertTo-SafeText ([string]$RaceRun.status)
        exit_code          = $exitCode
        duration_ms        = [int64]$RaceRun.duration_ms
        stores_full_output = [bool]$RaceRun.stores_full_output
        command            = ConvertTo-SafeText ([string]$RaceRun.command)
        packages           = @(@($RaceRun.packages) | Select-Object -First 8 | ForEach-Object { ConvertTo-SafeText ([string]$_) })
        recorded_at        = ConvertTo-SafeText ([string]$RaceRun.recorded_at)
    }
}

function New-HealthReportSummary {
    param(
        [string]$Name,
        [string]$Path,
        [string]$Source,
        [int]$AgeSeconds,
        [object]$Report = $null,
        [string]$Status = "",
        [string]$FailureCategory = "none"
    )

    $resolvedStatus = $Status
    if ([string]::IsNullOrWhiteSpace($resolvedStatus) -and $null -ne $Report) {
        $resolvedStatus = [string]$Report.status
    }
    if ([string]::IsNullOrWhiteSpace($resolvedStatus)) {
        $resolvedStatus = "unknown"
    }

    $summary = [ordered]@{
        name             = ConvertTo-SafeText $Name
        path             = ConvertTo-SafeText $Path
        status           = ConvertTo-SafeText $resolvedStatus
        source           = ConvertTo-SafeText $Source
        age_seconds      = [int]$AgeSeconds
        pass_count       = [int]($Report.pass_count)
        review_count     = [int]($Report.review_count)
        block_count      = [int]($Report.block_count)
        failure_category = ConvertTo-SafeText $FailureCategory
        reason           = ConvertTo-SafeText ([string]($Report.reason))
        hints            = @(@($Report.hints) | Select-Object -First 5 | ForEach-Object { ConvertTo-SafeText ([string]$_) })
        next_actions     = @(@($Report.next_actions) | Select-Object -First 5 | ForEach-Object {
                [ordered]@{
                    id       = ConvertTo-SafeText ([string]$_.id)
                    priority = ConvertTo-SafeText ([string]$_.priority)
                    reason   = ConvertTo-SafeText ([string]$_.reason)
                    command  = ConvertTo-SafeText ([string]$_.command)
                }
            })
    }

    $raceRunProperty = $null
    if ($null -ne $Report) {
        $raceRunProperty = $Report.PSObject.Properties["race_run"]
    }
    if ($null -ne $raceRunProperty -and $null -ne $raceRunProperty.Value) {
        $summary["race_run"] = ConvertTo-RaceRunHealthSummary $raceRunProperty.Value
    }

    $lastRaceRunProperty = $null
    if ($null -ne $Report) {
        $lastRaceRunProperty = $Report.PSObject.Properties["last_race_run"]
    }
    if ($null -ne $lastRaceRunProperty -and $null -ne $lastRaceRunProperty.Value) {
        $summary["last_race_run"] = ConvertTo-RaceRunHealthSummary $lastRaceRunProperty.Value
    }

    return $summary
}

function Test-PortListening {
    param([int]$Port)
    try {
        $listeners = @([System.Net.NetworkInformation.IPGlobalProperties]::GetIPGlobalProperties().GetActiveTcpListeners() |
            Where-Object { $_.Port -eq $Port })
        return $listeners.Count -gt 0
    } catch {
        return $false
    }
}

function Resolve-PortList {
    param([string[]]$RawPorts)
    $ports = [System.Collections.Generic.HashSet[int]]::new()
    foreach ($rawPort in $RawPorts) {
        foreach ($item in ($rawPort -split ",")) {
            $trimmed = $item.Trim()
            if ([string]::IsNullOrWhiteSpace($trimmed)) {
                continue
            }
            $parsed = 0
            if (-not [int]::TryParse($trimmed, [ref]$parsed) -or $parsed -lt 1 -or $parsed -gt 65535) {
                throw "Port must be an integer from 1 to 65535, got: $trimmed"
            }
            [void]$ports.Add($parsed)
        }
    }
    return @($ports.GetEnumerator() | Sort-Object)
}

function Get-LocalArtifactSummary {
    $jsonText = & powershell -NoProfile -ExecutionPolicy Bypass -File "scripts/clean-local-artifacts.ps1" -Json
    if ($LASTEXITCODE -ne 0) {
        throw "clean-local-artifacts preview failed with exit code $LASTEXITCODE"
    }
    return ($jsonText | ConvertFrom-Json)
}

function Test-LocalArtifactCandidateExists {
    foreach ($dir in @(Get-ChildItem -LiteralPath $repoRoot -Directory -Force -Filter "tmp_*" | Select-Object -First 1)) {
        return $true
    }
    foreach ($file in @(Get-ChildItem -LiteralPath $repoRoot -File -Force -Filter "tmp_process_health_*.json" | Select-Object -First 1)) {
        return $true
    }
    foreach ($pattern in @("*.exe", "*.test", "coverage.out", "*_coverage.out", "*_coverage_new.out")) {
        foreach ($file in @(Get-ChildItem -LiteralPath $repoRoot -File -Force -Filter $pattern | Select-Object -First 1)) {
            return $true
        }
    }

    foreach ($relativePath in @(
            "alaric",
            "coverage",
            "frontend/coverage",
            "debug_js.txt",
            "test-sse.html",
            "alaric_web.log",
            "alaric_web.err",
            "cmd/debug_api",
            "frontend/.tmp-vite-changes-qa.log"
        )) {
        if (Test-Path -LiteralPath (Join-Path $repoRoot $relativePath)) {
            return $true
        }
    }

    return $false
}

function Add-Count {
    param(
        [hashtable]$Map,
        [string]$Key
    )

    if ([string]::IsNullOrWhiteSpace($Key)) {
        $Key = "unknown"
    }
    if (-not $Map.ContainsKey($Key)) {
        $Map[$Key] = 0
    }
    $Map[$Key] = [int]$Map[$Key] + 1
}

function Format-TopCounts {
    param(
        [hashtable]$Map,
        [int]$Limit = 6
    )

    $items = @($Map.GetEnumerator() |
        Sort-Object @{ Expression = "Value"; Descending = $true }, @{ Expression = "Key"; Descending = $false } |
        Select-Object -First $Limit |
        ForEach-Object { "$($_.Key)=$($_.Value)" })
    if ($items.Count -eq 0) {
        return "none"
    }
    return ($items -join ", ")
}

function Get-GitWorkingTreeSummary {
    param([string[]]$StatusLines)

    $areaCounts = @{}
    $statusCounts = @{}
    foreach ($line in @($StatusLines)) {
        $status = ""
        $path = [string]$line
        if ($line -match '^(?<status>[ MADRCU?!]{1,2})\s+(?<path>.+)$') {
            $status = $Matches.status.Trim()
            $path = $Matches.path.Trim()
        }
        if ([string]::IsNullOrWhiteSpace($status)) {
            $status = "changed"
        }
        if ($path -match " -> ") {
            $path = ($path -split " -> " | Select-Object -Last 1)
        }
        $normalizedPath = $path.Replace("\", "/").Trim()
        $area = "."
        if (-not [string]::IsNullOrWhiteSpace($normalizedPath) -and $normalizedPath.Contains("/")) {
            $area = ($normalizedPath -split "/")[0]
        } elseif (-not [string]::IsNullOrWhiteSpace($normalizedPath)) {
            $area = "."
        }
        Add-Count $areaCounts $area
        Add-Count $statusCounts $status
    }

    return "by area: $(Format-TopCounts $areaCounts); by status: $(Format-TopCounts $statusCounts)"
}

function ConvertTo-DoctorGitState {
    param([string[]]$StatusOutput)

    $branch = ""
    $upstream = ""
    $upstreamCounts = ""
    $statusLines = [System.Collections.Generic.List[string]]::new()

    if ($StatusOutput.Count -eq 0) {
        return [pscustomobject]@{
            branch          = $branch
            upstream        = $upstream
            upstream_counts = $upstreamCounts
            status_lines    = @()
        }
    }

    $header = [string]$StatusOutput[0]
    if ($header.StartsWith("## ")) {
        for ($i = 1; $i -lt $StatusOutput.Count; $i++) {
            $statusLines.Add([string]$StatusOutput[$i]) | Out-Null
        }

        $branchHeader = $header.Substring(3).Trim()
        $countText = ""
        if ($branchHeader -match '^(?<base>.+?)\s+\[(?<counts>[^\]]+)\]$') {
            $branchHeader = $Matches.base.Trim()
            $countText = $Matches.counts.Trim()
        }

        if ($branchHeader -match '^(?<branch>.+?)\.\.\.(?<upstream>.+)$') {
            $branch = $Matches.branch.Trim()
            $upstream = $Matches.upstream.Trim()
            $ahead = 0
            $behind = 0
            if ($countText -match 'ahead\s+(?<ahead>\d+)') {
                $ahead = [int]$Matches.ahead
            }
            if ($countText -match 'behind\s+(?<behind>\d+)') {
                $behind = [int]$Matches.behind
            }
            $upstreamCounts = "ahead=$ahead behind=$behind"
        } elseif ($branchHeader -match '^No commits yet on (?<branch>.+)$') {
            $branch = $Matches.branch.Trim()
        } elseif ($branchHeader -eq "HEAD (no branch)") {
            $branch = "HEAD"
        } else {
            $branch = $branchHeader
        }
    } else {
        foreach ($line in @($StatusOutput)) {
            $statusLines.Add([string]$line) | Out-Null
        }
    }

    return [pscustomobject]@{
        branch          = $branch
        upstream        = $upstream
        upstream_counts = $upstreamCounts
        status_lines    = @($statusLines.ToArray())
    }
}

Push-Location $repoRoot
try {
    $previousDoctorReportPath = Resolve-DoctorReportPath $OutputPath
    $previousDoctorReport = Read-PreviousDoctorReport $previousDoctorReportPath
    $previousDoctorReportAgeSeconds = if ([string]::IsNullOrWhiteSpace($previousDoctorReportPath)) { -1 } else { Get-ReportAgeSeconds $previousDoctorReportPath }
    $checks = [System.Collections.Generic.List[object]]::new()
    $doctorBranch = ""
    $doctorUpstream = ""
    $doctorUpstreamCounts = ""
    $doctorStatusLines = @()

    $previousReportState = if ($null -eq $previousDoctorReport) { "missing" } else { "loaded" }
    $previousReportAgeDetail = if ($previousDoctorReportAgeSeconds -ge 0) { " age_seconds=$previousDoctorReportAgeSeconds" } else { "" }
    Add-Check $checks "doctor.preflight" "pass" "doctor preflight completed" "previous_report=$previousReportState$previousReportAgeDetail"
    Add-Check $checks "workspace.root" "pass" "workspace root resolved" $repoRoot.Path

    if (-not (Test-Path ".git" -PathType Container)) {
        Add-Check $checks "git.repository" "block" "current workspace is not a git repository"
    } else {
        Add-Check $checks "git.repository" "pass" "git repository detected"
        $gitStatusOutput = @(git status --porcelain=v1 -b)
        Add-Check $checks "git.status" "pass" "git status snapshot captured" "format=porcelain-v1-branch"
        $gitState = ConvertTo-DoctorGitState $gitStatusOutput
        Add-Check $checks "git.status.parse" "pass" "git status snapshot parsed" "lines=$($gitStatusOutput.Count)"
        $branch = [string]$gitState.branch
        $doctorBranch = $branch
        $upstream = [string]$gitState.upstream
        $upstreamCounts = [string]$gitState.upstream_counts
        Add-Check $checks "git.branch" "pass" "current branch: $branch"
        if (-not [string]::IsNullOrWhiteSpace($upstream)) {
            $doctorUpstream = $upstream
            $counts = $upstreamCounts -replace "ahead=", "" -replace "behind=", "" -split "\s+"
            if ($counts.Count -eq 2) {
                $doctorUpstreamCounts = $upstreamCounts
                Add-Check $checks "git.upstream" "pass" "upstream: $upstream" "ahead=$($counts[0]) behind=$($counts[1])"
            } else {
                Add-Check $checks "git.upstream" "review" "upstream detected but ahead/behind count was unavailable" $upstream
            }
        } else {
            Add-Check $checks "git.upstream" "review" "no upstream configured"
        }

        $statusLines = @($gitState.status_lines)
        $doctorStatusLines = @($statusLines)
        if ($statusLines.Count -eq 0) {
            Add-Check $checks "git.working_tree" "pass" "working tree is clean"
        } else {
            $statusSummary = Get-GitWorkingTreeSummary $statusLines
            Add-Check $checks "git.working_tree" "review" "working tree has local changes" "$($statusLines.Count) changed item(s); $statusSummary"
        }
    }

    foreach ($command in @("git", "go", "node", "npm", "powershell")) {
        $commandInfo = Get-CommandInfo $command
        if ($null -ne $commandInfo) {
            $commandIdentity = Get-CommandIdentityFingerprint $command $commandInfo
            $reusedToolCheck = Get-ReusablePreviousToolCheck $previousDoctorReport $command $commandIdentity
            if ($null -ne $reusedToolCheck) {
                Add-Check $checks "tool.$command" "pass" "$command available" (Format-ReusedDoctorCheckDetail ([string]$reusedToolCheck.detail) $previousDoctorReportAgeSeconds)
                continue
            }
            $versionArgs = switch ($command) {
                "go" { @("version") }
                "powershell" { @("-NoProfile", "-Command", '$PSVersionTable.PSVersion.ToString()') }
                default { @("--version") }
            }
            $result = Invoke-TextCommand $command $versionArgs
            $detail = "version=$($result.output) identity=$commandIdentity"
            if ($result.exit_code -eq 0) {
                Add-Check $checks "tool.$command" "pass" "$command available" $detail
            } else {
                Add-Check $checks "tool.$command" "review" "$command exists but version check failed" $detail
            }
        } else {
            Add-Check $checks "tool.$command" "block" "$command is not available on PATH"
        }
    }

    $sensitiveIgnorePaths = @(
        ".env",
        ".env.local",
        ".env.production",
        ".z9.toml",
        ".z9.local.toml",
        ".alaric.toml",
        ".alaric/probe.md",
        "sample.pem",
        "sample.key",
        "sample.pkcs12",
        "sample.pfx",
        "id_rsa",
        "id_ed25519",
        "id_ecdsa",
        "credentials",
        "credentials.json",
        "credentials.yml",
        "credentials.yaml",
        "credentials-test.json",
        "secrets.yml",
        "secrets.yaml",
        "service-account-test.json"
    )
    $localArtifactIgnorePaths = @(
        "alaric",
        "alaric.exe",
        "app.test",
        "app.test.exe"
    )

    $localAgentArtifactIgnorePaths = @(
        ".alaric/repo-map.md",
        ".alaric/context/agent-context.md",
        ".alaric/changes/probe.md",
        ".alaric/changes/latest-summary.json",
        ".alaric/worktree/probe.json",
        ".alaric/worktree/latest-summary.json",
        ".alaric/workflows/probe.json",
        ".alaric/doctor/probe.json",
        ".alaric/doctor/latest-summary.json",
        ".alaric/config/probe.json",
        ".alaric/provider/probe.json",
        ".alaric/upgrade/probe.json",
        ".alaric/race/probe.json",
        ".alaric/agent-reviews/probe.json",
        ".alaric/snapshots/probe.json",
        ".alaric/snapshots/revert-plan-probe.json",
        ".alaric/snapshots/revert-plan-probe.md",
        ".alaric/acp/probe.json",
        ".alaric/wake/probe.json"
    )
    Initialize-GitIgnoreCache (@($sensitiveIgnorePaths) + @($localArtifactIgnorePaths) + @($localAgentArtifactIgnorePaths))
    Add-Check $checks "ignore.cache" "pass" "git ignore cache initialized" "sensitive=$($sensitiveIgnorePaths.Count) local_artifacts=$($localArtifactIgnorePaths.Count) local_agent_artifacts=$($localAgentArtifactIgnorePaths.Count)"
    foreach ($path in $sensitiveIgnorePaths) {
        if (Test-GitIgnored $path) {
            Add-Check $checks "ignore.$path" "pass" "$path is ignored by git"
        } else {
            Add-Check $checks "ignore.$path" "block" "$path is not ignored by git"
        }
    }
    foreach ($path in $localArtifactIgnorePaths) {
        if (Test-GitIgnored $path) {
            Add-Check $checks "ignore.local_artifact.$path" "pass" "$path is ignored by git"
        } else {
            Add-Check $checks "ignore.local_artifact.$path" "block" "$path must be ignored by git"
        }
    }
    foreach ($path in $localAgentArtifactIgnorePaths) {
        if (Test-GitIgnored $path) {
            Add-Check $checks "ignore.local_agent_artifact.$path" "pass" "$path is ignored by git"
        } else {
            Add-Check $checks "ignore.local_agent_artifact.$path" "block" "$path must be ignored by git"
        }
    }

    $trackedLocalArtifactPaths = @(
        "alaric",
        "*.exe",
        "*.test"
    )
    $trackedSensitivePatterns = @(
        ".alaric",
        ".env",
        ".env.local",
        ".env.production",
        ".z9.toml",
        ".z9.local.toml",
        ".alaric.toml",
        "*.pem",
        "*.key",
        "*.pkcs12",
        "*.pfx",
        "id_rsa",
        "id_ed25519",
        "id_ecdsa",
        "credentials",
        "credentials*.json",
        "credentials.yml",
        "credentials.yaml",
        "secrets.yml",
        "secrets.yaml",
        "service-account*.json"
    )
    $trackedPathScan = @(Get-GitList (@("ls-files", "--") + $trackedLocalArtifactPaths + $trackedSensitivePatterns) | Sort-Object -Unique)
    $trackedLocalArtifacts = @(Select-TrackedPathsByPatterns $trackedPathScan $trackedLocalArtifactPaths)
    if ($trackedLocalArtifacts.Count -eq 0) {
        Add-Check $checks "artifacts.tracked_build_files" "pass" "no known local build artifacts are tracked"
    } else {
        Add-Check $checks "artifacts.tracked_build_files" "block" "known local build artifact is tracked" ($trackedLocalArtifacts -join ", ")
    }

    $trackedSensitive = @(Select-TrackedPathsByPatterns $trackedPathScan $trackedSensitivePatterns)
    if ($trackedSensitive.Count -eq 0) {
        Add-Check $checks "secrets.tracked_files" "pass" "no known sensitive file patterns are tracked"
    } else {
        Add-Check $checks "secrets.tracked_files" "block" "known sensitive file pattern is tracked" ($trackedSensitive -join ", ")
    }

    if (Test-Path "scripts/run-local-workflow.ps1" -PathType Leaf) {
        $reusedWorkflowRunnerCheck = Get-ReusablePreviousDoctorCheck $previousDoctorReport "workflow.runner" "scripts/run-local-workflow.ps1"
        if ($null -ne $reusedWorkflowRunnerCheck) {
            Add-Check $checks "workflow.runner" "pass" "local workflow runner is available" "source=reused age_seconds=$previousDoctorReportAgeSeconds"
        } else {
            $workflowList = Test-LocalWorkflowRunnerCatalog "scripts/run-local-workflow.ps1"
            $workflowListText = $workflowList.output
            if ($null -ne $workflowList.PSObject.Properties["match_output"]) {
                $workflowListText = $workflowList.match_output
            }
            if ($workflowList.exit_code -eq 0 -and $workflowListText -match "local-workflow:list" -and $workflowListText -match "change-gate" -and $workflowListText -match "maintenance-health" -and $workflowListText -match "race-check" -and $workflowListText -match "provider-connection" -and $workflowListText -match "provider-models" -and $workflowListText -match "worktree-review" -and $workflowListText -match "session-snapshot" -and $workflowListText -match "session-revert-plan" -and $workflowListText -match "acp-readonly-capabilities" -and $workflowListText -match "wake-summary") {
                Add-Check $checks "workflow.runner" "pass" "local workflow runner is available" $workflowList.output
            } else {
                Add-Check $checks "workflow.runner" "block" "local workflow runner list check failed" $workflowList.output
            }
        }
    } else {
        Add-Check $checks "workflow.runner" "block" "local workflow runner is missing"
    }

    $healthRefreshResults = @(Invoke-StaleHealthReportRefreshes @(
        [pscustomobject]@{ name = "config"; script = "scripts/check-local-config.ps1"; output = ".alaric/config/latest.json" },
        [pscustomobject]@{ name = "upgrade"; script = "scripts/check-local-upgrade.ps1"; output = ".alaric/upgrade/latest.json" },
        [pscustomobject]@{ name = "race"; script = "scripts/check-go-race-env.ps1"; output = ".alaric/race/latest.json" }
    ))
    if ($ReuseHealthReportsSeconds -gt 0) {
        Add-Check $checks "health_reports.refresh" "pass" "local health report pre-refresh completed" (Format-HealthReportRefreshDetail $healthRefreshResults $ReuseHealthReportsSeconds)
    }

    $healthReportItems = @()

    if (Test-Path "scripts/check-local-config.ps1" -PathType Leaf) {
        try {
            $configReportPath = ".alaric/config/latest.json"
            $configSource = "refreshed"
            if (Test-FreshReport $configReportPath $ReuseHealthReportsSeconds) {
                $configSource = Get-HealthReportSource "config" "reused"
                $configResult = [pscustomobject]@{
                    exit_code = 0
                    output = "reused fresh report age_seconds=$(Get-ReportAgeSeconds $configReportPath)"
                }
            } else {
                $configResult = Invoke-TextCommand "powershell" @("-NoProfile", "-ExecutionPolicy", "Bypass", "-File", "scripts/check-local-config.ps1", "-Json", "-OutputPath", $configReportPath)
            }
            $configAgeSeconds = Get-ReportAgeSeconds $configReportPath
            if (Test-Path $configReportPath -PathType Leaf) {
                $configReport = Read-Utf8JsonFile $configReportPath
                $healthReportItems += @(New-HealthReportSummary "config" $configReportPath $configSource $configAgeSeconds $configReport)
                $policy = $configReport.sensitive_policy
                if ($configReport.schema_version -eq 1 -and
                    $null -ne $configReport.status -and
                    $null -ne $configReport.checks -and
                    $policy.stores_secret_value -eq $false -and
                    $policy.reads_private_config_content -eq $false -and
                    $policy.output_git_ignored -eq $true) {
                    $configStatus = [string]$configReport.status
                    $configDetail = "pass=$($configReport.pass_count) review=$($configReport.review_count) block=$($configReport.block_count) source=$configSource age_seconds=$configAgeSeconds"
                    if ($configStatus -eq "block" -or $configResult.exit_code -ne 0) {
                        Add-Check $checks "config.health" "block" "local config health has blocking checks" $configDetail
                    } elseif ($configStatus -eq "review") {
                        Add-Check $checks "config.health" "review" "local config health needs review" $configDetail
                    } else {
                        Add-Check $checks "config.health" "pass" "local config health passed" $configDetail
                    }
                } else {
                    Add-Check $checks "config.health" "review" "local config health report schema or sensitive policy is incomplete"
                }
            } else {
                $healthReportItems += @(New-HealthReportSummary "config" $configReportPath $configSource $configAgeSeconds $null "review" "report_missing")
                Add-Check $checks "config.health" "review" "local config health report was not written" $configResult.output
            }
        } catch {
            $healthReportItems += @(New-HealthReportSummary "config" ".alaric/config/latest.json" "error" (Get-ReportAgeSeconds ".alaric/config/latest.json") $null "review" "check_failed")
            Add-Check $checks "config.health" "review" "local config health check failed" $_.Exception.Message
        }
    } else {
        $healthReportItems += @(New-HealthReportSummary "config" ".alaric/config/latest.json" "missing" -1 $null "review" "script_missing")
        Add-Check $checks "config.health" "review" "local config health script is missing"
    }

    if (Test-Path "scripts/check-local-upgrade.ps1" -PathType Leaf) {
        try {
            $upgradeReportPath = ".alaric/upgrade/latest.json"
            $upgradeSource = "refreshed"
            if (Test-FreshReport $upgradeReportPath $ReuseHealthReportsSeconds) {
                $upgradeSource = Get-HealthReportSource "upgrade" "reused"
                $upgradeResult = [pscustomobject]@{
                    exit_code = 0
                    output = "reused fresh report age_seconds=$(Get-ReportAgeSeconds $upgradeReportPath)"
                }
            } else {
                $upgradeResult = Invoke-TextCommand "powershell" @("-NoProfile", "-ExecutionPolicy", "Bypass", "-File", "scripts/check-local-upgrade.ps1", "-Json", "-OutputPath", $upgradeReportPath)
            }
            $upgradeAgeSeconds = Get-ReportAgeSeconds $upgradeReportPath
            if (Test-Path $upgradeReportPath -PathType Leaf) {
                $upgradeReport = Read-Utf8JsonFile $upgradeReportPath
                $healthReportItems += @(New-HealthReportSummary "upgrade" $upgradeReportPath $upgradeSource $upgradeAgeSeconds $upgradeReport)
                $policy = $upgradeReport.sensitive_policy
                if ($upgradeReport.schema_version -eq 1 -and
                    $null -ne $upgradeReport.status -and
                    $null -ne $upgradeReport.checks -and
                    $policy.stores_secret_value -eq $false -and
                    $policy.mutates_dependencies -eq $false -and
                    $policy.output_git_ignored -eq $true) {
                    $upgradeStatus = [string]$upgradeReport.status
                    $upgradeDetail = "pass=$($upgradeReport.pass_count) review=$($upgradeReport.review_count) block=$($upgradeReport.block_count) source=$upgradeSource age_seconds=$upgradeAgeSeconds"
                    if ($upgradeStatus -eq "block" -or $upgradeResult.exit_code -ne 0) {
                        Add-Check $checks "upgrade.health" "block" "local upgrade health has blocking checks" $upgradeDetail
                    } elseif ($upgradeStatus -eq "review") {
                        Add-Check $checks "upgrade.health" "review" "local upgrade health needs review" $upgradeDetail
                    } else {
                        Add-Check $checks "upgrade.health" "pass" "local upgrade health passed" $upgradeDetail
                    }
                } else {
                    Add-Check $checks "upgrade.health" "review" "local upgrade health report schema or sensitive policy is incomplete"
                }
            } else {
                $healthReportItems += @(New-HealthReportSummary "upgrade" $upgradeReportPath $upgradeSource $upgradeAgeSeconds $null "review" "report_missing")
                Add-Check $checks "upgrade.health" "review" "local upgrade health report was not written" $upgradeResult.output
            }
        } catch {
            $healthReportItems += @(New-HealthReportSummary "upgrade" ".alaric/upgrade/latest.json" "error" (Get-ReportAgeSeconds ".alaric/upgrade/latest.json") $null "review" "check_failed")
            Add-Check $checks "upgrade.health" "review" "local upgrade health check failed" $_.Exception.Message
        }
    } else {
        $healthReportItems += @(New-HealthReportSummary "upgrade" ".alaric/upgrade/latest.json" "missing" -1 $null "review" "script_missing")
        Add-Check $checks "upgrade.health" "review" "local upgrade health script is missing"
    }

    if (Test-Path "scripts/check-go-race-env.ps1" -PathType Leaf) {
        try {
            $raceReportPath = ".alaric/race/latest.json"
            $raceSource = "refreshed"
            if (Test-FreshReport $raceReportPath $ReuseHealthReportsSeconds) {
                $raceSource = Get-HealthReportSource "race" "reused"
                $raceResult = [pscustomobject]@{
                    exit_code = 0
                    output = "reused fresh report age_seconds=$(Get-ReportAgeSeconds $raceReportPath)"
                }
            } else {
                $raceResult = Invoke-TextCommand "powershell" @("-NoProfile", "-ExecutionPolicy", "Bypass", "-File", "scripts/check-go-race-env.ps1", "-Json", "-OutputPath", $raceReportPath)
            }
            $raceAgeSeconds = Get-ReportAgeSeconds $raceReportPath
            if (Test-Path $raceReportPath -PathType Leaf) {
                $raceReport = Read-Utf8JsonFile $raceReportPath
                $healthReportItems += @(New-HealthReportSummary "race" $raceReportPath $raceSource $raceAgeSeconds $raceReport)
                $policy = $raceReport.sensitive_policy
                if ($raceReport.schema_version -eq 1 -and
                    $null -ne $raceReport.status -and
                    $null -ne $raceReport.reason -and
                    $null -ne $raceReport.go -and
                    $policy.stores_secret_value -eq $false -and
                    $policy.stores_full_output -eq $false -and
                    $policy.output_git_ignored -eq $true) {
                    $raceStatus = [string]$raceReport.status
                    $raceRunDetail = "race_run=unknown"
                    $raceRunProperty = $raceReport.PSObject.Properties["race_run"]
                    if ($null -ne $raceRunProperty -and $null -ne $raceRunProperty.Value) {
                        $raceRun = $raceRunProperty.Value
                        $raceRunDetail = "race_run_status=$([string]$raceRun.status) executed=$([bool]$raceRun.executed) duration_ms=$([int64]$raceRun.duration_ms)"
                    }
                    $lastRaceRunDetail = "last_race_run=unknown"
                    $lastRaceRunProperty = $raceReport.PSObject.Properties["last_race_run"]
                    if ($null -ne $lastRaceRunProperty -and $null -ne $lastRaceRunProperty.Value) {
                        $lastRaceRun = $lastRaceRunProperty.Value
                        $lastRaceRunDetail = "last_race_run_status=$([string]$lastRaceRun.status) executed=$([bool]$lastRaceRun.executed) duration_ms=$([int64]$lastRaceRun.duration_ms) recorded_at=$([string]$lastRaceRun.recorded_at)"
                    }
                    $raceDetail = "$([string]$raceReport.reason); $raceRunDetail; $lastRaceRunDetail; source=$raceSource age_seconds=$raceAgeSeconds"
                    if ($raceResult.exit_code -ne 0) {
                        Add-Check $checks "race.env" "block" "Go race detector environment check failed" $raceResult.output
                    } elseif ($raceStatus -eq "pass") {
                        Add-Check $checks "race.env" "pass" "Go race detector environment is ready" $raceDetail
                    } else {
                        Add-Check $checks "race.env" "review" "Go race detector environment is not ready" $raceDetail
                    }
                } else {
                    Add-Check $checks "race.env" "review" "Go race detector environment report schema or sensitive policy is incomplete"
                }
            } else {
                $healthReportItems += @(New-HealthReportSummary "race" $raceReportPath $raceSource $raceAgeSeconds $null "review" "report_missing")
                Add-Check $checks "race.env" "review" "Go race detector environment report was not written" $raceResult.output
            }
        } catch {
            $healthReportItems += @(New-HealthReportSummary "race" ".alaric/race/latest.json" "error" (Get-ReportAgeSeconds ".alaric/race/latest.json") $null "review" "check_failed")
            Add-Check $checks "race.env" "review" "Go race detector environment check failed" $_.Exception.Message
        }
    } else {
        $healthReportItems += @(New-HealthReportSummary "race" ".alaric/race/latest.json" "missing" -1 $null "review" "script_missing")
        Add-Check $checks "race.env" "review" "Go race detector environment script is missing"
    }

    $workflowReportPath = ".alaric/workflows/latest.json"
    if (Test-Path $workflowReportPath -PathType Leaf) {
        try {
            $workflowReport = Read-Utf8JsonFile $workflowReportPath
            $policy = $workflowReport.sensitive_policy
            if ($workflowReport.schema_version -eq 1 -and
                $null -ne $workflowReport.workflow -and
                $null -ne $workflowReport.status -and
                $policy.stores_secret_value -eq $false -and
                $policy.stores_full_output -eq $false -and
                $policy.output_git_ignored -eq $true) {
                Add-Check $checks "workflow.report.latest" "pass" "latest workflow report is readable and keeps sensitive policy"
            } else {
                Add-Check $checks "workflow.report.latest" "review" "latest workflow report schema or sensitive policy is incomplete"
            }
        } catch {
            Add-Check $checks "workflow.report.latest" "review" "latest workflow report could not be parsed" $_.Exception.Message
        }
    } else {
        Add-Check $checks "workflow.report.latest" "review" "latest workflow report is missing" "run scripts\run-local-workflow.ps1 -Name wake-summary after local workflow changes"
    }

    $wakeReportPath = ".alaric/wake/latest.json"
    if (Test-Path $wakeReportPath -PathType Leaf) {
        try {
            $wakeReport = Read-Utf8JsonFile $wakeReportPath
            $policy = $wakeReport.sensitive_policy
            if ($wakeReport.schema_version -eq 1 -and
                $null -ne $wakeReport.status -and
                $null -ne $wakeReport.sources -and
                $null -ne $wakeReport.doctor -and
                $null -ne $wakeReport.workflow -and
                $null -ne $wakeReport.recommended_actions -and
                $policy.stores_secret_value -eq $false -and
                $policy.stores_full_output -eq $false -and
                $policy.stores_diff_content -eq $false -and
                $policy.output_git_ignored -eq $true) {
                Add-Check $checks "wake.report.latest" "pass" "latest wake overview is readable and keeps sensitive policy"
            } else {
                Add-Check $checks "wake.report.latest" "review" "latest wake overview schema or sensitive policy is incomplete"
            }
        } catch {
            Add-Check $checks "wake.report.latest" "review" "latest wake overview could not be parsed" $_.Exception.Message
        }
    } else {
        Add-Check $checks "wake.report.latest" "review" "latest wake overview is missing" "run scripts\run-local-workflow.ps1 -Name wake-summary after local workflow changes"
    }

    if (Test-Path "scripts/clean-local-artifacts.ps1" -PathType Leaf) {
        try {
            if (-not (Test-LocalArtifactCandidateExists)) {
                Add-Check $checks "artifacts.local_cleanup" "pass" "no ignored local cleanup candidates" "source=fast-path"
            } else {
                $artifactSummary = Get-LocalArtifactSummary
                if ($artifactSummary.count -gt 0) {
                    Add-Check $checks "artifacts.local_cleanup" "review" "ignored local artifacts can be cleaned" "$($artifactSummary.count) item(s), $($artifactSummary.total_size_bytes) bytes; run scripts\clean-local-artifacts.ps1 before -Apply"
                } else {
                    Add-Check $checks "artifacts.local_cleanup" "pass" "no ignored local cleanup candidates"
                }
            }
        } catch {
            Add-Check $checks "artifacts.local_cleanup" "review" "local artifact cleanup preview failed" $_.Exception.Message
        }
    } else {
        Add-Check $checks "artifacts.local_cleanup" "review" "local artifact cleanup script is missing"
    }

    $frontendDir = Join-Path $repoRoot "frontend"
    if (Test-Path (Join-Path $frontendDir "package.json") -PathType Leaf) {
        Add-Check $checks "frontend.package" "pass" "frontend package.json exists"
        $hasNodeModules = Test-Path (Join-Path $frontendDir "node_modules") -PathType Container
        $hasNpm = Test-CommandAvailable "npm"
        if ($hasNodeModules -and $hasNpm) {
            Add-Check $checks "frontend.node_modules" "pass" "frontend dependencies are installed and npm is available"
        } elseif ($hasNodeModules) {
            Add-Check $checks "frontend.node_modules" "review" "frontend dependencies are installed but npm is unavailable" "frontend npm-based checks will be skipped until npm is on PATH"
        } else {
            Add-Check $checks "frontend.node_modules" "review" "frontend/node_modules is missing" "run npm ci in frontend before frontend checks"
        }
    } else {
        Add-Check $checks "frontend.package" "review" "frontend package.json was not found"
    }

    foreach ($port in (Resolve-PortList $Ports)) {
        if (Test-PortListening $port) {
            Add-Check $checks "port.$port" "review" "local port $port is already listening"
        } else {
            Add-Check $checks "port.$port" "pass" "local port $port is free"
        }
    }

    $blockCount = @($checks | Where-Object { $_.status -eq "block" }).Count
    $reviewCount = @($checks | Where-Object { $_.status -eq "review" }).Count
    $durationMs = [int64]$script:DoctorStopwatch.ElapsedMilliseconds
    $doctorStateFingerprint = Get-DoctorStateFingerprint $doctorBranch $doctorUpstream $doctorUpstreamCounts $doctorStatusLines
    $summary = [pscustomobject]@{
        generated_at = (Get-Date).ToString("o")
        status = if ($blockCount -gt 0) { "block" } elseif ($reviewCount -gt 0) { "review" } else { "pass" }
        block_count = $blockCount
        review_count = $reviewCount
        pass_count = @($checks | Where-Object { $_.status -eq "pass" }).Count
        duration_ms = $durationMs
        doctor_state_fingerprint_algorithm = "sha256:doctor-state-v1"
        doctor_state_fingerprint = $doctorStateFingerprint
    }
    $keyCheckIds = @(
        "workflow.runner",
        "config.health",
        "upgrade.health",
        "race.env",
        "artifacts.local_cleanup",
        "workflow.report.latest",
        "wake.report.latest"
    )
    $checksById = @{}
    foreach ($check in $checks) {
        $checkId = [string]$check.id
        if (-not [string]::IsNullOrWhiteSpace($checkId) -and -not $checksById.ContainsKey($checkId)) {
            $checksById[$checkId] = $check
        }
    }
    $keyChecks = @($keyCheckIds |
        Where-Object { $checksById.ContainsKey([string]$_) } |
        ForEach-Object {
            ConvertTo-CheckSummary $checksById[[string]$_]
        })
    $attentionChecks = @($checks |
        Where-Object { [string]$_.status -eq "block" -or [string]$_.status -eq "review" } |
        Select-Object -First 5 |
        ForEach-Object {
            ConvertTo-CheckSummary $_
        })
    $slowChecks = @($checks |
        Sort-Object -Property @{ Expression = { [int64]$_.duration_ms }; Descending = $true } |
        Select-Object -First 10 |
        ForEach-Object {
            ConvertTo-CheckSummary $_
        })
    $reusableChecks = @($checks |
        Where-Object { [string]$_.status -eq "pass" -and ([string]$_.id -eq "workflow.runner" -or [string]$_.id -like "tool.*") } |
        ForEach-Object {
            ConvertTo-CheckSummary $_
        })
    $report = [pscustomobject]@{
        summary = $summary
        checks = @($checks)
        health_reports = [ordered]@{
            reuse_window_seconds = [int]$ReuseHealthReportsSeconds
            reports = @($healthReportItems)
        }
    }
    $summaryReport = [ordered]@{
        schema_version = 1
        generated_at = [string]$summary.generated_at
        status = [string]$summary.status
        pass_count = [int]$summary.pass_count
        review_count = [int]$summary.review_count
        block_count = [int]$summary.block_count
        duration_ms = [int64]$summary.duration_ms
        doctor_state_fingerprint_algorithm = [string]$summary.doctor_state_fingerprint_algorithm
        doctor_state_fingerprint = [string]$summary.doctor_state_fingerprint
        key_checks = @($keyChecks)
        attention_checks = @($attentionChecks)
        slow_checks = @($slowChecks)
        reusable_checks = @($reusableChecks)
        health_reports = $report.health_reports
        sensitive_policy = [ordered]@{
            stores_secret_value = $false
            stores_full_output  = $false
            stores_diff_content = $false
            stores_file_content = $false
            output_git_ignored  = $true
        }
    }

    if ($Json) {
        $jsonText = $report | ConvertTo-Json -Depth 6
        if (-not [string]::IsNullOrWhiteSpace($OutputPath)) {
            $target = if ([System.IO.Path]::IsPathRooted($OutputPath)) { [System.IO.Path]::GetFullPath($OutputPath) } else { [System.IO.Path]::GetFullPath((Join-Path $repoRoot $OutputPath)) }
            Assert-SafeReportPath $target
            $targetDir = Split-Path -Parent $target
            if (-not [string]::IsNullOrWhiteSpace($targetDir)) {
                New-Item -ItemType Directory -Force -Path $targetDir | Out-Null
            }
            $summaryTarget = Get-SummaryReportPath $target
            Assert-SafeReportPath $summaryTarget
            $summaryReport.summary_of = ConvertTo-SafeText (Get-RelativeRepoPath $target)
            $summaryReport.output_path = ConvertTo-SafeText (Get-RelativeRepoPath $summaryTarget)
            $jsonText | Set-Content -LiteralPath $target -Encoding UTF8
            ($summaryReport | ConvertTo-Json -Depth 8) | Set-Content -LiteralPath $summaryTarget -Encoding UTF8
            $targetDisplay = if (Test-PathInsideRepo $target) { Get-RelativeRepoPath $target } else { $target }
            $summaryDisplay = if (Test-PathInsideRepo $summaryTarget) { Get-RelativeRepoPath $summaryTarget } else { $summaryTarget }
            Write-Host ("personal-doctor:report " + (ConvertTo-SafeText $targetDisplay) + " summary=" + (ConvertTo-SafeText $summaryDisplay))
        } else {
            $jsonText
        }
    } else {
        Write-Host "personal-doctor:$($summary.status) pass=$($summary.pass_count) review=$($summary.review_count) block=$($summary.block_count) duration_ms=$($summary.duration_ms)"
        foreach ($check in $checks) {
            $detail = if ([string]::IsNullOrWhiteSpace($check.detail)) { "" } else { " - $($check.detail)" }
            Write-Host "[$($check.status)] $($check.id): $($check.message)$detail duration_ms=$($check.duration_ms)"
        }
    }

    if ($blockCount -gt 0) {
        exit 1
    }
} finally {
    Pop-Location
}
