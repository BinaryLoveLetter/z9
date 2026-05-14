# Alaric 优化方案 — 五项目深挖后的最佳实践

> 2026-05-15 | 基于 Claude Code / Codex / Hermes / OpenCode 深度分析

---

## 总览: 从每个项目学什么

| 来源 | 最值得学的 | 原因 |
|------|-----------|------|
| **OpenCode** | AGENTS.md 层级 + 模型路由 | 上下文管理最成熟,成本优化 70% |
| **Hermes Agent** | trigram FTS5 + 技能自主习得 | 搜索最准,Agent 越用越强 |
| **Codex** | Chronicle 记忆 + Worktrees | 事务隔离更强,记忆更系统 |
| **Claude Code** | Prompt Caching 原生 | Anthropic 深度集成 |

---

## 优化 1: AGENTS.md 层级支持 (对标 OpenCode)

**现状**: ALARIC.md 仅项目根单文件。

**目标**: 支持从根到目标文件的层级 AGENTS.md 自动发现和注入。

**实现**:

```
项目结构:
├── ALARIC.md                    ← 全局: 语言/提交规范/安全规则
├── internal/
│   ├── harness/
│   │   └── AGENTS.md            ← harness 包: 编排引擎规则
│   └── provider/
│       └── AGENTS.md            ← provider 包: LLM 适配规则
├── frontend/
│   └── AGENTS.md                ← 前端: React/TS 规范
└── docs/
    └── AGENTS.md                ← 文档: 写作规范
```

**harness.go 改动**:
```go
// loadAGENTSMD walks from workingDir to the target file's directory,
// collecting all AGENTS.md files along the path.
func (h *Harness) loadAGENTSMD(targetPath string) {
    dir := filepath.Dir(targetPath)
    var files []string
    for {
        md := filepath.Join(dir, "AGENTS.md")
        if _, err := os.Stat(md); err == nil {
            files = append(files, md)
        }
        parent := filepath.Dir(dir)
        if parent == dir || !strings.HasPrefix(dir, h.state.WorkingDir) {
            break
        }
        dir = parent
    }
    // Reverse: root → leaf order
    for i := len(files) - 1; i >= 0; i-- {
        data, _ := os.ReadFile(files[i])
        h.state.SessionMemory = append(h.state.SessionMemory,
            fmt.Sprintf("[%s] %s", files[i], string(data)))
    }
}
```

**system prompt 注入**: 工具调用时根据操作的目标文件注入对应层级的 AGENTS.md。

**预估**: 1 天

---

## 优化 2: 模型路由 (对标 OpenCode + Hydra)

**现状**: 所有请求用同一个 Provider。

**目标**: 按任务复杂度自动分派不同模型,成本降低 50-70%。

**实现**:

**config.go 新增**:
```go
type ModelRoute struct {
    Planner  types.ModelID  // 决策/规划用强模型
    Executor types.ModelID  // 执行/编辑用便宜模型
    Fallback types.ModelID  // 限速/失败时回退
}
```

**harness.go 改动**:
```go
func (h *Harness) routeModel(task TaskType) LLMProvider {
    switch task {
    case TaskPlan, TaskReview, TaskDebug:
        return h.getProvider(h.cfg.ModelRoute.Planner)  // 贵模型
    case TaskEdit, TaskSearch, TaskFormat:
        return h.getProvider(h.cfg.ModelRoute.Executor)  // 便宜模型
    default:
        return h.state.Provider  // 默认
    }
}
```

**配置示例** (.alaric.toml):
```toml
[model_routing]
planner  = "claude-sonnet-4-20250514"   # 决策: Claude
executor = "deepseek-v4-flash"           # 执行: 便宜 10x
fallback = "gemini-2.5-flash"            # 回退: 免费
```

**成本预估**: 全 Opus $3.00 → Planner(Opus)+Executor(Haiku) ≈ $0.80 (降低 73%)

**预估**: 2 天

---

## 优化 3: FTS5 trigram 分词 (对标 Hermes Agent)

**现状**: FTS5 用 unicode61 分词,CJK 搜索精度一般。

**目标**: 新增 trigram 虚拟表,CJK 搜索准确度提升 30%。

**实现**:

```sql
-- db.go migration
CREATE VIRTUAL TABLE IF NOT EXISTS messages_fts_trigram USING fts5(
    content, session_id UNINDEXED, role UNINDEXED, message_id UNINDEXED,
    tokenize='trigram'
);
```

```go
// db.go: 双表搜索,结果去重合并
func (db *DB) SearchMessages(query string, limit int) ([]SearchResult, error) {
    // 1. unicode61 搜索
    results1 := db.searchFTS("messages_fts", query, limit)
    // 2. trigram 搜索 (CJK 优化)
    results2 := db.searchFTS("messages_fts_trigram", query, limit)
    // 3. 合并去重
    return dedupByMessageID(append(results1, results2...)), nil
}
```

**SyncToFTS**: 同步写入两张 FTS 表。

**预估**: 0.5 天

---

## 优化 4: 技能自主习得 (对标 Hermes Agent)

**现状**: Plugin 需要手动编写 Go 代码。

**目标**: Agent 完成复杂任务后自动提取模式,创建可复用 Skill。

**实现**:

