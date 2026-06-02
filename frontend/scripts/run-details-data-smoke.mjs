import { mkdir, readFile, writeFile } from 'node:fs/promises'
import { dirname, resolve } from 'node:path'
import { fileURLToPath, pathToFileURL } from 'node:url'
import ts from 'typescript'

const SCRIPT_DIR = dirname(fileURLToPath(import.meta.url))
const FRONTEND_DIR = resolve(SCRIPT_DIR, '..')
const SOURCE_PATH = resolve(FRONTEND_DIR, 'src/components/inspector/runDetailsData.ts')
const TMP_DIR = resolve(FRONTEND_DIR, 'node_modules/.tmp')
const TMP_MODULE = resolve(TMP_DIR, 'runDetailsData.smoke.mjs')

async function main() {
  const source = await readFile(SOURCE_PATH, 'utf8')
  const compiled = ts.transpileModule(source, {
    compilerOptions: {
      module: ts.ModuleKind.ESNext,
      target: ts.ScriptTarget.ES2023,
      verbatimModuleSyntax: true,
    },
    fileName: SOURCE_PATH,
  }).outputText

  await mkdir(TMP_DIR, { recursive: true })
  await writeFile(TMP_MODULE, compiled, 'utf8')

  const { buildRunDetails, asRecord, sessionEventsSignature, stringValue } = await import(`${pathToFileURL(TMP_MODULE).href}?v=${Date.now()}`)
  assertHelpers(asRecord, sessionEventsSignature, stringValue)
  assertBuildRunDetails(buildRunDetails)
  assertBuildRunDetailsPressure(buildRunDetails)
  console.log('smoke:run-details-data:ok')
}

function assertHelpers(asRecord, sessionEventsSignature, stringValue) {
  assertEqual(JSON.stringify(asRecord({ ok: true })), '{"ok":true}', 'asRecord keeps plain objects')
  assertEqual(JSON.stringify(asRecord(['nope'])), '{}', 'asRecord rejects arrays')
  assertEqual(stringValue('ready'), 'ready', 'stringValue keeps strings')
  assertEqual(stringValue(42), '42', 'stringValue stringifies numbers')
  assertEqual(stringValue(null), '', 'stringValue maps null to empty')
  assertEqual(sessionEventsSignature('session-1', [{ position: 2 }], 8), 'session-1:8:1', 'signature uses response latest position')
  assertEqual(sessionEventsSignature('session-1', [{ position: 2 }]), 'session-1:2:1', 'signature falls back to last event position')
}

