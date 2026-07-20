import { spawn } from 'node:child_process'
import { createServer } from 'node:net'
import { dirname, resolve } from 'node:path'
import { setTimeout as delay } from 'node:timers/promises'
import { fileURLToPath } from 'node:url'
import { chromium } from 'playwright'

const HOST = process.env.ALARIC_SMOKE_HOST || '127.0.0.1'
const REQUESTED_PORT = parseSmokePort(process.env.ALARIC_SMOKE_PORT)
let smokePort = REQUESTED_PORT
let baseUrl = ''
const SCENARIO = process.argv[2] || 'skeleton'
const SESSION_ID = 'p3-22a-smoke-session'
const RUN_ID = 'p3-22a-smoke-run'
const TASK_LIFECYCLE_SESSION_ID = 'task-lifecycle-session'
const TASK_LIFECYCLE_RUN_ID = 'task-lifecycle-run'
const LONG_TASK_THRESHOLD_MS = Number(process.env.ALARIC_SMOKE_LONG_TASK_MS || 300)
const INTERACTION_REPEAT = positiveInteger(process.env.ALARIC_SMOKE_REPEAT, 1)
const INTERACTION_DETAIL = process.env.ALARIC_SMOKE_DETAIL === '1'
const SCRIPT_DIR = dirname(fileURLToPath(import.meta.url))
const FRONTEND_DIR = resolve(SCRIPT_DIR, '..')
const releasePostBodies = []

const sessions = [
  {
    id: SESSION_ID,
    title: 'P3-22A Smoke Fixture',
    message_count: 2,
    created_at: '2026-05-28T00:00:00Z',
    updated_at: '2026-05-28T00:01:00Z',
  },
]

const messages = [
  {
    id: 'msg-p3-22a-user',
    role: 'user',
    content: '本地脱敏 smoke fixture，不连接真实 provider。',
    created_at: 1780000000,
  },
  {
    id: 'msg-p3-22a-assistant',
    role: 'assistant',
    content: 'smoke final report\n\n```ts\nconst lazyLoadingSmoke = true\n```',
    created_at: 1780000001,
  },
]

const collaborationSessions = [
  {
    id: 'collaboration-layout-session',
    title: '账号分析协作',
    message_count: 5,
    created_at: '2026-07-15T12:00:00Z',
    updated_at: '2026-07-15T12:02:00Z',
  },
]

const collaborationMessages = [
  {
    id: 'collaboration-user',
    role: 'user',
    content: '分析这个抖音账号，并给出下一周可以执行的内容计划。',
    created_at: 1784116800,
  },
  {
    id: 'collaboration-assistant',
    role: 'assistant',
    content: '# 账号分析报告\n\n> 数据截至 2026-07-15 20:01，公开主页与 12 个作品样本。\n\n## 核心判断\n\n账号定位清楚，但内容系列化不足。建议先验证一个固定栏目，再扩大选题范围。\n\n## 7 天行动清单\n\n1. 连续发布 3 条同主题作品。\n2. 记录前三秒留存代理信号。\n3. 复盘评论中的高频问题。',
    created_at: 1784116920,
  },
  {
    id: 'collaboration-tool-call',
    role: 'tool',
    content: '',
    tool_name: 'browser_navigate',
    tool_input: '{"url":"https://www.douyin.com/user/demo?token=redacted"}',
    created_at: 1784116810,
  },
  {
    id: 'collaboration-tool-result',
    role: 'tool_result',
    content: '已读取公开主页，抽取账号名称、粉丝、累计获赞和作品数量。',
    tool_name: 'browser_navigate',
    created_at: 1784116820,
  },
  {
    id: 'collaboration-screenshot-result',
    role: 'tool_result',
    content: '主页快照已保存为本地 artifact。',
    tool_name: 'browser_take_screenshot',
    created_at: 1784116830,
  },
]

