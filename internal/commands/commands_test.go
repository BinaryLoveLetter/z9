package commands

import (
	"context"
	"testing"
)

func TestGoalCommand_UsesServiceCallback(t *testing.T) {
	called := false
	svc := &ServiceContext{
		GoalCreate: func(description string, tokenBudget uint32) (string, error) {
			called = true
			if description != "修复 bug" {
				t.Fatalf("description = %q", description)
			}
			if tokenBudget != 100000 {
				t.Fatalf("tokenBudget = %d", tokenBudget)
			}
			return "goal-1", nil
		},
	}

	cmd := BuiltinCommands(svc)[0]
	result, err := cmd.Handler.Handle(context.Background(), []string{"修复", "bug"}, CommandContext{})
	if err != nil {
		t.Fatalf("Handle 失败: %v", err)
	}
	if !called {
		t.Fatal("GoalCreate 未被调用")
	}
	if result.Metadata["goal_id"] != "goal-1" {
		t.Fatalf("goal_id 未写入 metadata: %#v", result.Metadata)
	}
}

func TestClearCommand_Metadata(t *testing.T) {
	reg := NewRegistry()
	reg.RegisterAll(BuiltinCommands(&ServiceContext{}))

	cmd, ok := reg.Get("/clear")
	if !ok {
		t.Fatal("/clear 未注册")
	}
	result, err := cmd.Handler.Handle(context.Background(), nil, CommandContext{})
	if err != nil {
		t.Fatalf("Handle 失败: %v", err)
	}
	if clear, _ := result.Metadata["clear"].(bool); !clear {
		t.Fatalf("/clear 应返回 clear metadata: %#v", result.Metadata)
	}
}
