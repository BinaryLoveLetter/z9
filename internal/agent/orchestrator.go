package agent

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/z9-ai/z9/internal/db"
	"github.com/z9-ai/z9/internal/harness"
	"github.com/z9-ai/z9/internal/tools"
	"github.com/z9-ai/z9/internal/types"
)

// AgentResult 子 Agent 执行结果
type AgentResult struct {
	ThreadID    string
	AgentName   string
	AgentRole   string
	Status      types.AgentThreadStatus
	Summary     string
	Error       string
	FinishedAt  time.Time
	Timeout     bool
	DurationMs  int64
}

// RunResult 一次编排运行的全部结果
type RunResult struct {
	SessionID      string
	ParentThreadID string
	Tasks          []string
	Profiles       []string
	Results        []AgentResult
	StartedAt      time.Time
	FinishedAt     time.Time
	Timeout        bool
	LimitReached   bool
	LimitKind      string
	TotalDurationMs int64
}

// Orchestrator 多 Agent 编排器
// 一级 delegation：coordinator 创建子线程并行执行，不递归创建孙 Agent
type Orchestrator struct {
	registry   *Registry
	db         *db.DB
	mailbox    *Mailbox
	governance GovernancePolicy
}

// NewOrchestrator 创建编排器
func NewOrchestrator(reg *Registry, database *db.DB) *Orchestrator {
	return &Orchestrator{
		registry:   reg,
		db:         database,
		mailbox:    NewMailbox(),
		governance: DefaultGovernancePolicy(0),
	}
}

// HasDB 是否绑定了数据库（用于持久化）
func (o *Orchestrator) HasDB() bool {
	return o.db != nil
}

// SetGovernancePolicy updates the run-level policy used before spawning agents.
func (o *Orchestrator) SetGovernancePolicy(policy GovernancePolicy) {
	if o == nil {
		return
	}
	o.governance = policy.Normalize()
}

// GovernancePolicy returns the normalized run-level policy.
func (o *Orchestrator) GovernancePolicy() GovernancePolicy {
	if o == nil {
		return DefaultGovernancePolicy(0)
	}
	return o.governance.Normalize()
}

