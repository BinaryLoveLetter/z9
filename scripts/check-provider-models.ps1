param(
    [string]$Provider = "deepseek",
    [string]$BaseUrl = "",
    [string]$EnvVar = "",
    [int]$TimeoutSeconds = 30,
    [int]$MaxModels = 200,
    [switch]$Json,
    [string]$OutputPath = ""
)

$ErrorActionPreference = "Stop"

$scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$repoRoot = Resolve-Path (Join-Path $scriptDir "..")

Add-Type -AssemblyName System.Net.Http

function ConvertTo-SafeText {
    param(
        [string]$Text,
        [int]$MaxLength = 240
    )

    if ([string]::IsNullOrWhiteSpace($Text)) {
        return ""
    }
    $safe = $Text
    $safe = $safe -replace '(?i)(api\s*key|api[_-]?key|token|bearer|password|secret)\s*[:=]\s*[^,\s;"]+', '$1=[redacted]'
    $safe = $safe -replace '(?i)bearer\s+[a-z0-9._~+/=-]+', 'Bearer [redacted]'
    $safe = $safe -replace '(?i)sk-[a-z0-9][a-z0-9_-]{7,}', 'sk-[redacted]'
    $safe = $safe -replace '(?i)tp-[a-z0-9][a-z0-9_-]{7,}', 'tp-[redacted]'
    $safe = $safe -replace '(?i)github_pat_[a-z0-9_]{8,}', 'github_pat_[redacted]'
    $safe = $safe -replace '(?i)gh[pousr]_[a-z0-9_]{8,}', 'gh[redacted]'
    $safe = $safe -replace '(?i)ya29\.[a-z0-9._-]+', 'ya29.[redacted]'
    $safe = $safe -replace '(?i)xox[baprs]-[a-z0-9-]+', 'xox[redacted]'
    if ($MaxLength -gt 0 -and $safe.Length -gt $MaxLength) {
        return $safe.Substring(0, $MaxLength) + "..."
    }
    return $safe
}

