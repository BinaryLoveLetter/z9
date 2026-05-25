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
| 1 | i18n 逐组件替换 | 翻译文件已就绪 (90+ key) |
| 2 | 快捷键自定义面板 | 键位映射表 + 冲突检测 |

## 近期已收口

- [x] Model Effort 后端传参：`default/review/edit` effort 已按默认、planner、executor 路由注入，支持模型传参，不支持模型降级。
- [x] Agent Review 二进制/大文件：worktree diff 预览和采纳前均会拦截 binary/>500KB/疑似敏感文件。
- [x] React 编辑器并发冲突保护：保存携带 `base_hash`，`409 Conflict` 时前端给出刷新或保留内容的选择。
- [x] 前端 lint warning 清零：2 个 `react-hooks/set-state-in-effect` warning 已修复，`npm run lint` 无 warning。
- [x] 发布脚本可复现依赖安装：`scripts/build.bat` 和 `scripts/build.sh` 均使用 `npm ci`，且不再隐藏依赖安装错误输出。
- [x] 视觉能力降级闭环：native 图片模型保留原图输入；文本模型上传图片会转换为 adapter/fallback 文本观察，无真实视觉模型时明确提示低置信降级。
- [x] RC-P1-08 真实长任务验收：真实 DeepSeek Web smoke 已完成多步 Go 项目修改，事件、权限、session replay、最终报告和外部 `go test ./...` 均通过；非 Git 工作区 release 校验会跳过 Git diff/secret scan，而不是误判失败。
- [ ] RC-P1-07 桌面能力验收：待多轮产品迭代稳定后再恢复，重点复核 Desktop 状态、审批、安全边界、不可用提示和审计记录。
