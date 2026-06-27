param(
    [switch]$SkipContextPackGeneration,
    [switch]$TrustFreshRepoMap
)

$ErrorActionPreference = "Stop"

$scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$repoRoot = Resolve-Path (Join-Path $scriptDir "..")
$script:FixtureStopwatch = [System.Diagnostics.Stopwatch]::StartNew()
$script:LastCheckElapsedMs = 0
$script:GitIgnoreCache = @{}
$script:GitIgnoreVerifiedFalse = @{}
$script:FileTextCache = @{}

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

    $elapsedMs = [int64]$script:FixtureStopwatch.ElapsedMilliseconds
    $durationMs = $elapsedMs - [int64]$script:LastCheckElapsedMs
    if ($durationMs -lt 0) {
        $durationMs = 0
    }
    $script:LastCheckElapsedMs = $elapsedMs
    $Checks.Add((New-Check $Id $Status $Message $Detail $elapsedMs $durationMs)) | Out-Null
}

function Read-Utf8TextCached {
    param([string]$Path)

    $fullPath = (Resolve-Path -LiteralPath $Path).Path
    if (-not $script:FileTextCache.ContainsKey($fullPath)) {
        $script:FileTextCache[$fullPath] = [System.IO.File]::ReadAllText($fullPath, [System.Text.Encoding]::UTF8)
    }
    return [string]$script:FileTextCache[$fullPath]
}

function Test-FileContains {
    param(
        [string]$Path,
        [string]$Pattern
    )

    if (-not (Test-Path $Path -PathType Leaf)) {
        return $false
    }
    return (Read-Utf8TextCached $Path).Contains($Pattern)
}

function ConvertFrom-CodePointList {
    param([int[]]$CodePoints)

    return (($CodePoints | ForEach-Object { [char]$_ }) -join "")
}

