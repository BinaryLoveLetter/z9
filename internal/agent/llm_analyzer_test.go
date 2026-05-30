package agent

import (
	"testing"
)

func TestExtractJSON(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{
			`{"analyses": [{"task_id": "task-0"}]}`,
			`{"analyses": [{"task_id": "task-0"}]}`,
		},
		{
			`Here is the JSON: {"analyses": [{"task_id": "task-0"}]} end`,
			`{"analyses": [{"task_id": "task-0"}]}`,
		},
		{
			`No JSON here`,
			``,
		},
		{
			`{invalid json`,
			``,
		},
	}

	for _, tt := range tests {
		result := extractJSON(tt.input)
		if result != tt.expected {
			t.Errorf("extractJSON(%q) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}

func TestParseAnalysisResponse(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{
			"valid",
			`{"analyses": [{"task_id": "task-0", "files": ["a.go"], "complexity": "low"}]}`,
			false,
		},
		{
			"with extra text",
			`Here is the analysis: {"analyses": [{"task_id": "task-0", "files": ["a.go"], "complexity": "low"}]}`,
			false,
		},
		{
			"invalid json",
			`{invalid`,
			true,
		},
		{
			"empty analyses",
			`{"analyses": []}`,
			true,
		},
		{
			"no json",
			`no json here`,
			true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parseAnalysisResponse(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("parseAnalysisResponse(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			}
		})
	}
}

func TestFormatTasks(t *testing.T) {
	prompts := []string{"fix login", "add avatar", "optimize db"}
	result := formatTasks(prompts)

	if result == "" {
		t.Error("expected non-empty result")
	}
	if !contains(result, "1. fix login") {
		t.Error("expected '1. fix login'")
	}
	if !contains(result, "2. add avatar") {
		t.Error("expected '2. add avatar'")
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsSubstring(s, substr))
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
