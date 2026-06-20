# Alaric - 开发进度

> 历史记录已按月归档。2026-06 的较早记录见 `docs/archive/progress-2026-06.md`；2026-05 记录见 `docs/archive/progress-2026-05.md`。本文件只保留最近活跃记录，避免 Agent 默认上下文过重。

### 2026-06-20 - 并行完成态进度兜底

#### Completed
- `frontend/src/components/agent/ParallelTaskPanel.tsx` 在 `status === 'completed'` 分支补充 `setAnalysisProgress(100)`，确保并行任务完成时进度条始终归一到 100%，避免异常数据导致完成态残留未满进度。
- `frontend/scripts/workspace-save-smoke.mjs` 补充对应断言，保证该语义存在。

#### Verification
- `npm run lint` - PASS。
- `npm run smoke:workspace-save` - PASS。

#### Secret handling
- 本轮只处理并行进度完成态兜底与断言；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 并行任务历史状态同步

#### Completed
- `frontend/src/components/agent/ParallelTaskPanel.tsx` 在 SSE 回调中同步本次运行的历史状态：
  - 完成/失败/解析异常时同步更新 `runs` 中对应 `run_id` 的 `status`。
  - 完成/失败时记录 `completedAt`。
  - 当 stream 带回任务明细时同步 `tasks` 到历史条目，减少历史卡片“未变更状态/任务列表”问题。
- `frontend/scripts/workspace-save-smoke.mjs` 新增断言，覆盖完成态/失败态历史状态更新分支存在。

#### Verification
- `npm run lint` - PASS。
- `npm run smoke:workspace-save` - PASS。

#### Secret handling
- 本轮只处理并行历史状态同步与断言；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 并行进度值归一化保护

#### Completed
- `frontend/src/components/agent/ParallelTaskPanel.tsx` 增加进度解析归一化：
  - 新增 `normalizeProgress`，兼容 `number|string` 进度输入；
  - 对非法/空值回退到 `0`，并将进度值钳制在 `0~100`；
  - 结合现有 SSE 解析分支，避免异常进度导致进度条 `aria-valuenow/width` 失真。
- `frontend/scripts/workspace-save-smoke.mjs` 增加对应静态断言，验证归一化函数与边界钳制存在。

#### Verification
- `npm run lint` - PASS。
- `npm run smoke:workspace-save` - PASS。

#### Secret handling
- 本轮只处理并行进度值边界处理与断言；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 并行任务运行状态语义对齐

#### Completed
- `frontend/src/components/agent/ParallelTaskPanel.tsx` 补齐 `status: 'running'` 的用户可见语义：
  - 当 SSE 返回 `running` 时，统一映射到 `analysisStatus='analyzing'`，确保前端显示持续分析中的状态文案与转圈样式；
  - 同步在 `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，覆盖这条分支。
- 继续保留既有 `completed/failed/error` 和解析异常收口逻辑，避免无效状态下悬挂。

#### Verification
- `npm run lint` - PASS。
- `npm run smoke:workspace-save` - PASS。

#### Secret handling
- 本轮只处理并行任务状态映射与断言；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 并行任务流异常处理

#### Completed
- `frontend/src/components/agent/ParallelTaskPanel.tsx` 为并行 SSE 进度流补充异常解析兜底：
  - `eventSource.onmessage` 解析时使用 `try/catch` 包裹 `JSON.parse(event.data)`；
  - 解析失败时记录错误日志、关闭流连接并将状态置为 `error`，避免单条异常消息导致前端状态失真或悬挂。
- `frontend/scripts/workspace-save-smoke.mjs` 增加对应静态断言，覆盖异常解析保护存在性。

#### Verification
- `npm run lint` - PASS。
- `npm run smoke:workspace-save` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\\pre-commit-local.ps1 -PlanOnly` - PASS。

#### Secret handling
- 本轮只处理并行任务流异常处理与断言；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 并行任务运行生命周期修正

#### Completed
- `frontend/src/components/agent/ParallelTaskPanel.tsx` 调整并行运行 loading 生命周期为“请求 + SSE 全周期”：
  - 在成功提交 run 后不再在 `finally` 中立即清空 `loading`，而是等待 SSE 结束/失败/异常才恢复；
  - SSE 消息中收到 `completed`、`failed`、`error` 时统一关闭流并结束 loading；
  - 解析失败或无效响应（未返回 `run_id`）时显式置 `error` 并结束 loading。
- 保持 `Run All` 的防呆禁用与可访问语义不变，避免功能回退。

#### Verification
- `npm run lint` - PASS。
- `npm run smoke:workspace-save` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\\pre-commit-local.ps1 -PlanOnly` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\\personal-quick-check.ps1` - PASS。

#### Secret handling
- 本轮只处理并行任务运行生命周期状态流控；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 并行任务运行按钮防呆优化

#### Completed
- `frontend/src/components/agent/ParallelTaskPanel.tsx` 为并行任务“Run All”按钮补充空列表防呆：
  - 新增 `canRunParallel = taskPrompts.length > 0`，没有待运行任务时按钮置灰并禁用。
  - 同步补充 `disabled={loading || !canRunParallel}` 与 `aria-disabled={loading || !canRunParallel}`，避免误触发无效提交。
- `frontend/scripts/workspace-save-smoke.mjs` 增加对应静态断言，覆盖 `canRunParallel` 与按钮禁用语义。

#### Verification
- `npm run lint` - PASS。
- `npm run smoke:workspace-save` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\\pre-commit-local.ps1 -PlanOnly` - PASS。

#### Secret handling
- 本轮只处理并行任务按钮状态语义与断言；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 并行任务进度条语义补强

#### Completed
- `frontend/src/components/agent/ParallelTaskPanel.tsx` 为运行中进度区补充可访问性语义：
  - 运行按钮补充 `aria-label`，避免纯文本按钮在图标增强场景下的歧义；
  - 进度条容器补充 `role="progressbar"` 与 `aria-valuemin/aria-valuemax/aria-valuenow/aria-valuetext`；
  - 运行状态文本区补充 `role="status"` 与 `aria-live="polite"`，并提取统一状态文案。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，覆盖上述语义点，避免后续回退。

#### Verification
- `cd frontend; npm run lint` - PASS。
- `cd frontend; npm run smoke:workspace-save` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\\pre-commit-local.ps1 -PlanOnly` - PASS。

#### Secret handling
- 本轮只处理前端可访问性语义与断言；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 代码片段保存按钮防呆优化

#### Completed
- `frontend/src/components/inspector/SnippetsTab.tsx` 为新增片段保存动作补充前置校验：
  - 新增 `canSaveSnippet = newTitle.trim() && newCode.trim()`，避免标题/内容仅空白时保存；
  - 保存按钮在缺少必填字段时置为 `disabled`，并补充 `aria-disabled`；
  - 保存按钮统一使用 `aria-label`，并在禁用态展示更稳态样式（降低点击误操作）。
- `frontend/scripts/workspace-save-smoke.mjs` 补充静态断言，覆盖 `canSaveSnippet`、`disabled`、`aria-disabled` 与保存按钮可访问名。

#### Verification
- `npm run lint` - PASS。
- `npm run smoke:workspace-save` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\\pre-commit-local.ps1 -PlanOnly` - PASS。

#### Secret handling
- 本轮只处理前端片段列表的可用性约束与断言；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 记忆添加按钮防呆优化

#### Completed
- `frontend/src/components/inspector/MemoryTab.tsx` 为新增记忆保存动作补充前置校验：
  - 新增 `canAddMemory = newKey.trim() && newValue.trim()`，避免 key/value 仅空白时新增；
  - 保存按钮在缺少必填字段时置为 `disabled`，并补充 `aria-disabled`，避免误点击；
  - 同时补充 `aria-label`，并保留禁用态颜色，提升可读性与可访问性一致性。
- `frontend/scripts/workspace-save-smoke.mjs` 增加对应断言，覆盖 `canAddMemory`、`disabled`、`aria-disabled` 与可访问名称。

#### Verification
- `npm run lint` - PASS。
- `npm run smoke:workspace-save` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\\pre-commit-local.ps1 -PlanOnly` - PASS。

#### Secret handling
- 本轮只处理记忆面板新增表单的可用性约束与断言；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - GitTab 组件按钮语义补强

#### Completed
- `frontend/src/components/inspector/GitTab.tsx` 为顶部操作区、分栏标签、分支列表、PR 列表刷新的按钮补充显式 `type="button"`。
- Git 分支名称列表中的切换/删除、提交区操作按钮补充可访问语义与状态标识（例如 `aria-label`、`aria-pressed`）。
- GitTab 中 PR 弹窗补充 `role="dialog"`、`aria-modal="true"` 与标题关联 `aria-labelledby="git-pr-title"`，标题输入与正文 textarea 补充可访问名称。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护 GitTab 的 PR 弹窗语义和按钮默认类型不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run build:embed` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端 GitTab 控件语义、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Settings 面板语义补强

#### Completed
- `frontend/src/components/settings/SettingsPanel.tsx` 为设置弹窗添加 `role="dialog"`、`aria-modal="true"` 与标题关联 `aria-labelledby`，增强弹层语义。
- 为设置页关闭/登出/完成按钮补充 `aria-label`，语言与主题切换按钮补充 `aria-pressed`，并将全部交互按钮显式加上 `type="button"`，避免按钮默认行为歧义。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护设置弹窗语义与按钮语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端设置面板语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 认证页可访问性补强

#### Completed
- `frontend/src/components/auth/AuthGate.tsx` 为登录凭证输入框补充 `aria-label`，登录错误时补充 `aria-invalid` 和 `aria-describedby`，并用 `role="status"` 标注错误文本，提升无障碍可读性与表单语义。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护上述可访问性约束。

#### Verification
- `cd frontend; npm run smoke:workspace-save` 通过。
- `cd frontend; npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端登录页可访问性语义与 smoke 断言；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - GitTab 输入框可访问性补强

#### Completed
- `frontend/src/components/inspector/GitTab.tsx` 为快速提交和新建分支输入框补充 `aria-label`，避免纯 placeholder 场景下的无障碍可读性缺失。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，确保上述输入框可访问性语义不回退。

#### Verification
- `cd frontend; npm run smoke:workspace-save` 通过。
- `cd frontend; npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\\pre-commit-local.ps1 -PlanOnly` 通过。

#### Secret handling
- 本轮只处理前端 GitTab 表单语义与 smoke 断言；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - PR 自动化标签语义补强

#### Completed
- `frontend/src/components/inspector/PRAutomationTab.tsx` 为刷新与开关按钮补充 `type="button"`，并增加 `aria-label` 与 `aria-pressed`，避免按钮语义歧义。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，覆盖 PR 自动化标签语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run build:embed` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端 PR 自动化标签语义、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Agent Review Modal 控件语义补强

#### Completed
- `frontend/src/components/inspector/agents/AgentReviewModal.tsx` 为审查弹层补充 `role="dialog"`、`aria-modal` 与标题关联。
- 弹层内采纳、放弃、创建 PR、关闭和文件列表按钮补充显式 `type="button"`。
- PR 标题和正文输入控件补充可访问名称，文件列表按钮补充 `aria-pressed` 表示当前选中文件。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护 Agent Review Modal 控件语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run build:embed` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端 Agent Review Modal 控件语义、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - GitHub PR Write 面板控件语义补强

#### Completed
- `frontend/src/components/inspector/agents/GitHubPRWritePanel.tsx` 为面板折叠按钮补充 `aria-expanded`。
- PR 写入模式切换按钮补充 `aria-pressed`，标题、正文、评论目标和评论内容输入控件补充可访问名称。
- 预览与确认写入按钮补充 `aria-busy`，让写入预览/确认中的忙碌状态可被辅助技术识别。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护 GitHub PR Write 面板控件语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run build:embed` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端 GitHub PR Write 面板控件语义、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - GitHub Review Task 控件状态语义补强

#### Completed
- `frontend/src/components/inspector/agents/GitHubReviewTasks.tsx` 为 PR 评论刷新图标按钮补充 `aria-label` 与 `aria-busy`。
- PR 评论处理任务启动按钮补充 `aria-busy`，让单条任务启动中的状态可被辅助技术识别。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护 GitHub Review Task 控件语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run build:embed` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端 GitHub Review Task 控件语义、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Agents 线程控件语义补强

#### Completed
- `frontend/src/components/inspector/AgentsTab.tsx` 为运行 Agent 按钮补充显式 `type="button"`。
- `frontend/src/components/inspector/agents/AgentThreadCard.tsx` 为线程展开按钮补充 `aria-expanded`，为停止图标按钮补充 `type="button"` 与可访问名称。
- Agent 变更审查按钮补充显式 `type="button"`，避免嵌套区域中的按钮行为受表单默认值影响。
- `frontend/src/i18n/zh.json` 与 `frontend/src/i18n/en.json` 增加 Agent 停止按钮文案。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护 Agents 线程控件语义和新增文案不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run build:embed` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端 Agents 控件语义、i18n 文案、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Vision 分析控件语义补强

#### Completed
- `frontend/src/components/inspector/VisionStatus.tsx` 为图片 URL 输入框和提示词输入框补充可访问名称。
- Vision 分析图标按钮补充 `aria-label` 与 `aria-busy`，让分析动作和运行中状态可被辅助技术识别。
- `frontend/src/i18n/zh.json` 与 `frontend/src/i18n/en.json` 增加 Vision 输入框文案。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护 Vision 控件语义和新增文案不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run build:embed` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端 Vision 控件语义、i18n 文案、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Run Evidence Tabs 选中状态语义补强

#### Completed
- `frontend/src/components/inspector/RunEvidenceTabs.tsx` 为证据视图切换区补充 `role="tablist"` 和可访问名称。
- 证据视图切换按钮补充 `role="tab"` 与 `aria-selected`，让当前选中视图可被辅助技术识别。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护 Run Evidence Tabs 语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run build:embed` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端 Run Evidence Tabs 控件语义、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Run Details 操作状态语义补强

#### Completed
- `frontend/src/components/inspector/RunDetailsCard.tsx` 为运行详情展开按钮补充 `aria-expanded`。
- 审计导出图标按钮补充 `aria-label` 与 `aria-busy`，让导出动作和忙碌状态可被辅助技术识别。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护 Run Details 操作语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm run smoke:run-details` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run build:embed` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端 Run Details 控件语义、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Health Overview 刷新按钮语义补强

#### Completed
- `frontend/src/components/inspector/HealthOverview.tsx` 为健康概览刷新图标按钮补充 `aria-label`。
- `frontend/scripts/workspace-save-smoke.mjs` 增加 `HealthOverview` 静态断言，保护刷新按钮可访问名称不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run build:embed` 通过。
- `npm run smoke:daily-workflow` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端 Health Overview 控件语义、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Trigger History 操作状态语义补强

#### Completed
- `frontend/src/components/inspector/TriggerHistoryPanel.tsx` 为 trigger 预览按钮补充 `aria-busy` 与 `aria-expanded`。
- Trigger 确认启动按钮补充 `aria-busy`，让启动中状态可被辅助技术识别。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护 Trigger History 操作状态语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端 Trigger History 控件状态语义、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Digest 控件语义补强

#### Completed
- `frontend/src/components/inspector/DigestTab.tsx` 为返回、导出、生成报告和报告列表按钮补充显式 `type="button"`。
- Digest 导出按钮补充 `aria-pressed`，生成报告按钮补充 `aria-busy`。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护 Digest 控件语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端 Digest 控件语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Memory 控件语义补强

#### Completed
- `frontend/src/components/inspector/MemoryTab.tsx` 为添加、刷新、保存、分类折叠和记忆卡片操作按钮补充显式 `type="button"`。
- Memory 添加表单开关和分类折叠按钮补充 `aria-expanded`，刷新和记忆卡片图标按钮补充可访问名称。
- Memory 新增和编辑输入区补充可访问名称，并在中英文 i18n 中增加 `memory.edit`、`memory.delete` 文案。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护 Memory 控件语义和新增文案不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端 Memory 控件语义属性、i18n 文案、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Extension Manager 控件语义补强

