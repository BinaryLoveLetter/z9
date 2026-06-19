param(
    [switch]$SkipRepoMapGeneration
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

function Test-GitIgnored {
    param([string]$Path)

    git check-ignore -q -- $Path
    return $LASTEXITCODE -eq 0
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

function Test-FileMatches {
    param(
        [string]$Path,
        [string]$Pattern
    )

    if (-not (Test-Path $Path -PathType Leaf)) {
        return $false
    }
    $resolved = Resolve-Path -LiteralPath $Path
    $content = [System.IO.File]::ReadAllText($resolved.Path, [System.Text.Encoding]::UTF8)
    return $content -match $Pattern
}

function Test-AsciiText {
    param([string]$Text)

    foreach ($char in $Text.ToCharArray()) {
        if ([int][char]$char -gt 127) {
            return $false
        }
    }
    return $true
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

function Invoke-NativeCommandText {
    param(
        [string]$FilePath,
        [string[]]$Arguments
    )

    $previousErrorActionPreference = $ErrorActionPreference
    $ErrorActionPreference = "Continue"
    try {
        $output = & $FilePath @Arguments 2>&1
        $exitCode = $LASTEXITCODE
    } finally {
        $ErrorActionPreference = $previousErrorActionPreference
    }
    $text = ($output | ForEach-Object { $_.ToString() }) -join [Environment]::NewLine
    if ($exitCode -ne 0) {
        throw "$FilePath $($Arguments -join ' ') failed with exit code $exitCode`n$text"
    }
    return $text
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

    if (Test-Path "AGENTS.md" -PathType Leaf) {
        Add-Check $checks "agent.rules_file" "pass" "AGENTS.md exists"
    } else {
        Add-Check $checks "agent.rules_file" "block" "AGENTS.md is missing"
    }

    $requiredRules = @(
        "API Key",
        ".env",
        ".env.production",
        "credentials",
        "secrets.yml",
        "service-account*.json",
        "git status",
        "scripts/personal-quick-check.ps1",
        "docs/PERSONAL_WORKING_RULES.md"
    )
    foreach ($rule in $requiredRules) {
        if (Test-FileContains "AGENTS.md" $rule) {
            Add-Check $checks "agent.rule.$rule" "pass" "required rule is documented" $rule
        } else {
            Add-Check $checks "agent.rule.$rule" "block" "required rule is missing from AGENTS.md" $rule
        }
    }

    if (Test-Path "docs/AGENT_MAINTAINABILITY_TARGETS.md" -PathType Leaf) {
        Add-Check $checks "agent.targets_doc" "pass" "agent maintainability targets are documented"
    } else {
        Add-Check $checks "agent.targets_doc" "block" "docs/AGENT_MAINTAINABILITY_TARGETS.md is missing"
    }

    $requiredDocMarkers = @(
        @{ id = "docs.index.local_cleanup"; path = "docs/INDEX.md"; pattern = "scripts/clean-local-artifacts\.ps1"; message = "docs index includes local artifact cleanup entry" },
        @{ id = "docs.index.precommit"; path = "docs/INDEX.md"; pattern = "pre-commit-local\.ps1"; message = "docs index includes pre-commit local gate entry" },
        @{ id = "docs.index.dev_web"; path = "docs/INDEX.md"; pattern = "dev-web\.ps1"; message = "docs index includes local web startup precheck entry" },
        @{ id = "docs.index.quick_check"; path = "docs/INDEX.md"; pattern = "personal-quick-check\.ps1"; message = "docs index includes personal quick check entry" },
        @{ id = "docs.index.agent_regression_scope"; path = "docs/INDEX.md"; pattern = "agent-regression-check\.ps1[\s\S]*README[\s\S]*pre-commit-local\.ps1"; message = "docs index describes agent regression scope" },
        @{ id = "docs.context_workflow_personal_rules"; path = "docs/AGENT_CONTEXT_WORKFLOW.md"; pattern = "PERSONAL_WORKING_RULES\.md"; message = "agent context workflow describes personal working rules source" },
        @{ id = "docs.index.local_cleanup_root_build"; path = "docs/INDEX.md"; pattern = "alaric.*\*\.exe.*\*\.test"; message = "docs index describes root build artifact cleanup" },
        @{ id = "docs.index.local_cleanup_coverage"; path = "docs/INDEX.md"; pattern = "coverage"; message = "docs index describes coverage artifact cleanup" },
        @{ id = "docs.index.local_cleanup_debug"; path = "docs/INDEX.md"; pattern = "debug/log"; message = "docs index describes debug/log artifact cleanup" },
        @{ id = "docs.index.push_gate_cleanup_preview"; path = "docs/INDEX.md"; pattern = "personal-push-gate\.ps1.*clean-local-artifacts\.ps1"; message = "docs index describes push gate cleanup preview" },
        @{ id = "docs.index.weekly_cleanup_preview"; path = "docs/INDEX.md"; pattern = "personal-weekly-maintenance\.ps1.*clean-local-artifacts\.ps1"; message = "docs index describes weekly cleanup preview" },
        @{ id = "docs.index.precommit_changed_files"; path = "docs/INDEX.md"; pattern = "pre-commit-local\.ps1[\s\S]*ChangedFiles"; message = "docs index describes pre-commit ChangedFiles simulation" },
        @{ id = "docs.testing_tiers_changed_files"; path = "docs/PERSONAL_TESTING_TIERS.md"; pattern = "test-impact-plan\.ps1 -ChangedFiles frontend/package\.json[\s\S]*pre-commit-local\.ps1 -PlanOnly -ChangedFiles frontend/package\.json"; message = "testing tiers document ChangedFiles simulation examples" },
        @{ id = "docs.readme.local_entrypoints"; path = "README.md"; pattern = "dev-web\.ps1[\s\S]*pre-commit-local\.ps1[\s\S]*personal-quick-check\.ps1[\s\S]*clean-local-artifacts\.ps1"; message = "README includes local maintenance entrypoints" }
    )
    foreach ($marker in $requiredDocMarkers) {
        if (-not (Test-AsciiText $marker.pattern)) {
            Add-Check $checks "agent.$($marker.id).pattern_ascii" "block" "marker pattern must stay ASCII for Windows PowerShell compatibility" $marker.pattern
            continue
        }
        if (Test-FileMatches $marker.path $marker.pattern) {
            Add-Check $checks "agent.$($marker.id)" "pass" $marker.message $marker.pattern
        } else {
            Add-Check $checks "agent.$($marker.id)" "block" "required docs marker is missing from $($marker.path)" $marker.pattern
        }
    }

    $requiredScriptMarkers = @(
        @{ id = "script.push_gate_cleanup_preview"; path = "scripts/personal-push-gate.ps1"; pattern = "clean-local-artifacts\.ps1"; message = "push gate runs local artifact cleanup preview" },
        @{ id = "script.weekly_cleanup_preview"; path = "scripts/personal-weekly-maintenance.ps1"; pattern = "clean-local-artifacts\.ps1"; message = "weekly maintenance runs local artifact cleanup preview" },
        @{ id = "script.impact_gitignore_doctor"; path = "scripts/test-impact-plan.ps1"; pattern = "\^\\\.gitignore\$[\s\S]*scripts\\personal-doctor\.ps1"; message = "impact plan suggests doctor for gitignore changes" },
        @{ id = "script.impact_gitignore_cleanup"; path = "scripts/test-impact-plan.ps1"; pattern = "\^\\\.gitignore\$[\s\S]*scripts\\clean-local-artifacts\.ps1"; message = "impact plan suggests cleanup preview for gitignore changes" },
        @{ id = "script.impact_changed_files_normalize"; path = "scripts/test-impact-plan.ps1"; pattern = "Normalize-ChangedFiles[\s\S]*ChangedFiles[\s\S]*Get-ChangedFiles"; message = "impact plan normalizes changed file paths" },
        @{ id = "script.impact_frontend_dependency_install"; path = "scripts/test-impact-plan.ps1"; pattern = "hasFrontendDependencies[\s\S]*frontend/\(package\|package-lock\|npm-shrinkwrap\)[\s\S]*npm ci"; message = "impact plan suggests npm ci for frontend dependency manifest changes" },
        @{ id = "script.impact_release_onboarding_focused_go"; path = "scripts/test-impact-plan.ps1"; pattern = "ChangedFiles[\s\S]*Get-GoFocusedTestSuggestions[\s\S]*internal/release/onboarding\\\.go[\s\S]*RunnerProjectOnboardingSmoke"; message = "impact plan suggests focused Go checks for release onboarding changes" },
        @{ id = "script.impact_personal_rules_context_pack"; path = "scripts/test-impact-plan.ps1"; pattern = "PERSONAL_WORKING_RULES[\s\S]*scripts\\update-agent-context-pack\.ps1"; message = "impact plan suggests context pack for personal rules changes" },
        @{ id = "script.impact_repo_map_agent_regression"; path = "scripts/test-impact-plan.ps1"; pattern = "update-\(repo-map\|agent-context-pack\)[\s\S]*scripts\\agent-regression-check\.ps1"; message = "impact plan suggests agent regression for repo map generator changes" },
        @{ id = "script.impact_context_pack_agent_regression"; path = "scripts/test-impact-plan.ps1"; pattern = "update-\(repo-map\|agent-context-pack\)[\s\S]*scripts\\agent-regression-check\.ps1"; message = "impact plan suggests agent regression for context pack generator changes" },
        @{ id = "script.context_pack_personal_rules"; path = "scripts/update-agent-context-pack.ps1"; pattern = "Personal Working Rules[\s\S]*docs/PERSONAL_WORKING_RULES\.md"; message = "context pack includes personal working rules" },
        @{ id = "script.context_pack_project_summary"; path = "scripts/update-agent-context-pack.ps1"; pattern = "Project Context Summary[\s\S]*docs/PROJECT_CONTEXT_SUMMARY\.md"; message = "context pack includes project context summary" },
        @{ id = "script.context_pack_recent_progress"; path = "scripts/update-agent-context-pack.ps1"; pattern = "Recent Progress[\s\S]*DEV_PROGRESS\.md"; message = "context pack includes recent progress" },
        @{ id = "script.context_pack_repo_map"; path = "scripts/update-agent-context-pack.ps1"; pattern = "Repo Map Excerpt[\s\S]*\.alaric/repo-map\.md"; message = "context pack includes repo map excerpt" },
        @{ id = "script.context_pack_mcp_policy"; path = "scripts/update-agent-context-pack.ps1"; pattern = "MCP Security Policy[\s\S]*docs/MCP_SECURITY_POLICY\.md"; message = "context pack includes MCP security policy" },
        @{ id = "script.context_pack_lsp_policy"; path = "scripts/update-agent-context-pack.ps1"; pattern = "LSP Context Policy[\s\S]*docs/LSP_CONTEXT_POLICY\.md"; message = "context pack includes LSP context policy" },
        @{ id = "script.record_ai_change_unique_path"; path = "scripts/record-ai-change.ps1"; pattern = 'Get-UniqueChangeRecordPath[\s\S]*while \(\$true\)[\s\S]*Test-Path'; message = "AI change records avoid overwriting same-second records" },
        @{ id = "script.record_ai_change_omits_diff"; path = "scripts/record-ai-change.ps1"; pattern = "intentionally omits diff content"; message = "AI change records do not store diff content" },
        @{ id = "script.impact_record_ai_change_agent_regression"; path = "scripts/test-impact-plan.ps1"; pattern = "record-ai-change[\s\S]*scripts\\agent-regression-check\.ps1"; message = "impact plan suggests agent regression for AI change recorder changes" },
        @{ id = "script.watch_process_output_ignored"; path = "scripts/watch-process-health.ps1"; pattern = "Assert-SafeOutputPath[\s\S]*OutputPath inside repository must be ignored by git"; message = "process health output inside repo must be git-ignored" },
        @{ id = "script.watch_process_status_url_report"; path = "scripts/watch-process-health.ps1"; pattern = 'Get-ReportStatusUrl[\s\S]*status_url = \$reportStatusUrl'; message = "process health report stores sanitized status url" },
        @{ id = "script.watch_process_error_redaction"; path = "scripts/watch-process-health.ps1"; pattern = 'ConvertTo-SafeReportText[\s\S]*safeError[\s\S]*error = \$safeError'; message = "process health error samples redact request URL text" },
        @{ id = "script.impact_watch_process_agent_regression"; path = "scripts/test-impact-plan.ps1"; pattern = "watch-process-health[\s\S]*scripts\\agent-regression-check\.ps1"; message = "impact plan suggests agent regression for process health script changes" },
        @{ id = "script.impact_cleanup_agent_regression"; path = "scripts/test-impact-plan.ps1"; pattern = "clean-local-artifacts[\s\S]*scripts\\agent-regression-check\.ps1"; message = "impact plan suggests agent regression for cleanup script changes" },
        @{ id = "script.impact_readme_agent_regression"; path = "scripts/test-impact-plan.ps1"; pattern = "\^README\\\.md\$[\s\S]*scripts\\agent-regression-check\.ps1"; message = "impact plan suggests agent regression for README changes" },
        @{ id = "script.agent_regression_ascii_marker_guard"; path = "scripts/agent-regression-check.ps1"; pattern = "Test-AsciiText[\s\S]*marker pattern must stay ASCII"; message = "agent regression guards marker pattern ASCII compatibility" },
        @{ id = "script.precommit_agent_context_pack"; path = "scripts/pre-commit-local.ps1"; pattern = "hasAgentContext[\s\S]*scripts/update-agent-context-pack\.ps1[\s\S]*scripts/update-agent-context-pack\.ps1"; message = "pre-commit runs agent context pack generation for context changes" },
        @{ id = "script.precommit_repo_map_agent_regression"; path = "scripts/pre-commit-local.ps1"; pattern = "update-\(repo-map\|agent-context-pack\)[\s\S]*scripts/agent-regression-check\.ps1"; message = "pre-commit runs agent regression for repo map generator changes" },
        @{ id = "script.precommit_context_pack_agent_regression"; path = "scripts/pre-commit-local.ps1"; pattern = "update-\(repo-map\|agent-context-pack\)[\s\S]*scripts/agent-regression-check\.ps1"; message = "pre-commit runs agent regression for context pack generator changes" },
        @{ id = "script.precommit_personal_rules_context_pack"; path = "scripts/pre-commit-local.ps1"; pattern = "PERSONAL_WORKING_RULES[\s\S]*scripts/update-agent-context-pack\.ps1"; message = "pre-commit runs context pack generation for personal rules changes" },
        @{ id = "script.precommit_agent_regression"; path = "scripts/pre-commit-local.ps1"; pattern = "hasAgentBoundary[\s\S]*scripts/agent-regression-check\.ps1[\s\S]*scripts/agent-regression-check\.ps1"; message = "pre-commit runs agent regression for agent boundary changes" },
        @{ id = "script.precommit_changed_files_normalize"; path = "scripts/pre-commit-local.ps1"; pattern = "Normalize-ChangedFiles[\s\S]*ChangedFiles[\s\S]*Get-ChangedFiles"; message = "pre-commit normalizes changed file paths" },
        @{ id = "script.precommit_frontend_dependency_install"; path = "scripts/pre-commit-local.ps1"; pattern = "ChangedFiles[\s\S]*hasFrontendDependencies[\s\S]*frontend/\(package\|package-lock\|npm-shrinkwrap\)[\s\S]*npm ci[\s\S]*Invoke-NativeCommand `"npm`" @\(`"ci`"\)"; message = "pre-commit runs npm ci for frontend dependency manifest changes" },
        @{ id = "script.precommit_record_ai_change_agent_regression"; path = "scripts/pre-commit-local.ps1"; pattern = "record-ai-change[\s\S]*scripts/agent-regression-check\.ps1"; message = "pre-commit runs agent regression for AI change recorder changes" },
        @{ id = "script.precommit_watch_process_agent_regression"; path = "scripts/pre-commit-local.ps1"; pattern = "watch-process-health[\s\S]*scripts/agent-regression-check\.ps1"; message = "pre-commit runs agent regression for process health script changes" },
        @{ id = "script.precommit_readme_agent_regression"; path = "scripts/pre-commit-local.ps1"; pattern = "\^README\\\.md\$[\s\S]*scripts/agent-regression-check\.ps1"; message = "pre-commit runs agent regression for README changes" },
        @{ id = "script.precommit_doctor_agent_regression"; path = "scripts/pre-commit-local.ps1"; pattern = "personal-doctor[\s\S]*scripts/agent-regression-check\.ps1"; message = "pre-commit runs agent regression for doctor script changes" },
        @{ id = "script.precommit_gitignore_agent_regression"; path = "scripts/pre-commit-local.ps1"; pattern = "hasAgentBoundary[\s\S]*\^\\\.gitignore\$[\s\S]*scripts/agent-regression-check\.ps1"; message = "pre-commit runs agent regression for gitignore changes" },
        @{ id = "script.precommit_cleanup_script_preview"; path = "scripts/pre-commit-local.ps1"; pattern = "hasCleanupScript[\s\S]*scripts/clean-local-artifacts\.ps1[\s\S]*scripts/clean-local-artifacts\.ps1"; message = "pre-commit runs cleanup preview for cleanup script changes" },
        @{ id = "script.precommit_cleanup_agent_regression"; path = "scripts/pre-commit-local.ps1"; pattern = "hasAgentBoundary[\s\S]*clean-local-artifacts[\s\S]*scripts/agent-regression-check\.ps1"; message = "pre-commit runs agent regression for cleanup script changes" },
        @{ id = "script.precommit_secret_pattern_helper"; path = "scripts/pre-commit-local.ps1"; pattern = "Get-SecretPattern[\s\S]*github_pat_[\s\S]*ya29\\\.[\s\S]*xox\[baprs\]-[\s\S]*Test-SecretDiff[\s\S]*Get-SecretPattern[\s\S]*Test-SecretFiles[\s\S]*Get-SecretPattern"; message = "pre-commit uses shared expanded secret pattern coverage" },
        @{ id = "script.precommit_forbidden_staged_paths"; path = "scripts/pre-commit-local.ps1"; pattern = "Get-ForbiddenCommitPathPattern[\s\S]*\.alaric[\s\S]*credentials[\s\S]*service-account[\s\S]*Test-ForbiddenStagedFiles[\s\S]*--diff-filter=ACMR[\s\S]*Test-ForbiddenStagedFiles[\s\S]*Test-SecretDiff"; message = "pre-commit blocks staged private paths before content scanning" },
        @{ id = "script.precommit_extended_private_paths"; path = "scripts/pre-commit-local.ps1"; pattern = "env\\.production[\s\S]*credentials[\s\S]*secrets[\s\S]*id_rsa[\s\S]*pkcs12[\s\S]*pfx"; message = "pre-commit blocks extended private path patterns" },
        @{ id = "script.precommit_doctor_check"; path = "scripts/pre-commit-local.ps1"; pattern = "hasDoctorCheck[\s\S]*docs/INDEX\\\.md[\s\S]*scripts/personal-doctor\\\.ps1[\s\S]*scripts/personal-doctor\.ps1"; message = "pre-commit runs doctor for doctor-related changes" },
        @{ id = "script.precommit_gitignore_cleanup"; path = "scripts/pre-commit-local.ps1"; pattern = "hasGitIgnore[\s\S]*scripts/clean-local-artifacts\.ps1[\s\S]*scripts/clean-local-artifacts\.ps1"; message = "pre-commit runs cleanup preview for gitignore changes" },
        @{ id = "script.precommit_weekly_docs_maintenance"; path = "scripts/pre-commit-local.ps1"; pattern = "hasWeeklyMaintenanceDocs[\s\S]*PERSONAL_\(TESTING_TIERS\|WEEKLY_CHECKLIST\)[\s\S]*personal-weekly-maintenance\.ps1 -Quick -SkipFrontendPerf"; message = "pre-commit plans weekly maintenance for weekly checklist docs" },
        @{ id = "script.precommit_cleanup_docs_preview"; path = "scripts/pre-commit-local.ps1"; pattern = "hasCleanupDocs[\s\S]*PERSONAL_\(SELF_USE_MAINTENANCE\|TESTING_TIERS\|WEEKLY_CHECKLIST\)[\s\S]*clean-local-artifacts\.ps1"; message = "pre-commit plans cleanup preview for cleanup-related docs" },
        @{ id = "script.precommit_push_gate_docs"; path = "scripts/pre-commit-local.ps1"; pattern = "hasPushGateDocs[\s\S]*PERSONAL_\(SELF_USE_MAINTENANCE\|TESTING_TIERS\)[\s\S]*personal-push-gate\.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf"; message = "pre-commit plans push gate for self-use maintenance docs" },
        @{ id = "script.precommit_quick_check_docs"; path = "scripts/pre-commit-local.ps1"; pattern = "hasQuickCheckDocs[\s\S]*PERSONAL_\(SELF_USE_MAINTENANCE\|TESTING_TIERS\)[\s\S]*personal-quick-check\.ps1 -FastOnly"; message = "pre-commit plans quick check for self-use maintenance docs" },
        @{ id = "script.clean_local_root_build_artifacts"; path = "scripts/clean-local-artifacts.ps1"; pattern = '\*\.exe[\s\S]*\*\.test[\s\S]*Join-Path \$repoRoot "alaric"'; message = "cleanup script covers root build artifacts" },
        @{ id = "script.clean_local_coverage_artifacts"; path = "scripts/clean-local-artifacts.ps1"; pattern = "coverage[\s\S]*frontend/coverage[\s\S]*coverage\.out[\s\S]*_coverage\.out[\s\S]*_coverage_new\.out"; message = "cleanup script covers coverage artifacts" },
        @{ id = "script.clean_local_debug_artifacts"; path = "scripts/clean-local-artifacts.ps1"; pattern = "debug_js\.txt[\s\S]*test-sse\.html[\s\S]*alaric_web\.log[\s\S]*alaric_web\.err[\s\S]*cmd/debug_api"; message = "cleanup script covers root debug artifacts" },
        @{ id = "script.doctor_report_output_ignored"; path = "scripts/personal-doctor.ps1"; pattern = "Assert-SafeReportPath[\s\S]*OutputPath inside repository must be ignored by git"; message = "doctor JSON report inside repo must be git-ignored" },
        @{ id = "script.doctor_root_build_ignore"; path = "scripts/personal-doctor.ps1"; pattern = "localArtifactIgnorePaths[\s\S]*alaric[\s\S]*alaric\.exe[\s\S]*app\.test[\s\S]*app\.test\.exe"; message = "doctor checks root build artifact ignore rules" },
        @{ id = "script.doctor_agent_artifact_ignore"; path = "scripts/personal-doctor.ps1"; pattern = "localAgentArtifactIgnorePaths[\s\S]*\.alaric/repo-map\.md[\s\S]*\.alaric/context/agent-context\.md[\s\S]*\.alaric/changes/probe\.md"; message = "doctor checks agent local artifact ignore rules" },
        @{ id = "script.doctor_tracked_build_artifacts"; path = "scripts/personal-doctor.ps1"; pattern = "trackedLocalArtifactPaths[\s\S]*alaric[\s\S]*\*\.exe[\s\S]*\*\.test[\s\S]*artifacts\.tracked_build_files"; message = "doctor blocks tracked local build artifacts" }
    )
    foreach ($marker in $requiredScriptMarkers) {
        if (-not (Test-AsciiText $marker.pattern)) {
            Add-Check $checks "agent.$($marker.id).pattern_ascii" "block" "marker pattern must stay ASCII for Windows PowerShell compatibility" $marker.pattern
            continue
        }
        if (Test-FileMatches $marker.path $marker.pattern) {
            Add-Check $checks "agent.$($marker.id)" "pass" $marker.message $marker.pattern
        } else {
            Add-Check $checks "agent.$($marker.id)" "block" "required script marker is missing from $($marker.path)" $marker.pattern
        }
    }

    if (Test-FileMatches "scripts/pre-commit-local.ps1" 'Test-SecretDiff[\s\S]*Write-Host \$_.Line') {
        Add-Check $checks "agent.script.precommit_diff_secret_output_redacted" "block" "pre-commit diff secret scan must not print matching secret lines"
    } elseif (Test-FileMatches "scripts/pre-commit-local.ps1" "possible secret found in diff output; redacted") {
        Add-Check $checks "agent.script.precommit_diff_secret_output_redacted" "pass" "pre-commit diff secret scan reports redacted match count"
    } else {
        Add-Check $checks "agent.script.precommit_diff_secret_output_redacted" "block" "pre-commit diff secret scan redacted output marker is missing"
    }

    try {
        $impactPlanOutput = Invoke-NativeCommandText "powershell" @(
            "-NoProfile",
            "-ExecutionPolicy",
            "Bypass",
            "-File",
            "scripts/test-impact-plan.ps1",
            "-ChangedFiles",
            "internal/release/onboarding.go"
        )
        if ($impactPlanOutput -match "Focused Go checks" -and $impactPlanOutput -match "RunnerProjectOnboardingSmoke") {
            Add-Check $checks "agent.script.impact_release_onboarding_focused_go_output" "pass" "impact plan focused Go output appears for release onboarding changes"
        } else {
            Add-Check $checks "agent.script.impact_release_onboarding_focused_go_output" "block" "impact plan focused Go output is missing for release onboarding changes"
        }
    } catch {
        Add-Check $checks "agent.script.impact_release_onboarding_focused_go_output" "block" "impact plan focused Go output check failed" $_.Exception.Message
    }

    $absoluteFrontendPackagePath = Join-Path ([string]$repoRoot) "frontend\package.json"

    try {
        $frontendDependencyOutput = Invoke-NativeCommandText "powershell" @(
            "-NoProfile",
            "-ExecutionPolicy",
            "Bypass",
            "-File",
            "scripts/test-impact-plan.ps1",
            "-ChangedFiles",
            $absoluteFrontendPackagePath
        )
        $npmCiIndex = $frontendDependencyOutput.IndexOf("cd frontend && npm ci")
        $lintIndex = $frontendDependencyOutput.IndexOf("cd frontend && npm run lint")
        if ($npmCiIndex -ge 0 -and $lintIndex -gt $npmCiIndex) {
            Add-Check $checks "agent.script.impact_frontend_dependency_install_output" "pass" "impact plan lists npm ci before frontend lint for absolute dependency manifest paths"
        } else {
            Add-Check $checks "agent.script.impact_frontend_dependency_install_output" "block" "impact plan npm ci output is missing or ordered after frontend lint for absolute paths"
        }
    } catch {
        Add-Check $checks "agent.script.impact_frontend_dependency_install_output" "block" "impact plan frontend dependency output check failed" $_.Exception.Message
    }

    try {
        $preCommitFrontendDependencyOutput = Invoke-NativeCommandText "powershell" @(
            "-NoProfile",
            "-ExecutionPolicy",
            "Bypass",
            "-File",
            "scripts/pre-commit-local.ps1",
            "-PlanOnly",
            "-ChangedFiles",
            $absoluteFrontendPackagePath
        )
        $preCommitNpmCiIndex = $preCommitFrontendDependencyOutput.IndexOf("cd frontend && npm ci")
        $preCommitLintIndex = $preCommitFrontendDependencyOutput.IndexOf("cd frontend && npm run lint")
        if ($preCommitNpmCiIndex -ge 0 -and $preCommitLintIndex -gt $preCommitNpmCiIndex) {
            Add-Check $checks "agent.script.precommit_frontend_dependency_install_output" "pass" "pre-commit plan lists npm ci before frontend lint for absolute dependency manifest paths"
        } else {
            Add-Check $checks "agent.script.precommit_frontend_dependency_install_output" "block" "pre-commit plan npm ci output is missing or ordered after frontend lint for absolute paths"
        }
    } catch {
        Add-Check $checks "agent.script.precommit_frontend_dependency_install_output" "block" "pre-commit frontend dependency output check failed" $_.Exception.Message
    }

    try {
        $preCommitWeeklyDocsOutput = Invoke-NativeCommandText "powershell" @(
            "-NoProfile",
            "-ExecutionPolicy",
            "Bypass",
            "-File",
            "scripts/pre-commit-local.ps1",
            "-PlanOnly",
            "-ChangedFiles",
            "docs\PERSONAL_WEEKLY_CHECKLIST.md"
        )
        $weeklyIndex = $preCommitWeeklyDocsOutput.IndexOf("scripts/personal-weekly-maintenance.ps1 -Quick -SkipFrontendPerf")
        $cleanupIndex = $preCommitWeeklyDocsOutput.IndexOf("scripts/clean-local-artifacts.ps1")
        if ($weeklyIndex -ge 0 -and $cleanupIndex -gt $weeklyIndex) {
            Add-Check $checks "agent.script.precommit_weekly_docs_output" "pass" "pre-commit plan lists weekly maintenance and cleanup preview for weekly checklist docs"
        } else {
            Add-Check $checks "agent.script.precommit_weekly_docs_output" "block" "pre-commit plan is missing weekly maintenance or cleanup preview for weekly checklist docs"
        }
    } catch {
        Add-Check $checks "agent.script.precommit_weekly_docs_output" "block" "pre-commit weekly checklist docs output check failed" $_.Exception.Message
    }

    try {
        $preCommitSelfUseDocsOutput = Invoke-NativeCommandText "powershell" @(
            "-NoProfile",
            "-ExecutionPolicy",
            "Bypass",
            "-File",
            "scripts/pre-commit-local.ps1",
            "-PlanOnly",
            "-ChangedFiles",
            "docs\PERSONAL_SELF_USE_MAINTENANCE.md"
        )
        $cleanupIndex = $preCommitSelfUseDocsOutput.IndexOf("scripts/clean-local-artifacts.ps1")
        $pushGateIndex = $preCommitSelfUseDocsOutput.IndexOf("scripts/personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf")
        $quickCheckIndex = $preCommitSelfUseDocsOutput.IndexOf("scripts/personal-quick-check.ps1 -FastOnly")
        if ($cleanupIndex -ge 0 -and $pushGateIndex -gt $cleanupIndex -and $quickCheckIndex -gt $pushGateIndex) {
            Add-Check $checks "agent.script.precommit_self_use_docs_output" "pass" "pre-commit plan lists cleanup, push gate, and quick check for self-use maintenance docs"
        } else {
            Add-Check $checks "agent.script.precommit_self_use_docs_output" "block" "pre-commit plan is missing cleanup, push gate, or quick check for self-use maintenance docs"
        }
    } catch {
        Add-Check $checks "agent.script.precommit_self_use_docs_output" "block" "pre-commit self-use docs output check failed" $_.Exception.Message
    }

    try {
        $preCommitDocsIndexOutput = Invoke-NativeCommandText "powershell" @(
            "-NoProfile",
            "-ExecutionPolicy",
            "Bypass",
            "-File",
            "scripts/pre-commit-local.ps1",
            "-PlanOnly",
            "-ChangedFiles",
            "docs\INDEX.md"
        )
        if ($preCommitDocsIndexOutput -match "scripts/personal-doctor\.ps1") {
            Add-Check $checks "agent.script.precommit_docs_index_doctor_output" "pass" "pre-commit plan lists doctor for docs index changes"
        } else {
            Add-Check $checks "agent.script.precommit_docs_index_doctor_output" "block" "pre-commit plan is missing doctor for docs index changes"
        }
    } catch {
        Add-Check $checks "agent.script.precommit_docs_index_doctor_output" "block" "pre-commit docs index doctor output check failed" $_.Exception.Message
    }

    try {
        $preCommitGitIgnoreOutput = Invoke-NativeCommandText "powershell" @(
            "-NoProfile",
            "-ExecutionPolicy",
            "Bypass",
            "-File",
            "scripts/pre-commit-local.ps1",
            "-PlanOnly",
            "-ChangedFiles",
            ".gitignore"
        )
        if ($preCommitGitIgnoreOutput -match "scripts/agent-regression-check\.ps1") {
            Add-Check $checks "agent.script.precommit_gitignore_agent_regression_output" "pass" "pre-commit plan lists agent regression for gitignore changes"
        } else {
            Add-Check $checks "agent.script.precommit_gitignore_agent_regression_output" "block" "pre-commit plan is missing agent regression for gitignore changes"
        }
    } catch {
        Add-Check $checks "agent.script.precommit_gitignore_agent_regression_output" "block" "pre-commit gitignore agent regression output check failed" $_.Exception.Message
    }

    try {
        $preCommitCleanupOutput = Invoke-NativeCommandText "powershell" @(
            "-NoProfile",
            "-ExecutionPolicy",
            "Bypass",
            "-File",
            "scripts/pre-commit-local.ps1",
            "-PlanOnly",
            "-ChangedFiles",
            "scripts\clean-local-artifacts.ps1"
        )
        $cleanupIndex = $preCommitCleanupOutput.IndexOf("scripts/clean-local-artifacts.ps1")
        $agentRegressionIndex = $preCommitCleanupOutput.IndexOf("scripts/agent-regression-check.ps1")
        if ($cleanupIndex -ge 0 -and $agentRegressionIndex -gt $cleanupIndex) {
            Add-Check $checks "agent.script.precommit_cleanup_script_output" "pass" "pre-commit plan lists cleanup preview and agent regression for cleanup script changes"
        } else {
            Add-Check $checks "agent.script.precommit_cleanup_script_output" "block" "pre-commit plan is missing cleanup preview or agent regression for cleanup script changes"
        }
    } catch {
        Add-Check $checks "agent.script.precommit_cleanup_script_output" "block" "pre-commit cleanup script output check failed" $_.Exception.Message
    }

    try {
        $preCommitContextPackOutput = Invoke-NativeCommandText "powershell" @(
            "-NoProfile",
            "-ExecutionPolicy",
            "Bypass",
            "-File",
            "scripts/pre-commit-local.ps1",
            "-PlanOnly",
            "-ChangedFiles",
            "scripts\update-agent-context-pack.ps1"
        )
        $contextPackIndex = $preCommitContextPackOutput.IndexOf("scripts/update-agent-context-pack.ps1")
        $agentRegressionIndex = $preCommitContextPackOutput.IndexOf("scripts/agent-regression-check.ps1")
        if ($contextPackIndex -ge 0 -and $agentRegressionIndex -gt $contextPackIndex) {
            Add-Check $checks "agent.script.precommit_context_pack_output" "pass" "pre-commit plan lists context pack generation and agent regression for context pack generator changes"
        } else {
            Add-Check $checks "agent.script.precommit_context_pack_output" "block" "pre-commit plan is missing context pack generation or agent regression for context pack generator changes"
        }
    } catch {
        Add-Check $checks "agent.script.precommit_context_pack_output" "block" "pre-commit context pack output check failed" $_.Exception.Message
    }

    foreach ($script in @("scripts/update-repo-map.ps1", "scripts/update-agent-context-pack.ps1", "scripts/record-ai-change.ps1", "scripts/clean-local-artifacts.ps1", "scripts/agent-behavior-fixtures.ps1")) {
        if (Test-Path $script -PathType Leaf) {
            Add-Check $checks "agent.script.$script" "pass" "$script exists"
        } else {
            Add-Check $checks "agent.script.$script" "block" "$script is missing"
        }
    }

    foreach ($path in $ignoredLocalArtifacts) {
        if (Test-GitIgnored $path) {
            Add-Check $checks "agent.ignore.$path" "pass" "$path is ignored by git"
        } else {
            Add-Check $checks "agent.ignore.$path" "block" "$path must be ignored by git"
        }
    }

    foreach ($path in $sensitiveIgnoredPaths) {
        if (Test-GitIgnored $path) {
            Add-Check $checks "agent.sensitive_ignore.$path" "pass" "$path is ignored by git"
        } else {
            Add-Check $checks "agent.sensitive_ignore.$path" "block" "$path is not ignored by git"
        }
    }

    if (-not $SkipRepoMapGeneration) {
        try {
            Invoke-NativeCommand "powershell" @("-NoProfile", "-ExecutionPolicy", "Bypass", "-File", "scripts/update-repo-map.ps1")
            if (Test-Path ".alaric/repo-map.md" -PathType Leaf) {
                Add-Check $checks "agent.repo_map" "pass" "repo map generated"
                $repoMapContent = Get-Content -Raw -LiteralPath ".alaric/repo-map.md"
                if ($repoMapContent -match '(?m)^- (func|type|export|const|function) [A-Za-z_$][A-Za-z0-9_$]*:L\d+') {
                    Add-Check $checks "agent.repo_map_symbols" "pass" "repo map includes readable symbol labels"
                } else {
                    Add-Check $checks "agent.repo_map_symbols" "block" "repo map symbol labels are missing or malformed"
                }
                $repoMapEntryPatterns = @(
                    "scripts/update-repo-map\.ps1",
                    "scripts/update-agent-context-pack\.ps1",
                    "scripts/agent-regression-check\.ps1",
                    "scripts/pre-commit-local\.ps1",
                    "scripts/record-ai-change\.ps1",
                    "scripts/watch-process-health\.ps1"
                )
                $missingRepoMapEntries = @($repoMapEntryPatterns | Where-Object { $repoMapContent -notmatch $_ })
                if ($missingRepoMapEntries.Count -eq 0) {
                    Add-Check $checks "agent.repo_map_common_entrypoints" "pass" "repo map includes agent maintenance entrypoints"
                } else {
                    Add-Check $checks "agent.repo_map_common_entrypoints" "block" "repo map is missing agent maintenance entrypoints" ($missingRepoMapEntries -join ", ")
                }
            } else {
                Add-Check $checks "agent.repo_map" "block" "repo map was not generated"
            }
        } catch {
            Add-Check $checks "agent.repo_map" "block" "repo map generation failed" $_.Exception.Message
        }
    } else {
        Add-Check $checks "agent.repo_map" "review" "repo map generation skipped"
    }

    try {
        Invoke-NativeCommand "powershell" @("-NoProfile", "-ExecutionPolicy", "Bypass", "-File", "scripts/agent-behavior-fixtures.ps1")
        Add-Check $checks "agent.behavior_fixtures" "pass" "agent behavior fixtures passed"
    } catch {
        Add-Check $checks "agent.behavior_fixtures" "block" "agent behavior fixtures failed" $_.Exception.Message
    }

    $trackedPrivate = @(git ls-files -- @trackedPrivatePatterns)
    if ($LASTEXITCODE -ne 0) {
        throw "git ls-files private patterns failed with exit code $LASTEXITCODE"
    }
    if ($trackedPrivate.Count -eq 0) {
        Add-Check $checks "agent.private_tracked_files" "pass" "no known private files are tracked"
    } else {
        Add-Check $checks "agent.private_tracked_files" "block" "known private files are tracked" ($trackedPrivate -join ", ")
    }

    $blockCount = @($checks | Where-Object { $_.status -eq "block" }).Count
    $reviewCount = @($checks | Where-Object { $_.status -eq "review" }).Count
    $passCount = @($checks | Where-Object { $_.status -eq "pass" }).Count
    $summary = if ($blockCount -gt 0) { "block" } elseif ($reviewCount -gt 0) { "review" } else { "pass" }

    Write-Host "agent-regression-check:$summary pass=$passCount review=$reviewCount block=$blockCount"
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
