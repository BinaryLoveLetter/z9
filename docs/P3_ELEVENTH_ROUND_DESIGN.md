# P3 第十一轮执行设计

## 目标

P3 第九轮和第十轮已经用真实浏览器验证了 Run Details、audit export 和 LeftTree 会话行结构，但关键 browser smoke 仍依赖临时 Playwright 脚本和文档步骤。第十一轮选择 **前端 smoke 自动化沉淀** 方向。

本轮不新增业务功能，不连接真实 provider，不执行远端写入，也不把 browser smoke 直接升格为默认 release 阻断门禁。目标是把第九、十轮已经跑通的脱敏 fixture、页面操作和断言固化为仓库内可复跑入口，降低后续 UI 回归成本。

## 当前依据

- `frontend/scripts` 当前只有 `sync-embed.mjs`，没有长期 browser smoke 脚本。
- 第九轮 `PV03-P3-20A` 和第十轮 `PV03-P3-21A/B` 已证明本地 Vite + Playwright + `/api/*` 拦截 fixture 可以稳定验证 Events / Run Details / LeftTree。
- 现有 `frontend/package.json` 没有 `test:e2e` 或 `smoke` 脚本，后续复跑仍需要从文档复制临时脚本，容易遗漏断言或敏感边界。

## 执行原则

1. 复用现有页面入口：只覆盖 LeftTree、Events / Run Details 和 audit export 已有入口，不新增平行 UI。
2. 先脚本化，不门禁化：第一版只提供可手动运行的 `npm` 脚本；是否进入 release checklist 后续再单独评估。
3. local-only：默认只连接 `127.0.0.1` 的本地 Vite 服务，所有 `/api/*` 响应来自脱敏 fixture。
4. secret-free：fixture、脚本、日志和文档不记录真实 API key、token、cookie、Bearer value、环境变量值、完整命令输出或完整 diff。
5. 最小依赖：优先使用 `npx --yes --package playwright` 或项目现有依赖模式，避免一次性引入完整测试框架和大量配置。

## PV03-P3-22 前端 smoke 自动化沉淀

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-22A | smoke fixture and runner skeleton | 已完成。`frontend/scripts/smoke-runner.mjs` 可自启本地 Vite、拦截 `/api/*` 脱敏 fixture、打开页面并点击 smoke 会话 | `npm run build`；`npm run smoke:ui` |
| PV03-P3-22B | Run Details browser smoke script | 已完成。`npm run smoke:run-details` 会复用 22A runner，打开 Events 并断言交付摘要、阻断原因分组和关键 blocked 文本可见 | `npm run smoke:run-details` |
| PV03-P3-22C | LeftTree browser smoke script | 已完成。`npm run smoke:left-tree` 会断言会话主按钮、归档按钮、删除按钮可定位，且页面不存在 `button button` 嵌套 | `npm run smoke:left-tree` |
| PV03-P3-22D | docs and progress closeout | 已完成。脚本入口、临时端口、脱敏边界、已知限制和 release checklist 建议已记录 | `git diff --check` |

## 暂不做

- 不把 Playwright 加入长期前端依赖，除非脚本运行证明必须固定版本。
- 不接入真实后端 Web 服务、不调用真实模型、不读取真实会话数据库。
- 不把 smoke 脚本默认挂到 `npm run build`、`npm run lint` 或 release checklist。
- 不扩大 audit export 下载测试范围；HTTP 下载路径已有 Go 测试覆盖，本轮只沉淀浏览器 UI smoke。
- 不重设计 `Sidebar.tsx` 或其它旧侧栏路径，除非 smoke 证明当前运行路径仍引用它。

## 推荐执行顺序

1. `PV03-P3-22A`：已完成，runner skeleton 和 fixture 已沉淀到 `frontend/scripts`。
2. `PV03-P3-22B`：已完成，Run Details 交付摘要和阻断原因分组断言已固化。
3. `PV03-P3-22C`：已完成，LeftTree 独立结构回归已固化。
4. `PV03-P3-22D`：已完成，计划、进度和索引已收口。

