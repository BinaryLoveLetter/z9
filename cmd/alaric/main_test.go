package main

import "testing"

func TestPositionalArgsSkipsFlagValues(t *testing.T) {
	args := []string{"--web", "--model", "deepseek-v4-flash", "--max-turns", "3"}
	if hasAnyArg(args) {
		t.Fatalf("flag values should not be treated as positional args: %#v", positionalArgs(args))
	}
	if got := getPrompt(args); got != "" {
		t.Fatalf("getPrompt = %q, want empty", got)
	}
}

func TestGetPromptKeepsRealPositionalPrompt(t *testing.T) {
	args := []string{"--model", "deepseek-v4-flash", "检查项目状态"}
	if !hasAnyArg(args) {
		t.Fatal("expected a positional prompt")
	}
	if got := getPrompt(args); got != "检查项目状态" {
		t.Fatalf("getPrompt = %q", got)
	}
}

func TestPositionalArgsSkipsEmbeddedFlagValues(t *testing.T) {
	args := []string{"--web", "--model=deepseek-v4-flash", "--session=abc"}
	if got := positionalArgs(args); len(got) != 0 {
		t.Fatalf("positionalArgs = %#v, want empty", got)
	}
}
