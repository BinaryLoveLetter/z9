param(
    [switch]$SkipRepoMapGeneration,
    [switch]$TrustFreshRepoMap,
    [switch]$Json,
    [switch]$Quiet,
    [string]$OutputPath = ".alaric/regression/latest.json"
)

$ErrorActionPreference = "Stop"

$scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$repoRoot = Resolve-Path (Join-Path $scriptDir "..")
$script:AgentRegressionStopwatch = [System.Diagnostics.Stopwatch]::StartNew()
$script:LastCheckElapsedMs = 0
$script:RegexMatchTimeout = [TimeSpan]::FromSeconds(5)
$script:GitIgnoreCache = @{}
$script:GitIgnoreVerifiedFalse = @{}
$script:FileTextCache = @{}
$script:utf8NoBom = [System.Text.UTF8Encoding]::new($false)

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
    $elapsedMs = [int64]$script:AgentRegressionStopwatch.ElapsedMilliseconds
    $durationMs = $elapsedMs - [int64]$script:LastCheckElapsedMs
    if ($durationMs -lt 0) {
        $durationMs = 0
    }
    $script:LastCheckElapsedMs = $elapsedMs
    $Checks.Add((New-Check $Id $Status $Message $Detail $elapsedMs $durationMs)) | Out-Null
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
        message     = [string]$Check.message
        detail      = [string]$Check.detail
        duration_ms = [int64]$Check.duration_ms
        elapsed_ms  = [int64]$Check.elapsed_ms
    }
}

function Format-CheckDetailForConsole {
    param([string]$Detail)

    if ([string]::IsNullOrWhiteSpace($Detail)) {
        return ""
    }
    $safe = ConvertTo-SafeText $Detail
    if ($safe -match 'slowest=') {
        return $safe
    }
    if ($safe -match '\[\\s\\S\]' -or $safe -match '\(\?s\)' -or $safe -match '\.\*') {
        return ""
    }
    return $safe
}

function Get-ConsoleCheckDetailSuffix {
    param([object]$Check)

    $detail = Format-CheckDetailForConsole ([string]$Check.detail)
    if ([string]::IsNullOrWhiteSpace($detail)) {
        return ""
    }
    return " - " + $detail
}

function Get-BehaviorFixtureSlowDetail {
    param(
        [string]$Output,
        [int]$Count = 3
    )

    if ([string]::IsNullOrWhiteSpace($Output)) {
        return ""
    }

    $items = [System.Collections.Generic.List[object]]::new()
    foreach ($line in ($Output -split "\r?\n")) {
        if ($line -match '^\[[^\]]+\]\s+(?<id>[^:]+):.*\sduration_ms=(?<duration>\d+)') {
            $items.Add([pscustomobject]@{
                id = [string]$Matches.id
                duration_ms = [int64]$Matches.duration
            }) | Out-Null
        }
    }

    $topItems = @($items |
        Sort-Object -Property @{ Expression = { [int64]$_.duration_ms }; Descending = $true } |
        Select-Object -First $Count)
    if ($topItems.Count -eq 0) {
        return ""
    }

    $parts = @($topItems | ForEach-Object {
        "{0}:{1}ms" -f ([string]$_.id), ([int64]$_.duration_ms)
    })
    return "slowest=" + ($parts -join ", ")
}

function Invoke-BooleanProbe {
    param(
        [string]$Id,
        [scriptblock]$Probe
    )

    $startMs = [int64]$script:AgentRegressionStopwatch.ElapsedMilliseconds
    $passed = [bool](& $Probe)
    $durationMs = [int64]$script:AgentRegressionStopwatch.ElapsedMilliseconds - $startMs
    if ($durationMs -lt 0) {
        $durationMs = 0
    }

    [pscustomobject]@{
        id = $Id
        passed = $passed
        duration_ms = $durationMs
    }
}

function Test-BooleanProbeResults {
    param([object[]]$Results)

    foreach ($result in @($Results)) {
        if (-not [bool]$result.passed) {
            return $false
        }
    }
    return $true
}

function Get-BooleanProbeSlowDetail {
    param(
        [object[]]$Results,
        [int]$Count = 3
    )

    $items = @($Results | Where-Object { $null -ne $_ })
    if ($items.Count -eq 0) {
        return ""
    }

    $topItems = @($items |
        Sort-Object -Property @{ Expression = { [int64]$_.duration_ms }; Descending = $true } |
        Select-Object -First $Count)
    $parts = @($topItems | ForEach-Object {
        "{0}:{1}ms" -f ([string]$_.id), ([int64]$_.duration_ms)
    })
    $detail = "slowest=" + ($parts -join ", ")

    $failed = @($items | Where-Object { -not [bool]$_.passed } | ForEach-Object { [string]$_.id })
    if ($failed.Count -gt 0) {
        $detail = $detail + " failed=" + ($failed -join ", ")
    }
    return $detail
}

function Read-Utf8TextCached {
    param([string]$Path)

    $resolved = Resolve-Path -LiteralPath $Path
    $fullPath = [string]$resolved.Path
    if (-not $script:FileTextCache.ContainsKey($fullPath)) {
        $script:FileTextCache[$fullPath] = [System.IO.File]::ReadAllText($fullPath, [System.Text.Encoding]::UTF8)
    }
    return [string]$script:FileTextCache[$fullPath]
}

function Test-TrustedRepoMap {
    param([string]$Path)

    if (-not (Test-Path $Path -PathType Leaf)) {
        return $false
    }
    $content = Read-Utf8TextCached $Path
    return $content.Contains("Generated by: scripts/update-repo-map.ps1")
}

