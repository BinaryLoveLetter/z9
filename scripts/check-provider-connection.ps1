param(
    [string]$Provider = "deepseek",
    [string]$BaseUrl = "",
    [string]$Model = "",
    [string]$EnvVar = "",
    [string]$Prompt = "Reply with OK only.",
    [string]$ExpectedText = "OK",
    [int]$TimeoutSeconds = 30,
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
                model    = "gpt-4o-mini"
            }
        }
        "deepseek" {
            return [pscustomobject]@{
                provider = "deepseek"
                env_var  = "DEEPSEEK_API_KEY"
                base_url = "https://api.deepseek.com"
                model    = "deepseek-v4-pro"
            }
        }
        "mimo" {
            return [pscustomobject]@{
                provider = "mimo"
                env_var  = "MIMO_API_KEY"
                base_url = "https://token-plan-cn.xiaomimimo.com/v1"
                model    = "mimo-v2.5-pro"
            }
        }
        "minimax" {
            return [pscustomobject]@{
                provider = "minimax"
                env_var  = "MINIMAX_API_KEY"
                base_url = "https://api.minimaxi.com/v1"
                model    = "minimax-m2.7"
            }
        }
        "openrouter" {
            return [pscustomobject]@{
                provider = "openrouter"
                env_var  = "OPENROUTER_API_KEY"
                base_url = "https://openrouter.ai/api/v1"
                model    = "openai/gpt-4o-mini"
            }
        }
        "groq" {
            return [pscustomobject]@{
                provider = "groq"
                env_var  = "GROQ_API_KEY"
                base_url = "https://api.groq.com/openai/v1"
                model    = "llama-3.3-70b-versatile"
            }
        }
        "xai" {
            return [pscustomobject]@{
                provider = "xai"
                env_var  = "XAI_API_KEY"
                base_url = "https://api.x.ai/v1"
                model    = "grok-2-latest"
            }
        }
        "azure" {
            return [pscustomobject]@{
                provider = "azure"
                env_var  = "AZURE_OPENAI_API_KEY"
                base_url = ""
                model    = ""
            }
        }
        "local" {
            return [pscustomobject]@{
                provider = "local"
                env_var  = ""
                base_url = ""
                model    = ""
            }
        }
        "ollama" {
            return [pscustomobject]@{
                provider = "ollama"
                env_var  = ""
                base_url = "http://localhost:11434/v1"
                model    = "deepseek-coder-v3"
            }
        }
        default {
            return [pscustomobject]@{
                provider = $Name
                env_var  = "OPENAI_API_KEY"
                base_url = ""
                model    = "gpt-4o-mini"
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

function Join-ChatCompletionsEndpoint {
    param([string]$Url)

    $trimmed = $Url.TrimEnd("/")
    if ($trimmed -match "/chat/completions$") {
        return $trimmed
    }
    return $trimmed + "/chat/completions"
}

function Get-AssistantText {
    param([object]$ResponseJson)

    if ($null -eq $ResponseJson -or $null -eq $ResponseJson.choices) {
        return ""
    }
    $choice = @($ResponseJson.choices | Select-Object -First 1)
    if ($choice.Count -eq 0 -or $null -eq $choice[0]) {
        return ""
    }
    $first = $choice[0]
    if ($null -ne $first.message -and $null -ne $first.message.content) {
        return [string]$first.message.content
    }
    if ($null -ne $first.text) {
        return [string]$first.text
    }
    if ($null -ne $first.delta -and $null -ne $first.delta.content) {
        return [string]$first.delta.content
    }
    return ""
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

$defaults = Get-ProviderDefaults $Provider
$resolvedProvider = if ([string]::IsNullOrWhiteSpace($Provider)) { $defaults.provider } else { $Provider }
$resolvedEnvVar = if ([string]::IsNullOrWhiteSpace($EnvVar)) { $defaults.env_var } else { $EnvVar }
$resolvedBaseUrl = if ([string]::IsNullOrWhiteSpace($BaseUrl)) { $defaults.base_url } else { $BaseUrl }
$resolvedModel = if ([string]::IsNullOrWhiteSpace($Model)) { $defaults.model } else { $Model }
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

    if ([string]::IsNullOrWhiteSpace($resolvedModel)) {
        Add-Check $checks "provider.model" "block" "model is required"
    } else {
        Add-Check $checks "provider.model" "pass" "model resolved" $resolvedModel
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
    $assistantPreview = ""
    $errorPreview = ""
    $expectedMatch = $false
    $durationMs = 0
    $endpoint = ""

    $blockBeforeNetwork = @($checks | Where-Object { $_.status -eq "block" }).Count -gt 0
    if (-not $blockBeforeNetwork) {
        $endpoint = Join-ChatCompletionsEndpoint $resolvedBaseUrl
        if ($resolvedProvider.Equals("mimo", [System.StringComparison]::OrdinalIgnoreCase)) {
            $body = [ordered]@{
                model                 = $resolvedModel
                messages              = @(@{ role = "user"; content = $Prompt })
                max_completion_tokens = 128
                thinking              = [ordered]@{ type = "disabled" }
                temperature           = 0
                stream                = $false
            }
        } else {
            $body = [ordered]@{
                model       = $resolvedModel
                messages    = @(@{ role = "user"; content = $Prompt })
                max_tokens  = 16
                temperature = 0
                stream      = $false
            }
        }
        $bodyJson = $body | ConvertTo-Json -Depth 6

        $client = [System.Net.Http.HttpClient]::new()
        $client.Timeout = [TimeSpan]::FromSeconds([Math]::Max(1, $TimeoutSeconds))
        try {
            $request = [System.Net.Http.HttpRequestMessage]::new([System.Net.Http.HttpMethod]::Post, $endpoint)
            $request.Content = [System.Net.Http.StringContent]::new($bodyJson, [System.Text.Encoding]::UTF8, "application/json")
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
                $assistantText = Get-AssistantText $responseJson
                $assistantPreview = ConvertTo-SafeText $assistantText 240
                if ([string]::IsNullOrWhiteSpace($assistantText)) {
                    $reason = "empty_response"
                    Add-Check $checks "provider.http" "review" "provider returned success without assistant content" "status=$statusCode duration_ms=$durationMs"
                } elseif (-not [string]::IsNullOrWhiteSpace($ExpectedText) -and $assistantText -notmatch [regex]::Escape($ExpectedText)) {
                    $reason = "expected_text_mismatch"
                    Add-Check $checks "provider.http" "review" "provider returned assistant content but expected text did not match" "status=$statusCode duration_ms=$durationMs"
                } else {
                    $reason = "ok"
                    $expectedMatch = $true
                    Add-Check $checks "provider.http" "pass" "provider chat completion succeeded" "status=$statusCode duration_ms=$durationMs"
                }
            } elseif ($statusCode -eq 401 -or $statusCode -eq 403) {
                $reason = "auth_failed"
                $errorPreview = ConvertTo-SafeText (Get-ProviderErrorText $responseJson $rawBody) 240
                Add-Check $checks "provider.http" "block" "provider authentication failed" "status=$statusCode duration_ms=$durationMs"
            } elseif ($statusCode -eq 404) {
                $reason = "endpoint_not_found"
                $errorPreview = ConvertTo-SafeText (Get-ProviderErrorText $responseJson $rawBody) 240
                Add-Check $checks "provider.http" "review" "provider endpoint or model was not found" "status=$statusCode duration_ms=$durationMs"
            } elseif ($statusCode -eq 429 -or $statusCode -ge 500) {
                $reason = "provider_unavailable"
                $errorPreview = ConvertTo-SafeText (Get-ProviderErrorText $responseJson $rawBody) 240
                Add-Check $checks "provider.http" "review" "provider returned a retryable or capacity-related status" "status=$statusCode duration_ms=$durationMs"
            } else {
                $reason = "provider_error"
                $errorPreview = ConvertTo-SafeText (Get-ProviderErrorText $responseJson $rawBody) 240
                Add-Check $checks "provider.http" "block" "provider returned an error status" "status=$statusCode duration_ms=$durationMs"
            }
        } catch {
            $durationMs = [int64]$stopwatch.ElapsedMilliseconds
            $reason = "network_error"
            $errorPreview = ConvertTo-SafeText $_.Exception.Message 240
            Add-Check $checks "provider.http" "review" "provider request failed before receiving a response" $errorPreview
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
            model               = ConvertTo-SafeText $resolvedModel
            timeout_seconds     = [int]$TimeoutSeconds
            expected_text       = ConvertTo-SafeText $ExpectedText
            private_config_read = $false
        }
        http           = [ordered]@{
            status_code        = [int]$statusCode
            status_description = ConvertTo-SafeText $statusDescription
            duration_ms        = [int64]$durationMs
        }
        response       = [ordered]@{
            assistant_preview = ConvertTo-SafeText $assistantPreview
            error_preview     = ConvertTo-SafeText $errorPreview
            expected_match    = [bool]$expectedMatch
        }
        sensitive_policy = [ordered]@{
            stores_secret_value           = $false
            stores_full_prompt            = $false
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
            Write-Host ("provider-connection:report " + (ConvertTo-SafeText (Get-RelativeRepoPath $target)))
        } else {
            $jsonText
        }
    } else {
        Write-Host "provider-connection:$status reason=$reason pass=$passCount review=$reviewCount block=$blockCount"
        Write-Host "provider=$resolvedProvider env_var=$resolvedEnvVar credential_loaded=$hasCredential"
        Write-Host "base_url=$(ConvertTo-SafeUrl $resolvedBaseUrl)"
        Write-Host "model=$resolvedModel"
        foreach ($check in $checks) {
            $detail = if ([string]::IsNullOrWhiteSpace($check.detail)) { "" } else { " - $($check.detail)" }
            Write-Host "[$($check.status)] $($check.id): $($check.message)$detail"
        }
        if (-not [string]::IsNullOrWhiteSpace($assistantPreview)) {
            Write-Host "assistant_preview=$assistantPreview"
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
