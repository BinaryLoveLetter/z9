# Alaric 竞品对标优化方案

> 基于 Codex (Rust)、Claude Code (TypeScript)、OpenCode (Go) 源码分析
> 日期：2026-05-31

---

## 一、竞品架构对比

### 1.1 核心模块对比

| 维度 | Codex | Claude Code | OpenCode | Alaric |
|------|-------|-------------|----------|--------|
| **语言** | Rust | TypeScript | Go | Go |
| **Agent 循环** | event-driven turn loop | queryLoop AsyncGenerator | processGeneration loop | harness loop |
| **工具并行** | ✅ FuturesOrdered | ✅ 10 并发只读 | ❌ 串行 | ⚠️ 部分 |
| **沙箱** | ✅ 4 级跨平台 | ✅ sandbox-runtime | ❌ | ✅ 4 级 |
| **权限** | Guardian review | deny/allow rules | channel 阻塞 | ModeDefault/Auto |
| **上下文管理** | auto-compact v2 | auto-compact/snip | Summarize | compact.go |
| **子 Agent** | multi-agent v2 | AgentTool 递归 | AgentTool | Orchestrator |
| **流式输出** | delta 解析 + plan mode | SDKMessage yield | PubSub | SSE |
| **工具数量** | 6+ | 50+ | 10+ | 15+ |

### 1.2 Alaric 独有优势

1. **多 Agent 并行编排** - 竞品都没有
2. **Worktree 隔离** - 竞品都没有
3. **任务依赖图 + 拓扑排序** - 竞品都没有
4. **冲突检测与合并** - 竞品都没有
5. **12 Provider 支持** - 最多
6. **Web + TUI + VS Code 三端** - 最全
7. **中英双语** - 独有

### 1.3 Alaric 差距

| 差距 | 影响 | 优先级 |
|------|------|--------|
| 工具串行执行 | 性能差 | P0 |
| 工具定义粗糙 | LLM 理解差 | P0 |
| 工具流式 delta 缺失 | UX 差 | P1 |
| 权限系统粒度粗 | 安全性差 | P1 |
| 上下文管理基础 | 长对话差 | P1 |

---

## 二、优化方案

### 2.1 工具并行执行（P0）

**目标**：只读工具并行执行，写入工具串行执行

**参考实现**：
- Codex: `ToolCallRuntime` 使用 `FuturesOrdered`
- Claude Code: `toolOrchestration.ts` 分区并发（最多 10 个）

**设计**：

```go
// internal/harness/tool_orchestrator.go

// ToolCategory 工具分类
type ToolCategory int

const (
    ToolCategoryReadOnly  ToolCategory = iota // 只读：可并行
    ToolCategoryWrite                         // 写入：必须串行
    ToolCategorySideEffect                    // 副作用：必须串行
)

// ReadOnlyTools 只读工具列表（可并行执行）
var ReadOnlyTools = map[string]ToolCategory{
    "read_file":      ToolCategoryReadOnly,
    "list_files":     ToolCategoryReadOnly,
    "search_code":    ToolCategoryReadOnly,
    "git_status":     ToolCategoryReadOnly,
    "git_diff":       ToolCategoryReadOnly,
    "git_log":        ToolCategoryReadOnly,
    "view_image":     ToolCategoryReadOnly,
    "web_fetch":      ToolCategoryReadOnly,
    "get_diagnostics": ToolCategoryReadOnly,
}

// ToolOrchestrator 工具编排器
type ToolOrchestrator struct {
    maxParallel int // 最大并行数（默认 10）
}

// ClassifyAndExecute 分类并执行工具调用
func (o *ToolOrchestrator) ClassifyAndExecute(
    ctx context.Context,
    calls []ToolCall,
    executor ToolExecutor,
) []ToolResult {
    // 1. 分类
    readOnly, write := classifyToolCalls(calls)
    
    // 2. 并行执行只读工具
    readOnlyResults := o.executeParallel(ctx, readOnly, executor)
    
    // 3. 串行执行写入工具
    writeResults := o.executeSerial(ctx, write, executor)
    
    // 4. 合并结果（保持原始顺序）
    return mergeResults(calls, readOnlyResults, writeResults)
}

// classifyToolCalls 分类工具调用
func classifyToolCalls(calls []ToolCall) (readOnly []ToolCall, write []ToolCall) {
    for _, call := range calls {
        if ReadOnlyTools[call.Name] == ToolCategoryReadOnly {
            readOnly = append(readOnly, call)
        } else {
            write = append(write, call)
        }
    }
    return
}

// executeParallel 并行执行
func (o *ToolOrchestrator) executeParallel(
    ctx context.Context,
    calls []ToolCall,
    executor ToolExecutor,
) []ToolResult {
    if len(calls) == 0 {
        return nil
    }
    
    results := make([]ToolResult, len(calls))
    var wg sync.WaitGroup
    sem := make(chan struct{}, o.maxParallel)
    
    for i, call := range calls {
        wg.Add(1)
        sem <- struct{}{}
        go func(idx int, c ToolCall) {
            defer wg.Done()
            defer func() { <-sem }()
            results[idx] = executor.Execute(ctx, c)
        }(i, call)
    }
    
    wg.Wait()
    return results
}

// executeSerial 串行执行
func (o *ToolOrchestrator) executeSerial(
    ctx context.Context,
    calls []ToolCall,
    executor ToolExecutor,
) []ToolResult {
    results := make([]ToolResult, len(calls))
    for i, call := range calls {
        results[i] = executor.Execute(ctx, call)
    }
    return results
}
```

