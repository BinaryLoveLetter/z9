package app

import (
	"database/sql"
	"errors"
	"fmt"
	"sort"

	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/goal"
	"github.com/alaric-ai/alaric/internal/hooks"
	"github.com/alaric-ai/alaric/internal/lsp"
	"github.com/alaric-ai/alaric/internal/mcp"
	"github.com/alaric-ai/alaric/internal/sandbox"
	"github.com/alaric-ai/alaric/internal/skills"
	"github.com/alaric-ai/alaric/internal/types"
)

// ============================================================================
// buildServiceContext — 构建命令服务上下文
// ============================================================================

func (a *App) buildServiceContext() *commands.ServiceContext {
	svc := &commands.ServiceContext{
		WorkingDir:      a.Config.WorkingDir,
		DefaultModel:    a.Config.DefaultModel,
		DefaultProvider: a.Config.DefaultProvider,
		ProviderList:    a.MultiProvider.List(),
		PermissionMode:  a.Config.PermissionMode,
		SandboxLevel:    a.SandboxManager.Level().String(),
		DBPath:          a.Config.DataDir,
		MaxTurns:        a.Config.MaxTurns,
		ModelRuntime: func() commands.ModelRuntimeSummary {
			return modelRuntimeSummaryForConfig(a.Config)
		},
		OnModelSwitch: func(modelID types.ModelID) error {
			a.Config.DefaultModel = modelID
			return nil
		},
		OnProviderSwitch: func(provider types.ModelProvider) error {
			a.Config.DefaultProvider = provider
			return nil
		},
		HookSummary: func() commands.HookSummary {
			return hookSummaryForCommands(a.HookEngine)
		},
		SkillSummary: func() commands.SkillSummary {
			return skillSummaryForCommands(a.SkillManager)
		},
		SandboxSummary: func() commands.SandboxSummary {
			return sandboxSummaryForCommands(a.SandboxManager)
		},
		LSPSummary: func() commands.LSPSummary {
			return lspSummaryForCommands(a.LSPManager)
		},
		MCPSummary: func() commands.MCPSummary {
			return mcpSummaryForCommands(a.MCPManager)
		},
	}

	if a.GoalManager != nil {
		if a.GoalScheduler != nil {
			svc.GoalScheduler = func() commands.GoalSchedulerSummary {
				return goalSchedulerSummaryForCommands(a.GoalScheduler)
			}
		}
		svc.GoalCreate = func(description string, tokenBudget uint32, sessionID string) (string, error) {
			if tokenBudget == 0 {
				tokenBudget = 100000
			}
			g := a.GoalManager.Create(description, tokenBudget, 0)
			if err := a.saveGoal(g, sessionID); err != nil {
				return "", err
			}
			return g.ID, nil
		}
		svc.GoalList = func() []commands.GoalInfo {
			if a.DB != nil {
				models, err := a.DB.ListGoals()
				if err == nil {
					out := make([]commands.GoalInfo, 0, len(models))
					for _, m := range models {
						g, sessionID, _, _ := goalFromModel(&m)
						if g == nil {
							continue
						}
						a.GoalManager.Upsert(g)
						snap := g.Snapshot()
						out = append(out, goalInfoFromSnapshot(snap, sessionID))
					}
					return out
				}
			}
			goals := a.GoalManager.List()
			out := make([]commands.GoalInfo, 0, len(goals))
			for _, g := range goals {
				snap := g.Snapshot()
				out = append(out, goalInfoFromSnapshot(snap, ""))
			}
			return out
		}
		svc.GoalResume = func(id string) (commands.GoalInfo, error) {
			var sessionID string
			g, err := a.findGoal(id)
			if err != nil {
				return commands.GoalInfo{}, err
			}
			if a.DB != nil {
				m, err := a.DB.GetGoal(id)
				if err == nil {
					g, sessionID, _, _ = goalFromModel(m)
					a.GoalManager.Upsert(g)
				} else if !errors.Is(err, sql.ErrNoRows) {
					return commands.GoalInfo{}, err
				}
			}
			snap := g.Snapshot()
			if snap.Status.IsTerminal() {
				return commands.GoalInfo{}, fmt.Errorf("goal status is %s and cannot resume", snap.Status)
			}
			if snap.Status.CanResume() {
				if err := g.Resume(); err != nil {
					return commands.GoalInfo{}, err
				}
			}
			if err := a.saveGoal(g, ""); err != nil {
				return commands.GoalInfo{}, err
			}
			snap = g.Snapshot()
			return goalInfoFromSnapshot(snap, sessionID), nil
		}
		svc.GoalComplete = func(id string) error {
			g, err := a.findGoal(id)
			if err != nil {
				return err
			}
			g.Complete()
			return a.saveGoal(g, "")
		}
		svc.GoalFail = func(id string, reason string) error {
			g, err := a.findGoal(id)
			if err != nil {
				return err
			}
			g.Fail(reason)
			return a.saveGoal(g, "")
		}
		svc.GoalStepAdd = func(goalID string, title string) (commands.GoalStepInfo, error) {
			g, err := a.findGoal(goalID)
			if err != nil {
				return commands.GoalStepInfo{}, err
			}
			step, err := g.AddStep(title)
			if err != nil {
				return commands.GoalStepInfo{}, err
			}
			if err := a.saveGoal(g, ""); err != nil {
				return commands.GoalStepInfo{}, err
			}
			return goalStepInfoFromStep(step), nil
		}
		svc.GoalStepUpdate = func(goalID string, stepID string, action string, detail string) (commands.GoalStepInfo, error) {
			g, err := a.findGoal(goalID)
			if err != nil {
				return commands.GoalStepInfo{}, err
			}
			switch action {
			case "start", "run":
				err = g.StartStep(stepID)
			case "done", "complete":
				err = g.CompleteStep(stepID)
			case "fail":
				err = g.FailStep(stepID, detail)
			case "skip":
				err = g.SkipStep(stepID, detail)
			case "retry":
				err = g.RetryStep(stepID)
			default:
				err = fmt.Errorf("unsupported step action: %s", action)
			}
			if err != nil {
				return commands.GoalStepInfo{}, err
			}
			if err := a.saveGoal(g, ""); err != nil {
				return commands.GoalStepInfo{}, err
			}
			for _, step := range g.Steps() {
				if step.ID == stepID {
					return goalStepInfoFromStep(step), nil
				}
			}
			return commands.GoalStepInfo{}, fmt.Errorf("step not found after update: %s", stepID)
		}
	}

	svc.GoalSetOutcome = func(goalID string, outcome string, rubric []goal.RubricItem, maxIterations int) error {
		g, err := a.findGoal(goalID)
		if err != nil {
			return err
		}
		if err := g.SetOutcome(outcome, rubric, maxIterations); err != nil {
			return err
		}
		return a.saveGoal(g, "")
	}

	svc.GoalEvaluate = func(goalID string) (*goal.EvaluationResult, error) {
		g, err := a.findGoal(goalID)
		if err != nil {
			return nil, err
		}
		eval := goal.NewEvaluator()
		result := eval.Evaluate(g)
		g.SetEvaluation(result)
		if err := a.saveGoal(g, ""); err != nil {
			return nil, err
		}
		return result, nil
	}

	if a.DB != nil {
		svc.SessionList = func() ([]types.Session, error) {
			return a.DB.ListSessions()
		}
		svc.SessionRecommend = func(query string, currentSessionID string, limit int) ([]commands.SessionRecommendation, error) {
			return a.recommendSessions(query, currentSessionID, limit)
		}
	}

	return svc
}

