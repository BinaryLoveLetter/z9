$ErrorActionPreference = "Stop"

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

function Invoke-Step {
    param(
        [string]$Name,
        [scriptblock]$Command
    )

    Write-Host ""
    Write-Host "==> $Name"
    & $Command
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

$repoRoot = Resolve-Path (Join-Path $PSScriptRoot "..")

Push-Location $repoRoot
try {
    Invoke-Step "Go architecture boundary" {
        Invoke-NativeCommand "go" @("test", "-count=1", "./internal/architecture")
    }

    Invoke-Step "Go core packages" {
        Invoke-NativeCommand "go" @("test", "-count=1", "./internal/app", "./internal/harness", "./internal/runner", "./internal/db", "./internal/provider")
    }

    Invoke-Step "Frontend lint" {
        Push-Location (Join-Path $repoRoot "frontend")
        try {
            Invoke-NativeCommand "npm" @("run", "lint")
        } finally {
            Pop-Location
        }
    }

    Invoke-Step "Run Details data smoke" {
        Push-Location (Join-Path $repoRoot "frontend")
        try {
            Invoke-NativeCommand "npm" @("run", "smoke:run-details-data")
        } finally {
            Pop-Location
        }
    }

    Invoke-Step "Workspace lazy tree smoke" {
        Push-Location (Join-Path $repoRoot "frontend")
        try {
            Invoke-NativeCommand "npm" @("run", "smoke:workspace-lazy-tree")
        } finally {
            Pop-Location
        }
    }

    Invoke-Step "Collaboration layout smoke" {
        Push-Location (Join-Path $repoRoot "frontend")
        try {
            Invoke-NativeCommand "npm" @("run", "smoke:collaboration-layout")
        } finally {
            Pop-Location
        }
    }

    Invoke-Step "Frontend acceptance smoke" {
        Push-Location (Join-Path $repoRoot "frontend")
        try {
            Invoke-NativeCommand "npm" @("run", "smoke:acceptance")
        } finally {
            Pop-Location
        }
    }

    Invoke-Step "Release optional smoke" {
        Push-Location (Join-Path $repoRoot "frontend")
        try {
            Invoke-NativeCommand "npm" @("run", "smoke:release-optional")
        } finally {
            Pop-Location
        }
    }

    Invoke-Step "Interaction performance smoke" {
        Push-Location (Join-Path $repoRoot "frontend")
        try {
            $previousLongTaskThreshold = $env:ALARIC_SMOKE_LONG_TASK_MS
            $env:ALARIC_SMOKE_LONG_TASK_MS = "400"
            Invoke-NativeCommand "npm" @("run", "smoke:interaction-performance")
        } finally {
            if ($null -eq $previousLongTaskThreshold) {
                Remove-Item Env:\ALARIC_SMOKE_LONG_TASK_MS -ErrorAction SilentlyContinue
            } else {
                $env:ALARIC_SMOKE_LONG_TASK_MS = $previousLongTaskThreshold
            }
            Pop-Location
        }
    }

    Write-Host ""
    Write-Host "regression-preflight:ok"
} finally {
    Pop-Location
}
