package goal

// Snapshot is a copy of a Goal's persisted fields.
type Snapshot struct {
	ID                 string
	Description        string
	Status             Status
	Accounting         Accounting
	ParentID           string
	CheckpointData     string
	CheckpointToken    uint32
	OutcomeDescription string
	Rubric             []RubricItem
	MaxIterations      int
	IterationCount     int
	EvaluationResult   *EvaluationResult
	LastRunID          string
	Steps              []GoalStep
}

// FromSnapshot restores a Goal from persisted fields.
func FromSnapshot(s Snapshot) *Goal {
	return &Goal{
		ID:                 s.ID,
		Description:        s.Description,
		Status:             s.Status,
		Accounting:         s.Accounting,
		ParentID:           s.ParentID,
		CheckpointData:     s.CheckpointData,
		CheckpointToken:    s.CheckpointToken,
		OutcomeDescription: s.OutcomeDescription,
		Rubric:             s.Rubric,
		MaxIterations:      s.MaxIterations,
		IterationCount:     s.IterationCount,
		EvaluationResult:   s.EvaluationResult,
		LastRunID:          s.LastRunID,
		steps:              cloneGoalSteps(s.Steps),
	}
}

// Snapshot returns a stable copy of the goal for persistence or display.
func (g *Goal) Snapshot() Snapshot {
	if g == nil {
		return Snapshot{}
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	return Snapshot{
		ID:                 g.ID,
		Description:        g.Description,
		Status:             g.Status,
		Accounting:         g.Accounting,
		ParentID:           g.ParentID,
		CheckpointData:     g.CheckpointData,
		CheckpointToken:    g.CheckpointToken,
		OutcomeDescription: g.OutcomeDescription,
		Rubric:             g.Rubric,
		MaxIterations:      g.MaxIterations,
		IterationCount:     g.IterationCount,
		EvaluationResult:   g.EvaluationResult,
		LastRunID:          g.LastRunID,
		Steps:              cloneGoalSteps(g.steps),
	}
}

// Snapshot 返回调度器当前状态。
func (s *Scheduler) Snapshot() SchedulerSnapshot {
	if s == nil {
		return SchedulerSnapshot{State: SchedulerStopped}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	out := SchedulerSnapshot{
		State:       s.state,
		Queued:      len(s.queued),
		LastTickAt:  s.lastTickAt,
		LastRunAt:   s.lastRunAt,
		LastRunErr:  s.lastRunErr,
		QueuedGoals: make([]ScheduledGoal, 0, len(s.queued)),
	}
	if s.running != nil {
		copy := *s.running
		out.RunningGoal = &copy
	}
	for _, item := range s.queued {
		out.QueuedGoals = append(out.QueuedGoals, item)
	}
	return out
}
