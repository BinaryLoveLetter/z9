package app

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/goal"
)

// ---------------------------------------------------------------------------
// goalToModel
// ---------------------------------------------------------------------------

func TestGoalToModel_Nil(t *testing.T) {
	m, err := goalToModel(nil, "sess")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m != nil {
		t.Fatalf("expected nil, got %+v", m)
	}
}

func TestGoalToModel_ZeroTime(t *testing.T) {
	g := goal.FromSnapshot(goal.Snapshot{
		ID:          "g-zero-time",
		Description: "zero time goal",
		Status:      goal.StatusActive,
	})
	m, err := goalToModel(g, "sess1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m == nil {
		t.Fatal("expected non-nil model")
	}
	// 零值时间应被替换为 time.Now()
	if m.StartedAtUnix == 0 {
		t.Fatal("StartedAtUnix should not be zero when input time is zero")
	}
	if m.LastActiveAtUnix == 0 {
		t.Fatal("LastActiveAtUnix should not be zero when input time is zero")
	}
}

func TestGoalToModel_NonZeroTime(t *testing.T) {
	now := time.Now()
	g := goal.FromSnapshot(goal.Snapshot{
		ID:     "g-nonzero-time",
		Status: goal.StatusActive,
		Accounting: goal.Accounting{
			StartedAt:    now,
			LastActiveAt: now,
		},
	})
	m, err := goalToModel(g, "sess2")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m.StartedAtUnix != now.Unix() {
		t.Fatalf("StartedAtUnix = %d, want %d", m.StartedAtUnix, now.Unix())
	}
	if m.LastActiveAtUnix != now.Unix() {
		t.Fatalf("LastActiveAtUnix = %d, want %d", m.LastActiveAtUnix, now.Unix())
	}
}

func TestGoalToModel_FullFields(t *testing.T) {
	now := time.Now()
	evalResult := &goal.EvaluationResult{
		Score:            0.85,
		Passed:           true,
		Gaps:             []goal.Gap{{Criterion: "coverage", Score: 0.5, Required: 0.8, Message: "insufficient"}},
		SuggestedActions: []string{"add tests"},
		EvaluatedAt:      now,
	}
	g := goal.FromSnapshot(goal.Snapshot{
		ID:     "g-full",
		Status: goal.StatusActive,
		Accounting: goal.Accounting{
			StartedAt:     now,
			LastActiveAt:  now,
			TurnCount:     5,
			ToolCallCount: 7,
			TokenCount:    100,
			TokenBudget:   1000,
			WallClock:     30 * time.Second,
			TimeBudget:    time.Hour,
		},
		ParentID:           "parent-1",
		CheckpointData:     "ckpt-data",
		CheckpointToken:    42,
		OutcomeDescription: "outcome text",
		Rubric: []goal.RubricItem{
			{Criterion: "quality", Weight: 0.5, PassThreshold: 0.7},
		},
		MaxIterations:    3,
		IterationCount:   1,
		EvaluationResult: evalResult,
		LastRunID:        "run-full",
		Steps: []goal.GoalStep{
			{ID: "s1", Title: "step1", Status: goal.GoalStepComplete, CreatedAt: now, UpdatedAt: now},
		},
	})

	m, err := goalToModel(g, "sess-full")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// 验证基础字段
	if m.SessionID != "sess-full" {
		t.Fatalf("SessionID = %q, want %q", m.SessionID, "sess-full")
	}
	if m.TurnCount != 5 || m.ToolCallCount != 7 || m.TokenCount != 100 || m.TokenBudget != 1000 {
		t.Fatalf("accounting mismatch: TurnCount=%d ToolCallCount=%d TokenCount=%d TokenBudget=%d", m.TurnCount, m.ToolCallCount, m.TokenCount, m.TokenBudget)
	}
	if m.LastRunID != "run-full" {
		t.Fatalf("LastRunID = %q", m.LastRunID)
	}
	if m.WallClockMS != int64(30*time.Second/time.Millisecond) {
		t.Fatalf("WallClockMS = %d, want %d", m.WallClockMS, 30000)
	}
	if m.ParentID != "parent-1" {
		t.Fatalf("ParentID = %q", m.ParentID)
	}
	if m.CheckpointData != "ckpt-data" || m.CheckpointToken != 42 {
		t.Fatalf("checkpoint mismatch: data=%q token=%d", m.CheckpointData, m.CheckpointToken)
	}
	if m.OutcomeDescription != "outcome text" {
		t.Fatalf("OutcomeDescription = %q", m.OutcomeDescription)
	}
	if m.MaxIterations != 3 || m.IterationCount != 1 {
		t.Fatalf("iterations: max=%d count=%d", m.MaxIterations, m.IterationCount)
	}

	// 验证 JSON 字段非空且可反序列化
	if m.StepsJSON == "" {
		t.Fatal("StepsJSON should not be empty")
	}
	var steps []goal.GoalStep
	if err := json.Unmarshal([]byte(m.StepsJSON), &steps); err != nil {
		t.Fatalf("unmarshal steps: %v", err)
	}
	if len(steps) != 1 || steps[0].ID != "s1" {
		t.Fatalf("steps mismatch: %+v", steps)
	}

	if m.RubricJSON == "" {
		t.Fatal("RubricJSON should not be empty")
	}
	var rubric []goal.RubricItem
	if err := json.Unmarshal([]byte(m.RubricJSON), &rubric); err != nil {
		t.Fatalf("unmarshal rubric: %v", err)
	}
	if len(rubric) != 1 || rubric[0].Criterion != "quality" {
		t.Fatalf("rubric mismatch: %+v", rubric)
	}

	if m.EvaluationJSON == "" {
		t.Fatal("EvaluationJSON should not be empty")
	}
	var eval goal.EvaluationResult
	if err := json.Unmarshal([]byte(m.EvaluationJSON), &eval); err != nil {
		t.Fatalf("unmarshal evaluation: %v", err)
	}
	if eval.Score != 0.85 || !eval.Passed {
		t.Fatalf("evaluation mismatch: %+v", eval)
	}
}

