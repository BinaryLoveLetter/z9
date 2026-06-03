package app

import "testing"

func TestValidWebSessionID(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"uuid_format", "c4bd9e7e-872f-4ff0-b8e2-ff1e8977d571", true},
		{"hex_only", "a1b2c3d4e5f6", true},
		{"default", "default", true},
		{"with_underscore", "session_123", true},
		{"empty", "", false},
		{"too_long", string(make([]byte, 129)), false},
		{"with_slash", "session/123", false},
		{"with_dot", "session.123", false},
		{"with_space", "session 123", false},
		{"with_special", "session@123", false},
		{"path_traversal", "../../../etc/passwd", false},
		{"sql_injection", "'; DROP TABLE--", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := tt.input
			if tt.name == "too_long" {
				b := make([]byte, 129)
				for i := range b {
					b[i] = 'a'
				}
				input = string(b)
			}
			if got := validWebSessionID(input); got != tt.want {
				t.Errorf("validWebSessionID(%q) = %v, want %v", input, got, tt.want)
			}
		})
	}
}
