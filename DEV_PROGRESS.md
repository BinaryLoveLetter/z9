# Alaric - 开发进度

> 历史记录已按月归档。2026-06 的较早记录见 `docs/archive/progress-2026-06.md`；2026-05 记录见 `docs/archive/progress-2026-05.md`。本文件只保留最近活跃记录，避免 Agent 默认上下文过重。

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

### 2026-06-19 - 清理误跟踪的前端 coverage 报告

#### Completed
- 审查仓库卫生时确认 `frontend/coverage/` 下 43 个 Vitest/Istanbul 覆盖率报告文件仍被 Git 跟踪。
- `.gitignore` 现在显式忽略 `coverage/` 和 `frontend/coverage/`，避免生成报告继续进入版本库。
- 本轮只从 Git 索引移除前端 coverage 报告，保留本地文件，后续需要查看覆盖率 HTML 仍可本机打开。

#### Verification
- `Test-Path frontend\coverage\index.html` - PASS，本地 coverage HTML 仍保留。
- `git ls-files frontend/coverage` - PASS，已无被 Git 跟踪的前端 coverage 报告文件。
- `git check-ignore -v frontend/coverage/index.html` - PASS，coverage 报告由 `.gitignore` 的 `frontend/coverage/` 规则覆盖。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` - PASS，敏感信息扫描未发现明显密钥。
- `cd frontend && npm run lint` - PASS。
- `cd frontend && npm run build:embed` - PASS，未产生额外 tracked embed 产物变更。
- `git diff --check` - PASS。

#### Secret handling
- 本轮只处理 coverage 生成报告忽略规则、Git 索引清理和中文进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - Repo map 符号名称修复

#### Completed
- 审查 `.alaric/repo-map.md` 时发现主符号列表只输出行号，未输出 `func/type/export` 名称，影响 Agent 快速定位代码。
- `scripts/update-repo-map.ps1` 修复 PowerShell 字符串插值，符号现在输出为 `func main:L22` 这类可读格式。
- repo map 源码扫描同时排除 `coverage/` 和 `dist/` 生成目录，避免把覆盖率报告或构建产物当作项目源码入口。
- `scripts/agent-regression-check.ps1` 新增 repo map 可读符号标签断言，防止后续再次退化为纯行号。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-repo-map.ps1` - PASS，`.alaric/repo-map.md` 已重新生成。
- 抽查 `.alaric/repo-map.md` - PASS，主符号列表已输出 `func main:L22` 等可读标签，且未包含 `frontend/coverage` 或 `dist` 生成目录。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` - PASS，新增 `agent.repo_map_symbols` 断言通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` - PASS，敏感信息扫描未发现明显密钥。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` - PASS。
- `git diff --check` - PASS。

#### Secret handling
- 本轮只处理本地 repo map 生成脚本和中文进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - 活跃进度文档瘦身归档

#### Completed
- `DEV_PROGRESS.md` 从约 802KB、529 条记录瘦身为约 58KB、40 条最近活跃记录，降低 Agent 默认读取上下文的成本。
- 新增 `docs/archive/progress-2026-06.md`，归档 489 条较早的 2026-06 进度记录，历史信息仍可检索。
- `docs/INDEX.md` 的历史进度归档入口补充 2026-06 归档链接。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` - PASS，当前 diff 识别为文档/进度改动，并推荐上下文包、Agent 回归和维护入口复测。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` - PASS，本地上下文包可生成。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` - PASS，Agent 回归和行为夹具均无阻断。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` - PASS，敏感信息扫描未发现明显密钥。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` - REVIEW，无阻断；唯一 review 是当前工作树有本轮待提交文档改动。
- `git diff --check` - PASS。

#### Secret handling
- 本轮只移动和索引既有中文进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - 清理误跟踪的前端依赖缓存

#### Completed
- 审视当前自用状态后，确认仓库仍有一个已跟踪的 `node_modules/.vite/vitest/.../results.json` 生成缓存文件。
- `.gitignore` 现在显式忽略 `node_modules/` 和 `.vite/`，避免依赖目录与 Vite/Vitest 缓存再次进入提交。
- 本轮只清理 Git 索引中的生成缓存，保留本地工作文件，不删除本机依赖目录。

#### Verification
- `git ls-files node_modules ".vite" "*/.vite/*"` - PASS，已无被 Git 跟踪的依赖/Vite 缓存文件。
- `git check-ignore -v node_modules/.vite/vitest/da39a3ee5e6b4b0d3255bfef95601890afd80709/results.json` - PASS，缓存文件由 `.gitignore` 的 `node_modules/` 规则覆盖。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` - PASS，敏感信息扫描未发现明显密钥。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` - REVIEW，无阻断；唯一 review 是当前工作树有本轮待提交改动。
- `git diff --check` - PASS。

#### Secret handling
- 本轮只处理依赖缓存忽略规则、Git 索引清理和中文进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - 提交前敏感 ignore 探针补齐

#### Completed
- 审查未提交改动时发现，安全规则和 tracked 私有文件检查已经覆盖裸 `credentials`，但本地 Doctor、Agent 回归和行为夹具的 git ignore 探针只覆盖了 `credentials.json`/测试样例路径。
- `scripts/personal-doctor.ps1`、`scripts/agent-regression-check.ps1` 和 `scripts/agent-behavior-fixtures.ps1` 的敏感 ignore 探针现在都显式检查裸 `credentials`，避免未来 `.gitignore` 漂移时漏报。
- 这轮只补齐本地安全边界自检，不提交、不推送任何真实凭据或 private value。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` - REVIEW，无阻断；唯一 review 是当前工作树有待提交改动，新补的 `ignore.credentials` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` - PASS，Agent 回归和行为夹具均已覆盖裸 `credentials` ignore 探针。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` - PASS，敏感信息扫描未发现明显密钥。
- `cd frontend && npm run lint` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` - PASS。
- `git diff --check` - PASS。

#### Secret handling
- 本轮只处理忽略规则探针和中文进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - 敏感边界脚本触发 Agent 回归复测

