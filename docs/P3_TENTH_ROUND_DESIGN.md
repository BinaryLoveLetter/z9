# P3 第十轮执行设计

## 目标

P3 第九轮完成了 Run Details / audit export 的真实浏览器和 HTTP smoke，但在 20A browser smoke 中发现一个独立的前端结构问题：`LeftTree` 会话列表的整行按钮内部又嵌套了归档和删除按钮，React 在控制台提示 `button` 不能嵌套 `button`。

第十轮选择 **LeftTree 会话行结构修复与 smoke 回归**。本轮不新增业务功能，不改会话 API，不改归档/删除语义，只修复无效 HTML 结构，并用前端构建和本地浏览器 smoke 验证第九轮发现的问题消失。

## 当前依据

- `frontend/src/components/layout/LeftTree.tsx` 中会话行外层是 `<button>`，内部 hover 操作区也包含 `<button>`。
- 第九轮 20A Playwright smoke 可以稳定触发 React console error：`button` 不能作为 `button` 的后代。
- 该问题不影响 20A 阻断原因分组结论，但会污染真实浏览器 smoke 和后续 UI 回归信号。

## 执行原则

1. 最小改动：只调整 `LeftTree` 会话行 DOM 结构和必要样式，不重排导航信息架构。
2. 行为保持：点击会话仍切换当前 session；归档和删除按钮仍阻止事件冒泡并保持原动作。
3. 可访问性：会话主操作仍使用原生 button，归档/删除也保留原生 button，不使用不可访问的 div 点击替代。
4. smoke-only：浏览器回归只使用本地脱敏 fixture，不连接真实 provider，不执行远端写入。
5. secret-free：测试 fixture、日志和文档不记录真实 API key、token、cookie、Bearer value、环境变量值或 private value。

## PV03-P3-21 LeftTree nested button cleanup

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-21A | LeftTree session row button structure | 已完成。会话行不再产生 button 嵌套 button；点击会话、归档和删除入口行为保持 | `npm run build`；浏览器 smoke 检查 console |
| PV03-P3-21B | Run Details smoke regression | 已完成。复跑第九轮 20A 的本地 browser smoke，确认 Run Details 分组仍可见，且不再出现 button 嵌套 console error | Playwright 本地 browser smoke |
| PV03-P3-21C | docs and progress closeout | 已完成。第十轮修复范围、验证命令、已知限制和下一步建议已记录 | `git diff --check` |

## 暂不做

- 不重设计 LeftTree 分组、宽度、视觉密度或会话搜索。
- 不改 `Sidebar.tsx` 或其它旧侧栏实现，除非验证证明同一问题仍在当前运行路径出现。
- 不新增自动化测试框架或长期 smoke runner。
- 不触碰真实账号、真实 provider、真实远端仓库写入或部署流程。

## 推荐执行顺序

1. `PV03-P3-21A`：已完成，真实 console error 的 DOM 结构已修复。
2. `PV03-P3-21B`：已完成，第九轮 browser smoke 回归通过。
3. `PV03-P3-21C`：已完成，计划、进度和索引已收口。

## 第一轮建议切片

第十轮 `PV03-P3-21A-C` 已全部完成。`PV03-P3-21A` 已把会话行外层从 button 调整为普通容器，保留会话主 button、归档 button 和删除 button 为兄弟节点；`PV03-P3-21B` 已复跑第九轮 Run Details browser smoke，确认分组仍可见且 `console-errors=[]`；`PV03-P3-21C` 已把修复范围、验证命令和已知限制收口到本文档和 `DEV_PROGRESS.md`。

## 整轮复跑入口

1. 前端构建：在 `frontend/` 下运行 `npm run build`。
2. LeftTree console smoke：启动 `npm run dev -- --host 127.0.0.1 --port 5177`，使用 Playwright 拦截本地 `/api/*`，点击脱敏 session fixture，确认 `console.error` 和 `pageerror` 为空。
3. Run Details 回归 smoke：复跑第九轮 20A browser smoke，确认交付摘要、阻断原因分组、validation/evidence/runner/cloud/handshake 关键文本仍可见，且不再出现 button 嵌套 console error。
4. 文档/提交前检查：运行 `git diff --check`，并对 diff 或 staged diff 执行敏感信息扫描，确认没有真实 API key、token、cookie、Bearer value、private value、环境变量值、完整命令输出或完整 diff。
5. 已知限制：本轮只处理当前运行路径中的 `LeftTree` 会话行结构；未重设计旧 `Sidebar.tsx`，也未新增长期 smoke runner。

## 21B 复跑记录

- 服务：在 `frontend/` 下运行 `npm run dev -- --host 127.0.0.1 --port 5177`。
- 浏览器：使用 Playwright 打开 `http://127.0.0.1:5177/`。
- 临时数据：拦截 `/api/sessions`、`/api/session/events`、`/api/session`、`/api/triggers/history`、`/api/settings`、`/api/workspace/tree` 等本地请求；只返回脱敏 fixture，不连接真实 provider。
- 操作路径：点击 `P3-21B Run Details smoke` 会话，进入左侧工具区的 Events/事件入口，等待 Run Details 展示 `smoke final report`。
- 断言：检查 `smoke final report`、`阻断原因`、`validation failed`、`timeline, diff_summary`、`runner_execution_not_enabled`、`missing_provider`、`timeout` 等文本可见；检查页面正文不包含常见敏感模式；检查 `console.error` 和 `pageerror` 为空。

## 21A 复跑记录

- 构建：在 `frontend/` 下运行 `npm run build`。
- 浏览器：启动 `npm run dev -- --host 127.0.0.1 --port 5177`，用 Playwright 打开 `http://127.0.0.1:5177/`。
- 临时数据：拦截 `/api/sessions` 返回一个本地 smoke 会话，拦截 `/api/session`、`/api/settings`、`/api/workspace/tree` 等本地请求，全部使用脱敏 fixture。
- 断言：点击 `P3-21A LeftTree smoke` 会话成功；浏览器 `console.error` 和 `pageerror` 为空，不再出现 button 嵌套 button 的 React 提示。
