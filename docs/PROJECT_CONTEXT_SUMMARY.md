# 项目上下文摘要

- 技术栈：Go 1.26 后端，React 19 + Vite 8 + TypeScript 前端，SQLite 本地存储，Playwright 用于浏览器 smoke。
- 主要入口：后端 CLI 在 `cmd/alaric`；`internal/app` 是组合根、Web/CLI entry adapter 和 HTTP/Web shell；核心能力优先落在顶层 `internal/*` Module，例如 `harness`、`runner`、`agent`、`acp`、`provider`、`tools`、`db`、`release`。
- 架构约束：`internal/architecture/boundary_test.go` 守住核心 Module 不反向依赖 `internal/app`；新增能力优先沉到顶层 Module，`internal/app` 主要保留 request/response、routing 和 adapter glue。
- 本地启动：优先使用 `.\scripts\dev-web.ps1 -CheckOnly` 做启动前检查，需要启动时使用 `.\scripts\dev-web.ps1`。
- 提交前守门：优先使用 `.\scripts\pre-commit-local.ps1`，它会做空白检查、敏感扫描，先提示只读影响计划，再按变更类型选择最小验证。
- 常用后端验证：Go 变更优先跑相关包的 `go test -count=1 ./internal/...`；跨 Module 改动再扩大到 `go test -count=1 ./...`。
- 常用前端验证：前端源码变更优先跑 `npm run lint`、`npm test` 和必要的 `npm run build`；Run Details 相关改动优先补 `npm run smoke:run-details`。
- 风险边界：不要提交真实 API key、token、cookie、Bearer value、密码或 private value；文档除专业术语外保持中文。
- 当前架构位置：ACP 非执行门禁冻结在 ACP-67；停止新增同形 gate、超长类型名和机械分面，不再以继续拆出下一层文件作为进度。
- ACP 安全边界：真实 model/tool runner 与远程 endpoint 默认关闭；保持 no-upload、no remote write、本地 permission 优先和 fail-closed，任何真实激活都必须单独设计并验证。
- 当前收口主线：优先修复任务运行与历史证据的真实性，削减巨型文件和重复文档；只有能提升 Depth、Leverage 与 Locality 的 Module 调整才进入实现。
- 产品能力边界：网页、账号和内容分析属于通用智能体能力；抖音账号分析只是一个验收场景，不建设为独立项目模块。
