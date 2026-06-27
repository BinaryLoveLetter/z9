param(
    [string]$InputPath = ".alaric/wake/latest.json",
    [switch]$Json
)

$ErrorActionPreference = "Stop"

$scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$repoRoot = Resolve-Path (Join-Path $scriptDir "..")

function Resolve-RepoPath {
    param([string]$Path)

    if ([System.IO.Path]::IsPathRooted($Path)) {
        return [System.IO.Path]::GetFullPath($Path)
    }
    return [System.IO.Path]::GetFullPath((Join-Path $repoRoot $Path))
}

function Get-RelativeRepoPath {
    param([string]$Path)

    $rootUri = [System.Uri](([System.IO.Path]::GetFullPath($repoRoot.Path).TrimEnd('\', '/') + [System.IO.Path]::DirectorySeparatorChar))
    $targetUri = [System.Uri]([System.IO.Path]::GetFullPath($Path))
    return [System.Uri]::UnescapeDataString($rootUri.MakeRelativeUri($targetUri).ToString()).Replace("\", "/")
}

function Assert-InRepo {
    param(
        [string]$Path,
        [string]$Name
    )

    $root = [System.IO.Path]::GetFullPath($repoRoot.Path).TrimEnd('\', '/')
    $target = [System.IO.Path]::GetFullPath($Path).TrimEnd('\', '/')
    if (-not ($target.Equals($root, [System.StringComparison]::OrdinalIgnoreCase) -or $target.StartsWith($root + [System.IO.Path]::DirectorySeparatorChar, [System.StringComparison]::OrdinalIgnoreCase))) {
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
        throw "$Name must be ignored by git before reading wake state: $(ConvertTo-SafeText $relative)"
    }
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
    $safe = $safe -replace '(\r\n|\n|\r)+', ' | '
    $safe = $safe -replace '[ \t]{2,}', ' '
    if ($safe.Length -gt 240) {
        return $safe.Substring(0, 240) + "..."
    }
    return $safe
}

function Format-SlowCheckDetail {
    param([string]$Detail)

    $safeDetail = ConvertTo-SafeText $Detail
    if ([string]::IsNullOrWhiteSpace($safeDetail)) {
        return ""
    }
    if ($safeDetail.Contains('[\s\S]') -or $safeDetail.StartsWith("(?s)", [System.StringComparison]::Ordinal)) {
        return ""
    }
    return $safeDetail
}

function Read-Utf8JsonFile {
    param([string]$Path)

    $jsonText = [System.IO.File]::ReadAllText($Path, [System.Text.Encoding]::UTF8)
    return $jsonText | ConvertFrom-Json
}

function Invoke-WithUtf8ConsoleOutput {
    param([scriptblock]$ScriptBlock)

    $previousConsoleOutputEncoding = [Console]::OutputEncoding
    $previousOutputEncoding = $OutputEncoding
    $utf8NoBom = New-Object System.Text.UTF8Encoding -ArgumentList $false
    try {
        [Console]::OutputEncoding = $utf8NoBom
        $OutputEncoding = $utf8NoBom
        & $ScriptBlock
    } finally {
        [Console]::OutputEncoding = $previousConsoleOutputEncoding
        $OutputEncoding = $previousOutputEncoding
    }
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

function ConvertTo-StepSummary {
    param([object]$Steps)

    if ($null -eq $Steps) {
        return @()
    }
    return @(@($Steps) | Where-Object { $null -ne $_ } | Select-Object -First 3 | ForEach-Object {
            [ordered]@{
                index            = [int](Get-PropertyValue $_ "index" 0)
                description      = ConvertTo-SafeText ([string](Get-PropertyValue $_ "description" ""))
                status           = [string](Get-PropertyValue $_ "status" "unknown")
                failure_category = [string](Get-PropertyValue $_ "failure_category" "unknown")
                exit_code        = Get-PropertyValue $_ "exit_code" $null
                duration_ms      = [int](Get-PropertyValue $_ "duration_ms" 0)
                error            = ConvertTo-SafeText ([string](Get-PropertyValue $_ "error" ""))
            }
        })
}

function ConvertTo-WorkflowDisplaySummary {
    param(
        [object]$Workflow,
        [bool]$DefaultExists,
        [string]$DefaultStatus,
        [string]$DefaultFailureCategory
    )

    $failedSteps = @(Get-PropertyValue $Workflow "failed_steps" @())
    $slowSteps = @(Get-PropertyValue $Workflow "slow_steps" @())
    return [ordered]@{
        exists           = [bool](Get-PropertyValue $Workflow "exists" $DefaultExists)
        workflow         = [string](Get-PropertyValue $Workflow "workflow" "")
        status           = [string](Get-PropertyValue $Workflow "status" $DefaultStatus)
        failure_category = [string](Get-PropertyValue $Workflow "failure_category" $DefaultFailureCategory)
        duration_ms      = [int](Get-PropertyValue $Workflow "duration_ms" 0)
        step_count       = [int](Get-PropertyValue $Workflow "step_count" 0)
        failed_steps     = @(ConvertTo-StepSummary $failedSteps)
        slow_steps       = @(ConvertTo-StepSummary $slowSteps)
    }
}

function ConvertTo-DoctorCheckSummary {
    param(
        [object]$Checks,
        [int]$Limit = 5
    )

    if ($null -eq $Checks) {
        return @()
    }
    return @(@($Checks) | Where-Object { $null -ne $_ } | Select-Object -First $Limit | ForEach-Object {
            [ordered]@{
                id          = [string](Get-PropertyValue $_ "id" "")
                status      = [string](Get-PropertyValue $_ "status" "unknown")
                message     = ConvertTo-SafeText ([string](Get-PropertyValue $_ "message" ""))
                detail      = ConvertTo-SafeText ([string](Get-PropertyValue $_ "detail" ""))
                duration_ms = [int64](Get-PropertyValue $_ "duration_ms" 0)
                elapsed_ms  = [int64](Get-PropertyValue $_ "elapsed_ms" 0)
            }
        })
}

function ConvertTo-PhaseTimingSummary {
    param([object]$PhaseTimings)

    if ($null -eq $PhaseTimings) {
        return @()
    }
    return @(@($PhaseTimings) | Where-Object { $null -ne $_ } | Select-Object -First 8 | ForEach-Object {
            [ordered]@{
                name        = ConvertTo-SafeText ([string](Get-PropertyValue $_ "name" ""))
                duration_ms = [int64](Get-PropertyValue $_ "duration_ms" 0)
                elapsed_ms  = [int64](Get-PropertyValue $_ "elapsed_ms" 0)
            }
        })
}

function ConvertTo-RaceRunSummary {
    param([object]$RaceRun)

    $existsDefault = $null -ne $RaceRun
    [ordered]@{
        exists             = [bool](Get-PropertyValue $RaceRun "exists" $existsDefault)
        executed           = [bool](Get-PropertyValue $RaceRun "executed" $false)
        status             = ConvertTo-SafeText ([string](Get-PropertyValue $RaceRun "status" "unknown"))
        exit_code          = Get-PropertyValue $RaceRun "exit_code" $null
        duration_ms        = [int64](Get-PropertyValue $RaceRun "duration_ms" 0)
        stores_full_output = [bool](Get-PropertyValue $RaceRun "stores_full_output" $false)
        packages           = @(@(Get-PropertyValue $RaceRun "packages" @()) | Select-Object -First 8 | ForEach-Object {
                ConvertTo-SafeText ([string]$_)
            })
        recorded_at        = ConvertTo-SafeText ([string](Get-PropertyValue $RaceRun "recorded_at" ""))
    }
}

function ConvertTo-DoctorHealthReportsSummary {
    param([object]$HealthReports)

    $reports = @(Get-PropertyValue $HealthReports "reports" @())
    [ordered]@{
        reuse_window_seconds = [int](Get-PropertyValue $HealthReports "reuse_window_seconds" 0)
        reports              = @($reports | Where-Object { $null -ne $_ } | Select-Object -First 5 | ForEach-Object {
                $raceRun = Get-PropertyValue $_ "race_run"
                $lastRaceRun = Get-PropertyValue $_ "last_race_run"
                [ordered]@{
                    name             = ConvertTo-SafeText ([string](Get-PropertyValue $_ "name" ""))
                    path             = ConvertTo-SafeText ([string](Get-PropertyValue $_ "path" ""))
                    status           = ConvertTo-SafeText ([string](Get-PropertyValue $_ "status" "unknown"))
                    source           = ConvertTo-SafeText ([string](Get-PropertyValue $_ "source" "unknown"))
                    age_seconds      = [int](Get-PropertyValue $_ "age_seconds" -1)
                    pass_count       = [int](Get-PropertyValue $_ "pass_count" 0)
                    review_count     = [int](Get-PropertyValue $_ "review_count" 0)
                    block_count      = [int](Get-PropertyValue $_ "block_count" 0)
                    failure_category = ConvertTo-SafeText ([string](Get-PropertyValue $_ "failure_category" "none"))
                    reason           = ConvertTo-SafeText ([string](Get-PropertyValue $_ "reason" ""))
                    hints            = @(@(Get-PropertyValue $_ "hints" @()) | Select-Object -First 5 | ForEach-Object {
                            ConvertTo-SafeText ([string]$_)
                        })
                    next_actions     = @(@(Get-PropertyValue $_ "next_actions" @()) | Select-Object -First 5 | ForEach-Object {
                            [ordered]@{
                                id       = ConvertTo-SafeText ([string](Get-PropertyValue $_ "id" ""))
                                priority = ConvertTo-SafeText ([string](Get-PropertyValue $_ "priority" ""))
                                reason   = ConvertTo-SafeText ([string](Get-PropertyValue $_ "reason" ""))
                                command  = ConvertTo-SafeText ([string](Get-PropertyValue $_ "command" ""))
                            }
                        })
                    race_run         = ConvertTo-RaceRunSummary $raceRun
                    last_race_run    = ConvertTo-RaceRunSummary $lastRaceRun
                }
            })
    }
}

function ConvertTo-CountSummary {
    param([object]$Counts)

    return @(@($Counts) | Where-Object { $null -ne $_ } | Select-Object -First 5 | ForEach-Object {
            [ordered]@{
                name  = [string](Get-PropertyValue $_ "name" "")
                count = [int](Get-PropertyValue $_ "count" 0)
            }
        })
}

function ConvertTo-DecisionCommandSummary {
    param([object]$Commands)

    return [ordered]@{
        needs_review = ConvertTo-SafeText ([string](Get-PropertyValue $Commands "needs_review" ""))
        defer        = ConvertTo-SafeText ([string](Get-PropertyValue $Commands "defer" ""))
        accept       = ConvertTo-SafeText ([string](Get-PropertyValue $Commands "accept" ""))
        discard      = ConvertTo-SafeText ([string](Get-PropertyValue $Commands "discard" ""))
        manual_merge = ConvertTo-SafeText ([string](Get-PropertyValue $Commands "manual_merge" ""))
    }
}

function ConvertTo-ReviewCoverageGroupSummary {
    param([object]$Group)

    if ($null -eq $Group) {
        return [ordered]@{ exists = $false }
    }
    return [ordered]@{
        exists             = [bool](Get-PropertyValue $Group "exists" $true)
        group_id           = ConvertTo-SafeText ([string](Get-PropertyValue $Group "group_id" ""))
        area               = ConvertTo-SafeText ([string](Get-PropertyValue $Group "area" ""))
        count              = [int](Get-PropertyValue $Group "count" 0)
        status             = [string](Get-PropertyValue $Group "status" "pending")
        decision           = [string](Get-PropertyValue $Group "decision" "pending")
        validation_status  = [string](Get-PropertyValue $Group "validation_status" "unknown")
        recorded_at        = [string](Get-PropertyValue $Group "recorded_at" "")
        group_fingerprint  = ConvertTo-SafeText ([string](Get-PropertyValue $Group "group_fingerprint" ""))
        diff_command       = ConvertTo-SafeText ([string](Get-PropertyValue $Group "diff_command" ""))
        validation_command = ConvertTo-SafeText ([string](Get-PropertyValue $Group "validation_command" ""))
        record_command     = ConvertTo-SafeText ([string](Get-PropertyValue $Group "record_command" ""))
    }
}

function ConvertTo-ChangeDisplaySummary {
    param([object]$Change)

    $validation = Get-PropertyValue $Change "validation"
    return [ordered]@{
        file                 = ConvertTo-SafeText ([string](Get-PropertyValue $Change "file" ""))
        created_at           = [string](Get-PropertyValue $Change "created_at" "")
        branch               = ConvertTo-SafeText ([string](Get-PropertyValue $Change "branch" ""))
        goal                 = ConvertTo-SafeText ([string](Get-PropertyValue $Change "goal" ""))
        changed_count        = [int](Get-PropertyValue $Change "changed_count" 0)
        changed_files_source = [string](Get-PropertyValue $Change "changed_files_source" "worktree")
        validation           = [ordered]@{
            status           = [string](Get-PropertyValue $validation "status" "unknown")
            failure_category = [string](Get-PropertyValue $validation "failure_category" "unknown")
        }
        tool_summary         = @(@(Get-PropertyValue $Change "tool_summary" @()) | Select-Object -First 3 | ForEach-Object {
                ConvertTo-SafeText ([string]$_)
            } | Where-Object { -not [string]::IsNullOrWhiteSpace($_) })
    }
}

function ConvertTo-WakeSummary {
    param([object]$Wake)

    $latest = Get-PropertyValue $Wake "latest_change"
    $latestValidation = Get-PropertyValue $latest "validation"
    $latestToolSummary = @(Get-PropertyValue $latest "tool_summary" @())
    $changes = Get-PropertyValue $Wake "changes"
    $worktree = Get-PropertyValue $Wake "worktree"
    $agentReviews = Get-PropertyValue $Wake "agent_reviews"
    $doctor = Get-PropertyValue $Wake "doctor"
    $workflow = Get-PropertyValue $Wake "workflow"
    $subjectWorkflow = Get-PropertyValue $Wake "subject_workflow"
    $regression = Get-PropertyValue $Wake "regression"
    $actions = @(Get-PropertyValue $Wake "recommended_actions" @())
    $findings = @(Get-PropertyValue $Wake "findings" @())
    $doctorSlowChecks = @(Get-PropertyValue $doctor "slow_checks" @())
    $doctorKeyChecks = @(Get-PropertyValue $doctor "key_checks" @())
    $doctorHealthReports = Get-PropertyValue $doctor "health_reports"
    $regressionSlowChecks = @(Get-PropertyValue $regression "slow_checks" @())
    $worktreeReviewPlan = Get-PropertyValue $worktree "review_plan"
    $worktreeReviewDecision = Get-PropertyValue $worktree "review_decision"
    $worktreeReviewDecisionHistory = Get-PropertyValue $worktree "review_decision_history"
    $worktreeReviewDecisionCoverage = Get-PropertyValue $worktree "review_decision_coverage"

    return [ordered]@{
        status              = [string](Get-PropertyValue $Wake "status" "unknown")
        failure_category    = [string](Get-PropertyValue $Wake "failure_category" "unknown")
        generated_at        = [string](Get-PropertyValue $Wake "generated_at" "")
        duration_ms         = [int64](Get-PropertyValue $Wake "duration_ms" 0)
        phase_timings       = @(ConvertTo-PhaseTimingSummary (Get-PropertyValue $Wake "phase_timings" @()))
        source_read_timings = @(ConvertTo-PhaseTimingSummary (Get-PropertyValue $Wake "source_read_timings" @()))
        summary_build_timings = @(ConvertTo-PhaseTimingSummary (Get-PropertyValue $Wake "summary_build_timings" @()))
        output_path         = [string](Get-PropertyValue $Wake "output_path" "")
        latest_change       = [ordered]@{
            file             = [string](Get-PropertyValue $latest "file" "")
            goal             = ConvertTo-SafeText ([string](Get-PropertyValue $latest "goal" ""))
            validation       = [ordered]@{
                status           = [string](Get-PropertyValue $latestValidation "status" "unknown")
                failure_category = [string](Get-PropertyValue $latestValidation "failure_category" "unknown")
            }
            tool_summary     = @($latestToolSummary | Select-Object -First 3 | ForEach-Object {
                    ConvertTo-SafeText ([string]$_)
                } | Where-Object { -not [string]::IsNullOrWhiteSpace($_) })
            changed_count    = [int](Get-PropertyValue $latest "changed_count" 0)
            changed_files_source = [string](Get-PropertyValue $latest "changed_files_source" "worktree")
        }
        recent_changes      = @(@(Get-PropertyValue $changes "recent_changes" @()) | Select-Object -First 5 | ForEach-Object {
                ConvertTo-ChangeDisplaySummary $_
            })
        worktree            = [ordered]@{
            exists        = [bool](Get-PropertyValue $worktree "exists" $false)
            status        = [string](Get-PropertyValue $worktree "status" "missing")
            total_count   = [int](Get-PropertyValue $worktree "total_count" 0)
            area_counts   = @(ConvertTo-CountSummary (Get-PropertyValue $worktree "area_counts" @()))
            status_counts = @(ConvertTo-CountSummary (Get-PropertyValue $worktree "status_counts" @()))
            review_plan   = [ordered]@{
                exists                        = [bool](Get-PropertyValue $worktreeReviewPlan "exists" $false)
                status                        = [string](Get-PropertyValue $worktreeReviewPlan "status" "missing")
                total_count                   = [int](Get-PropertyValue $worktreeReviewPlan "total_count" 0)
                group_count                   = [int](Get-PropertyValue $worktreeReviewPlan "group_count" 0)
                output_path                   = ConvertTo-SafeText ([string](Get-PropertyValue $worktreeReviewPlan "output_path" ""))
                markdown_path                 = ConvertTo-SafeText ([string](Get-PropertyValue $worktreeReviewPlan "markdown_path" ""))
                destructive_command_generated = [bool](Get-PropertyValue $worktreeReviewPlan "destructive_command_generated" $false)
            }
            review_decision = [ordered]@{
                exists                        = [bool](Get-PropertyValue $worktreeReviewDecision "exists" $false)
                status                        = [string](Get-PropertyValue $worktreeReviewDecision "status" "missing")
                failure_category              = [string](Get-PropertyValue $worktreeReviewDecision "failure_category" "unknown")
                error                         = ConvertTo-SafeText ([string](Get-PropertyValue $worktreeReviewDecision "error" ""))
                decision_id                   = ConvertTo-SafeText ([string](Get-PropertyValue $worktreeReviewDecision "decision_id" ""))
                recorded_at                   = [string](Get-PropertyValue $worktreeReviewDecision "recorded_at" "")
                group_id                      = ConvertTo-SafeText ([string](Get-PropertyValue $worktreeReviewDecision "group_id" ""))
                area                          = ConvertTo-SafeText ([string](Get-PropertyValue $worktreeReviewDecision "area" ""))
                review_command                = ConvertTo-SafeText ([string](Get-PropertyValue $worktreeReviewDecision "review_command" ""))
                diff_command                  = ConvertTo-SafeText ([string](Get-PropertyValue $worktreeReviewDecision "diff_command" ""))
                validation_command            = ConvertTo-SafeText ([string](Get-PropertyValue $worktreeReviewDecision "validation_command" ""))
                group_fingerprint             = ConvertTo-SafeText ([string](Get-PropertyValue $worktreeReviewDecision "group_fingerprint" ""))
                decision_commands             = ConvertTo-DecisionCommandSummary (Get-PropertyValue $worktreeReviewDecision "decision_commands")
                decision                      = [string](Get-PropertyValue $worktreeReviewDecision "decision" "missing")
                validation_status             = [string](Get-PropertyValue $worktreeReviewDecision "validation_status" "unknown")
                record_command                = ConvertTo-SafeText ([string](Get-PropertyValue $worktreeReviewDecision "record_command" ""))
                executes_decision             = [bool](Get-PropertyValue $worktreeReviewDecision "executes_decision" $false)
                destructive_command_generated = [bool](Get-PropertyValue $worktreeReviewDecision "destructive_command_generated" $false)
            }
            review_decision_history = [ordered]@{
                exists            = [bool](Get-PropertyValue $worktreeReviewDecisionHistory "exists" $false)
                status            = [string](Get-PropertyValue $worktreeReviewDecisionHistory "status" "missing")
                total_count       = [int](Get-PropertyValue $worktreeReviewDecisionHistory "total_count" 0)
                recent_count      = [int](Get-PropertyValue $worktreeReviewDecisionHistory "recent_count" 0)
                parse_error_count = [int](Get-PropertyValue $worktreeReviewDecisionHistory "parse_error_count" 0)
                recent_decisions  = @(@(Get-PropertyValue $worktreeReviewDecisionHistory "recent_decisions" @()) | Select-Object -First 5 | ForEach-Object {
                        [ordered]@{
                            decision_id       = ConvertTo-SafeText ([string](Get-PropertyValue $_ "decision_id" ""))
                            recorded_at       = [string](Get-PropertyValue $_ "recorded_at" "")
                            status            = [string](Get-PropertyValue $_ "status" "pass")
                            failure_category  = [string](Get-PropertyValue $_ "failure_category" "none")
                            group_id          = ConvertTo-SafeText ([string](Get-PropertyValue $_ "group_id" ""))
                            area              = ConvertTo-SafeText ([string](Get-PropertyValue $_ "area" ""))
                            group_fingerprint = ConvertTo-SafeText ([string](Get-PropertyValue $_ "group_fingerprint" ""))
                            decision          = [string](Get-PropertyValue $_ "decision" "unknown")
                            validation_status = [string](Get-PropertyValue $_ "validation_status" "unknown")
                            executes_decision = [bool](Get-PropertyValue $_ "executes_decision" $false)
                            destructive_command_generated = [bool](Get-PropertyValue $_ "destructive_command_generated" $false)
                        }
                    })
            }
            review_decision_coverage = [ordered]@{
                exists              = [bool](Get-PropertyValue $worktreeReviewDecisionCoverage "exists" $false)
                status              = [string](Get-PropertyValue $worktreeReviewDecisionCoverage "status" "missing")
                worktree_fingerprint = ConvertTo-SafeText ([string](Get-PropertyValue $worktreeReviewDecisionCoverage "worktree_fingerprint" ""))
                group_fingerprint_algorithm = ConvertTo-SafeText ([string](Get-PropertyValue $worktreeReviewDecisionCoverage "group_fingerprint_algorithm" ""))
                group_count         = [int](Get-PropertyValue $worktreeReviewDecisionCoverage "group_count" 0)
                covered_count       = [int](Get-PropertyValue $worktreeReviewDecisionCoverage "covered_count" 0)
                pending_count       = [int](Get-PropertyValue $worktreeReviewDecisionCoverage "pending_count" 0)
                failed_count        = [int](Get-PropertyValue $worktreeReviewDecisionCoverage "failed_count" 0)
                decision_counts     = @(ConvertTo-CountSummary (Get-PropertyValue $worktreeReviewDecisionCoverage "decision_counts" @()))
                validation_counts   = @(ConvertTo-CountSummary (Get-PropertyValue $worktreeReviewDecisionCoverage "validation_counts" @()))
                next_pending_group  = ConvertTo-ReviewCoverageGroupSummary (Get-PropertyValue $worktreeReviewDecisionCoverage "next_pending_group")
                pending_groups      = @(@(Get-PropertyValue $worktreeReviewDecisionCoverage "pending_groups" @()) | Select-Object -First 5 | ForEach-Object {
                        ConvertTo-ReviewCoverageGroupSummary $_
                    })
            }
            review_groups = @(@(Get-PropertyValue $worktree "review_groups" @()) | Select-Object -First 5 | ForEach-Object {
                    [ordered]@{
                        area = [string](Get-PropertyValue $_ "area" "")
                        count = [int](Get-PropertyValue $_ "count" 0)
                        status_counts = @(ConvertTo-CountSummary (Get-PropertyValue $_ "status_counts" @()))
                        suggested_validation = ConvertTo-SafeText ([string](Get-PropertyValue $_ "suggested_validation" ""))
                        files = @(@(Get-PropertyValue $_ "files" @()) | Select-Object -First 4 | ForEach-Object {
                                [ordered]@{
                                    status = [string](Get-PropertyValue $_ "status" "")
                                    path = ConvertTo-SafeText ([string](Get-PropertyValue $_ "path" ""))
                                }
                            })
                    }
                })
            files         = @(@(Get-PropertyValue $worktree "files" @()) | Select-Object -First 8 | ForEach-Object {
                    [ordered]@{
                        status = [string](Get-PropertyValue $_ "status" "")
                        area   = [string](Get-PropertyValue $_ "area" "")
                        path   = ConvertTo-SafeText ([string](Get-PropertyValue $_ "path" ""))
                    }
                })
        }
        agent_reviews       = [ordered]@{
            exists              = [bool](Get-PropertyValue $agentReviews "exists" $false)
            status              = [string](Get-PropertyValue $agentReviews "status" "missing")
            failure_category    = [string](Get-PropertyValue $agentReviews "failure_category" "unknown")
            source_status       = [string](Get-PropertyValue $agentReviews "source_status" "missing")
            next_action         = ConvertTo-SafeText ([string](Get-PropertyValue $agentReviews "next_action" "none"))
            pending_count       = [int](Get-PropertyValue $agentReviews "pending_count" 0)
            ready_count         = [int](Get-PropertyValue $agentReviews "ready_count" 0)
            manual_review_count = [int](Get-PropertyValue $agentReviews "manual_review_count" 0)
            stale_count         = [int](Get-PropertyValue $agentReviews "stale_count" 0)
            resolved_count      = [int](Get-PropertyValue $agentReviews "resolved_count" 0)
            scanned_sessions    = [int](Get-PropertyValue $agentReviews "scanned_sessions" 0)
            scanned_artifacts   = [int](Get-PropertyValue $agentReviews "scanned_artifacts" 0)
            item_count          = [int](Get-PropertyValue $agentReviews "item_count" 0)
            error               = ConvertTo-SafeText ([string](Get-PropertyValue $agentReviews "error" ""))
            items               = @(@(Get-PropertyValue $agentReviews "items" @()) | Select-Object -First 5 | ForEach-Object {
                    [ordered]@{
                        session_id      = ConvertTo-SafeText ([string](Get-PropertyValue $_ "session_id" ""))
                        session_title   = ConvertTo-SafeText ([string](Get-PropertyValue $_ "session_title" ""))
                        thread_id       = ConvertTo-SafeText ([string](Get-PropertyValue $_ "thread_id" ""))
                        agent_name      = ConvertTo-SafeText ([string](Get-PropertyValue $_ "agent_name" ""))
                        agent_role      = ConvertTo-SafeText ([string](Get-PropertyValue $_ "agent_role" ""))
                        run_status      = ConvertTo-SafeText ([string](Get-PropertyValue $_ "run_status" ""))
                        review_status   = ConvertTo-SafeText ([string](Get-PropertyValue $_ "review_status" ""))
                        review_action   = ConvertTo-SafeText ([string](Get-PropertyValue $_ "review_action" ""))
                        review_reason   = ConvertTo-SafeText ([string](Get-PropertyValue $_ "review_reason" ""))
                        worktree        = ConvertTo-SafeText ([string](Get-PropertyValue $_ "worktree" ""))
                        worktree_exists = [bool](Get-PropertyValue $_ "worktree_exists" $false)
                        file_count      = [int](Get-PropertyValue $_ "file_count" 0)
                        files           = @(@(Get-PropertyValue $_ "files" @()) | Select-Object -First 5 | ForEach-Object {
                                ConvertTo-SafeText ([string]$_)
                            })
                        truncated_files = [int](Get-PropertyValue $_ "truncated_files" 0)
                        updated_at      = [int64](Get-PropertyValue $_ "updated_at" 0)
                    }
                })
        }
        doctor              = [ordered]@{
            status       = [string](Get-PropertyValue $doctor "status" "unknown")
            pass_count   = [int](Get-PropertyValue $doctor "pass_count" 0)
            review_count = [int](Get-PropertyValue $doctor "review_count" 0)
            block_count  = [int](Get-PropertyValue $doctor "block_count" 0)
            duration_ms  = [int64](Get-PropertyValue $doctor "duration_ms" 0)
            health_reports = ConvertTo-DoctorHealthReportsSummary $doctorHealthReports
            key_checks   = @(ConvertTo-DoctorCheckSummary $doctorKeyChecks 8)
            slow_checks  = @(ConvertTo-DoctorCheckSummary $doctorSlowChecks)
        }
        regression          = [ordered]@{
            exists                   = [bool](Get-PropertyValue $regression "exists" $false)
            status                   = [string](Get-PropertyValue $regression "status" "missing")
            pass_count               = [int](Get-PropertyValue $regression "pass_count" 0)
            review_count             = [int](Get-PropertyValue $regression "review_count" 0)
            block_count              = [int](Get-PropertyValue $regression "block_count" 0)
            duration_ms              = [int64](Get-PropertyValue $regression "duration_ms" 0)
            skip_repo_map_generation = [bool](Get-PropertyValue $regression "skip_repo_map_generation" $false)
            trust_fresh_repo_map     = [bool](Get-PropertyValue $regression "trust_fresh_repo_map" $false)
            slow_checks              = @(ConvertTo-DoctorCheckSummary $regressionSlowChecks)
        }
        workflow            = ConvertTo-WorkflowDisplaySummary $workflow $true "unknown" "unknown"
        subject_workflow    = ConvertTo-WorkflowDisplaySummary $subjectWorkflow $false "missing" "missing"
        finding_count       = $findings.Count
        action_count        = $actions.Count
        findings            = @($findings | Select-Object -First 5 | ForEach-Object {
                [ordered]@{
                    status   = [string](Get-PropertyValue $_ "status" "unknown")
                    category = [string](Get-PropertyValue $_ "category" "unknown")
                    source   = [string](Get-PropertyValue $_ "source" "")
                    message  = ConvertTo-SafeText ([string](Get-PropertyValue $_ "message" ""))
                    detail   = ConvertTo-SafeText ([string](Get-PropertyValue $_ "detail" ""))
                }
            })
        recommended_actions = @($actions | Select-Object -First 5 | ForEach-Object {
                [ordered]@{
                    id       = [string](Get-PropertyValue $_ "id" "")
                    source   = [string](Get-PropertyValue $_ "source" "")
                    priority = [string](Get-PropertyValue $_ "priority" "")
                    reason   = ConvertTo-SafeText ([string](Get-PropertyValue $_ "reason" ""))
                    command  = ConvertTo-SafeText ([string](Get-PropertyValue $_ "command" ""))
                }
            })
    }
}

function Write-WakeSummary {
    param([object]$Summary)

    Write-Host ("wake-state:{0} failure={1} duration_ms={2} generated={3}" -f $Summary.status, $Summary.failure_category, $Summary.duration_ms, $Summary.generated_at)
    if (@($Summary.phase_timings).Count -gt 0) {
        Write-Host "wake-state-phases:"
        foreach ($phase in @($Summary.phase_timings)) {
            Write-Host (" - {0} duration_ms={1} elapsed_ms={2}" -f $phase.name, $phase.duration_ms, $phase.elapsed_ms)
        }
    }
    if (@($Summary.source_read_timings).Count -gt 0) {
        Write-Host "wake-state-source-read:"
        foreach ($timing in @($Summary.source_read_timings | Sort-Object @{ Expression = { [int64]$_.duration_ms }; Descending = $true } | Select-Object -First 5)) {
            Write-Host (" - {0} duration_ms={1}" -f $timing.name, $timing.duration_ms)
        }
    }
    if (@($Summary.summary_build_timings).Count -gt 0) {
        Write-Host "wake-state-summary-build:"
        foreach ($timing in @($Summary.summary_build_timings | Sort-Object @{ Expression = { [int64]$_.duration_ms }; Descending = $true } | Select-Object -First 5)) {
            Write-Host (" - {0} duration_ms={1}" -f $timing.name, $timing.duration_ms)
        }
    }
    Write-Host ("latest-change: {0} validation={1}/{2} changed={3} source={4}" -f $Summary.latest_change.goal, $Summary.latest_change.validation.status, $Summary.latest_change.validation.failure_category, $Summary.latest_change.changed_count, $Summary.latest_change.changed_files_source)
    if (@($Summary.latest_change.tool_summary).Count -gt 0) {
        Write-Host "latest-tools:"
        foreach ($item in @($Summary.latest_change.tool_summary)) {
            Write-Host (" - {0}" -f $item)
        }
    }
    if (@($Summary.recent_changes).Count -gt 0) {
        Write-Host "recent-changes:"
        foreach ($change in @($Summary.recent_changes)) {
            Write-Host (" - {0} validation={1}/{2} changed={3} source={4} goal={5}" -f $change.created_at, $change.validation.status, $change.validation.failure_category, $change.changed_count, $change.changed_files_source, $change.goal)
        }
    }
    if ($Summary.worktree.exists -or $Summary.worktree.status -ne "missing") {
        $areaText = ((@($Summary.worktree.area_counts) | ForEach-Object { "$($_.name)=$($_.count)" }) -join ", ")
        $statusText = ((@($Summary.worktree.status_counts) | ForEach-Object { "$($_.name)=$($_.count)" }) -join ", ")
        if ([string]::IsNullOrWhiteSpace($areaText)) {
            $areaText = "none"
        }
        if ([string]::IsNullOrWhiteSpace($statusText)) {
            $statusText = "none"
        }
        Write-Host ("worktree: {0} total={1} areas=[{2}] statuses=[{3}]" -f $Summary.worktree.status, $Summary.worktree.total_count, $areaText, $statusText)
        if ($Summary.worktree.review_plan.exists -or $Summary.worktree.review_plan.status -ne "missing") {
            Write-Host ("worktree-review-plan: {0} total={1} groups={2} markdown={3} destructive={4}" -f $Summary.worktree.review_plan.status, $Summary.worktree.review_plan.total_count, $Summary.worktree.review_plan.group_count, $Summary.worktree.review_plan.markdown_path, $Summary.worktree.review_plan.destructive_command_generated)
        }
        if ($Summary.worktree.review_decision.exists) {
            Write-Host ("worktree-review-decision: status={0} failure={1} group={2} area={3} decision={4} validation={5} executes={6} destructive={7}" -f $Summary.worktree.review_decision.status, $Summary.worktree.review_decision.failure_category, $Summary.worktree.review_decision.group_id, $Summary.worktree.review_decision.area, $Summary.worktree.review_decision.decision, $Summary.worktree.review_decision.validation_status, $Summary.worktree.review_decision.executes_decision, $Summary.worktree.review_decision.destructive_command_generated)
            if (-not [string]::IsNullOrWhiteSpace([string]$Summary.worktree.review_decision.error)) {
                Write-Host ("worktree-review-error: {0}" -f $Summary.worktree.review_decision.error)
            }
            if (-not [string]::IsNullOrWhiteSpace([string]$Summary.worktree.review_decision.review_command)) {
                Write-Host ("worktree-review-review: {0}" -f $Summary.worktree.review_decision.review_command)
            }
            if (-not [string]::IsNullOrWhiteSpace([string]$Summary.worktree.review_decision.diff_command)) {
                Write-Host ("worktree-review-diff: {0}" -f $Summary.worktree.review_decision.diff_command)
            }
            if (-not [string]::IsNullOrWhiteSpace([string]$Summary.worktree.review_decision.validation_command)) {
                Write-Host ("worktree-review-validate: {0}" -f $Summary.worktree.review_decision.validation_command)
            }
            $recordCommand = [string]$Summary.worktree.review_decision.record_command
            if ([string]::IsNullOrWhiteSpace($recordCommand)) {
                $recordCommand = [string](Get-PropertyValue $Summary.worktree.review_decision.decision_commands ([string]$Summary.worktree.review_decision.decision) "")
            }
            if ([string]::IsNullOrWhiteSpace($recordCommand)) {
                $recordCommand = [string](Get-PropertyValue $Summary.worktree.review_decision.decision_commands "needs_review" "")
            }
            if (-not [string]::IsNullOrWhiteSpace($recordCommand)) {
                Write-Host ("worktree-review-record: {0}" -f $recordCommand)
            }
        }
        if ($Summary.worktree.review_decision_history.exists -and @($Summary.worktree.review_decision_history.recent_decisions).Count -gt 0) {
            Write-Host ("worktree-review-decisions: total={0} recent={1} parse_errors={2}" -f $Summary.worktree.review_decision_history.total_count, $Summary.worktree.review_decision_history.recent_count, $Summary.worktree.review_decision_history.parse_error_count)
            foreach ($decision in @($Summary.worktree.review_decision_history.recent_decisions)) {
                Write-Host (" - {0} status={1} failure={2} group={3} area={4} decision={5} validation={6} executes={7} destructive={8}" -f $decision.recorded_at, $decision.status, $decision.failure_category, $decision.group_id, $decision.area, $decision.decision, $decision.validation_status, $decision.executes_decision, $decision.destructive_command_generated)
            }
        }
        if ($Summary.worktree.review_decision_coverage.exists) {
            $decisionText = ((@($Summary.worktree.review_decision_coverage.decision_counts) | ForEach-Object { "$($_.name)=$($_.count)" }) -join ", ")
            $validationText = ((@($Summary.worktree.review_decision_coverage.validation_counts) | ForEach-Object { "$($_.name)=$($_.count)" }) -join ", ")
            if ([string]::IsNullOrWhiteSpace($decisionText)) {
                $decisionText = "none"
            }
            if ([string]::IsNullOrWhiteSpace($validationText)) {
                $validationText = "none"
            }
            Write-Host ("worktree-review-coverage: {0} groups={1} covered={2} pending={3} failed={4} decisions=[{5}] validation=[{6}]" -f $Summary.worktree.review_decision_coverage.status, $Summary.worktree.review_decision_coverage.group_count, $Summary.worktree.review_decision_coverage.covered_count, $Summary.worktree.review_decision_coverage.pending_count, $Summary.worktree.review_decision_coverage.failed_count, $decisionText, $validationText)
            if ($Summary.worktree.review_decision_coverage.next_pending_group.exists) {
                $next = $Summary.worktree.review_decision_coverage.next_pending_group
                Write-Host ("worktree-review-next-pending: {0} area={1} count={2} status={3} diff={4}" -f $next.group_id, $next.area, $next.count, $next.status, $next.diff_command)
                if (-not [string]::IsNullOrWhiteSpace([string]$next.record_command)) {
                    Write-Host ("worktree-review-next-record: {0}" -f $next.record_command)
                }
            }
            if (@($Summary.worktree.review_decision_coverage.pending_groups).Count -gt 0) {
                Write-Host "worktree-review-pending-groups:"
                foreach ($group in @($Summary.worktree.review_decision_coverage.pending_groups)) {
                    Write-Host (" - {0} area={1} count={2} status={3}" -f $group.group_id, $group.area, $group.count, $group.status)
                }
            }
        }
        if (@($Summary.worktree.files).Count -gt 0) {
            Write-Host "worktree-files:"
            foreach ($file in @($Summary.worktree.files)) {
                Write-Host (" - {0} {1}" -f $file.status, $file.path)
            }
        }
        if (@($Summary.worktree.review_groups).Count -gt 0) {
            Write-Host "worktree-groups:"
            foreach ($group in @($Summary.worktree.review_groups)) {
                $groupStatusText = ((@($group.status_counts) | ForEach-Object { "$($_.name)=$($_.count)" }) -join ", ")
                if ([string]::IsNullOrWhiteSpace($groupStatusText)) {
                    $groupStatusText = "none"
                }
                Write-Host (" - {0}: count={1} statuses=[{2}] validate={3}" -f $group.area, $group.count, $groupStatusText, $group.suggested_validation)
                foreach ($file in @($group.files)) {
                    Write-Host ("   - {0} {1}" -f $file.status, $file.path)
                }
            }
        }
    }
    if ($Summary.agent_reviews.exists -or $Summary.agent_reviews.status -ne "missing") {
        Write-Host ("agent-reviews: {0}/{1} pending={2} ready={3} manual={4} stale={5} resolved={6} scanned_sessions={7} scanned_artifacts={8} next={9}" -f $Summary.agent_reviews.status, $Summary.agent_reviews.source_status, $Summary.agent_reviews.pending_count, $Summary.agent_reviews.ready_count, $Summary.agent_reviews.manual_review_count, $Summary.agent_reviews.stale_count, $Summary.agent_reviews.resolved_count, $Summary.agent_reviews.scanned_sessions, $Summary.agent_reviews.scanned_artifacts, $Summary.agent_reviews.next_action)
        if (-not [string]::IsNullOrWhiteSpace([string]$Summary.agent_reviews.error)) {
            Write-Host ("agent-reviews-error: {0}" -f $Summary.agent_reviews.error)
        }
        if (@($Summary.agent_reviews.items).Count -gt 0) {
            Write-Host "agent-review-items:"
            foreach ($item in @($Summary.agent_reviews.items)) {
                Write-Host (" - thread={0} session={1} agent={2}/{3} run={4} review={5}/{6} worktree_exists={7} files={8} updated={9}" -f $item.thread_id, $item.session_id, $item.agent_name, $item.agent_role, $item.run_status, $item.review_status, $item.review_action, $item.worktree_exists, $item.file_count, $item.updated_at)
                if (-not [string]::IsNullOrWhiteSpace([string]$item.review_reason)) {
                    Write-Host ("   reason: {0}" -f $item.review_reason)
                }
                if (-not [string]::IsNullOrWhiteSpace([string]$item.worktree)) {
                    Write-Host ("   worktree: {0}" -f $item.worktree)
                }
                if (@($item.files).Count -gt 0) {
                    Write-Host ("   files: {0}" -f ((@($item.files) | Select-Object -First 5) -join ", "))
                }
            }
        }
    }
    Write-Host ("doctor: {0} pass={1} review={2} block={3} duration_ms={4}" -f $Summary.doctor.status, $Summary.doctor.pass_count, $Summary.doctor.review_count, $Summary.doctor.block_count, $Summary.doctor.duration_ms)
    if (@($Summary.doctor.health_reports.reports).Count -gt 0) {
        Write-Host ("doctor-health-reports: reuse_window_seconds={0}" -f $Summary.doctor.health_reports.reuse_window_seconds)
        foreach ($report in @($Summary.doctor.health_reports.reports)) {
            Write-Host (" - {0} status={1} source={2} age_seconds={3} pass={4} review={5} block={6} failure={7} path={8}" -f $report.name, $report.status, $report.source, $report.age_seconds, $report.pass_count, $report.review_count, $report.block_count, $report.failure_category, $report.path)
            if (-not [string]::IsNullOrWhiteSpace([string]$report.reason)) {
                Write-Host ("   reason: {0}" -f $report.reason)
            }
            $raceRun = Get-PropertyValue $report "race_run"
            if ([bool](Get-PropertyValue $raceRun "exists" $false)) {
                $exitCode = Get-PropertyValue $raceRun "exit_code" $null
                $exitCodeText = "null"
                if ($null -ne $exitCode) {
                    $exitCodeText = [string]$exitCode
                }
                Write-Host ("   race_run: executed={0} status={1} exit_code={2} duration_ms={3} stores_full_output={4}" -f $raceRun.executed, $raceRun.status, $exitCodeText, $raceRun.duration_ms, $raceRun.stores_full_output)
                if (@($raceRun.packages).Count -gt 0) {
                    Write-Host ("   race_run_packages: {0}" -f ((@($raceRun.packages) | Select-Object -First 8) -join ", "))
                }
            }
            $lastRaceRun = Get-PropertyValue $report "last_race_run"
            if ([bool](Get-PropertyValue $lastRaceRun "exists" $false)) {
                $lastExitCode = Get-PropertyValue $lastRaceRun "exit_code" $null
                $lastExitCodeText = "null"
                if ($null -ne $lastExitCode) {
                    $lastExitCodeText = [string]$lastExitCode
                }
                Write-Host ("   last_race_run: executed={0} status={1} exit_code={2} duration_ms={3} recorded_at={4} stores_full_output={5}" -f $lastRaceRun.executed, $lastRaceRun.status, $lastExitCodeText, $lastRaceRun.duration_ms, $lastRaceRun.recorded_at, $lastRaceRun.stores_full_output)
                if (@($lastRaceRun.packages).Count -gt 0) {
                    Write-Host ("   last_race_run_packages: {0}" -f ((@($lastRaceRun.packages) | Select-Object -First 8) -join ", "))
                }
            }
            foreach ($hint in @($report.hints)) {
                if (-not [string]::IsNullOrWhiteSpace([string]$hint)) {
                    Write-Host ("   hint: {0}" -f $hint)
                }
            }
            foreach ($action in @($report.next_actions)) {
                if (-not [string]::IsNullOrWhiteSpace([string]$action.command)) {
                    Write-Host ("   action: {0} [{1}] {2} -> {3}" -f $action.id, $action.priority, $action.reason, $action.command)
                }
            }
        }
    }
    if (@($Summary.doctor.key_checks).Count -gt 0) {
        Write-Host "doctor-key-checks:"
        foreach ($check in @($Summary.doctor.key_checks)) {
            $message = " - {0} status={1} message={2}" -f $check.id, $check.status, $check.message
            if (-not [string]::IsNullOrWhiteSpace([string]$check.detail)) {
                $message = $message + " detail=" + [string]$check.detail
            }
            Write-Host $message
        }
    }
    if (@($Summary.doctor.slow_checks).Count -gt 0) {
        Write-Host "doctor-slowest:"
        foreach ($check in @($Summary.doctor.slow_checks)) {
            Write-Host (" - {0} status={1} duration_ms={2} elapsed_ms={3}" -f $check.id, $check.status, $check.duration_ms, $check.elapsed_ms)
        }
    }
    if ($Summary.regression.exists -or $Summary.regression.status -ne "missing") {
        Write-Host ("agent-regression: {0} pass={1} review={2} block={3} duration_ms={4} skip_repo_map={5} trust_repo_map={6}" -f $Summary.regression.status, $Summary.regression.pass_count, $Summary.regression.review_count, $Summary.regression.block_count, $Summary.regression.duration_ms, $Summary.regression.skip_repo_map_generation, $Summary.regression.trust_fresh_repo_map)
        if (@($Summary.regression.slow_checks).Count -gt 0) {
            Write-Host "agent-regression-slowest:"
            foreach ($check in @($Summary.regression.slow_checks)) {
                $message = " - {0} status={1} duration_ms={2} elapsed_ms={3}" -f $check.id, $check.status, $check.duration_ms, $check.elapsed_ms
                $detail = Format-SlowCheckDetail ([string]$check.detail)
                if (-not [string]::IsNullOrWhiteSpace($detail)) {
                    $message = $message + " detail=" + $detail
                }
                Write-Host $message
            }
        }
    }
    Write-Host ("workflow: {0} status={1} failure={2} duration_ms={3} steps={4} failed={5}" -f $Summary.workflow.workflow, $Summary.workflow.status, $Summary.workflow.failure_category, $Summary.workflow.duration_ms, $Summary.workflow.step_count, @($Summary.workflow.failed_steps).Count)
    if (@($Summary.workflow.slow_steps).Count -gt 0) {
        Write-Host "workflow-slowest:"
        foreach ($step in @($Summary.workflow.slow_steps)) {
            Write-Host (" - #{0} {1} status={2} duration_ms={3}" -f $step.index, $step.description, $step.status, $step.duration_ms)
        }
    }
    if (@($Summary.workflow.failed_steps).Count -gt 0) {
        Write-Host "workflow-failed:"
        foreach ($step in @($Summary.workflow.failed_steps)) {
            $message = " - #{0} {1} failure={2} exit={3}" -f $step.index, $step.description, $step.failure_category, $step.exit_code
            if (-not [string]::IsNullOrWhiteSpace([string]$step.error)) {
                $message = $message + " error=" + [string]$step.error
            }
            Write-Host $message
        }
    }
    if ($Summary.subject_workflow.exists -or -not [string]::IsNullOrWhiteSpace([string]$Summary.subject_workflow.workflow)) {
        Write-Host ("subject-workflow: {0} status={1} failure={2} duration_ms={3} steps={4} failed={5}" -f $Summary.subject_workflow.workflow, $Summary.subject_workflow.status, $Summary.subject_workflow.failure_category, $Summary.subject_workflow.duration_ms, $Summary.subject_workflow.step_count, @($Summary.subject_workflow.failed_steps).Count)
        if (@($Summary.subject_workflow.slow_steps).Count -gt 0) {
            Write-Host "subject-workflow-slowest:"
            foreach ($step in @($Summary.subject_workflow.slow_steps)) {
                Write-Host (" - #{0} {1} status={2} duration_ms={3}" -f $step.index, $step.description, $step.status, $step.duration_ms)
            }
        }
        if (@($Summary.subject_workflow.failed_steps).Count -gt 0) {
            Write-Host "subject-workflow-failed:"
            foreach ($step in @($Summary.subject_workflow.failed_steps)) {
                $message = " - #{0} {1} failure={2} exit={3}" -f $step.index, $step.description, $step.failure_category, $step.exit_code
                if (-not [string]::IsNullOrWhiteSpace([string]$step.error)) {
                    $message = $message + " error=" + [string]$step.error
                }
                Write-Host $message
            }
        }
    }

    if ($Summary.finding_count -gt 0) {
        Write-Host "findings:"
        foreach ($finding in $Summary.findings) {
            $message = [string]$finding.message
            if (-not [string]::IsNullOrWhiteSpace([string]$finding.detail)) {
                $message = $message + " - " + [string]$finding.detail
            }
            Write-Host (" - [{0}] {1}/{2}: {3}" -f $finding.status, $finding.source, $finding.category, $message)
        }
    } else {
        Write-Host "findings: none"
    }

    if ($Summary.action_count -gt 0) {
        Write-Host ("recommended-actions ({0}):" -f $Summary.action_count)
        foreach ($action in $Summary.recommended_actions) {
            Write-Host (" - [{0}] {1} ({2}): {3} -> {4}" -f $action.priority, $action.id, $action.source, $action.reason, $action.command)
        }
    } else {
        Write-Host "recommended-actions: none"
    }
}

Push-Location $repoRoot
try {
    $inputAbsolute = Resolve-RepoPath $InputPath
    Assert-InRepo $inputAbsolute "InputPath"
    Assert-GitIgnored $inputAbsolute "InputPath"
    if (-not (Test-Path -LiteralPath $inputAbsolute -PathType Leaf)) {
        throw "Wake state file is missing: $(ConvertTo-SafeText (Get-RelativeRepoPath $inputAbsolute))"
    }

    $wake = Read-Utf8JsonFile $inputAbsolute
    if ($wake.schema_version -ne 1) {
        throw "Unsupported wake state schema_version: $(ConvertTo-SafeText ([string]$wake.schema_version))"
    }

    $summary = ConvertTo-WakeSummary $wake
    Invoke-WithUtf8ConsoleOutput {
        if ($Json) {
            $summary | ConvertTo-Json -Depth 8
        } else {
            Write-WakeSummary $summary
        }
    }
} finally {
    Pop-Location
}
