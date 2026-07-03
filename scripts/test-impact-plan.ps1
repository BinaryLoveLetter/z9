[CmdletBinding(PositionalBinding = $false)]
param(
    [switch]$IncludeClean,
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

function Get-GoPackages {
    param([string[]]$Files)
    $packages = [System.Collections.Generic.HashSet[string]]::new()
    foreach ($file in $Files | Where-Object { $_ -match '\.go$' }) {
        $dir = Split-Path $file -Parent
        if ($dir) {
            [void]$packages.Add("./" + ($dir -replace '\\', '/'))
        }
    }
    return @($packages.GetEnumerator() | ForEach-Object { $_ }) | Sort-Object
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
    return @($targets.GetEnumerator() | ForEach-Object { $_ }) | Sort-Object
}

function Get-SmokeSuggestions {
    param([string[]]$Files)
    $smokes = [System.Collections.Generic.List[string]]::new()
    if (@($Files | Where-Object { $_ -match '^frontend/scripts/smoke-runner\.mjs$' }).Count -gt 0) {
        $smokes.Add("cd frontend && npm run smoke:ui")
    }
    if (@($Files | Where-Object { $_ -match '^frontend/src/components/inspector/(RunDetails|Events|Changes|runDetails)' -or $_ -match '^frontend/scripts/smoke-runner\.mjs$' }).Count -gt 0) {
        $smokes.Add("cd frontend && npm run smoke:run-details")
    }
    if (@($Files | Where-Object { $_ -match '^frontend/src/components/layout/RightContext' -or $_ -match '^frontend/src/components/inspector/(Health|Cost|ExtensionManager|Changes)' -or $_ -match '^frontend/scripts/smoke-runner\.mjs$' }).Count -gt 0) {
        $smokes.Add("cd frontend && npm run smoke:daily-workflow")
    }
    if (@($Files | Where-Object { $_ -match '^frontend/src/components/layout/LeftTree' }).Count -gt 0) {
        $smokes.Add("cd frontend && npm run smoke:left-tree")
    }
    if (@($Files | Where-Object { $_ -match '^frontend/src/components/inspector/Workspace|^frontend/src/store/workspace|^frontend/src/hooks/useWorkspace' }).Count -gt 0) {
        $smokes.Add("cd frontend && npm run smoke:workspace-lazy-tree")
    }
    return @($smokes) | Select-Object -Unique
}

function Get-ScriptCheckSuggestions {
    param([string[]]$Files)
    $checks = [System.Collections.Generic.List[string]]::new()
    if (@($Files | Where-Object { $_ -match '^AGENTS\.md$' -or $_ -match '^DEV_PROGRESS\.md$' -or $_ -match '^docs/(PERSONAL_WORKING_RULES|PROJECT_CONTEXT_SUMMARY|MCP_SECURITY_POLICY|LSP_CONTEXT_POLICY)\.md$' -or $_ -match '^scripts/update-(repo-map|agent-context-pack)\.ps1$' -or $_ -match '^scripts/agent-(regression-check|behavior-fixtures)\.ps1$' }).Count -gt 0) {
        $checks.Add("powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1")
    }
    if (@($Files | Where-Object { $_ -match '^AGENTS\.md$' -or $_ -match '^README\.md$' -or $_ -match '^\.gitignore$' -or $_ -match '^docs/AGENT_' -or $_ -match '^docs/INDEX\.md$' -or $_ -match '^frontend/src/components/inspector/SnapshotTab(\.test)?\.(ts|tsx)$' -or $_ -match '^frontend/src/components/layout/RightContext(\.test)?\.(ts|tsx)$' -or $_ -match '^frontend/src/i18n/(en|zh)\.json$' -or $_ -match '^cmd/alaric-acp/.*\.go$' -or $_ -match '^internal/(acp/.*|mcp/manager|permission/permission|worktree/worktree|tools/(builtin|mcp_tools|file_permissions|git_permissions|batch_ops|git_tools|git_workflow|copy_file|create_directory|delete_file|move_file|search_replace|code_generate|format_code|web_fetch|web_search|browser)|app/(web_status|web_phase_handlers|web_review_safety|web_review_git|web_git_summary|web_misc_handlers|web_workspace|web_session_snapshot|web_session_revert_plan|web_acp_capabilities))\.go$' -or $_ -match '^scripts/update-(repo-map|agent-context-pack)\.ps1$' -or $_ -match '^scripts/agent-(regression-check|behavior-fixtures)\.ps1$' -or $_ -match '^scripts/(record-ai-change|summarize-ai-changes|summarize-worktree-changes|export-worktree-review-plan|record-worktree-review-decision|export-agent-review-summary|export-session-snapshot|export-session-revert-plan|export-acp-readonly-capabilities|summarize-wake-state|show-wake-state|check-local-config|check-provider-models|check-local-upgrade|check-go-race-env|run-local-workflow|test-impact-plan)\.ps1$' -or $_ -match '^scripts/watch-process-health\.ps1$' -or $_ -match '^scripts/personal-doctor\.ps1$' -or $_ -match '^scripts/pre-commit-local\.ps1$' -or $_ -match '^scripts/clean-local-artifacts\.ps1$' }).Count -gt 0) {
        $checks.Add("powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1")
    }
    if (@($Files | Where-Object { $_ -match '^scripts/check-local-config\.ps1$' -or $_ -match '^\.z9\.example\.toml$' }).Count -gt 0) {
        $checks.Add("powershell -NoProfile -ExecutionPolicy Bypass -File scripts\check-local-config.ps1")
    }
    if (@($Files | Where-Object { $_ -match '^scripts/check-local-upgrade\.ps1$' -or $_ -match '^(go\.mod|go\.sum|frontend/package\.json|frontend/package-lock\.json)$' }).Count -gt 0) {
        $checks.Add("powershell -NoProfile -ExecutionPolicy Bypass -File scripts\check-local-upgrade.ps1")
    }
    if (@($Files | Where-Object { $_ -match '^scripts/check-go-race-env\.ps1$' }).Count -gt 0) {
        $checks.Add("powershell -NoProfile -ExecutionPolicy Bypass -File scripts\check-go-race-env.ps1")
    }
    if (@($Files | Where-Object { $_ -match '^\.gitignore$' -or $_ -match '^scripts/personal-doctor\.ps1$' -or $_ -match '^scripts/check-local-config\.ps1$' -or $_ -match '^scripts/check-local-upgrade\.ps1$' -or $_ -match '^scripts/check-go-race-env\.ps1$' -or $_ -match '^\.z9\.example\.toml$' -or $_ -match '^(go\.mod|go\.sum|frontend/package\.json|frontend/package-lock\.json)$' -or $_ -match '^docs/INDEX\.md$' }).Count -gt 0) {
        $checks.Add("powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1")
    }
    if (@($Files | Where-Object { $_ -match '^scripts/personal-quick-check\.ps1$' }).Count -gt 0) {
        $checks.Add("powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1 -FastOnly")
    }
    if (@($Files | Where-Object { $_ -match '^scripts/personal-weekly-maintenance\.ps1$' -or $_ -match '^docs/INDEX\.md$' -or $_ -match '^docs/PERSONAL_(TESTING_TIERS|WEEKLY_CHECKLIST)\.md$' }).Count -gt 0) {
        $checks.Add("powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-weekly-maintenance.ps1 -Quick -SkipFrontendPerf")
    }
    if (@($Files | Where-Object { $_ -match '^\.gitignore$' -or $_ -match '^scripts/clean-local-artifacts\.ps1$' -or $_ -match '^docs/INDEX\.md$' -or $_ -match '^docs/PERSONAL_(SELF_USE_MAINTENANCE|TESTING_TIERS|WEEKLY_CHECKLIST)\.md$' }).Count -gt 0) {
        $checks.Add("powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1")
    }
    if (@($Files | Where-Object { $_ -match '^scripts/personal-push-gate\.ps1$' -or $_ -match '^docs/INDEX\.md$' -or $_ -match '^docs/PERSONAL_(SELF_USE_MAINTENANCE|TESTING_TIERS)\.md$' }).Count -gt 0) {
        $checks.Add("powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf")
    }
    if (@($Files | Where-Object { $_ -match '^scripts/pre-commit-local\.ps1$' }).Count -gt 0) {
        $checks.Add("powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly")
    }
    if (@($Files | Where-Object { $_ -match '^scripts/personal-quick-check\.ps1$' -or $_ -match '^docs/PERSONAL_(SELF_USE_MAINTENANCE|TESTING_TIERS)\.md$' }).Count -gt 0) {
        $checks.Add("powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1 -FastOnly")
    }
    if (@($Files | Where-Object { $_ -match '^scripts/test-impact-plan\.ps1$' }).Count -gt 0) {
        $checks.Add("powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1")
    }
    return @($checks) | Select-Object -Unique
}

function Get-GoFocusedTestSuggestions {
    param([string[]]$Files)
    $checks = [System.Collections.Generic.List[string]]::new()
    if (@($Files | Where-Object { $_ -match '^internal/release/onboarding\.go$' -or $_ -match '^internal/release/runner_test\.go$' }).Count -gt 0) {
        $checks.Add('go test -count=1 -v ./internal/release -run "Test(SplitTrackedOnboardingPathsSeparatesRuntimeArtifacts|GitIgnoresAllBatchesPathsIncludingLastItem|RunnerProjectOnboardingSmoke(PassesForRepo|HandlesNonGitDirectory|WarnsForPartialSecretIgnores|FailsForTrackedSensitiveConfig|FailsForTrackedExtendedSensitivePath))$"')
    }
    return @($checks) | Select-Object -Unique
}

Push-Location $repoRoot
try {
    $ChangedFiles = @(Expand-ChangedFilesFromTrailingArgs $ChangedFiles $RemainingArguments)

    if ($ChangedFiles.Count -gt 0) {
        $files = @(Normalize-ChangedFiles $ChangedFiles)
    } else {
        $files = @(Get-ChangedFiles)
    }

    Write-Step "Changed files"
    if ($files.Count -eq 0) {
        Write-Host "No staged, unstaged, or untracked changes."
        if (-not $IncludeClean) {
            Write-Host ""
            Write-Host "test-impact-plan:ok"
            exit 0
        }
    } else {
        $files | ForEach-Object { Write-Host " - $_" }
    }

    $hasGo = [bool]($files | Where-Object { $_ -match '\.go$' })
    $hasFrontend = [bool]($files | Where-Object { $_ -match '^frontend/' -and $_ -match '\.(ts|tsx|js|jsx|json|css|html|mjs)$' })
    $hasFrontendBuild = [bool]($files | Where-Object { $_ -match '^frontend/' -and ($_ -notmatch '^frontend/scripts/' -or $_ -match '^frontend/scripts/sync-embed\.mjs$') -and $_ -match '\.(ts|tsx|js|jsx|json|css|html|mjs)$' })
    $hasFrontendSource = [bool]($files | Where-Object { $_ -match '^frontend/src/' -and $_ -match '\.(ts|tsx)$' })
    $hasFrontendDependencies = [bool]($files | Where-Object { $_ -match '^frontend/(package|package-lock|npm-shrinkwrap)\.json$' })
    $hasScripts = [bool]($files | Where-Object { $_ -match '^scripts/' })
    $hasDocs = [bool]($files | Where-Object { $_ -match '\.md$' -or $_ -match '^docs/' })

    Write-Step "Impact areas"
    if ($hasGo) { Write-Host " - Go backend/packages" }
    if ($hasFrontend) { Write-Host " - Frontend/web UI" }
    if ($hasScripts) { Write-Host " - Local automation scripts" }
    if ($hasDocs) { Write-Host " - Documentation/progress" }
    if (-not ($hasGo -or $hasFrontend -or $hasScripts -or $hasDocs)) { Write-Host " - No known code impact area" }

    Write-Step "Daily gate"
    Write-Host " - powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly"
    if ($hasGo) {
        $packages = @(Get-GoPackages $files)
        if ($packages.Count -gt 0) {
            Write-Host " - go test -count=1 $($packages -join ' ')"
        }
    }
    if ($hasFrontend) {
        if ($hasFrontendDependencies) {
            Write-Host " - cd frontend && npm ci"
        }
        Write-Host " - cd frontend && npm run lint"
    }
    if ($hasFrontendSource) {
        $targets = @(Get-FrontendTestTargets $files)
        if ($targets.Count -gt 0 -and $targets.Count -le 8) {
            Write-Host " - cd frontend && npm test -- $($targets -join ' ')"
        } else {
            Write-Host " - cd frontend && npm test"
        }
    }
    if ($hasFrontendBuild) {
        Write-Host " - cd frontend && npm run build:embed"
    }
    if ($hasScripts) {
        Write-Host " - powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly"
    }

    $scriptChecks = @(Get-ScriptCheckSuggestions $files)
    Write-Step "Focused script checks"
    if ($scriptChecks.Count -eq 0) {
        Write-Host " - No focused script check suggested for this diff."
    } else {
        $scriptChecks | ForEach-Object { Write-Host " - $_" }
    }

    $goFocusedChecks = @(Get-GoFocusedTestSuggestions $files)
    Write-Step "Focused Go checks"
    if ($goFocusedChecks.Count -eq 0) {
        Write-Host " - No focused Go check suggested for this diff."
    } else {
        $goFocusedChecks | ForEach-Object { Write-Host " - $_" }
    }

    $smokes = @(Get-SmokeSuggestions $files)
    Write-Step "Recommended smoke"
    if ($smokes.Count -eq 0) {
        Write-Host " - No focused smoke suggested for this diff."
    } else {
        $smokes | ForEach-Object { Write-Host " - $_" }
    }

    Write-Step "Full gates"
    Write-Host " - powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1"
    Write-Host " - powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-weekly-maintenance.ps1 -Quick"
    Write-Host " - powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1 -Full  # before large merges"
    Write-Host " - powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-push-gate.ps1  # before private push"

    Write-Host ""
    Write-Host "test-impact-plan:ok"
} finally {
    Pop-Location
}
