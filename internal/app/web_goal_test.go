package app

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/goal"
)

func TestHandleGoalOutcomeNoService(t *testing.T) {
	srv := &webServer{app: &App{}}
	body := bytes.NewBufferString(`{"goal_id":"g1","outcome_description":"ship"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/goal/outcome", body)
	rr := httptest.NewRecorder()

	srv.handleGoalOutcome(rr, req)

	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected service unavailable, got %d body=%s", rr.Code, rr.Body.String())
	}
}

func TestHandleGoalEvaluateNoService(t *testing.T) {
	srv := &webServer{app: &App{}}
	getReq := httptest.NewRequest(http.MethodGet, "/api/goal/evaluate?goal_id=g1", nil)
	getRR := httptest.NewRecorder()
	srv.handleGoalEvaluate(getRR, getReq)
	if getRR.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected GET service unavailable, got %d body=%s", getRR.Code, getRR.Body.String())
	}

	postReq := httptest.NewRequest(http.MethodPost, "/api/goal/evaluate", bytes.NewBufferString(`{"goal_id":"g1"}`))
	postRR := httptest.NewRecorder()
	srv.handleGoalEvaluate(postRR, postReq)
	if postRR.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected POST service unavailable, got %d body=%s", postRR.Code, postRR.Body.String())
	}
}

func TestHandleGoalStepEndpoint(t *testing.T) {
	var steps []commands.GoalStepInfo
	svc := &commands.ServiceContext{
		GoalStepAdd: func(goalID string, title string) (commands.GoalStepInfo, error) {
			if goalID != "goal-1" || title != "inspect code" {
				t.Fatalf("unexpected add args goal=%q title=%q", goalID, title)
			}
			step := commands.GoalStepInfo{ID: "step-1", Title: title, Status: "pending"}
			steps = append(steps, step)
			return step, nil
		},
		GoalStepUpdate: func(goalID string, stepID string, action string, detail string) (commands.GoalStepInfo, error) {
			if goalID != "goal-1" || stepID != "step-1" || action != "done" {
				t.Fatalf("unexpected update args goal=%q step=%q action=%q", goalID, stepID, action)
			}
			steps[0].Status = "complete"
			return steps[0], nil
		},
		GoalList: func() []commands.GoalInfo {
			return []commands.GoalInfo{{
				ID:          "goal-1",
				Description: "web goal",
				Status:      "active",
				Steps:       steps,
			}}
		},
	}
	srv := &webServer{app: &App{CommandServices: svc}}

	body := bytes.NewReader([]byte(`{"goal_id":"goal-1","action":"add","title":"inspect code"}`))
	req := httptest.NewRequest(http.MethodPost, "/api/goal/step", body)
	rr := httptest.NewRecorder()
	srv.handleGoalStep(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected add status: %d body=%s", rr.Code, rr.Body.String())
	}
	var addResp struct {
		OK    bool                  `json:"ok"`
		Step  commands.GoalStepInfo `json:"step"`
		Goals []commands.GoalInfo   `json:"goals"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&addResp); err != nil {
		t.Fatalf("decode add response: %v", err)
	}
	if !addResp.OK || addResp.Step.ID != "step-1" || len(addResp.Goals) != 1 || len(addResp.Goals[0].Steps) != 1 {
		t.Fatalf("unexpected add response: %#v", addResp)
	}

	body = bytes.NewReader([]byte(`{"goal_id":"goal-1","step_id":"step-1","action":"done"}`))
	req = httptest.NewRequest(http.MethodPost, "/api/goal/step", body)
	rr = httptest.NewRecorder()
	srv.handleGoalStep(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected update status: %d body=%s", rr.Code, rr.Body.String())
	}
	var doneResp struct {
		OK   bool                  `json:"ok"`
		Step commands.GoalStepInfo `json:"step"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&doneResp); err != nil {
		t.Fatalf("decode update response: %v", err)
	}
	if !doneResp.OK || doneResp.Step.Status != "complete" {
		t.Fatalf("unexpected update response: %#v", doneResp)
	}
}

func TestGoalStepRunFinishUpdatesStepStatus(t *testing.T) {
	var actions []string
	srv := &webServer{app: &App{CommandServices: &commands.ServiceContext{
		GoalList: func() []commands.GoalInfo {
			return []commands.GoalInfo{{ID: "goal-1", Description: "tracked", Status: "active"}}
		},
		GoalStepUpdate: func(goalID string, stepID string, action string, detail string) (commands.GoalStepInfo, error) {
			actions = append(actions, action+":"+detail)
			status := "complete"
			if action == "fail" {
				status = "failed"
			}
			return commands.GoalStepInfo{ID: stepID, Title: "tracked step", Status: status, Detail: detail}, nil
		},
	}}}
	metadata := map[string]any{"goal_id": "goal-1", "goal_step_id": "step-1", "goal_step_run": true}
	if evt := srv.finishGoalStepRun(metadata, nil); evt == nil || evt["event"] != "goal_update" {
		t.Fatalf("expected success goal update, got %#v", evt)
	}
	if evt := srv.finishGoalStepRun(metadata, errors.New("boom")); evt == nil || evt["event"] != "goal_update" {
		t.Fatalf("expected failure goal update, got %#v", evt)
	}
	if len(actions) != 2 || actions[0] != "done:自动完成：本轮执行已结束" || !strings.HasPrefix(actions[1], "fail:boom") {
		t.Fatalf("unexpected finish actions: %#v", actions)
	}
}

func TestGoalStepRunEventFallsBackToUpdatedStepMetadata(t *testing.T) {
	srv := &webServer{app: &App{CommandServices: &commands.ServiceContext{
		GoalStepUpdate: func(goalID string, stepID string, action string, detail string) (commands.GoalStepInfo, error) {
			return commands.GoalStepInfo{ID: stepID, Title: "tracked step", Status: "running", Detail: detail}, nil
		},
	}}}
	metadata := map[string]any{
		"goal_id":       "goal-1",
		"description":   "tracked",
		"goal_step_id":  "step-1",
		"goal_step_run": true,
		"steps": []commands.GoalStepInfo{{
			ID:     "step-1",
			Title:  "tracked step",
			Status: "pending",
		}},
	}

	evt := srv.startGoalStepRun(metadata)

	data, ok := evt["data"].(map[string]any)
	if !ok {
		t.Fatalf("expected goal update data, got %#v", evt)
	}
	steps, ok := data["steps"].([]commands.GoalStepInfo)
	if !ok || len(steps) != 1 || steps[0].Status != "running" {
		t.Fatalf("expected updated fallback steps, got %#v", data["steps"])
	}
}

func TestFinishWebGoalRunStateKeepsGoalActiveForStepRun(t *testing.T) {
	var completed []string
	var failed []string
	var actions []string
	srv := &webServer{app: &App{CommandServices: &commands.ServiceContext{
		GoalComplete: func(id string) error {
			completed = append(completed, id)
			return nil
		},
		GoalFail: func(id string, reason string) error {
			failed = append(failed, id+":"+reason)
			return nil
		},
		GoalList: func() []commands.GoalInfo {
			return []commands.GoalInfo{{
				ID:          "goal-1",
				Description: "tracked",
				Status:      "active",
				Steps: []commands.GoalStepInfo{{
					ID:     "step-1",
					Title:  "tracked step",
					Status: "complete",
				}},
			}}
		},
		GoalStepUpdate: func(goalID string, stepID string, action string, detail string) (commands.GoalStepInfo, error) {
			actions = append(actions, action+":"+detail)
			return commands.GoalStepInfo{ID: stepID, Title: "tracked step", Status: "complete", Detail: detail}, nil
		},
	}}}
	pr := &pollRequest{}
	metadata := map[string]any{"goal_id": "goal-1", "goal_step_id": "step-1", "goal_step_run": true}

	srv.finishWebGoalRunState(pr, metadata, nil)
	srv.finishWebGoalRunState(pr, metadata, errors.New("boom"))

	if len(completed) != 0 || len(failed) != 0 {
		t.Fatalf("step run should not finish whole goal, completed=%#v failed=%#v", completed, failed)
	}
	if len(actions) != 2 || actions[0] != "done:自动完成：本轮执行已结束" || !strings.HasPrefix(actions[1], "fail:boom") {
		t.Fatalf("unexpected step actions: %#v", actions)
	}
	if len(pr.events) != 2 {
		t.Fatalf("expected two goal update events, got %#v", pr.events)
	}
	for _, evt := range pr.events {
		data, ok := evt["data"].(map[string]any)
		if !ok || data["status"] != "active" {
			t.Fatalf("step run should keep goal active in event, got %#v", evt)
		}
	}
}

func TestFinishWebGoalRunStateCompletesPlainGoalRun(t *testing.T) {
	var completed []string
	srv := &webServer{app: &App{CommandServices: &commands.ServiceContext{
		GoalComplete: func(id string) error {
			completed = append(completed, id)
			return nil
		},
	}}}
	pr := &pollRequest{}
	metadata := map[string]any{"goal_id": "goal-1", "description": "plain goal"}

	srv.finishWebGoalRunState(pr, metadata, nil)

	if len(completed) != 1 || completed[0] != "goal-1" {
		t.Fatalf("plain goal run should complete whole goal, got %#v", completed)
	}
	if len(pr.events) != 1 {
		t.Fatalf("expected one goal update event, got %#v", pr.events)
	}
	data, ok := pr.events[0]["data"].(map[string]any)
	if !ok || data["status"] != "complete" {
		t.Fatalf("plain goal should emit complete event, got %#v", pr.events[0])
	}
}

func TestHandleAbortPausesActiveGoalAndEmitsGoalUpdate(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "abort goal", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	application := &App{
		DB:          database,
		GoalManager: goal.NewManager(),
	}
	application.CommandServices = &commands.ServiceContext{
		GoalCreate: func(description string, tokenBudget uint32, sessionID string) (string, error) {
			g := application.GoalManager.Create(description, tokenBudget, 0)
			if err := application.saveGoal(g, sessionID); err != nil {
				return "", err
			}
			return g.ID, nil
		},
	}
	goalID, err := application.CommandServices.GoalCreate("abortable goal", 1000, session.ID)
	if err != nil {
		t.Fatalf("GoalCreate failed: %v", err)
	}
	srv := &webServer{app: application}
	reqID := "req_abort_goal"
	pr := &pollRequest{
		sessionID: session.ID,
		metadata: map[string]any{
			"goal_id":     goalID,
			"description": "abortable goal",
			"session_id":  session.ID,
		},
	}
	srv.requests.Store(reqID, pr)

	req := httptest.NewRequest(http.MethodPost, "/api/abort", bytes.NewReader([]byte(`{"request_id":"`+reqID+`"}`)))
	rr := httptest.NewRecorder()
	srv.handleAbort(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected abort status: %d body=%s", rr.Code, rr.Body.String())
	}

	rec, err := database.GetGoal(goalID)
	if err != nil {
		t.Fatalf("GetGoal failed: %v", err)
	}
	g, _, _, _ := goalFromModel(rec)
	if g.Snapshot().Status != goal.StatusPaused {
		t.Fatalf("goal should be paused after abort, got %s", g.Snapshot().Status)
	}
	goalEvt := waitEventType(t, pr, "goal_update")
	data := goalEvt["data"].(map[string]any)
	if data["id"] != goalID || data["status"] != "paused" {
		t.Fatalf("unexpected goal update after abort: %#v", data)
	}
}
