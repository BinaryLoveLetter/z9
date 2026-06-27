param(
    [string]$InputDir = ".alaric/changes",
    [string]$OutputPath = ".alaric/changes/latest.json",
    [string]$SummaryPath = ".alaric/changes/latest-summary.json",
    [int]$Limit = 20,
    [switch]$Json
)

$ErrorActionPreference = "Stop"

$scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$repoRoot = Resolve-Path (Join-Path $scriptDir "..")
$script:RepoRootFullPath = [System.IO.Path]::GetFullPath($repoRoot.Path).TrimEnd('\', '/')
$script:RepoRootPrefix = $script:RepoRootFullPath + [System.IO.Path]::DirectorySeparatorChar
$script:utf8NoBom = [System.Text.UTF8Encoding]::new($false)
$script:AiChangeSummaryStopwatch = [System.Diagnostics.Stopwatch]::StartNew()
$script:AiChangeSummaryLastElapsedMs = 0
$script:AiChangeSummaryPhaseTimings = [System.Collections.Generic.List[object]]::new()
$script:GitIgnoreCache = @{}
$script:GitIgnoreVerifiedFalse = @{}

function Add-AiChangeSummaryPhaseTiming {
    param([string]$Name)

    $elapsedMs = [int64]$script:AiChangeSummaryStopwatch.ElapsedMilliseconds
    $durationMs = $elapsedMs - [int64]$script:AiChangeSummaryLastElapsedMs
    if ($durationMs -lt 0) {
        $durationMs = 0
    }
    $script:AiChangeSummaryLastElapsedMs = $elapsedMs
    $script:AiChangeSummaryPhaseTimings.Add([ordered]@{
        name = $Name
        duration_ms = $durationMs
        elapsed_ms = $elapsedMs
    }) | Out-Null
}

function Get-AiChangeSummaryPhaseTimings {
    return @($script:AiChangeSummaryPhaseTimings)
}

function Resolve-RepoPath {
    param([string]$Path)

    if ([System.IO.Path]::IsPathRooted($Path)) {
        return [System.IO.Path]::GetFullPath($Path)
    }
    return [System.IO.Path]::GetFullPath((Join-Path $repoRoot $Path))
}

function Assert-InRepo {
    param(
        [string]$Path,
        [string]$Name
    )

    $root = [System.IO.Path]::GetFullPath($repoRoot.Path).TrimEnd('\', '/')
    $target = [System.IO.Path]::GetFullPath($Path).TrimEnd('\', '/')
    if (-not ($target.Equals($root, [System.StringComparison]::OrdinalIgnoreCase) -or $target.StartsWith($root + [System.IO.Path]::DirectorySeparatorChar, [System.StringComparison]::OrdinalIgnoreCase))) {
        throw "$Name must stay inside repository: $(ConvertTo-SafeText $Path)"
    }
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

function Assert-GitIgnored {
    param(
        [string]$Path,
        [string]$Name
    )

    $relative = Get-RelativeRepoPath $Path
    $normalized = $relative.Replace("\", "/")
    if ($script:GitIgnoreCache.ContainsKey($normalized)) {
        if ([bool]$script:GitIgnoreCache[$normalized]) {
            return
        }
        if ($script:GitIgnoreVerifiedFalse.ContainsKey($normalized)) {
            throw "$Name must be ignored by git before reading or writing AI change summaries: $(ConvertTo-SafeText $relative)"
        }
    }

    git check-ignore -q -- $relative
    $isIgnored = $LASTEXITCODE -eq 0
    $script:GitIgnoreCache[$normalized] = $isIgnored
    if ($isIgnored) {
        $script:GitIgnoreVerifiedFalse.Remove($normalized)
        return
    }
    $script:GitIgnoreVerifiedFalse[$normalized] = $true
    if (-not $isIgnored) {
        throw "$Name must be ignored by git before reading or writing AI change summaries: $(ConvertTo-SafeText $relative)"
    }
}

function Initialize-GitIgnoreCache {
    param([string[]]$Paths)

    $normalizedPaths = @($Paths |
        Where-Object { -not [string]::IsNullOrWhiteSpace($_) } |
        ForEach-Object {
            Assert-InRepo $_ "GitIgnoreCachePath"
            (Get-RelativeRepoPath $_).Replace("\", "/")
        } |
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

function Read-Utf8Text {
    param([string]$Path)

    return [System.IO.File]::ReadAllText($Path, [System.Text.Encoding]::UTF8)
}

function Read-Utf8JsonFile {
    param([string]$Path)

    $jsonText = Read-Utf8Text $Path
    return $jsonText | ConvertFrom-Json
}

function Write-Utf8TextFile {
    param(
        [string]$Path,
        [string]$Text
    )

    [System.IO.File]::WriteAllText($Path, $Text, $script:utf8NoBom)
}

function ConvertTo-RecordSummary {
    param(
        [object]$Record,
        [string]$RelativePath
    )

    $validationStatus = "unknown"
    $failureCategory = "unknown"
    $validationCommand = ""
    if ($null -ne $Record.validation) {
        if ($Record.validation.status) {
            $validationStatus = [string]$Record.validation.status
        }
        if ($Record.validation.failure_category) {
            $failureCategory = [string]$Record.validation.failure_category
        }
        if ($Record.validation.command) {
            $validationCommand = ConvertTo-SafeText ([string]$Record.validation.command)
        }
    }

    $toolSummary = @()
    foreach ($item in @($Record.tool_summary)) {
        $safe = ConvertTo-SafeText ([string]$item)
        if (-not [string]::IsNullOrWhiteSpace($safe)) {
            $toolSummary += $safe
        }
    }

    $changedCount = 0
    if ($null -ne $Record.changed_count) {
        $changedCount = [int]$Record.changed_count
    } elseif ($null -ne $Record.changed_files) {
        $changedCount = @($Record.changed_files).Count
    }
    $changedFilesSource = "worktree"
    if ($null -ne $Record.changed_files_source -and -not [string]::IsNullOrWhiteSpace([string]$Record.changed_files_source)) {
        $changedFilesSource = [string]$Record.changed_files_source
    }

    return [ordered]@{
        file             = ConvertTo-SafeText $RelativePath
        created_at       = [string]$Record.created_at
        branch           = [string]$Record.branch
        base_commit      = [string]$Record.base_commit
        goal             = ConvertTo-SafeText ([string]$Record.goal)
        validation       = [ordered]@{
            command          = $validationCommand
            status           = $validationStatus
            failure_category = $failureCategory
        }
        tool_summary     = @($toolSummary)
        changed_count    = $changedCount
        changed_files_source = $changedFilesSource
        sensitive_policy = [ordered]@{
            stores_diff_content = [bool]$Record.sensitive_policy.stores_diff_content
            stores_secret_value = [bool]$Record.sensitive_policy.stores_secret_value
        }
    }
}

function Test-ProbeChangeRecordPath {
    param(
        [string]$InputRoot,
        [string]$RecordPath
    )

    $root = [System.IO.Path]::GetFullPath($InputRoot).TrimEnd('\', '/')
    $target = [System.IO.Path]::GetFullPath($RecordPath)
    if (-not $target.StartsWith($root + [System.IO.Path]::DirectorySeparatorChar, [System.StringComparison]::OrdinalIgnoreCase)) {
        return $false
    }

    $relative = $target.Substring($root.Length).TrimStart('\', '/')
    if ([string]::IsNullOrWhiteSpace($relative)) {
        return $false
    }
    $segments = @($relative -split '[\\/]')
    if ($segments[-1] -match '(?i)^probe($|[-_.])') {
        return $true
    }
    if ($segments.Count -le 1) {
        return $false
    }

    for ($i = 0; $i -lt ($segments.Count - 1); $i++) {
        if ($segments[$i] -match '(?i)^probe($|[-_.])') {
            return $true
        }
    }
    return $false
}

function Test-ProbeChangeRecord {
    param([object]$Record)

    if ($null -eq $Record -or $null -eq $Record.goal) {
        return $false
    }
    $goal = [string]$Record.goal
    return [bool]($goal -match '(?i)(^probe($|[-_\s])|[-_\s]probe$)')
}

function ConvertTo-HexString {
    param([byte[]]$Bytes)

    $builder = [System.Text.StringBuilder]::new()
    foreach ($byte in $Bytes) {
        [void]$builder.Append($byte.ToString("x2"))
    }
    return $builder.ToString()
}

function Get-SortedJsonFileInfos {
    param([string]$Root)

    if (-not [System.IO.Directory]::Exists($Root)) {
        return @()
    }

    $rootFullPath = [System.IO.Path]::GetFullPath($Root)
    $paths = [string[]]@([System.IO.Directory]::EnumerateFiles($rootFullPath, "*.json", [System.IO.SearchOption]::AllDirectories))
    [System.Array]::Sort($paths, [System.StringComparer]::OrdinalIgnoreCase)

    $files = [System.Collections.Generic.List[object]]::new()
    foreach ($path in $paths) {
        $files.Add([System.IO.FileInfo]::new($path)) | Out-Null
    }
    return @($files)
}

function Get-RecordFileFingerprint {
    param(
        [string]$RelativePath,
        [int64]$Length,
        [int64]$ModifiedTicks
    )

    $fingerprintLine = "{0}`t{1}`t{2}" -f $RelativePath, $Length, $ModifiedTicks
    $sha256 = [System.Security.Cryptography.SHA256]::Create()
    try {
        $bytes = [System.Text.Encoding]::UTF8.GetBytes($fingerprintLine)
        return ConvertTo-HexString ($sha256.ComputeHash($bytes))
    } finally {
        $sha256.Dispose()
    }
}

function Get-RecordIndexKey {
    param(
        [string]$RelativePath,
        [string]$Fingerprint
    )

    return "$RelativePath`n$Fingerprint"
}

function ConvertTo-IndexedRecordSummary {
    param(
        [object]$Record,
        [string]$RelativePath,
        [string]$FileFingerprint
    )

    $summary = ConvertTo-RecordSummary $Record $RelativePath
    $summary["record_file_fingerprint_algorithm"] = "sha256:path-length-mtime-v1"
    $summary["record_file_fingerprint"] = $FileFingerprint
    return $summary
}

function New-AiChangeRecordFileSet {
    param(
        [string]$InputRoot,
        [string]$OutputFullPath,
        [string]$SummaryFullPath = ""
    )

    $candidateFiles = [System.Collections.Generic.List[object]]::new()
    $fingerprintLines = [System.Collections.Generic.List[string]]::new()
    $candidateFingerprints = @{}
    $excludedSummaryFiles = 0
    $excludedPathProbeRecords = 0
    $outputFullPath = [System.IO.Path]::GetFullPath($OutputFullPath)
    $summaryFullPath = ""
    if (-not [string]::IsNullOrWhiteSpace($SummaryFullPath)) {
        $summaryFullPath = [System.IO.Path]::GetFullPath($SummaryFullPath)
    }

    $sha256 = [System.Security.Cryptography.SHA256]::Create()
    try {
        foreach ($file in @(Get-SortedJsonFileInfos $InputRoot)) {
            $fileFullPath = [System.IO.Path]::GetFullPath($file.FullName)
            if ($fileFullPath -eq $outputFullPath -or (-not [string]::IsNullOrWhiteSpace($summaryFullPath) -and $fileFullPath -eq $summaryFullPath) -or $file.Name -ieq "latest.json" -or $file.Name -ieq "latest-summary.json") {
                $excludedSummaryFiles++
                continue
            }
            if (Test-ProbeChangeRecordPath $InputRoot $file.FullName) {
                $excludedPathProbeRecords++
                continue
            }

            $relative = Get-RelativeRepoPath $file.FullName
            $fingerprintLine = "{0}`t{1}`t{2}" -f $relative, [int64]$file.Length, [int64]$file.LastWriteTimeUtc.Ticks
            $fingerprintLines.Add($fingerprintLine) | Out-Null
            $candidateFingerprints[$relative] = ConvertTo-HexString ($sha256.ComputeHash([System.Text.Encoding]::UTF8.GetBytes($fingerprintLine)))
            $candidateFiles.Add($file) | Out-Null
        }

        $fingerprintText = [string]::Join("`n", @($fingerprintLines))
        $bytes = [System.Text.Encoding]::UTF8.GetBytes($fingerprintText)
        $fingerprint = ConvertTo-HexString ($sha256.ComputeHash($bytes))
    } finally {
        $sha256.Dispose()
    }

    return [ordered]@{
        fingerprint_algorithm       = "sha256:path-length-mtime-v1"
        fingerprint                 = $fingerprint
        candidate_files             = @($candidateFiles)
        candidate_file_fingerprints = $candidateFingerprints
        excluded_summary_files      = $excludedSummaryFiles
        excluded_path_probe_records = $excludedPathProbeRecords
    }
}

function Test-AiChangeSummaryCacheHit {
    param(
        [object]$Summary,
        [object]$FileSet,
        [string]$InputRelative,
        [string]$OutputRelative,
        [int]$RecentLimit
    )

    if ($null -eq $Summary -or $null -eq $FileSet) {
        return $false
    }
    if ($Summary.schema_version -ne 1) {
        return $false
    }
    if ([string]$Summary.input_dir -ne $InputRelative -or [string]$Summary.output_path -ne $OutputRelative) {
        return $false
    }
    if ([int]$Summary.recent_limit -ne $RecentLimit) {
        return $false
    }
    if ($null -eq $Summary.duration_ms -or $null -eq $Summary.phase_timings) {
        return $false
    }
    if ([string]$Summary.records_fingerprint_algorithm -ne [string]$FileSet.fingerprint_algorithm) {
        return $false
    }
    if ([string]$Summary.records_fingerprint -ne [string]$FileSet.fingerprint) {
        return $false
    }
    if ([int]$Summary.excluded_summary_files -ne [int]$FileSet.excluded_summary_files) {
        return $false
    }
    if ([string]$Summary.record_index_fingerprint_algorithm -ne "sha256:path-length-mtime-v1" -or $null -eq $Summary.record_index) {
        return $false
    }
    if ($null -eq $Summary.sensitive_policy) {
        return $false
    }
    if ([bool]$Summary.sensitive_policy.stores_diff_content -or [bool]$Summary.sensitive_policy.stores_secret_value) {
        return $false
    }
    return $true
}

function Write-ChangeSummaryReport {
    param(
        [object]$Summary,
        [string]$SummaryFullPath,
        [string]$FullOutputRelative,
        [object[]]$PhaseTimings = @(),
        [int64]$DurationMs = -1
    )

    if ($null -eq $Summary) {
        return
    }

    $parseErrors = @($Summary.parse_errors)
    $summaryPhaseTimings = @($PhaseTimings)
    if ($summaryPhaseTimings.Count -eq 0 -and $null -ne $Summary.phase_timings) {
        $summaryPhaseTimings = @($Summary.phase_timings)
    }
    $summaryDurationMs = $DurationMs
    if ($summaryDurationMs -lt 0 -and $null -ne $Summary.duration_ms) {
        $summaryDurationMs = [int64]$Summary.duration_ms
    }
    if ($summaryDurationMs -lt 0) {
        $summaryDurationMs = 0
    }
    $summaryRelative = ConvertTo-SafeText (Get-RelativeRepoPath $SummaryFullPath)
    $report = [ordered]@{
        schema_version = 1
        generated_at = Get-Date -Format "o"
        summary_of = ConvertTo-SafeText $FullOutputRelative
        input_dir = ConvertTo-SafeText ([string]$Summary.input_dir)
        output_path = $summaryRelative
        duration_ms = $summaryDurationMs
        phase_timings = @($summaryPhaseTimings)
        total_records = [int]$Summary.total_records
        excluded_summary_files = [int]$Summary.excluded_summary_files
        excluded_probe_records = [int]$Summary.excluded_probe_records
        recent_limit = [int]$Summary.recent_limit
        records_fingerprint_algorithm = ConvertTo-SafeText ([string]$Summary.records_fingerprint_algorithm)
        records_fingerprint = ConvertTo-SafeText ([string]$Summary.records_fingerprint)
        reused_record_summaries = [int]$Summary.reused_record_summaries
        parsed_record_summaries = [int]$Summary.parsed_record_summaries
        latest = $Summary.latest
        status_counts = $Summary.status_counts
        failure_counts = $Summary.failure_counts
        parse_error_count = [int]$parseErrors.Count
        parse_errors = @($parseErrors)
        recent_records = @($Summary.recent_records)
        record_index_omitted = $true
        sensitive_policy = [ordered]@{
            stores_diff_content = $false
            stores_secret_value = $false
            stores_full_record_index = $false
            output_git_ignored = $true
        }
    }

    New-Item -ItemType Directory -Force -Path (Split-Path -Parent $SummaryFullPath) | Out-Null
    Write-Utf8TextFile $SummaryFullPath ($report | ConvertTo-Json -Depth 8)
}

function New-ReusableRecordIndex {
    param(
        [object]$Summary,
        [string]$InputRelative,
        [string]$OutputRelative,
        [int]$RecentLimit
    )

    $lookup = @{}
    if ($null -eq $Summary) {
        return $lookup
    }
    if ($Summary.schema_version -ne 1) {
        return $lookup
    }
    if ([string]$Summary.input_dir -ne $InputRelative -or [string]$Summary.output_path -ne $OutputRelative) {
        return $lookup
    }
    if ([int]$Summary.recent_limit -ne $RecentLimit) {
        return $lookup
    }
    if ($null -eq $Summary.sensitive_policy) {
        return $lookup
    }
    if ([bool]$Summary.sensitive_policy.stores_diff_content -or [bool]$Summary.sensitive_policy.stores_secret_value) {
        return $lookup
    }

    foreach ($entry in @($Summary.record_index)) {
        if ($null -eq $entry) {
            continue
        }
        if ([string]$entry.record_file_fingerprint_algorithm -ne "sha256:path-length-mtime-v1") {
            continue
        }
        $relative = [string]$entry.file
        $fingerprint = [string]$entry.record_file_fingerprint
        if ([string]::IsNullOrWhiteSpace($relative) -or [string]::IsNullOrWhiteSpace($fingerprint)) {
            continue
        }
        if ($null -eq $entry.validation -or $null -eq $entry.sensitive_policy) {
            continue
        }
        if ([bool]$entry.sensitive_policy.stores_diff_content -or [bool]$entry.sensitive_policy.stores_secret_value) {
            continue
        }
        $lookup[(Get-RecordIndexKey $relative $fingerprint)] = $entry
    }
    return $lookup
}

Push-Location $repoRoot
try {
    if ($Limit -le 0) {
        throw "Limit must be greater than zero"
    }

    $inputPath = Resolve-RepoPath $InputDir
    $outputPath = Resolve-RepoPath $OutputPath
    $summaryPath = Resolve-RepoPath $SummaryPath
    Assert-InRepo $inputPath "InputDir"
    Assert-InRepo $outputPath "OutputPath"
    Assert-InRepo $summaryPath "SummaryPath"
    Initialize-GitIgnoreCache @($inputPath, $outputPath, $summaryPath)
    Assert-GitIgnored $inputPath "InputDir"
    Assert-GitIgnored $outputPath "OutputPath"
    Assert-GitIgnored $summaryPath "SummaryPath"
    Add-AiChangeSummaryPhaseTiming "input_boundary"

    $inputRelative = ConvertTo-SafeText (Get-RelativeRepoPath $inputPath)
    $outputRelative = ConvertTo-SafeText (Get-RelativeRepoPath $outputPath)
    $fileSet = New-AiChangeRecordFileSet $inputPath $outputPath $summaryPath
    Add-AiChangeSummaryPhaseTiming "file_set"
    $cachedSummary = $null
    $reusableRecordIndex = @{}
    if ([System.IO.File]::Exists($outputPath)) {
        try {
            $cachedJsonText = Read-Utf8Text $outputPath
            $cachedSummary = $cachedJsonText | ConvertFrom-Json
            if (Test-AiChangeSummaryCacheHit $cachedSummary $fileSet $inputRelative $outputRelative $Limit) {
                Add-AiChangeSummaryPhaseTiming "cache_read"
                $durationMs = [int64]$script:AiChangeSummaryStopwatch.ElapsedMilliseconds
                Write-ChangeSummaryReport $cachedSummary $summaryPath $outputRelative (Get-AiChangeSummaryPhaseTimings) $durationMs
                if ($Json) {
                    $cachedJsonText
                } else {
                    Write-Host "ai-change-summary:ok records=$($cachedSummary.total_records) excluded_summary=$($cachedSummary.excluded_summary_files) excluded_probe=$($cachedSummary.excluded_probe_records) latest=$($cachedSummary.latest.file) output=$($cachedSummary.output_path) summary=$(ConvertTo-SafeText (Get-RelativeRepoPath $summaryPath)) cache=reused duration_ms=$durationMs"
                }
                return
            }
            $reusableRecordIndex = New-ReusableRecordIndex $cachedSummary $inputRelative $outputRelative $Limit
        } catch {
            # Rebuild below; a stale or partially-written summary must not block wake reporting.
            $reusableRecordIndex = @{}
        }
    }
    Add-AiChangeSummaryPhaseTiming "cache_read"

    $records = [System.Collections.Generic.List[object]]::new()
    $parseErrors = [System.Collections.Generic.List[object]]::new()
    $excludedSummaryFiles = [int]$fileSet.excluded_summary_files
    $excludedProbeRecords = [int]$fileSet.excluded_path_probe_records
    $reusedRecordSummaries = 0
    $parsedRecordSummaries = 0
    foreach ($file in @($fileSet.candidate_files)) {
        $relative = Get-RelativeRepoPath $file.FullName
        $recordFileFingerprint = [string]$fileSet.candidate_file_fingerprints[$relative]
        if ([string]::IsNullOrWhiteSpace($recordFileFingerprint)) {
            $recordFileFingerprint = Get-RecordFileFingerprint $relative ([int64]$file.Length) ([int64]$file.LastWriteTimeUtc.Ticks)
        }
        $recordIndexKey = Get-RecordIndexKey $relative $recordFileFingerprint
        if ($reusableRecordIndex.ContainsKey($recordIndexKey)) {
            $records.Add($reusableRecordIndex[$recordIndexKey]) | Out-Null
            $reusedRecordSummaries++
            continue
        }

        try {
            $record = Read-Utf8JsonFile $file.FullName
        } catch {
            $parseErrors.Add([ordered]@{ file = ConvertTo-SafeText $relative; reason = "invalid_json"; detail = ConvertTo-SafeText $_.Exception.Message }) | Out-Null
            continue
        }

        try {
            if (Test-ProbeChangeRecord $record) {
                $excludedProbeRecords++
                continue
            }
            if ($record.schema_version -ne 1 -or $null -eq $record.validation) {
                $parseErrors.Add([ordered]@{ file = ConvertTo-SafeText $relative; reason = "unsupported_schema"; detail = "" }) | Out-Null
                continue
            }
            $records.Add((ConvertTo-IndexedRecordSummary $record $relative $recordFileFingerprint)) | Out-Null
            $parsedRecordSummaries++
        } catch {
            $parseErrors.Add([ordered]@{ file = ConvertTo-SafeText $relative; reason = "conversion_error"; detail = ConvertTo-SafeText $_.Exception.Message }) | Out-Null
        }
    }
    Add-AiChangeSummaryPhaseTiming "record_processing"

    $sorted = @($records) | Sort-Object -Property @{ Expression = { $_.created_at }; Descending = $true }, @{ Expression = { $_.file }; Descending = $true }
    $recent = @($sorted | Select-Object -First $Limit)
    $statusCounts = [ordered]@{}
    $failureCounts = [ordered]@{}
    foreach ($record in $records) {
        $status = [string]$record.validation.status
        $failure = [string]$record.validation.failure_category
        if (-not $statusCounts.Contains($status)) {
            $statusCounts[$status] = 0
        }
        if (-not $failureCounts.Contains($failure)) {
            $failureCounts[$failure] = 0
        }
        $statusCounts[$status]++
        $failureCounts[$failure]++
    }

    $latest = if ($recent.Count -gt 0) { $recent[0] } else { $null }
    Add-AiChangeSummaryPhaseTiming "aggregate_build"
    $durationMs = [int64]$script:AiChangeSummaryStopwatch.ElapsedMilliseconds
    $summary = [ordered]@{
        schema_version   = 1
        generated_at     = Get-Date -Format "o"
        input_dir        = ConvertTo-SafeText (Get-RelativeRepoPath $inputPath)
        output_path      = ConvertTo-SafeText (Get-RelativeRepoPath $outputPath)
        duration_ms      = $durationMs
        phase_timings    = @(Get-AiChangeSummaryPhaseTimings)
        total_records    = $records.Count
        excluded_summary_files = $excludedSummaryFiles
        excluded_probe_records = $excludedProbeRecords
        recent_limit     = $Limit
        records_fingerprint_algorithm = [string]$fileSet.fingerprint_algorithm
        records_fingerprint = [string]$fileSet.fingerprint
        record_index_fingerprint_algorithm = "sha256:path-length-mtime-v1"
        reused_record_summaries = $reusedRecordSummaries
        parsed_record_summaries = $parsedRecordSummaries
        latest           = $latest
        status_counts    = $statusCounts
        failure_counts   = $failureCounts
        parse_errors     = @($parseErrors)
        recent_records   = @($recent)
        record_index     = @($sorted)
        sensitive_policy = [ordered]@{
            stores_diff_content = $false
            stores_secret_value = $false
        }
    }

    New-Item -ItemType Directory -Force -Path (Split-Path -Parent $outputPath) | Out-Null
    $jsonText = $summary | ConvertTo-Json -Depth 8
    Write-Utf8TextFile $outputPath $jsonText
    Write-ChangeSummaryReport ([pscustomobject]$summary) $summaryPath $outputRelative (Get-AiChangeSummaryPhaseTimings) $durationMs

    if ($Json) {
        $jsonText
    } else {
        Write-Host "ai-change-summary:ok records=$($records.Count) excluded_summary=$excludedSummaryFiles excluded_probe=$excludedProbeRecords latest=$($latest.file) output=$($summary.output_path) summary=$(ConvertTo-SafeText (Get-RelativeRepoPath $summaryPath)) index_reused=$reusedRecordSummaries parsed=$parsedRecordSummaries duration_ms=$durationMs"
    }
} finally {
    Pop-Location
}
