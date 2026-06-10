package commands

import (
	"strings"
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/types"
)

// ---------------------------------------------------------------------------
// isHistoryRecommendArg
// ---------------------------------------------------------------------------

func TestIsHistoryRecommendArg(t *testing.T) {
	tests := []struct {
		arg  string
		want bool
	}{
		{"recommend", true},
		{"RECOMMEND", true},
		{"rec", true},
		{"suggest", true},
		{"match", true},
		{"list", false},
		{"", false},
	}
	for _, tt := range tests {
		got := isHistoryRecommendArg(tt.arg)
		if got != tt.want {
			t.Errorf("isHistoryRecommendArg(%q) = %v, want %v", tt.arg, got, tt.want)
		}
	}
}

// ---------------------------------------------------------------------------
// looksLikeHistorySelector
// ---------------------------------------------------------------------------

func TestLooksLikeHistorySelector_Numeric(t *testing.T) {
	if !looksLikeHistorySelector("3", nil) {
		t.Fatal("numeric arg should be a selector")
	}
}

func TestLooksLikeHistorySelector_ExactID(t *testing.T) {
	sessions := []types.Session{{ID: "abc-123"}}
	if !looksLikeHistorySelector("abc-123", sessions) {
		t.Fatal("exact ID match should be a selector")
	}
}

func TestLooksLikeHistorySelector_PrefixID(t *testing.T) {
	sessions := []types.Session{{ID: "abcdefghijk"}}
	if !looksLikeHistorySelector("abcdefgh", sessions) {
		t.Fatal("prefix match with len>=8 should be a selector")
	}
}

func TestLooksLikeHistorySelector_ShortNonMatch(t *testing.T) {
	if looksLikeHistorySelector("xyz", nil) {
		t.Fatal("short non-matching string should not be a selector")
	}
}

// ---------------------------------------------------------------------------
// historyTerms
// ---------------------------------------------------------------------------

func TestHistoryTerms_Basic(t *testing.T) {
	terms := historyTerms("code review security")
	if len(terms) != 3 {
		t.Fatalf("expected 3 terms, got %d: %v", len(terms), terms)
	}
}

func TestHistoryTerms_ShortFiltered(t *testing.T) {
	terms := historyTerms("a b code")
	// "a" and "b" are single-rune, should be filtered
	if len(terms) != 1 || terms[0] != "code" {
		t.Fatalf("expected ['code'], got %v", terms)
	}
}

func TestHistoryTerms_Dedup(t *testing.T) {
	terms := historyTerms("code code review")
	if len(terms) != 2 {
		t.Fatalf("expected 2 unique terms, got %d: %v", len(terms), terms)
	}
}

func TestHistoryTerms_PunctuationStripped(t *testing.T) {
	terms := historyTerms("code, review! test.")
	if len(terms) != 3 {
		t.Fatalf("expected 3 terms after stripping, got %d: %v", len(terms), terms)
	}
}

// ---------------------------------------------------------------------------
// recommendationReason
// ---------------------------------------------------------------------------

func TestRecommendationReason_WithMatches(t *testing.T) {
	reason := recommendationReason(2, 3, 1.0)
	if !strings.Contains(reason, "2/3") {
		t.Fatalf("should contain match ratio, got: %q", reason)
	}
}

func TestRecommendationReason_Recent(t *testing.T) {
	reason := recommendationReason(0, 0, 3.0)
	if !strings.Contains(reason, "最近更新") {
		t.Fatalf("should mention recent update, got: %q", reason)
	}
}

func TestRecommendationReason_Default(t *testing.T) {
	reason := recommendationReason(0, 0, 0.5)
	if reason != "按最近会话排序" {
		t.Fatalf("expected default reason, got: %q", reason)
	}
}

// ---------------------------------------------------------------------------
// formatSessionHistory
// ---------------------------------------------------------------------------

func TestFormatSessionHistory_Empty(t *testing.T) {
	result := formatSessionHistory(nil, "")
	if result != "会话历史为空。" {
		t.Fatalf("expected empty message, got: %q", result)
	}
}

func TestFormatSessionHistory_WithData(t *testing.T) {
	sessions := []types.Session{
		{ID: "sess-12345678", Title: "Test Session", UpdatedAt: time.Now(), MessageCount: 5},
	}
	result := formatSessionHistory(sessions, "sess-12345678")
	if !strings.Contains(result, "Test Session") {
		t.Fatalf("should contain session title, got: %q", result)
	}
	if !strings.Contains(result, "*") {
		t.Fatalf("current session should be marked with *, got: %q", result)
	}
}

// ---------------------------------------------------------------------------
// formatSessionRecommendations
// ---------------------------------------------------------------------------

func TestFormatSessionRecommendations_Empty(t *testing.T) {
	result := formatSessionRecommendations("", nil)
	if !strings.Contains(result, "没有") {
		t.Fatalf("should mention no results, got: %q", result)
	}
}

