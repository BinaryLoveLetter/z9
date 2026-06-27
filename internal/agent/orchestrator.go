package agent

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/harness"
	"github.com/alaric-ai/alaric/internal/safego"
	"github.com/alaric-ai/alaric/internal/tools"
	"github.com/alaric-ai/alaric/internal/types"
	"github.com/alaric-ai/alaric/internal/worktree"
	"github.com/google/uuid"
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
	Timeout    bool
	DurationMs int64
}

// RunResult 一次编排运行的全部结果
type RunResult struct {
	SessionID       string
	ParentThreadID  string
	Tasks           []string
	Profiles        []string
	Results         []AgentResult
	StartedAt       time.Time
	FinishedAt      time.Time
	Timeout         bool
	LimitReached    bool
	LimitKind       string
	TotalDurationMs int64
}

// Orchestrator 多 Agent 编排器
// 一级 delegation：coordinator 创建子线程并行执行，不递归创建孙 Agent
type Orchestrator struct {
	registry     *Registry
	db           *db.DB
	mailbox      *Mailbox
	governance   GovernancePolicy
	governanceMu sync.RWMutex
	activeRunsMu sync.Mutex
	activeRuns   map[string]*activeAgentRun
	// Worktree isolation (optional). When set, each spawned agent runs in its own
	// git worktree so that concurrent agents don't step on each other's files.
	worktreeMgr  *worktree.Manager
	toolsFactory func(workDir string) []tools.Tool // creates tools for a given worktree
}

