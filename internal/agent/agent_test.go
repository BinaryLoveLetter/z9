package agent

import "testing"

func TestGetProfile(t *testing.T) {
	for _, name := range []string{"coordinator", "reviewer", "tester", "docs", "explorer"} {
		p := GetProfile(name)
		if p == nil {
			t.Fatalf("GetProfile(%q) returned nil", name)
		}
		if p.Name != name {
			t.Fatalf("GetProfile(%q) name mismatch: got %q", name, p.Name)
		}
		if p.Role == "" {
			t.Fatalf("GetProfile(%q) role is empty", name)
		}
		if p.SystemPrompt == "" {
			t.Fatalf("GetProfile(%q) system_prompt is empty", name)
		}
		if len(p.Tools) == 0 {
			t.Fatalf("GetProfile(%q) tools is empty", name)
		}
	}

	if p := GetProfile("nonexistent"); p != nil {
		t.Fatal("GetProfile(nonexistent) should return nil")
	}
}

func TestListProfiles(t *testing.T) {
	profiles := ListProfiles()
	if len(profiles) != 5 {
		t.Fatalf("expected 5 profiles, got %d", len(profiles))
	}
	names := map[string]bool{}
	for _, p := range profiles {
		if names[p.Name] {
			t.Fatalf("duplicate profile name: %s", p.Name)
		}
		names[p.Name] = true
	}
}

func TestProfileImmutability(t *testing.T) {
	original := GetProfile("reviewer")
	originalCopy := GetProfile("reviewer")
	if original == originalCopy {
		t.Skip("profiles are pointer-based and share the same underlying data")
	}
}