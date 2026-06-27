param(
    [string]$OutputPath = ".alaric/worktree/latest.json",
    [int]$FileLimit = 80,
    [ValidateRange(1, 10000)]
    [int]$ReviewGroupSplitThreshold = 30,
    [switch]$Json
)

$ErrorActionPreference = "Stop"

$scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$repoRoot = Resolve-Path (Join-Path $scriptDir "..")
$script:utf8NoBom = [System.Text.UTF8Encoding]::new($false)
$script:WorktreeSummaryStopwatch = [System.Diagnostics.Stopwatch]::StartNew()
$script:WorktreeSummaryLastElapsedMs = 0
$script:WorktreeSummaryPhaseTimings = [System.Collections.Generic.List[object]]::new()

function Add-WorktreeSummaryPhaseTiming {
    param([string]$Name)

    $elapsedMs = [int64]$script:WorktreeSummaryStopwatch.ElapsedMilliseconds
    $durationMs = $elapsedMs - [int64]$script:WorktreeSummaryLastElapsedMs
    if ($durationMs -lt 0) {
        $durationMs = 0
    }
    $script:WorktreeSummaryLastElapsedMs = $elapsedMs
    $script:WorktreeSummaryPhaseTimings.Add([ordered]@{
        name        = [string]$Name
        duration_ms = $durationMs
        elapsed_ms  = $elapsedMs
    }) | Out-Null
}

