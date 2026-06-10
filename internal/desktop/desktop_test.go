package desktop

import (
	"runtime"
	"testing"
)

func TestCheckWindowAllowedBlocksSensitiveProcess(t *testing.T) {
	err := CheckWindowAllowed(Window{ProcessName: "Bitwarden.exe", Title: "Vault"})
	if err == nil {
		t.Fatal("expected sensitive process to be denied")
	}
}

func TestCheckScreenCaptureAllowedBlocksSensitiveWindow(t *testing.T) {
	err := CheckScreenCaptureAllowed([]Window{
		{Title: "Editor", ProcessName: "Code.exe"},
		{Title: "Wallet", ProcessName: "Bitwarden.exe"},
	})
	if err == nil {
		t.Fatal("expected fullscreen capture to be denied when a sensitive window is visible")
	}
}

func TestCapabilitiesIncludeLowRiskInputActions(t *testing.T) {
	caps := NewService().Capabilities()
	if runtime.GOOS != "windows" {
		if caps.Available {
			t.Fatalf("desktop service should not be available on %s: %#v", runtime.GOOS, caps)
		}
		if len(caps.DeniedProcesses) == 0 {
			t.Fatalf("expected denied process policy in capabilities: %#v", caps)
		}
		return
	}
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