#### Completed
- `scripts/test-impact-plan.ps1` 的 `Focused script checks` 现在会在 `scripts/personal-doctor.ps1` 或 `scripts/pre-commit-local.ps1` 变更时，同时推荐 `scripts\agent-regression-check.ps1`。
- 这让本地 Doctor 与 PlanOnly 门禁这两类实际承载敏感忽略/扫描边界的脚本改动，也会联动 Agent 级规则回归，减少维护脚本之间静默漂移。
- 这轮只补本地影响计划提示和中文进度记录，不改 Doctor、PlanOnly 或 Agent 回归脚本主逻辑、不发布、不推送远端。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` - PASS，当前 diff 已继续输出 `scripts\agent-regression-check.ps1` 聚焦检查。
- 通过 PowerShell AST 提取 `Get-ScriptCheckSuggestions` 并注入 `scripts/personal-doctor.ps1`、`scripts/pre-commit-local.ps1` 合成文件列表验证 - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -SkipRepoMapGeneration` - REVIEW，无阻断；仅因显式跳过 repo map generation 留下一条 `review`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` - PASS，敏感信息扫描未发现明显密钥。
- `git diff --check -- scripts/test-impact-plan.ps1 DEV_PROGRESS.md` - PASS。

#### Current position
- 影响计划现在能在 Agent 规则入口、忽略规则和本地敏感边界脚本三类改动上统一提示 Agent 回归；下一步可继续检查 `personal-push-gate`、`personal-quick-check` 与 `personal-weekly-maintenance` 是否还需要类似的依赖型聚焦建议。

#### Secret handling
- 本轮只处理本地影响计划脚本和中文进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - Agent 上下文工作流内容说明对齐

#### Completed
- `docs/AGENT_CONTEXT_WORKFLOW.md` 的上下文包内容列表补充 `docs/MCP_SECURITY_POLICY.md` 和 `docs/LSP_CONTEXT_POLICY.md`。
- 这与 `scripts/update-agent-context-pack.ps1` 当前实际写入的 section 保持一致，避免 Agent 只按文档误以为上下文包不包含 MCP/LSP 策略。
- 这轮只同步中文 Agent 工作流文档和进度记录，不改生成脚本逻辑、不发布、不推送远端。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -SkipRepoMapGeneration` - REVIEW，无阻断；仅因显式跳过 repo map generation 留下一条 `review`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` - PASS，敏感信息扫描未发现明显密钥。
- `git diff --check -- docs/AGENT_CONTEXT_WORKFLOW.md DEV_PROGRESS.md` - PASS。

#### Secret handling
- 本轮只处理中文 Agent 工作流文档和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - 上下文包源文件触发聚焦重生成

#### Completed
- `scripts/test-impact-plan.ps1` 的 `Focused script checks` 现在会在上下文包源文件变更时，显式推荐 `scripts\update-agent-context-pack.ps1`。
- 当前覆盖 `AGENTS.md`、`DEV_PROGRESS.md`、`docs/PROJECT_CONTEXT_SUMMARY.md`、`docs/MCP_SECURITY_POLICY.md`、`docs/LSP_CONTEXT_POLICY.md`、`scripts/update-repo-map.ps1` 和 `scripts/update-agent-context-pack.ps1`。
- 这让 Agent 启动上下文的真实来源发生变化时，影响计划能直接提示最小复核入口，减少 `.alaric/context/agent-context.md` 静默过期的概率。
- 这轮只补本地影响计划提示和中文进度记录，不改产品逻辑、不发布、不推送远端。

#### Verification
- 通过 PowerShell AST 提取 `Get-ScriptCheckSuggestions` 并注入 `docs/PROJECT_CONTEXT_SUMMARY.md`、`scripts/update-repo-map.ps1` 等合成文件列表验证 - PASS，输出已包含 `scripts\update-agent-context-pack.ps1`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` - PASS，敏感信息扫描未发现明显密钥。
- `git diff --check -- scripts/test-impact-plan.ps1 DEV_PROGRESS.md` - PASS。

#### Current position
- 影响计划现在不仅能提示 Agent 规则回归，还能在上下文包来源漂移时提醒重新生成本地上下文包；下一步可继续检查 repo map 和 context pack 相关文档是否也需要更细的聚焦建议。

#### Secret handling
- 本轮只处理本地影响计划脚本和中文进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - 文档索引变更触发验证入口复测

#### Completed
- `scripts/test-impact-plan.ps1` 现在会在 `docs/INDEX.md` 变更时，把本地验证索引页对应的轻量复测入口加入 `Focused script checks`。
- 当前覆盖 `scripts\agent-regression-check.ps1`、`scripts\personal-doctor.ps1`、`scripts\personal-weekly-maintenance.ps1 -Quick -SkipFrontendPerf` 和 `scripts\personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf`。
- 这让目录页描述本地验证入口时，也能和真实脚本入口形成最小联动，避免索引页漂移后只靠人工判断。
- 这轮只补影响计划提示和中文进度记录，不改维护脚本主逻辑、不发布、不推送远端。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` - PASS，当前 diff 已输出 `docs/INDEX.md` 关联的聚焦检查。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` - PASS，敏感信息扫描未发现明显密钥。
- `git diff --check -- scripts/test-impact-plan.ps1 DEV_PROGRESS.md` - PASS。

#### Secret handling
- 本轮只处理本地影响计划脚本和中文进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - 维护文档触发聚焦脚本检查

#### Completed
- `scripts/test-impact-plan.ps1` 的 `Focused script checks` 现在会把个人维护文档变更映射到对应维护脚本，不再只在脚本本身变更时提示复测。
- `docs/PERSONAL_WEEKLY_CHECKLIST.md` 与 `docs/PERSONAL_TESTING_TIERS.md` 变更时，会推荐 `scripts\personal-weekly-maintenance.ps1 -Quick -SkipFrontendPerf`。
- `docs/PERSONAL_SELF_USE_MAINTENANCE.md` 与 `docs/PERSONAL_TESTING_TIERS.md` 变更时，会推荐 `scripts\personal-quick-check.ps1 -FastOnly` 和 `scripts\personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf`，便于在维护说明漂移时直接回归真实脚本。
- 这轮只补本地影响计划提示和中文进度记录，不改维护脚本主逻辑、不发布、不推送远端。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` - PASS，当前 diff 现已额外输出 `personal-weekly-maintenance` 聚焦检查。
- 通过 PowerShell AST 提取 `Get-ScriptCheckSuggestions` 并注入 `docs/PERSONAL_WEEKLY_CHECKLIST.md`、`docs/PERSONAL_SELF_USE_MAINTENANCE.md`、`docs/PERSONAL_TESTING_TIERS.md` 合成文件列表验证 - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` - PASS，敏感信息扫描未发现明显密钥。
- `git diff --check -- scripts/test-impact-plan.ps1 DEV_PROGRESS.md` - PASS。

#### Current position
- 影响计划现在不仅能在维护脚本变更时提示聚焦复测，也能在对应中文维护文档变更时给出同类建议；下一步可继续检查 `docs/INDEX.md` 与其他维护索引页是否还需要类似的脚本映射，避免目录入口和真实验证入口继续漂移。

#### Secret handling
- 本轮只处理本地影响计划脚本和中文进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - 维护手册 Full 描述残留清理

#### Completed
- `docs/PERSONAL_SELF_USE_MAINTENANCE.md` 中 `-Full` 的详细说明不再写成“适合推送前或大改后使用”。
- 文档现在统一表达为：`-Full` 适合大改后完整自检，真正推送前仍以 `scripts\personal-push-gate.ps1` 为准。
- 这轮只清理中文维护手册中的残留旧口径和进度记录，不改脚本逻辑、不发布、不推送远端。

#### Verification
- `.\scripts\pre-commit-local.ps1 -PlanOnly` - PASS，敏感信息扫描未发现明显密钥。
- `git diff --check -- docs/PERSONAL_SELF_USE_MAINTENANCE.md DEV_PROGRESS.md` - PASS。

