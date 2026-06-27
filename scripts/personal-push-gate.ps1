param(
    [switch]$AllowDirty,
    [switch]$SkipFullCheck,
    [switch]$SkipFrontendPerf
)

$ErrorActionPreference = "Stop"

$scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$repoRoot = Resolve-Path (Join-Path $scriptDir "..")
$frontendDir = Join-Path $repoRoot "frontend"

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

function Test-CommandAvailable {
    param([string]$Name)
    return $null -ne (Get-Command $Name -ErrorAction SilentlyContinue)
}

Push-Location $repoRoot
try {
    Write-Step "Local doctor"
    Invoke-NativeCommand "powershell" @("-NoProfile", "-ExecutionPolicy", "Bypass", "-File", "scripts/personal-doctor.ps1")

    Write-Step "Working tree push safety"
    $statusLines = @(git status --short)
    if ($statusLines.Count -gt 0 -and -not $AllowDirty) {
        $statusLines | ForEach-Object { Write-Host $_ -ForegroundColor Yellow }
        throw "working tree must be clean before push gate; use -AllowDirty only for script development"
    }
    if ($statusLines.Count -gt 0) {
        Write-Host "Dirty working tree allowed for this run." -ForegroundColor Yellow
    } else {
        Write-Host "Working tree is clean."
    }

    Write-Step "Diff and local secret scan"
    Invoke-NativeCommand "powershell" @("-NoProfile", "-ExecutionPolicy", "Bypass", "-File", "scripts/pre-commit-local.ps1", "-PlanOnly")

    if (-not $SkipFullCheck) {
        Write-Step "Full personal quick check"
        Invoke-NativeCommand "powershell" @("-NoProfile", "-ExecutionPolicy", "Bypass", "-File", "scripts/personal-quick-check.ps1", "-Full")
    } else {
        Write-Host "Full personal quick check skipped by request." -ForegroundColor Yellow
    }

    Write-Step "Process health script precheck"
    Invoke-NativeCommand "powershell" @("-NoProfile", "-ExecutionPolicy", "Bypass", "-File", "scripts/watch-process-health.ps1", "-CheckOnly")

    Write-Step "Local artifact cleanup preview"
    Invoke-NativeCommand "powershell" @("-NoProfile", "-ExecutionPolicy", "Bypass", "-File", "scripts/clean-local-artifacts.ps1")

    if (-not $SkipFrontendPerf) {
        if ((Test-Path (Join-Path $frontendDir "node_modules") -PathType Container) -and (Test-CommandAvailable "npm")) {
            Write-Step "Frontend interaction performance smoke with detail metrics"
            $previousRepeat = $env:ALARIC_SMOKE_REPEAT
            $previousDetail = $env:ALARIC_SMOKE_DETAIL
            try {
                $env:ALARIC_SMOKE_REPEAT = "3"
                $env:ALARIC_SMOKE_DETAIL = "1"
                Invoke-NativeCommand "npm" @("run", "smoke:interaction-performance") $frontendDir
            } finally {
                $env:ALARIC_SMOKE_REPEAT = $previousRepeat
                $env:ALARIC_SMOKE_DETAIL = $previousDetail
            }
        } else {
            Write-Host "frontend/node_modules or npm is unavailable, skipped frontend performance smoke." -ForegroundColor Yellow
        }
    } else {
        Write-Host "Frontend performance smoke skipped by request." -ForegroundColor Yellow
    }

    Write-Host ""
    Write-Host "personal-push-gate:ok"
} finally {
    Pop-Location
}