// ---------------------------------------------------------------------------
// goalFromModel
// ---------------------------------------------------------------------------

func TestGoalFromModel_Nil(t *testing.T) {
	g, sid, ca, ua := goalFromModel(nil)
	if g != nil || sid != "" || !ca.IsZero() || !ua.IsZero() {
		t.Fatalf("expected nil/zero, got g=%v sid=%q ca=%v ua=%v", g, sid, ca, ua)
	}
}

func TestGoalFromModel_InvalidStepsJSON(t *testing.T) {
	m := &db.GoalModel{
		ID:        "g-bad-steps",
		StepsJSON: "{invalid json",
	}
	g, _, _, _ := goalFromModel(m)
	if g == nil {
		t.Fatal("expected non-nil goal even with invalid steps JSON")
	}
	if len(g.Steps()) != 0 {
		t.Fatalf("expected empty steps on unmarshal failure, got %d", len(g.Steps()))
	}
}

func TestGoalFromModel_InvalidRubricJSON(t *testing.T) {
	m := &db.GoalModel{
		ID:         "g-bad-rubric",
		RubricJSON: "{invalid json",
	}
	g, _, _, _ := goalFromModel(m)
	if g == nil {
		t.Fatal("expected non-nil goal even with invalid rubric JSON")
	}
	if len(g.Snapshot().Rubric) != 0 {
		t.Fatalf("expected empty rubric on unmarshal failure, got %d", len(g.Snapshot().Rubric))
	}
}

func TestGoalFromModel_InvalidEvaluationJSON(t *testing.T) {
	m := &db.GoalModel{
		ID:             "g-bad-eval",
		EvaluationJSON: "{invalid json",
	}
	g, _, _, _ := goalFromModel(m)
	if g == nil {
		t.Fatal("expected non-nil goal even with invalid evaluation JSON")
	}
	if g.Snapshot().EvaluationResult != nil {
		t.Fatalf("expected nil evaluation on unmarshal failure, got %+v", g.Snapshot().EvaluationResult)
	}
}

func TestGoalFromModel_ValidEvaluationJSON(t *testing.T) {
	evalJSON := `{"score":0.9,"passed":true,"gaps":[{"criterion":"test","score":0.5,"required":0.8,"message":"gap"}],"suggested_actions":["fix"],"evaluated_at":"2024-01-01T00:00:00Z"}`
	m := &db.GoalModel{
		ID:             "g-valid-eval",
		SessionID:      "sess-eval",
		EvaluationJSON: evalJSON,
		CreatedAtUnix:  1700000000,
		UpdatedAtUnix:  1700000001,
	}
	g, sid, ca, ua := goalFromModel(m)
	if g == nil {
		t.Fatal("expected non-nil goal")
	}
	if sid != "sess-eval" {
		t.Fatalf("SessionID = %q, want %q", sid, "sess-eval")
	}
	if ca.IsZero() || ua.IsZero() {
		t.Fatalf("timestamps should not be zero: created=%v updated=%v", ca, ua)
	}
	snap := g.Snapshot()
	if snap.EvaluationResult == nil {
		t.Fatal("expected non-nil evaluation result")
	}
	if snap.EvaluationResult.Score != 0.9 || !snap.EvaluationResult.Passed {
		t.Fatalf("evaluation mismatch: %+v", snap.EvaluationResult)
	}
	if len(snap.EvaluationResult.Gaps) != 1 {
		t.Fatalf("gaps length = %d, want 1", len(snap.EvaluationResult.Gaps))
	}
}

