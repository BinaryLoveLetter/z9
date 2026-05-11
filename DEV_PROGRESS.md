# Z9 AI 编程智能体 - 开发进度

## 项目信息
- **技术栈**: Go 1.23.0 + Bubble Tea TUI + SQLite + Google GenAI SDK
- **模块路径**: github.com/z9-ai/z9
- **开始日期**: 2026-05-07
- **最后更新**: 2026-05-12

## 里程碑

### M1: v0.1-alpha — 核心链路跑通 ✅
- **日期**: 2026-05-07 ~ 2026-05-08
- **摘要**: 完成 Harness 多轮对话、DB 持久化、OpenAI 兼容流式多工具调用、文件路径越界保护、权限 ask 保守拒绝、敏感文件保护、全量测试通过。
- **提交**: 7439e8a 及之前

### M2: P1 主链路集成 ✅
- **日期**: 2026-05-09 ~ 2026-05-10
- **摘要**: 
  1. 统一 Slash Command（TUI/Web/CLI 统一走 CommandRegistry）
  2. `/goal` 最小可用版（创建、列表、恢复、持久化、后台调度器基础闭环）
  3. Sandbox 接入 bash 工具（Windows Restricted Token / Linux bubblewrap / macOS Seatbelt）
  4. Hooks 接入（PreToolUse/PostToolUse、profiles/include/禁用规则）
- **修改文件**: `internal/commands/`、`internal/goal/`、`internal/sandbox/`、`internal/hooks/`、`internal/config/`、`internal/app/`

### M3: P2 产品可用性 ✅
- **日期**: 2026-05-10 ~ 2026-05-11
- **摘要**:
  1. 交互式权限审批（Allow/Allow Session/Deny，TUI + Web 双向支持）
  2. 会话历史（DB 持久化、恢复、推荐）
  3. 配置体系（`.z9.toml` 完整字段、`.z9.example.toml`、`.z9/hooks.json` 合并加载）
  4. Skills 注入（项目级 `.z9/skills/*/skill.md` 扫描 + 渲染 + system prompt 注入）
  5. LSP 诊断注入（Manager 生命周期、工具执行后刷新、诊断上下文注入）
  6. Web 工作台化（Sessions/Chat/Runtime/Workspace/Commands 面板）
- **提交**: 9b43110 `feat: declutter web workspace`

### M4: v0.2-alpha — 真实任务可用版 🔄
- **日期**: 2026-05-11 ~ 进行中
- **当前状态**: P1/P2 主体已闭环，进入打磨阶段
- **待完成**:
  - [ ] 后台 Goal Scheduler 自动消费队列运行 Harness
  - [ ] MCP server resources/prompts 增强（非阻塞）

## API Key 与凭证
> ⚠️ 本节追踪 API Key 的使用位置。绝不写入实际 Key 值。

| 服务 | 配置文件 | 环境变量 | 状态 |
|------|---------|---------|------|
| DeepSeek | `.z9.toml` → `[provider.deepseek]` | 本地环境 | ✅ 已配置 |

## 需手动操作事项
> AI 无法执行、需要用户手动操作的事项。

- [ ] `go build` 和 `go vet` 在本地终端环境退出码 `-1073741510`（DLL/路径问题），需排查 Go 工具链环境配置

## 已知问题与技术债

| # | 问题 | 严重度 | 状态 |
|---|------|--------|------|
| 1 | `go build` / `go vet` 在当前终端环境无法正常执行 | 🟡 | 待排查 |
| 2 | 后台 Goal Scheduler 只负责发现和排队，尚未自动消费队列 | 🟡 | 待实现 |
| 3 | LSP server 依赖本机已安装的语言服务器，缺命令时降级跳过 | 🟢 | 已知限制 |
| 4 | MCP resources/prompts 尚未接入主运行链路 | 🟢 | P3 增强 |
| 5 | 会话历史推荐为本地关键词评分，未接入向量索引 | 🟢 | P3 增强 |

## 变更日志

### 2026-05-12
- 项目状态巡检：22 个内部包、28 个测试文件、17 个测试包全部通过
- 工作区干净，位于 master 分支，HEAD = 9b43110
- 创建 DEV_PROGRESS.md 进度文档