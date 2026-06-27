[CmdletBinding(PositionalBinding = $false)]
param(
    [string]$GroupId = "",
    [ValidateSet("accept", "discard", "manual_merge", "defer", "needs_review")]
    [string]$Decision = "needs_review",
    [ValidateSet("pass", "fail", "review", "not_run", "unknown")]
    [string]$ValidationStatus = "not_run",
    [string]$ValidationCommand = "",
    [string]$Notes = "",
    [string]$ReviewPlanPath = ".alaric/worktree/review-plan.json",
    [string]$OutputPath = ".alaric/worktree/review-decisions/latest.json",
    [string]$DecisionSummaryPath = ".alaric/worktree/review-decisions/latest-summary.json",
    [string]$HistoryPath = ".alaric/worktree/review-decisions/history.jsonl",
    [switch]$ListGroups,
    [switch]$Json
)

$ErrorActionPreference = "Stop"

$scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$repoRoot = Resolve-Path (Join-Path $scriptDir "..")

function Resolve-RepoPath {
    param([string]$Path)

    if ([System.IO.Path]::IsPathRooted($Path)) {
        return [System.IO.Path]::GetFullPath($Path)
    }
    return [System.IO.Path]::GetFullPath((Join-Path $repoRoot $Path))
}

function Get-RelativeRepoPath {
    param([string]$Path)

    $rootUri = [System.Uri](([System.IO.Path]::GetFullPath($repoRoot.Path).TrimEnd('\', '/') + [System.IO.Path]::DirectorySeparatorChar))
    $targetUri = [System.Uri]([System.IO.Path]::GetFullPath($Path))
    return [System.Uri]::UnescapeDataString($rootUri.MakeRelativeUri($targetUri).ToString()).Replace("\", "/")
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

function Assert-GitIgnored {
    param(
        [string]$Path,
        [string]$Name
    )

    $relative = Get-RelativeRepoPath $Path
    git check-ignore -q -- $relative
    if ($LASTEXITCODE -ne 0) {
        throw "$Name must be ignored by git before reading or writing worktree review decisions: $(ConvertTo-SafeText $relative)"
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

function Get-DecisionNextAction {
    param([string]$Value)

    switch ($Value) {
        "accept" { return "apply through existing Agent Review apply flow or manual patch only after explicit confirmation" }
        "discard" { return "discard only after explicit manual confirmation outside this script" }
        "manual_merge" { return "merge manually, validate, then mark resolved through existing Agent Review resolve flow when applicable" }
        "defer" { return "leave the group pending and revisit after higher-priority groups" }
        default { return "continue local review before accepting, discarding, or merging" }
    }
}

function Format-CommandArgument {
    param([string]$Text)

    if ([string]::IsNullOrWhiteSpace($Text)) {
        return "''"
    }
    return "'" + ($Text -replace "'", "''") + "'"
}

function New-DecisionRecordCommand {
    param(
        [string]$GroupIdValue,
        [string]$DecisionValue,
        [string]$ValidationStatusValue
    )

    $quotedGroupId = Format-CommandArgument $GroupIdValue
    return "powershell -NoProfile -ExecutionPolicy Bypass -File scripts\record-worktree-review-decision.ps1 -GroupId $quotedGroupId -Decision $DecisionValue -ValidationStatus $ValidationStatusValue"
}

function ConvertTo-SafeFiles {
    param([object[]]$Files)

    return @($Files | Select-Object -First 12 | ForEach-Object {
        [ordered]@{
            status = ConvertTo-SafeText ([string]$_.status)
            path   = ConvertTo-SafeText ([string]$_.path)
        }
    })
}

function ConvertTo-SafeDecisionCommands {
    param([object]$Commands)

    $result = [ordered]@{}
    foreach ($name in @("needs_review", "defer", "accept", "discard", "manual_merge")) {
        $value = ""
        if ($null -ne $Commands) {
            $property = $Commands.PSObject.Properties[$name]
            if ($null -ne $property -and $null -ne $property.Value) {
                $value = [string]$property.Value
            }
        }
        $result[$name] = ConvertTo-SafeText $value
    }
    return $result
}

function Get-ReviewPlanRecord {
    param(
        [object]$Plan,
        [string]$ReviewPlanAbsolute
    )

    $generatedAt = ""
    $totalCount = 0
    $groupCount = 0
    if ($null -ne $Plan) {
        $generatedAt = [string]$Plan.generated_at
        $totalCount = [int]$Plan.total_count
        $groupCount = [int]$Plan.group_count
    }

    return [ordered]@{
        path         = ConvertTo-SafeText (Get-RelativeRepoPath $ReviewPlanAbsolute)
        generated_at = $generatedAt
        total_count  = $totalCount
        group_count  = $groupCount
        worktree_fingerprint = ConvertTo-SafeText ([string]$Plan.worktree_fingerprint)
        worktree_fingerprint_algorithm = ConvertTo-SafeText ([string]$Plan.worktree_fingerprint_algorithm)
        group_fingerprint_algorithm = ConvertTo-SafeText ([string]$Plan.group_fingerprint_algorithm)
    }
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
        if (-not (Test-Path -LiteralPath $absolutePath -PathType Leaf)) {
            $records.Add("worktree-missing:$($relativePath)") | Out-Null
            continue
        }
        $hash = Get-Sha256FileHash $absolutePath
        $records.Add("worktree:$($relativePath):$hash") | Out-Null
    }
    return @($records)
}

function Get-NormalizedExplicitPaths {
    param([string[]]$Paths)

    $pathSet = @{}
    foreach ($path in @($Paths)) {
        if ([string]::IsNullOrWhiteSpace($path)) {
            continue
        }
        $normalizedPath = ([string]$path).Replace("\", "/")
        while ($normalizedPath.StartsWith("./", [System.StringComparison]::Ordinal)) {
            $normalizedPath = $normalizedPath.Substring(2)
        }
        if (-not [string]::IsNullOrWhiteSpace($normalizedPath)) {
            $pathSet[$normalizedPath] = $true
        }
    }
    return @($pathSet.Keys | Sort-Object)
}

function Get-ExplicitPathScopeLabel {
    param([string[]]$Paths)

    return "paths:" + ((Get-NormalizedExplicitPaths $Paths) -join "|")
}

function Get-WorktreeFileFingerprintsForPaths {
    param([string[]]$Paths)

    $normalizedPaths = @(Get-NormalizedExplicitPaths $Paths)
    if ($normalizedPaths.Count -eq 0) {
        return @()
    }

    $records = [System.Collections.Generic.List[string]]::new()
    [string[]]$changedPaths = @(Invoke-GitOutput (@("ls-files", "--modified", "--others", "--exclude-standard", "--") + $normalizedPaths) | ForEach-Object { [string]$_ })
    [System.Array]::Sort($changedPaths, [System.StringComparer]::Ordinal)
    foreach ($path in @($changedPaths)) {
        if ([string]::IsNullOrWhiteSpace($path)) {
            continue
        }
        $relativePath = ([string]$path).Replace("\", "/")
        $absolutePath = Join-Path $repoRoot $relativePath
        if (-not (Test-Path -LiteralPath $absolutePath -PathType Leaf)) {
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

function Get-ContentFingerprintForExplicitPaths {
    param([string[]]$Paths)

    $normalizedPaths = @(Get-NormalizedExplicitPaths $Paths)
    if ($normalizedPaths.Count -eq 0) {
        return Get-ScopedContentFingerprint "."
    }

    $pathArguments = @("--") + $normalizedPaths
    $parts = [System.Collections.Generic.List[string]]::new()
    $parts.Add("algorithm=sha256:git-status-raw-filehash-v3") | Out-Null
    $parts.Add("scope=$(Get-ExplicitPathScopeLabel $normalizedPaths)") | Out-Null
    $parts.Add("status") | Out-Null
    foreach ($line in @(Invoke-GitOutput (@("status", "--short") + $pathArguments))) {
        $parts.Add([string]$line) | Out-Null
    }
    $parts.Add("raw-unstaged") | Out-Null
    foreach ($line in @(Invoke-GitOutput (@("diff", "--raw", "--full-index") + $pathArguments))) {
        $parts.Add([string]$line) | Out-Null
    }
    $parts.Add("raw-staged") | Out-Null
    foreach ($line in @(Invoke-GitOutput (@("diff", "--cached", "--raw", "--full-index") + $pathArguments))) {
        $parts.Add([string]$line) | Out-Null
    }
    $parts.Add("worktree-files") | Out-Null
    foreach ($line in @(Get-WorktreeFileFingerprintsForPaths $normalizedPaths)) {
        $parts.Add([string]$line) | Out-Null
    }

    return Get-StatusFingerprint -StatusLines @($parts.ToArray())
}

function Get-CurrentWorktreeFingerprint {
    $statusLines = @(Invoke-GitOutput @("status", "--short"))
    return Get-ScopedContentFingerprint -Scope "." -StatusLines $statusLines
}

function Get-CurrentGroupFingerprint {
    param(
        [string]$Scope,
        [string[]]$Paths = @(),
        [int]$ExpectedPathCount = 0
    )

    if ([string]::IsNullOrWhiteSpace($Scope)) {
        $Scope = "."
    }
    $normalizedPaths = @(Get-NormalizedExplicitPaths $Paths)
    if ($Scope -eq "." -and $normalizedPaths.Count -gt 0 -and ($ExpectedPathCount -le 0 -or $normalizedPaths.Count -eq $ExpectedPathCount)) {
        return Get-ContentFingerprintForExplicitPaths $normalizedPaths
    }
    $statusLines = @(Invoke-GitOutput @("status", "--short", "--", $Scope))
    return Get-ScopedContentFingerprint -Scope $Scope -StatusLines $statusLines
}

function Invoke-DecisionWriteLock {
    param(
        [string]$LockAbsolute,
        [scriptblock]$Action,
        [int]$TimeoutMilliseconds = 10000
    )

    $deadline = [DateTime]::UtcNow.AddMilliseconds($TimeoutMilliseconds)
    $stream = $null
    while ($null -eq $stream) {
        try {
            $stream = [System.IO.FileStream]::new(
                $LockAbsolute,
                [System.IO.FileMode]::OpenOrCreate,
                [System.IO.FileAccess]::ReadWrite,
                [System.IO.FileShare]::None
            )
        } catch [System.IO.IOException] {
            if ([DateTime]::UtcNow -ge $deadline) {
                throw "Timed out waiting for worktree review decision write lock: $(ConvertTo-SafeText (Get-RelativeRepoPath $LockAbsolute))"
            }
            Start-Sleep -Milliseconds 50
        }
    }

    try {
        & $Action
    } finally {
        if ($null -ne $stream) {
            $stream.Dispose()
        }
    }
}

function Write-DecisionRecord {
    param(
        [object]$Record,
        [string]$OutputAbsolute,
        [string]$DecisionSummaryAbsolute,
        [string]$HistoryAbsolute,
        [bool]$JsonOutput
    )

    New-Item -ItemType Directory -Force -Path (Split-Path -Parent $OutputAbsolute) | Out-Null
    New-Item -ItemType Directory -Force -Path (Split-Path -Parent $DecisionSummaryAbsolute) | Out-Null
    New-Item -ItemType Directory -Force -Path (Split-Path -Parent $HistoryAbsolute) | Out-Null
    $lockAbsolute = "$HistoryAbsolute.lock"
    Invoke-DecisionWriteLock $lockAbsolute {
        $jsonText = $Record | ConvertTo-Json -Depth 10
        $jsonText | Set-Content -LiteralPath $OutputAbsolute -Encoding UTF8
        Add-Content -LiteralPath $HistoryAbsolute -Encoding UTF8 -Value ($Record | ConvertTo-Json -Depth 10 -Compress)
        Write-DecisionSummaryReport $DecisionSummaryAbsolute $HistoryAbsolute $Record

        if ($JsonOutput) {
            $jsonText
        } else {
            $recordStatus = "pass"
            if ($Record.status) {
                $recordStatus = [string]$Record.status
            }
            if ($recordStatus -eq "fail") {
                Write-Host ("worktree-review-decision:fail group={0} validation={1} failure={2} output={3}" -f $Record.group.id, $Record.decision.validation_status, $Record.failure_category, $Record.output_path)
            } else {
                Write-Host "worktree-review-decision:ok group=$($Record.group.id) decision=$($Record.decision.value) validation=$($Record.decision.validation_status) output=$($Record.output_path)"
            }
        }
    }
}

function Read-DecisionHistoryRecords {
    param([string]$HistoryAbsolute)

    $records = [System.Collections.Generic.List[object]]::new()
    $parseErrors = [System.Collections.Generic.List[object]]::new()
    if (-not (Test-Path -LiteralPath $HistoryAbsolute -PathType Leaf)) {
        return [pscustomobject]@{
            Records = @()
            ParseErrors = @()
        }
    }

    $lineNumber = 0
    foreach ($line in @(Get-Content -LiteralPath $HistoryAbsolute -Encoding UTF8)) {
        $lineNumber++
        if ([string]::IsNullOrWhiteSpace($line)) {
            continue
        }
        try {
            $records.Add(($line | ConvertFrom-Json)) | Out-Null
        } catch {
            $parseErrors.Add([ordered]@{
                    line  = [int]$lineNumber
                    error = ConvertTo-SafeText ([string]$_.Exception.Message)
                }) | Out-Null
        }
    }

    [pscustomobject]@{
        Records = @($records)
        ParseErrors = @($parseErrors)
    }
}

function Read-DecisionSummaryReport {
    param([string]$DecisionSummaryAbsolute)

    if (-not (Test-Path -LiteralPath $DecisionSummaryAbsolute -PathType Leaf)) {
        return $null
    }

    try {
        return Get-Content -LiteralPath $DecisionSummaryAbsolute -Raw -Encoding UTF8 | ConvertFrom-Json
    } catch {
        return $null
    }
}

function Test-DecisionSummaryCanIncrement {
    param(
        [object]$Summary,
        [string]$DecisionSummaryAbsolute,
        [string]$HistoryAbsolute
    )

    if ($null -eq $Summary) {
        return $false
    }
    if ([int]$Summary.schema_version -ne 1) {
        return $false
    }
    if ([string]$Summary.output_path -ne (ConvertTo-SafeText (Get-RelativeRepoPath $DecisionSummaryAbsolute))) {
        return $false
    }
    if ([string]$Summary.history_path -ne (ConvertTo-SafeText (Get-RelativeRepoPath $HistoryAbsolute))) {
        return $false
    }
    if ([int]$Summary.parse_error_count -ne 0) {
        return $false
    }
    if ($null -eq $Summary.records -or $null -eq $Summary.records_by_group) {
        return $false
    }
    return $true
}

function Try-WriteIncrementalDecisionSummaryReport {
    param(
        [string]$DecisionSummaryAbsolute,
        [string]$HistoryAbsolute,
        [object]$NewRecord
    )

    if ($null -eq $NewRecord) {
        return $false
    }

    try {
        $summary = Read-DecisionSummaryReport $DecisionSummaryAbsolute
        if (-not (Test-DecisionSummaryCanIncrement $summary $DecisionSummaryAbsolute $HistoryAbsolute)) {
            return $false
        }

        $records = @($NewRecord) + @(@($summary.records) |
            Where-Object { [string]$_.decision_id -ne [string]$NewRecord.decision_id } |
            Select-Object -First 4)

        $latestByGroup = @{}
        foreach ($record in @($summary.records_by_group)) {
            $groupId = [string]$record.group.id
            if (-not [string]::IsNullOrWhiteSpace($groupId) -and -not $latestByGroup.ContainsKey($groupId)) {
                $latestByGroup[$groupId] = $record
            }
        }

        $newGroupId = [string]$NewRecord.group.id
        if (-not [string]::IsNullOrWhiteSpace($newGroupId)) {
            $latestByGroup[$newGroupId] = $NewRecord
        }

        $totalCount = [int]$summary.total_count + 1
        $updatedSummary = [ordered]@{
            schema_version    = 1
            generated_at      = (Get-Date).ToString("o")
            status            = "pass"
            output_path       = ConvertTo-SafeText (Get-RelativeRepoPath $DecisionSummaryAbsolute)
            history_path      = ConvertTo-SafeText (Get-RelativeRepoPath $HistoryAbsolute)
            total_count       = $totalCount
            recent_count      = [Math]::Min(5, $totalCount)
            parse_error_count = 0
            records           = @($records)
            records_by_group  = @($latestByGroup.GetEnumerator() |
                Sort-Object -Property Name |
                ForEach-Object { $_.Value })
            parse_errors      = @()
            sensitive_policy  = [ordered]@{
                stores_secret_value          = $false
                stores_diff_content          = $false
                stores_file_content          = $false
                stores_file_paths            = $true
                output_git_ignored           = $true
                executes_decision            = $false
                destructive_command_generated = $false
            }
        }

        ($updatedSummary | ConvertTo-Json -Depth 12) | Set-Content -LiteralPath $DecisionSummaryAbsolute -Encoding UTF8
        return $true
    } catch {
        return $false
    }
}

function Write-DecisionSummaryReport {
    param(
        [string]$DecisionSummaryAbsolute,
        [string]$HistoryAbsolute,
        [object]$NewRecord = $null
    )

    if (Try-WriteIncrementalDecisionSummaryReport $DecisionSummaryAbsolute $HistoryAbsolute $NewRecord) {
        return
    }

    $history = Read-DecisionHistoryRecords $HistoryAbsolute
    $records = @($history.Records)
    $latestByGroup = @{}
    foreach ($record in @($records | Sort-Object -Property @{ Expression = { [string]$_.recorded_at }; Descending = $true })) {
        $groupId = [string]$record.group.id
        if ([string]::IsNullOrWhiteSpace($groupId)) {
            continue
        }
        if (-not $latestByGroup.ContainsKey($groupId)) {
            $latestByGroup[$groupId] = $record
        }
    }

    $summary = [ordered]@{
        schema_version    = 1
        generated_at      = (Get-Date).ToString("o")
        status            = if (@($history.ParseErrors).Count -gt 0) { "review" } else { "pass" }
        output_path       = ConvertTo-SafeText (Get-RelativeRepoPath $DecisionSummaryAbsolute)
        history_path      = ConvertTo-SafeText (Get-RelativeRepoPath $HistoryAbsolute)
        total_count       = [int]$records.Count
        recent_count      = [Math]::Min(5, [int]$records.Count)
        parse_error_count = [int]@($history.ParseErrors).Count
        records           = @($records |
            Sort-Object -Property @{ Expression = { [string]$_.recorded_at }; Descending = $true } |
            Select-Object -First 5)
        records_by_group  = @($latestByGroup.GetEnumerator() |
            Sort-Object -Property Name |
            ForEach-Object { $_.Value })
        parse_errors      = @($history.ParseErrors)
        sensitive_policy  = [ordered]@{
            stores_secret_value          = $false
            stores_diff_content          = $false
            stores_file_content          = $false
            stores_file_paths            = $true
            output_git_ignored           = $true
            executes_decision            = $false
            destructive_command_generated = $false
        }
    }

    ($summary | ConvertTo-Json -Depth 12) | Set-Content -LiteralPath $DecisionSummaryAbsolute -Encoding UTF8
}

function New-FailedDecisionRecord {
    param(
        [object]$Plan,
        [string]$ReviewPlanAbsolute,
        [string]$OutputAbsolute,
        [string]$HistoryAbsolute,
        [string]$RequestedGroupId,
        [string]$DecisionValue,
        [string]$ValidationStatusValue,
        [string]$ValidationCommandValue,
        [string]$NotesValue,
        [string]$FailureCategory,
        [string]$ErrorMessage,
        [string[]]$AvailableGroups = @()
    )

    $now = Get-Date
    $safeGroupId = ConvertTo-SafeText $RequestedGroupId
    if ([string]::IsNullOrWhiteSpace($safeGroupId)) {
        $safeGroupId = "missing"
    }
    $failureValidationStatus = "fail"

    return [ordered]@{
        schema_version   = 1
        status           = "fail"
        failure_category = ConvertTo-SafeText $FailureCategory
        error            = ConvertTo-SafeText $ErrorMessage
        decision_id      = "{0}-{1}-{2}-failed" -f ($now.ToString("yyyyMMdd-HHmmss")), $safeGroupId, $DecisionValue
        recorded_at      = $now.ToString("o")
        review_plan      = Get-ReviewPlanRecord $Plan $ReviewPlanAbsolute
        group            = [ordered]@{
            id                 = $safeGroupId
            area               = "unknown"
            scope              = ""
            count              = 0
            review_command     = ""
            diff_command       = ""
            validation_command = ""
            group_fingerprint  = ""
            group_fingerprint_algorithm = ""
            decision_commands  = ConvertTo-SafeDecisionCommands $null
            sample_files       = @()
        }
        decision         = [ordered]@{
            value                         = $DecisionValue
            next_action                   = "fix the worktree review decision input and rerun the local recorder"
            validation_status             = $failureValidationStatus
            validation_command            = ConvertTo-SafeText $ValidationCommandValue
            notes                         = ConvertTo-SafeText $NotesValue
            record_command                = ""
            executes_decision             = $false
            destructive_command_generated = $false
        }
        available_groups = @($AvailableGroups | ForEach-Object { ConvertTo-SafeText ([string]$_) })
        output_path      = ConvertTo-SafeText (Get-RelativeRepoPath $OutputAbsolute)
        history_path     = ConvertTo-SafeText (Get-RelativeRepoPath $HistoryAbsolute)
        sensitive_policy = [ordered]@{
            stores_secret_value          = $false
            stores_diff_content          = $false
            stores_file_content          = $false
            stores_file_paths            = $true
            output_git_ignored           = $true
            executes_decision            = $false
            destructive_command_generated = $false
        }
    }
}

Push-Location $repoRoot
try {
    $reviewPlanAbsolute = Resolve-RepoPath $ReviewPlanPath
    $outputAbsolute = Resolve-RepoPath $OutputPath
    $decisionSummaryAbsolute = Resolve-RepoPath $DecisionSummaryPath
    $historyAbsolute = Resolve-RepoPath $HistoryPath

    Assert-InRepo $reviewPlanAbsolute "ReviewPlanPath"
    Assert-InRepo $outputAbsolute "OutputPath"
    Assert-InRepo $decisionSummaryAbsolute "DecisionSummaryPath"
    Assert-InRepo $historyAbsolute "HistoryPath"
    Assert-GitIgnored $reviewPlanAbsolute "ReviewPlanPath"
    Assert-GitIgnored $outputAbsolute "OutputPath"
    Assert-GitIgnored $decisionSummaryAbsolute "DecisionSummaryPath"
    Assert-GitIgnored $historyAbsolute "HistoryPath"

    if (-not (Test-Path -LiteralPath $reviewPlanAbsolute -PathType Leaf)) {
        throw "ReviewPlanPath not found; run scripts\run-local-workflow.ps1 -Name wake-summary first: $(ConvertTo-SafeText $ReviewPlanPath)"
    }

    $plan = Get-Content -LiteralPath $reviewPlanAbsolute -Raw -Encoding UTF8 | ConvertFrom-Json
    $groups = @($plan.groups)

    if ($ListGroups) {
        $list = [ordered]@{
            schema_version = 1
            review_plan_path = ConvertTo-SafeText (Get-RelativeRepoPath $reviewPlanAbsolute)
            group_count = [int]$groups.Count
            groups = @($groups | ForEach-Object {
                [ordered]@{
                    id = [string]$_.id
                    area = [string]$_.area
                    count = [int]$_.count
                    review_command = ConvertTo-SafeText ([string]$_.review_command)
                    diff_command = ConvertTo-SafeText ([string]$_.diff_command)
                    validation_command = ConvertTo-SafeText ([string]$_.validation_command)
                    group_fingerprint = ConvertTo-SafeText ([string]$_.group_fingerprint)
                    group_fingerprint_algorithm = ConvertTo-SafeText ([string]$_.group_fingerprint_algorithm)
                    decision_commands = ConvertTo-SafeDecisionCommands $_.decision_commands
                }
            })
            sensitive_policy = [ordered]@{
                stores_secret_value = $false
                stores_diff_content = $false
                stores_file_content = $false
                output_git_ignored  = $true
            }
        }
        $jsonText = $list | ConvertTo-Json -Depth 8
        if ($Json) {
            $jsonText
        } else {
            Write-Host "worktree-review-decision-groups:"
            foreach ($group in @($list.groups)) {
                Write-Host (" - {0}: area={1} count={2}" -f $group.id, $group.area, $group.count)
                Write-Host ("   review: {0}" -f $group.review_command)
                Write-Host ("   diff: {0}" -f $group.diff_command)
                Write-Host ("   validate: {0}" -f $group.validation_command)
                Write-Host ("   record needs_review: {0}" -f $group.decision_commands.needs_review)
            }
        }
        exit 0
    }

    if ([string]::IsNullOrWhiteSpace($GroupId)) {
        $record = New-FailedDecisionRecord $plan $reviewPlanAbsolute $outputAbsolute $historyAbsolute $GroupId $Decision $ValidationStatus $ValidationCommand $Notes "validation_failed" "GroupId is required unless -ListGroups is used" @($groups | ForEach-Object { [string]$_.id })
        Write-DecisionRecord $record $outputAbsolute $decisionSummaryAbsolute $historyAbsolute ([bool]$Json)
        exit 2
    }

    $selected = $groups | Where-Object { [string]$_.id -eq $GroupId } | Select-Object -First 1
    if ($null -eq $selected) {
        $available = (@($groups | ForEach-Object { [string]$_.id }) -join ", ")
        $record = New-FailedDecisionRecord $plan $reviewPlanAbsolute $outputAbsolute $historyAbsolute $GroupId $Decision $ValidationStatus $ValidationCommand $Notes "validation_failed" "GroupId not found in review plan: $(ConvertTo-SafeText $GroupId); available: $(ConvertTo-SafeText $available)" @($groups | ForEach-Object { [string]$_.id })
        Write-DecisionRecord $record $outputAbsolute $decisionSummaryAbsolute $historyAbsolute ([bool]$Json)
        exit 2
    }

    $selectedGroupFingerprint = [string]$selected.group_fingerprint
    $selectedScope = [string]$selected.scope
    $selectedFilePaths = @($selected.sample_files | ForEach-Object { [string]$_.path })
    $currentGroupFingerprint = ""
    if (-not [string]::IsNullOrWhiteSpace($selectedGroupFingerprint)) {
        $currentGroupFingerprint = Get-CurrentGroupFingerprint -Scope $selectedScope -Paths $selectedFilePaths -ExpectedPathCount ([int]$selected.count)
    }
    if ([string]::IsNullOrWhiteSpace($selectedGroupFingerprint) -or $currentGroupFingerprint -ne $selectedGroupFingerprint) {
        $record = New-FailedDecisionRecord $plan $reviewPlanAbsolute $outputAbsolute $historyAbsolute $GroupId $Decision $ValidationStatus $ValidationCommand $Notes "stale_review_plan" "Review plan group is stale; rerun scripts\run-local-workflow.ps1 -Name worktree-review or scripts\run-local-workflow.ps1 -Name wake-summary before recording a decision" @($groups | ForEach-Object { [string]$_.id })
        Write-DecisionRecord $record $outputAbsolute $decisionSummaryAbsolute $historyAbsolute ([bool]$Json)
        exit 2
    }

    # A matching group fingerprint is enough: the global worktree fingerprint may
    # legitimately change when unrelated groups move between plan generation and recording.

    if ([string]::IsNullOrWhiteSpace($ValidationCommand)) {
        $ValidationCommand = [string]$selected.validation_command
    }

    $now = Get-Date
    $decisionId = "{0}-{1}-{2}" -f ($now.ToString("yyyyMMdd-HHmmss")), $GroupId, $Decision
    $record = [ordered]@{
        schema_version = 1
        status = "pass"
        failure_category = "none"
        error = ""
        decision_id = $decisionId
        recorded_at = $now.ToString("o")
        review_plan = Get-ReviewPlanRecord $plan $reviewPlanAbsolute
        group = [ordered]@{
            id = [string]$selected.id
            area = [string]$selected.area
            scope = [string]$selected.scope
            count = [int]$selected.count
            review_command = ConvertTo-SafeText ([string]$selected.review_command)
            diff_command = ConvertTo-SafeText ([string]$selected.diff_command)
            validation_command = ConvertTo-SafeText ([string]$selected.validation_command)
            group_fingerprint = ConvertTo-SafeText ([string]$selected.group_fingerprint)
            group_fingerprint_algorithm = ConvertTo-SafeText ([string]$selected.group_fingerprint_algorithm)
            decision_commands = ConvertTo-SafeDecisionCommands $selected.decision_commands
            sample_files = @(ConvertTo-SafeFiles @($selected.sample_files))
        }
        decision = [ordered]@{
            value = $Decision
            next_action = Get-DecisionNextAction $Decision
            validation_status = $ValidationStatus
            validation_command = ConvertTo-SafeText $ValidationCommand
            notes = ConvertTo-SafeText $Notes
            record_command = ConvertTo-SafeText (New-DecisionRecordCommand $GroupId $Decision $ValidationStatus)
            executes_decision = $false
            destructive_command_generated = $false
        }
        output_path = ConvertTo-SafeText (Get-RelativeRepoPath $outputAbsolute)
        history_path = ConvertTo-SafeText (Get-RelativeRepoPath $historyAbsolute)
        sensitive_policy = [ordered]@{
            stores_secret_value = $false
            stores_diff_content = $false
            stores_file_content = $false
            stores_file_paths   = $true
            output_git_ignored  = $true
            executes_decision   = $false
            destructive_command_generated = $false
        }
    }

    Write-DecisionRecord $record $outputAbsolute $decisionSummaryAbsolute $historyAbsolute ([bool]$Json)
} finally {
    Pop-Location
}