const events = [
  {
    id: 'evt-task-started',
    type: 'task.run',
    thread_id: RUN_ID,
    position: 1,
    created_at: '2026-05-28T00:00:01Z',
    data: {
      run_id: RUN_ID,
      status: 'continuing',
      message: 'research run is collecting more samples',
      retry_policy: {
        decision: 'retry_validation',
        cause: 'validation_not_run',
        source_item: 'validation',
        reason: 'planned validation did not run and can be retried without changing files',
        next_action: 'run planned validation command',
        auto_retry_allowed: true,
      },
      timestamp_ms: 1780000001000,
    },
  },
  {
    id: 'evt-final-report',
    type: 'run.report',
    thread_id: RUN_ID,
    position: 2,
    created_at: '2026-05-28T00:00:02Z',
    data: {
      run_id: RUN_ID,
      status: 'incomplete',
      summary: 'smoke final report',
      retry_count: 1,
      research_assessment: {
        status: 'incomplete',
        profile: 'entity',
        target_sample_count: 20,
        observed_sample_count: 12,
        unique_sample_count: 12,
        source_count: 3,
        evidence_count: 12,
        completed_dimension_count: 3,
        required_dimension_count: 4,
        criteria: {
          coverage: { passed: true, summary: '账号定位与作品样本已覆盖' },
          evidence: { passed: true, summary: '关键判断已关联证据' },
          synthesis: { passed: true, summary: '已区分事实、推断和缺失数据' },
          recommendations: { passed: false, summary: '下一条内容建议仍缺受众证据' },
        },
        required_deliverables: ['账号定位', '作品样本', '表现规律', '受众推断', '下一条内容建议'],
        completed_deliverables: ['账号定位', '作品样本', '表现规律'],
        missing_deliverables: ['受众推断', '下一条内容建议'],
        gaps: ['仍缺 8 个作品样本', '受众推断证据不足'],
        next_action: '继续读取剩余作品并补全受众与下一条内容建议',
      },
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
      delivery_summary: {
        overall_status: 'blocked',
        validation_status: 'failed',
        evidence_status: 'missing',
        diff_files: 1,
        runner_mode: 'legacy_harness',
        cloud_status: 'blocked',
        cloud_readiness_gate: 'blocked',
        handshake_status: 'unavailable',
        handshake_reason: 'missing_provider',
        missing_evidence: ['timeline', 'diff_summary'],
        blocked_reason_groups: [
          { id: 'validation', label: 'validation', items: ['validation failed'] },
          { id: 'runner', label: 'runner', items: ['runner_execution_not_enabled'] },
          { id: 'cloud', label: 'cloud', items: ['missing_provider'] },
          { id: 'handshake', label: 'handshake', items: ['timeout'] },
        ],
        recommended_next_action: 'fix fixture and rerun smoke',
      },
      validation: {
        status: 'failed',
        message: 'validation failed',
        counts: { failed: 1 },
        results: [
          {
            id: 'validation-smoke',
            title: 'validation smoke',
            status: 'failed',
            command: 'npm run smoke:ui',
            summary: 'validation failed',
          },
        ],
      },
      evidence_gate: {
        status: 'missing',
        missing: ['timeline', 'diff_summary'],
      },
      runner_plan: {
        target_kind: 'local',
        execution_mode: 'legacy_harness',
        fallback_to: 'manual_review',
        fallback_reason: 'runner_execution_not_enabled',
      },
      cloud_runner: {
        status: 'blocked',
        readiness_gate: 'blocked',
        required_env: ['ALARIC_CLOUD_TOKEN'],
        required_env_present: { ALARIC_CLOUD_TOKEN: true },
        missing: ['provider'],
        blocked_reasons: ['missing_provider'],
        next_action: 'configure provider',
        handshake_health: {
          status: 'review',
          category: 'network_timeout',
          severity: 'review',
          reason: 'timeout',
          next_action: 'check endpoint connectivity before retrying no-upload handshake',
        },
        package_manifest_status: 'dry_run_only',
        package_manifest_no_upload: true,
        review_decision: {
          status: 'blocked',
          no_upload_confirmed: true,
          manifest_status: 'dry_run_only',
          readiness_gate: 'blocked',
          reasons: ['readiness_gate_blocked', 'manifest_denied_files_present'],
          required_actions: ['configure provider', 'review denied file reasons before provider adapter work'],
          next_action: 'resolve cloud runner review blockers; do not upload workspace',
        },
        adapter_readiness: {
          status: 'blocked',
          contract_version: 1,
          required_inputs: ['provider', 'endpoint', 'workspace_template', 'manual_remote_write_approval'],
          blocked_reasons: ['review_decision_not_ready', 'manifest_denied_files_present', 'missing_provider'],
          approval_required: ['workspace_upload', 'remote_execution', 'provider_credentials', 'remote_write'],
          next_action: 'resolve adapter readiness blockers; do not upload workspace',
        },
        approval_preview: {
          status: 'blocked',
          preview_only: true,
          blocked_reasons: ['adapter_readiness_not_ready', 'manifest_denied_files_present', 'missing_provider'],
          items: [
            { id: 'workspace_upload', required: true, status: 'required', risk: 'workspace contents may leave the local machine', next_action: 'keep no-upload enabled until manual approval' },
            { id: 'remote_execution', required: true, status: 'blocked', reason: 'adapter_readiness_not_ready', risk: 'remote provider would execute commands outside the local workspace' },
            { id: 'provider_credentials', required: true, status: 'blocked', reason: 'provider_credentials_not_ready', risk: 'provider credentials are required but values must never be stored in audit output' },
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
          handshake_health_status: 'review',
          approval_preview_status: 'blocked',
          blocked_reasons: ['adapter_readiness_not_ready', 'approval_preview_not_ready'],
          next_action: 'resolve provider request envelope blockers; do not upload workspace or create remote jobs',
        },
        manifest: {
          summary: {
            status: 'dry_run_only',
            allowed_files: 2,
            denied_files: 1,
            total_bytes: 2048,
            truncated: false,
            next_action: 'review denied files before provider setup',
          },
          allowed_files: [
            { path: 'frontend/src/App.tsx', kind: 'source', size: 1024, reason: 'source file' },
            { path: 'internal/app/web.go', kind: 'source', size: 1024, reason: 'source file' },
          ],
          denied_files: [
            { path: '.env.local', reason: 'sensitive path is excluded' },
          ],
        },
        handshake_status: 'unavailable',
        handshake_reason: 'timeout',
        handshake_next_action: 'retry later',
      },
      changed_files: [
        {
          path: 'frontend/scripts/smoke-runner.mjs',
          kind: 'modified',
          summary: 'smoke fixture skeleton',
          source: 'diff_summary',
        },
      ],
      remaining_risks: ['browser smoke remains optional'],
      next_steps: ['promote run details assertions in a later slice'],
    },
  },
  {
    id: 'evt-timeline',
    type: 'run.artifact',
    thread_id: RUN_ID,
    position: 3,
    created_at: '2026-05-28T00:00:03Z',
    data: {
      run_id: RUN_ID,
      artifact_type: 'timeline',
      summary: 'timeline artifact',
      items: [
        { kind: 'tool_call', name: 'browser', status: 'passed', summary: 'opened fixture page' },
      ],
    },
  },
  {
    id: 'evt-diff',
    type: 'run.artifact',
    thread_id: RUN_ID,
    position: 4,
    created_at: '2026-05-28T00:00:04Z',
    data: {
      run_id: RUN_ID,
      artifact_type: 'diff_summary',
      summary: 'diff summary artifact',
      files: [
        {
          path: 'frontend/scripts/smoke-runner.mjs',
          kind: 'modified',
          summary: 'smoke fixture skeleton',
          source: 'diff_summary',
        },
      ],
    },
  },
  {
    id: 'evt-unified-diff',
    type: 'run.artifact',
    thread_id: RUN_ID,
    position: 5,
    created_at: '2026-05-28T00:00:05Z',
    data: {
      run_id: RUN_ID,
      artifact_type: 'unified_diff',
      summary: 'unified diff artifact',
      files: [
        {
          path: 'frontend/scripts/smoke-runner.mjs',
          source: 'worktree',
          added: 2,
          removed: 1,
          truncated: false,
          lines: [
            { type: 'meta', text: '@@ -1 +1 @@' },
            { type: 'remove', text: 'old smoke line' },
            { type: 'add', text: 'new smoke line' },
          ],
        },
      ],
    },
  },
  {
    id: 'evt-validation-evidence',
    type: 'run.artifact',
    thread_id: RUN_ID,
    position: 6,
    created_at: '2026-05-28T00:00:06Z',
    data: {
      run_id: RUN_ID,
      artifact_type: 'validation_evidence',
      status: 'failed',
      summary: '1 failed validation, rerun the focused smoke after fixing the fixture',
      next_action: 'rerun npm run smoke:ui after fixing validation-smoke',
      recommended: [
        {
          id: 'validation-smoke',
          title: 'validation smoke',
          status: 'failed',
          command: 'npm run smoke:ui',
          summary: 'validation failed',
        },
      ],
      executed: [],
      skipped: [],
    },
  },
]

const taskLifecycleSessions = [
  {
    id: TASK_LIFECYCLE_SESSION_ID,
    title: 'Task Lifecycle Smoke',
    message_count: 2,
    created_at: '2026-05-30T00:00:00Z',
    updated_at: '2026-05-30T00:01:00Z',
  },
]

const taskLifecycleMessages = [
  {
    id: 'msg-tl-user',
    role: 'user',
    content: '帮我修复登录页并测试',
    created_at: 1780000000,
  },
  {
    id: 'msg-tl-assistant',
    role: 'assistant',
    content: '任务已完成，所有验证通过。',
    created_at: 1780000001,
  },
]

const taskLifecycleEvents = [
  {
    id: 'evt-tl-planning',
    type: 'task.run',
    thread_id: TASK_LIFECYCLE_RUN_ID,
    position: 1,
    created_at: '2026-05-30T00:00:01Z',
    data: { run_id: TASK_LIFECYCLE_RUN_ID, status: 'planning', message: 'planning task', timestamp_ms: 1780000001000 },
  },
  {
    id: 'evt-tl-executing',
    type: 'task.run',
    thread_id: TASK_LIFECYCLE_RUN_ID,
    position: 2,
    created_at: '2026-05-30T00:00:02Z',
    data: { run_id: TASK_LIFECYCLE_RUN_ID, status: 'executing', message: 'executing', timestamp_ms: 1780000002000 },
  },
  {
    id: 'evt-tl-validating',
    type: 'task.run',
    thread_id: TASK_LIFECYCLE_RUN_ID,
    position: 3,
    created_at: '2026-05-30T00:00:03Z',
    data: { run_id: TASK_LIFECYCLE_RUN_ID, status: 'validating', message: 'validating', timestamp_ms: 1780000003000 },
  },
  {
    id: 'evt-tl-done',
    type: 'task.run',
    thread_id: TASK_LIFECYCLE_RUN_ID,
    position: 4,
    created_at: '2026-05-30T00:00:04Z',
    data: {
      run_id: TASK_LIFECYCLE_RUN_ID,
      status: 'done',
      message: 'done',
      retry_policy: {
        decision: 'no_retry',
        cause: 'validation_passed',
        reason: 'all planned validations passed on first run',
        next_action: 'review final report and remaining risks',
        auto_retry_allowed: false,
      },
      timestamp_ms: 1780000004000,
    },
  },
  {
    id: 'evt-tl-report',
    type: 'run.report',
    thread_id: TASK_LIFECYCLE_RUN_ID,
    position: 5,
    created_at: '2026-05-30T00:00:05Z',
    data: {
      run_id: TASK_LIFECYCLE_RUN_ID,
      status: 'done',
      summary: '任务已完成，所有验证通过',
      retry_count: 0,
      plan_review: {
        status: 'aligned',
        planned_validation_count: 1,
        items: [
          { id: 'intent', status: 'matched' },
          { id: 'validation', status: 'executed' },
        ],
      },
      validation: {
        status: 'passed',
        counts: { passed: 2, failed: 0, skipped: 0 },
        results: [
          { id: 'git-diff-check', status: 'passed', summary: 'no secrets detected' },
          { id: 'go-test-short', status: 'passed', summary: 'all tests passed' },
        ],
      },
      evidence_gate: { status: 'passed', missing: [] },
      remaining_risks: ['未覆盖边界场景'],
      next_steps: ['建议增加登录失败的边界测试'],
      runner_plan: {
        target_kind: 'local',
        execution_mode: 'legacy_harness',
        fallback_to: 'web_harness',
        fallback_reason: 'runner_execution_not_enabled',
      },
      changed_files: [{ path: 'frontend/src/Login.tsx', kind: 'modified', summary: '修复登录表单验证' }],
      duration_ms: 4200,
      intent: 'debug_fix',
      intent_label: '修复问题',
      goal: '修复登录页并测试',
    },
  },
  {
    id: 'evt-tl-timeline',
    type: 'run.artifact',
    thread_id: TASK_LIFECYCLE_RUN_ID,
    position: 6,
    created_at: '2026-05-30T00:00:06Z',
    data: {
      run_id: TASK_LIFECYCLE_RUN_ID,
      artifact_type: 'timeline',
      items: [
        { kind: 'tool', name: 'bash', status: 'completed', summary: '读取登录组件源码' },
        { kind: 'tool_result', name: 'bash', status: 'completed', summary: '找到验证逻辑缺陷' },
        { kind: 'tool', name: 'edit', status: 'completed', summary: '修复表单验证逻辑' },
        { kind: 'validation_summary', name: 'git-diff-check', status: 'passed', summary: 'no secrets detected' },
        { kind: 'validation_summary', name: 'go-test-short', status: 'passed', summary: 'all tests passed' },
      ],
    },
  },
  {
    id: 'evt-tl-validation-evidence',
    type: 'run.artifact',
    thread_id: TASK_LIFECYCLE_RUN_ID,
    position: 7,
    created_at: '2026-05-30T00:00:07Z',
    data: {
      run_id: TASK_LIFECYCLE_RUN_ID,
      artifact_type: 'validation_evidence',
      status: 'passed',
      summary: '2 passed, 0 failed',
      recommended: ['git-diff-check', 'go-test-short'],
      executed: [
        { id: 'git-diff-check', status: 'passed', summary: 'no secrets detected', duration_ms: 500 },
        { id: 'go-test-short', status: 'passed', summary: 'all tests passed', duration_ms: 3000 },
      ],
      skipped: [],
      next_action: 'review final report and remaining risks',
    },
  },
]

const REPORT_UNDERSTAND_SESSION_ID = 'report-understand-session'
const REPORT_UNDERSTAND_RUN_ID = 'report-understand-run'

const reportUnderstandSessions = [
  {
    id: REPORT_UNDERSTAND_SESSION_ID,
    title: 'Report Understand Smoke',
    message_count: 2,
    created_at: '2026-05-30T01:00:00Z',
    updated_at: '2026-05-30T01:01:00Z',
  },
]

const reportUnderstandMessages = [
  {
    id: 'msg-ru-user',
    role: 'user',
    content: '检查登录页面',
    created_at: 1780010000,
  },
  {
    id: 'msg-ru-assistant',
    role: 'assistant',
    content: '任务已完成，未运行自动验证。',
    created_at: 1780010001,
  },
]

const reportUnderstandEvents = [
  {
    id: 'evt-ru-done',
    type: 'task.run',
    thread_id: REPORT_UNDERSTAND_RUN_ID,
    position: 1,
    created_at: '2026-05-30T01:00:01Z',
    data: { run_id: REPORT_UNDERSTAND_RUN_ID, status: 'done', message: 'done', timestamp_ms: 1780010001000 },
  },
  {
    id: 'evt-ru-report',
    type: 'run.report',
    thread_id: REPORT_UNDERSTAND_RUN_ID,
    position: 2,
    created_at: '2026-05-30T01:00:02Z',
    data: {
      run_id: REPORT_UNDERSTAND_RUN_ID,
      status: 'done',
      summary: '任务已完成，未运行自动验证。',
      retry_count: 0,
      validation: { status: 'not_run', counts: {}, results: [] },
      remaining_risks: ['未运行自动验证'],
      next_steps: ['按任务类型补充人工或自动验证。'],
      intent: 'debug_fix',
      intent_label: '修复问题',
      goal: '检查登录页面',
      duration_ms: 1500,
    },
  },
]

async function main() {
  if (!['skeleton', 'session-restore', 'run-details', 'left-tree', 'workspace-lazy-tree', 'interaction-performance', 'interaction-polish', 'lazy-loading', 'release-local-runner', 'release-optional-smokes', 'task-lifecycle', 'report-understandability', 'daily-workflow', 'collaboration-layout'].includes(SCENARIO)) {
    throw new Error(`Unknown smoke scenario: ${SCENARIO}`)
  }

  await withTimeout(runSmokeMain(), 60000, 'smoke runner timed out')
}

async function runSmokeMain() {
  smokePort = REQUESTED_PORT || await findFreePort(HOST)
  baseUrl = `http://${HOST}:${smokePort}`
  step('start vite')
  const vite = startVite()
  try {
    step('wait for vite')
    await waitForVite()
    step('run browser smoke')
    if (SCENARIO === 'interaction-performance') {
      await runInteractionPerformanceSmoke()
    } else {
      await runSkeletonSmoke()
    }
  } finally {
    step('stop vite')
    await stopVite(vite)
  }
}

async function runInteractionPerformanceSmoke() {
  const viewports = [
    { name: 'desktop', width: 1366, height: 900 },
    { name: 'narrow', width: 760, height: 900 },
  ]
  const browser = await chromium.launch()
  const results = []
  try {
    for (let round = 1; round <= INTERACTION_REPEAT; round += 1) {
      for (const viewport of viewports) {
        results.push(...await runInteractionPerformanceViewport(browser, viewport, round))
      }
    }
  } finally {
    await browser.close()
  }
  const suffix = INTERACTION_REPEAT > 1 ? ` repeat=${INTERACTION_REPEAT} median` : ''
  console.log(`smoke:${SCENARIO}:ok ${baseUrl}${suffix} ${formatPerfResults(results)}`)
}

async function runInteractionPerformanceViewport(browser, viewport, round) {
  step(`interaction performance ${viewport.name} round ${round}`)
  const page = await browser.newPage({ viewport: { width: viewport.width, height: viewport.height } })
  const consoleErrors = []
  const pageErrors = []
  const requestFailures = []
  const longTasks = []

  page.on('console', (message) => {
    if (message.type() === 'error' && !isIgnoredConsoleError(message.text())) consoleErrors.push(message.text())
  })
  page.on('pageerror', (error) => pageErrors.push(error.message))
  page.on('requestfailed', (request) => requestFailures.push(`${request.method()} ${request.url()}: ${request.failure()?.errorText || 'failed'}`))
  await page.addInitScript(() => {
    window.__alaricLongTasks = []
    try {
      const observer = new PerformanceObserver((list) => {
        for (const entry of list.getEntries()) {
          window.__alaricLongTasks.push({ name: entry.name, duration: entry.duration })
        }
      })
      observer.observe({ type: 'longtask', buffered: true })
    } catch {
      window.__alaricLongTasksUnsupported = true
    }
  })
  await installRoutes(page)

  try {
    const metrics = []
    await measure(metrics, viewport.name, 'initial-load', 8000, async () => {
      await page.goto(baseUrl, { waitUntil: 'domcontentloaded', timeout: 30000 })
      await expectVisibleText(page, 'Alaric')
    })
    if (viewport.name === 'narrow') {
      await measure(metrics, viewport.name, 'mobile-open-sidebar', 2000, async () => {
        await page.locator('header button').first().click({ timeout: 10000 })
        await expectVisibleText(page, 'P3-22A Smoke Fixture')
      })
    }
    await measure(metrics, viewport.name, 'select-session', 3000, async () => {
      await clickVisibleButton(page, 'P3-22A Smoke Fixture')
      await expectVisibleText(page, 'smoke final report')
    })
    await measure(metrics, viewport.name, 'open-workspace-panel', 3000, async () => {
      if (viewport.name === 'narrow') {
        const sidebar = page.locator('aside.mobile-panel.left.open')
        await measureDetail(metrics, viewport.name, 'workspace.mobile-sidebar', async () => {
          await page.locator('header button').first().click({ timeout: 10000 })
          await sidebar.waitFor({ state: 'visible', timeout: 10000 })
        })
        await measureDetail(metrics, viewport.name, 'workspace.click-tab', async () => {
          const workspaceButton = sidebar.locator('button[title="工作区"]')
          await workspaceButton.waitFor({ state: 'visible', timeout: 10000 })
          await workspaceButton.click({ timeout: 10000 })
        })
        await measureDetail(metrics, viewport.name, 'workspace.select-root', async () => {
          const firstWorkspaceItem = sidebar.locator('div.flex-1.overflow-y-auto button').first()
          await firstWorkspaceItem.waitFor({ state: 'visible', timeout: 10000 })
          await firstWorkspaceItem.click({ timeout: 10000 })
        })
      } else {
        await measureDetail(metrics, viewport.name, 'workspace.click-tab', async () => {
          await clickVisibleButton(page, '工作区')
        })
      }
      await measureDetail(metrics, viewport.name, 'workspace.wait-readme', async () => {
        await expectVisibleText(page, 'README.md')
      })
    })
    await measure(metrics, viewport.name, 'expand-workspace-dir', 3000, async () => {
      await page.getByRole('button', { name: /src/ }).click({ timeout: 10000 })
      await expectVisibleText(page, 'lazy-child.ts')
    })
    await measure(metrics, viewport.name, 'open-readme-file', 5000, async () => {
      await page.getByRole('button', { name: /README\.md/ }).click({ timeout: 10000 })
      await expectVisibleText(page, 'smoke workspace readme')
    })
    await measure(metrics, viewport.name, 'open-run-details', 4000, async () => {
      if (viewport.name === 'narrow') {
        await page.locator('header button').first().click({ timeout: 10000 })
        const sidebar = page.locator('aside.mobile-panel.left.open')
        await sidebar.waitFor({ state: 'visible', timeout: 10000 })
        const toolsButton = sidebar.locator('button[title="工具"]')
        await toolsButton.waitFor({ state: 'visible', timeout: 10000 })
        await toolsButton.click({ timeout: 10000 })
      }
      if (viewport.name === 'narrow') {
        const sidebar = page.locator('aside.mobile-panel.left.open')
        const eventsButton = sidebar.locator('div.flex-1.overflow-y-auto button').last()
        await eventsButton.waitFor({ state: 'visible', timeout: 10000 })
        await eventsButton.click({ timeout: 10000 })
      } else {
        await clickVisibleButton(page, '工具')
        await clickVisibleButton(page, '事件')
      }
      await expectVisibleText(page, 'smoke final report')
      await expectVisibleTextInScrolledView(page, 'Cloud manifest')
      if (viewport.name === 'narrow') {
        await assertRetryPolicyDetails(page)
      }
    })

    const taskEntries = await page.evaluate(() => Array.isArray(window.__alaricLongTasks) ? window.__alaricLongTasks : [])
    longTasks.push(...taskEntries.filter((task) => Number(task.duration) >= LONG_TASK_THRESHOLD_MS))
    if (longTasks.length > 0) {
      throw new Error(`Interaction performance found long tasks: ${JSON.stringify(longTasks.slice(0, 5))}`)
    }
    if (consoleErrors.length > 0 || pageErrors.length > 0 || requestFailures.length > 0) {
      throw new Error(`Interaction performance browser errors:\nconsole=${JSON.stringify(consoleErrors)}\npage=${JSON.stringify(pageErrors)}\nrequest=${JSON.stringify(requestFailures)}`)
    }
    return metrics.map((metric) => ({ ...metric, round }))
  } finally {
    await page.close()
  }
}

async function measure(metrics, viewport, name, thresholdMs, action) {
  const started = performance.now()
  await action()
  const elapsed = performance.now() - started
  recordMetric(metrics, viewport, name, elapsed)
  if (elapsed > thresholdMs) {
    throw new Error(`${viewport} ${name} too slow: ${elapsed.toFixed(1)}ms > ${thresholdMs}ms`)
  }
}

async function measureDetail(metrics, viewport, name, action) {
  if (!INTERACTION_DETAIL) {
    await action()
    return
  }
  const started = performance.now()
  await action()
  recordMetric(metrics, viewport, name, performance.now() - started)
}

function recordMetric(metrics, viewport, name, elapsed) {
  metrics.push({ viewport, name, ms: Math.round(elapsed) })
}

function formatPerfResults(results) {
  if (INTERACTION_REPEAT <= 1) {
    return results.map((item) => `${item.viewport}.${item.name}=${item.ms}ms`).join(' ')
  }
  const grouped = new Map()
  for (const item of results) {
    const key = `${item.viewport}.${item.name}`
    const values = grouped.get(key) || []
    values.push(item.ms)
    grouped.set(key, values)
  }
  return Array.from(grouped.entries())
    .map(([key, values]) => `${key}=${median(values)}ms`)
    .join(' ')
}

function positiveInteger(raw, fallback) {
  const value = Number(raw || fallback)
  return Number.isInteger(value) && value > 0 ? value : fallback
}

function parseSmokePort(raw) {
  if (!raw) return null
  const value = Number(raw)
  if (!Number.isInteger(value) || value < 1 || value > 65535) {
    throw new Error(`ALARIC_SMOKE_PORT must be an integer from 1 to 65535, got: ${raw}`)
  }
  return value
}

function findFreePort(host) {
  return new Promise((resolve, reject) => {
    const server = createServer()
    server.unref()
    server.once('error', reject)
    server.listen(0, host, () => {
      const address = server.address()
      const port = typeof address === 'object' && address ? address.port : 0
      server.close((error) => {
        if (error) {
          reject(error)
          return
        }
        resolve(port)
      })
    })
  })
}

function median(values) {
  const sorted = [...values].sort((left, right) => left - right)
  const midpoint = Math.floor(sorted.length / 2)
  if (sorted.length % 2 === 1) return sorted[midpoint]
  return Math.round((sorted[midpoint - 1] + sorted[midpoint]) / 2)
}

function isIgnoredConsoleError(text) {
  return text.includes('Element already has context attribute')
}

async function clickVisibleButton(page, name) {
  const locator = page.getByRole('button', { name })
  const count = await locator.count()
  for (let i = 0; i < count; i += 1) {
    const candidate = locator.nth(i)
    const box = await candidate.boundingBox()
    if (!box) continue
    const viewport = page.viewportSize()
    if (!viewport) continue
    const inViewport = box.x + box.width > 0 && box.x < viewport.width && box.y + box.height > 0 && box.y < viewport.height
    if (inViewport) {
      await candidate.click({ timeout: 10000 })
      return
    }
  }
  await locator.first().click({ timeout: 10000 })
}

function startVite() {
  const viteBin = resolve(FRONTEND_DIR, 'node_modules', 'vite', 'bin', 'vite.js')
  const child = spawn(process.execPath, [viteBin, '--host', HOST, '--port', String(smokePort), '--strictPort'], {
    cwd: FRONTEND_DIR,
    env: { ...process.env, BROWSER: 'none' },
    stdio: ['ignore', 'pipe', 'pipe'],
  })

  child.stdout.on('data', (chunk) => {
    const text = String(chunk)
    if (process.env.ALARIC_SMOKE_VERBOSE === '1') process.stdout.write(text)
  })
  child.stderr.on('data', (chunk) => {
    const text = String(chunk)
    if (process.env.ALARIC_SMOKE_VERBOSE === '1') process.stderr.write(text)
  })
  return child
}

async function stopVite(child) {
  if (!child || child.killed) return
  if (process.platform === 'win32') {
    await killWindowsProcessTree(child.pid)
    return
  }
  child.kill('SIGTERM')
  const exited = await Promise.race([
    onceExit(child).then(() => true),
    delay(1500).then(() => false),
  ])
  if (!exited && !child.killed) {
    child.kill('SIGKILL')
    await Promise.race([onceExit(child), delay(1500)])
  }
}

function killWindowsProcessTree(pid) {
  if (!pid) return Promise.resolve()
  return new Promise((resolve) => {
    const killer = spawn('taskkill', ['/pid', String(pid), '/T', '/F'], { stdio: 'ignore' })
    killer.on('error', () => resolve())
    killer.on('exit', () => resolve())
  })
}

function onceExit(child) {
  return new Promise((resolve) => {
    if (child.exitCode !== null || child.signalCode !== null) {
      resolve()
      return
    }
    child.once('exit', resolve)
  })
}

async function waitForVite() {
  let lastError = ''
  for (let i = 0; i < 60; i += 1) {
    try {
      const response = await fetch(baseUrl)
      if (response.ok) return
      lastError = `HTTP ${response.status}`
    } catch (error) {
      lastError = error instanceof Error ? error.message : String(error)
    }
    await delay(500)
  }
  throw new Error(`Vite smoke server did not become ready at ${baseUrl}: ${lastError}`)
}

async function runSkeletonSmoke() {
  step('launch browser')
  const browser = await chromium.launch()
  const page = await browser.newPage({ viewport: { width: SCENARIO === 'collaboration-layout' ? 1440 : 1366, height: 900 } })
  const consoleErrors = []
  const pageErrors = []

  page.on('console', (message) => {
    if (message.type() === 'error' && !isIgnoredConsoleError(message.text())) consoleErrors.push(message.text())
  })
  page.on('pageerror', (error) => pageErrors.push(error.message))

  await installRoutes(page)
  if (SCENARIO === 'session-restore') {
    await page.addInitScript((sessionId) => {
      window.localStorage.setItem('alaric-current-session', sessionId)
    }, SESSION_ID)
  }
  try {
    step('goto app')
    await page.goto(baseUrl, { waitUntil: 'domcontentloaded', timeout: 30000 })
    if (SCENARIO !== 'session-restore' && SCENARIO !== 'interaction-polish') {
      step('click smoke session')
      const sessionTitle = SCENARIO === 'task-lifecycle'
        ? 'Task Lifecycle Smoke'
        : SCENARIO === 'report-understandability'
          ? 'Report Understand Smoke'
          : SCENARIO === 'collaboration-layout'
            ? '账号分析协作'
            : 'P3-22A Smoke Fixture'
      await clickVisibleButton(page, sessionTitle)
    }

    step('assert fixture text')
    if (SCENARIO === 'collaboration-layout') {
      await expectVisibleText(page, '账号分析协作')
      await expectVisibleText(page, '账号分析报告')
    } else if (SCENARIO === 'task-lifecycle') {
      await expectVisibleText(page, 'Task Lifecycle Smoke')
      await expectVisibleText(page, '任务已完成，所有验证通过')
    } else if (SCENARIO === 'report-understandability') {
      await expectVisibleText(page, 'Report Understand Smoke')
      await expectVisibleText(page, '任务已完成，未运行自动验证。')
    } else if (SCENARIO === 'interaction-polish') {
      await expectVisibleText(page, 'Alaric')
    } else {
      await expectVisibleText(page, 'P3-22A Smoke Fixture')
      await expectVisibleText(page, 'smoke final report')
    }
    if (SCENARIO === 'session-restore') {
      const storedSessionId = await page.evaluate(() => window.localStorage.getItem('alaric-current-session'))
      if (storedSessionId !== SESSION_ID) {
        throw new Error(`Session restore smoke lost stored session id: ${storedSessionId}`)
      }
    }
    if (SCENARIO === 'run-details') {
      await assertRunDetails(page)
    }
    if (SCENARIO === 'left-tree') {
      await assertLeftTree(page)
    }
    if (SCENARIO === 'workspace-lazy-tree') {
      await assertWorkspaceLazyTree(page)
    }
    if (SCENARIO === 'lazy-loading') {
      await assertLazyLoadingPaths(page)
    }
    if (SCENARIO === 'release-local-runner') {
      await assertReleaseLocalRunnerSmoke(page)
    }
    if (SCENARIO === 'release-optional-smokes') {
      await assertReleaseOptionalSmokes(page)
    }
    if (SCENARIO === 'task-lifecycle') {
      await assertTaskLifecycle(page)
    }
    if (SCENARIO === 'report-understandability') {
      await assertReportUnderstandability(page)
    }
    if (SCENARIO === 'daily-workflow') {
      await assertDailyWorkflow(page)
    }
    if (SCENARIO === 'collaboration-layout') {
      await assertCollaborationLayout(page)
    }
    if (SCENARIO === 'interaction-polish') {
      await assertInteractionPolish(page)
    }

    if (consoleErrors.length > 0 || pageErrors.length > 0) {
      throw new Error(`Browser smoke errors:\nconsole=${JSON.stringify(consoleErrors)}\npage=${JSON.stringify(pageErrors)}`)
    }

    console.log(`smoke:${SCENARIO}:ok ${baseUrl}`)
  } finally {
    step('close browser')
    await browser.close()
  }
}

async function assertLeftTree(page) {
  step('assert left tree controls')
  const sessionButton = page.getByRole('button', { name: 'P3-22A Smoke Fixture' })
  await sessionButton.waitFor({ state: 'visible', timeout: 10000 })
  const row = sessionButton.locator('xpath=..')
  await row.getByRole('button', { name: '归档' }).waitFor({ state: 'attached', timeout: 10000 })
  await row.getByRole('button', { name: '删除会话' }).waitFor({ state: 'attached', timeout: 10000 })

  const nestedButtonCount = await page.locator('button button').count()
  if (nestedButtonCount > 0) {
    throw new Error(`LeftTree smoke found nested button count=${nestedButtonCount}`)
  }
}

async function assertWorkspaceLazyTree(page) {
  step('open workspace panel')
  await page.getByRole('button', { name: '工作区' }).click({ timeout: 10000 })
  await expectVisibleText(page, 'src')
  if (await page.getByText('lazy-child.ts', { exact: false }).count() > 0) {
    throw new Error('workspace lazy tree child should not be visible before expanding src')
  }
  step('expand lazy directory')
  await page.getByRole('button', { name: /src/ }).click({ timeout: 10000 })
  await expectVisibleText(page, 'lazy-child.ts')
}

async function assertLazyLoadingPaths(page) {
  step('assert markdown renderer loaded')
  await expectVisibleText(page, 'lazyLoadingSmoke')

  step('switch language to english')
  await page.evaluate(() => document.dispatchEvent(new CustomEvent('alaric-open-settings')))
  await expectVisibleText(page, '语言')
  await clickVisibleButton(page, 'English')
  await expectVisibleText(page, 'Settings')
  await clickVisibleButton(page, 'Done')

  step('open terminal panel')
  await page.keyboard.press('Control+J')
  await expectVisibleText(page, 'Terminal')
  await page.locator('.xterm').first().waitFor({ state: 'visible', timeout: 10000 })

  step('open workspace file and editor')
  await clickVisibleButton(page, 'Workspace')
  await expectVisibleText(page, 'README.md')
  await page.getByRole('button', { name: /README\.md/ }).click({ timeout: 10000 })
  await expectVisibleText(page, 'smoke workspace readme')
  await page.locator('.monaco-editor').first().waitFor({ state: 'visible', timeout: 15000 })
}

async function assertRunDetails(page) {
  step('open changes task evidence')
  const started = performance.now()
  await openContextTab(page, 'changes')
  await expectVisibleText(page, '最近任务证据')
  await expectVisibleText(page, '任务验证')
  await expectVisibleText(page, 'git restore --worktree')
  await clickVisibleButton(page, '打开 Run Details 查看完整任务证据')

  step('assert run details text')
  await expectVisibleText(page, '交付摘要')
  await assertRestoredResearchRunCard(page)
  await expectVisibleText(page, '编辑闭环')
  await expectVisibleText(page, 'git restore --worktree')
  await expectVisibleText(page, '本轮结论')
  await expectVisibleText(page, '错误提示')
  await expectVisibleText(page, 'Provider 未配置')
  await expectVisibleText(page, '检查并配置：ALARIC_CLOUD_TOKEN')
  await expectVisibleText(page, '验证失败')
  await expectVisibleText(page, '恢复计划')
  await expectVisibleText(page, '复跑命令')
  await expectVisibleText(page, '下一步动作')
  await expectVisibleText(page, '变更文件')
  await expectVisibleText(page, '验证建议')
  await expectVisibleText(page, '自动重试')
  await expectVisibleText(page, '重试后仍需修复失败验证项')
  await expectVisibleText(page, '阻断原因')
  await assertRetryPolicyDetails(page)
  await expectVisibleText(page, 'validation failed')
  await expectVisibleText(page, 'timeline, diff_summary')
  await expectVisibleText(page, 'runner_execution_not_enabled')
  await expectVisibleText(page, 'missing_provider')
  await expectVisibleText(page, 'timeout')
  await expectVisibleText(page, 'legacy_harness')
  await expectVisibleText(page, 'unavailable')
  await expectVisibleText(page, 'Cloud manifest')
  await expectVisibleText(page, 'Handshake 健康度')
  await expectVisibleText(page, 'network_timeout')
  await expectVisibleText(page, 'ALARIC_CLOUD_TOKEN')
  await expectVisibleText(page, 'dry_run_only')
  await expectVisibleText(page, 'manifest_denied_files_present')
  await expectVisibleText(page, 'resolve cloud runner review blockers; do not upload workspace')
  await expectVisibleText(page, 'resolve adapter readiness blockers; do not upload workspace')
  await expectVisibleText(page, 'resolve approval preview blockers; no approval is saved and upload remains disabled')
  await expectVisibleText(page, '请求信封')
  await expectVisibleText(page, 'resolve provider request envelope blockers; do not upload workspace or create remote jobs')
  await expectVisibleText(page, 'provider_credentials')
  await expectVisibleText(page, 'remote_execution')
  await expectVisibleText(page, 'review denied files before provider setup')
  await expectVisibleText(page, 'sensitive path is excluded')
  await expectVisibleText(page, '证据详情')
  if (process.env.ALARIC_SMOKE_SCREENSHOT) {
    await page.screenshot({ path: process.env.ALARIC_SMOKE_SCREENSHOT, fullPage: true })
  }
  const elapsed = performance.now() - started
  if (elapsed > 2500) {
    throw new Error(`run details first paint too slow: ${elapsed.toFixed(1)}ms > 2500ms`)
  }
  await page.getByRole('tab', { name: '文件' }).last().click({ timeout: 10000 })
  await expectVisibleText(page, 'smoke fixture skeleton')
  await page.getByRole('tab', { name: '本次 Diff' }).last().click({ timeout: 10000 })
  await expectVisibleText(page, 'new smoke line')
}

async function assertRestoredResearchRunCard(page) {
  step('assert restored research run card')
  const expectedTexts = [
    '研究完成度',
    '样本 12 / 20',
    '来源 3',
    '维度 3 / 4',
    '交付物 3 / 5',
    '仍缺 8 个作品样本',
    '受众推断证据不足',
    '继续读取剩余作品并补全受众与下一条内容建议',
    '未完成',
    '继续执行中',
  ]
  const bodyText = await page.locator('body').innerText({ timeout: 5000 })
  const missing = expectedTexts.filter((text) => !bodyText.includes(text))
  if (missing.length > 0) {
    throw new Error(`restored research RunCard contract missing=${JSON.stringify(missing)}`)
  }

  const incompleteBadge = page.getByText('未完成', { exact: true }).first()
  const continuingBadge = page.getByText('继续执行中', { exact: true }).first()
  const incompleteColor = await incompleteBadge.evaluate((node) => getComputedStyle(node).color).catch(() => '')
  const continuingColor = await continuingBadge.evaluate((node) => getComputedStyle(node).color).catch(() => '')
  const expectedIncompleteColor = await resolvedThemeColor(page, '--orange')
  const expectedContinuingColor = await resolvedThemeColor(page, '--accent')
  const colorMismatches = []
  if (incompleteColor && expectedIncompleteColor && incompleteColor !== expectedIncompleteColor) {
    colorMismatches.push(`incomplete=${incompleteColor}, expected=${expectedIncompleteColor}`)
  }
  if (continuingColor && expectedContinuingColor && continuingColor !== expectedContinuingColor) {
    colorMismatches.push(`continuing=${continuingColor}, expected=${expectedContinuingColor}`)
  }

  if (colorMismatches.length > 0) {
    throw new Error(`restored research RunCard contract colors=${JSON.stringify(colorMismatches)}`)
  }
}

async function resolvedThemeColor(page, variable) {
  return page.evaluate((name) => {
    const probe = document.createElement('span')
    probe.style.color = `var(${name})`
    probe.style.position = 'fixed'
    probe.style.pointerEvents = 'none'
    document.body.appendChild(probe)
    const color = getComputedStyle(probe).color
    probe.remove()
    return color
  }, variable)
}

async function assertRetryPolicyDetails(page) {
  await expectVisibleText(page, 'validation_not_run')
  await expectVisibleText(page, 'retry_policy')
  await expectVisibleText(page, 'planned validation did not run and can be retried without changing files')
  await expectVisibleText(page, 'run planned validation command')
}

async function assertDailyWorkflow(page) {
  step('assert changes and large diff summary')
  await openContextTab(page, 'changes')
  await expectVisibleText(page, '当前 Git 变更')
  await expectVisibleText(page, '最近任务证据')
  await expectVisibleText(page, 'frontend/src/large-fixture-01.ts')

  step('assert validation and maintenance panel')
  await openContextTab(page, 'diagnostics')
  await expectVisibleText(page, '系统健康概览')
  await expectVisibleText(page, '本地维护')
  await expectVisibleText(page, '旧用量')
  await expectVisibleText(page, '清理旧数据')

  step('assert cost long-session signals')
  await openContextTab(page, 'cost')
  await expectVisibleText(page, '成本分析')
  await expectVisibleText(page, '缓存健康')
  await expectVisibleText(page, '用量窗口')

  step('assert extension manager health')
  await openContextTab(page, 'extensions')
  await expectVisibleText(page, '扩展管理')
  await expectVisibleText(page, 'filesystem')
  await expectVisibleText(page, 'Dry-run')
}

async function assertCollaborationLayout(page) {
  step('switch to collaboration mode')
  await page.getByRole('button', { name: '协作', exact: true }).click({ timeout: 10000 })
  const screenshotPath = process.env.ALARIC_SMOKE_SCREENSHOT
  if (screenshotPath) {
    await page.screenshot({ path: screenshotPath.replace(/\.png$/i, '-mode.png'), fullPage: true })
  }
  await expectVisibleText(page, '协作结果')
  await expectVisibleText(page, '任务过程')

  const runCards = page.locator('.taskrun-card')
  const runCardCount = await runCards.count()
  if (runCardCount !== 1) {
    throw new Error(`collaboration layout expected one RunCard, got ${runCardCount}`)
  }

  step('open evidence panel')
  await page.getByRole('button', { name: /证据与素材，共 2 项/ }).click({ timeout: 10000 })
  await expectVisibleText(page, '本次协作使用的网页、截图和工具结果')
  await expectVisibleText(page, '已读取公开主页')

  if (screenshotPath) {
    await page.screenshot({ path: screenshotPath, fullPage: true })
  }

  step('assert collaboration mobile layout')
  await page.setViewportSize({ width: 390, height: 844 })
  await expectVisibleText(page, '账号分析报告')
  const hasHorizontalOverflow = await page.evaluate(() => document.documentElement.scrollWidth > document.documentElement.clientWidth)
  if (hasHorizontalOverflow) {
    throw new Error('collaboration mobile layout has horizontal overflow')
  }
  await page.getByRole('button', { name: /证据与素材，共 2 项/ }).click({ timeout: 10000 })
  await page.locator('aside.mobile-panel.right.open').waitFor({ state: 'visible', timeout: 10000 })
  if (screenshotPath) {
    await page.screenshot({ path: screenshotPath.replace(/\.png$/i, '-mobile.png'), fullPage: true })
  }
}

async function assertInteractionPolish(page) {
  step('assert task launcher fills composer and opens context')
  await clickVisibleButton(page, '看变更')
  await expectVisibleText(page, '已填入任务：看变更')
  await expectVisibleText(page, '当前 Git 变更')
  await expectVisibleText(page, 'frontend/src/large-fixture-01.ts')
  await expectVisibleText(page, '准备发送')
  const textarea = page.locator('textarea').first()
  const value = await textarea.inputValue({ timeout: 10000 })
  if (!value.includes('复盘当前 Git 变更')) {
    throw new Error(`interaction polish smoke expected review prompt in composer, got: ${value}`)
  }

  step('assert command center opens workbench paths')
  await page.keyboard.press('Control+K')
  await expectVisibleText(page, '聚焦输入框')
  await page.locator('input[placeholder="搜索会话、文件、命令、Goal..."]').fill('目标')
  await page.getByRole('option', { name: /打开目标追踪/ }).click({ timeout: 10000 })
  await expectVisibleText(page, '目标追踪')
}

async function openContextTab(page, tab) {
  await ensureRightContextOpen(page)
  await page.evaluate((target) => {
    document.dispatchEvent(new CustomEvent('alaric-open-context-tab', { detail: { tab: target } }))
  }, tab)
}

async function ensureRightContextOpen(page) {
  const showRightPanel = page.getByRole('button', { name: /显示右侧观察区|Show right inspector/ }).first()
  if (await showRightPanel.count()) {
    await showRightPanel.click({ timeout: 10000 })
    await page.waitForTimeout(100)
  }
}

async function assertTaskLifecycle(page) {
  step('open events panel')
  await clickVisibleButton(page, '工具')
  await clickVisibleButton(page, '事件')

  step('assert task lifecycle run details')
  await expectVisibleText(page, '任务已完成，所有验证通过')
  await expectVisibleText(page, '编辑闭环')
  await expectVisibleText(page, '本轮结论')

  step('assert remaining risks and next steps')
  await expectVisibleText(page, '未覆盖边界场景')
  await expectVisibleText(page, '建议增加登录失败的边界测试')

  step('assert timeline and evidence tabs')
  await expectVisibleText(page, '证据详情')
  const evidenceTabs = page.getByRole('tablist', { name: '证据详情' }).first()
  await evidenceTabs.getByRole('tab', { name: '文件', exact: true }).click({ timeout: 10000 })
  await expectVisibleText(page, '修复登录表单验证')
}

async function assertReportUnderstandability(page) {
  step('assert chat stream shows localized validation status')
  await expectVisibleText(page, '任务已完成，未运行自动验证。')

  step('open events panel')
  await clickVisibleButton(page, '工具')
  await clickVisibleButton(page, '事件')

  step('assert run details shows 未验证 not raw not_run')
  await expectVisibleText(page, '未验证')

  step('assert remaining risks visible')
  await expectVisibleText(page, '未运行自动验证')
}

async function assertReleaseLocalRunnerSmoke(page) {
  step('open release checklist')
  await page.getByRole('button', { name: '工具', exact: true }).click({ timeout: 10000 })
  await page.getByRole('button', { name: '诊断' }).click({ timeout: 10000 })

  await runReleaseChecklistRow(page, {
    id: 'local-runner-smoke',
    title: 'Local runner smoke',
    description: 'Run the explicit gated local runner Web smoke',
  })

  step('assert release POST payload')
  await expectVisibleText(page, '通过')
  assertSingleReleasePost('local-runner-smoke')
}

  async function assertReleaseOptionalSmokes(page) {
  step('open release checklist')
  await page.getByRole('button', { name: '工具', exact: true }).click({ timeout: 10000 })
  await page.getByRole('button', { name: '诊断' }).click({ timeout: 10000 })

  await runReleaseChecklistRow(page, {
    id: 'local-runner-smoke',
    title: 'Local runner smoke',
    description: 'Run the explicit gated local runner Web smoke',
  })
  await runReleaseChecklistRow(page, {
    id: 'frontend-ui-smoke',
    title: 'Frontend UI smoke',
    description: 'Run optional local browser smoke checks',
  })

    step('assert optional release POST payloads')
    await expectVisibleText(page, '通过')
    await expectVisibleText(page, '复跑计划')
    await expectVisibleText(page, '复核项')
    await expectVisibleText(page, '发布健康矩阵')
    await expectVisibleText(page, 'Local runner 默认开启')
    await expectVisibleText(page, 'local_runner_config_disabled_or_legacy')
    await expectVisibleText(page, 'cloud_no_upload_review')
    await expectVisibleText(page, 'Cloud manifest')
    await expectVisibleText(page, 'Handshake 健康度')
    await expectVisibleText(page, 'not_configured')
    await expectVisibleText(page, 'ALARIC_CLOUD_TOKEN')
    await expectVisibleText(page, 'manifest_denied_files_present')
    await expectVisibleText(page, 'review manifest denied reasons and cloud runner metadata before provider adapter work')
    await expectVisibleText(page, 'resolve adapter readiness blockers; do not upload workspace')
    await expectVisibleText(page, 'resolve approval preview blockers; no approval is saved and upload remains disabled')
    await expectVisibleText(page, '请求信封')
    await expectVisibleText(page, 'review provider request envelope gaps before adapter work; no network request is sent')
    await expectVisibleText(page, 'workspace_upload')
    await expectVisibleText(page, 'remote_execution')
    await expectVisibleText(page, 'review denied files before provider setup')
    assertSingleReleasePost('local-runner-smoke')
    assertSingleReleasePost('frontend-ui-smoke')
  }

async function runReleaseChecklistRow(page, { title, description }) {
  step(`assert release row ${title}`)
  await expectVisibleText(page, title)
  const row = page.locator('div.rounded').filter({ hasText: title }).filter({ hasText: description }).first()
  await row.getByRole('button', { name: '运行' }).click({ timeout: 10000 })
}

function assertSingleReleasePost(id) {
  const selected = releasePostBodies.find((body) => Array.isArray(body.ids) && body.ids.length === 1 && body.ids[0] === id)
  if (!selected) {
    throw new Error(`release optional smoke did not post only ${id}: ${JSON.stringify(releasePostBodies)}`)
  }
}

async function installRoutes(page) {
  await page.route('**/api/**', async (route) => {
    const request = route.request()
    const url = new URL(request.url())
    const path = url.pathname.replace(/^\/api/, '')
    const method = request.method()

    if (method === 'GET' && path === '/status') return json(route, statusResponse())
    if (method === 'POST' && path === '/status') return json(route, { ok: true })
    if (method === 'GET' && path === '/settings') return json(route, settingsResponse())
    if (method === 'POST' && path === '/settings') return json(route, { ok: true })
    if (method === 'GET' && path === '/release/checklist') return json(route, releaseChecklistResponse())
    if (method === 'POST' && path === '/release/checklist') {
      let body = {}
      try {
        body = request.postDataJSON()
      } catch {
        body = {}
      }
      releasePostBodies.push(body)
      return json(route, releaseChecklistResponse(body.ids))
    }
    if (method === 'GET' && path === '/sessions') return json(route, scenarioSessionsResponse(url))
    if (method === 'GET' && path === '/session') return json(route, scenarioSessionResponse(url))
    if (method === 'DELETE' && path === '/session') return json(route, { ok: true })
    if (method === 'GET' && path === '/session/events') return json(route, { events: scenarioEvents() })
    if (method === 'GET' && path === '/git/diff') return json(route, gitDiffResponse(url))
    if (method === 'GET' && path === '/usage') return json(route, usageResponse())
    if (method === 'GET' && path === '/maintenance') return json(route, maintenanceResponse())
    if (method === 'POST' && path === '/maintenance') {
      let body = {}
      try {
        body = request.postDataJSON()
      } catch {
        body = {}
      }
      return json(route, maintenanceResponse(body.confirm ? 'run' : 'preview'))
    }
    if (method === 'GET' && path === '/extensions/summary') return json(route, extensionsSummaryResponse())
    if (method === 'POST' && path === '/extensions/dry-run') return json(route, extensionDryRunResponse())
    if (method === 'GET' && path === '/triggers/history') return json(route, triggerHistoryResponse())
    if (method === 'GET' && path === '/workspace/tree') return json(route, workspaceTreeResponse(url))
    if (method === 'GET' && path === '/workspace/file') return json(route, workspaceFileResponse(url))
    if (method === 'GET' && path === '/audit/export') return json(route, auditExportResponse())

    return json(route, { ok: true })
  })
}

function json(route, body) {
  return route.fulfill({
    status: 200,
    contentType: 'application/json',
    body: JSON.stringify(body),
  })
}

function statusResponse() {
  return {
    ok: true,
    version: 'smoke',
    model: 'smoke-model',
    provider: 'local-fixture',
    working_dir: 'D:/AI/github-smoke-fixture',
  }
}

function settingsResponse() {
  return {
    storyline_enabled: true,
    achievements_enabled: false,
    mcp_enabled: false,
    health_report_enabled: true,
    digest_enabled: false,
    context_hints_enabled: false,
    review_enabled: false,
    war_room_enabled: false,
    workshop_enabled: false,
    memory_enabled: false,
    release_notes_enabled: false,
    approval_mode: 'manual',
    auto_approve_safe: false,
    auto_run_heavy_validation: false,
  }
}

function releaseChecklistResponse(selectedIds = []) {
  const selected = Array.isArray(selectedIds) ? selectedIds : []
  const runs = releaseRuns().map((run) => {
    if (selected.includes(run.definition.id)) {
      return {
        ...run,
        status: 'passed',
        duration: 120000000,
        summary: releaseSelectedSummary(run.definition.id),
        started_at: '2026-05-28T00:02:00Z',
        finished_at: '2026-05-28T00:02:01Z',
      }
    }
    return run
  })
  return {
    checklist: { runs },
    preflight: releasePreflight(runs),
  }
}

function releaseSelectedSummary(id) {
  if (id === 'local-runner-smoke') return 'local runner smoke passed\nTestWebStartLocalRunnerSmoke'
  if (id === 'frontend-ui-smoke') return 'Frontend UI smoke passed\nsmoke:ui'
  return 'ok'
}

function releaseRuns() {
  return [
    releaseRun('go-build', 'Go build', 'Compile all Go packages.', true, 'passed', 'ok'),
    releaseRun('secret-scan', 'Secret scan', 'Scan the current diff for key-like secrets and direct credential values.', true, 'passed', 'no secrets detected'),
    releaseRun('local-runner-preflight', 'Local runner preflight', 'Check local runner readiness metadata without starting a task.', false, 'skipped', 'decision: local runner disabled by current settings; review whether this is intentional or legacy configuration'),
    releaseRun('local-runner-smoke', 'Local runner smoke', 'Run the explicit gated local runner Web smoke with redacted local test data.', false, 'pending', ''),
    releaseRun('frontend-ui-smoke', 'Frontend UI smoke', 'Run optional local browser smoke checks for the React UI using redacted fixtures.', false, 'skipped', 'not selected'),
  ]
}

function gitDiffResponse(url) {
  const filePath = url.searchParams.get('path')
  if (filePath) {
    return {
      ok: true,
      path: filePath,
      source: 'worktree',
      added: 80,
      removed: 20,
      lines: Array.from({ length: 120 }, (_, index) => ({
        kind: index % 5 === 0 ? 'add' : index % 7 === 0 ? 'remove' : 'context',
        text: `daily workflow large diff line ${index}`,
      })),
    }
  }
  return {
    ok: true,
    files: Array.from({ length: 18 }, (_, index) => ({
      file: `frontend/src/large-fixture-${String(index + 1).padStart(2, '0')}.ts`,
      kind: index % 4 === 0 ? 'added' : 'modified',
      additions: 30 + index,
      deletions: index % 3,
    })),
  }
}

function usageResponse() {
  const usage = {
    calls: 8,
    input_tokens: 120000,
    output_tokens: 18000,
    cache_read_tokens: 42000,
    cache_creation_tokens: 9000,
    cost: 0.42,
    cache_hit_rate: 0.35,
    cache_reusable_rate: 0.425,
  }
  return {
    session_cost: 0.12,
    today_cost: 0.18,
    month_cost: 0.42,
    session_usage: { ...usage, calls: 2, cost: 0.12 },
    today_usage: { ...usage, calls: 4, cost: 0.18 },
    month_usage: usage,
    cache_hit_rate: usage.cache_hit_rate,
    cache_reusable_rate: usage.cache_reusable_rate,
    cache_read_tokens: usage.cache_read_tokens,
    cache_creation_tokens: usage.cache_creation_tokens,
    input_tokens: usage.input_tokens,
    output_tokens: usage.output_tokens,
    by_model: { 'deepseek-v4-flash': 0.42 },
  }
}

function maintenanceResponse(mode = 'preview') {
  return {
    ok: true,
    mode,
    requires_confirm: mode === 'preview',
    summary: {
      retention_days: 30,
      cutoff_unix: 1780000000,
      low_value_event_types: ['agent.tool_result', 'usage', 'context.transform'],
      old_low_value_events: 12,
      old_low_importance_memory: 3,
      old_usage_logs: 9,
      deleted_events: mode === 'run' ? 12 : 0,
      deleted_memory: mode === 'run' ? 3 : 0,
      deleted_usage_logs: mode === 'run' ? 9 : 0,
      vacuum_requested: false,
      vacuumed: false,
      size_before_bytes: 4200000,
      size_after_bytes: 4200000,
    },
  }
}

function extensionsSummaryResponse() {
  return {
    summary: { total: 2, attention: 0, mcp: 1, skills: 1, plugins: 0, commands: 0 },
    items: [
      {
        id: 'mcp:filesystem',
        type: 'mcp',
        name: 'filesystem',
        source: 'stdio',
        status: 'ready',
        enabled: true,
        risk: 'low',
        health: '已连接。',
        tool_count: 5,
        resource_count: 1,
        actions: ['dry-run', 'toggle'],
      },
      {
        id: 'skill:repo-scan',
        type: 'skill',
        name: 'repo-scan',
        source: 'skills',
        status: 'ready',
        enabled: true,
        risk: 'low',
        health: '已加载。',
        actions: ['inspect'],
      },
    ],
  }
}

function extensionDryRunResponse() {
  return {
    ok: true,
    id: 'mcp:filesystem',
    status: 'passed',
    checks: [
      { name: 'enabled', status: 'passed', message: '当前允许启用。' },
      { name: 'entry', status: 'passed', message: 'stdio' },
    ],
  }
}

function releaseRun(id, title, description, required, status, summary) {
  return {
    definition: {
      id,
      title,
      kind: 'action',
      description,
      required,
    },
    status,
    duration: status === 'pending' ? 0 : 1000000,
    summary,
  }
}

  function releasePreflight(runs) {
    const failed = runs.filter((run) => run.status === 'failed').map((run) => ({
      id: run.definition.id,
    title: run.definition.title,
    required: run.definition.required,
    status: run.status,
    summary: run.summary,
    }))
    const reviewItems = [
      {
        id: 'local-runner-preflight',
        title: 'Local runner preflight',
        required: false,
        status: 'skipped',
        reason: 'decision: local runner disabled by current settings; review whether this is intentional or legacy configuration',
        action: '确认 local_runner_enabled=false 是有意配置还是旧配置遗留；若非有意，恢复默认开启并复跑 preflight。',
      },
      ...failed
        .filter((run) => !run.required)
        .map((run) => ({
          id: run.id,
          title: run.title,
          required: false,
          status: run.status,
          reason: run.summary,
          action: '复核该可选项；它不阻断 required preflight。',
        })),
    ]
    const requiredRuns = runs.filter((run) => run.definition.required)
    const requiredStatus = requiredRuns.some((run) => run.status === 'failed') ? 'failed' : 'passed'
    const checklistStatus = failed.length > 0 ? 'failed' : runs.some((run) => run.status === 'pending') ? 'pending' : 'passed'
  return {
    overall_status: requiredStatus === 'passed' ? 'ready' : 'blocked',
    checklist_status: checklistStatus,
    required_status: requiredStatus,
    counts: runs.reduce((acc, run) => {
      acc[run.status] = (acc[run.status] || 0) + 1
      return acc
    }, {}),
    failed,
    local_runner: {
      id: 'local-runner-preflight',
      title: 'Local runner preflight',
      required: false,
      status: 'skipped',
      summary: 'decision: local runner disabled by current settings; review whether this is intentional or legacy configuration',
    },
    cloud_runner: {
      status: 'not_configured',
      readiness_gate: 'not_configured',
      remote_write: false,
      required_env: ['ALARIC_CLOUD_TOKEN'],
      required_env_present: { ALARIC_CLOUD_TOKEN: true },
      handshake_health: {
        status: 'skipped',
        category: 'not_configured',
        severity: 'info',
        reason: 'cloud_runner_disabled',
        next_action: 'keep local execution or configure cloud runner metadata',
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
        required_env_present: { ALARIC_CLOUD_TOKEN: true },
        manifest_status: 'dry_run_only',
        handshake_health_status: 'skipped',
        approval_preview_status: 'blocked',
        blocked_reasons: ['missing_provider', 'adapter_readiness_not_ready', 'approval_preview_not_ready'],
        next_action: 'review provider request envelope gaps before adapter work; no network request is sent',
      },
      manifest: {
        summary: {
          status: 'dry_run_only',
          allowed_files: 2,
          denied_files: 1,
          total_bytes: 2048,
          truncated: false,
          next_action: 'review denied files before provider setup',
        },
        allowed_files: [
          { path: 'frontend/src/App.tsx', kind: 'source', size: 1024, reason: 'source file' },
          { path: 'internal/app/web.go', kind: 'source', size: 1024, reason: 'source file' },
        ],
        denied_files: [
          { path: '.env.local', reason: 'sensitive path is excluded' },
        ],
      },
    },
      secret_scan: {
        id: 'secret-scan',
        title: 'Secret scan',
        required: true,
        status: 'passed',
        summary: 'no secrets detected',
      },
      rerun_plan: {
        status: reviewItems.length > 0 ? 'review' : 'ready',
        priority_order: ['required_failed', 'required_missing', 'secret_scan', 'cloud_runner', 'optional_review'],
        review_items: reviewItems,
        next_action: reviewItems.length > 0 ? '先复核 review 项，再决定是否复跑对应检查。' : '可继续发布前最小验收流程。',
      },
      release_health_matrix: {
        status: reviewItems.length > 0 ? 'review' : 'ready',
        next_action: reviewItems.length > 0 ? '先复核 release health matrix 中的 review 项，再决定是否继续发布前验收。' : 'release health matrix 已满足最小复盘要求。',
        items: [
          {
            id: 'required_checks',
            label: 'Required release checks',
            status: requiredStatus === 'passed' ? 'ready' : 'blocked',
            source: 'release_checklist.required',
            blocking: requiredStatus !== 'passed',
            required: true,
            reasons: requiredStatus === 'passed' ? [] : ['required_checks_not_passing'],
            evidence: ['required_status', 'failed.required'],
            next_action: requiredStatus === 'passed' ? '必需 release check 已满足最小发布前复盘要求。' : '先修复失败或缺失的必需 release check。',
            execution_scope: 'local_preflight',
          },
          {
            id: 'optional_smokes',
            label: 'Optional release smokes',
            status: checklistStatus === 'failed' && requiredStatus === 'passed' ? 'review' : 'ready',
            source: 'release_checklist.optional',
            blocking: false,
            reasons: checklistStatus === 'failed' && requiredStatus === 'passed' ? ['optional_smoke_review'] : [],
            evidence: ['checklist_status', 'rerun_plan.review_items'],
            next_action: '复核失败的可选 smoke；它不阻断 required preflight。',
            execution_scope: 'local_optional',
          },
          {
            id: 'local_runner',
            label: 'Local runner',
            status: 'review',
            source: 'release_preflight.local_runner',
            blocking: false,
            reasons: ['local_runner_config_disabled_or_legacy'],
            evidence: ['local_runner.status', 'rerun_plan.review_items'],
            next_action: '确认 local_runner_enabled=false 是有意配置还是旧配置遗留；若非有意，恢复默认开启并复跑 preflight。',
            execution_scope: 'local_optional',
          },
          {
            id: 'cloud_runner',
            label: 'Cloud runner',
            status: 'review',
            source: 'release_preflight.cloud_runner',
            blocking: false,
            reasons: ['cloud_runner_not_configured'],
            evidence: ['cloud_runner.status', 'cloud_runner.remote_write', 'cloud_runner.provider_request_envelope'],
            next_action: '保持本地执行，或仅补齐 cloud runner 元信息做 no-upload 复核。',
            execution_scope: 'cloud_no_upload_review',
          },
        ],
      },
      recommended_next_action: 'continue local review',
    }
  }

function sessionResponse(url) {
  const id = url.searchParams.get('id') || SESSION_ID
  return {
    id,
    title: sessions[0].title,
    messages,
  }
}

function collaborationSessionResponse(url) {
  const id = url.searchParams.get('id') || collaborationSessions[0].id
  return {
    id,
    title: collaborationSessions[0].title,
    messages: collaborationMessages,
  }
}

function taskLifecycleSessionResponse(url) {
  const id = url.searchParams.get('id') || TASK_LIFECYCLE_SESSION_ID
  return {
    id,
    title: taskLifecycleSessions[0].title,
    messages: taskLifecycleMessages,
  }
}

function reportUnderstandSessionResponse(url) {
  const id = url.searchParams.get('id') || REPORT_UNDERSTAND_SESSION_ID
  return {
    id,
    title: reportUnderstandSessions[0].title,
    messages: reportUnderstandMessages,
  }
}

function scenarioSessions() {
  if (SCENARIO === 'collaboration-layout') return collaborationSessions
  if (SCENARIO === 'task-lifecycle') return taskLifecycleSessions
  if (SCENARIO === 'report-understandability') return reportUnderstandSessions
  return sessions
}

function scenarioSessionsResponse(url) {
  const fixtureSessions = scenarioSessions()
  if (url.searchParams.get('format') !== 'page') return fixtureSessions
  const offset = Number(url.searchParams.get('offset') || 0)
  return {
    sessions: fixtureSessions,
    current_session: offset === 0 ? fixtureSessions[0] : undefined,
    limit: Number(url.searchParams.get('limit') || fixtureSessions.length),
    offset,
    has_more: false,
    working_dir: '',
  }
}

function scenarioSessionResponse(url) {
  if (SCENARIO === 'collaboration-layout') return collaborationSessionResponse(url)
  if (SCENARIO === 'task-lifecycle') return taskLifecycleSessionResponse(url)
  if (SCENARIO === 'report-understandability') return reportUnderstandSessionResponse(url)
  return sessionResponse(url)
}

function scenarioEvents() {
  if (SCENARIO === 'task-lifecycle') return taskLifecycleEvents
  if (SCENARIO === 'report-understandability') return reportUnderstandEvents
  return events
}

function triggerHistoryResponse() {
  return {
    ok: true,
    summary: {
      total: 0,
      received: 0,
      ready: 0,
      converted: 0,
      skipped: 0,
      failed: 0,
      next_action: 'wait_for_next_trigger',
    },
    events: [],
  }
}

function workspaceTreeResponse(url) {
  const treePath = url.searchParams.get('path') || ''
  if (treePath === 'src') {
    return {
      ok: true,
      path: 'src',
      depth: 0,
      entries: [
        { name: 'lazy-child.ts', path: 'src/lazy-child.ts', type: 'file' },
      ],
    }
  }
  return {
    ok: true,
    path: '',
    depth: 1,
    entries: [
      { name: 'src', path: 'src', type: 'dir', truncated: true },
      { name: 'README.md', path: 'README.md', type: 'file' },
    ],
  }
}

function workspaceFileResponse(url) {
  const filePath = url.searchParams.get('path') || 'README.md'
  return {
    path: filePath,
    content: `# smoke workspace readme\n\nfixture path: ${filePath}\n`,
    hash: 'smoke-hash',
  }
}

function auditExportResponse() {
  return {
    export: {
      summary: 'smoke audit export',
      session_id: SESSION_ID,
      run_id: RUN_ID,
      security: {
        redacted: true,
        remote_write: false,
      },
    },
  }
}

async function expectVisibleText(page, text) {
  const locator = page.getByText(text, { exact: false }).first()
  await locator.waitFor({ state: 'visible', timeout: 10000 })
}

async function expectVisibleTextInScrolledView(page, text) {
  const locator = page.getByText(text, { exact: false }).first()
  await locator.scrollIntoViewIfNeeded({ timeout: 10000 })
  await locator.waitFor({ state: 'visible', timeout: 10000 })
}

async function withTimeout(promise, timeoutMs, message) {
  let timer
  try {
    await Promise.race([
      promise,
      new Promise((_, reject) => {
        timer = globalThis.setTimeout(() => reject(new Error(message)), timeoutMs)
      }),
    ])
  } finally {
    if (timer) globalThis.clearTimeout(timer)
  }
}

function step(message) {
  if (process.env.ALARIC_SMOKE_VERBOSE === '1') {
    console.log(`[smoke] ${message}`)
  }
}

main().catch((error) => {
  console.error(error instanceof Error ? error.message : String(error))
  process.exit(1)
})