#### Completed
- `frontend/src/components/inspector/ExtensionManagerTab.tsx` 为刷新、筛选、Dry-run、MCP 启停和回滚按钮补充显式 `type="button"`。
- Extension Manager 刷新图标按钮补充 `aria-label`，筛选按钮补充 `aria-pressed`。
- Dry-run 和 MCP 启停按钮补充 `aria-busy`，MCP 启停按钮补充 `aria-pressed`，回滚按钮补充可访问名称。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护 Extension Manager 控件语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm test -- src/components/inspector/ExtensionManagerTab.test.ts` 通过，1 个测试文件、3 个测试通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm run smoke:daily-workflow` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端 Extension Manager 控件语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Cost 进度条语义补强

#### Completed
- `frontend/src/components/inspector/CostTab.tsx` 为缓存健康和月预算视觉进度条补充 `role="progressbar"`。
- Cost 缓存健康和月预算进度条补充可访问名称、最小值、最大值和当前值。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护 Cost 进度条语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm test -- src/components/inspector/CostTab.test.ts` 通过，1 个测试文件、3 个测试通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm run smoke:daily-workflow` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端 Cost 进度条语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Environment 控件语义补强

#### Completed
- `frontend/src/components/inspector/EnvironmentTab.tsx` 为推断环境保存、保存并启用、profile 启用按钮补充显式 `type="button"`。
- 推断环境保存按钮补充 `aria-busy`，让保存中状态可被辅助技术识别。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护 Environment 控件语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端 Environment 控件语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - MCP 控件语义补强

#### Completed
- `frontend/src/components/inspector/MCPTab.tsx` 为刷新、服务器展开、启停、移除和添加按钮补充显式 `type="button"`。
- MCP 刷新图标按钮补充 `aria-label`，服务器展开按钮补充 `aria-expanded`，启停按钮补充 `aria-label` 与 `aria-pressed`。
- MCP 启停和移除按钮改用中英文 i18n 文案，替换硬编码英文显示。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护 MCP 控件语义和新增文案不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端 MCP 控件语义属性、i18n 文案、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Automation 控件语义补强

#### Completed
- `frontend/src/components/inspector/AutomationTab.tsx` 将自动化条目编辑入口从可点击 `div` 改为真正的 `button`，让键盘也可触发编辑。
- Automation 新建、模板、启停、删除、保存和取消按钮补充显式 `type="button"`。
- 自动化编辑入口补充 `aria-expanded`，启停按钮补充 `aria-label` 与 `aria-pressed`，删除图标按钮补充 `aria-label`。
- 自动化编辑表单输入框补充可访问名称，并在中英文 i18n 中增加 `automation.delete` 文案。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护 Automation 控件语义和新增文案不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test -- src/components/inspector/AutomationTab.test.ts` 通过，1 个测试文件、3 个测试通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端 Automation 控件语义属性、i18n 文案、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Commands 控件语义补强

#### Completed
- `frontend/src/components/inspector/CommandsTab.tsx` 为类型筛选、自定义命令展开、保存和删除按钮补充显式 `type="button"`。
- Commands 搜索框和自定义命令输入框补充可访问名称，类型筛选按钮补充 `aria-pressed`，自定义命令表单开关补充 `aria-expanded`。
- 自定义命令删除图标按钮补充 `aria-label`，并在中英文 i18n 中增加 `commands.delete` 文案。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护 Commands 控件语义和新增文案不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端 Commands 控件语义属性、i18n 文案、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Chronicle 控件语义补强

#### Completed
- `frontend/src/components/inspector/ChronicleTab.tsx` 为生成故事、刷新、分类筛选和条目展开按钮补充显式 `type="button"`。
- Chronicle 刷新图标按钮补充 `aria-label`，分类筛选按钮补充 `aria-pressed`，条目展开按钮补充 `aria-expanded`。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护 Chronicle 控件语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run build:embed` 通过，嵌入资源无需额外 tracked 变更。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端 Chronicle 控件语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Snippets 控件语义补强

#### Completed
- `frontend/src/components/inspector/SnippetsTab.tsx` 为添加、保存、展开、插入、复制和删除按钮补充显式 `type="button"`。
- Snippets 表单输入框和图标按钮补充可访问名称，片段展开按钮补充 `aria-expanded`。
- `frontend/src/i18n/zh.json` 与 `frontend/src/i18n/en.json` 增加 `snippets.language` 文案。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护 Snippets 控件语义和新增文案不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run build:embed` 通过，嵌入资源无需额外 tracked 变更。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端 Snippets 控件语义属性、i18n 文案、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Transcript 控件语义补强

#### Completed
- `frontend/src/components/inspector/TranscriptTab.tsx` 为最近/全部切换、复制全部和消息折叠按钮补充显式 `type="button"`。
- Transcript 复制图标按钮补充 `aria-label`，消息折叠按钮补充 `aria-expanded`。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护 Transcript 控件语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run build:embed` 通过，嵌入资源无需额外 tracked 变更。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端 Transcript 控件语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 并行任务控件语义补强

#### Completed
- `frontend/src/components/agent/ParallelTaskPanel.tsx` 为刷新、添加、移除和执行按钮补充显式 `type="button"`。
- 并行任务刷新按钮、任务输入框和移除任务图标按钮补充可访问名称。
- `frontend/src/components/agent/ConflictList.tsx` 为冲突处理按钮补充显式 `type="button"`。
- `frontend/src/i18n/zh.json` 与 `frontend/src/i18n/en.json` 增加 `parallel.removeTask` 文案。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护并行任务控件语义和新增文案不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run build:embed` 通过，嵌入资源无需额外 tracked 变更。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端并行任务控件语义属性、i18n 文案、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 共享反馈控件按钮语义补强

#### Completed
- `frontend/src/components/common/AchievementNotification.tsx` 为成就通知关闭按钮补充显式 `type="button"`、`aria-label` 和 `title`。
- `frontend/src/components/common/Toast.tsx` 为撤回按钮补充显式 `type="button"`。
- `frontend/src/components/common/ErrorBoundary.tsx` 为重试按钮补充显式 `type="button"`。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护共享反馈控件按钮语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run build:embed` 通过，嵌入资源无需额外 tracked 变更。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端共享反馈控件按钮语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Markdown 代码块控件语义补强

#### Completed
- `frontend/src/components/common/Markdown.tsx` 为代码块展开和复制按钮补充显式 `type="button"`。
- 代码块展开按钮补充 `aria-expanded`，让长代码块折叠状态对辅助技术更清楚。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护 Markdown 代码块控件语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run build:embed` 通过，嵌入资源无需额外 tracked 变更。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端 Markdown 代码块按钮语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Onboarding 按钮稳定语义补强

#### Completed
- `frontend/src/components/chat/OnboardingWizard.tsx` 为首次使用引导里的任务模板、跳过、下一步和开始按钮补充显式 `type="button"`。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护 onboarding 控件按钮语义不回退。
- `frontend/src/i18n/index.test.ts` 为动态加载 locale 的异步用例补充明确超时，降低全量并行测试下的误报。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- 首次 `npm test` 出现无关 `src/i18n/index.test.ts` 懒加载测试 5 秒超时；补充明确超时后，`npm test -- src/i18n/index.test.ts` 通过，完整 `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源无需额外 tracked 变更。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端 onboarding 按钮语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 输入联想下拉语义补强

#### Completed
- `frontend/src/components/chat/composer/AutocompleteDropdown.tsx` 为输入联想下拉容器补充 `role="listbox"`。
- 文件和 slash command 联想项补充显式 `type="button"`、`role="option"` 和 `aria-selected`，让当前高亮项语义更清楚。
- `frontend/scripts/workspace-save-smoke.mjs` 增加对输入联想下拉的静态断言，保护 listbox、option、选中态和按钮语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源无需额外 tracked 变更。

#### Secret handling
- 本轮只处理前端输入联想下拉语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 消息右键菜单语义补强

#### Completed
- `frontend/src/components/chat/MessageContextMenu.tsx` 为消息右键菜单容器补充 `role="menu"`。
- 消息右键菜单动作按钮补充显式 `type="button"` 和 `role="menuitem"`，让复制、引用、重发和保存片段动作语义更清楚。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护消息右键菜单语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源无需额外 tracked 变更。

#### Secret handling
- 本轮只处理前端消息右键菜单语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 附件移除按钮可访问名称补强

#### Completed
- `frontend/src/components/chat/composer/ComposerInputBar.tsx` 为图片附件预览的移除按钮补充 `aria-label`，复用现有 `chat.removeImage` 文案。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护附件移除按钮可访问名称不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源无需额外 tracked 变更。

#### Secret handling
- 本轮只处理前端附件移除按钮语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 上下文快捷按钮可访问名称补强

#### Completed
- `frontend/src/components/chat/ContextQuickInsert.tsx` 为底部上下文快捷插入按钮补充 `aria-label`，让紧凑按钮用途更稳定。
- `frontend/src/components/chat/ContextHints.tsx` 为上下文提示按钮补充 `aria-label`，避免只依赖 title 或可见截断文本。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护上下文快捷按钮可访问名称不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test -- src/components/chat/ContextQuickInsert.test.ts` 通过，4 个测试通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源无需额外 tracked 变更。

#### Secret handling
- 本轮只处理前端上下文快捷按钮语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 任务启动器紧凑按钮语义补强

#### Completed
- `frontend/src/components/chat/TaskLauncher.tsx` 为任务启动器紧凑模板按钮补充显式 `type="button"`。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护任务启动器按钮稳定语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test -- src/components/chat/TaskLauncher.test.ts` 通过，5 个测试通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源无需额外 tracked 变更。

#### Secret handling
- 本轮只处理前端任务启动器按钮语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 消息 hover 操作按钮语义补强

#### Completed
- `frontend/src/components/chat/MessageList.tsx` 为消息 hover 区的复制按钮补充显式 `type="button"` 和 `aria-label`。
- 用户消息的重新发送按钮补充显式 `type="button"` 和 `aria-label`，避免只依赖 title 或图标表达用途。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护消息复制/重新发送按钮语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源无需额外 tracked 变更。

#### Secret handling
- 本轮只处理前端消息 hover 操作按钮语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 聊天搜索与滚动按钮语义补强

#### Completed
- `frontend/src/components/chat/MessageList.tsx` 为消息搜索输入框补充 `aria-label`，搜索开关按钮补充显式 `type="button"`、`aria-label` 和 `aria-expanded`。
- 消息搜索清空按钮补充显式 `type="button"`、`aria-label` 和 title，并新增 `message.clearSearch` 中英文文案。
- `frontend/src/components/chat/ChatView.tsx` 为回到底部浮动按钮补充显式 `type="button"` 和 `aria-label`。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护聊天搜索、清空搜索、回到底部按钮语义和翻译键不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源无需额外 tracked 变更。

#### Secret handling
- 本轮只处理前端聊天搜索/滚动按钮语义属性、i18n 文案、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 思考块折叠语义补强

#### Completed
- `frontend/src/components/common/ThinkingBlock.tsx` 为助手消息思考块折叠按钮补充显式 `type="button"`。
- 思考块折叠按钮补充 `aria-expanded`，让思考内容展开/收起状态更清楚。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护思考块折叠按钮语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源无需额外 tracked 变更。

#### Secret handling
- 本轮只处理前端思考块折叠按钮语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 工具结果折叠语义补强

#### Completed
- `frontend/src/components/common/ToolResultRenderer.tsx` 为 bash、文件读取、搜索、diff、Git status 和默认工具结果的折叠按钮补充显式 `type="button"`。
- 工具结果折叠按钮补充 `aria-expanded`，让每类工具结果的展开/收起状态更清楚。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护工具结果折叠按钮语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test -- ToolResultRenderer` 未找到对应测试文件，未作为有效覆盖；随后改跑项目现有测试。
- 首次 `npm test` 出现无关 `src/i18n/index.test.ts` 懒加载测试 5 秒超时；单独复跑 `npm test -- src/i18n/index.test.ts` 通过，完整 `npm test` 复跑通过，29 个测试文件、362 个测试通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源无需额外 tracked 变更。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。

#### Secret handling
- 本轮只处理前端工具结果折叠按钮语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 工具调用卡片折叠语义补强

#### Completed
- `frontend/src/components/common/ToolCard.tsx` 为工具调用卡片折叠按钮补充显式 `type="button"`。
- 工具调用卡片折叠按钮补充 `aria-expanded`，让工具结果展开/收起状态更清楚。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护工具调用卡片折叠按钮语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm test -- workspaceStore.test.ts RightContext.test.ts` 通过，2 个测试文件、22 个测试通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run smoke:daily-workflow` 通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源已同步。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端工具调用卡片语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 快捷键帮助弹窗语义补强

#### Completed
- `frontend/src/components/common/KeyboardHelp.tsx` 为快捷键帮助弹窗补充 `role="dialog"`、`aria-modal` 和标题关联。
- 弹窗标题补充稳定 id，让 `aria-labelledby` 能指向真实标题文本。
- 关闭按钮补充显式 `type="button"`、`aria-label` 和 title，避免只依赖图标表达用途。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护快捷键帮助弹窗语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm test -- workspaceStore.test.ts RightContext.test.ts` 通过，2 个测试文件、22 个测试通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run smoke:daily-workflow` 通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源已同步。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端快捷键帮助弹窗语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 检查器面板基础语义补强

#### Completed
- `frontend/src/components/layout/Inspector.tsx` 为检查器侧栏补充 `role="complementary"` 和可访问名称。
- 检查器 tab 容器补充 `role="tablist"`，各 tab 按钮补充 `type="button"`、`role="tab"` 和 `aria-selected`。
- 检查器折叠/关闭按钮补充显式 `type="button"`、`aria-label` 和 title，复用现有快捷键帮助文案。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护检查器 landmark、tab 和折叠按钮语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm test -- workspaceStore.test.ts RightContext.test.ts` 通过，2 个测试文件、22 个测试通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run smoke:daily-workflow` 通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源已同步。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端检查器面板语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 终端面板基础语义补强

#### Completed
- `frontend/src/components/terminal/TerminalPanel.tsx` 为终端面板补充 `role="region"` 和 `aria-label`，让底部终端区域更清楚。
- 连接状态指示点补充 `role="status"` 和连接/断开可访问名称，避免只靠颜色表达状态。
- 重连按钮补充显式 `type="button"` 和 `aria-label`，关闭按钮补充显式类型、可访问名称和 title。
- `frontend/src/i18n/zh.json` 与 `frontend/src/i18n/en.json` 补充 `terminal.close` 文案。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护终端面板语义和翻译键不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm test -- workspaceStore.test.ts RightContext.test.ts` 通过，2 个测试文件、22 个测试通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run smoke:daily-workflow` 通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源已同步。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端终端面板语义属性、翻译文案、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 全局对话框语义补强

#### Completed
- `frontend/src/components/common/AppDialog.tsx` 为全局确认、输入和提示弹窗补充 `role="dialog"`、`aria-modal` 和标题关联。
- 弹窗标题补充稳定 id，让 `aria-labelledby` 能指向真实标题文本。
- prompt 输入框补充 `aria-label`，避免只依赖 placeholder。
- 关闭、取消、第三操作和确认按钮补充显式 `type="button"`，保持按钮语义稳定。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护全局对话框语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm test -- workspaceStore.test.ts RightContext.test.ts` 通过，2 个测试文件、22 个测试通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run smoke:daily-workflow` 通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源已同步。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端全局对话框语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 命令中心基础语义补强

#### Completed
- `frontend/src/components/common/CommandCenter.tsx` 为命令中心面板补充 `role="dialog"`、`aria-modal` 和可访问名称，让弹层用途更清楚。
- 命令搜索框补充 `aria-label`，避免只依赖 placeholder 表达用途。
- 命令结果区补充 `listbox` / `option` 语义，当前高亮项补充 `aria-selected`。
- 命令结果按钮补充显式 `type="button"`，保持按钮语义稳定。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护命令中心弹层、搜索框和结果项语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm test -- workspaceStore.test.ts RightContext.test.ts` 通过，2 个测试文件、22 个测试通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run smoke:daily-workflow` 通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源已同步。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端命令中心语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 顶部工具栏按钮语义补强

#### Completed
- `frontend/src/components/layout/Header.tsx` 为顶部工具栏按钮补充显式 `type="button"`，避免默认 submit 语义影响后续复用。
- 移动侧栏、命令中心、检查器、设置、主题等图标按钮补充可访问名称，减少只依赖 `title` 的情况。
- 工作台、左右面板和 Zen mode 切换按钮补充 `aria-pressed`，让当前开关状态更明确。
- 模型选择器补充 `aria-expanded`、`aria-haspopup="menu"`、菜单角色和选项 `aria-checked`，让当前模型选择状态更清楚。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护顶部工具栏按钮和模型菜单语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm test -- workspaceStore.test.ts RightContext.test.ts` 通过，2 个测试文件、22 个测试通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run smoke:daily-workflow` 通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源已同步。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端顶部工具栏语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 编辑器标签栏语义补强

#### Completed
- `frontend/src/components/editor/TabBar.tsx` 为编辑器标签容器补充 `role="tablist"` 和可访问标签，复用现有 `context.files` 文案。
- 标签激活控件补充 `type="button"`、`role="tab"`、`aria-selected` 和完整文件名 `title`，让当前标签和截断文件名更清楚。
- 关闭控件由按钮内部的可点击 `span` 调整为独立 `button`，补充可访问名称和焦点样式，避免键盘无法直接聚焦关闭入口。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护标签栏语义和关闭按钮可访问名称不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm test -- workspaceStore.test.ts RightContext.test.ts` 通过，2 个测试文件、22 个测试通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run smoke:daily-workflow` 通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源已同步。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端编辑器标签栏语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 工作区文件浏览语义补强

#### Completed
- `frontend/src/components/inspector/WorkspaceTab.tsx` 为文件搜索框补充 `aria-label`，避免只依赖 placeholder 表达用途。
- `frontend/src/components/common/FileTree.tsx` 为文件树行按钮补充显式 `type="button"`，保持按钮语义稳定。
- 文件树目录行补充 `aria-expanded`，让展开/收起状态对键盘和辅助技术更清楚。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护文件搜索和目录展开语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm test -- workspaceStore.test.ts RightContext.test.ts` 通过，2 个测试文件、22 个测试通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run smoke:daily-workflow` 通过。
- `npm run smoke:workspace-lazy-tree` 通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源已同步。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端工作区文件浏览语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 健康面板统计数字与维护按钮语义

#### Completed
- `frontend/src/components/inspector/healthCommon.tsx` 为共享 `StatCard` 数字补充 `tabular-nums`，让 LSP、Git、会话、维护等统计数字变化时宽度更稳定。
- `frontend/src/components/inspector/HealthTab.tsx` 为本地维护的清理按钮补充显式 `type="button"`，保持按钮语义稳定。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护健康统计数字排版和维护按钮语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm test -- healthUtils.test.ts` 通过，18 个测试通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run smoke:run-details` 通过。
- `npm run smoke:daily-workflow` 通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源已同步。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端健康面板展示/语义、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 变更面板图标按钮语义与数字稳定性

#### Completed
- `frontend/src/components/inspector/ChangesTab.tsx` 为刷新变更图标按钮补充 `aria-label`，复用现有 `changes.refresh` 文案。
- diff 关闭图标按钮补充 `aria-label`，复用现有 `changes.closeDiff` 文案。
- 变更摘要数字补充 `tabular-nums`，减少文件数、增删统计变化时的视觉抖动。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护变更面板图标按钮可访问名称和摘要数字排版不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run smoke:run-details` 通过。
- `npm run smoke:daily-workflow` 通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源已同步。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端变更面板语义属性、数字排版、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 右侧上下文 tab 与更多菜单语义