#### Secret handling
- 本轮只处理中文维护文档和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - 周检清单对齐 PlanOnly 入口

#### Completed
- `docs/PERSONAL_WEEKLY_CHECKLIST.md` 的第 2 步已改成 `scripts\pre-commit-local.ps1 -PlanOnly`，和 `scripts/personal-weekly-maintenance.ps1` 当前实际调用保持一致。
- 同一节的说明补充为“最小验证建议”，并增加避免误触发无关重型命令的检查点，减少按周检拆解排障时的口径偏差。
- 这轮只同步中文周检文档和进度记录，不改脚本逻辑、不发布、不推送远端。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-weekly-maintenance.ps1 -Quick` - PASS；`personal-doctor.ps1` 当前仅因工作区已有本地改动返回 `review`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` - PASS，敏感信息扫描未发现明显密钥。
- `git diff --check -- docs/PERSONAL_WEEKLY_CHECKLIST.md DEV_PROGRESS.md` - PASS。

#### Current position
- 周检脚本、周检清单和最小周检说明现在在 `PlanOnly` 入口上保持一致；下一步可继续排查其他维护文档是否还存在“脚本只做预检，但文档写成完整执行”的类似漂移。

#### Secret handling
- 本轮只处理中文周检文档和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - 裸 credentials 敏感边界补齐

#### Completed
- `AGENTS.md` 的安全边界补充裸名 `credentials`，与 `.gitignore` 当前忽略规则保持一致。
- `scripts/personal-doctor.ps1`、`scripts/agent-regression-check.ps1` 和 `scripts/agent-behavior-fixtures.ps1` 的 tracked 私有文件检查补回 `credentials`，避免无扩展凭据文件被强制 track 后漏检。
- Agent 回归脚本和行为 fixture 同步增加 `credentials` 规则存在性断言，防止项目级规则后续漂移。
- 这轮只补敏感文件边界一致性和中文进度记录，不改产品逻辑、不发布、不推送远端。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` - PASS，当前仅因工作区已有本地改动返回 `review`。
- `.\scripts\pre-commit-local.ps1 -PlanOnly` - PASS，敏感信息扫描未发现明显密钥。
- `git diff --check -- AGENTS.md scripts/personal-doctor.ps1 scripts/agent-regression-check.ps1 scripts/agent-behavior-fixtures.ps1 DEV_PROGRESS.md` - PASS。

#### Secret handling
- 本轮只处理敏感文件 pattern 规则和本地自检脚本；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - 维护手册 Full 与 push gate 口径对齐

#### Completed
- `docs/PERSONAL_SELF_USE_MAINTENANCE.md` 的模式选择说明不再把 `personal-quick-check.ps1 -Full` 描述为推送前入口。
- 文档现在明确 `-Full` 用于大改后完整自检，真正推送私人仓库前使用 `scripts\personal-push-gate.ps1`。
- 这轮只同步中文维护手册和进度记录，不改脚本逻辑、不发布、不推送远端。

#### Verification
- `.\scripts\test-impact-plan.ps1` - PASS。
- `.\scripts\pre-commit-local.ps1 -PlanOnly` - PASS，敏感信息扫描未发现明显密钥。
- `git diff --check -- docs/PERSONAL_SELF_USE_MAINTENANCE.md DEV_PROGRESS.md` - PASS。

#### Secret handling
- 本轮只处理中文维护文档和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - personal doctor 敏感边界样本对齐

#### Completed
- `scripts/personal-doctor.ps1` 的敏感忽略样本从单个 `.alaric/test` 扩展为与 Agent 回归一致的 representative probe 路径，补齐 `.alaric/probe.md`、`sample.pem`、`sample.key`、`credentials-test.json` 和 `service-account-test.json`。
- tracked sensitive file 检查同步改为复用同一组私有 pattern，新增 `.alaric` 目录级跟踪拦截，并去掉零散的单文件拼接方式，避免 Doctor 与 `agent-regression-check.ps1` 的边界继续漂移。
- 这轮只补本地 Doctor 脚本一致性和中文进度记录，不改产品逻辑、不发布、不推送远端。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` - PASS，当前仅因工作区已有本地改动返回 `review`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -SkipRepoMapGeneration` - REVIEW，无阻断；仅因显式跳过 repo map generation 留下一条 `review`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` - PASS，敏感信息扫描未发现明显密钥。
- `git diff --check -- scripts/personal-doctor.ps1 DEV_PROGRESS.md` - PASS。

#### Current position
- Doctor、Agent 回归和行为 fixture 现在共用同一套敏感 probe 思路，后续如果再扩边界，可以优先考虑把这些 pattern 抽成共享数据源。

#### Secret handling
- 本轮只调整本地维护脚本和中文进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - 影响计划推送前门禁提示对齐

#### Completed
- `scripts/test-impact-plan.ps1` 的 `Full gates` 输出不再把 `personal-quick-check.ps1 -Full` 标成私人仓库推送前入口。
- 影响计划现在把 `personal-quick-check.ps1 -Full` 标为大改前复核，并新增 `scripts\personal-push-gate.ps1` 作为私人仓库推送前最后一层本地守门提示。
- 这轮只调整本地影响计划提示和中文进度记录，不改实际门禁流程、不发布、不推送远端。

#### Verification
- `.\scripts\test-impact-plan.ps1` - PASS，`Full gates` 已输出 `scripts\personal-push-gate.ps1  # before private push`。
- `.\scripts\pre-commit-local.ps1 -PlanOnly` - PASS，敏感信息扫描未发现明显密钥。
- `git diff --check -- scripts/test-impact-plan.ps1 DEV_PROGRESS.md` - PASS。

#### Secret handling
- 本轮只处理本地影响计划脚本和中文进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - 测试分层同步 push gate 健康预检

#### Completed
- `docs/PERSONAL_TESTING_TIERS.md` 的阶段性门禁说明补充进程健康脚本预检，与 `scripts/personal-weekly-maintenance.ps1 -Quick` 当前行为一致。
- 完整门禁说明补充推送私人仓库前应使用 `scripts\personal-push-gate.ps1` 作为最后一层本地守门，并说明它会覆盖工作区干净检查、进程健康脚本预检和前端交互性能 smoke。
- 这轮只同步中文测试分层文档和进度记录，不改脚本逻辑、不发布、不推送远端。

#### Verification
- `.\scripts\test-impact-plan.ps1` - PASS。
- `.\scripts\pre-commit-local.ps1 -PlanOnly` - PASS，敏感信息扫描未发现明显密钥。
- `git diff --check -- docs/PERSONAL_TESTING_TIERS.md DEV_PROGRESS.md` - PASS。

#### Secret handling
- 本轮只处理中文测试分层文档和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - push gate 补齐进程健康预检

