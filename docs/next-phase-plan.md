# Z9 下一阶段任务计划

> 目标：从"骨架完整"推进到"能跑真实任务"。不堆新模块，深挖现有能力。

---

## Phase 8: v0.3-alpha — 真实任务可用（预计 3-5 天）

### 8.1 上下文压缩升级

当前 `harness.go` 的压缩是基础实现（简单截断+摘要）。Claude Code 的核心竞争力之一是精细的上下文管理。

**任务：**
- [ ] 实现分层压缩策略：system prompt 永远保留，工具结果优先压缩，用户消息优先保留
- [ ] 工具结果压缩：长输出截断 + 保留关键行（错误行、文件路径、行号）
- [ ] 添加 `--verbose` 模式，显示每轮 token 消耗
- [ ] 压缩阈值可配置（`.alaric.toml` 的 `[compaction]` 段）

**涉及文件：** `internal/harness/harness.go`

### 8.2 端到端自修验证

拿 Z9 项目自身做一次完整的多 Agent 编排运行，验证 coordinator→worker→reviewer 链路。

**任务：**
- [ ] 启动 Z9，用 `POST /api/agent/run` 提交真实任务（如"修复 harness_test.go 中 TestCompaction 的 flaky 问题"）
- [ ] 验证 coordinator 能正确拆解任务
- [ ] 验证 worker 能执行 read/bash/grep/edit 工具
- [ ] 验证 reviewer 能给出有意义的审查结论
- [ ] 修复过程中发现的所有 bug
- [ ] 记录真实运行的 event log，补充到测试用例中

**验证标准：** 多 Agent 编排能完成一个真实的代码修改任务（即使不完美，流程要跑通）

### 8.3 Git 工作流集成

Codex 的核心卖点：自动分析 diff、生成 commit message、创建 PR。

**任务：**
- [ ] 新增 `/commit` 命令：自动分析当前 diff，生成中文 commit message
- [ ] 新增 `/pr` 命令：生成 PR 标题和描述（基于当前分支的 diff 和 commit 历史）
- [ ] Web Workspace 面板增加"变更摘要"卡片，展示 staged/unstaged 统计
- [ ] 安全保护：commit 前展示 message 并需确认，PR 不自动提交

**涉及文件：** `internal/commands/commands.go`, `internal/app/web.go`

### 8.4 运行时诊断增强

对标 Claude Code 的 `/doctor`，让用户一眼看到系统状态。

**任务：**
- [ ] `/status` 命令增强：展示 session 统计、token 消耗、剩余预算
- [ ] Web Runtime 面板增加"运行历史"图表（最近 N 次 run 的 token/时间/工具调用数）
- [ ] 异常检测：长时间无响应、重复工具调用循环、权限频繁拒绝

**涉及文件：** `internal/commands/commands.go`, `internal/app/web.go`

---

## Phase 9: v0.4-alpha — 产品化收尾（Phase 8 之后）

### 9.1 错误恢复与断点续传
- [ ] Harness 崩溃后自动重建 session，恢复历史消息
- [ ] Goal 执行中途中断后自动标记 pause，下次 `/goal resume` 继续
- [ ] Event log 中的异常事件标记为"需复盘"

### 9.2 CLI 参数完善
- [ ] `--model <name>` 指定模型
- [ ] `--max-turns <n>` 指定最大轮次
- [ ] `--session <id>` 恢复指定会话
- [ ] `--no-sandbox` 禁用沙箱

### 9.3 前端体验打磨
- [ ] Tool use 结果渲染：diff 高亮、文件树视图
- [ ] 移动端响应式优化
- [ ] 快捷键提示面板（`?` 键）

### 9.4 测试覆盖补充
- [ ] `internal/harness` 集成测试（mock Provider + 真实工具）
- [ ] `internal/agent` 编排集成测试
- [ ] 端到端 smoke 测试脚本

---

## 暂不纳入

以下能力有价值但当前阶段不优先：

- Prompt Caching / Extended Thinking（依赖 API 升级，非代码层面）
- Computer Use（GUI 操作，复杂度高、ROI 低）
- IDE 插件 / 插件市场（依赖生态成熟度）
- 文件上传 / 多模态（依赖模型支持）
- Docker / DevContainer 集成

---

## 执行节奏

```
Phase 8.1 (上下文压缩) → 8.2 (端到端验证) → 8.3 (Git 集成) → 8.4 (诊断增强)
  ↓ 自审通过后
Phase 9.1~9.4 (产品化收尾)
```

每完成一个子阶段：`go build ./...` + `go vet ./...` + `go test -count=1 ./...`