#### Completed
- `frontend/src/components/layout/RightContext.tsx` 为右侧主 tab 容器补充 `role="tablist"` 和标签，主 tab 按钮补充 `type="button"`、`role="tab"`、`aria-selected`。
- 右侧更多菜单按钮补充 `aria-expanded` 和 `aria-haspopup="menu"`，展开菜单补充 `role="menu"`，菜单项补充 `role="menuitem"`。
- 终端入口按钮补充显式 `type="button"`，避免默认按钮类型造成不稳定语义。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护右侧上下文 tab 和更多菜单语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `npm test -- RightContext.test.ts` 通过，3 个测试通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm run smoke:daily-workflow` 通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源已同步。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端右侧上下文面板语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 左侧会话树可访问语义

#### Completed
- `frontend/src/components/layout/LeftTree.tsx` 为左侧会话搜索框补充 `aria-label`，不再只依赖 placeholder 表达用途。
- 当前会话按钮补充 `aria-current="page"`，搜索结果和分组列表都能语义化标记当前会话。
- 会话日期分组折叠按钮补充 `aria-expanded`，归档筛选和左侧主导航按钮补充 `aria-pressed`。
- 左侧新建会话、分组折叠、导航按钮补充显式 `type="button"`，保持按钮语义稳定。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护左侧会话树关键可访问语义不回退。

#### Verification
- `npm test -- LeftTree.test.ts` 通过，14 个测试通过。
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm run smoke:left-tree` 通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源已同步。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端左侧会话树语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 左侧会话重复标题可扫描性

#### Completed
- `frontend/src/components/layout/LeftTree.tsx` 提取模型短标签和会话搜索文本 helper，避免模型标签在不同列表分支里重复拼接。
- 左侧会话搜索从仅匹配标题扩展为匹配标题和 model id，重复标题可以通过模型信息快速筛选。
- 搜索结果行同步展示模型短标签，和普通分组会话行保持一致，便于区分相同标题的历史会话。
- `frontend/src/components/layout/LeftTree.test.ts` 增加模型短标签和搜索文本覆盖。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护左侧会话搜索范围和模型短标签展示不回退。

#### Verification
- `npm test -- LeftTree.test.ts` 通过，14 个测试通过。
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm run smoke:left-tree` 通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源已同步。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端左侧会话搜索/显示、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 左侧会话行操作命中区

#### Completed
- `frontend/src/components/layout/LeftTree.tsx` 将会话行归档和删除按钮的命中区从 `min-h-7/min-w-7` 提升到 `min-h-8/min-w-8`，满足不小于 32px 的设计目标。
- 归档筛选按钮补充 `type="button"`，避免表单语义默认值干扰。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护会话行操作只在 hover/focus 显示且保持 32px 命中区。

#### Verification
- `npm test -- LeftTree.test.ts` 通过。
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `npm test` 通过，29 个测试文件、357 个测试通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源无额外 Git diff。
- `npm run smoke:left-tree` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端左侧会话行操作按钮、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 状态栏动态数字稳定化

#### Completed
- `frontend/src/components/layout/StatusBar.tsx` 为 Turn、诊断计数和快捷键文本补充 `tabular-nums`，减少数字变化导致的视觉抖动。
- 错误和警告计数补充 title，复用现有 `health.error` / `health.warning` 翻译键。
- 终端切换按钮补充 `type="button"` 和 `aria-label`，保持图标按钮语义完整。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护状态栏动态数字排版、诊断 title 和终端按钮可访问名称。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `npm test` 通过，29 个测试文件、357 个测试通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源无额外 Git diff。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端状态栏显示语义、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 底部上下文控件紧凑化

#### Completed
- `frontend/src/components/chat/ContextHints.tsx` 和 `frontend/src/components/chat/ContextQuickInsert.tsx` 将辅助行垂直 padding 从 `py-1` 收紧到 `py-0.5`，按钮高度从 `min-h-7` 收紧到 `min-h-6`。
- `frontend/src/components/chat/PermissionModeIndicator.tsx` 同步收紧垂直 padding，减少底部辅助信息占用。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护底部上下文控件的紧凑行高和按钮高度。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `npm test` 通过，29 个测试文件、357 个测试通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源无额外 Git diff。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端底部上下文控件样式、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 输入栏聚焦态与图标按钮语义

#### Completed
- `frontend/src/components/chat/composer/ComposerInputBar.tsx` 将输入栏外框改为 class 管理边框，`focus-within` 时明确显示 accent 边界和一圈外发光。
- 附件、发送和中止图标按钮补充 `type="button"` 与 `aria-label`，中止按钮补充 title。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护输入栏聚焦边界和三个图标按钮的可访问名称。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `npm test -- SessionTabs.test.ts TaskLauncher.test.ts` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源无额外 Git diff。
- `npm test` 通过，29 个测试文件、357 个测试通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端输入栏聚焦态、图标按钮语义、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Session tabs 新会话按钮可访问性

#### Completed
- `frontend/src/components/chat/SessionTabs.tsx` 为横向会话条的新会话图标按钮补充 `type="button"` 和 `aria-label`。
- 新会话按钮加入统一 `ui-focus-ring`，键盘 focus 状态和其他主要按钮保持一致。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，防止图标按钮再次缺失可访问名称或 focus ring。

#### Verification
- `npm test -- SessionTabs.test.ts` 通过。
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源无额外 Git diff。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端会话 tabs 图标按钮、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 移动端当前任务条入口保留

#### Completed
- `frontend/src/components/chat/SessionTabs.tsx` 将 `CurrentTaskBar` 的变更和验证入口从桌面专用按钮调整为移动端图标按钮、桌面端图标加文字。
- 两个入口补充 `aria-label`，移动端隐藏文字时仍保留清晰可访问名称。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，防止后续改动再次把移动端变更/验证入口隐藏。

#### Verification
- `npm test -- SessionTabs.test.ts` 通过。
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源无额外 Git diff。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端当前任务条入口、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Session tabs 当前会话优先

#### Completed
- `frontend/src/components/chat/SessionTabs.tsx` 新增 `getVisibleSessionTabs`，桌面横向会话 tabs 固定优先展示当前会话，再用最近会话补齐。
- `frontend/src/components/chat/SessionTabs.test.ts` 覆盖当前会话不在最近列表、无当前会话、当前会话去重和非正 limit 边界。
- `frontend/scripts/workspace-save-smoke.mjs` 同步静态断言，防止后续改回只取最近会话导致当前会话不可见。

#### Verification
- `npm test -- SessionTabs.test.ts TaskLauncher.test.ts` 通过。
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源无额外 Git diff。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端会话 tabs 展示逻辑、测试、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 空状态更多入口可访问性保护

#### Completed
- `frontend/src/components/chat/TaskLauncher.tsx` 为“更多”按钮补充 `aria-expanded` 和 `aria-controls`，并用稳定 id 关联展开区。
- `frontend/scripts/workspace-save-smoke.mjs` 增加任务启动器静态断言，防止后续重排时丢失“更多”展开状态和关联面板。
- 本轮只加强空状态入口语义和回归保护，不改变任务模板选择和打开本地项目行为。

#### Verification
- `npm test -- TaskLauncher.test.ts` 通过。
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源无额外 Git diff。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端空状态可访问性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 空状态本地项目入口前置

#### Completed
- `frontend/src/components/chat/TaskLauncher.tsx` 将“打开本地项目”从更多模板展开区前置到空状态工具行，和“更多”入口并列展示。
- 更多模板展开区只保留低频任务模板，避免同一动作在空状态中重复出现。
- 本轮只调整空状态入口布局，不改变打开本地项目 API 行为。

#### Verification
- `npm test -- TaskLauncher.test.ts` 通过。
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `npm run smoke:ui` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `npm run build:embed` 通过，嵌入资源已同步。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端空状态入口、验证和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 空状态快捷入口移动端可读性优化

#### Completed
- `frontend/src/components/chat/TaskLauncher.tsx` 将空状态的三个快捷任务在窄屏下改为纵向列表，避免三列压缩导致文字截断；桌面端仍保持三列紧凑布局。
- `frontend/scripts/workspace-save-smoke.mjs` 同步当前 `TaskLauncherCompactButton` memo 边界命名，避免 smoke 继续检查旧的 `TaskLauncherCard` 标记。
- `frontend/scripts/workspace-save-smoke.mjs` 同步 `RightContext` 当前 `primaryTabs` / `secondaryTabs` memo 结构，避免维护 smoke 和真实代码漂移。

#### Verification
- `npm test -- TaskLauncher.test.ts` 通过。
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源无额外 Git diff。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端空状态布局、前端 smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 上下文包生成器变更触发回归计划

#### Completed
- `scripts/test-impact-plan.ps1` 将 `scripts/update-agent-context-pack.ps1` 变更纳入 Agent 回归建议，避免上下文包来源边界变更时只运行生成器。
- `scripts/pre-commit-local.ps1` 将上下文包生成器纳入 Agent 边界判断，提交前计划会先生成上下文包，再运行 Agent 回归。
- `scripts/agent-regression-check.ps1` 新增静态 marker 和动态模拟检查，固定上下文包生成器变更必须触发上下文包生成和 Agent 回归。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles scripts\update-agent-context-pack.ps1` 通过，输出包含上下文包生成和 Agent 回归。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\update-agent-context-pack.ps1` 通过，输出包含上下文包生成和 Agent 回归。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -SkipRepoMapGeneration` 通过；仅因显式跳过 repo map 生成返回 review，新增上下文包生成器动态检查为 pass。
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，结果为 `pass=140 review=0 block=0`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动删除。

#### Secret handling
- 本轮只处理本地影响计划、提交前计划、Agent 回归和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 清理脚本变更触发回归计划

#### Completed
- `scripts/test-impact-plan.ps1` 将 `scripts/clean-local-artifacts.ps1` 变更纳入 Agent 回归建议，避免清理边界变更时只运行清理预览。
- `scripts/pre-commit-local.ps1` 对清理脚本自身变更补充 `scripts/clean-local-artifacts.ps1` 预览计划，并纳入 Agent 边界判断。
- `scripts/agent-regression-check.ps1` 新增静态 marker 和动态模拟检查，固定清理脚本变更必须触发清理预览和 Agent 回归。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles scripts\clean-local-artifacts.ps1` 通过，输出包含 Agent 回归和清理预览。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\clean-local-artifacts.ps1` 通过，输出包含清理预览和 Agent 回归。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -SkipRepoMapGeneration` 通过；仅因显式跳过 repo map 生成返回 review，新增清理脚本动态检查为 pass。
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，预览为 0 个候选。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，结果为 `pass=137 review=0 block=0`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动删除。

#### Secret handling
- 本轮只处理本地提交前计划映射、影响计划、Agent 回归和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - pre-commit 对齐 gitignore Agent 回归计划

#### Completed
- `scripts/pre-commit-local.ps1` 将 `.gitignore` 变更纳入 Agent 边界判断，提交前计划会同时包含 `scripts/agent-regression-check.ps1`。
- `scripts/agent-regression-check.ps1` 新增静态 marker，固定 `.gitignore` 变更必须触发 Agent 回归。
- `scripts/agent-regression-check.ps1` 新增动态模拟检查，实际运行 `pre-commit-local.ps1 -PlanOnly -ChangedFiles .gitignore` 并确认计划包含 Agent 回归。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles .gitignore` 通过，输出包含 Agent 回归。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -SkipRepoMapGeneration` 通过；仅因显式跳过 repo map 生成返回 review，新增 `.gitignore` 动态检查为 pass。
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，结果为 `pass=133 review=0 block=0`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动删除。

#### Secret handling
- 本轮只处理本地提交前计划映射、Agent 回归和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Agent 回归固定上下文包核心来源

#### Completed
- `scripts/agent-regression-check.ps1` 补齐 `scripts/update-agent-context-pack.ps1` 的上下文包来源 marker，覆盖项目摘要、近期进度、repo map、MCP 安全策略和 LSP 策略。
- 保留既有个人工作约定 marker，避免上下文包来源后续被误删或只保留部分文档。
- 本轮只增强回归护栏，不改变上下文包生成内容和输出路径。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -SkipRepoMapGeneration` 通过；仅因显式跳过 repo map 生成返回 review，新增上下文包来源 marker 均为 pass。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，结果为 `pass=131 review=0 block=0`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动删除。

#### Secret handling
- 本轮只处理本地 Agent 回归护栏和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - pre-commit 补齐 Doctor 相关变更计划

#### Completed
- `scripts/pre-commit-local.ps1` 新增 `hasDoctorCheck`，在 `.gitignore`、`docs/INDEX.md` 或 `scripts/personal-doctor.ps1` 变更时把 `scripts/personal-doctor.ps1` 纳入验证计划。
- `.gitignore` 变更仍保留 `scripts/clean-local-artifacts.ps1` 清理预览计划，避免 Doctor 计划补齐时影响既有清理边界。
- `scripts/agent-regression-check.ps1` 新增静态 marker 和动态输出检查，固定 `docs\INDEX.md` 的提交前计划必须包含 Doctor。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles docs\INDEX.md` 通过，输出包含 Doctor。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles docs\INDEX.md` 通过，focused checks 与 pre-commit 计划一致。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles .gitignore` 通过，输出包含 Doctor 和清理预览。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\personal-doctor.ps1` 通过，输出包含 Doctor。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -SkipRepoMapGeneration` 通过；仅因显式跳过 repo map 生成返回 review，新增 docs index Doctor 动态检查为 pass。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` 通过；Doctor 因本轮未提交改动返回 working tree review。
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动删除。

