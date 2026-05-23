package desktop

import "testing"

func TestCheckWindowAllowedBlocksSensitiveProcess(t *testing.T) {
	err := CheckWindowAllowed(Window{ProcessName: "Bitwarden.exe", Title: "Vault"})
	if err == nil {
		t.Fatal("expected sensitive process to be denied")
	}
}

func TestCapabilitiesIncludeLowRiskInputActions(t *testing.T) {
	caps := NewService().Capabilities()
	if !caps.Available {
		t.Fatalf("desktop service should be available on this platform: %#v", caps)
	}
	if caps.ReadOnly {
		t.Fatalf("phase 2 desktop capability should no longer be read-only: %#v", caps)
	}
	if !caps.CanInputActions || !caps.RequiresApproval {
		t.Fatalf("desktop input actions should require approval: %#v", caps)
	}
	if len(caps.DeniedProcesses) == 0 {
		t.Fatalf("expected denied process policy in capabilities: %#v", caps)
	}
}
