# CLAUDE.md — 项目指令

## 语言

- 全程用简体中文回答，包括思考过程、工具调用描述、commit message
- 技术术语保留英文（goroutine、context、atomic.Value 等）

## 工作方式

- **边做边提交** — 每完成一个逻辑单元立即 commit，不攒到最后
- **不弄坏已有功能** — 每次改动后必须跑回归验证再提交：
  - `go test -short -count=1 ./...` — 全量 Go 测试
  - `npm run build` — 前端构建
  - `npm run lint` — 前端 lint 0 error
- **不用询问直接执行** — 用户批准方向后直接执行，不要停下来问"要继续吗"
- **完成后列出待办** — 每阶段结束主动列出已完成 + 未完成事项

## 产品目标

对标 Claude Code、Codex、OpenCode、Hermes，优先做"竞品有但我们没有"的核心能力。
用户独自开发，不需要为外部贡献者优化流程。

## 代码风格

- Go: 官方规范，gofmt
- TypeScript/React: 函数组件 + Hooks
- 提交信息: Conventional Commits（feat/fix/docs/refactor/test）
- 禁止提交 API Key、token、密码等敏感信息
- 新功能需补充测试

## 项目结构

- `cmd/alaric/` — 入口
- `internal/` — Go 后端（harness、tools、provider、config、db 等）
- `frontend/` — React + Vite 前端
- `internal/app/` — Web 服务器和 SSE 流
- `internal/agent/` — 多 agent 并行执行