#### Secret handling
- 本轮只处理本地提交前计划映射、Agent 回归和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - pre-commit 补齐自用维护文档门禁计划

#### Completed
- `scripts/pre-commit-local.ps1` 对 `docs/PERSONAL_SELF_USE_MAINTENANCE.md` 和 `docs/PERSONAL_TESTING_TIERS.md` 变更补充 `scripts/personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf` 计划。
- `scripts/pre-commit-local.ps1` 对同类自用维护文档变更补充 `scripts/personal-quick-check.ps1 -FastOnly` 计划，和 `scripts/test-impact-plan.ps1` 的 focused checks 对齐。
- `scripts/agent-regression-check.ps1` 新增静态 marker 和动态输出检查，固定自用维护文档提交前计划必须包含清理预览、push gate 和 quick check。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles docs\PERSONAL_SELF_USE_MAINTENANCE.md` 通过，输出包含清理预览、push gate 和 quick check。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles docs\PERSONAL_SELF_USE_MAINTENANCE.md` 通过，focused checks 与 pre-commit 计划一致。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles docs\PERSONAL_TESTING_TIERS.md` 通过，输出包含周检、清理预览、push gate 和 quick check。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -SkipRepoMapGeneration` 通过；仅因显式跳过 repo map 生成返回 review，新增自用维护文档动态检查为 pass。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1 -FastOnly` 通过；Doctor 因本轮未提交改动返回 working tree review，临时 `alaric.exe` 已自动删除。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf` 通过；dirty working tree 已按本轮脚本验证场景显式允许。
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动删除。

#### Secret handling
- 本轮只处理本地提交前计划映射、Agent 回归和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - pre-commit 补齐周检文档维护计划

#### Completed
- `scripts/pre-commit-local.ps1` 对 `docs/PERSONAL_WEEKLY_CHECKLIST.md` 和 `docs/PERSONAL_TESTING_TIERS.md` 变更补充 `scripts/personal-weekly-maintenance.ps1 -Quick -SkipFrontendPerf` 计划。
- `scripts/pre-commit-local.ps1` 对个人维护、测试分层和周检文档变更补充 `scripts/clean-local-artifacts.ps1` 清理预览计划，和 `scripts/test-impact-plan.ps1` 的 focused checks 保持一致。
- `scripts/agent-regression-check.ps1` 新增静态 marker 和动态输出检查，固定 `docs\PERSONAL_WEEKLY_CHECKLIST.md` 的提交前计划必须包含周检和清理预览。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles docs\PERSONAL_WEEKLY_CHECKLIST.md` 通过，输出包含周检和清理预览。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles docs\PERSONAL_WEEKLY_CHECKLIST.md` 通过，focused checks 与 pre-commit 计划一致。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -SkipRepoMapGeneration` 通过；仅因显式跳过 repo map 生成返回 review，新增周检文档动态检查为 pass。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-weekly-maintenance.ps1 -Quick -SkipFrontendPerf` 通过；Doctor 因本轮未提交改动返回 working tree review，整体周检为 ok。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，预览为 0 个候选。
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动删除。

#### Secret handling
- 本轮只处理本地提交前计划映射、Agent 回归和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - ChangedFiles 模拟输入兼容仓库绝对路径

#### Completed
- `scripts/test-impact-plan.ps1` 的 `Normalize-ChangedFiles` 现在会把仓库内绝对路径规范为仓库相对路径，避免复制完整本地路径时漏判影响面。
- `scripts/pre-commit-local.ps1` 同步支持仓库内绝对路径输入，保持模拟计划和提交前计划一致。
- `scripts/agent-regression-check.ps1` 将前端依赖动态检查改为传入 `frontend\package.json` 的仓库绝对路径，固定该自用场景。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles <repo>\frontend\package.json` 通过，输出规范化为 `frontend/package.json` 并建议 `npm ci`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles <repo>\frontend\package.json` 通过，输出规范化为 `frontend/package.json` 并建议 `npm ci`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -SkipRepoMapGeneration` 通过；仅因显式跳过 repo map 生成返回 review，新增绝对路径动态检查为 pass。
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动删除。

#### Secret handling
- 本轮只处理本地验证脚本路径规范化、Agent 回归和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - ChangedFiles 模拟输入兼容 Windows 路径

#### Completed
- `scripts/test-impact-plan.ps1` 新增 `Normalize-ChangedFiles`，统一把模拟输入和 git diff 文件列表规范为 `/` 分隔的仓库相对路径。
- `scripts/pre-commit-local.ps1` 同步使用相同规范化逻辑，避免手动传入 `frontend\package.json` 时漏掉前端依赖变更计划。
- `scripts/agent-regression-check.ps1` 新增规范化 marker，并把 frontend dependency 动态检查改为使用反斜杠路径输入。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles 'frontend\package.json'` 通过，输出规范化为 `frontend/package.json` 并建议 `npm ci`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles 'frontend\package.json'` 通过，输出规范化为 `frontend/package.json` 并建议 `npm ci`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -SkipRepoMapGeneration` 通过；新增规范化 marker 均为 pass。
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动删除。

#### Secret handling
- 本轮只处理本地验证脚本路径规范化、Agent 回归 marker 和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 记录 ChangedFiles 模拟验证入口

#### Completed
- `docs/PERSONAL_TESTING_TIERS.md` 补充 `scripts\test-impact-plan.ps1 -ChangedFiles frontend/package.json` 示例，方便不制造真实 diff 时复核影响计划。
- `docs/PERSONAL_TESTING_TIERS.md` 补充 `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles frontend/package.json` 示例，方便复核提交前计划映射。
- `docs/INDEX.md` 的提交前本地门禁和个人测试分层说明同步提到 `-ChangedFiles` 模拟文件列表。
- `scripts/agent-regression-check.ps1` 新增文档 marker，固定测试分层文档和索引中的 ChangedFiles 说明。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles frontend/package.json` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles frontend/package.json` 通过。
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -SkipRepoMapGeneration` 通过；新增文档 marker 均为 pass。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动删除。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` 通过，无 block；因本轮存在未提交改动返回 working tree review。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，预览为 0 个候选。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1 -FastOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-weekly-maintenance.ps1 -Quick -SkipFrontendPerf` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf` 通过。

#### Secret handling
- 本轮只处理本地验证说明、文档索引和 Agent 回归 marker；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - pre-commit 支持模拟变更计划自检

#### Completed
- `scripts/pre-commit-local.ps1` 新增可选 `-ChangedFiles` 参数，允许不制造真实 git diff 就验证提交前计划输出。
- Agent 回归扩展 frontend dependency 动态检查，会实际运行 `scripts/pre-commit-local.ps1 -PlanOnly -ChangedFiles frontend/package.json`，确认 `npm ci` 位于 frontend lint 之前。
- `Invoke-NativeCommandText` 调整为捕获 stderr 但按 native exit code 判定失败，避免 Git 行尾 warning 误伤动态输出检查。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles frontend/package.json` 通过，输出先列出 `cd frontend && npm ci`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles frontend/package.json` 通过，输出仍与 pre-commit 模拟计划一致。
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -SkipRepoMapGeneration` 通过；新增 `agent.script.precommit_frontend_dependency_install_output` 检查为 pass。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动删除。

#### Secret handling
- 本轮只处理本地提交前验证计划、Agent 回归和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 前端依赖变更先提示 npm ci

#### Completed
- `scripts/test-impact-plan.ps1` 识别 `frontend/package.json`、`frontend/package-lock.json` 和 `frontend/npm-shrinkwrap.json` 变更，并在前端 lint、test、build 前先提示 `cd frontend && npm ci`。
- `scripts/pre-commit-local.ps1` 同步加入同一条验证计划和实际执行分支，避免依赖清单变更时直接使用过期 `node_modules` 验证。
- `scripts/agent-regression-check.ps1` 新增 marker，固定 impact plan 与 pre-commit 对前端依赖清单变更的 `npm ci` 覆盖。
- Agent 回归会实际模拟 `frontend/package.json` 变更，确认 impact plan 输出中 `npm ci` 位于 frontend lint 之前。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles frontend/package.json` 通过，输出先列出 `cd frontend && npm ci`。
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -SkipRepoMapGeneration` 通过；新增 frontend dependency install marker 和动态输出顺序检查均为 pass。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动删除。

#### Secret handling
- 本轮只处理本地验证计划脚本和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Agent 回归动态验证 focused impact 输出

#### Completed
- `scripts/agent-regression-check.ps1` 新增 `Invoke-NativeCommandText` helper，用于在回归检查中捕获本地命令输出并保留失败退出码。
- Agent 回归现在会实际运行 `scripts/test-impact-plan.ps1 -ChangedFiles internal/release/onboarding.go`，并断言输出包含 `Focused Go checks` 和 `RunnerProjectOnboardingSmoke`。
- 该检查补齐上一轮静态 marker 的盲区，确保 release onboarding 变更的 focused Go 建议不仅存在于源码中，也能真实出现在 impact plan 输出里。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles internal/release/onboarding.go` 通过，输出包含 release onboarding focused Go 测试命令。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -SkipRepoMapGeneration` 通过；新增 `agent.script.impact_release_onboarding_focused_go_output` 检查为 pass。
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动删除。

#### Secret handling
- 本轮只处理本地回归脚本输出断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - impact plan 支持模拟变更文件自检

#### Completed
- `scripts/test-impact-plan.ps1` 新增可选 `-ChangedFiles` 参数，允许不制造真实 git diff 就验证影响计划输出。
- 默认不传 `-ChangedFiles` 时仍使用 staged、unstaged 和 untracked 文件自动推导，保持日常使用行为不变。
- `scripts/agent-regression-check.ps1` 的 release onboarding focused Go marker 扩展为同时要求 `ChangedFiles` 自检入口和 `RunnerProjectOnboardingSmoke` focused 建议。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles internal/release/onboarding.go` 通过，输出包含 release onboarding focused Go 测试命令。
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动删除。

#### Secret handling
- 本轮只处理本地影响计划脚本自检入口和回归 marker；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - impact plan 补充 release onboarding focused Go 建议

#### Completed
- `scripts/test-impact-plan.ps1` 新增 `Get-GoFocusedTestSuggestions`，当 diff 涉及 `internal/release/onboarding.go` 或 `internal/release/runner_test.go` 时提示 release onboarding focused Go 测试命令。
- impact plan 输出新增 `Focused Go checks` 区块，避免只给出包级测试，方便本地先跑更窄的高信号验证。
- `scripts/agent-regression-check.ps1` 新增 marker，固定 release onboarding focused Go 建议不被误删。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前脚本 diff 会显示 `Focused Go checks` 区块。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -SkipRepoMapGeneration` 通过；因显式跳过 repo map 生成返回 review，新增 marker 为 pass。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动删除。
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。

#### Secret handling
- 本轮只处理本地验证建议脚本和回归 marker；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - onboarding Git 查询去重

#### Completed
- `internal/release/onboarding.go` 在 `runProjectOnboardingSmoke` 内复用一次 `isGitWorkTree` 结果，避免 ignore/tracked 检查重复执行 `git rev-parse`。
- 将本地凭据 tracked 检查和 `.alaric/` runtime artifact tracked 检查合并为一次 `git ls-files`，再用 `splitTrackedOnboardingPaths` 区分 fail 与 warning。
- 保留 `gitIgnoresAll`、`trackedGitFiles` 对外的非 Git 仓库保护，同时新增内部 `*InGitWorkTree` helper 供 onboarding 已确认 Git 仓库后复用。
- `internal/release/runner_test.go` 新增 runtime artifact 拆分测试，覆盖 `.alaric/` 大小写路径。

#### Verification
- `go test -count=1 -v ./internal/release -run "Test(SplitTrackedOnboardingPathsSeparatesRuntimeArtifacts|GitIgnoresAllBatchesPathsIncludingLastItem|RunnerProjectOnboardingSmoke(PassesForRepo|HandlesNonGitDirectory|WarnsForPartialSecretIgnores|FailsForTrackedSensitiveConfig|FailsForTrackedExtendedSensitivePath))$"` 通过，focused onboarding 相关测试约 27 秒完成。
- `go test -count=1 ./internal/release` 通过。
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。

#### Secret handling
- 本轮只处理 onboarding smoke 的 Git 查询去重和占位路径测试；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - onboarding ignore 检查批量化

#### Completed
- `internal/release/onboarding.go` 将 onboarding smoke 的 `git check-ignore` 从逐路径进程调用改为一次 `--stdin` 批量调用，减少本地自检和相关测试的 Git 进程启动成本。
- 新增 `runGitForOnboardingInput` 和 `nonEmptyLines` helper，保留 Git 命令超时、工作目录和输出解析的现有边界。
- `internal/release/runner_test.go` 新增 `TestGitIgnoresAllBatchesPathsIncludingLastItem`，确认批量 stdin 输入末尾补换行，最后一个路径也会被识别。

#### Verification
- `go test -count=1 -v ./internal/release -run "Test(GitIgnoresAllBatchesPathsIncludingLastItem|RunnerProjectOnboardingSmoke(PassesForRepo|WarnsForPartialSecretIgnores|FailsForTrackedSensitiveConfig|FailsForTrackedExtendedSensitivePath))$"` 通过，focused onboarding 相关测试约 59 秒完成。
- `go test -count=1 ./internal/release` 通过。
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。

#### Secret handling
- 本轮只处理 onboarding smoke 的 Git ignore 批量查询和占位路径测试；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - onboarding ignore 覆盖语义收紧

#### Completed
- `internal/release/onboarding.go` 的 `ignored_paths` 结论改为所有常见本地凭据路径都被 Git ignore 覆盖时才输出 pass。
- 对部分覆盖场景新增 warning：只忽略少数路径时不再误报 `pass ignored_paths`，并列出缺失的 ignore 覆盖项。
- `internal/release/runner_test.go` 新增部分 ignore 覆盖回归测试，模拟只忽略 `.env` 的仓库，确认 onboarding smoke 只警告不失败且不会误报 pass。

#### Verification
- `go test -count=1 -v ./internal/release -run "TestRunnerProjectOnboardingSmoke(PassesForRepo|WarnsForPartialSecretIgnores|FailsForTrackedSensitiveConfig|FailsForTrackedExtendedSensitivePath)$"` 通过。
- `go test -count=1 ./internal/release` 通过。
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。

#### Secret handling
- 本轮只处理 onboarding smoke 的 ignore 覆盖判断和占位测试文件；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - onboarding smoke 对齐扩展敏感路径检查

#### Completed
- `internal/release/onboarding.go` 将 project onboarding smoke 使用的本地凭据忽略检查和 tracked 检查路径抽成 `onboardingSecretIgnorePaths`、`onboardingLocalCredentialPathspecs`，避免和其他安全护栏继续漂移。
- onboarding smoke 补齐 `.env.production`、`credentials*`、`service-account*.json`、`secrets.*`、私钥文件名和证书/密钥后缀等扩展敏感路径检查。
- `internal/release/runner_test.go` 新增 tracked `service-account-test.json` 的回归测试，确认扩展敏感路径会让 onboarding smoke 失败。

#### Verification
- `go test -count=1 -v ./internal/release -run "TestRunnerProjectOnboardingSmoke(FailsForTrackedSensitiveConfig|FailsForTrackedExtendedSensitivePath|PassesForRepo)$"` 通过。
- `go test -count=1 ./internal/release` 通过。
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。

#### Secret handling
- 本轮只处理 onboarding smoke 的路径清单和占位 JSON 测试文件；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Go secret scanner 补齐 `.alaric/` 大小写路径拦截

#### Completed
- `internal/git/secret_scan.go` 的 `.alaric/` 路径级拦截改为先规范化 slash 路径并统一小写，避免 Windows 本地大小写不敏感场景下 `.Alaric/`、`.ALARIC/` 等变体绕过 Go scanner。
- `internal/git/git_test.go` 的 `TestIsSensitiveFile` 补充 `.alaric` 目录本身、大小写变体和嵌套 `.alaric/` 目录用例。

#### Verification
- `go test -count=1 -v ./internal/git -run TestIsSensitiveFile` 通过。
- `go test -count=1 -short ./internal/git` 通过。
- `go test -count=1 ./internal/git` 通过。
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。

#### Secret handling
- 本轮只处理本地 secret scanner 的路径归一化和表格测试；测试内容不包含真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Go secret scanner 对齐本地私密路径护栏

#### Completed
- `internal/git/secret_scan.go` 的 `sensitiveFilePatterns` 补齐 `.z9.toml`、`.z9.local.toml`、`credentials*.json`、`credentials.yaml`、`service-account*.json` 等项目级私密路径规则。
- `isSensitiveFile` 新增 `.alaric/` 路径级拦截，避免只检查 basename 时漏过本地运行态目录。
- `ScanStagedForSecrets` 改用 `--diff-filter=ACMR`，和 PowerShell pre-commit 一致，只阻止新增/复制/修改/重命名的敏感文件，允许删除历史敏感文件的清理提交。
- `internal/git/git_test.go` 补充敏感路径表格用例和删除 `.env` 的 staged 清理场景。

#### Verification
- `go test -count=1 -v ./internal/git -run "Test(IsSensitiveFile|ScanStagedForSecrets_AllowsDeletingSensitiveFile|ScanStagedForSecrets_SensitiveFile|ScanStagedForSecrets_CleanContent)$"` 通过。
- `go test -count=1 -short ./internal/git` 通过。
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `go test -count=1 ./internal/git` 和完整 `scripts\pre-commit-local.ps1` 在本机 300 秒内未结束，卡在既有 git 集成测试总耗时；本轮已用新增相关测试、`-short` 包测试和项目约定 PlanOnly 门禁覆盖改动。

#### Secret handling
- 本轮只处理本地 Go secret scanner 的文件名/路径规则、删除清理场景测试和进度记录；测试内容只使用占位配置，不读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 敏感文件路径规则对齐 Go scanner

#### Completed
- `.gitignore`、`AGENTS.md`、`scripts/pre-commit-local.ps1` 补齐 `.env.production`、`credentials.yml`、`credentials.yaml`、`secrets.yml`、`secrets.yaml`、`*.pkcs12`、`*.pfx`、`id_rsa`、`id_ed25519`、`id_ecdsa` 等常见敏感路径规则，和 `internal/git/secret_scan.go` 的敏感文件集合保持一致。
- `scripts/personal-doctor.ps1`、`scripts/agent-behavior-fixtures.ps1`、`scripts/agent-regression-check.ps1` 同步扩展 ignore 和 tracked-private 检查，避免不同本地门禁之间规则漂移。
- `scripts/agent-regression-check.ps1` 新增 `agent.script.precommit_extended_private_paths` marker，固定 pre-commit 对扩展敏感路径的拦截。

#### Verification
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.script.precommit_extended_private_paths` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-behavior-fixtures.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过，实际执行影响计划、Doctor、清理预览、Agent 上下文包、Agent 回归和 Web 启动预检。
- PowerShell 内存合成路径检查确认 `.env.production`、`credentials.yml`、`secrets.yaml`、`id_ed25519`、`sample.pkcs12`、`sample.pfx` 均被 `Get-ForbiddenCommitPathPattern` 命中。

