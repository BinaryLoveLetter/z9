package app

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/provider"
	"github.com/alaric-ai/alaric/internal/types"
	"github.com/alaric-ai/alaric/internal/vault"
)

func (s *webServer) recordRuntimeLog(kind, message string) {
	if s == nil {
		return
	}
	kind = strings.TrimSpace(kind)
	message = webRuntimeLogMessage(message)
	if kind == "" || message == "" {
		return
	}

	s.logsMu.Lock()
	defer s.logsMu.Unlock()
	s.logs = append(s.logs, webRuntimeLogEntry{Kind: kind, Message: message, At: time.Now()})
	if extra := len(s.logs) - webRuntimeLogLimit; extra > 0 {
		s.logs = append([]webRuntimeLogEntry(nil), s.logs[extra:]...)
	}
}

func (s *webServer) recordRuntimeEvent(evt map[string]any) {
	if s == nil || evt == nil {
		return
	}
	name, _ := evt["event"].(string)
	switch name {
	case "error":
		s.recordRuntimeLog("error", fmt.Sprintf("%v", evt["data"]))
	case "budget":
		s.recordRuntimeLog("error", fmt.Sprintf("%v", evt["data"]))
	}
}

func (s *webServer) recordTestHistory(summary *webTestSummary) {
	if s == nil || summary == nil {
		return
	}
	s.ensureHistoryLoaded()
	item := webHistoryTestRun{
		Command:  truncateForWebEvent(webRuntimeLogMessage(summary.Command), 160),
		Status:   truncateForWebEvent(summary.Status, 40),
		Packages: sanitizeWebTestPackages(summary.Packages, 12),
		Failures: sanitizeWebStrings(summary.Failures, webTestFailureLimit, 240),
		At:       time.Now().UnixMilli(),
	}
	if item.Status == "" {
		item.Status = "unknown"
	}
	s.historyMu.Lock()
	s.history.TestRuns = append([]webHistoryTestRun{item}, s.history.TestRuns...)
	if len(s.history.TestRuns) > webHistoryTestLimit {
		s.history.TestRuns = append([]webHistoryTestRun(nil), s.history.TestRuns[:webHistoryTestLimit]...)
	}
	s.history.UpdatedAt = item.At
	history := sanitizeWebHistorySummary(s.history)
	s.historyMu.Unlock()
	s.saveHistorySummary(history)
}

func (s *webServer) recordDiagnosticsHistory(list []commands.LSPDiagnostic) {
	if s == nil || len(list) == 0 {
		return
	}
	s.ensureHistoryLoaded()
	now := time.Now().UnixMilli()
	items := make([]webHistoryDiagnostic, 0, len(list))
	for _, diag := range list {
		item := webHistoryDiagnostic{
			File:     truncateForWebEvent(webRuntimeLogMessage(diag.File), 180),
			Line:     diag.Line,
			Column:   diag.Column,
			Severity: truncateForWebEvent(diag.Severity, 40),
			Message:  truncateForWebEvent(webRuntimeLogMessage(diag.Message), 240),
			At:       now,
		}
		if item.File == "" && item.Message == "" {
			continue
		}
		items = append(items, item)
		if len(items) >= webHistoryDiagnosticLimit {
			break
		}
	}
	if len(items) == 0 {
		return
	}
	s.historyMu.Lock()
	seen := make(map[string]struct{}, len(items)+len(s.history.Diagnostics))
	merged := make([]webHistoryDiagnostic, 0, len(items)+len(s.history.Diagnostics))
	for _, item := range items {
		key := webHistoryDiagnosticKey(item)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		merged = append(merged, item)
	}
	for _, item := range s.history.Diagnostics {
		key := webHistoryDiagnosticKey(item)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		merged = append(merged, item)
	}
	s.history.Diagnostics = merged
	if len(s.history.Diagnostics) > webHistoryDiagnosticLimit {
		s.history.Diagnostics = append([]webHistoryDiagnostic(nil), s.history.Diagnostics[:webHistoryDiagnosticLimit]...)
	}
	s.history.UpdatedAt = now
	history := sanitizeWebHistorySummary(s.history)
	s.historyMu.Unlock()
	s.saveHistorySummary(history)
}

