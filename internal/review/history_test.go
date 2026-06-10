package review

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestNewReviewHistoryStore(t *testing.T) {
	store := NewReviewHistoryStore()
	if store == nil {
		t.Fatal("NewReviewHistoryStore 不应返回 nil")
	}
	if len(store.history) != 0 {
		t.Error("新创建的 store 应为空")
	}
}

func TestReviewHistoryStore_AddAndGet(t *testing.T) {
	store := NewReviewHistoryStore()
	h := ReviewHistory{ID: "h1", Template: "security", Files: []string{"a.go"}}
	store.Add(h)

	got, err := store.Get("h1")
	if err != nil {
		t.Fatalf("Get 出错: %v", err)
	}
	if got.ID != "h1" {
		t.Errorf("ID = %q, want %q", got.ID, "h1")
	}
}

func TestReviewHistoryStore_Get_NotFound(t *testing.T) {
	store := NewReviewHistoryStore()
	_, err := store.Get("nonexistent")
	if err == nil {
		t.Error("不存在的 ID 应返回错误")
	}
}

func TestReviewHistoryStore_List_NoLimit(t *testing.T) {
	store := NewReviewHistoryStore()
	store.Add(ReviewHistory{ID: "h1"})
	store.Add(ReviewHistory{ID: "h2"})
	store.Add(ReviewHistory{ID: "h3"})

	list := store.List(0)
	if len(list) != 3 {
		t.Errorf("List(0) 返回 %d 条，want 3", len(list))
	}
}

func TestReviewHistoryStore_List_WithLimit(t *testing.T) {
	store := NewReviewHistoryStore()
	store.Add(ReviewHistory{ID: "h1"})
	store.Add(ReviewHistory{ID: "h2"})
	store.Add(ReviewHistory{ID: "h3"})

	list := store.List(2)
	if len(list) != 2 {
		t.Fatalf("List(2) 返回 %d 条，want 2", len(list))
	}
	// 应返回最后 2 条
	if list[0].ID != "h2" || list[1].ID != "h3" {
		t.Errorf("List(2) 返回的 ID 为 %q, %q，want h2, h3", list[0].ID, list[1].ID)
	}
}

func TestReviewHistoryStore_List_LimitExceedsTotal(t *testing.T) {
	store := NewReviewHistoryStore()
	store.Add(ReviewHistory{ID: "h1"})
	list := store.List(100)
	if len(list) != 1 {
		t.Errorf("limit 超出总数应返回全部，实际 %d 条", len(list))
	}
}

func TestReviewHistoryStore_Compare(t *testing.T) {
	store := NewReviewHistoryStore()
	store.Add(ReviewHistory{
		ID:     "h1",
		Files:  []string{"a.go", "b.go"},
		Summary: ReviewSummary{TotalFiles: 2, TotalIssues: 3, Errors: 1, Warnings: 2},
	})
	store.Add(ReviewHistory{
		ID:     "h2",
		Files:  []string{"b.go", "c.go"},
		Summary: ReviewSummary{TotalFiles: 2, TotalIssues: 5, Errors: 2, Warnings: 3},
	})

	comp, err := store.Compare("h1", "h2")
	if err != nil {
		t.Fatalf("Compare 出错: %v", err)
	}
	if comp.ID1 != "h1" || comp.ID2 != "h2" {
		t.Errorf("ID1=%q ID2=%q, want h1, h2", comp.ID1, comp.ID2)
	}
	// c.go 是新增，a.go 是删除
	addedCount := 0
	removedCount := 0
	for _, c := range comp.Changes {
		switch c.Type {
		case "added":
			addedCount++
		case "removed":
			removedCount++
		}
	}
	if addedCount != 1 {
		t.Errorf("新增文件数 = %d, want 1", addedCount)
	}
	if removedCount != 1 {
		t.Errorf("删除文件数 = %d, want 1", removedCount)
	}
}

func TestReviewHistoryStore_Compare_NotFound(t *testing.T) {
	store := NewReviewHistoryStore()
	store.Add(ReviewHistory{ID: "h1"})
	_, err := store.Compare("h1", "nonexistent")
	if err == nil {
		t.Error("不存在的 ID 应返回错误")
	}
}

func TestFormatComparison_WithChanges(t *testing.T) {
	comp := &ReviewComparison{
		ID1: "h1", ID2: "h2",
		Timestamp: time.Now(),
		Changes:   []ComparisonChange{{Type: "added", File: "c.go"}},
		Summary:   ComparisonSummary{Files1: 2, Files2: 3, Issues1: 1, Issues2: 2},
	}
	output := FormatComparison(comp)
	if !strings.Contains(output, "added") {
		t.Error("FormatComparison 应包含变化类型")
	}
}

func TestFormatComparison_NoChanges(t *testing.T) {
	comp := &ReviewComparison{
		ID1: "h1", ID2: "h2",
		Changes: []ComparisonChange{},
	}
	output := FormatComparison(comp)
	if !strings.Contains(output, "无变化") {
		t.Error("无变化时应包含 '无变化'")
	}
}

func TestComparisonToJSON(t *testing.T) {
	comp := &ReviewComparison{
		ID1: "h1", ID2: "h2",
		Changes: []ComparisonChange{},
	}
	output := ComparisonToJSON(comp)
	if !json.Valid([]byte(output)) {
		t.Errorf("输出不是合法 JSON: %q", output)
	}
}
