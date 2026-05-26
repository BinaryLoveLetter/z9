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
| 1 | i18n 深层面板逐组件替换 | 已完成：高频入口、运行观测、Changes、Events、Release、Memory、MCP、Automation、Environment、Agents、终端、工作区、共享提示、侧边栏、Cost、Snippets、Transcript、Vault、Digest、Health 均已接入语言切换 |
| 2 | 快捷键自定义面板 | 已完成：键位映射表、录制、冲突检测、配置持久化、帮助面板和可见快捷键提示联动 |

## 近期已收口

- [x] Model Effort 后端传参：`default/review/edit` effort 已按默认、planner、executor 路由注入，支持模型传参，不支持模型降级。
- [x] Agent Review 二进制/大文件：worktree diff 预览和采纳前均会拦截 binary/>500KB/疑似敏感文件。
- [x] React 编辑器并发冲突保护：保存携带 `base_hash`，`409 Conflict` 时前端给出刷新或保留内容的选择。
- [x] 前端 lint warning 清零：2 个 `react-hooks/set-state-in-effect` warning 已修复，`npm run lint` 无 warning。
- [x] 发布脚本可复现依赖安装：`scripts/build.bat` 和 `scripts/build.sh` 均使用 `npm ci`，且不再隐藏依赖安装错误输出。
- [x] 视觉能力降级闭环：native 图片模型保留原图输入；文本模型上传图片会转换为 adapter/fallback 文本观察，无真实视觉模型时明确提示低置信降级。
- [x] RC-P1-08 真实长任务验收：真实 DeepSeek Web smoke 已完成多步 Go 项目修改，事件、权限、session replay、最终报告和外部 `go test ./...` 均通过；非 Git 工作区 release 校验会跳过 Git diff/secret scan，而不是误判失败。
- [x] RC-P1-07 桌面能力基础验收：Desktop 状态、审批、安全边界、不可用提示、审计记录和真实 Windows 只读 smoke 已收口；剩余仅为发布前人工演示留档，不再作为基础闭环待办。
- [x] 桌面发布前验收留档：`docs/DESKTOP_RELEASE_PREFLIGHT.md` 已记录真实只读 smoke、工具级审批/动作链路、敏感目标拒绝、隐私截图不落盘和现场演示边界；发布前不再有桌面阻塞项。
- [x] 阶段四任务可视化增强：Run Details、最终报告、验证结果、文件摘要和 Changes 边界已完成本周期收口；完整 run-scoped diff 持久化保留为后续可选增强。
- [x] 阶段六项目接入 smoke / 发布包验收：项目接入 smoke、环境 profile 和 release package smoke 已形成第一版可重复流程。
- [x] i18n 高频入口第一批：Header、TaskLauncher、LeftTree、CommandCenter、KeyboardHelp 和 SettingsPanel 接入 `useTranslation`，设置面板新增中英文切换入口。
- [x] i18n 深层面板第二批：RuntimeTab、DesktopStatus、VisionStatus 和 GoalTab 接入翻译 key，Vision 默认分析 prompt 支持语言切换且不覆盖用户手改内容。
- [x] i18n 深层面板第三批：Changes、Events、Release 证据与发布面板接入翻译 key，状态、文件类型、风险提示、发布检查下一步建议支持语言切换。
- [x] i18n 深层面板第四批：Memory、MCP、Automation、Environment 面板接入翻译 key，分类、模板、运行次数、profile 计数和空状态支持语言切换。
- [x] i18n 深层面板第五批：Agents、终端、工作区搜索和编辑器 Tab 关闭链路接入翻译 key，Agent 审查、GitHub 写入确认、PR 评论任务、终端重连和未保存关闭确认支持语言切换。
- [x] i18n 深层面板第六批：共享 API 错误、Workspace 保存冲突、Keyboard 复制 toast、Sidebar 和 RightPanel 空状态接入翻译 key。
- [x] i18n 深层面板第七批：Cost、Snippets、Transcript、Vault 旧面板接入翻译 key，成本统计、代码片段、会话记录和凭证概览支持语言切换。
- [x] i18n 深层面板第八批：Digest、Health 复杂旧面板接入翻译 key，工作报告生成/导出和健康评分/下一步建议支持语言切换。

- [x] 快捷键自定义面板：设置面板支持录制/重置快捷键，冲突检测覆盖可配置与固定快捷键，配置持久化并联动全局快捷键、帮助弹窗和可见提示。
