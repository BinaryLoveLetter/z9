# 遗留任务

## 企业化修复（已完成）

- [x] Web 默认绑定 127.0.0.1:9876
- [x] API Token 空时 localhost 放行
- [x] GitHub Webhook HMAC-SHA256 签名校验
- [x] HTTP Server 超时配置
- [x] `.gitignore` 覆盖 `.alaric.toml`/`.z9.toml`/`.claude/`
- [x] `.z9.toml` 已 git rm --cached
- [x] CI/CD workflow (go 1.26)
- [x] Shutdown 停止 automation cron loop
- [x] OnModelSwitch + OnProviderSwitch 接线
- [x] /config permission_mode 写操作
- [x] Goal Scheduler 重启恢复（stuck active → pause → Tick）
- [x] EnvironmentTab/VaultTab API 字段对齐

---

## 真正遗留

| # | 任务 | 说明 |
|---|------|------|
| 1 | Model Effort 后端传参 | 需将 effort 传给模型 API |
| 2 | i18n 逐组件替换 | 翻译文件已就绪 (90+ key) |
| 3 | 快捷键自定义面板 | 键位映射表 + 冲突检测 |
| 4 | Agent Review 二进制/大文件 | worktree diff 跳过 binary/>500KB |
| 5 | React 编辑器并发冲突保护 | base_hash 已传，无用户提示 |
| 6 | 前端 lint warning 清 0 | 当前 2 warnings，均为 React effect 同步 setState 规则提示 |
| 7 | 发布脚本用 npm ci | build.bat/sh 仍用 npm install |
