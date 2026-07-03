[CmdletBinding(PositionalBinding = $false)]
param(
    [string]$BaseUrl = "http://127.0.0.1:9876",
    [string]$SessionId = "",
    [string]$OutputPath = ".alaric/acp/capabilities-draft.json",
    [ValidateRange(1, 60)]
    [int]$TimeoutSeconds = 5,
    [ValidateRange(50, 5000)]
    [int]$PortCheckTimeoutMilliseconds = 250,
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
        throw "$Name must be ignored by git before writing ACP capability drafts: $(ConvertTo-SafeText $relative)"
    }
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
        # Fall through to a bounded connect probe.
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

function New-StatusMapping {
    param([object]$Status)

    if ($null -eq $Status) {
        return [ordered]@{
            available = $false
        }
    }

    $mcp = Get-PropertyValue $Status "mcp" $null
    $lsp = Get-PropertyValue $Status "lsp" $null
    $sandbox = Get-PropertyValue $Status "sandbox" $null
    $desktop = Get-PropertyValue $Status "desktop" $null
    $vision = Get-PropertyValue $Status "vision" $null
    $recovery = Get-PropertyValue $Status "recovery_summary" $null
    $agentReviews = Get-PropertyValue $Status "agent_reviews" $null

    [ordered]@{
        available                  = $true
        provider                   = ConvertTo-StringValue (Get-PropertyValue $Status "provider" "")
        model                      = ConvertTo-StringValue (Get-PropertyValue $Status "model" "")
        working_dir_available      = -not [string]::IsNullOrWhiteSpace([string](Get-PropertyValue $Status "working_dir" ""))
        permission_mode            = ConvertTo-StringValue (Get-PropertyValue $Status "permission_mode" "")
        sandbox_level              = ConvertTo-StringValue (Get-PropertyValue $Status "sandbox_level" "")
        commands_count             = @((Get-PropertyValue $Status "commands" @())).Count
        goals_count                = @((Get-PropertyValue $Status "goals" @())).Count
        mcp_configured             = ConvertTo-Int (Get-PropertyValue $mcp "configured" 0)
        lsp_active_servers         = ConvertTo-Int (Get-PropertyValue $lsp "active_servers" 0)
        sandbox_driver             = ConvertTo-StringValue (Get-PropertyValue $sandbox "driver" "")
        desktop_available          = [bool](Get-PropertyValue $desktop "available" $false)
        vision_available           = [bool](Get-PropertyValue $vision "enabled" $false)
        latest_recovery_session_id = ConvertTo-StringValue (Get-PropertyValue (Get-PropertyValue $recovery "latest_session" $null) "id" "")
        agent_review_pending_count = ConvertTo-Int (Get-PropertyValue $agentReviews "pending_count" 0)
    }
}

function New-SnapshotMapping {
    param([object]$Snapshot)

    if ($null -eq $Snapshot) {
        return [ordered]@{
            available        = $false
            read_only        = $true
            revert_available = $false
        }
    }

    $session = Get-PropertyValue $Snapshot "session" $null
    $latestEvent = Get-PropertyValue $Snapshot "latest_event" $null
    $audit = Get-PropertyValue $Snapshot "permission_audit" $null
    $policy = Get-PropertyValue $Snapshot "sensitive_policy" $null

    [ordered]@{
        available              = $true
        session_id             = ConvertTo-StringValue (Get-PropertyValue $session "id" "")
        message_count          = ConvertTo-Int (Get-PropertyValue $session "message_count" 0)
        latest_event_type      = ConvertTo-StringValue (Get-PropertyValue $latestEvent "type" "")
        latest_event_key_count = ConvertTo-Int (Get-PropertyValue $latestEvent "data_key_count" 0)
        permission_audit_count = ConvertTo-Int (Get-PropertyValue $audit "count" 0)
        goals_count            = @((Get-PropertyValue $Snapshot "goals" @())).Count
        read_only              = [bool](Get-PropertyValue $policy "read_only" $true)
        stores_event_data      = [bool](Get-PropertyValue $policy "stores_event_data" $false)
        stores_audit_input     = [bool](Get-PropertyValue $policy "stores_audit_input" $false)
        revert_available       = $false
    }
}

function New-AcpDraft {
    param(
        [object]$Status,
        [object]$Snapshot
    )

    [ordered]@{
        protocolVersion   = 1
        compliantAgent    = $false
        complianceReason  = "draft only; ACP baseline JSON-RPC methods are not implemented"
        agentCapabilities = [ordered]@{
            _meta = [ordered]@{
                "alaric.local" = [ordered]@{
                    mode                    = "read_only_draft"
                    statusEndpoint          = "/api/status"
                    sessionSnapshotEndpoint = "/api/session/snapshot"
                    revertPlanAvailable     = $false
                    storesDiffContent       = $false
                    storesFileContent       = $false
                    storesAuditInput        = $false
                    remoteWrite             = $false
                    destructiveRestore      = $false
                }
            }
        }
        agentInfo         = [ordered]@{
            name    = "alaric"
            title   = "Alaric Local Assistant"
            version = "local"
        }
        authMethods       = @()
        baselineMethods   = [ordered]@{
            "session/new"    = $false
            "session/prompt" = $false
            "session/cancel" = $false
            "session/update" = $false
        }
        optionalMethods   = [ordered]@{
            "session/list"   = $false
            "session/load"   = $false
            "session/delete" = $false
            "terminal/*"     = $false
            "fs/write"       = $false
        }
        statusMapping     = New-StatusMapping $Status
        snapshotMapping   = New-SnapshotMapping $Snapshot
    }
}

