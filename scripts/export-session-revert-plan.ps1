[CmdletBinding(PositionalBinding = $false)]
param(
    [string]$SnapshotPath = ".alaric/snapshots/latest.json",
    [string]$WorktreeSummaryPath = ".alaric/worktree/latest.json",
    [string]$ReviewPlanPath = ".alaric/worktree/review-plan.json",
    [string]$ReviewDecisionSummaryPath = ".alaric/worktree/review-decisions/latest-summary.json",
    [string]$OutputPath = ".alaric/snapshots/revert-plan.json",
    [string]$MarkdownPath = ".alaric/snapshots/revert-plan.md",
    [switch]$Json
)

$ErrorActionPreference = "Stop"

$scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$repoRoot = Resolve-Path (Join-Path $scriptDir "..")
$RepoRootFullPath = [System.IO.Path]::GetFullPath($repoRoot.Path).TrimEnd('\', '/')
$RepoRootPrefix = $RepoRootFullPath + [System.IO.Path]::DirectorySeparatorChar
$script:utf8NoBom = [System.Text.UTF8Encoding]::new($false)

function Resolve-RepoPath {
    param([string]$Path)

    if ([System.IO.Path]::IsPathRooted($Path)) {
        return [System.IO.Path]::GetFullPath($Path)
    }
    return [System.IO.Path]::GetFullPath((Join-Path $repoRoot $Path))
}

function Get-RelativeRepoPath {
    param([string]$Path)

    $fullPath = [System.IO.Path]::GetFullPath($Path)
    if ($fullPath.Equals($RepoRootFullPath, [System.StringComparison]::OrdinalIgnoreCase)) {
        return "."
    }
    if ($fullPath.StartsWith($RepoRootPrefix, [System.StringComparison]::OrdinalIgnoreCase)) {
        return $fullPath.Substring($RepoRootPrefix.Length).Replace("\", "/")
    }

    $rootUri = [System.Uri]$RepoRootPrefix
    $targetUri = [System.Uri]$fullPath
    return [System.Uri]::UnescapeDataString($rootUri.MakeRelativeUri($targetUri).ToString()).Replace("\", "/")
}

function Assert-InRepo {
    param(
        [string]$Path,
        [string]$Name
    )

    $target = [System.IO.Path]::GetFullPath($Path).TrimEnd('\', '/')
    if (-not ($target.Equals($RepoRootFullPath, [System.StringComparison]::OrdinalIgnoreCase) -or $target.StartsWith($RepoRootPrefix, [System.StringComparison]::OrdinalIgnoreCase))) {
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
        throw "$Name must be ignored by git before reading or writing session revert plans: $(ConvertTo-SafeText $relative)"
    }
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

function Write-Utf8TextFile {
    param(
        [string]$Path,
        [string]$Text
    )

    [System.IO.File]::WriteAllText($Path, $Text, $script:utf8NoBom)
}

function Write-Utf8LinesFile {
    param(
        [string]$Path,
        [string[]]$Lines
    )

    [System.IO.File]::WriteAllLines($Path, $Lines, $script:utf8NoBom)
}

function Read-Utf8JsonFile {
    param([string]$Path)

    $jsonText = [System.IO.File]::ReadAllText($Path, [System.Text.Encoding]::UTF8)
    return $jsonText | ConvertFrom-Json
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

function ConvertTo-Int {
    param([object]$Value)

    if ($null -eq $Value) {
        return 0
    }
    try {
        return [int]$Value
    } catch {
        return 0
    }
}

function ConvertTo-StringValue {
    param([object]$Value)

    if ($null -eq $Value) {
        return ""
    }
    return ConvertTo-SafeText ([string]$Value)
}

function New-InputRecord {
    param(
        [string]$Path,
        [string]$Name,
        [bool]$Required
    )

    $absolute = Resolve-RepoPath $Path
    Assert-InRepo $absolute $Name
    $relative = ConvertTo-SafeText (Get-RelativeRepoPath $absolute)
    if (Test-Path -LiteralPath $absolute -PathType Leaf) {
        Assert-GitIgnored $absolute $Name
        return [ordered]@{
            name     = $Name
            path     = $relative
            exists   = $true
            required = $Required
            error    = ""
            data     = Read-Utf8JsonFile $absolute
        }
    }

    return [ordered]@{
        name     = $Name
        path     = $relative
        exists   = $false
        required = $Required
        error    = ""
        data     = $null
    }
}

function Get-SensitivePathReason {
    param([string]$Path)

    $normalized = ([string]$Path).Replace("\", "/").Trim()
    while ($normalized.StartsWith("./", [System.StringComparison]::Ordinal)) {
        $normalized = $normalized.Substring(2)
    }
    if ([string]::IsNullOrWhiteSpace($normalized)) {
        return ""
    }
    if ($normalized -match '(^|/)\.env($|[.\-_/])') {
        return "env_file"
    }
    if ($normalized -match '(^|/)\.(z9|alaric)(\.local)?\.toml$') {
        return "private_config"
    }
    if ($normalized -match '^\.alaric/') {
        return "private_agent_artifact"
    }
    if ($normalized -match '(?i)\.(pem|key|pkcs12|pfx)$') {
        return "private_key_material"
    }
    if ($normalized -match '(^|/)id_(rsa|ed25519|ecdsa)$') {
        return "ssh_private_key"
    }
    if ($normalized -match '(?i)(^|/)(credentials|credentials[^/]*\.(json|ya?ml)|secrets?\.(json|ya?ml))$') {
        return "credentials_or_secrets"
    }
    return ""
}

function Add-FileRecord {
    param(
        [System.Collections.Generic.List[object]]$Records,
        [hashtable]$Seen,
        [string]$Status,
        [string]$Path,
        [string]$Source
    )

    $safePath = ConvertTo-SafeText $Path
    if ([string]::IsNullOrWhiteSpace($safePath)) {
        return
    }
    $safeStatus = ConvertTo-SafeText $Status 40
    $key = "$safeStatus|$safePath|$Source"
    if ($Seen.ContainsKey($key)) {
        return
    }
    $Seen[$key] = $true
    $reason = Get-SensitivePathReason $safePath
    $Records.Add([ordered]@{
        status             = $safeStatus
        path               = $safePath
        source             = ConvertTo-SafeText $Source 80
        sensitive_path     = -not [string]::IsNullOrWhiteSpace($reason)
        sensitive_category = $reason
        untracked          = $safeStatus -eq "??"
    }) | Out-Null
}

function Get-FileRecords {
    param(
        [object]$WorktreeSummary,
        [object]$ReviewPlan
    )

    $records = [System.Collections.Generic.List[object]]::new()
    $seen = @{}

    foreach ($file in @((Get-PropertyValue $WorktreeSummary "files" @()))) {
        Add-FileRecord $records $seen (ConvertTo-StringValue (Get-PropertyValue $file "status" "")) (ConvertTo-StringValue (Get-PropertyValue $file "path" "")) "worktree_summary"
    }

    foreach ($group in @((Get-PropertyValue $ReviewPlan "groups" @()))) {
        $groupId = ConvertTo-StringValue (Get-PropertyValue $group "id" "")
        foreach ($file in @((Get-PropertyValue $group "sample_files" @()))) {
            Add-FileRecord $records $seen (ConvertTo-StringValue (Get-PropertyValue $file "status" "")) (ConvertTo-StringValue (Get-PropertyValue $file "path" "")) "review_plan:$groupId"
        }
    }

    return @($records.ToArray())
}

function Get-LatestDecisionByGroup {
    param([object]$DecisionSummary)

    $map = @{}
    foreach ($record in @((Get-PropertyValue $DecisionSummary "records_by_group" @()))) {
        $group = Get-PropertyValue $record "group" $null
        $groupId = ConvertTo-StringValue (Get-PropertyValue $group "id" "")
        if (-not [string]::IsNullOrWhiteSpace($groupId)) {
            $map[$groupId] = $record
        }
    }
    return $map
}

function Get-DecisionStatus {
    param(
        [hashtable]$DecisionMap,
        [string]$GroupId
    )

    if ($null -eq $DecisionMap -or [string]::IsNullOrWhiteSpace($GroupId) -or -not $DecisionMap.ContainsKey($GroupId)) {
        return [ordered]@{
            available         = $false
            decision          = "none"
            validation_status = "not_recorded"
            decision_id       = ""
        }
    }
    $record = $DecisionMap[$GroupId]
    $decision = Get-PropertyValue $record "decision" $null
    return [ordered]@{
        available         = $true
        decision          = ConvertTo-StringValue (Get-PropertyValue $decision "value" "")
        validation_status = ConvertTo-StringValue (Get-PropertyValue $decision "validation_status" "")
        decision_id       = ConvertTo-StringValue (Get-PropertyValue $record "decision_id" "")
    }
}

function Get-ReviewGroups {
    param(
        [object]$ReviewPlan,
        [hashtable]$DecisionMap
    )

    $groups = [System.Collections.Generic.List[object]]::new()
    foreach ($group in @((Get-PropertyValue $ReviewPlan "groups" @()))) {
        $groupId = ConvertTo-StringValue (Get-PropertyValue $group "id" "")
        $decisionStatus = Get-DecisionStatus $DecisionMap $groupId
        $groups.Add([ordered]@{
            id                            = $groupId
            area                          = ConvertTo-StringValue (Get-PropertyValue $group "area" "")
            scope                         = ConvertTo-StringValue (Get-PropertyValue $group "scope" "")
            count                         = ConvertTo-Int (Get-PropertyValue $group "count" 0)
            group_fingerprint             = ConvertTo-StringValue (Get-PropertyValue $group "group_fingerprint" "")
            group_fingerprint_algorithm   = ConvertTo-StringValue (Get-PropertyValue $group "group_fingerprint_algorithm" "")
            validation_command            = ConvertTo-StringValue (Get-PropertyValue $group "validation_command" "")
            sample_files                  = @((Get-PropertyValue $group "sample_files" @()) | Select-Object -First 8 | ForEach-Object {
                [ordered]@{
                    status = ConvertTo-StringValue (Get-PropertyValue $_ "status" "")
                    path   = ConvertTo-StringValue (Get-PropertyValue $_ "path" "")
                }
            })
            decision                      = $decisionStatus
            destructive_command_generated = $false
        }) | Out-Null
    }
    return @($groups.ToArray())
}

function Get-SourceStatus {
    param(
        [object]$Record,
        [object]$Data
    )

    if ($null -eq $Record -or $Record.exists -ne $true -or $null -eq $Data) {
        return "missing"
    }
    return ConvertTo-StringValue (Get-PropertyValue $Data "status" "unknown")
}

function Get-SnapshotWorktree {
    param([object]$Snapshot)

    return Get-PropertyValue $Snapshot "worktree" $null
}

function Get-SessionIdFromSnapshot {
    param([object]$Snapshot)

    $source = Get-PropertyValue $Snapshot "source" $null
    $fromSource = ConvertTo-StringValue (Get-PropertyValue $source "session_id" "")
    if (-not [string]::IsNullOrWhiteSpace($fromSource)) {
        return $fromSource
    }
    $sessionSnapshot = Get-PropertyValue $Snapshot "session_snapshot" $null
    $session = Get-PropertyValue $sessionSnapshot "session" $null
    return ConvertTo-StringValue (Get-PropertyValue $session "id" "")
}

function Add-Reason {
    param(
        [System.Collections.Generic.List[object]]$Reasons,
        [string]$Code,
        [string]$Message
    )

    $Reasons.Add([ordered]@{
        code    = ConvertTo-SafeText $Code 80
        message = ConvertTo-SafeText $Message
    }) | Out-Null
}

function New-RevertPlanReport {
    param(
        [object]$SnapshotInput,
        [object]$WorktreeInput,
        [object]$ReviewPlanInput,
        [object]$DecisionInput,
        [string]$OutputAbsolute,
        [string]$MarkdownAbsolute
    )

    $snapshot = $SnapshotInput.data
    $worktree = $WorktreeInput.data
    $reviewPlan = $ReviewPlanInput.data
    $decisionSummary = $DecisionInput.data

    $snapshotWorktree = Get-SnapshotWorktree $snapshot
    $snapshotWorktreeFingerprint = ConvertTo-StringValue (Get-PropertyValue $snapshotWorktree "worktree_fingerprint" "")
    $currentWorktreeFingerprint = ConvertTo-StringValue (Get-PropertyValue $worktree "worktree_fingerprint" "")
    if ([string]::IsNullOrWhiteSpace($currentWorktreeFingerprint)) {
        $currentWorktreeFingerprint = ConvertTo-StringValue (Get-PropertyValue $reviewPlan "worktree_fingerprint" "")
    }
    $fingerprintMatch = $false
    if (-not [string]::IsNullOrWhiteSpace($snapshotWorktreeFingerprint) -and -not [string]::IsNullOrWhiteSpace($currentWorktreeFingerprint)) {
        $fingerprintMatch = $snapshotWorktreeFingerprint -eq $currentWorktreeFingerprint
    }

    $fileRecords = @(Get-FileRecords $worktree $reviewPlan)
    $sensitiveFiles = @($fileRecords | Where-Object { $_.sensitive_path -eq $true })
    $untrackedFiles = @($fileRecords | Where-Object { $_.untracked -eq $true })
    $decisionMap = Get-LatestDecisionByGroup $decisionSummary
    $reviewGroups = @(Get-ReviewGroups $reviewPlan $decisionMap)
    $pendingGroups = @($reviewGroups | Where-Object { $_.decision.available -ne $true -or $_.decision.validation_status -ne "pass" })

    $blockedReasons = [System.Collections.Generic.List[object]]::new()
    $requiredInputs = @($SnapshotInput, $WorktreeInput, $ReviewPlanInput)
    foreach ($inputRecord in @($requiredInputs)) {
        if ($inputRecord.exists -ne $true) {
            Add-Reason $blockedReasons "input_missing" ("required input is missing: {0}" -f $inputRecord.path)
        }
    }

    $snapshotStatus = Get-SourceStatus $SnapshotInput $snapshot
    $worktreeStatus = Get-SourceStatus $WorktreeInput $worktree
    $reviewPlanStatus = Get-SourceStatus $ReviewPlanInput $reviewPlan
    if ($SnapshotInput.exists -eq $true -and $snapshotStatus -notin @("pass", "review")) {
        Add-Reason $blockedReasons "snapshot_unavailable" ("session snapshot status is {0}" -f $snapshotStatus)
    }
    if ($SnapshotInput.exists -eq $true -and $WorktreeInput.exists -eq $true -and -not $fingerprintMatch) {
        if ([string]::IsNullOrWhiteSpace($snapshotWorktreeFingerprint) -or [string]::IsNullOrWhiteSpace($currentWorktreeFingerprint)) {
            Add-Reason $blockedReasons "fingerprint_missing" "snapshot or current worktree fingerprint is missing"
        } else {
            Add-Reason $blockedReasons "stale_snapshot" "snapshot worktree fingerprint does not match current worktree fingerprint"
        }
    }
    if ($sensitiveFiles.Count -gt 0) {
        Add-Reason $blockedReasons "sensitive_path" ("current plan includes sensitive or private paths: {0}" -f $sensitiveFiles.Count)
    }
    if ($untrackedFiles.Count -gt 0) {
        Add-Reason $blockedReasons "untracked_deletion_risk" ("current worktree includes untracked files: {0}" -f $untrackedFiles.Count)
    }

    $status = "ready_for_review"
    $failureCategory = "none"
    if ($blockedReasons.Count -gt 0) {
        $failureCategory = ConvertTo-StringValue (Get-PropertyValue $blockedReasons[0] "code" "blocked")
        switch ($failureCategory) {
            "input_missing" { $status = "unavailable"; break }
            "snapshot_unavailable" { $status = "unavailable"; break }
            "fingerprint_missing" { $status = "unavailable"; break }
            "stale_snapshot" { $status = "blocked_stale_snapshot"; break }
            "sensitive_path" { $status = "blocked_sensitive_path"; break }
            "untracked_deletion_risk" { $status = "blocked_untracked_deletion"; break }
            default { $status = "blocked"; break }
        }
    } elseif ($pendingGroups.Count -gt 0) {
        $status = "ready_for_review"
        $failureCategory = "review_decision_pending"
    }

    $nextAction = "review groups, run validation commands, then record decisions before any manual restore"
    if ($status -eq "unavailable") {
        $nextAction = "refresh session-snapshot and worktree-review inputs before planning restore"
    } elseif ($status -like "blocked*") {
        $nextAction = "resolve blocked reasons and regenerate the plan"
    }

    return [ordered]@{
        schema_version   = 1
        generated_at     = Get-Date -Format "o"
        status           = $status
        failure_category = $failureCategory
        output_path      = ConvertTo-SafeText (Get-RelativeRepoPath $OutputAbsolute)
        markdown_path    = ConvertTo-SafeText (Get-RelativeRepoPath $MarkdownAbsolute)
        inputs           = [ordered]@{
            snapshot                = [ordered]@{ path = $SnapshotInput.path; exists = [bool]$SnapshotInput.exists; status = $snapshotStatus }
            worktree_summary        = [ordered]@{ path = $WorktreeInput.path; exists = [bool]$WorktreeInput.exists; status = $worktreeStatus }
            review_plan             = [ordered]@{ path = $ReviewPlanInput.path; exists = [bool]$ReviewPlanInput.exists; status = $reviewPlanStatus }
            review_decision_summary = [ordered]@{ path = $DecisionInput.path; exists = [bool]$DecisionInput.exists; status = Get-SourceStatus $DecisionInput $decisionSummary }
        }
        snapshot        = [ordered]@{
            available                      = [bool]($SnapshotInput.exists -eq $true -and $null -ne $snapshot)
            session_id                     = Get-SessionIdFromSnapshot $snapshot
            generated_at                   = ConvertTo-StringValue (Get-PropertyValue $snapshot "generated_at" "")
            worktree_fingerprint           = $snapshotWorktreeFingerprint
            worktree_fingerprint_algorithm = ConvertTo-StringValue (Get-PropertyValue $snapshotWorktree "worktree_fingerprint_algorithm" "")
            current_worktree_fingerprint   = $currentWorktreeFingerprint
            fingerprint_match              = $fingerprintMatch
        }
        worktree        = [ordered]@{
            available            = [bool]($WorktreeInput.exists -eq $true -and $null -ne $worktree)
            total_count          = ConvertTo-Int (Get-PropertyValue $worktree "total_count" 0)
            review_group_count   = ConvertTo-Int (Get-PropertyValue $reviewPlan "group_count" 0)
            sensitive_path_count = [int]$sensitiveFiles.Count
            untracked_file_count = [int]$untrackedFiles.Count
            files                = @($fileRecords | Select-Object -First 80)
        }
        review_plan     = [ordered]@{
            available           = [bool]($ReviewPlanInput.exists -eq $true -and $null -ne $reviewPlan)
            total_count         = ConvertTo-Int (Get-PropertyValue $reviewPlan "total_count" 0)
            group_count         = [int]$reviewGroups.Count
            pending_group_count = [int]$pendingGroups.Count
            groups              = @($reviewGroups)
        }
        blocked_reasons = @($blockedReasons.ToArray())
        revert_plan     = [ordered]@{
            available                     = $status -eq "ready_for_review"
            requires_human_review         = $true
            next_action                   = $nextAction
            executes_revert               = $false
            destructive_command_generated = $false
        }
        sensitive_policy = [ordered]@{
            stores_secret_value            = $false
            stores_diff_content            = $false
            stores_file_content            = $false
            stores_full_output             = $false
            stores_audit_input             = $false
            stores_file_paths              = $true
            output_git_ignored             = $true
            read_only                      = $true
            executes_revert                = $false
            destructive_command_generated  = $false
        }
    }
}

function Write-RevertPlanMarkdown {
    param(
        [object]$Report,
        [string]$Path
    )

    $lines = [System.Collections.Generic.List[string]]::new()
    $lines.Add("# Session revert plan")
    $lines.Add("")
    $lines.Add(("Generated: {0}" -f $Report.generated_at))
    $lines.Add(("Status: {0}; failure: {1}" -f $Report.status, $Report.failure_category))
    $lines.Add("")
    $lines.Add("This is a local read-only revert planning preview. It does not store diff content, file content, audit input, full output, or secrets. It does not execute restore actions or generate destructive commands.")
    $lines.Add("")
    $lines.Add("## Inputs")
    $lines.Add(('- Snapshot: `{0}` exists={1} status={2}' -f $Report.inputs.snapshot.path, $Report.inputs.snapshot.exists, $Report.inputs.snapshot.status))
    $lines.Add(('- Worktree summary: `{0}` exists={1} status={2}' -f $Report.inputs.worktree_summary.path, $Report.inputs.worktree_summary.exists, $Report.inputs.worktree_summary.status))
    $lines.Add(('- Review plan: `{0}` exists={1} status={2}' -f $Report.inputs.review_plan.path, $Report.inputs.review_plan.exists, $Report.inputs.review_plan.status))
    $lines.Add(('- Review decisions: `{0}` exists={1} status={2}' -f $Report.inputs.review_decision_summary.path, $Report.inputs.review_decision_summary.exists, $Report.inputs.review_decision_summary.status))
    $lines.Add("")
    $lines.Add("## Fingerprints")
    $lines.Add(('- Snapshot fingerprint: `{0}`' -f $Report.snapshot.worktree_fingerprint))
    $lines.Add(('- Current fingerprint: `{0}`' -f $Report.snapshot.current_worktree_fingerprint))
    $lines.Add(("- Match: {0}" -f $Report.snapshot.fingerprint_match))
    $lines.Add("")
    if (@($Report.blocked_reasons).Count -gt 0) {
        $lines.Add("## Blocked reasons")
        foreach ($reason in @($Report.blocked_reasons)) {
            $lines.Add(("- {0}: {1}" -f $reason.code, $reason.message))
        }
        $lines.Add("")
    }
    $lines.Add("## Review groups")
    if (@($Report.review_plan.groups).Count -eq 0) {
        $lines.Add("- No review groups are available.")
    } else {
        foreach ($group in @($Report.review_plan.groups)) {
            $lines.Add(('- `{0}` area={1} files={2} decision={3}/{4}' -f $group.id, $group.area, $group.count, $group.decision.decision, $group.decision.validation_status))
            $lines.Add(('  - Validate: `{0}`' -f $group.validation_command))
            foreach ($file in @($group.sample_files | Select-Object -First 5)) {
                $lines.Add(('  - `{0}` {1}' -f $file.status, $file.path))
            }
        }
    }
    $lines.Add("")
    $lines.Add("## Next action")
    $lines.Add(("- {0}" -f $Report.revert_plan.next_action))
    Write-Utf8LinesFile $Path $lines.ToArray()
}

Push-Location $repoRoot
try {
    $outputAbsolute = Resolve-RepoPath $OutputPath
    $markdownAbsolute = Resolve-RepoPath $MarkdownPath
    Assert-InRepo $outputAbsolute "OutputPath"
    Assert-InRepo $markdownAbsolute "MarkdownPath"
    Assert-GitIgnored $outputAbsolute "OutputPath"
    Assert-GitIgnored $markdownAbsolute "MarkdownPath"

    $snapshotInput = New-InputRecord $SnapshotPath "SnapshotPath" $true
    $worktreeInput = New-InputRecord $WorktreeSummaryPath "WorktreeSummaryPath" $true
    $reviewPlanInput = New-InputRecord $ReviewPlanPath "ReviewPlanPath" $true
    $decisionInput = New-InputRecord $ReviewDecisionSummaryPath "ReviewDecisionSummaryPath" $false

    $report = New-RevertPlanReport $snapshotInput $worktreeInput $reviewPlanInput $decisionInput $outputAbsolute $markdownAbsolute

    [System.IO.Directory]::CreateDirectory((Split-Path -Parent $outputAbsolute)) | Out-Null
    [System.IO.Directory]::CreateDirectory((Split-Path -Parent $markdownAbsolute)) | Out-Null
    $jsonText = $report | ConvertTo-Json -Depth 12
    Write-Utf8TextFile $outputAbsolute $jsonText
    Write-RevertPlanMarkdown $report $markdownAbsolute

    if ($Json) {
        $jsonText
    } else {
        Write-Host "session-revert-plan:ok status=$($report.status) failure=$($report.failure_category) groups=$($report.review_plan.group_count) output=$($report.output_path) markdown=$($report.markdown_path)"
    }
} finally {
    Pop-Location
}