func hookSummaryForCommands(engine *hooks.Engine) commands.HookSummary {
	if engine == nil {
		return commands.HookSummary{
			ByEvent:  map[string]int{},
			Handlers: []commands.HookHandlerInfo{},
			Recent:   []commands.HookDiagnostic{},
		}
	}

	summary := engine.Summary()
	out := commands.HookSummary{
		TotalHandlers: summary.TotalHandlers,
		ByEvent:       make(map[string]int, len(summary.ByEvent)),
		Handlers:      make([]commands.HookHandlerInfo, 0, len(summary.Handlers)),
		Recent:        make([]commands.HookDiagnostic, 0, len(summary.Recent)),
	}
	for eventName, count := range summary.ByEvent {
		out.ByEvent[eventName] = count
	}
	for _, handler := range summary.Handlers {
		out.Handlers = append(out.Handlers, commands.HookHandlerInfo{
			EventName:  handler.EventName,
			ID:         handler.ID,
			Name:       handler.Name,
			Command:    handler.Command,
			SourcePath: handler.SourcePath,
			Timeout:    handler.Timeout,
			Profiles:   append([]string(nil), handler.Profiles...),
		})
	}
	for _, diag := range summary.Recent {
		out.Recent = append(out.Recent, commands.HookDiagnostic{
			EventName:  diag.EventName,
			Command:    diag.Command,
			SourcePath: diag.SourcePath,
			Outcome:    diag.Outcome,
			Message:    diag.Message,
			DurationMS: diag.DurationMS,
			Error:      diag.Error,
			StartedAt:  diag.StartedAt,
		})
	}
	return out
}

func skillSummaryForCommands(manager *skills.Manager) commands.SkillSummary {
	out := commands.SkillSummary{
		ByScope: map[string]int{},
		Skills:  []commands.SkillInfo{},
	}
	if manager == nil {
		return out
	}
	loaded := manager.List()
	out.TotalSkills = len(loaded)
	out.Skills = make([]commands.SkillInfo, 0, len(loaded))
	for _, skill := range loaded {
		scope := skill.Scope.String()
		out.ByScope[scope]++
		out.Skills = append(out.Skills, commands.SkillInfo{
			Name:        skill.Name,
			Path:        skill.Path,
			Scope:       scope,
			Description: skill.Description,
			WhenToUse:   skill.WhenToUse,
		})
	}
	return out
}