function Write-Utf8TextFile {
    param(
        [string]$Path,
        [string]$Text
    )

    [System.IO.File]::WriteAllText($Path, $Text, $script:utf8NoBom)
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

function Test-FileContains {
    param(
        [string]$Path,
        [string]$Pattern
    )

    if (-not (Test-Path $Path -PathType Leaf)) {
        return $false
    }
    return (Read-Utf8TextCached $Path).IndexOf($Pattern, [System.StringComparison]::OrdinalIgnoreCase) -ge 0
}

function Test-FileContainsInOrder {
    param(
        [string]$Path,
        [string[]]$Needles
    )

    if (-not (Test-Path $Path -PathType Leaf)) {
        return $false
    }
    $content = Read-Utf8TextCached $Path
    $startIndex = 0
    foreach ($needle in @($Needles)) {
        if ([string]::IsNullOrEmpty($needle)) {
            continue
        }
        $index = $content.IndexOf($needle, $startIndex, [System.StringComparison]::Ordinal)
        if ($index -lt 0) {
            return $false
        }
        $startIndex = $index + $needle.Length
    }
    return $true
}

function Test-FileMatches {
    param(
        [string]$Path,
        [string]$Pattern
    )

    if (-not (Test-Path $Path -PathType Leaf)) {
        return $false
    }
    $content = Read-Utf8TextCached $Path
    try {
        return [System.Text.RegularExpressions.Regex]::IsMatch(
            $content,
            $Pattern,
            [System.Text.RegularExpressions.RegexOptions]::None,
            $script:RegexMatchTimeout
        )
    } catch [System.Text.RegularExpressions.RegexMatchTimeoutException] {
        return $false
    }
}

function Find-GoSourceLiteralMatches {
    param(
        [string]$Directory,
        [string]$Literal,
        [string[]]$ExcludeNames = @(),
        [switch]$ExcludeTestFiles
    )

    $matches = [System.Collections.Generic.List[object]]::new()
    if ([string]::IsNullOrWhiteSpace($Directory) -or [string]::IsNullOrEmpty($Literal)) {
        return $matches
    }
    if (-not (Test-Path $Directory -PathType Container)) {
        return $matches
    }

    $excluded = @{}
    foreach ($name in $ExcludeNames) {
        if (-not [string]::IsNullOrWhiteSpace($name)) {
            $excluded[[string]$name] = $true
        }
    }

    $resolvedDirectory = Resolve-Path -LiteralPath $Directory
    foreach ($filePath in [System.IO.Directory]::EnumerateFiles([string]$resolvedDirectory.Path, "*.go", [System.IO.SearchOption]::TopDirectoryOnly)) {
        $fileName = [System.IO.Path]::GetFileName($filePath)
        if ($ExcludeTestFiles -and $fileName.EndsWith("_test.go", [System.StringComparison]::OrdinalIgnoreCase)) {
            continue
        }
        if ($excluded.ContainsKey($fileName)) {
            continue
        }

        $content = Read-Utf8TextCached $filePath
        $matchIndex = $content.IndexOf($Literal, [System.StringComparison]::Ordinal)
        if ($matchIndex -lt 0) {
            continue
        }

        $lineStart = $content.LastIndexOf("`n", [Math]::Max(0, $matchIndex))
        if ($lineStart -lt 0) {
            $lineStart = 0
        } else {
            $lineStart += 1
        }
        $lineEnd = $content.IndexOf("`n", $matchIndex)
        if ($lineEnd -lt 0) {
            $lineEnd = $content.Length
        }

        $matches.Add([pscustomobject]@{
            Path = Get-RelativeRepoPath $filePath
            Line = $content.Substring($lineStart, $lineEnd - $lineStart).Trim()
        }) | Out-Null
    }
    return $matches
}

function Test-AsciiText {
    param([string]$Text)

    foreach ($char in $Text.ToCharArray()) {
        if ([int][char]$char -gt 127) {
            return $false
        }
    }
    return $true
}

function Invoke-NativeCommand {
    param(
        [string]$FilePath,
        [string[]]$Arguments
    )

    & $FilePath @Arguments
    if ($LASTEXITCODE -ne 0) {
        throw "$(ConvertTo-SafeText "$FilePath $($Arguments -join ' ')" 0) failed with exit code $LASTEXITCODE"
    }
}

function Invoke-NativeCommandText {
    param(
        [string]$FilePath,
        [string[]]$Arguments
    )

    $previousErrorActionPreference = $ErrorActionPreference
    $ErrorActionPreference = "Continue"
    try {
        $output = & $FilePath @Arguments 2>&1
        $exitCode = $LASTEXITCODE
    } finally {
        $ErrorActionPreference = $previousErrorActionPreference
    }
    $text = ($output | ForEach-Object { $_.ToString() }) -join [Environment]::NewLine
    if ($exitCode -ne 0) {
        throw "$(ConvertTo-SafeText "$FilePath $($Arguments -join ' ')" 0) failed with exit code $exitCode`n$(ConvertTo-SafeText $text 0)"
    }
    return $text
}

function Invoke-ScriptBlockText {
    param(
        [string]$Description,
        [scriptblock]$Command
    )

    $previousErrorActionPreference = $ErrorActionPreference
    $ErrorActionPreference = "Continue"
    try {
        $output = & $Command *>&1
        $succeeded = $?
        $exitCode = $LASTEXITCODE
    } finally {
        $ErrorActionPreference = $previousErrorActionPreference
    }
    $text = ($output | ForEach-Object { $_.ToString() }) -join [Environment]::NewLine
    if (-not $succeeded -or ($null -ne $exitCode -and $exitCode -ne 0)) {
        throw "$(ConvertTo-SafeText $Description 0) failed`n$(ConvertTo-SafeText $text 0)"
    }
    return $text
}

$ignoredLocalArtifacts = @(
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
    ".alaric/wake/probe.json",
    ".alaric/regression/latest-summary.json",
    "alaric",
    "alaric.exe",
    "app.test",
    "app.test.exe",
    "coverage/probe.txt",
    "frontend/coverage/probe.txt",
    "coverage.out",
    "sample_coverage.out",
    "sample_coverage_new.out",
    "debug_js.txt",
    "test-sse.html",
    "alaric_web.log",
    "alaric_web.err",
    "cmd/debug_api/probe.txt"
)

$sensitiveIgnoredPaths = @(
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

$trackedPrivatePatterns = @(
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

Push-Location $repoRoot
try {
    $checks = [System.Collections.Generic.List[object]]::new()

    if (Test-Path "AGENTS.md" -PathType Leaf) {
        Add-Check $checks "agent.rules_file" "pass" "AGENTS.md exists"
    } else {
        Add-Check $checks "agent.rules_file" "block" "AGENTS.md is missing"
    }

    $requiredRules = @(
        "API Key",
        ".env",
        ".env.production",
        "credentials",
        "secrets.yml",
        "service-account*.json",
        "git status",
        "scripts/personal-quick-check.ps1",
        "docs/PERSONAL_WORKING_RULES.md"
    )
    foreach ($rule in $requiredRules) {
        if (Test-FileContains "AGENTS.md" $rule) {
            Add-Check $checks "agent.rule.$rule" "pass" "required rule is documented" $rule
        } else {
            Add-Check $checks "agent.rule.$rule" "block" "required rule is missing from AGENTS.md" $rule
        }
    }

    if (Test-Path "docs/AGENT_MAINTAINABILITY_TARGETS.md" -PathType Leaf) {
        Add-Check $checks "agent.targets_doc" "pass" "agent maintainability targets are documented"
    } else {
        Add-Check $checks "agent.targets_doc" "block" "docs/AGENT_MAINTAINABILITY_TARGETS.md is missing"
    }

    $requiredDocMarkers = @(
        @{ id = "docs.index.local_cleanup"; path = "docs/INDEX.md"; pattern = "scripts/clean-local-artifacts\.ps1"; message = "docs index includes local artifact cleanup entry" },
        @{ id = "docs.index.precommit"; path = "docs/INDEX.md"; pattern = "pre-commit-local\.ps1"; message = "docs index includes pre-commit local gate entry" },
        @{ id = "docs.index.dev_web"; path = "docs/INDEX.md"; pattern = "dev-web\.ps1"; message = "docs index includes local web startup precheck entry" },
        @{ id = "docs.index.quick_check"; path = "docs/INDEX.md"; pattern = "personal-quick-check\.ps1"; message = "docs index includes personal quick check entry" },
        @{ id = "docs.index.agent_regression_scope"; path = "docs/INDEX.md"; pattern = "agent-regression-check\.ps1[\s\S]*README[\s\S]*pre-commit-local\.ps1"; message = "docs index describes agent regression scope" },
        @{ id = "docs.context_workflow_personal_rules"; path = "docs/AGENT_CONTEXT_WORKFLOW.md"; pattern = "PERSONAL_WORKING_RULES\.md"; message = "agent context workflow describes personal working rules source" },
        @{ id = "docs.context_workflow_testing_tiers"; path = "docs/AGENT_CONTEXT_WORKFLOW.md"; pattern = "PERSONAL_TESTING_TIERS\.md"; message = "agent context workflow describes testing tiers source" },
        @{ id = "docs.index.local_cleanup_root_build"; path = "docs/INDEX.md"; pattern = "alaric.*\*\.exe.*\*\.test"; message = "docs index describes root build artifact cleanup" },
        @{ id = "docs.index.local_cleanup_coverage"; path = "docs/INDEX.md"; pattern = "coverage"; message = "docs index describes coverage artifact cleanup" },
        @{ id = "docs.index.local_cleanup_debug"; path = "docs/INDEX.md"; pattern = "debug/log"; message = "docs index describes debug/log artifact cleanup" },
        @{ id = "docs.index.push_gate_cleanup_preview"; path = "docs/INDEX.md"; pattern = "personal-push-gate\.ps1.*clean-local-artifacts\.ps1"; message = "docs index describes push gate cleanup preview" },
        @{ id = "docs.index.weekly_cleanup_preview"; path = "docs/INDEX.md"; pattern = "personal-weekly-maintenance\.ps1.*clean-local-artifacts\.ps1"; message = "docs index describes weekly cleanup preview" },
        @{ id = "docs.index.precommit_changed_files"; path = "docs/INDEX.md"; pattern = "pre-commit-local\.ps1[\s\S]*ChangedFiles"; message = "docs index describes pre-commit ChangedFiles simulation" },
        @{ id = "docs.index_ai_change_json_sidecar"; path = "docs/INDEX.md"; pattern = "record-ai-change\.ps1[\s\S]*JSON sidecar"; message = "docs index describes AI change JSON sidecar" },
        @{ id = "docs.index_ai_change_latest_summary"; path = "docs/INDEX.md"; pattern = "summarize-ai-changes\.ps1[\s\S]*latest\.json"; message = "docs index describes AI change latest summary" },
        @{ id = "docs.index_local_workflow"; path = "docs/INDEX.md"; pattern = "(?s)(?=.*LOCAL_WORKFLOWS\.md)(?=.*run-local-workflow\.ps1)(?=.*List -Json)(?=.*PlanOnly)(?=.*ChangedFiles)(?=.*race-check)(?=.*provider-connection)(?=.*provider-models)(?=.*worktree-review)(?=.*workflows/latest\.json)(?=.*worktree/latest-summary\.json)"; message = "docs index describes local workflow runner" },
        @{ id = "docs.index_worktree_summary_sidecar"; path = "docs/INDEX.md"; pattern = "(?s)(?=.*summarize-worktree-changes\.ps1)(?=.*\.alaric/worktree/latest\.json)(?=.*\.alaric/worktree/latest-summary\.json)(?=.*compact)(?=.*workflow)(?=.*diff)"; message = "docs index describes worktree summary compact sidecar" },
        @{ id = "docs.index_config_health"; path = "docs/INDEX.md"; pattern = "check-local-config\.ps1[\s\S]*\.alaric/config/latest\.json[\s\S]*\.env[\s\S]*\.z9\.toml[\s\S]*\.alaric\.toml"; message = "docs index describes local config health boundary" },
        @{ id = "docs.index_upgrade_health"; path = "docs/INDEX.md"; pattern = "check-local-upgrade\.ps1[\s\S]*\.alaric/upgrade/latest\.json[\s\S]*go\.mod[\s\S]*package-lock"; message = "docs index describes local upgrade health boundary" },
        @{ id = "docs.api_model_settings_provider_defaults"; path = "docs/API.md"; pattern = "(?s)(?=.*GET /api/model/settings)(?=.*provider_defaults)(?=.*gpt-4\.1)(?=.*AZURE_OPENAI_API_KEY)(?=.*API Key)(?=.*APIModel)(?=.*OpenAI-compatible)"; message = "API docs describe model settings provider_defaults response contract" },
        @{ id = "docs.local_provider_setup_provider_defaults"; path = "docs/LOCAL_PROVIDER_SETUP.md"; pattern = "(?s)(?=.*provider_defaults)(?=.*api/model/settings)(?=.*Base URL)(?=.*API Key)(?=.*APIModel)(?=.*check-provider-connection\.ps1 -Model)"; message = "local provider setup docs describe backend-owned provider defaults and model id boundaries for UI switching" },
        @{ id = "docs.targets_ai_change_observability"; path = "docs/AGENT_MAINTAINABILITY_TARGETS.md"; pattern = "\.alaric/changes/[\s\S]*Markdown[\s\S]*JSON sidecar[\s\S]*latest\.json[\s\S]*diff"; message = "maintainability targets describe structured AI change records" },
        @{ id = "docs.permission_audit_boundary"; path = "docs/PERSONAL_WORKING_RULES.md"; pattern = "tool[\s\S]*mode[\s\S]*rule[\s\S]*reason[\s\S]*session/call[\s\S]*token[\s\S]*replay"; message = "personal working rules describe permission audit and replay boundary" },
        @{ id = "docs.targets_permission_audit"; path = "docs/AGENT_MAINTAINABILITY_TARGETS.md"; pattern = "permission\.Engine[\s\S]*tool[\s\S]*mode[\s\S]*rule[\s\S]*reason[\s\S]*replay"; message = "maintainability targets describe permission audit trail" },
        @{ id = "docs.targets_local_workflow"; path = "docs/AGENT_MAINTAINABILITY_TARGETS.md"; pattern = "run-local-workflow\.ps1[\s\S]*agent-context[\s\S]*change-gate[\s\S]*maintenance-health[\s\S]*race-check[\s\S]*performance-baseline[\s\S]*provider-connection[\s\S]*provider-models[\s\S]*worktree-review[\s\S]*wake-summary[\s\S]*workflows/latest\.json[\s\S]*worktree/latest-summary\.json"; message = "maintainability targets describe local workflow runner" },
        @{ id = "docs.targets_config_health"; path = "docs/AGENT_MAINTAINABILITY_TARGETS.md"; pattern = "\.alaric/config/[\s\S]*check-local-config\.ps1[\s\S]*\.env[\s\S]*\.z9\.toml[\s\S]*\.alaric\.toml"; message = "maintainability targets describe local config health boundary" },
        @{ id = "docs.targets_upgrade_health"; path = "docs/AGENT_MAINTAINABILITY_TARGETS.md"; pattern = "\.alaric/upgrade/[\s\S]*check-local-upgrade\.ps1[\s\S]*go\.mod[\s\S]*package-lock"; message = "maintainability targets describe local upgrade health boundary" },
        @{ id = "docs.testing_tiers_changed_files"; path = "docs/PERSONAL_TESTING_TIERS.md"; pattern = "test-impact-plan\.ps1 -ChangedFiles frontend/package\.json[\s\S]*pre-commit-local\.ps1 -PlanOnly -ChangedFiles frontend/package\.json"; message = "testing tiers document ChangedFiles simulation examples" },
        @{ id = "docs.readme.local_entrypoints"; path = "README.md"; pattern = "dev-web\.ps1[\s\S]*pre-commit-local\.ps1[\s\S]*personal-quick-check\.ps1[\s\S]*clean-local-artifacts\.ps1"; message = "README includes local maintenance entrypoints" }
    )
    foreach ($marker in $requiredDocMarkers) {
        if (-not (Test-AsciiText $marker.pattern)) {
            Add-Check $checks "agent.$($marker.id).pattern_ascii" "block" "marker pattern must stay ASCII for Windows PowerShell compatibility" $marker.pattern
            continue
        }
        if (Test-FileMatches $marker.path $marker.pattern) {
            Add-Check $checks "agent.$($marker.id)" "pass" $marker.message $marker.pattern
        } else {
            Add-Check $checks "agent.$($marker.id)" "block" "required docs marker is missing from $($marker.path)" $marker.pattern
        }
    }

    $requiredScriptMarkers = @(
        @{ id = "script.push_gate_cleanup_preview"; path = "scripts/personal-push-gate.ps1"; pattern = "clean-local-artifacts\.ps1"; message = "push gate runs local artifact cleanup preview" },
        @{ id = "script.weekly_cleanup_preview"; path = "scripts/personal-weekly-maintenance.ps1"; pattern = "clean-local-artifacts\.ps1"; message = "weekly maintenance runs local artifact cleanup preview" },
        @{ id = "script.personal_quick_command_error_redaction"; path = "scripts/personal-quick-check.ps1"; pattern = 'ConvertTo-SafeText[\s\S]*failed with exit code \$LASTEXITCODE[\s\S]*Failed to remove temporary quick-check binary: \$\(ConvertTo-SafeText'; message = "personal quick check command failures redact command text and cleanup errors" },
        @{ id = "script.weekly_command_error_redaction"; path = "scripts/personal-weekly-maintenance.ps1"; pattern = 'ConvertTo-SafeText[\s\S]*failed with exit code \$LASTEXITCODE'; message = "weekly maintenance command failures redact command text" },
        @{ id = "script.push_gate_command_error_redaction"; path = "scripts/personal-push-gate.ps1"; pattern = 'ConvertTo-SafeText[\s\S]*failed with exit code \$LASTEXITCODE'; message = "push gate command failures redact command text" },
        @{ id = "script.regression_preflight_command_error_redaction"; path = "scripts/regression-preflight.ps1"; pattern = 'ConvertTo-SafeText[\s\S]*failed with exit code \$LASTEXITCODE'; message = "regression preflight command failures redact command text" },
        @{ id = "script.impact_gitignore_doctor"; path = "scripts/test-impact-plan.ps1"; pattern = "\^\\\.gitignore\$[\s\S]*scripts\\personal-doctor\.ps1"; message = "impact plan suggests doctor for gitignore changes" },
        @{ id = "script.impact_gitignore_cleanup"; path = "scripts/test-impact-plan.ps1"; pattern = "\^\\\.gitignore\$[\s\S]*scripts\\clean-local-artifacts\.ps1"; message = "impact plan suggests cleanup preview for gitignore changes" },
        @{ id = "script.impact_changed_files_normalize"; path = "scripts/test-impact-plan.ps1"; pattern = "Expand-ChangedFilesFromTrailingArgs[\s\S]*Normalize-ChangedFiles[\s\S]*ChangedFiles[\s\S]*Get-ChangedFiles"; message = "impact plan normalizes changed file paths and trailing changed-file args" },
        @{ id = "script.impact_changed_files_input_error_redaction"; path = "scripts/test-impact-plan.ps1"; pattern = '(?s)(?=.*Format-SafeValueList)(?=.*ConvertTo-SafeText)(?=.*Unknown argument\(s\): \$\(Format-SafeValueList \$fileFlags\))(?=.*Unexpected positional argument\(s\): \$\(Format-SafeValueList \$extra\))'; message = "impact plan changed-file input errors redact token-shaped values" },
        @{ id = "script.impact_frontend_dependency_install"; path = "scripts/test-impact-plan.ps1"; pattern = "hasFrontendDependencies[\s\S]*frontend/\(package\|package-lock\|npm-shrinkwrap\)[\s\S]*npm ci"; message = "impact plan suggests npm ci for frontend dependency manifest changes" },
        @{ id = "script.impact_release_onboarding_focused_go"; path = "scripts/test-impact-plan.ps1"; pattern = "ChangedFiles[\s\S]*Get-GoFocusedTestSuggestions[\s\S]*internal/release/onboarding\\\.go[\s\S]*RunnerProjectOnboardingSmoke"; message = "impact plan suggests focused Go checks for release onboarding changes" },
        @{ id = "script.impact_personal_rules_context_pack"; path = "scripts/test-impact-plan.ps1"; pattern = "PERSONAL_WORKING_RULES[\s\S]*scripts\\update-agent-context-pack\.ps1"; message = "impact plan suggests context pack for personal rules changes" },
        @{ id = "script.impact_repo_map_agent_regression"; path = "scripts/test-impact-plan.ps1"; pattern = "update-\(repo-map\|agent-context-pack\)[\s\S]*scripts\\agent-regression-check\.ps1"; message = "impact plan suggests agent regression for repo map generator changes" },
        @{ id = "script.impact_context_pack_agent_regression"; path = "scripts/test-impact-plan.ps1"; pattern = "update-\(repo-map\|agent-context-pack\)[\s\S]*scripts\\agent-regression-check\.ps1"; message = "impact plan suggests agent regression for context pack generator changes" },
        @{ id = "script.impact_agent_boundary_regression"; path = "scripts/test-impact-plan.ps1"; pattern = "internal/\(mcp/manager[\s\S]*scripts\\agent-regression-check\.ps1"; message = "impact plan suggests agent regression for core agent boundary changes" },
        @{ id = "script.impact_network_boundary_regression"; path = "scripts/test-impact-plan.ps1"; pattern = "tools/\(builtin\|mcp_tools\|file_permissions\|git_permissions\|batch_ops[\s\S]*git_tools\|git_workflow[\s\S]*web_fetch\|web_search\|browser\)[\s\S]*scripts\\agent-regression-check\.ps1"; message = "impact plan suggests agent regression for tools boundary changes" },
        @{ id = "script.impact_review_handler_agent_regression"; path = "scripts/test-impact-plan.ps1"; pattern = "web_phase_handlers\|web_review_safety\|web_review_git[\s\S]*scripts\\agent-regression-check\.ps1"; message = "impact plan suggests agent regression for local review handler changes" },
        @{ id = "script.context_pack_personal_rules"; path = "scripts/update-agent-context-pack.ps1"; pattern = "Personal Working Rules[\s\S]*docs/PERSONAL_WORKING_RULES\.md"; message = "context pack includes personal working rules" },
        @{ id = "script.context_pack_project_summary"; path = "scripts/update-agent-context-pack.ps1"; pattern = "Project Context Summary[\s\S]*docs/PROJECT_CONTEXT_SUMMARY\.md"; message = "context pack includes project context summary" },
        @{ id = "script.context_pack_testing_tiers"; path = "scripts/update-agent-context-pack.ps1"; pattern = "Testing Tiers[\s\S]*docs/PERSONAL_TESTING_TIERS\.md"; message = "context pack includes testing tiers" },
        @{ id = "script.context_pack_recent_progress"; path = "scripts/update-agent-context-pack.ps1"; pattern = "Recent Progress[\s\S]*DEV_PROGRESS\.md"; message = "context pack includes recent progress" },
        @{ id = "script.context_pack_limited_sections_mark_truncation"; path = "scripts/update-agent-context-pack.ps1"; pattern = '(?s)(?=.*Add-Utf8FileLines)(?=.*truncated = \$true)(?=.*_truncated after first \$MaxLines lines_)'; message = "context pack marks limited file sections when they are truncated" },
        @{ id = "script.context_pack_repo_map"; path = "scripts/update-agent-context-pack.ps1"; pattern = "Repo Map Excerpt[\s\S]*\.alaric/repo-map\.md"; message = "context pack includes repo map excerpt" },
        @{ id = "script.context_pack_mcp_policy"; path = "scripts/update-agent-context-pack.ps1"; pattern = "MCP Security Policy[\s\S]*docs/MCP_SECURITY_POLICY\.md"; message = "context pack includes MCP security policy" },
        @{ id = "script.context_pack_lsp_policy"; path = "scripts/update-agent-context-pack.ps1"; pattern = "LSP Context Policy[\s\S]*docs/LSP_CONTEXT_POLICY\.md"; message = "context pack includes LSP context policy" },
        @{ id = "script.repo_map_output_boundary"; path = "scripts/update-repo-map.ps1"; pattern = 'ConvertTo-SafeText[\s\S]*sk-\[redacted\][\s\S]*Assert-InRepo[\s\S]*check-ignore[\s\S]*repo-map:ok \$\(ConvertTo-SafeText \$targetRelative\)'; message = "repo map generator writes ignored output and redacts displayed output paths" },
        @{ id = "script.repo_map_utf8_direct_io"; path = "scripts/update-repo-map.ps1"; pattern = '(?s)(?=.*Read-Utf8SourceLines)(?=.*File\]::ReadLines)(?=.*Text\.Encoding\]::UTF8)(?=.*lineNo -gt 1200)(?=.*Write-Utf8LinesIfChanged)(?=.*utf8NoBom)'; message = "repo map generator scans source files through direct UTF-8 streaming IO" },
        @{ id = "script.repo_map_semantic_write_reuse"; path = "scripts/update-repo-map.ps1"; pattern = '(?s)(?=.*ConvertTo-StableGeneratedText)(?=.*Generated at: \[stable\])(?=.*Write-Utf8LinesIfChanged)(?=.*cache=reused)'; message = "repo map generator avoids rewriting when only the generated timestamp would change" },
        @{ id = "script.repo_map_metadata_fingerprint_cache"; path = "scripts/update-repo-map.ps1"; pattern = '(?s)(?=.*Get-RepoMapMetadataPath)(?=.*repo-map-state-v1)(?=.*Get-RepoMapStateFingerprint)(?=.*Test-RepoMapCacheHit)(?=.*Write-RepoMapMetadata)(?=.*fingerprint_algorithm = "sha256:repo-map-state-v1")(?=.*cache=reused)'; message = "repo map generator reuses an ignored metadata fingerprint before symbol scanning" },
        @{ id = "script.repo_map_fast_fingerprint_inputs"; path = "scripts/update-repo-map.ps1"; pattern = '(?s)(?=.*Get-SourceFiles)(?=.*foreach \(\$file in \$TrackedFiles\))(?=.*sourceFiles = Get-SourceFiles \$trackedFiles \$MaxFiles)(?=.*Path\]::Combine\(\$repoRootPath, \$nativeRelativePath\))'; message = "repo map cache fingerprint uses explicit source selection and direct path state IO" },
        @{ id = "script.context_pack_output_boundary"; path = "scripts/update-agent-context-pack.ps1"; pattern = 'ConvertTo-SafeText[\s\S]*sk-\[redacted\][\s\S]*Assert-GitIgnored[\s\S]*agent-context-pack:ok \$\(ConvertTo-SafeText \$targetRelative\)'; message = "context pack generator writes ignored output and redacts displayed output paths" },
        @{ id = "script.context_pack_utf8_direct_io"; path = "scripts/update-agent-context-pack.ps1"; pattern = '(?s)(?=.*Read-Utf8Lines)(?=.*File\]::ReadLines)(?=.*Read-Utf8Text)(?=.*File\]::ReadAllText)(?=.*Text\.Encoding\]::UTF8)(?=.*Add-Utf8FileLines)(?=.*lineCount -ge \$MaxLines)(?=.*WriteAllLines)(?=.*utf8NoBom)'; message = "context pack generator reads UTF-8 files directly and stops limited sections early" },
        @{ id = "script.context_pack_trust_fresh_repo_map"; path = "scripts/update-agent-context-pack.ps1"; pattern = '(?s)(?=.*TrustFreshRepoMap)(?=.*Assert-TrustedRepoMap)(?=.*Generated by: scripts/update-repo-map\.ps1)(?=.*Invoke-NativeCommand "powershell" @\("-NoProfile", "-ExecutionPolicy", "Bypass", "-File", "scripts/update-repo-map\.ps1"\))'; message = "context pack can reuse a freshly generated repo map while standalone runs still refresh it" },
        @{ id = "script.record_ai_change_unique_path"; path = "scripts/record-ai-change.ps1"; pattern = 'Get-UniqueChangeRecordPath[\s\S]*while \(\$true\)[\s\S]*Test-Path'; message = "AI change records avoid overwriting same-second records" },
        @{ id = "script.record_ai_change_observability_params"; path = "scripts/record-ai-change.ps1"; pattern = 'ValidationStatus[\s\S]*FailureCategory[\s\S]*ToolSummary[\s\S]*ChangedFiles[\s\S]*RemainingArguments'; message = "AI change records accept validation status, failure category, tool summary, changed file override, and trailing changed-file args" },
        @{ id = "script.record_ai_change_tool_summary_split"; path = "scripts/record-ai-change.ps1"; pattern = 'Normalize-ToolSummary[\s\S]*-split "\[;`r`n\]\+"[\s\S]*tool_summary'; message = "AI change records split tool summary text on semicolon or newlines while preserving comma-delimited prose" },
        @{ id = "script.record_ai_change_changed_files_trailing_args"; path = "scripts/record-ai-change.ps1"; pattern = 'Expand-ChangedFilesFromTrailingArgs[\s\S]*Unexpected positional argument\(s\)[\s\S]*use -ChangedFiles[\s\S]*\$ChangedFiles = @\(Expand-ChangedFilesFromTrailingArgs \$ChangedFiles \$RemainingArguments\)'; message = "AI change records accept extra changed-file values after -ChangedFiles and reject unrelated positional args" },
        @{ id = "script.record_ai_change_changed_files_worktree_guard"; path = "scripts/record-ai-change.ps1"; pattern = 'Assert-ChangedFilesMatchWorktree[\s\S]*New-CurrentChangedFileLookup[\s\S]*ChangedFiles contains item\(s\) not present in current git status[\s\S]*check command quoting[\s\S]*Assert-ChangedFilesMatchWorktree \$providedChangedFiles'; message = "AI change records reject provided changed-file values that are not in the current worktree" },
        @{ id = "script.record_ai_change_command_quote_normalize"; path = "scripts/record-ai-change.ps1"; pattern = 'Normalize-CommandTextInput[\s\S]*\[char\]34[\s\S]*\[char\]39[\s\S]*safeGoal = ConvertTo-SafeText \(Normalize-CommandTextInput \$Goal\)[\s\S]*safeNotes = ConvertTo-SafeText \(Normalize-CommandTextInput \$Notes\)'; message = "AI change records strip shell-added boundary quotes from text fields" },
        @{ id = "script.record_ai_change_changed_files_override"; path = "scripts/record-ai-change.ps1"; pattern = 'Normalize-ChangedFileInputs[\s\S]*ChangedFiles[\s\S]*changedFilesSource = "provided"[\s\S]*changed_files_source'; message = "AI change records can scope changed files to the current task" },
        @{ id = "script.record_ai_change_json_sidecar"; path = "scripts/record-ai-change.ps1"; pattern = 'schema_version[\s\S]*validation[\s\S]*failure_category[\s\S]*tool_summary[\s\S]*changed_files[\s\S]*sensitive_policy'; message = "AI change records write structured JSON sidecar fields" },
        @{ id = "script.record_ai_change_json_output"; path = "scripts/record-ai-change.ps1"; pattern = 'ConvertTo-Json -Depth 6[\s\S]*json='; message = "AI change record output reports JSON sidecar path" },
        @{ id = "script.record_ai_change_omits_diff"; path = "scripts/record-ai-change.ps1"; pattern = "intentionally omits diff content"; message = "AI change records do not store diff content" },
        @{ id = "script.record_ai_change_secret_redaction"; path = "scripts/record-ai-change.ps1"; pattern = 'ConvertTo-SafeText[\s\S]*sk-\[redacted\][\s\S]*github_pat_\[redacted\][\s\S]*safeGoal[\s\S]*tool_summary\s+=\s+@\(\$normalizedToolSummary\)[\s\S]*ConvertTo-SafeText \$targetRelative'; message = "AI change records redact common bare token shapes before local retention" },
        @{ id = "script.record_ai_change_path_error_redaction"; path = "scripts/record-ai-change.ps1"; pattern = 'OutputDir must stay inside repository: \$\(ConvertTo-SafeText \$Path\)[\s\S]*ConvertTo-SafeText \$targetDirRelative[\s\S]*must be ignored by git before writing AI change records'; message = "AI change record output directory errors redact token-shaped paths" },
        @{ id = "script.summarize_ai_changes_ignored_paths"; path = "scripts/summarize-ai-changes.ps1"; pattern = "Assert-GitIgnored[\s\S]*InputDir[\s\S]*OutputPath[\s\S]*SummaryPath"; message = "AI change summary reads and writes ignored local paths only" },
        @{ id = "script.summarize_ai_changes_fast_file_enum"; path = "scripts/summarize-ai-changes.ps1"; pattern = '(?s)(?=.*Get-SortedJsonFileInfos)(?=.*Directory\]::EnumerateFiles)(?=.*SearchOption\]::AllDirectories)(?=.*Array\]::Sort)(?=.*StringComparer\]::OrdinalIgnoreCase)(?=.*FileInfo\]::new)(?=.*sha256:path-length-mtime-v1)'; message = "AI change summary uses sorted .NET file enumeration while preserving path/length/mtime fingerprints" },
        @{ id = "script.summarize_ai_changes_fast_metadata_and_paths"; path = "scripts/summarize-ai-changes.ps1"; pattern = '(?s)(?=.*RepoRootFullPath)(?=.*RepoRootPrefix)(?=.*Get-RelativeRepoPath)(?=.*Substring\(\$script:RepoRootPrefix\.Length\))(?=.*Directory\]::Exists\(\$Root\))(?=.*File\]::Exists\(\$outputPath\))'; message = "AI change summary uses direct metadata checks and cached repo-relative path calculation on record enumeration hot paths" },
        @{ id = "script.summarize_ai_changes_excludes_probe_records"; path = "scripts/summarize-ai-changes.ps1"; pattern = 'Test-ProbeChangeRecordPath[\s\S]*segments\[-1\][\s\S]*\(\?i\)\^probe\(\$\|\[-_\.\]\)[\s\S]*Test-ProbeChangeRecord[\s\S]*goal[\s\S]*\(\?i\)\(\^probe\(\$\|\[-_\\s\]\)\|\[-_\\s\]probe\$\)[\s\S]*latest\.json[\s\S]*latest-summary\.json[\s\S]*excluded_summary_files[\s\S]*excluded_probe_records[\s\S]*excluded_summary='; message = "AI change summary excludes summary files, probe files, boundary probe goals, and probe subdirectory records from latest timeline" },
        @{ id = "script.summarize_ai_changes_probe_path_loop"; path = "scripts/summarize-ai-changes.ps1"; pattern = '(?s)(?=.*for \(\$i = 0; \$i -lt \(\$segments\.Count - 1\); \$i\+\+\))(?=.*\$segments\[\$i\].*\(\?i\)\^probe\(\$\|\[-_\.\]\))'; message = "AI change summary checks probe path segments without a pipeline on each candidate record" },
        @{ id = "script.summarize_ai_changes_cache_reuse"; path = "scripts/summarize-ai-changes.ps1"; pattern = "New-AiChangeRecordFileSet[\s\S]*records_fingerprint_algorithm[\s\S]*Test-AiChangeSummaryCacheHit[\s\S]*cache=reused"; message = "AI change summary reuses latest summary when record file fingerprint is unchanged" },
        @{ id = "script.summarize_ai_changes_record_index_reuse"; path = "scripts/summarize-ai-changes.ps1"; pattern = "New-ReusableRecordIndex[\s\S]*record_index[\s\S]*record_file_fingerprint[\s\S]*ConvertTo-IndexedRecordSummary[\s\S]*index_reused=[\s\S]*parsed="; message = "AI change summary reuses unchanged record summaries from the ignored record index" },
        @{ id = "script.summarize_ai_changes_candidate_fingerprint_reuse"; path = "scripts/summarize-ai-changes.ps1"; pattern = '(?s)(?=.*candidateFingerprints)(?=.*candidate_file_fingerprints)(?=.*ComputeHash\(\[System\.Text\.Encoding\]::UTF8\.GetBytes\(\$fingerprintLine\)\))(?=.*recordFileFingerprint = \[string\]\$fileSet\.candidate_file_fingerprints\[\$relative\])(?=.*Get-RecordFileFingerprint \$relative)'; message = "AI change summary computes per-record file fingerprints during file set construction and reuses them during record index lookup" },
        @{ id = "script.summarize_ai_changes_utf8_json"; path = "scripts/summarize-ai-changes.ps1"; pattern = "(?s)(?=.*Read-Utf8Text)(?=.*Read-Utf8JsonFile)(?=.*File\]::ReadAllText)(?=.*Text\.Encoding\]::UTF8)(?=.*ConvertFrom-Json)(?=.*conversion_error)"; message = "AI change summary reads local UTF-8 JSON and reports conversion errors distinctly" },
        @{ id = "script.summarize_ai_changes_direct_utf8_io"; path = "scripts/summarize-ai-changes.ps1"; pattern = '(?s)(?=.*Read-Utf8Text)(?=.*Read-Utf8JsonFile)(?=.*Write-Utf8TextFile)(?=.*File\]::ReadAllText)(?=.*File\]::WriteAllText)(?=.*Text\.Encoding\]::UTF8)(?=.*utf8NoBom)(?=.*conversion_error)'; message = "AI change summary uses direct UTF-8 file IO for local JSON hot paths" },
        @{ id = "script.summarize_ai_changes_phase_timings"; path = "scripts/summarize-ai-changes.ps1"; pattern = '(?s)(?=.*AiChangeSummaryStopwatch)(?=.*Add-AiChangeSummaryPhaseTiming)(?=.*input_boundary)(?=.*file_set)(?=.*cache_read)(?=.*record_processing)(?=.*aggregate_build)(?=.*duration_ms)(?=.*phase_timings)(?=.*ai-change-summary:ok.*duration_ms=)'; message = "AI change summary records phase timings for local performance diagnosis" },
        @{ id = "script.summarize_ai_changes_latest_schema"; path = "scripts/summarize-ai-changes.ps1"; pattern = "latest[\s\S]*status_counts[\s\S]*failure_counts[\s\S]*recent_records[\s\S]*record_index[\s\S]*sensitive_policy"; message = "AI change summary writes latest status, failure aggregates, and reusable record index" },
        @{ id = "script.summarize_ai_changes_summary_sidecar"; path = "scripts/summarize-ai-changes.ps1"; pattern = '(?s)(?=.*SummaryPath)(?=.*latest-summary\.json)(?=.*Write-ChangeSummaryReport)(?=.*summary_of)(?=.*record_index_omitted)(?=.*stores_full_record_index = \$false)(?=.*ai-change-summary:ok.*summary=)'; message = "AI change summary writes a compact ignored summary sidecar for wake hot paths" },
        @{ id = "script.summarize_ai_changes_changed_source"; path = "scripts/summarize-ai-changes.ps1"; pattern = "changed_files_source[\s\S]*changedFilesSource[\s\S]*changed_files_source"; message = "AI change summary preserves changed files source" },
        @{ id = "script.summarize_ai_changes_no_secret_diff"; path = "scripts/summarize-ai-changes.ps1"; pattern = 'stores_diff_content = \$false[\s\S]*stores_secret_value = \$false'; message = "AI change summary does not store diff content or secret values" },
        @{ id = "script.summarize_ai_changes_secret_redaction"; path = "scripts/summarize-ai-changes.ps1"; pattern = 'ConvertTo-SafeText[\s\S]*sk-\[redacted\][\s\S]*github_pat_\[redacted\][\s\S]*ya29\.\[redacted\][\s\S]*xox\[redacted\][\s\S]*file\s+=\s+ConvertTo-SafeText \$RelativePath'; message = "AI change summary redacts common bare token shapes and record paths" },
        @{ id = "script.summarize_ai_changes_path_error_redaction"; path = "scripts/summarize-ai-changes.ps1"; pattern = 'must stay inside repository: \$\(ConvertTo-SafeText \$Path\)[\s\S]*AI change summaries: \$\(ConvertTo-SafeText \$relative\)'; message = "AI change summary path validation errors redact token-shaped paths" },
        @{ id = "script.summarize_ai_changes_batched_ignore_checks"; path = "scripts/summarize-ai-changes.ps1"; pattern = '(?s)(?=.*GitIgnoreCache)(?=.*GitIgnoreVerifiedFalse)(?=.*Initialize-GitIgnoreCache)(?=.*check-ignore --stdin)(?=.*WorkingDirectory = \$repoRoot\.Path)(?=.*StandardInput\.NewLine = "`n")(?=.*Initialize-GitIgnoreCache @\(\$inputPath, \$outputPath, \$summaryPath\))'; message = "AI change summary batches git ignore checks for input, output, and compact sidecar paths" },
        @{ id = "script.summarize_worktree_changes_report"; path = "scripts/summarize-worktree-changes.ps1"; pattern = 'OutputPath[\s\S]*\.alaric/worktree/latest\.json[\s\S]*ReviewGroupSplitThreshold[\s\S]*Get-ReviewSubarea[\s\S]*Get-ScopedContentFingerprint[\s\S]*worktree_fingerprint[\s\S]*area_counts[\s\S]*status_counts[\s\S]*review_groups[\s\S]*stores_diff_content = \$false[\s\S]*stores_file_content = \$false'; message = "worktree change summary writes ignored counts, content fingerprint, and split review groups without diff or file content" },
        @{ id = "script.summarize_worktree_changes_phase_timings"; path = "scripts/summarize-worktree-changes.ps1"; pattern = '(?s)(?=.*WorktreeSummaryStopwatch)(?=.*Add-WorktreeSummaryPhaseTiming)(?=.*input_boundary)(?=.*status_read)(?=.*state_fingerprint)(?=.*cache_read)(?=.*content_fingerprint)(?=.*review_grouping)(?=.*duration_ms)(?=.*phase_timings)(?=.*worktree-summary:ok.*duration_ms=)'; message = "worktree change summary records phase timings for local performance diagnosis" },
        @{ id = "script.summarize_worktree_changes_cache_reuse"; path = "scripts/summarize-worktree-changes.ps1"; pattern = "Get-WorktreeStateFingerprint[\s\S]*status-path-length-mtime-index-v1[\s\S]*Test-WorktreeSummaryCacheHit[\s\S]*Get-SummaryReportPath[\s\S]*Write-WorktreeSummarySidecar[\s\S]*cache=reused"; message = "worktree change summary reuses an ignored summary and writes a compact sidecar when status and changed-file metadata are unchanged" },
        @{ id = "script.summarize_worktree_state_fingerprint_fast_metadata"; path = "scripts/summarize-worktree-changes.ps1"; pattern = '(?s)(?=.*Get-PathStateLine)(?=.*File\]::Exists)(?=.*FileInfo\]::new)(?=.*Directory\]::Exists)(?=.*DirectoryInfo\]::new)(?=.*status-path-length-mtime-index-v1)'; message = "worktree state fingerprint reads changed path metadata through direct .NET file APIs" },
        @{ id = "script.summarize_worktree_changes_direct_utf8_io"; path = "scripts/summarize-worktree-changes.ps1"; pattern = '(?s)(?=.*Read-Utf8Text)(?=.*Write-Utf8TextFile)(?=.*File\]::ReadAllText)(?=.*File\]::WriteAllText)(?=.*Text\.Encoding\]::UTF8)(?=.*utf8NoBom)(?=.*Test-WorktreeSummaryCacheHit)(?=.*Write-WorktreeSummarySidecar)(?=.*cache=reused)'; message = "worktree change summary reads and writes ignored JSON plus compact sidecar through direct UTF-8 IO" },
        @{ id = "script.summarize_worktree_group_fingerprints"; path = "scripts/summarize-worktree-changes.ps1"; pattern = '(?s)(?=.*New-ContentFingerprintInputs)(?=.*Get-ScopedContentFingerprintFromInputs)(?=.*Where-LinesInScope)(?=.*group_fingerprint)(?=.*group_fingerprint_algorithm)(?=.*ConvertTo-ReviewGroups -Records \$records -SplitThreshold \$ReviewGroupSplitThreshold -ContentFingerprintInputs \$contentFingerprintInputs)'; message = "worktree summary derives per-review-group fingerprints from one global content fingerprint input set" },
        @{ id = "script.summarize_worktree_root_group_explicit_fingerprint"; path = "scripts/summarize-worktree-changes.ps1"; pattern = '(?s)(?=.*New-NormalizedPathSet)(?=.*Where-LinesInExplicitPaths)(?=.*Get-ExplicitContentFingerprintFromInputs)(?=.*scope=\$\(Get-ExplicitPathScopeLabel \$pathSet\))(?=.*\$Area -eq "\." -and \$Items\.Count -le 12)(?=.*Get-ExplicitContentFingerprintFromInputs \$itemPaths \$ContentFingerprintInputs)'; message = "worktree summary fingerprints small root review groups by their explicit changed file set instead of the whole repository" },
        @{ id = "script.summarize_worktree_grouping_fast_loops"; path = "scripts/summarize-worktree-changes.ps1"; pattern = '(?s)(?=.*Where-LinesInScope)(?=.*System\.Collections\.Generic\.List\[string\])(?=.*foreach \(\$line in @\(\$Lines\)\))(?=.*break)(?=.*Where-LinesInExplicitPaths)(?=.*areas\[\$area\] = \[System\.Collections\.Generic\.List\[object\]\]::new\(\))(?=.*subareaKeys)'; message = "worktree summary uses explicit loops for review-group line filtering and area grouping on cold rebuild hot paths" },
        @{ id = "script.worktree_content_fingerprint"; path = "scripts/summarize-worktree-changes.ps1"; pattern = '(?s)(?=.*previousErrorActionPreference)(?=.*Console\]::OutputEncoding)(?=.*OutputEncoding)(?=.*StringComparer\]::Ordinal)(?=.*Get-ScopedContentFingerprint)(?=.*-StatusLines)(?=.*git-status-raw-filehash-v3)(?=.*"diff", "--raw", "--full-index")(?=.*"ls-files", "--modified", "--others", "--exclude-standard")(?=.*Get-Sha256FileHash)(?=.*File\]::Open)(?=.*FileShare\]::ReadWrite)(?=.*ComputeHash)(?=.*worktree_fingerprint_algorithm = "sha256:git-status-raw-filehash-v3")'; message = "worktree summary fingerprint includes raw git metadata and direct SHA256 worktree file hashes without storing diff content" },
        @{ id = "script.summarize_worktree_changes_secret_redaction"; path = "scripts/summarize-worktree-changes.ps1"; pattern = 'ConvertTo-SafeText[\s\S]*sk-\[redacted\][\s\S]*github_pat_\[redacted\][\s\S]*path = ConvertTo-SafeText \$normalizedPath[\s\S]*outputRelative = ConvertTo-SafeText[\s\S]*output_path = \$outputRelative'; message = "worktree change summary redacts common bare token shapes in paths and output metadata" },
        @{ id = "script.summarize_worktree_changes_path_error_redaction"; path = "scripts/summarize-worktree-changes.ps1"; pattern = 'must stay inside repository: \$\(ConvertTo-SafeText \$Path\)[\s\S]*worktree summaries: \$\(ConvertTo-SafeText \$relative\)'; message = "worktree summary path validation errors redact token-shaped paths" },
        @{ id = "script.export_worktree_review_plan"; path = "scripts/export-worktree-review-plan.ps1"; pattern = '(?s)(?=.*SummaryPath)(?=.*\.alaric/worktree/latest\.json)(?=.*review-plan\.json)(?=.*review-plan\.md)(?=.*validation_command)(?=.*decision_commands)(?=.*worktree_fingerprint)(?=.*group_fingerprint)(?=.*destructive_command_generated)(?=.*review_groups)(?=.*stores_diff_content)(?=.*stores_file_content)'; message = "worktree review plan exports ignored non-destructive review groups and fingerprints without diff or file content" },
        @{ id = "script.export_worktree_review_plan_content_fingerprint"; path = "scripts/export-worktree-review-plan.ps1"; pattern = '(?s)(?=.*previousErrorActionPreference)(?=.*Console\]::OutputEncoding)(?=.*OutputEncoding)(?=.*StringComparer\]::Ordinal)(?=.*Get-ScopedContentFingerprint)(?=.*-StatusLines)(?=.*git-status-raw-filehash-v3)(?=.*"diff", "--raw", "--full-index")(?=.*"ls-files", "--modified", "--others", "--exclude-standard")(?=.*Get-Sha256FileHash)(?=.*File\]::Open)(?=.*FileShare\]::ReadWrite)(?=.*ComputeHash)(?=.*group_fingerprint_algorithm = "sha256:git-status-raw-filehash-v3")'; message = "worktree review plan group fingerprints include raw git metadata and direct SHA256 worktree file hashes" },
        @{ id = "script.export_worktree_review_plan_reuses_group_fingerprints"; path = "scripts/export-worktree-review-plan.ps1"; pattern = '(?s)(?=.*Group\.group_fingerprint)(?=.*Group\.group_fingerprint_algorithm)(?=.*sha256:git-status-raw-filehash-v3)(?=.*Get-ScopedContentFingerprint -Scope \$scope -StatusLines \$statusLines)'; message = "worktree review plan reuses summary group fingerprints and falls back to scoped fingerprint calculation for older summaries" },
        @{ id = "script.export_worktree_review_plan_root_fingerprint_reuse"; path = "scripts/export-worktree-review-plan.ps1"; pattern = 'if \(\$scope -eq "\."\)[\s\S]*Summary\.worktree_fingerprint[\s\S]*else[\s\S]*Get-ScopedContentFingerprint -Scope \$scope'; message = "worktree review plan reuses the summary fingerprint for the root scope instead of rescanning the whole worktree" },
        @{ id = "script.export_worktree_review_plan_cache_reuse"; path = "scripts/export-worktree-review-plan.ps1"; pattern = 'Test-ReviewPlanCacheHit[\s\S]*worktree_fingerprint[\s\S]*summary_path[\s\S]*output_path[\s\S]*markdown_path[\s\S]*cachedPlan[\s\S]*cache=reused'; message = "worktree review plan reuses an existing ignored plan when the worktree fingerprint and output paths match" },
        @{ id = "script.export_worktree_review_plan_direct_utf8_io"; path = "scripts/export-worktree-review-plan.ps1"; pattern = '(?s)(?=.*Read-Utf8Text)(?=.*Read-Utf8JsonFile)(?=.*Write-Utf8TextFile)(?=.*Write-Utf8LinesFile)(?=.*File\]::ReadAllText)(?=.*File\]::WriteAllText)(?=.*File\]::WriteAllLines)(?=.*Text\.Encoding\]::UTF8)(?=.*utf8NoBom)(?=.*Test-ReviewPlanCacheHit)(?=.*cache=reused)'; message = "worktree review plan reads and writes ignored JSON and Markdown through direct UTF-8 IO" },
        @{ id = "script.export_worktree_review_plan_quoted_commands"; path = "scripts/export-worktree-review-plan.ps1"; pattern = 'Format-CommandArgument[\s\S]*\$Text -replace[\s\S]*quotedScope[\s\S]*git status --short -- \$quotedScope[\s\S]*git diff -- \$quotedScope'; message = "worktree review plan quotes generated git scope commands" },
        @{ id = "script.export_worktree_review_plan_decision_commands"; path = "scripts/export-worktree-review-plan.ps1"; pattern = 'New-DecisionRecordCommands[\s\S]*needs_review[\s\S]*manual_merge[\s\S]*decision_commands[\s\S]*Accept path[\s\S]*Discard path[\s\S]*Manual merge path[\s\S]*Record decision commands'; message = "worktree review plan emits non-destructive decision recorder commands and manual merge guidance" },
        @{ id = "script.export_worktree_review_plan_secret_redaction"; path = "scripts/export-worktree-review-plan.ps1"; pattern = 'ConvertTo-SafeText[\s\S]*sk-\[redacted\][\s\S]*github_pat_\[redacted\][\s\S]*sample_files[\s\S]*summary_path = ConvertTo-SafeText[\s\S]*markdown_path = ConvertTo-SafeText'; message = "worktree review plan redacts common bare token shapes in samples, commands, and output metadata" },
        @{ id = "script.export_worktree_review_plan_path_error_redaction"; path = "scripts/export-worktree-review-plan.ps1"; pattern = 'must stay inside repository: \$\(ConvertTo-SafeText \$Path\)[\s\S]*local worktree review plans: \$\(ConvertTo-SafeText \$relative\)[\s\S]*SummaryPath not found[\s\S]*ConvertTo-SafeText \$SummaryPath'; message = "worktree review plan path validation errors redact token-shaped paths" },
        @{ id = "script.record_worktree_review_decision"; path = "scripts/record-worktree-review-decision.ps1"; pattern = '(?s)(?=.*GroupId)(?=.*Decision)(?=.*review-decisions/latest\.json)(?=.*latest-summary\.json)(?=.*history\.jsonl)(?=.*Write-DecisionSummaryReport)(?=.*records_by_group)(?=.*New-FailedDecisionRecord)(?=.*status\s+=\s+"fail")(?=.*failure_category)(?=.*Get-CurrentWorktreeFingerprint)(?=.*Get-CurrentGroupFingerprint)(?=.*group_fingerprint)(?=.*stale_review_plan)(?=.*review_command)(?=.*diff_command)(?=.*validation_command)(?=.*executes_decision)(?=.*destructive_command_generated)(?=.*stores_diff_content)(?=.*stores_file_content)'; message = "worktree review decision recorder writes ignored non-destructive success, compact summary, stale-plan failure, and input failure records without diff or file content" },
        @{ id = "script.record_worktree_review_decision_incremental_summary"; path = "scripts/record-worktree-review-decision.ps1"; pattern = '(?s)(?=.*Read-DecisionSummaryReport)(?=.*Test-DecisionSummaryCanIncrement)(?=.*Try-WriteIncrementalDecisionSummaryReport)(?=.*total_count \+ 1)(?=.*records_by_group)(?=.*Write-DecisionSummaryReport \$DecisionSummaryAbsolute \$HistoryAbsolute \$Record)(?=.*Read-DecisionHistoryRecords \$HistoryAbsolute)'; message = "worktree review decision recorder incrementally updates compact summary and falls back to full history rebuild when needed" },
        @{ id = "script.record_worktree_review_decision_write_lock"; path = "scripts/record-worktree-review-decision.ps1"; pattern = '(?s)(?=.*Invoke-DecisionWriteLock)(?=.*FileShare\]::None)(?=.*Timed out waiting for worktree review decision write lock)(?=.*\$lockAbsolute = "\$HistoryAbsolute\.lock")(?=.*Set-Content -LiteralPath \$OutputAbsolute)(?=.*Add-Content -LiteralPath \$HistoryAbsolute)(?=.*Write-DecisionSummaryReport \$DecisionSummaryAbsolute \$HistoryAbsolute \$Record)'; message = "worktree review decision recorder serializes latest, history, and summary writes through a local lock file" },
        @{ id = "script.record_worktree_review_decision_content_fingerprint"; path = "scripts/record-worktree-review-decision.ps1"; pattern = '(?s)(?=.*previousErrorActionPreference)(?=.*Console\]::OutputEncoding)(?=.*OutputEncoding)(?=.*StringComparer\]::Ordinal)(?=.*Get-ScopedContentFingerprint)(?=.*-StatusLines)(?=.*git-status-raw-filehash-v3)(?=.*Get-CurrentGroupFingerprint)(?=.*selectedGroupFingerprint)(?=.*currentGroupFingerprint)(?=.*stale_review_plan)(?=.*"ls-files", "--modified", "--others", "--exclude-standard")(?=.*Get-Sha256FileHash)(?=.*File\]::Open)(?=.*FileShare\]::ReadWrite)(?=.*ComputeHash)'; message = "worktree review decision recorder rejects stale groups using direct SHA256 content-aware fingerprints" },
        @{ id = "script.record_worktree_review_decision_group_fingerprint_fast_path"; path = "scripts/record-worktree-review-decision.ps1"; pattern = '(?s)(?=.*currentGroupFingerprint = Get-CurrentGroupFingerprint)(?=.*currentGroupFingerprint -ne \$selectedGroupFingerprint)(?=.*matching group fingerprint is enough)(?=.*global worktree fingerprint may)'; message = "worktree review decision recorder avoids recomputing global worktree fingerprints once the selected group fingerprint matches" },
        @{ id = "script.record_worktree_review_decision_explicit_root_paths"; path = "scripts/record-worktree-review-decision.ps1"; pattern = '(?s)(?=.*Get-NormalizedExplicitPaths)(?=.*Get-ContentFingerprintForExplicitPaths)(?=.*Get-WorktreeFileFingerprintsForPaths)(?=.*ExpectedPathCount)(?=.*\$Scope -eq "\." -and \$normalizedPaths\.Count -gt 0)(?=.*selectedFilePaths)(?=.*Get-CurrentGroupFingerprint -Scope \$selectedScope -Paths \$selectedFilePaths)'; message = "worktree review decision recorder validates small root groups against explicit changed paths instead of hashing the whole repository" },
        @{ id = "script.record_worktree_review_decision_single_group_selection"; path = "scripts/record-worktree-review-decision.ps1"; pattern = 'Select-Object -First 1[\s\S]*\$null -eq \$selected[\s\S]*selectedGroupFingerprint'; message = "worktree review decision recorder keeps single group selection as an object instead of indexing a scalar PSCustomObject" },
        @{ id = "script.record_worktree_review_decision_commands"; path = "scripts/record-worktree-review-decision.ps1"; pattern = 'New-DecisionRecordCommand[\s\S]*ConvertTo-SafeDecisionCommands[\s\S]*decision_commands[\s\S]*ListGroups[\s\S]*record needs_review[\s\S]*record_command[\s\S]*executes_decision[\s\S]*destructive_command_generated'; message = "worktree review decision recorder lists, persists, and records non-destructive decision recorder commands" },
        @{ id = "script.worktree_review_decision_secret_redaction"; path = "scripts/record-worktree-review-decision.ps1"; pattern = 'ConvertTo-SafeText[\s\S]*sk-\[redacted\][\s\S]*github_pat_\[redacted\][\s\S]*ya29\.\[redacted\][\s\S]*xox\[redacted\]'; message = "worktree review decisions redact common bare token shapes before local retention" },
        @{ id = "script.worktree_review_decision_path_error_redaction"; path = "scripts/record-worktree-review-decision.ps1"; pattern = 'must stay inside repository: \$\(ConvertTo-SafeText \$Path\)[\s\S]*worktree review decisions: \$\(ConvertTo-SafeText \$relative\)[\s\S]*Get-ReviewPlanRecord[\s\S]*path\s+=\s+ConvertTo-SafeText \(Get-RelativeRepoPath \$ReviewPlanAbsolute\)[\s\S]*output_path\s+=\s+ConvertTo-SafeText \(Get-RelativeRepoPath \$OutputAbsolute\)[\s\S]*history_path\s+=\s+ConvertTo-SafeText \(Get-RelativeRepoPath \$HistoryAbsolute\)'; message = "worktree review decision path errors and retained paths redact token-shaped values" },
        @{ id = "script.worktree_review_decision_input_error_redaction"; path = "scripts/record-worktree-review-decision.ps1"; pattern = 'ReviewPlanPath not found[\s\S]*ConvertTo-SafeText \$ReviewPlanPath[\s\S]*GroupId not found[\s\S]*ConvertTo-SafeText \$GroupId[\s\S]*ConvertTo-SafeText \$available'; message = "worktree review decision user-input errors redact token-shaped values" },
        @{ id = "script.export_agent_review_summary"; path = "scripts/export-agent-review-summary.ps1"; pattern = '(?s)(?=.*BaseUrl.*127\.0\.0\.1)(?=.*\.alaric/agent-reviews/latest\.json)(?=.*Get-LoopbackStatusUri)(?=.*PortCheckTimeoutMilliseconds)(?=.*Test-LoopbackPortOpen)(?=.*Invoke-RestMethod)(?=.*agent_reviews)(?=.*stores_secret_value = \$false)(?=.*stores_full_output  = \$false)(?=.*stores_diff_content = \$false)(?=.*loopback_only\s+=\s+\$true)'; message = "agent review summary exporter reads loopback status only and writes ignored sanitized review queue reports" },
        @{ id = "script.export_agent_review_summary_fast_loopback_probe"; path = "scripts/export-agent-review-summary.ps1"; pattern = '(?s)(?=.*RepoRootFullPath)(?=.*RepoRootPrefix)(?=.*GetActiveTcpListeners)(?=.*IPGlobalProperties)(?=.*BeginConnect)(?=.*Directory\]::CreateDirectory)'; message = "agent review summary exporter uses cached repo paths and active listener lookup before bounded socket probing" },
        @{ id = "script.summarize_wake_state_ignored_paths"; path = "scripts/summarize-wake-state.ps1"; pattern = "ChangesPath[\s\S]*ChangesSummaryPath[\s\S]*WorktreePath[\s\S]*WorktreeReviewPlanPath[\s\S]*WorktreeReviewDecisionPath[\s\S]*WorktreeReviewDecisionSummaryPath[\s\S]*WorktreeReviewDecisionHistoryPath[\s\S]*AgentReviewsPath[\s\S]*DoctorPath[\s\S]*WorkflowPath[\s\S]*SubjectWorkflowPath[\s\S]*RegressionPath[\s\S]*OutputPath[\s\S]*Assert-GitIgnored"; message = "wake state summary reads and writes ignored local paths only" },
        @{ id = "script.summarize_wake_state_batched_ignore_checks"; path = "scripts/summarize-wake-state.ps1"; pattern = 'GitIgnoreCache[\s\S]*GitIgnoreVerifiedFalse[\s\S]*Initialize-GitIgnoreCache[\s\S]*check-ignore --stdin[\s\S]*WorkingDirectory = \$repoRoot\.Path[\s\S]*Initialize-GitIgnoreCache @\(\$ChangesPath, \$ChangesSummaryPath, \$WorktreePath, \$WorktreeSummaryPath, \$WorktreeReviewPlanPath, \$WorktreeReviewDecisionPath, \$WorktreeReviewDecisionSummaryPath, \$WorktreeReviewDecisionHistoryPath, \$AgentReviewsPath, \$DoctorSummaryPath, \$DoctorPath, \$WorkflowPath, \$SubjectWorkflowPath, \$RegressionSummaryPath, \$RegressionPath, \$OutputPath\)'; message = "wake state summary batches git ignore checks for compact and full local report paths through a local cache with single-path false verification" },
        @{ id = "script.summarize_wake_state_known_alaric_fast_path"; path = "scripts/summarize-wake-state.ps1"; pattern = '(?s)(?=.*Test-KnownIgnoredWakePath)(?=.*\.alaric/)(?=.*pathsToProbe)(?=.*Assert-GitIgnored)(?=.*Initialize-GitIgnoreCache)(?=.*GitIgnoreVerifiedFalse)'; message = "wake state summary skips git ignore probing only for known .alaric local report paths while preserving checks for custom paths" },
        @{ id = "script.summarize_wake_state_fast_repo_paths"; path = "scripts/summarize-wake-state.ps1"; pattern = '(?s)(?=.*RepoRootFullPath)(?=.*RepoRootPrefix)(?=.*Get-RelativeRepoPath)(?=.*Substring\(\$script:RepoRootPrefix\.Length\))(?=.*Assert-InRepo)(?=.*StartsWith\(\$script:RepoRootPrefix)'; message = "wake state summary uses cached repository root paths for local boundary and relative path calculations" },
        @{ id = "script.summarize_wake_state_worktree_summary_sidecar"; path = "scripts/summarize-wake-state.ps1"; pattern = '(?s)(?=.*WorktreeSummaryPath)(?=.*Test-WorktreeSummaryFresh)(?=.*Read-WorktreeJsonSource)(?=.*Read-JsonSource "WorktreeSummaryPath")(?=.*sample_files)(?=.*validation_command)(?=.*rawReviewGroups)(?=.*rawFiles)'; message = "wake state summary prefers compact worktree summary sidecar and falls back to review plan samples for display fields" },
        @{ id = "script.summarize_wake_state_utf8_json"; path = "scripts/summarize-wake-state.ps1"; pattern = 'Read-Utf8JsonFile[\s\S]*File\]::ReadAllText[\s\S]*Text\.Encoding\]::UTF8[\s\S]*ConvertFrom-Json[\s\S]*Read-JsonSource[\s\S]*Read-Utf8JsonFile'; message = "wake state summary reads local UTF-8 JSON through a direct file read helper" },
        @{ id = "script.summarize_wake_state_fast_file_metadata"; path = "scripts/summarize-wake-state.ps1"; pattern = '(?s)(?=.*Test-WakeFileExists)(?=.*File\]::Exists)(?=.*Test-WakeSummaryFresh)(?=.*FileInfo\]::new)(?=.*ReadLines\(\$absolute, \[System\.Text\.Encoding\]::UTF8\))'; message = "wake state summary uses direct file metadata and streaming JSONL reads on local report hot paths" },
        @{ id = "script.summarize_wake_state_schema"; path = "scripts/summarize-wake-state.ps1"; pattern = "WorktreeReviewPlanPath[\s\S]*WorktreeReviewDecisionPath[\s\S]*WorktreeReviewDecisionSummaryPath[\s\S]*WorktreeReviewDecisionHistoryPath[\s\S]*AgentReviewsPath[\s\S]*review_plan[\s\S]*review_decision[\s\S]*review_decision_history[\s\S]*agent_reviews[\s\S]*sources[\s\S]*worktree_review_plan[\s\S]*worktree_review_decision[\s\S]*worktree_review_decision_history[\s\S]*agent_reviews[\s\S]*latest_change[\s\S]*changes[\s\S]*worktree[\s\S]*agent_reviews[\s\S]*doctor[\s\S]*workflow[\s\S]*subject_workflow[\s\S]*regression[\s\S]*findings[\s\S]*recommended_actions[\s\S]*sensitive_policy"; message = "wake state summary writes combined wake overview schema" },
        @{ id = "script.summarize_wake_state_subject_filters_maintenance_workflows"; path = "scripts/summarize-wake-state.ps1"; pattern = '(?s)(?=.*Test-MaintenanceSubjectWorkflowName)(?=.*agent-context)(?=.*change-gate)(?=.*quick-check)(?=.*maintenance-health)(?=.*wake-summary)(?=.*worktree-review)(?=.*FindingSource -eq "subject_workflow")(?=.*status\s+=\s+"ignored")'; message = "wake state summary ignores stale maintenance workflow reports in latest-subject" },
        @{ id = "script.summarize_wake_state_review_decision_history"; path = "scripts/summarize-wake-state.ps1"; pattern = "(?s)(?=.*WorktreeReviewDecisionSummaryPath)(?=.*Test-WorktreeReviewDecisionSummaryFresh)(?=.*Read-WorktreeReviewDecisionHistorySource)(?=.*Read-JsonLinesSource)(?=.*Get-WorktreeReviewDecisionHistorySummary)(?=.*recent_decisions)(?=.*worktree_review_decision_history_parse)"; message = "wake state summary includes recent worktree review decision history from a compact summary with JSONL fallback" },
        @{ id = "script.summarize_wake_state_review_decision_coverage"; path = "scripts/summarize-wake-state.ps1"; pattern = "(?s)(?=.*Get-WorktreeReviewDecisionCoverage)(?=.*records_by_group)(?=.*recordsByGroup)(?=.*recordsByGroupFingerprint)(?=.*worktree_fingerprint)(?=.*group_fingerprint)(?=.*covered_count)(?=.*pending_count)(?=.*next_pending_group)(?=.*worktree_review_decision_coverage)(?=.*review-pending-worktree-decision-group)"; message = "wake state summary includes indexed worktree review decision coverage from compact by-group and group-fingerprint records" },
        @{ id = "script.summarize_wake_state_covered_dirty_action"; path = "scripts/summarize-wake-state.ps1"; pattern = "(?s)(?=.*Test-WorktreeReviewCoverageComplete)(?=.*validation_counts)(?=.*review-covered-worktree)(?=.*markdown_path)(?=.*Get-Content -LiteralPath)(?=.*Working tree changes have full validated review group coverage)(?=.*review-working-tree)"; message = "wake state summary routes fully covered dirty worktrees to the review plan instead of generic git status" },
        @{ id = "script.summarize_wake_state_review_decision_failure"; path = "scripts/summarize-wake-state.ps1"; pattern = '(?s)(?=.*worktree_review_decision_failed)(?=.*Latest worktree review decision recorder attempt failed)(?=.*review-worktree-decision-error)(?=.*record-worktree-review-decision\.ps1 -ListGroups)'; message = "wake state summary surfaces failed worktree review decision attempts and points to list groups" },
        @{ id = "script.summarize_wake_state_review_decision_commands"; path = "scripts/summarize-wake-state.ps1"; pattern = 'ConvertTo-SafeDecisionCommands[\s\S]*decision_commands[\s\S]*record_command[\s\S]*discardRecordCommand[\s\S]*confirm-worktree-discard'; message = "wake state summary carries worktree review decision recorder commands into recommended actions" },
        @{ id = "script.summarize_wake_state_refresh_changes"; path = "scripts/summarize-wake-state.ps1"; pattern = '(?s)(?=.*NoRefreshChangesSummary)(?=.*Invoke-ChangesSummaryRefresh)(?=.*summarize-ai-changes\.ps1)(?=.*-OutputPath)(?=.*\.alaric/changes/latest\.json)(?=.*Read-JsonSource "ChangesPath")'; message = "wake state summary refreshes default AI change latest summary before reading it" },
        @{ id = "script.summarize_wake_state_duration"; path = "scripts/summarize-wake-state.ps1"; pattern = "WakeStateStopwatch[\s\S]*duration_ms[\s\S]*wake-state-summary:ok[\s\S]*duration_ms"; message = "wake state summary records its own post-workflow duration" },
        @{ id = "script.summarize_wake_state_phase_timings"; path = "scripts/summarize-wake-state.ps1"; pattern = '(?s)(?=.*WakeStatePhaseTimings)(?=.*Add-WakeStatePhaseTiming)(?=.*script_startup)(?=.*changes_refresh)(?=.*input_boundary)(?=.*source_read)(?=.*summary_build)(?=.*status_actions)(?=.*phase_timings)'; message = "wake state summary records phase timings for local performance diagnosis" },
        @{ id = "script.summarize_wake_state_detailed_timings"; path = "scripts/summarize-wake-state.ps1"; pattern = '(?s)(?=.*WakeStateSourceReadTimings)(?=.*WakeStateSummaryBuildTimings)(?=.*Invoke-WakeStateTimedItem)(?=.*source_read_timings)(?=.*summary_build_timings)'; message = "wake state summary records per-source read and per-summary build timings for local performance diagnosis" },
        @{ id = "script.summarize_wake_state_worktree_fingerprint_stale"; path = "scripts/summarize-wake-state.ps1"; pattern = '(?s)(?=.*Get-CurrentWorktreeFingerprint)(?=.*worktree_summary_stale)(?=.*worktree_review_plan_stale)(?=.*worktree_fingerprint_check_failed)(?=.*refresh-worktree-review)(?=.*run-local-workflow\.ps1 -Name worktree-review)'; message = "wake state summary detects stale worktree summary and review plan fingerprints" },
        @{ id = "script.summarize_wake_state_trust_fresh_worktree_inputs"; path = "scripts/summarize-wake-state.ps1"; pattern = '(?s)(?=.*TrustFreshWorktreeInputs)(?=.*currentWorktreeFingerprint = \$worktreeFingerprint)(?=.*Get-CurrentWorktreeFingerprint)(?=.*worktree_review_plan_stale)'; message = "wake state summary can trust freshly refreshed worktree inputs while standalone runs keep strict fingerprint checks" },
        @{ id = "script.summarize_wake_state_content_fingerprint"; path = "scripts/summarize-wake-state.ps1"; pattern = '(?s)(?=.*previousErrorActionPreference)(?=.*Console\]::OutputEncoding)(?=.*OutputEncoding)(?=.*StringComparer\]::Ordinal)(?=.*Get-ScopedContentFingerprint)(?=.*-StatusLines)(?=.*git-status-raw-filehash-v3)(?=.*Get-CurrentWorktreeFingerprint)(?=.*"diff", "--raw", "--full-index")(?=.*"ls-files", "--modified", "--others", "--exclude-standard")(?=.*Get-Sha256FileHash)(?=.*File\]::Open)(?=.*FileShare\]::ReadWrite)(?=.*ComputeHash)'; message = "wake state summary compares current direct SHA256 worktree content fingerprint before trusting review coverage" },
        @{ id = "script.summarize_wake_state_slow_steps"; path = "scripts/summarize-wake-state.ps1"; pattern = "slow_steps[\s\S]*Sort-Object[\s\S]*duration_ms[\s\S]*failed_steps[\s\S]*slow_steps"; message = "wake state summary preserves failed and slow workflow step summaries" },
        @{ id = "script.summarize_wake_state_latest_tool_summary"; path = "scripts/summarize-wake-state.ps1"; pattern = "ConvertTo-ChangeRecordSummary[\s\S]*tool_summary[\s\S]*latest_change"; message = "wake state summary preserves latest change tool summary" },
        @{ id = "script.summarize_wake_state_recent_changes"; path = "scripts/summarize-wake-state.ps1"; pattern = "ConvertTo-ChangeRecordSummary[\s\S]*recent_records[\s\S]*recent_changes"; message = "wake state summary preserves recent AI change summaries" },
        @{ id = "script.summarize_wake_state_changes_summary_source"; path = "scripts/summarize-wake-state.ps1"; pattern = '(?s)(?=.*ChangesSummaryPath)(?=.*Test-ChangesSummaryFresh)(?=.*LastWriteTimeUtc)(?=.*Read-ChangesJsonSource)(?=.*ChangesSummaryPath)(?=.*ChangesPath)(?=.*parse_error_count)'; message = "wake state summary prefers a fresh compact AI changes summary sidecar before falling back to the full report" },
        @{ id = "script.summarize_wake_state_changed_source"; path = "scripts/summarize-wake-state.ps1"; pattern = 'changed_files_source[\s\S]*Get-PropertyValue \$Record "changed_files_source"'; message = "wake state summary preserves latest changed files source" },
        @{ id = "script.summarize_wake_state_doctor_details"; path = "scripts/summarize-wake-state.ps1"; pattern = "attentionChecks[\s\S]*ConvertTo-CheckSummary[\s\S]*doctor_check[\s\S]*doctor/[\s\S]*check\.detail[\s\S]*doctor_check[\s\S]*continue"; message = "wake state summary expands doctor attention check details without duplicate actions" },
        @{ id = "script.summarize_wake_state_doctor_key_checks"; path = "scripts/summarize-wake-state.ps1"; pattern = "keyCheckIds[\s\S]*workflow\.runner[\s\S]*config\.health[\s\S]*upgrade\.health[\s\S]*race\.env[\s\S]*artifacts\.local_cleanup[\s\S]*key_checks"; message = "wake state summary preserves key local maintenance Doctor checks" },
        @{ id = "script.summarize_wake_state_doctor_check_index"; path = "scripts/summarize-wake-state.ps1"; pattern = '(?s)(?=.*checksById = @\{\})(?=.*foreach \(\$check in \$checks\))(?=.*checksById\[\$checkId\] = \$check)(?=.*foreach \(\$id in \$keyCheckIds\))'; message = "wake state summary indexes Doctor checks before selecting key checks" },
        @{ id = "script.summarize_wake_state_doctor_summary_source"; path = "scripts/summarize-wake-state.ps1"; pattern = '(?s)(?=.*DoctorSummaryPath)(?=.*Test-DoctorSummaryFresh)(?=.*LastWriteTimeUtc)(?=.*Read-DoctorJsonSource)(?=.*DoctorSummaryPath)(?=.*DoctorPath)(?=.*keySource)(?=.*attentionSource)(?=.*slowSource)'; message = "wake state summary prefers a fresh compact Doctor summary sidecar before falling back to the full Doctor report" },
        @{ id = "script.summarize_wake_state_doctor_health_reports"; path = "scripts/summarize-wake-state.ps1"; pattern = "ConvertTo-DoctorHealthReports[\s\S]*reuse_window_seconds[\s\S]*source[\s\S]*age_seconds[\s\S]*health_reports"; message = "wake state summary preserves structured Doctor health report reuse status" },
        @{ id = "script.summarize_wake_state_race_next_actions"; path = "scripts/summarize-wake-state.ps1"; pattern = "ConvertTo-DoctorHealthReports[\s\S]*next_actions[\s\S]*raceNextAction[\s\S]*check-race-env"; message = "wake state summary carries race environment remediation actions into recommended actions" },
        @{ id = "script.wake_state_race_run_visibility"; path = "scripts/summarize-wake-state.ps1"; pattern = '(?s)(?=.*ConvertTo-RaceRunSummary)(?=.*race_run)(?=.*last_race_run)(?=.*recorded_at)(?=.*stores_full_output)(?=.*packages)'; message = "wake state summary exposes current race_run and preserved last_race_run execution status from Doctor health reports" },
        @{ id = "script.show_wake_state_race_run_visibility"; path = "scripts/show-wake-state.ps1"; pattern = '(?s)(?=.*race_run: executed=\{0\} status=\{1\} exit_code=\{2\} duration_ms=\{3\} stores_full_output=\{4\})(?=.*last_race_run: executed=\{0\} status=\{1\} exit_code=\{2\} duration_ms=\{3\} recorded_at=\{4\} stores_full_output=\{5\})'; message = "wake state display prints current race_run and preserved last_race_run status" },
        @{ id = "script.summarize_wake_state_doctor_slow_checks"; path = "scripts/summarize-wake-state.ps1"; pattern = "slow_checks[\s\S]*Sort-Object[\s\S]*duration_ms[\s\S]*elapsed_ms[\s\S]*slow_checks"; message = "wake state summary preserves slow Doctor check summaries" },
        @{ id = "script.summarize_wake_state_regression_summary"; path = "scripts/summarize-wake-state.ps1"; pattern = "RegressionPath[\s\S]*Get-RegressionSummary[\s\S]*skip_repo_map_generation[\s\S]*trust_fresh_repo_map[\s\S]*regression_review[\s\S]*slow_checks"; message = "wake state summary includes latest Agent regression status, repo-map trust mode, and slow checks" },
        @{ id = "script.summarize_wake_state_regression_summary_source"; path = "scripts/summarize-wake-state.ps1"; pattern = '(?s)(?=.*RegressionSummaryPath)(?=.*Test-RegressionSummaryFresh)(?=.*LastWriteTimeUtc)(?=.*Read-RegressionJsonSource)(?=.*RegressionSummaryPath)(?=.*RegressionPath)'; message = "wake state summary prefers a fresh compact Agent regression summary sidecar before falling back to the full report" },
        @{ id = "script.summarize_wake_state_regression_pass_skips_attention_scan"; path = "scripts/summarize-wake-state.ps1"; pattern = '(?s)(?=.*shouldScanRegressionChecks)(?=.*status -notmatch ''\^\(pass\|missing\)\$'')(?=.*attentionSource)(?=.*if \(\$shouldScanRegressionChecks -and \$attentionSource\.Count -eq 0\))(?=.*Get-PropertyValue \$data "checks")(?=.*slow_checks)'; message = "wake state summary skips full regression check scans when a pass report or compact summary already has enough detail" },
        @{ id = "script.summarize_wake_state_recommended_actions"; path = "scripts/summarize-wake-state.ps1"; pattern = "(?s)(?=.*Get-RecommendedActions)(?=.*review-agent-worktrees)(?=.*review-validated-worktree-decision-group)(?=.*review-worktree-decision-group)(?=.*validate-worktree-decision-group)(?=.*review-pending-worktree-decision-group)(?=.*Latest worktree review decision should be validated before applying)(?=.*confirm-worktree-discard)(?=.*refresh-worktree-review)(?=.*doctor_review)(?=.*review-working-tree)(?=.*race\.env)(?=.*check-race-env)(?=.*regression_review)(?=.*run-full-agent-regression)(?=.*workflow_failed)(?=.*subject_workflow_failed)(?=.*validation_failed)(?=.*source_missing)"; message = "wake state summary maps findings and worktree decisions to status-aware local recovery actions" },
        @{ id = "script.summarize_wake_state_no_secret_output"; path = "scripts/summarize-wake-state.ps1"; pattern = 'stores_secret_value = \$false[\s\S]*stores_full_output  = \$false[\s\S]*stores_diff_content = \$false'; message = "wake state summary does not store full output, diff content, or secret values" },
        @{ id = "script.summarize_wake_state_secret_redaction"; path = "scripts/summarize-wake-state.ps1"; pattern = 'ConvertTo-SafeText[\s\S]*sk-\[redacted\][\s\S]*github_pat_\[redacted\][\s\S]*ya29\.\[redacted\][\s\S]*xox\[redacted\]'; message = "wake state summary redacts common bare token shapes" },
        @{ id = "script.summarize_wake_state_path_error_redaction"; path = "scripts/summarize-wake-state.ps1"; pattern = 'must stay inside repository: \$\(ConvertTo-SafeText \$Path\)[\s\S]*wake summaries: \$\(ConvertTo-SafeText \$relative\)[\s\S]*safeRelative = ConvertTo-SafeText \$relative[\s\S]*Path = \$safeRelative[\s\S]*output_path\s+=\s+ConvertTo-SafeText \(Get-RelativeRepoPath \$outputAbsolute\)'; message = "wake state summary path errors and retained paths redact token-shaped values" },
        @{ id = "script.show_wake_state_readonly"; path = "scripts/show-wake-state.ps1"; pattern = "InputPath[\s\S]*Assert-GitIgnored[\s\S]*ConvertTo-WakeSummary[\s\S]*Write-WakeSummary[\s\S]*worktree[\s\S]*agent-reviews[\s\S]*agent-regression[\s\S]*subject-workflow[\s\S]*recommended-actions"; message = "wake state display reads ignored wake JSON and prints recommended actions" },
        @{ id = "script.show_wake_state_utf8_json"; path = "scripts/show-wake-state.ps1"; pattern = 'Read-Utf8JsonFile[\s\S]*File\]::ReadAllText[\s\S]*Text\.Encoding\]::UTF8[\s\S]*ConvertFrom-Json[\s\S]*wake = Read-Utf8JsonFile'; message = "wake state display reads local UTF-8 JSON through a direct file read helper" },
        @{ id = "script.show_wake_state_utf8_console_output"; path = "scripts/show-wake-state.ps1"; pattern = "Invoke-WithUtf8ConsoleOutput[\s\S]*Console\]::OutputEncoding[\s\S]*OutputEncoding[\s\S]*ConvertTo-Json[\s\S]*Write-WakeSummary"; message = "wake state display writes UTF-8 console output for Chinese local summaries" },
        @{ id = "script.show_wake_state_duration"; path = "scripts/show-wake-state.ps1"; pattern = "duration_ms[\s\S]*wake-state:\{0\} failure=\{1\} duration_ms=\{2\}"; message = "wake state display prints wake summary generation duration" },
        @{ id = "script.show_wake_state_phase_timings"; path = "scripts/show-wake-state.ps1"; pattern = "ConvertTo-PhaseTimingSummary[\s\S]*phase_timings[\s\S]*source_read_timings[\s\S]*summary_build_timings[\s\S]*wake-state-phases[\s\S]*wake-state-source-read[\s\S]*wake-state-summary-build"; message = "wake state display prints wake summary phase timings and detailed source/build timings" },
        @{ id = "script.show_wake_state_action_context"; path = "scripts/show-wake-state.ps1"; pattern = "recommended-actions \(\{0\}\)[\s\S]*action\.reason[\s\S]*action\.command"; message = "wake state display prints recommended action count and reason" },
        @{ id = "script.show_wake_state_latest_tools"; path = "scripts/show-wake-state.ps1"; pattern = "latestToolSummary[\s\S]*latest-tools"; message = "wake state display prints latest change tool summary" },
        @{ id = "script.show_wake_state_recent_changes"; path = "scripts/show-wake-state.ps1"; pattern = "ConvertTo-ChangeDisplaySummary[\s\S]*recent_changes[\s\S]*recent-changes"; message = "wake state display prints recent AI change summaries" },
        @{ id = "script.show_wake_state_health_report_actions"; path = "scripts/show-wake-state.ps1"; pattern = "ConvertTo-DoctorHealthReportsSummary[\s\S]*next_actions[\s\S]*doctor-health-reports[\s\S]*action:"; message = "wake state display prints local health report hints and actions" },
        @{ id = "script.show_wake_state_changed_source"; path = "scripts/show-wake-state.ps1"; pattern = 'changed_files_source[\s\S]*source=\{4\}'; message = "wake state display prints latest changed files source" },
        @{ id = "script.show_wake_state_worktree_summary"; path = "scripts/show-wake-state.ps1"; pattern = "(?s)(?=.*ConvertTo-CountSummary)(?=.*area_counts)(?=.*status_counts)(?=.*review_plan)(?=.*review_decision)(?=.*review_decision_history)(?=.*review_decision_coverage)(?=.*review_groups)(?=.*worktree-review-plan)(?=.*worktree-review-decision)(?=.*worktree-review-diff)(?=.*worktree-review-decisions)(?=.*worktree-review-coverage)(?=.*worktree-review-next-pending)(?=.*worktree-files)(?=.*worktree-groups)"; message = "wake state display prints structured worktree summary, review plan, decision history, decision coverage, diff command, and review groups" },
        @{ id = "script.show_wake_state_agent_reviews"; path = "scripts/show-wake-state.ps1"; pattern = "(?s)(?=.*agentReviews)(?=.*agent_reviews)(?=.*agent-reviews:)(?=.*agent-review-items)(?=.*worktree_exists)(?=.*review_status)(?=.*review_action)"; message = "wake state display prints structured subagent review queue summary" },
        @{ id = "script.show_wake_state_review_decision_commands"; path = "scripts/show-wake-state.ps1"; pattern = 'ConvertTo-DecisionCommandSummary[\s\S]*decision_commands[\s\S]*record_command[\s\S]*worktree-review-review[\s\S]*worktree-review-diff[\s\S]*worktree-review-validate[\s\S]*worktree-review-record'; message = "wake state display prints review, diff, validation, and current decision recorder commands" },
        @{ id = "script.show_wake_state_workflow_steps"; path = "scripts/show-wake-state.ps1"; pattern = "ConvertTo-StepSummary[\s\S]*failed_steps[\s\S]*slow_steps[\s\S]*workflow-slowest[\s\S]*subject-workflow-slowest"; message = "wake state display prints workflow step counts, failed steps, and slowest steps" },
        @{ id = "script.show_wake_state_doctor_key_checks"; path = "scripts/show-wake-state.ps1"; pattern = "doctorKeyChecks[\s\S]*key_checks[\s\S]*doctor-key-checks"; message = "wake state display prints key local maintenance Doctor checks" },
        @{ id = "script.show_wake_state_doctor_health_reports"; path = "scripts/show-wake-state.ps1"; pattern = "ConvertTo-DoctorHealthReportsSummary[\s\S]*health_reports[\s\S]*doctor-health-reports[\s\S]*reuse_window_seconds[\s\S]*source=\{2\}"; message = "wake state display prints structured Doctor health report reuse status" },
        @{ id = "script.show_wake_state_doctor_slowest"; path = "scripts/show-wake-state.ps1"; pattern = "ConvertTo-DoctorCheckSummary[\s\S]*doctor-slowest[\s\S]*duration_ms[\s\S]*elapsed_ms"; message = "wake state display prints slow Doctor checks" },
        @{ id = "script.show_wake_state_regression_slowest"; path = "scripts/show-wake-state.ps1"; pattern = "regressionSlowChecks[\s\S]*agent-regression-slowest[\s\S]*duration_ms[\s\S]*elapsed_ms[\s\S]*check\.detail[\s\S]*detail="; message = "wake state display prints slow Agent regression checks with detail text" },
        @{ id = "script.show_wake_state_regression_slow_detail_filter"; path = "scripts/show-wake-state.ps1"; pattern = "Format-SlowCheckDetail[\s\S]*Contains\('\[\\s\\S\]'\)[\s\S]*agent-regression-slowest"; message = "wake state display hides regex marker details from slow Agent regression checks" },
        @{ id = "script.show_wake_state_regression_trust_repo_map"; path = "scripts/show-wake-state.ps1"; pattern = "trust_fresh_repo_map[\s\S]*agent-regression:[\s\S]*trust_repo_map"; message = "wake state display prints whether latest Agent regression trusted a fresh repo map" },
        @{ id = "script.show_wake_state_finding_details"; path = "scripts/show-wake-state.ps1"; pattern = 'finding\.detail[\s\S]*message = \$message \+ " - " \+ \[string\]\$finding\.detail'; message = "wake state display prints finding detail text" },
        @{ id = "script.show_wake_state_no_secret_output"; path = "scripts/show-wake-state.ps1"; pattern = "ConvertTo-SafeText[\s\S]*redacted[\s\S]*Bearer \[redacted\]"; message = "wake state display redacts sensitive-looking values" },
        @{ id = "script.show_wake_state_secret_redaction"; path = "scripts/show-wake-state.ps1"; pattern = 'ConvertTo-SafeText[\s\S]*sk-\[redacted\][\s\S]*github_pat_\[redacted\][\s\S]*ya29\.\[redacted\][\s\S]*xox\[redacted\]'; message = "wake state display redacts common bare token shapes" },
        @{ id = "script.show_wake_state_single_line_safe_text"; path = "scripts/show-wake-state.ps1"; pattern = 'ConvertTo-SafeText[\s\S]*safe = \$safe -replace[\s\S]*\|[\s\S]*\[ \\t\]\{2,\}'; message = "wake state display collapses retained detail text to one line" },
        @{ id = "script.show_wake_state_review_decision_failure"; path = "scripts/show-wake-state.ps1"; pattern = 'review_decision[\s\S]*failure_category[\s\S]*worktree-review-decision: status=\{0\} failure=\{1\}[\s\S]*worktree-review-error'; message = "wake state display shows worktree review decision failure status and redacted error" },
        @{ id = "script.show_wake_state_path_error_redaction"; path = "scripts/show-wake-state.ps1"; pattern = 'must stay inside repository: \$\(ConvertTo-SafeText \$Path\)[\s\S]*reading wake state: \$\(ConvertTo-SafeText \$relative\)[\s\S]*Wake state file is missing: \$\(ConvertTo-SafeText \(Get-RelativeRepoPath \$inputAbsolute\)\)[\s\S]*Unsupported wake state schema_version: \$\(ConvertTo-SafeText \(\[string\]\$wake\.schema_version\)\)'; message = "wake state display path and schema errors redact token-shaped values" },
        @{ id = "script.check_local_config_report"; path = "scripts/check-local-config.ps1"; pattern = 'providerEnvNames[\s\S]*privateConfigPaths[\s\S]*stores_secret_value\s*=\s*\$false[\s\S]*reads_private_config_content\s*=\s*\$false'; message = "local config health reports status without storing secrets or reading private config contents" },
        @{ id = "script.check_local_config_batched_ignore"; path = "scripts/check-local-config.ps1"; pattern = '(?s)(?=.*New-GitIgnoreMap)(?=.*ProcessStartInfo)(?=.*check-ignore --stdin)(?=.*StandardInput\.NewLine = "`n")(?=.*ConvertFrom-GitCheckIgnoreOutputPath)(?=.*Test-GitIgnoredCached)(?=.*privateConfigPaths \+ @\(\$outputRelativePath\))(?=.*reads_private_config_content\s*=\s*\$false)'; message = "local config health batches git ignore checks without reading private config contents" },
        @{ id = "script.check_local_config_secret_redaction"; path = "scripts/check-local-config.ps1"; pattern = '(?s)(?=.*ConvertTo-SafeText)(?=.*sk-\[redacted\])(?=.*github_pat_\[redacted\])(?=.*message\s*=\s*ConvertTo-SafeText \$Message)(?=.*detail\s*=\s*ConvertTo-SafeText \$Detail)(?=.*local-config:report.*ConvertTo-SafeText)'; message = "local config health report redacts common bare token shapes in checks and report path" },
        @{ id = "script.check_provider_models_boundary"; path = "scripts/check-provider-models.ps1"; pattern = '(?s)(?=.*Assert-SafeReportPath)(?=.*OutputPath inside repository must be ignored by git)(?=.*Join-ModelsEndpoint)(?=.*Authorization)(?=.*schema_version)(?=.*models)(?=.*sensitive_policy)(?=.*stores_secret_value\s*=\s*\$false)(?=.*stores_full_response\s*=\s*\$false)(?=.*provider-models:report)(?=.*ConvertTo-SafeText)'; message = "provider model list check writes ignored structured reports without storing secrets or full provider responses" },
        @{ id = "script.check_local_upgrade_report"; path = "scripts/check-local-upgrade.ps1"; pattern = 'go\.mod[\s\S]*package-lock\.json[\s\S]*stores_secret_value\s*=\s*\$false[\s\S]*mutates_dependencies\s*=\s*\$false'; message = "local upgrade health reports versions without storing secrets or mutating dependencies" },
        @{ id = "script.check_local_upgrade_secret_redaction"; path = "scripts/check-local-upgrade.ps1"; pattern = '(?s)(?=.*ConvertTo-SafeText)(?=.*sk-\[redacted\])(?=.*github_pat_\[redacted\])(?=.*output\s*=\s*ConvertTo-SafeText)(?=.*local-upgrade:report.*ConvertTo-SafeText)'; message = "local upgrade health report redacts common bare token shapes in command output and report path" },
        @{ id = "script.check_local_upgrade_missing_node_lockfile_parse"; path = "scripts/check-local-upgrade.ps1"; pattern = 'Invoke-TextCommand[\s\S]*catch[\s\S]*\$nodeAvailable = Test-CommandAvailable "node"[\s\S]*if \(-not \$nodeAvailable\)[\s\S]*package-lock was not parsed because node is not available on PATH'; message = "local upgrade health reports missing Node as structured lockfile parse review" },
        @{ id = "script.race_env_combined_requirements"; path = "scripts/check-go-race-env.ps1"; pattern = "compiler_available[\s\S]*missingReasons[\s\S]*CGO_ENABLED[\s\S]*C compiler[\s\S]*Go race detector requires cgo and a C compiler"; message = "race environment check reports cgo and compiler readiness together" },
        @{ id = "script.race_env_next_actions"; path = "scripts/check-go-race-env.ps1"; pattern = "next_actions[\s\S]*enable-cgo[\s\S]*prepend-gcc-path[\s\S]*install-gcc-toolchain[\s\S]*rerun-race-check"; message = "race environment check writes structured local remediation actions" },
        @{ id = "script.race_env_disk_space"; path = "scripts/check-go-race-env.ps1"; pattern = "Get-DiskSpaceReport[\s\S]*disk_space[\s\S]*install_footprint[\s\S]*stores_full_paths[\s\S]*race-env:disk[\s\S]*free-disk-for-gcc"; message = "race environment check reports disk space and install footprint before toolchain installation" },
        @{ id = "script.race_env_secret_redaction"; path = "scripts/check-go-race-env.ps1"; pattern = '(?s)(?=.*ConvertTo-SafeText)(?=.*sk-\[redacted\])(?=.*github_pat_\[redacted\])(?=.*packages\s*=\s*@\(\$Packages \| ForEach-Object \{ ConvertTo-SafeText)(?=.*command\s*=\s*ConvertTo-SafeText)'; message = "race environment report redacts common bare token shapes in packages and command text" },
        @{ id = "script.race_env_default_report_path"; path = "scripts/check-go-race-env.ps1"; pattern = '\[string\]\$OutputPath\s*=\s*"\.alaric/race/latest\.json"[\s\S]*Assert-SafeReportPath[\s\S]*race_run[\s\S]*last_race_run'; message = "race environment check writes the ignored structured report by default so direct recommended commands are replayable" },
        @{ id = "script.race_env_run_result_report"; path = "scripts/check-go-race-env.ps1"; pattern = '(?s)(?=.*race_run)(?=.*last_race_run)(?=.*Get-PreviousLastRaceRun)(?=.*\$raceWatch)(?=.*go test -count=1 -race @Packages)(?=.*\$raceExitCode = \$LASTEXITCODE)(?=.*stores_full_output = \$false)(?=.*race-env:run)'; message = "race environment report records current race test execution result and preserves the last executed race run without storing full output" },
        @{ id = "script.local_workflow_runner"; path = "scripts/run-local-workflow.ps1"; pattern = "PlanOnly[\s\S]*Json[\s\S]*ChangedFiles[\s\S]*Expand-ChangedFilesFromTrailingArgs[\s\S]*ReportPath[\s\S]*agent-context[\s\S]*change-gate[\s\S]*security-boundary[\s\S]*maintenance-health[\s\S]*race-check[\s\S]*check-go-race-env\.ps1[\s\S]*\.alaric/race/latest\.json[\s\S]*performance-baseline[\s\S]*worktree-review[\s\S]*summarize-worktree-changes\.ps1[\s\S]*\.alaric/worktree/latest\.json[\s\S]*export-worktree-review-plan\.ps1[\s\S]*review-plan\.json[\s\S]*wake-summary[\s\S]*export-agent-review-summary\.ps1[\s\S]*\.alaric/agent-reviews/latest\.json[\s\S]*personal-doctor\.ps1[\s\S]*\.alaric/doctor/latest\.json[\s\S]*New-WorkflowCatalog[\s\S]*Write-SubjectWorkflowReport[\s\S]*summarize-wake-state\.ps1[\s\S]*\.alaric/wake/latest\.json[\s\S]*Invoke-WorkflowStep"; message = "local workflow runner exposes fixed local workflows, JSON catalog, race check, worktree review plan, wake agent review summary, wake health, wake overview, subject workflow, and multi-file ChangedFiles parsing" },
        @{ id = "script.local_workflow_agent_context_trust_repo_map"; path = "scripts/run-local-workflow.ps1"; pattern = '(?s)(?=.*agent-context)(?=.*Update repo map and context pack)(?=.*Run agent regression)(?=.*scripts\\agent-regression-check\.ps1)(?=.*-Quiet)(?=.*-TrustFreshRepoMap)'; message = "agent-context workflow lets quiet regression reuse the repo map refreshed in the previous step" },
        @{ id = "script.local_workflow_race_check"; path = "scripts/run-local-workflow.ps1"; pattern = "race-check[\s\S]*check-go-race-env\.ps1[\s\S]*-Run[\s\S]*-OutputPath[\s\S]*\.alaric/race/latest\.json"; message = "race-check workflow runs or skips Go race tests through the structured race environment report" },
        @{ id = "script.local_workflow_list_json_catalog"; path = "scripts/run-local-workflow.ps1"; pattern = 'New-WorkflowCatalog[\s\S]*schema_version[\s\S]*workflow_count[\s\S]*run_command[\s\S]*plan_command[\s\S]*steps[\s\S]*sensitive_policy[\s\S]*Write-WorkflowList \$workflows \(\[bool\]\$Json\)'; message = "local workflow runner exposes a read-only JSON catalog with run and PlanOnly commands" },
        @{ id = "script.local_workflow_wake_exports_review_plan"; path = "scripts/run-local-workflow.ps1"; pattern = "wake-summary[\s\S]*Generate worktree change summary[\s\S]*Export worktree review plan[\s\S]*export-worktree-review-plan\.ps1[\s\S]*review-plan\.json[\s\S]*Export agent review summary[\s\S]*export-agent-review-summary\.ps1[\s\S]*Generate Doctor latest report"; message = "wake-summary exports the local worktree review plan and agent review summary before Doctor and wake overview" },
        @{ id = "script.local_workflow_wake_inline_agent_review_unavailable"; path = "scripts/run-local-workflow.ps1"; pattern = '(?s)(?=.*Try-WriteAgentReviewUnavailableReport)(?=.*Get-AgentReviewSummaryStepOptions)(?=.*Get-LoopbackStatusUri)(?=.*Test-LoopbackPortOpen)(?=.*Write-AgentReviewUnavailableReport)(?=.*status\s+=\s+"skipped")(?=.*failure_category\s+=\s+"server_unavailable")(?=.*agent-review-summary:ok status=skipped failure=server_unavailable)'; message = "wake-summary writes the skipped agent review summary inline when the local web status port is not listening" },
        @{ id = "script.local_workflow_agent_review_fast_port_check"; path = "scripts/run-local-workflow.ps1"; pattern = '(?s)(?=.*Test-LoopbackPortOpen)(?=.*IPGlobalProperties)(?=.*GetActiveTcpListeners)(?=.*IPAddress\]::IsLoopback)(?=.*TcpClient)(?=.*TimeoutMilliseconds)'; message = "wake-summary checks local web agent review port through active listeners before bounded TCP fallback" },
        @{ id = "script.local_workflow_utf8_json_read"; path = "scripts/run-local-workflow.ps1"; pattern = '(?s)(?=.*Read-WorkflowJsonFile)(?=.*File\]::ReadAllText)(?=.*Text\.Encoding\]::UTF8)(?=.*ConvertFrom-Json)(?=.*summaryReport = Read-WorkflowJsonFile \$summaryAbsolute)(?=.*plan = Read-WorkflowJsonFile \$outputAbsolute)'; message = "local workflow cache-hit JSON reads use direct UTF-8 file reads instead of Get-Content pipelines" },
        @{ id = "script.local_workflow_ai_change_inputs_covered"; path = "scripts/run-local-workflow.ps1"; pattern = '(?s)(?=.*Test-WorkflowAiChangeInputsCoveredBySummary)(?=.*Directory\]::Exists)(?=.*File\]::Exists)(?=.*FileInfo\]::new)(?=.*Directory\]::EnumerateDirectories)(?=.*Directory\]::EnumerateFiles)(?=.*LastWriteTimeUtc -gt \$summaryWriteTimeUtc)(?=.*latest-summary\.json)(?=.*Test-WorkflowFreshSummaryReport)'; message = "local workflow runner checks AI change cache freshness by ensuring no input directory or JSON record is newer than the compact summary sidecar" },
        @{ id = "script.local_workflow_ai_change_cache_inline"; path = "scripts/run-local-workflow.ps1"; pattern = '(?s)(?=.*Try-ReuseAiChangeSummaryReport)(?=.*latest-summary\.json)(?=.*Test-WorkflowFreshSummaryReport)(?=.*Test-WorkflowAiChangeInputsCoveredBySummary \$inputAbsolute \$outputAbsolute \$summaryAbsolute)(?=.*Test-WorkflowAiChangeSummarySidecarCacheHit \$summaryReport \$inputRelative \$summaryRelative \$outputRelative \$limit)(?=.*record_index_omitted)(?=.*stores_full_record_index)(?=.*ai-change-summary:ok records=\$\(\$summaryReport\.total_records\).*summary=\$\(\$summaryReport\.output_path\).*cache=reused)(?=.*Try-HandleInlineWorkflowStep)'; message = "local workflow runner reuses valid AI change summary cache hits inline from the compact sidecar without parsing or recomputing the full record index report" },
        @{ id = "script.local_workflow_report_path_cache"; path = "scripts/run-local-workflow.ps1"; pattern = '(?s)(?=.*RepoRootFullPath)(?=.*RepoRootPrefix)(?=.*GitIgnoreCache)(?=.*GitIgnoreVerifiedFalse)(?=.*Test-WorkflowGitIgnored)(?=.*git check-ignore -q -- \$normalized)(?=.*Assert-SafeReportPath)(?=.*Test-WorkflowGitIgnored \$relative)'; message = "local workflow runner caches repo-relative path and git-ignore checks for repeated local report paths" },
        @{ id = "script.local_workflow_worktree_fast_metadata"; path = "scripts/run-local-workflow.ps1"; pattern = '(?s)(?=.*Get-WorkflowPathStateLine)(?=.*Test-WorkflowWorktreeStateCoveredByReport)(?=.*File\]::Exists)(?=.*FileInfo\]::new)(?=.*Directory\]::Exists)(?=.*DirectoryInfo\]::new)(?=.*status-path-length-mtime-index-v1)'; message = "local workflow worktree cache checks read changed path metadata through direct .NET file APIs" },
        @{ id = "script.local_workflow_cache_report_fast_metadata"; path = "scripts/run-local-workflow.ps1"; pattern = '(?s)(?=.*Try-ReuseWorktreeSummaryReport)(?=.*Try-ReuseWorktreeReviewPlanReport)(?=.*Try-ReuseAiChangeSummaryReport)(?=.*Try-ReuseDoctorReport)(?=.*File\]::Exists\(\$outputAbsolute\))(?=.*File\]::Exists\(\$summaryAbsolute\))(?=.*File\]::Exists\(\$MarkdownAbsolute\))(?=.*File\]::Exists\(\$SummaryFullPath\))'; message = "local workflow cache-hit report checks use direct .NET file existence APIs" },
        @{ id = "script.local_workflow_worktree_cache_inline"; path = "scripts/run-local-workflow.ps1"; pattern = '(?s)(?=.*Try-ReuseWorktreeSummaryReport)(?=.*Get-WorkflowSummaryReportPath)(?=.*Test-WorkflowFreshSummaryReport)(?=.*Test-WorkflowWorktreeStateCoveredByReport)(?=.*Test-WorkflowWorktreeSummarySidecarCacheHit)(?=.*SummaryReport\.duration_ms)(?=.*SummaryReport\.phase_timings)(?=.*summaryReport = Read-WorkflowJsonFile \$summaryAbsolute)(?=.*worktree-summary:ok status=.*summary=.*cache=reused)(?=.*Try-ReuseWorktreeReviewPlanReport)(?=.*Test-WorkflowReviewPlanCacheHit)(?=.*worktree-review-plan:ok status=.*cache=reused)(?=.*Try-HandleInlineWorkflowStep)'; message = "local workflow runner reuses valid worktree summary cache hits inline from the compact sidecar before falling back to child scripts" },
        @{ id = "script.local_workflow_doctor_cache_inline"; path = "scripts/run-local-workflow.ps1"; pattern = '(?s)(?=.*Try-ReuseDoctorReport)(?=.*Get-WorkflowDoctorStateFingerprint)(?=.*Get-WorkflowSummaryReportPath)(?=.*Test-WorkflowFreshSummaryReport)(?=.*Test-WorkflowDoctorSummaryCacheHit)(?=.*ExpectedReuseHealthReportsSeconds)(?=.*health_reports\.reuse_window_seconds)(?=.*summaryReport = Read-WorkflowJsonFile \$summaryAbsolute)(?=.*doctor_state_fingerprint)(?=.*personal-doctor:report.*summary=.*cache=reused)(?=.*Try-HandleInlineWorkflowStep)'; message = "local workflow runner reuses fresh Doctor reports from the compact summary sidecar only when Doctor state and requested health report reuse window match" },
        @{ id = "script.local_workflow_doctor_fast_metadata"; path = "scripts/run-local-workflow.ps1"; pattern = '(?s)(?=.*Get-WorkflowCommandIdentityFingerprint)(?=.*Test-WorkflowFreshReport)(?=.*Test-WorkflowFreshSummaryReport)(?=.*Get-WorkflowDoctorStateFingerprint)(?=.*File\]::Exists)(?=.*FileInfo\]::new)(?=.*doctor-state-v1)'; message = "local workflow Doctor cache checks read report and command metadata through direct .NET file APIs" },
        @{ id = "script.local_workflow_doctor_cached_command_resolution"; path = "scripts/run-local-workflow.ps1"; pattern = '(?s)(?=.*WorkflowCommandInfoCache)(?=.*Get-WorkflowCommandInfo)(?=.*Get-Command \$Name -ErrorAction SilentlyContinue)(?=.*Select-Object -First 1)(?=.*Get-WorkflowCommandIdentityFingerprint)'; message = "local workflow Doctor fingerprint caches PowerShell command resolution for command identity checks" },
        @{ id = "script.local_workflow_doctor_git_status_single_call"; path = "scripts/run-local-workflow.ps1"; pattern = '(?s)(?=.*ConvertTo-WorkflowDoctorGitState)(?=.*git status --porcelain=v1 -b)(?=.*branch)(?=.*upstream_counts)(?=.*status_lines)(?=.*doctor-state-v1)'; message = "local workflow Doctor fingerprint derives branch, upstream, and dirty status from one porcelain git status call" },
        @{ id = "script.local_workflow_security_boundary_focused_tests"; path = "scripts/run-local-workflow.ps1"; pattern = "security-boundary[\s\S]*internal/permission[\s\S]*internal/tools[\s\S]*internal/mcp[\s\S]*TestHandleStatusIncludesPermissionAuditSummary[\s\S]*TestHandleStatusPostShellRecordsPermissionAudit[\s\S]*TestHandleStatusPostShellDeniedCommandRecordsPermissionAudit[\s\S]*TestHandleAuditExportIncludesPermissionAuditSummary[\s\S]*agent-regression-check\.ps1"; message = "security-boundary workflow runs focused permission, tool, MCP, status audit, status shell audit, and audit export tests" },
        @{ id = "script.local_workflow_wake_reuses_health_reports"; path = "scripts/run-local-workflow.ps1"; pattern = "wake-summary[\s\S]*personal-doctor\.ps1[\s\S]*ReuseHealthReportsSeconds[\s\S]*900"; message = "wake-summary reuses fresh local health reports for faster wake overview" },
        @{ id = "script.local_workflow_wake_no_duplicate_change_refresh"; path = "scripts/run-local-workflow.ps1"; pattern = "Update-WakeOverviewReport[\s\S]*summarize-wake-state\.ps1[\s\S]*-NoRefreshChangesSummary"; message = "wake-summary skips duplicate AI change summary refresh when writing the final wake overview" },
        @{ id = "script.local_workflow_wake_trusts_fresh_worktree_inputs"; path = "scripts/run-local-workflow.ps1"; pattern = '(?s)(?=.*Update-WakeOverviewReport)(?=.*Report\.status)(?=.*-NoRefreshChangesSummary)(?=.*-TrustFreshWorktreeInputs)'; message = "wake-summary trusts freshly refreshed worktree inputs only after a passing workflow report" },
        @{ id = "script.local_workflow_report"; path = "scripts/run-local-workflow.ps1"; pattern = '(?s)(?=.*Assert-SafeReportPath)(?=.*Test-WorkflowGitIgnored)(?=.*git check-ignore)(?=.*Write-WorkflowReport)(?=.*ConvertTo-Json -Depth 8)(?=.*Write-SubjectWorkflowReport)(?=.*\.alaric/workflows/latest-subject\.json)(?=.*stores_secret_value = \$false)(?=.*stores_full_output  = \$false)'; message = "local workflow runner writes ignored structured reports without full output or secret values" },
        @{ id = "script.local_workflow_unknown_report"; path = "scripts/run-local-workflow.ps1"; pattern = 'Write-UnknownWorkflowReport[\s\S]*Unknown local workflow[\s\S]*failure_category\s+=\s+"validation_failed"[\s\S]*available_workflows[\s\S]*Write-WorkflowReport[\s\S]*if \(-not \$workflows\.Contains\(\$Name\)\)[\s\S]*Write-UnknownWorkflowReport'; message = "local workflow runner writes a redacted failed report for unknown workflow names" },
        @{ id = "script.local_workflow_report_secret_redaction"; path = "scripts/run-local-workflow.ps1"; pattern = 'ConvertTo-SafeReportText[\s\S]*sk-\[redacted\][\s\S]*github_pat_\[redacted\][\s\S]*Format-SafeWorkflowCommand[\s\S]*MaxLength 0[\s\S]*changed_files\s+=\s+@\(\$ChangedFiles \| ForEach-Object \{ ConvertTo-SafeReportText'; message = "local workflow report and displayed commands redact common bare token shapes without truncating copyable commands" },
        @{ id = "script.local_workflow_report_path_redaction"; path = "scripts/run-local-workflow.ps1"; pattern = 'ReportPath must stay inside repository: \$\(ConvertTo-SafeReportText \$Path 0\)[\s\S]*ReportPath inside repository must be ignored by git: \$\(ConvertTo-SafeReportText \$relative 0\)[\s\S]*local-workflow:report "\s*\+\s*\(ConvertTo-SafeReportText'; message = "local workflow report path validation and display redact token-shaped paths" },
        @{ id = "script.local_workflow_input_error_redaction"; path = "scripts/run-local-workflow.ps1"; pattern = '(?s)(?=.*Format-SafeValueList)(?=.*Unknown argument\(s\): \$\(Format-SafeValueList \$fileFlags\))(?=.*Unexpected positional argument\(s\): \$\(Format-SafeValueList \$extra\))(?=.*Unknown local workflow: \{0\}" -f \(ConvertTo-SafeReportText \$Name 0\))'; message = "local workflow user-input errors redact token-shaped values" },
        @{ id = "script.local_workflow_command_quoting"; path = "scripts/run-local-workflow.ps1"; pattern = 'Format-WorkflowCommandArgument[\s\S]*\$Value -replace[\s\S]*Format-WorkflowCommand[\s\S]*Format-WorkflowCommandArgument'; message = "local workflow runner quotes generated command arguments" },
        @{ id = "script.local_workflow_subject_skips_planonly"; path = "scripts/run-local-workflow.ps1"; pattern = 'Write-SubjectWorkflowReport[\s\S]*Report\.plan_only[\s\S]*return[\s\S]*nonSubjectWorkflows[\s\S]*agent-context[\s\S]*change-gate[\s\S]*quick-check[\s\S]*maintenance-health[\s\S]*wake-summary[\s\S]*worktree-review[\s\S]*latest-subject\.json'; message = "local subject workflow report keeps actual runs and skips PlanOnly, validation, wake summary, and worktree review maintenance refreshes" },
        @{ id = "script.local_workflow_post_report_failure"; path = "scripts/run-local-workflow.ps1"; pattern = 'reportWritten[\s\S]*Update-WakeOverviewReport[\s\S]*\$report\.status = "fail"[\s\S]*Write-WorkflowReport \$report \$ReportPath'; message = "local workflow runner rewrites report as failed when post-report wake overview fails" },
        @{ id = "script.perf_baseline_output_boundary"; path = "scripts/perf-baseline.ps1"; pattern = 'ValidateOutputPathOnly[\s\S]*Assert-SafeOutputPath[\s\S]*OutputPath inside repository must be ignored by git[\s\S]*perf-baseline:output-path-ok[\s\S]*schema_version[\s\S]*benchmark_count[\s\S]*sensitive_policy[\s\S]*stores_secret_value = \$false[\s\S]*stores_full_output\s+=\s+\$false[\s\S]*perf-baseline:json[\s\S]*ConvertTo-SafeText'; message = "performance baseline validates output paths cheaply and writes ignored structured output with sensitive policy and redacted report path" },
        @{ id = "script.perf_baseline_comparison"; path = "scripts/perf-baseline.ps1"; pattern = 'ComparePath[\s\S]*RegressionThresholdPercent[\s\S]*New-PerfComparison[\s\S]*regressions[\s\S]*improvements[\s\S]*performance_regression[\s\S]*perf-baseline:comparison'; message = "performance baseline compares the latest ignored report against a previous local report and classifies regressions as review" },
        @{ id = "script.perf_baseline_median_aggregation"; path = "scripts/perf-baseline.ps1"; pattern = '(?s)(?=.*benchmarkSamples)(?=.*Get-MedianNumber)(?=.*New-AggregatedBenchmarkRecords)(?=.*sample_count)(?=.*benchmark_sample_count)(?=.*benchmark_aggregation)(?=.*median_by_package_and_name)'; message = "performance baseline aggregates repeated benchmark samples by median before comparison" },
        @{ id = "script.perf_baseline_agent_worktree_packages"; path = "scripts/perf-baseline.ps1"; pattern = '"\./internal/agent"[\s\S]*"\./internal/worktree"'; message = "performance baseline includes agent and worktree benchmark packages" },
        @{ id = "script.impact_record_ai_change_agent_regression"; path = "scripts/test-impact-plan.ps1"; pattern = "\(record-ai-change\|summarize-ai-changes\|summarize-worktree-changes\|export-worktree-review-plan\|record-worktree-review-decision\|export-agent-review-summary\|summarize-wake-state\|show-wake-state\|check-local-config\|check-provider-models\|check-local-upgrade\|check-go-race-env\|run-local-workflow\)[\s\S]*scripts\\agent-regression-check\.ps1"; message = "impact plan suggests agent regression for AI change recorder and local health changes" },
        @{ id = "script.impact_config_health_check"; path = "scripts/test-impact-plan.ps1"; pattern = "check-local-config[\s\S]*scripts\\check-local-config\.ps1[\s\S]*scripts\\personal-doctor\.ps1"; message = "impact plan suggests local config health and doctor for config changes" },
        @{ id = "script.impact_upgrade_health_check"; path = "scripts/test-impact-plan.ps1"; pattern = "check-local-upgrade[\s\S]*scripts\\check-local-upgrade\.ps1[\s\S]*scripts\\personal-doctor\.ps1"; message = "impact plan suggests local upgrade health and doctor for manifest changes" },
        @{ id = "script.impact_race_env_check"; path = "scripts/test-impact-plan.ps1"; pattern = "check-go-race-env[\s\S]*scripts\\check-go-race-env\.ps1[\s\S]*scripts\\personal-doctor\.ps1"; message = "impact plan suggests race env and doctor checks for race environment changes" },
        @{ id = "script.impact_local_workflow_agent_regression"; path = "scripts/test-impact-plan.ps1"; pattern = "run-local-workflow[\s\S]*scripts\\agent-regression-check\.ps1"; message = "impact plan suggests agent regression for local workflow runner changes" },
        @{ id = "script.impact_git_process_agent_regression"; path = "scripts/test-impact-plan.ps1"; pattern = "worktree/worktree[\s\S]*web_git_summary[\s\S]*scripts\\agent-regression-check\.ps1"; message = "impact plan suggests agent regression for git process boundary changes" },
        @{ id = "go.review_artifact_resolution_fields"; path = "internal/agent/artifact.go"; pattern = "ReviewResolvedAt[\s\S]*ReviewRemovedWorktree[\s\S]*ReviewResolution[\s\S]*NewReviewResolution"; message = "run artifacts preserve local review resolution audit fields" },
        @{ id = "go.agent_worktree_artifact_retention"; path = "internal/agent/orchestrator.go"; pattern = "artifactWorktree[\s\S]*needsCleanup = false[\s\S]*artifactWorktree = wtPath[\s\S]*Worktree:\s+artifactWorktree[\s\S]*syncArtifactWorktree[\s\S]*syncNeedsCleanup = false[\s\S]*syncArtifactWorktree = wtPath[\s\S]*Worktree:\s+syncArtifactWorktree"; message = "agent run artifacts only expose worktrees retained for local review" },
        @{ id = "go.agent_worktree_artifact_retention_tests"; path = "internal/agent/agent_test.go"; pattern = "TestSpawnSyncWithWorktreeNoMutatingToolCleansWorktreeAndDoesNotExposeReviewWorktree[\s\S]*worktree should be cleaned after no-write run[\s\S]*artifact should not expose cleaned worktree[\s\S]*expected none/none review metadata"; message = "agent worktree artifact retention is tested for no-write runs" },
        @{ id = "go.review_resolution_latest_artifact"; path = "internal/app/web_phase_handlers.go"; pattern = "latestRunArtifactFromEvents[\s\S]*appendReviewResolutionArtifact[\s\S]*ReviewStatus = status[\s\S]*ReviewRemovedWorktree[\s\S]*NewReviewResolution"; message = "local review apply/discard appends resolved artifacts and reads latest state" },
        @{ id = "go.agent_review_status_summary"; path = "internal/app/web_agent_review_status.go"; pattern = "webAgentReviewSummary[\s\S]*PendingCount[\s\S]*WorktreeExists[\s\S]*agentReviewSummary[\s\S]*latestAgentReviewArtifactStates[\s\S]*webWorkspaceSensitiveRel"; message = "status API summarizes pending local agent review worktrees without exposing sensitive file names" },
        @{ id = "go.agent_review_status_api"; path = "internal/app/web_status.go"; pattern = "AgentReviews[\s\S]*agent_reviews[\s\S]*agentReviewSummary"; message = "status API includes local agent review summary" },
        @{ id = "go.agent_review_status_test"; path = "internal/app/web_status_test.go"; pattern = "TestHandleStatusIncludesAgentReviewSummary[\s\S]*PendingCount[\s\S]*StaleCount[\s\S]*ResolvedCount[\s\S]*secret-token\.txt[\s\S]*should not expose sensitive file names[\s\S]*thread-resolved"; message = "status agent review summary tests pending, stale, sensitive file filtering, and resolved latest artifacts" },
        @{ id = "go.agent_artifact_sensitive_filter"; path = "internal/app/web_phase_handlers.go"; pattern = "safeAgentArtifactsForWeb[\s\S]*safeAgentArtifactFiles[\s\S]*safeAgentArtifactFile[\s\S]*webReviewBlockedRel"; message = "agent artifact API filters sensitive and unsafe file names before returning local review data" },
        @{ id = "go.agent_artifact_sensitive_filter_tests"; path = "internal/app/web_misc_handlers_test.go"; pattern = "TestHandleAgentArtifactFiltersSensitiveFileNames[\s\S]*safe\.go[\s\S]*secret-token\.txt[\s\S]*private\.key"; message = "agent artifact sensitive file filtering is tested" },
        @{ id = "go.review_resolved_artifact_conflict"; path = "internal/app/web_phase_handlers.go"; pattern = "handleReviewResolve[\s\S]*manual_merged[\s\S]*StatusConflict[\s\S]*review artifact already[\s\S]*reviewArtifactResolvedStatus[\s\S]*manual_merged"; message = "local review apply/discard/resolve rejects repeated operations on resolved artifacts" },
        @{ id = "go.review_resolved_artifact_conflict_tests"; path = "internal/app/web_misc_handlers_test.go"; pattern = "already-applied conflict[\s\S]*already-discarded conflict[\s\S]*already-manual-merged conflict"; message = "local review resolved artifact repeat operations are tested" },
        @{ id = "go.review_sensitive_path_boundary"; path = "internal/app/web_review_safety.go"; pattern = "webReviewPathBlockReason[\s\S]*webReviewLoadFilePair[\s\S]*webReviewBlockedRel"; message = "local review diff and apply block sensitive paths before reading content" },
        @{ id = "go.review_sensitive_path_boundary_tests"; path = "internal/app/web_misc_handlers_test.go"; pattern = "TestHandleReviewDiffBlocksSensitivePaths[\s\S]*TestHandleReviewApplyRejectsSensitivePathsBeforeApplying[\s\S]*LOCAL_ONLY"; message = "local review sensitive path boundary is tested" },
        @{ id = "go.review_git_command_boundary"; path = "internal/app/web_review_git.go"; pattern = "runWebReviewGitCommand[\s\S]*CommandContext[\s\S]*GIT_TERMINAL_PROMPT=0[\s\S]*GIT_OPTIONAL_LOCKS=0[\s\S]*WaitDelay"; message = "local review git commands are bounded and non-interactive" },
        @{ id = "go.review_git_command_boundary_usage"; path = "internal/app/web_phase_handlers.go"; pattern = "runWebReviewGitCommand\(workingDir[\s\S]*`"apply`"[\s\S]*WorktreeManager\.Remove"; message = "local review apply uses bounded git helper and removes retained worktree" },
        @{ id = "go.review_apply_no_auto_stage_tests"; path = "internal/app/web_misc_handlers_test.go"; pattern = "diff[\s\S]*--cached[\s\S]*--name-only[\s\S]*review apply should not stage accepted files"; message = "local review apply keeps accepted changes unstaged" },
        @{ id = "go.review_git_command_boundary_diff_usage"; path = "internal/app/web_review_safety.go"; pattern = "append\(\[\]string\{`"diff`"[\s\S]*runWebReviewGitCommand\(worktree"; message = "local review diff uses bounded git helper" },
        @{ id = "go.review_new_file_patch_semantics"; path = "internal/app/web_review_safety.go"; pattern = "webReviewAppendNewFilePatch[\s\S]*e69de29[\s\S]*No newline at end of file"; message = "local review new-file patch preserves empty files and missing trailing newlines" },
        @{ id = "go.review_new_file_patch_semantics_tests"; path = "internal/app/web_review_git_test.go"; pattern = "TestWebReviewAppendNewFilePatchPreservesEmptyAndNoTrailingNewline[\s\S]*runWebReviewGitCommand[\s\S]*empty file should remain empty[\s\S]*without trailing newline"; message = "local review new-file patch semantics are tested with git apply" },
        @{ id = "frontend.review_resolved_states"; path = "frontend/src/components/inspector/agents/helpers.ts"; pattern = "reviewResolutionLabelKey[\s\S]*reviewResolutionApplied[\s\S]*review_status[\s\S]*applied[\s\S]*reviewStatusApplied[\s\S]*discarded[\s\S]*reviewStatusDiscarded[\s\S]*manual_merged[\s\S]*reviewStatusManualMerged"; message = "frontend treats applied/discarded/manual_merged review artifacts as resolved" },
        @{ id = "frontend.review_local_action_boundary"; path = "frontend/src/components/inspector/agents/helpers.ts"; pattern = "(?s)(?=.*allArtifactFiles)(?=.*files_created)(?=.*files_modified)(?=.*files_deleted)(?=.*diff_files)(?=.*hasRetainedWorktree)(?=.*worktree_retained !== false)(?=.*hasChangeSignal)(?=.*art\.status === 'completed')"; message = "frontend local review action state requires retained worktree, listed files, and completed runs before direct apply" },
        @{ id = "frontend.review_local_action_boundary_tests"; path = "frontend/src/components/inspector/agents/helpers.test.ts"; pattern = "includes created and deleted files[\s\S]*retained worktree is explicitly false[\s\S]*routes retained worktrees without file lists to manual merge"; message = "frontend local review action boundary is tested for created/deleted files, retained=false, and file-list gaps" },
        @{ id = "frontend.review_no_file_list_empty_state"; path = "frontend/src/components/inspector/agents/AgentReviewModal.tsx"; pattern = "const files = allArtifactFiles\(review\.artifact\)[\s\S]*agents\.noReviewFiles[\s\S]*files\.length > 0 \? t\(\'agents\.selectFile\'\) : t\(\'agents\.noReviewFiles\'\)"; message = "frontend review modal explains retained worktrees without captured file lists" },
        @{ id = "go.permission_audit_trail"; path = "internal/permission/permission.go"; pattern = "PermissionAuditRecord[\s\S]*ReplayAuditRecord[\s\S]*AuditTrail\(\)"; message = "permission engine exposes local audit trail and replay" },
        @{ id = "go.permission_audit_redaction"; path = "internal/permission/permission.go"; pattern = "(?s)(?=.*auditSecretPatterns)(?=.*gh\[pousr\]_)(?=.*safeAuditInput)(?=.*<redacted>)(?=.*safeReason)(?=.*safeRule)(?=.*Reason:\s+safeReason)(?=.*Rule:\s+safeRule)"; message = "permission audit input, reason, and rule are redacted before retention" },
        @{ id = "go.permission_audit_separator_redaction"; path = "internal/permission/permission.go"; pattern = "redactAuditSecretMatch[\s\S]*separatorIndex[\s\S]*separator = sep[\s\S]*match\[:separatorIndex\]"; message = "permission audit redaction prefers the earliest secret separator" },
        @{ id = "go.permission_audit_tests"; path = "internal/permission/permission_test.go"; pattern = "TestEngine_AuditTrailRecordsDecisionMetadata[\s\S]*TestEngine_AuditTrailRedactsSecretsAndRetainsRecentRecords[\s\S]*classicGitHubToken := `"gh`" \+ `"p_`"[\s\S]*TestEngine_ReplayAuditRecordDoesNotAppendAudit"; message = "permission audit trail has metadata, redaction, classic token, and replay tests" },
        @{ id = "go.permission_audit_separator_redaction_test"; path = "internal/permission/permission_test.go"; pattern = "TestSafeAuditInputPrefersEarliestSecretSeparator[\s\S]*token=demo-value\.txt[\s\S]*token=<redacted>"; message = "permission audit separator redaction is tested" },
        @{ id = "go.permission_audit_reason_rule_redaction_test"; path = "internal/permission/permission_test.go"; pattern = "TestEngine_AuditTrailRedactsDecisionReasonAndRule[\s\S]*token=demo-value[\s\S]*Reason[\s\S]*Rule[\s\S]*token=<redacted>"; message = "permission audit reason and rule redaction is tested" },
        @{ id = "go.permission_audit_status"; path = "internal/app/web_status.go"; pattern = "PermissionAudit[\s\S]*BoundaryCoverage[\s\S]*permissionAuditSummary[\s\S]*AuditTrail[\s\S]*permissionAuditBoundaryCoverage[\s\S]*permissionAuditReplaySummary[\s\S]*ReplayAuditRecord"; message = "status API exposes local permission audit summary, boundary coverage, and replay drift" },
        @{ id = "go.permission_audit_status_test"; path = "internal/app/web_status_test.go"; pattern = "TestHandleStatusIncludesPermissionAuditSummary[\s\S]*demo-value[\s\S]*<redacted>[\s\S]*Replay\.CheckedCount[\s\S]*BoundaryCoverage[\s\S]*file_write[\s\S]*should not append audit records"; message = "status permission audit summary is tested for redaction, boundary coverage, and replay" },
        @{ id = "go.permission_audit_export"; path = "internal/app/web_audit_export.go"; pattern = "PermissionAudit[\s\S]*permission_audit[\s\S]*permissionAuditSummaryForSession[\s\S]*session-scoped redacted decisions[\s\S]*boundary coverage"; message = "audit export security section includes session-scoped local permission audit summary" },
        @{ id = "go.permission_audit_export_test"; path = "internal/app/web_audit_export_test.go"; pattern = "TestHandleAuditExportIncludesPermissionAuditSummary[\s\S]*demo-value[\s\S]*other-session[\s\S]*BoundaryCoverage[\s\S]*<redacted>[\s\S]*another session[\s\S]*should not append audit records"; message = "audit export permission audit summary is tested for redaction, session filtering, boundary coverage, and replay" },
        @{ id = "go.harness_tool_batch_summary"; path = "internal/harness/tools.go"; pattern = "recordToolBatchSummary[\s\S]*SessionEventAgentToolBatch[\s\S]*buildToolBatchSummary[\s\S]*mutating_tool_call_count[\s\S]*validation_tool_call_count[\s\S]*unknown_tool_call_count[\s\S]*error_causes"; message = "harness records structured per-batch tool summaries with mutation, validation, unknown-tool, and failure counts" },
        @{ id = "go.harness_tool_batch_summary_tests"; path = "internal/harness/harness_test.go"; pattern = "(?s)(?=.*TestToolBatchSummarySessionEventCapturesCountsAndRedacts)(?=.*TestBuildToolBatchSummarySeparatesUnknownToolsFromReadOnly)(?=.*SessionEventAgentToolBatch)(?=.*mutating_tool_call_count)(?=.*validation_tool_call_count)(?=.*unknown_tool_call_count)(?=.*local-example-value)(?=.*permission_required)"; message = "harness tool batch summary is tested for counts, unknown-tool separation, failure cause, and redaction" },
        @{ id = "go.audit_export_tool_batch_summary"; path = "internal/app/web_audit_export.go"; pattern = 'SessionEventAgentToolBatch[\s\S]*webAuditToolBatchTimelineItem[\s\S]*"tool_batch"[\s\S]*mutating_tool_call_count'; message = "audit export includes safe tool batch summary timeline items" },
        @{ id = "go.audit_export_tool_batch_summary_tests"; path = "internal/app/web_audit_export_test.go"; pattern = "TestWebAuditExportIncludesToolBatchTimelineItem[\s\S]*SessionEventAgentToolBatch[\s\S]*tool_batch[\s\S]*local-example-value"; message = "audit export tool batch summary is tested for timeline output and redaction" },
        @{ id = "go.db_maintenance_keeps_tool_batch_summary"; path = "internal/db/maintenance.go"; pattern = "lowValueSessionEventTypes[\s\S]*SessionEventAgentToolResult[\s\S]*SessionEventUsage[\s\S]*SessionEventContextTransform[\s\S]*agent\.tool_batch"; message = "database maintenance keeps agent.tool_batch summaries out of low-value cleanup" },
        @{ id = "go.db_maintenance_keeps_tool_batch_summary_tests"; path = "internal/db/maintenance_test.go"; pattern = "TestMaintenancePreviewAndRunCleansOnlyOldLowValueData[\s\S]*SessionEventAgentToolBatch[\s\S]*must not be low-value cleanup targets[\s\S]*old tool batch summary should remain"; message = "database maintenance tests preserve old tool batch summaries for replay" },
        @{ id = "go.bash_execution_boundary"; path = "internal/tools/builtin.go"; pattern = "newBashCommand[\s\S]*resolveCommandWorkingDir[\s\S]*nonInteractiveCommandEnv[\s\S]*WaitDelay[\s\S]*redactCommandOutput"; message = "bash execution uses bounded non-interactive command preparation and output redaction" },
        @{ id = "go.bash_execution_boundary_tests"; path = "internal/tools/builtin_test.go"; pattern = "TestBashTool_PreparesNonInteractiveCommand[\s\S]*TestBashTool_DeniesMissingWorkingDir[\s\S]*TestBashTool_RedactsSensitiveOutput"; message = "bash execution boundary has command preparation and redaction tests" },
        @{ id = "go.bash_dangerous_command_name_normalization"; path = "internal/permission/permission.go"; pattern = 'shellCommand[\s\S]*normalizeShellCommandName[\s\S]*path\.Base\(filepath\.ToSlash[\s\S]*"\.exe"[\s\S]*"\.cmd"[\s\S]*"\.bat"'; message = "dangerous bash command checks normalize Windows executable names before policy matching" },
        @{ id = "go.bash_dangerous_command_name_normalization_tests"; path = "internal/permission/permission_test.go"; pattern = '(?s)(?=.*TestEngine_CheckDangerousBashDeniedBeforeRules)(?=.*cmd\.exe /c dir)(?=.*C:\\Windows\\System32\\cmd\.exe)(?=.*powershell\.exe -Command)(?=.*node\.exe -e)(?=.*python\.exe -c)'; message = "dangerous bash command checks cover Windows executable aliases and paths" },
        @{ id = "go.mcp_builtin_call_boundary"; path = "internal/tools/mcp_tools.go"; pattern = "MCPCallToolTool\) CheckPermissions[\s\S]*mcpCallToolPermission[\s\S]*ModeBypass[\s\S]*ModeDontAsk[\s\S]*MCP tool requires confirmation"; message = "builtin mcp_call_tool requires confirmation outside bypass_permissions" },
        @{ id = "go.mcp_builtin_call_boundary_tests"; path = "internal/tools/mcp_tools_test.go"; pattern = "TestMCPCallTool_CheckPermissionsRequiresConfirmation[\s\S]*ModeAcceptEdits[\s\S]*demo-value[\s\S]*TestMCPCallTool_UsesPermissionChecker"; message = "builtin mcp_call_tool permission boundary is tested" },
        @{ id = "go.mcp_read_resource_permission_boundary"; path = "internal/tools/mcp_tools.go"; pattern = "MCPReadResourceTool\) CheckPermissions[\s\S]*mcpReadResourcePermission[\s\S]*ModeBypass[\s\S]*ModeDontAsk[\s\S]*MCP resource read requires confirmation"; message = "builtin mcp_read_resource requires confirmation and shared audit outside bypass_permissions" },
        @{ id = "go.mcp_read_resource_permission_boundary_tests"; path = "internal/tools/mcp_tools_test.go"; pattern = "TestMCPReadResourceTool_CheckPermissionsRequiresConfirmation[\s\S]*access_token[\s\S]*demo-value[\s\S]*ModeAcceptEdits[\s\S]*TestMCPReadResourceTool_UsesPermissionCheckerWithoutResourceURI"; message = "builtin mcp_read_resource permission boundary is tested without retaining resource URI" },
        @{ id = "go.mcp_remote_result_redaction"; path = "internal/mcp/manager.go"; pattern = "remoteTool\) Execute[\s\S]*vault\.ScrubSecrets\(block\.Text\)[\s\S]*remoteToolError"; message = "remote MCP tool text results are scrubbed before entering ToolResult content and errors" },
        @{ id = "go.mcp_remote_result_redaction_tests"; path = "internal/mcp/manager_test.go"; pattern = "(?s)(?=.*TestRemoteToolExecuteRedactsReturnedText)(?=.*api_key=demo-value)(?=.*api_key=<redacted>)(?=.*result\.Content)(?=.*result\.Error)"; message = "remote MCP tool result redaction is tested for content and error fields" },
        @{ id = "go.mcp_stdio_client_command_boundary"; path = "internal/mcp/client.go"; pattern = "(?s)(?=.*mcpClientCommandWaitDelay)(?=.*mcpClientCommandEnv)(?=.*GIT_TERMINAL_PROMPT)(?=.*GIT_OPTIONAL_LOCKS)(?=.*NO_COLOR)(?=.*WaitDelay)(?=.*startupDone)(?=.*killAndWait)"; message = "stdio MCP client starts subprocesses with non-interactive environment, bounded wait, and startup cancel race guard" },
        @{ id = "go.mcp_stdio_client_command_boundary_tests"; path = "internal/mcp/manager_test.go"; pattern = "(?s)(?=.*TestClientConnectUsesBoundedNonInteractiveCommand)(?=.*mcpClientCommandWaitDelay)(?=.*GIT_TERMINAL_PROMPT)(?=.*GIT_OPTIONAL_LOCKS)(?=.*NO_COLOR)(?=.*Z9_MCP_TEST_ENV)"; message = "stdio MCP client command boundary is tested for wait delay, env overrides, and custom env preservation" },
        @{ id = "go.mcp_aux_stdio_client_command_boundary"; path = "internal/mcp/stdio_client.go"; pattern = "(?s)(?=.*exec\.CommandContext)(?=.*mcpClientCommandEnv)(?=.*mcpClientCommandWaitDelay)(?=.*WaitDelay)"; message = "auxiliary StdioClient subprocesses share the non-interactive MCP command boundary" },
        @{ id = "go.mcp_aux_stdio_client_command_boundary_tests"; path = "internal/mcp/stdio_client_test.go"; pattern = "(?s)(?=.*TestStdioClientUsesBoundedNonInteractiveCommand)(?=.*mcpClientCommandWaitDelay)(?=.*GIT_TERMINAL_PROMPT)(?=.*GIT_OPTIONAL_LOCKS)(?=.*NO_COLOR)(?=.*Z9_MCP_TEST_ENV)"; message = "auxiliary StdioClient command boundary is tested for wait delay, env overrides, and custom env preservation" },
        @{ id = "go.worktree_git_command_boundary"; path = "internal/worktree/worktree.go"; pattern = "worktreeGitCommandTimeout[\s\S]*sync\.Mutex[\s\S]*runGitCommand[\s\S]*GIT_TERMINAL_PROMPT=0[\s\S]*GIT_OPTIONAL_LOCKS=0[\s\S]*WaitDelay"; message = "worktree git commands are serialized and bounded" },
        @{ id = "go.worktree_concurrent_create_test"; path = "internal/worktree/worktree_test.go"; pattern = "runGit[\s\S]*worktreeGitCommandTimeout[\s\S]*CommandContext[\s\S]*TestConcurrentCreate"; message = "worktree concurrent create test uses bounded git helper" },
        @{ id = "go.worktree_pooling_benchmark_matrix"; path = "internal/worktree/worktree_bench_test.go"; pattern = "worktreeBenchFileCounts = \[\]int\{10, 100, 1000\}[\s\S]*BenchmarkWorktreeCreateRemove[\s\S]*BenchmarkWorktreeCreate[\s\S]*BenchmarkWorktreeRemove[\s\S]*BenchmarkWorktreeCreateParallel[\s\S]*b\.RunParallel[\s\S]*BenchmarkWorktreeReuseResetClean[\s\S]*reset[\s\S]*clean"; message = "worktree benchmarks cover file-count, create, remove, create-remove, parallel create, and reuse reset/clean dimensions" },
        @{ id = "go.worktree_new_file_patch_semantics"; path = "internal/worktree/worktree.go"; pattern = "appendNewFilePatch[\s\S]*e69de29[\s\S]*No newline at end of file"; message = "worktree diff preserves empty untracked files and missing trailing newlines" },
        @{ id = "go.worktree_new_file_patch_semantics_tests"; path = "internal/worktree/worktree_test.go"; pattern = "TestDiffUntrackedNewFilesPreservesEmptyAndNoTrailingNewline[\s\S]*runGitWithInput[\s\S]*empty file should remain empty[\s\S]*without trailing newline"; message = "worktree diff new-file semantics are tested with git apply" },
        @{ id = "go.worktree_review_path_boundary"; path = "internal/worktree/worktree.go"; pattern = '(?s)(?=.*worktree path cannot be a symlink)(?=.*func \(m \*Manager\) Diff\(worktreePath string\)[\s\S]*validateManagedWorktreePath)(?=.*func \(m \*Manager\) DiffStat\(worktreePath string\)[\s\S]*validateManagedWorktreePath)(?=.*func \(m \*Manager\) ChangedFiles\(worktreePath string\)[\s\S]*validateManagedWorktreePath)(?=.*readReviewableUntrackedFile)'; message = "worktree review methods reject unmanaged or symlink worktrees and read only reviewable untracked files" },
        @{ id = "go.worktree_review_path_boundary_tests"; path = "internal/worktree/worktree_test.go"; pattern = "TestReviewMethodsRejectPathOutsideManagedStore[\s\S]*TestReviewMethodsRejectManagedWorktreeSymlink[\s\S]*TestDiffAndChangedFilesSkipUntrackedSymlinks[\s\S]*outside-secret-content"; message = "worktree review path and untracked symlink boundaries are tested" },
        @{ id = "go.web_git_summary_noninteractive"; path = "internal/app/web_git_summary.go"; pattern = "CommandContext[\s\S]*GIT_TERMINAL_PROMPT=0[\s\S]*GIT_OPTIONAL_LOCKS=0[\s\S]*WaitDelay"; message = "web git summary commands are non-interactive and bounded" },
        @{ id = "go.web_git_summary_diff_pathspec"; path = "internal/app/web_git_summary.go"; pattern = '(?s)(?=.*webGitSummaryDiffPaths)(?=.*append\(\[\]string\{"diff", "--no-ext-diff", "--unified=3", "--"\}, paths\.\.\.\))(?=.*append\(\[\]string\{"diff", "--cached", "--no-ext-diff", "--unified=3", "--"\}, paths\.\.\.\))(?=.*Unstaged == "untracked")'; message = "web git summary scopes diff commands to visible changed files instead of diffing the whole repository" },
        @{ id = "go.web_git_summary_diff_pathspec_test"; path = "internal/app/web_status_test.go"; pattern = "TestWebGitSummaryDiffPathsScopesVisibleChangedFiles[\s\S]*internal/app/a.go[\s\S]*internal/app/d.go[\s\S]*unstaged paths[\s\S]*staged paths"; message = "web git summary diff path scoping is tested" },
        @{ id = "go.status_git_summary_cached_benchmark"; path = "internal/app/web_status_test.go"; pattern = "BenchmarkHandleStatusBreakdown[\s\S]*gitSummaryQuick[\s\S]*gitSummaryQuickServerCached[\s\S]*gitSummaryWithDiffAfterQuickServerCache[\s\S]*quick := webGitSummaryQuickFor\(srv\.cfg\.WorkingDir\)[\s\S]*IncludeDiff: false[\s\S]*cloneWebGitSummary\(quick\)[\s\S]*srv\.gitSummaryFor\(srv\.cfg\.WorkingDir\)"; message = "status benchmark separates raw quick git summary, cache hits, and diff-after-quick upgrade costs" },
        @{ id = "go.status_response_cache_readonly_body"; path = "internal/app/web_status.go"; pattern = "func \(s \*webServer\) cachedStatusResponse[\s\S]*callers must treat the returned body as read-only[\s\S]*return cached\.Body, true[\s\S]*func \(s \*webServer\) storeStatusResponse[\s\S]*copy\(cached, body\)"; message = "status response cache stores an owned body copy and returns it without per-hit copying" },
        @{ id = "go.status_response_cache_readonly_body_test"; path = "internal/app/web_status_test.go"; pattern = "TestCachedStatusResponseUsesStoredBodyCopy[\s\S]*body\[6\] = 'f'[\s\S]*cached body should use stored copy[\s\S]*clearing cache should not mutate previously returned body"; message = "status response cache read-only body behavior is tested" },
        @{ id = "go.web_git_summary_quick_cache_upgrade"; path = "internal/app/web_git_summary.go"; pattern = "populateWebGitSummaryDetails[\s\S]*includeDiff && !cached\.IncludeDiff[\s\S]*cloneWebGitSummary\(cached\.Summary\)[\s\S]*IncludeLastCommit: true[\s\S]*func cloneWebGitSummary"; message = "web git summary can upgrade quick cache to diff cache without mutating returned quick summaries" },
        @{ id = "go.web_git_summary_quick_cache_upgrade_test"; path = "internal/app/web_status_test.go"; pattern = "TestGitSummaryForUpgradesQuickCacheWithoutMutatingQuickSummary[\s\S]*gitSummaryQuickFor[\s\S]*gitSummaryFor[\s\S]*must not mutate previously returned quick summary[\s\S]*expected upgraded diff cache"; message = "quick git summary cache upgrade is tested for diff details and no quick summary mutation" },
        @{ id = "go.web_working_dir_effective_config"; path = "internal/app/web_system_helpers.go"; pattern = "func \(s \*webServer\) webWorkingDir\(\)[\s\S]*CommandServices[\s\S]*s\.effectiveConfig\(\)[\s\S]*cfg\.WorkingDir"; message = "web working directory falls back to effective config after command services" },
        @{ id = "go.history_store_path_effective_config"; path = "internal/app/web_status_helpers.go"; pattern = 'historyStorePath[\s\S]*s\.effectiveConfig\(\)[\s\S]*cfg\.DataDir[\s\S]*s\.webWorkingDir\(\)'; message = "web history store data directory uses effective config" },
        @{ id = "go.web_working_dir_effective_config_tests"; path = "internal/app/web_workspace_test.go"; pattern = "TestWebWorkingDirUsesAppConfigWhenServerConfigMissing[\s\S]*webWorkingDir\(\)[\s\S]*historyStorePath\(\)[\s\S]*web-history"; message = "web working directory app-config fallback is tested through history store path" },
        @{ id = "go.phase_release_configured_working_dir"; path = "internal/app/web_phase_handlers.go"; pattern = 'phaseWorkingDir[\s\S]*return s\.configuredWorkingDir\(\)[\s\S]*configuredWorkingDir[\s\S]*CommandServices[\s\S]*s\.effectiveConfig\(\)[\s\S]*cfg\.WorkingDir'; message = "phase working directory uses command services and effective config without falling back to process cwd" },
        @{ id = "go.release_configured_working_dir"; path = "internal/app/web_release.go"; pattern = 'releaseWorkingDir[\s\S]*s\.configuredWorkingDir\(\)[\s\S]*release checklist working directory is not configured[\s\S]*return workingDir, nil'; message = "release working directory uses the shared configured working directory helper" },
        @{ id = "go.release_cloud_runner_effective_config"; path = "internal/app/web_release.go"; pattern = 'releaseCloudRunnerConfig[\s\S]*s\.effectiveConfig\(\)[\s\S]*cfg\.CloudRunner'; message = "release cloud runner config uses effective config" },
        @{ id = "go.runner_environment_configured_working_dir"; path = "internal/app/web_start.go"; pattern = 'runnerEnvironmentForPlan[\s\S]*s\.configuredWorkingDir\(\)[\s\S]*runner\.BuildEnvironmentPackage'; message = "runner environment uses the shared configured working directory helper" },
        @{ id = "go.web_start_configured_working_dir_metadata"; path = "internal/app/web_start.go"; pattern = 'startWebRun[\s\S]*s\.configuredWorkingDir\(\)[\s\S]*plan\.metadata\["working_dir"\] = workingDir'; message = "start metadata records the configured working directory" },
        @{ id = "go.web_start_validation_configured_working_dir"; path = "internal/app/web_start.go"; pattern = 'validationStrategyForIntent[\s\S]*s\.configuredWorkingDir\(\)[\s\S]*webGitChangedPaths\(webGitSummaryFor\(workingDir\)\)'; message = "start validation strategy reads git changes from the configured working directory" },
        @{ id = "go.web_command_context_configured_working_dir"; path = "internal/app/web_start.go"; pattern = 'webCommandContext[\s\S]*s\.configuredWorkingDir\(\)[\s\S]*if services\.WorkingDir != ""[\s\S]*workingDir = services\.WorkingDir'; message = "web command context uses configured working directory and command service override" },
        @{ id = "go.web_start_max_turns_effective_config"; path = "internal/app/web_start.go"; pattern = 'maxTurns := s\.webStartMaxTurns\(\)[\s\S]*runner\.NewLocalRunner[\s\S]*maxTurns := s\.webStartMaxTurns\(\)[\s\S]*func \(s \*webServer\) webStartMaxTurns\(\)[\s\S]*s\.effectiveConfig\(\)[\s\S]*cfg\.MaxTurns'; message = "web start harness max turns uses effective config for direct and local runner paths" },
        @{ id = "go.terminal_configured_working_dir"; path = "internal/app/terminal.go"; pattern = 'handleTerminal[\s\S]*cmd\.Dir = s\.terminalWorkingDir\(\)[\s\S]*terminalWorkingDir[\s\S]*s\.configuredWorkingDir\(\)'; message = "web terminal uses the shared configured working directory helper" },
        @{ id = "go.status_shell_configured_working_dir"; path = "internal/app/web_status.go"; pattern = 'case "shell"[\s\S]*s\.configuredWorkingDir\(\)[\s\S]*working directory not configured[\s\S]*runShellCmd\(workingDir, action\.Command\)'; message = "status shell action uses the shared configured working directory helper" },
        @{ id = "go.web_mcp_configured_working_dir"; path = "internal/app/web_mcp.go"; pattern = 'saveMCPConfigs[\s\S]*s\.configuredWorkingDir\(\)[\s\S]*MCP config working directory is not configured[\s\S]*filepath\.Join\(workingDir, "\.alaric"\)'; message = "web MCP config persistence uses the shared configured working directory helper" },
        @{ id = "go.web_mcp_list_effective_config"; path = "internal/app/web_mcp.go"; pattern = 'handleMCPManage[\s\S]*if s == nil[\s\S]*handleMCPList[\s\S]*getMCPConfigs[\s\S]*s\.effectiveConfig\(\)[\s\S]*cfg\.MCPServers[\s\S]*saveMCPConfigs[\s\S]*MCP app config is not available'; message = "web MCP list reads effective config while writes still require app config" },
        @{ id = "go.web_mcp_write_requires_app_config"; path = "internal/app/web_mcp.go"; pattern = 'requireWritableMCPConfig[\s\S]*mcp config is not writable[\s\S]*handleMCPAdd[\s\S]*s\.requireWritableMCPConfig\(w\)[\s\S]*handleMCPUpdate[\s\S]*s\.requireWritableMCPConfig\(w\)[\s\S]*handleMCPRemove[\s\S]*s\.requireWritableMCPConfig\(w\)[\s\S]*handleMCPToggle[\s\S]*s\.requireWritableMCPConfig\(w\)'; message = "web MCP mutation endpoints fail early when app config is not writable" },
        @{ id = "go.plugin_dry_run_configured_working_dir"; path = "internal/app/web_extensions.go"; pattern = 'pluginExtensionDryRun[\s\S]*s\.configuredWorkingDir\(\)[\s\S]*resolveConfiguredPath\(workingDir, pluginPath\)'; message = "plugin dry-run resolves relative plugin paths from the shared configured working directory" },
        @{ id = "go.web_extensions_effective_config"; path = "internal/app/web_extensions.go"; pattern = 'mcpExtensionItems[\s\S]*cfg := s\.effectiveConfig\(\)[\s\S]*len\(cfg\.MCPServers\)[\s\S]*mcpExtensionDryRun[\s\S]*cfg := s\.effectiveConfig\(\)[\s\S]*pluginExtensionItems[\s\S]*cfg := s\.effectiveConfig\(\)[\s\S]*len\(cfg\.PluginLoad\)[\s\S]*pluginExtensionDryRun[\s\S]*cfg := s\.effectiveConfig\(\)'; message = "web extensions summary and dry-run read MCP/plugin config through effective config" },
        @{ id = "go.app_plugin_load_configured_path"; path = "internal/app/app.go"; pattern = 'for _, p := range cfg\.PluginLoad[\s\S]*pluginPath := resolveConfiguredPath\(cfg\.WorkingDir, p\)[\s\S]*alaricplugin\.LoadFile\(app\.PluginRegistry, pluginPath, nil\)'; message = "app plugin loading resolves relative plugin paths from the configured working directory" },
        @{ id = "go.hooks_no_process_cwd_fallback"; path = "internal/app/app_hooks.go"; pattern = 'workingDir := strings\.TrimSpace\(a\.Config\.WorkingDir\)[\s\S]*defaultSourcePath := ""[\s\S]*if workingDir == ""[\s\S]*return nil[\s\S]*filepath\.Join\(workingDir, "\.alaric", "hooks\.json"\)'; message = "hook loading avoids implicit process cwd fallback when working directory is not configured" },
        @{ id = "go.phase_release_configured_working_dir_tests"; path = "internal/app/web_working_dir_config_test.go"; pattern = 'TestConfiguredWorkingDirPrefersCommandServices[\s\S]*TestPhaseWorkingDirUsesEffectiveConfigWhenAppConfigMissing[\s\S]*TestReleaseWorkingDirUsesConfiguredWorkingDir[\s\S]*TestRunnerEnvironmentForPlanUsesConfiguredWorkingDir'; message = "phase, release, and runner environment configured working directory fallbacks are tested" },
        @{ id = "go.terminal_configured_working_dir_tests"; path = "internal/app/web_working_dir_config_test.go"; pattern = 'TestTerminalWorkingDirUsesConfiguredWorkingDir[\s\S]*CommandServices: &commands\.ServiceContext\{WorkingDir: servicesDir\}[\s\S]*TestTerminalWorkingDirUsesEffectiveConfigWhenAppConfigMissing'; message = "web terminal configured working directory fallback is tested" },
        @{ id = "go.status_shell_configured_working_dir_test"; path = "internal/app/web_status_test.go"; pattern = 'TestHandleStatusPostShellUsesConfiguredWorkingDir[\s\S]*CommandServices: &commands\.ServiceContext\{WorkingDir: workingDir\}[\s\S]*"pwd"[\s\S]*want working dir'; message = "status shell configured working directory behavior is tested through the handler" },
        @{ id = "go.web_start_max_turns_effective_config_tests"; path = "internal/app/web_start_plan_test.go"; pattern = 'TestWebStartMaxTurnsUsesEffectiveConfig[\s\S]*MaxTurns: 7[\s\S]*TestWebStartMaxTurnsFallbackKeepsHarnessDefault[\s\S]*want 0 to keep harness default'; message = "web start max turns effective-config fallback behavior is tested" },
        @{ id = "go.web_mcp_configured_working_dir_test"; path = "internal/app/web_mcp_test.go"; pattern = 'TestSaveMCPConfigsUsesConfiguredWorkingDir[\s\S]*CommandServices: &commands\.ServiceContext\{WorkingDir: servicesDir\}[\s\S]*mcp-servers\.json[\s\S]*should not be written under app config dir'; message = "web MCP config configured working directory persistence is tested" },
        @{ id = "go.web_mcp_list_effective_config_test"; path = "internal/app/web_mcp_test.go"; pattern = 'TestHandleMCPListUsesEffectiveConfigWhenAppConfigMissing[\s\S]*cfg: &config\.Config\{MCPServers[\s\S]*/api/mcp/list[\s\S]*demo-mcp'; message = "web MCP list cfg-only effective-config behavior is tested" },
        @{ id = "go.web_mcp_write_requires_app_config_test"; path = "internal/app/web_mcp_test.go"; pattern = 'TestMCPWriteEndpointsRequireWritableAppConfig[\s\S]*/api/mcp/add[\s\S]*/api/mcp/update[\s\S]*/api/mcp/remove[\s\S]*/api/mcp/toggle[\s\S]*mcp config is not writable'; message = "web MCP mutation endpoints require writable app config in tests" },
        @{ id = "go.web_extensions_effective_config_test"; path = "internal/app/web_extensions_test.go"; pattern = 'TestExtensionsUseEffectiveConfigWhenAppConfigMissing[\s\S]*cfg: cfg[\s\S]*want mcp=1 plugin=1[\s\S]*mcpExtensionDryRun'; message = "web extensions cfg-only effective-config behavior is tested" },
        @{ id = "go.plugin_dry_run_configured_working_dir_test"; path = "internal/app/web_extensions_test.go"; pattern = 'TestPluginExtensionDryRunUsesConfiguredWorkingDir[\s\S]*CommandServices: &commands\.ServiceContext\{WorkingDir: servicesDir\}[\s\S]*want passed from command services working dir'; message = "plugin dry-run configured working directory behavior is tested" },
        @{ id = "go.resolve_configured_path_tests"; path = "internal/app/web_extensions_test.go"; pattern = 'TestResolveConfiguredPathUsesRootForRelativePath[\s\S]*resolveConfiguredPath\(root, relative\)[\s\S]*want unchanged'; message = "configured path resolution is tested for relative, absolute, and empty-root paths" },
        @{ id = "go.hooks_no_process_cwd_fallback_test"; path = "internal/app/app_hooks_test.go"; pattern = 'TestLoadHookConfigEmptyWorkingDirDoesNotReadProcessCwd[\s\S]*t\.Chdir\(cwd\)[\s\S]*cwd-hook[\s\S]*empty working dir should not load hooks from process cwd'; message = "hook loading cwd fallback avoidance is tested" },
        @{ id = "go.web_start_configured_working_dir_tests"; path = "internal/app/web_start_plan_test.go"; pattern = 'TestWebCommandContextUsesConfiguredWorkingDir[\s\S]*CommandServices: &commands\.ServiceContext\{WorkingDir: servicesDir\}[\s\S]*want command services dir'; message = "web command context configured working directory is tested" },
        @{ id = "go.web_start_validation_configured_working_dir_test"; path = "internal/app/web_start_validation_test.go"; pattern = 'TestValidationStrategyForIntentUsesConfiguredWorkingDir[\s\S]*CommandServices: &commands\.ServiceContext\{WorkingDir: workingDir\}[\s\S]*go test -count=1 \./internal/app'; message = "validation strategy configured working directory is tested against git diff" },
        @{ id = "go.release_cloud_runner_effective_config_test"; path = "internal/app/web_release_test.go"; pattern = 'TestReleaseCloudRunnerConfigUsesEffectiveConfig[\s\S]*Provider: "local-runner"[\s\S]*want app config values'; message = "release cloud runner effective-config helper is tested" },
        @{ id = "go.web_agent_run_effective_config"; path = "internal/app/web_agent.go"; pattern = "handleAgentRun[\s\S]*s\.agentRunRuntimeDefaults\(\)[\s\S]*func \(s \*webServer\) agentRunRuntimeDefaults\(\)[\s\S]*s\.effectiveConfig\(\)[\s\S]*cfg\.MaxTurns[\s\S]*cfg\.PermissionMode"; message = "web agent run max turns and permission mode use effective config" },
        @{ id = "go.web_agent_run_effective_config_tests"; path = "internal/app/web_agent_test.go"; pattern = "TestAgentRunRuntimeDefaultsUseEffectiveConfig[\s\S]*MaxTurns: +7[\s\S]*ModeAcceptEdits[\s\S]*TestAgentRunRuntimeDefaultsFallback[\s\S]*ModeDefault"; message = "web agent run effective-config defaults are tested" },
        @{ id = "go.agent_governance_effective_config_tool_limit"; path = "internal/app/web_agent_governance.go"; pattern = 'maxToolCallsPerTurn[\s\S]*s\.effectiveConfig\(\)[\s\S]*cfg\.MaxToolCallsPerTurn[\s\S]*agentGovernanceForSession[\s\S]*DefaultGovernancePolicy\(s\.maxToolCallsPerTurn\(\)\)'; message = "agent governance max tool calls uses effective config through shared helper" },
        @{ id = "go.agent_abort_governance_helper"; path = "internal/app/web_agent.go"; pattern = 'appendAgentAbortEvent[\s\S]*DefaultGovernancePolicy\(s\.maxToolCallsPerTurn\(\)\)[\s\S]*FailureSummary'; message = "agent abort event summary uses the shared max tool call helper" },
        @{ id = "go.agent_governance_effective_config_tool_limit_tests"; path = "internal/app/web_agent_test.go"; pattern = 'TestMaxToolCallsPerTurnUsesEffectiveConfig[\s\S]*MaxToolCallsPerTurn: 7[\s\S]*TestAgentGovernanceForSessionUsesEffectiveConfigToolLimit[\s\S]*MaxToolCallsPerTurn: 6'; message = "agent governance effective-config tool limit is tested" },
        @{ id = "go.github_webhook_effective_config_secret"; path = "internal/app/web_phase_handlers.go"; pattern = "handleGitHubHook[\s\S]*cfg := s\.effectiveConfig\(\)[\s\S]*GitHubWebhookSecret[\s\S]*verifyGitHubSignature\(r, cfg\.GitHubWebhookSecret\)"; message = "GitHub webhook signature secret uses effective config" },
        @{ id = "go.github_webhook_effective_config_secret_test"; path = "internal/app/web_auth_security_test.go"; pattern = 'TestHandleGitHubHookUsesAppConfigSecretWhenServerConfigMissing[\s\S]*App\{Config: &config\.Config\{GitHubWebhookSecret: "secret"\}\}[\s\S]*hmacSHA256Hex\("secret", payload\)[\s\S]*expected ok with app config webhook secret'; message = "GitHub webhook app-config secret fallback is tested" },
        @{ id = "go.approval_mode_effective_config"; path = "internal/app/web_phase_handlers.go"; pattern = 'syncApprovalMode[\s\S]*cfg := s\.effectiveConfig\(\)[\s\S]*cfg\.PermissionMode = types\.ModeAcceptEdits[\s\S]*cfg\.PermissionMode = types\.ModeDefault[\s\S]*PermissionEngine\.SetMode\(permMode\)'; message = "approval mode sync updates effective config and permission engine" },
        @{ id = "go.approval_mode_effective_config_test"; path = "internal/app/web_misc_handlers_test.go"; pattern = 'TestSyncApprovalModeUsesAppConfigWhenServerConfigMissing[\s\S]*permission\.NewEngine\(types\.ModeDefault\)[\s\S]*syncApprovalMode\(srv, "auto"\)[\s\S]*ModeAcceptEdits[\s\S]*engine\.Check\("write", "notes\.md"[\s\S]*syncApprovalMode\(srv, "manual"\)[\s\S]*ModeDefault[\s\S]*Behavior != "ask"'; message = "approval mode app-config fallback is tested through permission decisions" },
        @{ id = "go.policy_snapshot_command_services_permission_mode"; path = "internal/app/web_policy_snapshot.go"; pattern = 'policySnapshotForRun[\s\S]*s\.effectiveConfig\(\)[\s\S]*cfg\.PermissionMode[\s\S]*CommandServices[\s\S]*PermissionMode != ""[\s\S]*snapshot\.PermissionMode = string\(s\.app\.CommandServices\.PermissionMode\)'; message = "policy snapshot permission mode follows command services override after effective config" },
        @{ id = "go.policy_snapshot_command_services_permission_mode_test"; path = "internal/app/web_policy_snapshot_test.go"; pattern = 'TestPolicySnapshotForRunUsesCommandServicesPermissionMode[\s\S]*PermissionMode: types\.ModeDefault[\s\S]*CommandServices: &commands\.ServiceContext\{PermissionMode: types\.ModePlan\}[\s\S]*want command services value'; message = "policy snapshot command-services permission mode override is tested" },
        @{ id = "go.web_git_diff_bounded_helper"; path = "internal/app/web_misc_handlers.go"; pattern = "runGitSummaryCommand\(root, `"diff`", `"HEAD`", `"--`", rel\)"; message = "web git diff preview uses bounded git helper" },
        @{ id = "go.web_git_changed_files_bounded_helper"; path = "internal/app/web_phase_handlers.go"; pattern = "listGitChangedFiles[\s\S]*runGitSummaryCommand\(root, args\.\.\.\)[\s\S]*gitNumstatArgsForChangedFileSource[\s\S]*runGitSummaryCommand\(root, statArgs\.\.\.\)"; message = "web changed-file listing uses bounded git helper with source-specific numstat" },
        @{ id = "go.web_git_diff_source_cache"; path = "internal/app/web_workspace.go"; pattern = "webGitDiffSourceResult[\s\S]*webGitDiffSourcesForWithResults[\s\S]*webGitDiffForSourceResults"; message = "web git diff source metadata reuses per-request diff results" },
        @{ id = "script.watch_process_output_ignored"; path = "scripts/watch-process-health.ps1"; pattern = 'Assert-SafeOutputPath[\s\S]*OutputPath inside repository must be ignored by git[\s\S]*Get-SafeDisplayPath[\s\S]*schema_version[\s\S]*sensitive_policy[\s\S]*stores_secret_value = \$false[\s\S]*stores_full_output\s+=\s+\$false'; message = "process health output inside repo must be git-ignored and report a sensitive policy" },
        @{ id = "script.watch_process_status_url_report"; path = "scripts/watch-process-health.ps1"; pattern = 'Get-ReportStatusUrl[\s\S]*status_url = \$reportStatusUrl'; message = "process health report stores sanitized status url" },
        @{ id = "script.watch_process_error_redaction"; path = "scripts/watch-process-health.ps1"; pattern = 'ConvertTo-SafeReportText[\s\S]*sk-\[redacted\][\s\S]*github_pat_\[redacted\][\s\S]*safeError[\s\S]*error = \$safeError'; message = "process health error samples redact request URL text and common bare token shapes" },
        @{ id = "script.impact_watch_process_agent_regression"; path = "scripts/test-impact-plan.ps1"; pattern = "watch-process-health[\s\S]*scripts\\agent-regression-check\.ps1"; message = "impact plan suggests agent regression for process health script changes" },
        @{ id = "script.impact_cleanup_agent_regression"; path = "scripts/test-impact-plan.ps1"; pattern = "clean-local-artifacts[\s\S]*scripts\\agent-regression-check\.ps1"; message = "impact plan suggests agent regression for cleanup script changes" },
        @{ id = "script.impact_readme_agent_regression"; path = "scripts/test-impact-plan.ps1"; pattern = "\^README\\\.md\$[\s\S]*scripts\\agent-regression-check\.ps1"; message = "impact plan suggests agent regression for README changes" },
        @{ id = "script.behavior_fixture_batched_ignore_checks"; path = "scripts/agent-behavior-fixtures.ps1"; pattern = '(?s)(?=.*GitIgnoreCache)(?=.*GitIgnoreVerifiedFalse)(?=.*check-ignore --stdin)(?=.*WorkingDirectory = \$repoRoot\.Path)(?=.*StandardInput\.NewLine = "`n")(?=.*Initialize-GitIgnoreCache @\(\$ignoredLocalArtifacts \+ \$sensitiveIgnoredPaths\))'; message = "agent behavior fixtures batch git ignore checks and verify false cache hits" },
        @{ id = "script.behavior_fixture_ignore_cache_timing"; path = "scripts/agent-behavior-fixtures.ps1"; pattern = '(?s)(?=.*Initialize-GitIgnoreCache @\(\$ignoredLocalArtifacts \+ \$sensitiveIgnoredPaths\))(?=.*fixture\.ignore\.cache)(?=.*git ignore cache initialized)(?=.*local_artifacts=\$\(\$ignoredLocalArtifacts\.Count\))(?=.*sensitive=\$\(\$sensitiveIgnoredPaths\.Count\))'; message = "agent behavior fixtures record git ignore cache initialization timing before individual ignore checks" },
        @{ id = "script.behavior_fixture_file_text_cache"; path = "scripts/agent-behavior-fixtures.ps1"; pattern = '(?s)(?=.*FileTextCache)(?=.*Read-Utf8TextCached)(?=.*File\]::ReadAllText)(?=.*Text\.Encoding\]::UTF8)(?=.*Test-FileContains[\s\S]*Read-Utf8TextCached)(?=.*Test-FileContainsUtf8Text[\s\S]*Read-Utf8TextCached)'; message = "agent behavior fixtures cache repeated UTF-8 text reads for marker checks" },
        @{ id = "script.behavior_fixture_duration_output"; path = "scripts/agent-behavior-fixtures.ps1"; pattern = 'FixtureStopwatch[\s\S]*duration_ms[\s\S]*elapsed_ms[\s\S]*agent-behavior-fixtures:\$summary'; message = "agent behavior fixtures report total and per-check durations" },
        @{ id = "script.behavior_fixture_error_redaction"; path = "scripts/agent-behavior-fixtures.ps1"; pattern = 'ConvertTo-SafeText[\s\S]*message = ConvertTo-SafeText \$Message[\s\S]*detail = ConvertTo-SafeText \$Detail[\s\S]*failed with exit code \$LASTEXITCODE'; message = "agent behavior fixtures redact command failures and retained check text" },
        @{ id = "script.behavior_fixture_trust_fresh_repo_map"; path = "scripts/agent-behavior-fixtures.ps1"; pattern = '(?s)(?=.*TrustFreshRepoMap)(?=.*contextPackArguments)(?=.*scripts/update-agent-context-pack\.ps1)(?=.*-TrustFreshRepoMap)(?=.*Invoke-NativeCommand "powershell" \$contextPackArguments)'; message = "agent behavior fixtures can pass through trusted repo map reuse to context pack generation" },
        @{ id = "script.behavior_fixture_context_pack_fresh_reuse"; path = "scripts/agent-behavior-fixtures.ps1"; pattern = '(?s)(?=.*Test-FreshContextPack)(?=.*contextPackSourcePaths)(?=.*scripts/update-agent-context-pack\.ps1)(?=.*agent context pack reused)(?=.*Invoke-NativeCommand "powershell" \$contextPackArguments)'; message = "agent behavior fixtures reuse a fresh generated context pack before falling back to regeneration" },
        @{ id = "script.behavior_fixture_context_pack_truncation_marker"; path = "scripts/agent-behavior-fixtures.ps1"; pattern = '(?s)(?=.*fixture\.context_pack_truncation_marker)(?=.*_truncated after first 120 lines_)(?=.*agent context pack marks truncated limited sections)'; message = "agent behavior fixtures assert generated context packs mark limited-section truncation" },
        @{ id = "script.agent_regression_behavior_fixture_trusts_repo_map"; path = "scripts/agent-regression-check.ps1"; pattern = '(?s)(?=.*trustFreshRepoMapForFixtures = \$false)(?=.*trustFreshRepoMapForFixtures = \$true)(?=.*behaviorFixtureArguments)(?=.*scripts/agent-behavior-fixtures\.ps1)(?=.*-TrustFreshRepoMap)(?=.*Invoke-ScriptBlockText \$behaviorFixtureDescription)'; message = "agent regression lets behavior fixtures reuse the repo map it just generated" },
        @{ id = "script.agent_regression_behavior_fixture_slow_detail"; path = "scripts/agent-regression-check.ps1"; pattern = '(?s)(?=.*Get-BehaviorFixtureSlowDetail)(?=.*duration_ms=)(?=.*slowest=)(?=.*behaviorFixtureDetail)(?=.*agent\.behavior_fixtures)'; message = "agent regression surfaces the slowest behavior fixture ids without storing full fixture output" },
        @{ id = "script.agent_regression_console_detail_filter"; path = "scripts/agent-regression-check.ps1"; pattern = '(?s)(?=.*Format-CheckDetailForConsole)(?=.*slowest=)(?=.*Get-ConsoleCheckDetailSuffix)(?=.*\[attention\])(?=.*\[slow\])'; message = "agent regression console output hides regex marker details while keeping useful slow detail" },
        @{ id = "script.agent_regression_boolean_probe_slow_detail"; path = "scripts/agent-regression-check.ps1"; pattern = '(?s)(?=.*Invoke-BooleanProbe)(?=.*Get-BooleanProbeSlowDetail)(?=.*fileRuntimeInputDetail)(?=.*agent\.file\.runtime_input_redaction)(?=.*fileMutationOutputDetail)(?=.*agent\.file\.mutation_output_redaction)'; message = "agent regression surfaces slow internal boolean probes for file redaction aggregate checks" },
        @{ id = "script.agent_regression_file_redaction_literal_order_probes"; path = "scripts/agent-regression-check.ps1"; pattern = '(?s)(?=.*Test-FileContainsInOrder)(?=.*tool_runtime_fields)(?=.*tool_runtime_paths)(?=.*redactRuntimeInputFieldsWithCommandRedactor\(safe, "file_path"\))(?=.*redactRuntimeInputFields\(safe, "old_text", "new_text"\))'; message = "agent regression uses cached literal order probes for file redaction markers in tool.go" },
        @{ id = "script.agent_regression_trust_fresh_repo_map"; path = "scripts/agent-regression-check.ps1"; pattern = '(?s)(?=.*TrustFreshRepoMap)(?=.*Test-TrustedRepoMap)(?=.*Generated by: scripts/update-repo-map\.ps1)(?=.*source=trusted_fresh)(?=.*trust_fresh_repo_map = \[bool\]\$TrustFreshRepoMap)(?=.*agent\.repo_map)'; message = "agent regression can explicitly reuse a trusted fresh repo map while reporting that trust path" },
        @{ id = "script.agent_regression_ascii_marker_guard"; path = "scripts/agent-regression-check.ps1"; pattern = "Test-AsciiText[\s\S]*marker pattern must stay ASCII"; message = "agent regression guards marker pattern ASCII compatibility" },
        @{ id = "script.agent_regression_source_ascii_guard"; path = "scripts/agent-regression-check.ps1"; pattern = 'agentRegressionSource[\s\S]*Test-AsciiText \$agentRegressionSource[\s\S]*agent\.script\.agent_regression_source_ascii'; message = "agent regression guards its source ASCII compatibility for Windows PowerShell 5.1" },
        @{ id = "script.agent_regression_structured_report"; path = "scripts/agent-regression-check.ps1"; pattern = 'OutputPath[\s\S]*\.alaric/regression/latest\.json[\s\S]*duration_ms[\s\S]*slow_checks[\s\S]*sensitive_policy[\s\S]*stores_secret_value = \$false[\s\S]*agent-regression-check:report'; message = "agent regression writes ignored structured duration report" },
        @{ id = "script.agent_regression_summary_sidecar"; path = "scripts/agent-regression-check.ps1"; pattern = '(?s)(?=.*Get-SummaryReportPath)(?=.*latest-summary\.json)(?=.*summaryReport)(?=.*attention_checks)(?=.*summary_of)(?=.*agent-regression-check:report.*summary=)'; message = "agent regression writes a compact ignored summary sidecar for wake summary hot paths" },
        @{ id = "script.agent_regression_quiet_output"; path = "scripts/agent-regression-check.ps1"; pattern = '(?s)(?=.*Quiet)(?=.*-not \$Quiet -and -not \[string\]::IsNullOrWhiteSpace\(\$repoMapOutput\))(?=.*-not \$Quiet -and -not \[string\]::IsNullOrWhiteSpace\(\$behaviorFixtureOutput\))(?=.*if \(\$Quiet\))(?=.*\[attention\])(?=.*\[slow\])'; message = "agent regression quiet mode prints summary, attention checks, and slow checks without full successful output" },
        @{ id = "script.agent_regression_command_error_redaction"; path = "scripts/agent-regression-check.ps1"; pattern = 'Invoke-NativeCommand[\s\S]*ConvertTo-SafeText "\$FilePath \$\(\$Arguments -join '' ''\)" 0[\s\S]*Invoke-NativeCommandText[\s\S]*ConvertTo-SafeText \$text 0'; message = "agent regression command failures redact command text and captured output" },
        @{ id = "script.agent_regression_file_text_cache_direct_io"; path = "scripts/agent-regression-check.ps1"; pattern = '(?s)(?=.*FileTextCache)(?=.*Read-Utf8TextCached)(?=.*Write-Utf8TextFile)(?=.*File\]::ReadAllText)(?=.*File\]::WriteAllText)(?=.*Text\.Encoding\]::UTF8)(?=.*utf8NoBom)(?=.*Test-FileContains[\s\S]*Read-Utf8TextCached)(?=.*Test-FileMatches[\s\S]*Read-Utf8TextCached)(?=.*repoMapContent = Read-Utf8TextCached)'; message = "agent regression caches repeated UTF-8 source reads and writes reports through direct UTF-8 IO" },
        @{ id = "script.agent_regression_report_secret_redaction"; path = "scripts/agent-regression-check.ps1"; pattern = 'ConvertTo-SafeText[\s\S]*sk-\[redacted\][\s\S]*github_pat_\[redacted\][\s\S]*message = ConvertTo-SafeText \$Message[\s\S]*detail = ConvertTo-SafeText \$Detail[\s\S]*agent-regression-check:report[\s\S]*ConvertTo-SafeText \$reportDisplayPath'; message = "agent regression report redacts common bare token shapes in checks and report path" },
        @{ id = "script.agent_regression_precommit_plan_fast_path"; path = "scripts/agent-regression-check.ps1"; pattern = 'pre-commit-local\.ps1[\s\S]*-PlanOnly[\s\S]*-PlanOnlyNoScan[\s\S]*precommit_context_pack_output'; message = "agent regression uses fast plan-only pre-commit output checks" },
        @{ id = "script.agent_regression_plan_checks_in_process"; path = "scripts/agent-regression-check.ps1"; pattern = '(?s)(?=.*Invoke-ScriptBlockText)(?=.*& ''scripts/test-impact-plan\.ps1'' -ChangedFiles)(?=.*& "scripts/pre-commit-local\.ps1" -PlanOnly -PlanOnlyNoScan -ChangedFiles)(?=.*precommit_context_pack_output)'; message = "agent regression invokes local plan-output scripts in-process instead of spawning nested PowerShell" },
        @{ id = "script.agent_regression_direct_git_boundary_fast_scan"; path = "scripts/agent-regression-check.ps1"; pattern = '(?s)(?=.*Find-GoSourceLiteralMatches)(?=.*EnumerateFiles)(?=.*IndexOf\(\$Literal)(?=.*ExcludeTestFiles)(?=.*agent\.go\.app_direct_git_command_boundary)'; message = "agent regression scans direct git boundary through direct file IO instead of Select-String pipeline" },
        @{ id = "script.agent_regression_repo_map_in_process"; path = "scripts/agent-regression-check.ps1"; pattern = '(?s)(?=.*repoMapOutput = Invoke-ScriptBlockText "scripts/update-repo-map\.ps1")(?=.*& "scripts/update-repo-map\.ps1")(?=.*Write-Host \$repoMapOutput)(?=.*agent\.repo_map)'; message = "agent regression invokes repo map generation in-process while preserving output and errors" },
        @{ id = "script.agent_regression_behavior_fixtures_in_process"; path = "scripts/agent-regression-check.ps1"; pattern = '(?s)(?=.*behaviorFixtureOutput = Invoke-ScriptBlockText \$behaviorFixtureDescription)(?=.*& "scripts/agent-behavior-fixtures\.ps1" @behaviorFixtureArguments)(?=.*Write-Host \$behaviorFixtureOutput)(?=.*agent\.behavior_fixtures)'; message = "agent regression invokes behavior fixtures in-process while preserving output and errors" },
        @{ id = "script.precommit_plan_only_no_scan_guard"; path = "scripts/pre-commit-local.ps1"; pattern = 'PlanOnlyNoScan[\s\S]*requires -PlanOnly[\s\S]*Skipped for plan-only output inspection[\s\S]*Secret scan'; message = "pre-commit fast plan output mode is guarded and skips scans only for plan inspection" },
        @{ id = "script.precommit_agent_context_pack"; path = "scripts/pre-commit-local.ps1"; pattern = "hasAgentContext[\s\S]*scripts/update-agent-context-pack\.ps1[\s\S]*scripts/update-agent-context-pack\.ps1"; message = "pre-commit runs agent context pack generation for context changes" },
        @{ id = "script.precommit_trust_repo_map_after_context_pack"; path = "scripts/pre-commit-local.ps1"; pattern = '(?s)(?=.*hasAgentContext)(?=.*hasAgentBoundary)(?=.*scripts/agent-regression-check\.ps1 -Quiet -TrustFreshRepoMap)(?=.*Invoke-NativeCommand "powershell" @\("-NoProfile", "-ExecutionPolicy", "Bypass", "-File", "scripts/agent-regression-check\.ps1", "-Quiet", "-TrustFreshRepoMap"\))'; message = "pre-commit reuses a freshly generated repo map only when context pack and quiet agent regression run together" },
        @{ id = "script.precommit_repo_map_agent_regression"; path = "scripts/pre-commit-local.ps1"; pattern = "update-\(repo-map\|agent-context-pack\)[\s\S]*scripts/agent-regression-check\.ps1"; message = "pre-commit runs agent regression for repo map generator changes" },
        @{ id = "script.precommit_context_pack_agent_regression"; path = "scripts/pre-commit-local.ps1"; pattern = "update-\(repo-map\|agent-context-pack\)[\s\S]*scripts/agent-regression-check\.ps1"; message = "pre-commit runs agent regression for context pack generator changes" },
        @{ id = "script.precommit_personal_rules_context_pack"; path = "scripts/pre-commit-local.ps1"; pattern = "PERSONAL_WORKING_RULES[\s\S]*scripts/update-agent-context-pack\.ps1"; message = "pre-commit runs context pack generation for personal rules changes" },
        @{ id = "script.precommit_agent_regression"; path = "scripts/pre-commit-local.ps1"; pattern = "hasAgentBoundary[\s\S]*scripts/agent-regression-check\.ps1[\s\S]*scripts/agent-regression-check\.ps1"; message = "pre-commit runs agent regression for agent boundary changes" },
        @{ id = "script.precommit_core_agent_boundary_regression"; path = "scripts/pre-commit-local.ps1"; pattern = "hasAgentBoundary[\s\S]*internal/\(mcp/manager[\s\S]*scripts/agent-regression-check\.ps1"; message = "pre-commit runs agent regression for core agent boundary changes" },
        @{ id = "script.precommit_network_boundary_regression"; path = "scripts/pre-commit-local.ps1"; pattern = "hasAgentBoundary[\s\S]*tools/\(builtin\|mcp_tools\|file_permissions\|git_permissions\|batch_ops[\s\S]*git_tools\|git_workflow[\s\S]*web_fetch\|web_search\|browser\)[\s\S]*scripts/agent-regression-check\.ps1"; message = "pre-commit runs agent regression for tools boundary changes" },
        @{ id = "script.precommit_review_handler_agent_regression"; path = "scripts/pre-commit-local.ps1"; pattern = "hasAgentBoundary[\s\S]*web_phase_handlers\|web_review_safety\|web_review_git[\s\S]*scripts/agent-regression-check\.ps1"; message = "pre-commit runs agent regression for local review handler changes" },
        @{ id = "script.precommit_git_process_agent_regression"; path = "scripts/pre-commit-local.ps1"; pattern = "hasAgentBoundary[\s\S]*worktree/worktree[\s\S]*web_git_summary[\s\S]*scripts/agent-regression-check\.ps1"; message = "pre-commit runs agent regression for git process boundary changes" },
        @{ id = "script.precommit_changed_files_normalize"; path = "scripts/pre-commit-local.ps1"; pattern = "Expand-ChangedFilesFromTrailingArgs[\s\S]*Normalize-ChangedFiles[\s\S]*ChangedFiles[\s\S]*Get-ChangedFiles"; message = "pre-commit normalizes changed file paths and trailing changed-file args" },
        @{ id = "script.precommit_changed_files_input_error_redaction"; path = "scripts/pre-commit-local.ps1"; pattern = '(?s)(?=.*Format-SafeValueList)(?=.*ConvertTo-SafeText)(?=.*Unknown argument\(s\): \$\(Format-SafeValueList \$fileFlags\))(?=.*Unexpected positional argument\(s\): \$\(Format-SafeValueList \$extra\))'; message = "pre-commit changed-file input errors redact token-shaped values" },
        @{ id = "script.precommit_command_error_redaction"; path = "scripts/pre-commit-local.ps1"; pattern = 'ConvertTo-SafeText[\s\S]*failed with exit code \$LASTEXITCODE'; message = "pre-commit command failures redact command text" },
        @{ id = "script.precommit_frontend_dependency_install"; path = "scripts/pre-commit-local.ps1"; pattern = "ChangedFiles[\s\S]*hasFrontendDependencies[\s\S]*frontend/\(package\|package-lock\|npm-shrinkwrap\)[\s\S]*npm ci[\s\S]*Invoke-NativeCommand `"npm`" @\(`"ci`"\)"; message = "pre-commit runs npm ci for frontend dependency manifest changes" },
        @{ id = "script.precommit_record_ai_change_agent_regression"; path = "scripts/pre-commit-local.ps1"; pattern = "\(record-ai-change\|summarize-ai-changes\|summarize-worktree-changes\|export-worktree-review-plan\|record-worktree-review-decision\|export-agent-review-summary\|summarize-wake-state\|show-wake-state\|check-local-config\|check-provider-models\|check-local-upgrade\|check-go-race-env\|run-local-workflow\)[\s\S]*scripts/agent-regression-check\.ps1"; message = "pre-commit runs agent regression for AI change recorder and local health changes" },
        @{ id = "script.precommit_config_health_check"; path = "scripts/pre-commit-local.ps1"; pattern = "hasConfigHealth[\s\S]*scripts/check-local-config\.ps1[\s\S]*Command -eq `"powershell -NoProfile -ExecutionPolicy Bypass -File scripts/check-local-config\.ps1`""; message = "pre-commit runs local config health for config changes" },
        @{ id = "script.precommit_upgrade_health_check"; path = "scripts/pre-commit-local.ps1"; pattern = "hasUpgradeHealth[\s\S]*scripts/check-local-upgrade\.ps1[\s\S]*Command -eq `"powershell -NoProfile -ExecutionPolicy Bypass -File scripts/check-local-upgrade\.ps1`""; message = "pre-commit runs local upgrade health for manifest changes" },
        @{ id = "script.precommit_race_env_check"; path = "scripts/pre-commit-local.ps1"; pattern = "hasRaceEnv[\s\S]*scripts/check-go-race-env\.ps1[\s\S]*Command -eq `"powershell -NoProfile -ExecutionPolicy Bypass -File scripts/check-go-race-env\.ps1`""; message = "pre-commit runs race env check for race environment script changes" },
        @{ id = "script.precommit_local_workflow_agent_regression"; path = "scripts/pre-commit-local.ps1"; pattern = "run-local-workflow[\s\S]*scripts/agent-regression-check\.ps1"; message = "pre-commit runs agent regression for local workflow runner changes" },
        @{ id = "script.precommit_watch_process_agent_regression"; path = "scripts/pre-commit-local.ps1"; pattern = "watch-process-health[\s\S]*scripts/agent-regression-check\.ps1"; message = "pre-commit runs agent regression for process health script changes" },
        @{ id = "script.precommit_readme_agent_regression"; path = "scripts/pre-commit-local.ps1"; pattern = "\^README\\\.md\$[\s\S]*scripts/agent-regression-check\.ps1"; message = "pre-commit runs agent regression for README changes" },
        @{ id = "script.precommit_doctor_agent_regression"; path = "scripts/pre-commit-local.ps1"; pattern = "personal-doctor[\s\S]*scripts/agent-regression-check\.ps1"; message = "pre-commit runs agent regression for doctor script changes" },
        @{ id = "script.precommit_gitignore_agent_regression"; path = "scripts/pre-commit-local.ps1"; pattern = "hasAgentBoundary[\s\S]*\^\\\.gitignore\$[\s\S]*scripts/agent-regression-check\.ps1"; message = "pre-commit runs agent regression for gitignore changes" },
        @{ id = "script.precommit_cleanup_script_preview"; path = "scripts/pre-commit-local.ps1"; pattern = "hasCleanupScript[\s\S]*scripts/clean-local-artifacts\.ps1[\s\S]*scripts/clean-local-artifacts\.ps1"; message = "pre-commit runs cleanup preview for cleanup script changes" },
        @{ id = "script.precommit_cleanup_agent_regression"; path = "scripts/pre-commit-local.ps1"; pattern = "hasAgentBoundary[\s\S]*clean-local-artifacts[\s\S]*scripts/agent-regression-check\.ps1"; message = "pre-commit runs agent regression for cleanup script changes" },
        @{ id = "script.precommit_secret_pattern_helper"; path = "scripts/pre-commit-local.ps1"; pattern = "Get-SecretPattern[\s\S]*github_pat_[\s\S]*ya29\\\.[\s\S]*xox\[baprs\]-[\s\S]*Test-SecretDiff[\s\S]*Get-SecretPattern[\s\S]*Test-SecretFiles[\s\S]*Get-SecretPattern"; message = "pre-commit uses shared expanded secret pattern coverage" },
        @{ id = "script.precommit_forbidden_staged_paths"; path = "scripts/pre-commit-local.ps1"; pattern = "Get-ForbiddenCommitPathPattern[\s\S]*\.alaric[\s\S]*credentials[\s\S]*service-account[\s\S]*Test-ForbiddenStagedFiles[\s\S]*--diff-filter=ACMR[\s\S]*Test-ForbiddenStagedFiles[\s\S]*Test-SecretDiff"; message = "pre-commit blocks staged private paths before content scanning" },
        @{ id = "script.precommit_extended_private_paths"; path = "scripts/pre-commit-local.ps1"; pattern = "env\\.production[\s\S]*credentials[\s\S]*secrets[\s\S]*id_rsa[\s\S]*pkcs12[\s\S]*pfx"; message = "pre-commit blocks extended private path patterns" },
        @{ id = "script.precommit_doctor_check"; path = "scripts/pre-commit-local.ps1"; pattern = "hasDoctorCheck[\s\S]*docs/INDEX\\\.md[\s\S]*scripts/personal-doctor\\\.ps1[\s\S]*scripts/personal-doctor\.ps1"; message = "pre-commit runs doctor for doctor-related changes" },
        @{ id = "script.precommit_gitignore_cleanup"; path = "scripts/pre-commit-local.ps1"; pattern = "hasGitIgnore[\s\S]*scripts/clean-local-artifacts\.ps1[\s\S]*scripts/clean-local-artifacts\.ps1"; message = "pre-commit runs cleanup preview for gitignore changes" },
        @{ id = "script.precommit_weekly_docs_maintenance"; path = "scripts/pre-commit-local.ps1"; pattern = "hasWeeklyMaintenanceDocs[\s\S]*PERSONAL_\(TESTING_TIERS\|WEEKLY_CHECKLIST\)[\s\S]*personal-weekly-maintenance\.ps1 -Quick -SkipFrontendPerf"; message = "pre-commit plans weekly maintenance for weekly checklist docs" },
        @{ id = "script.precommit_cleanup_docs_preview"; path = "scripts/pre-commit-local.ps1"; pattern = "hasCleanupDocs[\s\S]*PERSONAL_\(SELF_USE_MAINTENANCE\|TESTING_TIERS\|WEEKLY_CHECKLIST\)[\s\S]*clean-local-artifacts\.ps1"; message = "pre-commit plans cleanup preview for cleanup-related docs" },
        @{ id = "script.precommit_push_gate_docs"; path = "scripts/pre-commit-local.ps1"; pattern = "hasPushGateDocs[\s\S]*PERSONAL_\(SELF_USE_MAINTENANCE\|TESTING_TIERS\)[\s\S]*personal-push-gate\.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf"; message = "pre-commit plans push gate for self-use maintenance docs" },
        @{ id = "script.precommit_quick_check_docs"; path = "scripts/pre-commit-local.ps1"; pattern = "hasQuickCheckDocs[\s\S]*PERSONAL_\(SELF_USE_MAINTENANCE\|TESTING_TIERS\)[\s\S]*personal-quick-check\.ps1 -FastOnly"; message = "pre-commit plans quick check for self-use maintenance docs" },
        @{ id = "script.clean_local_root_build_artifacts"; path = "scripts/clean-local-artifacts.ps1"; pattern = '\*\.exe[\s\S]*\*\.test[\s\S]*Join-Path \$repoRoot "alaric"'; message = "cleanup script covers root build artifacts" },
        @{ id = "script.clean_local_coverage_artifacts"; path = "scripts/clean-local-artifacts.ps1"; pattern = "coverage[\s\S]*frontend/coverage[\s\S]*coverage\.out[\s\S]*_coverage\.out[\s\S]*_coverage_new\.out"; message = "cleanup script covers coverage artifacts" },
        @{ id = "script.clean_local_debug_artifacts"; path = "scripts/clean-local-artifacts.ps1"; pattern = "debug_js\.txt[\s\S]*test-sse\.html[\s\S]*alaric_web\.log[\s\S]*alaric_web\.err[\s\S]*cmd/debug_api"; message = "cleanup script covers root debug artifacts" },
        @{ id = "script.clean_local_reparse_boundary"; path = "scripts/clean-local-artifacts.ps1"; pattern = "Assert-NotReparsePoint[\s\S]*FileAttributes[\s\S]*ReparsePoint[\s\S]*cleanup target must not be a symlink or junction[\s\S]*Assert-NoNestedReparsePoints[\s\S]*cleanup target must not contain a symlink or junction[\s\S]*Remove-Item"; message = "cleanup script rejects root and nested symlink or junction targets before removal" },
        @{ id = "script.clean_local_report_boundary"; path = "scripts/clean-local-artifacts.ps1"; pattern = 'ConvertTo-SafeText[\s\S]*Get-PublicCandidate[\s\S]*schema_version[\s\S]*sensitive_policy[\s\S]*stores_secret_value = \$false[\s\S]*stores_full_path\s+=\s+\$false[\s\S]*foreach \(\$candidate in \$sortedCandidates\)[\s\S]*Remove-Item'; message = "cleanup preview reports only redacted relative candidates while apply uses internal full paths" },
        @{ id = "script.doctor_report_output_ignored"; path = "scripts/personal-doctor.ps1"; pattern = "Assert-SafeReportPath[\s\S]*OutputPath inside repository must be ignored by git"; message = "doctor JSON report inside repo must be git-ignored" },
        @{ id = "script.doctor_report_secret_redaction"; path = "scripts/personal-doctor.ps1"; pattern = '(?s)(?=.*ConvertTo-SafeText)(?=.*sk-\[redacted\])(?=.*github_pat_\[redacted\])(?=.*message\s*=\s*ConvertTo-SafeText \$Message)(?=.*output\s*=\s*ConvertTo-SafeText)(?=.*personal-doctor:report.*ConvertTo-SafeText)'; message = "doctor report redacts common bare token shapes in checks, command output, and report path" },
        @{ id = "script.doctor_check_duration"; path = "scripts/personal-doctor.ps1"; pattern = "DoctorStopwatch[\s\S]*LastCheckElapsedMs[\s\S]*duration_ms[\s\S]*elapsed_ms[\s\S]*summary[\s\S]*duration_ms"; message = "doctor checks record per-check duration and total duration" },
        @{ id = "script.doctor_preflight_timing"; path = "scripts/personal-doctor.ps1"; pattern = '(?s)(?=.*previousReportState)(?=.*previousDoctorReportAgeSeconds)(?=.*doctor\.preflight)(?=.*previous_report=)(?=.*workspace\.root)'; message = "doctor records preflight timing before workspace root so startup and previous-report reuse cost are visible" },
        @{ id = "script.doctor_previous_report_known_alaric_fast_path"; path = "scripts/personal-doctor.ps1"; pattern = '(?s)(?=.*Test-KnownIgnoredDoctorReportPath)(?=.*\.alaric/)(?=.*relativePathKnownIgnored)(?=.*summaryRelativePathKnownIgnored)(?=.*Read-PreviousDoctorReport)(?=.*Initialize-GitIgnoreCache)'; message = "doctor previous-report reuse can skip git ignore probing for known .alaric local report paths only" },
        @{ id = "script.doctor_fast_port_check"; path = "scripts/personal-doctor.ps1"; pattern = 'IPGlobalProperties[\s\S]*GetActiveTcpListeners[\s\S]*port\.\$port'; message = "doctor port checks use fast local active TCP listener query" },
        @{ id = "script.doctor_reuse_health_reports"; path = "scripts/personal-doctor.ps1"; pattern = 'ReuseHealthReportsSeconds[\s\S]*Test-FreshReport[\s\S]*source=\$configSource[\s\S]*source=\$upgradeSource[\s\S]*source=\$raceSource'; message = "doctor can reuse fresh local health reports when explicitly requested" },
        @{ id = "script.doctor_state_fingerprint"; path = "scripts/personal-doctor.ps1"; pattern = '(?s)(?=.*Get-DoctorStateFingerprint)(?=.*doctor-state-v1)(?=.*scripts/personal-doctor\.ps1)(?=.*scripts/run-local-workflow\.ps1)(?=.*doctor_state_fingerprint_algorithm)(?=.*doctor_state_fingerprint)'; message = "doctor report records a local state fingerprint for safe workflow-level reuse" },
        @{ id = "script.doctor_fast_metadata"; path = "scripts/personal-doctor.ps1"; pattern = '(?s)(?=.*Test-FreshReport)(?=.*Get-ReportAgeSeconds)(?=.*Get-CommandIdentityFingerprint)(?=.*Get-DoctorStatePathLine)(?=.*File\]::Exists)(?=.*FileInfo\]::new)(?=.*Directory\]::Exists)(?=.*DirectoryInfo\]::new)(?=.*doctor-state-v1)'; message = "doctor freshness, command identity, and state fingerprint checks read metadata through direct .NET file APIs" },
        @{ id = "script.doctor_cached_command_resolution"; path = "scripts/personal-doctor.ps1"; pattern = '(?s)(?=.*DoctorCommandInfoCache)(?=.*Test-CommandAvailable)(?=.*Get-CommandInfo)(?=.*Get-Command \$Name -ErrorAction SilentlyContinue)(?=.*Select-Object -First 1)(?=.*Get-CommandIdentityFingerprint)'; message = "doctor caches PowerShell command resolution for command availability and identity checks" },
        @{ id = "script.doctor_git_status_single_call"; path = "scripts/personal-doctor.ps1"; pattern = '(?s)(?=.*ConvertTo-DoctorGitState)(?=.*git status --porcelain=v1 -b)(?=.*git\.branch)(?=.*git\.upstream)(?=.*git\.working_tree)(?=.*doctorStatusLines)'; message = "doctor derives branch, upstream, and dirty status from one porcelain git status call" },
        @{ id = "script.doctor_git_status_timing"; path = "scripts/personal-doctor.ps1"; pattern = '(?s)(?=.*\$gitStatusOutput = @\(git status --porcelain=v1 -b\))(?=.*git\.status)(?=.*git status snapshot captured)(?=.*ConvertTo-DoctorGitState \$gitStatusOutput)(?=.*git\.status\.parse)(?=.*git status snapshot parsed)(?=.*git\.branch)'; message = "doctor records the porcelain git status subprocess and parsing separately from branch display" },
        @{ id = "script.doctor_parallel_stale_health_reports"; path = "scripts/personal-doctor.ps1"; pattern = '(?s)(?=.*Invoke-StaleHealthReportRefreshes)(?=.*Start-HealthReportRefreshProcess)(?=.*ProcessStartInfo)(?=.*WorkingDirectory = \$repoRoot\.Path)(?=.*refreshed_parallel)(?=.*Get-HealthReportSource)(?=.*check-local-config\.ps1)(?=.*check-local-upgrade\.ps1)(?=.*check-go-race-env\.ps1)'; message = "doctor pre-refreshes stale local health reports in parallel before running existing schema checks" },
        @{ id = "script.doctor_health_refresh_timing"; path = "scripts/personal-doctor.ps1"; pattern = '(?s)(?=.*Complete-HealthReportRefreshes)(?=.*Format-HealthReportRefreshDetail)(?=.*health_reports\.refresh)(?=.*local health report pre-refresh completed)(?=.*attempted=)(?=.*refreshed_parallel=)(?=.*fallback=)(?=.*config\.health)'; message = "doctor records parallel health report refresh timing before config health checks" },
        @{ id = "script.doctor_reuse_workflow_runner"; path = "scripts/personal-doctor.ps1"; pattern = 'Read-PreviousDoctorReport[\s\S]*Get-ReusablePreviousDoctorCheck[\s\S]*workflow\.runner[\s\S]*scripts/run-local-workflow\.ps1[\s\S]*source=reused age_seconds'; message = "doctor can reuse a fresh workflow runner pass when the runner script has not changed" },
        @{ id = "script.doctor_reuse_tool_versions"; path = "scripts/personal-doctor.ps1"; pattern = '(?s)(?=.*Get-CommandIdentityFingerprint)(?=.*Get-DoctorCheckDetailField)(?=.*\$match\.Groups\[\$match\.Groups\.Count - 1\])(?=.*Get-ReusablePreviousToolCheck)(?=.*tool\.\$command)(?=.*identity=\$commandIdentity)(?=.*Format-ReusedDoctorCheckDetail)'; message = "doctor can reuse fresh tool version checks when command identity fingerprints match" },
        @{ id = "script.doctor_health_report_summary"; path = "scripts/personal-doctor.ps1"; pattern = "New-HealthReportSummary[\s\S]*ConvertTo-RaceRunHealthSummary[\s\S]*last_race_run[\s\S]*healthReportItems[\s\S]*config[\s\S]*upgrade[\s\S]*race[\s\S]*health_reports[\s\S]*reuse_window_seconds"; message = "doctor JSON report includes structured local health report reuse status and preserved last race run" },
        @{ id = "script.doctor_summary_sidecar"; path = "scripts/personal-doctor.ps1"; pattern = '(?s)(?=.*Get-SummaryReportPath)(?=.*latest-summary\.json)(?=.*summaryReport)(?=.*key_checks)(?=.*attention_checks)(?=.*slow_checks)(?=.*summary_of)(?=.*personal-doctor:report.*summary=)'; message = "doctor writes a compact ignored summary sidecar for wake summary hot paths" },
        @{ id = "script.doctor_summary_reusable_checks"; path = "scripts/personal-doctor.ps1"; pattern = '(?s)(?=.*Read-PreviousDoctorReport)(?=.*reusable_checks)(?=.*workflow\.runner)(?=.*tool\.\*)(?=.*summaryReport\.summary_of)(?=.*stores_full_output\s+=\s+\$false)'; message = "doctor compact summary carries sanitized reusable checks so repeated runs avoid parsing the full report" },
        @{ id = "script.doctor_fast_repo_paths"; path = "scripts/personal-doctor.ps1"; pattern = '(?s)(?=.*RepoRootFullPath)(?=.*RepoRootPrefix)(?=.*Test-PathInsideRepo)(?=.*Get-RelativeRepoPath)(?=.*Substring\(\$script:RepoRootPrefix\.Length\))'; message = "doctor uses cached repository root paths for local path boundary and display calculations" },
        @{ id = "script.doctor_health_report_actions"; path = "scripts/personal-doctor.ps1"; pattern = "New-HealthReportSummary[\s\S]*reason[\s\S]*hints[\s\S]*next_actions[\s\S]*raceReport[\s\S]*race\.env"; message = "doctor JSON report carries race health hints and remediation actions" },
        @{ id = "script.doctor_batched_ignore_checks"; path = "scripts/personal-doctor.ps1"; pattern = '(?s)(?=.*GitIgnoreCache)(?=.*GitIgnoreVerifiedFalse)(?=.*check-ignore --stdin)(?=.*WorkingDirectory = \$repoRoot\.Path)(?=.*StandardInput\.NewLine = "`n")(?=.*Initialize-GitIgnoreCache \(@\(\$sensitiveIgnorePaths\) \+ @\(\$localArtifactIgnorePaths\) \+ @\(\$localAgentArtifactIgnorePaths\)\))'; message = "doctor batches git ignore checks once and verifies false cache hits" },
        @{ id = "script.doctor_ignore_cache_timing"; path = "scripts/personal-doctor.ps1"; pattern = '(?s)(?=.*Initialize-GitIgnoreCache \(@\(\$sensitiveIgnorePaths\) \+ @\(\$localArtifactIgnorePaths\) \+ @\(\$localAgentArtifactIgnorePaths\)\))(?=.*ignore\.cache)(?=.*git ignore cache initialized)(?=.*sensitive=\$\(\$sensitiveIgnorePaths\.Count\))(?=.*local_agent_artifacts=\$\(\$localAgentArtifactIgnorePaths\.Count\))'; message = "doctor records git ignore cache initialization timing before individual ignore checks" },
        @{ id = "script.doctor_working_tree_summary"; path = "scripts/personal-doctor.ps1"; pattern = "Get-GitWorkingTreeSummary[\s\S]*by area:[\s\S]*by status:[\s\S]*git\.working_tree[\s\S]*changed item\(s\);"; message = "doctor working tree review includes grouped local change summary" },
        @{ id = "script.doctor_root_build_ignore"; path = "scripts/personal-doctor.ps1"; pattern = "localArtifactIgnorePaths[\s\S]*alaric[\s\S]*alaric\.exe[\s\S]*app\.test[\s\S]*app\.test\.exe"; message = "doctor checks root build artifact ignore rules" },
        @{ id = "script.doctor_agent_artifact_ignore"; path = "scripts/personal-doctor.ps1"; pattern = "localAgentArtifactIgnorePaths[\s\S]*\.alaric/repo-map\.md[\s\S]*\.alaric/context/agent-context\.md[\s\S]*\.alaric/changes/probe\.md[\s\S]*\.alaric/changes/latest-summary\.json[\s\S]*\.alaric/worktree/probe\.json[\s\S]*\.alaric/worktree/latest-summary\.json[\s\S]*\.alaric/workflows/probe\.json[\s\S]*\.alaric/doctor/probe\.json[\s\S]*\.alaric/doctor/latest-summary\.json[\s\S]*\.alaric/config/probe\.json[\s\S]*\.alaric/provider/probe\.json[\s\S]*\.alaric/upgrade/probe\.json[\s\S]*\.alaric/race/probe\.json[\s\S]*\.alaric/agent-reviews/probe\.json[\s\S]*\.alaric/wake/probe\.json"; message = "doctor checks agent local artifact ignore rules including compact summary sidecars" },
        @{ id = "script.doctor_config_health"; path = "scripts/personal-doctor.ps1"; pattern = "check-local-config\.ps1[\s\S]*\.alaric/config/latest\.json[\s\S]*reads_private_config_content[\s\S]*config\.health"; message = "doctor runs local config health without reading private config contents" },
        @{ id = "script.doctor_upgrade_health"; path = "scripts/personal-doctor.ps1"; pattern = "check-local-upgrade\.ps1[\s\S]*\.alaric/upgrade/latest\.json[\s\S]*mutates_dependencies[\s\S]*upgrade\.health"; message = "doctor runs local upgrade health without mutating dependencies" },
        @{ id = "script.doctor_race_env"; path = "scripts/personal-doctor.ps1"; pattern = "check-go-race-env\.ps1[\s\S]*\.alaric/race/latest\.json[\s\S]*stores_full_output[\s\S]*last_race_run_status[\s\S]*race\.env"; message = "doctor runs race environment check without storing full output and reports the latest executed race run" },
        @{ id = "script.doctor_local_workflow_runner"; path = "scripts/personal-doctor.ps1"; pattern = '(?s)(?=.*Test-LocalWorkflowRunnerCatalog)(?=.*Parser\]::ParseFile)(?=.*Read-Utf8Text)(?=.*requiredWorkflows)(?=.*local-workflow:list)(?=.*change-gate)(?=.*maintenance-health)(?=.*race-check)(?=.*provider-connection)(?=.*provider-models)(?=.*worktree-review)(?=.*wake-summary)(?=.*workflowListText)(?=.*workflow\.runner)'; message = "doctor checks local workflow runner availability in-process with parser and required workflow catalog markers" },
        @{ id = "script.doctor_workflow_report_schema"; path = "scripts/personal-doctor.ps1"; pattern = "schema_version[\s\S]*stores_secret_value[\s\S]*stores_full_output[\s\S]*output_git_ignored[\s\S]*workflow\.report\.latest"; message = "doctor checks latest workflow report schema and sensitive policy" },
        @{ id = "script.doctor_utf8_json_reports"; path = "scripts/personal-doctor.ps1"; pattern = 'Read-Utf8JsonFile[\s\S]*File\]::ReadAllText[\s\S]*Text\.Encoding\]::UTF8[\s\S]*ConvertFrom-Json[\s\S]*configReport = Read-Utf8JsonFile[\s\S]*upgradeReport = Read-Utf8JsonFile[\s\S]*raceReport = Read-Utf8JsonFile[\s\S]*workflowReport = Read-Utf8JsonFile[\s\S]*wakeReport = Read-Utf8JsonFile'; message = "doctor reads local JSON reports as UTF-8 through a direct file read helper" },
        @{ id = "script.doctor_wake_report_schema"; path = "scripts/personal-doctor.ps1"; pattern = "wakeReportPath[\s\S]*schema_version[\s\S]*recommended_actions[\s\S]*stores_secret_value[\s\S]*stores_full_output[\s\S]*stores_diff_content[\s\S]*output_git_ignored[\s\S]*wake\.report\.latest"; message = "doctor checks latest wake overview schema and sensitive policy" },
        @{ id = "script.doctor_cleanup_fast_no_candidates"; path = "scripts/personal-doctor.ps1"; pattern = "Test-LocalArtifactCandidateExists[\s\S]*clean-local-artifacts\.ps1[\s\S]*source=fast-path[\s\S]*Get-LocalArtifactSummary[\s\S]*artifacts\.local_cleanup"; message = "doctor skips external cleanup preview when no local artifact candidates exist" },
        @{ id = "script.doctor_tracked_build_artifacts"; path = "scripts/personal-doctor.ps1"; pattern = "trackedLocalArtifactPaths[\s\S]*alaric[\s\S]*\*\.exe[\s\S]*\*\.test[\s\S]*artifacts\.tracked_build_files"; message = "doctor blocks tracked local build artifacts" },
        @{ id = "script.doctor_combined_tracked_path_scan"; path = "scripts/personal-doctor.ps1"; pattern = '(?s)(?=.*Test-TrackedPathMatchesPattern)(?=.*Select-TrackedPathsByPatterns)(?=.*trackedPathScan = @\(Get-GitList \(@\("ls-files", "--"\) \+ \$trackedLocalArtifactPaths \+ \$trackedSensitivePatterns\))(?=.*trackedLocalArtifacts = @\(Select-TrackedPathsByPatterns \$trackedPathScan \$trackedLocalArtifactPaths\))(?=.*trackedSensitive = @\(Select-TrackedPathsByPatterns \$trackedPathScan \$trackedSensitivePatterns\))'; message = "doctor scans tracked local artifacts and sensitive files with one git ls-files call and classifies in memory" },
        @{ id = "script.provider_connection_azure_local_defaults"; path = "scripts/check-provider-connection.ps1"; pattern = 'azure[\s\S]*AZURE_OPENAI_API_KEY[\s\S]*local[\s\S]*env_var\s*=\s*""[\s\S]*base_url\s*=\s*""[\s\S]*model\s*=\s*""'; message = "provider connection script has explicit azure and local defaults" },
        @{ id = "script.provider_models_azure_local_defaults"; path = "scripts/check-provider-models.ps1"; pattern = 'azure[\s\S]*AZURE_OPENAI_API_KEY[\s\S]*local[\s\S]*env_var\s*=\s*""[\s\S]*base_url\s*=\s*""'; message = "provider model-list script has explicit azure and local defaults" },
        @{ id = "script.agent_regression_batched_ignore_checks"; path = "scripts/agent-regression-check.ps1"; pattern = '(?s)(?=.*GitIgnoreCache)(?=.*GitIgnoreVerifiedFalse)(?=.*check-ignore --stdin)(?=.*WorkingDirectory = \$repoRoot\.Path)(?=.*StandardInput\.NewLine = "`n")(?=.*Initialize-GitIgnoreCache @\(\$ignoredLocalArtifacts \+ \$sensitiveIgnoredPaths\))'; message = "agent regression batches git ignore checks and verifies false cache hits" },
        @{ id = "script.agent_regression_ignore_cache_timing"; path = "scripts/agent-regression-check.ps1"; pattern = '(?s)(?=.*Initialize-GitIgnoreCache @\(\$ignoredLocalArtifacts \+ \$sensitiveIgnoredPaths\))(?=.*agent\.ignore\.cache)(?=.*git ignore cache initialized)(?=.*local_artifacts=\$\(\$ignoredLocalArtifacts\.Count\))(?=.*sensitive=\$\(\$sensitiveIgnoredPaths\.Count\))'; message = "agent regression records git ignore cache initialization timing before individual ignore checks" },
        @{ id = "script.agent_regression_regex_timeout"; path = "scripts/agent-regression-check.ps1"; pattern = "RegexMatchTimeout[\s\S]*Regex\]::IsMatch[\s\S]*RegexMatchTimeoutException"; message = "agent regression marker matching uses bounded regex timeout" }
    )
    foreach ($marker in $requiredScriptMarkers) {
        if (-not (Test-AsciiText $marker.pattern)) {
            Add-Check $checks "agent.$($marker.id).pattern_ascii" "block" "marker pattern must stay ASCII for Windows PowerShell compatibility" $marker.pattern
            continue
        }
        if (Test-FileMatches $marker.path $marker.pattern) {
            Add-Check $checks "agent.$($marker.id)" "pass" $marker.message $marker.pattern
        } else {
            Add-Check $checks "agent.$($marker.id)" "block" "required script marker is missing from $($marker.path)" $marker.pattern
        }
    }

    $agentRegressionSource = Read-Utf8TextCached "scripts/agent-regression-check.ps1"
    if (Test-AsciiText $agentRegressionSource) {
        Add-Check $checks "agent.script.agent_regression_source_ascii" "pass" "agent regression source stays ASCII for Windows PowerShell 5.1"
    } else {
        Add-Check $checks "agent.script.agent_regression_source_ascii" "block" "agent regression source contains non-ASCII bytes that can break Windows PowerShell 5.1 without BOM"
    }

    $directAppGitCommands = @(Find-GoSourceLiteralMatches -Directory "internal/app" -Literal 'exec.Command("git"' -ExcludeNames @("web_test_helpers.go") -ExcludeTestFiles)
    if ($directAppGitCommands.Count -gt 0) {
        Add-Check $checks "agent.go.app_direct_git_command_boundary" "block" "internal/app non-test code must use bounded git helpers" $directAppGitCommands[0].Line.Trim()
    } else {
        Add-Check $checks "agent.go.app_direct_git_command_boundary" "pass" "internal/app non-test code uses bounded git helpers instead of direct git commands"
    }

    if ((Test-FileMatches "internal/app/web_system_helpers.go" "runShellCmd[\s\S]*newWebShellCommand[\s\S]*vault\.ScrubSecrets") -and
        (Test-FileMatches "internal/app/web_system_helpers.go" "newWebShellCommand[\s\S]*resolveWebShellWorkingDir[\s\S]*webNonInteractiveCommandEnv\(os\.Environ\(\)\)[\s\S]*WaitDelay") -and
        (Test-FileMatches "internal/app/web_status.go" "recordWebStatusShellPermissionAudit[\s\S]*webStatusShellAllowlistRule[\s\S]*permissionAuditReplayDecision[\s\S]*isShellCommandAllowed[\s\S]*shellCommandArgumentsAllowed[\s\S]*shellGitArgumentsAllowed[\s\S]*shellFindNamePatternUnsafe[\s\S]*shellPathSyntaxUnsafe") -and
        (Test-FileMatches "internal/app/web_status_test.go" "TestHandleStatusPostShellRecordsPermissionAudit[\s\S]*webStatusShellAllowlistRule[\s\S]*TestHandleStatusPostShellDeniedCommandRecordsPermissionAudit[\s\S]*token=<redacted>[\s\S]*TestNewWebShellCommandUsesBoundedNonInteractiveEnvironment[\s\S]*GIT_TERMINAL_PROMPT=0[\s\S]*NO_COLOR=1[\s\S]*TestRunShellCmdRejectsMissingWorkingDir[\s\S]*TestRunShellCmdRedactsSensitiveOutput[\s\S]*cat \.env[\s\S]*cat \*[\s\S]*git diff -- \*\.go[\s\S]*\*secret\*[\s\S]*find \. -delete")) {
        Add-Check $checks "agent.go.status_shell_command_boundary" "pass" "Web status shell action uses bounded non-interactive subprocesses, redacted output, argument-level deny checks, and permission audit replay"
    } else {
        Add-Check $checks "agent.go.status_shell_command_boundary" "block" "Web status shell command boundary is incomplete"
    }

    if ((Test-FileMatches "internal/app/web_workspace.go" "safeWorkspaceRelPath[\s\S]*ensureWorkspacePathInsideRoot[\s\S]*filepath\.EvalSymlinks[\s\S]*workspacePathInsideBase") -and
        (Test-FileMatches "internal/app/web_workspace_test.go" "TestSafeWorkspaceRelPathRejectsSymlinkEscape[\s\S]*outside-dir[\s\S]*outside-file\.txt")) {
        Add-Check $checks "agent.go.web_workspace_symlink_boundary" "pass" "Web workspace path resolution rejects symlink escapes"
    } else {
        Add-Check $checks "agent.go.web_workspace_symlink_boundary" "block" "Web workspace symlink escape boundary is incomplete"
    }

    if ((Test-FileMatches "internal/app/web_phase_handlers.go" "listGitChangedFiles[\s\S]*latestGitNameStatusPath[\s\S]*webWorkspaceSkipRel[\s\S]*gitNumstatArgsForChangedFileSource") -and
        (Test-FileMatches "internal/app/web_workspace_test.go" "TestHandleGitDiffEndpointListStatsRespectSourceSelection[\s\S]*worktree[\s\S]*staged[\s\S]*TestHandleGitDiffEndpointSkipsSensitiveChangedFiles[\s\S]*\.env[\s\S]*secret-token\.txt[\s\S]*credentials\.json[\s\S]*private\.key")) {
        Add-Check $checks "agent.go.git_changed_files_sensitive_boundary" "pass" "Web git changed-file lists skip sensitive paths and keep source-specific stats"
    } else {
        Add-Check $checks "agent.go.git_changed_files_sensitive_boundary" "block" "Web git changed-file list sensitive path boundary is incomplete"
    }

    if ((Test-FileMatches "internal/app/web_run_diff.go" "webRunSafeArtifactPath[\s\S]*webWorkspaceSensitiveRel") -and
        (Test-FileMatches "internal/app/web_audit_export.go" "webAuditChangedFiles[\s\S]*webRunSafeArtifactPath[\s\S]*webAuditDiffSummary[\s\S]*webRunSafeArtifactPath[\s\S]*webAuditUnifiedDiff[\s\S]*webRunSafeArtifactPath") -and
        (Test-FileMatches "internal/app/web_audit_export_test.go" "TestWebRunDiffSummaryArtifactEventBuildsSafeSchema[\s\S]*credentials\.json[\s\S]*private\.key[\s\S]*TestWebRunUnifiedDiffArtifactEventBuildsSafeSchema[\s\S]*credentials\.json[\s\S]*private\.key") -and
        (Test-FileMatches "internal/app/web_git_rollback_test.go" "token_in_path[\s\S]*password_in_path[\s\S]*api_key_in_path")) {
        Add-Check $checks "agent.go.run_diff_safe_path_sensitive_boundary" "pass" "Run diff and rollback safe paths reuse sensitive workspace filtering"
    } else {
        Add-Check $checks "agent.go.run_diff_safe_path_sensitive_boundary" "block" "Run diff safe path sensitive filtering is incomplete"
    }

    if (Test-FileMatches "internal/mcp/manager.go" "func \(t \*remoteTool\) CheckPermissions[\s\S]*ModeAcceptEdits") {
        Add-Check $checks "agent.mcp.remote_tool_accept_edits_boundary" "block" "remote MCP tools must not be auto-allowed by accept_edits"
    } elseif (Test-FileMatches "internal/mcp/manager.go" "func \(t \*remoteTool\) CheckPermissions[\s\S]*ModeBypass[\s\S]*MCP tool requires confirmation") {
        Add-Check $checks "agent.mcp.remote_tool_accept_edits_boundary" "pass" "remote MCP tools require confirmation outside bypass_permissions"
    } else {
        Add-Check $checks "agent.mcp.remote_tool_accept_edits_boundary" "block" "remote MCP permission boundary marker is missing"
    }

    if (Test-FileMatches "internal/tools/mcp_tools.go" "MCPCallToolTool\) CheckPermissions[\s\S]*ModeAcceptEdits[\s\S]*Behavior:\s*`"allow`"") {
        Add-Check $checks "agent.mcp.builtin_call_accept_edits_boundary" "block" "mcp_call_tool must not be auto-allowed by accept_edits"
    } elseif (Test-FileMatches "internal/tools/mcp_tools.go" "MCPCallToolTool\) CheckPermissions[\s\S]*mcpCallToolPermission[\s\S]*ModeBypass[\s\S]*ModeDontAsk[\s\S]*MCP tool requires confirmation") {
        Add-Check $checks "agent.mcp.builtin_call_accept_edits_boundary" "pass" "builtin mcp_call_tool requires confirmation outside bypass_permissions"
    } else {
        Add-Check $checks "agent.mcp.builtin_call_accept_edits_boundary" "block" "builtin mcp_call_tool permission boundary marker is missing"
    }

    if ((Test-FileMatches "internal/app/web_model_settings.go" "webModelSettingsDefaultBaseURL[\s\S]*ProviderOpenAI[\s\S]*https://api\.openai\.com/v1") -and
        (Test-FileMatches "internal/app/web_model_settings.go" "resolveModelSettingsConnectionRequest[\s\S]*requestedProvider != resolved\.Provider[\s\S]*webModelSettingsDefaultBaseURL\(requestedProvider\)[\s\S]*CredentialSource = `"missing`"") -and
        (Test-FileMatches "internal/app/web_model_settings.go" "(?s)(?=.*provider_defaults)(?=.*webModelSettingsProviderDefaults)(?=.*models\.DefaultModel)") -and
        (Test-FileMatches "internal/app/web_model_settings_test.go" "(?s)(?=.*TestHandleModelSettingsUsesProviderDefaultBaseURLWhenProviderConfigMissing)(?=.*TestHandleModelSettingsProviderSwitchDoesNotInheritPreviousBaseURL)(?=.*TestHandleModelSettingsReturnsProviderDefaultsFromRegistry)(?=.*gpt-4\.1)(?=.*base_url required)")) {
        Add-Check $checks "agent.go.model_settings_provider_defaults" "pass" "runtime model settings do not inherit base_url across provider switches"
    } else {
        Add-Check $checks "agent.go.model_settings_provider_defaults" "block" "runtime model settings provider default and switch regression markers are missing"
    }

    if ((Test-FileMatches "internal/app/web_model_settings.go" "os\.Setenv\(resolved\.EnvVar, resolved\.APIKey\)[\s\S]*syncVaultFromProviders") -and
        (Test-FileMatches "internal/app/app_vault.go" "vault\.DetectCredential\(d\.Provider, metas\)") -and
        (Test-FileMatches "internal/vault/resolver.go" "func DetectCredential[\s\S]*detectCredentialEntry") -and
        (Test-FileMatches "internal/app/web_model_settings_test.go" "SourceMissing[\s\S]*StatusMissing[\s\S]*SourceEnvironment[\s\S]*StatusLoaded[\s\S]*DEEPSEEK_API_KEY")) {
        Add-Check $checks "agent.go.model_settings_vault_refresh" "pass" "runtime model apply refreshes vault credential metadata after setting process env"
    } else {
        Add-Check $checks "agent.go.model_settings_vault_refresh" "block" "runtime model apply vault refresh regression markers are missing"
    }

    if ((Test-FileMatches "internal/app/web_model_settings.go" "func \(s \*webServer\) applyModelSettings[\s\S]*cfg := s\.effectiveConfig\(\)[\s\S]*cfg\.Providers\[resolved\.Provider\] = pcfg[\s\S]*s\.app\.MultiProvider\.Register\(p\)[\s\S]*CommandServices\.DefaultProvider") -and
        (Test-FileMatches "internal/app/web_model_settings_test.go" "TestHandleModelSettingsApplyUsesEffectiveConfigWhenAppConfigMissing[\s\S]*MultiProvider: provider\.NewMultiProvider\(\)[\s\S]*CommandServices[\s\S]*app\.Config != nil[\s\S]*cfg-only-model[\s\S]*status summary leaked API key")) {
        Add-Check $checks "agent.go.model_settings_apply_effective_config" "pass" "runtime model apply uses effective config without requiring writable app config"
    } else {
        Add-Check $checks "agent.go.model_settings_apply_effective_config" "block" "runtime model apply effective-config regression markers are missing"
    }

    if ((Test-FileMatches "internal/app/web_status.go" "cfg := s\.effectiveConfig\(\)[\s\S]*Vision:\s*webVisionCapabilities\(cfg\)[\s\S]*ModelRuntime = modelRuntimeSummaryForConfig\(cfg\)[\s\S]*webCredentialSummaryFor\(cfg\)") -and
        (Test-FileMatches 'internal/app/web_status_helpers.go' 'providerName := cfg\.DefaultProvider[\s\S]*if providerName == ""[\s\S]*return out') -and
        (Test-FileMatches 'internal/app/web_vision.go' '"capabilities":\s*webVisionCapabilities\(s\.effectiveConfig\(\)\)') -and
        (Test-FileMatches "internal/app/web_status_test.go" "TestHandleStatusUsesEffectiveConfigForVision[\s\S]*gpt-4\.1[\s\S]*ModelRuntime[\s\S]*Credentials[\s\S]*OPENAI_API_KEY[\s\S]*NativeVision[\s\S]*TestWebCredentialSummaryKeepsUnknownWhenDefaultProviderMissing") -and
        (Test-FileMatches "internal/app/web_vision_test.go" "TestHandleVisionAnalyzeUsesEffectiveConfigForCapabilities[\s\S]*gpt-4\.1[\s\S]*NativeVision")) {
        Add-Check $checks "agent.go.status_vision_effective_config" "pass" "status model, credential, and vision responses use effective config when server config is nil"
    } else {
        Add-Check $checks "agent.go.status_vision_effective_config" "block" "status and vision effective-config regression markers are missing"
    }

    if ((Test-FileMatches "internal/app/web_server.go" "/api/model/settings[\s\S]*/api/model/settings/models[\s\S]*/api/model/settings/test[\s\S]*/api/model/settings/apply") -and
        (Test-FileMatches "internal/app/web_model_settings_test.go" "TestHandleModelSettingsTestUsesProviderWithoutLeakingAPIKey[\s\S]*TestHandleModelSettingsApplyUpdatesRuntimeStateWithoutLeakingAPIKey[\s\S]*TestHandleModelSettingsModelsListsOpenAICompatibleModelsWithoutLeakingAPIKey") -and
        (Test-FileMatches 'frontend/src/components/settings/SettingsPanel.tsx' '(?s)(?=.*modelProviderOptions)(?=.*fallbackModelProviderDefaults)(?=.*provider_defaults)(?=.*normalizeModelProviderDefaults)(?=.*setModelProviderDefaults)(?=.*handleModelProviderChange)(?=.*baseUrl: defaults\.baseUrl)(?=.*model: defaults\.model)(?=.*apiKey: '''')(?=.*typeof data\.base_url === ''string'' \? data\.base_url : prev\.baseUrl)(?=.*azure)(?=.*local)(?=.*api/model/settings/\$\{action\})(?=.*/api/model/settings/models)(?=.*setModelForm)(?=.*apiKey)')) {
        Add-Check $checks "agent.web.model_settings_runtime_switch" "pass" "web model settings API and UI support runtime provider/model switching without persisting API keys"
    } else {
        Add-Check $checks "agent.web.model_settings_runtime_switch" "block" "web model settings runtime switch regression markers are missing"
    }

    if (Test-FileMatches 'internal/tools/mcp_tools.go' 'MCPReadResourceTool\) CheckPermissions[\s\S]*ModeAcceptEdits[\s\S]*Behavior:\s*"allow"') {
        Add-Check $checks 'agent.mcp.read_resource_permission_boundary' 'block' 'mcp_read_resource must not be auto-allowed by accept_edits'
    } elseif ((Test-FileMatches 'internal/tools/mcp_tools.go' 'MCPReadResourceTool\) CheckPermissions[\s\S]*mcpReadResourcePermission[\s\S]*ModeBypass[\s\S]*ModeDontAsk[\s\S]*MCP resource read requires confirmation') -and
        (Test-FileMatches 'internal/tools/mcp_tools_test.go' 'TestMCPReadResourceTool_CheckPermissionsRequiresConfirmation[\s\S]*access_token[\s\S]*demo-value[\s\S]*ModeAcceptEdits[\s\S]*TestMCPReadResourceTool_UsesPermissionCheckerWithoutResourceURI')) {
        Add-Check $checks 'agent.mcp.read_resource_permission_boundary' 'pass' 'builtin mcp_read_resource requires confirmation and shared audit outside bypass_permissions'
    } else {
        Add-Check $checks 'agent.mcp.read_resource_permission_boundary' 'block' 'builtin mcp_read_resource permission boundary marker is missing'
    }

    if ((Test-FileMatches "internal/tools/tool.go" "safeToolRuntimeInput[\s\S]*case `"mcp_call_tool`"[\s\S]*arguments[\s\S]*<redacted>") -and
        (Test-FileMatches "internal/tools/mcp_tools.go" "MCPCallToolTool\) Execute[\s\S]*argumentCount[\s\S]*redactCommandOutput\(serverName\)[\s\S]*redactCommandOutput\(toolName\)[\s\S]*<redacted, keys=%d>") -and
        (Test-FileMatches "internal/tools/mcp_tools.go" "mcpCallToolRule[\s\S]*redactCommandOutput\(serverName\)[\s\S]*redactCommandOutput\(toolName\)") -and
        (Test-FileMatches "internal/tools/runtime_test.go" "TestExecuteTool_MCPPermissionRequestRedactsArguments[\s\S]*demo-value[\s\S]*<redacted>") -and
        (Test-FileMatches "internal/tools/mcp_tools_test.go" "TestMCPCallTool_ExecuteRedactsArguments[\s\S]*demo-value[\s\S]*<redacted[\s\S]*TestMCPCallTool_RedactsSensitiveServerAndToolNames[\s\S]*TestMCPCallTool_UsesPermissionCheckerWithRedactedTarget")) {
        Add-Check $checks "agent.mcp.runtime_input_redaction" "pass" "mcp_call_tool arguments are redacted before UI, hooks, and placeholder output"
    } else {
        Add-Check $checks "agent.mcp.runtime_input_redaction" "block" "mcp_call_tool runtime argument redaction boundary is missing"
    }

    if ((Test-FileMatches "internal/tools/tool.go" "case `"mcp_read_resource`"[\s\S]*resource_uri") -and
        (Test-FileMatches "internal/tools/mcp_tools.go" "MCPReadResourceTool\) Execute[\s\S]*redactCommandOutput\(serverName\)[\s\S]*redactedRuntimeValueSummary\(resourceURI\)") -and
        (Test-FileMatches "internal/tools/mcp_tools.go" "mcpReadResourceRule[\s\S]*redactCommandOutput\(serverName\)") -and
        (Test-FileMatches "internal/tools/runtime_test.go" "TestExecuteTool_MCPReadResourceRuntimeInputAndOutputRedactsURI[\s\S]*access_token[\s\S]*demo-value[\s\S]*lastPre[\s\S]*lastPostData") -and
        (Test-FileMatches "internal/tools/mcp_tools_test.go" "TestMCPReadResourceTool_RedactsResourceURI[\s\S]*access_token[\s\S]*demo-value[\s\S]*<redacted[\s\S]*TestMCPReadResourceTool_RedactsSensitiveServerName")) {
        Add-Check $checks "agent.mcp.resource_uri_redaction" "pass" "mcp_read_resource URI is redacted before hooks and placeholder output"
    } else {
        Add-Check $checks "agent.mcp.resource_uri_redaction" "block" "mcp_read_resource URI redaction boundary is missing"
    }

    if ((Test-FileMatches "internal/tools/tool.go" "safeToolRuntimeInput[\s\S]*isRemoteMCPToolName[\s\S]*arguments[\s\S]*<redacted>") -and
        (Test-FileMatches "internal/tools/tool.go" "isRemoteMCPToolName[\s\S]*mcp_list_servers[\s\S]*mcp_call_tool[\s\S]*strings\.HasPrefix\(toolName, `"mcp_`"\)") -and
        (Test-FileMatches "internal/mcp/manager_test.go" "TestRemoteToolPermissionRequestRedactsInput[\s\S]*demo-value[\s\S]*private/path[\s\S]*<redacted>")) {
        Add-Check $checks "agent.mcp.remote_runtime_input_redaction" "pass" "remote MCP tool input is redacted before UI and hooks"
    } else {
        Add-Check $checks "agent.mcp.remote_runtime_input_redaction" "block" "remote MCP tool runtime input redaction boundary is missing"
    }

    if ((Test-FileMatches "internal/tools/tool.go" "agent_spawn[\s\S]*prompt[\s\S]*agent_send_message[\s\S]*message") -and
        (Test-FileMatches "internal/tools/agent_tools.go" "AgentSpawnTool\) Execute[\s\S]*redactedRuntimeValueSummary\(prompt\)[\s\S]*AgentSendMessageTool\) Execute[\s\S]*redactedRuntimeValueSummary\(message\)") -and
        (Test-FileMatches "internal/tools/runtime_test.go" "TestExecuteTool_AgentRuntimeInputAndPlaceholderOutputRedactsSensitiveText[\s\S]*api_key=demo-value[\s\S]*private/path[\s\S]*lastPre[\s\S]*lastPostData")) {
        Add-Check $checks "agent.subagent.runtime_input_redaction" "pass" "subagent prompt and message text is redacted before UI, hooks, and placeholder output"
    } else {
        Add-Check $checks "agent.subagent.runtime_input_redaction" "block" "subagent runtime input redaction boundary is missing"
    }

    if ((Test-FileMatches "internal/tools/tool.go" "think[\s\S]*thought[\s\S]*task_create[\s\S]*subject[\s\S]*description[\s\S]*active_form[\s\S]*tool_combo[\s\S]*tool_recommend[\s\S]*task[\s\S]*workflow_run[\s\S]*params[\s\S]*workflow_search[\s\S]*keyword") -and
        (Test-FileMatches "internal/tools/think.go" "redactedRuntimeValueSummary\(thought\)") -and
        (Test-FileMatches "internal/tools/task_tools.go" "redactedRuntimeValueSummary\(subject\)[\s\S]*redactedRuntimeValueSummary\(description\)") -and
        (Test-FileMatches "internal/tools/todo.go" "redactedRuntimeValueSummary\(title\)") -and
        (Test-FileMatches "internal/tools/tool_combo.go" "redactedRuntimeValueSummary\(task\)") -and
        (Test-FileMatches "internal/tools/tool_recommend.go" "redactedRuntimeValueSummary\(task\)") -and
        (Test-FileMatches "internal/tools/workflow.go" "redactedWorkflowValueSummary\(params\)[\s\S]*redactedRuntimeValueSummary\(keyword\)") -and
        (Test-FileMatches "internal/tools/runtime_test.go" "TestExecuteTool_PlanningRuntimeInputAndPlaceholderOutputRedactsSensitiveText[\s\S]*workflow_run_params[\s\S]*workflow_search_keyword")) {
        Add-Check $checks "agent.planning.runtime_input_redaction" "pass" "planning task text is redacted before UI, hooks, and placeholder output"
    } else {
        Add-Check $checks "agent.planning.runtime_input_redaction" "block" "planning tool runtime input redaction boundary is missing"
    }

    if ((Test-FileMatches "internal/tools/runtime_test.go" "TestAuxiliaryToolPlaceholderOutputsRedactSensitiveInputs[\s\S]*TestExecuteTool_AuxiliaryRuntimeInputsRedactSensitiveInputs[\s\S]*api_key=demo-value") -and
        (Test-FileMatches "internal/tools/explain.go" "redactedRuntimeValueSummary\(content\)") -and
        (Test-FileMatches "internal/tools/summarize.go" "redactedRuntimeValueSummary\(content\)") -and
        (Test-FileMatches "internal/tools/code_complete.go" "redactCommandOutput\(filePath\)[\s\S]*redactedRuntimeValueSummary\(contextStr\)") -and
        (Test-FileMatches "internal/tools/security_scan.go" "redactedRuntimeValueSummary\(content\)[\s\S]*redactCommandOutput\(filePath\)") -and
        (Test-FileMatches "internal/tools/tool.go" "case `"explain`", `"summarize`"[\s\S]*case `"security_fix`"[\s\S]*vulnerability")) {
        Add-Check $checks "agent.auxiliary.placeholder_output_redaction" "pass" "auxiliary request and placeholder tools redact sensitive inputs"
    } else {
        Add-Check $checks "agent.auxiliary.placeholder_output_redaction" "block" "auxiliary request or placeholder redaction boundary is missing"
    }

    if (Test-FileMatches "internal/permission/permission.go" 'ToolName:\s*"web_(fetch|search)"[\s\S]*Behavior:\s*"allow"') {
        Add-Check $checks "agent.network.default_allow_boundary" "block" "network tools must not be present in DefaultAllowRules"
    } else {
        Add-Check $checks "agent.network.default_allow_boundary" "pass" "network tools are not auto-allowed by default permission rules"
    }

    if ((Test-FileMatches "internal/tools/web_fetch.go" "func networkToolPermission[\s\S]*ctx\.PermChecker != nil[\s\S]*ctx\.PermChecker\.Check\(toolName, rule, ctx\)") -and
        (Test-FileMatches "internal/tools/new_tools_test.go" "TestWebFetchTool_UsesPermissionCheckerWithSanitizedTarget[\s\S]*web_fetch:https://example\.com:8443") -and
        (Test-FileMatches "internal/tools/new_tools_test.go" "TestWebSearchTool_UsesPermissionCheckerWithoutQueryText[\s\S]*checker\.input != `"web_search`"")) {
        Add-Check $checks "agent.network.permission_checker_audit" "pass" "network tools use shared permission checker with sanitized targets"
    } else {
        Add-Check $checks "agent.network.permission_checker_audit" "block" "network tools must use shared permission checker for audit/replay"
    }

    if ((Test-FileMatches 'internal/tools/browser.go' 'func \(t \*BrowserTool\) CheckPermissions[\s\S]*action == "navigate"[\s\S]*parseBrowserNavigateURL[\s\S]*networkToolPermission\("browser", networkPermissionURLTarget\(navigateURL\), ctx\)') -and
        (Test-FileMatches 'internal/tools/browser.go' 'func parseBrowserNavigateURL[\s\S]*parseWebFetchURL') -and
        (Test-FileMatches 'internal/tools/browser_test.go' 'TestBrowserTool_CheckPermissionsNavigateUsesNetworkTarget[\s\S]*browser:https://example\.com[\s\S]*TestBrowserTool_CheckPermissionsNavigateRejectsSensitiveURL[\s\S]*api_key=demo-value[\s\S]*TestBrowserTool_DoNavigateRejectsSensitiveURLBeforeChrome')) {
        Add-Check $checks "agent.network.browser_navigate_permission_audit" "pass" "browser navigate uses shared network permission target and rejects sensitive URLs before navigation"
    } else {
        Add-Check $checks "agent.network.browser_navigate_permission_audit" "block" "browser navigate permission/audit boundary is missing"
    }

    if ((Test-FileMatches 'internal/tools/browser.go' 'func \(t \*BrowserTool\) Execute[\s\S]*validateBrowserActionBeforeStart\(action, input\)[\s\S]*startChrome') -and
        (Test-FileMatches 'internal/tools/browser.go' 'func validateBrowserActionBeforeStart[\s\S]*case "navigate"[\s\S]*parseBrowserNavigateURL[\s\S]*case "screenshot"') -and
        (Test-FileMatches 'internal/tools/browser_test.go' 'TestBrowserTool_ExecuteRejectsSensitiveNavigateURLBeforeChrome[\s\S]*tool\.started[\s\S]*TestBrowserTool_InvalidAction[\s\S]*invalid action should be rejected before Chrome starts')) {
        Add-Check $checks "agent.network.browser_execute_preflight" "pass" "browser execute validates unsafe actions before starting Chrome"
    } else {
        Add-Check $checks "agent.network.browser_execute_preflight" "block" "browser execute must reject unsafe actions before Chrome startup"
    }

    if (Test-FileMatches "internal/tools/web_fetch.go" "func \(t \*WebFetchTool\) CheckPermissions[\s\S]*ModeAcceptEdits") {
        Add-Check $checks "agent.network.web_fetch_accept_edits_boundary" "block" "web_fetch must not be auto-allowed by accept_edits"
    } elseif ((Test-FileMatches "internal/tools/web_fetch.go" "func \(t \*WebFetchTool\) CheckPermissions[\s\S]*networkToolPermission[\s\S]*networkPermissionURLTarget") -and
        (Test-FileMatches "internal/tools/web_fetch.go" "func networkToolPermission[\s\S]*ModeBypass[\s\S]*bypass_permissions mode[\s\S]*Rule:\s*rule[\s\S]*ModeDontAsk[\s\S]*network access requires confirmation[\s\S]*Rule:\s*rule[\s\S]*ModePlan[\s\S]*network access not allowed in plan mode[\s\S]*Rule:\s*rule") -and
        (Test-FileMatches "internal/tools/new_tools_test.go" "TestWebFetchTool_CheckPermissions[\s\S]*ModePlan[\s\S]*plan mode should deny web_fetch[\s\S]*plan web_fetch decision should keep sanitized rule")) {
        Add-Check $checks "agent.network.web_fetch_accept_edits_boundary" "pass" "web_fetch requires confirmation outside bypass_permissions, denies plan mode network access, and keeps sanitized audit rules"
    } else {
        Add-Check $checks "agent.network.web_fetch_accept_edits_boundary" "block" "web_fetch permission boundary marker is missing"
    }

    if ((Test-FileMatches "internal/tools/web_fetch.go" "parseWebFetchURL[\s\S]*parsed\.User != nil[\s\S]*URL userinfo is not allowed") -and
        (Test-FileMatches "internal/tools/web_fetch.go" "networkPermissionURLTarget[\s\S]*Hostname\(\)[\s\S]*Port\(\)") -and
        (Test-FileMatches "internal/tools/new_tools_test.go" "TestWebFetchTool_ExecuteRejectsURLUserInfo[\s\S]*userinfo[\s\S]*TestWebFetchTool_CheckPermissions[\s\S]*userInfoInput")) {
        Add-Check $checks "agent.network.web_fetch_userinfo_boundary" "pass" "web_fetch rejects URL userinfo and keeps permission target sanitized"
    } else {
        Add-Check $checks "agent.network.web_fetch_userinfo_boundary" "block" "web_fetch userinfo and sanitized target boundary is missing"
    }

    if ((Test-FileMatches "internal/tools/web_fetch.go" "parseWebFetchURL[\s\S]*isSensitiveWebFetchQueryKey[\s\S]*sensitive URL query parameter") -and
        (Test-FileMatches "internal/tools/web_fetch.go" "isSensitiveWebFetchQueryKey[\s\S]*api_key[\s\S]*access_token[\s\S]*client_secret") -and
        (Test-FileMatches "internal/tools/new_tools_test.go" "TestWebFetchTool_ExecuteRejectsSensitiveQuery[\s\S]*client_secret=demo-value[\s\S]*sensitiveQueryInput[\s\S]*api_key=demo-value")) {
        Add-Check $checks "agent.network.web_fetch_sensitive_query_boundary" "pass" "web_fetch rejects sensitive URL query parameters before network access"
    } else {
        Add-Check $checks "agent.network.web_fetch_sensitive_query_boundary" "block" "web_fetch sensitive query boundary is missing"
    }

    if ((Test-FileMatches "internal/tools/web_fetch.go" "safeWebFetchError[\s\S]*networkPermissionURLTarget[\s\S]*strings\.ReplaceAll[\s\S]*redactCommandOutput") -and
        (Test-FileMatches "internal/tools/web_fetch.go" "failed to fetch URL: %s[\s\S]*safeWebFetchError") -and
        (Test-FileMatches "internal/tools/new_tools_test.go" "TestWebFetchTool_ExecuteRedactsFetchErrorURL[\s\S]*private/path[\s\S]*page=[\s\S]*demo-value")) {
        Add-Check $checks "agent.network.web_fetch_error_redaction" "pass" "web_fetch execution errors redact URL path and query details"
    } else {
        Add-Check $checks "agent.network.web_fetch_error_redaction" "block" "web_fetch execution error URL redaction boundary is missing"
    }

    if ((Test-FileMatches "internal/tools/tool.go" "safeToolRuntimeInput[\s\S]*case `"bash`"[\s\S]*redactCommandOutput") -and
        (Test-FileMatches "internal/tools/runtime_test.go" "TestExecuteTool_BashPermissionRequestRedactsSensitiveCommand[\s\S]*Bearer abc123demo[\s\S]*api_key=demo-value[\s\S]*Bearer <redacted>[\s\S]*api_key=<redacted>")) {
        Add-Check $checks "agent.bash.runtime_input_redaction" "pass" "bash permission runtime input is redacted before UI and hooks"
    } else {
        Add-Check $checks "agent.bash.runtime_input_redaction" "block" "bash runtime input redaction boundary is missing"
    }

    if ((Test-FileMatches "internal/tools/tool.go" "permission denied: %s[\s\S]*safePermissionText\(decision\.Reason\)[\s\S]*requires user approval: %s[\s\S]*RequestPermission[\s\S]*Reason:\s*safePermissionText\(decision\.Reason\)[\s\S]*Rule:\s*safePermissionText\(decision\.Rule\)[\s\S]*blocked by hook: %s[\s\S]*safePermissionText\(hookDecision\.Message\)[\s\S]*func safePermissionText") -and
        (Test-FileMatches "internal/tools/builtin.go" 'redactedToolMessage\("\u6C99\u7BB1\u62D2\u7EDD\u547D\u4EE4: %v", err\)') -and
        (Test-FileMatches "internal/tools/runtime_test.go" "TestExecuteTool_RedactsPermissionAndHookMessages[\s\S]*api_key=demo-value[\s\S]*password=demo") -and
        (Test-FileMatches "internal/tools/builtin_test.go" "TestBashTool_RedactsPrepareCommandError[\s\S]*token=demo-value[\s\S]*token=<redacted>")) {
        Add-Check $checks "agent.runtime.decision_message_redaction" "pass" "permission decisions, approvals, hooks, and runtime prepare errors redact sensitive text"
    } else {
        Add-Check $checks "agent.runtime.decision_message_redaction" "block" "runtime decision or hook message redaction boundary is missing"
    }

    if ((Test-FileMatches "internal/tools/tool.go" "safeToolRuntimeInput[\s\S]*redactRuntimeInputSensitiveShapes\(safe\)[\s\S]*func redactRuntimeInputSensitiveShapes[\s\S]*redactCommandOutput\(text\)") -and
        (Test-FileMatches "internal/tools/runtime_test.go" "TestExecuteTool_GenericRuntimeInputRedactsSensitiveShapes[\s\S]*NewReadTool[\s\S]*token=demo-value\.txt[\s\S]*format_json[\s\S]*password=demo")) {
        Add-Check $checks "agent.runtime.generic_input_sensitive_shape_redaction" "pass" "all runtime inputs get a generic secret-shaped redaction fallback"
    } else {
        Add-Check $checks "agent.runtime.generic_input_sensitive_shape_redaction" "block" "generic runtime input sensitive-shape redaction fallback is missing"
    }

    if ((Test-FileMatches "internal/tools/tool.go" "safeToolRuntimeInput[\s\S]*web_fetch[\s\S]*safeWebFetchRuntimeURL[\s\S]*web_search[\s\S]*<redacted>") -and
        (Test-FileMatches "internal/tools/tool.go" "safeWebFetchRuntimeURL[\s\S]*parseWebFetchURL[\s\S]*networkPermissionURLTarget") -and
        (Test-FileMatches "internal/tools/runtime_test.go" "TestExecuteTool_NetworkPermissionRequestRedactsSensitiveInput[\s\S]*page=demo-value[\s\S]*<redacted>") -and
        (Test-FileMatches "internal/tools/web_search.go" "without echoing the query[\s\S]*Web search is not yet implemented")) {
        Add-Check $checks "agent.network.runtime_input_redaction" "pass" "network permission runtime input is redacted before UI and hooks"
    } else {
        Add-Check $checks "agent.network.runtime_input_redaction" "block" "network runtime input redaction boundary is missing"
    }

    if ((Test-FileMatches "internal/tools/tool.go" "safeToolRuntimeInput[\s\S]*case `"browser`"[\s\S]*safeBrowserRuntimeURL[\s\S]*text[\s\S]*selector[\s\S]*prompt[\s\S]*query[\s\S]*keys[\s\S]*case `"desktop`"[\s\S]*observe_prompt") -and
        (Test-FileMatches "internal/tools/tool.go" "safeBrowserRuntimeURL[\s\S]*safeWebFetchRuntimeURL") -and
        (Test-FileMatches "internal/tools/runtime_test.go" "TestSafeToolRuntimeInput_RedactsBrowserAndDesktopFields[\s\S]*browser runtime URL should keep only origin[\s\S]*desktop runtime input leaked sensitive text")) {
        Add-Check $checks "agent.interactive.runtime_input_redaction" "pass" "browser and desktop runtime input is redacted before UI and hooks"
    } else {
        Add-Check $checks "agent.interactive.runtime_input_redaction" "block" "browser/desktop runtime input redaction boundary is missing"
    }

    if ((Test-FileMatches "internal/tools/browser.go" "browserNavigateContent[\s\S]*safeBrowserRuntimeURL[\s\S]*browserTypeContent[\s\S]*redactedRuntimeValueSummary[\s\S]*browserFindContent[\s\S]*browserKeyContent") -and
        (Test-FileMatches "internal/tools/desktop.go" "dangerous hotkey denied[\s\S]*pressed_hotkey[\s\S]*redactedRuntimeValueSummary\(keys\)") -and
        (Test-FileMatches "internal/tools/browser_test.go" "TestBrowserTool_ResultSummariesRedactSensitiveInputs[\s\S]*private/path[\s\S]*private browser text[\s\S]*private-key-sequence") -and
        (Test-FileMatches "internal/tools/desktop_test.go" "TestDesktopToolHotkeyRequiresConfirmedWindow[\s\S]*pressed_hotkey[\s\S]*<redacted[\s\S]*TestDesktopToolDangerousHotkeyErrorDoesNotEchoKeys")) {
        Add-Check $checks "agent.interactive.result_redaction" "pass" "browser and desktop results do not echo sensitive interaction inputs"
    } else {
        Add-Check $checks "agent.interactive.result_redaction" "block" "browser/desktop result redaction boundary is missing"
    }

    if ((Test-FileMatches "internal/tools/web_search.go" "func \(t \*WebSearchTool\) CheckPermissions[\s\S]*networkToolPermission") -and
        (Test-FileMatches "internal/tools/new_tools_test.go" "TestWebSearchTool_CheckPermissions[\s\S]*ModePlan[\s\S]*plan mode should deny web_search[\s\S]*plan web_search decision should keep query-free rule[\s\S]*bypass web_search decision should keep query-free rule")) {
        Add-Check $checks "agent.network.web_search_boundary" "pass" "web_search uses network permission boundary, denies plan mode network access, and keeps query-free audit rules"
    } else {
        Add-Check $checks "agent.network.web_search_boundary" "block" "web_search permission boundary marker is missing"
    }

    if ((Test-FileMatches "internal/permission/permission.go" "matchRules[\s\S]*ModeAcceptEdits") -and
        (Test-FileMatches "internal/permission/permission.go" 'DefaultDenyRules[\s\S]*"batch_delete"') -and
        (Test-FileMatches "internal/permission/permission.go" 'DefaultDenyRules[\s\S]*"format_code"[\s\S]*"test_coverage"') -and
        (Test-FileMatches "internal/permission/permission.go" 'isSensitivePermissionPath[\s\S]*credentials[\s\S]*service-account[\s\S]*\.pem[\s\S]*\.key') -and
        (Test-FileMatches "internal/permission/permission_test.go" "TestEngine_FileMutationHardDeniesPrivateFileNames[\s\S]*credentials\.json[\s\S]*private\.key[\s\S]*system_sensitive_path")) {
        Add-Check $checks "agent.file.accept_edits_deny_priority" "pass" "file mutation deny rules run before accept_edits auto-allow"
    } else {
        Add-Check $checks "agent.file.accept_edits_deny_priority" "block" "file mutation deny rules must run before accept_edits auto-allow"
    }

    if ((Test-FileMatches "internal/tools/tool.go" "func \(b BaseTool\) CheckPermissions[\s\S]*IsReadOnly[\s\S]*side-effect operation requires confirmation") -and
        (-not (Test-FileMatches "internal/tools/tool.go" "func \(b BaseTool\) CheckPermissions[\s\S]*ModeAcceptEdits[\s\S]*Behavior:\s*`"allow`"")) -and
        (Test-FileMatches "internal/tools/builtin_test.go" "TestBaseToolAcceptEditsDoesNotAllowUnknownSideEffects[\s\S]*ModeAcceptEdits[\s\S]*ask")) {
        Add-Check $checks "agent.base.accept_edits_no_default_side_effect_allow" "pass" "BaseTool does not auto-allow unknown side-effect tools in accept_edits"
    } else {
        Add-Check $checks "agent.base.accept_edits_no_default_side_effect_allow" "block" "BaseTool fallback must not auto-allow side-effect tools in accept_edits"
    }

    if ((Test-FileMatches "internal/tools/tool.go" "func \(b BaseTool\) CheckPermissions[\s\S]*ModePlan[\s\S]*write operations not allowed in plan mode[\s\S]*ModeDontAsk[\s\S]*side-effect operation requires confirmation") -and
        (Test-FileMatches "internal/tools/builtin_test.go" "TestBaseToolPlanAndDontAskDenyUnknownSideEffects[\s\S]*ModePlan[\s\S]*ModeDontAsk[\s\S]*deny")) {
        Add-Check $checks "agent.base.plan_dontask_side_effect_deny" "pass" "BaseTool denies unknown side-effect tools in plan and dont_ask modes"
    } else {
        Add-Check $checks "agent.base.plan_dontask_side_effect_deny" "block" "BaseTool fallback must deny side-effect tools in plan and dont_ask modes"
    }

    if ((Test-FileMatches "internal/tools/builtin.go" "GrepTool\) Execute[\s\S]*newGrepCommand[\s\S]*redactCommandOutput\(string\(output\)\)") -and
        (Test-FileMatches "internal/tools/builtin.go" "newGrepCommand[\s\S]*resolveCommandWorkingDir[\s\S]*nonInteractiveCommandEnv\(os\.Environ\(\)\)[\s\S]*WaitDelay") -and
        (Test-FileMatches "internal/tools/builtin_test.go" "TestNewGrepCommandUsesNonInteractiveEnvironment[\s\S]*GIT_TERMINAL_PROMPT=0[\s\S]*NO_COLOR=1")) {
        Add-Check $checks "agent.read.grep_command_boundary" "pass" "grep uses bounded non-interactive search subprocesses"
    } else {
        Add-Check $checks "agent.read.grep_command_boundary" "block" "grep command boundary is incomplete"
    }

    if ((Test-FileMatches "internal/tools/builtin.go" 'ReadTool\) Execute[\s\S]*redactCommandOutput\(err\.Error\(\)\)[\s\S]*redactedToolMessage\("\u8BFB\u53D6\u6587\u4EF6\u5931\u8D25: %v", err\)') -and
        (Test-FileMatches "internal/tools/builtin.go" "GrepTool\) Execute[\s\S]*redactCommandOutput\(err\.Error\(\)\)[\s\S]*GlobTool\) Execute[\s\S]*redactCommandOutput\(rel\)[\s\S]*LSTool\) Execute[\s\S]*redactCommandOutput\(entry\.Name\(\)\)") -and
        (Test-FileMatches "internal/tools/builtin_test.go" "TestReadSearchListTools_RedactSensitivePaths[\s\S]*token=demo\.txt[\s\S]*NewReadTool[\s\S]*NewGrepTool[\s\S]*NewGlobTool[\s\S]*NewLSTool")) {
        Add-Check $checks "agent.read.path_output_redaction" "pass" "read, grep, glob, and ls redact sensitive-looking paths in errors and listings"
    } else {
        Add-Check $checks "agent.read.path_output_redaction" "block" "read/search/list path output redaction boundary is missing"
    }

    if (Test-FileMatches "internal/tools/file_permissions.go" "checkFileMutationPermissions[\s\S]*DefaultDenyRules") {
        Add-Check $checks "agent.file.shared_permission_helper" "pass" "file mutation tools use a shared permission helper"
    } else {
        Add-Check $checks "agent.file.shared_permission_helper" "block" "shared file mutation permission helper is missing"
    }

    if ((Test-FileMatches "internal/tools/file_permissions.go" "denySensitiveFileMutationTargets[\s\S]*permission\.IsSensitivePermissionPath[\s\S]*sensitive file path denied") -and
        (Test-FileMatches "internal/tools/file_mutation_permissions_test.go" "(?s)(?=.*TestFileMutationExecute_DeniesSensitivePathsBeforeFilesystemMutation)(?=.*NewWriteTool)(?=.*NewBatchRenameTool)(?=.*NewBatchMoveTool)(?=.*sensitive file path denied)")) {
        Add-Check $checks "agent.file.execute_sensitive_path_boundary" "pass" "file mutation execution paths reject sensitive targets even if permission checks are bypassed"
    } else {
        Add-Check $checks "agent.file.execute_sensitive_path_boundary" "block" "file mutation execute hard-deny is missing"
    }

    if ((Test-FileMatches "internal/tools/builtin.go" "resolveSafePath[\s\S]*ensureNoSymlinkEscape[\s\S]*filepath\.EvalSymlinks[\s\S]*pathInsideBase") -and
        (Test-FileMatches "internal/tools/builtin_test.go" "TestResolveSafePath_RejectsSymlinkEscape[\s\S]*os\.Symlink[\s\S]*outside-link")) {
        Add-Check $checks "agent.file.symlink_escape_boundary" "pass" "safe path resolution rejects symlink escapes"
    } else {
        Add-Check $checks "agent.file.symlink_escape_boundary" "block" "safe path resolution must reject symlink escapes"
    }

    if (Test-FileMatches "internal/tools/batch_ops.go" "filepath\.Join\(t\.workingDir") {
        Add-Check $checks "agent.file.batch_safe_paths" "block" "batch file tools must not join user paths directly with workingDir"
    } elseif ((Test-FileMatches "internal/tools/batch_ops.go" "(?s)(?=.*resolveBatchTransferPairs)(?=.*resolveSafePath\(workingDir, filePath\))(?=.*resolveSafePath\(workingDir, destinationFile\))(?=.*pairs, errors := resolveBatchTransferPairs)(?=.*if len\(pairs\) > 0 \{[\s\S]*os\.MkdirAll)") -and
        (Test-FileMatches "internal/tools/file_mutation_permissions_test.go" "TestBatchCopyTool_RejectsEscapingSourceWithoutCreatingDestination[\s\S]*TestBatchMoveTool_RejectsEscapingSourceWithoutCreatingDestination")) {
        Add-Check $checks "agent.file.batch_safe_paths" "pass" "batch file tools resolve paths through workspace boundary before creating transfer destinations"
    } else {
        Add-Check $checks "agent.file.batch_safe_paths" "block" "batch file safe path markers are missing"
    }

    if ((Test-FileMatches "internal/tools/batch_ops.go" "redactedToolMessage[\s\S]*BatchReplaceTool[\s\S]*redactCommandOutput\(filePath\)[\s\S]*BatchCopyTool[\s\S]*redactCommandOutput\(pair\.destinationInput\)[\s\S]*BatchMoveTool[\s\S]*redactCommandOutput\(destination\)") -and
        (Test-FileMatches "internal/tools/tool.go" "case `"batch_rename`"[\s\S]*redactRuntimeInputFieldsWithCommandRedactor\(safe, `"files`", `"pattern`", `"replacement`"\)[\s\S]*case `"batch_replace`"[\s\S]*redactRuntimeInputFields\(safe, `"old_text`", `"new_text`"\)[\s\S]*case `"batch_copy`", `"batch_move`"[\s\S]*redactRuntimeInputFieldsWithCommandRedactor\(safe, `"files`", `"destination`"\)") -and
        (Test-FileMatches "internal/tools/file_mutation_permissions_test.go" "TestBatchMutationOutputsRedactSensitivePathsAndText[\s\S]*TestExecuteTool_BatchMutationRuntimeInputRedactsSensitivePathsAndText[\s\S]*batch-runtime-token=demo-value")) {
        Add-Check $checks "agent.file.batch_mutation_output_redaction" "pass" "batch mutation tool output and runtime input redact sensitive values"
    } else {
        Add-Check $checks "agent.file.batch_mutation_output_redaction" "block" "batch mutation output or runtime redaction boundary is missing"
    }

    if ((Test-FileMatches "internal/tools/code_generate.go" "resolveSafePath[\s\S]*CodeGenerateTool\) CheckPermissions") -and
        (Test-FileMatches "internal/tools/format_code.go" "resolveSafePath[\s\S]*FormatCodeTool\) CheckPermissions")) {
        Add-Check $checks "agent.file.generated_and_format_safe_paths" "pass" "code_generate and format_code use safe path and permission checks"
    } else {
        Add-Check $checks "agent.file.generated_and_format_safe_paths" "block" "code_generate and format_code file boundaries are incomplete"
    }

    if ((Test-FileMatches "internal/tools/format_code.go" "newFormatCodeCommand[\s\S]*resolveCommandWorkingDir[\s\S]*nonInteractiveCommandEnv\(os\.Environ\(\)\)[\s\S]*WaitDelay") -and
        (Test-FileMatches "internal/tools/file_mutation_permissions_test.go" "TestNewFormatCodeCommandUsesNonInteractiveEnvironment[\s\S]*gofmt[\s\S]*GIT_TERMINAL_PROMPT=0[\s\S]*NO_COLOR=1")) {
        Add-Check $checks "agent.file.format_code_command_boundary" "pass" "format_code uses bounded non-interactive formatter subprocesses"
    } else {
        Add-Check $checks "agent.file.format_code_command_boundary" "block" "format_code formatter subprocess boundary is incomplete"
    }

    if (Test-FileMatches "internal/tools/test_optimize.go" "TestCoverageTool\) CheckPermissions[\s\S]*checkFileMutationPermissions") {
        Add-Check $checks "agent.file.test_coverage_mutation_boundary" "block" "test_coverage must not be auto-allowed as a plain file mutation because it executes project code"
    } elseif ((Test-FileMatches "internal/tools/test_optimize.go" 'NewBaseTool\("test_coverage"[\s\S]*false,\s*false') -and
        (Test-FileMatches "internal/tools/test_optimize.go" "TestCoverageTool\) CheckPermissions[\s\S]*checkTestExecutionPermission[\s\S]*TestRunTool\) CheckPermissions[\s\S]*checkTestExecutionPermission[\s\S]*TestReportTool\) CheckPermissions[\s\S]*checkTestExecutionPermission") -and
        (Test-FileMatches "internal/tools/test_optimize.go" "checkTestExecutionPermission[\s\S]*ModeBypass[\s\S]*ModeDontAsk[\s\S]*ModePlan[\s\S]*test execution requires confirmation") -and
        (Test-FileMatches "internal/tools/test_optimize.go" "newTestCoverageCommand[\s\S]*resolveCommandWorkingDir[\s\S]*safeTestCommandTarget[\s\S]*nonInteractiveCommandEnv\(os\.Environ\(\)\)[\s\S]*WaitDelay") -and
        (Test-FileMatches "internal/tools/test_optimize.go" "redactCommandOutput\(string\(out\)\)") -and
        (Test-FileMatches "internal/tools/file_mutation_permissions_test.go" "TestTestCoverageToolPermissionBoundary[\s\S]*ModePlan[\s\S]*ModeAcceptEdits[\s\S]*ModeDontAsk[\s\S]*ModeBypass[\s\S]*TestTestExecutionToolsRequireConfirmationInAcceptEdits[\s\S]*TestTestExecutionPermissionRedactsSensitiveOperation[\s\S]*TestNewTestCoverageCommandUsesNonInteractiveEnvironment")) {
        Add-Check $checks "agent.file.test_coverage_mutation_boundary" "pass" "test execution tools require confirmation outside bypass and keep coverage output bounded"
    } else {
        Add-Check $checks "agent.file.test_coverage_mutation_boundary" "block" "test execution permission boundary is incomplete"
    }

    if ((Test-FileMatches "internal/tools/test_optimize.go" "newTestRunCommand[\s\S]*resolveCommandWorkingDir[\s\S]*safeTestCommandTarget[\s\S]*nonInteractiveCommandEnv\(os\.Environ\(\)\)[\s\S]*WaitDelay") -and
        (Test-FileMatches "internal/tools/test_optimize.go" "TestRunTool\) Execute[\s\S]*newTestRunCommand[\s\S]*redactCommandOutput\(string\(out\)\)") -and
        (Test-FileMatches "internal/tools/test_optimize.go" "TestRunTool\) CheckPermissions[\s\S]*checkTestExecutionPermission") -and
        (Test-FileMatches "internal/tools/test_optimize.go" 'NewBaseTool\("test_report"[\s\S]*false,\s*false') -and
        (Test-FileMatches "internal/tools/test_optimize.go" "TestReportTool\) CheckPermissions[\s\S]*filePath != `"`"[\s\S]*read[\s\S]*checkTestExecutionPermission") -and
        (Test-FileMatches "internal/tools/test_optimize.go" "resolveSafePath\(t\.workingDir, filePath\)[\s\S]*readFileContent\(fullPath\)") -and
        (Test-FileMatches "internal/tools/test_optimize.go" "safeTestCommandTarget[\s\S]*resolveSafePath[\s\S]*localTestTarget") -and
        (Test-FileMatches "internal/tools/test_optimize.go" "generateTestReport[\s\S]*html\.EscapeString\(content\)") -and
        (Test-FileMatches "internal/tools/file_mutation_permissions_test.go" "TestNewTestRunCommandUsesNonInteractiveEnvironment[\s\S]*TestTestExecutionCommandsRejectEscapingFilePath[\s\S]*TestTestExecutionCommandsNormalizeLocalGoTargets[\s\S]*TestTestReportToolPermissionBoundary[\s\S]*TestGenerateTestReportEscapesHTMLContent[\s\S]*TestTestAnalysisToolsRejectEscapingInputPaths")) {
        Add-Check $checks "agent.file.test_run_report_command_boundary" "pass" "test_run and test_report use bounded subprocesses, safe input paths, explicit execution permission, and escaped HTML reports"
    } else {
        Add-Check $checks "agent.file.test_run_report_command_boundary" "block" "test_run/test_report command or path boundary is incomplete"
    }

    if ((Test-FileMatches "internal/tools/lint_check.go" 'NewBaseTool\("lint_check"[\s\S]*false,\s*false') -and
        (Test-FileMatches "internal/tools/lint_tool.go" 'NewBaseTool\("lint"[\s\S]*false,\s*false') -and
        (Test-FileMatches "internal/tools/lint_check.go" "LintCheckTool\) Execute[\s\S]*newLintCheckCommand[\s\S]*redactCommandOutput\(string\(out\)\)") -and
        (Test-FileMatches "internal/tools/lint_check.go" "newLintCheckCommand[\s\S]*resolveCommandWorkingDir[\s\S]*resolveSafePath[\s\S]*nonInteractiveCommandEnv\(os\.Environ\(\)\)[\s\S]*WaitDelay") -and
        (Test-FileMatches "internal/tools/lint_tool.go" "LintTool\) Execute[\s\S]*newLintCommand[\s\S]*redactCommandOutput\(string\(out\)\)") -and
        (Test-FileMatches "internal/tools/lint_tool.go" "newLintCommand[\s\S]*resolveCommandWorkingDir[\s\S]*resolveSafePath[\s\S]*nonInteractiveCommandEnv\(os\.Environ\(\)\)[\s\S]*WaitDelay") -and
        (Test-FileMatches "internal/tools/file_mutation_permissions_test.go" "TestLintToolsPermissionBoundary[\s\S]*TestNewLintCommandsUseNonInteractiveEnvironment[\s\S]*TestLintToolsRejectEscapingFilePath")) {
        Add-Check $checks "agent.file.lint_command_boundary" "pass" "lint tools use bounded subprocesses and safe file targets"
    } else {
        Add-Check $checks "agent.file.lint_command_boundary" "block" "lint tool command or path boundary is incomplete"
    }

    if ((Test-FileMatches "internal/tools/dependency_analyze.go" 'NewBaseTool\("dependency_analyze"[\s\S]*false,\s*false') -and
        (Test-FileMatches "internal/tools/dependency_analyze.go" "DependencyAnalyzeTool\) Execute[\s\S]*newDependencyAnalyzeCommand[\s\S]*redactCommandOutput\(string\(out\)\)") -and
        (Test-FileMatches "internal/tools/dependency_analyze.go" "newDependencyAnalyzeCommand[\s\S]*resolveCommandWorkingDir[\s\S]*nonInteractiveCommandEnv\(os\.Environ\(\)\)[\s\S]*WaitDelay") -and
        (Test-FileMatches "internal/tools/dependency_analyze.go" "detectProjectLanguage[\s\S]*resolveCommandWorkingDir") -and
        (Test-FileMatches "internal/tools/file_mutation_permissions_test.go" "TestDependencyAnalyzePermissionBoundary[\s\S]*TestNewDependencyAnalyzeCommandUsesNonInteractiveEnvironment")) {
        Add-Check $checks "agent.file.dependency_analyze_command_boundary" "pass" "dependency_analyze uses bounded subprocesses and validated working directories"
    } else {
        Add-Check $checks "agent.file.dependency_analyze_command_boundary" "block" "dependency_analyze command boundary is incomplete"
    }

	$fileRuntimeInputChecks = @(
		(Invoke-BooleanProbe 'tool_runtime_fields' { Test-FileContainsInOrder 'internal/tools/tool.go' @(
			'case "write":',
			'redactRuntimeInputFieldsWithCommandRedactor(safe, "file_path")',
			'redactRuntimeInputFields(safe, "content")',
			'case "export_to_file":',
			'redactRuntimeInputFieldsWithCommandRedactor(safe, "file_path")',
			'redactRuntimeInputFields(safe, "content")',
			'case "edit":',
			'redactRuntimeInputFieldsWithCommandRedactor(safe, "file_path")',
			'redactRuntimeInputFields(safe, "old_string", "new_string")',
			'case "patch":',
			'redactRuntimeInputFieldsWithCommandRedactor(safe, "file_path")',
			'redactRuntimeInputFields(safe, "change_context", "old_lines", "new_lines")',
			'case "search_replace":',
			'redactRuntimeInputFieldsWithCommandRedactor(safe, "file_path")',
			'redactRuntimeInputFields(safe, "old_text", "new_text")'
		) }),
		(Invoke-BooleanProbe 'export_permission' { Test-FileMatches 'internal/tools/export_output.go' 'ExportToFileTool\) CheckPermissions[\s\S]*checkFileMutationPermissions[\s\S]*export_to_file' }),
		(Invoke-BooleanProbe 'export_redaction_test' { Test-FileMatches 'internal/tools/export_workflow_test.go' 'TestExportToFileTool_ExecuteRedactsContent[\s\S]*api_key=demo-value[\s\S]*redacted' }),
		(Invoke-BooleanProbe 'runtime_redaction_test' { Test-FileMatches 'internal/tools/runtime_test.go' 'TestExecuteTool_FileMutationPermissionRequestRedactsContent[\s\S]*write_content[\s\S]*export_to_file_content[\s\S]*demo-value[\s\S]*edit_strings[\s\S]*patch_lines[\s\S]*search_replace_text' })
	)
	$fileRuntimeInputDetail = Get-BooleanProbeSlowDetail $fileRuntimeInputChecks
	if (Test-BooleanProbeResults $fileRuntimeInputChecks) {
		Add-Check $checks 'agent.file.runtime_input_redaction' 'pass' 'file mutation content fields are redacted before UI and hooks' $fileRuntimeInputDetail
	} else {
		Add-Check $checks 'agent.file.runtime_input_redaction' 'block' 'file mutation runtime input redaction boundary is missing' $fileRuntimeInputDetail
	}

	$fileMutationOutputChecks = @(
		(Invoke-BooleanProbe 'builtin_messages' { Test-FileMatches 'internal/tools/builtin.go' 'redactedToolMessage[\s\S]*\u6587\u4EF6\u5DF2\u5199\u5165[\s\S]*redactedRuntimeValueSummary\(oldStr\)[\s\S]*Patch \u5DF2\u5E94\u7528' }),
		(Invoke-BooleanProbe 'code_generate_description' { Test-FileMatches 'internal/tools/code_generate.go' 'safeDescription := redactCommandOutput\(description\)[\s\S]*generateCode\(safeDescription[\s\S]*"description": safeDescription' }),
		(Invoke-BooleanProbe 'tool_runtime_paths' { Test-FileContainsInOrder 'internal/tools/tool.go' @(
			'case "write":',
			'redactRuntimeInputFieldsWithCommandRedactor(safe, "file_path")',
			'case "create_directory":',
			'redactRuntimeInputFieldsWithCommandRedactor(safe, "path")',
			'case "copy_file", "move_file":',
			'redactRuntimeInputFieldsWithCommandRedactor(safe, "source", "destination")',
			'case "code_generate", "format_code":',
			'redactRuntimeInputFieldsWithCommandRedactor(safe, "file_path")'
		) }),
		(Invoke-BooleanProbe 'mutation_redaction_tests' { Test-FileMatches 'internal/tools/file_mutation_permissions_test.go' 'TestSingleFileMutationOutputsRedactSensitivePathsAndText[\s\S]*token=demo-value[\s\S]*api_key=demo-value[\s\S]*TestCodeGenerateToolRedactsSensitiveDescriptionInOutputAndFile[\s\S]*generated file leaked sensitive description[\s\S]*TestExecuteTool_FileMutationRuntimeInputRedactsSensitivePaths' })
	)
	$fileMutationOutputDetail = Get-BooleanProbeSlowDetail $fileMutationOutputChecks
	if (Test-BooleanProbeResults $fileMutationOutputChecks) {
		Add-Check $checks 'agent.file.mutation_output_redaction' 'pass' 'single-file mutation tool output and runtime paths redact sensitive values' $fileMutationOutputDetail
	} else {
		Add-Check $checks 'agent.file.mutation_output_redaction' 'block' 'file mutation output or runtime path redaction boundary is missing' $fileMutationOutputDetail
	}

	if (Test-FileMatches 'internal/permission/permission.go' 'Pattern:\s*git branch \*') {
		Add-Check $checks 'agent.git.safe_rules_no_branch_wildcard' 'block' 'safe git bash rules must not allow every git branch subcommand'
	} else {
		Add-Check $checks 'agent.git.safe_rules_no_branch_wildcard' 'pass' 'safe git bash rules do not wildcard all git branch subcommands'
	}

	if (Test-FileMatches 'internal/tools/git_permissions.go' 'checkGitSideEffectPermission[\s\S]*ModeDontAsk[\s\S]*ModePlan[\s\S]*git operation requires confirmation') {
		Add-Check $checks 'agent.git.shared_permission_helper' 'pass' 'git side-effect tools use a shared permission helper'
	} else {
		Add-Check $checks 'agent.git.shared_permission_helper' 'block' 'git side-effect permission helper is missing'
	}

	$gitToolCommandHelper = Test-FileMatches -Path 'internal/tools/git_tools.go' -Pattern "toolGitCommandTimeout[\s\S]*newToolGitCommand[\s\S]*resolveCommandWorkingDir[\s\S]*nonInteractiveCommandEnv\(os\.Environ\(\)\)[\s\S]*WaitDelay[\s\S]*runToolGitCommand[\s\S]*toolGitCommandContext[\s\S]*context\.WithTimeout"
	$gitToolCommandTest = Test-FileMatches -Path 'internal/tools/git_permissions_test.go' -Pattern "TestNewToolGitCommandUsesNonInteractiveEnvironment[\s\S]*GIT_TERMINAL_PROMPT=0[\s\S]*GIT_OPTIONAL_LOCKS=0[\s\S]*GIT_PAGER=cat[\s\S]*NO_COLOR=1[\s\S]*TestToolGitCommandContextAddsDefaultTimeout[\s\S]*TestToolGitCommandContextKeepsExistingDeadline"
	if ($gitToolCommandHelper -and $gitToolCommandTest) {
		Add-Check $checks 'agent.git.tool_command_boundary' 'pass' 'git tools use bounded non-interactive subprocesses'
	} else {
		Add-Check $checks 'agent.git.tool_command_boundary' 'block' 'git tool subprocess boundary is incomplete'
	}

	$gitRuntimeOperationRedaction = Test-FileMatches -Path 'internal/tools/git_permissions.go' -Pattern "redactCommandOutput\(strings\.TrimSpace\(operation\)\)"
	$gitRuntimeCommitBoundary = Test-FileMatches -Path 'internal/tools/git_tools.go' -Pattern "operation :=[\s\S]*commit[\s\S]*--add-all[\s\S]*checkGitSideEffectPermission"
	$gitRuntimeToolInputRedaction = Test-FileMatches -Path 'internal/tools/tool.go' -Pattern "git_commit[\s\S]*message[\s\S]*git_auto_commit[\s\S]*message[\s\S]*files[\s\S]*git_analyze_change[\s\S]*files[\s\S]*git_smart_push[\s\S]*git_smart_pull[\s\S]*remote[\s\S]*branch[\s\S]*git_conflict_resolver[\s\S]*file_path[\s\S]*strategy"
	$gitRuntimePermissionRequestTest = Test-FileMatches -Path 'internal/tools/runtime_test.go' -Pattern "TestExecuteTool_GitPermissionRequestRedactsSensitiveInput[\s\S]*api_key=demo-value[\s\S]*token=<redacted>"
	$gitRuntimePathRedactionTest = Test-FileMatches -Path 'internal/tools/runtime_test.go' -Pattern "TestExecuteTool_GitRuntimeInputsRedactSensitivePaths[\s\S]*git_analyze_change[\s\S]*git_conflict_resolver[\s\S]*token=<redacted>[\s\S]*strategy"
	$gitRuntimePermissionOutputTest = Test-FileMatches -Path 'internal/tools/git_permissions_test.go' -Pattern "TestGitPermissionRulesAndPlaceholderOutputsRedactSensitiveInputs[\s\S]*api_key=demo-value[\s\S]*private/path"
	$gitRuntimeAnalysisOutputTest = Test-FileMatches -Path 'internal/tools/git_permissions_test.go' -Pattern "TestGitAnalyzeAndConflictOutputsRedactSensitivePaths[\s\S]*sensitive strategy[\s\S]*TestGitChangeAnalysisFormattingRedactsSensitivePaths[\s\S]*redacted"
	if ($gitRuntimeOperationRedaction -and $gitRuntimeCommitBoundary -and $gitRuntimeToolInputRedaction -and $gitRuntimePermissionRequestTest -and $gitRuntimePathRedactionTest -and $gitRuntimePermissionOutputTest -and $gitRuntimeAnalysisOutputTest) {
		Add-Check $checks 'agent.git.runtime_input_redaction' 'pass' 'git side-effect rules, runtime input, and placeholder output redact sensitive values'
	} else {
		Add-Check $checks 'agent.git.runtime_input_redaction' 'block' 'git side-effect runtime input redaction boundary is missing'
	}

	$gitBranchToolMutationDefinition = Test-FileMatches -Path 'internal/tools/git_tools.go' -Pattern "NewBaseTool\([\s\S]*git_branch[\s\S]*false,\s*false"
	$gitBranchToolPermissionHelper = Test-FileMatches -Path 'internal/tools/git_tools.go' -Pattern "func \(t \*GitBranchTool\) CheckPermissions[\s\S]*git branch list is read-only[\s\S]*unknown git branch action[\s\S]*checkGitSideEffectPermission"
	$gitBranchToolExecutionBoundary = Test-FileMatches -Path 'internal/tools/git_tools.go' -Pattern "validateGitBranchNameForAction[\s\S]*checkout[\s\S]*-b[\s\S]*checkout[\s\S]*branch[\s\S]*-d[\s\S]*func validateGitBranchName[\s\S]*check-ref-format[\s\S]*--branch"
	$gitBranchToolExecutionTest = Test-FileMatches -Path 'internal/tools/git_permissions_test.go' -Pattern "TestGitBranchToolExecutesCreateSwitchDeleteWithValidatedBranchName[\s\S]*feature/test[\s\S]*TestGitBranchToolRejectsInvalidBranchNameBeforeMutation[\s\S]*bad\.\.name[\s\S]*invalid branch error leaked input branch name[\s\S]*TestGitBranchToolRejectsUnknownActionWithoutLeakingInput"
	if ($gitBranchToolMutationDefinition -and $gitBranchToolPermissionHelper -and $gitBranchToolExecutionBoundary -and $gitBranchToolExecutionTest) {
		Add-Check $checks 'agent.git.branch_tool_permission_boundary' 'pass' 'git_branch is not globally read-only and validates mutating branch actions'
	} else {
		Add-Check $checks 'agent.git.branch_tool_permission_boundary' 'block' 'git_branch permission boundary is incomplete'
	}

	$gitCommitPermissionHelper = Test-FileMatches -Path 'internal/tools/git_tools.go' -Pattern "func \(t \*GitCommitTool\) CheckPermissions[\s\S]*checkGitSideEffectPermission"
	$gitAutoCommitPermissionHelper = Test-FileMatches -Path 'internal/tools/git_workflow.go' -Pattern "GitAutoCommitTool\) CheckPermissions[\s\S]*checkGitSideEffectPermission"
	$gitSmartPushPermissionHelper = Test-FileMatches -Path 'internal/tools/git_workflow.go' -Pattern "GitSmartPushTool\) CheckPermissions[\s\S]*checkGitSideEffectPermission"
	$gitSmartPullPermissionHelper = Test-FileMatches -Path 'internal/tools/git_workflow.go' -Pattern "GitSmartPullTool\) CheckPermissions[\s\S]*checkGitSideEffectPermission"
	$gitConflictResolverPermissionHelper = Test-FileMatches -Path 'internal/tools/git_workflow.go' -Pattern "GitConflictResolverTool\) CheckPermissions[\s\S]*checkGitSideEffectPermission"
	if ($gitCommitPermissionHelper -and $gitAutoCommitPermissionHelper -and $gitSmartPushPermissionHelper -and $gitSmartPullPermissionHelper -and $gitConflictResolverPermissionHelper) {
		Add-Check $checks 'agent.git.side_effect_tools_confirm' 'pass' 'git side-effect tools require explicit confirmation outside bypass'
	} else {
		Add-Check $checks 'agent.git.side_effect_tools_confirm' 'block' 'git side-effect tools must not be auto-allowed by accept_edits'
	}

	$preCommitPrintSecretPattern = [string]::Concat("Test-SecretDiff", "[\s\S]*", "Write-Host ", [char]92, [char]36, "_.Line")
	$preCommitRedactedSecretPattern = [string]::Concat("possible secret found in diff output", [char]59, " redacted")
	$preCommitPrintsSecretLine = Test-FileMatches -Path 'scripts/pre-commit-local.ps1' -Pattern $preCommitPrintSecretPattern
	$preCommitReportsRedactedSecret = Test-FileMatches -Path 'scripts/pre-commit-local.ps1' -Pattern $preCommitRedactedSecretPattern
	if ($preCommitPrintsSecretLine) {
		Add-Check $checks "agent.script.precommit_diff_secret_output_redacted" "block" "pre-commit diff secret scan must not print matching secret lines"
	} elseif ($preCommitReportsRedactedSecret) {
		Add-Check $checks "agent.script.precommit_diff_secret_output_redacted" "pass" "pre-commit diff secret scan reports redacted match count"
	} else {
		Add-Check $checks "agent.script.precommit_diff_secret_output_redacted" "block" "pre-commit diff secret scan redacted output marker is missing"
	}

	try {
		$impactPlanOutput = Invoke-ScriptBlockText 'scripts/test-impact-plan.ps1 -ChangedFiles internal/release/onboarding.go' {
			& 'scripts/test-impact-plan.ps1' -ChangedFiles 'internal/release/onboarding.go'
		}
		if ($impactPlanOutput -match 'Focused Go checks' -and $impactPlanOutput -match 'RunnerProjectOnboardingSmoke') {
			Add-Check $checks 'agent.script.impact_release_onboarding_focused_go_output' 'pass' 'impact plan focused Go output appears for release onboarding changes'
		} else {
			Add-Check $checks 'agent.script.impact_release_onboarding_focused_go_output' 'block' 'impact plan focused Go output is missing for release onboarding changes'
		}
	} catch {
		Add-Check $checks 'agent.script.impact_release_onboarding_focused_go_output' 'block' 'impact plan focused Go output check failed' $_.Exception.Message
	}

	$absoluteFrontendPackagePath = Join-Path ([string]$repoRoot) 'frontend\package.json'

	try {
		$frontendDependencyOutput = Invoke-ScriptBlockText 'scripts/test-impact-plan.ps1 -ChangedFiles frontend/package.json' {
			& 'scripts/test-impact-plan.ps1' -ChangedFiles $absoluteFrontendPackagePath
		}
		$frontendNpmCiNeedle = [string]::Concat('cd frontend ', [char]38, [char]38, ' npm ci')
		$frontendLintNeedle = [string]::Concat('cd frontend ', [char]38, [char]38, ' npm run lint')
		$npmCiIndex = $frontendDependencyOutput.IndexOf($frontendNpmCiNeedle)
		$lintIndex = $frontendDependencyOutput.IndexOf($frontendLintNeedle)
		if ($npmCiIndex -ge 0 -and $lintIndex -gt $npmCiIndex) {
			Add-Check $checks 'agent.script.impact_frontend_dependency_install_output' 'pass' 'impact plan lists npm ci before frontend lint for absolute dependency manifest paths'
		} else {
			Add-Check $checks 'agent.script.impact_frontend_dependency_install_output' 'block' 'impact plan npm ci output is missing or ordered after frontend lint for absolute paths'
		}
	} catch {
		Add-Check $checks "agent.script.impact_frontend_dependency_install_output" "block" "impact plan frontend dependency output check failed" $_.Exception.Message
	}

	try {
		$preCommitFrontendDependencyOutput = Invoke-ScriptBlockText "scripts/pre-commit-local.ps1 -PlanOnly -PlanOnlyNoScan -ChangedFiles frontend/package.json" {
			& "scripts/pre-commit-local.ps1" -PlanOnly -PlanOnlyNoScan -ChangedFiles $absoluteFrontendPackagePath
		}
		$frontendNpmCiNeedle = [string]::Concat("cd frontend ", [char]38, [char]38, " npm ci")
		$frontendLintNeedle = [string]::Concat("cd frontend ", [char]38, [char]38, " npm run lint")
		$preCommitNpmCiIndex = $preCommitFrontendDependencyOutput.IndexOf($frontendNpmCiNeedle)
		$preCommitLintIndex = $preCommitFrontendDependencyOutput.IndexOf($frontendLintNeedle)
		if ($preCommitNpmCiIndex -ge 0 -and $preCommitLintIndex -gt $preCommitNpmCiIndex) {
			Add-Check $checks "agent.script.precommit_frontend_dependency_install_output" "pass" "pre-commit plan lists npm ci before frontend lint for absolute dependency manifest paths"
		} else {
			Add-Check $checks "agent.script.precommit_frontend_dependency_install_output" "block" "pre-commit plan npm ci output is missing or ordered after frontend lint for absolute paths"
		}
	} catch {
		Add-Check $checks "agent.script.precommit_frontend_dependency_install_output" "block" "pre-commit frontend dependency output check failed" $_.Exception.Message
	}

	try {
		$preCommitWeeklyDocsOutput = Invoke-ScriptBlockText "scripts/pre-commit-local.ps1 -PlanOnly -PlanOnlyNoScan -ChangedFiles docs/PERSONAL_WEEKLY_CHECKLIST.md" {
			& "scripts/pre-commit-local.ps1" -PlanOnly -PlanOnlyNoScan -ChangedFiles "docs\PERSONAL_WEEKLY_CHECKLIST.md"
		}
		$weeklyIndex = $preCommitWeeklyDocsOutput.IndexOf("scripts/personal-weekly-maintenance.ps1 -Quick -SkipFrontendPerf")
		$cleanupIndex = $preCommitWeeklyDocsOutput.IndexOf("scripts/clean-local-artifacts.ps1")
		if ($weeklyIndex -ge 0 -and $cleanupIndex -gt $weeklyIndex) {
			Add-Check $checks "agent.script.precommit_weekly_docs_output" "pass" "pre-commit plan lists weekly maintenance and cleanup preview for weekly checklist docs"
		} else {
			Add-Check $checks "agent.script.precommit_weekly_docs_output" "block" "pre-commit plan is missing weekly maintenance or cleanup preview for weekly checklist docs"
		}
	} catch {
		Add-Check $checks "agent.script.precommit_weekly_docs_output" "block" "pre-commit weekly checklist docs output check failed" $_.Exception.Message
	}

	try {
		$preCommitSelfUseDocsOutput = Invoke-ScriptBlockText "scripts/pre-commit-local.ps1 -PlanOnly -PlanOnlyNoScan -ChangedFiles docs/PERSONAL_SELF_USE_MAINTENANCE.md" {
			& "scripts/pre-commit-local.ps1" -PlanOnly -PlanOnlyNoScan -ChangedFiles "docs\PERSONAL_SELF_USE_MAINTENANCE.md"
		}
		$cleanupIndex = $preCommitSelfUseDocsOutput.IndexOf("scripts/clean-local-artifacts.ps1")
		$pushGateIndex = $preCommitSelfUseDocsOutput.IndexOf("scripts/personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf")
		$quickCheckIndex = $preCommitSelfUseDocsOutput.IndexOf("scripts/personal-quick-check.ps1 -FastOnly")
		if ($cleanupIndex -ge 0 -and $pushGateIndex -gt $cleanupIndex -and $quickCheckIndex -gt $pushGateIndex) {
			Add-Check $checks "agent.script.precommit_self_use_docs_output" "pass" "pre-commit plan lists cleanup, push gate, and quick check for self-use maintenance docs"
		} else {
			Add-Check $checks "agent.script.precommit_self_use_docs_output" "block" "pre-commit plan is missing cleanup, push gate, or quick check for self-use maintenance docs"
		}
	} catch {
		Add-Check $checks "agent.script.precommit_self_use_docs_output" "block" "pre-commit self-use docs output check failed" $_.Exception.Message
	}

	try {
		$preCommitDocsIndexOutput = Invoke-ScriptBlockText "scripts/pre-commit-local.ps1 -PlanOnly -PlanOnlyNoScan -ChangedFiles docs/INDEX.md" {
			& "scripts/pre-commit-local.ps1" -PlanOnly -PlanOnlyNoScan -ChangedFiles "docs\INDEX.md"
		}
		if ($preCommitDocsIndexOutput -match "scripts/personal-doctor\.ps1") {
			Add-Check $checks "agent.script.precommit_docs_index_doctor_output" "pass" "pre-commit plan lists doctor for docs index changes"
		} else {
			Add-Check $checks "agent.script.precommit_docs_index_doctor_output" "block" "pre-commit plan is missing doctor for docs index changes"
		}
	} catch {
		Add-Check $checks "agent.script.precommit_docs_index_doctor_output" "block" "pre-commit docs index doctor output check failed" $_.Exception.Message
	}

	try {
		$preCommitGitIgnoreOutput = Invoke-ScriptBlockText "scripts/pre-commit-local.ps1 -PlanOnly -PlanOnlyNoScan -ChangedFiles .gitignore" {
			& "scripts/pre-commit-local.ps1" -PlanOnly -PlanOnlyNoScan -ChangedFiles ".gitignore"
		}
		if ($preCommitGitIgnoreOutput -match "scripts/agent-regression-check\.ps1") {
			Add-Check $checks "agent.script.precommit_gitignore_agent_regression_output" "pass" "pre-commit plan lists agent regression for gitignore changes"
		} else {
			Add-Check $checks "agent.script.precommit_gitignore_agent_regression_output" "block" "pre-commit plan is missing agent regression for gitignore changes"
		}
	} catch {
		Add-Check $checks "agent.script.precommit_gitignore_agent_regression_output" "block" "pre-commit gitignore agent regression output check failed" $_.Exception.Message
	}

	try {
		$preCommitCleanupOutput = Invoke-ScriptBlockText "scripts/pre-commit-local.ps1 -PlanOnly -PlanOnlyNoScan -ChangedFiles scripts/clean-local-artifacts.ps1" {
			& "scripts/pre-commit-local.ps1" -PlanOnly -PlanOnlyNoScan -ChangedFiles "scripts\clean-local-artifacts.ps1"
		}
		$cleanupIndex = $preCommitCleanupOutput.IndexOf("scripts/clean-local-artifacts.ps1")
		$agentRegressionIndex = $preCommitCleanupOutput.IndexOf("scripts/agent-regression-check.ps1")
		if ($cleanupIndex -ge 0 -and $agentRegressionIndex -gt $cleanupIndex) {
			Add-Check $checks "agent.script.precommit_cleanup_script_output" "pass" "pre-commit plan lists cleanup preview and agent regression for cleanup script changes"
		} else {
			Add-Check $checks "agent.script.precommit_cleanup_script_output" "block" "pre-commit plan is missing cleanup preview or agent regression for cleanup script changes"
		}
	} catch {
		Add-Check $checks "agent.script.precommit_cleanup_script_output" "block" "pre-commit cleanup script output check failed" $_.Exception.Message
	}

	try {
		$preCommitContextPackOutput = Invoke-ScriptBlockText "scripts/pre-commit-local.ps1 -PlanOnly -PlanOnlyNoScan -ChangedFiles scripts/update-agent-context-pack.ps1" {
			& "scripts/pre-commit-local.ps1" -PlanOnly -PlanOnlyNoScan -ChangedFiles "scripts\update-agent-context-pack.ps1"
		}
		$contextPackIndex = $preCommitContextPackOutput.IndexOf("scripts/update-agent-context-pack.ps1")
		$agentRegressionIndex = $preCommitContextPackOutput.IndexOf("scripts/agent-regression-check.ps1")
		if ($contextPackIndex -ge 0 -and $agentRegressionIndex -gt $contextPackIndex) {
			Add-Check $checks "agent.script.precommit_context_pack_output" "pass" "pre-commit plan lists context pack generation and agent regression for context pack generator changes"
		} else {
			Add-Check $checks "agent.script.precommit_context_pack_output" "block" "pre-commit plan is missing context pack generation or agent regression for context pack generator changes"
		}
	} catch {
		Add-Check $checks "agent.script.precommit_context_pack_output" "block" "pre-commit context pack output check failed" $_.Exception.Message
	}

	foreach ($script in @("scripts/update-repo-map.ps1", "scripts/update-agent-context-pack.ps1", "scripts/record-ai-change.ps1", "scripts/summarize-ai-changes.ps1", "scripts/summarize-worktree-changes.ps1", "scripts/export-worktree-review-plan.ps1", "scripts/record-worktree-review-decision.ps1", "scripts/export-agent-review-summary.ps1", "scripts/summarize-wake-state.ps1", "scripts/show-wake-state.ps1", "scripts/check-local-config.ps1", "scripts/check-provider-connection.ps1", "scripts/check-provider-models.ps1", "scripts/check-local-upgrade.ps1", "scripts/clean-local-artifacts.ps1", "scripts/agent-behavior-fixtures.ps1")) {
		$checkId = "agent.script." + [string]$script
		if (Test-Path $script -PathType Leaf) {
			$message = ([string]$script) + " exists"
			Add-Check $checks $checkId "pass" $message
		} else {
			$message = ([string]$script) + " is missing"
			Add-Check $checks $checkId "block" $message
		}
	}

	Initialize-GitIgnoreCache @($ignoredLocalArtifacts + $sensitiveIgnoredPaths)
	Add-Check $checks "agent.ignore.cache" "pass" "git ignore cache initialized" "local_artifacts=$($ignoredLocalArtifacts.Count) sensitive=$($sensitiveIgnoredPaths.Count)"
	foreach ($path in $ignoredLocalArtifacts) {
		$checkId = "agent.ignore." + [string]$path
		if (Test-GitIgnored $path) {
			$message = ([string]$path) + " is ignored by git"
			Add-Check $checks $checkId "pass" $message
		} else {
			$message = ([string]$path) + " must be ignored by git"
			Add-Check $checks $checkId "block" $message
		}
	}

	foreach ($path in $sensitiveIgnoredPaths) {
		$checkId = "agent.sensitive_ignore." + [string]$path
		if (Test-GitIgnored $path) {
			$message = ([string]$path) + " is ignored by git"
			Add-Check $checks $checkId "pass" $message
		} else {
			$message = ([string]$path) + " is not ignored by git"
			Add-Check $checks $checkId "block" $message
		}
	}

	$trustFreshRepoMapForFixtures = $false
	if (-not $SkipRepoMapGeneration) {
		try {
			$repoMapDetail = ""
			if ($TrustFreshRepoMap -and (Test-TrustedRepoMap ".alaric/repo-map.md")) {
				$repoMapDetail = "source=trusted_fresh"
			} else {
				$repoMapOutput = Invoke-ScriptBlockText "scripts/update-repo-map.ps1" {
					& "scripts/update-repo-map.ps1"
				}
				if (-not $Quiet -and -not [string]::IsNullOrWhiteSpace($repoMapOutput)) {
					Write-Host $repoMapOutput
				}
				if ($repoMapOutput -match "cache=reused") {
					$repoMapDetail = "source=generated cache=reused"
				} else {
					$repoMapDetail = "source=generated"
				}
			}
			if (Test-Path ".alaric/repo-map.md" -PathType Leaf) {
				$trustFreshRepoMapForFixtures = $true
				Add-Check $checks "agent.repo_map" "pass" "repo map available" $repoMapDetail
				$repoMapContent = Read-Utf8TextCached ".alaric/repo-map.md"
				if ($repoMapContent -match "(?m)^- (func|type|export|const|function) [A-Za-z_`$][A-Za-z0-9_`$]*:L\d+") {
					Add-Check $checks "agent.repo_map_symbols" "pass" "repo map includes readable symbol labels"
				} else {
					Add-Check $checks "agent.repo_map_symbols" "block" "repo map symbol labels are missing or malformed"
				}
				$repoMapEntryPatterns = @(
					"scripts/update-repo-map\.ps1",
					"scripts/update-agent-context-pack\.ps1",
					"scripts/agent-regression-check\.ps1",
					"scripts/pre-commit-local\.ps1",
					"scripts/record-ai-change\.ps1",
					"scripts/summarize-ai-changes\.ps1",
					"scripts/summarize-wake-state\.ps1",
					"scripts/show-wake-state\.ps1",
					"scripts/check-local-config\.ps1",
					"scripts/check-local-upgrade\.ps1",
					"scripts/watch-process-health\.ps1"
				)
				$missingRepoMapEntries = @($repoMapEntryPatterns | Where-Object { $repoMapContent -notmatch $_ })
				if ($missingRepoMapEntries.Count -eq 0) {
					Add-Check $checks "agent.repo_map_common_entrypoints" "pass" "repo map includes agent maintenance entrypoints"
                } else {
					$missingRepoMapEntryDetail = $missingRepoMapEntries -join ", "
					Add-Check $checks "agent.repo_map_common_entrypoints" "block" "repo map is missing agent maintenance entrypoints" $missingRepoMapEntryDetail
				}
			} else {
				Add-Check $checks "agent.repo_map" "block" "repo map was not generated"
			}
		} catch {
			Add-Check $checks "agent.repo_map" "block" "repo map generation failed" $_.Exception.Message
		}
	} else {
		Add-Check $checks "agent.repo_map" "review" "repo map generation skipped"
	}

    try {
		$behaviorFixtureArguments = @()
		$behaviorFixtureDescription = "scripts/agent-behavior-fixtures.ps1"
		if ($trustFreshRepoMapForFixtures) {
			$behaviorFixtureArguments += "-TrustFreshRepoMap"
			$behaviorFixtureDescription = "scripts/agent-behavior-fixtures.ps1 -TrustFreshRepoMap"
		}
		$behaviorFixtureOutput = Invoke-ScriptBlockText $behaviorFixtureDescription {
			& "scripts/agent-behavior-fixtures.ps1" @behaviorFixtureArguments
		}
        if (-not $Quiet -and -not [string]::IsNullOrWhiteSpace($behaviorFixtureOutput)) {
            Write-Host $behaviorFixtureOutput
        }
        $behaviorFixtureDetail = Get-BehaviorFixtureSlowDetail $behaviorFixtureOutput
		Add-Check $checks "agent.behavior_fixtures" "pass" "agent behavior fixtures passed" $behaviorFixtureDetail
	} catch {
		Add-Check $checks "agent.behavior_fixtures" "block" "agent behavior fixtures failed" $_.Exception.Message
	}

	$trackedPrivate = @(git ls-files -- @trackedPrivatePatterns)
	if ($LASTEXITCODE -ne 0) {
		throw ("git ls-files private patterns failed with exit code {0}" -f $LASTEXITCODE)
	}
	if ($trackedPrivate.Count -eq 0) {
		Add-Check $checks "agent.private_tracked_files" "pass" "no known private files are tracked"
	} else {
		$trackedPrivateDetail = $trackedPrivate -join ", "
		Add-Check $checks "agent.private_tracked_files" "block" "known private files are tracked" $trackedPrivateDetail
	}

	$blockCount = @($checks | Where-Object { $_.status -eq "block" }).Count
	$reviewCount = @($checks | Where-Object { $_.status -eq "review" }).Count
	$passCount = @($checks | Where-Object { $_.status -eq "pass" }).Count
	$summary = "pass"
	if ($blockCount -gt 0) {
		$summary = "block"
	} elseif ($reviewCount -gt 0) {
		$summary = "review"
	}
    $durationMs = [int64]$script:AgentRegressionStopwatch.ElapsedMilliseconds
    $slowChecks = @($checks |
        Sort-Object -Property @{ Expression = { [int64]$_.duration_ms }; Descending = $true } |
        Select-Object -First 10 |
        ForEach-Object {
            ConvertTo-CheckSummary $_
        })
    $attentionChecks = @($checks |
        Where-Object { [string]$_.status -eq "block" -or [string]$_.status -eq "review" } |
        Select-Object -First 5 |
        ForEach-Object {
            ConvertTo-CheckSummary $_
        })
    $sensitivePolicy = [ordered]@{
        stores_secret_value = $false
        stores_full_output  = $false
        stores_diff_content = $false
        output_git_ignored  = $true
    }
    $report = [ordered]@{
        schema_version = 1
		generated_at = (Get-Date).ToString("o")
        status = $summary
        pass_count = $passCount
        review_count = $reviewCount
        block_count = $blockCount
        duration_ms = $durationMs
        skip_repo_map_generation = [bool]$SkipRepoMapGeneration
        trust_fresh_repo_map = [bool]$TrustFreshRepoMap
        checks = @($checks)
        slow_checks = @($slowChecks)
        sensitive_policy = $sensitivePolicy
    }
    $summaryReport = [ordered]@{
        schema_version = 1
        generated_at = [string]$report.generated_at
        status = $summary
        pass_count = $passCount
        review_count = $reviewCount
        block_count = $blockCount
        duration_ms = $durationMs
        skip_repo_map_generation = [bool]$SkipRepoMapGeneration
        trust_fresh_repo_map = [bool]$TrustFreshRepoMap
        attention_checks = @($attentionChecks)
        slow_checks = @($slowChecks)
        sensitive_policy = $sensitivePolicy
    }
    $jsonText = $report | ConvertTo-Json -Depth 8
    $reportPath = ""
    $summaryReportPath = ""
    if (-not [string]::IsNullOrWhiteSpace($OutputPath)) {
        $reportPath = if ([System.IO.Path]::IsPathRooted($OutputPath)) { [System.IO.Path]::GetFullPath($OutputPath) } else { [System.IO.Path]::GetFullPath((Join-Path $repoRoot $OutputPath)) }
        Assert-SafeReportPath $reportPath
        $reportDir = Split-Path -Parent $reportPath
        if (-not [string]::IsNullOrWhiteSpace($reportDir)) {
            New-Item -ItemType Directory -Force -Path $reportDir | Out-Null
        }
        $summaryReportPath = Get-SummaryReportPath $reportPath
        Assert-SafeReportPath $summaryReportPath
        $summaryReport.summary_of = ConvertTo-SafeText (Get-RelativeRepoPath $reportPath)
        $summaryReport.output_path = ConvertTo-SafeText (Get-RelativeRepoPath $summaryReportPath)
        Write-Utf8TextFile $reportPath $jsonText
        Write-Utf8TextFile $summaryReportPath ($summaryReport | ConvertTo-Json -Depth 8)
    }

	if ($Json) {
		$jsonText
	} else {
		$summaryLine = "agent-regression-check:{0} pass={1} review={2} block={3} duration_ms={4}" -f $summary, $passCount, $reviewCount, $blockCount, $durationMs
		Write-Host $summaryLine
        if ($Quiet) {
            foreach ($check in $attentionChecks) {
                $detail = Get-ConsoleCheckDetailSuffix $check
                $checkLine = "[attention] {0}: {1}{2} duration_ms={3}" -f $check.id, $check.message, $detail, $check.duration_ms
                Write-Host $checkLine
            }
            foreach ($check in @($slowChecks | Select-Object -First 5)) {
                $detail = Get-ConsoleCheckDetailSuffix $check
                $checkLine = "[slow] {0}: {1}{2} duration_ms={3}" -f $check.id, $check.message, $detail, $check.duration_ms
                Write-Host $checkLine
            }
        } else {
		    foreach ($check in $checks) {
			    $detail = Get-ConsoleCheckDetailSuffix $check
			    $checkLine = "[{0}] {1}: {2}{3} duration_ms={4}" -f $check.status, $check.id, $check.message, $detail, $check.duration_ms
			    Write-Host $checkLine
		    }
        }
		if (-not [string]::IsNullOrWhiteSpace($reportPath)) {
			$reportDisplayPath = $reportPath
			if (Test-PathInsideRepo $reportPath) {
				$reportDisplayPath = Get-RelativeRepoPath $reportPath
			}
			$safeReportDisplayPath = ConvertTo-SafeText $reportDisplayPath
			$reportLine = "agent-regression-check:report " + $safeReportDisplayPath
            if (-not [string]::IsNullOrWhiteSpace($summaryReportPath) -and (Test-PathInsideRepo $summaryReportPath)) {
                $reportLine = $reportLine + " summary=" + (ConvertTo-SafeText (Get-RelativeRepoPath $summaryReportPath))
            }
			Write-Host $reportLine
		}
	}

    if ($blockCount -gt 0) {
        exit 1
    }
} finally {
    Pop-Location
}