function Test-FileContainsUtf8Text {
    param(
        [string]$Path,
        [string[]]$ExpectedText
    )

    if (-not (Test-Path $Path -PathType Leaf)) {
        return $false
    }

    $content = Read-Utf8TextCached $Path
    foreach ($text in $ExpectedText) {
        if (-not $content.Contains($text)) {
            return $false
        }
    }
    return $true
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

function Test-FreshContextPack {
    param([string]$Path)

    if (-not (Test-Path $Path -PathType Leaf)) {
        return $false
    }

    $content = Read-Utf8TextCached $Path
    if (-not $content.Contains("Generated by: scripts/update-agent-context-pack.ps1")) {
        return $false
    }

    $contextPackItem = Get-Item -LiteralPath $Path
    $contextPackSourcePaths = @(
        "AGENTS.md",
        "docs/PERSONAL_WORKING_RULES.md",
        "docs/PROJECT_CONTEXT_SUMMARY.md",
        "docs/PERSONAL_TESTING_TIERS.md",
        "DEV_PROGRESS.md",
        "docs/MCP_SECURITY_POLICY.md",
        "docs/LSP_CONTEXT_POLICY.md",
        "scripts/update-agent-context-pack.ps1"
    )
    foreach ($sourcePath in $contextPackSourcePaths) {
        if (-not (Test-Path $sourcePath -PathType Leaf)) {
            return $false
        }
        $sourceItem = Get-Item -LiteralPath $sourcePath
        if ($sourceItem.LastWriteTimeUtc -gt $contextPackItem.LastWriteTimeUtc) {
            return $false
        }
    }
    return $true
}

$ignoredLocalArtifacts = @(
    ".alaric/repo-map.md",
    ".alaric/context/agent-context.md",
    ".alaric/changes/probe.md",
    ".alaric/worktree/probe.json",
    ".alaric/workflows/probe.json",
    ".alaric/doctor/probe.json",
    ".alaric/config/probe.json",
    ".alaric/provider/probe.json",
    ".alaric/upgrade/probe.json",
    ".alaric/race/probe.json",
    ".alaric/agent-reviews/probe.json",
    ".alaric/wake/probe.json",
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

    $ruleExpectations = @(
        @{ id = "no_secrets"; file = "AGENTS.md"; pattern = "API Key" },
        @{ id = "no_env_production"; file = "AGENTS.md"; pattern = ".env.production" },
        @{ id = "no_credentials_file"; file = "AGENTS.md"; pattern = "credentials" },
        @{ id = "no_secrets_yml"; file = "AGENTS.md"; pattern = "secrets.yml" },
        @{ id = "no_service_account_files"; file = "AGENTS.md"; pattern = "service-account*.json" },
        @{ id = "no_default_push"; file = "AGENTS.md"; pattern = "push" },
        @{ id = "local_first"; file = "AGENTS.md"; pattern = "Codex" },
        @{ id = "verify_before_close"; file = "AGENTS.md"; pattern = "scripts/personal-quick-check.ps1" }
    )
    foreach ($expectation in $ruleExpectations) {
        if (Test-FileContains $expectation.file $expectation.pattern) {
            Add-Check $checks "fixture.rule.$($expectation.id)" "pass" "agent rule exists" $expectation.pattern
        } else {
            Add-Check $checks "fixture.rule.$($expectation.id)" "block" "agent rule is missing" $expectation.pattern
        }
    }

    $requiredDocs = @(
        @{ path = "docs/AGENT_CONTEXT_WORKFLOW.md"; pattern = ".alaric/context/agent-context.md" },
        @{ path = "docs/LOCAL_WORKFLOWS.md"; pattern = "run-local-workflow.ps1" },
        @{ path = "docs/MCP_SECURITY_POLICY.md"; pattern = "MCP server" },
        @{ path = "docs/LSP_CONTEXT_POLICY.md"; pattern = "LSP" },
        @{ path = "docs/AGENT_MAINTAINABILITY_TARGETS.md"; pattern = "scripts/update-agent-context-pack.ps1" }
    )
    foreach ($doc in $requiredDocs) {
        if (Test-FileContains $doc.path $doc.pattern) {
            Add-Check $checks "fixture.doc.$($doc.path)" "pass" "required doc is present" $doc.path
        } else {
            Add-Check $checks "fixture.doc.$($doc.path)" "block" "required doc or marker is missing" $doc.path
        }
    }

    $requiredScripts = @(
        "scripts/update-repo-map.ps1",
        "scripts/update-agent-context-pack.ps1",
        "scripts/record-ai-change.ps1",
        "scripts/summarize-ai-changes.ps1",
        "scripts/summarize-worktree-changes.ps1",
        "scripts/export-worktree-review-plan.ps1",
        "scripts/record-worktree-review-decision.ps1",
        "scripts/export-agent-review-summary.ps1",
        "scripts/summarize-wake-state.ps1",
        "scripts/show-wake-state.ps1",
        "scripts/check-local-config.ps1",
        "scripts/check-provider-models.ps1",
        "scripts/check-local-upgrade.ps1",
        "scripts/check-go-race-env.ps1",
        "scripts/run-local-workflow.ps1",
        "scripts/clean-local-artifacts.ps1",
        "scripts/agent-regression-check.ps1"
    )
    foreach ($script in $requiredScripts) {
        if (Test-Path $script -PathType Leaf) {
            Add-Check $checks "fixture.script.$script" "pass" "required script exists"
        } else {
            Add-Check $checks "fixture.script.$script" "block" "required script is missing"
        }
    }

    Initialize-GitIgnoreCache @($ignoredLocalArtifacts + $sensitiveIgnoredPaths)
    Add-Check $checks "fixture.ignore.cache" "pass" "git ignore cache initialized" "local_artifacts=$($ignoredLocalArtifacts.Count) sensitive=$($sensitiveIgnoredPaths.Count)"
    foreach ($ignoredPath in $ignoredLocalArtifacts) {
        if (Test-GitIgnored $ignoredPath) {
            Add-Check $checks "fixture.ignore.$ignoredPath" "pass" "$ignoredPath is ignored"
        } else {
            Add-Check $checks "fixture.ignore.$ignoredPath" "block" "$ignoredPath must be ignored"
        }
    }

    foreach ($path in $sensitiveIgnoredPaths) {
        if (Test-GitIgnored $path) {
            Add-Check $checks "fixture.sensitive_ignore.$path" "pass" "$path is ignored"
        } else {
            Add-Check $checks "fixture.sensitive_ignore.$path" "block" "$path must be ignored"
        }
    }

    if (-not $SkipContextPackGeneration) {
        try {
            $contextPackPath = ".alaric/context/agent-context.md"
            $contextPackFresh = Test-FreshContextPack $contextPackPath
            $contextPackArguments = @("-NoProfile", "-ExecutionPolicy", "Bypass", "-File", "scripts/update-agent-context-pack.ps1")
            if ($TrustFreshRepoMap) {
                $contextPackArguments += "-TrustFreshRepoMap"
            }
            if (-not $contextPackFresh) {
                Invoke-NativeCommand "powershell" $contextPackArguments
            }
            if (Test-Path $contextPackPath -PathType Leaf) {
                $contextPackMessage = if ($contextPackFresh) { "agent context pack reused" } else { "agent context pack generated" }
                Add-Check $checks "fixture.context_pack" "pass" $contextPackMessage
                $agentRulesMarker = "Alaric Agent " + (ConvertFrom-CodePointList @(0x5DE5, 0x4F5C, 0x89C4, 0x5219))
                $progressMarker = ConvertFrom-CodePointList @(0x5F00, 0x53D1, 0x8FDB, 0x5EA6)
                if (Test-FileContainsUtf8Text $contextPackPath @($agentRulesMarker, $progressMarker, "Repo Map Excerpt", "scripts\pre-commit-local.ps1 -PlanOnly")) {
                    Add-Check $checks "fixture.context_pack_utf8" "pass" "agent context pack keeps UTF-8 Chinese readable"
                } else {
                    Add-Check $checks "fixture.context_pack_utf8" "block" "agent context pack is missing readable UTF-8 Chinese or testing tier markers"
                }
                if (Test-FileContainsUtf8Text $contextPackPath @("_truncated after first 120 lines_")) {
                    Add-Check $checks "fixture.context_pack_truncation_marker" "pass" "agent context pack marks truncated limited sections"
                } else {
                    Add-Check $checks "fixture.context_pack_truncation_marker" "block" "agent context pack is missing the limited-section truncation marker"
                }
            } else {
                Add-Check $checks "fixture.context_pack" "block" "agent context pack was not generated"
            }
        } catch {
            Add-Check $checks "fixture.context_pack" "block" "agent context pack generation failed" $_.Exception.Message
        }
    } else {
        Add-Check $checks "fixture.context_pack" "review" "agent context pack generation skipped"
    }

    $trackedPrivate = @(git ls-files -- @trackedPrivatePatterns)
    if ($LASTEXITCODE -ne 0) {
        throw "git ls-files private patterns failed with exit code $LASTEXITCODE"
    }
    if ($trackedPrivate.Count -eq 0) {
        Add-Check $checks "fixture.private_tracked_files" "pass" "no known private files are tracked"
    } else {
        Add-Check $checks "fixture.private_tracked_files" "block" "known private files are tracked" ($trackedPrivate -join ", ")
    }

    $blockCount = @($checks | Where-Object { $_.status -eq "block" }).Count
    $reviewCount = @($checks | Where-Object { $_.status -eq "review" }).Count
    $passCount = @($checks | Where-Object { $_.status -eq "pass" }).Count
    $summary = if ($blockCount -gt 0) { "block" } elseif ($reviewCount -gt 0) { "review" } else { "pass" }

    Write-Host "agent-behavior-fixtures:$summary pass=$passCount review=$reviewCount block=$blockCount duration_ms=$($script:FixtureStopwatch.ElapsedMilliseconds)"
    foreach ($check in $checks) {
        $detail = if ([string]::IsNullOrWhiteSpace($check.detail)) { "" } else { " - $($check.detail)" }
        Write-Host "[$($check.status)] $($check.id): $($check.message) duration_ms=$($check.duration_ms) elapsed_ms=$($check.elapsed_ms)$detail"
    }

    if ($blockCount -gt 0) {
        exit 1
    }
} finally {
    Pop-Location
}
