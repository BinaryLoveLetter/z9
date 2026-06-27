param(
    [string]$ChangesPath = ".alaric/changes/latest.json",
    [string]$ChangesSummaryPath = ".alaric/changes/latest-summary.json",
    [string]$WorktreePath = ".alaric/worktree/latest.json",
    [string]$WorktreeSummaryPath = ".alaric/worktree/latest-summary.json",
    [string]$WorktreeReviewPlanPath = ".alaric/worktree/review-plan.json",
    [string]$WorktreeReviewDecisionPath = ".alaric/worktree/review-decisions/latest.json",
    [string]$WorktreeReviewDecisionSummaryPath = ".alaric/worktree/review-decisions/latest-summary.json",
    [string]$WorktreeReviewDecisionHistoryPath = ".alaric/worktree/review-decisions/history.jsonl",
    [string]$AgentReviewsPath = ".alaric/agent-reviews/latest.json",
    [string]$DoctorSummaryPath = ".alaric/doctor/latest-summary.json",
    [string]$DoctorPath = ".alaric/doctor/latest.json",
    [string]$WorkflowPath = ".alaric/workflows/latest.json",
    [string]$SubjectWorkflowPath = ".alaric/workflows/latest-subject.json",
    [string]$RegressionSummaryPath = ".alaric/regression/latest-summary.json",
    [string]$RegressionPath = ".alaric/regression/latest.json",
    [string]$OutputPath = ".alaric/wake/latest.json",
    [switch]$NoRefreshChangesSummary,
    [switch]$TrustFreshWorktreeInputs,
    [switch]$Json
)

$ErrorActionPreference = "Stop"

$script:WakeStateStopwatch = [System.Diagnostics.Stopwatch]::StartNew()
$script:WakeStatePhaseTimings = [System.Collections.Generic.List[object]]::new()
$script:WakeStateSourceReadTimings = [System.Collections.Generic.List[object]]::new()
$script:WakeStateSummaryBuildTimings = [System.Collections.Generic.List[object]]::new()
$script:LastPhaseElapsedMs = 0

$scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$repoRoot = Resolve-Path (Join-Path $scriptDir "..")
$script:RepoRootFullPath = [System.IO.Path]::GetFullPath($repoRoot.Path).TrimEnd('\', '/')
$script:RepoRootPrefix = $script:RepoRootFullPath + [System.IO.Path]::DirectorySeparatorChar
$script:GitIgnoreCache = @{}
$script:GitIgnoreVerifiedFalse = @{}

function Add-WakeStatePhaseTiming {
    param([string]$Name)

    $elapsedMs = [int64]$script:WakeStateStopwatch.ElapsedMilliseconds
    $durationMs = $elapsedMs - [int64]$script:LastPhaseElapsedMs
    if ($durationMs -lt 0) {
        $durationMs = 0
    }
    $script:LastPhaseElapsedMs = $elapsedMs
    $script:WakeStatePhaseTimings.Add([ordered]@{
            name        = [string]$Name
            duration_ms = $durationMs
            elapsed_ms  = $elapsedMs
        }) | Out-Null
}

function Invoke-WakeStateTimedItem {
    param(
        [string]$Name,
        [object]$Target,
        [scriptblock]$Action
    )

    $stopwatch = [System.Diagnostics.Stopwatch]::StartNew()
    try {
        return & $Action
    } finally {
        $stopwatch.Stop()
        $Target.Add([ordered]@{
                name        = [string]$Name
                duration_ms = [int64]$stopwatch.ElapsedMilliseconds
            }) | Out-Null
    }
}

function Resolve-RepoPath {
    param([string]$Path)

    if ([System.IO.Path]::IsPathRooted($Path)) {
        return [System.IO.Path]::GetFullPath($Path)
    }
    return [System.IO.Path]::GetFullPath((Join-Path $repoRoot $Path))
}

function Get-RelativeRepoPath {
    param([string]$Path)

    $target = [System.IO.Path]::GetFullPath($Path)
    if ($target.Equals($script:RepoRootFullPath, [System.StringComparison]::OrdinalIgnoreCase)) {
        return "."
    }
    if ($target.StartsWith($script:RepoRootPrefix, [System.StringComparison]::OrdinalIgnoreCase)) {
        return $target.Substring($script:RepoRootPrefix.Length).Replace("\", "/")
    }

    $rootUri = [System.Uri]$script:RepoRootPrefix
    $targetUri = [System.Uri]$target
    return [System.Uri]::UnescapeDataString($rootUri.MakeRelativeUri($targetUri).ToString()).Replace("\", "/")
}

function Assert-InRepo {
    param(
        [string]$Path,
        [string]$Name
    )

    $target = [System.IO.Path]::GetFullPath($Path).TrimEnd('\', '/')
    if (-not ($target.Equals($script:RepoRootFullPath, [System.StringComparison]::OrdinalIgnoreCase) -or $target.StartsWith($script:RepoRootPrefix, [System.StringComparison]::OrdinalIgnoreCase))) {
        throw "$Name must stay inside repository: $(ConvertTo-SafeText $Path)"
    }
}

function Assert-GitIgnored {
    param(
        [string]$Path,
        [string]$Name
    )

    $relative = Get-RelativeRepoPath $Path
    if (Test-KnownIgnoredWakePath $relative) {
        $script:GitIgnoreCache[$relative] = $true
        $script:GitIgnoreVerifiedFalse.Remove($relative)
        return
    }
    if ($script:GitIgnoreCache.ContainsKey($relative)) {
        if ([bool]$script:GitIgnoreCache[$relative]) {
            return
        }
        if ($script:GitIgnoreVerifiedFalse.ContainsKey($relative)) {
            throw "$Name must be ignored by git before reading or writing wake summaries: $(ConvertTo-SafeText $relative)"
        }
    }
    git check-ignore -q -- $relative
    $isIgnored = $LASTEXITCODE -eq 0
    $script:GitIgnoreCache[$relative] = $isIgnored
    if ($isIgnored) {
        $script:GitIgnoreVerifiedFalse.Remove($relative)
    } else {
        $script:GitIgnoreVerifiedFalse[$relative] = $true
    }
    if (-not $isIgnored) {
        throw "$Name must be ignored by git before reading or writing wake summaries: $(ConvertTo-SafeText $relative)"
    }
}

function Test-KnownIgnoredWakePath {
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

function Initialize-GitIgnoreCache {
    param([string[]]$Paths)

    $relativePaths = @($Paths |
        Where-Object { -not [string]::IsNullOrWhiteSpace($_) } |
        ForEach-Object {
            $absolute = Resolve-RepoPath $_
            Assert-InRepo $absolute "GitIgnoreCachePath"
            Get-RelativeRepoPath $absolute
        } |
        Sort-Object -Unique)
    if ($relativePaths.Count -eq 0) {
        return
    }

    $pathsToProbe = [System.Collections.Generic.List[string]]::new()
    foreach ($path in @($relativePaths)) {
        if (Test-KnownIgnoredWakePath $path) {
            $script:GitIgnoreCache[$path] = $true
            $script:GitIgnoreVerifiedFalse.Remove($path)
        } else {
            $pathsToProbe.Add([string]$path) | Out-Null
        }
    }
    if ($pathsToProbe.Count -eq 0) {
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
    $process = [System.Diagnostics.Process]::Start($startInfo)
    $process.StandardInput.NewLine = "`n"
    foreach ($path in @($pathsToProbe.ToArray())) {
        $process.StandardInput.WriteLine($path)
    }
    $process.StandardInput.Close()
    $output = $process.StandardOutput.ReadToEnd()
    $null = $process.StandardError.ReadToEnd()
    $process.WaitForExit()
    if ($process.ExitCode -ne 0 -and $process.ExitCode -ne 1) {
        return
    }

    foreach ($path in @($pathsToProbe.ToArray())) {
        $script:GitIgnoreCache[$path] = $false
        $script:GitIgnoreVerifiedFalse.Remove($path)
    }

    foreach ($path in @($output -split '\r?\n' | Where-Object { -not [string]::IsNullOrWhiteSpace($_) })) {
        $normalizedPath = ([string]$path).Replace("\", "/")
        $script:GitIgnoreCache[$normalizedPath] = $true
        $script:GitIgnoreVerifiedFalse.Remove($normalizedPath)
    }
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

function Read-Utf8JsonFile {
    param([string]$Path)

    $jsonText = [System.IO.File]::ReadAllText($Path, [System.Text.Encoding]::UTF8)
    return $jsonText | ConvertFrom-Json
}

function Test-WakeFileExists {
    param([string]$Path)

    return [System.IO.File]::Exists($Path)
}

function Test-WakeSummaryFresh {
    param(
        [string]$SummaryPath,
        [string]$FullPath
    )

    if (-not (Test-WakeFileExists $SummaryPath)) {
        return $false
    }
    if (-not (Test-WakeFileExists $FullPath)) {
        return $true
    }

    try {
        $summaryItem = [System.IO.FileInfo]::new($SummaryPath)
        $fullItem = [System.IO.FileInfo]::new($FullPath)
        return $summaryItem.LastWriteTimeUtc -ge $fullItem.LastWriteTimeUtc
    } catch {
        return $false
    }
}

function Get-PropertyValue {
    param(
        [object]$Object,
        [string]$Name,
        [object]$DefaultValue = $null
    )

    if ($null -eq $Object) {
        return $DefaultValue
    }
    if ($Object -is [System.Collections.IDictionary] -and $Object.Contains($Name)) {
        $value = $Object[$Name]
        if ($null -ne $value) {
            return $value
        }
        return $DefaultValue
    }
    $property = $Object.PSObject.Properties[$Name]
    if ($null -eq $property -or $null -eq $property.Value) {
        return $DefaultValue
    }
    return $property.Value
}

function Get-ArrayCount {
    param([object]$Value)

    if ($null -eq $Value) {
        return 0
    }
    return @($Value).Count
}

function ConvertTo-OrderedMap {
    param([object]$Object)

    $map = [ordered]@{}
    if ($null -eq $Object) {
        return $map
    }
    foreach ($property in $Object.PSObject.Properties) {
        $map[$property.Name] = $property.Value
    }
    return $map
}

function ConvertTo-SafeDecisionCommands {
    param([object]$Commands)

    $map = [ordered]@{}
    foreach ($name in @("needs_review", "defer", "accept", "discard", "manual_merge")) {
        $map[$name] = ConvertTo-SafeText ([string](Get-PropertyValue $Commands $name ""))
    }
    return $map
}

function Get-StatusFingerprint {
    param([string[]]$StatusLines)

    $normalized = (@($StatusLines | ForEach-Object { [string]$_ }) -join "`n")
    $bytes = [System.Text.Encoding]::UTF8.GetBytes($normalized)
    $hashBytes = [System.Security.Cryptography.SHA256]::Create().ComputeHash($bytes)
    return [System.BitConverter]::ToString($hashBytes).Replace("-", "").ToLowerInvariant()
}

function Get-Sha256FileHash {
    param([string]$Path)

    $stream = $null
    $sha256 = $null
    try {
        $stream = [System.IO.File]::Open($Path, [System.IO.FileMode]::Open, [System.IO.FileAccess]::Read, [System.IO.FileShare]::ReadWrite)
        $sha256 = [System.Security.Cryptography.SHA256]::Create()
        $hashBytes = $sha256.ComputeHash($stream)
        return [System.BitConverter]::ToString($hashBytes).Replace("-", "").ToLowerInvariant()
    } finally {
        if ($null -ne $sha256) {
            $sha256.Dispose()
        }
        if ($null -ne $stream) {
            $stream.Dispose()
        }
    }
}

function Invoke-GitOutput {
    param([string[]]$Arguments)

    $previousErrorActionPreference = $ErrorActionPreference
    $previousConsoleOutputEncoding = [Console]::OutputEncoding
    $previousOutputEncoding = $OutputEncoding
    $utf8NoBom = New-Object System.Text.UTF8Encoding -ArgumentList $false
    $ErrorActionPreference = "Continue"
    try {
        [Console]::OutputEncoding = $utf8NoBom
        $OutputEncoding = $utf8NoBom
        $output = & git @Arguments 2>$null
        $exitCode = $LASTEXITCODE
    } finally {
        [Console]::OutputEncoding = $previousConsoleOutputEncoding
        $OutputEncoding = $previousOutputEncoding
        $ErrorActionPreference = $previousErrorActionPreference
    }
    if ($exitCode -ne 0) {
        throw "git $($Arguments -join ' ') failed with exit code $exitCode"
    }
    return @($output | ForEach-Object { [string]$_ })
}

function Get-ScopedWorktreeFileFingerprints {
    param([string]$Scope)

    $records = [System.Collections.Generic.List[string]]::new()
    [string[]]$paths = @(Invoke-GitOutput @("ls-files", "--modified", "--others", "--exclude-standard", "--", $Scope) | ForEach-Object { [string]$_ })
    [System.Array]::Sort($paths, [System.StringComparer]::Ordinal)
    foreach ($path in @($paths)) {
        if ([string]::IsNullOrWhiteSpace($path)) {
            continue
        }
        $relativePath = ([string]$path).Replace("\", "/")
        $absolutePath = Join-Path $repoRoot $relativePath
        if (-not (Test-WakeFileExists $absolutePath)) {
            $records.Add("worktree-missing:$($relativePath)") | Out-Null
            continue
        }
        $hash = Get-Sha256FileHash $absolutePath
        $records.Add("worktree:$($relativePath):$hash") | Out-Null
    }
    return @($records)
}

function Get-ScopedContentFingerprint {
    param(
        [string]$Scope,
        [string[]]$StatusLines = @()
    )

    if ([string]::IsNullOrWhiteSpace($Scope)) {
        $Scope = "."
    }
    if ($StatusLines.Count -eq 0) {
        $StatusLines = @(Invoke-GitOutput @("status", "--short", "--", $Scope))
    }

    $parts = [System.Collections.Generic.List[string]]::new()
    $parts.Add("algorithm=sha256:git-status-raw-filehash-v3") | Out-Null
    $parts.Add("scope=$Scope") | Out-Null
    $parts.Add("status") | Out-Null
    foreach ($line in @($StatusLines)) {
        $parts.Add([string]$line) | Out-Null
    }
    $parts.Add("raw-unstaged") | Out-Null
    foreach ($line in @(Invoke-GitOutput @("diff", "--raw", "--full-index", "--", $Scope))) {
        $parts.Add([string]$line) | Out-Null
    }
    $parts.Add("raw-staged") | Out-Null
    foreach ($line in @(Invoke-GitOutput @("diff", "--cached", "--raw", "--full-index", "--", $Scope))) {
        $parts.Add([string]$line) | Out-Null
    }
    $parts.Add("worktree-files") | Out-Null
    foreach ($line in @(Get-ScopedWorktreeFileFingerprints $Scope)) {
        $parts.Add([string]$line) | Out-Null
    }

    return Get-StatusFingerprint -StatusLines @($parts.ToArray())
}

function Get-CurrentWorktreeFingerprint {
    $statusLines = @(Invoke-GitOutput @("status", "--short"))
    return Get-ScopedContentFingerprint -Scope "." -StatusLines $statusLines
}

function Test-IsDefaultChangesPath {
    param([string]$Path)

    $defaultPath = Resolve-RepoPath ".alaric/changes/latest.json"
    $targetPath = Resolve-RepoPath $Path
    $defaultFull = [System.IO.Path]::GetFullPath($defaultPath).TrimEnd('\', '/')
    $targetFull = [System.IO.Path]::GetFullPath($targetPath).TrimEnd('\', '/')
    return $targetFull.Equals($defaultFull, [System.StringComparison]::OrdinalIgnoreCase)
}

function Invoke-ChangesSummaryRefresh {
    if ($NoRefreshChangesSummary) {
        return
    }
    if (-not (Test-IsDefaultChangesPath $ChangesPath)) {
        return
    }

    $summaryScript = Join-Path $scriptDir "summarize-ai-changes.ps1"
    if (-not (Test-WakeFileExists $summaryScript)) {
        throw "summarize-ai-changes.ps1 is missing; cannot refresh default AI change summary"
    }

    & $summaryScript -InputDir ".alaric/changes" -OutputPath ".alaric/changes/latest.json" -Limit 10 -Json | Out-Null
}

function Read-JsonSource {
    param(
        [string]$Name,
        [string]$Path
    )

    $absolute = Resolve-RepoPath $Path
    Assert-InRepo $absolute $Name
    Assert-GitIgnored $absolute $Name
    $relative = Get-RelativeRepoPath $absolute
    $safeRelative = ConvertTo-SafeText $relative

    if (-not (Test-WakeFileExists $absolute)) {
        return [pscustomobject]@{
            Name = $Name
            Path = $safeRelative
            Exists = $false
            Readable = $false
            Error = "missing"
            Data = $null
        }
    }

    try {
        $data = Read-Utf8JsonFile $absolute
        return [pscustomobject]@{
            Name = $Name
            Path = $safeRelative
            Exists = $true
            Readable = $true
            Error = ""
            Data = $data
        }
    } catch {
        return [pscustomobject]@{
            Name = $Name
            Path = $safeRelative
            Exists = $true
            Readable = $false
            Error = ConvertTo-SafeText ([string]$_.Exception.Message)
            Data = $null
        }
    }
}

function Test-ChangesSummaryFresh {
    $summaryAbsolute = Resolve-RepoPath $ChangesSummaryPath
    $fullAbsolute = Resolve-RepoPath $ChangesPath
    return Test-WakeSummaryFresh $summaryAbsolute $fullAbsolute
}

function Read-ChangesJsonSource {
    if (Test-ChangesSummaryFresh) {
        return Read-JsonSource "ChangesSummaryPath" $ChangesSummaryPath
    }

    return Read-JsonSource "ChangesPath" $ChangesPath
}

function Test-WorktreeSummaryFresh {
    $summaryAbsolute = Resolve-RepoPath $WorktreeSummaryPath
    $fullAbsolute = Resolve-RepoPath $WorktreePath
    return Test-WakeSummaryFresh $summaryAbsolute $fullAbsolute
}

function Read-WorktreeJsonSource {
    if (Test-WorktreeSummaryFresh) {
        return Read-JsonSource "WorktreeSummaryPath" $WorktreeSummaryPath
    }

    return Read-JsonSource "WorktreePath" $WorktreePath
}

function Test-DoctorSummaryFresh {
    $summaryAbsolute = Resolve-RepoPath $DoctorSummaryPath
    $fullAbsolute = Resolve-RepoPath $DoctorPath
    return Test-WakeSummaryFresh $summaryAbsolute $fullAbsolute
}

function Read-DoctorJsonSource {
    if (Test-DoctorSummaryFresh) {
        return Read-JsonSource "DoctorSummaryPath" $DoctorSummaryPath
    }

    return Read-JsonSource "DoctorPath" $DoctorPath
}

function Test-RegressionSummaryFresh {
    $summaryAbsolute = Resolve-RepoPath $RegressionSummaryPath
    $fullAbsolute = Resolve-RepoPath $RegressionPath
    return Test-WakeSummaryFresh $summaryAbsolute $fullAbsolute
}

function Read-RegressionJsonSource {
    if (Test-RegressionSummaryFresh) {
        return Read-JsonSource "RegressionSummaryPath" $RegressionSummaryPath
    }

    return Read-JsonSource "RegressionPath" $RegressionPath
}

function Test-WorktreeReviewDecisionSummaryFresh {
    $summaryAbsolute = Resolve-RepoPath $WorktreeReviewDecisionSummaryPath
    $historyAbsolute = Resolve-RepoPath $WorktreeReviewDecisionHistoryPath
    return Test-WakeSummaryFresh $summaryAbsolute $historyAbsolute
}

function Read-WorktreeReviewDecisionHistorySource {
    if (Test-WorktreeReviewDecisionSummaryFresh) {
        return Read-JsonSource "WorktreeReviewDecisionSummaryPath" $WorktreeReviewDecisionSummaryPath
    }

    return Read-JsonLinesSource "WorktreeReviewDecisionHistoryPath" $WorktreeReviewDecisionHistoryPath
}

function Read-JsonLinesSource {
    param(
        [string]$Name,
        [string]$Path
    )

    $absolute = Resolve-RepoPath $Path
    Assert-InRepo $absolute $Name
    Assert-GitIgnored $absolute $Name
    $relative = Get-RelativeRepoPath $absolute
    $safeRelative = ConvertTo-SafeText $relative

    if (-not (Test-WakeFileExists $absolute)) {
        return [pscustomobject]@{
            Name = $Name
            Path = $safeRelative
            Exists = $false
            Readable = $false
            Error = "missing"
            Data = [pscustomobject]@{ records = @(); parse_errors = @() }
        }
    }

    $records = [System.Collections.Generic.List[object]]::new()
    $parseErrors = [System.Collections.Generic.List[object]]::new()
    try {
        $lineNumber = 0
        foreach ($line in [System.IO.File]::ReadLines($absolute, [System.Text.Encoding]::UTF8)) {
            $lineNumber++
            if ([string]::IsNullOrWhiteSpace($line)) {
                continue
            }
            try {
                $records.Add(($line | ConvertFrom-Json)) | Out-Null
            } catch {
                $parseErrors.Add([ordered]@{
                        line  = $lineNumber
                        error = ConvertTo-SafeText ([string]$_.Exception.Message)
                    }) | Out-Null
            }
        }
        return [pscustomobject]@{
            Name = $Name
            Path = $safeRelative
            Exists = $true
            Readable = $true
            Error = ""
            Data = [pscustomobject]@{
                records = @($records)
                parse_errors = @($parseErrors)
            }
        }
    } catch {
        return [pscustomobject]@{
            Name = $Name
            Path = $safeRelative
            Exists = $true
            Readable = $false
            Error = ConvertTo-SafeText ([string]$_.Exception.Message)
            Data = [pscustomobject]@{ records = @(); parse_errors = @() }
        }
    }
}

function New-SourceReport {
    param([object]$Source)

    [ordered]@{
        path     = $Source.Path
        exists   = [bool]$Source.Exists
        readable = [bool]$Source.Readable
        error    = [string]$Source.Error
    }
}

function Add-Finding {
    param(
        [System.Collections.Generic.List[object]]$Findings,
        [string]$Status,
        [string]$Category,
        [string]$Source,
        [string]$Message,
        [string]$Detail = ""
    )

    if ($Status -eq "pass") {
        return
    }
    $Findings.Add([ordered]@{
            status   = $Status
            category = $Category
            source   = $Source
            message  = ConvertTo-SafeText $Message
            detail   = ConvertTo-SafeText $Detail
        }) | Out-Null
}

function Add-SourceReadFinding {
    param(
        [System.Collections.Generic.List[object]]$Findings,
        [object]$Source
    )

    if (-not $Source.Exists) {
        Add-Finding $Findings "review" "source_missing" $Source.Name "$($Source.Path) is missing"
        return
    }
    if (-not $Source.Readable) {
        Add-Finding $Findings "review" "source_parse_error" $Source.Name "$($Source.Path) could not be parsed"
    }
}

function ConvertTo-ChangeRecordSummary {
    param(
        [object]$Record,
        [int]$ToolSummaryLimit = 10
    )

    if ($null -eq $Record) {
        return $null
    }

    $validation = Get-PropertyValue $Record "validation"
    $toolSummary = @()
    foreach ($item in @((Get-PropertyValue $Record "tool_summary" @()) | Select-Object -First $ToolSummaryLimit)) {
        $safe = ConvertTo-SafeText ([string]$item)
        if (-not [string]::IsNullOrWhiteSpace($safe)) {
            $toolSummary += $safe
        }
    }

    [ordered]@{
        file                 = ConvertTo-SafeText ([string](Get-PropertyValue $Record "file" ""))
        created_at           = [string](Get-PropertyValue $Record "created_at" "")
        branch               = ConvertTo-SafeText ([string](Get-PropertyValue $Record "branch" ""))
        goal                 = ConvertTo-SafeText ([string](Get-PropertyValue $Record "goal" ""))
        changed_count        = [int](Get-PropertyValue $Record "changed_count" 0)
        changed_files_source = [string](Get-PropertyValue $Record "changed_files_source" "worktree")
        tool_summary         = @($toolSummary)
        validation           = [ordered]@{
            command          = ConvertTo-SafeText ([string](Get-PropertyValue $validation "command" ""))
            status           = [string](Get-PropertyValue $validation "status" "unknown")
            failure_category = [string](Get-PropertyValue $validation "failure_category" "unknown")
        }
    }
}

function Get-ChangesSummary {
    param(
        [object]$Source,
        [System.Collections.Generic.List[object]]$Findings
    )

    Add-SourceReadFinding $Findings $Source
    if (-not $Source.Readable) {
        return [ordered]@{
            total_records     = 0
            recent_count      = 0
            parse_error_count = 0
            status_counts     = [ordered]@{}
            failure_counts    = [ordered]@{}
            latest_change     = $null
            recent_changes    = @()
        }
    }

    $data = $Source.Data
    $latest = Get-PropertyValue $data "latest"
    $validation = Get-PropertyValue $latest "validation"
    $validationStatus = [string](Get-PropertyValue $validation "status" "unknown")
    $failureCategory = [string](Get-PropertyValue $validation "failure_category" "unknown")
    $totalRecords = [int](Get-PropertyValue $data "total_records" 0)
    $parseErrorCount = [int](Get-PropertyValue $data "parse_error_count" (Get-ArrayCount (Get-PropertyValue $data "parse_errors")))

    if ($totalRecords -eq 0) {
        Add-Finding $Findings "review" "changes_empty" "changes" "no AI change records have been summarized"
    }
    if ($parseErrorCount -gt 0) {
        Add-Finding $Findings "review" "changes_parse_error" "changes" "$parseErrorCount AI change record(s) could not be parsed"
    }
    if ($validationStatus -match '^(fail|block)$') {
        Add-Finding $Findings "block" "validation_failed" "changes" "latest AI change validation status is $validationStatus"
    } elseif ($validationStatus -notmatch '^(pass|unknown)$') {
        Add-Finding $Findings "review" "validation_review" "changes" "latest AI change validation status is $validationStatus"
    }

    $latestChange = $null
    if ($null -ne $latest) {
        $latestChange = ConvertTo-ChangeRecordSummary $latest 10
    }

    $recentChanges = @()
    foreach ($record in @((Get-PropertyValue $data "recent_records" @()) | Select-Object -First 5)) {
        $summary = ConvertTo-ChangeRecordSummary $record 3
        if ($null -ne $summary) {
            $recentChanges += $summary
        }
    }

    [ordered]@{
        total_records     = $totalRecords
        recent_count      = Get-ArrayCount (Get-PropertyValue $data "recent_records")
        parse_error_count = $parseErrorCount
        status_counts     = ConvertTo-OrderedMap (Get-PropertyValue $data "status_counts")
        failure_counts    = ConvertTo-OrderedMap (Get-PropertyValue $data "failure_counts")
        latest_change     = $latestChange
        recent_changes    = @($recentChanges)
    }
}

function Get-WorktreeReviewPlanSummary {
    param(
        [object]$Source,
        [System.Collections.Generic.List[object]]$Findings
    )

    if (-not $Source.Exists) {
        return [ordered]@{
            exists                        = $false
            status                        = "missing"
            total_count                   = 0
            group_count                   = 0
            output_path                   = ""
            markdown_path                 = ""
            destructive_command_generated = $false
        }
    }

    Add-SourceReadFinding $Findings $Source
    if (-not $Source.Readable) {
        return [ordered]@{
            exists                        = $true
            status                        = "unknown"
            total_count                   = 0
            group_count                   = 0
            output_path                   = ""
            markdown_path                 = ""
            destructive_command_generated = $false
        }
    }

    $data = $Source.Data
    $policy = Get-PropertyValue $data "sensitive_policy"
    [ordered]@{
        exists                        = $true
        status                        = [string](Get-PropertyValue $data "status" "unknown")
        total_count                   = [int](Get-PropertyValue $data "total_count" 0)
        group_count                   = [int](Get-PropertyValue $data "group_count" 0)
        worktree_fingerprint          = ConvertTo-SafeText ([string](Get-PropertyValue $data "worktree_fingerprint" ""))
        worktree_fingerprint_algorithm = ConvertTo-SafeText ([string](Get-PropertyValue $data "worktree_fingerprint_algorithm" ""))
        output_path                   = ConvertTo-SafeText ([string](Get-PropertyValue $data "output_path" ""))
        markdown_path                 = ConvertTo-SafeText ([string](Get-PropertyValue $data "markdown_path" ""))
        destructive_command_generated = [bool](Get-PropertyValue $policy "destructive_command_generated" $false)
    }
}

function Get-WorktreeReviewDecisionSummary {
    param(
        [object]$Source,
        [System.Collections.Generic.List[object]]$Findings
    )

    if (-not $Source.Exists) {
        return [ordered]@{
            exists                        = $false
            status                        = "missing"
            failure_category              = "missing"
            error                         = ""
            decision_id                   = ""
            recorded_at                   = ""
            group_id                      = ""
            area                          = ""
            review_command                = ""
            diff_command                  = ""
            validation_command            = ""
            decision_commands             = ConvertTo-SafeDecisionCommands $null
            decision                      = "missing"
            validation_status             = "unknown"
            record_command                = ""
            executes_decision             = $false
            destructive_command_generated = $false
        }
    }

    if (-not $Source.Readable) {
        Add-SourceReadFinding $Findings $Source
        return [ordered]@{
            exists                        = $true
            status                        = "unknown"
            failure_category              = "unknown"
            error                         = ""
            decision_id                   = ""
            recorded_at                   = ""
            group_id                      = ""
            area                          = ""
            review_command                = ""
            diff_command                  = ""
            validation_command            = ""
            decision_commands             = ConvertTo-SafeDecisionCommands $null
            decision                      = "unknown"
            validation_status             = "unknown"
            record_command                = ""
            executes_decision             = $false
            destructive_command_generated = $false
        }
    }

    $data = $Source.Data
    $group = Get-PropertyValue $data "group"
    $decision = Get-PropertyValue $data "decision"
    $decisionStatus = [string](Get-PropertyValue $data "status" "pass")
    $failureCategory = [string](Get-PropertyValue $data "failure_category" "none")
    $errorMessage = ConvertTo-SafeText ([string](Get-PropertyValue $data "error" ""))
    if ($decisionStatus -eq "fail") {
        Add-Finding $Findings "review" "worktree_review_decision_failed" "worktree_review_decision" "Latest worktree review decision recorder attempt failed" $errorMessage
    }
    [ordered]@{
        exists                        = $true
        status                        = $decisionStatus
        failure_category              = $failureCategory
        error                         = $errorMessage
        decision_id                   = ConvertTo-SafeText ([string](Get-PropertyValue $data "decision_id" ""))
        recorded_at                   = [string](Get-PropertyValue $data "recorded_at" "")
        group_id                      = ConvertTo-SafeText ([string](Get-PropertyValue $group "id" ""))
        area                          = ConvertTo-SafeText ([string](Get-PropertyValue $group "area" ""))
        review_command                = ConvertTo-SafeText ([string](Get-PropertyValue $group "review_command" ""))
        diff_command                  = ConvertTo-SafeText ([string](Get-PropertyValue $group "diff_command" ""))
        validation_command            = ConvertTo-SafeText ([string](Get-PropertyValue $group "validation_command" ""))
        group_fingerprint             = ConvertTo-SafeText ([string](Get-PropertyValue $group "group_fingerprint" ""))
        decision_commands             = ConvertTo-SafeDecisionCommands (Get-PropertyValue $group "decision_commands")
        decision                      = [string](Get-PropertyValue $decision "value" "unknown")
        validation_status             = [string](Get-PropertyValue $decision "validation_status" "unknown")
        record_command                = ConvertTo-SafeText ([string](Get-PropertyValue $decision "record_command" ""))
        executes_decision             = [bool](Get-PropertyValue $decision "executes_decision" $false)
        destructive_command_generated = [bool](Get-PropertyValue $decision "destructive_command_generated" $false)
    }
}

function Get-WorktreeReviewDecisionHistorySummary {
    param(
        [object]$Source,
        [System.Collections.Generic.List[object]]$Findings
    )

    if (-not $Source.Exists) {
        return [ordered]@{
            exists            = $false
            status            = "missing"
            total_count       = 0
            recent_count      = 0
            parse_error_count = 0
            recent_decisions  = @()
        }
    }

    Add-SourceReadFinding $Findings $Source
    if (-not $Source.Readable) {
        return [ordered]@{
            exists            = $true
            status            = "unknown"
            total_count       = 0
            recent_count      = 0
            parse_error_count = 0
            recent_decisions  = @()
        }
    }

    $records = @(Get-PropertyValue $Source.Data "records" @())
    $totalCount = [int](Get-PropertyValue $Source.Data "total_count" $records.Count)
    $parseErrors = @(Get-PropertyValue $Source.Data "parse_errors" @())
    if ($parseErrors.Count -gt 0) {
        Add-Finding $Findings "review" "worktree_review_decision_history_parse" "worktree_review_decision" "$($parseErrors.Count) worktree review decision history record(s) could not be parsed"
    }

    $recent = @($records |
        Sort-Object -Property @{ Expression = { [string](Get-PropertyValue $_ "recorded_at" "") }; Descending = $true } |
        Select-Object -First 5 |
        ForEach-Object {
            $group = Get-PropertyValue $_ "group"
            $decision = Get-PropertyValue $_ "decision"
            [ordered]@{
                decision_id       = ConvertTo-SafeText ([string](Get-PropertyValue $_ "decision_id" ""))
                recorded_at       = [string](Get-PropertyValue $_ "recorded_at" "")
                status            = [string](Get-PropertyValue $_ "status" "pass")
                failure_category  = [string](Get-PropertyValue $_ "failure_category" "none")
                group_id          = ConvertTo-SafeText ([string](Get-PropertyValue $group "id" ""))
                area              = ConvertTo-SafeText ([string](Get-PropertyValue $group "area" ""))
                group_fingerprint = ConvertTo-SafeText ([string](Get-PropertyValue $group "group_fingerprint" ""))
                decision          = [string](Get-PropertyValue $decision "value" "unknown")
                validation_status = [string](Get-PropertyValue $decision "validation_status" "unknown")
                executes_decision = [bool](Get-PropertyValue $decision "executes_decision" $false)
                destructive_command_generated = [bool](Get-PropertyValue $decision "destructive_command_generated" $false)
            }
        })

    $historyStatus = "pass"
    if ($parseErrors.Count -gt 0) {
        $historyStatus = "review"
    }

    [ordered]@{
        exists            = $true
        status            = $historyStatus
        total_count       = $totalCount
        recent_count      = $recent.Count
        parse_error_count = $parseErrors.Count
        recent_decisions  = @($recent)
    }
}

function New-EmptyWorktreeReviewDecisionCoverage {
    param(
        [bool]$Exists = $false,
        [string]$Status = "missing"
    )

    [ordered]@{
        exists            = $Exists
        status            = $Status
        worktree_fingerprint = ""
        group_fingerprint_algorithm = ""
        group_count       = 0
        covered_count     = 0
        pending_count     = 0
        failed_count      = 0
        decision_counts   = @()
        validation_counts = @()
        next_pending_group = [ordered]@{ exists = $false }
        pending_groups    = @()
    }
}

function ConvertTo-CountItems {
    param([hashtable]$Counts)

    if ($null -eq $Counts) {
        return @()
    }
    return @($Counts.GetEnumerator() |
        Sort-Object -Property Name |
        ForEach-Object {
            [ordered]@{
                name  = ConvertTo-SafeText ([string]$_.Key)
                count = [int]$_.Value
            }
        })
}

function New-WorktreeReviewCoverageGroupSummary {
    param(
        [object]$Group,
        [object]$DecisionRecord = $null,
        [string]$Status = "pending"
    )

    $decision = Get-PropertyValue $DecisionRecord "decision"
    $decisionCommands = Get-PropertyValue $Group "decision_commands"
    $recordCommand = [string](Get-PropertyValue $decision "record_command" "")
    if ([string]::IsNullOrWhiteSpace($recordCommand)) {
        $recordCommand = [string](Get-PropertyValue $decisionCommands "needs_review" "")
    }

    [ordered]@{
        exists             = $true
        group_id           = ConvertTo-SafeText ([string](Get-PropertyValue $Group "id" ""))
        area               = ConvertTo-SafeText ([string](Get-PropertyValue $Group "area" ""))
        count              = [int](Get-PropertyValue $Group "count" 0)
        status             = $Status
        decision           = [string](Get-PropertyValue $decision "value" "pending")
        validation_status  = [string](Get-PropertyValue $decision "validation_status" "unknown")
        recorded_at        = [string](Get-PropertyValue $DecisionRecord "recorded_at" "")
        group_fingerprint  = ConvertTo-SafeText ([string](Get-PropertyValue $Group "group_fingerprint" ""))
        diff_command       = ConvertTo-SafeText ([string](Get-PropertyValue $Group "diff_command" ""))
        validation_command = ConvertTo-SafeText ([string](Get-PropertyValue $Group "validation_command" ""))
        record_command     = ConvertTo-SafeText $recordCommand
    }
}

function Get-WorktreeReviewDecisionCoverage {
    param(
        [object]$ReviewPlanSource,
        [object]$ReviewDecisionHistorySource,
        [System.Collections.Generic.List[object]]$Findings
    )

    if (-not $ReviewPlanSource.Exists) {
        return New-EmptyWorktreeReviewDecisionCoverage
    }
    if (-not $ReviewPlanSource.Readable) {
        return New-EmptyWorktreeReviewDecisionCoverage $true "unknown"
    }

    $planData = $ReviewPlanSource.Data
    $groups = @(Get-PropertyValue $planData "groups" @())
    $fingerprint = ConvertTo-SafeText ([string](Get-PropertyValue $planData "worktree_fingerprint" ""))
    $groupFingerprintAlgorithm = ConvertTo-SafeText ([string](Get-PropertyValue $planData "group_fingerprint_algorithm" ""))
    if ($groups.Count -eq 0) {
        return [ordered]@{
            exists            = $true
            status            = "pass"
            worktree_fingerprint = $fingerprint
            group_fingerprint_algorithm = $groupFingerprintAlgorithm
            group_count       = 0
            covered_count     = 0
            pending_count     = 0
            failed_count      = 0
            decision_counts   = @()
            validation_counts = @()
            next_pending_group = [ordered]@{ exists = $false }
            pending_groups    = @()
        }
    }

    $records = @()
    if ($ReviewDecisionHistorySource.Exists -and $ReviewDecisionHistorySource.Readable) {
        $records = @(Get-PropertyValue $ReviewDecisionHistorySource.Data "records_by_group" @())
        if ($records.Count -eq 0) {
            $records = @(Get-PropertyValue $ReviewDecisionHistorySource.Data "records" @())
        }
    }

    $coveredCount = 0
    $failedCount = 0
    $pendingGroups = [System.Collections.Generic.List[object]]::new()
    $decisionCounts = @{}
    $validationCounts = @{}
    $recordsByGroup = @{}
    $recordsByGroupFingerprint = @{}

    foreach ($record in $records) {
        $recordGroup = Get-PropertyValue $record "group"
        $recordGroupId = [string](Get-PropertyValue $recordGroup "id" "")
        if (-not [string]::IsNullOrWhiteSpace($recordGroupId)) {
            if (-not $recordsByGroup.ContainsKey($recordGroupId)) {
                $recordsByGroup[$recordGroupId] = [System.Collections.Generic.List[object]]::new()
            }
            $recordsByGroup[$recordGroupId].Add($record) | Out-Null
        }
        $recordGroupFingerprint = [string](Get-PropertyValue $recordGroup "group_fingerprint" "")
        if (-not [string]::IsNullOrWhiteSpace($recordGroupFingerprint)) {
            if (-not $recordsByGroupFingerprint.ContainsKey($recordGroupFingerprint)) {
                $recordsByGroupFingerprint[$recordGroupFingerprint] = [System.Collections.Generic.List[object]]::new()
            }
            $recordsByGroupFingerprint[$recordGroupFingerprint].Add($record) | Out-Null
        }
    }

    foreach ($group in $groups) {
        $groupId = [string](Get-PropertyValue $group "id" "")
        $groupFingerprint = [string](Get-PropertyValue $group "group_fingerprint" "")
        $matching = $null
        $candidateRecords = [System.Collections.Generic.List[object]]::new()
        if ($recordsByGroup.ContainsKey($groupId)) {
            foreach ($record in $recordsByGroup[$groupId]) {
                $candidateRecords.Add($record) | Out-Null
            }
        }
        if ((-not [string]::IsNullOrWhiteSpace($groupFingerprint)) -and $recordsByGroupFingerprint.ContainsKey($groupFingerprint)) {
            foreach ($record in $recordsByGroupFingerprint[$groupFingerprint]) {
                $candidateRecords.Add($record) | Out-Null
            }
        }
        if ($candidateRecords.Count -gt 0) {
            $seenDecisionIds = @{}
            $candidates = @($candidateRecords |
                Sort-Object -Property @{ Expression = { [string](Get-PropertyValue $_ "recorded_at" "") }; Descending = $true })
            foreach ($candidate in $candidates) {
                $decisionId = [string](Get-PropertyValue $candidate "decision_id" "")
                if (-not [string]::IsNullOrWhiteSpace($decisionId)) {
                    if ($seenDecisionIds.ContainsKey($decisionId)) {
                        continue
                    }
                    $seenDecisionIds[$decisionId] = $true
                }
                $recordGroup = Get-PropertyValue $candidate "group"
                $recordPlan = Get-PropertyValue $candidate "review_plan"
                $recordFingerprint = [string](Get-PropertyValue $recordPlan "worktree_fingerprint" "")
                $recordGroupFingerprint = [string](Get-PropertyValue $recordGroup "group_fingerprint" "")
                $groupFingerprintMatches = (-not [string]::IsNullOrWhiteSpace($groupFingerprint)) -and (-not [string]::IsNullOrWhiteSpace($recordGroupFingerprint)) -and $recordGroupFingerprint -eq $groupFingerprint
                $globalFingerprintMatches = [string]::IsNullOrWhiteSpace($fingerprint) -or $recordFingerprint -eq $fingerprint
                $fingerprintMatches = $groupFingerprintMatches -or (([string]::IsNullOrWhiteSpace($groupFingerprint) -or [string]::IsNullOrWhiteSpace($recordGroupFingerprint)) -and $globalFingerprintMatches)
                if ($fingerprintMatches) {
                    $matching = $candidate
                    break
                }
            }
        }

        if ($null -eq $matching) {
            $pendingGroups.Add((New-WorktreeReviewCoverageGroupSummary $group $null "pending")) | Out-Null
            continue
        }

        $recordStatus = [string](Get-PropertyValue $matching "status" "pass")
        if ($recordStatus -eq "fail") {
            $failedCount++
            $pendingGroups.Add((New-WorktreeReviewCoverageGroupSummary $group $matching "failed")) | Out-Null
            continue
        }

        $coveredCount++
        $decision = Get-PropertyValue $matching "decision"
        $decisionValue = [string](Get-PropertyValue $decision "value" "unknown")
        $validationStatus = [string](Get-PropertyValue $decision "validation_status" "unknown")
        if (-not $decisionCounts.ContainsKey($decisionValue)) {
            $decisionCounts[$decisionValue] = 0
        }
        $decisionCounts[$decisionValue]++
        if (-not $validationCounts.ContainsKey($validationStatus)) {
            $validationCounts[$validationStatus] = 0
        }
        $validationCounts[$validationStatus]++
    }

    $pendingCount = $groups.Count - $coveredCount
    if ($pendingCount -gt 0) {
        Add-Finding $Findings "review" "worktree_review_decision_coverage" "worktree_review_decision" "$pendingCount current worktree review group(s) have no pass decision for this worktree fingerprint"
    }

    $nextPending = [ordered]@{ exists = $false }
    if ($pendingGroups.Count -gt 0) {
        $nextPending = $pendingGroups[0]
    }

    [ordered]@{
        exists            = $true
        status            = if ($pendingCount -gt 0 -or $failedCount -gt 0) { "review" } else { "pass" }
        worktree_fingerprint = $fingerprint
        group_fingerprint_algorithm = $groupFingerprintAlgorithm
        group_count       = $groups.Count
        covered_count     = $coveredCount
        pending_count     = $pendingCount
        failed_count      = $failedCount
        decision_counts   = @(ConvertTo-CountItems $decisionCounts)
        validation_counts = @(ConvertTo-CountItems $validationCounts)
        next_pending_group = $nextPending
        pending_groups    = @($pendingGroups | Select-Object -First 5)
    }
}

function Get-WorktreeSummary {
    param(
        [object]$Source,
        [object]$ReviewPlanSource,
        [object]$ReviewDecisionSource,
        [object]$ReviewDecisionHistorySource,
        [System.Collections.Generic.List[object]]$Findings
    )

    $reviewPlan = Get-WorktreeReviewPlanSummary $ReviewPlanSource $Findings
    $reviewDecision = Get-WorktreeReviewDecisionSummary $ReviewDecisionSource $Findings
    $reviewDecisionHistory = Get-WorktreeReviewDecisionHistorySummary $ReviewDecisionHistorySource $Findings
    $reviewDecisionCoverage = Get-WorktreeReviewDecisionCoverage $ReviewPlanSource $ReviewDecisionHistorySource $Findings
    if (-not $Source.Exists) {
        return [ordered]@{
            exists        = $false
            status        = "missing"
            total_count   = 0
            area_counts   = @()
            status_counts = @()
            review_groups = @()
            review_plan   = $reviewPlan
            review_decision = $reviewDecision
            review_decision_history = $reviewDecisionHistory
            review_decision_coverage = $reviewDecisionCoverage
            files         = @()
        }
    }

    Add-SourceReadFinding $Findings $Source
    if (-not $Source.Readable) {
        return [ordered]@{
            exists        = $true
            status        = "unknown"
            total_count   = 0
            area_counts   = @()
            status_counts = @()
            review_groups = @()
            review_plan   = $reviewPlan
            review_decision = $reviewDecision
            review_decision_history = $reviewDecisionHistory
            review_decision_coverage = $reviewDecisionCoverage
            files         = @()
        }
    }

    $data = $Source.Data
    $status = [string](Get-PropertyValue $data "status" "unknown")
    $totalCount = [int](Get-PropertyValue $data "total_count" 0)
    $worktreeFingerprint = ConvertTo-SafeText ([string](Get-PropertyValue $data "worktree_fingerprint" ""))
    $worktreeFingerprintAlgorithm = ConvertTo-SafeText ([string](Get-PropertyValue $data "worktree_fingerprint_algorithm" ""))
    $currentWorktreeFingerprint = ""
    if (-not [string]::IsNullOrWhiteSpace($worktreeFingerprint)) {
        if ($TrustFreshWorktreeInputs) {
            $currentWorktreeFingerprint = $worktreeFingerprint
        } else {
            try {
                $currentWorktreeFingerprint = Get-CurrentWorktreeFingerprint
                if ($currentWorktreeFingerprint -ne $worktreeFingerprint) {
                    Add-Finding $Findings "review" "worktree_summary_stale" "worktree" "Worktree summary is stale; refresh local worktree review before recording decisions"
                }
            } catch {
                Add-Finding $Findings "review" "worktree_fingerprint_check_failed" "worktree" "Could not compare worktree summary fingerprint" ([string]$_.Exception.Message)
            }
        }
    }
    $planFingerprint = [string](Get-PropertyValue $reviewPlan "worktree_fingerprint" "")
    if (-not [string]::IsNullOrWhiteSpace($planFingerprint) -and -not [string]::IsNullOrWhiteSpace($currentWorktreeFingerprint) -and $planFingerprint -ne $currentWorktreeFingerprint) {
        Add-Finding $Findings "review" "worktree_review_plan_stale" "worktree_review_plan" "Worktree review plan is stale; refresh local worktree review before recording decisions"
    }
    $rawFiles = @(Get-PropertyValue $data "files" @())
    if ($rawFiles.Count -eq 0 -and $ReviewPlanSource.Exists -and $ReviewPlanSource.Readable) {
        $rawFiles = @(@(Get-PropertyValue $ReviewPlanSource.Data "groups" @()) |
            ForEach-Object {
                $groupArea = [string](Get-PropertyValue $_ "area" "")
                @(Get-PropertyValue $_ "sample_files" @()) | ForEach-Object {
                    [pscustomobject]@{
                        status = [string](Get-PropertyValue $_ "status" "")
                        area   = $groupArea
                        path   = [string](Get-PropertyValue $_ "path" "")
                    }
                }
            })
    }
    $files = @($rawFiles |
        Select-Object -First 12 |
        ForEach-Object {
            [ordered]@{
                status = [string](Get-PropertyValue $_ "status" "")
                area   = [string](Get-PropertyValue $_ "area" "")
                path   = ConvertTo-SafeText ([string](Get-PropertyValue $_ "path" ""))
            }
        })
    $rawReviewGroups = @(Get-PropertyValue $data "review_groups" @())
    if ($rawReviewGroups.Count -eq 0 -and $ReviewPlanSource.Exists -and $ReviewPlanSource.Readable) {
        $rawReviewGroups = @(Get-PropertyValue $ReviewPlanSource.Data "groups" @())
    }
    $reviewGroups = @($rawReviewGroups |
        Select-Object -First 6 |
        ForEach-Object {
            $groupFiles = @(Get-PropertyValue $_ "files" @())
            if ($groupFiles.Count -eq 0) {
                $groupFiles = @(Get-PropertyValue $_ "sample_files" @())
            }
            $suggestedValidation = [string](Get-PropertyValue $_ "suggested_validation" "")
            if ([string]::IsNullOrWhiteSpace($suggestedValidation)) {
                $suggestedValidation = [string](Get-PropertyValue $_ "validation_command" "")
            }
            [ordered]@{
                area = [string](Get-PropertyValue $_ "area" "")
                count = [int](Get-PropertyValue $_ "count" 0)
                status_counts = @(Get-PropertyValue $_ "status_counts" @())
                files = @($groupFiles | Select-Object -First 6 | ForEach-Object {
                        [ordered]@{
                            status = [string](Get-PropertyValue $_ "status" "")
                            path = ConvertTo-SafeText ([string](Get-PropertyValue $_ "path" ""))
                        }
                    })
                suggested_validation = ConvertTo-SafeText $suggestedValidation
            }
        })

    [ordered]@{
        exists        = $true
        status        = $status
        total_count   = $totalCount
        worktree_fingerprint = $worktreeFingerprint
        worktree_fingerprint_algorithm = $worktreeFingerprintAlgorithm
        area_counts   = @(Get-PropertyValue $data "area_counts" @())
        status_counts = @(Get-PropertyValue $data "status_counts" @())
        review_groups = @($reviewGroups)
        review_plan   = $reviewPlan
        review_decision = $reviewDecision
        review_decision_history = $reviewDecisionHistory
        review_decision_coverage = $reviewDecisionCoverage
        files         = @($files)
    }
}

function Get-AgentReviewSummary {
    param(
        [object]$Source,
        [System.Collections.Generic.List[object]]$Findings
    )

    if (-not $Source.Exists) {
        return [ordered]@{
            exists              = $false
            status              = "missing"
            failure_category    = "missing"
            source_status       = "missing"
            next_action         = "none"
            pending_count       = 0
            ready_count         = 0
            manual_review_count = 0
            stale_count         = 0
            resolved_count      = 0
            scanned_sessions    = 0
            scanned_artifacts   = 0
            item_count          = 0
            items               = @()
            error               = ""
        }
    }

    Add-SourceReadFinding $Findings $Source
    if (-not $Source.Readable) {
        return [ordered]@{
            exists              = $true
            status              = "unknown"
            failure_category    = "source_parse_error"
            source_status       = "unknown"
            next_action         = "refresh_agent_reviews"
            pending_count       = 0
            ready_count         = 0
            manual_review_count = 0
            stale_count         = 0
            resolved_count      = 0
            scanned_sessions    = 0
            scanned_artifacts   = 0
            item_count          = 0
            items               = @()
            error               = ConvertTo-SafeText ([string]$Source.Error)
        }
    }

    $data = $Source.Data
    $reviews = Get-PropertyValue $data "agent_reviews"
    $status = ConvertTo-SafeText ([string](Get-PropertyValue $data "status" "unknown"))
    $failureCategory = ConvertTo-SafeText ([string](Get-PropertyValue $data "failure_category" "unknown"))
    if ($null -eq $reviews) {
        Add-Finding $Findings "review" "agent_reviews_missing" "agent_reviews" "Agent review summary report does not contain agent_reviews"
        return [ordered]@{
            exists              = $true
            status              = "review"
            failure_category    = "agent_reviews_missing"
            source_status       = "missing"
            next_action         = "refresh_agent_reviews"
            pending_count       = 0
            ready_count         = 0
            manual_review_count = 0
            stale_count         = 0
            resolved_count      = 0
            scanned_sessions    = 0
            scanned_artifacts   = 0
            item_count          = 0
            items               = @()
            error               = ""
        }
    }

    $pendingCount = [int](Get-PropertyValue $reviews "pending_count" 0)
    $manualReviewCount = [int](Get-PropertyValue $reviews "manual_review_count" 0)
    $staleCount = [int](Get-PropertyValue $reviews "stale_count" 0)
    $sourceStatus = ConvertTo-SafeText ([string](Get-PropertyValue $reviews "status" "unknown"))
    if ($pendingCount -gt 0 -or $sourceStatus -eq "attention") {
        Add-Finding $Findings "review" "agent_review_pending" "agent_reviews" "$pendingCount agent review item(s) need local action" ("manual=$manualReviewCount stale=$staleCount")
    } elseif ($status -eq "review" -and $failureCategory -notin @("server_unavailable", "none")) {
        Add-Finding $Findings "review" $failureCategory "agent_reviews" "Agent review summary status is review"
    }

    $items = @((Get-PropertyValue $reviews "items" @()) | Select-Object -First 10 | ForEach-Object {
            [ordered]@{
                session_id      = ConvertTo-SafeText ([string](Get-PropertyValue $_ "session_id" ""))
                session_title   = ConvertTo-SafeText ([string](Get-PropertyValue $_ "session_title" ""))
                thread_id       = ConvertTo-SafeText ([string](Get-PropertyValue $_ "thread_id" ""))
                agent_name      = ConvertTo-SafeText ([string](Get-PropertyValue $_ "agent_name" ""))
                agent_role      = ConvertTo-SafeText ([string](Get-PropertyValue $_ "agent_role" ""))
                run_status      = ConvertTo-SafeText ([string](Get-PropertyValue $_ "run_status" ""))
                review_status   = ConvertTo-SafeText ([string](Get-PropertyValue $_ "review_status" ""))
                review_action   = ConvertTo-SafeText ([string](Get-PropertyValue $_ "review_action" ""))
                review_reason   = ConvertTo-SafeText ([string](Get-PropertyValue $_ "review_reason" ""))
                worktree        = ConvertTo-SafeText ([string](Get-PropertyValue $_ "worktree" ""))
                worktree_exists = [bool](Get-PropertyValue $_ "worktree_exists" $false)
                file_count      = [int](Get-PropertyValue $_ "file_count" 0)
                files           = @((Get-PropertyValue $_ "files" @()) | Select-Object -First 8 | ForEach-Object { ConvertTo-SafeText ([string]$_) })
                truncated_files = [int](Get-PropertyValue $_ "truncated_files" 0)
                updated_at      = [int64](Get-PropertyValue $_ "updated_at" 0)
            }
        })

    [ordered]@{
        exists              = $true
        status              = $status
        failure_category    = $failureCategory
        source_status       = $sourceStatus
        next_action         = ConvertTo-SafeText ([string](Get-PropertyValue $reviews "next_action" "none"))
        pending_count       = $pendingCount
        ready_count         = [int](Get-PropertyValue $reviews "ready_count" 0)
        manual_review_count = $manualReviewCount
        stale_count         = $staleCount
        resolved_count      = [int](Get-PropertyValue $reviews "resolved_count" 0)
        scanned_sessions    = [int](Get-PropertyValue $reviews "scanned_sessions" 0)
        scanned_artifacts   = [int](Get-PropertyValue $reviews "scanned_artifacts" 0)
        item_count          = [int](Get-PropertyValue $reviews "item_count" @($items).Count)
        items               = @($items)
        error               = ConvertTo-SafeText ([string](Get-PropertyValue $data "error" ""))
    }
}

function ConvertTo-RaceRunSummary {
    param([object]$RaceRun)

    $existsDefault = $null -ne $RaceRun
    [ordered]@{
        exists             = [bool](Get-PropertyValue $RaceRun "exists" $existsDefault)
        executed           = [bool](Get-PropertyValue $RaceRun "executed" $false)
        status             = ConvertTo-SafeText ([string](Get-PropertyValue $RaceRun "status" "unknown"))
        exit_code          = Get-PropertyValue $RaceRun "exit_code" $null
        duration_ms        = [int64](Get-PropertyValue $RaceRun "duration_ms" 0)
        stores_full_output = [bool](Get-PropertyValue $RaceRun "stores_full_output" $false)
        command            = ConvertTo-SafeText ([string](Get-PropertyValue $RaceRun "command" ""))
        packages           = @(@(Get-PropertyValue $RaceRun "packages" @()) | Select-Object -First 8 | ForEach-Object {
                ConvertTo-SafeText ([string]$_)
            })
        recorded_at        = ConvertTo-SafeText ([string](Get-PropertyValue $RaceRun "recorded_at" ""))
    }
}

function ConvertTo-DoctorHealthReports {
    param([object]$HealthReports)

    $reports = @(Get-PropertyValue $HealthReports "reports" @())
    [ordered]@{
        reuse_window_seconds = [int](Get-PropertyValue $HealthReports "reuse_window_seconds" 0)
        reports              = @($reports | Where-Object { $null -ne $_ } | Select-Object -First 5 | ForEach-Object {
                $raceRun = Get-PropertyValue $_ "race_run"
                $lastRaceRun = Get-PropertyValue $_ "last_race_run"
                [ordered]@{
                    name             = ConvertTo-SafeText ([string](Get-PropertyValue $_ "name" ""))
                    path             = ConvertTo-SafeText ([string](Get-PropertyValue $_ "path" ""))
                    status           = ConvertTo-SafeText ([string](Get-PropertyValue $_ "status" "unknown"))
                    source           = ConvertTo-SafeText ([string](Get-PropertyValue $_ "source" "unknown"))
                    age_seconds      = [int](Get-PropertyValue $_ "age_seconds" -1)
                    pass_count       = [int](Get-PropertyValue $_ "pass_count" 0)
                    review_count     = [int](Get-PropertyValue $_ "review_count" 0)
                    block_count      = [int](Get-PropertyValue $_ "block_count" 0)
                    failure_category = ConvertTo-SafeText ([string](Get-PropertyValue $_ "failure_category" "none"))
                    reason           = ConvertTo-SafeText ([string](Get-PropertyValue $_ "reason" ""))
                    hints            = @(@(Get-PropertyValue $_ "hints" @()) | Select-Object -First 5 | ForEach-Object {
                            ConvertTo-SafeText ([string]$_)
                        })
                    next_actions     = @(@(Get-PropertyValue $_ "next_actions" @()) | Select-Object -First 5 | ForEach-Object {
                            [ordered]@{
                                id       = ConvertTo-SafeText ([string](Get-PropertyValue $_ "id" ""))
                                priority = ConvertTo-SafeText ([string](Get-PropertyValue $_ "priority" ""))
                                reason   = ConvertTo-SafeText ([string](Get-PropertyValue $_ "reason" ""))
                                command  = ConvertTo-SafeText ([string](Get-PropertyValue $_ "command" ""))
                            }
                        })
                    race_run         = ConvertTo-RaceRunSummary $raceRun
                    last_race_run    = ConvertTo-RaceRunSummary $lastRaceRun
                }
            })
    }
}

function ConvertTo-CheckSummary {
    param([object]$Check)

    [ordered]@{
        id          = [string](Get-PropertyValue $Check "id" "")
        status      = [string](Get-PropertyValue $Check "status" "unknown")
        message     = ConvertTo-SafeText ([string](Get-PropertyValue $Check "message" ""))
        detail      = ConvertTo-SafeText ([string](Get-PropertyValue $Check "detail" ""))
        duration_ms = [int64](Get-PropertyValue $Check "duration_ms" 0)
        elapsed_ms  = [int64](Get-PropertyValue $Check "elapsed_ms" 0)
    }
}

function Get-DoctorSummary {
    param(
        [object]$Source,
        [System.Collections.Generic.List[object]]$Findings
    )

    Add-SourceReadFinding $Findings $Source
    if (-not $Source.Readable) {
        return [ordered]@{
            status           = "unknown"
            pass_count       = 0
            review_count     = 0
            block_count      = 0
            attention_checks = @()
            duration_ms      = 0
            key_checks       = @()
            slow_checks      = @()
            health_reports   = ConvertTo-DoctorHealthReports $null
        }
    }

    $data = $Source.Data
    $summary = Get-PropertyValue $data "summary"
    if ($null -eq $summary) {
        $summary = $data
    }
    $checks = @(Get-PropertyValue $data "checks" @())
    $healthReports = ConvertTo-DoctorHealthReports (Get-PropertyValue $data "health_reports")
    $status = [string](Get-PropertyValue $summary "status" "unknown")
    $blockCount = [int](Get-PropertyValue $summary "block_count" 0)
    $reviewCount = [int](Get-PropertyValue $summary "review_count" 0)
    if ($blockCount -gt 0 -or $status -eq "block") {
        Add-Finding $Findings "block" "doctor_block" "doctor" "Doctor has $blockCount block check(s)"
    } elseif ($reviewCount -gt 0 -or $status -eq "review") {
        Add-Finding $Findings "review" "doctor_review" "doctor" "Doctor has $reviewCount review check(s)"
    } elseif ($status -ne "pass") {
        Add-Finding $Findings "review" "doctor_unknown" "doctor" "Doctor status is $status"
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
    $keySource = @(Get-PropertyValue $data "key_checks" @())
    $checksById = @{}
    foreach ($check in $checks) {
        $checkId = [string](Get-PropertyValue $check "id" "")
        if (-not [string]::IsNullOrWhiteSpace($checkId) -and -not $checksById.ContainsKey($checkId)) {
            $checksById[$checkId] = $check
        }
    }

    if ($keySource.Count -gt 0) {
        $keyChecks = @($keySource |
            Select-Object -First $keyCheckIds.Count |
            ForEach-Object {
                ConvertTo-CheckSummary $_
            })
    } else {
        $keyChecks = @()
        foreach ($id in $keyCheckIds) {
            if (-not $checksById.ContainsKey($id)) {
                continue
            }
            $check = $checksById[$id]
            $keyChecks += ConvertTo-CheckSummary $check
        }
    }

    $attentionSource = @(Get-PropertyValue $data "attention_checks" @())
    if ($attentionSource.Count -gt 0) {
        $attentionChecks = @($attentionSource |
            Select-Object -First 5 |
            ForEach-Object {
                ConvertTo-CheckSummary $_
            })
    } else {
        $attentionChecks = @($checks |
            Where-Object { $_.status -eq "block" -or $_.status -eq "review" } |
            Select-Object -First 5 |
            ForEach-Object {
                ConvertTo-CheckSummary $_
            })
    }
    $slowSource = @(Get-PropertyValue $data "slow_checks" @())
    if ($slowSource.Count -eq 0) {
        $slowSource = @($checks)
    }
    $slowChecks = @($slowSource |
        Sort-Object -Property @{ Expression = { [int64](Get-PropertyValue $_ "duration_ms" 0) }; Descending = $true } |
        Select-Object -First 5 |
        ForEach-Object {
            ConvertTo-CheckSummary $_
        })

    foreach ($check in @($attentionChecks)) {
        Add-Finding $Findings ([string]$check.status) "doctor_check" ("doctor/" + [string]$check.id) ([string]$check.message) ([string]$check.detail)
    }

    [ordered]@{
        status           = $status
        pass_count       = [int](Get-PropertyValue $summary "pass_count" 0)
        review_count     = $reviewCount
        block_count      = $blockCount
        attention_checks = @($attentionChecks)
        duration_ms      = [int64](Get-PropertyValue $summary "duration_ms" 0)
        key_checks       = @($keyChecks)
        slow_checks      = @($slowChecks)
        health_reports   = $healthReports
    }
}

function Get-RegressionSummary {
    param(
        [object]$Source,
        [System.Collections.Generic.List[object]]$Findings
    )

    if (-not $Source.Exists) {
        return [ordered]@{
            exists                   = $false
            status                   = "missing"
            pass_count               = 0
            review_count             = 0
            block_count              = 0
            duration_ms              = 0
            skip_repo_map_generation = $false
            trust_fresh_repo_map     = $false
            attention_checks         = @()
            slow_checks              = @()
        }
    }

    Add-SourceReadFinding $Findings $Source
    if (-not $Source.Readable) {
        return [ordered]@{
            exists                   = $true
            status                   = "unknown"
            pass_count               = 0
            review_count             = 0
            block_count              = 0
            duration_ms              = 0
            skip_repo_map_generation = $false
            trust_fresh_repo_map     = $false
            attention_checks         = @()
            slow_checks              = @()
        }
    }

    $data = $Source.Data
    $status = [string](Get-PropertyValue $data "status" "unknown")
    $blockCount = [int](Get-PropertyValue $data "block_count" 0)
    $reviewCount = [int](Get-PropertyValue $data "review_count" 0)
    $shouldScanRegressionChecks = $blockCount -gt 0 -or $reviewCount -gt 0 -or $status -notmatch '^(pass|missing)$'
    $attentionSource = @(Get-PropertyValue $data "attention_checks" @())
    $checks = @()
    if ($shouldScanRegressionChecks -and $attentionSource.Count -eq 0) {
        $checks = @(Get-PropertyValue $data "checks" @())
    }
    if ($blockCount -gt 0 -or $status -eq "block") {
        Add-Finding $Findings "block" "regression_block" "regression" "Agent regression has $blockCount block check(s)"
    } elseif ($reviewCount -gt 0 -or $status -eq "review") {
        Add-Finding $Findings "review" "regression_review" "regression" "Agent regression has $reviewCount review check(s)"
    } elseif ($status -notmatch '^(pass|missing)$') {
        Add-Finding $Findings "review" "regression_unknown" "regression" "Agent regression status is $status"
    }

    $attentionChecks = @()
    if ($attentionSource.Count -gt 0) {
        $attentionChecks = @($attentionSource |
            Select-Object -First 5 |
            ForEach-Object {
                [ordered]@{
                    id          = [string](Get-PropertyValue $_ "id" "")
                    status      = [string](Get-PropertyValue $_ "status" "unknown")
                    message     = ConvertTo-SafeText ([string](Get-PropertyValue $_ "message" ""))
                    detail      = ConvertTo-SafeText ([string](Get-PropertyValue $_ "detail" ""))
                    duration_ms = [int64](Get-PropertyValue $_ "duration_ms" 0)
                    elapsed_ms  = [int64](Get-PropertyValue $_ "elapsed_ms" 0)
                }
            })
    } elseif ($shouldScanRegressionChecks) {
        $attentionChecks = @($checks |
            Where-Object { $_.status -eq "block" -or $_.status -eq "review" } |
            Select-Object -First 5 |
            ForEach-Object {
                [ordered]@{
                    id          = [string]$_.id
                    status      = [string]$_.status
                    message     = ConvertTo-SafeText ([string]$_.message)
                    detail      = ConvertTo-SafeText ([string]$_.detail)
                    duration_ms = [int64](Get-PropertyValue $_ "duration_ms" 0)
                    elapsed_ms  = [int64](Get-PropertyValue $_ "elapsed_ms" 0)
                }
            })
    }
    $slowSource = @(Get-PropertyValue $data "slow_checks" @())
    if ($slowSource.Count -eq 0 -and $shouldScanRegressionChecks) {
        $slowSource = @($checks)
    }
    $slowChecks = @($slowSource |
        Sort-Object -Property @{ Expression = { [int64](Get-PropertyValue $_ "duration_ms" 0) }; Descending = $true } |
        Select-Object -First 5 |
        ForEach-Object {
            [ordered]@{
                id          = [string]$_.id
                status      = [string]$_.status
                message     = ConvertTo-SafeText ([string]$_.message)
                detail      = ConvertTo-SafeText ([string]$_.detail)
                duration_ms = [int64](Get-PropertyValue $_ "duration_ms" 0)
                elapsed_ms  = [int64](Get-PropertyValue $_ "elapsed_ms" 0)
            }
        })

    foreach ($check in @($attentionChecks)) {
        Add-Finding $Findings ([string]$check.status) "regression_check" ("regression/" + [string]$check.id) ([string]$check.message) ([string]$check.detail)
    }

    [ordered]@{
        exists                   = $true
        status                   = $status
        pass_count               = [int](Get-PropertyValue $data "pass_count" 0)
        review_count             = $reviewCount
        block_count              = $blockCount
        duration_ms              = [int64](Get-PropertyValue $data "duration_ms" 0)
        skip_repo_map_generation = [bool](Get-PropertyValue $data "skip_repo_map_generation" $false)
        trust_fresh_repo_map     = [bool](Get-PropertyValue $data "trust_fresh_repo_map" $false)
        attention_checks         = @($attentionChecks)
        slow_checks              = @($slowChecks)
    }
}

function Test-MaintenanceSubjectWorkflowName {
    param([string]$WorkflowName)

    if ([string]::IsNullOrWhiteSpace($WorkflowName)) {
        return $false
    }
    return $WorkflowName -in @(
        "agent-context",
        "change-gate",
        "quick-check",
        "maintenance-health",
        "wake-summary",
        "worktree-review"
    )
}

function Get-WorkflowSummary {
    param(
        [object]$Source,
        [System.Collections.Generic.List[object]]$Findings,
        [string]$FindingSource = "workflow",
        [string]$FindingLabel = "latest workflow",
        [switch]$Optional
    )

    if ($Optional -and -not $Source.Exists) {
        return [ordered]@{
            exists           = $false
            workflow         = ""
            status           = "missing"
            plan_only        = $false
            failure_category = "missing"
            duration_ms      = 0
            step_count       = 0
            failed_steps     = @()
            slow_steps       = @()
        }
    }
    Add-SourceReadFinding $Findings $Source
    if (-not $Source.Readable) {
        return [ordered]@{
            exists           = [bool]$Source.Exists
            workflow         = ""
            status           = "unknown"
            plan_only        = $false
            failure_category = "unknown"
            duration_ms      = 0
            step_count       = 0
            failed_steps     = @()
            slow_steps       = @()
        }
    }

    $data = $Source.Data
    $workflowName = [string](Get-PropertyValue $data "workflow" "")
    if ($Optional -and $FindingSource -eq "subject_workflow" -and (Test-MaintenanceSubjectWorkflowName $workflowName)) {
        return [ordered]@{
            exists           = $false
            workflow         = ""
            status           = "ignored"
            plan_only        = [bool](Get-PropertyValue $data "plan_only" $false)
            failure_category = "not_applicable"
            duration_ms      = 0
            step_count       = 0
            failed_steps     = @()
            slow_steps       = @()
        }
    }
    $status = [string](Get-PropertyValue $data "status" "unknown")
    $failureCategory = [string](Get-PropertyValue $data "failure_category" "unknown")
    $failedCategory = if ($FindingSource -eq "workflow") { "workflow_failed" } else { "subject_workflow_failed" }
    $unknownCategory = if ($FindingSource -eq "workflow") { "workflow_unknown" } else { "subject_workflow_unknown" }
    if ($status -eq "fail") {
        Add-Finding $Findings "block" $failedCategory $FindingSource "$FindingLabel report failed"
    } elseif ($status -notmatch '^(pass|planned)$') {
        Add-Finding $Findings "review" $unknownCategory $FindingSource "$FindingLabel status is $status"
    }

    $steps = @(Get-PropertyValue $data "steps" @())
    $failedSteps = @($steps |
        Where-Object { $_.status -eq "fail" } |
        Select-Object -First 5 |
        ForEach-Object {
            [ordered]@{
                index            = [int]$_.index
                description      = ConvertTo-SafeText ([string]$_.description)
                failure_category = [string]$_.failure_category
                exit_code        = $_.exit_code
                error            = ConvertTo-SafeText ([string]$_.error)
            }
        })
    $slowSteps = @($steps |
        Sort-Object -Property @{ Expression = { [int](Get-PropertyValue $_ "duration_ms" 0) }; Descending = $true } |
        Select-Object -First 3 |
        ForEach-Object {
            [ordered]@{
                index            = [int]$_.index
                description      = ConvertTo-SafeText ([string]$_.description)
                status           = [string]$_.status
                failure_category = [string]$_.failure_category
                duration_ms      = [int](Get-PropertyValue $_ "duration_ms" 0)
            }
        })

    [ordered]@{
        exists           = [bool]$Source.Exists
        workflow         = $workflowName
        status           = $status
        plan_only        = [bool](Get-PropertyValue $data "plan_only" $false)
        failure_category = $failureCategory
        duration_ms      = [int](Get-PropertyValue $data "duration_ms" 0)
        step_count       = Get-ArrayCount $steps
        failed_steps     = @($failedSteps)
        slow_steps       = @($slowSteps)
    }
}

function Resolve-OverallStatus {
    param([object[]]$Findings)

    if (@($Findings | Where-Object { $_.status -eq "block" }).Count -gt 0) {
        return "block"
    }
    if (@($Findings | Where-Object { $_.status -eq "review" }).Count -gt 0) {
        return "review"
    }
    return "pass"
}

function Resolve-FailureCategory {
    param(
        [object[]]$Findings,
        [string]$Status
    )

    if ($Status -eq "pass") {
        return "none"
    }
    $priority = if ($Status -eq "block") { "block" } else { "review" }
    $finding = @($Findings | Where-Object { $_.status -eq $priority } | Select-Object -First 1)
    if ($finding.Count -gt 0) {
        return [string]$finding[0].category
    }
    return "unknown"
}

function Add-RecommendedAction {
    param(
        [System.Collections.Generic.List[object]]$Actions,
        [string]$Id,
        [string]$Source,
        [string]$Priority,
        [string]$Reason,
        [string]$Command
    )

    if (@($Actions | Where-Object { $_.id -eq $Id }).Count -gt 0) {
        return
    }
    $Actions.Add([ordered]@{
            id       = $Id
            source   = $Source
            priority = $Priority
            reason   = ConvertTo-SafeText $Reason
            command  = ConvertTo-SafeText $Command
        }) | Out-Null
}

function Get-CountItemValue {
    param(
        [object]$Items,
        [string]$Name
    )

    foreach ($item in @($Items)) {
        if ([string](Get-PropertyValue $item "name" "") -eq $Name) {
            return [int](Get-PropertyValue $item "count" 0)
        }
    }
    return 0
}

function Test-WorktreeReviewCoverageComplete {
    param([object]$Worktree)

    $reviewCoverage = Get-PropertyValue $Worktree "review_decision_coverage"
    if (-not [bool](Get-PropertyValue $reviewCoverage "exists" $false)) {
        return $false
    }
    if ([string](Get-PropertyValue $reviewCoverage "status" "unknown") -ne "pass") {
        return $false
    }

    $groupCount = [int](Get-PropertyValue $reviewCoverage "group_count" 0)
    if ($groupCount -le 0) {
        return $false
    }
    if ([int](Get-PropertyValue $reviewCoverage "covered_count" 0) -ne $groupCount) {
        return $false
    }
    if ([int](Get-PropertyValue $reviewCoverage "pending_count" 0) -ne 0) {
        return $false
    }
    if ([int](Get-PropertyValue $reviewCoverage "failed_count" 0) -ne 0) {
        return $false
    }

    $validationPassCount = Get-CountItemValue (Get-PropertyValue $reviewCoverage "validation_counts" @()) "pass"
    return $validationPassCount -eq $groupCount
}

function Get-RecommendedActions {
    param(
        [object[]]$Findings,
        [object]$Worktree,
        [object]$Changes,
        [object]$AgentReviews,
        [object]$Doctor,
        [object]$Workflow,
        [object]$SubjectWorkflow,
        [object]$Regression
    )

    $actions = [System.Collections.Generic.List[object]]::new()
    $agentReviewPendingCount = [int](Get-PropertyValue $AgentReviews "pending_count" 0)
    if ($agentReviewPendingCount -gt 0) {
        $agentReviewPriority = "medium"
        $agentReviewManualCount = [int](Get-PropertyValue $AgentReviews "manual_review_count" 0)
        $agentReviewStaleCount = [int](Get-PropertyValue $AgentReviews "stale_count" 0)
        if ($agentReviewManualCount -gt 0 -or $agentReviewStaleCount -gt 0) {
            $agentReviewPriority = "high"
        }
        Add-RecommendedAction $actions "review-agent-worktrees" "agent_reviews" $agentReviewPriority "Subagent review queue has $agentReviewPendingCount pending item(s); manual=$agentReviewManualCount stale=$agentReviewStaleCount." "powershell -NoProfile -ExecutionPolicy Bypass -File scripts\show-wake-state.ps1"
    }
    $reviewCoverage = Get-PropertyValue $Worktree "review_decision_coverage"
    $coverageExists = [bool](Get-PropertyValue $reviewCoverage "exists" $false)
    $coveragePendingCount = [int](Get-PropertyValue $reviewCoverage "pending_count" 0)
    $coverageComplete = Test-WorktreeReviewCoverageComplete $Worktree
    $reviewPlan = Get-PropertyValue $Worktree "review_plan"
    $reviewPlanMarkdownPath = ConvertTo-SafeText ([string](Get-PropertyValue $reviewPlan "markdown_path" ""))
    $reviewPlanCommand = "powershell -NoProfile -ExecutionPolicy Bypass -File scripts\show-wake-state.ps1"
    if (-not [string]::IsNullOrWhiteSpace($reviewPlanMarkdownPath)) {
        $quotedReviewPlanMarkdownPath = "'" + ($reviewPlanMarkdownPath -replace "'", "''") + "'"
        $reviewPlanCommand = "powershell -NoProfile -ExecutionPolicy Bypass -Command `"Get-Content -LiteralPath $quotedReviewPlanMarkdownPath`""
    }
    $reviewDecision = Get-PropertyValue $Worktree "review_decision"
    if ([bool](Get-PropertyValue $reviewDecision "exists" $false)) {
        $decisionStatus = [string](Get-PropertyValue $reviewDecision "status" "pass")
        $decisionValue = [string](Get-PropertyValue $reviewDecision "decision" "unknown")
        $validationStatus = [string](Get-PropertyValue $reviewDecision "validation_status" "unknown")
        $groupId = [string](Get-PropertyValue $reviewDecision "group_id" "")
        $diffCommand = [string](Get-PropertyValue $reviewDecision "diff_command" "")
        $validationCommand = [string](Get-PropertyValue $reviewDecision "validation_command" "")
        $decisionCommands = Get-PropertyValue $reviewDecision "decision_commands"
        $discardRecordCommand = [string](Get-PropertyValue $decisionCommands "discard" "")
        if ([string]::IsNullOrWhiteSpace($diffCommand)) {
            $diffCommand = "powershell -NoProfile -ExecutionPolicy Bypass -File scripts\record-worktree-review-decision.ps1 -ListGroups"
        }
        if ($decisionStatus -eq "fail") {
            Add-RecommendedAction $actions "review-worktree-decision-error" "worktree_review_decision" "medium" "Latest worktree review decision recorder attempt failed; inspect available groups before retrying." $diffCommand
        } elseif ($decisionValue -in @("needs_review", "defer")) {
            if ($validationStatus -eq "pass") {
                if (-not $coverageExists) {
                    Add-RecommendedAction $actions "review-validated-worktree-decision-group" "worktree_review_decision" "medium" "Latest worktree review decision is validated; review the diff before accepting, deferring, or merging." $diffCommand
                }
            } elseif ($validationStatus -in @("not_run", "unknown", "review")) {
                if ([string]::IsNullOrWhiteSpace($validationCommand)) {
                    $validationCommand = $diffCommand
                }
                Add-RecommendedAction $actions "validate-worktree-decision-group" "worktree_review_decision" "medium" "Latest worktree review decision still needs validation before local review can be trusted." $validationCommand
            } else {
                Add-RecommendedAction $actions "review-worktree-decision-group" "worktree_review_decision" "medium" "Latest worktree review decision needs local review; validation status is $validationStatus." $diffCommand
            }
        } elseif ($decisionValue -in @("accept", "manual_merge") -and $validationStatus -ne "pass") {
            if ([string]::IsNullOrWhiteSpace($validationCommand)) {
                $validationCommand = $diffCommand
            }
            Add-RecommendedAction $actions "validate-worktree-decision-group" "worktree_review_decision" "high" "Latest worktree review decision should be validated before applying or marking resolved." $validationCommand
        } elseif ($validationStatus -in @("not_run", "unknown", "review")) {
            if ([string]::IsNullOrWhiteSpace($validationCommand)) {
                $validationCommand = $diffCommand
            }
            Add-RecommendedAction $actions "validate-worktree-decision-group" "worktree_review_decision" "medium" "Latest worktree review decision still needs validation before applying or marking resolved." $validationCommand
        } elseif ($decisionValue -eq "discard") {
            if ([string]::IsNullOrWhiteSpace($discardRecordCommand)) {
                $discardRecordCommand = "powershell -NoProfile -ExecutionPolicy Bypass -File scripts\record-worktree-review-decision.ps1 -GroupId " + $groupId + " -Decision discard -ValidationStatus " + $validationStatus
            }
            Add-RecommendedAction $actions "confirm-worktree-discard" "worktree_review_decision" "high" "Latest worktree review decision requests discard; explicit manual confirmation is required before destructive cleanup." $discardRecordCommand
        } elseif ($decisionValue -in @("accept", "manual_merge")) {
            Add-RecommendedAction $actions "confirm-worktree-acceptance" "worktree_review_decision" "medium" "Latest worktree review decision is ready for explicit local apply or manual merge flow." "powershell -NoProfile -ExecutionPolicy Bypass -File scripts\show-wake-state.ps1"
        }
    }
    if ($coverageExists -and $coveragePendingCount -gt 0) {
        $nextPendingGroup = Get-PropertyValue $reviewCoverage "next_pending_group"
        $pendingDiffCommand = [string](Get-PropertyValue $nextPendingGroup "diff_command" "")
        if ([string]::IsNullOrWhiteSpace($pendingDiffCommand)) {
            $pendingDiffCommand = [string](Get-PropertyValue $nextPendingGroup "record_command" "")
        }
        if ([string]::IsNullOrWhiteSpace($pendingDiffCommand)) {
            $pendingDiffCommand = "powershell -NoProfile -ExecutionPolicy Bypass -File scripts\record-worktree-review-decision.ps1 -ListGroups"
        }
        Add-RecommendedAction $actions "review-pending-worktree-decision-group" "worktree_review_decision_coverage" "medium" "Current worktree review plan has group(s) without a pass decision for this fingerprint; review the next pending group." $pendingDiffCommand
    }
    foreach ($finding in @($Findings)) {
        switch ([string]$finding.category) {
            "doctor_block" {
                Add-RecommendedAction $actions "run-doctor" "doctor" "high" "Doctor has blocking checks." "powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1"
            }
            "doctor_review" {
                $addedSpecificDoctorAction = $false
                $workingTreeReview = @($Doctor.attention_checks | Where-Object { $_.id -eq "git.working_tree" })
                if ($workingTreeReview.Count -gt 0) {
                    if ($coverageComplete) {
                        Add-RecommendedAction $actions "review-covered-worktree" "worktree_review_decision_coverage" "medium" "Working tree changes have full validated review group coverage; inspect the review plan before accepting, deferring, or continuing." $reviewPlanCommand
                    } elseif ($coverageExists -and $coveragePendingCount -gt 0) {
                        # The coverage action above already points at the next specific review group.
                    } else {
                        Add-RecommendedAction $actions "review-working-tree" "doctor" "medium" "Working tree has local changes; review before accepting or discarding work." "git status --short"
                    }
                    $addedSpecificDoctorAction = $true
                }
                $raceEnvReview = @($Doctor.attention_checks | Where-Object { $_.id -eq "race.env" })
                if ($raceEnvReview.Count -gt 0) {
                    $raceHealthReport = @($Doctor.health_reports.reports | Where-Object { $_.name -eq "race" } | Select-Object -First 1)
                    $raceNextAction = @()
                    if ($raceHealthReport.Count -gt 0 -and $null -ne $raceHealthReport[0]) {
                        $raceNextAction = @($raceHealthReport[0].next_actions | Where-Object { -not [string]::IsNullOrWhiteSpace([string]$_.command) } | Select-Object -First 1)
                    }
                    if ($raceNextAction.Count -gt 0 -and $null -ne $raceNextAction[0]) {
                        $raceActionReason = [string]$raceNextAction[0].reason
                        if ([string]::IsNullOrWhiteSpace($raceActionReason)) {
                            $raceActionReason = "Go race detector environment needs local cgo/gcc setup before race tests can run."
                        }
                        Add-RecommendedAction $actions "check-race-env" "doctor" "low" $raceActionReason ([string]$raceNextAction[0].command)
                    } else {
                        Add-RecommendedAction $actions "check-race-env" "doctor" "low" "Go race detector environment needs local cgo/gcc setup before race tests can run." "powershell -NoProfile -ExecutionPolicy Bypass -File scripts\check-go-race-env.ps1"
                    }
                    $addedSpecificDoctorAction = $true
                }
                if (-not $addedSpecificDoctorAction) {
                    Add-RecommendedAction $actions "run-doctor" "doctor" "medium" "Doctor has review checks." "powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1"
                }
            }
            "doctor_unknown" {
                Add-RecommendedAction $actions "run-doctor" "doctor" "medium" "Doctor status is not pass." "powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1"
            }
            "doctor_check" {
                continue
            }
            "regression_block" {
                Add-RecommendedAction $actions "run-agent-regression" "regression" "high" "Agent regression has blocking checks." "powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1"
            }
            "regression_review" {
                $repoMapReview = @($Regression.attention_checks | Where-Object { $_.id -eq "agent.repo_map" })
                if ($repoMapReview.Count -gt 0 -or [bool]$Regression.skip_repo_map_generation) {
                    Add-RecommendedAction $actions "run-full-agent-regression" "regression" "medium" "Latest Agent regression was reviewed or skipped repo map generation; run the full regression when ready." "powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1"
                } else {
                    Add-RecommendedAction $actions "run-agent-regression" "regression" "medium" "Agent regression has review checks." "powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -SkipRepoMapGeneration"
                }
            }
            "regression_unknown" {
                Add-RecommendedAction $actions "run-agent-regression" "regression" "medium" "Agent regression status is not pass." "powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -SkipRepoMapGeneration"
            }
            "regression_check" {
                continue
            }
            "workflow_failed" {
                $workflowName = [string]$Workflow.workflow
                if ([string]::IsNullOrWhiteSpace($workflowName)) {
                    $workflowName = "wake-summary"
                }
                Add-RecommendedAction $actions "rerun-workflow" "workflow" "high" "Latest workflow failed." "powershell -NoProfile -ExecutionPolicy Bypass -File scripts\run-local-workflow.ps1 -Name $workflowName"
            }
            "workflow_unknown" {
                Add-RecommendedAction $actions "refresh-wake-summary" "workflow" "medium" "Latest workflow status is unknown." "powershell -NoProfile -ExecutionPolicy Bypass -File scripts\run-local-workflow.ps1 -Name wake-summary"
            }
            "subject_workflow_failed" {
                $workflowName = [string]$SubjectWorkflow.workflow
                if ([string]::IsNullOrWhiteSpace($workflowName)) {
                    $workflowName = "wake-summary"
                }
                Add-RecommendedAction $actions "rerun-subject-workflow" "subject_workflow" "high" "Latest subject workflow failed." "powershell -NoProfile -ExecutionPolicy Bypass -File scripts\run-local-workflow.ps1 -Name $workflowName"
            }
            "subject_workflow_unknown" {
                Add-RecommendedAction $actions "review-subject-workflow" "subject_workflow" "medium" "Latest subject workflow status is unknown." "powershell -NoProfile -ExecutionPolicy Bypass -File scripts\show-wake-state.ps1"
            }
            "validation_failed" {
                $command = [string]$Changes.latest_change.validation.command
                if ([string]::IsNullOrWhiteSpace($command)) {
                    $command = "powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly"
                }
                Add-RecommendedAction $actions "rerun-latest-validation" "changes" "high" "Latest AI change validation failed." $command
            }
            "validation_review" {
                $command = [string]$Changes.latest_change.validation.command
                if ([string]::IsNullOrWhiteSpace($command)) {
                    $command = "powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly"
                }
                Add-RecommendedAction $actions "review-latest-validation" "changes" "medium" "Latest AI change validation needs review." $command
            }
            "changes_parse_error" {
                Add-RecommendedAction $actions "refresh-change-summary" "changes" "medium" "Some AI change records could not be parsed." "powershell -NoProfile -ExecutionPolicy Bypass -File scripts\summarize-ai-changes.ps1 -InputDir .alaric/changes -OutputPath .alaric/changes/latest.json -Limit 10"
            }
            "changes_empty" {
                Add-RecommendedAction $actions "record-ai-change" "changes" "low" "No AI change records have been summarized." "powershell -NoProfile -ExecutionPolicy Bypass -File scripts\record-ai-change.ps1 -Goal ""local progress"" -ValidationStatus unknown -FailureCategory unknown"
            }
            "source_missing" {
                Add-RecommendedAction $actions "refresh-wake-summary" ([string]$finding.source) "medium" "A wake source JSON file is missing." "powershell -NoProfile -ExecutionPolicy Bypass -File scripts\run-local-workflow.ps1 -Name wake-summary"
            }
            "source_parse_error" {
                Add-RecommendedAction $actions "refresh-wake-summary" ([string]$finding.source) "medium" "A wake source JSON file could not be parsed." "powershell -NoProfile -ExecutionPolicy Bypass -File scripts\run-local-workflow.ps1 -Name wake-summary"
            }
            "worktree_summary_stale" {
                Add-RecommendedAction $actions "refresh-worktree-review" "worktree" "high" "Worktree summary or review plan is stale." "powershell -NoProfile -ExecutionPolicy Bypass -File scripts\run-local-workflow.ps1 -Name worktree-review"
            }
            "worktree_review_plan_stale" {
                Add-RecommendedAction $actions "refresh-worktree-review" "worktree_review_plan" "high" "Worktree summary or review plan is stale." "powershell -NoProfile -ExecutionPolicy Bypass -File scripts\run-local-workflow.ps1 -Name worktree-review"
            }
            "worktree_fingerprint_check_failed" {
                Add-RecommendedAction $actions "refresh-worktree-review" "worktree" "medium" "Worktree fingerprint could not be compared." "powershell -NoProfile -ExecutionPolicy Bypass -File scripts\run-local-workflow.ps1 -Name worktree-review"
            }
            "worktree_review_decision_coverage" {
                continue
            }
            default {
                Add-RecommendedAction $actions "refresh-wake-summary" ([string]$finding.source) "low" "Wake overview has a finding without a specific recovery command." "powershell -NoProfile -ExecutionPolicy Bypass -File scripts\run-local-workflow.ps1 -Name wake-summary"
            }
        }
    }

    return @($actions | Select-Object -First 5)
}

Push-Location $repoRoot
try {
    Add-WakeStatePhaseTiming "script_startup"
    Invoke-ChangesSummaryRefresh
    Add-WakeStatePhaseTiming "changes_refresh"
    Initialize-GitIgnoreCache @($ChangesPath, $ChangesSummaryPath, $WorktreePath, $WorktreeSummaryPath, $WorktreeReviewPlanPath, $WorktreeReviewDecisionPath, $WorktreeReviewDecisionSummaryPath, $WorktreeReviewDecisionHistoryPath, $AgentReviewsPath, $DoctorSummaryPath, $DoctorPath, $WorkflowPath, $SubjectWorkflowPath, $RegressionSummaryPath, $RegressionPath, $OutputPath)
    $outputAbsolute = Resolve-RepoPath $OutputPath
    Assert-InRepo $outputAbsolute "OutputPath"
    Assert-GitIgnored $outputAbsolute "OutputPath"
    Add-WakeStatePhaseTiming "input_boundary"

    $findings = [System.Collections.Generic.List[object]]::new()
    $changesSource = Invoke-WakeStateTimedItem "changes" $script:WakeStateSourceReadTimings { Read-ChangesJsonSource }
    $worktreeSource = Invoke-WakeStateTimedItem "worktree" $script:WakeStateSourceReadTimings { Read-WorktreeJsonSource }
    $worktreeReviewPlanSource = Invoke-WakeStateTimedItem "worktree_review_plan" $script:WakeStateSourceReadTimings { Read-JsonSource "WorktreeReviewPlanPath" $WorktreeReviewPlanPath }
    $worktreeReviewDecisionSource = Invoke-WakeStateTimedItem "worktree_review_decision" $script:WakeStateSourceReadTimings { Read-JsonSource "WorktreeReviewDecisionPath" $WorktreeReviewDecisionPath }
    $worktreeReviewDecisionHistorySource = Invoke-WakeStateTimedItem "worktree_review_decision_history" $script:WakeStateSourceReadTimings { Read-WorktreeReviewDecisionHistorySource }
    $agentReviewsSource = Invoke-WakeStateTimedItem "agent_reviews" $script:WakeStateSourceReadTimings { Read-JsonSource "AgentReviewsPath" $AgentReviewsPath }
    $doctorSource = Invoke-WakeStateTimedItem "doctor" $script:WakeStateSourceReadTimings { Read-DoctorJsonSource }
    $workflowSource = Invoke-WakeStateTimedItem "workflow" $script:WakeStateSourceReadTimings { Read-JsonSource "WorkflowPath" $WorkflowPath }
    $subjectWorkflowSource = Invoke-WakeStateTimedItem "subject_workflow" $script:WakeStateSourceReadTimings { Read-JsonSource "SubjectWorkflowPath" $SubjectWorkflowPath }
    $regressionSource = Invoke-WakeStateTimedItem "regression" $script:WakeStateSourceReadTimings { Read-RegressionJsonSource }
    Add-WakeStatePhaseTiming "source_read"

    $changes = Invoke-WakeStateTimedItem "changes" $script:WakeStateSummaryBuildTimings { Get-ChangesSummary $changesSource $findings }
    $worktree = Invoke-WakeStateTimedItem "worktree" $script:WakeStateSummaryBuildTimings { Get-WorktreeSummary $worktreeSource $worktreeReviewPlanSource $worktreeReviewDecisionSource $worktreeReviewDecisionHistorySource $findings }
    $agentReviews = Invoke-WakeStateTimedItem "agent_reviews" $script:WakeStateSummaryBuildTimings { Get-AgentReviewSummary $agentReviewsSource $findings }
    $doctor = Invoke-WakeStateTimedItem "doctor" $script:WakeStateSummaryBuildTimings { Get-DoctorSummary $doctorSource $findings }
    $workflow = Invoke-WakeStateTimedItem "workflow" $script:WakeStateSummaryBuildTimings { Get-WorkflowSummary $workflowSource $findings }
    $subjectWorkflow = Invoke-WakeStateTimedItem "subject_workflow" $script:WakeStateSummaryBuildTimings { Get-WorkflowSummary $subjectWorkflowSource $findings "subject_workflow" "latest subject workflow" -Optional }
    $regression = Invoke-WakeStateTimedItem "regression" $script:WakeStateSummaryBuildTimings { Get-RegressionSummary $regressionSource $findings }
    Add-WakeStatePhaseTiming "summary_build"
    $status = Resolve-OverallStatus @($findings)
    $failureCategory = Resolve-FailureCategory @($findings) $status
    $recommendedActions = Get-RecommendedActions -Findings @($findings) -Worktree $worktree -Changes $changes -AgentReviews $agentReviews -Doctor $doctor -Workflow $workflow -SubjectWorkflow $subjectWorkflow -Regression $regression
    Add-WakeStatePhaseTiming "status_actions"
    $durationMs = [int64]$script:WakeStateStopwatch.ElapsedMilliseconds
    $phaseTimings = @($script:WakeStatePhaseTimings)
    $sourceReadTimings = @($script:WakeStateSourceReadTimings)
    $summaryBuildTimings = @($script:WakeStateSummaryBuildTimings)

    $report = [ordered]@{
        schema_version   = 1
        generated_at     = Get-Date -Format "o"
        duration_ms      = $durationMs
        phase_timings    = @($phaseTimings)
        source_read_timings = @($sourceReadTimings)
        summary_build_timings = @($summaryBuildTimings)
        output_path      = ConvertTo-SafeText (Get-RelativeRepoPath $outputAbsolute)
        status           = $status
        failure_category = $failureCategory
        sources          = [ordered]@{
            changes  = New-SourceReport $changesSource
            worktree = New-SourceReport $worktreeSource
            worktree_review_plan = New-SourceReport $worktreeReviewPlanSource
            worktree_review_decision = New-SourceReport $worktreeReviewDecisionSource
            worktree_review_decision_history = New-SourceReport $worktreeReviewDecisionHistorySource
            agent_reviews = New-SourceReport $agentReviewsSource
            doctor   = New-SourceReport $doctorSource
            workflow = New-SourceReport $workflowSource
            subject_workflow = New-SourceReport $subjectWorkflowSource
            regression = New-SourceReport $regressionSource
        }
        latest_change    = $changes.latest_change
        changes          = $changes
        worktree         = $worktree
        agent_reviews    = $agentReviews
        doctor           = $doctor
        workflow         = $workflow
        subject_workflow = $subjectWorkflow
        regression       = $regression
        findings         = @($findings)
        recommended_actions = @($recommendedActions)
        sensitive_policy = [ordered]@{
            stores_secret_value = $false
            stores_full_output  = $false
            stores_diff_content = $false
            output_git_ignored  = $true
        }
    }

    New-Item -ItemType Directory -Force -Path (Split-Path -Parent $outputAbsolute) | Out-Null
    $jsonText = $report | ConvertTo-Json -Depth 10
    $jsonText | Set-Content -LiteralPath $outputAbsolute -Encoding UTF8

    if ($Json) {
        $jsonText
    } else {
        Write-Host "wake-state-summary:ok status=$status failure=$failureCategory duration_ms=$durationMs output=$($report.output_path)"
    }
} finally {
    Pop-Location
}