#### Completed
- `scripts/personal-push-gate.ps1` 现在会在完整自检后、前端性能 smoke 前追加 `scripts/watch-process-health.ps1 -CheckOnly`，让推送前门禁也能覆盖健康采样脚本入口。
- `docs/INDEX.md` 与 `docs/PERSONAL_SELF_USE_MAINTENANCE.md` 已同步说明 push gate 包含进程健康脚本预检，避免维护手册和实际门禁行为失配。
- 这轮只补本地维护脚本一致性和中文文档，不改产品逻辑、不发布、不推送远端。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\watch-process-health.ps1 -CheckOnly` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` - PASS，敏感信息扫描未发现明显密钥。
- `git diff --check -- scripts/personal-push-gate.ps1 docs/INDEX.md docs/PERSONAL_SELF_USE_MAINTENANCE.md DEV_PROGRESS.md` - PASS。

#### Current position
- 推送前门禁与每周维护脚本现在都覆盖 `watch-process-health.ps1 -CheckOnly`，维护入口一致性更好。
- 下一步可继续检查 `personal-push-gate.ps1`、`personal-weekly-maintenance.ps1` 与 `docs/PERSONAL_TESTING_TIERS.md` 的说明是否还存在粒度差异。

#### Secret handling
- 本轮只处理本地维护脚本和中文文档；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - Agent 规则敏感边界回归断言

#### Completed
- `scripts/agent-regression-check.ps1` 增加 `service-account*.json` 规则存在性检查，避免项目级 Agent 规则后续遗漏该敏感文件边界。
- `scripts/agent-behavior-fixtures.ps1` 同步增加 `no_service_account_files` fixture，让轻量行为回归也覆盖同一条文档断言。
- 这轮只补 Agent 自检断言和中文进度记录，不改产品逻辑、不发布、不推送远端。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` - PASS。
- `.\scripts\pre-commit-local.ps1 -PlanOnly` - PASS，敏感信息扫描未发现明显密钥。
- `git diff --check` - PASS。

#### Secret handling
- 本轮只处理 Agent 自检脚本和中文进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - Agent 规则敏感边界文档对齐

#### Completed
- `AGENTS.md` 的安全边界补充 `service-account*.json`，与 `.gitignore`、`scripts/agent-regression-check.ps1`、`scripts/agent-behavior-fixtures.ps1` 和 `scripts/personal-doctor.ps1` 当前检查范围保持一致。
- 这轮只对齐项目级 Agent 规则文档和进度记录，不改产品逻辑、不发布、不推送远端。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` - PASS。
- `.\scripts\pre-commit-local.ps1 -PlanOnly` - PASS，敏感信息扫描未发现明显密钥。
- `git diff --check` - PASS。

#### Secret handling
- 本轮只处理中文规则文档和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - 测试分层文档同步聚焦检查

#### Completed
- `docs/PERSONAL_TESTING_TIERS.md` 的影响计划说明补充 `聚焦脚本检查` 输出项。
- 文档现在说明维护脚本、Agent 规则入口和敏感忽略边界变更时，应关注影响计划里的最小自测命令。
- 这轮只同步中文维护文档，不改脚本逻辑、不发布、不推送远端。

#### Verification
- `.\scripts\test-impact-plan.ps1` - PASS，当前输出包含 `Focused script checks`。
- `.\scripts\pre-commit-local.ps1 -PlanOnly` - PASS，敏感信息扫描未发现明显密钥。
- `git diff --check` - PASS。

#### Secret handling
- 本轮只处理中文测试分层文档和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - personal doctor tracked secret pattern 对齐

#### Completed
- `scripts/personal-doctor.ps1` 的 tracked sensitive file 检查补上 `credentials*.json`，与 `AGENTS.md`、`.gitignore` 和 Agent 回归脚本当前边界保持一致。
- 这样 Doctor 在本机日常自检时，也能发现 `credentials-*.json` 这类已被强制 track 的敏感文件，不再只覆盖单个 `credentials.json`。
- 这轮只补齐本地维护脚本的敏感边界一致性，不改产品逻辑、不发布、不推送远端。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` - PASS，当前只因工作区已有本地改动返回 `review`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` - PASS，敏感信息扫描未发现明显密钥。
- 临时创建并强制 `intent-to-add` 的 `credentials-doctor-probe.json` 探针后运行 `scripts\personal-doctor.ps1` - EXPECTED FAIL，输出已命中该文件；验证后立即清理探针。

#### Secret handling
- 本轮只调整本地 Doctor 脚本和中文进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - test impact pre-commit 聚焦检查

#### Completed
- `scripts/test-impact-plan.ps1` 在 `scripts/pre-commit-local.ps1` 变更时，现在会在 `Focused script checks` 中显式推荐 `scripts\pre-commit-local.ps1 -PlanOnly`。
- 这让门禁计划脚本自身的改动除了 Daily gate 固定入口外，也能在聚焦检查区被直接看到，便于维护 `New-ValidationPlan` 这类判定逻辑。
- 这轮只补影响计划提示，不改 `pre-commit-local.ps1` 主逻辑、不发布、不推送远端。

#### Verification
- `.\scripts\test-impact-plan.ps1` - PASS，当前 diff 已输出 `scripts\pre-commit-local.ps1 -PlanOnly` 聚焦检查。
- 通过 PowerShell AST 提取 `Get-ScriptCheckSuggestions` 并注入 `scripts/pre-commit-local.ps1` 合成文件列表验证 - PASS。
- `.\scripts\pre-commit-local.ps1 -PlanOnly` - PASS，敏感信息扫描未发现明显密钥。
- `git diff --check` - PASS。

#### Secret handling
- 本轮只处理本地影响计划脚本和中文进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - test impact Agent 规则入口聚焦检查

#### Completed
- `scripts/test-impact-plan.ps1` 的 Agent 回归聚焦规则继续扩展：`AGENTS.md` 和 `docs/AGENT_*` 文档变化时，也会推荐 `scripts\agent-regression-check.ps1`。
- 这样 Agent 工作规则入口、Agent 维护目标/上下文工作流等文档变更，会和 `.gitignore`、Agent 回归脚本变更一样触发关键回归检查提示。
- 这轮只补影响计划提示，不改 Agent 规则内容、不改回归脚本主逻辑、不发布、不推送远端。

