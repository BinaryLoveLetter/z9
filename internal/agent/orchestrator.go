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
	ThreadID   string
	AgentName  string
	AgentRole  string
	Status     types.AgentThreadStatus
	Summary    string
	Error      string
	FinishedAt time.Time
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

	go func() {
		defer o.registry.Unregister(state.ID)

		state.Status = StatusRunning
		if o.db != nil && threadRec != nil {
			o.db.UpdateAgentThreadStatus(threadRec.ID, types.AgentThreadRunning, "", "")
		}

		ctx := context.Background()
		msgs := []types.Message{
			{Role: "user", Parts: []types.ContentPart{types.TextContent{Text: task}}},
		}
		finalMsgs, runErr := h.Run(ctx, msgs)
		var summary string
		var threadStatus types.AgentThreadStatus
		var errMsg string

		if runErr != nil {
			threadStatus = types.AgentThreadFailed
			errMsg = runErr.Error()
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

// CollectAndSummarize 汇总所有子 Agent 结果
func CollectAndSummarize(threads []*types.AgentThread) string {
	if len(threads) == 0 {
		return "无子 Agent 任务"
	}
	summary := fmt.Sprintf("## 子 Agent 执行汇总 (%d 个线程)\n\n", len(threads))
	for _, t := range threads {
		if t == nil {
			continue
		}
		statusIcon := "✓"
		switch t.Status {
		case types.AgentThreadCompleted:
			statusIcon = "✓"
		case types.AgentThreadFailed:
			statusIcon = "✗"
		case types.AgentThreadRunning, types.AgentThreadPending:
			statusIcon = "○"
		case types.AgentThreadAborted:
			statusIcon = "⊘"
		}
		summary += fmt.Sprintf("- %s **%s** (%s): %s\n", statusIcon, t.AgentName, t.AgentRole, t.Status)
		if t.ResultSummary != "" {
			if len(t.ResultSummary) > 200 {
				summary += fmt.Sprintf("  > %s...\n", t.ResultSummary[:200])
			} else {
				summary += fmt.Sprintf("  > %s\n", t.ResultSummary)
			}
		}
		if t.ErrorMessage != "" {
			if len(t.ErrorMessage) > 100 {
				summary += fmt.Sprintf("  ⚠ %s...\n", t.ErrorMessage[:100])
			} else {
				summary += fmt.Sprintf("  ⚠ %s\n", t.ErrorMessage)
			}
		}
	}
	return summary
}

func extractText(msg types.Message) string {
	for _, part := range msg.Parts {
		if tc, ok := part.(types.TextContent); ok && tc.Text != "" {
			return tc.Text
		}
	}
	return ""
}