## 第一轮建议切片

第十一轮 `PV03-P3-22A-D` 已全部完成。`npm run smoke:ui` 覆盖基础 fixture runner，`npm run smoke:run-details` 覆盖 Run Details 关键文本，`npm run smoke:left-tree` 覆盖 LeftTree 会话行按钮结构；这些入口当前作为手动复跑 smoke 保留，暂不接入默认 release checklist。

## 整轮复跑入口

1. 前端构建门禁：在 `frontend/` 下运行 `npm run build`。
2. 基础 fixture smoke：在 `frontend/` 下运行 `npm run smoke:ui`。
3. Run Details smoke：在 `frontend/` 下运行 `npm run smoke:run-details`。
4. LeftTree smoke：在 `frontend/` 下运行 `npm run smoke:left-tree`。
5. 文档/提交前检查：运行 `git diff --check`，并对 diff 或 staged diff 执行敏感信息扫描，确认没有真实 API key、token、cookie、Bearer value、private value、环境变量值、完整命令输出或完整 diff。

## release checklist 建议

第十一轮 smoke 入口暂不接入默认 release checklist。原因是它们会启动真实浏览器并依赖 Playwright 浏览器环境，适合作为 UI 回归或发布前增强 smoke 手动运行；后续如果要纳入 release checklist，应先增加明确的可选开关、超时上限、失败归因和浏览器依赖提示，避免把轻量发布门禁变成环境敏感门禁。

## 22C 复跑记录

- 入口：在 `frontend/` 下运行 `npm run smoke:left-tree`。
- 脚本：`frontend/scripts/smoke-runner.mjs left-tree`。
- 操作路径：脚本点击 `P3-22A Smoke Fixture` 会话后，在同一会话行中定位会话主按钮、`归档` 按钮和 `删除会话` 按钮。
- 断言：确认页面不存在 `button button` 嵌套，且 `console.error` / `pageerror` 为空。
- 可访问性补充：`LeftTree` 归档和删除 icon button 新增 `aria-label` / `title`，便于浏览器 smoke 和辅助技术定位。

## 22B 复跑记录

- 入口：在 `frontend/` 下运行 `npm run smoke:run-details`。
- 脚本：`frontend/scripts/smoke-runner.mjs run-details`。
- 操作路径：脚本点击 `P3-22A Smoke Fixture` 会话后，打开左侧工具分组，再进入 `事件`，等待 Run Details 展示。
- 断言：确认 `交付摘要`、`阻断原因`、`validation failed`、`timeline, diff_summary`、`runner_execution_not_enabled`、`missing_provider`、`timeout`、`legacy_harness` 和 `unavailable` 可见，且 `console.error` / `pageerror` 为空。
- 数据边界：继续使用 22A 的本地脱敏 session/events/settings/workspace fixture，不连接真实 provider，不读取真实会话数据库，不执行远端写入。

## 22A 复跑记录

- 入口：在 `frontend/` 下运行 `npm run smoke:ui`。
- 脚本：`frontend/scripts/smoke-runner.mjs skeleton`。
- 服务：脚本直接用当前 Node 启动 `node_modules/vite/bin/vite.js --host 127.0.0.1 --port 5177`，结束后清理自身启动的 Vite 进程树。
- 临时数据：Playwright 拦截 `/api/status`、`/api/settings`、`/api/sessions`、`/api/session`、`/api/session/events`、`/api/triggers/history`、`/api/workspace/tree` 和 `/api/audit/export`，全部返回脱敏 fixture。
- 断言：页面加载后点击 `P3-22A Smoke Fixture` 会话，确认会话标题和 `smoke final report` 可见，且 `console.error` / `pageerror` 为空。
- 依赖：前端 devDependency 固定 `playwright@1.60.0`，只用于本地 smoke 脚本，不进入运行时代码。