#### Secret handling
- 本轮只处理敏感文件名/通配符规则、门禁联动、回归检查和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - pre-commit diff secret 命中输出脱敏

#### Completed
- `scripts/pre-commit-local.ps1` 的 `Test-SecretDiff` 命中疑似 secret 时不再打印新增行原文，只输出脱敏后的命中行数，避免本地门禁把真实 key/token 回显到终端。
- `scripts/agent-regression-check.ps1` 新增 `agent.script.precommit_diff_secret_output_redacted`，检查 `Test-SecretDiff` 不再使用 `Write-Host $_.Line` 且保留脱敏输出 marker。

#### Verification
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.script.precommit_diff_secret_output_redacted` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过，实际执行影响计划、Agent 上下文包、Agent 回归和 Web 启动预检。
- 静态检查确认 `Test-SecretDiff` 不再包含 `Write-Host $_.Line`，并保留 `possible secret found in diff output; redacted` 脱敏输出 marker。

#### Secret handling
- 本轮只处理提交前本地 secret 扫描输出脱敏、回归检查和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - pre-commit 阻止 staged 敏感路径

#### Completed
- `scripts/pre-commit-local.ps1` 新增 `Get-ForbiddenCommitPathPattern` 和 `Test-ForbiddenStagedFiles`，在 secret 内容扫描前直接阻止 staged 的 `.env`、`.z9.toml`、`.alaric.toml`、`.alaric/`、`*.pem`、`*.key`、`credentials*.json`、`service-account*.json` 等敏感路径。
- staged 路径检查只看 `ACMR` 变更，避免阻止删除历史敏感路径的清理提交。
- `scripts/agent-regression-check.ps1` 新增 pre-commit staged 敏感路径 marker，防止这层路径级护栏以后被误删。

#### Verification
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.script.precommit_forbidden_staged_paths` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过，实际执行影响计划、Agent 上下文包、Agent 回归和 Web 启动预检。
- PowerShell 内存合成路径检查通过，`.env`、`.alaric/settings.json`、`sample.pem`、`credentials-prod.json`、`service-account-dev.json` 5 类敏感路径均被 `Get-ForbiddenCommitPathPattern` 命中，删除路径场景由 `--diff-filter=ACMR` 排除。

#### Secret handling
- 本轮只处理提交前本地敏感路径护栏、回归 marker 和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - pre-commit secret 扫描覆盖补齐

#### Completed
- `scripts/pre-commit-local.ps1` 将 diff 与 untracked 文件 secret 扫描的正则抽成 `Get-SecretPattern`，避免两处 pattern 漂移。
- 提交前扫描补齐 `github_pat_`、Google OAuth `ya29.`、Slack `xox*`、`secret`、`auth_token`、`passwd`、`pwd` 等常见形态，和项目内 Go secret scanner 的覆盖更一致。
- `scripts/agent-regression-check.ps1` 新增 pre-commit secret pattern marker，防止共享 pattern 和扩展覆盖以后被误删。

#### Verification
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.script.precommit_secret_pattern_helper` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 上下文包、Agent 回归、pre-commit 计划和 Web 启动预检。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，secret scan 未对本轮 pattern 文本误报。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过，实际执行影响计划、Agent 上下文包、Agent 回归和 Web 启动预检。
- PowerShell 内存合成样本检查通过，`github_pat_`、`ya29.`、`xoxb-`、`auth_token=` 和 `passwd=` 5 类形态均被 `Get-SecretPattern` 命中，未写入仓库文件。

#### Secret handling
- 本轮只处理提交前本地 secret 扫描 pattern、回归 marker 和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - repo map 补齐 Agent 维护入口

#### Completed
- `scripts/update-repo-map.ps1` 的 Common Entry Points 补齐当前 Agent 维护链路入口：repo map、context pack、Agent 回归、pre-commit、本地变更留痕和进程健康观察脚本。
- `scripts/test-impact-plan.ps1` 和 `scripts/pre-commit-local.ps1` 将 `scripts/update-repo-map.ps1` 纳入 Agent 回归触发范围，避免 repo map 生成逻辑变更只刷新上下文包而不校验回归边界。
- `scripts/agent-regression-check.ps1` 新增 repo map 维护入口检查，实际生成 `.alaric/repo-map.md` 后验证关键 Agent 维护脚本都在 Common Entry Points 中。

#### Verification
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-repo-map.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.repo_map_common_entrypoints` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 上下文包、Agent 回归、pre-commit 计划和 Web 启动预检。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，验证计划已列出 `scripts\agent-regression-check.ps1`。
- `Select-String` 确认生成的 `.alaric\repo-map.md` 包含 `scripts/update-repo-map.ps1`、`scripts/update-agent-context-pack.ps1`、`scripts/agent-regression-check.ps1`、`scripts/pre-commit-local.ps1`、`scripts/record-ai-change.ps1` 和 `scripts/watch-process-health.ps1`。

#### Secret handling
- 本轮只处理本地 repo map 入口清单、门禁联动、回归检查和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Doctor JSON 报告输出加安全护栏

#### Completed
- `scripts/personal-doctor.ps1` 新增仓库内 `OutputPath` 校验：`-Json -OutputPath` 写入仓库内路径时必须命中 `.gitignore`，避免把本机诊断报告误写到可提交位置。
- `scripts/pre-commit-local.ps1` 将 `scripts/personal-doctor.ps1` 纳入 Agent 边界变更，Doctor 脚本变化会执行 `scripts/agent-regression-check.ps1`。
- `scripts/agent-regression-check.ps1` 新增 Doctor 报告输出和 pre-commit 接线 marker，防止护栏以后被误删。

#### Verification
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 Doctor 报告输出相关 marker 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 上下文包、Agent 回归、Doctor 和 pre-commit 计划。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，验证计划已列出 `scripts\agent-regression-check.ps1`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` 通过；本轮未提交改动导致 `git.working_tree` 为 review，符合预期。
- 手动验证 `.alaric` 下 ignored JSON 报告可写入并删除；未忽略的 `docs` 输出路径会被拒绝，且不会写出测试文件。

#### Secret handling
- 本轮只处理本地 Doctor 报告输出护栏、门禁联动、回归 marker 和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 进程健康观察输出加安全护栏

#### Completed
- `scripts/watch-process-health.ps1` 新增仓库内输出路径校验：如果 `OutputPath` 位于仓库内，必须命中 `.gitignore`，避免把本地进程健康样本误写到可提交路径。
- `scripts/watch-process-health.ps1` 的报告和失败样本改用降敏后的 status endpoint，避免把手动传入 URL 的路径或查询片段写入 JSON 或控制台错误摘要。
- `scripts/test-impact-plan.ps1` 和 `scripts/pre-commit-local.ps1` 将 `scripts/watch-process-health.ps1` 纳入 Agent 边界变更，脚本变更会建议或执行 `scripts/agent-regression-check.ps1`。
- `scripts/agent-regression-check.ps1` 新增进程健康观察脚本相关 marker，固定输出路径护栏、URL 降敏和门禁接线。

#### Verification
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增进程健康观察脚本 marker 均为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 上下文包、Agent 回归、pre-commit 计划和 Web 启动预检。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，验证计划已列出 `scripts\agent-regression-check.ps1`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\watch-process-health.ps1 -CheckOnly` 通过。
- 手动验证未忽略的仓库内 `OutputPath` 会被拒绝，且不会写出测试文件。
- 手动验证失败采样 JSON 中的 `status_url` 只保留降敏 endpoint，原始 URL 路径和查询片段未写入；临时输出已删除。

#### Secret handling
- 本轮只处理本地进程健康观察脚本、门禁联动、回归 marker 和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - AI 变更留痕避免同名覆盖

#### Completed
- `scripts/record-ai-change.ps1` 新增唯一文件名生成逻辑：同一秒同一目标已存在记录时自动追加序号，避免覆盖旧的本地 AI 变更记录。
- `scripts/test-impact-plan.ps1` 和 `scripts/pre-commit-local.ps1` 将 `scripts/record-ai-change.ps1` 纳入 Agent 边界变更，脚本变更会建议或执行 `scripts/agent-regression-check.ps1`。
- `scripts/agent-regression-check.ps1` 新增 AI 变更留痕相关 marker，固定唯一文件名、安全不写 diff 内容、影响计划和 pre-commit 回归接线。

#### Verification
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 AI 变更留痕 marker 均为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 上下文包、Agent 回归、pre-commit 计划和 Web 启动预检。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，验证计划已列出 `scripts\agent-regression-check.ps1`。
- PowerShell AST 提取 `Get-UniqueChangeRecordPath` 后直接验证同名文件碰撞分支，返回 `same-2.md`，临时 `.alaric` 测试目录已删除。

#### Secret handling
- 本轮只处理本地 AI 变更记录脚本、门禁联动、回归 marker 和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 个人工作约定纳入 Agent 上下文包

#### Completed
- `scripts/update-agent-context-pack.ps1` 将 `docs/PERSONAL_WORKING_RULES.md` 加入本地 Agent 上下文包，确保新会话能直接看到个人自用协作、验证、提交和安全约定。
- `docs/AGENT_CONTEXT_WORKFLOW.md` 补充个人工作约定来源说明，避免上下文包内容和生成脚本脱节。
- `scripts/test-impact-plan.ps1` 和 `scripts/pre-commit-local.ps1` 将 `docs/PERSONAL_WORKING_RULES.md` 变化纳入 Agent 上下文包生成建议和提交前验证计划。
- `scripts/agent-regression-check.ps1` 新增个人工作约定相关 marker，防止上下文包、影响计划和 pre-commit 联动以后被误删。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增个人工作约定相关 marker 均为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 上下文包、Agent 回归、pre-commit 计划和 Web 启动预检。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过，生成的 `.alaric\context\agent-context.md` 已包含 `Personal Working Rules` 来源段落。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，验证计划已列出 `scripts/update-agent-context-pack.ps1`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，清理预览候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过，实际执行影响计划、Agent 上下文包生成、Agent 回归和 Web 启动预检。

#### Secret handling
- 本轮只处理本地 Agent 上下文包来源、门禁联动、回归 marker 和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - pre-commit 执行 Agent 上下文包验证

#### Completed
- `scripts/pre-commit-local.ps1` 新增 `hasAgentContext` 检测：遇到 `AGENTS.md`、`DEV_PROGRESS.md`、`docs/PROJECT_CONTEXT_SUMMARY.md`、`docs/MCP_SECURITY_POLICY.md`、`docs/LSP_CONTEXT_POLICY.md`、上下文生成脚本或 Agent 回归脚本变化时，把 `scripts/update-agent-context-pack.ps1` 加入实际验证计划。
- `scripts/pre-commit-local.ps1` 新增 `scripts/update-agent-context-pack.ps1` 的执行分支，非 `-PlanOnly` 模式会真实生成并校验本地 Agent 上下文包。
- `scripts/agent-regression-check.ps1` 新增 `agent.script.precommit_agent_context_pack`，防止提交前门禁以后丢失 Agent 上下文包验证。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 上下文包、Agent 回归、pre-commit 计划和 Web 启动预检。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.script.precommit_agent_context_pack` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，验证计划已列出 `scripts/update-agent-context-pack.ps1`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过，Agent 上下文包可正常生成。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，清理预览候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过，实际执行影响计划、Agent 上下文包生成、Agent 回归和 Web 启动预检。

#### Secret handling
- 本轮只处理提交前本地门禁、Agent 回归 marker 和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Agent 回归 marker 增加 ASCII 兼容保护

#### Completed
- `scripts/agent-regression-check.ps1` 新增 `Test-AsciiText`，在执行文档和脚本 marker 前先检查 pattern 是否为 ASCII，避免 Windows PowerShell 读取 `.ps1` 时把中文正则或其他非 ASCII pattern 解析成乱码。
- `scripts/agent-regression-check.ps1` 新增 `agent.script.agent_regression_ascii_marker_guard`，要求 ASCII marker 保护逻辑持续存在。
- 这轮只增强 Agent 回归脚本的自保护能力，不改变业务运行路径、构建流程或外部写操作。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.script.agent_regression_ascii_marker_guard` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 上下文包、Agent 回归、提交前计划和 Web 启动预检。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过，Agent 上下文包可正常生成。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动清理。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，清理预览候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过，实际执行影响计划、Agent 回归和 Web 启动预检。

#### Secret handling
- 本轮只处理 Agent 回归 marker 兼容性保护和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 文档索引对齐 Agent 回归范围

