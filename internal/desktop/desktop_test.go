package desktop

import "testing"

func TestCheckWindowAllowedBlocksSensitiveProcess(t *testing.T) {
	err := CheckWindowAllowed(Window{ProcessName: "Bitwarden.exe", Title: "Vault"})
	if err == nil {
		t.Fatal("expected sensitive process to be denied")
	}
}

func TestCapabilitiesAlwaysReportReadOnly(t *testing.T) {
	caps := NewService().Capabilities()
	if !caps.ReadOnly {
		t.Fatalf("desktop phase 1 must be read-only: %#v", caps)
	}
	if len(caps.DeniedProcesses) == 0 {
		t.Fatalf("expected denied process policy in capabilities: %#v", caps)
	}
}