func webHistoryDiagnosticKey(item webHistoryDiagnostic) string {
	return strings.Join([]string{
		item.File,
		strconv.Itoa(item.Line),
		strconv.Itoa(item.Column),
		item.Severity,
		item.Message,
	}, "\x00")
}

func (s *webServer) historySummary() webHistorySummary {
	out := webHistorySummary{TestRuns: []webHistoryTestRun{}, Diagnostics: []webHistoryDiagnostic{}, Process: []webProcessHealthPoint{}}
	if s == nil {
		return out
	}
	s.ensureHistoryLoaded()
	s.historyMu.Lock()
	defer s.historyMu.Unlock()
	out.UpdatedAt = s.history.UpdatedAt
	out.TestRuns = append([]webHistoryTestRun(nil), s.history.TestRuns...)
	out.Diagnostics = append([]webHistoryDiagnostic(nil), s.history.Diagnostics...)
	out.Process = append([]webProcessHealthPoint(nil), s.history.Process...)
	return out
}

func (s *webServer) ensureHistoryLoaded() {
	if s == nil {
		return
	}
	s.historyMu.Lock()
	if s.historyLoaded {
		s.historyMu.Unlock()
		return
	}
	s.historyLoaded = true
	s.historyMu.Unlock()

	history, err := s.loadHistorySummary()
	if err != nil {
		return
	}
	history = sanitizeWebHistorySummary(history)

	s.historyMu.Lock()
	defer s.historyMu.Unlock()
	if len(s.history.TestRuns) == 0 {
		s.history.TestRuns = history.TestRuns
	}
	if len(s.history.Diagnostics) == 0 {
		s.history.Diagnostics = history.Diagnostics
	}
	if len(s.history.Process) == 0 {
		s.history.Process = history.Process
	}
	if history.UpdatedAt > s.history.UpdatedAt {
		s.history.UpdatedAt = history.UpdatedAt
	}
}

func (s *webServer) loadHistorySummary() (webHistorySummary, error) {
	path := s.historyStorePath()
	if path == "" {
		return webHistorySummary{}, fmt.Errorf("history store path unavailable")
	}
	data, err := os.ReadFile(path) // #nosec G304 -- path is fixed to the history store under the configured data directory.
	if err != nil {
		return webHistorySummary{}, err
	}
	var store webHistoryStoreFile
	if err := json.Unmarshal(data, &store); err != nil {
		return webHistorySummary{}, err
	}
	if store.Version != 1 {
		return webHistorySummary{}, fmt.Errorf("unsupported history version")
	}
	return store.History, nil
}

func (s *webServer) saveHistorySummary(history webHistorySummary) {
	path := s.historyStorePath()
	if path == "" {
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return
	}
	store := webHistoryStoreFile{
		Version: 1,
		Project: truncateForWebEvent(webRuntimeLogMessage(s.webWorkingDir()), 240),
		History: sanitizeWebHistorySummary(history),
	}
	data, err := json.MarshalIndent(store, "", "  ")
	if err != nil {
		return
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0600); err != nil {
		return
	}
	if err := os.Rename(tmp, path); err != nil {
		slog.Warn("web_status: atomic rename failed, falling back to direct write", "path", path, "error", err)
		if writeErr := os.WriteFile(path, data, 0600); writeErr != nil {
			slog.Warn("web_status: fallback write failed", "path", path, "error", writeErr)
		}
		_ = os.Remove(tmp)
	}
}

func (s *webServer) historyStorePath() string {
	if s == nil {
		return ""
	}
	dataDir := ""
	if cfg := s.effectiveConfig(); cfg != nil && strings.TrimSpace(cfg.DataDir) != "" {
		dataDir = cfg.DataDir
	}
	if strings.TrimSpace(dataDir) == "" {
		return ""
	}
	project := strings.TrimSpace(s.webWorkingDir())
	if project == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(filepath.Clean(project)))
	name := hex.EncodeToString(sum[:])[:16] + ".json"
	return filepath.Join(dataDir, "web-history", name)
}

