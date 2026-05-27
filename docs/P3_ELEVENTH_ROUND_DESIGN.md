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
| PV03-P3-22A | smoke fixture and runner skeleton | 在 `frontend/scripts` 下新增可复用 smoke runner，集中提供脱敏 sessions、events、settings、workspace tree 等 fixture，并能打开本地 Vite 页面 | `npm run build`；手动运行 smoke runner |
| PV03-P3-22B | Run Details browser smoke script | 把第九/十轮 Run Details 关键断言固化为脚本：会话可点击、Events 可打开、交付摘要和阻断原因分组可见、`console.error` / `pageerror` 为空 | `npm run smoke:run-details` |
| PV03-P3-22C | LeftTree browser smoke script | 把第十轮 LeftTree 结构回归固化为脚本：会话主按钮、归档按钮、删除按钮保持可定位，且不再出现 button 嵌套 console error | `npm run smoke:left-tree` |
| PV03-P3-22D | docs and progress closeout | 记录脚本入口、临时端口、脱敏边界、已知限制和是否建议进入 release checklist | `git diff --check` |

## 暂不做

- 不把 Playwright 加入长期前端依赖，除非脚本运行证明必须固定版本。
- 不接入真实后端 Web 服务、不调用真实模型、不读取真实会话数据库。
- 不把 smoke 脚本默认挂到 `npm run build`、`npm run lint` 或 release checklist。
- 不扩大 audit export 下载测试范围；HTTP 下载路径已有 Go 测试覆盖，本轮只沉淀浏览器 UI smoke。
- 不重设计 `Sidebar.tsx` 或其它旧侧栏路径，除非 smoke 证明当前运行路径仍引用它。

## 推荐执行顺序

1. `PV03-P3-22A`：先沉淀 runner skeleton 和 fixture，避免每个 smoke 脚本重复拦截 `/api/*`。
2. `PV03-P3-22B`：再固化 Run Details 断言，这是第九、十轮复跑价值最高的路径。
3. `PV03-P3-22C`：补 LeftTree 独立结构回归，防止嵌套 button 类问题反复污染 console。
4. `PV03-P3-22D`：最后更新计划、进度和复跑说明。

## 第一轮建议切片

下一步做 `PV03-P3-22A smoke fixture and runner skeleton`。这一切片只新增仓库内脚本入口和脱敏 fixture，不改变产品行为；完成后再用 22B/22C 分别把已有临时 smoke 迁进去。
