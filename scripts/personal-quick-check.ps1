param(
    [switch]$Full,
    [switch]$FastOnly,
    [switch]$SkipFrontend,
    [switch]$SkipWebSmoke
)

$ErrorActionPreference = "Stop"

$scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$repoRoot = Resolve-Path (Join-Path $scriptDir "..")
$frontendDir = Join-Path $repoRoot "frontend"
$binaryPath = Join-Path $repoRoot "alaric.exe"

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

function Test-GitIgnored {
    param([string]$RelativePath)

    Push-Location $repoRoot
    try {
        git check-ignore -q -- $RelativePath
        return $LASTEXITCODE -eq 0
    } finally {
        Pop-Location
    }
}

function Remove-TemporaryCheckBinary {
    if (-not $script:builtBinaryThisRun -or $script:binaryExistedBefore -or -not (Test-Path $binaryPath -PathType Leaf)) {
        return
    }

    if (-not (Test-GitIgnored "alaric.exe")) {
        Write-Host "alaric.exe was built during this check but is not git-ignored; leaving it in place." -ForegroundColor Yellow
        return
    }

    try {
        Remove-Item -LiteralPath $binaryPath -Force
        Write-Step "Removed temporary quick-check binary"
        Write-Host $binaryPath
    } catch {
        Write-Host "Failed to remove temporary quick-check binary: $($_.Exception.Message)" -ForegroundColor Yellow
    }
}

$binaryExistedBefore = Test-Path $binaryPath -PathType Leaf
$builtBinaryThisRun = $false

Push-Location $repoRoot
try {
    if ($Full -and $FastOnly) {
        throw "-Full and -FastOnly cannot be used together"
    }

    Write-Step "Local doctor"
    Invoke-NativeCommand "powershell" @("-NoProfile", "-ExecutionPolicy", "Bypass", "-File", "scripts/personal-doctor.ps1")

    Write-Step "Agent maintainability regression"
    Invoke-NativeCommand "powershell" @("-NoProfile", "-ExecutionPolicy", "Bypass", "-File", "scripts/agent-regression-check.ps1")

    Write-Step "Workspace safety checks"
    Invoke-NativeCommand "powershell" @("-NoProfile", "-ExecutionPolicy", "Bypass", "-File", "scripts/pre-commit-local.ps1", "-PlanOnly")

    if ($Full) {
        Write-Step "Full Go short tests"
        Invoke-NativeCommand "go" @("test", "-short", "-count=1", "./...", "-timeout", "1500s")

        Write-Step "Go vet"
        Invoke-NativeCommand "go" @("vet", "./...")

        if (Test-CommandAvailable "golangci-lint") {
            Write-Step "Go lint"
            Invoke-NativeCommand "golangci-lint" @("run", "./...")
        } else {
            Write-Host "golangci-lint not found, skipped." -ForegroundColor Yellow
        }
    } elseif ($FastOnly) {
        Write-Step "FastOnly Go package tests"
        Invoke-NativeCommand "go" @(
            "test", "-short", "-count=1",
            "./cmd/alaric",
            "./internal/config",
            "./internal/vault",
            "./internal/runner"
        )
    } else {
        Write-Step "Fast Go package tests"
        Invoke-NativeCommand "go" @(
            "test", "-short", "-count=1",
            "./cmd/alaric",
            "./internal/config",
            "./internal/vault",
            "./internal/runner",
            "./internal/mcp"
        )

        if (-not $SkipWebSmoke) {
            Write-Step "Web local runner smoke test"
            Invoke-NativeCommand "go" @(
                "test", "-short", "-count=1",
                "./internal/app",
                "-run", "TestWebStartUsesLocalRunnerWhenEnabled",
                "-timeout", "120s"
            )
        }
    }

    if ($FastOnly) {
        Write-Host ""
        Write-Host "==> Frontend lint"
        Write-Host "FastOnly mode skips frontend lint. Use default or -Full when frontend files changed." -ForegroundColor Yellow
    } elseif (-not $SkipFrontend) {
        if ((Test-Path (Join-Path $frontendDir "node_modules") -PathType Container) -and (Test-CommandAvailable "npm")) {
            Write-Step "Frontend lint"
            Invoke-NativeCommand "npm" @("run", "lint") $frontendDir
        } else {
            Write-Host ""
            Write-Host "==> Frontend lint"
            Write-Host "frontend/node_modules or npm is unavailable, skipped. Run npm ci in frontend and confirm npm is on PATH when frontend files changed." -ForegroundColor Yellow
        }
    }

    Write-Step "Build Windows binary"
    Invoke-NativeCommand "go" @("build", "-o", "alaric.exe", "./cmd/alaric")
    $script:builtBinaryThisRun = $true

    Write-Step "Binary version"
    & $binaryPath "--version"
    if ($LASTEXITCODE -ne 0) {
        throw "alaric.exe --version failed with exit code $LASTEXITCODE"
    }

    Write-Step "Web startup precheck"
    Invoke-NativeCommand "powershell" @("-NoProfile", "-ExecutionPolicy", "Bypass", "-File", "scripts/dev-web.ps1", "-CheckOnly")

    Write-Host ""
    Write-Host "personal-quick-check:ok"
} finally {
    Remove-TemporaryCheckBinary
    Pop-Location
}
