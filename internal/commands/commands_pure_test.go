package commands

import (
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// ShouldRunHarness
// ---------------------------------------------------------------------------

func TestShouldRunHarness_PromptCommandWithContent(t *testing.T) {
	def := CommandDef{Type: PromptCommand, Name: "test"}
	result := CommandResult{Content: "hello"}
	if !ShouldRunHarness(def, result) {
		t.Fatal("PromptCommand with content should run harness")
	}
}

func TestShouldRunHarness_NonPromptCommand(t *testing.T) {
	def := CommandDef{Type: SlashCommand, Name: "test"}
	result := CommandResult{Content: "hello"}
	if ShouldRunHarness(def, result) {
		t.Fatal("non-PromptCommand should not run harness")
	}
}

func TestShouldRunHarness_EmptyContent(t *testing.T) {
	def := CommandDef{Type: PromptCommand, Name: "test"}
	result := CommandResult{Content: ""}
	if ShouldRunHarness(def, result) {
		t.Fatal("empty content should not run harness")
	}
}

func TestShouldRunHarness_RunHarnessFalse(t *testing.T) {
	def := CommandDef{Type: PromptCommand, Name: "test"}
	result := CommandResult{Content: "hello", Metadata: map[string]any{"run_harness": false}}
	if ShouldRunHarness(def, result) {
		t.Fatal("run_harness=false should not run harness")
	}
}

// ---------------------------------------------------------------------------
// reviewShipChanges
// ---------------------------------------------------------------------------

func TestReviewShipChanges_SecretKey(t *testing.T) {
	keyLikeValue := strings.Join([]string{string([]byte{'s', 'k'}), "abc123examplevalue"}, "-")
	warnings := reviewShipChanges(keyLikeValue)
	if len(warnings) == 0 {
		t.Fatal("should detect key-like value")
	}
	if !strings.Contains(warnings[0], "CRITICAL") {
		t.Fatalf("expected CRITICAL, got: %q", warnings[0])
	}
}

func TestReviewShipChanges_PrivateKey(t *testing.T) {
	privateKeyLikeValue := strings.Join([]string{"-----BEGIN", "PRIVATE", "KEY-----\nMIIEvgIBADANBgkq"}, " ")
	warnings := reviewShipChanges(privateKeyLikeValue)
	if len(warnings) == 0 {
		t.Fatal("should detect private key")
	}
	if !strings.Contains(warnings[0], "CRITICAL") {
		t.Fatalf("expected CRITICAL, got: %q", warnings[0])
	}
}

func TestReviewShipChanges_DebugCode(t *testing.T) {
	warnings := reviewShipChanges("fmt.Println(\"debug\")")
	if len(warnings) == 0 {
		t.Fatal("should detect debug code")
	}
	if !strings.Contains(warnings[0], "WARN") {
		t.Fatalf("expected WARN, got: %q", warnings[0])
	}
}

func TestReviewShipChanges_ConsoleLog(t *testing.T) {
	warnings := reviewShipChanges("console.log('debug')")
	if len(warnings) == 0 {
		t.Fatal("should detect console.log")
	}
}

func TestReviewShipChanges_Debugger(t *testing.T) {
	warnings := reviewShipChanges("debugger;")
	if len(warnings) == 0 {
		t.Fatal("should detect debugger")
	}
}

func TestReviewShipChanges_Clean(t *testing.T) {
	warnings := reviewShipChanges("func main() { return }")
	if len(warnings) != 0 {
		t.Fatalf("clean diff should have no warnings, got: %v", warnings)
	}
}

func TestReviewShipChanges_BothSecretAndDebug(t *testing.T) {
	keyLikeValue := strings.Join([]string{string([]byte{'s', 'k'}), "xxx"}, "-")
	warnings := reviewShipChanges(keyLikeValue + "\nfmt.Println(")
	if len(warnings) < 2 {
		t.Fatalf("expected at least 2 warnings, got %d", len(warnings))
	}
}

// ---------------------------------------------------------------------------
// resolveGoalID
// ---------------------------------------------------------------------------

func TestResolveGoalID_Empty(t *testing.T) {
	_, err := resolveGoalID("", nil)
	if err == nil {
		t.Fatal("empty arg should return error")
	}
}

func TestResolveGoalID_NilList(t *testing.T) {
	id, err := resolveGoalID("abc", nil)
	if err != nil {
		t.Fatalf("nil list should pass through, got: %v", err)
	}
	if id != "abc" {
		t.Fatalf("id = %q, want abc", id)
	}
}

func TestResolveGoalID_NumericIndex(t *testing.T) {
	list := func() []GoalInfo {
		return []GoalInfo{{ID: "goal-1"}, {ID: "goal-2"}}
	}
	id, err := resolveGoalID("2", list)
	if err != nil {
		t.Fatalf("numeric index failed: %v", err)
	}
	if id != "goal-2" {
		t.Fatalf("id = %q, want goal-2", id)
	}
}

func TestResolveGoalID_IndexOutOfRange(t *testing.T) {
	list := func() []GoalInfo {
		return []GoalInfo{{ID: "goal-1"}}
	}
	_, err := resolveGoalID("5", list)
	if err == nil {
		t.Fatal("out of range index should return error")
	}
}

func TestResolveGoalID_ExactMatch(t *testing.T) {
	list := func() []GoalInfo {
		return []GoalInfo{{ID: "goal-abc-123"}}
	}
	id, err := resolveGoalID("goal-abc-123", list)
	if err != nil {
		t.Fatalf("exact match failed: %v", err)
	}
	if id != "goal-abc-123" {
		t.Fatalf("id = %q, want goal-abc-123", id)
	}
}

func TestResolveGoalID_PrefixMatch(t *testing.T) {
	list := func() []GoalInfo {
		return []GoalInfo{{ID: "goal-abc-123"}, {ID: "goal-xyz-456"}}
	}
	id, err := resolveGoalID("goal-abc", list)
	if err != nil {
		t.Fatalf("prefix match failed: %v", err)
	}
	if id != "goal-abc-123" {
		t.Fatalf("id = %q, want goal-abc-123", id)
	}
}

func TestResolveGoalID_AmbiguousPrefix(t *testing.T) {
	list := func() []GoalInfo {
		return []GoalInfo{{ID: "goal-abc-1"}, {ID: "goal-abc-2"}}
	}
	_, err := resolveGoalID("goal-abc", list)
	if err == nil {
		t.Fatal("ambiguous prefix should return error")
	}
}

// ---------------------------------------------------------------------------
// resolveGoalStepID
// ---------------------------------------------------------------------------

func TestResolveGoalStepID_Empty(t *testing.T) {
	_, err := resolveGoalStepID("", "goal-1", nil)
	if err == nil {
		t.Fatal("empty arg should return error")
	}
}

func TestResolveGoalStepID_NilList(t *testing.T) {
	id, err := resolveGoalStepID("step-1", "goal-1", nil)
	if err != nil {
		t.Fatalf("nil list should pass through, got: %v", err)
	}
	if id != "step-1" {
		t.Fatalf("id = %q, want step-1", id)
	}
}

func TestResolveGoalStepID_NumericIndex(t *testing.T) {
	list := func() []GoalInfo {
		return []GoalInfo{
			{ID: "goal-1", Steps: []GoalStepInfo{{ID: "step-a"}, {ID: "step-b"}}},
		}
	}
	id, err := resolveGoalStepID("2", "goal-1", list)
	if err != nil {
		t.Fatalf("numeric index failed: %v", err)
	}
	if id != "step-b" {
		t.Fatalf("id = %q, want step-b", id)
	}
}

// ---------------------------------------------------------------------------
// goalStepSummary
// ---------------------------------------------------------------------------

func TestGoalStepSummary_Empty(t *testing.T) {
	if goalStepSummary(nil) != "" {
		t.Fatal("empty steps should return empty string")
	}
}

func TestGoalStepSummary_AllComplete(t *testing.T) {
	steps := []GoalStepInfo{
		{Status: "complete", Title: "Step1"},
		{Status: "complete", Title: "Step2"},
	}
	result := goalStepSummary(steps)
	if !strings.Contains(result, "2/2 complete") {
		t.Fatalf("expected 2/2 complete, got: %q", result)
	}
}

func TestGoalStepSummary_WithRunning(t *testing.T) {
	steps := []GoalStepInfo{
		{Status: "complete", Title: "Step1"},
		{Status: "running", Title: "Step2"},
	}
	result := goalStepSummary(steps)
	if !strings.Contains(result, "1/2 complete") {
		t.Fatalf("expected 1/2 complete, got: %q", result)
	}
	if !strings.Contains(result, "running") {
		t.Fatalf("should mention running step, got: %q", result)
	}
}

// ---------------------------------------------------------------------------
// formatGoalList
// ---------------------------------------------------------------------------

func TestFormatGoalList_Empty(t *testing.T) {
	result := formatGoalList(nil)
	if result != "Goal 历史为空。" {
		t.Fatalf("expected empty message, got: %q", result)
	}
}

func TestFormatGoalList_WithData(t *testing.T) {
	goals := []GoalInfo{
		{ID: "goal-12345678", Status: "running", Description: "Test goal", SessionID: "sess-1", TokenProgress: 50.0},
	}
	result := formatGoalList(goals)
	if !strings.Contains(result, "Test goal") {
		t.Fatalf("should contain goal description, got: %q", result)
	}
	if !strings.Contains(result, "running") {
		t.Fatalf("should contain status, got: %q", result)
	}
}

// ---------------------------------------------------------------------------
// shortGoalIDForDisplay
// ---------------------------------------------------------------------------

func TestShortGoalIDForDisplay_Short(t *testing.T) {
	if shortGoalIDForDisplay("abc") != "abc" {
		t.Fatal("short ID should be unchanged")
	}
}

func TestShortGoalIDForDisplay_Long(t *testing.T) {
	if shortGoalIDForDisplay("abcdefghijklmnop") != "abcdefgh" {
		t.Fatal("long ID should be truncated to 8 chars")
	}
}

// ---------------------------------------------------------------------------
// goalStepUsage
// ---------------------------------------------------------------------------

func TestGoalStepUsage(t *testing.T) {
	usage := goalStepUsage()
	if !strings.Contains(usage, "add") || !strings.Contains(usage, "done") {
		t.Fatalf("usage should contain subcommands, got: %q", usage)
	}
}

// ---------------------------------------------------------------------------
// localCommandResult
// ---------------------------------------------------------------------------

func TestLocalCommandResult(t *testing.T) {
	result := localCommandResult("test output")
	if result.Content != "test output" {
		t.Fatalf("content = %q, want test output", result.Content)
	}
	if result.Action != ActionContinue {
		t.Fatalf("action = %v, want ActionContinue", result.Action)
	}
	if run, ok := result.Metadata["run_harness"].(bool); !ok || run {
		t.Fatal("run_harness should be false")
	}
}

// ---------------------------------------------------------------------------
// Registry.List / ListModelUsable
// ---------------------------------------------------------------------------

func TestRegistry_List(t *testing.T) {
	r := NewRegistry()
	r.RegisterAll(BuiltinCommands(&ServiceContext{}))
	defs := r.List()
	if len(defs) == 0 {
		t.Fatal("should have at least one command")
	}
	// 所有返回的命令应该是 enabled 且非 hidden
	for _, d := range defs {
		if !d.IsEnabled || d.IsHidden {
			t.Fatalf("List should only return enabled+visible commands, got %q (enabled=%v, hidden=%v)", d.Name, d.IsEnabled, d.IsHidden)
		}
	}
}

func TestRegistry_ListModelUsable(t *testing.T) {
	r := NewRegistry()
	r.RegisterAll(BuiltinCommands(&ServiceContext{}))
	defs := r.ListModelUsable()
	if len(defs) == 0 {
		t.Fatal("should have at least one model-usable command")
	}
	for _, d := range defs {
		if !d.IsEnabled || d.DisableModelInvocation {
			t.Fatalf("ListModelUsable should only return enabled+model-invocable commands, got %q", d.Name)
		}
		if d.Type != PromptCommand && d.Type != SlashCommand {
			t.Fatalf("ListModelUsable should only return Prompt/Slash commands, got %q type=%v", d.Name, d.Type)
		}
	}
}