func sanitizeWebHistorySummary(in webHistorySummary) webHistorySummary {
	out := webHistorySummary{TestRuns: []webHistoryTestRun{}, Diagnostics: []webHistoryDiagnostic{}, Process: []webProcessHealthPoint{}, UpdatedAt: in.UpdatedAt}
	for i, run := range in.TestRuns {
		if i >= webHistoryTestLimit {
			break
		}
		item := webHistoryTestRun{
			Command:  truncateForWebEvent(webRuntimeLogMessage(run.Command), 160),
			Status:   truncateForWebEvent(run.Status, 40),
			Packages: sanitizeWebTestPackages(run.Packages, 12),
			Failures: sanitizeWebStrings(run.Failures, webTestFailureLimit, 240),
			At:       run.At,
		}
		if item.Status == "" {
			item.Status = "unknown"
		}
		if item.At == 0 {
			item.At = in.UpdatedAt
		}
		if item.At > out.UpdatedAt {
			out.UpdatedAt = item.At
		}
		out.TestRuns = append(out.TestRuns, item)
	}
	for i, diag := range in.Diagnostics {
		if i >= webHistoryDiagnosticLimit {
			break
		}
		item := webHistoryDiagnostic{
			File:     truncateForWebEvent(webRuntimeLogMessage(diag.File), 180),
			Line:     diag.Line,
			Column:   diag.Column,
			Severity: truncateForWebEvent(diag.Severity, 40),
			Message:  truncateForWebEvent(webRuntimeLogMessage(diag.Message), 240),
			At:       diag.At,
		}
		if item.File == "" && item.Message == "" {
			continue
		}
		if item.At == 0 {
			item.At = in.UpdatedAt
		}
		if item.At > out.UpdatedAt {
			out.UpdatedAt = item.At
		}
		out.Diagnostics = append(out.Diagnostics, item)
	}
	for i, point := range in.Process {
		if i >= webProcessHealthHistoryLimit {
			break
		}
		if point.At == 0 {
			point.At = in.UpdatedAt
		}
		if point.At == 0 {
			continue
		}
		if point.At > out.UpdatedAt {
			out.UpdatedAt = point.At
		}
		out.Process = append(out.Process, webProcessHealthPoint{
			At:               point.At,
			UptimeSeconds:    point.UptimeSeconds,
			Goroutines:       point.Goroutines,
			HeapAllocBytes:   point.HeapAllocBytes,
			RecentErrorCount: point.RecentErrorCount,
		})
	}
	return out
}

func sanitizeWebTestPackages(in []webTestPackageInfo, limit int) []webTestPackageInfo {
	if limit <= 0 || len(in) == 0 {
		return nil
	}
	if len(in) > limit {
		in = in[:limit]
	}
	out := make([]webTestPackageInfo, 0, len(in))
	for _, pkg := range in {
		out = append(out, webTestPackageInfo{
			Package:  truncateForWebEvent(webRuntimeLogMessage(pkg.Package), 180),
			Status:   truncateForWebEvent(pkg.Status, 40),
			Duration: truncateForWebEvent(pkg.Duration, 40),
		})
	}
	return out
}

func sanitizeWebStrings(in []string, limit, textLimit int) []string {
	if limit <= 0 || len(in) == 0 {
		return nil
	}
	if len(in) > limit {
		in = in[:limit]
	}
	out := make([]string, 0, len(in))
	for _, item := range in {
		text := truncateForWebEvent(webRuntimeLogMessage(item), textLimit)
		if text != "" {
			out = append(out, text)
		}
	}
	return out
}

func webRuntimeLogMessage(message string) string {
	message = strings.Join(strings.Fields(strings.TrimSpace(message)), " ")
	if message == "" {
		return ""
	}
	message = vault.ScrubSecrets(message)
	runes := []rune(message)
	if len(runes) > webRuntimeLogMaxLen {
		message = string(runes[:webRuntimeLogMaxLen]) + "..."
	}
	return message
}

