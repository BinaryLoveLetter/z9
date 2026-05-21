package commands

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/types"
)

// ============================================================================
// /history — 会话历史
// ============================================================================

type historyHandler struct{ svc *ServiceContext }

func (h *historyHandler) Handle(ctx context.Context, args []string, sessionCtx CommandContext) (CommandResult, error) {
	svc := h.svc
	if svc == nil {
		svc = sessionCtx.Services
	}
	if svc == nil || svc.SessionList == nil {
		return CommandResult{
			Content: "会话历史服务未初始化。\n当前会话: " + sessionCtx.SessionID,
			Action:  ActionContinue,
		}, nil
	}
	sessions, err := svc.SessionList()
	if err != nil {
		return CommandResult{Content: fmt.Sprintf("读取会话历史失败: %v", err), Action: ActionContinue}, nil
	}
	if len(args) > 0 {
		arg := strings.TrimSpace(args[0])
		if isHistoryRecommendArg(arg) {
			query := strings.TrimSpace(strings.Join(args[1:], " "))
			recommendations, err := recommendHistorySessions(svc, query, sessionCtx.SessionID, sessions, 5)
			if err != nil {
				return CommandResult{}, err
			}
			return CommandResult{Content: formatSessionRecommendations(query, recommendations), Action: ActionContinue}, nil
		}
		if arg == "" || arg == "list" {
			return CommandResult{Content: formatSessionHistory(sessions, sessionCtx.SessionID), Action: ActionContinue}, nil
		}
		if !looksLikeHistorySelector(arg, sessions) {
			return CommandResult{
				Content: formatSessionHistoryWithRecommendations(svc, sessions, sessionCtx),
				Action:  ActionContinue,
			}, nil
		}
		session, reason := resolveHistorySession(arg, sessions)
		if session == nil {
			return CommandResult{Content: reason, Action: ActionContinue}, nil
		}
		restorePrompt := strings.TrimSpace(strings.Join(args[1:], " "))
		metadata := map[string]any{
			"restore_session_id": session.ID,
		}
		if restorePrompt != "" {
			metadata["restore_prompt"] = restorePrompt
		}
		return CommandResult{
			Content:  fmt.Sprintf("恢复会话: %s\nID: %s", session.Title, session.ID),
			Metadata: metadata,
			Action:   ActionContinue,
		}, nil
	}
	return CommandResult{
		Content: formatSessionHistoryWithRecommendations(svc, sessions, sessionCtx),
		Action:  ActionContinue,
	}, nil
}

func isHistoryRecommendArg(arg string) bool {
	arg = strings.ToLower(strings.TrimSpace(arg))
	return arg == "recommend" || arg == "rec" || arg == "suggest" || arg == "match"
}

func looksLikeHistorySelector(arg string, sessions []types.Session) bool {
	if _, err := strconv.Atoi(arg); err == nil {
		return true
	}
	for _, session := range sessions {
		if session.ID == arg {
			return true
		}
	}
	if len(arg) < 8 {
		return false
	}
	for _, session := range sessions {
		if strings.HasPrefix(session.ID, arg) {
			return true
		}
	}
	return false
}

func recommendHistorySessions(svc *ServiceContext, query string, currentID string, sessions []types.Session, limit int) ([]SessionRecommendation, error) {
	if limit <= 0 {
		limit = 5
	}
	if svc != nil && svc.SessionRecommend != nil {
		return svc.SessionRecommend(query, currentID, limit)
	}
	return rankSessionsByQuery(query, currentID, sessions, limit), nil
}