#### Completed
- `docs/INDEX.md` 的 Agent 回归检查说明补齐当前真实覆盖范围：`AGENTS.md`、README 本地维护入口、文档索引、敏感文件忽略、repo map、Agent 上下文包和 `pre-commit-local.ps1` 等本地门禁联动边界。
- `scripts/agent-regression-check.ps1` 新增 `agent.docs.index.agent_regression_scope`，防止文档索引以后漏掉 README 和本地门禁联动范围。
- 首次新增中文正则 marker 时发现 PowerShell 当前读取编码会导致 pattern 乱码，已改为 ASCII 稳定 marker：`agent-regression-check.ps1`、`README` 和 `pre-commit-local.ps1`。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.docs.index.agent_regression_scope` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 上下文包、Agent 回归、Doctor、周检快速模式、清理预览和推送前门禁轻量模式。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，验证计划包含影响计划、Agent 回归和 Web 启动预检。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` 通过，唯一 review 是本轮未提交改动。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过，Agent 上下文包可正常生成。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过，实际执行影响计划、Agent 回归和 Web 启动预检。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-weekly-maintenance.ps1 -Quick -SkipFrontendPerf` 通过；frontend performance smoke 按本轮参数跳过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf` 通过；Full personal quick check 和 frontend performance smoke 按本轮参数跳过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，清理预览候选数为 0。

#### Secret handling
- 本轮只处理文档索引说明、Agent 回归 marker 和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - README 本地入口纳入 Agent 回归保护

#### Completed
- `scripts/agent-regression-check.ps1` 新增 `agent.docs.readme.local_entrypoints`，要求 `README.md` 持续保留本地自用维护入口：`dev-web.ps1`、`pre-commit-local.ps1`、`personal-quick-check.ps1` 和 `clean-local-artifacts.ps1`。
- `scripts/test-impact-plan.ps1` 将 `README.md` 变更纳入 Agent 回归建议，避免 README 入口变更只被当作普通文档处理。
- `scripts/pre-commit-local.ps1` 将 `README.md` 纳入 Agent 边界文件，非 `-PlanOnly` 提交前门禁会实际运行 `scripts/agent-regression-check.ps1`。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 README、影响计划和 pre-commit 三个保护 marker 均为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前脚本 diff 建议 Agent 上下文包、Agent 回归、pre-commit 计划和 Web 启动预检。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，验证计划包含影响计划、Agent 回归和 Web 启动预检。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过，Agent 上下文包可正常生成。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动清理。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，清理预览候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过，实际执行影响计划、Agent 回归和 Web 启动预检。

#### Secret handling
- 本轮只处理 README 本地入口的回归保护脚本和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - README 补齐本地自用维护入口