type activeAgentRun struct {
	harness *harness.Harness
	cancel  context.CancelFunc
	aborted atomic.Bool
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

// AbortThread cancels a currently running agent thread by any known runtime key.
// Accepted keys include registry state ID, runtime thread_id, and DB agent_threads.id.
func (o *Orchestrator) AbortThread(threadID string) bool {
	if o == nil {
		return false
	}
	threadID = strings.TrimSpace(threadID)
	if threadID == "" {
		return false
	}
	o.activeRunsMu.Lock()
	run := o.activeRuns[threadID]
	o.activeRunsMu.Unlock()
	if run == nil {
		return false
	}
	run.aborted.Store(true)
	if run.harness != nil {
		run.harness.Abort()
	}
	if run.cancel != nil {
		run.cancel()
	}
	return true
}

func (o *Orchestrator) registerActiveRun(keys []string, h *harness.Harness, cancel context.CancelFunc) (*activeAgentRun, func()) {
	run := &activeAgentRun{harness: h, cancel: cancel}
	if o == nil {
		return run, func() {}
	}
	registered := make([]string, 0, len(keys))
	seen := make(map[string]struct{}, len(keys))
	o.activeRunsMu.Lock()
	if o.activeRuns == nil {
		o.activeRuns = make(map[string]*activeAgentRun)
	}
	for _, key := range keys {
		key = strings.TrimSpace(key)
		if key == "" {
			continue
		}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		o.activeRuns[key] = run
		registered = append(registered, key)
	}
	o.activeRunsMu.Unlock()
	return run, func() {
		o.activeRunsMu.Lock()
		for _, key := range registered {
			if o.activeRuns[key] == run {
				delete(o.activeRuns, key)
			}
		}
		o.activeRunsMu.Unlock()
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
	normalized := policy.Normalize()
	o.governanceMu.Lock()
	o.governance = normalized
	o.governanceMu.Unlock()
}

// SetWorktreeManager enables per-agent git worktree isolation.
// toolsFactory is called with each worktree's path to create tool instances
// that operate within that isolated directory.
func (o *Orchestrator) SetWorktreeManager(mgr *worktree.Manager, factory func(workDir string) []tools.Tool) {
	if o == nil {
		return
	}
	o.worktreeMgr = mgr
	o.toolsFactory = factory
}

// GovernancePolicy returns the normalized run-level policy.
func (o *Orchestrator) GovernancePolicy() GovernancePolicy {
	if o == nil {
		return DefaultGovernancePolicy(0)
	}
	o.governanceMu.RLock()
	policy := o.governance
	o.governanceMu.RUnlock()
	return policy.Normalize()
}

// Spawn 启动一个子 Agent 线程
// 注册到 Registry → 写入 agent_threads 表 → 启动独立 Harness goroutine
//
// When worktree isolation is configured (via SetWorktreeManager), each agent gets
// its own git worktree at .alaric/worktrees/{threadID}. Tools are created against
// that worktree so concurrent agents don't step on each other's files.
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
	return o.SpawnContext(context.Background(), provider, allTools, sessionID, parentThreadID, task, profileName, maxTurns, maxToolCallsPerTurn, permMode, permChecker)
}

func (o *Orchestrator) SpawnContext(
	parentCtx context.Context,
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
	if parentCtx == nil {
		parentCtx = context.Background()
	}
	if err := parentCtx.Err(); err != nil {
		return nil, nil, err
	}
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
		ThreadID:  threadID,
		CreatedAt: time.Now(),
	}
	state.SetStatus(StatusStarting)

	if err := o.registry.registerReserved(state, parentThreadID); err != nil {
		guard.Release()
		return nil, nil, fmt.Errorf("register agent failed: %w", err)
	}
	guard.Commit()

	// ── Worktree isolation (Phase A) ──
	var wtPath string
	agentTools := allTools
	harnessOpts := []harness.Option{harness.WithThreadID(threadID)}

	if o.worktreeMgr != nil && o.toolsFactory != nil {
		wtPath, err = o.worktreeMgr.Create(threadID)
		if err != nil {
			o.registry.Unregister(state.ID)
			return nil, nil, fmt.Errorf("create worktree failed: %w", err)
		}
		agentTools = o.toolsFactory(wtPath)
		harnessOpts = append(harnessOpts, harness.WithWorkingDir(wtPath))
	}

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
			if wtPath != "" {
				if rmErr := o.worktreeMgr.Remove(wtPath); rmErr != nil {
					slog.Error("agent.worktree_cleanup_failed",
						"thread_id", threadID,
						"worktree_path", wtPath,
						"error", rmErr,
					)
				}
			}
			return nil, nil, fmt.Errorf("create agent thread record failed: %w", err)
		}
	}

	systemPrompt := profile.SystemPrompt + "\n\n任务: " + task

	h := harness.New(
		provider, systemPrompt, agentTools,
		o.db, sessionID,
		maxTurns, maxToolCallsPerTurn,
		permMode, permChecker,
		harnessOpts...,
	)

	governance := o.GovernancePolicy()
	bg := parentCtx
	if bg == nil {
		bg = context.Background()
	}
	runCtx, runCancel := context.WithTimeout(bg, time.Duration(governance.MaxDurationSeconds)*time.Second)
	activeRunKeys := []string{state.ID, state.ThreadID, threadID}
	if threadRec != nil {
		activeRunKeys = append(activeRunKeys, threadRec.ID)
	}
	activeRun, unregisterActiveRun := o.registerActiveRun(activeRunKeys, h, runCancel)

	safego.Go("agent.spawn", func() {
		defer o.registry.Unregister(state.ID)
		defer runCancel()
		defer unregisterActiveRun()

		// ── Worktree cleanup: keep if there are changes to review ──
		needsCleanup := true
		defer func() {
			if needsCleanup && wtPath != "" {
				if err := o.worktreeMgr.Remove(wtPath); err != nil {
					slog.Error("agent.worktree_cleanup_failed",
						"thread_id", threadID,
						"worktree_path", wtPath,
						"error", err,
					)
				}
			}
		}()

		state.SetStatus(StatusRunning)
		if o.db != nil && threadRec != nil {
			if err := o.db.UpdateAgentThreadStatus(threadRec.ID, types.AgentThreadRunning, "", ""); err != nil {
				slog.Warn("agent.thread_status_update_failed", "thread_id", threadRec.ID, "status", types.AgentThreadRunning, "error", err)
			}
		}

		start := time.Now()
		msgs := []types.Message{
			{Role: "user", Parts: []types.ContentPart{types.TextContent{Text: task}}},
		}
		finalMsgs, runErr := h.Run(runCtx, msgs)
		elapsed := time.Since(start)
		var summary string
		var threadStatus types.AgentThreadStatus
		var errMsg string
		timeout := false

		if runErr != nil {
			if activeRun != nil && activeRun.aborted.Load() {
				threadStatus = types.AgentThreadAborted
				errMsg = "user aborted"
			} else if runCtx.Err() != nil {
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

		// ── Build RunArtifact ──
		var diffStat string
		var diffFiles []string
		var artifactWorktree string
		if wtPath != "" && o.worktreeMgr != nil && h.HasMutatingToolCalls() {
			if df, err := o.worktreeMgr.DiffFiles(wtPath); err == nil {
				diffFiles = df
				if len(df) > 0 {
					needsCleanup = false // keep worktree for review
					artifactWorktree = wtPath
					if summary == "" {
						summary = fmt.Sprintf("修改 %d 个文件", len(df))
					}
					if ds, err := o.worktreeMgr.DiffStat(wtPath); err == nil {
						diffStat = ds
						if ds != "" {
							summary = summary + "\n\n### 变更摘要\n```\n" + ds + "\n```"
						}
					}
				}
			}
		}
		artifact := BuildRunArtifact(ArtifactParams{
			ThreadID:      threadID,
			AgentName:     profile.Name,
			AgentRole:     profile.Role,
			Status:        threadStatus,
			DiffStat:      diffStat,
			DiffFiles:     diffFiles,
			Worktree:      artifactWorktree,
			Summary:       summary,
			Error:         errMsg,
			FinalMessages: finalMsgs,
			DurationMs:    elapsed.Milliseconds(),
			StartedAt:     start,
			FinishedAt:    time.Now(),
		})
		if o.db != nil {
			if _, err := o.db.AppendSessionEvent(&types.SessionEvent{
				SessionID: sessionID,
				ThreadID:  threadID,
				Type:      types.SessionEventRunArtifact,
				Data:      artifact,
			}); err != nil {
				slog.Warn("agent.session_event_append_failed", "thread_id", threadID, "event_type", types.SessionEventRunArtifact, "error", err)
			}
		}

		if timeout && o.db != nil {
			if _, err := o.db.AppendSessionEvent(&types.SessionEvent{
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
			}); err != nil {
				slog.Warn("agent.session_event_append_failed", "thread_id", threadID, "event_type", types.SessionEventSessionStatus, "error", err)
			}
		}

		// Persist the actual terminal status (completed/failed/stopped)
		switch threadStatus {
		case types.AgentThreadCompleted:
			state.SetStatus(StatusCompleted)
		case types.AgentThreadFailed:
			state.SetStatus(StatusFailed)
		default:
			state.SetStatus(StatusStopped)
		}
		if o.db != nil && threadRec != nil {
			if err := o.db.UpdateAgentThreadStatus(threadRec.ID, threadStatus, summary, errMsg); err != nil {
				slog.Warn("agent.thread_status_update_failed", "thread_id", threadRec.ID, "status", threadStatus, "error", err)
			}
		}
	})

	return state, threadRec, nil
}

// SpawnParallel 并行启动多个子 Agent (fan-out).
// 注意: 由于 Spawn 内部有 CAS-based entryCount，整体并发安全
// 由 registry 保证，不会出现超额 spawn。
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
	return o.SpawnParallelContext(context.Background(), provider, allTools, sessionID, parentThreadID, tasks, profileNames, maxTurns, maxToolCallsPerTurn, permMode, permChecker)
}

