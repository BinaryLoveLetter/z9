package review

import (
	"encoding/json"
	"fmt"
	"time"
)

// ============================================================================
// 审查历史
// ============================================================================

// ReviewHistory 审查历史记录
type ReviewHistory struct {
	ID        string    `json:"id"`
	Timestamp time.Time `json:"timestamp"`
	Template  string    `json:"template"`
	Files     []string  `json:"files"`
	Summary   ReviewSummary `json:"summary"`
	Report    *ReviewReport `json:"report,omitempty"`
}

// ReviewHistoryStore 审查历史存储
type ReviewHistoryStore struct {
	history []ReviewHistory
}

// NewReviewHistoryStore 创建审查历史存储
func NewReviewHistoryStore() *ReviewHistoryStore {
	return &ReviewHistoryStore{
		history: make([]ReviewHistory, 0),
	}
}

// Add 添加审查历史
func (s *ReviewHistoryStore) Add(history ReviewHistory) {
	s.history = append(s.history, history)
}

// Get 获取审查历史
func (s *ReviewHistoryStore) Get(id string) (*ReviewHistory, error) {
	for _, h := range s.history {
		if h.ID == id {
			return &h, nil
		}
	}
	return nil, fmt.Errorf("history not found: %s", id)
}

// List 列出审查历史
func (s *ReviewHistoryStore) List(limit int) []ReviewHistory {
	if limit <= 0 || limit > len(s.history) {
		return s.history
	}
	return s.history[len(s.history)-limit:]
}

// Compare 对比两次审查
func (s *ReviewHistoryStore) Compare(id1, id2 string) (*ReviewComparison, error) {
	h1, err := s.Get(id1)
	if err != nil {
		return nil, err
	}

	h2, err := s.Get(id2)
	if err != nil {
		return nil, err
	}

	comparison := &ReviewComparison{
		ID1:       id1,
		ID2:       id2,
		Timestamp: time.Now(),
		Changes:   make([]ComparisonChange, 0),
	}

	// 对比文件列表
	files1 := make(map[string]bool)
	files2 := make(map[string]bool)
	for _, f := range h1.Files {
		files1[f] = true
	}
	for _, f := range h2.Files {
		files2[f] = true
	}

	// 新增文件
	for f := range files2 {
		if !files1[f] {
			comparison.Changes = append(comparison.Changes, ComparisonChange{
				Type: "added",
				File: f,
			})
		}
	}

	// 删除文件
	for f := range files1 {
		if !files2[f] {
			comparison.Changes = append(comparison.Changes, ComparisonChange{
				Type: "removed",
				File: f,
			})
		}
	}

	// 对比问题数量
	comparison.Summary = ComparisonSummary{
		Files1:     h1.Summary.TotalFiles,
		Files2:     h2.Summary.TotalFiles,
		Issues1:    h1.Summary.TotalIssues,
		Issues2:    h2.Summary.TotalIssues,
		Errors1:    h1.Summary.Errors,
		Errors2:    h2.Summary.Errors,
		Warnings1:  h1.Summary.Warnings,
		Warnings2:  h2.Summary.Warnings,
	}

	return comparison, nil
}

// ReviewComparison 审查对比结果
type ReviewComparison struct {
	ID1       string             `json:"id1"`
	ID2       string             `json:"id2"`
	Timestamp time.Time          `json:"timestamp"`
	Changes   []ComparisonChange `json:"changes"`
	Summary   ComparisonSummary  `json:"summary"`
}

// ComparisonChange 对比变化
type ComparisonChange struct {
	Type string `json:"type"` // added, removed, modified
	File string `json:"file"`
}

// ComparisonSummary 对比摘要
type ComparisonSummary struct {
	Files1    int `json:"files1"`
	Files2    int `json:"files2"`
	Issues1   int `json:"issues1"`
	Issues2   int `json:"issues2"`
	Errors1   int `json:"errors1"`
	Errors2   int `json:"errors2"`
	Warnings1 int `json:"warnings1"`
	Warnings2 int `json:"warnings2"`
}

// FormatComparison 格式化对比结果
func FormatComparison(comparison *ReviewComparison) string {
	var sb string

	sb += fmt.Sprintf("审查对比 #%s vs #%s\n\n", comparison.ID1, comparison.ID2)

	sb += "变化:\n"
	if len(comparison.Changes) == 0 {
		sb += "  无变化\n"
	}
	for _, change := range comparison.Changes {
		sb += fmt.Sprintf("  %s: %s\n", change.Type, change.File)
	}

	sb += "\n摘要:\n"
	sb += fmt.Sprintf("  文件数: %d → %d\n", comparison.Summary.Files1, comparison.Summary.Files2)
	sb += fmt.Sprintf("  问题数: %d → %d\n", comparison.Summary.Issues1, comparison.Summary.Issues2)
	sb += fmt.Sprintf("  错误: %d → %d\n", comparison.Summary.Errors1, comparison.Summary.Errors2)
	sb += fmt.Sprintf("  警告: %d → %d\n", comparison.Summary.Warnings1, comparison.Summary.Warnings2)

	return sb
}

// ComparisonToJSON 将对比结果转换为 JSON
func ComparisonToJSON(comparison *ReviewComparison) string {
	data, _ := json.MarshalIndent(comparison, "", "  ")
	return string(data)
}
