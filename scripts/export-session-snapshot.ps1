[CmdletBinding(PositionalBinding = $false)]
param(
    [string]$BaseUrl = "http://127.0.0.1:9876",
    [string]$SessionId = "",
    [string]$OutputPath = ".alaric/snapshots/latest.json",
    [string]$WorktreeSummaryPath = ".alaric/worktree/latest.json",
    [ValidateRange(1, 60)]
    [int]$TimeoutSeconds = 5,
    [ValidateRange(50, 5000)]
    [int]$PortCheckTimeoutMilliseconds = 250,
    [switch]$NoRefreshWorktree,
    [switch]$Json
)

$ErrorActionPreference = "Stop"

$scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$repoRoot = Resolve-Path (Join-Path $scriptDir "..")
$RepoRootFullPath = [System.IO.Path]::GetFullPath($repoRoot.Path).TrimEnd('\', '/')
$RepoRootPrefix = $RepoRootFullPath + [System.IO.Path]::DirectorySeparatorChar
$script:utf8NoBom = [System.Text.UTF8Encoding]::new($false)

function Resolve-RepoPath {
    param([string]$Path)

    if ([System.IO.Path]::IsPathRooted($Path)) {
        return [System.IO.Path]::GetFullPath($Path)
    }
    return [System.IO.Path]::GetFullPath((Join-Path $repoRoot $Path))
}

function Get-RelativeRepoPath {
    param([string]$Path)

    $fullPath = [System.IO.Path]::GetFullPath($Path)
    if ($fullPath.Equals($RepoRootFullPath, [System.StringComparison]::OrdinalIgnoreCase)) {
        return "."
    }
    if ($fullPath.StartsWith($RepoRootPrefix, [System.StringComparison]::OrdinalIgnoreCase)) {
        return $fullPath.Substring($RepoRootPrefix.Length).Replace("\", "/")
    }

    $rootUri = [System.Uri]$RepoRootPrefix
    $targetUri = [System.Uri]$fullPath
    return [System.Uri]::UnescapeDataString($rootUri.MakeRelativeUri($targetUri).ToString()).Replace("\", "/")
}

function Assert-InRepo {
    param(
        [string]$Path,
        [string]$Name
    )

    $target = [System.IO.Path]::GetFullPath($Path).TrimEnd('\', '/')
    if (-not ($target.Equals($RepoRootFullPath, [System.StringComparison]::OrdinalIgnoreCase) -or $target.StartsWith($RepoRootPrefix, [System.StringComparison]::OrdinalIgnoreCase))) {
        throw "$Name must stay inside repository: $(ConvertTo-SafeText $Path)"
    }
}

function Assert-GitIgnored {
    param(
        [string]$Path,
        [string]$Name
    )

    $relative = Get-RelativeRepoPath $Path
    git check-ignore -q -- $relative
    if ($LASTEXITCODE -ne 0) {
        throw "$Name must be ignored by git before writing session snapshots: $(ConvertTo-SafeText $relative)"
    }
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

function Write-Utf8TextFile {
    param(
        [string]$Path,
        [string]$Text
    )

    [System.IO.File]::WriteAllText($Path, $Text, $script:utf8NoBom)
}

function Get-PropertyValue {
    param(
        [object]$Object,
        [string]$Name,
        [object]$DefaultValue = $null
    )

    if ($null -eq $Object) {
        return $DefaultValue
    }
    if ($Object -is [System.Collections.IDictionary] -and $Object.Contains($Name)) {
        $value = $Object[$Name]
        if ($null -ne $value) {
            return $value
        }
        return $DefaultValue
    }
    $property = $Object.PSObject.Properties[$Name]
    if ($null -eq $property -or $null -eq $property.Value) {
        return $DefaultValue
    }
    return $property.Value
}

function ConvertTo-Int {
    param([object]$Value)

    if ($null -eq $Value) {
        return 0
    }
    try {
        return [int]$Value
    } catch {
        return 0
    }
}

function ConvertTo-StringValue {
    param([object]$Value)

    if ($null -eq $Value) {
        return ""
    }
    return ConvertTo-SafeText ([string]$Value)
}

function Get-LoopbackUri {
    param(
        [string]$Url,
        [string]$Path,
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

    $builder = [System.UriBuilder]::new($uri.Scheme, $uri.Host, $uri.Port, $Path)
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

function Invoke-WorktreeSummaryRefresh {
    param([string]$Path)

    if ($NoRefreshWorktree) {
        return
    }
    $scriptPath = Join-Path $repoRoot "scripts\summarize-worktree-changes.ps1"
    if (-not (Test-Path -LiteralPath $scriptPath -PathType Leaf)) {
        throw "worktree summary script is missing: scripts/summarize-worktree-changes.ps1"
    }
    $output = & powershell -NoProfile -ExecutionPolicy Bypass -File $scriptPath -OutputPath $Path *>&1
    $exitCode = $LASTEXITCODE
    if ($exitCode -ne 0) {
        throw "worktree summary refresh failed: $(ConvertTo-SafeText (($output | ForEach-Object { [string]$_ }) -join ' ') 0)"
    }
}

function Read-JsonFile {
    param([string]$Path)

    $jsonText = [System.IO.File]::ReadAllText($Path, [System.Text.Encoding]::UTF8)
    return $jsonText | ConvertFrom-Json
}

function ConvertTo-CountRecords {
    param([object[]]$Records)

    return @($Records | ForEach-Object {
        [ordered]@{
            name  = ConvertTo-StringValue (Get-PropertyValue $_ "name" "")
            count = ConvertTo-Int (Get-PropertyValue $_ "count" 0)
        }
    })
}

function ConvertTo-WorktreeSnapshot {
    param(
        [object]$Summary,
        [string]$Path
    )

    if ($null -eq $Summary) {
        return [ordered]@{
            exists = $false
            status = "missing"
            source = ConvertTo-SafeText (Get-RelativeRepoPath (Resolve-RepoPath $Path))
        }
    }
    [ordered]@{
        exists                               = $true
        source                               = ConvertTo-SafeText (Get-RelativeRepoPath (Resolve-RepoPath $Path))
        status                               = ConvertTo-StringValue (Get-PropertyValue $Summary "status" "unknown")
        total_count                          = ConvertTo-Int (Get-PropertyValue $Summary "total_count" 0)
        status_fingerprint                   = ConvertTo-StringValue (Get-PropertyValue $Summary "status_fingerprint" "")
        status_fingerprint_algorithm         = ConvertTo-StringValue (Get-PropertyValue $Summary "status_fingerprint_algorithm" "")
        worktree_state_fingerprint           = ConvertTo-StringValue (Get-PropertyValue $Summary "worktree_state_fingerprint" "")
        worktree_state_fingerprint_algorithm = ConvertTo-StringValue (Get-PropertyValue $Summary "worktree_state_fingerprint_algorithm" "")
        worktree_fingerprint                 = ConvertTo-StringValue (Get-PropertyValue $Summary "worktree_fingerprint" "")
        worktree_fingerprint_algorithm       = ConvertTo-StringValue (Get-PropertyValue $Summary "worktree_fingerprint_algorithm" "")
        review_group_count                   = @((Get-PropertyValue $Summary "review_groups" @())).Count
        area_counts                          = @(ConvertTo-CountRecords @((Get-PropertyValue $Summary "area_counts" @())))
        status_counts                        = @(ConvertTo-CountRecords @((Get-PropertyValue $Summary "status_counts" @())))
    }
}

function New-SnapshotReport {
    param(
        [string]$Status,
        [string]$FailureCategory,
        [System.Uri]$SnapshotUri,
        [object]$SessionSnapshot,
        [object]$WorktreeSnapshot,
        [string]$ErrorMessage = ""
    )

    $outputAbsolute = Resolve-RepoPath $OutputPath
    $effectiveSessionId = ConvertTo-SafeText $SessionId 120
    if ($null -ne $SessionSnapshot) {
        $session = Get-PropertyValue $SessionSnapshot "session" $null
        $snapshotSessionId = ConvertTo-StringValue (Get-PropertyValue $session "id" "")
        if (-not [string]::IsNullOrWhiteSpace($snapshotSessionId)) {
            $effectiveSessionId = $snapshotSessionId
        }
    }

    [ordered]@{
        schema_version   = 1
        generated_at     = Get-Date -Format "o"
        output_path      = ConvertTo-SafeText (Get-RelativeRepoPath $outputAbsolute)
        status           = $Status
        failure_category = $FailureCategory
        source           = [ordered]@{
            origin                = ConvertTo-SafeText (Get-SafeOrigin $SnapshotUri)
            path                  = "/api/session/snapshot"
            session_id            = $effectiveSessionId
            port_check_timeout_ms = $PortCheckTimeoutMilliseconds
        }
        session_snapshot = $SessionSnapshot
        worktree         = $WorktreeSnapshot
        revert           = [ordered]@{
            available   = $false
            destructive = $false
            next_action = "snapshot export is read-only; implement revert plan before any file restore"
        }
        error            = ConvertTo-SafeText $ErrorMessage
        sensitive_policy = [ordered]@{
            stores_secret_value = $false
            stores_full_output  = $false
            stores_diff_content = $false
            stores_file_content = $false
            stores_audit_input  = $false
            loopback_only       = $true
            output_git_ignored  = $true
            read_only           = $true
        }
    }
}

Push-Location $repoRoot
try {
    $outputAbsolute = Resolve-RepoPath $OutputPath
    $worktreeAbsolute = Resolve-RepoPath $WorktreeSummaryPath
    Assert-InRepo $outputAbsolute "OutputPath"
    Assert-InRepo $worktreeAbsolute "WorktreeSummaryPath"
    Assert-GitIgnored $outputAbsolute "OutputPath"
    Assert-GitIgnored $worktreeAbsolute "WorktreeSummaryPath"

    Invoke-WorktreeSummaryRefresh $WorktreeSummaryPath
    $worktreeSummary = $null
    if (Test-Path -LiteralPath $worktreeAbsolute -PathType Leaf) {
        $worktreeSummary = Read-JsonFile $worktreeAbsolute
    }
    $worktreeSnapshot = ConvertTo-WorktreeSnapshot $worktreeSummary $WorktreeSummaryPath

    $snapshotUri = Get-LoopbackUri $BaseUrl "/api/session/snapshot" $SessionId
    $sessionSnapshot = $null
    $status = "pass"
    $failureCategory = "none"
    $errorMessage = ""

    if (-not (Test-LoopbackPortOpen $snapshotUri $PortCheckTimeoutMilliseconds)) {
        $status = "skipped"
        $failureCategory = "server_unavailable"
        $errorMessage = "loopback port is not listening: $($snapshotUri.Host):$($snapshotUri.Port)"
    } else {
        try {
            $sessionSnapshot = Invoke-RestMethod -Method Get -Uri $snapshotUri.AbsoluteUri -TimeoutSec $TimeoutSeconds
            $snapshotStatus = ConvertTo-StringValue (Get-PropertyValue $sessionSnapshot "status" "pass")
            if ($snapshotStatus -ne "" -and $snapshotStatus -ne "pass") {
                $status = "review"
                $failureCategory = "session_snapshot_review"
            }
        } catch {
            $status = "skipped"
            $failureCategory = "server_unavailable"
            $errorMessage = [string]$_.Exception.Message
            $safeSnapshotUrl = (Get-SafeOrigin $snapshotUri) + "/api/session/snapshot"
            $errorMessage = $errorMessage -replace [System.Text.RegularExpressions.Regex]::Escape($snapshotUri.AbsoluteUri), $safeSnapshotUrl
        }
    }

    $report = New-SnapshotReport $status $failureCategory $snapshotUri $sessionSnapshot $worktreeSnapshot $errorMessage
    [System.IO.Directory]::CreateDirectory((Split-Path -Parent $outputAbsolute)) | Out-Null
    $jsonText = $report | ConvertTo-Json -Depth 12
    Write-Utf8TextFile $outputAbsolute $jsonText

    if ($Json) {
        $jsonText
    } else {
        $sessionDisplay = ConvertTo-StringValue (Get-PropertyValue (Get-PropertyValue $report "source" $null) "session_id" "")
        if ($sessionDisplay -eq "") {
            $sessionDisplay = "none"
        }
        Write-Host "session-snapshot:ok status=$status failure=$failureCategory session=$sessionDisplay worktree=$($worktreeSnapshot.status) output=$($report.output_path)"
    }
} finally {
    Pop-Location
}
