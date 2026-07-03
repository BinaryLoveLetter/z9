[CmdletBinding(PositionalBinding = $false)]
param(
    [string]$Name = "list",
    [switch]$List,
    [switch]$PlanOnly,
    [switch]$Json,
    [string]$ReportPath = ".alaric/workflows/latest.json",
    [switch]$NoReport,
    [string[]]$ChangedFiles = @(),
    [Parameter(ValueFromRemainingArguments = $true)]
    [string[]]$RemainingArguments = @()
)

$ErrorActionPreference = "Stop"

$scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$repoRoot = Resolve-Path (Join-Path $scriptDir "..")
$script:RepoRootFullPath = [System.IO.Path]::GetFullPath($repoRoot.Path).TrimEnd('\', '/')
$script:RepoRootPrefix = $script:RepoRootFullPath + [System.IO.Path]::DirectorySeparatorChar
$script:GitIgnoreCache = @{}
$script:GitIgnoreVerifiedFalse = @{}
$script:WorkflowCommandInfoCache = @{}

function Expand-ChangedFilesFromTrailingArgs {
    param(
        [string[]]$Files,
        [object[]]$TrailingArgs
    )

    $extra = @($TrailingArgs | Where-Object { $null -ne $_ } | ForEach-Object { [string]$_ })
    $fileFlags = @($Files | Where-Object { $_ -and ([string]$_).StartsWith("-") })
    if ($fileFlags.Count -gt 0) {
        throw "Unknown argument(s): $(Format-SafeValueList $fileFlags)"
    }
    if ($extra.Count -eq 0) {
        return @($Files)
    }

    $unexpectedFlags = @($extra | Where-Object { $_.StartsWith("-") })
    if ($unexpectedFlags.Count -gt 0) {
        throw "Unknown argument(s): $(Format-SafeValueList $unexpectedFlags)"
    }
    if ($Files.Count -eq 0) {
        throw "Unexpected positional argument(s): $(Format-SafeValueList $extra); use -ChangedFiles"
    }

    return @($Files + $extra)
}

function Resolve-RepoPath {
    param([string]$Path)

    if ([System.IO.Path]::IsPathRooted($Path)) {
        return [System.IO.Path]::GetFullPath($Path)
    }
    return [System.IO.Path]::GetFullPath((Join-Path $repoRoot $Path))
}

function Get-RelativeRepoPath {
    param([string]$Path)

    $target = [System.IO.Path]::GetFullPath($Path)
    if ($target.Equals($script:RepoRootFullPath, [System.StringComparison]::OrdinalIgnoreCase)) {
        return "."
    }
    if ($target.StartsWith($script:RepoRootPrefix, [System.StringComparison]::OrdinalIgnoreCase)) {
        return $target.Substring($script:RepoRootPrefix.Length).Replace("\", "/")
    }

    $rootUri = [System.Uri]$script:RepoRootPrefix
    $targetUri = [System.Uri]$target
    return [System.Uri]::UnescapeDataString($rootUri.MakeRelativeUri($targetUri).ToString()).Replace("\", "/")
}

function Test-WorkflowGitIgnored {
    param([string]$Path)

    $normalized = $Path.Replace("\", "/")
    if ($script:GitIgnoreCache.ContainsKey($normalized)) {
        if ([bool]$script:GitIgnoreCache[$normalized]) {
            return $true
        }
        if ($script:GitIgnoreVerifiedFalse.ContainsKey($normalized)) {
            return $false
        }
    }

    git check-ignore -q -- $normalized
    $isIgnored = $LASTEXITCODE -eq 0
    $script:GitIgnoreCache[$normalized] = $isIgnored
    if ($isIgnored) {
        $script:GitIgnoreVerifiedFalse.Remove($normalized)
    } else {
        $script:GitIgnoreVerifiedFalse[$normalized] = $true
    }
    return $isIgnored
}

function Assert-SafeReportPath {
    param([string]$Path)

    $target = [System.IO.Path]::GetFullPath($Path)
    $targetTrimmed = $target.TrimEnd('\', '/')
    if (-not ($targetTrimmed.Equals($script:RepoRootFullPath, [System.StringComparison]::OrdinalIgnoreCase) -or $targetTrimmed.StartsWith($script:RepoRootPrefix, [System.StringComparison]::OrdinalIgnoreCase))) {
        throw "ReportPath must stay inside repository: $(ConvertTo-SafeReportText $Path 0)"
    }

    $relative = Get-RelativeRepoPath $target
    if (-not (Test-WorkflowGitIgnored $relative)) {
        throw "ReportPath inside repository must be ignored by git: $(ConvertTo-SafeReportText $relative 0)"
    }
}

function ConvertTo-SafeReportText {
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

function Format-SafeValueList {
    param([object[]]$Values)

    return (@($Values | ForEach-Object { ConvertTo-SafeReportText ([string]$_) 0 }) -join ", ")
}

function Read-WorkflowJsonFile {
    param([string]$Path)

    $jsonText = [System.IO.File]::ReadAllText($Path, [System.Text.Encoding]::UTF8)
    return $jsonText | ConvertFrom-Json
}

function Get-FailureCategory {
    param([object]$ErrorRecord)

    $text = ConvertTo-SafeReportText ([string]$ErrorRecord)
    switch -Regex ($text) {
        "timed out|timeout" { return "timeout" }
        "permission|denied|unauthorized|forbidden" { return "permission_denied" }
        "not recognized|not found|cannot find|missing" { return "environment_missing" }
        "secret|sensitive" { return "validation_failed" }
        default { return "tool_error" }
    }
}

function New-WorkflowStep {
    param(
        [string]$Description,
        [string]$Command,
        [string[]]$Arguments
    )

    [pscustomobject]@{
        Description = $Description
        Command = $Command
        Arguments = @($Arguments)
    }
}

function Format-WorkflowCommandArgument {
    param([string]$Value)

    if ([string]::IsNullOrEmpty($Value)) {
        return "''"
    }
    if ($Value -match '^[A-Za-z0-9_./:\\-]+$') {
        return $Value
    }
    return "'" + ($Value -replace "'", "''") + "'"
}

function Format-WorkflowCommand {
    param($Step)

    $parts = @($Step.Command) + @($Step.Arguments)
    return (($parts | ForEach-Object { Format-WorkflowCommandArgument ([string]$_) }) -join " ")
}

function Format-SafeWorkflowCommand {
    param($Step)

    return ConvertTo-SafeReportText -Text (Format-WorkflowCommand $Step) -MaxLength 0
}

function New-PowerShellStep {
    param(
        [string]$Description,
        [string]$ScriptPath,
        [string[]]$Arguments = @()
    )

    $allArgs = @("-NoProfile", "-ExecutionPolicy", "Bypass", "-File", $ScriptPath) + @($Arguments)
    New-WorkflowStep $Description "powershell" $allArgs
}

function New-GoTestStep {
    param(
        [string]$Description,
        [string[]]$Arguments
    )

    New-WorkflowStep $Description "go" (@("test") + @($Arguments))
}

function Get-WorkflowArgumentValue {
    param(
        [string[]]$Arguments,
        [string]$Name,
        [string]$DefaultValue = ""
    )

    for ($i = 0; $i -lt $Arguments.Count; $i++) {
        if (-not [string]::Equals(([string]$Arguments[$i]), $Name, [System.StringComparison]::OrdinalIgnoreCase)) {
            continue
        }
        if ($i + 1 -ge $Arguments.Count) {
            return $DefaultValue
        }
        $value = [string]$Arguments[$i + 1]
        if ($value.StartsWith("-")) {
            return $DefaultValue
        }
        return $value
    }

    return $DefaultValue
}

function Test-AgentReviewSummaryStep {
    param($Step)

    if (-not [string]::Equals(([string]$Step.Command), "powershell", [System.StringComparison]::OrdinalIgnoreCase)) {
        return $false
    }

    $arguments = @($Step.Arguments | ForEach-Object { [string]$_ })
    for ($i = 0; $i -lt $arguments.Count - 1; $i++) {
        if (-not [string]::Equals($arguments[$i], "-File", [System.StringComparison]::OrdinalIgnoreCase)) {
            continue
        }

        $scriptPath = $arguments[$i + 1].Replace("/", "\")
        while ($scriptPath.StartsWith(".\")) {
            $scriptPath = $scriptPath.Substring(2)
        }
        return [string]::Equals($scriptPath, "scripts\export-agent-review-summary.ps1", [System.StringComparison]::OrdinalIgnoreCase)
    }

    return $false
}

function Get-AgentReviewSummaryStepOptions {
    param($Step)

    if (-not (Test-AgentReviewSummaryStep $Step)) {
        return $null
    }

    $arguments = @($Step.Arguments | ForEach-Object { [string]$_ })
    $portCheckTimeoutMilliseconds = 250
    $timeoutText = Get-WorkflowArgumentValue $arguments "-PortCheckTimeoutMilliseconds" "250"
    if (-not [int]::TryParse($timeoutText, [ref]$portCheckTimeoutMilliseconds)) {
        $portCheckTimeoutMilliseconds = 250
    }
    $portCheckTimeoutMilliseconds = [Math]::Min(5000, [Math]::Max(50, $portCheckTimeoutMilliseconds))

    [pscustomobject]@{
        BaseUrl                      = Get-WorkflowArgumentValue $arguments "-BaseUrl" "http://127.0.0.1:9876"
        SessionId                    = Get-WorkflowArgumentValue $arguments "-SessionId" ""
        OutputPath                   = Get-WorkflowArgumentValue $arguments "-OutputPath" ".alaric/agent-reviews/latest.json"
        PortCheckTimeoutMilliseconds = $portCheckTimeoutMilliseconds
    }
}

function Get-LoopbackStatusUri {
    param(
        [string]$Url,
        [string]$ScopedSessionId
    )

    $uri = $null
    if (-not [System.Uri]::TryCreate($Url, [System.UriKind]::Absolute, [ref]$uri)) {
        throw "BaseUrl must be an absolute local URL"
    }
    if ($uri.Scheme -notin @("http", "https")) {
        throw "BaseUrl must use http or https"
    }

    $hostName = $uri.Host.Trim('[', ']').ToLowerInvariant()
    $loopback = $hostName -eq "localhost"
    if (-not $loopback) {
        $ip = $null
        if ([System.Net.IPAddress]::TryParse($hostName, [ref]$ip)) {
            $loopback = [System.Net.IPAddress]::IsLoopback($ip)
        }
    }
    if (-not $loopback) {
        throw "BaseUrl must point to localhost, 127.0.0.1, or ::1"
    }

    $builder = [System.UriBuilder]::new($uri.Scheme, $uri.Host, $uri.Port, "/api/status")
    if (-not [string]::IsNullOrWhiteSpace($ScopedSessionId)) {
        $builder.Query = "session_id=$([System.Uri]::EscapeDataString($ScopedSessionId))"
    }
    return $builder.Uri
}

function Get-SafeOrigin {
    param([System.Uri]$Uri)

    $builder = [System.UriBuilder]::new($Uri.Scheme, $Uri.Host, $Uri.Port, "")
    return $builder.Uri.GetLeftPart([System.UriPartial]::Authority)
}

function Test-LoopbackPortOpen {
    param(
        [System.Uri]$Uri,
        [int]$TimeoutMilliseconds
    )

    try {
        $listeners = [System.Net.NetworkInformation.IPGlobalProperties]::GetIPGlobalProperties().GetActiveTcpListeners()
        foreach ($listener in @($listeners)) {
            if ([int]$listener.Port -ne [int]$Uri.Port) {
                continue
            }
            if ([System.Net.IPAddress]::IsLoopback($listener.Address) -or $listener.Address.Equals([System.Net.IPAddress]::Any) -or $listener.Address.Equals([System.Net.IPAddress]::IPv6Any)) {
                return $true
            }
        }
        return $false
    } catch {
        # Fall through to a bounded connect probe on platforms where active listener lookup is unavailable.
    }

    $hostName = $Uri.Host.Trim('[', ']')
    $client = [System.Net.Sockets.TcpClient]::new()
    $asyncResult = $null
    try {
        $asyncResult = $client.BeginConnect($hostName, $Uri.Port, $null, $null)
        if (-not $asyncResult.AsyncWaitHandle.WaitOne($TimeoutMilliseconds, $false)) {
            return $false
        }
        $client.EndConnect($asyncResult)
        return $true
    } catch {
        return $false
    } finally {
        if ($null -ne $asyncResult -and $null -ne $asyncResult.AsyncWaitHandle) {
            $asyncResult.AsyncWaitHandle.Close()
        }
        $client.Close()
        $client.Dispose()
    }
}

function New-EmptyAgentReviews {
    param(
        [string]$Status = "missing",
        [string]$NextAction = "none"
    )

    [ordered]@{
        exists              = $false
        status              = $Status
        next_action         = $NextAction
        pending_count       = 0
        ready_count         = 0
        manual_review_count = 0
        stale_count         = 0
        resolved_count      = 0
        scanned_sessions    = 0
        scanned_artifacts   = 0
        item_count          = 0
        items               = @()
    }
}

function Write-AgentReviewUnavailableReport {
    param(
        [string]$OutputPath,
        [System.Uri]$StatusUri,
        [string]$SessionId,
        [int]$PortCheckTimeoutMilliseconds
    )

    $outputAbsolute = Resolve-RepoPath $OutputPath
    Assert-SafeReportPath $outputAbsolute
    $agentReviews = New-EmptyAgentReviews "skipped" "start_local_web"
    $safeSessionId = ""
    if (-not [string]::IsNullOrWhiteSpace($SessionId)) {
        $safeSessionId = ConvertTo-SafeReportText $SessionId 120
    }

    $report = [ordered]@{
        schema_version   = 1
        generated_at     = Get-Date -Format "o"
        output_path      = ConvertTo-SafeReportText (Get-RelativeRepoPath $outputAbsolute)
        status           = "skipped"
        failure_category = "server_unavailable"
        source           = [ordered]@{
            origin                = ConvertTo-SafeReportText (Get-SafeOrigin $StatusUri)
            path                  = "/api/status"
            session_id            = $safeSessionId
            port_check_timeout_ms = $PortCheckTimeoutMilliseconds
        }
        agent_reviews    = $agentReviews
        error            = ConvertTo-SafeReportText ("loopback port is not listening: {0}:{1}" -f $StatusUri.Host, $StatusUri.Port)
        sensitive_policy = [ordered]@{
            stores_secret_value = $false
            stores_full_output  = $false
            stores_diff_content = $false
            stores_file_content = $false
            loopback_only       = $true
            output_git_ignored  = $true
        }
    }

    $dir = Split-Path -Parent $outputAbsolute
    if (-not (Test-Path -LiteralPath $dir -PathType Container)) {
        New-Item -ItemType Directory -Force -Path $dir | Out-Null
    }
    $report | ConvertTo-Json -Depth 10 | Set-Content -LiteralPath $outputAbsolute -Encoding UTF8
    Write-Host "agent-review-summary:ok status=skipped failure=server_unavailable pending=0 output=$($report.output_path)"
}

function Try-WriteAgentReviewUnavailableReport {
    param($Step)

    $options = Get-AgentReviewSummaryStepOptions $Step
    if ($null -eq $options) {
        return $false
    }

    $statusUri = Get-LoopbackStatusUri $options.BaseUrl $options.SessionId
    if (Test-LoopbackPortOpen $statusUri $options.PortCheckTimeoutMilliseconds) {
        return $false
    }

    Write-AgentReviewUnavailableReport $options.OutputPath $statusUri $options.SessionId $options.PortCheckTimeoutMilliseconds
    return $true
}

function Get-PowerShellStepScriptPath {
    param($Step)

    if (-not [string]::Equals(([string]$Step.Command), "powershell", [System.StringComparison]::OrdinalIgnoreCase)) {
        return ""
    }

    $arguments = @($Step.Arguments | ForEach-Object { [string]$_ })
    for ($i = 0; $i -lt $arguments.Count - 1; $i++) {
        if (-not [string]::Equals($arguments[$i], "-File", [System.StringComparison]::OrdinalIgnoreCase)) {
            continue
        }

        $scriptPath = $arguments[$i + 1].Replace("/", "\")
        while ($scriptPath.StartsWith(".\")) {
            $scriptPath = $scriptPath.Substring(2)
        }
        return $scriptPath
    }

    return ""
}

function Test-PowerShellScriptStep {
    param(
        $Step,
        [string]$ScriptPath
    )

    return [string]::Equals((Get-PowerShellStepScriptPath $Step), $ScriptPath, [System.StringComparison]::OrdinalIgnoreCase)
}

function Test-WorkflowStepSwitch {
    param(
        $Step,
        [string]$Name
    )

    $arguments = @($Step.Arguments | ForEach-Object { [string]$_ })
    return @($arguments | Where-Object { [string]::Equals($_, $Name, [System.StringComparison]::OrdinalIgnoreCase) }).Count -gt 0
}

function Get-WorkflowArgumentIntValue {
    param(
        [string[]]$Arguments,
        [string]$Name,
        [int]$DefaultValue
    )

    $text = Get-WorkflowArgumentValue $Arguments $Name ([string]$DefaultValue)
    $value = $DefaultValue
    if (-not [int]::TryParse($text, [ref]$value)) {
        return $DefaultValue
    }
    return $value
}

function Get-WorkflowStatusFingerprint {
    param([string[]]$StatusLines)

    $normalized = (@($StatusLines | ForEach-Object { [string]$_ }) -join "`n")
    $bytes = [System.Text.Encoding]::UTF8.GetBytes($normalized)
    $sha256 = [System.Security.Cryptography.SHA256]::Create()
    try {
        $hashBytes = $sha256.ComputeHash($bytes)
        return [System.BitConverter]::ToString($hashBytes).Replace("-", "").ToLowerInvariant()
    } finally {
        $sha256.Dispose()
    }
}

function Get-WorkflowStatusLinePaths {
    param([string]$Line)

    $raw = [string]$Line
    $path = $raw.Trim()
    if ($raw -match '^(?<status>[ MADRCU?!]{1,2})\s+(?<path>.+)$') {
        $path = $Matches.path.Trim()
    }
    if ($path -match "^(?<old>.+) -> (?<new>.+)$") {
        return @($Matches.old.Trim(), $Matches.new.Trim())
    }
    return @($path)
}

function Get-WorkflowPathStateLine {
    param([string]$RelativePath)

    $normalizedPath = ([string]$RelativePath).Replace("\", "/")
    if ([string]::IsNullOrWhiteSpace($normalizedPath)) {
        return "path`t`tmissing`t0`t0"
    }
    $absolutePath = Join-Path $repoRoot $normalizedPath
    if ([System.IO.File]::Exists($absolutePath)) {
        $item = [System.IO.FileInfo]::new($absolutePath)
        return "path`t$normalizedPath`tfile`t$([int64]$item.Length)`t$([int64]$item.LastWriteTimeUtc.Ticks)"
    }
    if ([System.IO.Directory]::Exists($absolutePath)) {
        $item = [System.IO.DirectoryInfo]::new($absolutePath)
        return "path`t$normalizedPath`tdirectory`t0`t$([int64]$item.LastWriteTimeUtc.Ticks)"
    }
    return "path`t$normalizedPath`tmissing`t0`t0"
}

function Get-WorkflowWorktreeStateFingerprint {
    param([string[]]$StatusLines)

    $parts = [System.Collections.Generic.List[string]]::new()
    $parts.Add("algorithm=sha256:status-path-length-mtime-index-v1") | Out-Null
    $parts.Add("status") | Out-Null
    foreach ($line in @($StatusLines)) {
        $parts.Add([string]$line) | Out-Null
    }

    $pathSet = New-Object "System.Collections.Generic.HashSet[string]" ([System.StringComparer]::Ordinal)
    foreach ($line in @($StatusLines)) {
        foreach ($path in @(Get-WorkflowStatusLinePaths $line)) {
            if (-not [string]::IsNullOrWhiteSpace($path)) {
                [void]$pathSet.Add(([string]$path).Replace("\", "/"))
            }
        }
    }

    $paths = @($pathSet)
    [System.Array]::Sort($paths, [System.StringComparer]::Ordinal)
    $parts.Add("paths") | Out-Null
    foreach ($path in @($paths)) {
        $parts.Add((Get-WorkflowPathStateLine $path)) | Out-Null
    }

    $indexPath = Join-Path $repoRoot ".git/index"
    if ([System.IO.File]::Exists($indexPath)) {
        $indexItem = [System.IO.FileInfo]::new($indexPath)
        $parts.Add("git-index`tfile`t$([int64]$indexItem.Length)`t$([int64]$indexItem.LastWriteTimeUtc.Ticks)") | Out-Null
    } else {
        $parts.Add("git-index`tmissing`t0`t0") | Out-Null
    }

    return Get-WorkflowStatusFingerprint -StatusLines @($parts.ToArray())
}

function Test-WorkflowWorktreeStateCoveredByReport {
    param(
        [string[]]$StatusLines,
        [string]$ReportPath
    )

    if (-not [System.IO.File]::Exists($ReportPath)) {
        return $false
    }
    $reportItem = [System.IO.FileInfo]::new($ReportPath)
    $reportWriteTimeUtc = $reportItem.LastWriteTimeUtc

    $indexPath = Join-Path $repoRoot ".git/index"
    if (-not [System.IO.File]::Exists($indexPath)) {
        return $false
    }
    $indexItem = [System.IO.FileInfo]::new($indexPath)
    if ($indexItem.LastWriteTimeUtc -gt $reportWriteTimeUtc) {
        return $false
    }

    $pathSet = New-Object "System.Collections.Generic.HashSet[string]" ([System.StringComparer]::Ordinal)
    foreach ($line in @($StatusLines)) {
        foreach ($path in @(Get-WorkflowStatusLinePaths $line)) {
            if (-not [string]::IsNullOrWhiteSpace($path)) {
                [void]$pathSet.Add(([string]$path).Replace("\", "/"))
            }
        }
    }

    foreach ($path in @($pathSet)) {
        $absolutePath = Join-Path $repoRoot $path
        $pathWriteTimeUtc = $null
        if ([System.IO.File]::Exists($absolutePath)) {
            $pathWriteTimeUtc = [System.IO.FileInfo]::new($absolutePath).LastWriteTimeUtc
        } elseif ([System.IO.Directory]::Exists($absolutePath)) {
            $pathWriteTimeUtc = [System.IO.DirectoryInfo]::new($absolutePath).LastWriteTimeUtc
        } else {
            return $false
        }
        if ($pathWriteTimeUtc -gt $reportWriteTimeUtc) {
            return $false
        }
    }

    return $true
}

function Get-WorkflowCommandInfo {
    param([string]$Name)

    if ([string]::IsNullOrWhiteSpace($Name)) {
        return $null
    }
    if ($script:WorkflowCommandInfoCache.ContainsKey($Name)) {
        return $script:WorkflowCommandInfoCache[$Name]
    }

    $commandInfo = @(Get-Command $Name -ErrorAction SilentlyContinue | Select-Object -First 1)
    $result = if ($commandInfo.Count -gt 0 -and $null -ne $commandInfo[0]) { $commandInfo[0] } else { $null }
    $script:WorkflowCommandInfoCache[$Name] = $result
    return $result
}

function Get-WorkflowCommandIdentityFingerprint {
    param([string]$Name)

    $commandInfo = Get-WorkflowCommandInfo $Name
    if ($null -eq $commandInfo) {
        return ""
    }
    $source = [string]$commandInfo.Source
    $path = [string]$commandInfo.Path
    if ([string]::IsNullOrWhiteSpace($path)) {
        $path = $source
    }

    $modifiedTicks = 0
    $length = 0
    if (-not [string]::IsNullOrWhiteSpace($path) -and [System.IO.File]::Exists($path)) {
        $item = [System.IO.FileInfo]::new($path)
        $modifiedTicks = [int64]$item.LastWriteTimeUtc.Ticks
        $length = [int64]$item.Length
    }

    $identityText = "name=$Name`nsource=$source`npath=$path`nmodified_ticks=$modifiedTicks`nlength=$length"
    return Get-WorkflowStatusFingerprint -StatusLines @($identityText)
}

function ConvertTo-WorkflowDoctorGitState {
    param([string[]]$StatusOutput)

    $branch = ""
    $upstream = ""
    $upstreamCounts = ""
    $statusLines = [System.Collections.Generic.List[string]]::new()

    if ($StatusOutput.Count -eq 0) {
        return [pscustomobject]@{
            branch          = $branch
            upstream        = $upstream
            upstream_counts = $upstreamCounts
            status_lines    = @()
        }
    }

    $header = [string]$StatusOutput[0]
    if ($header.StartsWith("## ")) {
        for ($i = 1; $i -lt $StatusOutput.Count; $i++) {
            $statusLines.Add([string]$StatusOutput[$i]) | Out-Null
        }

        $branchHeader = $header.Substring(3).Trim()
        $countText = ""
        if ($branchHeader -match '^(?<base>.+?)\s+\[(?<counts>[^\]]+)\]$') {
            $branchHeader = $Matches.base.Trim()
            $countText = $Matches.counts.Trim()
        }

        if ($branchHeader -match '^(?<branch>.+?)\.\.\.(?<upstream>.+)$') {
            $branch = $Matches.branch.Trim()
            $upstream = $Matches.upstream.Trim()
            $ahead = 0
            $behind = 0
            if ($countText -match 'ahead\s+(?<ahead>\d+)') {
                $ahead = [int]$Matches.ahead
            }
            if ($countText -match 'behind\s+(?<behind>\d+)') {
                $behind = [int]$Matches.behind
            }
            $upstreamCounts = "ahead=$ahead behind=$behind"
        } elseif ($branchHeader -match '^No commits yet on (?<branch>.+)$') {
            $branch = $Matches.branch.Trim()
        } elseif ($branchHeader -eq "HEAD (no branch)") {
            $branch = "HEAD"
        } else {
            $branch = $branchHeader
        }
    } else {
        foreach ($line in @($StatusOutput)) {
            $statusLines.Add([string]$line) | Out-Null
        }
    }

    return [pscustomobject]@{
        branch          = $branch
        upstream        = $upstream
        upstream_counts = $upstreamCounts
        status_lines    = @($statusLines.ToArray())
    }
}

function Get-WorkflowDoctorStateFingerprint {
    $branch = ""
    $upstream = ""
    $upstreamCounts = ""
    $statusLines = @()

    if (Test-Path ".git" -PathType Container) {
        $gitState = ConvertTo-WorkflowDoctorGitState @(git status --porcelain=v1 -b)
        $branch = [string]$gitState.branch
        $upstream = [string]$gitState.upstream
        $upstreamCounts = [string]$gitState.upstream_counts
        $statusLines = @($gitState.status_lines)
    }

    $parts = [System.Collections.Generic.List[string]]::new()
    $parts.Add("algorithm=sha256:doctor-state-v1") | Out-Null
    $parts.Add("branch=$branch") | Out-Null
    $parts.Add("upstream=$upstream") | Out-Null
    $parts.Add("upstream_counts=$upstreamCounts") | Out-Null
    $parts.Add("status") | Out-Null
    foreach ($line in @($statusLines)) {
        $parts.Add([string]$line) | Out-Null
    }
    $parts.Add("paths") | Out-Null
    foreach ($path in @(
            "scripts/personal-doctor.ps1",
            "scripts/run-local-workflow.ps1",
            "scripts/check-local-config.ps1",
            "scripts/check-local-upgrade.ps1",
            "scripts/check-go-race-env.ps1",
            ".alaric/config/latest.json",
            ".alaric/upgrade/latest.json",
            ".alaric/race/latest.json",
            "frontend/package.json",
            "frontend/node_modules"
        )) {
        $parts.Add((Get-WorkflowPathStateLine $path)) | Out-Null
    }
    $parts.Add("commands") | Out-Null
    foreach ($command in @("git", "go", "node", "npm", "powershell")) {
        $parts.Add("command`t$command`t$(Get-WorkflowCommandIdentityFingerprint $command)") | Out-Null
    }

    return Get-WorkflowStatusFingerprint -StatusLines @($parts.ToArray())
}

function Test-WorkflowFreshReport {
    param(
        [string]$Path,
        [int]$MaxAgeSeconds
    )

    if ($MaxAgeSeconds -le 0 -or -not [System.IO.File]::Exists($Path)) {
        return $false
    }
    $age = (Get-Date) - ([System.IO.FileInfo]::new($Path)).LastWriteTime
    return $age.TotalSeconds -le $MaxAgeSeconds
}

function Get-WorkflowSummaryReportPath {
    param([string]$Path)

    if ([string]::IsNullOrWhiteSpace($Path)) {
        return ""
    }
    $fullPath = [System.IO.Path]::GetFullPath($Path)
    $directory = Split-Path -Parent $fullPath
    $fileName = [System.IO.Path]::GetFileNameWithoutExtension($fullPath)
    $extension = [System.IO.Path]::GetExtension($fullPath)
    if ([string]::IsNullOrWhiteSpace($extension)) {
        $extension = ".json"
    }
    return (Join-Path $directory ($fileName + "-summary" + $extension))
}

function Test-WorkflowFreshSummaryReport {
    param(
        [string]$SummaryPath,
        [string]$FullReportPath
    )

    if ([string]::IsNullOrWhiteSpace($SummaryPath) -or -not [System.IO.File]::Exists($SummaryPath)) {
        return $false
    }
    if ([string]::IsNullOrWhiteSpace($FullReportPath) -or -not [System.IO.File]::Exists($FullReportPath)) {
        return $false
    }

    $summaryItem = [System.IO.FileInfo]::new($SummaryPath)
    $fullItem = [System.IO.FileInfo]::new($FullReportPath)
    return $summaryItem.LastWriteTimeUtc -ge $fullItem.LastWriteTimeUtc
}

function Test-WorkflowDoctorSummaryCacheHit {
    param(
        [object]$SummaryReport,
        [string]$ExpectedSummaryOf,
        [string]$StateFingerprint,
        [int]$ExpectedReuseHealthReportsSeconds
    )

    if ($null -eq $SummaryReport -or $null -eq $SummaryReport.sensitive_policy -or $null -eq $SummaryReport.key_checks -or $null -eq $SummaryReport.attention_checks -or $null -eq $SummaryReport.slow_checks) {
        return $false
    }
    if ([string]$SummaryReport.status -eq "block") {
        return $false
    }
    if ([string]$SummaryReport.doctor_state_fingerprint_algorithm -ne "sha256:doctor-state-v1") {
        return $false
    }
    if ([string]$SummaryReport.doctor_state_fingerprint -ne $StateFingerprint) {
        return $false
    }
    if ([string]$SummaryReport.summary_of -ne $ExpectedSummaryOf) {
        return $false
    }
    if ($null -eq $SummaryReport.health_reports -or [int]$SummaryReport.health_reports.reuse_window_seconds -ne $ExpectedReuseHealthReportsSeconds) {
        return $false
    }
    $policy = $SummaryReport.sensitive_policy
    if ($policy.stores_secret_value -ne $false -or $policy.stores_full_output -ne $false -or $policy.stores_diff_content -ne $false -or $policy.stores_file_content -ne $false -or $policy.output_git_ignored -ne $true) {
        return $false
    }
    return $true
}

function Test-WorkflowWorktreeSummaryCacheHit {
    param(
        [object]$Summary,
        [string]$OutputRelative,
        [int]$ExpectedFileLimit,
        [int]$ExpectedReviewGroupSplitThreshold,
        [string]$StatusFingerprint,
        [string]$WorktreeStateFingerprint
    )

    if ($null -eq $Summary -or [int]$Summary.schema_version -ne 1) {
        return $false
    }
    if ([string]$Summary.output_path -ne $OutputRelative) {
        return $false
    }
    if ([int]$Summary.file_limit -ne $ExpectedFileLimit -or [int]$Summary.review_group_split_threshold -ne $ExpectedReviewGroupSplitThreshold) {
        return $false
    }
    if ([string]$Summary.status_fingerprint_algorithm -ne "sha256:git-status-short-v1" -or [string]$Summary.status_fingerprint -ne $StatusFingerprint) {
        return $false
    }
    if ([string]$Summary.worktree_state_fingerprint_algorithm -ne "sha256:status-path-length-mtime-index-v1" -or [string]$Summary.worktree_state_fingerprint -ne $WorktreeStateFingerprint) {
        return $false
    }
    if ([string]$Summary.worktree_fingerprint_algorithm -ne "sha256:git-status-raw-filehash-v3" -or [string]::IsNullOrWhiteSpace([string]$Summary.worktree_fingerprint)) {
        return $false
    }
    if ($null -eq $Summary.review_groups -or $null -eq $Summary.files) {
        return $false
    }
    foreach ($group in @($Summary.review_groups)) {
        if ([string]::IsNullOrWhiteSpace([string]$group.group_fingerprint) -or [string]$group.group_fingerprint_algorithm -ne "sha256:git-status-raw-filehash-v3") {
            return $false
        }
    }
    $policy = $Summary.sensitive_policy
    if ($null -eq $policy -or $policy.stores_secret_value -ne $false -or $policy.stores_diff_content -ne $false -or $policy.stores_file_content -ne $false -or $policy.output_git_ignored -ne $true) {
        return $false
    }
    return $true
}

function Test-WorkflowWorktreeSummarySidecarCacheHit {
    param(
        [object]$SummaryReport,
        [string]$ExpectedSummaryOf,
        [string]$ExpectedOutputPath,
        [int]$ExpectedFileLimit,
        [int]$ExpectedReviewGroupSplitThreshold,
        [string]$StatusFingerprint,
        [string]$WorktreeStateFingerprint
    )

    if ($null -eq $SummaryReport -or [int]$SummaryReport.schema_version -ne 1) {
        return $false
    }
    if ([string]$SummaryReport.summary_of -ne $ExpectedSummaryOf -or [string]$SummaryReport.output_path -ne $ExpectedOutputPath) {
        return $false
    }
    if ([int]$SummaryReport.file_limit -ne $ExpectedFileLimit -or [int]$SummaryReport.review_group_split_threshold -ne $ExpectedReviewGroupSplitThreshold) {
        return $false
    }
    if ($null -eq $SummaryReport.duration_ms -or $null -eq $SummaryReport.phase_timings) {
        return $false
    }
    if ([string]$SummaryReport.status_fingerprint_algorithm -ne "sha256:git-status-short-v1" -or [string]$SummaryReport.status_fingerprint -ne $StatusFingerprint) {
        return $false
    }
    if ([string]$SummaryReport.worktree_state_fingerprint_algorithm -ne "sha256:status-path-length-mtime-index-v1" -or [string]$SummaryReport.worktree_state_fingerprint -ne $WorktreeStateFingerprint) {
        return $false
    }
    if ([string]$SummaryReport.worktree_fingerprint_algorithm -ne "sha256:git-status-raw-filehash-v3" -or [string]::IsNullOrWhiteSpace([string]$SummaryReport.worktree_fingerprint)) {
        return $false
    }
    if ([int]$SummaryReport.total_count -lt 0 -or [int]$SummaryReport.review_group_count -lt 0) {
        return $false
    }
    $policy = $SummaryReport.sensitive_policy
    if ($null -eq $policy -or $policy.stores_secret_value -ne $false -or $policy.stores_full_output -ne $false -or $policy.stores_diff_content -ne $false -or $policy.stores_file_content -ne $false -or $policy.stores_file_paths -ne $false -or $policy.output_git_ignored -ne $true) {
        return $false
    }
    return $true
}

function Try-ReuseWorktreeSummaryReport {
    param($Step)

    if (-not (Test-PowerShellScriptStep $Step "scripts\summarize-worktree-changes.ps1") -or (Test-WorkflowStepSwitch $Step "-Json")) {
        return $false
    }

    $arguments = @($Step.Arguments | ForEach-Object { [string]$_ })
    $outputPath = Get-WorkflowArgumentValue $arguments "-OutputPath" ".alaric/worktree/latest.json"
    $fileLimit = Get-WorkflowArgumentIntValue $arguments "-FileLimit" 80
    $splitThreshold = Get-WorkflowArgumentIntValue $arguments "-ReviewGroupSplitThreshold" 30
    $outputAbsolute = Resolve-RepoPath $outputPath
    $summaryAbsolute = Get-WorkflowSummaryReportPath $outputAbsolute
    if (-not [System.IO.File]::Exists($outputAbsolute)) {
        return $false
    }
    Assert-SafeReportPath $outputAbsolute
    if (-not (Test-WorkflowFreshSummaryReport $summaryAbsolute $outputAbsolute)) {
        return $false
    }
    Assert-SafeReportPath $summaryAbsolute

    $statusLines = @(git status --short)
    $statusFingerprint = Get-WorkflowStatusFingerprint -StatusLines $statusLines
    try {
        $summaryReport = Read-WorkflowJsonFile $summaryAbsolute
        if (Test-WorkflowWorktreeStateCoveredByReport -StatusLines $statusLines -ReportPath $outputAbsolute) {
            $worktreeStateFingerprint = [string]$summaryReport.worktree_state_fingerprint
        } else {
            $worktreeStateFingerprint = Get-WorkflowWorktreeStateFingerprint -StatusLines $statusLines
        }
        $outputRelative = ConvertTo-SafeReportText (Get-RelativeRepoPath $outputAbsolute)
        $summaryRelative = ConvertTo-SafeReportText (Get-RelativeRepoPath $summaryAbsolute)
        if (-not (Test-WorkflowWorktreeSummarySidecarCacheHit $summaryReport $outputRelative $summaryRelative $fileLimit $splitThreshold $statusFingerprint $worktreeStateFingerprint)) {
            return $false
        }
        Write-Host "worktree-summary:ok status=$($summaryReport.status) total=$($summaryReport.total_count) output=$($summaryReport.summary_of) summary=$($summaryReport.output_path) cache=reused"
        return $true
    } catch {
        return $false
    }
}

function Test-WorkflowReviewPlanCacheHit {
    param(
        [object]$Plan,
        [object]$Summary,
        [string]$SummaryAbsolute,
        [string]$OutputAbsolute,
        [string]$MarkdownAbsolute
    )

    if ($null -eq $Plan -or $null -eq $Summary) {
        return $false
    }
    try {
        if ([int]$Plan.schema_version -ne 1) {
            return $false
        }
        if ([string]$Plan.worktree_fingerprint -ne [string]$Summary.worktree_fingerprint) {
            return $false
        }
        if ([string]$Plan.worktree_fingerprint_algorithm -ne [string]$Summary.worktree_fingerprint_algorithm) {
            return $false
        }
        if ([string]$Plan.group_fingerprint_algorithm -ne "sha256:git-status-raw-filehash-v3") {
            return $false
        }
        if ([int]$Plan.group_count -ne @($Summary.review_groups).Count) {
            return $false
        }
        if ([string]$Plan.summary_path -ne (Get-RelativeRepoPath $SummaryAbsolute)) {
            return $false
        }
        if ([string]$Plan.output_path -ne (Get-RelativeRepoPath $OutputAbsolute)) {
            return $false
        }
        if ([string]$Plan.markdown_path -ne (Get-RelativeRepoPath $MarkdownAbsolute)) {
            return $false
        }
        if (-not [System.IO.File]::Exists($MarkdownAbsolute)) {
            return $false
        }
        foreach ($group in @($Plan.groups)) {
            if ([string]::IsNullOrWhiteSpace([string]$group.group_fingerprint)) {
                return $false
            }
        }
    } catch {
        return $false
    }
    return $true
}

function Try-ReuseWorktreeReviewPlanReport {
    param($Step)

    if (-not (Test-PowerShellScriptStep $Step "scripts\export-worktree-review-plan.ps1") -or (Test-WorkflowStepSwitch $Step "-Json")) {
        return $false
    }

    $arguments = @($Step.Arguments | ForEach-Object { [string]$_ })
    $summaryPath = Get-WorkflowArgumentValue $arguments "-SummaryPath" ".alaric/worktree/latest.json"
    $outputPath = Get-WorkflowArgumentValue $arguments "-OutputPath" ".alaric/worktree/review-plan.json"
    $markdownPath = Get-WorkflowArgumentValue $arguments "-MarkdownPath" ".alaric/worktree/review-plan.md"
    $summaryAbsolute = Resolve-RepoPath $summaryPath
    $outputAbsolute = Resolve-RepoPath $outputPath
    $markdownAbsolute = Resolve-RepoPath $markdownPath
    if (-not [System.IO.File]::Exists($summaryAbsolute) -or -not [System.IO.File]::Exists($outputAbsolute)) {
        return $false
    }
    Assert-SafeReportPath $summaryAbsolute
    Assert-SafeReportPath $outputAbsolute
    Assert-SafeReportPath $markdownAbsolute

    try {
        $summary = Read-WorkflowJsonFile $summaryAbsolute
        $plan = Read-WorkflowJsonFile $outputAbsolute
        if (-not (Test-WorkflowReviewPlanCacheHit $plan $summary $summaryAbsolute $outputAbsolute $markdownAbsolute)) {
            return $false
        }
        Write-Host "worktree-review-plan:ok status=$($plan.status) total=$($plan.total_count) groups=$($plan.group_count) output=$($plan.output_path) markdown=$($plan.markdown_path) cache=reused"
        return $true
    } catch {
        return $false
    }
}

function Test-WorkflowAiChangeInputsCoveredBySummary {
    param(
        [string]$InputRoot,
        [string]$OutputFullPath,
        [string]$SummaryFullPath
    )

    if (-not [System.IO.Directory]::Exists($InputRoot) -or -not [System.IO.File]::Exists($SummaryFullPath)) {
        return $false
    }

    $summaryItem = [System.IO.FileInfo]::new($SummaryFullPath)
    $summaryWriteTimeUtc = $summaryItem.LastWriteTimeUtc
    $inputRootFullPath = [System.IO.Path]::GetFullPath($InputRoot)
    $outputFullPath = [System.IO.Path]::GetFullPath($OutputFullPath)
    $summaryFullPath = [System.IO.Path]::GetFullPath($SummaryFullPath)

    foreach ($directory in @([System.IO.Directory]::EnumerateDirectories($inputRootFullPath, "*", [System.IO.SearchOption]::AllDirectories))) {
        $directoryInfo = [System.IO.DirectoryInfo]::new($directory)
        if ($directoryInfo.LastWriteTimeUtc -gt $summaryWriteTimeUtc) {
            return $false
        }
    }

    foreach ($path in @([System.IO.Directory]::EnumerateFiles($inputRootFullPath, "*.json", [System.IO.SearchOption]::AllDirectories))) {
        $fileFullPath = [System.IO.Path]::GetFullPath($path)
        $fileName = [System.IO.Path]::GetFileName($fileFullPath)
        if ($fileFullPath -eq $outputFullPath -or $fileFullPath -eq $summaryFullPath -or $fileName -ieq "latest.json" -or $fileName -ieq "latest-summary.json") {
            continue
        }
        $file = [System.IO.FileInfo]::new($fileFullPath)
        if ($file.LastWriteTimeUtc -gt $summaryWriteTimeUtc) {
            return $false
        }
    }
    return $true
}

function Test-WorkflowAiChangeSummarySidecarCacheHit {
    param(
        [object]$SummaryReport,
        [string]$InputRelative,
        [string]$SummaryRelative,
        [string]$OutputRelative,
        [int]$RecentLimit
    )

    if ($null -eq $SummaryReport) {
        return $false
    }
    if ([int]$SummaryReport.schema_version -ne 1) {
        return $false
    }
    if ([string]$SummaryReport.input_dir -ne $InputRelative) {
        return $false
    }
    if ([string]$SummaryReport.summary_of -ne $OutputRelative -or [string]$SummaryReport.output_path -ne $SummaryRelative) {
        return $false
    }
    if ([int]$SummaryReport.recent_limit -ne $RecentLimit) {
        return $false
    }
    if ([string]$SummaryReport.records_fingerprint_algorithm -ne "sha256:path-length-mtime-v1") {
        return $false
    }
    if ([string]::IsNullOrWhiteSpace([string]$SummaryReport.records_fingerprint)) {
        return $false
    }
    if ([int]$SummaryReport.excluded_summary_files -lt 0 -or [int]$SummaryReport.excluded_probe_records -lt 0) {
        return $false
    }
    if ([bool]$SummaryReport.record_index_omitted -ne $true) {
        return $false
    }
    $policy = $SummaryReport.sensitive_policy
    if ($null -eq $policy -or $policy.stores_secret_value -ne $false -or $policy.stores_diff_content -ne $false -or $policy.stores_full_record_index -ne $false -or $policy.output_git_ignored -ne $true) {
        return $false
    }
    return $true
}

function Try-ReuseAiChangeSummaryReport {
    param($Step)

    if (-not (Test-PowerShellScriptStep $Step "scripts\summarize-ai-changes.ps1") -or (Test-WorkflowStepSwitch $Step "-Json")) {
        return $false
    }

    $arguments = @($Step.Arguments | ForEach-Object { [string]$_ })
    $inputDir = Get-WorkflowArgumentValue $arguments "-InputDir" ".alaric/changes"
    $outputPath = Get-WorkflowArgumentValue $arguments "-OutputPath" ".alaric/changes/latest.json"
    $limit = Get-WorkflowArgumentIntValue $arguments "-Limit" 20
    $inputAbsolute = Resolve-RepoPath $inputDir
    $outputAbsolute = Resolve-RepoPath $outputPath
    if (-not [System.IO.File]::Exists($outputAbsolute)) {
        return $false
    }
    Assert-SafeReportPath $inputAbsolute
    Assert-SafeReportPath $outputAbsolute
    $summaryAbsolute = Get-WorkflowSummaryReportPath $outputAbsolute
    Assert-SafeReportPath $summaryAbsolute

    try {
        $inputRelative = ConvertTo-SafeReportText (Get-RelativeRepoPath $inputAbsolute)
        $outputRelative = ConvertTo-SafeReportText (Get-RelativeRepoPath $outputAbsolute)
        $summaryRelative = ConvertTo-SafeReportText (Get-RelativeRepoPath $summaryAbsolute)
        if (-not (Test-WorkflowFreshSummaryReport $summaryAbsolute $outputAbsolute)) {
            return $false
        }
        if (-not (Test-WorkflowAiChangeInputsCoveredBySummary $inputAbsolute $outputAbsolute $summaryAbsolute)) {
            return $false
        }
        $summaryReport = Read-WorkflowJsonFile $summaryAbsolute
        if (-not (Test-WorkflowAiChangeSummarySidecarCacheHit $summaryReport $inputRelative $summaryRelative $outputRelative $limit)) {
            return $false
        }
        Write-Host "ai-change-summary:ok records=$($summaryReport.total_records) excluded_summary=$($summaryReport.excluded_summary_files) excluded_probe=$($summaryReport.excluded_probe_records) latest=$($summaryReport.latest.file) output=$($summaryReport.summary_of) summary=$($summaryReport.output_path) cache=reused"
        return $true
    } catch {
        return $false
    }
}

function Try-ReuseDoctorReport {
    param($Step)

    if (-not (Test-PowerShellScriptStep $Step "scripts\personal-doctor.ps1") -or -not (Test-WorkflowStepSwitch $Step "-Json")) {
        return $false
    }

    $arguments = @($Step.Arguments | ForEach-Object { [string]$_ })
    $outputPath = Get-WorkflowArgumentValue $arguments "-OutputPath" ".alaric/doctor/latest.json"
    $reuseSeconds = Get-WorkflowArgumentIntValue $arguments "-ReuseHealthReportsSeconds" 0
    $outputAbsolute = Resolve-RepoPath $outputPath
    if ($reuseSeconds -le 0 -or -not [System.IO.File]::Exists($outputAbsolute)) {
        return $false
    }
    Assert-SafeReportPath $outputAbsolute
    $summaryAbsolute = Get-WorkflowSummaryReportPath $outputAbsolute
    Assert-SafeReportPath $summaryAbsolute
    if (-not (Test-WorkflowFreshReport $outputAbsolute $reuseSeconds)) {
        return $false
    }
    if (-not (Test-WorkflowFreshSummaryReport $summaryAbsolute $outputAbsolute)) {
        return $false
    }

    try {
        $stateFingerprint = Get-WorkflowDoctorStateFingerprint
        $summaryReport = Read-WorkflowJsonFile $summaryAbsolute
        $outputRelative = ConvertTo-SafeReportText (Get-RelativeRepoPath $outputAbsolute)
        if (-not (Test-WorkflowDoctorSummaryCacheHit $summaryReport $outputRelative $stateFingerprint $reuseSeconds)) {
            return $false
        }
        $summaryRelative = ConvertTo-SafeReportText (Get-RelativeRepoPath $summaryAbsolute)
        Write-Host "personal-doctor:report $outputRelative summary=$summaryRelative cache=reused"
        return $true
    } catch {
        return $false
    }
}

function Try-HandleInlineWorkflowStep {
    param($Step)

    if (Try-WriteAgentReviewUnavailableReport $Step) {
        return $true
    }
    if (Try-ReuseAiChangeSummaryReport $Step) {
        return $true
    }
    if (Try-ReuseWorktreeSummaryReport $Step) {
        return $true
    }
    if (Try-ReuseWorktreeReviewPlanReport $Step) {
        return $true
    }
    if (Try-ReuseDoctorReport $Step) {
        return $true
    }
    return $false
}

function Get-ChangedFileArguments {
    if ($ChangedFiles.Count -eq 0) {
        return @()
    }
    return @("-ChangedFiles") + @($ChangedFiles)
}

function Get-LocalWorkflows {
    $changedArgs = Get-ChangedFileArguments

    [ordered]@{
        "agent-context" = [pscustomobject]@{
            Description = "Refresh local agent context and regression guards"
            Steps = @(
                (New-PowerShellStep "Update repo map and context pack" "scripts\update-agent-context-pack.ps1"),
                (New-PowerShellStep "Run agent regression" "scripts\agent-regression-check.ps1" @("-Quiet", "-TrustFreshRepoMap"))
            )
        }
        "change-gate" = [pscustomobject]@{
            Description = "Plan validation for current or simulated changes"
            Steps = @(
                (New-PowerShellStep "Generate impact validation plan" "scripts\test-impact-plan.ps1" $changedArgs),
                (New-PowerShellStep "Run pre-commit plan and secret scan" "scripts\pre-commit-local.ps1" (@("-PlanOnly") + $changedArgs))
            )
        }
        "quick-check" = [pscustomobject]@{
            Description = "Run daily quick local checks"
            Steps = @(
                (New-PowerShellStep "Run local doctor" "scripts\personal-doctor.ps1"),
                (New-PowerShellStep "Run quick check" "scripts\personal-quick-check.ps1" @("-FastOnly"))
            )
        }
        "security-boundary" = [pscustomobject]@{
            Description = "Review local secret, permission, MCP, network, file, and git boundaries"
            Steps = @(
                (New-GoTestStep "Run permission, tool, and MCP boundary tests" @("-count=1", "./internal/permission", "./internal/tools", "./internal/mcp")),
                (New-GoTestStep "Run status and audit export permission audit boundary tests" @("./internal/app", "-run", "TestHandleStatusIncludesPermissionAuditSummary|TestHandleStatusPostShellRecordsPermissionAudit|TestHandleStatusPostShellDeniedCommandRecordsPermissionAudit|TestHandleAuditExportIncludesPermissionAuditSummary|TestIsShellCommandAllowed", "-count=1")),
                (New-PowerShellStep "Run agent boundary regression" "scripts\agent-regression-check.ps1" @("-Quiet")),
                (New-PowerShellStep "Run pre-commit plan and secret scan" "scripts\pre-commit-local.ps1" (@("-PlanOnly") + $changedArgs)),
                (New-PowerShellStep "Run local doctor" "scripts\personal-doctor.ps1")
            )
        }
        "maintenance-health" = [pscustomobject]@{
            Description = "Review local config, upgrade, race environment, and cleanup preview"
            Steps = @(
                (New-PowerShellStep "Check local config health" "scripts\check-local-config.ps1"),
                (New-PowerShellStep "Check local upgrade health" "scripts\check-local-upgrade.ps1"),
                (New-PowerShellStep "Check Go race environment" "scripts\check-go-race-env.ps1"),
                (New-PowerShellStep "Preview ignored local artifact cleanup" "scripts\clean-local-artifacts.ps1")
            )
        }
        "race-check" = [pscustomobject]@{
            Description = "Check Go race detector readiness and run default race package set when ready"
            Steps = @(
                (New-PowerShellStep "Check or run Go race tests" "scripts\check-go-race-env.ps1" @("-Run", "-OutputPath", ".alaric/race/latest.json"))
            )
        }
        "performance-baseline" = [pscustomobject]@{
            Description = "Refresh local structured performance baseline"
            Steps = @(
                (New-PowerShellStep "Run performance baseline" "scripts\perf-baseline.ps1" @("-BenchTime", "1x", "-Count", "1"))
            )
        }
        "provider-connection" = [pscustomobject]@{
            Description = "Probe the current provider chat completion endpoint and write an ignored local report"
            Steps = @(
                (New-PowerShellStep "Check provider chat completion" "scripts\check-provider-connection.ps1" @("-Json", "-OutputPath", ".alaric/provider/latest.json"))
            )
        }
        "provider-models" = [pscustomobject]@{
            Description = "Probe the current provider /models endpoint and write an ignored local report"
            Steps = @(
                (New-PowerShellStep "Check provider model list" "scripts\check-provider-models.ps1" @("-Json", "-OutputPath", ".alaric/provider/models.json"))
            )
        }
        "worktree-review" = [pscustomobject]@{
            Description = "Export local dirty worktree review plan"
            Steps = @(
                (New-PowerShellStep "Generate worktree change summary" "scripts\summarize-worktree-changes.ps1" @("-OutputPath", ".alaric/worktree/latest.json")),
                (New-PowerShellStep "Export worktree review plan" "scripts\export-worktree-review-plan.ps1" @("-SummaryPath", ".alaric/worktree/latest.json", "-OutputPath", ".alaric/worktree/review-plan.json", "-MarkdownPath", ".alaric/worktree/review-plan.md"))
            )
        }
        "session-snapshot" = [pscustomobject]@{
            Description = "Export a read-only session and worktree snapshot for future revert planning"
            Steps = @(
                (New-PowerShellStep "Export read-only session snapshot" "scripts\export-session-snapshot.ps1" @("-OutputPath", ".alaric/snapshots/latest.json", "-WorktreeSummaryPath", ".alaric/worktree/latest.json"))
            )
        }
        "session-revert-plan" = [pscustomobject]@{
            Description = "Export a read-only session revert plan preview from ignored local snapshots and review plans"
            Steps = @(
                (New-PowerShellStep "Export read-only session snapshot" "scripts\export-session-snapshot.ps1" @("-OutputPath", ".alaric/snapshots/latest.json", "-WorktreeSummaryPath", ".alaric/worktree/latest.json")),
                (New-PowerShellStep "Export worktree review plan" "scripts\export-worktree-review-plan.ps1" @("-SummaryPath", ".alaric/worktree/latest.json", "-OutputPath", ".alaric/worktree/review-plan.json", "-MarkdownPath", ".alaric/worktree/review-plan.md")),
                (New-PowerShellStep "Export read-only session revert plan" "scripts\export-session-revert-plan.ps1" @("-SnapshotPath", ".alaric/snapshots/latest.json", "-WorktreeSummaryPath", ".alaric/worktree/latest.json", "-ReviewPlanPath", ".alaric/worktree/review-plan.json", "-ReviewDecisionSummaryPath", ".alaric/worktree/review-decisions/latest-summary.json", "-OutputPath", ".alaric/snapshots/revert-plan.json", "-MarkdownPath", ".alaric/snapshots/revert-plan.md"))
            )
        }
        "acp-readonly-capabilities" = [pscustomobject]@{
            Description = "Export a read-only ACP capability draft without implementing handshake"
            Steps = @(
                (New-PowerShellStep "Export read-only ACP capability draft" "scripts\export-acp-readonly-capabilities.ps1" @("-OutputPath", ".alaric/acp/capabilities-draft.json"))
            )
        }
        "wake-summary" = [pscustomobject]@{
            Description = "Summarize recent local AI changes, health, and wake overview"
            Steps = @(
                (New-PowerShellStep "Generate AI change latest summary" "scripts\summarize-ai-changes.ps1" @("-InputDir", ".alaric/changes", "-OutputPath", ".alaric/changes/latest.json", "-Limit", "10")),
                (New-PowerShellStep "Generate worktree change summary" "scripts\summarize-worktree-changes.ps1" @("-OutputPath", ".alaric/worktree/latest.json")),
                (New-PowerShellStep "Export worktree review plan" "scripts\export-worktree-review-plan.ps1" @("-SummaryPath", ".alaric/worktree/latest.json", "-OutputPath", ".alaric/worktree/review-plan.json", "-MarkdownPath", ".alaric/worktree/review-plan.md")),
                (New-PowerShellStep "Export agent review summary" "scripts\export-agent-review-summary.ps1" @("-OutputPath", ".alaric/agent-reviews/latest.json")),
                (New-PowerShellStep "Generate Doctor latest report" "scripts\personal-doctor.ps1" @("-Json", "-OutputPath", ".alaric/doctor/latest.json", "-ReuseHealthReportsSeconds", "900"))
            )
        }
    }
}

function Write-WorkflowList {
    param(
        $Workflows,
        [bool]$JsonOutput = $false
    )

    if ($JsonOutput) {
        $catalog = New-WorkflowCatalog $Workflows
        $catalog | ConvertTo-Json -Depth 8
        return
    }
    Write-Host "local-workflow:list"
    foreach ($key in $Workflows.Keys) {
        Write-Host (" - {0}: {1}" -f $key, $Workflows[$key].Description)
    }
}

function New-WorkflowCatalog {
    param($Workflows)

    [ordered]@{
        schema_version   = 1
        generated_at     = (Get-Date).ToString("o")
        workflow_count   = [int]$Workflows.Keys.Count
        workflows        = @($Workflows.Keys | Sort-Object | ForEach-Object {
            $name = [string]$_
            $workflow = $Workflows[$name]
            $runStep = New-PowerShellStep "Run local workflow" "scripts\run-local-workflow.ps1" @("-Name", $name)
            $planStep = New-PowerShellStep "Plan local workflow" "scripts\run-local-workflow.ps1" @("-Name", $name, "-PlanOnly")
            [ordered]@{
                name         = ConvertTo-SafeReportText $name
                description  = ConvertTo-SafeReportText ([string]$workflow.Description)
                step_count   = @($workflow.Steps).Count
                run_command  = Format-SafeWorkflowCommand $runStep
                plan_command = Format-SafeWorkflowCommand $planStep
                steps        = @(@($workflow.Steps) | ForEach-Object {
                    [ordered]@{
                        description = ConvertTo-SafeReportText ([string]$_.Description)
                        command     = Format-SafeWorkflowCommand $_
                    }
                })
            }
        })
        sensitive_policy = [ordered]@{
            stores_secret_value = $false
            stores_full_output  = $false
            stores_diff_content = $false
            output_git_ignored  = $false
        }
    }
}

function New-StepReport {
    param(
        [int]$Index,
        $Step,
        [string]$Status
    )

    [ordered]@{
        index            = $Index
        description      = ConvertTo-SafeReportText ([string]$Step.Description)
        command          = Format-SafeWorkflowCommand $Step
        status           = $Status
        exit_code        = $null
        failure_category = "none"
        started_at       = $null
        ended_at         = $null
        duration_ms      = 0
        error            = ""
    }
}

function Write-WorkflowReport {
    param(
        [object]$Report,
        [string]$Path
    )

    if ($NoReport) {
        return
    }
    $absolute = Resolve-RepoPath $Path
    Assert-SafeReportPath $absolute
    $dir = Split-Path -Parent $absolute
    if (-not (Test-Path -LiteralPath $dir -PathType Container)) {
        New-Item -ItemType Directory -Path $dir -Force | Out-Null
    }
    $Report | ConvertTo-Json -Depth 8 | Set-Content -LiteralPath $absolute -Encoding UTF8
    Write-Host ("local-workflow:report " + (ConvertTo-SafeReportText (Get-RelativeRepoPath $absolute)))
}

function Write-SubjectWorkflowReport {
    param([object]$Report)

    if ($NoReport) {
        return
    }
    if ([bool]$Report.plan_only) {
        return
    }
    $workflowName = [string]$Report.workflow
    $nonSubjectWorkflows = @(
        "agent-context",
        "change-gate",
        "quick-check",
        "maintenance-health",
        "wake-summary",
        "worktree-review",
        "session-snapshot",
        "session-revert-plan",
        "acp-readonly-capabilities"
    )
    if ([string]::IsNullOrWhiteSpace($workflowName) -or $workflowName -in $nonSubjectWorkflows) {
        return
    }
    Write-WorkflowReport $Report ".alaric/workflows/latest-subject.json"
}

function Write-UnknownWorkflowReport {
    param(
        [string]$WorkflowName,
        [object]$Workflows,
        [string[]]$ChangedFilesForReport,
        [string]$TargetReportPath
    )

    if ($NoReport) {
        return
    }

    $now = Get-Date
    $safeAvailable = @($Workflows.Keys | Sort-Object | ForEach-Object { ConvertTo-SafeReportText ([string]$_) })
    $report = [ordered]@{
        schema_version      = 1
        generated_at        = $now.ToString("o")
        workflow            = ConvertTo-SafeReportText $WorkflowName
        description         = "Unknown local workflow"
        plan_only           = [bool]$PlanOnly
        changed_files       = @($ChangedFilesForReport | ForEach-Object { ConvertTo-SafeReportText ([string]$_) })
        status              = "fail"
        failure_category    = "validation_failed"
        started_at          = $now.ToString("o")
        ended_at            = $now.ToString("o")
        duration_ms         = 0
        steps               = @()
        error               = "Unknown local workflow"
        available_workflows = $safeAvailable
        sensitive_policy    = [ordered]@{
            stores_secret_value = $false
            stores_full_output  = $false
            output_git_ignored  = $true
        }
    }

    try {
        Write-WorkflowReport $report $TargetReportPath
    } catch {
        Write-Host ("local-workflow:report-error " + (ConvertTo-SafeReportText ([string]$_)))
    }
}

function Update-WakeOverviewReport {
    param(
        [string]$WorkflowName,
        [object]$Report = $null
    )

    if ($NoReport -or $PlanOnly -or $WorkflowName -ne "wake-summary") {
        return
    }

    $scriptPath = Join-Path $repoRoot.Path "scripts\summarize-wake-state.ps1"
    if (-not (Test-Path -LiteralPath $scriptPath -PathType Leaf)) {
        throw "wake state summary script is missing: scripts\summarize-wake-state.ps1"
    }

    $wakeArguments = @(
        "-NoProfile",
        "-ExecutionPolicy",
        "Bypass",
        "-File",
        $scriptPath,
        "-OutputPath",
        ".alaric/wake/latest.json",
        "-NoRefreshChangesSummary"
    )
    if ($null -ne $Report -and [string]$Report.status -eq "pass") {
        $wakeArguments += "-TrustFreshWorktreeInputs"
    }
    & powershell @wakeArguments
    if ($LASTEXITCODE -ne 0) {
        throw "wake state summary failed with exit code $LASTEXITCODE"
    }
}

function Invoke-WorkflowStep {
    param(
        $Step,
        [object]$StepReport
    )

    Write-Host ("==> " + $Step.Description)
    Write-Host ("    " + (Format-SafeWorkflowCommand $Step))
    $started = Get-Date
    $StepReport.started_at = $started.ToString("o")
    $handledInline = Try-HandleInlineWorkflowStep $Step
    if (-not $handledInline) {
        & $Step.Command @($Step.Arguments)
    }
    $ended = Get-Date
    $StepReport.ended_at = $ended.ToString("o")
    $StepReport.duration_ms = [int][Math]::Round(($ended - $started).TotalMilliseconds)
    if ($handledInline) {
        $StepReport.status = "pass"
        $StepReport.exit_code = 0
        return
    }
    if ($LASTEXITCODE -ne 0) {
        $StepReport.status = "fail"
        $StepReport.exit_code = $LASTEXITCODE
        $StepReport.failure_category = "tool_error"
        throw ("workflow step failed with exit code {0}: {1}" -f $LASTEXITCODE, (Format-SafeWorkflowCommand $Step))
    }
    $StepReport.status = "pass"
    $StepReport.exit_code = 0
}

Push-Location $repoRoot
try {
    $ChangedFiles = @(Expand-ChangedFilesFromTrailingArgs $ChangedFiles $RemainingArguments)

    $workflows = Get-LocalWorkflows
    if ($List -or $Name -eq "list") {
        Write-WorkflowList $workflows ([bool]$Json)
        exit 0
    }
    if (-not $workflows.Contains($Name)) {
        Write-UnknownWorkflowReport $Name $workflows $ChangedFiles $ReportPath
        Write-Error ("Unknown local workflow: {0}" -f (ConvertTo-SafeReportText $Name 0))
        Write-WorkflowList $workflows ([bool]$Json)
        exit 2
    }

    $workflow = $workflows[$Name]
    $startedAt = Get-Date
    $reportSteps = [System.Collections.Generic.List[object]]::new()
    $report = [ordered]@{
        schema_version   = 1
        generated_at     = $startedAt.ToString("o")
        workflow         = $Name
        description      = ConvertTo-SafeReportText ([string]$workflow.Description)
        plan_only        = [bool]$PlanOnly
        changed_files    = @($ChangedFiles | ForEach-Object { ConvertTo-SafeReportText ([string]$_) })
        status           = "running"
        failure_category = "none"
        started_at       = $startedAt.ToString("o")
        ended_at         = $null
        duration_ms      = 0
        steps            = $reportSteps
        sensitive_policy = [ordered]@{
            stores_secret_value = $false
            stores_full_output  = $false
            output_git_ignored  = $true
        }
    }

    Write-Host ("local-workflow:{0}" -f $Name)
    Write-Host ("description: " + $workflow.Description)
    $exitCode = 0
    try {
        $index = 0
        foreach ($step in $workflow.Steps) {
            $index++
            $stepStatus = "pending"
            if ($PlanOnly) {
                $stepStatus = "planned"
            }
            $stepReport = New-StepReport $index $step $stepStatus
            $reportSteps.Add($stepReport)
            if ($PlanOnly) {
                Write-Host (" - " + $step.Description)
                Write-Host ("   " + (Format-SafeWorkflowCommand $step))
                continue
            }
            Invoke-WorkflowStep $step $stepReport
        }
        if ($PlanOnly) {
            $report.status = "planned"
            Write-Host "local-workflow:plan-ok"
        } else {
            $report.status = "pass"
            Write-Host "local-workflow:ok"
        }
    } catch {
        $exitCode = 1
        $report.status = "fail"
        $report.failure_category = Get-FailureCategory $_
        $message = ConvertTo-SafeReportText ([string]$_)
        $failureEndedAt = Get-Date
        if ($reportSteps.Count -gt 0) {
            $last = $reportSteps[$reportSteps.Count - 1]
            if ($last.status -ne "pass") {
                $last.status = "fail"
                $last.failure_category = $report.failure_category
                if ($null -eq $last.exit_code) {
                    $last.exit_code = 1
                }
                if ([string]::IsNullOrWhiteSpace($last.ended_at)) {
                    $last.ended_at = $failureEndedAt.ToString("o")
                }
                if (($last.duration_ms -eq 0) -and -not [string]::IsNullOrWhiteSpace($last.started_at)) {
                    $last.duration_ms = [int][Math]::Round(($failureEndedAt - [datetime]$last.started_at).TotalMilliseconds)
                }
                $last.error = $message
            }
        }
        Write-Host ("local-workflow:error " + $message)
    } finally {
        $endedAt = Get-Date
        $report.ended_at = $endedAt.ToString("o")
        $report.duration_ms = [int][Math]::Round(($endedAt - $startedAt).TotalMilliseconds)
        $reportWritten = $false
        try {
            Write-WorkflowReport $report $ReportPath
            Write-SubjectWorkflowReport $report
            $reportWritten = $true
            Update-WakeOverviewReport $Name $report
        } catch {
            $exitCode = 1
            $report.status = "fail"
            $report.failure_category = Get-FailureCategory $_
            $message = ConvertTo-SafeReportText ([string]$_)
            if ($reportWritten) {
                try {
                    Write-WorkflowReport $report $ReportPath
                    Write-SubjectWorkflowReport $report
                } catch {
                    $message = $message + "; report rewrite failed: " + (ConvertTo-SafeReportText ([string]$_))
                }
            }
            Write-Host ("local-workflow:report-error " + $message)
        }
    }
    if ($exitCode -ne 0) {
        exit $exitCode
    }
} finally {
    Pop-Location
}
