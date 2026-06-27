param(
    [string]$OutputPath = ".alaric/repo-map.md",
    [int]$MaxFiles = 80,
    [int]$MaxSymbolsPerFile = 20
)

$ErrorActionPreference = "Stop"

$scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$repoRoot = Resolve-Path (Join-Path $scriptDir "..")
$repoRootPath = [System.IO.Path]::GetFullPath($repoRoot.Path)
$utf8NoBom = [System.Text.UTF8Encoding]::new($false)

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
        throw "OutputPath must stay inside repository: $(ConvertTo-SafeText $Path)"
    }
}

function Get-RelativeRepoPath {
    param([string]$Path)

    $rootUri = [System.Uri](([System.IO.Path]::GetFullPath($repoRoot.Path).TrimEnd('\', '/') + [System.IO.Path]::DirectorySeparatorChar))
    $targetUri = [System.Uri]([System.IO.Path]::GetFullPath($Path))
    return [System.Uri]::UnescapeDataString($rootUri.MakeRelativeUri($targetUri).ToString()).Replace("\", "/")
}

function Get-TrackedFiles {
    $output = @(git -c core.quotepath=false ls-files)
    if ($LASTEXITCODE -ne 0) {
        throw "git ls-files failed with exit code $LASTEXITCODE"
    }
    $files = [System.Collections.Generic.List[string]]::new()
    foreach ($line in $output) {
        if (-not [string]::IsNullOrWhiteSpace($line)) {
            $files.Add($line) | Out-Null
        }
    }
    return @($files)
}

function Get-TopDirectory {
    param([string]$Path)

    $parts = $Path -split "[/\\]"
    if ($parts.Count -le 1) {
        return "."
    }
    return $parts[0]
}

function Test-SourceFile {
    param([string]$Path)

    if ($Path -match '(^|/|\\)(coverage|dist)(/|\\)') {
        return $false
    }
    return $Path -match '\.(go|ts|tsx|js|jsx)$'
}

function Get-SourceFiles {
    param(
        [string[]]$TrackedFiles,
        [int]$Limit
    )

    $sourceFiles = [System.Collections.Generic.List[string]]::new()
    foreach ($file in $TrackedFiles) {
        if (Test-SourceFile $file) {
            $sourceFiles.Add($file) | Out-Null
            if ($sourceFiles.Count -ge $Limit) {
                break
            }
        }
    }
    return @($sourceFiles)
}

function Read-Utf8SourceLines {
    param([string]$Path)

    return [System.IO.File]::ReadLines($Path, [System.Text.Encoding]::UTF8)
}

function Get-Sha256Text {
    param([string]$Text)

    $sha = [System.Security.Cryptography.SHA256]::Create()
    try {
        $bytes = [System.Text.Encoding]::UTF8.GetBytes($Text)
        return [System.BitConverter]::ToString($sha.ComputeHash($bytes)).Replace("-", "").ToLowerInvariant()
    } finally {
        $sha.Dispose()
    }
}

function ConvertTo-StableGeneratedText {
    param([string]$Text)

    if ($null -eq $Text) {
        return ""
    }
    return $Text -replace '(?m)^Generated at: .+$', 'Generated at: [stable]'
}

function Write-Utf8LinesIfChanged {
    param(
        [string]$Path,
        [System.Collections.Generic.List[string]]$Lines
    )

    $newText = [string]::Join([Environment]::NewLine, $Lines.ToArray()) + [Environment]::NewLine
    if (Test-Path -LiteralPath $Path -PathType Leaf) {
        $currentText = [System.IO.File]::ReadAllText($Path, [System.Text.Encoding]::UTF8)
        if ((ConvertTo-StableGeneratedText $currentText) -eq (ConvertTo-StableGeneratedText $newText)) {
            return $false
        }
    }

    [System.IO.File]::WriteAllText($Path, $newText, $utf8NoBom)
    return $true
}

function Get-RepoMapMetadataPath {
    param([string]$Path)

    $directory = Split-Path -Parent $Path
    $fileName = [System.IO.Path]::GetFileNameWithoutExtension($Path)
    return [System.IO.Path]::Combine($directory, ($fileName + ".meta.json"))
}

function Get-RepoMapPathStateLine {
    param([string]$RelativePath)

    $nativeRelativePath = $RelativePath.Replace("/", [System.IO.Path]::DirectorySeparatorChar)
    $fullPath = [System.IO.Path]::Combine($repoRootPath, $nativeRelativePath)
    if ([System.IO.File]::Exists($fullPath)) {
        $item = [System.IO.FileInfo]::new($fullPath)
        return "file|$RelativePath|$($item.Length)|$($item.LastWriteTimeUtc.Ticks)"
    }
    if ([System.IO.Directory]::Exists($fullPath)) {
        $item = [System.IO.DirectoryInfo]::new($fullPath)
        return "dir|$RelativePath|$($item.LastWriteTimeUtc.Ticks)"
    }
    return "missing|$RelativePath"
}

function Get-RepoMapStateFingerprint {
    param(
        [string[]]$TrackedFiles,
        [string[]]$SourceFiles,
        [string[]]$ImportantFiles,
        [int]$MaxFiles,
        [int]$MaxSymbolsPerFile
    )

    $lines = [System.Collections.Generic.List[string]]::new()
    $lines.Add("repo-map-state-v1") | Out-Null
    $lines.Add("max_files=$MaxFiles") | Out-Null
    $lines.Add("max_symbols_per_file=$MaxSymbolsPerFile") | Out-Null
    foreach ($file in $TrackedFiles) {
        $lines.Add("tracked|$file") | Out-Null
    }
    foreach ($file in $SourceFiles) {
        $lines.Add("source|$(Get-RepoMapPathStateLine $file)") | Out-Null
    }
    foreach ($file in $ImportantFiles) {
        $lines.Add("important|$(Get-RepoMapPathStateLine $file)") | Out-Null
    }
    return Get-Sha256Text ([string]::Join("`n", $lines.ToArray()))
}

function Test-RepoMapCacheHit {
    param(
        [string]$TargetPath,
        [string]$MetadataPath,
        [string]$Fingerprint
    )

    if (-not ([System.IO.File]::Exists($TargetPath) -and [System.IO.File]::Exists($MetadataPath))) {
        return $false
    }
    try {
        $content = [System.IO.File]::ReadAllText($TargetPath, [System.Text.Encoding]::UTF8)
        if (-not $content.Contains("Generated by: scripts/update-repo-map.ps1")) {
            return $false
        }
        $metadata = [System.IO.File]::ReadAllText($MetadataPath, [System.Text.Encoding]::UTF8) | ConvertFrom-Json
        return ([int]$metadata.schema_version -eq 1 -and [string]$metadata.fingerprint -eq $Fingerprint)
    } catch {
        return $false
    }
}

function Write-RepoMapMetadata {
    param(
        [string]$Path,
        [string]$Fingerprint
    )

    $relativePath = Get-RelativeRepoPath $Path
    git check-ignore -q -- $relativePath
    if ($LASTEXITCODE -ne 0) {
        return
    }

    $metadata = [ordered]@{
        schema_version = 1
        generated_at = (Get-Date).ToString("o")
        fingerprint_algorithm = "sha256:repo-map-state-v1"
        fingerprint = $Fingerprint
        stores_file_content = $false
        stores_secret_value = $false
    }
    [System.IO.File]::WriteAllText($Path, ($metadata | ConvertTo-Json -Depth 4), $utf8NoBom)
}

function Get-FileSymbols {
    param(
        [string]$RelativePath,
        [int]$Limit
    )

    $fullPath = Join-Path $repoRoot $RelativePath
    if (-not (Test-Path $fullPath -PathType Leaf)) {
        return @()
    }

    $extension = ""
    if ($RelativePath -match '(\.[A-Za-z0-9]+)$') {
        $extension = $Matches[1].ToLowerInvariant()
    }
    $symbols = [System.Collections.Generic.List[string]]::new()

    $lineNo = 0
    foreach ($line in (Read-Utf8SourceLines $fullPath)) {
        $lineNo++
        if ($lineNo -gt 1200) {
            break
        }
        $label = $null

        if ($extension -eq ".go") {
            if ($line -match '^\s*func\s+(?:\([^)]+\)\s*)?([A-Za-z_][A-Za-z0-9_]*)\s*\(') {
                $label = "func $($Matches[1])"
            } elseif ($line -match '^\s*type\s+([A-Za-z_][A-Za-z0-9_]*)\s+(struct|interface|func|\w+)') {
                $label = "type $($Matches[1])"
            }
        } elseif (@(".ts", ".tsx", ".js", ".jsx").Contains($extension)) {
            if ($line -match '^\s*export\s+(?:async\s+)?(?:function|const|let|class|interface|type|enum)\s+([A-Za-z_$][A-Za-z0-9_$]*)') {
                $label = "export $($Matches[1])"
            } elseif ($line -match '^\s*(?:async\s+)?function\s+([A-Za-z_$][A-Za-z0-9_$]*)\s*\(') {
                $label = "function $($Matches[1])"
            } elseif ($line -match '^\s*(?:const|let)\s+([A-Za-z_$][A-Za-z0-9_$]*)\s*=\s*(?:async\s*)?\(') {
                $label = "const $($Matches[1])"
            }
        }

        if ($null -ne $label) {
            $symbols.Add("$($label):L$lineNo") | Out-Null
            if ($symbols.Count -ge $Limit) {
                break
            }
        }
    }

    return @($symbols)
}

Push-Location $repoRoot
try {
    $target = Resolve-RepoPath $OutputPath
    Assert-InRepo $target

    $targetRelative = Get-RelativeRepoPath $target
    git check-ignore -q -- $targetRelative
    if ($LASTEXITCODE -ne 0) {
        throw "$(ConvertTo-SafeText $targetRelative) must be ignored by git before writing repo map"
    }

    $importantFiles = @(
        "AGENTS.md",
        "README.md",
        "DEV_PROGRESS.md",
        "docs/INDEX.md",
        "docs/PROJECT_CONTEXT_SUMMARY.md",
        "docs/PERSONAL_WORKING_RULES.md",
        "scripts/update-repo-map.ps1",
        "scripts/update-agent-context-pack.ps1",
        "scripts/agent-regression-check.ps1",
        "scripts/pre-commit-local.ps1",
        "scripts/personal-doctor.ps1",
        "scripts/personal-quick-check.ps1",
        "scripts/personal-weekly-maintenance.ps1",
        "scripts/personal-push-gate.ps1",
        "scripts/clean-local-artifacts.ps1",
        "scripts/run-local-workflow.ps1",
        "scripts/record-ai-change.ps1",
        "scripts/summarize-ai-changes.ps1",
        "scripts/summarize-wake-state.ps1",
        "scripts/show-wake-state.ps1",
        "scripts/check-local-config.ps1",
        "scripts/check-local-upgrade.ps1",
        "scripts/check-go-race-env.ps1",
        "scripts/watch-process-health.ps1",
        "cmd/alaric/main.go",
        "frontend/package.json"
    )
    $trackedFiles = Get-TrackedFiles
    $sourceFiles = Get-SourceFiles $trackedFiles $MaxFiles
    $metadataPath = Get-RepoMapMetadataPath $target
    $stateFingerprint = Get-RepoMapStateFingerprint $trackedFiles $sourceFiles $importantFiles $MaxFiles $MaxSymbolsPerFile
    if (Test-RepoMapCacheHit $target $metadataPath $stateFingerprint) {
        Write-Host "repo-map:ok $(ConvertTo-SafeText $targetRelative) cache=reused"
        return
    }

    $directorySummary = $trackedFiles |
        ForEach-Object { Get-TopDirectory $_ } |
        Group-Object |
        Sort-Object -Property Count -Descending

    $lines = [System.Collections.Generic.List[string]]::new()
    $lines.Add("# Alaric Repo Map") | Out-Null
    $lines.Add("") | Out-Null
    $lines.Add("Generated at: $(Get-Date -Format 'yyyy-MM-dd HH:mm:ss zzz')") | Out-Null
    $lines.Add("Generated by: scripts/update-repo-map.ps1") | Out-Null
    $lines.Add("Purpose: local-only context summary for agents. This file lives under .alaric/ and must not be committed.") | Out-Null
    $lines.Add("") | Out-Null

    $lines.Add("## Scale") | Out-Null
    $lines.Add("") | Out-Null
    $lines.Add("- Tracked files: $($trackedFiles.Count)") | Out-Null
    $lines.Add("- Source file scan limit: $MaxFiles") | Out-Null
    $lines.Add("- Symbol limit per file: $MaxSymbolsPerFile") | Out-Null
    $lines.Add("") | Out-Null

    $lines.Add("## Top Directories") | Out-Null
    $lines.Add("") | Out-Null
    foreach ($group in $directorySummary) {
        $lines.Add("- $($group.Name): $($group.Count) file(s)") | Out-Null
    }
    $lines.Add("") | Out-Null

    $lines.Add("## Common Entry Points") | Out-Null
    $lines.Add("") | Out-Null
    foreach ($file in $importantFiles) {
        if ($trackedFiles -contains $file -or (Test-Path -LiteralPath $file -PathType Leaf)) {
            $lines.Add("- $file") | Out-Null
        }
    }
    $lines.Add("") | Out-Null

    $lines.Add("## Main Symbols") | Out-Null
    $lines.Add("") | Out-Null
    foreach ($file in $sourceFiles) {
        $symbols = @(Get-FileSymbols $file $MaxSymbolsPerFile)
        if ($symbols.Count -eq 0) {
            continue
        }
        $lines.Add("### $file") | Out-Null
        foreach ($symbol in $symbols) {
            $lines.Add("- $symbol") | Out-Null
        }
        $lines.Add("") | Out-Null
    }

    $targetDir = Split-Path -Parent $target
    New-Item -ItemType Directory -Force -Path $targetDir | Out-Null
    $updated = Write-Utf8LinesIfChanged $target $lines
    Write-RepoMapMetadata $metadataPath $stateFingerprint

    if ($updated) {
        Write-Host "repo-map:ok $(ConvertTo-SafeText $targetRelative)"
    } else {
        Write-Host "repo-map:ok $(ConvertTo-SafeText $targetRelative) cache=reused"
    }
} finally {
    Pop-Location
}
