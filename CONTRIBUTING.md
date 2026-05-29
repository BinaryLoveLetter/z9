# Contributing to Alaric

感谢你对 Alaric 的关注。以下是参与开发的基本流程。

## 开发环境

- Go 1.26+
- Node.js 20+
- Git

## 构建

```bash
# 安装前端依赖并构建
cd frontend
npm ci
npm run build:embed
cd ..

# 构建二进制
go build -o alaric ./cmd/alaric

# Windows 快捷方式
.\scripts\build.bat
```

`npm run build:embed` 会将前端产物同步到 `internal/app/dist/` 供 Go `go:embed` 使用。

## 运行

```bash
# Web UI（默认 http://127.0.0.1:9876）
./alaric --web

# TUI 终端界面
./alaric

# 单次执行
./alaric --run "你的任务描述"
```

## 测试

```bash
# Go 测试（快速）
go test -short -count=1 ./...

# Go 测试（完整）
go test -count=1 ./...

# 前端 lint
cd frontend && npm run lint

# 前端 smoke 测试
npm run smoke:acceptance

# 综合回归
.\scripts\regression-preflight.ps1
```

## 代码规范

- Go: `go vet ./...` 必须通过，`gofmt` 格式化
- 前端: `npm run lint` 必须通过
- 不提交 API key、token、密码等敏感信息

## Commit 规范

使用 [Conventional Commits](https://www.conventionalcommits.org/) 格式：

```
feat: add new feature
fix: resolve bug
test: add or update tests
docs: update documentation
refactor: restructure code
```

Subject 不超过 50 字符，必要时加 body 说明原因。

## PR 流程

1. 从 `master` 创建分支
2. 确保 `go test ./...` 和 `npm run lint` 通过
3. 提交 PR，描述改动内容和原因
4. CI 通过后可合并

## 安全

- API key 只通过环境变量配置，不写入代码、配置文件或文档
- 示例文档只使用占位值
- 发现安全问题请私下报告，不要在公开 issue 中讨论