**工作量**：3-5 天

---

### 2.2 工具定义精细化（P0）

**目标**：详细描述 + 精确参数 + 使用示例

**参考实现**：
- Claude Code: 50+ 工具，每个工具 200+ 字描述
- Codex: 工具声明 JSON Schema

**设计**：

```go
// internal/tools/definitions.go

// ToolDefinition 工具定义
type ToolDefinition struct {
    Name        string                 `json:"name"`
    Description string                 `json:"description"`
    Parameters  map[string]Parameter   `json:"parameters"`
    Examples    []Example              `json:"examples,omitempty"`
    Category    ToolCategory           `json:"category"`
    Safety      SafetyLevel            `json:"safety"`
}

// Parameter 参数定义
type Parameter struct {
    Type        string   `json:"type"`
    Description string   `json:"description"`
    Required    bool     `json:"required"`
    Enum        []string `json:"enum,omitempty"`
    Default     any      `json:"default,omitempty"`
}

// Example 使用示例
type Example struct {
    Description string            `json:"description"`
    Parameters  map[string]any    `json:"parameters"`
    Result      string            `json:"result"`
}
```

**示例：read_file 工具**

```go
var ReadFileDefinition = ToolDefinition{
    Name: "read_file",
    Description: `Read the contents of a file from the filesystem.

Use this tool to:
- Understand existing code before making changes
- Check configuration files and their values
- Read test files to understand expected behavior
- Examine error logs and debug output

The file content is returned with line numbers for easy reference.
Always read a file before editing it to understand the current state.

Important:
- Binary files will return an error
- Very large files (>10000 lines) should be read in chunks using offset/limit
- The path can be absolute or relative to the working directory`,
    Parameters: map[string]Parameter{
        "path": {
            Type:        "string",
            Description: "Absolute or relative path to the file to read",
            Required:    true,
        },
        "offset": {
            Type:        "integer",
            Description: "Line number to start reading from (0-based). Use this for large files.",
            Required:    false,
            Default:     0,
        },
        "limit": {
            Type:        "integer",
            Description: "Maximum number of lines to read. Default is 2000.",
            Required:    false,
            Default:     2000,
        },
    },
    Examples: []Example{
        {
            Description: "Read a Go source file",
            Parameters:  map[string]any{"path": "main.go"},
            Result:      "Returns the full file content with line numbers",
        },
        {
            Description: "Read specific lines from a large file",
            Parameters:  map[string]any{"path": "large.log", "offset": 100, "limit": 50},
            Result:      "Returns lines 100-149 of the file",
        },
    },
    Category: ToolCategoryReadOnly,
    Safety:   SafetyLevelSafe,
}
```

**需要精细化的工具**（15 个）：
1. read_file
2. write_file
3. edit_file
4. list_files
5. search_code
6. bash
7. git_status
8. git_diff
9. git_commit
10. git_log
11. view_image
12. web_fetch
13. get_diagnostics
14. run_test
15. apply_patch

**需要新增的工具**（5 个）：
1. `search_replace` - 智能搜索替换
2. `create_directory` - 创建目录
3. `delete_file` - 删除文件（危险）
4. `copy_file` - 复制文件
5. `move_file` - 移动文件

**工作量**：1 周

---

### 2.3 工具流式 Delta 显示（P1）

**目标**：实时显示工具参数构建过程

**参考实现**：
- Codex: `ToolUseInput` delta 更新
- OpenCode: `EventContentDelta` 增量追加

**设计**：

