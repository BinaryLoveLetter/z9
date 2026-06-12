param(
    [switch]$Json,
    [string]$OutputPath = "",
    [int[]]$Ports = @(9876, 5177)
)

$ErrorActionPreference = "Stop"

$scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$repoRoot = Resolve-Path (Join-Path $scriptDir "..")

function New-Check {
    param(
        [string]$Id,
        [string]$Status,
        [string]$Message,
        [string]$Detail = ""
    )
    [pscustomobject]@{
        id = $Id
        status = $Status
        message = $Message
        detail = $Detail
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
    $Checks.Add((New-Check $Id $Status $Message $Detail)) | Out-Null
}

function Test-CommandAvailable {
    param([string]$Name)
    return $null -ne (Get-Command $Name -ErrorAction SilentlyContinue)
}

function Invoke-TextCommand {
    param(
        [string]$FilePath,
        [string[]]$Arguments
    )
    $output = & $FilePath @Arguments 2>&1
    $exitCode = $LASTEXITCODE
    return [pscustomobject]@{
        exit_code = $exitCode
        output = (($output | Select-Object -First 4) -join "`n").Trim()
    }
}

function Get-GitList {
    param([string[]]$Arguments)
    $output = & git @Arguments
    if ($LASTEXITCODE -ne 0) {
        throw "git $($Arguments -join ' ') failed with exit code $LASTEXITCODE"
    }
    return @($output | Where-Object { $_ })
}

function Test-GitIgnored {
    param([string]$Path)
    git check-ignore -q -- $Path
    return $LASTEXITCODE -eq 0
}

function Test-PortListening {
    param([int]$Port)
    try {
        $listeners = @(Get-NetTCPConnection -LocalPort $Port -State Listen -ErrorAction SilentlyContinue)
        return $listeners.Count -gt 0
    } catch {
        return $false
    }
}

Push-Location $repoRoot
try {
    $checks = [System.Collections.Generic.List[object]]::new()

    Add-Check $checks "workspace.root" "pass" "workspace root resolved" $repoRoot.Path

    if (-not (Test-Path ".git" -PathType Container)) {
        Add-Check $checks "git.repository" "block" "current workspace is not a git repository"
    } else {
        Add-Check $checks "git.repository" "pass" "git repository detected"
        $branch = (git rev-parse --abbrev-ref HEAD).Trim()
        $upstream = (git rev-parse --abbrev-ref --symbolic-full-name "@{u}" 2>$null)
        Add-Check $checks "git.branch" "pass" "current branch: $branch"
        if ($LASTEXITCODE -eq 0 -and -not [string]::IsNullOrWhiteSpace($upstream)) {
            $counts = (git rev-list --left-right --count "$branch...$upstream").Trim() -split "\s+"
            if ($counts.Count -eq 2) {
                Add-Check $checks "git.upstream" "pass" "upstream: $upstream" "ahead=$($counts[0]) behind=$($counts[1])"
            } else {
                Add-Check $checks "git.upstream" "review" "upstream detected but ahead/behind count was unavailable" $upstream
            }
        } else {
            Add-Check $checks "git.upstream" "review" "no upstream configured"
        }

        $statusLines = @(git status --short)
        if ($statusLines.Count -eq 0) {
            Add-Check $checks "git.working_tree" "pass" "working tree is clean"
        } else {
            Add-Check $checks "git.working_tree" "review" "working tree has local changes" "$($statusLines.Count) changed item(s)"
        }
    }

    foreach ($command in @("git", "go", "node", "npm", "powershell")) {
        if (Test-CommandAvailable $command) {
            $versionArgs = switch ($command) {
                "go" { @("version") }
                "powershell" { @("-NoProfile", "-Command", '$PSVersionTable.PSVersion.ToString()') }
                default { @("--version") }
            }
            $result = Invoke-TextCommand $command $versionArgs
            if ($result.exit_code -eq 0) {
                Add-Check $checks "tool.$command" "pass" "$command available" $result.output
            } else {
                Add-Check $checks "tool.$command" "review" "$command exists but version check failed" $result.output
            }
        } else {
            Add-Check $checks "tool.$command" "block" "$command is not available on PATH"
        }
    }

    $sensitiveIgnorePaths = @(".env", ".env.local", ".z9.toml", ".z9.local.toml", ".alaric.toml", ".alaric/test")
    foreach ($path in $sensitiveIgnorePaths) {
        if (Test-GitIgnored $path) {
            Add-Check $checks "ignore.$path" "pass" "$path is ignored by git"
        } else {
            Add-Check $checks "ignore.$path" "block" "$path is not ignored by git"
        }
    }

    $trackedSensitive = @()
    $trackedSensitive += Get-GitList @("ls-files", ".env", ".env.local", ".z9.toml", ".z9.local.toml", ".alaric.toml")
    $trackedSensitive += Get-GitList @("ls-files", "*.pem", "*.key", "credentials", "credentials.json", "service-account*.json")
    $trackedSensitive = @($trackedSensitive | Sort-Object -Unique)
    if ($trackedSensitive.Count -eq 0) {
        Add-Check $checks "secrets.tracked_files" "pass" "no known sensitive file patterns are tracked"
    } else {
        Add-Check $checks "secrets.tracked_files" "block" "known sensitive file pattern is tracked" ($trackedSensitive -join ", ")
    }

    $frontendDir = Join-Path $repoRoot "frontend"
    if (Test-Path (Join-Path $frontendDir "package.json") -PathType Leaf) {
        Add-Check $checks "frontend.package" "pass" "frontend package.json exists"
        if (Test-Path (Join-Path $frontendDir "node_modules") -PathType Container) {
            Add-Check $checks "frontend.node_modules" "pass" "frontend dependencies are installed"
        } else {
            Add-Check $checks "frontend.node_modules" "review" "frontend/node_modules is missing" "run npm ci in frontend before frontend checks"
        }
    } else {
        Add-Check $checks "frontend.package" "review" "frontend package.json was not found"
    }

    foreach ($port in $Ports) {
        if (Test-PortListening $port) {
            Add-Check $checks "port.$port" "review" "local port $port is already listening"
        } else {
            Add-Check $checks "port.$port" "pass" "local port $port is free"
        }
    }

    $blockCount = @($checks | Where-Object { $_.status -eq "block" }).Count
    $reviewCount = @($checks | Where-Object { $_.status -eq "review" }).Count
    $summary = [pscustomobject]@{
        generated_at = (Get-Date).ToString("o")
        status = if ($blockCount -gt 0) { "block" } elseif ($reviewCount -gt 0) { "review" } else { "pass" }
        block_count = $blockCount
        review_count = $reviewCount
        pass_count = @($checks | Where-Object { $_.status -eq "pass" }).Count
    }
    $report = [pscustomobject]@{
        summary = $summary
        checks = @($checks)
    }

    if ($Json) {
        $jsonText = $report | ConvertTo-Json -Depth 6
        if (-not [string]::IsNullOrWhiteSpace($OutputPath)) {
            $target = if ([System.IO.Path]::IsPathRooted($OutputPath)) { $OutputPath } else { Join-Path $repoRoot $OutputPath }
            $targetDir = Split-Path -Parent $target
            if (-not [string]::IsNullOrWhiteSpace($targetDir)) {
                New-Item -ItemType Directory -Force -Path $targetDir | Out-Null
            }
            $jsonText | Set-Content -LiteralPath $target -Encoding UTF8
            Write-Host "personal-doctor:report $target"
        } else {
            $jsonText
        }
    } else {
        Write-Host "personal-doctor:$($summary.status) pass=$($summary.pass_count) review=$($summary.review_count) block=$($summary.block_count)"
        foreach ($check in $checks) {
            $detail = if ([string]::IsNullOrWhiteSpace($check.detail)) { "" } else { " - $($check.detail)" }
            Write-Host "[$($check.status)] $($check.id): $($check.message)$detail"
        }
    }

    if ($blockCount -gt 0) {
        exit 1
    }
} finally {
    Pop-Location
}
