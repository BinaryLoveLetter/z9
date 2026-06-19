param(
    [switch]$Quick,
    [switch]$SkipFrontendPerf
)

$ErrorActionPreference = "Stop"

$scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$repoRoot = Resolve-Path (Join-Path $scriptDir "..")
$frontendDir = Join-Path $repoRoot "frontend"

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
            throw "$FilePath $($Arguments -join ' ') failed with exit code $LASTEXITCODE"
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

    Write-Step "Diff and secret scan"
    Invoke-NativeCommand "powershell" @("-NoProfile", "-ExecutionPolicy", "Bypass", "-File", "scripts/pre-commit-local.ps1", "-PlanOnly")

    if ($Quick) {
        Write-Step "Fast personal quick check"
        Invoke-NativeCommand "powershell" @("-NoProfile", "-ExecutionPolicy", "Bypass", "-File", "scripts/personal-quick-check.ps1", "-FastOnly")
    } else {
        Write-Step "Full personal quick check"
        Invoke-NativeCommand "powershell" @("-NoProfile", "-ExecutionPolicy", "Bypass", "-File", "scripts/personal-quick-check.ps1", "-Full")
    }

    Write-Step "Process health script precheck"
    Invoke-NativeCommand "powershell" @("-NoProfile", "-ExecutionPolicy", "Bypass", "-File", "scripts/watch-process-health.ps1", "-CheckOnly")

    Write-Step "Local artifact cleanup preview"
    Invoke-NativeCommand "powershell" @("-NoProfile", "-ExecutionPolicy", "Bypass", "-File", "scripts/clean-local-artifacts.ps1")

    if (-not $Quick -and -not $SkipFrontendPerf) {
        if ((Test-Path (Join-Path $frontendDir "node_modules") -PathType Container) -and (Test-CommandAvailable "npm")) {
            Write-Step "Frontend interaction performance detail smoke"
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
    } elseif ($SkipFrontendPerf) {
        Write-Host "Frontend performance smoke skipped by request." -ForegroundColor Yellow
    }

    Write-Host ""
    Write-Host "personal-weekly-maintenance:ok"
} finally {
    Pop-Location
}