```go
// internal/harness/tool_stream.go

// ToolStreamEvent 工具流式事件
type ToolStreamEvent struct {
    Type      string `json:"type"`       // tool_start, tool_delta, tool_result, tool_error
    ToolName  string `json:"tool_name"`
    CallID    string `json:"call_id"`
    Delta     string `json:"delta"`      // 参数构建的增量内容
    Progress  int    `json:"progress"`   // 0-100
    Error     string `json:"error,omitempty"`
}

// ToolStreamProcessor 工具流式处理器
type ToolStreamProcessor struct {
    events chan ToolStreamEvent
}

// OnToolUseStart 工具调用开始
func (p *ToolStreamProcessor) OnToolUseStart(call ToolCall) {
    p.events <- ToolStreamEvent{
        Type:     "tool_start",
        ToolName: call.Name,
        CallID:   call.ID,
        Progress: 0,
    }
}

// OnToolUseDelta 工具参数增量
func (p *ToolStreamProcessor) OnToolUseDelta(callID string, delta string) {
    p.events <- ToolStreamEvent{
        Type:   "tool_delta",
        CallID: callID,
        Delta:  delta,
    }
}

// OnToolUseResult 工具执行结果
func (p *ToolStreamProcessor) OnToolUseResult(callID string, result ToolResult) {
    p.events <- ToolStreamEvent{
        Type:     "tool_result",
        CallID:   callID,
        Progress: 100,
    }
}

// OnToolUseError 工具执行错误
func (p *ToolStreamProcessor) OnToolUseError(callID string, err error) {
    p.events <- ToolStreamEvent{
        Type:  "tool_error",
        CallID: callID,
        Error: err.Error(),
    }
}
```

**前端处理**：

```typescript
// frontend/src/components/chat/ToolStreamDisplay.tsx

interface ToolStreamEvent {
  type: 'tool_start' | 'tool_delta' | 'tool_result' | 'tool_error'
  tool_name: string
  call_id: string
  delta?: string
  progress?: number
  error?: string
}

export function ToolStreamDisplay({ events }: { events: ToolStreamEvent[] }) {
  return (
    <div className="tool-stream">
      {events.map((event, i) => (
        <div key={i} className="tool-event">
          {event.type === 'tool_start' && (
            <ToolStartCard name={event.tool_name} />
          )}
          {event.type === 'tool_delta' && (
            <ToolDeltaCard delta={event.delta} />
          )}
          {event.type === 'tool_result' && (
            <ToolResultCard callId={event.call_id} />
          )}
          {event.type === 'tool_error' && (
            <ToolErrorCard error={event.error} />
          )}
        </div>
      ))}
    </div>
  )
}
```

**工作量**：3-5 天

---

### 2.4 权限规则引擎（P1）

**目标**：细粒度权限控制

**参考实现**：
- Codex: Guardian review 子线程
- Claude Code: deny/allow rules

**设计**：

```go
// internal/permission/rules.go

// PermissionRule 权限规则
type PermissionRule struct {
    ID      string `json:"id"`
    Tool    string `json:"tool"`              // "bash", "write_file", etc.
    Action  string `json:"action"`            // "read", "write", "execute"
    Pattern string `json:"pattern"`           // 文件路径模式（glob）
    Effect  string `json:"effect"`            // "allow", "deny", "ask"
    Reason  string `json:"reason,omitempty"`  // 规则说明
}

// PermissionPolicy 权限策略
type PermissionPolicy struct {
    Name     string           `json:"name"`
    Mode     string           `json:"mode"`     // "strict", "normal", "permissive"
    Rules    []PermissionRule `json:"rules"`
    Guardian bool             `json:"guardian"` // 是否启用 Guardian review
}

// PermissionEngine 权限引擎
type PermissionEngine struct {
    policies map[string]*PermissionPolicy
    current  string // 当前策略名
}

// CheckPermission 检查权限
func (e *PermissionEngine) CheckPermission(
    tool string,
    action string,
    path string,
) (allowed bool, reason string, needAsk bool) {
    policy := e.policies[e.current]
    if policy == nil {
        return false, "no policy", true
    }
    
    // 1. 检查 deny 规则（优先）
    for _, rule := range policy.Rules {
        if rule.Effect == "deny" && matchRule(rule, tool, action, path) {
            return false, rule.Reason, false
        }
    }
    
    // 2. 检查 allow 规则
    for _, rule := range policy.Rules {
        if rule.Effect == "allow" && matchRule(rule, tool, action, path) {
            return true, rule.Reason, false
        }
    }
    
    // 3. 根据模式决定
    switch policy.Mode {
    case "strict":
        return false, "strict mode requires explicit allow", true
    case "permissive":
        return true, "permissive mode", false
    default: // normal
        if isReadOnlyAction(action) {
            return true, "read-only action", false
        }
        return false, "write action requires approval", true
    }
}

// matchRule 匹配规则
func matchRule(rule PermissionRule, tool, action, path string) bool {
    if rule.Tool != "*" && rule.Tool != tool {
        return false
    }
    if rule.Action != "*" && rule.Action != action {
        return false
    }
    if rule.Pattern != "" && rule.Pattern != "*" {
        matched, _ := filepath.Match(rule.Pattern, path)
        return matched
    }
    return true
}
```

