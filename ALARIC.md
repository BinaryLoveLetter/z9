# ALARIC.md

本项目使用 Alaric AI 编程智能体。此文件会被自动读取并注入到 system prompt 中。

## 语言偏好

- 用简体中文回答
- 技术术语保留英文

## 代码风格

- Go: 遵循官方代码规范，使用 gofmt
- TypeScript/React: 使用函数组件 + Hooks
- 提交信息: Conventional Commits (feat/fix/docs/refactor/test)

## 项目规则

- 所有改动需通过 `go test ./...` 和 `npm run build`
- 禁止提交 API Key、token、密码等敏感信息
- 新功能需补充测试

## 记忆

重要发现和惯例会自动记录到 MEMORY.md。
