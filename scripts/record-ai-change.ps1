[CmdletBinding(PositionalBinding = $false)]
param(
    [Parameter(Mandatory = $true)]
    [string]$Goal,
    [string]$Validation = "",
    [ValidateSet("", "pass", "fail", "review", "block", "skipped", "not_run", "unknown")]
    [string]$ValidationStatus = "",
    [ValidateSet("", "none", "validation_failed", "test_failed", "environment_missing", "permission_denied", "timeout", "tool_error", "user_input_needed", "not_applicable", "unknown")]
    [string]$FailureCategory = "",
    [string[]]$ToolSummary = @(),
    [string[]]$ChangedFiles = @(),
    [string]$Notes = "",
    [string]$OutputDir = ".alaric/changes",
    [Parameter(ValueFromRemainingArguments = $true)]
    [string[]]$RemainingArguments = @()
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

function Assert-InRepo {
    param([string]$Path)

    $root = [System.IO.Path]::GetFullPath($repoRoot.Path).TrimEnd('\', '/')
    $target = [System.IO.Path]::GetFullPath($Path).TrimEnd('\', '/')
    if (-not ($target.Equals($root, [System.StringComparison]::OrdinalIgnoreCase) -or $target.StartsWith($root + [System.IO.Path]::DirectorySeparatorChar, [System.StringComparison]::OrdinalIgnoreCase))) {
        throw "OutputDir must stay inside repository: $(ConvertTo-SafeText $Path)"
    }
}

function Get-RelativeRepoPath {
    param([string]$Path)

    $rootUri = [System.Uri](([System.IO.Path]::GetFullPath($repoRoot.Path).TrimEnd('\', '/') + [System.IO.Path]::DirectorySeparatorChar))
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

function Format-SafeValueList {
    param([object[]]$Values)

    return (@($Values | ForEach-Object { ConvertTo-SafeText ([string]$_) }) -join ", ")
}

function Normalize-CommandTextInput {
    param([string]$Text)

    if ([string]::IsNullOrWhiteSpace($Text)) {
        return ""
    }

    $value = ([string]$Text).Trim()
    while ($value.Length -ge 2) {
        $first = $value[0]
        $last = $value[$value.Length - 1]
        $hasDoubleQuotes = $first -eq [char]34 -and $last -eq [char]34
        $hasSingleQuotes = $first -eq [char]39 -and $last -eq [char]39
        if (-not ($hasDoubleQuotes -or $hasSingleQuotes)) {
            break
        }

        $value = $value.Substring(1, $value.Length - 2).Trim()
    }
    return $value
}

function Expand-ChangedFilesFromTrailingArgs {
    param(
        [string[]]$Files,
        [object[]]$TrailingArgs
    )

    $cleanFiles = @($Files | Where-Object { $null -ne $_ } | ForEach-Object { Normalize-CommandTextInput ([string]$_) })
    $extra = @($TrailingArgs | Where-Object { $null -ne $_ } | ForEach-Object { Normalize-CommandTextInput ([string]$_) })
    $fileFlags = @($cleanFiles | Where-Object { $_ -and ([string]$_).StartsWith("-") })
    if ($fileFlags.Count -gt 0) {
        throw "Unknown argument(s): $(Format-SafeValueList $fileFlags)"
    }
    if ($extra.Count -eq 0) {
        return @($cleanFiles)
    }

    $unexpectedFlags = @($extra | Where-Object { $_.StartsWith("-") })
    if ($unexpectedFlags.Count -gt 0) {
        throw "Unknown argument(s): $(Format-SafeValueList $unexpectedFlags)"
    }
    if ($cleanFiles.Count -eq 0) {
        throw "Unexpected positional argument(s): $(Format-SafeValueList $extra); use -ChangedFiles"
    }

    return @($cleanFiles + $extra)
}

function ConvertTo-SafeSlug {
    param([string]$Text)

    $slug = ($Text.ToLowerInvariant() -replace '[^a-z0-9\u4e00-\u9fa5]+', '-').Trim('-')
    if ([string]::IsNullOrWhiteSpace($slug)) {
        return "ai-change"
    }
    if ($slug.Length -gt 48) {
        return $slug.Substring(0, 48).Trim('-')
    }
    return $slug
}

function Get-UniqueChangeRecordPath {
    param(
        [string]$Directory,
        [string]$BaseName,
        [string]$Extension
    )

    $candidate = Join-Path $Directory "$BaseName$Extension"
    if (-not (Test-Path -LiteralPath $candidate)) {
        return $candidate
    }

    $index = 2
    while ($true) {
        $candidate = Join-Path $Directory "$BaseName-$index$Extension"
        if (-not (Test-Path -LiteralPath $candidate)) {
            return $candidate
        }
        $index++
    }
}

function Normalize-ValidationStatus {
    param(
        [string]$Status,
        [string]$ValidationCommand
    )

    if (-not [string]::IsNullOrWhiteSpace($Status)) {
        return $Status
    }
    if (-not [string]::IsNullOrWhiteSpace($ValidationCommand)) {
        return "unknown"
    }
    return "not_run"
}

function Normalize-FailureCategory {
    param(
        [string]$Category,
        [string]$Status
    )

    if (-not [string]::IsNullOrWhiteSpace($Category)) {
        return $Category
    }
    if ($Status -eq "pass" -or $Status -eq "skipped" -or $Status -eq "not_run") {
        return "none"
    }
    return "unknown"
}

function Normalize-ToolSummary {
    param([string[]]$Items)

    $result = [System.Collections.Generic.List[string]]::new()
    foreach ($item in $Items) {
        if ([string]::IsNullOrWhiteSpace($item)) {
            continue
        }
        $parts = @($item -split "[;`r`n]+")
        foreach ($part in $parts) {
            $trimmed = Normalize-CommandTextInput $part
            if (-not [string]::IsNullOrWhiteSpace($trimmed)) {
                $result.Add((ConvertTo-SafeText $trimmed)) | Out-Null
            }
        }
    }
    return @($result)
}

function Normalize-ChangedFileInputs {
    param([string[]]$Items)

    $result = [System.Collections.Generic.List[string]]::new()
    foreach ($item in $Items) {
        if ([string]::IsNullOrWhiteSpace($item)) {
            continue
        }
        $parts = @($item -split "[`r`n]+")
        foreach ($part in $parts) {
            $normalized = Normalize-CommandTextInput $part
            if (-not [string]::IsNullOrWhiteSpace($normalized)) {
                $result.Add($normalized.Replace("\", "/")) | Out-Null
            }
        }
    }
    return @($result)
}

function ConvertTo-ChangedFileRecord {
    param([string]$Line)

    $status = ""
    $path = $Line.Trim()
    if ($Line -match '^(?<status>[ MADRCU?!]{1,2})\s+(?<path>.+)$') {
        $status = $Matches.status.Trim()
        $path = $Matches.path.Trim()
    }

    $record = [ordered]@{
        status = ConvertTo-SafeText $status
        path   = ConvertTo-SafeText $path
        raw    = ConvertTo-SafeText $Line
    }
    if ($path -match "^(?<old>.+) -> (?<new>.+)$") {
        $record.old_path = ConvertTo-SafeText $Matches.old
        $record.new_path = ConvertTo-SafeText $Matches.new
    }
    return [pscustomobject]$record
}

function Normalize-ChangedFileLookupText {
    param([string]$Text)

    return (Normalize-CommandTextInput ([string]$Text)).Replace("\", "/")
}

function Get-ChangedFilePathCandidates {
    param([string]$Line)

    $path = ([string]$Line).Trim()
    if ($Line -match '^(?<status>[ MADRCU?!]{1,2})\s+(?<path>.+)$') {
        $path = $Matches.path.Trim()
    }

    $candidates = [System.Collections.Generic.List[string]]::new()
    if ($path -match "^(?<old>.+) -> (?<new>.+)$") {
        $candidates.Add((Normalize-ChangedFileLookupText $Matches.old)) | Out-Null
        $candidates.Add((Normalize-ChangedFileLookupText $Matches.new)) | Out-Null
    }
    $candidates.Add((Normalize-ChangedFileLookupText $path)) | Out-Null
    return @($candidates | Where-Object { -not [string]::IsNullOrWhiteSpace($_) })
}

function New-CurrentChangedFileLookup {
    $lookup = [System.Collections.Generic.HashSet[string]]::new([System.StringComparer]::OrdinalIgnoreCase)
    $currentStatusLines = @(git status --short)
    if ($LASTEXITCODE -ne 0) {
        throw "git status --short failed with exit code $LASTEXITCODE"
    }
    foreach ($line in $currentStatusLines) {
        $normalizedLine = Normalize-ChangedFileLookupText $line
        if (-not [string]::IsNullOrWhiteSpace($normalizedLine)) {
            $lookup.Add($normalizedLine) | Out-Null
        }
        foreach ($candidate in @(Get-ChangedFilePathCandidates $line)) {
            $lookup.Add($candidate) | Out-Null
        }
    }
    return $lookup
}

function Assert-ChangedFilesMatchWorktree {
    param([string[]]$Lines)

    if ($Lines.Count -eq 0) {
        return
    }

    $lookup = New-CurrentChangedFileLookup
    $unknown = [System.Collections.Generic.List[string]]::new()
    foreach ($line in $Lines) {
        $normalizedLine = Normalize-ChangedFileLookupText $line
        $matched = $lookup.Contains($normalizedLine)
        if (-not $matched) {
            foreach ($candidate in @(Get-ChangedFilePathCandidates $line)) {
                if ($lookup.Contains($candidate)) {
                    $matched = $true
                    break
                }
            }
        }
        if (-not $matched) {
            $unknown.Add($normalizedLine) | Out-Null
        }
    }

    if ($unknown.Count -gt 0) {
        throw "ChangedFiles contains item(s) not present in current git status: $(Format-SafeValueList $unknown); check command quoting and use -ChangedFiles with repo paths"
    }
}

Push-Location $repoRoot
try {
    $ChangedFiles = @(Expand-ChangedFilesFromTrailingArgs $ChangedFiles $RemainingArguments)

    $targetDir = Resolve-RepoPath $OutputDir
    Assert-InRepo $targetDir

    $targetDirRelative = Get-RelativeRepoPath $targetDir
    git check-ignore -q -- $targetDirRelative
    if ($LASTEXITCODE -ne 0) {
        throw "$(ConvertTo-SafeText $targetDirRelative) must be ignored by git before writing AI change records"
    }

    $branch = (git rev-parse --abbrev-ref HEAD).Trim()
    if ($LASTEXITCODE -ne 0) {
        throw "git rev-parse failed with exit code $LASTEXITCODE"
    }

    $head = (git rev-parse --short HEAD).Trim()
    if ($LASTEXITCODE -ne 0) {
        throw "git rev-parse --short HEAD failed with exit code $LASTEXITCODE"
    }

    $providedChangedFiles = @(Normalize-ChangedFileInputs $ChangedFiles)
    $changedFilesSource = "worktree"
    if ($providedChangedFiles.Count -gt 0) {
        Assert-ChangedFilesMatchWorktree $providedChangedFiles
        $statusLines = $providedChangedFiles
        $changedFilesSource = "provided"
    } else {
        $statusLines = @(git status --short)
        if ($LASTEXITCODE -ne 0) {
            throw "git status --short failed with exit code $LASTEXITCODE"
        }
    }

    $safeGoal = ConvertTo-SafeText (Normalize-CommandTextInput $Goal)
    $safeValidation = ConvertTo-SafeText (Normalize-CommandTextInput $Validation)
    $safeNotes = ConvertTo-SafeText (Normalize-CommandTextInput $Notes)
    $safeStatusLines = @($statusLines | ForEach-Object { ConvertTo-SafeText ([string]$_) })

    $slug = ConvertTo-SafeSlug $safeGoal
    $timestamp = Get-Date -Format "yyyyMMdd-HHmmss"
    $target = Get-UniqueChangeRecordPath $targetDir "$timestamp-$slug" ".md"
    $targetJson = [System.IO.Path]::ChangeExtension($target, ".json")
    if (Test-Path -LiteralPath $targetJson) {
        $targetJson = Get-UniqueChangeRecordPath $targetDir ([System.IO.Path]::GetFileNameWithoutExtension($target)) ".json"
    }
    $normalizedValidationStatus = Normalize-ValidationStatus $ValidationStatus $safeValidation
    $normalizedFailureCategory = Normalize-FailureCategory $FailureCategory $normalizedValidationStatus
    $normalizedToolSummary = @(Normalize-ToolSummary $ToolSummary)
    $changedFileRecords = @($statusLines | ForEach-Object { ConvertTo-ChangedFileRecord $_ })

    $lines = [System.Collections.Generic.List[string]]::new()
    $lines.Add("# AI Change Record") | Out-Null
    $lines.Add("") | Out-Null
    $lines.Add("- Time: $(Get-Date -Format 'yyyy-MM-dd HH:mm:ss zzz')") | Out-Null
    $lines.Add("- Branch: ``$branch``") | Out-Null
    $lines.Add("- Base commit: ``$head``") | Out-Null
    $lines.Add("- Goal: $safeGoal") | Out-Null
    if (-not [string]::IsNullOrWhiteSpace($safeValidation)) {
        $lines.Add("- Validation: $safeValidation") | Out-Null
    }
    $lines.Add("- Validation status: $normalizedValidationStatus") | Out-Null
    $lines.Add("- Failure category: $normalizedFailureCategory") | Out-Null
    if (-not [string]::IsNullOrWhiteSpace($safeNotes)) {
        $lines.Add("- Notes: $safeNotes") | Out-Null
    }
    if ($normalizedToolSummary.Count -gt 0) {
        $lines.Add("- Tool summary count: $($normalizedToolSummary.Count)") | Out-Null
    }
    $lines.Add("") | Out-Null
    $lines.Add("## Current Changed Files") | Out-Null
    $lines.Add("") | Out-Null
    $lines.Add("- Source: $changedFilesSource") | Out-Null
    if ($safeStatusLines.Count -eq 0) {
        $lines.Add("- No local changes") | Out-Null
    } else {
        foreach ($line in $safeStatusLines) {
            $lines.Add("- ``$line``") | Out-Null
        }
    }
    $lines.Add("") | Out-Null
    $lines.Add("## Tool Summary") | Out-Null
    $lines.Add("") | Out-Null
    if ($normalizedToolSummary.Count -eq 0) {
        $lines.Add("- Not recorded") | Out-Null
    } else {
        foreach ($item in $normalizedToolSummary) {
            $lines.Add("- $item") | Out-Null
        }
    }
    $lines.Add("") | Out-Null
    $lines.Add("## Rollback Notes") | Out-Null
    $lines.Add("") | Out-Null
    $lines.Add("- Inspect `git diff` and `git status --short` first.") | Out-Null
    $lines.Add("- Revert uncommitted files selectively. For committed changes, prefer a follow-up fix commit over rewriting history.") | Out-Null
    $lines.Add("- This record intentionally omits diff content to avoid storing sensitive data.") | Out-Null

    $record = [ordered]@{
        schema_version   = 1
        created_at       = Get-Date -Format "o"
        branch           = $branch
        base_commit      = $head
        goal             = $safeGoal
        validation       = [ordered]@{
            command          = $safeValidation
            status           = $normalizedValidationStatus
            failure_category = $normalizedFailureCategory
        }
        tool_summary     = @($normalizedToolSummary)
        notes            = $safeNotes
        changed_files    = @($changedFileRecords)
        changed_count    = $changedFileRecords.Count
        changed_files_source = $changedFilesSource
        sensitive_policy = [ordered]@{
            stores_diff_content = $false
            stores_secret_value = $false
        }
    }

    New-Item -ItemType Directory -Force -Path $targetDir | Out-Null
    $lines | Set-Content -LiteralPath $target -Encoding UTF8
    $record | ConvertTo-Json -Depth 6 | Set-Content -LiteralPath $targetJson -Encoding UTF8

    $targetRelative = Get-RelativeRepoPath $target
    $targetJsonRelative = Get-RelativeRepoPath $targetJson
    Write-Host "ai-change-record:ok $(ConvertTo-SafeText $targetRelative) json=$(ConvertTo-SafeText $targetJsonRelative)"
} finally {
    Pop-Location
}