**默认策略**：

```go
var DefaultPolicy = PermissionPolicy{
    Name: "default",
    Mode: "normal",
    Rules: []PermissionRule{
        // 总是允许只读
        {ID: "1", Tool: "*", Action: "read", Effect: "allow", Reason: "Read-only access"},
        // 总是拒绝敏感文件
        {ID: "2", Tool: "*", Action: "*", Pattern: ".env", Effect: "deny", Reason: "Sensitive file"},
        {ID: "3", Tool: "*", Action: "*", Pattern: "*.key", Effect: "deny", Reason: "Key file"},
        {ID: "4", Tool: "*", Action: "*", Pattern: "*.pem", Effect: "deny", Reason: "Certificate file"},
        // 允许 git 操作
        {ID: "5", Tool: "bash", Action: "execute", Pattern: "git *", Effect: "allow", Reason: "Git operations"},
    },
    Guardian: false,
}
```

**工作量**：1 周

---

### 2.5 上下文管理优化（P1）

**目标**：智能压缩 + 预算控制

**参考实现**：
- Claude Code: auto-compact / snip-compact
- Codex: pre-sampling compact

**设计**：

```go
// internal/harness/context_manager.go

// ContextManager 上下文管理器
type ContextManager struct {
    MaxTokens       int     // 最大 token 数
    CompactThresh   float64 // 压缩阈值（0.8 = 80%）
    KeepRecent      int     // 保留最近 N 条消息
    KeepSystem      bool    // 保留系统提示
    KeepToolResults bool    // 保留重要的工具结果
}

// CheckAndCompact 检查并压缩
func (cm *ContextManager) CheckAndCompact(
    messages []Message,
    tokenCount int,
) []Message {
    if float64(tokenCount) < float64(cm.MaxTokens)*cm.CompactThresh {
        return messages // 不需要压缩
    }
    
    return cm.SmartCompact(messages)
}

// SmartCompact 智能压缩
func (cm *ContextManager) SmartCompact(messages []Message) []Message {
    var result []Message
    
    // 1. 保留系统提示
    if cm.KeepSystem {
        for _, msg := range messages {
            if msg.Role == "system" {
                result = append(result, msg)
            }
        }
    }
    
    // 2. 分离中间消息和最近消息
    recentStart := len(messages) - cm.KeepRecent
    if recentStart < 0 {
        recentStart = 0
    }
    
    middleMessages := messages[len(result):recentStart]
    recentMessages := messages[recentStart:]
    
    // 3. 压缩中间消息为摘要
    if len(middleMessages) > 0 {
        summary := cm.SummarizeMessages(middleMessages)
        result = append(result, Message{
            Role:    "system",
            Content: fmt.Sprintf("[Previous conversation summary: %s]", summary),
        })
    }
    
    // 4. 保留重要的工具结果
    if cm.KeepToolResults {
        for _, msg := range middleMessages {
            if msg.Role == "tool" && isImportantToolResult(msg) {
                result = append(result, msg)
            }
        }
    }
    
    // 5. 添加最近消息
    result = append(result, recentMessages...)
    
    return result
}

// SummarizeMessages 摘要消息
func (cm *ContextManager) SummarizeMessages(messages []Message) string {
    // 使用 LLM 生成摘要
    // 或者使用简单的关键词提取
    var summary strings.Builder
    for _, msg := range messages {
        if msg.Role == "user" {
            summary.WriteString(fmt.Sprintf("User: %s\n", truncate(msg.Content, 100)))
        } else if msg.Role == "assistant" {
            summary.WriteString(fmt.Sprintf("Assistant: %s\n", truncate(msg.Content, 100)))
        }
    }
    return summary.String()
}

// isImportantToolResult 判断是否是重要的工具结果
func isImportantToolResult(msg Message) bool {
    // 保留错误结果
    if strings.Contains(msg.Content, "error") {
        return true
    }
    // 保留测试结果
    if strings.Contains(msg.Content, "PASS") || strings.Contains(msg.Content, "FAIL") {
        return true
    }
    // 保留 git 操作结果
    if strings.Contains(msg.Content, "commit") || strings.Contains(msg.Content, "push") {
        return true
    }
    return false
}
```

