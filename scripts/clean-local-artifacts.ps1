param(
    [switch]$Apply,
    [switch]$Json
)

$ErrorActionPreference = "Stop"

$scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$repoRoot = Resolve-Path (Join-Path $scriptDir "..")

function ConvertTo-SafeText {
    param([AllowNull()][object]$Value)

    if ($null -eq $Value) {
        return ""
    }

    $safe = [string]$Value
    $safe = $safe -replace '(?i)(api[_-]?key|token|bearer|password|secret)\s*[:=]\s*[^,\s;''"]+', '$1=[redacted]'
    $safe = $safe -replace '(?i)Bearer\s+[A-Za-z0-9._~+/\-]+=*', 'Bearer [redacted]'
    $safe = $safe -replace 'sk-[A-Za-z0-9_\-]{8,}', 'sk-[redacted]'
    $safe = $safe -replace 'github_pat_[A-Za-z0-9_]{8,}', 'github_pat_[redacted]'
    $safe = $safe -replace 'gh[pousr]_[A-Za-z0-9_]{8,}', 'gh[redacted]'
    $safe = $safe -replace 'ya29\.[A-Za-z0-9_\-]+', 'ya29.[redacted]'
    $safe = $safe -replace 'xox[baprs]-[A-Za-z0-9\-]+', 'xox[redacted]'
    return $safe
}

