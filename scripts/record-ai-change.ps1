param(
    [Parameter(Mandatory = $true)]
    [string]$Goal,
    [string]$Validation = "",
    [string]$Notes = "",
    [string]$OutputDir = ".alaric/changes"
)

$ErrorActionPreference = "Stop"

$scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$repoRoot = Resolve-Path (Join-Path $scriptDir "..")

function Resolve-RepoPath {
    param([string]$Path)

    if ([System.IO.Path]::IsPathRooted($Path)) {
        return [System.IO.Path]::GetFullPath($Path)
    }
    return [System.IO.Path]::GetFullPath((Join-Path $repoRoot $Path))
}

function Assert-InRepo {
    param([string]$Path)

    $root = [System.IO.Path]::GetFullPath($repoRoot.Path).TrimEnd('\', '/')
    $target = [System.IO.Path]::GetFullPath($Path).TrimEnd('\', '/')
    if (-not ($target.Equals($root, [System.StringComparison]::OrdinalIgnoreCase) -or $target.StartsWith($root + [System.IO.Path]::DirectorySeparatorChar, [System.StringComparison]::OrdinalIgnoreCase))) {
        throw "OutputDir must stay inside repository: $Path"
    }
}

function Get-RelativeRepoPath {
    param([string]$Path)

    $rootUri = [System.Uri](([System.IO.Path]::GetFullPath($repoRoot.Path).TrimEnd('\', '/') + [System.IO.Path]::DirectorySeparatorChar))
    $targetUri = [System.Uri]([System.IO.Path]::GetFullPath($Path))
    return [System.Uri]::UnescapeDataString($rootUri.MakeRelativeUri($targetUri).ToString()).Replace("\", "/")
}

function ConvertTo-SafeSlug {
    param([string]$Text)

    $slug = ($Text.ToLowerInvariant() -replace '[^a-z0-9\u4e00-\u9fa5]+', '-').Trim('-')
    if ([string]::IsNullOrWhiteSpace($slug)) {
        return "ai-change"
    }
    if ($slug.Length -gt 48) {
        return $slug.Substring(0, 48).Trim('-')
    }
    return $slug
}

function Get-UniqueChangeRecordPath {
    param(
        [string]$Directory,
        [string]$BaseName,
        [string]$Extension
    )

    $candidate = Join-Path $Directory "$BaseName$Extension"
    if (-not (Test-Path -LiteralPath $candidate)) {
        return $candidate
    }

    $index = 2
    while ($true) {
        $candidate = Join-Path $Directory "$BaseName-$index$Extension"
        if (-not (Test-Path -LiteralPath $candidate)) {
            return $candidate
        }
        $index++
    }
}

Push-Location $repoRoot
try {
    $targetDir = Resolve-RepoPath $OutputDir
    Assert-InRepo $targetDir

    $targetDirRelative = Get-RelativeRepoPath $targetDir
    git check-ignore -q -- $targetDirRelative
    if ($LASTEXITCODE -ne 0) {
        throw "$targetDirRelative must be ignored by git before writing AI change records"
    }

    $branch = (git rev-parse --abbrev-ref HEAD).Trim()
    if ($LASTEXITCODE -ne 0) {
        throw "git rev-parse failed with exit code $LASTEXITCODE"
    }

    $head = (git rev-parse --short HEAD).Trim()
    if ($LASTEXITCODE -ne 0) {
        throw "git rev-parse --short HEAD failed with exit code $LASTEXITCODE"
    }

    $statusLines = @(git status --short)
    if ($LASTEXITCODE -ne 0) {
        throw "git status --short failed with exit code $LASTEXITCODE"
    }

    $slug = ConvertTo-SafeSlug $Goal
    $timestamp = Get-Date -Format "yyyyMMdd-HHmmss"
    $target = Get-UniqueChangeRecordPath $targetDir "$timestamp-$slug" ".md"

    $lines = [System.Collections.Generic.List[string]]::new()
    $lines.Add("# AI Change Record") | Out-Null
    $lines.Add("") | Out-Null
    $lines.Add("- Time: $(Get-Date -Format 'yyyy-MM-dd HH:mm:ss zzz')") | Out-Null
    $lines.Add("- Branch: ``$branch``") | Out-Null
    $lines.Add("- Base commit: ``$head``") | Out-Null
    $lines.Add("- Goal: $Goal") | Out-Null
    if (-not [string]::IsNullOrWhiteSpace($Validation)) {
        $lines.Add("- Validation: $Validation") | Out-Null
    }
    if (-not [string]::IsNullOrWhiteSpace($Notes)) {
        $lines.Add("- Notes: $Notes") | Out-Null
    }
    $lines.Add("") | Out-Null
    $lines.Add("## Current Changed Files") | Out-Null
    $lines.Add("") | Out-Null
    if ($statusLines.Count -eq 0) {
        $lines.Add("- No local changes") | Out-Null
    } else {
        foreach ($line in $statusLines) {
            $lines.Add("- ``$line``") | Out-Null
        }
    }
    $lines.Add("") | Out-Null
    $lines.Add("## Rollback Notes") | Out-Null
    $lines.Add("") | Out-Null
    $lines.Add("- Inspect `git diff` and `git status --short` first.") | Out-Null
    $lines.Add("- Revert uncommitted files selectively. For committed changes, prefer a follow-up fix commit over rewriting history.") | Out-Null
    $lines.Add("- This record intentionally omits diff content to avoid storing sensitive data.") | Out-Null

    New-Item -ItemType Directory -Force -Path $targetDir | Out-Null
    $lines | Set-Content -LiteralPath $target -Encoding UTF8

    $targetRelative = Get-RelativeRepoPath $target
    Write-Host "ai-change-record:ok $targetRelative"
} finally {
    Pop-Location
}