**工作量**：1 周

---

## 三、执行计划

### 阶段 1：工具系统增强（2 周）

| 任务 | 工作量 | 优先级 | 依赖 |
|------|--------|--------|------|
| 工具并行执行 | 3-5 天 | P0 | 无 |
| 工具定义精细化 | 1 周 | P0 | 无 |
| 添加缺失工具 | 3 天 | P1 | 工具定义 |

### 阶段 2：执行层打磨（1-2 周）

| 任务 | 工作量 | 优先级 | 依赖 |
|------|--------|--------|------|
| 工具流式 delta 显示 | 3-5 天 | P1 | 无 |
| 上下文管理优化 | 1 周 | P1 | 无 |
| 错误恢复优化 | 3 天 | P2 | 无 |

### 阶段 3：安全增强（1 周）

| 任务 | 工作量 | 优先级 | 依赖 |
|------|--------|--------|------|
| 权限规则引擎 | 1 周 | P1 | 无 |
| Guardian review（可选） | 1 周 | P2 | 权限引擎 |

---

## 四、验收标准

### 4.1 工具并行执行

- [ ] 只读工具（read_file, list_files 等）并行执行
- [ ] 写入工具（write_file, edit_file 等）串行执行
- [ ] 最大并行数可配置（默认 10）
- [ ] 并行执行结果保持原始顺序
- [ ] 单个工具失败不影响其他工具

### 4.2 工具定义精细化

- [ ] 每个工具 200+ 字描述
- [ ] 参数有详细说明和类型
- [ ] 包含使用示例
- [ ] LLM 能正确理解工具用途

### 4.3 工具流式 Delta 显示

- [ ] 工具开始时显示 loading 状态
- [ ] 参数构建过程实时显示
- [ ] 结果返回后显示完成状态
- [ ] 错误时显示错误信息

### 4.4 权限规则引擎

- [ ] 支持 deny/allow 规则
- [ ] 支持 glob 模式匹配
- [ ] 支持 strict/normal/permissive 模式
- [ ] 敏感文件自动拒绝

### 4.5 上下文管理优化

- [ ] token 超过 80% 自动压缩
- [ ] 保留系统提示
- [ ] 保留最近 N 条消息
- [ ] 保留重要的工具结果
- [ ] 压缩后不丢失关键信息

---

## 五、风险与缓解

| 风险 | 可能性 | 影响 | 缓解措施 |
|------|--------|------|----------|
| 并行执行导致竞态条件 | 中 | 高 | 使用 sync.Mutex 保护共享状态 |
| 工具描述过长消耗 token | 中 | 中 | 限制描述长度，使用截断 |
| 压缩丢失重要上下文 | 中 | 高 | 保留重要工具结果，可配置保留数量 |
| 权限规则过于复杂 | 低 | 中 | 提供默认策略，用户可自定义 |

---

## 六、时间估算

| 阶段 | 工作量 | 开始时间 | 结束时间 |
|------|--------|----------|----------|
| 阶段 1：工具系统增强 | 2 周 | Week 1 | Week 2 |
| 阶段 2：执行层打磨 | 1.5 周 | Week 3 | Week 4 |
| 阶段 3：安全增强 | 1 周 | Week 5 | Week 5 |
| **总计** | **4.5 周** | | |

---

## 七、参考资源

### Codex 架构
- `codex-rs/core/src/turn.rs` - Agent 循环
- `codex-rs/tools/parallel.rs` - 工具并行执行
- `codex-rs/sandboxing/` - 沙箱管理

### Claude Code 架构
- `src/query.ts` - 查询循环
- `src/services/tools/toolOrchestration.ts` - 工具编排
- `src/utils/permissions/` - 权限系统

### OpenCode 架构
- `internal/llm/agent/` - Agent 循环
- `internal/permission/` - 权限系统
- `internal/pubsub/` - 事件总线

---

## 八、总结

Alaric 在多 Agent 并行、Worktree 隔离、多 Provider 支持等方面已经超越竞品。主要差距在工具执行层和安全层的打磨。

通过 4.5 周的优化，Alaric 将：
1. ✅ 工具执行性能提升 3-5 倍（并行执行）
2. ✅ LLM 工具调用准确率提升（精细化描述）
3. ✅ 用户体验提升（流式 delta 显示）
4. ✅ 安全性提升（细粒度权限）
5. ✅ 长对话能力提升（智能压缩）

**最终目标**：在保持独有优势的同时，补齐执行层差距，达到 Claude Code / Codex 的 90%+ 能力。