func sandboxSummaryForCommands(manager *sandbox.Manager) commands.SandboxSummary {
	if manager == nil {
		return commands.SandboxSummary{Level: "none", Driver: "none"}
	}
	status := manager.Status()
	return commands.SandboxSummary{
		Enabled:         status.Enabled,
		Level:           status.Level,
		Driver:          status.Driver,
		NativeAvailable: status.NativeAvailable,
		FallbackReason:  status.FallbackReason,
	}
}

func goalSchedulerSummaryForCommands(scheduler *goal.Scheduler) commands.GoalSchedulerSummary {
	if scheduler == nil {
		return commands.GoalSchedulerSummary{State: string(goal.SchedulerStopped)}
	}
	snap := scheduler.Snapshot()
	out := commands.GoalSchedulerSummary{
		State:       string(snap.State),
		Queued:      snap.Queued,
		LastTickAt:  snap.LastTickAt,
		LastRunAt:   snap.LastRunAt,
		LastRunErr:  snap.LastRunErr,
		QueuedGoals: make([]commands.GoalScheduledInfo, 0, len(snap.QueuedGoals)),
	}
	if snap.RunningGoal != nil {
		out.RunningGoal = &commands.GoalScheduledInfo{
			ID:          snap.RunningGoal.GoalID,
			Description: snap.RunningGoal.Description,
			Status:      string(snap.RunningGoal.Status),
			QueuedAt:    snap.RunningGoal.QueuedAt,
		}
	}
	for _, item := range snap.QueuedGoals {
		out.QueuedGoals = append(out.QueuedGoals, commands.GoalScheduledInfo{
			ID:          item.GoalID,
			Description: item.Description,
			Status:      string(item.Status),
			QueuedAt:    item.QueuedAt,
		})
	}
	return out
}

func lspSummaryForCommands(manager *lsp.Manager) commands.LSPSummary {
	if manager == nil {
		return commands.LSPSummary{}
	}
	status := manager.Status()
	out := commands.LSPSummary{
		ActiveServers:  status.ActiveServers,
		Disabled:       status.Disabled,
		Servers:        make([]commands.LSPServerInfo, 0, len(status.Servers)),
		OpenFiles:      append([]string(nil), status.OpenFiles...),
		LastRefreshAt:  status.LastRefreshAt,
		LastRefreshErr: status.LastRefreshErr,
	}
	for _, server := range status.Servers {
		out.Servers = append(out.Servers, commands.LSPServerInfo{
			Name:         server.Name,
			LanguageID:   server.LanguageID,
			Command:      server.Command,
			Enabled:      server.Enabled,
			Active:       server.Active,
			Source:       server.Source,
			FilePatterns: append([]string(nil), server.FilePatterns...),
			LastError:    server.LastError,
		})
	}
	if summary := manager.BuildDiagnosticsSummary(); summary != nil {
		out.ErrorCount = summary.ErrorCount
		out.WarningCount = summary.WarningCount
		for _, file := range summary.Files {
			for _, diag := range file.Errors {
				out.Diagnostics = append(out.Diagnostics, commands.LSPDiagnostic{
					File:     file.Path,
					Line:     diag.Line + 1,
					Column:   diag.Column + 1,
					Severity: "error",
					Message:  diag.Message,
				})
			}
			for _, diag := range file.Warnings {
				out.Diagnostics = append(out.Diagnostics, commands.LSPDiagnostic{
					File:     file.Path,
					Line:     diag.Line + 1,
					Column:   diag.Column + 1,
					Severity: "warning",
					Message:  diag.Message,
				})
			}
		}
		if len(out.Diagnostics) > 20 {
			out.Diagnostics = out.Diagnostics[:20]
		}
	}
	return out
}

func mcpSummaryForCommands(manager *mcp.Manager) commands.MCPSummary {
	out := commands.MCPSummary{Servers: []commands.MCPServerInfo{}}
	if manager == nil {
		return out
	}
	status := manager.Status()
	out.Configured = status.Configured
	out.Connected = status.Connected
	out.ToolCount = status.ToolCount
	out.ResourceCount = status.ResourceCount
	out.PromptCount = status.PromptCount
	out.LastError = status.LastError
	out.Servers = make([]commands.MCPServerInfo, 0, len(status.Servers))
	for _, server := range status.Servers {
		out.Servers = append(out.Servers, commands.MCPServerInfo{
			Name:          server.Name,
			Command:       server.Command,
			Enabled:       server.Enabled,
			Connected:     server.Connected,
			ToolCount:     server.ToolCount,
			ResourceCount: server.ResourceCount,
			PromptCount:   server.PromptCount,
			LastError:     server.LastError,
			StartedAt:     server.StartedAt,
			ServerName:    server.ServerName,
			Version:       server.Version,
		})
	}
	sort.Slice(out.Servers, func(i, j int) bool {
		return out.Servers[i].Name < out.Servers[j].Name
	})
	return out
}
