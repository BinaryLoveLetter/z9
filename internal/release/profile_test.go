package release

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInferEnvironmentProfileForGoProject(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.test/app\n\ngo 1.23\n"), 0600); err != nil {
		t.Fatal(err)
	}

	profile := InferEnvironmentProfile(dir)

	if !containsString(profile.ProjectTypes, "go") {
		t.Fatalf("expected go project type, got %#v", profile.ProjectTypes)
	}
	if !containsString(profile.PackageManagers, "go") {
		t.Fatalf("expected go package manager, got %#v", profile.PackageManagers)
	}
	assertProfileCommand(t, profile, EnvironmentCommandTest, "go test -count=1 ./...")
	assertProfileCommand(t, profile, EnvironmentCommandBuild, "go build ./...")
	assertProfileCommand(t, profile, EnvironmentCommandLint, "go vet ./...")
	assertNoProfileCategory(t, profile, EnvironmentCommandStart)
	assertNoProfileCategory(t, profile, EnvironmentCommandInstall)
}

func TestInferEnvironmentProfileForFrontendPackage(t *testing.T) {
	dir := t.TempDir()
	frontend := filepath.Join(dir, "frontend")
	if err := os.Mkdir(frontend, 0755); err != nil {
		t.Fatal(err)
	}
	pkg := `{
  "scripts": {
    "dev": "vite --host SHOULD_NOT_LEAK_SCRIPT_BODY",
    "test": "vitest --run SHOULD_NOT_LEAK_SCRIPT_BODY",
    "build": "vite build SHOULD_NOT_LEAK_SCRIPT_BODY",
    "build:embed": "npm run build && node scripts/sync-embed.mjs SHOULD_NOT_LEAK_SCRIPT_BODY",
    "lint": "eslint . SHOULD_NOT_LEAK_SCRIPT_BODY",
    "check": "npm run lint && npm run build SHOULD_NOT_LEAK_SCRIPT_BODY"
  }
}`
	if err := os.WriteFile(filepath.Join(frontend, "package.json"), []byte(pkg), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(frontend, "package-lock.json"), []byte("{}\n"), 0600); err != nil {
		t.Fatal(err)
	}

	profile := InferEnvironmentProfile(dir)

	assertProfileCommand(t, profile, EnvironmentCommandInstall, "cd frontend && npm ci")
	assertProfileCommand(t, profile, EnvironmentCommandStart, "cd frontend && npm run dev")
	assertProfileCommand(t, profile, EnvironmentCommandTest, "cd frontend && npm run test")
	assertProfileCommand(t, profile, EnvironmentCommandBuild, "cd frontend && npm run build:embed")
	assertProfileCommand(t, profile, EnvironmentCommandLint, "cd frontend && npm run lint")
	assertProfileCommand(t, profile, EnvironmentCommandRelease, "cd frontend && npm run check")
	raw, err := json.Marshal(profile)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "SHOULD_NOT_LEAK_SCRIPT_BODY") {
		t.Fatalf("profile leaked package script bodies: %s", raw)
	}
}

func TestInferEnvironmentProfileDoesNotInventMissingCommands(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("empty project\n"), 0600); err != nil {
		t.Fatal(err)
	}

	profile := InferEnvironmentProfile(dir)

	if len(profile.Commands) != 0 {
		t.Fatalf("expected no inferred commands, got %#v", profile.Commands)
	}
	for _, category := range environmentCommandCategoryOrder {
		if !containsString(profile.MissingCategories, category) {
			t.Fatalf("expected missing category %q, got %#v", category, profile.MissingCategories)
		}
	}
}

func TestInferredEnvironmentProfileConvertsToConfirmedProfile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.test/app\n\ngo 1.23\n"), 0600); err != nil {
		t.Fatal(err)
	}

	inferred := InferEnvironmentProfile(dir)
	confirmed := inferred.ToConfirmedEnvironmentProfile(dir, "本地确认环境")

	if confirmed.Name != "本地确认环境" || confirmed.WorkingDir != dir {
		t.Fatalf("confirmed profile mismatch: %#v", confirmed)
	}
	if !containsString(confirmed.AllowedCommands, "go") {
		t.Fatalf("expected executable allowlist to include go, got %#v", confirmed.AllowedCommands)
	}
	if len(confirmed.Commands) == 0 || confirmed.Commands[0].Category == "" || confirmed.Commands[0].Command == "" {
		t.Fatalf("expected confirmed command metadata, got %#v", confirmed.Commands)
	}
	raw, err := json.Marshal(confirmed)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "module example.test/app") {
		t.Fatalf("confirmed profile leaked file contents: %s", raw)
	}
}

func TestConfirmedProfileAllowsShellWrapperExecutable(t *testing.T) {
	inferred := EnvironmentProfile{
		WorkingDirName: "workspace",
		Commands: []EnvironmentProfileCommand{{
			Category: EnvironmentCommandRelease,
			Label:    "Windows release build",
			Command:  `cmd /c scripts\build.bat`,
		}},
	}

	confirmed := inferred.ToConfirmedEnvironmentProfile(".", "")

	if !containsString(confirmed.AllowedCommands, "build.bat") {
		t.Fatalf("expected shell command target to be allowed, got %#v", confirmed.AllowedCommands)
	}
	if containsString(confirmed.AllowedCommands, "cmd") {
		t.Fatalf("did not expect shell wrapper to replace inner command: %#v", confirmed.AllowedCommands)
	}
}

func assertProfileCommand(t *testing.T, profile EnvironmentProfile, category, command string) {
	t.Helper()
	for _, got := range profile.Commands {
		if got.Category == category && got.Command == command {
			return
		}
	}
	t.Fatalf("missing profile command category=%q command=%q in %#v", category, command, profile.Commands)
}

func assertNoProfileCategory(t *testing.T, profile EnvironmentProfile, category string) {
	t.Helper()
	for _, got := range profile.Commands {
		if got.Category == category {
			t.Fatalf("did not expect category %q, got %#v", category, got)
		}
	}
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