func rankSessionsByQuery(query string, currentID string, sessions []types.Session, limit int) []SessionRecommendation {
	terms := historyTerms(query)
	out := make([]SessionRecommendation, 0, len(sessions))
	now := time.Now()
	for _, session := range sessions {
		if session.ID == currentID {
			continue
		}
		score := 0.0
		lowerTitle := strings.ToLower(session.Title)
		matches := 0
		for _, term := range terms {
			if strings.Contains(lowerTitle, term) {
				matches++
				score += 8
			}
		}
		if len(terms) > 0 && matches == 0 {
			continue
		}
		if session.MessageCount > 0 {
			score += 1
		}
		ageHours := now.Sub(session.UpdatedAt).Hours()
		if session.UpdatedAt.IsZero() {
			ageHours = 24 * 365
		}
		recency := 4.0 / (1.0 + ageHours/24.0)
		score += recency
		out = append(out, SessionRecommendation{
			Session: session,
			Score:   score,
			Reason:  recommendationReason(matches, len(terms), recency),
		})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Score == out[j].Score {
			return out[i].Session.UpdatedAt.After(out[j].Session.UpdatedAt)
		}
		return out[i].Score > out[j].Score
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}

func historyTerms(query string) []string {
	fields := strings.Fields(strings.ToLower(query))
	seen := map[string]struct{}{}
	out := make([]string, 0, len(fields))
	for _, field := range fields {
		field = strings.Trim(field, " \t\r\n.,;:!?()[]{}<>\"'`/\\|")
		if len([]rune(field)) < 2 {
			continue
		}
		if _, ok := seen[field]; ok {
			continue
		}
		seen[field] = struct{}{}
		out = append(out, field)
	}
	return out
}

func recommendationReason(matches int, total int, recency float64) string {
	parts := []string{}
	if total > 0 && matches > 0 {
		parts = append(parts, fmt.Sprintf("关键词匹配 %d/%d", matches, total))
	}
	if recency >= 2 {
		parts = append(parts, "最近更新")
	}
	if len(parts) == 0 {
		return "按最近会话排序"
	}
	return strings.Join(parts, "，")
}

func formatSessionRecommendations(query string, recommendations []SessionRecommendation) string {
	if len(recommendations) == 0 {
		if strings.TrimSpace(query) == "" {
			return "没有可推荐的历史会话。"
		}
		return fmt.Sprintf("没有找到与 %q 相关的历史会话。", query)
	}
	var b strings.Builder
	if strings.TrimSpace(query) == "" {
		b.WriteString("推荐历史会话\n\n")
	} else {
		fmt.Fprintf(&b, "与 %q 最相关的历史会话\n\n", query)
	}
	for i, rec := range recommendations {
		session := rec.Session
		title := strings.TrimSpace(session.Title)
		if title == "" {
			title = "未命名会话"
		}
		shortID := session.ID
		if len(shortID) > 8 {
			shortID = shortID[:8]
		}
		updated := session.UpdatedAt.Format("2006-01-02 15:04")
		fmt.Fprintf(&b, "%2d. %s  [%s]  分数:%.1f  消息:%d  更新:%s\n", i+1, title, shortID, rec.Score, session.MessageCount, updated)
		if rec.Reason != "" {
			fmt.Fprintf(&b, "    %s\n", rec.Reason)
		}
	}
	b.WriteString("\n使用 /sessions <序号或 session id> 恢复会话，或 /sessions <序号> <新任务> 直接继续。")
	return b.String()
}

func formatSessionHistoryWithRecommendations(svc *ServiceContext, sessions []types.Session, sessionCtx CommandContext) string {
	content := formatSessionHistory(sessions, sessionCtx.SessionID)
	query := historyDefaultQuery(sessionCtx)
	if query == "" {
		return content
	}
	recommendations, err := recommendHistorySessions(svc, query, sessionCtx.SessionID, sessions, 3)
	if err != nil || len(recommendations) == 0 {
		return content
	}
	return content + "\n\n" + formatSessionRecommendations(query, recommendations)
}

func historyDefaultQuery(sessionCtx CommandContext) string {
	input := strings.TrimSpace(sessionCtx.Input)
	fields := strings.Fields(input)
	if len(fields) > 1 {
		sub := strings.ToLower(strings.TrimSpace(fields[1]))
		if sub == "list" || sub == "ls" || isHistoryRecommendArg(sub) {
			input = ""
		} else {
			input = strings.Join(fields[1:], " ")
		}
	} else {
		input = ""
	}
	if input != "" {
		return input
	}
	for i := len(sessionCtx.Messages) - 1; i >= 0; i-- {
		msg := sessionCtx.Messages[i]
		if msg.Role != types.RoleUser {
			continue
		}
		for _, part := range msg.Parts {
			if text, ok := part.(types.TextContent); ok {
				if query := strings.TrimSpace(text.Text); query != "" {
					return query
				}
			}
		}
	}
	return ""
}

func formatSessionHistory(sessions []types.Session, currentID string) string {
	if len(sessions) == 0 {
		return "会话历史为空。"
	}
	var b strings.Builder
	b.WriteString("会话历史\n\n")
	limit := len(sessions)
	if limit > 20 {
		limit = 20
	}
	for i := 0; i < limit; i++ {
		session := sessions[i]
		marker := " "
		if session.ID == currentID {
			marker = "*"
		}
		title := strings.TrimSpace(session.Title)
		if title == "" {
			title = "未命名会话"
		}
		updated := session.UpdatedAt.Format("2006-01-02 15:04")
		shortID := session.ID
		if len(shortID) > 8 {
			shortID = shortID[:8]
		}
		fmt.Fprintf(&b, "%s %2d. %s  [%s]  消息:%d  更新:%s\n", marker, i+1, title, shortID, session.MessageCount, updated)
	}
	if len(sessions) > limit {
		fmt.Fprintf(&b, "\n仅显示最近 %d 个，会话总数: %d。\n", limit, len(sessions))
	}
	b.WriteString("\n使用 /sessions <序号或 session id> 恢复会话。")
	return b.String()
}

func resolveHistorySession(arg string, sessions []types.Session) (*types.Session, string) {
	if idx, err := strconv.Atoi(arg); err == nil {
		if idx >= 1 && idx <= len(sessions) {
			return &sessions[idx-1], ""
		}
		return nil, fmt.Sprintf("会话序号超出范围: %d", idx)
	}

	for i := range sessions {
		if sessions[i].ID == arg {
			return &sessions[i], ""
		}
	}

	var match *types.Session
	for i := range sessions {
		if strings.HasPrefix(sessions[i].ID, arg) {
			if match != nil {
				return nil, fmt.Sprintf("会话 ID 前缀不唯一: %s", arg)
			}
			match = &sessions[i]
		}
	}
	if match != nil {
		return match, ""
	}
	return nil, fmt.Sprintf("未找到会话: %s", arg)
}