#### Completed
- `README.md` 的 Development 区新增本地自用优先入口，把 `scripts/dev-web.ps1 -CheckOnly`、`scripts/pre-commit-local.ps1 -PlanOnly`、`scripts/personal-quick-check.ps1 -FastOnly` 和 `scripts/clean-local-artifacts.ps1` 放到快速可见位置。
- 这轮只补充现有维护脚本的入口说明，不改变构建、测试、运行逻辑。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，确认本轮影响面为 Documentation/progress，并建议提交前计划门禁。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动清理。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1 -FastOnly` 通过，Go 快速测试、Windows binary build 和 Web startup precheck 均通过；临时 `alaric.exe` 已自动清理。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，清理预览候选数为 0。

#### Secret handling
- 本轮只补充 README 本地维护入口和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Agent 回归保护清理入口说明

#### Completed
- `scripts/agent-regression-check.ps1` 新增 `agent.docs.index.local_cleanup_coverage`，要求 `docs/INDEX.md` 的本地临时产物清理入口持续说明 coverage 报告覆盖。
- `scripts/agent-regression-check.ps1` 新增 `agent.docs.index.local_cleanup_debug`，要求 `docs/INDEX.md` 的本地临时产物清理入口持续说明 debug/log 调试产物覆盖。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.docs.index.local_cleanup_coverage` 和 `agent.docs.index.local_cleanup_debug` 均为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 上下文包、Agent 回归和提交前计划门禁。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动清理。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` 通过，唯一 review 是本轮未提交改动。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，清理预览候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过，Agent 上下文包可正常生成。

#### Secret handling
- 本轮只处理文档索引说明的 Agent 回归保护；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Agent 回归保护清理产物 ignore 边界

#### Completed
- `scripts/agent-behavior-fixtures.ps1` 的本地 ignored artifact 检查新增 coverage 探针：`coverage/probe.txt`、`frontend/coverage/probe.txt`、`coverage.out`、`sample_coverage.out` 和 `sample_coverage_new.out`。
- `scripts/agent-behavior-fixtures.ps1` 的本地 ignored artifact 检查新增 debug/log 探针：`debug_js.txt`、`test-sse.html`、`alaric_web.log`、`alaric_web.err` 和 `cmd/debug_api/probe.txt`。
- `scripts/agent-regression-check.ps1` 同步扩展 `agent.ignore.*` 检查，防止 `.gitignore` 以后丢失这些清理脚本依赖的忽略边界。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-behavior-fixtures.ps1` 通过，新增 coverage/debug ignore 探针均为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.ignore.coverage/*`、`agent.ignore.frontend/coverage/*` 和 debug/log 探针均为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 上下文包、Agent 回归和提交前计划门禁。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动清理。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` 通过，唯一 review 是本轮未提交改动。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，清理预览候选数为 0。

#### Secret handling
- 本轮只处理本地清理产物 ignore 回归保护；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 清理脚本覆盖 coverage 报告

#### Completed
- `scripts/clean-local-artifacts.ps1` 新增 coverage 产物覆盖：`coverage/`、`frontend/coverage/`、`coverage.out`、`*_coverage.out` 和 `*_coverage_new.out`。
- `scripts/agent-regression-check.ps1` 新增 `agent.script.clean_local_coverage_artifacts`，防止清理脚本以后丢失 coverage 报告覆盖。
- `docs/INDEX.md` 的本地临时产物清理入口同步说明会覆盖 coverage 报告。
- 使用 `scripts\clean-local-artifacts.ps1 -Apply` 清理了本机已有的 ignored `frontend/coverage/` 生成目录，随后清理预览为 0。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 首次预览发现 `frontend/coverage/`，`-Apply` 删除后再次预览为 0。
- 临时创建 `coverage/`、`frontend/coverage/`、`coverage.out`、`sample_coverage.out` 和 `sample_coverage_new.out` 后，`scripts\clean-local-artifacts.ps1 -Json` 检出 5 个候选，随后 `scripts\clean-local-artifacts.ps1 -Apply` 删除成功，探针路径无残留。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.script.clean_local_coverage_artifacts` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 回归、上下文包、Doctor、清理和提交前计划门禁。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` 通过，唯一 review 是本轮未提交改动。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动清理。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过，Agent 上下文包可正常生成。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-weekly-maintenance.ps1 -Quick -SkipFrontendPerf` 通过；frontend performance smoke 按本轮参数跳过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf` 通过；Full personal quick check 和 frontend performance smoke 按本轮参数跳过。

#### Secret handling
- 本轮只处理 ignored coverage 报告清理范围、文档说明和 Agent 回归标记；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 清理脚本覆盖本地调试产物

#### Completed
- `scripts/clean-local-artifacts.ps1` 新增根目录本地调试产物覆盖：`debug_js.txt`、`test-sse.html`、`alaric_web.log`、`alaric_web.err` 和 `cmd/debug_api/`。
- `scripts/agent-regression-check.ps1` 新增 `agent.script.clean_local_debug_artifacts`，防止清理脚本以后丢失这些 debug/log 调试产物覆盖。
- `docs/INDEX.md` 的本地临时产物清理入口同步说明会覆盖本地 debug/log 调试产物。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 首次预览为 0，确认本轮测试前没有待清理本地产物。
- 临时创建 `debug_js.txt`、`test-sse.html`、`alaric_web.log`、`alaric_web.err` 和 `cmd/debug_api/probe.txt` 后，`scripts\clean-local-artifacts.ps1 -Json` 检出 5 个候选，随后 `scripts\clean-local-artifacts.ps1 -Apply` 删除成功，探针路径无残留。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.script.clean_local_debug_artifacts` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 回归、上下文包、Doctor、清理和提交前计划门禁。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` 通过，唯一 review 是本轮未提交改动。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动清理。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过，Agent 上下文包可正常生成。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-weekly-maintenance.ps1 -Quick -SkipFrontendPerf` 通过；frontend performance smoke 按本轮参数跳过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf` 通过；Full personal quick check 和 frontend performance smoke 按本轮参数跳过。

#### Secret handling
- 本轮只处理 ignored 本地调试产物的清理范围、文档说明和 Agent 回归标记；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - pre-commit 执行 Agent 边界回归

#### Completed
- `scripts/pre-commit-local.ps1` 新增 `hasAgentBoundary` 检测，遇到 `AGENTS.md`、`docs/AGENT_*`、`docs/INDEX.md`、Agent 回归脚本或 `pre-commit-local.ps1` 自身变更时，把 `scripts/agent-regression-check.ps1` 加入实际验证计划。
- `scripts/pre-commit-local.ps1` 新增 `scripts/agent-regression-check.ps1` 的执行分支，非 `-PlanOnly` 模式会真实运行 Agent 回归，不只打印 `scripts/test-impact-plan.ps1` 的建议。
- `scripts/agent-regression-check.ps1` 新增 `agent.script.precommit_agent_regression`，防止提交前门禁以后丢失 Agent 边界回归执行。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，验证计划已列出 `scripts/agent-regression-check.ps1`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过，实际执行了 `scripts/test-impact-plan.ps1`、`scripts/agent-regression-check.ps1` 和 `scripts/dev-web.ps1 -CheckOnly`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.script.precommit_agent_regression` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 上下文包、Agent 回归和提交前计划门禁。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过，Agent 上下文包可正常生成。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动清理。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` 通过，唯一 review 是本轮未提交改动。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，清理预览候选数为 0。

#### Secret handling
- 本轮只处理本地提交前验证计划和 Agent 回归标记；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 主索引补齐本地 Web 启动预检入口

#### Completed
- `docs/INDEX.md` 的本地验证区新增 `scripts/dev-web.ps1` 直达入口，说明它用于默认地址端口检查、按需构建 `alaric.exe`，以及 `-CheckOnly` 不常驻启动预检。
- `scripts/agent-regression-check.ps1` 新增 `agent.docs.index.dev_web`，防止主索引以后漏掉本地 Web 启动预检入口。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.docs.index.dev_web` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 回归、上下文包、Doctor、清理和提交前计划门禁。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动清理。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` 通过，唯一 review 是本轮未提交改动。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过，Agent 上下文包可正常生成。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，清理预览候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-weekly-maintenance.ps1 -Quick -SkipFrontendPerf` 通过；frontend performance smoke 按本轮参数跳过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf` 通过；Full personal quick check 和 frontend performance smoke 按本轮参数跳过。

#### Secret handling
- 本轮只处理文档索引和 Agent 回归标记；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 主索引补齐提交前本地门禁入口

#### Completed
- `docs/INDEX.md` 的本地验证区新增 `scripts/pre-commit-local.ps1` 直达入口，说明它负责空白检查、敏感扫描，并按 diff 类型生成或执行最小验证计划。
- `scripts/agent-regression-check.ps1` 新增 `agent.docs.index.precommit`，防止主索引以后漏掉提交前本地门禁入口。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.docs.index.precommit` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 回归、上下文包、Doctor、清理和提交前计划门禁。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` 通过，唯一 review 是本轮未提交改动。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过，Agent 上下文包可正常生成。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，清理预览候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动清理。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-weekly-maintenance.ps1 -Quick -SkipFrontendPerf` 通过；frontend performance smoke 按本轮参数跳过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf` 通过；Full personal quick check 和 frontend performance smoke 按本轮参数跳过。

#### Secret handling
- 本轮只处理文档索引和 Agent 回归标记；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Doctor 泛化已跟踪构建产物检查

#### Completed
- `scripts/personal-doctor.ps1` 的 `artifacts.tracked_build_files` 从固定文件名扩展为根目录 `alaric`、`*.exe` 和 `*.test`，和 `scripts/clean-local-artifacts.ps1` 的清理覆盖范围保持一致。
- `scripts/agent-regression-check.ps1` 的 `agent.script.doctor_tracked_build_artifacts` 标记同步要求 Doctor 保留 `*.exe` / `*.test` 模式，防止后续退回固定文件名检查。

#### Verification
- `git ls-files -- alaric *.exe *.test` 无输出，确认当前没有根目录构建产物被 Git 跟踪。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` 通过，`artifacts.tracked_build_files` 为 PASS；唯一 review 是本轮未提交改动。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，`agent.script.doctor_tracked_build_artifacts` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 上下文包、Agent 回归和 Doctor。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过，Agent 上下文包可正常生成。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，清理预览候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动清理。

#### Secret handling
- 本轮只处理本地构建产物 tracked 检查和 Agent 回归标记；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - pre-commit 执行 gitignore 安全边界检查

#### Completed
- `scripts/pre-commit-local.ps1` 现在遇到 `.gitignore` 变更时，会把 `scripts/personal-doctor.ps1` 和 `scripts/clean-local-artifacts.ps1` 加入实际验证计划，不只依赖 `scripts/test-impact-plan.ps1` 的建议输出。
- `scripts/pre-commit-local.ps1` 新增这两个命令的执行分支，非 `-PlanOnly` 模式可以直接运行对应安全检查。
- `scripts/agent-regression-check.ps1` 新增 `agent.script.precommit_gitignore_doctor` 和 `agent.script.precommit_gitignore_cleanup`，防止提交前门禁以后丢失这两项安全边界检查。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.script.precommit_gitignore_doctor` 和 `agent.script.precommit_gitignore_cleanup` 均为 PASS。
- 临时给 `.gitignore` 加无害注释探针后运行 `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，验证计划列出 `scripts/personal-doctor.ps1` 和 `scripts/clean-local-artifacts.ps1`；随后已移除探针，`.gitignore` 无残留 diff。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 上下文包、Agent 回归和 `pre-commit-local.ps1 -PlanOnly`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过，Agent 上下文包可正常生成。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，清理预览候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动清理。

#### Secret handling
- 本轮只处理本地提交前验证计划和 Agent 回归标记；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - impact plan 补齐 gitignore 安全边界建议

#### Completed
- `scripts/test-impact-plan.ps1` 现在遇到 `.gitignore` 变更时，会建议运行 `scripts/personal-doctor.ps1`，直接复核敏感文件、本地 Agent 生成物和构建产物忽略规则。
- `scripts/test-impact-plan.ps1` 现在遇到 `.gitignore` 变更时，也会建议运行 `scripts/clean-local-artifacts.ps1`，确认本地清理预览仍和 ignore 边界一致。
- `scripts/agent-regression-check.ps1` 新增 `agent.script.impact_gitignore_doctor` 和 `agent.script.impact_gitignore_cleanup`，防止这两个安全边界建议以后丢失。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.script.impact_gitignore_doctor` 和 `agent.script.impact_gitignore_cleanup` 均为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 上下文包、Agent 回归和 test impact 自检。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过，Agent 上下文包可正常生成。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，清理预览候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动清理。

#### Secret handling
- 本轮只处理本地验证建议脚本和 Agent 回归标记；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Agent 回归保护清理脚本构建产物范围

#### Completed
- `scripts/agent-regression-check.ps1` 新增 `agent.script.clean_local_root_build_artifacts`，要求 `scripts/clean-local-artifacts.ps1` 持续覆盖根目录 `*.exe`、`*.test` 和 `alaric` 构建产物。
- 首次运行发现 PowerShell 双引号会展开 `$repoRoot` 导致正则非法，已改为单引号正则，避免后续插值问题。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 首次运行失败，原因是新增正则中的 `$repoRoot` 被 PowerShell 插值；修正后重新运行通过，新增 `agent.script.clean_local_root_build_artifacts` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 上下文包和 Agent 回归。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过，Agent 上下文包可正常生成。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，清理预览候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动清理。

#### Secret handling
- 本轮只处理本地清理脚本的回归标记；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Doctor 阻断已跟踪构建产物

#### Completed
- `scripts/personal-doctor.ps1` 的根目录构建产物 ignore 检查新增 Unix 风格 `app.test`，和 `.gitignore` / 清理脚本的 `*.test` 边界保持一致。
- `scripts/personal-doctor.ps1` 新增 `artifacts.tracked_build_files`，当 `alaric`、`alaric.exe`、`app.test` 或 `app.test.exe` 已被 Git 跟踪时直接 block。
- `scripts/agent-regression-check.ps1` 和 `scripts/agent-behavior-fixtures.ps1` 同步新增 `app.test` 覆盖；Agent 回归新增 `agent.script.doctor_tracked_build_artifacts`，防止 Doctor 丢失已跟踪构建产物阻断。

#### Verification
- `git ls-files -- alaric alaric.exe app.test app.test.exe` 无输出，确认这些本地构建产物未被跟踪。
- `git check-ignore -v app.test` 通过，命中 `.gitignore` 的 `*.test`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` 通过，新增 `ignore.local_artifact.app.test` 和 `artifacts.tracked_build_files` 均为 PASS；唯一 review 是本轮未提交改动。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-behavior-fixtures.ps1` 通过，新增 `fixture.ignore.app.test` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.ignore.app.test` 和 `agent.script.doctor_tracked_build_artifacts` 均为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 上下文、Agent 回归、Doctor 和本地门禁。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过，Agent 上下文包可正常生成。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，清理预览候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动清理。

#### Secret handling
- 本轮只处理本地构建产物 ignore / tracked 防护和 Agent 回归；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Doctor 覆盖 Agent 本地生成物 ignore

#### Completed
- `scripts/personal-doctor.ps1` 新增 `.alaric/repo-map.md`、`.alaric/context/agent-context.md`、`.alaric/changes/probe.md` 的本地 Agent 生成物 ignore 检查，日常 Doctor 能直接发现 `.alaric/` 忽略规则漂移。
- `scripts/agent-regression-check.ps1` 新增 `agent.script.doctor_agent_artifact_ignore`，防止 Doctor 后续丢失这组检查。
- `docs/INDEX.md` 的 Doctor 入口补充 Agent 本地生成物忽略规则说明，和脚本实际检查范围一致。

#### Verification
- `git check-ignore -v .alaric/repo-map.md .alaric/context/agent-context.md .alaric/changes/probe.md alaric alaric.exe app.test.exe` 通过，均命中当前 ignore 规则。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` 通过，新增 `ignore.local_agent_artifact.*` 三项均为 PASS；唯一 review 是本轮未提交改动。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.script.doctor_agent_artifact_ignore` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 上下文、Agent 回归、Doctor 和本地门禁。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过，Agent 上下文包可正常生成。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，清理预览候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动清理。

#### Secret handling
- 本轮只处理本地 Agent 生成物 ignore 检查和中文文档索引；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 主索引补齐个人快速自检入口

#### Completed
- `docs/INDEX.md` 的本地验证区新增 `scripts/personal-quick-check.ps1` 直达入口，说明默认、`-FastOnly` 和 `-Full` 的使用边界。
- `scripts/agent-regression-check.ps1` 新增 `agent.docs.index.quick_check`，防止主索引以后漏掉日常快速自检入口。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.docs.index.quick_check` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 上下文、Agent 回归、Doctor 和本地门禁。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过，Agent 上下文包可正常生成。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` 通过；除本轮未提交改动外无其他 review。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，清理预览候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动清理。

#### Secret handling
- 本轮只处理中文文档索引和 Agent 回归标记；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Doctor 显式检查根目录构建产物 ignore

#### Completed
- `scripts/personal-doctor.ps1` 新增 `alaric`、`alaric.exe`、`app.test.exe` 的本地构建产物 ignore 检查，日常 Doctor 能直接发现根目录构建产物忽略规则漂移。
- `scripts/agent-regression-check.ps1` 新增 `agent.script.doctor_root_build_ignore` 标记，防止 Doctor 后续丢失这组检查。
- `docs/INDEX.md` 的 Doctor 入口补充根目录构建产物忽略规则说明，和脚本实际检查范围一致。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` 通过，新增 `ignore.local_artifact.alaric`、`ignore.local_artifact.alaric.exe`、`ignore.local_artifact.app.test.exe` 均为 PASS；唯一 review 是本轮未提交改动。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.script.doctor_root_build_ignore` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 上下文、Agent 回归、Doctor 和本地门禁。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过，Agent 上下文包可正常生成。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，清理预览候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动清理。

#### Secret handling
- 本轮只处理本地构建产物 ignore 检查和中文文档索引；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Agent 回归覆盖根目录构建产物 ignore

#### Completed
- `scripts/agent-regression-check.ps1` 的 ignored local artifacts 清单新增 `alaric`、`alaric.exe` 和 `app.test.exe`，直接回归根目录构建产物不会变成可提交文件。
- `scripts/agent-behavior-fixtures.ps1` 同步新增这些构建产物 ignore 检查，让行为 fixture 和 Agent 回归的本地产物边界一致。

#### Verification
- `git check-ignore -v alaric alaric.exe app.test.exe` 通过，三者均命中 `.gitignore`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-behavior-fixtures.ps1` 通过，新增 `fixture.ignore.alaric`、`fixture.ignore.alaric.exe`、`fixture.ignore.app.test.exe` 均为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.ignore.alaric`、`agent.ignore.alaric.exe`、`agent.ignore.app.test.exe` 均为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 上下文包和 Agent 回归。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过，Agent 上下文包可正常生成。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动清理。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，清理预览候选数为 0。

#### Secret handling
- 本轮只处理本地构建产物 ignore 回归检查；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 清理脚本覆盖 Unix 根目录二进制

#### Completed
- `.gitignore` 新增根目录 `/alaric`，覆盖 `scripts/build.sh` 生成的 Unix 风格本地二进制，避免它成为未跟踪文件。
- `scripts/clean-local-artifacts.ps1` 现在会把根目录 `alaric` 作为 ignored Go 构建产物候选，和 `*.exe` / `*.test` 行为一致。
- `docs/INDEX.md` 和 `scripts/agent-regression-check.ps1` 同步更新，要求主索引保留 `alaric`、`*.exe`、`*.test` 的清理边界说明。

#### Verification
- `git check-ignore -v alaric` 通过，命中 `.gitignore` 的 `/alaric`。
- 临时创建根目录 `alaric` 后运行 `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1`，正确预览 1 个候选；随后 `scripts\clean-local-artifacts.ps1 -Apply` 清理成功。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，根目录构建产物文档标记为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 上下文、Agent 回归、Doctor、周检、清理预览和 push gate。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` 通过；除本轮未提交改动外无其他 review。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动清理。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-weekly-maintenance.ps1 -Quick -SkipFrontendPerf` 通过；FastOnly 构建的 `alaric.exe` 已由 quick-check 自动清理，最终清理预览候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf` 通过。

#### Secret handling
- 本轮只处理 ignored 本地构建产物、中文文档索引和 Agent 回归标记；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - quick-check 自动清理临时二进制

#### Completed
- `scripts/personal-quick-check.ps1` 现在会记录启动前 `alaric.exe` 是否存在；如果本次检查临时构建了根目录二进制，并确认它被 Git ignore，则在结束时自动删除。
- 若用户在检查前已有本地 `alaric.exe`，脚本不会把它当作临时产物删除，保留既有本地使用习惯。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1 -FastOnly` 通过，结束时输出 `Removed temporary quick-check binary`。
- `Test-Path alaric.exe` 返回 `False`，`git status --short --ignored alaric.exe app.test.exe` 无输出。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 `scripts\personal-quick-check.ps1 -FastOnly`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过，实际执行 `scripts\dev-web.ps1 -CheckOnly` 后没有留下 `alaric.exe`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。

#### Secret handling
- 本轮只处理本地 quick-check 构建产物清理行为；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 清理入口文档补齐根目录构建产物

#### Completed
- `docs/INDEX.md` 的本地临时产物清理入口现在明确说明 `scripts/clean-local-artifacts.ps1` 会覆盖根目录 `*.exe` / `*.test` 构建产物，和脚本当前行为保持一致。
- `scripts/agent-regression-check.ps1` 新增 `agent.docs.index.local_cleanup_root_build`，防止文档索引以后漏掉根目录构建产物清理边界。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增标记为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 上下文、Agent 回归、Doctor、周检、清理预览和 push gate。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` 通过；除本轮未提交改动外无其他 review。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动清理。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-weekly-maintenance.ps1 -Quick -SkipFrontendPerf` 通过；FastOnly 构建留下的 ignored `alaric.exe` 已随后用 `scripts\clean-local-artifacts.ps1 -Apply` 清理。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf` 通过。

#### Secret handling
- 本轮只处理中文文档索引、Agent 回归标记和 ignored 本地构建产物清理；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - dev-web CheckOnly 自动清理临时二进制

#### Completed
- `scripts/dev-web.ps1 -CheckOnly` 现在会在本次检查因缺少二进制而临时构建 `alaric.exe` 后，确认该文件被 Git ignore，再自动删除该临时二进制。
- 如果 `alaric.exe` 在脚本启动前已经存在，`CheckOnly` 不会擅自删除用户已有的本地构建产物。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，输出包含 `removed check-only binary`。
- `Test-Path alaric.exe` 返回 `False`，`git status --short --ignored alaric.exe app.test.exe` 无输出。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 `scripts\dev-web.ps1 -CheckOnly` 和 pre-commit 计划。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过，实际执行 `scripts\dev-web.ps1 -CheckOnly` 后没有留下 `alaric.exe`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。

#### Secret handling
- 本轮只处理本地启动检查脚本和 ignored 构建产物清理行为；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - 清理脚本覆盖根目录构建产物

#### Completed
- `scripts/clean-local-artifacts.ps1` 现在会把根目录已被 Git ignore 的 `*.exe` 和 `*.test` 识别为本地 Go 构建/测试产物候选，避免 Doctor 在存在 `alaric.exe`、`app.test.exe` 时误报无清理候选。
- 使用清理脚本预览并执行 `-Apply`，移除本地 ignored 构建产物 `alaric.exe` 和 `app.test.exe`；`dev-web -CheckOnly` 重新生成的 `alaric.exe` 也已再次用同一脚本清理。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 先正确预览 2 个根目录构建产物，清理后预览为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` 通过；除本轮未提交脚本改动外无其他 review，`artifacts.local_cleanup` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 `scripts\clean-local-artifacts.ps1`、`scripts\dev-web.ps1 -CheckOnly` 和 pre-commit 计划。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过；生成的 ignored `alaric.exe` 已再次清理。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。

#### Secret handling
- 本轮只处理 ignored 本地构建产物识别和清理脚本；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - 运行时 Provider 占位符统一

#### Completed
- `internal/config/config.go` 的 Provider 自动检测失败提示统一使用 `<your-...-api-key>` 占位符，和 README、用户指南及 CLI 错误提示保持一致。
- `internal/tui/format.go` 的 Demo 模式 fallback 文案同步使用明确的 API key 占位符。
- `internal/release/runner_test.go` 更新 missing-provider 输出 fixture，继续覆盖缺少 Provider 时的可操作提示。

#### Verification
- `gofmt -w internal\config\config.go internal\tui\format.go internal\release\runner_test.go` 通过。
- `go test -count=1 ./internal/config ./internal/tui ./internal/release` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 `go test -count=1 ./internal/config ./internal/release ./internal/tui`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。

#### Secret handling
- 本轮只替换运行时提示和测试 fixture 中的占位符；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - 文档与 CLI 密钥占位符去伪装

#### Completed
- `README.md`、`docs/USER_GUIDE.md`、`docs/REAL_TASK_E2E_PROVIDER_GUIDE.md` 和 `docs/USER_TEST_GUIDE.md` 的 Provider 配置示例改用 `<your-...-api-key>` 占位符，避免 `sk-...` 或 `your-key` 被误复制、误判为真实密钥样式。
- `cmd/alaric/main.go` 的 Provider 初始化失败提示同步改为明确占位符，不再展示 `sk-...` 样式示例。

#### Verification
- `gofmt -w cmd\alaric\main.go` 通过。
- `rg -n "sk-\.\.\.|sk-ant-\.\.\.|your-key|your-local-key|your-key-here" README.md docs\USER_GUIDE.md docs\REAL_TASK_E2E_PROVIDER_GUIDE.md docs\USER_TEST_GUIDE.md cmd\alaric\main.go` 无命中。
- `go test -count=1 ./cmd/alaric` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 `go test -count=1 ./cmd/alaric`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。

#### Secret handling
- 本轮只替换公开文档和 CLI 文案中的占位符；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - cloud manifest fromAny 保留验证命令摘要

#### Completed
- `internal/app/web_cloud_runner_manifest.go` 的 `webCloudRunnerManifestAuditFromAny` 现在会从通用 manifest map 中保留 `validation_commands`，并复用现有脱敏与截断逻辑，避免 direct manifest audit 和 fromAny audit 输出不一致。
- `internal/app/web_cloud_runner_manifest_test.go` 新增 fromAny 假密钥拼接场景，确认原始 command、label、source 敏感样本不会进入审计结果，只保留 `<redacted>` 摘要。

#### Verification
- `gofmt -w internal\app\web_cloud_runner_manifest.go internal\app\web_cloud_runner_manifest_test.go` 通过。
- `go test -count=1 ./internal/app -run "TestWebCloudRunner.*Manifest|TestWebAuditExportIncludesCloudManifestSummary"` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 `go test -count=1 ./internal/app`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `go test -count=1 ./internal/app` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。

#### Secret handling
- 本轮只使用测试运行时拼接的假密钥样本验证脱敏；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - cloud manifest 验证命令摘要脱敏

#### Completed
- `internal/app/web_cloud_runner_manifest.go` 新增 validation command 摘要清洗，dry-run manifest 生成和 audit map 输出都会对 `category`、`label`、`command`、`source` 走现有 `webRuntimeLogMessage` 脱敏与截断逻辑。
- `internal/app/web_cloud_runner_manifest_test.go` 新增假密钥拼接场景，确认 manifest audit 不包含原始假 key/token，只保留 `<redacted>` 摘要。

#### Verification
- `gofmt -w internal\app\web_cloud_runner_manifest.go internal\app\web_cloud_runner_manifest_test.go` 通过。
- `go test -count=1 ./internal/app -run "TestWebCloudRunner.*Manifest|TestWebAuditExportIncludesCloudManifestSummary"` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 `go test -count=1 ./internal/app` 和更新 Agent 上下文包。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `go test -count=1 ./internal/app` 通过。

#### Secret handling
- 本轮只使用测试运行时拼接的假密钥样本验证脱敏；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - runner 验证命令元数据脱敏

#### Completed
- `internal/runner/runner.go` 现在会对 environment validation command 的 `category`、`label`、`working_dir`、`source` 和 `confidence` 统一执行脱敏，避免这些元数据进入 secret-free environment package 时携带误填的 key/token。
- `internal/runner/runner_test.go` 扩展假密钥拼接场景，覆盖 validation command、label、source 和 working_dir，并确认序列化后的环境包不包含原始假密钥样本。

#### Verification
- `gofmt -w internal\runner\runner.go internal\runner\runner_test.go` 通过。
- `go test -count=1 ./internal/runner` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 `go test -count=1 ./internal/runner` 和更新 Agent 上下文包。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。

#### Secret handling
- 本轮只使用测试运行时拼接的假密钥样本验证脱敏；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - runner 环境包验证命令脱敏

#### Completed
- `internal/runner/runner.go` 的 environment validation command 现在会在进入 runner environment package 前经过 `vault.ScrubSecrets`，与 allowed/denied 命令列表和 runner 错误信息的脱敏边界保持一致。
- `internal/runner/runner_test.go` 新增假密钥拼接场景，确认 validation command 字段被替换为 `<redacted>`，且 JSON 环境包不包含原始假密钥。

#### Verification
- `gofmt -w internal\runner\runner.go internal\runner\runner_test.go` 通过。
- `go test -count=1 ./internal/runner` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 `go test -count=1 ./internal/runner` 和更新 Agent 上下文包。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret，验证计划包含 `scripts/test-impact-plan.ps1` 和 `go test -count=1 ./internal/runner`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。

#### Secret handling
- 本轮只使用测试运行时拼接的假密钥样本验证脱敏，不读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - 测试分层文档对齐 pre-commit 影响计划

#### Completed
- `docs/PROJECT_CONTEXT_SUMMARY.md` 的提交前守门说明已补充：`scripts/pre-commit-local.ps1` 会先提示只读影响计划，再按变更类型选择最小验证。
- `docs/PERSONAL_TESTING_TIERS.md` 已说明 `pre-commit-local.ps1 -PlanOnly` 会把 `scripts/test-impact-plan.ps1` 纳入验证计划；如果已经单独运行过影响计划，可把它作为同一份计划复核，不需要重复执行。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 推荐更新 Agent 上下文包，并提示周检、清理预览、push gate 和 FastOnly 自检等维护入口。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，验证计划只需运行 `scripts/test-impact-plan.ps1`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1 -FastOnly` 通过；Doctor 仅因本轮 3 个未提交文档改动提示 review。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf` 通过；dirty working tree 已按本轮文档验证场景显式允许。

#### Secret handling
- 本轮只处理中文维护文档和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - pre-commit 计划纳入影响分析

#### Completed
- `scripts/pre-commit-local.ps1` 的验证计划现在会在有变更时先提示 `scripts/test-impact-plan.ps1`。
- 非 `-PlanOnly` 路径新增对 `scripts/test-impact-plan.ps1` 的命令执行分支，让只跑 pre-commit 入口时也能看到聚焦脚本检查、推荐 smoke 和完整门禁提示。
- 保留原有 Go、前端和脚本变更的最小验证逻辑，不改变 secret scan、空白检查和 `dev-web -CheckOnly` 行为。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，验证计划已包含 `scripts/test-impact-plan.ps1` 和 `scripts/dev-web.ps1 -CheckOnly`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 仍提示 Agent 回归和 pre-commit 自身复测。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过，实际执行了影响计划和 Web startup precheck。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过。

#### Secret handling
- 本轮只处理本地 pre-commit 脚本和中文进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - 修复 Agent 上下文包中文乱码

#### Completed
- `scripts/update-agent-context-pack.ps1` 现在显式按 UTF-8 读取源文档，并用 UTF-8 no BOM 写出 `.alaric/context/agent-context.md`，避免 Windows PowerShell 默认编码导致中文规则变成乱码。
- `scripts/agent-behavior-fixtures.ps1` 新增 `fixture.context_pack_utf8`，在生成上下文包后检查“Alaric Agent 工作规则”和“开发进度”等中文标记可读，防止同类问题回退。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- 通过 .NET UTF-8 读取 `.alaric/context/agent-context.md` 并检查中文标记通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-behavior-fixtures.ps1` 通过，新增 `fixture.context_pack_utf8` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，提示本轮脚本改动需要 Agent 回归、上下文包生成、`pre-commit-local -PlanOnly` 和 `dev-web -CheckOnly`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过。

#### Secret handling
- 本轮只处理本地 Agent 上下文包生成脚本、行为 fixture 和中文进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - Agent 回归脚本变更触发上下文包更新

#### Completed
- `scripts/test-impact-plan.ps1` 现在会在 `scripts/agent-regression-check.ps1` 或 `scripts/agent-behavior-fixtures.ps1` 变更时提示运行 `scripts\update-agent-context-pack.ps1`。
- 这让 Agent 维护边界脚本变化后，能同步刷新本地上下文包，减少下一轮 Agent 根据旧上下文理解维护入口的概率。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 已提示 `scripts\update-agent-context-pack.ps1` 和 `scripts\test-impact-plan.ps1`。
- 通过 PowerShell AST 提取 `Get-ScriptCheckSuggestions` 并注入 `scripts/agent-regression-check.ps1` 合成文件列表验证通过，输出已包含 `scripts\update-agent-context-pack.ps1` 与 `scripts\agent-regression-check.ps1`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过。
- `git diff --check` 通过。

#### Secret handling
- 本轮只处理本地影响计划脚本和中文进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - Agent 回归守住清理预览脚本调用

#### Completed
- `scripts/agent-regression-check.ps1` 新增 `agent.script.push_gate_cleanup_preview`，直接检查 `scripts/personal-push-gate.ps1` 仍包含 `clean-local-artifacts.ps1` 调用。
- 同步新增 `agent.script.weekly_cleanup_preview`，直接检查 `scripts/personal-weekly-maintenance.ps1` 仍包含 `clean-local-artifacts.ps1` 调用。
- 这样后续即使文档索引仍正确，脚本本身误删清理预览步骤也会被 Agent 回归阻断。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 已提示 Agent 上下文包与 Agent 回归。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.script.push_gate_cleanup_preview` 与 `agent.script.weekly_cleanup_preview` 均为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，输出 `clean-local-artifacts:preview count=0 bytes=0`。
- `git diff --check` 通过。

#### Secret handling
- 本轮只处理本地 Agent 回归脚本和中文进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - 活跃进度文档再次瘦身归档

#### Completed
- `DEV_PROGRESS.md` 只保留最新 10 条活跃记录，继续符合文件开头“避免 Agent 默认上下文过重”的约定。
- 将从“清理误跟踪的前端 coverage 报告”开始的较早 2026-06-19 记录追加到 `docs/archive/progress-2026-06.md`，保留历史验证与 Secret handling 信息。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 仅影响文档/进度，并建议更新 Agent 上下文包。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret，当前 diff 不需要代码验证。
- `git diff --check` 通过。
- 抽查 `DEV_PROGRESS.md` 标题边界通过，当前仅保留 11 条活跃记录；抽查 `docs/archive/progress-2026-06.md` 通过，已包含“清理误跟踪的前端 coverage 报告”和“长期打磨 5/5 测试进一步分层”等移动记录。

#### Secret handling
- 本轮只做中文进度记录归档与瘦身；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - Agent 回归守住 push gate 清理预览说明

#### Completed
- `docs/INDEX.md` 的 push gate 说明现在直接标出本地临时产物预览会调用 `scripts/clean-local-artifacts.ps1`。
- `scripts/agent-regression-check.ps1` 新增 `agent.docs.index.push_gate_cleanup_preview`，要求索引中的 `personal-push-gate.ps1` 说明继续关联 `clean-local-artifacts.ps1`。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 已提示 Agent 上下文、Agent 回归、Doctor、周检、清理预览和 push gate。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.docs.index.push_gate_cleanup_preview` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，输出 `clean-local-artifacts:preview count=0 bytes=0`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` 通过，无阻断；仅因本轮 3 个未提交改动提示 review，`artifacts.local_cleanup` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf` 通过，输出包含 `Local artifact cleanup preview` 且候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-weekly-maintenance.ps1 -Quick -SkipFrontendPerf` 通过。
- `git diff --check` 通过。

#### Secret handling
- 本轮只处理本地文档索引、Agent 回归脚本和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - push gate 显式预览本地临时产物

#### Completed
- `scripts/personal-push-gate.ps1` 现在会在进程健康脚本预检之后运行 `scripts/clean-local-artifacts.ps1` 默认预览。
- 该步骤只展示 ignored 本地临时产物候选，不执行 `-Apply`，让推送前门禁和周检在本地临时产物边界上保持一致。
- `docs/INDEX.md`、`docs/PERSONAL_SELF_USE_MAINTENANCE.md` 和 `docs/PERSONAL_TESTING_TIERS.md` 已同步说明 push gate 包含本地临时产物预览。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 已提示 Agent 回归、Doctor、周检、清理预览、push gate 和 FastOnly 自检。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，输出 `clean-local-artifacts:preview count=0 bytes=0`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf` 通过，输出包含 `Local artifact cleanup preview` 且候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` 通过，无阻断；仅因本轮 5 个未提交改动提示 review，`artifacts.local_cleanup` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-weekly-maintenance.ps1 -Quick -SkipFrontendPerf` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1 -FastOnly` 通过，覆盖 Agent 回归、FastOnly Go package tests、Windows binary 构建和 Web startup precheck。
- `git diff --check` 通过。

#### Secret handling
- 本轮只处理本地推送前门禁脚本、中文维护文档和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - 测试分层同步周检临时产物预览

#### Completed
- `docs/PERSONAL_TESTING_TIERS.md` 的阶段性门禁说明已补充本地临时产物预览，和 `scripts/personal-weekly-maintenance.ps1 -Quick` 当前行为一致。
- `scripts/test-impact-plan.ps1` 现在会在 `docs/PERSONAL_TESTING_TIERS.md` 变更时提示运行 `scripts\clean-local-artifacts.ps1`，避免维护分层文档提到清理边界但漏掉预览验证。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 已提示 `scripts\clean-local-artifacts.ps1`、周检、FastOnly 自检、推送门禁和自身复测。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，输出 `clean-local-artifacts:preview count=0 bytes=0`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-weekly-maintenance.ps1 -Quick -SkipFrontendPerf` 通过，阶段性门禁路径包含 `Local artifact cleanup preview` 且候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1 -FastOnly` 通过，覆盖 Agent 回归、FastOnly Go package tests、Windows binary 构建和 Web startup precheck。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf` 通过；Doctor 仅因本轮 3 个未提交改动提示 review。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `git diff --check` 通过。

#### Secret handling
- 本轮只处理本地测试分层文档、影响计划脚本和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - 文档索引守住周检清理预览说明

#### Completed
- `docs/INDEX.md` 的每周维护脚本说明已补充“本地临时产物预览”，与 `scripts/personal-weekly-maintenance.ps1` 当前行为一致。
- `scripts/agent-regression-check.ps1` 新增文档标记检查，要求 `docs/INDEX.md` 保留 `scripts/clean-local-artifacts.ps1` 入口和周检清理预览说明。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，建议覆盖 Agent 上下文、Agent 回归、Doctor、周检、清理预览和推送门禁。
- 首次运行 `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 暴露 Windows PowerShell 5 中文字面量编码问题；已改为 ASCII 正则标记并补充索引中的 `scripts/clean-local-artifacts.ps1` 调用说明。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.docs.index.local_cleanup` 与 `agent.docs.index.weekly_cleanup_preview` 均为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` 通过，无阻断；仅因本轮 3 个未提交改动提示 review，`artifacts.local_cleanup` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，输出 `clean-local-artifacts:preview count=0 bytes=0`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-weekly-maintenance.ps1 -Quick -SkipFrontendPerf` 通过，输出包含本地临时产物预览且候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `git diff --check` 通过。

#### Secret handling
- 本轮只处理本地维护文档、Agent 回归脚本和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - 周检脚本接入临时产物预览

#### Completed
- `scripts/personal-weekly-maintenance.ps1` 现在会在进程健康脚本预检之后运行 `scripts/clean-local-artifacts.ps1` 默认预览。
- 该步骤只展示 ignored 本地临时产物候选，不执行 `-Apply`，避免周检自动删除可复盘材料。
- `docs/PERSONAL_SELF_USE_MAINTENANCE.md` 和 `docs/PERSONAL_WEEKLY_CHECKLIST.md` 已同步说明周检脚本会自动执行本地临时产物预览。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，建议覆盖周检、清理预览、Web 检查、Agent 上下文包和推送门禁。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，输出 `clean-local-artifacts:preview count=0 bytes=0`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret，验证计划仍为 `scripts/dev-web.ps1 -CheckOnly`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-weekly-maintenance.ps1 -Quick -SkipFrontendPerf` 通过，输出包含 `Local artifact cleanup preview` 且预览结果为 0 个候选。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过，成功更新 `.alaric/context/agent-context.md`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf` 通过；Doctor 仅因本轮 4 个未提交改动提示 review。

#### Secret handling
- 本轮只处理本地周检脚本、中文维护文档和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - Doctor 接入本地临时产物预览

#### Completed
- `scripts/personal-doctor.ps1` 现在会调用 `scripts/clean-local-artifacts.ps1 -Json` 做只读预览。
- 当 ignored 本地临时产物候选数为 0 时，Doctor 输出 `artifacts.local_cleanup` pass；有候选时输出 review 并提示先运行清理脚本预览，再决定是否 `-Apply`。
- `docs/INDEX.md` 和 `docs/PERSONAL_SELF_USE_MAINTENANCE.md` 已同步说明 Doctor 会覆盖临时产物预览，且 Doctor 本身不会删除文件。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` - REVIEW，无阻断；当前工作树有本轮待提交改动，`artifacts.local_cleanup` 为 PASS。
- 临时创建 ignored `tmp_doctor_cleanup_probe` 后运行 `scripts\personal-doctor.ps1` - REVIEW，`artifacts.local_cleanup` 正确提示 1 个候选；随后 `scripts\clean-local-artifacts.ps1 -Apply` 清理成功。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1 -Json` - PASS，当前候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` - PASS，当前 diff 推荐 Doctor、清理预览、周检与推送门禁等相关检查。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` - PASS，敏感信息扫描未发现明显密钥。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-weekly-maintenance.ps1 -Quick -SkipFrontendPerf` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf` - PASS。
- `git diff --check` - PASS。

#### Secret handling
- 本轮只处理本地 Doctor、清理预览入口说明和中文进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - Repo map 中文路径摘要修复

#### Completed
- 审查 `.alaric/repo-map.md` 时发现 Top Directories 出现 `"docs` 和 `".trae`，原因是 `git ls-files` 默认 quote/转义非 ASCII 路径，生成脚本把它当成真实目录名解析。
- `scripts/update-repo-map.ps1` 现在用 `git -c core.quotepath=false ls-files` 读取 tracked 文件，repo map 会保留中文路径的真实可读形式。
- Common Entry Points 补充 `scripts/clean-local-artifacts.ps1`，让 Agent 开工导航能看到最近新增的本地清理入口。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-repo-map.ps1` - PASS，`.alaric/repo-map.md` 已重新生成。
- 抽查 `.alaric/repo-map.md` - PASS，Top Directories 不再出现 `"docs` 或 `".trae`，Common Entry Points 已包含 `scripts/clean-local-artifacts.ps1`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` - PASS，敏感信息扫描未发现明显密钥。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` - PASS。
- `git diff --check` - PASS。

#### Secret handling
- 本轮只处理本地 repo map 生成脚本和中文进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - Agent 回归覆盖临时产物清理入口

#### Completed
- `docs/INDEX.md` 已把 `scripts/clean-local-artifacts.ps1` 列为本地验证入口，本轮把它同步纳入 Agent 回归与行为 fixture 的必备脚本检查。
- 这样后续调整 Agent 维护入口时，若本地临时产物清理脚本被误删或遗漏，会在 `agent-regression-check` 中直接阻断。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` - PASS，输出已包含 `agent.script.scripts/clean-local-artifacts.ps1`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-behavior-fixtures.ps1` - PASS，输出已包含 `fixture.script.scripts/clean-local-artifacts.ps1`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` - PASS，敏感信息扫描未发现明显密钥。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` - PASS。
- `git diff --check` - PASS。

#### Secret handling
- 本轮只处理本地 Agent 回归脚本和中文进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - 影响计划补充临时产物清理预览

#### Completed
- `scripts/test-impact-plan.ps1` 现在会在 `scripts/clean-local-artifacts.ps1`、文档索引、个人维护手册或周检清单变更时，提示运行 `scripts\clean-local-artifacts.ps1`。
- 这让本地临时产物清理入口后续变更时，能先走默认预览路径，避免只改脚本或文档但忘记验证候选边界。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` - PASS。
- 通过 PowerShell AST 提取 `Get-ScriptCheckSuggestions` 并注入 `scripts/clean-local-artifacts.ps1`、`docs/PERSONAL_WEEKLY_CHECKLIST.md` 合成文件列表验证 - PASS，输出已包含 `scripts\clean-local-artifacts.ps1` 预览检查。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` - PASS，当前候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` - PASS，敏感信息扫描未发现明显密钥。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` - PASS。
- `git diff --check` - PASS。

#### Secret handling
- 本轮只处理本地影响计划脚本和中文进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - 本地临时产物清理入口

#### Completed
- 新增 `scripts/clean-local-artifacts.ps1`，默认只预览 ignored 的根目录 `tmp_*`、`tmp_process_health_*.json` 和 `frontend/.tmp-vite-changes-qa.log`。
- 清理脚本需要显式传入 `-Apply` 才会删除，并在删除前确认目标位于仓库内且仍被 Git 忽略。
- `docs/INDEX.md`、`docs/PERSONAL_SELF_USE_MAINTENANCE.md` 和 `docs/PERSONAL_WEEKLY_CHECKLIST.md` 已补充本地临时产物清理入口和使用边界。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` - PASS，首次预览发现 11 个 ignored 临时产物，总计约 886KB，均为 `tmp_*` 目录或前端 QA 日志。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1 -Apply` - PASS，已清理上述 ignored 本地临时产物。
- 再次运行 `scripts\clean-local-artifacts.ps1` - PASS，候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` - PASS，敏感信息扫描未发现明显密钥。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-weekly-maintenance.ps1 -Quick -SkipFrontendPerf` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf` - PASS。
- `git diff --check` - PASS。

#### Secret handling
- 本轮只处理本地临时产物清理脚本和中文维护文档；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。
