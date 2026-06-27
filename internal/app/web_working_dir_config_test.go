package app

import (
	"testing"

	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/config"
)

func TestConfiguredWorkingDirPrefersCommandServices(t *testing.T) {
	configDir := t.TempDir()
	servicesDir := t.TempDir()
	srv := &webServer{app: &App{
		Config:          &config.Config{WorkingDir: configDir},
		CommandServices: &commands.ServiceContext{WorkingDir: servicesDir},
	}}

	got, ok := srv.phaseWorkingDir()

	if !ok || got != servicesDir {
		t.Fatalf("phase working dir = %q/%v, want command services dir %q", got, ok, servicesDir)
	}
}

func TestPhaseWorkingDirUsesEffectiveConfigWhenAppConfigMissing(t *testing.T) {
	workingDir := t.TempDir()
	srv := &webServer{cfg: &config.Config{WorkingDir: workingDir}, app: &App{}}

	got, ok := srv.phaseWorkingDir()

	if !ok || got != workingDir {
		t.Fatalf("phase working dir = %q/%v, want effective config dir %q", got, ok, workingDir)
	}
}

func TestTerminalWorkingDirUsesConfiguredWorkingDir(t *testing.T) {
	configDir := t.TempDir()
	servicesDir := t.TempDir()
	srv := &webServer{app: &App{
		Config:          &config.Config{WorkingDir: configDir},
		CommandServices: &commands.ServiceContext{WorkingDir: servicesDir},
	}}

	got := srv.terminalWorkingDir()

	if got != servicesDir {
		t.Fatalf("terminal working dir = %q, want command services dir %q", got, servicesDir)
	}
}

func TestTerminalWorkingDirUsesEffectiveConfigWhenAppConfigMissing(t *testing.T) {
	workingDir := t.TempDir()
	srv := &webServer{cfg: &config.Config{WorkingDir: workingDir}, app: &App{}}

	got := srv.terminalWorkingDir()

	if got != workingDir {
		t.Fatalf("terminal working dir = %q, want effective config dir %q", got, workingDir)
	}
}

func TestReleaseWorkingDirUsesConfiguredWorkingDir(t *testing.T) {
	workingDir := t.TempDir()
	srv := &webServer{app: &App{CommandServices: &commands.ServiceContext{WorkingDir: workingDir}}}

	got, err := srv.releaseWorkingDir()

	if err != nil || got != workingDir {
		t.Fatalf("release working dir = %q err=%v, want %q", got, err, workingDir)
	}
}

func TestRunnerEnvironmentForPlanUsesConfiguredWorkingDir(t *testing.T) {
	workingDir := t.TempDir()
	srv := &webServer{app: &App{CommandServices: &commands.ServiceContext{WorkingDir: workingDir}}}

	env := srv.runnerEnvironmentForPlan(nil)

	if env.Package.Repository.WorkingDir != workingDir {
		t.Fatalf("runner environment working dir = %q, want %q", env.Package.Repository.WorkingDir, workingDir)
	}
}
