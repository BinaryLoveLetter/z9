# 项目上下文摘要

- 技术栈：Go 1.26 后端，React 19 + Vite 8 + TypeScript 前端，SQLite 本地存储，Playwright 用于浏览器 smoke。
- 主要入口：后端 CLI 在 `cmd/alaric`；`internal/app` 是组合根、Web/CLI entry adapter 和 HTTP/Web shell；核心能力优先落在顶层 `internal/*` Module，例如 `harness`、`runner`、`agent`、`acp`、`provider`、`tools`、`db`、`release`。
- 架构约束：`internal/architecture/boundary_test.go` 守住核心 Module 不反向依赖 `internal/app`；新增能力优先沉到顶层 Module，`internal/app` 主要保留 request/response、routing 和 adapter glue。
- 本地启动：优先使用 `.\scripts\dev-web.ps1 -CheckOnly` 做启动前检查，需要启动时使用 `.\scripts\dev-web.ps1`。
- 提交前守门：优先使用 `.\scripts\pre-commit-local.ps1`，它会做空白检查、敏感扫描，先提示只读影响计划，再按变更类型选择最小验证。
- 常用后端验证：Go 变更优先跑相关包的 `go test -count=1 ./internal/...`；跨模块改动再扩大到 `go test -count=1 ./...`。
- 常用前端验证：前端源码变更优先跑 `npm run lint`、`npm test` 和必要的 `npm run build`；Run Details 相关改动优先补 `npm run smoke:run-details`。
- 风险边界：不要提交真实 API key、token、cookie、Bearer value、密码或 private value；文档除专业术语外保持中文。
- 当前优化主线：架构收口，`internal/acp` 已从巨型 `server.go` 拆出 `protocol.go`、`session_state.go`、承载 wire type / update emitter / sanitizer 的 `updates.go`、承载 permission request / permission wire / fail-closed 规则的 `permission_gate.go` 和承载 audit / confirmation 的 `audit_confirmation.go`；测试层已开始按同样边界拆出 `updates_test.go`、`permission_gate_test.go`、`audit_confirmation_test.go`、`readiness_test.go`、`runner_dry_run_test.go`、`prompt_runner_activation_test.go`、`prompt_runner_activation_readiness_test.go`、`prompt_runner_noop_bridge_test.go`、`prompt_runner_activation_control_test.go`、`prompt_runner_adapter_quarantine_test.go`、`prompt_turn_quarantine_test.go`、`prompt_turn_lifecycle_test.go`、`prompt_turn_run_registry_test.go`、`prompt_turn_run_registry_retention_test.go`、`prompt_turn_run_registry_retention_purge_test.go`、`prompt_turn_run_registry_retention_purge_audit_export_test.go`、`prompt_turn_run_registry_retention_purge_audit_export_archive_test.go` 和 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_test.go`，后续继续拆 prompt turn run registry retention purge audit export archive publish review finalize approval review final、final follow-up 和 final follow-up continuation 长链路测试或辅助逻辑。