func (o *Orchestrator) SpawnParallelContext(
	parentCtx context.Context,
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
	if parentCtx == nil {
		parentCtx = context.Background()
	}
	if err := parentCtx.Err(); err != nil {
		return nil, nil, err
	}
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
			defer safego.RecoverFunc("agent.spawn_parallel", func(err error) {
				mu.Lock()
				if firstErr == nil {
					firstErr = err
				}
				mu.Unlock()
			})
			st, th, err := o.SpawnContext(parentCtx, provider, allTools, sessionID, parentThreadID,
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
		var icon string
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
	lines = append(lines, "| 状态 | 数量 |")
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

// ============================================================================
// SpawnSync — 同步启动子 Agent，阻塞直到完成
// ============================================================================

// SpawnSync 同步启动子 Agent，返回最终消息和错误
// When worktree isolation is configured, creates a per-agent worktree and
// per-agent tools that are cleaned up before returning.
func (o *Orchestrator) SpawnSync(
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
) (*State, *types.AgentThread, []types.Message, error) {
	return o.SpawnSyncContext(context.Background(), provider, allTools, sessionID, parentThreadID, task, profileName, maxTurns, maxToolCallsPerTurn, permMode, permChecker)
}

func (o *Orchestrator) SpawnSyncContext(
	parentCtx context.Context,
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
) (*State, *types.AgentThread, []types.Message, error) {
	if parentCtx == nil {
		parentCtx = context.Background()
	}
	if err := parentCtx.Err(); err != nil {
		return nil, nil, nil, err
	}
	activeAgents := 0
	if o.registry != nil {
		activeAgents = o.registry.Count()
	}
	if err := o.GovernancePolicy().Validate(GovernanceRequest{
		AgentCount:        activeAgents + 1,
		ToolCallsPerAgent: maxToolCallsPerTurn,
	}); err != nil {
		return nil, nil, nil, err
	}

	profile := GetProfile(profileName)
	if profile == nil {
		return nil, nil, nil, fmt.Errorf("unknown agent profile: %s", profileName)
	}

	guard, err := o.registry.AttemptEntry()
	if err != nil {
		return nil, nil, nil, fmt.Errorf("registry entry failed: %w", err)
	}

	threadID := fmt.Sprintf("agent-%s-%s", profileName, uuid.New().String()[:8])

	state := &State{
		ID:        uuid.New().String(),
		Name:      profileName + "-" + uuid.New().String()[:6],
		Role:      profile.Role,
		ThreadID:  threadID,
		CreatedAt: time.Now(),
	}
	state.SetStatus(StatusStarting)

	if err := o.registry.registerReserved(state, parentThreadID); err != nil {
		guard.Release()
		return nil, nil, nil, fmt.Errorf("register agent failed: %w", err)
	}
	guard.Commit()

	// ── Worktree isolation ──
	var wtPath string
	agentTools := allTools
	harnessOpts := []harness.Option{harness.WithThreadID(threadID)}
	syncNeedsCleanup := true

	if o.worktreeMgr != nil && o.toolsFactory != nil {
		wtPath, err = o.worktreeMgr.Create(threadID)
		if err != nil {
			o.registry.Unregister(state.ID)
			return nil, nil, nil, fmt.Errorf("create worktree failed: %w", err)
		}
		agentTools = o.toolsFactory(wtPath)
		harnessOpts = append(harnessOpts, harness.WithWorkingDir(wtPath))
		defer func() {
			if syncNeedsCleanup {
				if rmErr := o.worktreeMgr.Remove(wtPath); rmErr != nil {
					slog.Error("agent.worktree_cleanup_failed",
						"thread_id", threadID,
						"worktree_path", wtPath,
						"error", rmErr,
					)
				}
			}
		}()
	}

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
			return nil, nil, nil, fmt.Errorf("create agent thread record failed: %w", err)
		}
	}

	systemPrompt := profile.SystemPrompt + "\n\n任务: " + task

	h := harness.New(
		provider, systemPrompt, agentTools,
		o.db, sessionID,
		maxTurns, maxToolCallsPerTurn,
		permMode, permChecker,
		harnessOpts...,
	)

	governance := o.GovernancePolicy()
	bg := parentCtx
	if bg == nil {
		bg = context.Background()
	}
	ctx, cancel := context.WithTimeout(bg, time.Duration(governance.MaxDurationSeconds)*time.Second)
	defer cancel()
	activeRunKeys := []string{state.ID, state.ThreadID, threadID}
	if threadRec != nil {
		activeRunKeys = append(activeRunKeys, threadRec.ID)
	}
	activeRun, unregisterActiveRun := o.registerActiveRun(activeRunKeys, h, cancel)
	defer unregisterActiveRun()

	if o.db != nil && threadRec != nil {
		if err := o.db.UpdateAgentThreadStatus(threadRec.ID, types.AgentThreadRunning, "", ""); err != nil {
			slog.Warn("agent.thread_status_update_failed", "thread_id", threadRec.ID, "status", types.AgentThreadRunning, "error", err)
		}
		threadRec.Status = types.AgentThreadRunning
	}

	state.SetStatus(StatusRunning)
	start := time.Now()
	msgs := []types.Message{
		{Role: "user", Parts: []types.ContentPart{types.TextContent{Text: task}}},
	}
	finalMsgs, runErr := h.Run(ctx, msgs)
	elapsed := time.Since(start)

	var summary string
	var threadStatus types.AgentThreadStatus
	var errMsg string

	if runErr != nil {
		if activeRun != nil && activeRun.aborted.Load() {
			threadStatus = types.AgentThreadAborted
			errMsg = "user aborted"
		} else if ctx.Err() != nil {
			threadStatus = types.AgentThreadStopped
			errMsg = fmt.Sprintf("运行超时（%s）: %s", elapsed.Round(time.Second), runErr.Error())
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

	// ── Build RunArtifact ──
	var syncDiffStat string
	var syncDiffFiles []string
	var syncArtifactWorktree string
	if wtPath != "" && o.worktreeMgr != nil && h.HasMutatingToolCalls() {
		if df, dErr := o.worktreeMgr.DiffFiles(wtPath); dErr == nil {
			syncDiffFiles = df
			if len(df) > 0 {
				syncNeedsCleanup = false // keep worktree for review
				syncArtifactWorktree = wtPath
				if ds, dErr := o.worktreeMgr.DiffStat(wtPath); dErr == nil && ds != "" {
					syncDiffStat = ds
					summary = summary + "\n\n### 变更摘要\n```\n" + ds + "\n```"
				}
			}
		}
	}
	syncArtifact := BuildRunArtifact(ArtifactParams{
		ThreadID:      threadID,
		AgentName:     profile.Name,
		AgentRole:     profile.Role,
		Status:        threadStatus,
		DiffStat:      syncDiffStat,
		DiffFiles:     syncDiffFiles,
		Worktree:      syncArtifactWorktree,
		Summary:       summary,
		Error:         errMsg,
		FinalMessages: finalMsgs,
		DurationMs:    elapsed.Milliseconds(),
		StartedAt:     start,
		FinishedAt:    time.Now(),
	})
	if o.db != nil {
		if _, err := o.db.AppendSessionEvent(&types.SessionEvent{
			SessionID: sessionID,
			ThreadID:  threadID,
			Type:      types.SessionEventRunArtifact,
			Data:      syncArtifact,
		}); err != nil {
			slog.Warn("agent.session_event_append_failed", "thread_id", threadID, "event_type", types.SessionEventRunArtifact, "error", err)
		}
	}

	state.SetStatus(StatusStopped)
	if o.db != nil && threadRec != nil {
		if err := o.db.UpdateAgentThreadStatus(threadRec.ID, threadStatus, summary, errMsg); err != nil {
			slog.Warn("agent.thread_status_update_failed", "thread_id", threadRec.ID, "status", threadStatus, "error", err)
		}
		threadRec.Status = threadStatus
		threadRec.ResultSummary = summary
		threadRec.ErrorMessage = errMsg
	}
	o.registry.Unregister(state.ID)

	return state, threadRec, finalMsgs, runErr
}

// ============================================================================
// RunSequential — 串行编排: coordinator → workers → reviewer
// ============================================================================

// CoordinatedRun 一次完整编排运行的结果
type CoordinatedRun struct {
	SessionID      string
	ParentThreadID string
	Task           string
	Coordinator    *AgentResult
	Workers        []AgentResult
	Reviewer       *AgentResult
}

// RunSequential 执行 coordinator → workers → reviewer 串行链路
// 此方法会阻塞直到全部完成，适合在后台 goroutine 中调用
func (o *Orchestrator) RunSequential(
	provider harness.LLMProvider,
	allTools []tools.Tool,
	sessionID string,
	task string,
	maxTurns int,
	maxToolCallsPerTurn int,
	permMode types.PermissionMode,
	permChecker types.PermissionChecker,
) *CoordinatedRun {
	return o.RunSequentialContext(context.Background(), provider, allTools, sessionID, task, maxTurns, maxToolCallsPerTurn, permMode, permChecker)
}

func (o *Orchestrator) RunSequentialContext(
	parentCtx context.Context,
	provider harness.LLMProvider,
	allTools []tools.Tool,
	sessionID string,
	task string,
	maxTurns int,
	maxToolCallsPerTurn int,
	permMode types.PermissionMode,
	permChecker types.PermissionChecker,
) *CoordinatedRun {
	if parentCtx == nil {
		parentCtx = context.Background()
	}
	parentThreadID := fmt.Sprintf("run-%s", uuid.New().String()[:8])
	result := &CoordinatedRun{
		SessionID:      sessionID,
		ParentThreadID: parentThreadID,
		Task:           task,
	}
	if parentCtx.Err() != nil {
		return result
	}

	// Phase 1: Coordinator 分解任务
	coordState, coordThread, coordMsgs, coordErr := o.SpawnSyncContext(
		parentCtx,
		provider, allTools, sessionID, parentThreadID,
		"将以下任务分解为2-3个可并行的子任务。每行一个子任务，格式：\"- [角色] 任务描述\"。角色可选：worker/reviewer/tester/explorer。不要用表格，只返回清单:\n\n"+task,
		"coordinator", maxTurns, maxToolCallsPerTurn, permMode, permChecker,
	)
	if coordState != nil && coordThread != nil {
		result.Coordinator = &AgentResult{
			ThreadID:  coordThread.ThreadID,
			AgentName: coordThread.AgentName,
			AgentRole: coordThread.AgentRole,
			Status:    coordThread.Status,
			Summary:   coordThread.ResultSummary,
			Error:     coordThread.ErrorMessage,
		}
	}
	if parentCtx.Err() != nil {
		return result
	}

	// 解析 coordinator 输出为子任务
	subtasks := parseSubtasks(coordMsgs, task)
	if len(subtasks) == 0 {
		// 解析失败时，至少创建一个 worker 执行原任务
		subtasks = []subtask{{text: task, role: "worker"}}
	}

	// Phase 2: Workers 串行执行子任务（避免 SQLite 并发写冲突）
	if coordErr == nil || len(subtasks) > 0 {
		result.Workers = make([]AgentResult, len(subtasks))
		for i, st := range subtasks {
			if parentCtx.Err() != nil {
				return result
			}
			_, thread, _, wErr := o.SpawnSyncContext(
				parentCtx,
				provider, allTools, sessionID, parentThreadID,
				st.text, st.role,
				maxTurns, maxToolCallsPerTurn, permMode, permChecker,
			)
			if thread != nil {
				result.Workers[i] = AgentResult{
					ThreadID:  thread.ThreadID,
					AgentName: thread.AgentName,
					AgentRole: thread.AgentRole,
					Status:    thread.Status,
					Summary:   thread.ResultSummary,
					Error:     thread.ErrorMessage,
				}
			}
			_ = wErr
		}
	}
	if parentCtx.Err() != nil {
		return result
	}

	// Phase 3: Reviewer 质量审查
	reviewCtx := buildReviewContext(result, subtasks)
	_, reviewThread, _, _ := o.SpawnSyncContext(
		parentCtx,
		provider, allTools, sessionID, parentThreadID,
		reviewCtx,
		"reviewer", maxTurns, maxToolCallsPerTurn, permMode, permChecker,
	)
	if reviewThread != nil {
		result.Reviewer = &AgentResult{
			ThreadID:  reviewThread.ThreadID,
			AgentName: reviewThread.AgentName,
			AgentRole: reviewThread.AgentRole,
			Status:    reviewThread.Status,
			Summary:   reviewThread.ResultSummary,
			Error:     reviewThread.ErrorMessage,
		}
	}

	return result
}

// subtask 从 coordinator 输出中解析的子任务
type subtask struct {
	text string
	role string
}

// parseSubtasks 从 coordinator 的输出消息中提取子任务列表
// 合并所有 assistant 文本内容，避免只取最后一条消息导致截断
func parseSubtasks(msgs []types.Message, fallbackTask string) []subtask {
	var text string
	for _, msg := range msgs {
		if msg.Role != types.RoleAssistant {
			continue
		}
		for _, part := range msg.Parts {
			if tc, ok := part.(types.TextContent); ok && tc.Text != "" {
				text += tc.Text + "\n"
			}
		}
	}
	if text == "" {
		return nil
	}

	var tasks []subtask
	const maxSubtasks = 5
	lines := strings.Split(text, "\n")
	for _, line := range lines {
		if len(tasks) >= maxSubtasks {
			break
		}
		line = strings.TrimSpace(line)
		// 跳过空行、标题、表格分隔行
		if line == "" || strings.HasPrefix(line, "#") ||
			strings.HasPrefix(line, "---") || strings.HasPrefix(line, "===") ||
			strings.HasPrefix(line, "| #") || strings.HasPrefix(line, "|#") ||
			strings.Contains(line, "|---|---") {
			continue
		}
		// 处理 markdown 表格行: | 1 | **标题** — 描述 | worker |
		if strings.HasPrefix(line, "|") && strings.Count(line, "|") >= 3 {
			parts := strings.Split(line, "|")
			// 取第三个字段（索引2）作为任务描述
			if len(parts) >= 3 {
				cleaned := strings.TrimSpace(parts[2])
				cleaned = strings.TrimLeft(cleaned, "0123456789.-•*)> ")
				cleaned = strings.TrimSpace(cleaned)
				// 去除 markdown bold 标记
				cleaned = strings.ReplaceAll(cleaned, "**", "")
				if len([]rune(cleaned)) >= 4 {
					cleaned = stripRolePrefix(cleaned)
					tasks = append(tasks, subtask{text: cleaned, role: detectRole(cleaned)})
				}
			}
			continue
		}
		// 识别编号列表项: "1. xxx", "- xxx", "• xxx"
		cleaned := strings.TrimLeft(line, "0123456789.-•*)> ")
		cleaned = strings.TrimSpace(cleaned)
		// 去除 markdown bold
		cleaned = strings.ReplaceAll(cleaned, "**", "")
		if cleaned == "" || len([]rune(cleaned)) < 4 {
			continue
		}
		cleaned = stripRolePrefix(cleaned)
		tasks = append(tasks, subtask{text: cleaned, role: detectRole(cleaned)})
	}
	if len(tasks) == 0 && text != "" {
		// 取前 200 字符作为单个 fallback 任务
		t := text
		if len([]rune(t)) > 200 {
			t = string([]rune(t)[:200])
		}
		tasks = append(tasks, subtask{text: t, role: "worker"})
	}
	return tasks
}

// detectRole 从任务描述中推断推荐的 Agent 角色
// stripRolePrefix 去除任务描述中的 [role] 或 【role】 前缀
func stripRolePrefix(s string) string {
	// 匹配 "[worker] xxx" 或 "【worker】xxx" 模式
	if strings.HasPrefix(s, "[") {
		if idx := strings.Index(s, "]"); idx > 0 && idx < 20 {
			s = strings.TrimSpace(s[idx+len("]"):])
		}
	} else if strings.HasPrefix(s, "【") {
		if idx := strings.Index(s, "】"); idx > 0 && idx < 20 {
			s = strings.TrimSpace(s[idx+len("】"):])
		}
	}
	return s
}

func detectRole(text string) string {
	lower := strings.ToLower(text)
	if strings.Contains(lower, "review") || strings.Contains(lower, "审查") {
		return "reviewer"
	} else if strings.Contains(lower, "test") || strings.Contains(lower, "测试") {
		return "tester"
	} else if strings.Contains(lower, "explor") || strings.Contains(lower, "调研") {
		return "explorer"
	} else if strings.Contains(lower, "doc") || strings.Contains(lower, "文档") {
		return "docs"
	}
	return "worker"
}

// buildReviewContext 构建 reviewer 的审查上下文
func buildReviewContext(run *CoordinatedRun, subtasks []subtask) string {
	var b strings.Builder
	b.WriteString("审查以下多 Agent 编排执行结果:\n\n")
	b.WriteString("## 原始任务\n")
	b.WriteString(run.Task)
	b.WriteString("\n\n")

	if run.Coordinator != nil {
		b.WriteString("## Coordinator 拆解\n")
		b.WriteString(run.Coordinator.Summary)
		b.WriteString("\n\n")
	}

	b.WriteString("## Worker 执行结果\n")
	for i, w := range run.Workers {
		label := fmt.Sprintf("Worker %d", i+1)
		if i < len(subtasks) {
			label = subtasks[i].text
			if len([]rune(label)) > 60 {
				label = string([]rune(label)[:60]) + "..."
			}
		}
		icon := "✓"
		if w.Status == types.AgentThreadFailed {
			icon = "✗"
		}
		b.WriteString(fmt.Sprintf("- %s %s (%s): %s", icon, label, w.Status, w.Summary))
		if w.Error != "" {
			b.WriteString(fmt.Sprintf("\n  错误: %s", w.Error))
		}
		b.WriteString("\n")
	}

	b.WriteString("\n请给出审查结论：通过 / 需修改（附建议）/ 不通过（附原因）")
	return b.String()
}

func extractText(msg types.Message) string {
	for _, part := range msg.Parts {
		if tc, ok := part.(types.TextContent); ok && tc.Text != "" {
			return tc.Text
		}
	}
	return ""
}