**skills/auto/ 目录**:
```
~/.alaric/skills/auto/
├── fix-nil-pointer.md       # 自动创建: 修复 nil 指针的模式
├── add-e2e-test.md          # 自动创建: 添加 E2E 测试的模式
└── refactor-handler.md      # 自动创建: 重构 HTTP handler 的模式
```

**harness.go: extractSkill()**:
```go
func (h *Harness) extractSkill() {
    // 检测是否完成了 "复杂任务" (>3 个工具调用, 成功完成)
    if h.state.TurnCount > 3 && len(h.state.Messages) > 10 {
        // 提取: 用户请求 → 工具调用序列 → 最终结果
        // 写入 ~/.alaric/skills/auto/<hash>.md
    }
}
```

**Skill 格式** (Markdown):
```markdown
# fix-nil-pointer
## Trigger
When a nil pointer dereference panic occurs in Go code.
## Pattern
1. Read the file with the panic
2. Identify the nil variable
3. Add nil check before dereference
4. Run go test to verify
## Example
User: "fix nil pointer in handler.go"
Agent: read handler.go → find nil deref → add check → go test
```

**预估**: 2 天

---

## 优化 5: Chronicle 记忆系统 (对标 Codex)

**现状**: MEMORY.md 是简单追加文本。

**目标**: 结构化记忆,包含时间戳/来源/重要性/验证状态。

**实现**:

**chronicle 表**:
```sql
CREATE TABLE IF NOT EXISTS chronicle (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    content TEXT NOT NULL,
    category TEXT DEFAULT 'general',  -- 'bug_fix', 'pattern', 'preference'
    source_session TEXT,
    importance INTEGER DEFAULT 1,     -- 1-5
    verified BOOLEAN DEFAULT 0,
    created_at INTEGER NOT NULL,
    last_verified_at INTEGER
);
```

**harness.go**:
```go
func (h *Harness) writeChronicle(content, category string, importance int) {
    h.state.DB.Conn().Exec(
        `INSERT INTO chronicle (content, category, source_session, importance, created_at)
         VALUES (?, ?, ?, ?, ?)`,
        content, category, h.state.SessionID, importance, time.Now().Unix(),
    )
}
```

**/api/chronicle**: 按分类/重要性查询记忆,periodic verification。

**预估**: 1.5 天

---

## 优化 6: CI/CD 非交互模式 (对标 OpenCode/Codex)

**现状**: 只能通过 TUI/Web 交互使用。

**目标**: `alaric run "帮我修这个 bug"` 直接执行并返回结果。

**实现**:

**cmd/alaric/run.go**:
```go
func runCommand(cmd *cobra.Command, args []string) {
    prompt := strings.Join(args, " ")
    cfg, _ := config.Load(".", false)
    app, _ := app.New(cfg)
    h, _ := app.NewHarness(nil, 50)

    // Stream output to stdout
    ctx := context.Background()
    msgs, err := h.Run(ctx, []types.Message{{
        Role: types.RoleUser,
        Parts: []types.ContentPart{types.TextContent{Text: prompt}},
    }})
    if err != nil {
        fmt.Fprintf(os.Stderr, "Error: %v\n", err)
        os.Exit(1)
    }
    // Print last assistant message
    for i := len(msgs) - 1; i >= 0; i-- {
        if msgs[i].Role == types.RoleAssistant {
            for _, p := range msgs[i].Parts {
                if tc, ok := p.(types.TextContent); ok {
                    fmt.Println(tc.Text)
                }
            }
            break
        }
    }
}
```

**用法**:
```bash
alaric run "修复 internal/harness/harness_test.go 中的 TestCompaction flaky 问题"
alaric run --json "写一个冒泡排序的 Go 函数"  # JSON 输出
alaric run --model deepseek-v4-flash "重构这个函数"
```

**GitHub Action**:
```yaml
- uses: alaric-ai/alaric-action@v1
  with:
    prompt: "Review this PR for security issues and code quality"
    api_key: ${{ secrets.ALARIC_API_KEY }}
```

**预估**: 1 天

---

## 优化 7: Prompt Caching 深度优化 (对标 Claude Code)

**现状**: 有 PrefixLockCount 前缀稳定化,但未利用 Anthropic 原生 cache。

**目标**: 利用 Anthropic API 的 `cache_control` 实现真正 prompt caching。

**实现**:

**anthropic.go**:
```go
// 在 system prompt 和 tools 定义上标记 cache_control
func (p *anthropicProvider) buildRequestBody(...) {
    // ...
    if len(messages) > 3 {
        // Cache: 前三轮对话通常不变
        for i := 0; i < min(3, len(req.Messages)); i++ {
            lastBlock := &req.Messages[i].Content[len(req.Messages[i].Content)-1]
            lastBlock.CacheControl = &anthropicCacheControl{Type: "ephemeral"}
        }
    }
}
```

**预估**: 1 天

---

## 执行优先级

```
Week 1:
  #1 AGENTS.md 层级 (1天)
  #3 FTS5 trigram (0.5天)
  #2 模型路由 (2天)

Week 2:
  #6 CI/CD 非交互 (1天)
  #5 Chronicle 记忆 (1.5天)
  #7 Prompt Caching 深度 (1天)

Week 3:
  #4 技能自主习得 (2天)
```

## 总工作量: ~10 天