function assertBuildRunDetails(buildRunDetails) {
  const events = [
    { id: 'ignored', type: 'message', position: 0, data: { summary: 'ignored' } },
    { id: 'task-a', type: 'task.run', thread_id: 'run-a', position: 1, data: { status: 'executing' } },
    {
      id: 'task-a-retry',
      type: 'task.run',
      thread_id: 'run-a',
      position: 1.5,
      data: {
        status: 'validating',
        retry_policy: {
          decision: 'retry_validation',
          cause: 'validation_not_run',
          source_item: 'validation',
          reason: 'planned validation did not run and can be retried without changing files',
          next_action: 'run planned validation command',
          auto_retry_allowed: true,
        },
      },
    },
    {
      id: 'report-a',
      type: 'run.report',
      thread_id: 'run-a',
      position: 2,
      data: {
        run_id: 'run-a',
        status: 'done',
        summary: 'finished',
        plan_review: {
          status: 'review',
          planned_validation_count: 1,
          retry_policy: {
            decision: 'retry_validation',
            cause: 'validation_not_run',
            source_item: 'validation',
            reason: 'planned validation did not run and can be retried without changing files',
            next_action: 'run planned validation command',
            auto_retry_allowed: true,
          },
          items: [
            {
              id: 'validation',
              status: 'missing',
              cause: 'validation_not_run',
              next_action: 'run planned validation command',
            },
          ],
        },
        validation: {
          status: 'passed',
          message: 'retry policy validation completed',
          results: [
            {
              id: 'go-test-short',
              title: 'Go tests',
              status: 'passed',
              command: 'go test -short -count=1 ./...',
              summary: 'ok',
            },
          ],
        },
        cloud_runner: {
          status: 'not_configured',
          readiness_gate: 'not_configured',
          required_env: ['ALARIC_CLOUD_TOKEN'],
          required_env_present: { ALARIC_CLOUD_TOKEN: true },
          handshake_health: {
            status: 'blocked',
            category: 'credential',
            severity: 'blocked',
            reason: 'auth_missing',
            next_action: 'check local required env and provider permission',
          },
          package_manifest_status: 'dry_run_only',
          package_manifest_no_upload: true,
          review_decision: {
            status: 'review',
            no_upload_confirmed: true,
            manifest_status: 'dry_run_only',
            readiness_gate: 'not_configured',
            reasons: ['cloud_runner_not_configured', 'manifest_denied_files_present'],
            required_actions: ['review denied file reasons before provider adapter work'],
            next_action: 'review manifest denied reasons and cloud runner metadata before provider adapter work',
          },
          adapter_readiness: {
            status: 'blocked',
            contract_version: 1,
            required_inputs: ['provider', 'endpoint', 'workspace_template', 'manual_remote_write_approval'],
            blocked_reasons: ['review_decision_not_ready', 'manifest_denied_files_present'],
            approval_required: ['workspace_upload', 'remote_execution', 'provider_credentials', 'remote_write'],
            next_action: 'resolve adapter readiness blockers; do not upload workspace',
          },
          approval_preview: {
            status: 'blocked',
            preview_only: true,
            blocked_reasons: ['adapter_readiness_not_ready', 'manifest_denied_files_present'],
            items: [
              { id: 'workspace_upload', required: true, status: 'required', risk: 'workspace contents may leave the local machine', next_action: 'keep no-upload enabled until manual approval' },
              { id: 'remote_execution', required: true, status: 'blocked', reason: 'adapter_readiness_not_ready', risk: 'remote provider would execute commands outside the local workspace' },
            ],
            next_action: 'resolve approval preview blockers; no approval is saved and upload remains disabled',
          },
          provider_request_envelope: {
            version: 1,
            status: 'blocked',
            no_upload: true,
            remote_write: false,
            provider: 'alaric-cloud',
            endpoint_host: 'cloud.example.invalid',
            workspace_template: 'go-ci',
            network_policy: 'restricted',
            required_env_present: { ALARIC_CLOUD_TOKEN: true },
            manifest_status: 'dry_run_only',
            handshake_health_status: 'blocked',
            approval_preview_status: 'blocked',
            blocked_reasons: ['adapter_readiness_not_ready', 'approval_preview_not_ready', 'handshake_health_blocked'],
            next_action: 'resolve provider request envelope blockers; do not upload workspace or create remote jobs',
          },
          manifest: {
            summary: {
              status: 'dry_run_only',
              allowed_files: 2,
              denied_files: 1,
              total_bytes: 1234,
              truncated: false,
              next_action: 'review denied files before provider setup',
            },
            allowed_files: [
              { path: 'frontend/src/App.tsx', kind: 'source', size: 900, reason: 'source file' },
              { path: 'internal/app/web.go', kind: 'source', size: 334, reason: 'source file' },
            ],
            denied_files: [
              { path: '.env.local', reason: 'sensitive path is excluded' },
            ],
          },
        },
      },
    },
    {
      id: 'timeline-a',
      type: 'run.artifact',
      thread_id: 'run-a',
      position: 3,
      data: {
        run_id: 'run-a',
        artifact_type: 'timeline',
        items: [{ kind: 'tool_call', name: 'bash', status: 'passed' }],
      },
    },
    {
      id: 'diff-a',
      type: 'run.artifact',
      thread_id: 'run-a',
      position: 4,
      data: {
        run_id: 'run-a',
        artifact_type: 'diff_summary',
        files: [{ path: 'a.go', kind: 'modified' }],
      },
    },
    {
      id: 'unified-a',
      type: 'run.artifact',
      thread_id: 'run-a',
      position: 5,
      data: {
        run_id: 'run-a',
        artifact_type: 'unified_diff',
        files: [{ path: 'a.go', lines: [{ type: 'add', text: 'new line' }] }],
      },
    },
    {
      id: 'validation-evidence-a',
      type: 'run.artifact',
      thread_id: 'run-a',
      position: 6,
      data: {
        run_id: 'run-a',
        artifact_type: 'validation_evidence',
        status: 'review',
        summary: '1 executed, 1 skipped',
        executed: [{ id: 'go-test-short', status: 'passed', source: 'executed', command: 'go test -short -count=1 ./...' }],
        skipped: [{ id: 'frontend-build', status: 'skipped', reason: 'heavy validation disabled' }],
      },
    },
    { id: 'task-b', type: 'task.run', thread_id: 'run-b', position: 7, data: { status: 'planning' } },
    { id: 'broken', type: 'task.run', position: 8, data: { status: 'missing run id' } },
  ]

  const runs = buildRunDetails(events)
  assertEqual(runs.length, 2, 'ignores non-run and missing-run events')
  assertEqual(runs[0].runId, 'run-b', 'returns newest run first')
  assertEqual(runs[0].latestStatus, 'planning', 'uses task status for task-only run')
  assertEqual(runs[1].runId, 'run-a', 'keeps first run id')
  assertEqual(runs[1].latestStatus, 'done', 'report status overrides task status')
  assertEqual(runs[1].taskEvents.length, 2, 'collects task events')
  assertEqual(runs[1].taskEvents[1].retry_policy.source_item, 'validation', 'stores retry policy from task event')
  assertEqual(runs[1].report.summary, 'finished', 'stores final report')
  assertEqual(runs[1].report.plan_review.status, 'review', 'stores plan review')
  assertEqual(runs[1].report.plan_review.retry_policy.decision, 'retry_validation', 'stores retry policy from final report')
  assertEqual(runs[1].report.plan_review.retry_policy.auto_retry_allowed, true, 'stores retry policy auto retry flag')
  assertEqual(runs[1].report.validation.status, 'passed', 'stores final validation status')
  assertEqual(runs[1].report.validation.results[0].command, 'go test -short -count=1 ./...', 'stores final validation command')
  assertEqual(runs[1].timeline.length, 1, 'stores timeline artifact')
  assertEqual(runs[1].diffSummary[0].path, 'a.go', 'stores diff summary artifact')
  assertEqual(runs[1].unifiedDiff[0].lines[0].text, 'new line', 'stores unified diff artifact')
  assertEqual(runs[1].validationEvidence.status, 'review', 'stores validation evidence artifact')
  assertEqual(runs[1].validationEvidence.executed[0].source, 'executed', 'stores validation evidence source')
  assertEqual(runs[1].validationEvidence.executed[0].command, 'go test -short -count=1 ./...', 'stores executed validation command')
  assertEqual(runs[1].validationEvidence.skipped[0].reason, 'heavy validation disabled', 'stores skipped validation evidence')
  assertEqual(runs[1].report.cloud_runner.package_manifest_status, 'dry_run_only', 'stores cloud manifest status')
  assertEqual(runs[1].report.cloud_runner.package_manifest_no_upload, true, 'stores cloud manifest no-upload flag')
  assertEqual(runs[1].report.cloud_runner.required_env_present.ALARIC_CLOUD_TOKEN, true, 'stores cloud env presence metadata')
  assertEqual(runs[1].report.cloud_runner.handshake_health.category, 'credential', 'stores cloud handshake health')
  assertEqual(runs[1].report.cloud_runner.review_decision.status, 'review', 'stores cloud review decision')
  assertEqual(runs[1].report.cloud_runner.adapter_readiness.status, 'blocked', 'stores cloud adapter readiness')
  assertEqual(runs[1].report.cloud_runner.approval_preview.status, 'blocked', 'stores cloud approval preview')
  assertEqual(runs[1].report.cloud_runner.approval_preview.preview_only, true, 'stores cloud approval preview-only flag')
  assertEqual(runs[1].report.cloud_runner.provider_request_envelope.status, 'blocked', 'stores cloud request envelope')
  assertEqual(runs[1].report.cloud_runner.provider_request_envelope.no_upload, true, 'stores cloud request envelope no-upload flag')
  assertEqual(runs[1].report.cloud_runner.provider_request_envelope.remote_write, false, 'stores cloud request envelope remote-write flag')
  assertEqual(runs[1].report.cloud_runner.provider_request_envelope.endpoint_host, 'cloud.example.invalid', 'stores cloud request envelope host only')
  assertEqual(runs[1].report.cloud_runner.provider_request_envelope.blocked_reasons.includes('handshake_health_blocked'), true, 'stores cloud request envelope blocked reasons')
  assertEqual(runs[1].report.cloud_runner.manifest.summary.denied_files, 1, 'stores cloud manifest summary')
}