func webFriendlyRuntimeError(message string) string {
	message = webRuntimeLogMessage(message)
	if message == "" {
		return ""
	}
	lower := strings.ToLower(message)
	if strings.Contains(lower, "401") || strings.Contains(lower, "authentication fails") || strings.Contains(lower, "authentication failed") || strings.Contains(lower, "unauthorized") {
		return "服务商认证失败。请检查当前进程可读取的服务商 API Key 环境变量，然后重启 Web 服务。"
	}
	return message
}

func (s *webServer) runtimeLogSummary(hooks commands.HookSummary) webLogSummary {
	out := webLogSummary{RecentErrors: []string{}}
	if len(hooks.Recent) > 0 {
		last := hooks.Recent[0]
		out.LastHook = strings.TrimSpace(strings.Join([]string{last.EventName, last.Outcome, last.Error}, " "))
	}
	if s == nil {
		return out
	}

	s.requests.Range(func(_, val any) bool {
		pr, ok := val.(*pollRequest)
		if !ok || pr == nil {
			return true
		}
		pr.mu.Lock()
		out.RecentPermissions += len(pr.permissions)
		pr.mu.Unlock()
		return true
	})

	s.logsMu.Lock()
	entries := append([]webRuntimeLogEntry(nil), s.logs...)
	s.logsMu.Unlock()
	for i := len(entries) - 1; i >= 0; i-- {
		entry := entries[i]
		switch entry.Kind {
		case "error":
			if len(out.RecentErrors) < 5 {
				out.RecentErrors = append(out.RecentErrors, entry.Message)
			}
		case "permission":
			if out.LastPermission == "" {
				out.LastPermission = entry.Message
			}
		}
	}
	return out
}

func (s *webServer) recordProcessHealthPoint(point webProcessHealthPoint) []webProcessHealthPoint {
	if s == nil || point.At == 0 {
		return nil
	}
	s.ensureHistoryLoaded()

	var history webHistorySummary
	shouldSave := false
	s.historyMu.Lock()
	if len(s.history.Process) == 0 || point.At-s.history.Process[0].At >= webProcessHealthSampleIntervalMs {
		s.history.Process = append([]webProcessHealthPoint{point}, s.history.Process...)
		if len(s.history.Process) > webProcessHealthHistoryLimit {
			s.history.Process = append([]webProcessHealthPoint(nil), s.history.Process[:webProcessHealthHistoryLimit]...)
		}
		if point.At > s.history.UpdatedAt {
			s.history.UpdatedAt = point.At
		}
		shouldSave = true
	}
	history = sanitizeWebHistorySummary(s.history)
	points := append([]webProcessHealthPoint(nil), history.Process...)
	s.historyMu.Unlock()

	if shouldSave {
		s.saveHistorySummary(history)
	}
	return points
}

func applyProcessHealthTrend(out *webProcessHealthSummary, points []webProcessHealthPoint, current webProcessHealthPoint) {
	if out == nil {
		return
	}
	out.HistoryCount = len(points)
	if len(points) == 0 {
		return
	}
	oldest := points[len(points)-1]
	out.GoroutineDelta = current.Goroutines - oldest.Goroutines
	out.HeapAllocDelta = uint64DeltaToInt64(current.HeapAllocBytes, oldest.HeapAllocBytes)
	if len(points) > 1 {
		out.TrendSummary = fmt.Sprintf(
			"最近 %d 个采样：Goroutine %+d，Heap %+0.1f MB。",
			len(points),
			out.GoroutineDelta,
			float64(out.HeapAllocDelta)/(1024*1024),
		)
	}
}

func uint64DeltaToInt64(current, oldest uint64) int64 {
	if current >= oldest {
		delta := current - oldest
		if delta > math.MaxInt64 {
			return math.MaxInt64
		}
		return int64(delta)
	}
	delta := oldest - current
	if delta > math.MaxInt64 {
		return math.MinInt64
	}
	return -int64(delta)
}

