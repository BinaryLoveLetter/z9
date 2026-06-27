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

function Test-GitIgnored {
    param([string]$Path)

    git check-ignore -q -- $Path
    return $LASTEXITCODE -eq 0
}

function ConvertFrom-GitCheckIgnoreOutputPath {
    param([string]$Line)

    $path = ([string]$Line).TrimEnd("`r", "`n")
    if ($path.Length -ge 2 -and $path.StartsWith('"') -and $path.EndsWith('"')) {
        $path = $path.Substring(1, $path.Length - 2)
        $path = $path -replace '\\r$', ''
        $path = $path -replace '\\n$', ''
    }
    return $path
}

function New-GitIgnoreMap {
    param([string[]]$Paths)

    $map = [System.Collections.Generic.Dictionary[string, bool]]::new([System.StringComparer]::OrdinalIgnoreCase)
    $uniquePaths = @($Paths |
        Where-Object { -not [string]::IsNullOrWhiteSpace($_) } |
        ForEach-Object { ([string]$_).Replace("\", "/") } |
        Sort-Object -Unique)
    foreach ($path in $uniquePaths) {
        $map[[string]$path] = $false
    }
    if ($uniquePaths.Count -eq 0) {
        return $map
    }

    $startInfo = [System.Diagnostics.ProcessStartInfo]::new()
    $startInfo.FileName = "git"
    $startInfo.Arguments = "check-ignore --stdin"
    $startInfo.WorkingDirectory = $repoRoot.Path
    $startInfo.UseShellExecute = $false
    $startInfo.RedirectStandardInput = $true
    $startInfo.RedirectStandardOutput = $true
    $startInfo.RedirectStandardError = $true
    $startInfo.CreateNoWindow = $true
    $process = [System.Diagnostics.Process]::Start($startInfo)
    $process.StandardInput.NewLine = "`n"
    foreach ($path in $uniquePaths) {
        $process.StandardInput.WriteLine($path)
    }
    $process.StandardInput.Close()
    $output = $process.StandardOutput.ReadToEnd()
    $null = $process.StandardError.ReadToEnd()
    $process.WaitForExit()
    if ($process.ExitCode -ne 0 -and $process.ExitCode -ne 1) {
        throw "git check-ignore --stdin failed with exit code $($process.ExitCode)"
    }
    $ignoredLines = @($output -split '\r?\n' | Where-Object { -not [string]::IsNullOrWhiteSpace($_) })
    foreach ($line in $ignoredLines) {
        $path = (ConvertFrom-GitCheckIgnoreOutputPath ([string]$line)).Replace("\", "/")
        if ($map.ContainsKey($path)) {
            $map[$path] = $true
        }
    }
    return $map
}

function Test-GitIgnoredCached {
    param(
        [object]$GitIgnoreMap,
        [string]$Path
    )

    $normalizedPath = ([string]$Path).Replace("\", "/")
    if ($null -ne $GitIgnoreMap -and $GitIgnoreMap.ContainsKey($normalizedPath)) {
        $isIgnored = [bool]$GitIgnoreMap[$normalizedPath]
        if ($isIgnored) {
            return $true
        }
        return Test-GitIgnored $normalizedPath
    }
    return Test-GitIgnored $normalizedPath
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
    param([string]$Text)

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
    if ($safe.Length -gt 240) {
        return $safe.Substring(0, 240) + "..."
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

function Test-ExampleHasInlineSecretAssignment {
    param([string[]]$Lines)

    foreach ($line in $Lines) {
        $trimmed = $line.Trim()
        if ($trimmed.StartsWith("#")) {
            continue
        }
        if ($trimmed -match '(?i)^\s*(api_key|token|password|secret|webhook_secret)\s*=\s*["''][^<"$][^"'']{7,}["'']') {
            return $true
        }
    }
    return $false
}

function Test-ExampleHasSecretSample {
    param([string]$Text)

    $patterns = @(
        'sk-[A-Za-z0-9]{16,}',
        'github_pat_[A-Za-z0-9_]{16,}',
        'ya29\.[A-Za-z0-9_-]{16,}',
        'xox[baprs]-[A-Za-z0-9-]{16,}'
    )
    foreach ($pattern in $patterns) {
        if ($Text -match $pattern) {
            return $true
        }
    }
    return $false
}

function Test-EnvironmentVariableLoaded {
    param([string]$Name)

    $value = [System.Environment]::GetEnvironmentVariable($Name, "Process")
    if ([string]::IsNullOrWhiteSpace($value)) {
        $value = [System.Environment]::GetEnvironmentVariable($Name, "User")
    }
    if ([string]::IsNullOrWhiteSpace($value)) {
        $value = [System.Environment]::GetEnvironmentVariable($Name, "Machine")
    }
    return -not [string]::IsNullOrWhiteSpace($value)
}

$providerEnvNames = @(
    "ANTHROPIC_API_KEY",
    "OPENAI_API_KEY",
    "GEMINI_API_KEY",
    "GROQ_API_KEY",
    "OPENROUTER_API_KEY",
    "XAI_API_KEY",
    "AZURE_OPENAI_API_KEY",
    "DEEPSEEK_API_KEY",
    "MINIMAX_API_KEY"
)

$privateConfigPaths = @(
    ".env",
    ".env.local",
    ".env.production",
    ".z9.toml",
    ".z9.local.toml",
    ".alaric.toml"
)

Push-Location $repoRoot
try {
    $checks = [System.Collections.Generic.List[object]]::new()
    $target = $null
    $outputRelativePath = ""
    if (-not [string]::IsNullOrWhiteSpace($OutputPath)) {
        $target = if ([System.IO.Path]::IsPathRooted($OutputPath)) { [System.IO.Path]::GetFullPath($OutputPath) } else { [System.IO.Path]::GetFullPath((Join-Path $repoRoot $OutputPath)) }
        if (Test-PathInsideRepo $target) {
            $outputRelativePath = Get-RelativeRepoPath $target
        }
    }
    $gitIgnoreMap = New-GitIgnoreMap -Paths @($privateConfigPaths + @($outputRelativePath))

    $examplePath = ".z9.example.toml"
    if (Test-Path $examplePath -PathType Leaf) {
        Add-Check $checks "config.example.exists" "pass" "configuration example exists" $examplePath
        $exampleText = Get-Content -Raw -LiteralPath $examplePath
        $exampleLines = @($exampleText -split "`r?`n")
        if ($exampleText -match "environment variables" -and $exampleText -match "OPENAI_API_KEY" -and $exampleText -match "ANTHROPIC_API_KEY" -and $exampleText -match "GEMINI_API_KEY") {
            Add-Check $checks "config.example.env_guidance" "pass" "example points credentials to environment variables"
        } else {
            Add-Check $checks "config.example.env_guidance" "review" "example should document provider credentials through environment variables"
        }
        if (Test-ExampleHasInlineSecretAssignment $exampleLines) {
            Add-Check $checks "config.example.inline_secret" "block" "example appears to contain an inline secret assignment"
        } else {
            Add-Check $checks "config.example.inline_secret" "pass" "example has no obvious inline secret assignments"
        }
        if (Test-ExampleHasSecretSample $exampleText) {
            Add-Check $checks "config.example.secret_sample" "block" "example appears to contain a real-looking secret sample"
        } else {
            Add-Check $checks "config.example.secret_sample" "pass" "example has no real-looking secret samples"
        }
        if ($exampleText -match 'permission_mode\s*=' -and $exampleText -match '\[mcp_servers\.') {
            Add-Check $checks "config.example.local_boundaries" "pass" "example includes local permission and MCP boundary fields"
        } else {
            Add-Check $checks "config.example.local_boundaries" "review" "example should include local permission and MCP boundary fields"
        }
    } else {
        Add-Check $checks "config.example.exists" "block" "configuration example is missing" $examplePath
    }

    $privateConfigReports = @()
    foreach ($path in $privateConfigPaths) {
        $exists = Test-Path $path -PathType Leaf
        $ignored = Test-GitIgnoredCached $gitIgnoreMap $path
        $privateConfigReports += [pscustomobject]@{
            path    = $path
            exists  = $exists
            ignored = $ignored
        }
        if (-not $ignored) {
            Add-Check $checks "config.private_ignore.$path" "block" "$path must be ignored by git"
        } elseif ($exists) {
            Add-Check $checks "config.private_ignore.$path" "pass" "$path exists and is ignored; contents were not read"
        } else {
            Add-Check $checks "config.private_ignore.$path" "pass" "$path is ignored and not present"
        }
    }

    $trackedPrivateConfig = @(git ls-files -- @privateConfigPaths)
    if ($LASTEXITCODE -ne 0) {
        throw "git ls-files private config paths failed with exit code $LASTEXITCODE"
    }
    if ($trackedPrivateConfig.Count -eq 0) {
        Add-Check $checks "config.private_tracked" "pass" "no known private config files are tracked"
    } else {
        Add-Check $checks "config.private_tracked" "block" "known private config files are tracked" ($trackedPrivateConfig -join ", ")
    }

    $providerEnvReports = @()
    foreach ($name in $providerEnvNames) {
        $loaded = Test-EnvironmentVariableLoaded $name
        $providerEnvReports += [pscustomobject]@{
            name   = $name
            loaded = $loaded
        }
    }
    $loadedProviderEnvNames = @($providerEnvReports | Where-Object { $_.loaded } | ForEach-Object { $_.name })
    $privateConfigExists = @($privateConfigReports | Where-Object { $_.exists }).Count -gt 0
    if ($loadedProviderEnvNames.Count -gt 0) {
        Add-Check $checks "config.provider_env" "pass" "provider credential environment variable is present" ($loadedProviderEnvNames -join ", ")
    } elseif ($privateConfigExists) {
        Add-Check $checks "config.provider_env" "review" "no provider credential environment variable detected; private config file exists but was not read"
    } else {
        Add-Check $checks "config.provider_env" "review" "no provider credential environment variable or private config file detected"
    }

    $blockCount = @($checks | Where-Object { $_.status -eq "block" }).Count
    $reviewCount = @($checks | Where-Object { $_.status -eq "review" }).Count
    $passCount = @($checks | Where-Object { $_.status -eq "pass" }).Count
    $status = if ($blockCount -gt 0) { "block" } elseif ($reviewCount -gt 0) { "review" } else { "pass" }

    $outputGitIgnored = $false
    if (-not [string]::IsNullOrWhiteSpace($outputRelativePath)) {
        $outputGitIgnored = Test-GitIgnoredCached $gitIgnoreMap $outputRelativePath
    }

    $report = [ordered]@{
        schema_version = 1
        generated_at   = (Get-Date).ToString("o")
        status         = $status
        pass_count     = $passCount
        review_count   = $reviewCount
        block_count    = $blockCount
        checks         = @($checks)
        provider_envs  = @($providerEnvReports)
        private_config = @($privateConfigReports)
        sensitive_policy = [ordered]@{
            stores_secret_value          = $false
            reads_private_config_content = $false
            output_git_ignored           = $outputGitIgnored
        }
    }

    if ($Json) {
        $jsonText = $report | ConvertTo-Json -Depth 8
        if (-not [string]::IsNullOrWhiteSpace($OutputPath)) {
            if ((Test-PathInsideRepo $target) -and -not $outputGitIgnored) {
                throw "OutputPath inside repository must be ignored by git: $(ConvertTo-SafeText $outputRelativePath)"
            }
            $targetDir = Split-Path -Parent $target
            if (-not [string]::IsNullOrWhiteSpace($targetDir)) {
                New-Item -ItemType Directory -Force -Path $targetDir | Out-Null
            }
            Set-Content -LiteralPath $target -Value $jsonText -Encoding UTF8
            Write-Host ("local-config:report " + (ConvertTo-SafeText (Get-RelativeRepoPath $target)))
        } else {
            $jsonText
        }
    } else {
        Write-Host "local-config:$status pass=$passCount review=$reviewCount block=$blockCount"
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