function assertBuildRunDetailsPressure(buildRunDetails) {
  const events = []
  const runCount = 120
  for (let i = 0; i < runCount; i += 1) {
    const runId = `run-${String(i).padStart(3, '0')}`
    events.push({ id: `noise-${i}`, type: 'message', position: events.length + 1, data: { summary: 'ignored' } })
    events.push({ id: `task-${i}`, type: 'task.run', thread_id: runId, position: events.length + 1, data: { run_id: runId, status: 'executing' } })
    events.push({
      id: `timeline-${i}`,
      type: 'run.artifact',
      thread_id: runId,
      position: events.length + 1,
      data: {
        run_id: runId,
        artifact_type: 'timeline',
        items: Array.from({ length: 8 }, (_, j) => ({ kind: 'tool_call', name: 'bash', status: 'passed', summary: `step ${j}` })),
      },
    })
    events.push({
      id: `diff-${i}`,
      type: 'run.artifact',
      thread_id: runId,
      position: events.length + 1,
      data: {
        run_id: runId,
        artifact_type: 'diff_summary',
        files: Array.from({ length: 6 }, (_, j) => ({ path: `file-${j}.go`, kind: 'modified' })),
      },
    })
    events.push({ id: `report-${i}`, type: 'run.report', thread_id: runId, position: events.length + 1, data: { run_id: runId, status: 'done', summary: `run ${i} done` } })
  }

  const started = performance.now()
  const runs = buildRunDetails(events)
  const elapsed = performance.now() - started
  assertEqual(runs.length, runCount, 'pressure run count')
  assertEqual(runs[0].runId, 'run-119', 'pressure keeps newest run first')
  assertEqual(runs[119].runId, 'run-000', 'pressure keeps oldest run last')
  assertEqual(runs[0].timeline.length, 8, 'pressure stores timeline artifact')
  assertEqual(runs[0].diffSummary.length, 6, 'pressure stores diff artifact')
  if (elapsed > 80) {
    throw new Error(`buildRunDetails pressure too slow: ${elapsed.toFixed(1)}ms for ${events.length} events`)
  }
}

function assertEqual(actual, expected, message) {
  if (actual !== expected) {
    throw new Error(`${message}: expected ${JSON.stringify(expected)}, got ${JSON.stringify(actual)}`)
  }
}

main().catch((error) => {
  console.error(error instanceof Error ? error.message : String(error))
  process.exit(1)
})