func (s *webServer) processHealthSummary() webProcessHealthSummary {
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)

	startedAt := time.Time{}
	if s != nil {
		startedAt = s.startedAt
	}
	now := time.Now()
	uptimeSeconds := int64(0)
	startedAtUnix := int64(0)
	if !startedAt.IsZero() {
		startedAtUnix = startedAt.Unix()
		if startedAt.Before(now) {
			uptimeSeconds = int64(now.Sub(startedAt).Seconds())
		}
	}

	recentErrors := 0
	if s != nil {
		s.logsMu.Lock()
		for _, entry := range s.logs {
			if entry.Kind == "error" {
				recentErrors++
			}
		}
		s.logsMu.Unlock()
	}

	out := webProcessHealthSummary{
		Status:           "ok",
		Summary:          "Web 常驻进程运行中。",
		NextAction:       "继续观察 uptime、goroutine 和内存是否持续异常增长。",
		StartedAt:        startedAtUnix,
		UptimeSeconds:    uptimeSeconds,
		Goroutines:       runtime.NumGoroutine(),
		AllocBytes:       mem.Alloc,
		SysBytes:         mem.Sys,
		HeapAllocBytes:   mem.HeapAlloc,
		RecentErrorCount: recentErrors,
	}
	point := webProcessHealthPoint{
		At:               now.UnixMilli(),
		UptimeSeconds:    uptimeSeconds,
		Goroutines:       out.Goroutines,
		HeapAllocBytes:   out.HeapAllocBytes,
		RecentErrorCount: recentErrors,
	}
	applyProcessHealthTrend(&out, s.recordProcessHealthPoint(point), point)
	if recentErrors > 0 {
		out.Status = "attention"
		out.Summary = "Web 常驻进程最近记录过错误。"
		out.NextAction = "先查看最近错误摘要；如果错误数持续增加，再重启 Web 并复核日志。"
	}
	return out
}

func (s *webServer) sessionRuntimeStats(sessionID string) *webSessionRuntimeStats {
	if s.app == nil || s.app.DB == nil || sessionID == "" {
		return nil
	}
	database := s.app.DB
	session, err := database.GetSession(sessionID)
	if err != nil || session == nil {
		return nil
	}
	stats := &webSessionRuntimeStats{
		MessageCount: int(session.MessageCount),
		TokensUsed:   session.PromptTokens + session.CompletionTokens,
	}
	events, err := database.ListSessionEvents(sessionID, types.SessionEventFilter{Limit: 500})
	if err == nil {
		for _, evt := range events {
			switch evt.Type {
			case types.SessionEventAgentMessage:
				stats.TurnCount++
			case types.SessionEventAgentToolUse:
				stats.ToolCallCount++
			case types.SessionEventError:
				stats.ErrorCount++
			}
		}
	}
	threads, err := database.ListAgentThreads(sessionID)
	if err == nil {
		stats.AgentThreads = len(threads)
	}
	return stats
}