#### Verification
- `.\scripts\test-impact-plan.ps1` - PASS，当前 diff 继续输出 `scripts\agent-regression-check.ps1` 聚焦检查。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` - PASS。
- `.\scripts\pre-commit-local.ps1 -PlanOnly` - PASS，敏感信息扫描未发现明显密钥。
- `git diff --check` - PASS。

#### Secret handling
- 本轮只处理本地影响计划脚本和中文进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - test impact 周检与推送门禁聚焦检查

#### Completed
- `scripts/test-impact-plan.ps1` 现在会在 `scripts/personal-weekly-maintenance.ps1` 变更时推荐 `-Quick -SkipFrontendPerf` 的轻量聚焦复测，避免直接掉到较重的前端性能 smoke。
- 同一脚本也会在 `scripts/personal-push-gate.ps1` 变更时推荐 `-AllowDirty -SkipFullCheck -SkipFrontendPerf` 的本地自测命令，解决维护脚本开发期因为工作区 dirty 或完整门禁过重而不便快速回归的问题。
- 这轮只补影响计划提示和中文进度记录，不改周检/推送门禁主逻辑、不发布、不推送远端。

#### Verification
- 通过 PowerShell AST 提取 `scripts/test-impact-plan.ps1` 中的 `Get-ScriptCheckSuggestions` 并注入合成文件列表验证 - PASS，输出已包含 `personal-weekly-maintenance` 与 `personal-push-gate` 两条聚焦检查。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-weekly-maintenance.ps1 -Quick -SkipFrontendPerf` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf` - PASS。
- `.\scripts\pre-commit-local.ps1 -PlanOnly` - PASS，敏感信息扫描未发现明显密钥。
- `git diff --check` - PASS。

#### Secret handling
- 本轮只处理本地影响计划脚本和中文进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - test impact Agent 回归聚焦检查

#### Completed
- `scripts/test-impact-plan.ps1` 在 `.gitignore`、`scripts/agent-regression-check.ps1` 或 `scripts/agent-behavior-fixtures.ps1` 变更时，现在会在 `Focused script checks` 中推荐 `scripts\agent-regression-check.ps1`。
- 这让敏感文件忽略规则、Agent 行为 fixture 和 Agent 回归脚本自身的改动能直接提示关键安全回归检查，而不是只依赖通用 PlanOnly。
- 这轮只补影响计划提示，不改 Agent 回归脚本、不改 Git 忽略规则、不发布、不推送远端。

#### Verification
- `.\scripts\test-impact-plan.ps1` - PASS，当前 diff 已输出 `scripts\agent-regression-check.ps1` 聚焦检查。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` - PASS。
- `.\scripts\pre-commit-local.ps1 -PlanOnly` - PASS，敏感信息扫描未发现明显密钥。
- `git diff --check` - PASS。

#### Secret handling
- 本轮只处理本地影响计划脚本和中文进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - 前端嵌入构建触发范围校准

#### Completed
- 收窄上一轮前端脚本门禁降噪规则：`frontend/scripts/smoke-runner.mjs` 这类 smoke/test 脚本仍不触发 `build:embed`，但 `frontend/scripts/sync-embed.mjs` 会继续触发嵌入构建建议。
- `scripts/pre-commit-local.ps1` 和 `scripts/test-impact-plan.ps1` 的 `hasFrontendBuild` 判定保持一致，避免 PlanOnly 与影响计划出现分歧。
- 工作区中已有 `.gitignore` 与 Agent 回归脚本并行维护改动，本轮未覆盖或回退这些改动。

#### Verification
- `.\scripts\pre-commit-local.ps1 -PlanOnly` - PASS，当前 smoke runner diff 不推荐 `build:embed`。
- `.\scripts\test-impact-plan.ps1` - PASS，Daily gate 与 PlanOnly 保持一致。
- 判定表达式抽样验证：`frontend/scripts/smoke-runner.mjs => False`，`frontend/scripts/sync-embed.mjs => True`，`frontend/src/App.tsx => True`。
- `git diff --check` - PASS。

#### Secret handling
- 本轮只处理本地门禁脚本、影响计划脚本和中文进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - Agent 敏感文件边界回归补强