// Spawn 启动一个子 Agent 线程
// 注册到 Registry → 写入 agent_threads 表 → 启动独立 Harness goroutine
func (o *Orchestrator) Spawn(
	provider harness.LLMProvider,
	allTools []tools.Tool,
	sessionID string,
	parentThreadID string,
	task string,
	profileName string,
	maxTurns int,
	maxToolCallsPerTurn int,
	permMode types.PermissionMode,
	permChecker types.PermissionChecker,
) (*State, *types.AgentThread, error) {
	activeAgents := 0
	if o.registry != nil {
		activeAgents = o.registry.Count()
	}
	if err := o.GovernancePolicy().Validate(GovernanceRequest{
		AgentCount:        activeAgents + 1,
		ToolCallsPerAgent: maxToolCallsPerTurn,
	}); err != nil {
		return nil, nil, err
	}

	profile := GetProfile(profileName)
	if profile == nil {
		return nil, nil, fmt.Errorf("unknown agent profile: %s", profileName)
	}

	guard, err := o.registry.AttemptEntry()
	if err != nil {
		return nil, nil, fmt.Errorf("registry entry failed: %w", err)
	}

	threadID := fmt.Sprintf("agent-%s-%s", profileName, uuid.New().String()[:8])

	state := &State{
		ID:        uuid.New().String(),
		Name:      profileName + "-" + uuid.New().String()[:6],
		Role:      profile.Role,
		Status:    StatusStarting,
		ThreadID:  threadID,
		CreatedAt: time.Now(),
	}

	if err := o.registry.Register(state, parentThreadID); err != nil {
		guard.Release()
		return nil, nil, fmt.Errorf("register agent failed: %w", err)
	}
	guard.Commit()

	var threadRec *types.AgentThread
	if o.db != nil {
		threadRec = &types.AgentThread{
			SessionID:      sessionID,
			ThreadID:       threadID,
			AgentName:      profile.Name,
			AgentRole:      profile.Role,
			ParentThreadID: parentThreadID,
			Status:         types.AgentThreadPending,
		}
		if err := o.db.CreateAgentThread(threadRec); err != nil {
			o.registry.Unregister(state.ID)
			return nil, nil, fmt.Errorf("create agent thread record failed: %w", err)
		}
	}

	systemPrompt := profile.SystemPrompt + "\n\n任务: " + task

	h := harness.New(
		provider, systemPrompt, allTools,
		o.db, sessionID,
		maxTurns, maxToolCallsPerTurn,
		permMode, permChecker,
		harness.WithThreadID(threadID),
	)

	governance := o.GovernancePolicy()
	parentCtx, parentCancel := context.WithTimeout(context.Background(), time.Duration(governance.MaxDurationSeconds)*time.Second)
	defer parentCancel()

	go func() {
		defer o.registry.Unregister(state.ID)
		defer parentCancel()

		state.Status = StatusRunning
		if o.db != nil && threadRec != nil {
			o.db.UpdateAgentThreadStatus(threadRec.ID, types.AgentThreadRunning, "", "")
		}

		start := time.Now()
		msgs := []types.Message{
			{Role: "user", Parts: []types.ContentPart{types.TextContent{Text: task}}},
		}
		finalMsgs, runErr := h.Run(parentCtx, msgs)
		elapsed := time.Since(start)
		var summary string
		var threadStatus types.AgentThreadStatus
		var errMsg string
		timeout := false

		if runErr != nil {
			if parentCtx.Err() != nil {
				threadStatus = types.AgentThreadStopped
				errMsg = fmt.Sprintf("运行超时（%s）: %s", elapsed.Round(time.Second), runErr.Error())
				timeout = true
			} else {
				threadStatus = types.AgentThreadFailed
				errMsg = runErr.Error()
			}
			if len(finalMsgs) > 0 {
				if last := finalMsgs[len(finalMsgs)-1]; last.Role == "assistant" {
					summary = extractText(last)
				}
			}
		} else {
			threadStatus = types.AgentThreadCompleted
			if len(finalMsgs) > 0 {
				if last := finalMsgs[len(finalMsgs)-1]; last.Role == "assistant" {
					summary = extractText(last)
				}
			}
			if summary == "" {
				summary = task + " — 已完成"
			}
		}

		if timeout && o.db != nil {
			o.db.AppendSessionEvent(&types.SessionEvent{
				SessionID: sessionID,
				ThreadID:  threadID,
				Type:      types.SessionEventSessionStatus,
				Data: map[string]any{
					"status":          string(threadStatus),
					"reason":          "timeout",
					"duration_ms":     elapsed.Milliseconds(),
					"failure_summary": governance.FailureSummary("运行超时"),
					"governance":      governance,
				},
			})
		}

		state.Status = StatusStopped
		if o.db != nil && threadRec != nil {
			o.db.UpdateAgentThreadStatus(threadRec.ID, threadStatus, summary, errMsg)
		}
	}()

	return state, threadRec, nil
}

// SpawnParallel 并行启动多个子 Agent (fan-out)
func (o *Orchestrator) SpawnParallel(
	provider harness.LLMProvider,
	allTools []tools.Tool,
	sessionID string,
	parentThreadID string,
	tasks []string,
	profileNames []string,
	maxTurns int,
	maxToolCallsPerTurn int,
	permMode types.PermissionMode,
	permChecker types.PermissionChecker,
) ([]*State, []*types.AgentThread, error) {
	if len(tasks) != len(profileNames) {
		return nil, nil, fmt.Errorf("tasks and profileNames must have same length: %d vs %d", len(tasks), len(profileNames))
	}
	activeAgents := 0
	if o.registry != nil {
		activeAgents = o.registry.Count()
	}
	if err := o.GovernancePolicy().Validate(GovernanceRequest{
		AgentCount:        activeAgents + len(tasks),
		ToolCallsPerAgent: maxToolCallsPerTurn,
	}); err != nil {
		return nil, nil, err
	}

	var mu sync.Mutex
	states := make([]*State, len(tasks))
	threads := make([]*types.AgentThread, len(tasks))
	var firstErr error

	var wg sync.WaitGroup
	for i := range tasks {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			st, th, err := o.Spawn(provider, allTools, sessionID, parentThreadID,
				tasks[idx], profileNames[idx],
				maxTurns, maxToolCallsPerTurn, permMode, permChecker)
			mu.Lock()
			if err != nil {
				if firstErr == nil {
					firstErr = err
				}
			}
			states[idx] = st
			threads[idx] = th
			mu.Unlock()
		}(i)
	}
	wg.Wait()

	if firstErr != nil {
		return states, threads, firstErr
	}
	return states, threads, nil
}

