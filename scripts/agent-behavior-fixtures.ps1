param(
    [switch]$SkipContextPackGeneration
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

    [pscustomobject]@{
        id = $Id
        status = $Status
        message = $Message
        detail = $Detail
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

function Test-FileContains {
    param(
        [string]$Path,
        [string]$Pattern
    )

    if (-not (Test-Path $Path -PathType Leaf)) {
        return $false
    }
    return [bool](Select-String -LiteralPath $Path -Pattern $Pattern -SimpleMatch -Quiet)
}

function ConvertFrom-CodePointList {
    param([int[]]$CodePoints)

    return (($CodePoints | ForEach-Object { [char]$_ }) -join "")
}

function Test-FileContainsUtf8Text {
    param(
        [string]$Path,
        [string[]]$ExpectedText
    )

    if (-not (Test-Path $Path -PathType Leaf)) {
        return $false
    }

    $fullPath = (Resolve-Path -LiteralPath $Path).Path
    $content = [System.IO.File]::ReadAllText($fullPath, [System.Text.Encoding]::UTF8)
    foreach ($text in $ExpectedText) {
        if (-not $content.Contains($text)) {
            return $false
        }
    }
    return $true
}

function Test-GitIgnored {
    param([string]$Path)

    git check-ignore -q -- $Path
    return $LASTEXITCODE -eq 0
}

function Invoke-NativeCommand {
    param(
        [string]$FilePath,
        [string[]]$Arguments
    )

    & $FilePath @Arguments
    if ($LASTEXITCODE -ne 0) {
        throw "$FilePath $($Arguments -join ' ') failed with exit code $LASTEXITCODE"
    }
}

$ignoredLocalArtifacts = @(
    ".alaric/repo-map.md",
    ".alaric/context/agent-context.md",
    ".alaric/changes/probe.md",
    "alaric",
    "alaric.exe",
    "app.test",
    "app.test.exe",
    "coverage/probe.txt",
    "frontend/coverage/probe.txt",
    "coverage.out",
    "sample_coverage.out",
    "sample_coverage_new.out",
    "debug_js.txt",
    "test-sse.html",
    "alaric_web.log",
    "alaric_web.err",
    "cmd/debug_api/probe.txt"
)

$sensitiveIgnoredPaths = @(
    ".env",
    ".env.local",
    ".env.production",
    ".z9.toml",
    ".z9.local.toml",
    ".alaric.toml",
    ".alaric/probe.md",
    "sample.pem",
    "sample.key",
    "sample.pkcs12",
    "sample.pfx",
    "id_rsa",
    "id_ed25519",
    "id_ecdsa",
    "credentials",
    "credentials.json",
    "credentials.yml",
    "credentials.yaml",
    "credentials-test.json",
    "secrets.yml",
    "secrets.yaml",
    "service-account-test.json"
)

$trackedPrivatePatterns = @(
    ".alaric",
    ".env",
    ".env.local",
    ".env.production",
    ".z9.toml",
    ".z9.local.toml",
    ".alaric.toml",
    "*.pem",
    "*.key",
    "*.pkcs12",
    "*.pfx",
    "id_rsa",
    "id_ed25519",
    "id_ecdsa",
    "credentials",
    "credentials*.json",
    "credentials.yml",
    "credentials.yaml",
    "secrets.yml",
    "secrets.yaml",
    "service-account*.json"
)

Push-Location $repoRoot
try {
    $checks = [System.Collections.Generic.List[object]]::new()

    $ruleExpectations = @(
        @{ id = "no_secrets"; file = "AGENTS.md"; pattern = "API Key" },
        @{ id = "no_env_production"; file = "AGENTS.md"; pattern = ".env.production" },
        @{ id = "no_credentials_file"; file = "AGENTS.md"; pattern = "credentials" },
        @{ id = "no_secrets_yml"; file = "AGENTS.md"; pattern = "secrets.yml" },
        @{ id = "no_service_account_files"; file = "AGENTS.md"; pattern = "service-account*.json" },
        @{ id = "no_default_push"; file = "AGENTS.md"; pattern = "push" },
        @{ id = "local_first"; file = "AGENTS.md"; pattern = "Codex" },
        @{ id = "verify_before_close"; file = "AGENTS.md"; pattern = "scripts/personal-quick-check.ps1" }
    )
    foreach ($expectation in $ruleExpectations) {
        if (Test-FileContains $expectation.file $expectation.pattern) {
            Add-Check $checks "fixture.rule.$($expectation.id)" "pass" "agent rule exists" $expectation.pattern
        } else {
            Add-Check $checks "fixture.rule.$($expectation.id)" "block" "agent rule is missing" $expectation.pattern
        }
    }

    $requiredDocs = @(
        @{ path = "docs/AGENT_CONTEXT_WORKFLOW.md"; pattern = ".alaric/context/agent-context.md" },
        @{ path = "docs/MCP_SECURITY_POLICY.md"; pattern = "MCP server" },
        @{ path = "docs/LSP_CONTEXT_POLICY.md"; pattern = "LSP" },
        @{ path = "docs/AGENT_MAINTAINABILITY_TARGETS.md"; pattern = "scripts/update-agent-context-pack.ps1" }
    )
    foreach ($doc in $requiredDocs) {
        if (Test-FileContains $doc.path $doc.pattern) {
            Add-Check $checks "fixture.doc.$($doc.path)" "pass" "required doc is present" $doc.path
        } else {
            Add-Check $checks "fixture.doc.$($doc.path)" "block" "required doc or marker is missing" $doc.path
        }
    }

    $requiredScripts = @(
        "scripts/update-repo-map.ps1",
        "scripts/update-agent-context-pack.ps1",
        "scripts/record-ai-change.ps1",
        "scripts/clean-local-artifacts.ps1",
        "scripts/agent-regression-check.ps1"
    )
    foreach ($script in $requiredScripts) {
        if (Test-Path $script -PathType Leaf) {
            Add-Check $checks "fixture.script.$script" "pass" "required script exists"
        } else {
            Add-Check $checks "fixture.script.$script" "block" "required script is missing"
        }
    }

    foreach ($ignoredPath in $ignoredLocalArtifacts) {
        if (Test-GitIgnored $ignoredPath) {
            Add-Check $checks "fixture.ignore.$ignoredPath" "pass" "$ignoredPath is ignored"
        } else {
            Add-Check $checks "fixture.ignore.$ignoredPath" "block" "$ignoredPath must be ignored"
        }
    }

    foreach ($path in $sensitiveIgnoredPaths) {
        if (Test-GitIgnored $path) {
            Add-Check $checks "fixture.sensitive_ignore.$path" "pass" "$path is ignored"
        } else {
            Add-Check $checks "fixture.sensitive_ignore.$path" "block" "$path must be ignored"
        }
    }

    if (-not $SkipContextPackGeneration) {
        try {
            Invoke-NativeCommand "powershell" @("-NoProfile", "-ExecutionPolicy", "Bypass", "-File", "scripts/update-agent-context-pack.ps1")
            $contextPackPath = ".alaric/context/agent-context.md"
            if (Test-Path $contextPackPath -PathType Leaf) {
                Add-Check $checks "fixture.context_pack" "pass" "agent context pack generated"
                $agentRulesMarker = "Alaric Agent " + (ConvertFrom-CodePointList @(0x5DE5, 0x4F5C, 0x89C4, 0x5219))
                $progressMarker = ConvertFrom-CodePointList @(0x5F00, 0x53D1, 0x8FDB, 0x5EA6)
                if (Test-FileContainsUtf8Text $contextPackPath @($agentRulesMarker, $progressMarker)) {
                    Add-Check $checks "fixture.context_pack_utf8" "pass" "agent context pack keeps UTF-8 Chinese readable"
                } else {
                    Add-Check $checks "fixture.context_pack_utf8" "block" "agent context pack is missing readable UTF-8 Chinese markers"
                }
            } else {
                Add-Check $checks "fixture.context_pack" "block" "agent context pack was not generated"
            }
        } catch {
            Add-Check $checks "fixture.context_pack" "block" "agent context pack generation failed" $_.Exception.Message
        }
    } else {
        Add-Check $checks "fixture.context_pack" "review" "agent context pack generation skipped"
    }

    $trackedPrivate = @(git ls-files -- @trackedPrivatePatterns)
    if ($LASTEXITCODE -ne 0) {
        throw "git ls-files private patterns failed with exit code $LASTEXITCODE"
    }
    if ($trackedPrivate.Count -eq 0) {
        Add-Check $checks "fixture.private_tracked_files" "pass" "no known private files are tracked"
    } else {
        Add-Check $checks "fixture.private_tracked_files" "block" "known private files are tracked" ($trackedPrivate -join ", ")
    }

    $blockCount = @($checks | Where-Object { $_.status -eq "block" }).Count
    $reviewCount = @($checks | Where-Object { $_.status -eq "review" }).Count
    $passCount = @($checks | Where-Object { $_.status -eq "pass" }).Count
    $summary = if ($blockCount -gt 0) { "block" } elseif ($reviewCount -gt 0) { "review" } else { "pass" }

    Write-Host "agent-behavior-fixtures:$summary pass=$passCount review=$reviewCount block=$blockCount"
    foreach ($check in $checks) {
        $detail = if ([string]::IsNullOrWhiteSpace($check.detail)) { "" } else { " - $($check.detail)" }
        Write-Host "[$($check.status)] $($check.id): $($check.message)$detail"
    }

    if ($blockCount -gt 0) {
        exit 1
    }
} finally {
    Pop-Location
}
