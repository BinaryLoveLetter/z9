# 遗留任务执行计划

## 已完成（Codex 对齐 Phase A-E）

### Phase A：Agent Worktree 隔离
- [x] `internal/worktree/` git worktree 管理（Create/Remove/Diff/DiffFiles/List/GC）
- [x] Orchestrator.Spawn/SpawnSync 集成：每个 Agent 创建独立 worktree
- [x] Harness WithWorkingDir 选项：激活 git stash 事务 + 记忆文件
- [x] worktree diff 汇总写入 Artifact summary
- [x] DiffFiles 包含 untracked 新文件（跳过 binary/大文件）
- [x] 10 个测试

### Phase B：Run Artifact
- [x] `internal/agent/artifact.go`：RunArtifact 14 字段结构体
- [x] Agent 完成后自动构建 Artifact → 写入 Session Event
- [x] GET /api/agent/artifact + 前端卡片展示

### Phase C：Review & Apply
- [x] GET /api/review/diff + POST /api/review/apply + POST /api/review/discard
- [x] Review 弹窗：文件列表 + 并排 diff + 采纳/放弃
- [x] Apply 自动 git apply + stage + worktree 清理

### Phase D：Git/PR 工作流
- [x] `internal/git/ops.go`：Branch/Stage/Commit/Push/CreatePR
- [x] `internal/git/secret_scan.go`：提交前安全扫描
- [x] POST /api/git/branch + /api/git/commit + /api/git/pr
- [x] 前端 "Create PR" 按钮
- [x] 12 个测试

### Phase E：Automations
- [x] `internal/automation/`：JSON Store + Cron 匹配 + 后台循环 + 入队去重
- [x] Automation Goal 绑定 session
- [x] POST /api/hooks/github Webhook
- [x] 前端 AutomationTab：预设/新建/启停/编辑/删除
- [x] 10 个测试

### 全链路修复
- [x] handleSettings 双重 Lock 死锁
- [x] Memory 系统闭环（/status.memories + update/delete/去重）
- [x] SSE 事件字段统一 evt["type"]→evt["event"]
- [x] 会话切换加载历史消息（ChatView useEffect + /api/session?id=）
- [x] 历史消息恢复结构化字段（toolName/toolInput/isError）
- [x] session_id 回写（/start + /agent/run 响应 → sessionStore）
- [x] Changes 面板 source=all 合并三源
- [x] Git kind M/A/D→modified/added/deleted
- [x] 流式消息 delta/done 正确追加到 streaming assistant
- [x] Workspace 保存 base_hash 可选 + hash 更新闭环
- [x] Cost/Health/Runtime 面板 session_id 守卫
- [x] Approval mode 接入 PermissionEngine.SetMode
- [x] AchievementNotification 条件 Hook 修复
- [x] Terminal WebSocket sync.Mutex + localhost Origin
- [x] Automation 编辑保留 enabled/budget 状态
- [x] Memory 删除 importance 99 排在正常条目前
- [x] 前端 baseline：tsconfig 宽松 + SettingsState 补齐 + ESLint 调整
- [x] 新增 VaultTab + EnvironmentTab 导航入口
- [x] embed dist 多次同步

---

## 真正遗留

| # | 任务 | 说明 |
|---|------|------|
| 1 | Model Effort 后端传参 | 需将 effort 传给模型 API |
| 2 | i18n 逐组件替换 | 翻译文件已就绪 (90+ key) |
| 3 | 快捷键自定义面板 | 键位映射表 + 冲突检测 |
| 4 | Agent Review 二进制/大文件 | worktree diff 跳过 binary/>500KB，代码 diff 安全但资产交付不完整 |
| 5 | Chronicle 生成无上下文时仍返回 ok | 刷新后无活跃内存消息时不写入但返回成功 |
| 6 | React 编辑器无并发冲突保护 | base_hash 已传但依赖后端对比，无用户提示 |
| 7 | 自动化前端缺 budget 编辑字段 | 编辑模式下没有 goal_budget 输入框 |
