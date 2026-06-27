[CmdletBinding(PositionalBinding = $false)]
param(
    [string]$SummaryPath = ".alaric/worktree/latest.json",
    [string]$OutputPath = ".alaric/worktree/review-plan.json",
    [string]$MarkdownPath = ".alaric/worktree/review-plan.md",
    [switch]$Json
)

$ErrorActionPreference = "Stop"

$scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$repoRoot = Resolve-Path (Join-Path $scriptDir "..")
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
        throw "$Name must be ignored by git before writing or reading local worktree review plans: $(ConvertTo-SafeText $relative)"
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

function Write-Utf8LinesFile {
    param(
        [string]$Path,
        [string[]]$Lines
    )

    [System.IO.File]::WriteAllLines($Path, $Lines, $script:utf8NoBom)
}

function ConvertTo-Slug {
    param([string]$Text)

    $slug = ([string]$Text).Trim().ToLowerInvariant() -replace '[^a-z0-9._-]+', '-'
    $slug = $slug.Trim('-')
    if ([string]::IsNullOrWhiteSpace($slug)) {
        return "root"
    }
    return $slug
}

function Get-ReviewScope {
    param([string]$Area)

    if ([string]::IsNullOrWhiteSpace($Area) -or $Area -eq ".") {
        return "."
    }
    return ($Area.Trim().Replace("\", "/").TrimEnd("/") + "/")
}

function Format-CommandArgument {
    param([string]$Text)

    if ([string]::IsNullOrWhiteSpace($Text)) {
        return "''"
    }
    return "'" + ($Text -replace "'", "''") + "'"
}

function New-DecisionRecordCommands {
    param([string]$GroupId)

    $quotedGroupId = Format-CommandArgument $GroupId
    $baseCommand = "powershell -NoProfile -ExecutionPolicy Bypass -File scripts\record-worktree-review-decision.ps1 -GroupId $quotedGroupId"
    return [ordered]@{
        needs_review = "$baseCommand -Decision needs_review -ValidationStatus not_run"
        defer        = "$baseCommand -Decision defer -ValidationStatus review"
        accept       = "$baseCommand -Decision accept -ValidationStatus pass"
        discard      = "$baseCommand -Decision discard -ValidationStatus review"
        manual_merge = "$baseCommand -Decision manual_merge -ValidationStatus pass"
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

function Get-GroupFingerprint {
    param([string]$Scope)

    if ([string]::IsNullOrWhiteSpace($Scope)) {
        $Scope = "."
    }
    $statusLines = @(Invoke-GitOutput @("status", "--short", "--", $Scope))
    return Get-ScopedContentFingerprint -Scope $Scope -StatusLines $statusLines
}

function ConvertTo-SafeFiles {
    param([object[]]$Files)

    return @($Files | ForEach-Object {
        [ordered]@{
            status = ConvertTo-SafeText ([string]$_.status)
            path   = ConvertTo-SafeText ([string]$_.path)
        }
    })
}

function New-PlanGroup {
    param(
        [int]$Index,
        [object]$Group,
        [object]$Summary
    )

    $area = ConvertTo-SafeText ([string]$Group.area)
    $scope = Get-ReviewScope $area
    $quotedScope = Format-CommandArgument $scope
    $id = "group-{0:D2}-{1}" -f $Index, (ConvertTo-Slug $area)
    if (-not [string]::IsNullOrWhiteSpace([string]$Group.group_fingerprint) -and [string]$Group.group_fingerprint_algorithm -eq "sha256:git-status-raw-filehash-v3") {
        $groupFingerprint = ConvertTo-SafeText ([string]$Group.group_fingerprint)
    } elseif ($scope -eq ".") {
        $groupFingerprint = ConvertTo-SafeText ([string]$Summary.worktree_fingerprint)
    } else {
        $statusLines = @(Invoke-GitOutput @("status", "--short", "--", $scope))
        $groupFingerprint = Get-ScopedContentFingerprint -Scope $scope -StatusLines $statusLines
    }
    [ordered]@{
        id = $id
        area = $area
        scope = $scope
        group_fingerprint = $groupFingerprint
        group_fingerprint_algorithm = "sha256:git-status-raw-filehash-v3"
        count = [int]$Group.count
        status_counts = @($Group.status_counts)
        sample_files = @(ConvertTo-SafeFiles @($Group.files))
        review_command = if ($scope -eq ".") { "git status --short" } else { "git status --short -- $quotedScope" }
        diff_command = if ($scope -eq ".") { "git diff -- ."; } else { "git diff -- $quotedScope" }
        validation_command = ConvertTo-SafeText ([string]$Group.suggested_validation)
        accept_path = "review, validate, then accept through existing Agent Review apply flow or manual patch after explicit confirmation"
        discard_path = "requires explicit manual confirmation; this plan does not emit destructive restore or clean commands"
        merge_path = "manual merge first, then mark resolved through existing Agent Review resolve flow when applicable"
        decision_commands = New-DecisionRecordCommands $id
        destructive_command_generated = $false
    }
}

function New-ReviewPlan {
    param(
        [object]$Summary,
        [string]$SummaryAbsolute,
        [string]$OutputAbsolute,
        [string]$MarkdownAbsolute
    )

    $groups = [System.Collections.Generic.List[object]]::new()
    $index = 0
    foreach ($group in @($Summary.review_groups)) {
        $index++
        $groups.Add((New-PlanGroup $index $group $Summary))
    }

    [ordered]@{
        schema_version = 1
        generated_at = Get-Date -Format "o"
        status = if ([int]$Summary.total_count -gt 0) { "review" } else { "pass" }
        summary_path = ConvertTo-SafeText (Get-RelativeRepoPath $SummaryAbsolute)
        output_path = ConvertTo-SafeText (Get-RelativeRepoPath $OutputAbsolute)
        markdown_path = ConvertTo-SafeText (Get-RelativeRepoPath $MarkdownAbsolute)
        total_count = [int]$Summary.total_count
        group_count = [int]$groups.Count
        worktree_fingerprint = ConvertTo-SafeText ([string]$Summary.worktree_fingerprint)
        worktree_fingerprint_algorithm = ConvertTo-SafeText ([string]$Summary.worktree_fingerprint_algorithm)
        group_fingerprint_algorithm = "sha256:git-status-raw-filehash-v3"
        groups = @($groups)
        next_steps = @(
            "review groups from largest to smallest",
            "run each validation_command before accepting a group",
            "apply, discard, or manual_merge only after explicit confirmation outside this script"
        )
        sensitive_policy = [ordered]@{
            stores_secret_value = $false
            stores_diff_content = $false
            stores_file_content = $false
            stores_file_paths   = $true
            output_git_ignored  = $true
            destructive_command_generated = $false
        }
    }
}

function Write-ReviewPlanMarkdown {
    param(
        [object]$Plan,
        [string]$Path
    )

    $lines = [System.Collections.Generic.List[string]]::new()
    $lines.Add("# Worktree review plan")
    $lines.Add("")
    $lines.Add(("Generated: {0}" -f $Plan.generated_at))
    $lines.Add(("Status: {0}; total changed files: {1}; groups: {2}" -f $Plan.status, $Plan.total_count, $Plan.group_count))
    $lines.Add("")
    $lines.Add("This file is a local read-only review aid. It does not contain diff content, file content, secrets, or destructive commands.")
    $lines.Add("")
    foreach ($group in @($Plan.groups)) {
        $lines.Add(("## {0} ({1} files)" -f $group.area, $group.count))
        $lines.Add("")
        $lines.Add(('- Review: `{0}`' -f $group.review_command))
        $lines.Add(('- Diff: `{0}`' -f $group.diff_command))
        $lines.Add(('- Validate: `{0}`' -f $group.validation_command))
        $lines.Add(('- Accept path: {0}' -f $group.accept_path))
        $lines.Add(('- Discard path: {0}' -f $group.discard_path))
        $lines.Add(('- Manual merge path: {0}' -f $group.merge_path))
        $lines.Add("")
        $lines.Add("Record decision commands:")
        $lines.Add(('- needs_review: `{0}`' -f $group.decision_commands.needs_review))
        $lines.Add(('- defer: `{0}`' -f $group.decision_commands.defer))
        $lines.Add(('- accept: `{0}`' -f $group.decision_commands.accept))
        $lines.Add(('- discard: `{0}`' -f $group.decision_commands.discard))
        $lines.Add(('- manual_merge: `{0}`' -f $group.decision_commands.manual_merge))
        $lines.Add("")
        $lines.Add("Sample files:")
        foreach ($file in @($group.sample_files | Select-Object -First 8)) {
            $lines.Add(('- `{0}` {1}' -f $file.status, $file.path))
        }
        $lines.Add("")
    }
    Write-Utf8LinesFile $Path $lines.ToArray()
}

function Test-ReviewPlanCacheHit {
    param(
        [object]$Plan,
        [object]$Summary,
        [string]$SummaryAbsolute,
        [string]$OutputAbsolute,
        [string]$MarkdownAbsolute
    )

    if ($null -eq $Plan -or $null -eq $Summary) {
        return $false
    }
    try {
        if ([int]$Plan.schema_version -ne 1) {
            return $false
        }
        if ([string]$Plan.worktree_fingerprint -ne [string]$Summary.worktree_fingerprint) {
            return $false
        }
        if ([string]$Plan.worktree_fingerprint_algorithm -ne [string]$Summary.worktree_fingerprint_algorithm) {
            return $false
        }
        if ([string]$Plan.group_fingerprint_algorithm -ne "sha256:git-status-raw-filehash-v3") {
            return $false
        }
        if ([int]$Plan.group_count -ne @($Summary.review_groups).Count) {
            return $false
        }
        if ([string]$Plan.summary_path -ne (Get-RelativeRepoPath $SummaryAbsolute)) {
            return $false
        }
        if ([string]$Plan.output_path -ne (Get-RelativeRepoPath $OutputAbsolute)) {
            return $false
        }
        if ([string]$Plan.markdown_path -ne (Get-RelativeRepoPath $MarkdownAbsolute)) {
            return $false
        }
        if (-not (Test-Path -LiteralPath $MarkdownAbsolute -PathType Leaf)) {
            return $false
        }
        foreach ($group in @($Plan.groups)) {
            if ([string]::IsNullOrWhiteSpace([string]$group.group_fingerprint)) {
                return $false
            }
        }
    } catch {
        return $false
    }
    return $true
}

Push-Location $repoRoot
try {
    $summaryAbsolute = Resolve-RepoPath $SummaryPath
    $outputAbsolute = Resolve-RepoPath $OutputPath
    $markdownAbsolute = Resolve-RepoPath $MarkdownPath

    Assert-InRepo $summaryAbsolute "SummaryPath"
    Assert-InRepo $outputAbsolute "OutputPath"
    Assert-InRepo $markdownAbsolute "MarkdownPath"
    Assert-GitIgnored $summaryAbsolute "SummaryPath"
    Assert-GitIgnored $outputAbsolute "OutputPath"
    Assert-GitIgnored $markdownAbsolute "MarkdownPath"

    if (-not (Test-Path -LiteralPath $summaryAbsolute -PathType Leaf)) {
        throw "SummaryPath not found; run scripts\summarize-worktree-changes.ps1 first: $(ConvertTo-SafeText $SummaryPath)"
    }

    $summary = Read-Utf8JsonFile $summaryAbsolute
    if ($null -eq $summary.review_groups) {
        throw "SummaryPath does not contain review_groups; refresh scripts\summarize-worktree-changes.ps1 first."
    }

    $cachedJsonText = ""
    $cachedPlan = $null
    if (Test-Path -LiteralPath $outputAbsolute -PathType Leaf) {
        try {
            $cachedJsonText = Read-Utf8Text $outputAbsolute
            $cachedPlan = $cachedJsonText | ConvertFrom-Json
        } catch {
            $cachedJsonText = ""
            $cachedPlan = $null
        }
    }
    if (Test-ReviewPlanCacheHit $cachedPlan $summary $summaryAbsolute $outputAbsolute $markdownAbsolute) {
        if ($Json) {
            $cachedJsonText
        } else {
            Write-Host "worktree-review-plan:ok status=$($cachedPlan.status) total=$($cachedPlan.total_count) groups=$($cachedPlan.group_count) output=$($cachedPlan.output_path) markdown=$($cachedPlan.markdown_path) cache=reused"
        }
        return
    }

    $plan = New-ReviewPlan $summary $summaryAbsolute $outputAbsolute $markdownAbsolute

    New-Item -ItemType Directory -Force -Path (Split-Path -Parent $outputAbsolute) | Out-Null
    $jsonText = $plan | ConvertTo-Json -Depth 10
    Write-Utf8TextFile $outputAbsolute $jsonText
    Write-ReviewPlanMarkdown $plan $markdownAbsolute

    if ($Json) {
        $jsonText
    } else {
        Write-Host "worktree-review-plan:ok status=$($plan.status) total=$($plan.total_count) groups=$($plan.group_count) output=$($plan.output_path) markdown=$($plan.markdown_path)"
    }
} finally {
    Pop-Location
}