function New-CapabilityReport {
    param(
        [string]$Status,
        [string]$FailureCategory,
        [System.Uri]$CapabilitiesUri,
        [System.Uri]$StatusUri,
        [System.Uri]$SnapshotUri,
        [object]$CapabilitiesResponse,
        [object]$StatusResponse,
        [object]$SnapshotResponse,
        [string]$ErrorMessage = ""
    )

    $outputAbsolute = Resolve-RepoPath $OutputPath
    $acpDraft = $null
    if ($null -ne $CapabilitiesResponse) {
        $acpDraft = Get-PropertyValue $CapabilitiesResponse "acp" $null
    }
    if ($null -eq $acpDraft) {
        $acpDraft = New-AcpDraft $StatusResponse $SnapshotResponse
    }
    [ordered]@{
        schema_version   = 1
        generated_at     = Get-Date -Format "o"
        output_path      = ConvertTo-SafeText (Get-RelativeRepoPath $outputAbsolute)
        status           = $Status
        failure_category = $FailureCategory
        source           = [ordered]@{
            origin                = ConvertTo-SafeText (Get-SafeOrigin $StatusUri)
            capabilities_path     = "/api/acp/capabilities"
            status_path           = "/api/status"
            session_snapshot_path = "/api/session/snapshot"
            session_id            = ConvertTo-SafeText $SessionId 120
            port_check_timeout_ms = $PortCheckTimeoutMilliseconds
        }
        acp              = $acpDraft
        error            = ConvertTo-SafeText $ErrorMessage
        sensitive_policy = [ordered]@{
            stores_secret_value = $false
            stores_full_status  = $false
            stores_full_snapshot = $false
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
    Assert-InRepo $outputAbsolute "OutputPath"
    Assert-GitIgnored $outputAbsolute "OutputPath"

    $statusUri = Get-LoopbackUri $BaseUrl "/api/status" ""
    $snapshotUri = Get-LoopbackUri $BaseUrl "/api/session/snapshot" $SessionId
    $capabilitiesUri = Get-LoopbackUri $BaseUrl "/api/acp/capabilities" $SessionId
    $capabilitiesResponse = $null
    $statusResponse = $null
    $snapshotResponse = $null
    $status = "pass"
    $failureCategory = "none"
    $errorMessage = ""

    if (-not (Test-LoopbackPortOpen $statusUri $PortCheckTimeoutMilliseconds)) {
        $status = "skipped"
        $failureCategory = "server_unavailable"
        $errorMessage = "loopback port is not listening: $($statusUri.Host):$($statusUri.Port)"
    } else {
        try {
            $capabilitiesResponse = Invoke-RestMethod -Method Get -Uri $capabilitiesUri.AbsoluteUri -TimeoutSec $TimeoutSeconds
        } catch {
            # Older Web builds do not expose /api/acp/capabilities yet; keep the status/snapshot fallback.
            $capabilitiesResponse = $null
        }

        if ($null -eq $capabilitiesResponse) {
            try {
                $statusResponse = Invoke-RestMethod -Method Get -Uri $statusUri.AbsoluteUri -TimeoutSec $TimeoutSeconds
            } catch {
                $status = "skipped"
                $failureCategory = "server_unavailable"
                $errorMessage = [string]$_.Exception.Message
                $safeStatusUrl = (Get-SafeOrigin $statusUri) + "/api/status"
                $errorMessage = $errorMessage -replace [System.Text.RegularExpressions.Regex]::Escape($statusUri.AbsoluteUri), $safeStatusUrl
            }

            if ($statusResponse -ne $null) {
                try {
                    $snapshotResponse = Invoke-RestMethod -Method Get -Uri $snapshotUri.AbsoluteUri -TimeoutSec $TimeoutSeconds
                } catch {
                    # A workspace without a recoverable session can still export the read-only ACP draft.
                    $snapshotResponse = $null
                }
            }
        }
    }

    $report = New-CapabilityReport $status $failureCategory $capabilitiesUri $statusUri $snapshotUri $capabilitiesResponse $statusResponse $snapshotResponse $errorMessage
    [System.IO.Directory]::CreateDirectory((Split-Path -Parent $outputAbsolute)) | Out-Null
    $jsonText = $report | ConvertTo-Json -Depth 12
    Write-Utf8TextFile $outputAbsolute $jsonText

    if ($Json) {
        $jsonText
    } else {
        Write-Host "acp-readonly-capabilities:ok status=$status failure=$failureCategory compliant=$($report.acp.compliantAgent) output=$($report.output_path)"
    }
} finally {
    Pop-Location
}
