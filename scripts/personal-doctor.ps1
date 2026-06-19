param(
    [switch]$Json,
    [string]$OutputPath = "",
    [string[]]$Ports = @("9876")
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

function Test-PathInsideRepo {
    param([string]$Path)

    $root = [System.IO.Path]::GetFullPath($repoRoot.Path).TrimEnd('\', '/')
    $target = [System.IO.Path]::GetFullPath($Path).TrimEnd('\', '/')
    return $target.Equals($root, [System.StringComparison]::OrdinalIgnoreCase) -or
        $target.StartsWith($root + [System.IO.Path]::DirectorySeparatorChar, [System.StringComparison]::OrdinalIgnoreCase)
}

function Get-RelativeRepoPath {
    param([string]$Path)

    $rootUri = [System.Uri](([System.IO.Path]::GetFullPath($repoRoot.Path).TrimEnd('\', '/') + [System.IO.Path]::DirectorySeparatorChar))
    $targetUri = [System.Uri]([System.IO.Path]::GetFullPath($Path))
    return [System.Uri]::UnescapeDataString($rootUri.MakeRelativeUri($targetUri).ToString()).Replace("\", "/")
}

function Assert-SafeReportPath {
    param([string]$Path)

    if (-not (Test-PathInsideRepo $Path)) {
        return
    }

    $relativePath = Get-RelativeRepoPath $Path
    if (-not (Test-GitIgnored $relativePath)) {
        throw "OutputPath inside repository must be ignored by git: $relativePath"
    }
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

function Resolve-PortList {
    param([string[]]$RawPorts)
    $ports = [System.Collections.Generic.HashSet[int]]::new()
    foreach ($rawPort in $RawPorts) {
        foreach ($item in ($rawPort -split ",")) {
            $trimmed = $item.Trim()
            if ([string]::IsNullOrWhiteSpace($trimmed)) {
                continue
            }
            $parsed = 0
            if (-not [int]::TryParse($trimmed, [ref]$parsed) -or $parsed -lt 1 -or $parsed -gt 65535) {
                throw "Port must be an integer from 1 to 65535, got: $trimmed"
            }
            [void]$ports.Add($parsed)
        }
    }
    return @($ports.GetEnumerator() | Sort-Object)
}

function Get-LocalArtifactSummary {
    $jsonText = & powershell -NoProfile -ExecutionPolicy Bypass -File "scripts/clean-local-artifacts.ps1" -Json
    if ($LASTEXITCODE -ne 0) {
        throw "clean-local-artifacts preview failed with exit code $LASTEXITCODE"
    }
    return ($jsonText | ConvertFrom-Json)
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

    $sensitiveIgnorePaths = @(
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
    foreach ($path in $sensitiveIgnorePaths) {
        if (Test-GitIgnored $path) {
            Add-Check $checks "ignore.$path" "pass" "$path is ignored by git"
        } else {
            Add-Check $checks "ignore.$path" "block" "$path is not ignored by git"
        }
    }

    $localArtifactIgnorePaths = @(
        "alaric",
        "alaric.exe",
        "app.test",
        "app.test.exe"
    )
    foreach ($path in $localArtifactIgnorePaths) {
        if (Test-GitIgnored $path) {
            Add-Check $checks "ignore.local_artifact.$path" "pass" "$path is ignored by git"
        } else {
            Add-Check $checks "ignore.local_artifact.$path" "block" "$path must be ignored by git"
        }
    }

    $localAgentArtifactIgnorePaths = @(
        ".alaric/repo-map.md",
        ".alaric/context/agent-context.md",
        ".alaric/changes/probe.md"
    )
    foreach ($path in $localAgentArtifactIgnorePaths) {
        if (Test-GitIgnored $path) {
            Add-Check $checks "ignore.local_agent_artifact.$path" "pass" "$path is ignored by git"
        } else {
            Add-Check $checks "ignore.local_agent_artifact.$path" "block" "$path must be ignored by git"
        }
    }

    $trackedLocalArtifactPaths = @(
        "alaric",
        "*.exe",
        "*.test"
    )
    $trackedLocalArtifacts = @(Get-GitList (@("ls-files", "--") + $trackedLocalArtifactPaths) | Sort-Object -Unique)
    if ($trackedLocalArtifacts.Count -eq 0) {
        Add-Check $checks "artifacts.tracked_build_files" "pass" "no known local build artifacts are tracked"
    } else {
        Add-Check $checks "artifacts.tracked_build_files" "block" "known local build artifact is tracked" ($trackedLocalArtifacts -join ", ")
    }

    $trackedSensitivePatterns = @(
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
    $trackedSensitive = @(Get-GitList (@("ls-files", "--") + $trackedSensitivePatterns) | Sort-Object -Unique)
    if ($trackedSensitive.Count -eq 0) {
        Add-Check $checks "secrets.tracked_files" "pass" "no known sensitive file patterns are tracked"
    } else {
        Add-Check $checks "secrets.tracked_files" "block" "known sensitive file pattern is tracked" ($trackedSensitive -join ", ")
    }

    if (Test-Path "scripts/clean-local-artifacts.ps1" -PathType Leaf) {
        try {
            $artifactSummary = Get-LocalArtifactSummary
            if ($artifactSummary.count -gt 0) {
                Add-Check $checks "artifacts.local_cleanup" "review" "ignored local artifacts can be cleaned" "$($artifactSummary.count) item(s), $($artifactSummary.total_size_bytes) bytes; run scripts\clean-local-artifacts.ps1 before -Apply"
            } else {
                Add-Check $checks "artifacts.local_cleanup" "pass" "no ignored local cleanup candidates"
            }
        } catch {
            Add-Check $checks "artifacts.local_cleanup" "review" "local artifact cleanup preview failed" $_.Exception.Message
        }
    } else {
        Add-Check $checks "artifacts.local_cleanup" "review" "local artifact cleanup script is missing"
    }

    $frontendDir = Join-Path $repoRoot "frontend"
    if (Test-Path (Join-Path $frontendDir "package.json") -PathType Leaf) {
        Add-Check $checks "frontend.package" "pass" "frontend package.json exists"
        $hasNodeModules = Test-Path (Join-Path $frontendDir "node_modules") -PathType Container
        $hasNpm = Test-CommandAvailable "npm"
        if ($hasNodeModules -and $hasNpm) {
            Add-Check $checks "frontend.node_modules" "pass" "frontend dependencies are installed and npm is available"
        } elseif ($hasNodeModules) {
            Add-Check $checks "frontend.node_modules" "review" "frontend dependencies are installed but npm is unavailable" "frontend npm-based checks will be skipped until npm is on PATH"
        } else {
            Add-Check $checks "frontend.node_modules" "review" "frontend/node_modules is missing" "run npm ci in frontend before frontend checks"
        }
    } else {
        Add-Check $checks "frontend.package" "review" "frontend package.json was not found"
    }

    foreach ($port in (Resolve-PortList $Ports)) {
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
            $target = if ([System.IO.Path]::IsPathRooted($OutputPath)) { [System.IO.Path]::GetFullPath($OutputPath) } else { [System.IO.Path]::GetFullPath((Join-Path $repoRoot $OutputPath)) }
            Assert-SafeReportPath $target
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