func (s *webServer) deepSeekLongSessionSummary(sessionID string, stats *webSessionRuntimeStats) webDeepSeekLongSessionSummary {
	out := webDeepSeekLongSessionSummary{
		Status:          "inactive",
		Summary:         "当前默认 Provider 不是 DeepSeek。",
		NextAction:      "切换到 DeepSeek 后再查看长会话专项建议。",
		Recommendations: []string{"仅在 DeepSeek 作为当前默认 Provider 时启用专项观察。"},
	}
	cfg := s.effectiveConfig()
	if cfg == nil {
		out.Summary = "模型配置不可用，无法判断 DeepSeek 长会话状态。"
		out.NextAction = "先确认本地配置已加载，再刷新健康面板。"
		return out
	}

	runtimeSummary := modelRuntimeSummaryForConfig(cfg)
	providerName := types.ModelProvider(runtimeSummary.Provider)
	if providerName == "" {
		providerName = cfg.DefaultProvider
	}
	out.Provider = string(providerName)
	out.Model = runtimeSummary.ModelID
	if out.Model == "" {
		out.Model = string(cfg.DefaultModel)
	}
	if providerName != types.ProviderDeepSeek && cfg.DefaultProvider != types.ProviderDeepSeek {
		if out.Provider == "" {
			out.Provider = string(cfg.DefaultProvider)
		}
		return out
	}

	out.Active = true
	out.Status = "ok"
	out.Summary = "DeepSeek 长会话观察已启用。"
	out.NextAction = "保持 system prompt 和稳定上下文顺序不变，持续观察上下文占用与缓存命中。"
	out.ContextWindow = deepSeekContextWindow(cfg)
	if stats != nil {
		out.SessionTokens = stats.TokensUsed
	}
	if out.ContextWindow > 0 && out.SessionTokens > 0 {
		out.ContextUsedRatio = float64(out.SessionTokens) / float64(out.ContextWindow)
	}

	if s != nil && s.app != nil && s.app.DB != nil && strings.TrimSpace(sessionID) != "" {
		sessionUsage, _, _ := s.app.DB.GetUsageSummary(sessionID)
		out.Calls = sessionUsage.Calls
		out.InputTokens = sessionUsage.InputTokens
		out.CacheReadTokens = sessionUsage.CacheReadTokens
		out.CacheHitRate = sessionUsage.CacheHitRate
	}

	recommendations := []string{}
	if out.ContextWindow <= 0 {
		out.Status = "attention"
		recommendations = append(recommendations, "未配置 context_window，建议在本地配置中写入 DeepSeek 的真实上下文窗口。")
	}
	if out.ContextWindow > 0 && out.ContextUsedRatio >= 0.75 {
		out.Status = "attention"
		out.Summary = "DeepSeek 会话上下文占用偏高。"
		out.NextAction = "先运行 /compact 或减少重复日志、大文件上下文，再继续长任务。"
		recommendations = append(recommendations, "上下文占用超过 75%，继续长会话前建议压缩或裁剪重复上下文。")
	}
	if out.Calls > 0 && out.InputTokens > 0 && out.CacheHitRate < 0.10 {
		if out.Status == "ok" {
			out.Status = "attention"
			out.Summary = "DeepSeek 缓存命中偏低。"
			out.NextAction = "稳定 system prompt、工具说明和长上下文顺序，避免每轮重排。"
		}
		recommendations = append(recommendations, "缓存命中低于 10%，优先保持静态前缀稳定，减少无意义的上下文重排。")
	}
	if out.Calls == 0 && strings.TrimSpace(sessionID) != "" {
		recommendations = append(recommendations, "当前会话还没有 usage 记录；完成一次模型调用后再判断缓存命中。")
	}
	if len(recommendations) == 0 {
		recommendations = append(recommendations, "DeepSeek 长会话状态正常，继续按当前上下文组织方式推进。")
	}
	out.Recommendations = recommendations
	return out
}

func deepSeekContextWindow(cfg *config.Config) int64 {
	if cfg == nil {
		return 0
	}
	if pcfg, ok := cfg.Providers[types.ProviderDeepSeek]; ok {
		if pcfg.ContextWindow > 0 {
			return pcfg.ContextWindow
		}
		if pcfg.Model.ContextWindow > 0 {
			return pcfg.Model.ContextWindow
		}
	}
	if cfg.DefaultProvider != types.ProviderDeepSeek {
		return 0
	}
	if model, ok := cfg.Providers[cfg.DefaultProvider]; ok {
		if model.ContextWindow > 0 {
			return model.ContextWindow
		}
		if model.Model.ContextWindow > 0 {
			return model.Model.ContextWindow
		}
	}
	return 0
}