#### Completed
- `scripts/agent-regression-check.ps1` 补齐本地敏感边界样本与 tracked pattern，覆盖 `.alaric/`、`credentials*.json` 和 `service-account*.json`，避免只校验单个 `credentials.json`。
- `scripts/agent-behavior-fixtures.ps1` 同步改为复用同类 private pattern，确保回归 fixture 和主检查脚本对敏感文件边界的判断一致。
- 运行回归脚本时发现真实缺口：仓库 `.gitignore` 只忽略 `credentials.json`，未覆盖 `credentials*.json`；现已改为 `credentials*.json`，与 `AGENTS.md` 规则对齐。
- 这轮只处理 Git 忽略边界和 Agent 自检脚本，不碰当前并行修改中的 `personal-doctor`、`personal-quick-check`、`pre-commit-local`、`test-impact-plan` 与 smoke runner 主逻辑。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` - 初次运行 EXPECTED FAIL，暴露 `credentials-test.json` 未被 `.gitignore` 忽略的真实问题。
- 修复后再次运行 `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` - PASS，敏感信息扫描未发现明显密钥。
- `git diff --check -- .gitignore scripts/agent-regression-check.ps1 scripts/agent-behavior-fixtures.ps1` - PASS。

#### Secret handling
- 本轮只补强敏感文件忽略规则和本地回归脚本；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - 前端脚本门禁计划降噪

#### Completed
- `scripts/pre-commit-local.ps1` 将前端 lint 判定和嵌入构建判定拆开：`frontend/scripts/*.mjs` 仍触发 lint，但不再单独触发 `npm run build:embed`。
- `scripts/test-impact-plan.ps1` 同步拆分 Daily gate 输出，确保计划说明和实际 PlanOnly 门禁一致。
- 这轮继续围绕 smoke runner 随机端口改动收口，避免非产品前端测试脚本改动引入过重的嵌入构建建议。

#### Verification
- `.\scripts\pre-commit-local.ps1 -PlanOnly` - PASS，当前 diff 只推荐 `npm run lint` 和 `scripts/dev-web.ps1 -CheckOnly`，不再推荐 `build:embed`。
- `.\scripts\test-impact-plan.ps1` - PASS，Daily gate 输出与 PlanOnly 保持一致。
- `cd frontend; npm run lint` - PASS。
- `git diff --check` - PASS。

#### Secret handling
- 本轮只处理本地门禁脚本、影响计划脚本和中文进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - test impact 维护脚本聚焦检查

#### Completed
- `scripts/test-impact-plan.ps1` 新增 `Focused script checks` 区块，在维护脚本变更时给出对应的最小复测命令。
- 当前覆盖 `scripts/personal-doctor.ps1`、`scripts/personal-quick-check.ps1` 和 `scripts/test-impact-plan.ps1`，避免脚本改动只看到笼统的 `dev-web.ps1 -CheckOnly`。
- 保留原有 Daily gate、Recommended smoke 和 Full gates 输出，不改变实际门禁执行路径、不引入新依赖、不发布、不推送远端。

#### Verification
- `.\scripts\test-impact-plan.ps1` - PASS，当前 diff 已输出 Doctor、quick-check FastOnly 和 test-impact-plan 自身三条聚焦检查。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` - PASS，当前仅因工作区有本地改动返回 `review`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1 -FastOnly` - PASS。
- `.\scripts\pre-commit-local.ps1 -PlanOnly` - PASS，敏感信息扫描未发现明显密钥。
- `git diff --check` - PASS。

#### Secret handling
- 本轮只处理本地影响计划脚本和中文进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - personal doctor 端口检查降噪

#### Completed
- `scripts/personal-doctor.ps1` 默认端口检查从 `9876 + 5177` 收敛为 Web 主服务默认端口 `9876`，避免前端 smoke runner 改为随机端口后继续报告过期的 5177 状态。
- `-Ports` 参数改为显式解析逗号分隔值，并增加 `1..65535` 范围校验，避免 `-Ports 9876,5177` 被 PowerShell `-File` 路径误解析成单个端口值。
- `docs/PERSONAL_SELF_USE_MAINTENANCE.md` 补充 Doctor 默认端口和额外端口检查示例。
- 工作区中已有的 `personal-doctor` npm 检查补强、`personal-quick-check` 补强和前端 smoke runner 改动均保留，本轮未回退并行维护内容。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` - PASS，默认只检查 `port.9876`，当前仅因工作区有本地改动返回 `review`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1 -Ports 9876,5177` - PASS，正确检查 `port.5177` 和 `port.9876`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1 -Ports 70000` - EXPECTED FAIL，能明确提示端口必须在 `1..65535`。

#### Secret handling
- 本轮只处理本地 Doctor 脚本和中文维护文档；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - Doctor 前端前置条件与维护手册同步

#### Completed
- `scripts/personal-doctor.ps1` 的前端依赖检查现在和现有门禁脚本保持一致：只有在 `frontend/node_modules` 存在且 `npm` 可用时才报告前端检查条件完备。
- 当依赖目录存在但本机 `npm` 不在 PATH 中时，Doctor 现在会给出明确 `review` 提示，避免只看到“依赖已安装”却忽略实际无法运行前端检查。
- `docs/PERSONAL_SELF_USE_MAINTENANCE.md` 已同步更新 quick check 的说明，避免文档仍把旧条件写成“只看 node_modules”。
- 这轮避开了工作树里已存在的 `scripts/personal-quick-check.ps1`、`scripts/pre-commit-local.ps1`、`scripts/test-impact-plan.ps1`、`frontend/scripts/smoke-runner.mjs` 并行改动，只补强未占用的维护脚本与中文文档。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` - PASS。

#### Secret handling
- 本轮只更新本地维护脚本、中文维护文档和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - test impact smoke runner 推荐补齐

#### Completed
- `scripts/test-impact-plan.ps1` 在检测到 `frontend/scripts/smoke-runner.mjs` 变更时，现在会优先推荐 `cd frontend && npm run smoke:ui`。
- 保留原有 `smoke:run-details` 和 `smoke:daily-workflow` 推荐，让 smoke runner 自身改动既有最小骨架验证，也有关键工作台路径验证建议。
- 这轮只处理本地影响计划提示，不改变实际产品路径、不引入新依赖、不发布、不推送远端。

#### Verification
- `.\scripts\test-impact-plan.ps1` - PASS，Recommended smoke 已包含 `smoke:ui`、`smoke:run-details` 和 `smoke:daily-workflow`。
- `.\scripts\pre-commit-local.ps1 -PlanOnly` - PASS，敏感信息扫描未发现明显密钥。
- `git diff --check` - PASS。
- `cd frontend; npm run smoke:ui` - PASS。

#### Secret handling
- 本轮只处理本地影响计划脚本和中文进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - pre-commit 前端脚本影响判定补齐

#### Completed
- `scripts/pre-commit-local.ps1` 的前端变更识别补齐 `.mjs` 文件，避免 `frontend/scripts/*.mjs` 变更被误判为“不需要代码验证”。
- 这轮承接前端 smoke runner 端口隔离改动，确保后续改动 smoke 脚本时计划门禁会提示前端 lint、嵌入构建和本地 Web 检查。
- 工作区中已有 `scripts/personal-quick-check.ps1` 的并行维护改动，本轮未覆盖或回退该改动。

#### Verification
- `.\scripts\pre-commit-local.ps1 -PlanOnly` - PASS，当前 diff 已能列出 `cd frontend && npm run lint`、`cd frontend && npm run build:embed` 和 `scripts/dev-web.ps1 -CheckOnly`。
- `.\scripts\test-impact-plan.ps1` - PASS，影响计划识别前端、维护脚本和文档变更，并继续推荐相关 smoke。
- `git diff --check` - PASS。

#### Secret handling
- 本轮只处理本地门禁脚本和中文进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - personal quick check 前端 lint 前置判断补强

#### Completed
- `scripts/personal-quick-check.ps1` 的前端 lint 前置条件从只检查 `frontend/node_modules`，补强为同时检查 `npm` 是否在 PATH 中可用。
- 当前端依赖目录存在但本机缺少 `npm` 命令时，脚本现在会给出明确跳过提示，而不是在接近收尾阶段再以命令不存在异常失败。
- 这轮只处理本地维护脚本的可靠性和中文进度记录，不改产品逻辑、不引入新依赖、不发布、不推送远端。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1 -FastOnly` - PASS。

#### Secret handling
- 本轮只处理本地维护脚本和中文进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - 前端 smoke 并发端口隔离

#### Completed
- `frontend/scripts/smoke-runner.mjs` 默认不再固定使用 5177 端口；未显式设置 `ALARIC_SMOKE_PORT` 时会先选择本机空闲端口，再启动 Vite。
- 显式设置 `ALARIC_SMOKE_PORT` 时仍按指定端口运行，并通过 `--strictPort` 避免 Vite 自动漂移到其他端口导致 smoke 实际访问地址和服务地址不一致。
- 这轮只处理前端 smoke runner 的本地验证稳定性，不改产品运行路径、不引入新依赖、不发布、不推送远端。

#### Verification
- `.\scripts\pre-commit-local.ps1 -PlanOnly` - PASS，敏感信息扫描未发现明显密钥。
- `cd frontend; npm run lint` - PASS。
- `cd frontend; npm run smoke:ui` - PASS，默认端口已使用随机空闲端口。
- 并发运行 2 个 `node scripts/smoke-runner.mjs skeleton` - PASS，两个实例分别使用不同空闲端口。

#### Secret handling
- 本轮只处理 smoke runner 和中文进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - 前端交互打磨 5 项

#### Completed
- 任务模板点击后不再只是填入输入框：现在会弹出“已填入任务”反馈，并按模板类型联动打开对应工作台上下文面板。
- “看变更 / 修复验证失败 / 本地门禁 / 补测试 / 文档进度 / 周检”等模板建立了显式目标面板映射，避免依赖 prompt 文案判断。
- 空任务状态下，用户主动请求上下文面板时桌面右侧工作台会打开；保留默认空首屏安静策略，但不再阻断主动交互。
- 输入区增加发送状态线，区分空输入、准备发送、已带附件、已带打开文件上下文和处理中状态；空输入发送按钮现在不可点击。
- 移动端左侧入口收敛为会话、工作区、工具、更多 4 个主入口，记忆、扩展、MCP、故事线等低频项并入“更多”。
- 命令面板补齐“聚焦输入框”、目标、事件、状态面板入口；命令打开工作台时在移动端会同步打开检查器。
- 新增 `smoke:interaction-polish`，覆盖模板点击、toast、输入框填充、右侧变更面板联动和命令面板路径。

#### Current position
- 这轮是交互层补齐，不改后端 API、不引入新 UI 框架、不发布、不推送远端。
- 桌面截图确认“看变更”模板会同时填入输入框并打开右侧 Git 变更面板；移动截图确认检查器和低频入口收敛有效。
- 本轮发现并修复一个真实交互问题：空任务状态下右侧面板原本被 `hasConversation` 条件挡住，导致模板只能切左侧标签，不能展示上下文面板。

#### Verification
- `cd frontend; npm run test -- TaskLauncher commandCenterActions` - PASS，2 个测试文件、8 个用例通过。
- `cd frontend; npm run lint` - PASS。
- `cd frontend; npm run test` - PASS，28 个测试文件、353 个用例通过。
- `cd frontend; npm run build` - PASS。
- `cd frontend; npm run smoke:interaction-polish` - PASS。
- `.\scripts\pre-commit-local.ps1 -PlanOnly` - PASS，敏感信息扫描未发现明显密钥。
- `cd frontend; npm run build:embed` - PASS，并同步 `frontend/dist` 到嵌入资源目录。

#### QA Notes
- Browser 插件本轮可加载，但 `browser.documentation()` 接口不可用，重连后的 `iab` 显示 disconnected，无法稳定创建页面；最终截图 QA 使用本地 Playwright fallback。
- QA 截图保存在本地 `tmp_interaction_polish_qa/`，不提交：`desktop-interaction-polish.png`、`mobile-interaction-polish.png`、`mobile-sidebar-polish.png`。

#### Secret handling
- 本轮只处理前端组件、前端 smoke、翻译、嵌入资源和中文进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - Chat-first 工作台最终打磨

#### Completed
- 将当前阶段前端目标定为 `chat-first 本地工作台`：默认把注意力放在任务描述和发送上，侧栏、右栏和上下文辅助能力只在需要时显性出现。
- 空会话进入新任务时，桌面左侧从完整会话列表收敛为 44px 窄工具轨；初始选择历史会话时仍保留完整左栏，避免破坏会话选择路径。
- 空会话时隐藏右侧上下文面板和顶部最近会话条，让首屏只保留品牌、主任务入口、次级任务入口和输入主控件。
- 空任务输入区升级为居中的大主控件，增加更明确的表面层级和阴影；已有对话或打开文件后仍恢复上下文提示、快捷插入和权限模式条。
- 调整暗色表面阴影和背景层级，减少纯边框拼装感，让主输入区和任务入口更像同一个工作台系统。
- 修复第一次尝试中“应用初始态左栏被收起导致无法选择历史会话”的回归，改为只在用户明确新建空会话后进入 focus mode。

#### Current position
- 当前前端已经达到我认为这个阶段的最好状态：不是最终世界级视觉系统，但已经从“工程拼装界面”推进到“安静、聚焦、可长期自用的本地工作台”。
- 桌面空任务 focus 视口可见按钮约 22 个、移动端约 11 个，均无横向滚动；桌面左轨 44px，输入区成为首屏主控件。
- 本轮仍只改前端表现层和中文进度记录；不改后端 API，不引入新 UI 框架，不发布，不推送远端。

#### Verification
- `cd frontend; npm run lint` - PASS。
- `cd frontend; npm test -- src/components/layout/LeftTree.test.ts src/components/chat/TaskLauncher.test.ts src/components/chat/ContextQuickInsert.test.ts src/components/layout/RightContext.test.ts` - PASS，4 个测试文件、20 个用例通过。
- `cd frontend; npm run build:embed` - PASS。
- `cd frontend; npm run smoke:left-tree` - PASS，确认初始会话选择路径未被 focus mode 破坏。
- `cd frontend; npm run smoke:daily-workflow` - PASS，单独复跑通过；多个 smoke 并发默认共享端口时仍可能互相干扰。
- `cd frontend; npm run smoke:run-details` - PASS。
- `cd frontend; npm run smoke:workspace-lazy-tree` - PASS。
- 桌面与移动视口截图检查 - PASS，截图保存在本地 `tmp_visual_qa_frontend_best_done/`，不提交。

#### Secret handling
- 本轮只处理前端组件、样式、嵌入静态资源和中文进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - 前端空状态视觉重构

#### Completed
- 针对第 3-6 轮后仍显生硬的问题，重新按首屏视觉层级做了一轮重构，而不是继续微调边距。
- `TaskLauncher` 从“主卡片 + 三张同权重小卡 + 多个次级按钮”改为“单主行动 + 一行轻量次行动 + 默认收起更多任务”。
- 空会话时桌面端不再显示右侧上下文面板，避免空白面板抢占首屏；进入对话后仍按原工作台设置显示右侧面板。
- 移动端默认隐藏上下文提示、快捷插入和权限模式条，解决输入区上方碎图标挤压的问题。
- 空会话时隐藏“当前任务 / 0 消息”会话信息条，让首屏更安静。
- 首屏容器改为明确的 `min(calc(100% - 40px), 560px)` 宽度，桌面居中、移动端保留 20px 安全边距。

#### Current position
- 当前首屏更接近“私人本地工作台”：入口更少、主行动更清晰、移动端底部干扰明显减少。
- 390x844 移动视口可见按钮约 11 个、可见正文约 136 字符，无横向滚动；桌面主入口居中在 560px 宽度。
- 本轮仍只改前端表现层和中文进度记录；不改后端 API，不引入新 UI 框架，不发布，不推送远端。

#### Verification
- `cd frontend; npm run lint` - PASS。
- `cd frontend; npm test -- src/components/chat/TaskLauncher.test.ts src/components/chat/ContextQuickInsert.test.ts src/components/layout/RightContext.test.ts src/components/layout/LeftTree.test.ts` - PASS，4 个测试文件、20 个用例通过。
- `cd frontend; npm run build:embed` - PASS。
- `cd frontend; npm run smoke:left-tree` - PASS。
- `cd frontend; npm run smoke:daily-workflow` - PASS。
- 桌面与移动视口截图检查 - PASS，无横向滚动、无明显遮挡；截图保存在本地 `tmp_visual_qa_frontend_redesign_final/`，不提交。

#### Secret handling
- 本轮只处理前端组件、嵌入静态资源和中文进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - 前端视觉与排版第 3-6 轮收尾

#### Completed
- 第 3 轮：右侧 Git 变更面板补齐空状态、摘要卡片、低风险提示和最近任务证据卡片样式；工作树干净时也能看到结构化摘要。
- 第 3 轮：文件浏览面板补齐加载、错误和空状态，搜索框加入图标和统一 focus ring。
- 第 4 轮：移动端顶部继续减负，隐藏低频禅模式和主题按钮；底部权限模式与终端快捷入口在移动端只保留图标。
- 第 5 轮：侧栏、文件树、右侧编辑器空状态和终端入口统一使用现有 `ui-card-muted`、`ui-icon-button`、`ui-focus-ring` 视觉基线。
- 第 5 轮：补齐全局 `--bg4` 选中态 token，修复 Git 变更行和分支列表选中背景依赖未定义变量的问题。
- 第 6 轮：完成桌面/移动截图检查，并保留本地截图到 `tmp_visual_qa_frontend_round_6/` 供人工复看；该目录按 `tmp_*` 规则不提交。

#### Current position
- 6 轮前端视觉打磨已全部完成：空状态更聚焦，移动端首屏信息更少，右侧上下文的摘要和状态表达更完整。
- 移动端 390x844 视口可见按钮约 17 个、可见正文约 111 字符，较第二轮继续下降；桌面与移动端均无横向滚动。
- 本轮仍只改前端表现层、翻译和进度记录；不改后端 API，不引入新 UI 框架，不发布，不推送远端。

#### Verification
- `cd frontend; npm test -- src/components/layout/RightContext.test.ts src/components/layout/LeftTree.test.ts src/components/chat/TaskLauncher.test.ts src/components/chat/ContextQuickInsert.test.ts` - PASS，4 个测试文件、20 个用例通过。
- `cd frontend; npm run lint` - PASS。
- `cd frontend; npm run build:embed` - PASS。
- `cd frontend; npm run smoke:left-tree` - PASS。
- `cd frontend; npm run smoke:run-details` - PASS。
- `cd frontend; npm run smoke:workspace-lazy-tree` - PASS。
- `cd frontend; npm run smoke:daily-workflow` - PASS，单独复跑通过；并行跑多个 smoke 会共享默认端口，容易造成场景互相干扰。
- 桌面与移动视口截图检查 - PASS，无横向滚动、无明显重叠。

#### Secret handling
- 本轮只处理前端组件、样式、翻译和中文进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - 前端视觉与排版第二轮调整

#### Completed
- 移动端 `TaskLauncher` 继续压缩：三项高频快捷动作改为一行紧凑入口，说明文字只在桌面端展示。
- 低频任务模板在移动端折叠到“更多”，默认只保留继续推进、修复验证、看变更、本地门禁和打开本地项目。
- 底部 `ContextQuickInsert` / `ContextHints` 在移动端只显示图标并保留 title，减少输入区上方文字噪音。
- 顶部工作台布局按钮弱化为透明轻量图标组，设置、禅模式、主题等图标按钮统一命中区域和 focus ring。

#### Current position
- 第二轮继续降低移动端首屏密度：390x844 视口可见按钮约从 22 个降到 19 个，可见正文从约 200 字符降到约 123 字符。
- 桌面端顶部工具仍可用，但视觉权重更低，主任务区域更突出。
- 本轮仍只改前端表现层和嵌入资源，不改后端 API，不引入新 UI 框架。

#### Verification
- `cd frontend; npm test -- src/components/chat/TaskLauncher.test.ts src/components/chat/ContextQuickInsert.test.ts` - PASS，2 个测试文件、8 个用例通过。
- `cd frontend; npm run lint` - PASS。
- `cd frontend; npm run build:embed` - PASS。
- `cd frontend; npm run smoke:daily-workflow` - PASS。
- `cd frontend; npm run smoke:left-tree` - PASS。
- 桌面与移动视口截图检查 - PASS，移动端无横向滚动，任务入口更紧凑。

#### Secret handling
- 本轮只处理前端组件、样式和嵌入静态资源；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - 前端视觉与排版第一轮调整

#### Completed
- 新增 `docs/FRONTEND_REDESIGN_DIRECTION.md`，把前端视觉调整拆成 6 个阶段：全局视觉基线、空状态重排、顶部降噪、左侧扫描优化、右侧摘要化、输入区减负。
- 空状态 `TaskLauncher` 从 4 张同权重卡片调整为“主行动 + 三个快捷动作 + 次级模板”，并把“打开本地项目”纳入空状态入口。
- 移动端 `SessionTabs` 不再展示横向历史会话标题，只保留当前任务条；桌面端最近会话数量从 6 个收敛到 4 个。
- 底部输入区、上下文提示、快捷插入、权限模式和状态栏整体减高，隐藏移动端低频标签，保留常用入口。
- 左侧会话列表增强当前项、hover/focus 状态和归档/删除按钮命中区域，降低长列表扫描压力。
- 右侧上下文顶部移除重复当前标签，主 tab 保持文件 / 变更 / 验证，更多入口继续承载低频能力。
- 全局样式新增 `ui-panel`、`ui-card-muted`、`ui-icon-button`、`ui-focus-ring` 等轻量视觉基线类，不引入新 UI 框架。
- 顺手修复 `scripts/test-impact-plan.ps1` 在单项前端测试目标下的 HashSet 枚举问题，影响计划现在能稳定输出 targeted Vitest 命令。

#### Current position
- 第一轮前端视觉降噪已落地：桌面端主工作区更聚焦，移动端不再出现被截断的历史会话 tab。
- 视觉检查截图显示：桌面端无横向滚动，移动端可见按钮从此前约 31 个降到约 22 个，空状态主行动更明确。
- 仍保持私人自用边界：没有发布、没有推送远端、没有改后端 API。

#### Verification
- `cd frontend; npm test -- TaskLauncher.test.ts LeftTree.test.ts RightContext.test.ts` - PASS，3 个测试文件、16 个用例通过。
- `cd frontend; npm run lint` - PASS。
- `cd frontend; npm run build:embed` - PASS。
- `cd frontend; npm run smoke:daily-workflow` - PASS。
- `cd frontend; npm run smoke:run-details` - PASS。
- `cd frontend; npm run smoke:left-tree` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` - PASS。
- 桌面与移动视口截图检查 - PASS，无横向滚动、无明显重叠。

#### Secret handling
- 本轮只处理前端组件、样式、翻译和中文方案文档；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - 长期打磨 5/5 测试进一步分层

#### Completed
- 新增只读脚本 `scripts/test-impact-plan.ps1`，根据 staged、unstaged 和 untracked 文件输出影响面、日常门禁、推荐 smoke 和完整门禁。
- 影响计划会识别 Go、前端、脚本和文档改动；前端组件有同名测试时优先给出 targeted Vitest，否则回退到全量 `npm test`。
- 新增 `docs/PERSONAL_TESTING_TIERS.md`，把影响计划、日常门禁、阶段性门禁和完整门禁的使用边界沉淀为中文文档。
- `docs/INDEX.md` 已加入个人测试分层入口，日常维护时不用在历史文档里翻找。

#### Current position
- 长期打磨 5 项已全部完成：前端主路径精简、本地长期数据治理、真实使用路径 smoke、错误恢复计划、测试分层入口均已落地。
- 当前仍保持私人自用边界：未发布、未推送远端、未创建公开 PR。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` - PASS。

#### Secret handling
- 本轮只新增本地验证规划脚本和中文维护文档；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。
