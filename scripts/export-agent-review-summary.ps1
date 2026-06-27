param(
    [string]$BaseUrl = "http://127.0.0.1:9876",
    [string]$SessionId = "",
    [string]$OutputPath = ".alaric/agent-reviews/latest.json",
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
        throw "$Name must be ignored by git before writing agent review summaries: $(ConvertTo-SafeText $relative)"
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

function ConvertTo-Bool {
    param([object]$Value)

    if ($null -eq $Value) {
        return $false
    }
    try {
        return [bool]$Value
    } catch {
        return $false
    }
}

function Test-SensitiveRelativePath {
    param([string]$Path)

    if ([string]::IsNullOrWhiteSpace($Path)) {
        return $false
    }
    $normalized = $Path.Replace("\", "/")
    return $normalized -match '(?i)(^|/)(\.env(\.|$)|credentials([^/]*\.json)?$|credentials(\.ya?ml)?$|secrets?\.ya?ml$|service-account[^/]*\.json$|id_rsa$|id_ed25519$|id_ecdsa$)|(?i)(api[_-]?key|secret|token|password)'
}

function ConvertTo-SafePathText {
    param([string]$Path)

    if ([string]::IsNullOrWhiteSpace($Path)) {
        return ""
    }
    $text = $Path.Replace("\", "/")
    return ConvertTo-SafeText $text 320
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

function ConvertTo-AgentReviewItem {
    param([object]$Item)

    $files = @()
    foreach ($file in @((Get-PropertyValue $Item "files" @()) | Select-Object -First 8)) {
        $safeFile = ConvertTo-SafePathText ([string]$file)
        if (-not [string]::IsNullOrWhiteSpace($safeFile) -and -not (Test-SensitiveRelativePath $safeFile)) {
            $files += $safeFile
        }
    }

    [ordered]@{
        session_id      = ConvertTo-SafeText ([string](Get-PropertyValue $Item "session_id" "")) 120
        session_title   = ConvertTo-SafeText ([string](Get-PropertyValue $Item "session_title" "")) 160
        thread_id       = ConvertTo-SafeText ([string](Get-PropertyValue $Item "thread_id" "")) 120
        agent_name      = ConvertTo-SafeText ([string](Get-PropertyValue $Item "agent_name" "")) 120
        agent_role      = ConvertTo-SafeText ([string](Get-PropertyValue $Item "agent_role" "")) 120
        run_status      = ConvertTo-SafeText ([string](Get-PropertyValue $Item "run_status" "")) 80
        review_status   = ConvertTo-SafeText ([string](Get-PropertyValue $Item "review_status" "")) 80
        review_action   = ConvertTo-SafeText ([string](Get-PropertyValue $Item "review_action" "")) 120
        review_reason   = ConvertTo-SafeText ([string](Get-PropertyValue $Item "review_reason" "")) 220
        worktree        = ConvertTo-SafePathText ([string](Get-PropertyValue $Item "worktree" ""))
        worktree_exists = ConvertTo-Bool (Get-PropertyValue $Item "worktree_exists" $false)
        file_count      = ConvertTo-Int (Get-PropertyValue $Item "file_count" 0)
        files           = @($files)
        truncated_files = ConvertTo-Int (Get-PropertyValue $Item "truncated_files" 0)
        updated_at      = ConvertTo-Int (Get-PropertyValue $Item "updated_at" 0)
    }
}

function ConvertTo-AgentReviews {
    param([object]$AgentReviews)

    if ($null -eq $AgentReviews) {
        return New-EmptyAgentReviews "missing" "check_status_api"
    }

    $items = @()
    foreach ($item in @((Get-PropertyValue $AgentReviews "items" @()) | Select-Object -First 10)) {
        $items += ConvertTo-AgentReviewItem $item
    }

    [ordered]@{
        exists              = $true
        status              = ConvertTo-SafeText ([string](Get-PropertyValue $AgentReviews "status" "unknown")) 80
        next_action         = ConvertTo-SafeText ([string](Get-PropertyValue $AgentReviews "next_action" "none")) 120
        pending_count       = ConvertTo-Int (Get-PropertyValue $AgentReviews "pending_count" 0)
        ready_count         = ConvertTo-Int (Get-PropertyValue $AgentReviews "ready_count" 0)
        manual_review_count = ConvertTo-Int (Get-PropertyValue $AgentReviews "manual_review_count" 0)
        stale_count         = ConvertTo-Int (Get-PropertyValue $AgentReviews "stale_count" 0)
        resolved_count      = ConvertTo-Int (Get-PropertyValue $AgentReviews "resolved_count" 0)
        scanned_sessions    = ConvertTo-Int (Get-PropertyValue $AgentReviews "scanned_sessions" 0)
        scanned_artifacts   = ConvertTo-Int (Get-PropertyValue $AgentReviews "scanned_artifacts" 0)
        item_count          = @($items).Count
        items               = @($items)
    }
}

function New-Report {
    param(
        [string]$Status,
        [string]$FailureCategory,
        [System.Uri]$StatusUri,
        [object]$AgentReviews,
        [string]$ErrorMessage = ""
    )

    $outputAbsolute = Resolve-RepoPath $OutputPath
    $safeSessionId = ""
    if (-not [string]::IsNullOrWhiteSpace($SessionId)) {
        $safeSessionId = ConvertTo-SafeText $SessionId 120
    }

    [ordered]@{
        schema_version   = 1
        generated_at     = Get-Date -Format "o"
        output_path      = ConvertTo-SafeText (Get-RelativeRepoPath $outputAbsolute)
        status           = $Status
        failure_category = $FailureCategory
        source           = [ordered]@{
            origin     = ConvertTo-SafeText (Get-SafeOrigin $StatusUri)
            path       = "/api/status"
            session_id = $safeSessionId
            port_check_timeout_ms = $PortCheckTimeoutMilliseconds
        }
        agent_reviews    = $AgentReviews
        error            = ConvertTo-SafeText $ErrorMessage
        sensitive_policy = [ordered]@{
            stores_secret_value = $false
            stores_full_output  = $false
            stores_diff_content = $false
            stores_file_content = $false
            loopback_only       = $true
            output_git_ignored  = $true
        }
    }
}

Push-Location $repoRoot
try {
    $outputAbsolute = Resolve-RepoPath $OutputPath
    Assert-InRepo $outputAbsolute "OutputPath"
    Assert-GitIgnored $outputAbsolute "OutputPath"

    $statusUri = Get-LoopbackStatusUri $BaseUrl $SessionId
    $agentReviews = $null
    $status = "pass"
    $failureCategory = "none"
    $errorMessage = ""

    if (-not (Test-LoopbackPortOpen $statusUri $PortCheckTimeoutMilliseconds)) {
        $status = "skipped"
        $failureCategory = "server_unavailable"
        $errorMessage = "loopback port is not listening: $($statusUri.Host):$($statusUri.Port)"
        $agentReviews = New-EmptyAgentReviews "skipped" "start_local_web"
    } else {
        try {
            $response = Invoke-RestMethod -Method Get -Uri $statusUri.AbsoluteUri -TimeoutSec $TimeoutSeconds
            $agentReviews = ConvertTo-AgentReviews (Get-PropertyValue $response "agent_reviews" $null)
            if (-not [bool](Get-PropertyValue $agentReviews "exists" $false)) {
                $status = "review"
                $failureCategory = "agent_reviews_missing"
            } elseif ([int](Get-PropertyValue $agentReviews "pending_count" 0) -gt 0 -or [string](Get-PropertyValue $agentReviews "status" "") -eq "attention") {
                $status = "review"
                $failureCategory = "agent_review_pending"
            } elseif ([string](Get-PropertyValue $agentReviews "status" "") -eq "unavailable") {
                $status = "review"
                $failureCategory = "agent_reviews_unavailable"
            }
        } catch {
            $status = "skipped"
            $failureCategory = "server_unavailable"
            $errorMessage = [string]$_.Exception.Message
            $safeStatusUrl = (Get-SafeOrigin $statusUri) + "/api/status"
            $errorMessage = $errorMessage -replace [System.Text.RegularExpressions.Regex]::Escape($statusUri.AbsoluteUri), $safeStatusUrl
            $agentReviews = New-EmptyAgentReviews "skipped" "start_local_web"
        }
    }

    $report = New-Report $status $failureCategory $statusUri $agentReviews $errorMessage
    [System.IO.Directory]::CreateDirectory((Split-Path -Parent $outputAbsolute)) | Out-Null
    $jsonText = $report | ConvertTo-Json -Depth 10
    $jsonText | Set-Content -LiteralPath $outputAbsolute -Encoding UTF8

    if ($Json) {
        $jsonText
    } else {
        Write-Host "agent-review-summary:ok status=$status failure=$failureCategory pending=$($agentReviews.pending_count) output=$($report.output_path)"
    }
} finally {
    Pop-Location
}