func TestGoalFromModel_EmptyJSONFields(t *testing.T) {
	m := &db.GoalModel{
		ID:     "g-empty-json",
		Status: string(goal.StatusActive),
	}
	g, _, _, _ := goalFromModel(m)
	if g == nil {
		t.Fatal("expected non-nil goal")
	}
	snap := g.Snapshot()
	if len(snap.Steps) != 0 {
		t.Fatalf("expected empty steps, got %d", len(snap.Steps))
	}
	if len(snap.Rubric) != 0 {
		t.Fatalf("expected empty rubric, got %d", len(snap.Rubric))
	}
	if snap.EvaluationResult != nil {
		t.Fatalf("expected nil evaluation, got %+v", snap.EvaluationResult)
	}
}

// ---------------------------------------------------------------------------
// marshalGoalStepsJSON
// ---------------------------------------------------------------------------

func TestMarshalGoalStepsJSON_Empty(t *testing.T) {
	s, err := marshalGoalStepsJSON(nil)
	if err != nil || s != "" {
		t.Fatalf("expected empty string and nil error, got s=%q err=%v", s, err)
	}
}

func TestMarshalGoalStepsJSON_NonEmpty(t *testing.T) {
	now := time.Now()
	steps := []goal.GoalStep{
		{ID: "s1", Title: "step1", Status: goal.GoalStepPending, CreatedAt: now, UpdatedAt: now},
	}
	s, err := marshalGoalStepsJSON(steps)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s == "" {
		t.Fatal("expected non-empty JSON string")
	}
	var parsed []goal.GoalStep
	if err := json.Unmarshal([]byte(s), &parsed); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(parsed) != 1 || parsed[0].ID != "s1" {
		t.Fatalf("parsed mismatch: %+v", parsed)
	}
}

// ---------------------------------------------------------------------------
// marshalGoalRubricJSON
// ---------------------------------------------------------------------------

func TestMarshalGoalRubricJSON_Empty(t *testing.T) {
	s, err := marshalGoalRubricJSON(nil)
	if err != nil || s != "" {
		t.Fatalf("expected empty string and nil error, got s=%q err=%v", s, err)
	}
}

func TestMarshalGoalRubricJSON_NonEmpty(t *testing.T) {
	rubric := []goal.RubricItem{
		{Criterion: "quality", Weight: 0.6, PassThreshold: 0.7},
	}
	s, err := marshalGoalRubricJSON(rubric)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s == "" {
		t.Fatal("expected non-empty JSON string")
	}
	var parsed []goal.RubricItem
	if err := json.Unmarshal([]byte(s), &parsed); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(parsed) != 1 || parsed[0].Criterion != "quality" {
		t.Fatalf("parsed mismatch: %+v", parsed)
	}
}

// ---------------------------------------------------------------------------
// marshalGoalEvaluationJSON
// ---------------------------------------------------------------------------

func TestMarshalGoalEvaluationJSON_Nil(t *testing.T) {
	s, err := marshalGoalEvaluationJSON(nil)
	if err != nil || s != "" {
		t.Fatalf("expected empty string and nil error, got s=%q err=%v", s, err)
	}
}

func TestMarshalGoalEvaluationJSON_NonNil(t *testing.T) {
	eval := &goal.EvaluationResult{
		Score:       0.95,
		Passed:      true,
		EvaluatedAt: time.Now(),
	}
	s, err := marshalGoalEvaluationJSON(eval)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s == "" {
		t.Fatal("expected non-empty JSON string")
	}
	var parsed goal.EvaluationResult
	if err := json.Unmarshal([]byte(s), &parsed); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if parsed.Score != 0.95 || !parsed.Passed {
		t.Fatalf("parsed mismatch: %+v", parsed)
	}
}

// ---------------------------------------------------------------------------
// findGoal
// ---------------------------------------------------------------------------

func TestFindGoal_EmptyID(t *testing.T) {
	a := &App{GoalManager: goal.NewManager()}
	_, err := a.findGoal("")
	if err == nil {
		t.Fatal("expected error for empty ID")
	}
}

