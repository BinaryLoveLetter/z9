package goal

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// GoalStepStatus describes the lifecycle state of one explicit plan step.
type GoalStepStatus string

const (
	GoalStepPending  GoalStepStatus = "pending"
	GoalStepRunning  GoalStepStatus = "running"
	GoalStepComplete GoalStepStatus = "complete"
	GoalStepFailed   GoalStepStatus = "failed"
	GoalStepSkipped  GoalStepStatus = "skipped"
	GoalStepRetrying GoalStepStatus = "retrying"
)

// GoalStep is a persisted checklist item inside a Goal.
type GoalStep struct {
	ID          string         `json:"id"`
	Title       string         `json:"title"`
	Status      GoalStepStatus `json:"status"`
	Detail      string         `json:"detail,omitempty"`
	Attempt     uint32         `json:"attempt,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	CompletedAt *time.Time     `json:"completed_at,omitempty"`
	LastError   string         `json:"last_error,omitempty"`
}

// SetSteps replaces the goal checklist with pending steps built from titles.
func (g *Goal) SetSteps(titles []string) []GoalStep {
	if g == nil {
		return nil
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	now := time.Now()
	g.steps = g.steps[:0]
	g.Accounting.LastActiveAt = now
	for _, title := range titles {
		title = strings.TrimSpace(title)
		if title == "" {
			continue
		}
		g.steps = append(g.steps, GoalStep{
			ID:        uuid.New().String(),
			Title:     title,
			Status:    GoalStepPending,
			CreatedAt: now,
			UpdatedAt: now,
		})
	}
	return cloneGoalSteps(g.steps)
}

// AddStep appends one pending checklist step.
func (g *Goal) AddStep(title string) (GoalStep, error) {
	if g == nil {
		return GoalStep{}, fmt.Errorf("goal is nil")
	}
	title = strings.TrimSpace(title)
	if title == "" {
		return GoalStep{}, fmt.Errorf("step title is required")
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	now := time.Now()
	step := GoalStep{
		ID:        uuid.New().String(),
		Title:     title,
		Status:    GoalStepPending,
		CreatedAt: now,
		UpdatedAt: now,
	}
	g.steps = append(g.steps, step)
	g.Accounting.LastActiveAt = now
	return cloneGoalStep(step), nil
}

// Steps returns a stable copy of the goal checklist.
func (g *Goal) Steps() []GoalStep {
	if g == nil {
		return nil
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	return cloneGoalSteps(g.steps)
}

// StartStep marks a step as running.
func (g *Goal) StartStep(id string) error {
	return g.updateStep(id, func(step *GoalStep, now time.Time) {
		step.Status = GoalStepRunning
		if step.Attempt == 0 {
			step.Attempt = 1
		}
		step.CompletedAt = nil
		step.UpdatedAt = now
	})
}

// CompleteStep marks a step as complete.
func (g *Goal) CompleteStep(id string) error {
	return g.updateStep(id, func(step *GoalStep, now time.Time) {
		step.Status = GoalStepComplete
		step.LastError = ""
		step.CompletedAt = &now
		step.UpdatedAt = now
	})
}

// FailStep marks a step as failed and records a safe error summary.
func (g *Goal) FailStep(id, reason string) error {
	reason = strings.TrimSpace(reason)
	return g.updateStep(id, func(step *GoalStep, now time.Time) {
		step.Status = GoalStepFailed
		step.LastError = reason
		if step.Detail == "" {
			step.Detail = reason
		}
		step.CompletedAt = &now
		step.UpdatedAt = now
	})
}

// SkipStep marks a step as skipped.
func (g *Goal) SkipStep(id, reason string) error {
	reason = strings.TrimSpace(reason)
	return g.updateStep(id, func(step *GoalStep, now time.Time) {
		step.Status = GoalStepSkipped
		step.Detail = reason
		step.CompletedAt = &now
		step.UpdatedAt = now
	})
}

// RetryStep records another attempt and leaves the step ready to run again.
func (g *Goal) RetryStep(id string) error {
	return g.updateStep(id, func(step *GoalStep, now time.Time) {
		step.Status = GoalStepRetrying
		step.Attempt++
		step.CompletedAt = nil
		step.LastError = ""
		step.UpdatedAt = now
	})
}

func (g *Goal) updateStep(id string, update func(step *GoalStep, now time.Time)) error {
	if g == nil {
		return fmt.Errorf("goal is nil")
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return fmt.Errorf("step id is required")
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	for i := range g.steps {
		if g.steps[i].ID == id {
			now := time.Now()
			update(&g.steps[i], now)
			g.Accounting.LastActiveAt = now
			return nil
		}
	}
	return fmt.Errorf("step not found: %s", id)
}

func cloneGoalSteps(steps []GoalStep) []GoalStep {
	if len(steps) == 0 {
		return nil
	}
	out := make([]GoalStep, len(steps))
	for i, step := range steps {
		out[i] = cloneGoalStep(step)
	}
	return out
}

func cloneGoalStep(step GoalStep) GoalStep {
	if step.CompletedAt != nil {
		completedAt := *step.CompletedAt
		step.CompletedAt = &completedAt
	}
	return step
}
