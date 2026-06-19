param(
    [switch]$IncludeClean,
    [string[]]$ChangedFiles = @()
)

$ErrorActionPreference = "Stop"

$scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$repoRoot = Resolve-Path (Join-Path $scriptDir "..")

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
    if (@($Files | Where-Object { $_ -match '^AGENTS\.md$' -or $_ -match '^README\.md$' -or $_ -match '^\.gitignore$' -or $_ -match '^docs/AGENT_' -or $_ -match '^docs/INDEX\.md$' -or $_ -match '^scripts/update-(repo-map|agent-context-pack)\.ps1$' -or $_ -match '^scripts/agent-(regression-check|behavior-fixtures)\.ps1$' -or $_ -match '^scripts/record-ai-change\.ps1$' -or $_ -match '^scripts/watch-process-health\.ps1$' -or $_ -match '^scripts/personal-doctor\.ps1$' -or $_ -match '^scripts/pre-commit-local\.ps1$' -or $_ -match '^scripts/clean-local-artifacts\.ps1$' }).Count -gt 0) {
        $checks.Add("powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1")
    }
    if (@($Files | Where-Object { $_ -match '^\.gitignore$' -or $_ -match '^scripts/personal-doctor\.ps1$' -or $_ -match '^docs/INDEX\.md$' }).Count -gt 0) {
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