function Get-WorktreeSummaryPhaseTimings {
    return @($script:WorktreeSummaryPhaseTimings)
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

    $rootUri = [System.Uri](([System.IO.Path]::GetFullPath($repoRoot.Path).TrimEnd('\', '/') + [System.IO.Path]::DirectorySeparatorChar))
    $targetUri = [System.Uri]([System.IO.Path]::GetFullPath($Path))
    return [System.Uri]::UnescapeDataString($rootUri.MakeRelativeUri($targetUri).ToString()).Replace("\", "/")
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
    return (Join-Path $directory ($fileName + "-summary" + $extension))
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
        throw "$Name must be ignored by git before writing worktree summaries: $(ConvertTo-SafeText $relative)"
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

function Write-Utf8TextFile {
    param(
        [string]$Path,
        [string]$Text
    )

    [System.IO.File]::WriteAllText($Path, $Text, $script:utf8NoBom)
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

function ConvertTo-CountRecords {
    param([hashtable]$Map)

    return @($Map.GetEnumerator() |
        Sort-Object @{ Expression = "Value"; Descending = $true }, @{ Expression = "Key"; Descending = $false } |
        ForEach-Object {
            [ordered]@{
                name  = [string]$_.Key
                count = [int]$_.Value
            }
        })
}

function ConvertTo-SafeCountRecords {
    param([object[]]$Records)

    return @($Records | ForEach-Object {
            [ordered]@{
                name  = ConvertTo-SafeText ([string]$_.name)
                count = [int]$_.count
            }
        })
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

function Get-StatusLinePaths {
    param([string]$Line)

    $raw = [string]$Line
    $path = $raw.Trim()
    if ($raw -match '^(?<status>[ MADRCU?!]{1,2})\s+(?<path>.+)$') {
        $path = $Matches.path.Trim()
    }
    if ($path -match "^(?<old>.+) -> (?<new>.+)$") {
        return @($Matches.old.Trim(), $Matches.new.Trim())
    }
    return @($path)
}

function Get-PathStateLine {
    param([string]$RelativePath)

    $normalizedPath = ([string]$RelativePath).Replace("\", "/")
    if ([string]::IsNullOrWhiteSpace($normalizedPath)) {
        return "path`t`tmissing`t0`t0"
    }
    $absolutePath = Join-Path $repoRoot $normalizedPath
    if ([System.IO.File]::Exists($absolutePath)) {
        $item = [System.IO.FileInfo]::new($absolutePath)
        return "path`t$normalizedPath`tfile`t$([int64]$item.Length)`t$([int64]$item.LastWriteTimeUtc.Ticks)"
    }
    if ([System.IO.Directory]::Exists($absolutePath)) {
        $item = [System.IO.DirectoryInfo]::new($absolutePath)
        return "path`t$normalizedPath`tdirectory`t0`t$([int64]$item.LastWriteTimeUtc.Ticks)"
    }
    return "path`t$normalizedPath`tmissing`t0`t0"
}

function Get-WorktreeStateFingerprint {
    param([string[]]$StatusLines)

    $parts = [System.Collections.Generic.List[string]]::new()
    $parts.Add("algorithm=sha256:status-path-length-mtime-index-v1") | Out-Null
    $parts.Add("status") | Out-Null
    foreach ($line in @($StatusLines)) {
        $parts.Add([string]$line) | Out-Null
    }

    $pathSet = New-Object "System.Collections.Generic.HashSet[string]" ([System.StringComparer]::Ordinal)
    foreach ($line in @($StatusLines)) {
        foreach ($path in @(Get-StatusLinePaths $line)) {
            if (-not [string]::IsNullOrWhiteSpace($path)) {
                [void]$pathSet.Add(([string]$path).Replace("\", "/"))
            }
        }
    }

    $paths = @($pathSet)
    [System.Array]::Sort($paths, [System.StringComparer]::Ordinal)
    $parts.Add("paths") | Out-Null
    foreach ($path in @($paths)) {
        $parts.Add((Get-PathStateLine $path)) | Out-Null
    }

    $indexPath = Join-Path $repoRoot ".git/index"
    if (Test-Path -LiteralPath $indexPath -PathType Leaf) {
        $indexItem = Get-Item -LiteralPath $indexPath
        $parts.Add("git-index`tfile`t$([int64]$indexItem.Length)`t$([int64]$indexItem.LastWriteTimeUtc.Ticks)") | Out-Null
    } else {
        $parts.Add("git-index`tmissing`t0`t0") | Out-Null
    }

    return Get-StatusFingerprint -StatusLines @($parts.ToArray())
}

function Test-WorktreeSummaryCacheHit {
    param(
        [object]$Summary,
        [string]$OutputRelative,
        [int]$ExpectedFileLimit,
        [int]$ExpectedReviewGroupSplitThreshold,
        [string]$StatusFingerprint,
        [string]$WorktreeStateFingerprint
    )

    if ($null -eq $Summary) {
        return $false
    }
    if ($Summary.schema_version -ne 1) {
        return $false
    }
    if ([string]$Summary.output_path -ne $OutputRelative) {
        return $false
    }
    if ([int]$Summary.file_limit -ne $ExpectedFileLimit -or [int]$Summary.review_group_split_threshold -ne $ExpectedReviewGroupSplitThreshold) {
        return $false
    }
    if ($null -eq $Summary.duration_ms -or $null -eq $Summary.phase_timings) {
        return $false
    }
    if ([string]$Summary.status_fingerprint_algorithm -ne "sha256:git-status-short-v1" -or [string]$Summary.status_fingerprint -ne $StatusFingerprint) {
        return $false
    }
    if ([string]$Summary.worktree_state_fingerprint_algorithm -ne "sha256:status-path-length-mtime-index-v1" -or [string]$Summary.worktree_state_fingerprint -ne $WorktreeStateFingerprint) {
        return $false
    }
    if ([string]$Summary.worktree_fingerprint_algorithm -ne "sha256:git-status-raw-filehash-v3" -or [string]::IsNullOrWhiteSpace([string]$Summary.worktree_fingerprint)) {
        return $false
    }
    if ($null -eq $Summary.review_groups -or $null -eq $Summary.files) {
        return $false
    }
    foreach ($group in @($Summary.review_groups)) {
        if ([string]::IsNullOrWhiteSpace([string]$group.group_fingerprint) -or [string]$group.group_fingerprint_algorithm -ne "sha256:git-status-raw-filehash-v3") {
            return $false
        }
    }
    $policy = $Summary.sensitive_policy
    if ($null -eq $policy -or $policy.stores_secret_value -ne $false -or $policy.stores_diff_content -ne $false -or $policy.stores_file_content -ne $false -or $policy.output_git_ignored -ne $true) {
        return $false
    }
    return $true
}

function New-WorktreeSummarySidecar {
    param(
        [object]$Summary,
        [string]$FullOutputRelative,
        [string]$SummaryRelative,
        [object[]]$PhaseTimings = @(),
        [int64]$DurationMs = -1
    )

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

    [ordered]@{
        schema_version = 1
        generated_at = Get-Date -Format "o"
        summary_of = ConvertTo-SafeText $FullOutputRelative
        output_path = ConvertTo-SafeText $SummaryRelative
        duration_ms = $summaryDurationMs
        phase_timings = @($summaryPhaseTimings)
        status = ConvertTo-SafeText ([string]$Summary.status)
        total_count = [int]$Summary.total_count
        file_limit = [int]$Summary.file_limit
        review_group_split_threshold = [int]$Summary.review_group_split_threshold
        status_fingerprint = ConvertTo-SafeText ([string]$Summary.status_fingerprint)
        status_fingerprint_algorithm = ConvertTo-SafeText ([string]$Summary.status_fingerprint_algorithm)
        worktree_state_fingerprint = ConvertTo-SafeText ([string]$Summary.worktree_state_fingerprint)
        worktree_state_fingerprint_algorithm = ConvertTo-SafeText ([string]$Summary.worktree_state_fingerprint_algorithm)
        worktree_fingerprint = ConvertTo-SafeText ([string]$Summary.worktree_fingerprint)
        worktree_fingerprint_algorithm = ConvertTo-SafeText ([string]$Summary.worktree_fingerprint_algorithm)
        review_group_count = [int]@($Summary.review_groups).Count
        area_counts = @(ConvertTo-SafeCountRecords @($Summary.area_counts))
        status_counts = @(ConvertTo-SafeCountRecords @($Summary.status_counts))
        sensitive_policy = [ordered]@{
            stores_secret_value = $false
            stores_full_output  = $false
            stores_diff_content = $false
            stores_file_content = $false
            stores_file_paths   = $false
            output_git_ignored  = $true
        }
    }
}

function Write-WorktreeSummarySidecar {
    param(
        [object]$Summary,
        [string]$FullOutputPath,
        [string]$SummaryPath,
        [object[]]$PhaseTimings = @(),
        [int64]$DurationMs = -1
    )

    $sidecar = New-WorktreeSummarySidecar $Summary (Get-RelativeRepoPath $FullOutputPath) (Get-RelativeRepoPath $SummaryPath) $PhaseTimings $DurationMs
    $summaryDirectory = Split-Path -Parent $SummaryPath
    if (-not [string]::IsNullOrWhiteSpace($summaryDirectory)) {
        New-Item -ItemType Directory -Force -Path $summaryDirectory | Out-Null
    }
    Write-Utf8TextFile $SummaryPath ($sidecar | ConvertTo-Json -Depth 8)
    return $sidecar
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

function Get-ReviewScope {
    param([string]$Area)

    if ([string]::IsNullOrWhiteSpace($Area) -or $Area -eq ".") {
        return "."
    }
    return ($Area.Trim().Replace("\", "/").TrimEnd("/") + "/")
}

function Test-PathInScope {
    param(
        [string]$Path,
        [string]$Scope
    )

    if ([string]::IsNullOrWhiteSpace($Scope) -or $Scope -eq ".") {
        return $true
    }
    $normalizedPath = ([string]$Path).Replace("\", "/")
    $normalizedScope = ([string]$Scope).Replace("\", "/").TrimEnd("/") + "/"
    return $normalizedPath.StartsWith($normalizedScope, [System.StringComparison]::Ordinal)
}

function New-NormalizedPathSet {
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
    return $pathSet
}

function Test-PathInExplicitSet {
    param(
        [string]$Path,
        [hashtable]$PathSet
    )

    if ([string]::IsNullOrWhiteSpace($Path) -or $null -eq $PathSet) {
        return $false
    }
    $normalizedPath = ([string]$Path).Replace("\", "/")
    while ($normalizedPath.StartsWith("./", [System.StringComparison]::Ordinal)) {
        $normalizedPath = $normalizedPath.Substring(2)
    }
    return $PathSet.ContainsKey($normalizedPath)
}

function Get-RawDiffLinePaths {
    param([string]$Line)

    $parts = @(([string]$Line) -split "`t")
    $paths = [System.Collections.Generic.List[string]]::new()
    for ($i = 1; $i -lt $parts.Count; $i++) {
        $path = [string]$parts[$i]
        if (-not [string]::IsNullOrWhiteSpace($path)) {
            $paths.Add($path.Replace("\", "/")) | Out-Null
        }
    }
    return @($paths.ToArray())
}

function Get-WorktreeFingerprintLinePath {
    param([string]$Line)

    $text = [string]$Line
    if ($text.StartsWith("worktree-missing:", [System.StringComparison]::Ordinal)) {
        return $text.Substring("worktree-missing:".Length)
    }
    if ($text.StartsWith("worktree:", [System.StringComparison]::Ordinal)) {
        $payload = $text.Substring("worktree:".Length)
        $separator = $payload.LastIndexOf(":")
        if ($separator -gt 0) {
            return $payload.Substring(0, $separator)
        }
    }
    return ""
}

function Get-ExplicitPathScopeLabel {
    param([hashtable]$PathSet)

    return "paths:" + ((@($PathSet.Keys) | Sort-Object) -join "|")
}

function Where-LinesInScope {
    param(
        [string[]]$Lines,
        [string]$Scope,
        [ValidateSet("status", "raw", "worktree")]
        [string]$Kind
    )

    if ([string]::IsNullOrWhiteSpace($Scope) -or $Scope -eq ".") {
        return @($Lines)
    }

    $result = [System.Collections.Generic.List[string]]::new()
    foreach ($line in @($Lines)) {
            $paths = @()
            if ($Kind -eq "status") {
                $paths = @(Get-StatusLinePaths ([string]$line))
            } elseif ($Kind -eq "raw") {
                $paths = @(Get-RawDiffLinePaths ([string]$line))
            } else {
                $paths = @(Get-WorktreeFingerprintLinePath ([string]$line))
            }
            foreach ($path in @($paths)) {
                if (Test-PathInScope ([string]$path) $Scope) {
                    $result.Add([string]$line) | Out-Null
                    break
                }
            }
        }
    return @($result.ToArray())
}

function Where-LinesInExplicitPaths {
    param(
        [string[]]$Lines,
        [hashtable]$PathSet,
        [ValidateSet("status", "raw", "worktree")]
        [string]$Kind
    )

    if ($null -eq $PathSet -or $PathSet.Count -eq 0) {
        return @()
    }

    $result = [System.Collections.Generic.List[string]]::new()
    foreach ($line in @($Lines)) {
            $paths = @()
            if ($Kind -eq "status") {
                $paths = @(Get-StatusLinePaths ([string]$line))
            } elseif ($Kind -eq "raw") {
                $paths = @(Get-RawDiffLinePaths ([string]$line))
            } else {
                $paths = @(Get-WorktreeFingerprintLinePath ([string]$line))
            }
            foreach ($path in @($paths)) {
                if (Test-PathInExplicitSet ([string]$path) $PathSet) {
                    $result.Add([string]$line) | Out-Null
                    break
                }
            }
        }
    return @($result.ToArray())
}

function New-ContentFingerprintInputs {
    param([string[]]$StatusLines)

    [pscustomobject]@{
        status_lines    = @($StatusLines)
        raw_unstaged    = @(Invoke-GitOutput @("diff", "--raw", "--full-index", "--", "."))
        raw_staged      = @(Invoke-GitOutput @("diff", "--cached", "--raw", "--full-index", "--", "."))
        worktree_files  = @(Get-ScopedWorktreeFileFingerprints ".")
    }
}

function Get-ScopedContentFingerprintFromInputs {
    param(
        [string]$Scope,
        [object]$Inputs
    )

    if ([string]::IsNullOrWhiteSpace($Scope)) {
        $Scope = "."
    }

    $parts = [System.Collections.Generic.List[string]]::new()
    $parts.Add("algorithm=sha256:git-status-raw-filehash-v3") | Out-Null
    $parts.Add("scope=$Scope") | Out-Null
    $parts.Add("status") | Out-Null
    foreach ($line in @(Where-LinesInScope @($Inputs.status_lines) $Scope "status")) {
        $parts.Add([string]$line) | Out-Null
    }
    $parts.Add("raw-unstaged") | Out-Null
    foreach ($line in @(Where-LinesInScope @($Inputs.raw_unstaged) $Scope "raw")) {
        $parts.Add([string]$line) | Out-Null
    }
    $parts.Add("raw-staged") | Out-Null
    foreach ($line in @(Where-LinesInScope @($Inputs.raw_staged) $Scope "raw")) {
        $parts.Add([string]$line) | Out-Null
    }
    $parts.Add("worktree-files") | Out-Null
    foreach ($line in @(Where-LinesInScope @($Inputs.worktree_files) $Scope "worktree")) {
        $parts.Add([string]$line) | Out-Null
    }

    return Get-StatusFingerprint -StatusLines @($parts.ToArray())
}

function Get-ExplicitContentFingerprintFromInputs {
    param(
        [string[]]$Paths,
        [object]$Inputs
    )

    $pathSet = New-NormalizedPathSet $Paths
    if ($pathSet.Count -eq 0) {
        return Get-ScopedContentFingerprintFromInputs "." $Inputs
    }

    $parts = [System.Collections.Generic.List[string]]::new()
    $parts.Add("algorithm=sha256:git-status-raw-filehash-v3") | Out-Null
    $parts.Add("scope=$(Get-ExplicitPathScopeLabel $pathSet)") | Out-Null
    $parts.Add("status") | Out-Null
    foreach ($line in @(Where-LinesInExplicitPaths @($Inputs.status_lines) $pathSet "status")) {
        $parts.Add([string]$line) | Out-Null
    }
    $parts.Add("raw-unstaged") | Out-Null
    foreach ($line in @(Where-LinesInExplicitPaths @($Inputs.raw_unstaged) $pathSet "raw")) {
        $parts.Add([string]$line) | Out-Null
    }
    $parts.Add("raw-staged") | Out-Null
    foreach ($line in @(Where-LinesInExplicitPaths @($Inputs.raw_staged) $pathSet "raw")) {
        $parts.Add([string]$line) | Out-Null
    }
    $parts.Add("worktree-files") | Out-Null
    foreach ($line in @(Where-LinesInExplicitPaths @($Inputs.worktree_files) $pathSet "worktree")) {
        $parts.Add([string]$line) | Out-Null
    }

    return Get-StatusFingerprint -StatusLines @($parts.ToArray())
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

function ConvertTo-StatusRecord {
    param([string]$Line)

    $raw = [string]$Line
    $status = ""
    $path = $raw.Trim()
    if ($raw -match '^(?<status>[ MADRCU?!]{1,2})\s+(?<path>.+)$') {
        $status = $Matches.status
        $path = $Matches.path.Trim()
    }
    if ([string]::IsNullOrWhiteSpace($status)) {
        $status = "??"
    }

    $oldPath = ""
    $newPath = ""
    if ($path -match "^(?<old>.+) -> (?<new>.+)$") {
        $oldPath = $Matches.old.Trim().Replace("\", "/")
        $newPath = $Matches.new.Trim().Replace("\", "/")
        $path = $newPath
    }
    $normalizedPath = $path.Replace("\", "/")
    $area = "."
    if ($normalizedPath.Contains("/")) {
        $area = ($normalizedPath -split "/")[0]
    }

    [pscustomobject][ordered]@{
        status = ConvertTo-SafeText ($status.Trim())
        index_status = [string]$status[0]
        worktree_status = if ($status.Length -gt 1) { [string]$status[1] } else { "" }
        path = ConvertTo-SafeText $normalizedPath
        area = ConvertTo-SafeText $area
        old_path = ConvertTo-SafeText $oldPath
        new_path = ConvertTo-SafeText $newPath
    }
}

function Get-ValidationCommandForArea {
    param([string]$Area)

    if ($Area -eq "internal" -or $Area -like "internal/*") {
        return "powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles <internal-files>"
    }
    if ($Area -eq "frontend" -or $Area -like "frontend/*") {
        return "powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles <frontend-files>"
    }
    if ($Area -eq "scripts" -or $Area -like "scripts/*") {
        return "powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles <script-files>"
    }
    if ($Area -eq "docs" -or $Area -like "docs/*") {
        return "powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles <doc-files>"
    }
    return "powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles <files>"
}

function Get-ReviewSubarea {
    param([object]$Record)

    $area = [string]$Record.area
    $path = ([string]$Record.path).Replace("\", "/")
    $parts = @($path -split "/" | Where-Object { -not [string]::IsNullOrWhiteSpace($_) })
    if ($parts.Count -ge 2) {
        return ("{0}/{1}" -f $parts[0], $parts[1])
    }
    return $area
}

function New-ReviewGroupRecord {
    param(
        [string]$Area,
        [object[]]$Items,
        [object]$ContentFingerprintInputs
    )

    $statusCounts = @{}
    foreach ($item in $Items) {
        Add-Count $statusCounts ([string]$item.status)
    }
    $scope = Get-ReviewScope $Area
    $itemPaths = @($Items | ForEach-Object { [string]$_.path })
    if ($Area -eq "." -and $Items.Count -le 12) {
        $groupFingerprint = Get-ExplicitContentFingerprintFromInputs $itemPaths $ContentFingerprintInputs
    } else {
        $groupFingerprint = Get-ScopedContentFingerprintFromInputs $scope $ContentFingerprintInputs
    }
    [ordered]@{
        area = $Area
        count = [int]$Items.Count
        group_fingerprint = $groupFingerprint
        group_fingerprint_algorithm = "sha256:git-status-raw-filehash-v3"
        status_counts = @(ConvertTo-CountRecords $statusCounts)
        files = @($Items | Select-Object -First 12 | ForEach-Object {
                [ordered]@{
                    status = [string]$_.status
                    path = [string]$_.path
                }
            })
        suggested_validation = Get-ValidationCommandForArea $Area
    }
}

function ConvertTo-ReviewGroups {
    param(
        [object[]]$Records,
        [int]$SplitThreshold,
        [object]$ContentFingerprintInputs
    )

    $reviewGroups = [System.Collections.Generic.List[object]]::new()
    $areas = @{}
    foreach ($record in @($Records)) {
        $area = [string]$record.area
        if (-not $areas.ContainsKey($area)) {
            $areas[$area] = [System.Collections.Generic.List[object]]::new()
        }
        $areas[$area].Add($record) | Out-Null
    }

    $areaKeys = @($areas.Keys | Sort-Object @{ Expression = { [int]$areas[[string]$_].Count }; Descending = $true }, @{ Expression = { [string]$_ }; Descending = $false })
    foreach ($area in @($areaKeys)) {
        $items = @($areas[[string]$area].ToArray())
        if ($items.Count -gt $SplitThreshold -and $area -ne ".") {
            $subareas = @{}
            foreach ($item in $items) {
                $subarea = Get-ReviewSubarea $item
                if (-not $subareas.ContainsKey($subarea)) {
                    $subareas[$subarea] = [System.Collections.Generic.List[object]]::new()
                }
                $subareas[$subarea].Add($item)
            }

            $subareaKeys = @($subareas.Keys | Sort-Object)
            foreach ($subarea in @($subareaKeys)) {
                $reviewGroups.Add((New-ReviewGroupRecord ([string]$subarea) @($subareas[[string]$subarea].ToArray()) $ContentFingerprintInputs))
            }
            continue
        }

        $reviewGroups.Add((New-ReviewGroupRecord ([string]$area) $items $ContentFingerprintInputs))
    }

    return @($reviewGroups |
        Sort-Object @{ Expression = { [int]$_.count }; Descending = $true }, @{ Expression = { [string]$_.area }; Descending = $false })
}

Push-Location $repoRoot
try {
    $outputAbsolute = Resolve-RepoPath $OutputPath
    Assert-InRepo $outputAbsolute "OutputPath"
    $outputRelative = ConvertTo-SafeText (Get-RelativeRepoPath $outputAbsolute)
    $summaryAbsolute = Get-SummaryReportPath $outputAbsolute
    Assert-InRepo $summaryAbsolute "SummaryPath"
    Assert-GitIgnored $outputAbsolute "OutputPath"
    Assert-GitIgnored $summaryAbsolute "SummaryPath"
    Add-WorktreeSummaryPhaseTiming "input_boundary"

    $statusLines = @(git status --short)
    if ($LASTEXITCODE -ne 0) {
        throw "git status --short failed with exit code $LASTEXITCODE"
    }
    Add-WorktreeSummaryPhaseTiming "status_read"

    $statusFingerprint = Get-StatusFingerprint -StatusLines $statusLines
    $worktreeStateFingerprint = Get-WorktreeStateFingerprint -StatusLines $statusLines
    $records = @($statusLines | ForEach-Object { ConvertTo-StatusRecord $_ })
    Add-WorktreeSummaryPhaseTiming "state_fingerprint"

    if (Test-Path -LiteralPath $outputAbsolute -PathType Leaf) {
        try {
            $cachedJsonText = Read-Utf8Text $outputAbsolute
            $cachedSummary = $cachedJsonText | ConvertFrom-Json
            if (Test-WorktreeSummaryCacheHit $cachedSummary $outputRelative $FileLimit $ReviewGroupSplitThreshold $statusFingerprint $worktreeStateFingerprint) {
                Add-WorktreeSummaryPhaseTiming "cache_read"
                $durationMs = [int64]$script:WorktreeSummaryStopwatch.ElapsedMilliseconds
                $summaryReport = Write-WorktreeSummarySidecar $cachedSummary $outputAbsolute $summaryAbsolute (Get-WorktreeSummaryPhaseTimings) $durationMs
                if ($Json) {
                    $cachedJsonText
                } else {
                    Write-Host "worktree-summary:ok status=$($cachedSummary.status) total=$($cachedSummary.total_count) output=$($cachedSummary.output_path) summary=$($summaryReport.output_path) cache=reused duration_ms=$durationMs"
                }
                return
            }
        } catch {
            # Rebuild below; stale or partially-written summaries must not block local wake reporting.
        }
    }
    Add-WorktreeSummaryPhaseTiming "cache_read"

    $contentFingerprintInputs = New-ContentFingerprintInputs -StatusLines $statusLines
    $worktreeFingerprint = Get-ScopedContentFingerprintFromInputs "." $contentFingerprintInputs
    Add-WorktreeSummaryPhaseTiming "content_fingerprint"
    $areaCounts = @{}
    $statusCounts = @{}
    foreach ($record in $records) {
        Add-Count $areaCounts ([string]$record.area)
        Add-Count $statusCounts ([string]$record.status)
    }
    $reviewGroups = @(ConvertTo-ReviewGroups -Records $records -SplitThreshold $ReviewGroupSplitThreshold -ContentFingerprintInputs $contentFingerprintInputs)
    Add-WorktreeSummaryPhaseTiming "review_grouping"
    $durationMs = [int64]$script:WorktreeSummaryStopwatch.ElapsedMilliseconds

    $report = [ordered]@{
        schema_version = 1
        generated_at = Get-Date -Format "o"
        output_path = $outputRelative
        duration_ms = $durationMs
        phase_timings = @(Get-WorktreeSummaryPhaseTimings)
        status = if ($records.Count -gt 0) { "review" } else { "pass" }
        total_count = [int]$records.Count
        file_limit = [int]$FileLimit
        review_group_split_threshold = [int]$ReviewGroupSplitThreshold
        status_fingerprint = $statusFingerprint
        status_fingerprint_algorithm = "sha256:git-status-short-v1"
        worktree_state_fingerprint = $worktreeStateFingerprint
        worktree_state_fingerprint_algorithm = "sha256:status-path-length-mtime-index-v1"
        worktree_fingerprint = $worktreeFingerprint
        worktree_fingerprint_algorithm = "sha256:git-status-raw-filehash-v3"
        area_counts = @(ConvertTo-CountRecords $areaCounts)
        status_counts = @(ConvertTo-CountRecords $statusCounts)
        review_groups = @($reviewGroups)
        files = @($records | Select-Object -First $FileLimit)
        sensitive_policy = [ordered]@{
            stores_secret_value = $false
            stores_diff_content = $false
            stores_file_content = $false
            stores_file_paths   = $true
            output_git_ignored  = $true
        }
    }

    New-Item -ItemType Directory -Force -Path (Split-Path -Parent $outputAbsolute) | Out-Null
    $jsonText = $report | ConvertTo-Json -Depth 8
    Write-Utf8TextFile $outputAbsolute $jsonText
    $summaryReport = Write-WorktreeSummarySidecar $report $outputAbsolute $summaryAbsolute (Get-WorktreeSummaryPhaseTimings) $durationMs

    if ($Json) {
        $jsonText
    } else {
        Write-Host "worktree-summary:ok status=$($report.status) total=$($report.total_count) output=$($report.output_path) summary=$($summaryReport.output_path) duration_ms=$durationMs"
    }
} finally {
    Pop-Location
}