func TestFormatSessionRecommendations_WithQuery(t *testing.T) {
	result := formatSessionRecommendations("test", nil)
	if !strings.Contains(result, "test") {
		t.Fatalf("should contain query, got: %q", result)
	}
}

func TestFormatSessionRecommendations_WithData(t *testing.T) {
	recs := []SessionRecommendation{
		{Session: types.Session{ID: "sess-1", Title: "Test", UpdatedAt: time.Now()}, Score: 5.0, Reason: "关键词匹配"},
	}
	result := formatSessionRecommendations("test", recs)
	if !strings.Contains(result, "Test") {
		t.Fatalf("should contain session title, got: %q", result)
	}
}

// ---------------------------------------------------------------------------
// resolveHistorySession
// ---------------------------------------------------------------------------

func TestResolveHistorySession_NumericIndex(t *testing.T) {
	sessions := []types.Session{{ID: "s1"}, {ID: "s2"}}
	sess, reason := resolveHistorySession("1", sessions)
	if sess == nil || sess.ID != "s1" {
		t.Fatalf("expected s1, got nil (reason: %q)", reason)
	}
}

func TestResolveHistorySession_IndexOutOfRange(t *testing.T) {
	sessions := []types.Session{{ID: "s1"}}
	_, reason := resolveHistorySession("5", sessions)
	if reason == "" {
		t.Fatal("out of range should return error reason")
	}
}

func TestResolveHistorySession_ExactID(t *testing.T) {
	sessions := []types.Session{{ID: "abc-123"}}
	sess, _ := resolveHistorySession("abc-123", sessions)
	if sess == nil || sess.ID != "abc-123" {
		t.Fatal("should find exact ID match")
	}
}

func TestResolveHistorySession_PrefixMatch(t *testing.T) {
	sessions := []types.Session{{ID: "abcdefghijk"}}
	sess, _ := resolveHistorySession("abcdef", sessions)
	if sess == nil {
		t.Fatal("should find prefix match")
	}
}

func TestResolveHistorySession_AmbiguousPrefix(t *testing.T) {
	sessions := []types.Session{{ID: "abc-111"}, {ID: "abc-222"}}
	_, reason := resolveHistorySession("abc", sessions)
	if !strings.Contains(reason, "不唯一") {
		t.Fatalf("should mention ambiguous prefix, got: %q", reason)
	}
}

func TestResolveHistorySession_NotFound(t *testing.T) {
	sessions := []types.Session{{ID: "xyz-1"}}
	_, reason := resolveHistorySession("abc", sessions)
	if !strings.Contains(reason, "未找到") {
		t.Fatalf("should mention not found, got: %q", reason)
	}
}

// ---------------------------------------------------------------------------
// rankSessionsByQuery
// ---------------------------------------------------------------------------

func TestRankSessionsByQuery(t *testing.T) {
	sessions := []types.Session{
		{ID: "s1", Title: "code review", UpdatedAt: time.Now()},
		{ID: "s2", Title: "bug fix", UpdatedAt: time.Now().Add(-48 * time.Hour)},
	}
	recs := rankSessionsByQuery("review", "current", sessions, 5)
	if len(recs) != 1 {
		t.Fatalf("expected 1 recommendation, got %d", len(recs))
	}
	if recs[0].Session.ID != "s1" {
		t.Fatalf("expected s1, got %s", recs[0].Session.ID)
	}
}

func TestRankSessionsByQuery_ExcludeCurrent(t *testing.T) {
	sessions := []types.Session{
		{ID: "current", Title: "current session", UpdatedAt: time.Now()},
	}
	recs := rankSessionsByQuery("", "current", sessions, 5)
	if len(recs) != 0 {
		t.Fatalf("should exclude current session, got %d", len(recs))
	}
}

// ---------------------------------------------------------------------------
// historyDefaultQuery
// ---------------------------------------------------------------------------

func TestHistoryDefaultQuery_FromInput(t *testing.T) {
	ctx := CommandContext{Input: "/history search terms here"}
	query := historyDefaultQuery(ctx)
	if query != "search terms here" {
		t.Fatalf("query = %q, want 'search terms here'", query)
	}
}

func TestHistoryDefaultQuery_ListSubcommand(t *testing.T) {
	ctx := CommandContext{Input: "/history list"}
	query := historyDefaultQuery(ctx)
	if query != "" {
		t.Fatalf("list subcommand should return empty query, got: %q", query)
	}
}

func TestHistoryDefaultQuery_FromMessages(t *testing.T) {
	ctx := CommandContext{
		Input: "/history",
		Messages: []types.Message{
			{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: "user question"}}},
		},
	}
	query := historyDefaultQuery(ctx)
	if query != "user question" {
		t.Fatalf("query = %q, want 'user question'", query)
	}
}

func TestHistoryDefaultQuery_Empty(t *testing.T) {
	ctx := CommandContext{Input: "/history"}
	query := historyDefaultQuery(ctx)
	if query != "" {
		t.Fatalf("empty context should return empty query, got: %q", query)
	}
}