func TestFindGoal_InManager(t *testing.T) {
	manager := goal.NewManager()
	g := manager.Create("in manager", 1000, time.Hour)
	a := &App{GoalManager: manager}

	found, err := a.findGoal(g.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if found.ID != g.ID {
		t.Fatalf("found.ID = %q, want %q", found.ID, g.ID)
	}
}

func TestFindGoal_InDBNotInManager(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	defer database.Close()

	// 先创建 session 以满足外键约束
	session, err := database.CreateSession(nil, "find-goal-session", "")
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}

	// 直接向 DB 写入一个 goal，不经过 Manager
	g := goal.NewGoal("from db", 1000, time.Hour)
	g.Pause()
	model, err := goalToModel(g, session.ID)
	if err != nil {
		t.Fatalf("goalToModel: %v", err)
	}
	if err := database.SaveGoal(model); err != nil {
		t.Fatalf("SaveGoal: %v", err)
	}

	// 构造 App：DB 有数据，但 GoalManager 为空（不调用 loadPersistedGoals）
	a := &App{
		DB:          database,
		GoalManager: goal.NewManager(),
	}

	found, err := a.findGoal(g.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if found == nil {
		t.Fatal("expected non-nil goal")
	}
	if found.Description != "from db" {
		t.Fatalf("Description = %q, want %q", found.Description, "from db")
	}

	// 验证 GoalManager 已被 upsert
	if _, ok := a.GoalManager.Get(g.ID); !ok {
		t.Fatal("goal should be upserted into GoalManager after DB lookup")
	}
}

func TestFindGoal_DBError(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	// 关闭 DB，使后续 GetGoal 返回错误
	database.Close()

	a := &App{
		DB:          database,
		GoalManager: goal.NewManager(),
	}
	_, err = a.findGoal("some-id")
	if err == nil {
		t.Fatal("expected error from closed DB")
	}
}

func TestFindGoal_NotFound(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	defer database.Close()

	a := &App{
		DB:          database,
		GoalManager: goal.NewManager(),
	}
	_, err = a.findGoal("nonexistent-id")
	if err == nil {
		t.Fatal("expected error for non-existent goal")
	}
}

// ---------------------------------------------------------------------------
// bindGoalFromMetadata
// ---------------------------------------------------------------------------

func TestBindGoalFromMetadata_NilApp(t *testing.T) {
	var a *App
	err := a.bindGoalFromMetadata(map[string]any{"goal_id": "g1"}, "sess")
	if err != nil {
		t.Fatalf("expected nil error for nil App, got %v", err)
	}
}

func TestBindGoalFromMetadata_EmptySessionID(t *testing.T) {
	a := &App{GoalManager: goal.NewManager()}
	err := a.bindGoalFromMetadata(map[string]any{"goal_id": "g1"}, "")
	if err != nil {
		t.Fatalf("expected nil error for empty sessionID, got %v", err)
	}
}

func TestBindGoalFromMetadata_NilMetadata(t *testing.T) {
	a := &App{GoalManager: goal.NewManager()}
	err := a.bindGoalFromMetadata(nil, "sess")
	if err != nil {
		t.Fatalf("expected nil error for nil metadata, got %v", err)
	}
}

func TestBindGoalFromMetadata_NoGoalID(t *testing.T) {
	a := &App{GoalManager: goal.NewManager()}
	err := a.bindGoalFromMetadata(map[string]any{"other": "value"}, "sess")
	if err != nil {
		t.Fatalf("expected nil error for missing goal_id, got %v", err)
	}
}

func TestBindGoalFromMetadata_GoalNotFound(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	defer database.Close()

	a := &App{
		DB:          database,
		GoalManager: goal.NewManager(),
	}
	err = a.bindGoalFromMetadata(map[string]any{"goal_id": "nonexistent"}, "sess")
	if err == nil {
		t.Fatal("expected error for non-existent goal_id")
	}
}

func TestBindGoalFromMetadata_Success(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	defer database.Close()

	// 先创建 session 以满足外键约束
	session, err := database.CreateSession(nil, "bind-goal-session", "")
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}

	manager := goal.NewManager()
	g := manager.Create("bind test", 1000, time.Hour)
	a := &App{
		DB:          database,
		GoalManager: manager,
	}

	err = a.bindGoalFromMetadata(map[string]any{"goal_id": g.ID}, session.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// 验证 goal 已持久化到 DB
	rec, err := database.GetGoal(g.ID)
	if err != nil {
		t.Fatalf("GetGoal: %v", err)
	}
	if rec.SessionID != session.ID {
		t.Fatalf("SessionID = %q, want %q", rec.SessionID, session.ID)
	}
}