// BuildRunSummary 生成结构化中文失败摘要
func BuildRunSummary(result *RunResult) string {
	if result == nil || len(result.Results) == 0 {
		return "无子 Agent 任务"
	}
	completed := 0
	failed := 0
	stopped := 0
	timeout := 0
	var lines []string

	lines = append(lines, fmt.Sprintf("## 多 Agent 编排摘要 (%d 个线程)", len(result.Results)))
	if result.Timeout {
		lines = append(lines, "> ⏱ 运行超时，部分 Agent 未完成。")
	}
	if result.LimitReached {
		lines = append(lines, fmt.Sprintf("> ⚠ 触发 %s 上限停止。", result.LimitKind))
	}
	lines = append(lines, "")

	for _, r := range result.Results {
		icon := "✓"
		switch r.Status {
		case types.AgentThreadCompleted:
			completed++
			icon = "✓"
		case types.AgentThreadStopped:
			stopped++
			icon = "⏱"
		case types.AgentThreadFailed:
			failed++
			icon = "✗"
		case types.AgentThreadAborted:
			stopped++
			icon = "⊘"
		default:
			stopped++
			icon = "○"
		}
		duration := ""
		if r.DurationMs > 0 {
			duration = fmt.Sprintf(" (%s)", time.Duration(r.DurationMs)*time.Millisecond)
		}
		lines = append(lines, fmt.Sprintf("- %s **%s** (%s): %s%s", icon, r.AgentName, r.AgentRole, r.Status, duration))
		if r.Summary != "" {
			s := r.Summary
			if len(s) > 200 {
				s = s[:200] + "..."
			}
			lines = append(lines, fmt.Sprintf("  > %s", s))
		}
		if r.Error != "" && r.Status != types.AgentThreadCompleted {
			e := r.Error
			if len(e) > 120 {
				e = e[:120] + "..."
			}
			lines = append(lines, fmt.Sprintf("  ⚠ %s", e))
		}
	}
	lines = append(lines, "")

	// 状态汇总
	lines = append(lines, fmt.Sprintf("| 状态 | 数量 |"))
	lines = append(lines, "|------|------|")
	if completed > 0 {
		lines = append(lines, fmt.Sprintf("| ✓ 已完成 | %d |", completed))
	}
	if failed > 0 {
		lines = append(lines, fmt.Sprintf("| ✗ 失败 | %d |", failed))
	}
	if stopped > 0 {
		lines = append(lines, fmt.Sprintf("| ⏱/⊘ 已停止 | %d |", stopped))
	}
	if timeout > 0 {
		lines = append(lines, fmt.Sprintf("| ⏱ 超时 | %d |", timeout))
	}
	lines = append(lines, "")

	// 建议下一步
	lines = append(lines, "### 建议下一步")
	if timeout > 0 || stopped > 0 {
		if len(result.Tasks) > 2 {
			lines = append(lines, "- 建议减少并发 Agent 数量，降低编排复杂度。")
		}
		lines = append(lines, "- 可将任务拆分为更小的独立步骤，分批运行。")
		lines = append(lines, "- 检查当前治理边界：`POST /api/agent/run` 先 dry_run 查看预算。")
	} else if failed > 0 {
		lines = append(lines, "- 查看失败线程的错误信息，修正输入后重试。")
		lines = append(lines, "- 确认任务描述清晰、路径和依赖明确。")
	} else {
		lines = append(lines, "- 所有 Agent 已完成，可查看各线程摘要。")
	}

	return stringsJoin(lines, "\n")
}

func stringsJoin(lines []string, sep string) string {
	if len(lines) == 0 {
		return ""
	}
	result := lines[0]
	for _, l := range lines[1:] {
		result += sep + l
	}
	return result
}

func extractText(msg types.Message) string {
	for _, part := range msg.Parts {
		if tc, ok := part.(types.TextContent); ok && tc.Text != "" {
			return tc.Text
		}
	}
	return ""
}