function Get-RelativeRepoPath {
    param([string]$Path)

    $rootUri = [System.Uri](([System.IO.Path]::GetFullPath($repoRoot.Path).TrimEnd('\', '/') + [System.IO.Path]::DirectorySeparatorChar))
    $targetUri = [System.Uri]([System.IO.Path]::GetFullPath($Path))
    return [System.Uri]::UnescapeDataString($rootUri.MakeRelativeUri($targetUri).ToString()).Replace("\", "/")
}

function Assert-InRepo {
    param([string]$Path)

    $root = [System.IO.Path]::GetFullPath($repoRoot.Path).TrimEnd('\', '/')
    $target = [System.IO.Path]::GetFullPath($Path).TrimEnd('\', '/')
    if (-not ($target.Equals($root, [System.StringComparison]::OrdinalIgnoreCase) -or $target.StartsWith($root + [System.IO.Path]::DirectorySeparatorChar, [System.StringComparison]::OrdinalIgnoreCase))) {
        throw "cleanup target must stay inside repository: $(ConvertTo-SafeText $Path)"
    }
}

function Test-GitIgnored {
    param([string]$RelativePath)

    git check-ignore -q -- $RelativePath
    return $LASTEXITCODE -eq 0
}

function Get-PathSizeBytes {
    param([string]$Path)

    if (Test-Path -LiteralPath $Path -PathType Leaf) {
        return (Get-Item -LiteralPath $Path -Force).Length
    }
    $sum = (Get-ChildItem -LiteralPath $Path -Recurse -Force -File -ErrorAction SilentlyContinue | Measure-Object Length -Sum).Sum
    if ($null -eq $sum) {
        return 0
    }
    return [int64]$sum
}

function Assert-NotReparsePoint {
    param(
        [string]$Path,
        [string]$RelativePath
    )

    $item = Get-Item -LiteralPath $Path -Force
    if (($item.Attributes -band [System.IO.FileAttributes]::ReparsePoint) -ne 0) {
        throw "cleanup target must not be a symlink or junction: $(ConvertTo-SafeText $RelativePath)"
    }
    return $item
}

function Assert-NoNestedReparsePoints {
    param(
        [string]$Path,
        [string]$RelativePath
    )

    if (-not (Test-Path -LiteralPath $Path -PathType Container)) {
        return
    }

    $nested = @(Get-ChildItem -LiteralPath $Path -Recurse -Force -Attributes ReparsePoint -ErrorAction SilentlyContinue | Select-Object -First 1)
    if ($nested.Count -gt 0) {
        $nestedRelative = Get-RelativeRepoPath $nested[0].FullName
        throw "cleanup target must not contain a symlink or junction: $(ConvertTo-SafeText $nestedRelative)"
    }
}

function Get-PublicCandidate {
    param([object]$Candidate)

    [pscustomobject]@{
        path       = ConvertTo-SafeText $Candidate.path
        kind       = ConvertTo-SafeText $Candidate.kind
        size_bytes = [int64]$Candidate.size_bytes
        reason     = ConvertTo-SafeText $Candidate.reason
    }
}

function Add-Candidate {
    param(
        [System.Collections.Generic.List[object]]$Candidates,
        [string]$Path,
        [string]$Reason
    )

    if (-not (Test-Path -LiteralPath $Path)) {
        return
    }

    $fullPath = [System.IO.Path]::GetFullPath($Path)
    Assert-InRepo $fullPath
    $relativePath = Get-RelativeRepoPath $fullPath
    if (-not (Test-GitIgnored $relativePath)) {
        throw "cleanup target must be ignored by git: $(ConvertTo-SafeText $relativePath)"
    }

    $item = Assert-NotReparsePoint $fullPath $relativePath
    Assert-NoNestedReparsePoints $fullPath $relativePath
    $Candidates.Add([pscustomobject]@{
        path = $relativePath
        full_path = $fullPath
        kind = if ($item.PSIsContainer) { "directory" } else { "file" }
        size_bytes = Get-PathSizeBytes $fullPath
        reason = $Reason
    }) | Out-Null
}

Push-Location $repoRoot
try {
    $candidates = [System.Collections.Generic.List[object]]::new()

    foreach ($dir in @(Get-ChildItem -LiteralPath $repoRoot -Directory -Force -Filter "tmp_*")) {
        Add-Candidate $candidates $dir.FullName "root temporary QA artifact"
    }

    foreach ($file in @(Get-ChildItem -LiteralPath $repoRoot -File -Force -Filter "tmp_process_health_*.json")) {
        Add-Candidate $candidates $file.FullName "process health sample artifact"
    }

    foreach ($pattern in @("*.exe", "*.test")) {
        foreach ($file in @(Get-ChildItem -LiteralPath $repoRoot -File -Force -Filter $pattern)) {
            Add-Candidate $candidates $file.FullName "root Go build/test artifact"
        }
    }
    Add-Candidate $candidates (Join-Path $repoRoot "alaric") "root Go build artifact"

    foreach ($dirName in @("coverage", "frontend/coverage")) {
        Add-Candidate $candidates (Join-Path $repoRoot $dirName) "local coverage artifact"
    }
    foreach ($pattern in @("coverage.out", "*_coverage.out", "*_coverage_new.out")) {
        foreach ($file in @(Get-ChildItem -LiteralPath $repoRoot -File -Force -Filter $pattern)) {
            Add-Candidate $candidates $file.FullName "local coverage artifact"
        }
    }

    foreach ($fileName in @("debug_js.txt", "test-sse.html", "alaric_web.log", "alaric_web.err")) {
        Add-Candidate $candidates (Join-Path $repoRoot $fileName) "root local debug artifact"
    }
    Add-Candidate $candidates (Join-Path $repoRoot "cmd/debug_api") "root local debug artifact"

    Add-Candidate $candidates (Join-Path $repoRoot "frontend/.tmp-vite-changes-qa.log") "frontend QA log"

    $sortedCandidates = @($candidates | Sort-Object path)
    $summary = [pscustomobject]@{
        schema_version = 1
        mode = if ($Apply) { "apply" } else { "preview" }
        count = $candidates.Count
        total_size_bytes = [int64](($candidates | Measure-Object size_bytes -Sum).Sum)
        candidates = @($sortedCandidates | ForEach-Object { Get-PublicCandidate $_ })
        sensitive_policy = [ordered]@{
            stores_secret_value = $false
            stores_full_path    = $false
            stores_full_output  = $false
        }
    }

    if ($Apply) {
        foreach ($candidate in $sortedCandidates) {
            Assert-InRepo $candidate.full_path
            if (-not (Test-GitIgnored $candidate.path)) {
                throw "cleanup target became non-ignored before removal: $(ConvertTo-SafeText $candidate.path)"
            }
            Assert-NotReparsePoint $candidate.full_path $candidate.path | Out-Null
            Assert-NoNestedReparsePoints $candidate.full_path $candidate.path
            Remove-Item -LiteralPath $candidate.full_path -Recurse -Force
        }
    }

    if ($Json) {
        $summary | ConvertTo-Json -Depth 5
    } else {
        Write-Host "clean-local-artifacts:$($summary.mode) count=$($summary.count) bytes=$($summary.total_size_bytes)"
        foreach ($candidate in $summary.candidates) {
            Write-Host "[$($candidate.kind)] $($candidate.path) - $($candidate.size_bytes) bytes - $($candidate.reason)"
        }
        if (-not $Apply -and $summary.count -gt 0) {
            Write-Host "Run with -Apply to remove these ignored local artifacts."
        }
    }
} finally {
    Pop-Location
}
