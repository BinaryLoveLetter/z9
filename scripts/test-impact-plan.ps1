param(
    [switch]$IncludeClean
)

$ErrorActionPreference = "Stop"

$scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$repoRoot = Resolve-Path (Join-Path $scriptDir "..")

function Write-Step {
    param([string]$Message)
    Write-Host ""
    Write-Host "==> $Message"
}

function Get-ChangedFiles {
    $unstaged = git diff --name-only
    $staged = git diff --cached --name-only
    $untracked = git ls-files --others --exclude-standard
    @($unstaged + $staged + $untracked) | Where-Object { $_ } | Sort-Object -Unique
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

Push-Location $repoRoot
try {
    $files = @(Get-ChangedFiles)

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
    $hasFrontendSource = [bool]($files | Where-Object { $_ -match '^frontend/src/' -and $_ -match '\.(ts|tsx)$' })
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
    if ($hasFrontend) {
        Write-Host " - cd frontend && npm run build:embed"
    }
    if ($hasScripts) {
        Write-Host " - powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly"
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
    Write-Host " - powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1 -Full  # before large merges or private push"

    Write-Host ""
    Write-Host "test-impact-plan:ok"
} finally {
    Pop-Location
}
