[CmdletBinding(PositionalBinding = $false)]
param(
    [switch]$PlanOnly,
    [switch]$PlanOnlyNoScan,
    [switch]$SkipTests,
    [string[]]$ChangedFiles = @(),
    [Parameter(ValueFromRemainingArguments = $true)]
    [string[]]$RemainingArguments = @()
)

$ErrorActionPreference = "Stop"

$scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$repoRoot = Resolve-Path (Join-Path $scriptDir "..")

function Expand-ChangedFilesFromTrailingArgs {
    param(
        [string[]]$Files,
        [object[]]$TrailingArgs
    )

    $extra = @($TrailingArgs | Where-Object { $null -ne $_ } | ForEach-Object { [string]$_ })
    $fileFlags = @($Files | Where-Object { $_ -and ([string]$_).StartsWith("-") })
    if ($fileFlags.Count -gt 0) {
        throw "Unknown argument(s): $(Format-SafeValueList $fileFlags)"
    }
    if ($extra.Count -eq 0) {
        return @($Files)
    }

    $unexpectedFlags = @($extra | Where-Object { $_.StartsWith("-") })
    if ($unexpectedFlags.Count -gt 0) {
        throw "Unknown argument(s): $(Format-SafeValueList $unexpectedFlags)"
    }
    if ($Files.Count -eq 0) {
        throw "Unexpected positional argument(s): $(Format-SafeValueList $extra); use -ChangedFiles"
    }

    return @($Files + $extra)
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

function Format-SafeValueList {
    param([object[]]$Values)

    return (@($Values | ForEach-Object { ConvertTo-SafeText ([string]$_) 0 }) -join ", ")
}

function Write-Step {
    param([string]$Message)
    Write-Host ""
    Write-Host "==> $Message"
}

function Invoke-NativeCommand {
    param(
        [string]$FilePath,
        [string[]]$Arguments,
        [string]$WorkingDirectory = $repoRoot
    )

    Push-Location $WorkingDirectory
    try {
        & $FilePath @Arguments
        if ($LASTEXITCODE -ne 0) {
            throw "$(ConvertTo-SafeText "$FilePath $($Arguments -join ' ')" 0) failed with exit code $LASTEXITCODE"
        }
    } finally {
        Pop-Location
    }
}

function Normalize-ChangedFiles {
    param([string[]]$Files)

    $root = ([string]$repoRoot).TrimEnd('\', '/') -replace '\\', '/'
    return @($Files |
        Where-Object { $_ } |
        ForEach-Object {
            $path = $_.Trim() -replace '\\', '/'
            if ($path.StartsWith($root + "/", [System.StringComparison]::OrdinalIgnoreCase)) {
                $path = $path.Substring($root.Length + 1)
            }
            while ($path.StartsWith("./")) {
                $path = $path.Substring(2)
            }
            $path
        } |
        Where-Object { $_ } |
        Sort-Object -Unique)
}

function Get-ChangedFiles {
    $unstaged = git diff --name-only
    $staged = git diff --cached --name-only
    $untracked = git ls-files --others --exclude-standard
    Normalize-ChangedFiles @($unstaged + $staged + $untracked)
}

function Get-SecretPattern {
    return @(
        'sk-[A-Za-z0-9_-]{20,}',
        'github_pat_[A-Za-z0-9_]{22,}',
        'ghp_[A-Za-z0-9_]{16,}',
        'AKIA[0-9A-Z]{16}',
        'ya29\.[0-9A-Za-z\-_]+',
        'xox[baprs]-[0-9A-Za-z-]+',
        'Bearer\s+[A-Za-z0-9._-]{16,}',
        '(api[_-]?key|apikey|api-key)\s*[:=]\s*[''"]?[A-Za-z0-9._-]{16,}',
        '(secret|token|auth[_-]?token)\s*[:=]\s*[''"]?[A-Za-z0-9._-]{16,}',
        '(password|passwd|pwd)\s*[:=]\s*[''"]?[^\s''"]{8,}'
    ) -join "|"
}

function Get-ForbiddenCommitPathPattern {
    return '(^|/)(\.env|\.env\.local|\.env\.production|\.z9\.toml|\.z9\.local\.toml|\.alaric\.toml|credentials|credentials[^/]*\.json|credentials\.(yml|yaml)|service-account[^/]*\.json|secrets\.(yml|yaml)|id_rsa|id_ed25519|id_ecdsa)$|(^|/)\.alaric(/|$)|\.(pem|key|pkcs12|pfx)$'
}

function Test-ForbiddenStagedFiles {
    $staged = @(git diff --cached --name-only --diff-filter=ACMR)
    if ($LASTEXITCODE -ne 0) {
        throw "git diff --cached --name-only failed with exit code $LASTEXITCODE"
    }

    $pattern = Get-ForbiddenCommitPathPattern
    $blocked = @($staged | ForEach-Object { $_ -replace '\\', '/' } | Where-Object { $_ -match $pattern })
    if ($blocked.Count -gt 0) {
        $blocked | ForEach-Object { Write-Host "forbidden staged path: $_" -ForegroundColor Red }
        throw "forbidden sensitive path is staged"
    }
}

function Test-SecretDiff {
    param([string[]]$Arguments)

    $pattern = Get-SecretPattern
    $diff = & git @Arguments
    if ($LASTEXITCODE -ne 0) {
        throw "git $($Arguments -join ' ') failed with exit code $LASTEXITCODE"
    }
    $matches = $diff | Select-String -Pattern "^\+.*($pattern)" -CaseSensitive
    if ($matches) {
        Write-Host "possible secret found in diff output; redacted $(@($matches).Count) matching added line(s)" -ForegroundColor Red
        throw "possible secret found in diff"
    }
}

function Test-SecretFiles {
    param([string[]]$Files)

    if ($Files.Count -eq 0) {
        return
    }

    $pattern = Get-SecretPattern
    foreach ($file in $Files) {
        if (-not (Test-Path $file -PathType Leaf)) {
            continue
        }
        $matches = Select-String -Path $file -Pattern $pattern -CaseSensitive -ErrorAction SilentlyContinue
        if ($matches) {
            $matches | ForEach-Object { Write-Host "$($_.Path):$($_.LineNumber): possible secret" -ForegroundColor Red }
            throw "possible secret found in untracked file"
        }
    }
}

function Get-FrontendTestTargets {
    param([string[]]$Files)

    $targets = [System.Collections.Generic.HashSet[string]]::new()
    foreach ($file in $Files) {
        if ($file -notmatch '^frontend/' -or $file -notmatch '\.(ts|tsx)$') {
            continue
        }

        $relative = $file.Substring("frontend/".Length)
        if ($relative -match '\.test\.(ts|tsx)$') {
            [void]$targets.Add($relative)
            continue
        }

        $dir = Split-Path $file -Parent
        $name = [System.IO.Path]::GetFileNameWithoutExtension($file)
        foreach ($ext in @(".test.ts", ".test.tsx")) {
            $candidate = (($dir, ($name + $ext)) -join "/") -replace '\\', '/'
            $absolute = Join-Path $repoRoot $candidate
            if (Test-Path $absolute -PathType Leaf) {
                [void]$targets.Add($candidate.Substring("frontend/".Length))
            }
        }
    }

    return @($targets) | Sort-Object
}

function New-ValidationPlan {
    param([string[]]$Files)

    $commands = [System.Collections.Generic.List[string]]::new()

    if ($Files.Count -eq 0) {
        return $commands
    }

    $commands.Add("powershell -NoProfile -ExecutionPolicy Bypass -File scripts/test-impact-plan.ps1")

    $hasGo = $Files | Where-Object { $_ -match '\.go$' }
    $hasFrontendDependencies = $Files | Where-Object { $_ -match '^frontend/(package|package-lock|npm-shrinkwrap)\.json$' }
    $hasFrontendLint = $Files | Where-Object { $_ -match '^frontend/' -and $_ -match '\.(ts|tsx|js|jsx|mjs|json|css|html)$' }
    $hasFrontendBuild = $Files | Where-Object { $_ -match '^frontend/' -and ($_ -notmatch '^frontend/scripts/' -or $_ -match '^frontend/scripts/sync-embed\.mjs$') -and $_ -match '\.(ts|tsx|js|jsx|mjs|json|css|html)$' }
    $hasFrontendSource = $Files | Where-Object { $_ -match '^frontend/src/' -and $_ -match '\.(ts|tsx)$' }
    $hasEmbed = $Files | Where-Object { $_ -match '^internal/app/dist/' }
    $hasScript = $Files | Where-Object { $_ -match '^scripts/' }
    $hasGitIgnore = $Files | Where-Object { $_ -match '^\.gitignore$' }
    $hasCleanupScript = $Files | Where-Object { $_ -match '^scripts/clean-local-artifacts\.ps1$' }
    $hasConfigHealth = $Files | Where-Object {
        $_ -match '^scripts/check-local-config\.ps1$' -or
        $_ -match '^\.z9\.example\.toml$'
    }
    $hasUpgradeHealth = $Files | Where-Object {
        $_ -match '^scripts/check-local-upgrade\.ps1$' -or
        $_ -match '^(go\.mod|go\.sum|frontend/package\.json|frontend/package-lock\.json)$'
    }
    $hasRaceEnv = $Files | Where-Object {
        $_ -match '^scripts/check-go-race-env\.ps1$'
    }
    $hasDoctorCheck = $Files | Where-Object {
        $_ -match '^\.gitignore$' -or
        $_ -match '^docs/INDEX\.md$' -or
        $_ -match '^scripts/personal-doctor\.ps1$' -or
        $_ -match '^scripts/check-local-config\.ps1$' -or
        $_ -match '^scripts/check-local-upgrade\.ps1$' -or
        $_ -match '^scripts/check-go-race-env\.ps1$' -or
        $_ -match '^\.z9\.example\.toml$' -or
        $_ -match '^(go\.mod|go\.sum|frontend/package\.json|frontend/package-lock\.json)$'
    }
    $hasWeeklyMaintenanceDocs = $Files | Where-Object {
        $_ -match '^docs/INDEX\.md$' -or
        $_ -match '^docs/PERSONAL_(TESTING_TIERS|WEEKLY_CHECKLIST)\.md$'
    }
    $hasCleanupDocs = $Files | Where-Object {
        $_ -match '^docs/INDEX\.md$' -or
        $_ -match '^docs/PERSONAL_(SELF_USE_MAINTENANCE|TESTING_TIERS|WEEKLY_CHECKLIST)\.md$'
    }
    $hasPushGateDocs = $Files | Where-Object {
        $_ -match '^docs/INDEX\.md$' -or
        $_ -match '^docs/PERSONAL_(SELF_USE_MAINTENANCE|TESTING_TIERS)\.md$'
    }
    $hasQuickCheckDocs = $Files | Where-Object {
        $_ -match '^docs/PERSONAL_(SELF_USE_MAINTENANCE|TESTING_TIERS)\.md$'
    }
    $hasAgentContext = $Files | Where-Object {
        $_ -match '^AGENTS\.md$' -or
        $_ -match '^DEV_PROGRESS\.md$' -or
        $_ -match '^docs/(PERSONAL_WORKING_RULES|PROJECT_CONTEXT_SUMMARY|MCP_SECURITY_POLICY|LSP_CONTEXT_POLICY)\.md$' -or
        $_ -match '^scripts/update-(repo-map|agent-context-pack)\.ps1$' -or
        $_ -match '^scripts/agent-(regression-check|behavior-fixtures)\.ps1$'
    }
    $hasAgentBoundary = $Files | Where-Object {
        $_ -match '^AGENTS\.md$' -or
        $_ -match '^README\.md$' -or
        $_ -match '^\.gitignore$' -or
        $_ -match '^docs/AGENT_' -or
        $_ -match '^docs/INDEX\.md$' -or
        $_ -match '^frontend/src/components/inspector/SnapshotTab(\.test)?\.(ts|tsx)$' -or
        $_ -match '^frontend/src/components/layout/RightContext(\.test)?\.(ts|tsx)$' -or
        $_ -match '^frontend/src/i18n/(en|zh)\.json$' -or
        $_ -match '^cmd/alaric-acp/.*\.go$' -or
        $_ -match '^internal/(acp/.*|mcp/manager|permission/permission|worktree/worktree|tools/(builtin|mcp_tools|file_permissions|git_permissions|batch_ops|git_tools|git_workflow|copy_file|create_directory|delete_file|move_file|search_replace|code_generate|format_code|web_fetch|web_search|browser)|app/(web_status|web_phase_handlers|web_review_safety|web_review_git|web_git_summary|web_misc_handlers|web_workspace|web_session_snapshot|web_session_revert_plan|web_acp_capabilities))\.go$' -or
        $_ -match '^scripts/update-(repo-map|agent-context-pack)\.ps1$' -or
        $_ -match '^scripts/agent-(regression-check|behavior-fixtures)\.ps1$' -or
        $_ -match '^scripts/(record-ai-change|summarize-ai-changes|summarize-worktree-changes|export-worktree-review-plan|record-worktree-review-decision|export-agent-review-summary|export-session-snapshot|export-session-revert-plan|export-acp-readonly-capabilities|summarize-wake-state|show-wake-state|check-local-config|check-provider-models|check-local-upgrade|check-go-race-env|run-local-workflow|test-impact-plan)\.ps1$' -or
        $_ -match '^scripts/watch-process-health\.ps1$' -or
        $_ -match '^scripts/personal-doctor\.ps1$' -or
        $_ -match '^scripts/clean-local-artifacts\.ps1$' -or
        $_ -match '^scripts/pre-commit-local\.ps1$'
    }

    if ($hasGo) {
        $packages = [System.Collections.Generic.HashSet[string]]::new()
        foreach ($file in $hasGo) {
            $dir = Split-Path $file -Parent
            if (-not $dir) {
                continue
            }
            $package = "./" + ($dir -replace '\\', '/')
            [void]$packages.Add($package)
        }
        $packageList = @($packages) | Sort-Object
        if ($packageList.Count -gt 0) {
            $commands.Add("go test -count=1 $($packageList -join ' ')")
        }
    }

    if ($hasFrontendDependencies) {
        $commands.Add("cd frontend && npm ci")
    }

    if ($hasFrontendLint) {
        $commands.Add("cd frontend && npm run lint")
    }

    if ($hasFrontendSource) {
        $testTargets = @(Get-FrontendTestTargets $Files)
        if ($testTargets.Count -gt 0 -and $testTargets.Count -le 8) {
            $commands.Add("cd frontend && npm test -- $($testTargets -join ' ')")
        } else {
            $commands.Add("cd frontend && npm test")
        }
    }

    if ($hasFrontendBuild -or $hasEmbed) {
        $commands.Add("cd frontend && npm run build:embed")
    }

    if ($hasDoctorCheck) {
        $commands.Add("powershell -NoProfile -ExecutionPolicy Bypass -File scripts/personal-doctor.ps1")
    }

    if ($hasConfigHealth) {
        $commands.Add("powershell -NoProfile -ExecutionPolicy Bypass -File scripts/check-local-config.ps1")
    }

    if ($hasUpgradeHealth) {
        $commands.Add("powershell -NoProfile -ExecutionPolicy Bypass -File scripts/check-local-upgrade.ps1")
    }

    if ($hasRaceEnv) {
        $commands.Add("powershell -NoProfile -ExecutionPolicy Bypass -File scripts/check-go-race-env.ps1")
    }

    if ($hasGitIgnore) {
        $commands.Add("powershell -NoProfile -ExecutionPolicy Bypass -File scripts/clean-local-artifacts.ps1")
    }

    if ($hasCleanupScript) {
        $commands.Add("powershell -NoProfile -ExecutionPolicy Bypass -File scripts/clean-local-artifacts.ps1")
    }

    if ($hasWeeklyMaintenanceDocs) {
        $commands.Add("powershell -NoProfile -ExecutionPolicy Bypass -File scripts/personal-weekly-maintenance.ps1 -Quick -SkipFrontendPerf")
    }

    if ($hasCleanupDocs) {
        $commands.Add("powershell -NoProfile -ExecutionPolicy Bypass -File scripts/clean-local-artifacts.ps1")
    }

    if ($hasPushGateDocs) {
        $commands.Add("powershell -NoProfile -ExecutionPolicy Bypass -File scripts/personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf")
    }

    if ($hasQuickCheckDocs) {
        $commands.Add("powershell -NoProfile -ExecutionPolicy Bypass -File scripts/personal-quick-check.ps1 -FastOnly")
    }

    if ($hasAgentContext) {
        $commands.Add("powershell -NoProfile -ExecutionPolicy Bypass -File scripts/update-agent-context-pack.ps1")
    }

    if ($hasAgentBoundary) {
        if ($hasAgentContext) {
            $commands.Add("powershell -NoProfile -ExecutionPolicy Bypass -File scripts/agent-regression-check.ps1 -Quiet -TrustFreshRepoMap")
        } else {
            $commands.Add("powershell -NoProfile -ExecutionPolicy Bypass -File scripts/agent-regression-check.ps1 -Quiet")
        }
    }

    if ($hasScript) {
        $commands.Add("powershell -NoProfile -ExecutionPolicy Bypass -File scripts/dev-web.ps1 -CheckOnly")
    }

    return $commands
}

function Invoke-ValidationCommand {
    param([string]$Command)

    if ($Command -eq "cd frontend && npm ci") {
        Invoke-NativeCommand "npm" @("ci") (Join-Path $repoRoot "frontend")
        return
    }
    if ($Command -eq "cd frontend && npm run lint") {
        Invoke-NativeCommand "npm" @("run", "lint") (Join-Path $repoRoot "frontend")
        return
    }
    if ($Command -eq "cd frontend && npm test") {
        Invoke-NativeCommand "npm" @("test") (Join-Path $repoRoot "frontend")
        return
    }
    if ($Command.StartsWith("cd frontend && npm test -- ")) {
        $targets = $Command.Substring("cd frontend && npm test -- ".Length).Split(" ", [System.StringSplitOptions]::RemoveEmptyEntries)
        $arguments = @("test", "--") + $targets
        Invoke-NativeCommand "npm" $arguments (Join-Path $repoRoot "frontend")
        return
    }
    if ($Command -eq "cd frontend && npm run build:embed") {
        Invoke-NativeCommand "npm" @("run", "build:embed") (Join-Path $repoRoot "frontend")
        return
    }
    if ($Command -eq "powershell -NoProfile -ExecutionPolicy Bypass -File scripts/dev-web.ps1 -CheckOnly") {
        Invoke-NativeCommand "powershell" @("-NoProfile", "-ExecutionPolicy", "Bypass", "-File", "scripts/dev-web.ps1", "-CheckOnly")
        return
    }
    if ($Command -eq "powershell -NoProfile -ExecutionPolicy Bypass -File scripts/test-impact-plan.ps1") {
        Invoke-NativeCommand "powershell" @("-NoProfile", "-ExecutionPolicy", "Bypass", "-File", "scripts/test-impact-plan.ps1")
        return
    }
    if ($Command -eq "powershell -NoProfile -ExecutionPolicy Bypass -File scripts/personal-doctor.ps1") {
        Invoke-NativeCommand "powershell" @("-NoProfile", "-ExecutionPolicy", "Bypass", "-File", "scripts/personal-doctor.ps1")
        return
    }
    if ($Command -eq "powershell -NoProfile -ExecutionPolicy Bypass -File scripts/check-local-config.ps1") {
        Invoke-NativeCommand "powershell" @("-NoProfile", "-ExecutionPolicy", "Bypass", "-File", "scripts/check-local-config.ps1")
        return
    }
    if ($Command -eq "powershell -NoProfile -ExecutionPolicy Bypass -File scripts/check-local-upgrade.ps1") {
        Invoke-NativeCommand "powershell" @("-NoProfile", "-ExecutionPolicy", "Bypass", "-File", "scripts/check-local-upgrade.ps1")
        return
    }
    if ($Command -eq "powershell -NoProfile -ExecutionPolicy Bypass -File scripts/check-go-race-env.ps1") {
        Invoke-NativeCommand "powershell" @("-NoProfile", "-ExecutionPolicy", "Bypass", "-File", "scripts/check-go-race-env.ps1")
        return
    }
    if ($Command -eq "powershell -NoProfile -ExecutionPolicy Bypass -File scripts/clean-local-artifacts.ps1") {
        Invoke-NativeCommand "powershell" @("-NoProfile", "-ExecutionPolicy", "Bypass", "-File", "scripts/clean-local-artifacts.ps1")
        return
    }
    if ($Command -eq "powershell -NoProfile -ExecutionPolicy Bypass -File scripts/personal-weekly-maintenance.ps1 -Quick -SkipFrontendPerf") {
        Invoke-NativeCommand "powershell" @("-NoProfile", "-ExecutionPolicy", "Bypass", "-File", "scripts/personal-weekly-maintenance.ps1", "-Quick", "-SkipFrontendPerf")
        return
    }
    if ($Command -eq "powershell -NoProfile -ExecutionPolicy Bypass -File scripts/personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf") {
        Invoke-NativeCommand "powershell" @("-NoProfile", "-ExecutionPolicy", "Bypass", "-File", "scripts/personal-push-gate.ps1", "-AllowDirty", "-SkipFullCheck", "-SkipFrontendPerf")
        return
    }
    if ($Command -eq "powershell -NoProfile -ExecutionPolicy Bypass -File scripts/personal-quick-check.ps1 -FastOnly") {
        Invoke-NativeCommand "powershell" @("-NoProfile", "-ExecutionPolicy", "Bypass", "-File", "scripts/personal-quick-check.ps1", "-FastOnly")
        return
    }
    if ($Command -eq "powershell -NoProfile -ExecutionPolicy Bypass -File scripts/update-agent-context-pack.ps1") {
        Invoke-NativeCommand "powershell" @("-NoProfile", "-ExecutionPolicy", "Bypass", "-File", "scripts/update-agent-context-pack.ps1")
        return
    }
    if ($Command -eq "powershell -NoProfile -ExecutionPolicy Bypass -File scripts/agent-regression-check.ps1 -Quiet") {
        Invoke-NativeCommand "powershell" @("-NoProfile", "-ExecutionPolicy", "Bypass", "-File", "scripts/agent-regression-check.ps1", "-Quiet")
        return
    }
    if ($Command -eq "powershell -NoProfile -ExecutionPolicy Bypass -File scripts/agent-regression-check.ps1 -Quiet -TrustFreshRepoMap") {
        Invoke-NativeCommand "powershell" @("-NoProfile", "-ExecutionPolicy", "Bypass", "-File", "scripts/agent-regression-check.ps1", "-Quiet", "-TrustFreshRepoMap")
        return
    }
    if ($Command -eq "powershell -NoProfile -ExecutionPolicy Bypass -File scripts/agent-regression-check.ps1") {
        Invoke-NativeCommand "powershell" @("-NoProfile", "-ExecutionPolicy", "Bypass", "-File", "scripts/agent-regression-check.ps1")
        return
    }
    if ($Command -eq "powershell -NoProfile -ExecutionPolicy Bypass -File scripts/agent-regression-check.ps1 -TrustFreshRepoMap") {
        Invoke-NativeCommand "powershell" @("-NoProfile", "-ExecutionPolicy", "Bypass", "-File", "scripts/agent-regression-check.ps1", "-TrustFreshRepoMap")
        return
    }
    if ($Command.StartsWith("go test ")) {
        $parts = $Command.Split(" ", [System.StringSplitOptions]::RemoveEmptyEntries)
        Invoke-NativeCommand "go" $parts[1..($parts.Length - 1)]
        return
    }
    throw "unknown validation command: $Command"
}

Push-Location $repoRoot
try {
    Write-Step "Changed files"
    $ChangedFiles = @(Expand-ChangedFilesFromTrailingArgs $ChangedFiles $RemainingArguments)
    if ($PlanOnlyNoScan -and -not $PlanOnly) {
        throw "PlanOnlyNoScan requires -PlanOnly; use normal PlanOnly for local gate checks."
    }

    if ($ChangedFiles.Count -gt 0) {
        $files = @(Normalize-ChangedFiles $ChangedFiles)
    } else {
        $files = @(Get-ChangedFiles)
    }
    if ($files.Count -eq 0) {
        Write-Host "No staged or unstaged changes."
    } else {
        $files | ForEach-Object { Write-Host " - $_" }
    }

    if ($PlanOnlyNoScan) {
        Write-Step "Whitespace and secret scan"
        Write-Host "Skipped for plan-only output inspection; run -PlanOnly without -PlanOnlyNoScan for local gate checks."
    } else {
        Write-Step "Whitespace check"
        Invoke-NativeCommand "git" @("diff", "--check")
        Invoke-NativeCommand "git" @("diff", "--cached", "--check")

        Write-Step "Secret scan"
        Test-ForbiddenStagedFiles
        Test-SecretDiff @("diff", "--unified=0")
        Test-SecretDiff @("diff", "--cached", "--unified=0")
        $untracked = @(git ls-files --others --exclude-standard)
        Test-SecretFiles $untracked
        Write-Host "No obvious secrets found in staged, unstaged, or untracked changes."
    }

    Write-Step "Validation plan"
    $plan = @(New-ValidationPlan $files)
    if ($plan.Count -eq 0) {
        Write-Host "No code validation needed for current diff."
    } else {
        $plan | ForEach-Object { Write-Host " - $_" }
    }

    if ($PlanOnly -or $SkipTests) {
        Write-Host ""
        Write-Host "pre-commit-local:ok"
        exit 0
    }

    foreach ($command in $plan) {
        Write-Step $command
        Invoke-ValidationCommand $command
    }

    Write-Host ""
    Write-Host "pre-commit-local:ok"
} finally {
    Pop-Location
}
