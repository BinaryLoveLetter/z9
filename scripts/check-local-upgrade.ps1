param(
    [switch]$Json,
    [string]$OutputPath = ""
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

    return [pscustomobject]@{
        id      = $Id
        status  = $Status
        message = ConvertTo-SafeText $Message
        detail  = ConvertTo-SafeText $Detail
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

function Invoke-TextCommand {
    param(
        [string]$FilePath,
        [string[]]$Arguments
    )

    $previousErrorActionPreference = $ErrorActionPreference
    $ErrorActionPreference = "Stop"
    $exitCode = 1
    $output = @()
    try {
        $output = & $FilePath @Arguments 2>&1
        if ($null -ne $LASTEXITCODE) {
            $exitCode = $LASTEXITCODE
        } else {
            $exitCode = 0
        }
    } catch {
        $output = @($_.Exception.Message)
        $exitCode = 1
    } finally {
        $ErrorActionPreference = $previousErrorActionPreference
    }
    return [pscustomobject]@{
        exit_code = $exitCode
        output    = ConvertTo-SafeText -Text ((($output | Select-Object -First 4) -join "`n").Trim()) -MaxLength 0
    }
}

function Test-CommandAvailable {
    param([string]$Name)
    return $null -ne (Get-Command $Name -ErrorAction SilentlyContinue)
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

function Assert-SafeReportPath {
    param([string]$Path)

    if (-not (Test-PathInsideRepo $Path)) {
        return
    }

    $relativePath = Get-RelativeRepoPath $Path
    if (-not (Test-GitIgnored $relativePath)) {
        throw "OutputPath inside repository must be ignored by git: $(ConvertTo-SafeText $relativePath)"
    }
}

function ConvertTo-VersionParts {
    param([string]$VersionText)

    $match = [regex]::Match($VersionText, '([0-9]+)(?:\.([0-9]+))?(?:\.([0-9]+))?')
    if (-not $match.Success) {
        return $null
    }
    return @(
        [int]$match.Groups[1].Value,
        $(if ($match.Groups[2].Success) { [int]$match.Groups[2].Value } else { 0 }),
        $(if ($match.Groups[3].Success) { [int]$match.Groups[3].Value } else { 0 })
    )
}

function Compare-VersionParts {
    param(
        [int[]]$Left,
        [int[]]$Right
    )

    for ($i = 0; $i -lt 3; $i++) {
        if ($Left[$i] -lt $Right[$i]) { return -1 }
        if ($Left[$i] -gt $Right[$i]) { return 1 }
    }
    return 0
}

function Test-VersionRange {
    param(
        [string]$Version,
        [string]$Range
    )

    $parts = ConvertTo-VersionParts $Version
    if ($null -eq $parts -or [string]::IsNullOrWhiteSpace($Range)) {
        return $false
    }
    foreach ($token in ($Range -split "\s+" | Where-Object { $_ })) {
        $match = [regex]::Match($token, '^(>=|>|<=|<|=)?([0-9]+(?:\.[0-9]+){0,2})$')
        if (-not $match.Success) {
            continue
        }
        $operator = if ($match.Groups[1].Success) { $match.Groups[1].Value } else { "=" }
        $required = ConvertTo-VersionParts $match.Groups[2].Value
        $comparison = Compare-VersionParts $parts $required
        $ok = switch ($operator) {
            ">=" { $comparison -ge 0 }
            ">"  { $comparison -gt 0 }
            "<=" { $comparison -le 0 }
            "<"  { $comparison -lt 0 }
            "="  { $comparison -eq 0 }
            default { $false }
        }
        if (-not $ok) {
            return $false
        }
    }
    return $true
}

function Get-ObjectPropertyNames {
    param([object]$Object)

    if ($null -eq $Object) {
        return @()
    }
    return @($Object.PSObject.Properties.Name | Sort-Object)
}

function Compare-NameSets {
    param(
        [string[]]$Expected,
        [string[]]$Actual
    )

    $missing = @($Expected | Where-Object { $Actual -notcontains $_ })
    $extra = @($Actual | Where-Object { $Expected -notcontains $_ })
    return [pscustomobject]@{
        missing = $missing
        extra   = $extra
    }
}

Push-Location $repoRoot
try {
    $checks = [System.Collections.Generic.List[object]]::new()
    $toolVersions = [ordered]@{}
    $manifest = [ordered]@{}

    $goModPath = "go.mod"
    if (Test-Path $goModPath -PathType Leaf) {
        $goModText = Get-Content -Raw -LiteralPath $goModPath
        $goDirectiveMatch = [regex]::Match($goModText, '(?m)^go\s+([0-9]+(?:\.[0-9]+)?)\s*$')
        if ($goDirectiveMatch.Success) {
            $goDirective = $goDirectiveMatch.Groups[1].Value
            $manifest.go_directive = $goDirective
            Add-Check $checks "upgrade.go_mod.directive" "pass" "go.mod declares Go version" $goDirective
        } else {
            Add-Check $checks "upgrade.go_mod.directive" "block" "go.mod is missing a Go version directive"
        }

        if (Test-CommandAvailable "go") {
            $goVersionResult = Invoke-TextCommand "go" @("version")
            $toolVersions.go = $goVersionResult.output
            if ($goVersionResult.exit_code -eq 0 -and $goVersionResult.output -match 'go([0-9]+(?:\.[0-9]+){1,2})') {
                $installedGo = $Matches[1]
                if ($goDirectiveMatch.Success -and (Test-VersionRange $installedGo (">=$goDirective"))) {
                    Add-Check $checks "upgrade.go.version" "pass" "installed Go satisfies go.mod directive" "installed=$installedGo required=$goDirective"
                } else {
                    Add-Check $checks "upgrade.go.version" "block" "installed Go does not satisfy go.mod directive" "installed=$installedGo required=$goDirective"
                }
            } else {
                Add-Check $checks "upgrade.go.version" "review" "go version output could not be parsed" $goVersionResult.output
            }
        } else {
            Add-Check $checks "upgrade.go.version" "block" "go is not available on PATH"
        }

        if (Test-Path "go.sum" -PathType Leaf) {
            Add-Check $checks "upgrade.go_sum.exists" "pass" "go.sum exists"
            $changedGoManifests = @(
                git diff --name-only -- go.mod go.sum
                git diff --cached --name-only -- go.mod go.sum
            ) | Where-Object { $_ } | Sort-Object -Unique
            if ($changedGoManifests -contains "go.mod" -and $changedGoManifests -notcontains "go.sum") {
                Add-Check $checks "upgrade.go_sum.diff_pair" "review" "go.mod changed without go.sum in the current diff" "run go mod tidy if dependencies changed"
            } else {
                Add-Check $checks "upgrade.go_sum.diff_pair" "pass" "go.mod and go.sum diff pairing looks consistent"
            }
        } else {
            Add-Check $checks "upgrade.go_sum.exists" "review" "go.sum is missing"
        }
    } else {
        Add-Check $checks "upgrade.go_mod.exists" "block" "go.mod is missing"
    }

    $frontendPackagePath = "frontend/package.json"
    $frontendLockPath = "frontend/package-lock.json"
    if (Test-Path $frontendPackagePath -PathType Leaf) {
        $packageJson = Get-Content -Raw -LiteralPath $frontendPackagePath | ConvertFrom-Json
        $manifest.node_engine = ConvertTo-SafeText ([string]$packageJson.engines.node)
        $manifest.npm_engine = ConvertTo-SafeText ([string]$packageJson.engines.npm)
        Add-Check $checks "upgrade.frontend.package" "pass" "frontend package.json exists"

        $nodeAvailable = Test-CommandAvailable "node"
        if ($nodeAvailable) {
            $nodeVersionResult = Invoke-TextCommand "node" @("--version")
            $toolVersions.node = $nodeVersionResult.output
            $nodeVersion = $nodeVersionResult.output.TrimStart("v")
            if ($nodeVersionResult.exit_code -eq 0 -and (Test-VersionRange $nodeVersion $packageJson.engines.node)) {
                Add-Check $checks "upgrade.node.version" "pass" "installed Node satisfies frontend engines" "installed=$nodeVersion required=$($packageJson.engines.node)"
            } else {
                Add-Check $checks "upgrade.node.version" "review" "installed Node does not satisfy frontend engines" "installed=$nodeVersion required=$($packageJson.engines.node)"
            }
        } else {
            Add-Check $checks "upgrade.node.version" "review" "node is not available on PATH"
        }

        $npmAvailable = Test-CommandAvailable "npm"
        if ($npmAvailable) {
            $npmVersionResult = Invoke-TextCommand "npm" @("--version")
            $toolVersions.npm = $npmVersionResult.output
            $npmVersion = $npmVersionResult.output.Trim()
            if ($npmVersionResult.exit_code -eq 0 -and (Test-VersionRange $npmVersion $packageJson.engines.npm)) {
                Add-Check $checks "upgrade.npm.version" "pass" "installed npm satisfies frontend engines" "installed=$npmVersion required=$($packageJson.engines.npm)"
            } else {
                Add-Check $checks "upgrade.npm.version" "review" "installed npm does not satisfy frontend engines" "installed=$npmVersion required=$($packageJson.engines.npm)"
            }
        } else {
            Add-Check $checks "upgrade.npm.version" "review" "npm is not available on PATH"
        }

        if (Test-Path $frontendLockPath -PathType Leaf) {
            if (-not $nodeAvailable) {
                Add-Check $checks "upgrade.frontend.lockfile_parse" "review" "package-lock was not parsed because node is not available on PATH"
                $lockSummary = $null
            } else {
                $lockScript = "const fs=require('fs');const lock=JSON.parse(fs.readFileSync('frontend/package-lock.json','utf8'));const root=(lock.packages&&lock.packages[''])||{};console.log(JSON.stringify({lockfileVersion:lock.lockfileVersion,dependencies:Object.keys(root.dependencies||{}).sort(),devDependencies:Object.keys(root.devDependencies||{}).sort()}));"
                $lockResult = Invoke-TextCommand "node" @("-e", $lockScript)
                if ($lockResult.exit_code -ne 0) {
                    Add-Check $checks "upgrade.frontend.lockfile_parse" "review" "package-lock could not be parsed by node" $lockResult.output
                    $lockSummary = $null
                } else {
                    $lockSummary = $lockResult.output | ConvertFrom-Json
                    Add-Check $checks "upgrade.frontend.lockfile_parse" "pass" "package-lock parsed through node"
                }
            }

            if ($null -ne $lockSummary) {
                $manifest.lockfile_version = [int]$lockSummary.lockfileVersion
            }
            if ($null -ne $lockSummary -and [int]$lockSummary.lockfileVersion -ge 3) {
                Add-Check $checks "upgrade.frontend.lockfile_version" "pass" "package-lock uses npm lockfile v3 or newer" "lockfileVersion=$($lockSummary.lockfileVersion)"
            } else {
                $lockVersionDetail = if ($null -eq $lockSummary) { "lockfileVersion=unknown" } else { "lockfileVersion=$($lockSummary.lockfileVersion)" }
                Add-Check $checks "upgrade.frontend.lockfile_version" "review" "package-lock uses an older or unknown lockfile version" $lockVersionDetail
            }

            if ($null -ne $lockSummary) {
                $depCompare = Compare-NameSets (Get-ObjectPropertyNames $packageJson.dependencies) @($lockSummary.dependencies)
                $devDepCompare = Compare-NameSets (Get-ObjectPropertyNames $packageJson.devDependencies) @($lockSummary.devDependencies)
                if ($depCompare.missing.Count -eq 0 -and $depCompare.extra.Count -eq 0 -and $devDepCompare.missing.Count -eq 0 -and $devDepCompare.extra.Count -eq 0) {
                    Add-Check $checks "upgrade.frontend.lock_matches_manifest" "pass" "package-lock root dependencies match package.json"
                } else {
                    $detail = "deps missing=$($depCompare.missing.Count) extra=$($depCompare.extra.Count); dev missing=$($devDepCompare.missing.Count) extra=$($devDepCompare.extra.Count)"
                    Add-Check $checks "upgrade.frontend.lock_matches_manifest" "review" "package-lock root dependencies differ from package.json" $detail
                }
            } else {
                Add-Check $checks "upgrade.frontend.lock_matches_manifest" "review" "package-lock root dependencies were not compared"
            }
        } else {
            Add-Check $checks "upgrade.frontend.lockfile" "review" "frontend package-lock.json is missing" "run npm install in frontend if dependency manifest changed"
        }
    } else {
        Add-Check $checks "upgrade.frontend.package" "review" "frontend package.json is missing"
    }

    $blockCount = @($checks | Where-Object { $_.status -eq "block" }).Count
    $reviewCount = @($checks | Where-Object { $_.status -eq "review" }).Count
    $passCount = @($checks | Where-Object { $_.status -eq "pass" }).Count
    $status = if ($blockCount -gt 0) { "block" } elseif ($reviewCount -gt 0) { "review" } else { "pass" }

    $outputGitIgnored = $false
    if (-not [string]::IsNullOrWhiteSpace($OutputPath)) {
        $target = if ([System.IO.Path]::IsPathRooted($OutputPath)) { [System.IO.Path]::GetFullPath($OutputPath) } else { [System.IO.Path]::GetFullPath((Join-Path $repoRoot $OutputPath)) }
        if (Test-PathInsideRepo $target) {
            $outputGitIgnored = Test-GitIgnored (Get-RelativeRepoPath $target)
        }
    }

    $report = [ordered]@{
        schema_version = 1
        generated_at   = (Get-Date).ToString("o")
        status         = $status
        pass_count     = $passCount
        review_count   = $reviewCount
        block_count    = $blockCount
        checks         = @($checks)
        manifest       = $manifest
        tool_versions  = $toolVersions
        sensitive_policy = [ordered]@{
            stores_secret_value  = $false
            mutates_dependencies = $false
            output_git_ignored   = $outputGitIgnored
        }
    }

    if ($Json) {
        $jsonText = $report | ConvertTo-Json -Depth 8
        if (-not [string]::IsNullOrWhiteSpace($OutputPath)) {
            Assert-SafeReportPath $target
            $targetDir = Split-Path -Parent $target
            if (-not [string]::IsNullOrWhiteSpace($targetDir)) {
                New-Item -ItemType Directory -Force -Path $targetDir | Out-Null
            }
            Set-Content -LiteralPath $target -Value $jsonText -Encoding UTF8
            Write-Host ("local-upgrade:report " + (ConvertTo-SafeText (Get-RelativeRepoPath $target)))
        } else {
            $jsonText
        }
    } else {
        Write-Host "local-upgrade:$status pass=$passCount review=$reviewCount block=$blockCount"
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