func webCredentialSummaryFor(cfg *config.Config) webCredentialSummary {
	out := webCredentialSummary{Provider: "unknown", Source: "unknown", Message: "凭据状态不可用"}
	if cfg == nil {
		return out
	}
	providerName := cfg.DefaultProvider
	if providerName == "" {
		return out
	}
	out.Provider = string(providerName)
	pcfg, ok := cfg.Providers[providerName]
	if !ok {
		out.Message = "服务商尚未初始化"
		return out
	}
	for _, d := range provider.DetectableProviders {
		if d.Provider == providerName {
			out.EnvVar = d.EnvAPIKey
			break
		}
	}
	if out.EnvVar == "" {
		out.Source = "not required"
		out.Loaded = true
		out.Message = "当前服务商不需要 API Key"
		return out
	}
	if strings.TrimSpace(pcfg.APIKey) != "" {
		out.Loaded = true
		out.Source = "loaded"
		if strings.TrimSpace(os.Getenv(out.EnvVar)) != "" {
			out.Message = out.EnvVar + " 已加载到当前 Web 进程"
		} else {
			out.Message = "凭据已从配置加载，但当前 Web 进程看不到对应环境变量"
		}
		return out
	}
	if strings.TrimSpace(os.Getenv(out.EnvVar)) != "" {
		out.Loaded = true
		out.Source = "loaded"
		out.Message = out.EnvVar + " 可用于当前 Web 进程"
		return out
	}
	out.Source = "missing"
	out.Message = out.EnvVar + " 未加载到当前 Web 进程。请在本地设置后重启 Web 服务。"
	return out
}

var (
	localToolsOnce  sync.Once
	localToolsCache []webLocalToolStatus
)

// detectLocalTools 检测本机工具路径（go/node/npm/git/gh）。
// 工具路径在进程生命周期内基本不变，用 sync.Once 缓存避免重复 LookPath 开销。
func detectLocalTools() []webLocalToolStatus {
	localToolsOnce.Do(func() {
		specs := []struct {
			name     string
			required bool
		}{
			{name: "go", required: true},
			{name: "node", required: true},
			{name: "npm", required: true},
			{name: "git", required: true},
			{name: "gh", required: false},
		}
		tools := make([]webLocalToolStatus, len(specs))
		var wg sync.WaitGroup
		wg.Add(len(specs))
		for i, tool := range specs {
			i, tool := i, tool
			go func() {
				defer wg.Done()
				_, err := exec.LookPath(tool.name)
				found := err == nil
				message := "已在 PATH 中找到"
				if !found && tool.required {
					message = "未在 PATH 中找到，相关本地验证可能不可用"
				} else if !found {
					message = "未在 PATH 中找到，仅影响可选功能"
				}
				tools[i] = webLocalToolStatus{
					Name:     tool.name,
					Required: tool.required,
					Found:    found,
					Message:  message,
				}
			}()
		}
		wg.Wait()
		localToolsCache = tools
	})
	return localToolsCache
}

func webLocalEnvironmentSummaryFor(cfg *config.Config) webLocalEnvironmentSummary {
	out := webLocalEnvironmentSummary{
		Status:       "ok",
		Summary:      "本机基础依赖已就绪。",
		NextAction:   "可以继续运行本地 Web 和常用验证命令。",
		Tools:        []webLocalToolStatus{},
		ProviderEnvs: []webProviderEnvVarStatus{},
	}
	out.Tools = detectLocalTools()
	for _, t := range out.Tools {
		if !t.Found {
			out.Missing = append(out.Missing, t.Name)
		}
	}

	currentProvider := types.ModelProvider("")
	if cfg != nil {
		currentProvider = cfg.DefaultProvider
	}
	for _, d := range provider.DetectableProviders {
		if strings.TrimSpace(d.EnvAPIKey) == "" {
			continue
		}
		loaded := strings.TrimSpace(os.Getenv(d.EnvAPIKey)) != ""
		current := currentProvider != "" && d.Provider == currentProvider
		if current && !loaded {
			out.Missing = append(out.Missing, d.EnvAPIKey)
		}
		out.ProviderEnvs = append(out.ProviderEnvs, webProviderEnvVarStatus{
			Provider: string(d.Provider),
			EnvVar:   d.EnvAPIKey,
			Loaded:   loaded,
			Current:  current,
		})
	}
	if len(out.Missing) > 0 {
		out.Status = "attention"
		out.Summary = "本机配置存在缺口。"
		out.NextAction = "先补齐缺失工具或当前 Provider 环境变量，再运行需要它们的任务。"
	}
	return out
}