function New-Check {
    param(
        [string]$Id,
        [string]$Status,
        [string]$Message,
        [string]$Detail = ""
    )

    [pscustomobject]@{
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

function Test-PathInsideRepo {
    param([string]$Path)

    $trimChars = [char[]]"\/"
    $root = [System.IO.Path]::GetFullPath($repoRoot.Path).TrimEnd($trimChars)
    $target = [System.IO.Path]::GetFullPath($Path).TrimEnd($trimChars)
    return $target.Equals($root, [System.StringComparison]::OrdinalIgnoreCase) -or
        $target.StartsWith($root + [System.IO.Path]::DirectorySeparatorChar, [System.StringComparison]::OrdinalIgnoreCase)
}

function Get-RelativeRepoPath {
    param([string]$Path)

    $trimChars = [char[]]"\/"
    $rootUri = [System.Uri](([System.IO.Path]::GetFullPath($repoRoot.Path).TrimEnd($trimChars) + [System.IO.Path]::DirectorySeparatorChar))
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
        throw "OutputPath inside repository must be ignored by git: $(ConvertTo-SafeText $relativePath)"
    }
}

function Get-EnvValue {
    param([string]$Name)

    if ([string]::IsNullOrWhiteSpace($Name)) {
        return ""
    }
    $value = [System.Environment]::GetEnvironmentVariable($Name, "Process")
    if ([string]::IsNullOrWhiteSpace($value)) {
        $value = [System.Environment]::GetEnvironmentVariable($Name, "User")
    }
    if ([string]::IsNullOrWhiteSpace($value)) {
        $value = [System.Environment]::GetEnvironmentVariable($Name, "Machine")
    }
    return $value
}

function Get-ProviderDefaults {
    param([string]$Name)

    switch ($Name.ToLowerInvariant()) {
        "openai" {
            return [pscustomobject]@{
                provider = "openai"
                env_var  = "OPENAI_API_KEY"
                base_url = "https://api.openai.com/v1"
            }
        }
        "deepseek" {
            return [pscustomobject]@{
                provider = "deepseek"
                env_var  = "DEEPSEEK_API_KEY"
                base_url = "https://api.deepseek.com"
            }
        }
        "mimo" {
            return [pscustomobject]@{
                provider = "mimo"
                env_var  = "MIMO_API_KEY"
                base_url = "https://token-plan-cn.xiaomimimo.com/v1"
            }
        }
        "minimax" {
            return [pscustomobject]@{
                provider = "minimax"
                env_var  = "MINIMAX_API_KEY"
                base_url = "https://api.minimaxi.com/v1"
            }
        }
        "openrouter" {
            return [pscustomobject]@{
                provider = "openrouter"
                env_var  = "OPENROUTER_API_KEY"
                base_url = "https://openrouter.ai/api/v1"
            }
        }
        "groq" {
            return [pscustomobject]@{
                provider = "groq"
                env_var  = "GROQ_API_KEY"
                base_url = "https://api.groq.com/openai/v1"
            }
        }
        "xai" {
            return [pscustomobject]@{
                provider = "xai"
                env_var  = "XAI_API_KEY"
                base_url = "https://api.x.ai/v1"
            }
        }
        "azure" {
            return [pscustomobject]@{
                provider = "azure"
                env_var  = "AZURE_OPENAI_API_KEY"
                base_url = ""
            }
        }
        "local" {
            return [pscustomobject]@{
                provider = "local"
                env_var  = ""
                base_url = ""
            }
        }
        "ollama" {
            return [pscustomobject]@{
                provider = "ollama"
                env_var  = ""
                base_url = "http://localhost:11434/v1"
            }
        }
        default {
            return [pscustomobject]@{
                provider = $Name
                env_var  = "OPENAI_API_KEY"
                base_url = ""
            }
        }
    }
}

function ConvertTo-SafeUrl {
    param([string]$Url)

    if ([string]::IsNullOrWhiteSpace($Url)) {
        return ""
    }
    try {
        $builder = [System.UriBuilder]::new($Url)
        $builder.UserName = ""
        $builder.Password = ""
        $builder.Query = ""
        $builder.Fragment = ""
        return ConvertTo-SafeText ($builder.Uri.AbsoluteUri.TrimEnd("/")) 360
    } catch {
        return ConvertTo-SafeText $Url 360
    }
}

function Join-ModelsEndpoint {
    param([string]$Url)

    $trimmed = $Url.TrimEnd("/")
    if ($trimmed -match "/models$") {
        return $trimmed
    }
    return $trimmed + "/models"
}

function Get-ProviderErrorText {
    param(
        [object]$ResponseJson,
        [string]$RawBody
    )

    if ($null -ne $ResponseJson -and $null -ne $ResponseJson.error) {
        if ($null -ne $ResponseJson.error.message) {
            return [string]$ResponseJson.error.message
        }
        return ($ResponseJson.error | ConvertTo-Json -Depth 4)
    }
    return $RawBody
}

function Get-ModelIds {
    param([object]$ResponseJson)

    $set = [System.Collections.Generic.HashSet[string]]::new([System.StringComparer]::Ordinal)
    if ($null -ne $ResponseJson -and $null -ne $ResponseJson.data) {
        foreach ($item in @($ResponseJson.data)) {
            if ($null -ne $item.id) {
                $modelId = ConvertTo-SafeText ([string]$item.id).Trim() 240
                if (-not [string]::IsNullOrWhiteSpace($modelId)) {
                    [void]$set.Add($modelId)
                }
            }
        }
    }
    if ($null -ne $ResponseJson -and $null -ne $ResponseJson.models) {
        foreach ($item in @($ResponseJson.models)) {
            $modelId = ConvertTo-SafeText ([string]$item).Trim() 240
            if (-not [string]::IsNullOrWhiteSpace($modelId)) {
                [void]$set.Add($modelId)
            }
        }
    }
    return @($set) | Sort-Object | Select-Object -First ([Math]::Max(1, $MaxModels))
}

$defaults = Get-ProviderDefaults $Provider
$resolvedProvider = if ([string]::IsNullOrWhiteSpace($Provider)) { $defaults.provider } else { $Provider }
$resolvedEnvVar = if ([string]::IsNullOrWhiteSpace($EnvVar)) { $defaults.env_var } else { $EnvVar }
$resolvedBaseUrl = if ([string]::IsNullOrWhiteSpace($BaseUrl)) { $defaults.base_url } else { $BaseUrl }
$checks = [System.Collections.Generic.List[object]]::new()
$stopwatch = [System.Diagnostics.Stopwatch]::StartNew()
$target = $null

Push-Location $repoRoot
try {
    if ([string]::IsNullOrWhiteSpace($resolvedBaseUrl)) {
        Add-Check $checks "provider.base_url" "block" "base_url is required" "pass -BaseUrl for custom OpenAI-compatible endpoints"
    } else {
        Add-Check $checks "provider.base_url" "pass" "base_url resolved" (ConvertTo-SafeUrl $resolvedBaseUrl)
    }

    $apiKey = Get-EnvValue $resolvedEnvVar
    $hasCredential = -not [string]::IsNullOrWhiteSpace($apiKey)
    if ([string]::IsNullOrWhiteSpace($resolvedEnvVar)) {
        Add-Check $checks "provider.credential" "pass" "provider does not require a credential environment variable"
    } elseif ($hasCredential) {
        Add-Check $checks "provider.credential" "pass" "credential environment variable is present" $resolvedEnvVar
    } else {
        Add-Check $checks "provider.credential" "block" "credential environment variable is missing" $resolvedEnvVar
    }

    $statusCode = 0
    $statusDescription = ""
    $reason = "not_run"
    $errorPreview = ""
    $durationMs = 0
    $endpoint = ""
    $models = @()

    $blockBeforeNetwork = @($checks | Where-Object { $_.status -eq "block" }).Count -gt 0
    if (-not $blockBeforeNetwork) {
        $endpoint = Join-ModelsEndpoint $resolvedBaseUrl
        $client = [System.Net.Http.HttpClient]::new()
        $client.Timeout = [TimeSpan]::FromSeconds([Math]::Max(1, $TimeoutSeconds))
        try {
            $request = [System.Net.Http.HttpRequestMessage]::new([System.Net.Http.HttpMethod]::Get, $endpoint)
            if ($hasCredential) {
                [void]$request.Headers.TryAddWithoutValidation("Authorization", "Bearer $apiKey")
            }
            [void]$request.Headers.TryAddWithoutValidation("Accept", "application/json")

            $requestWatch = [System.Diagnostics.Stopwatch]::StartNew()
            $response = $client.SendAsync($request).GetAwaiter().GetResult()
            $requestWatch.Stop()
            $durationMs = [int64]$requestWatch.ElapsedMilliseconds
            $statusCode = [int]$response.StatusCode
            $statusDescription = [string]$response.ReasonPhrase
            $rawBody = $response.Content.ReadAsStringAsync().GetAwaiter().GetResult()
            $responseJson = $null
            if (-not [string]::IsNullOrWhiteSpace($rawBody)) {
                try {
                    $responseJson = $rawBody | ConvertFrom-Json -ErrorAction Stop
                } catch {
                    $responseJson = $null
                }
            }

            if ($response.IsSuccessStatusCode) {
                $models = @(Get-ModelIds $responseJson)
                if ($models.Count -eq 0) {
                    $reason = "empty_models"
                    Add-Check $checks "provider.models" "review" "provider returned success without model ids" "status=$statusCode duration_ms=$durationMs"
                } else {
                    $reason = "ok"
                    Add-Check $checks "provider.models" "pass" "provider model list succeeded" "status=$statusCode duration_ms=$durationMs count=$($models.Count)"
                }
            } elseif ($statusCode -eq 401 -or $statusCode -eq 403) {
                $reason = "auth_failed"
                $errorPreview = ConvertTo-SafeText (Get-ProviderErrorText $responseJson $rawBody) 240
                Add-Check $checks "provider.models" "block" "provider authentication failed" "status=$statusCode duration_ms=$durationMs"
            } elseif ($statusCode -eq 404) {
                $reason = "endpoint_not_found"
                $errorPreview = ConvertTo-SafeText (Get-ProviderErrorText $responseJson $rawBody) 240
                Add-Check $checks "provider.models" "review" "provider models endpoint was not found" "status=$statusCode duration_ms=$durationMs"
            } elseif ($statusCode -eq 429 -or $statusCode -ge 500) {
                $reason = "provider_unavailable"
                $errorPreview = ConvertTo-SafeText (Get-ProviderErrorText $responseJson $rawBody) 240
                Add-Check $checks "provider.models" "review" "provider returned a retryable or capacity-related status" "status=$statusCode duration_ms=$durationMs"
            } else {
                $reason = "provider_error"
                $errorPreview = ConvertTo-SafeText (Get-ProviderErrorText $responseJson $rawBody) 240
                Add-Check $checks "provider.models" "block" "provider returned an error status" "status=$statusCode duration_ms=$durationMs"
            }
        } catch {
            $durationMs = [int64]$stopwatch.ElapsedMilliseconds
            $reason = "network_error"
            $errorPreview = ConvertTo-SafeText $_.Exception.Message 240
            Add-Check $checks "provider.models" "review" "provider request failed before receiving a response" $errorPreview
        } finally {
            $client.Dispose()
        }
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
        reason         = $reason
        pass_count     = $passCount
        review_count   = $reviewCount
        block_count    = $blockCount
        checks         = @($checks)
        request        = [ordered]@{
            provider            = ConvertTo-SafeText $resolvedProvider
            env_var             = ConvertTo-SafeText $resolvedEnvVar
            credential_loaded   = [bool]$hasCredential
            base_url            = ConvertTo-SafeUrl $resolvedBaseUrl
            endpoint            = ConvertTo-SafeUrl $endpoint
            timeout_seconds     = [int]$TimeoutSeconds
            private_config_read = $false
        }
        http           = [ordered]@{
            status_code        = [int]$statusCode
            status_description = ConvertTo-SafeText $statusDescription
            duration_ms        = [int64]$durationMs
        }
        response       = [ordered]@{
            model_count   = [int]$models.Count
            models        = @($models)
            error_preview = ConvertTo-SafeText $errorPreview
        }
        sensitive_policy = [ordered]@{
            stores_secret_value           = $false
            stores_full_response          = $false
            reads_private_config_content  = $false
            performs_network_request      = -not $blockBeforeNetwork
            output_git_ignored            = $outputGitIgnored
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
            Write-Host ("provider-models:report " + (ConvertTo-SafeText (Get-RelativeRepoPath $target)))
        } else {
            $jsonText
        }
    } else {
        Write-Host "provider-models:$status reason=$reason pass=$passCount review=$reviewCount block=$blockCount"
        Write-Host "provider=$resolvedProvider env_var=$resolvedEnvVar credential_loaded=$hasCredential"
        Write-Host "base_url=$(ConvertTo-SafeUrl $resolvedBaseUrl)"
        foreach ($check in $checks) {
            $detail = if ([string]::IsNullOrWhiteSpace($check.detail)) { "" } else { " - $($check.detail)" }
            Write-Host "[$($check.status)] $($check.id): $($check.message)$detail"
        }
        if ($models.Count -gt 0) {
            Write-Host "models_count=$($models.Count)"
            $models | Select-Object -First 40 | ForEach-Object { Write-Host " - $_" }
            if ($models.Count -gt 40) {
                Write-Host " - ..."
            }
        }
        if (-not [string]::IsNullOrWhiteSpace($errorPreview)) {
            Write-Host "error_preview=$errorPreview"
        }
    }

    if ($blockCount -gt 0) {
        exit 1
    }
} finally {
    Pop-Location
}
