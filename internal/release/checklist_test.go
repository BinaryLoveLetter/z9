package release

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDefaultDefinitionsAreStable(t *testing.T) {
	defs := DefaultDefinitions()
	if len(defs) < 8 {
		t.Fatalf("expected several release checks, got %d", len(defs))
	}

	seen := map[string]struct{}{}
	for _, def := range defs {
		if def.ID == "" || def.Title == "" || def.Description == "" {
			t.Fatalf("definition missing required fields: %+v", def)
		}
		if _, ok := seen[def.ID]; ok {
			t.Fatalf("duplicate check id: %s", def.ID)
		}
		seen[def.ID] = struct{}{}
	}
}

func TestFrontendBuildSyncsGoEmbedAssets(t *testing.T) {
	def := findDefinition(DefaultDefinitions(), "frontend-build")
	if def == nil {
		t.Fatal("frontend-build definition missing")
	}
	if !strings.Contains(def.Command, "npm run build:embed") {
		t.Fatalf("frontend-build should sync Go embed assets, got command %q", def.Command)
	}
}

func TestDefaultDefinitionsIncludeFrontendUnitTests(t *testing.T) {
	def := findDefinition(DefaultDefinitions(), "frontend-test")
	if def == nil {
		t.Fatal("frontend-test definition missing")
	}
	if def.Kind != KindShell || def.Required {
		t.Fatalf("frontend-test should be an optional shell check: %+v", def)
	}
	if def.Command != "cd frontend && npm test" {
		t.Fatalf("frontend-test command mismatch: %+v", def)
	}
}

func TestDefaultDefinitionsIncludeDevWebCheck(t *testing.T) {
	def := findDefinition(DefaultDefinitions(), "dev-web-check")
	if def == nil {
		t.Fatal("dev-web-check definition missing")
	}
	if def.Kind != KindShell || def.Required {
		t.Fatalf("dev-web-check should be an optional shell check: %+v", def)
	}
	if !strings.Contains(def.Command, "scripts/dev-web.ps1") || !strings.Contains(def.Command, "-CheckOnly") {
		t.Fatalf("dev-web-check command should use check-only startup script: %+v", def)
	}
}

func TestRegressionPreflightDescriptionMatchesPushOnlyCoverage(t *testing.T) {
	def := findDefinition(DefaultDefinitions(), "regression-preflight")
	if def == nil {
		t.Fatal("regression-preflight definition missing")
	}
	for _, want := range []string{"collaboration layout", "acceptance", "release optional"} {
		if !strings.Contains(strings.ToLower(def.Description), want) {
			t.Fatalf("regression-preflight description should mention %q coverage: %+v", want, def)
		}
	}
}

func TestBuildScriptsUseReproducibleFrontendInstall(t *testing.T) {
	root := filepath.Clean(filepath.Join("..", ".."))
	for _, name := range []string{"build.bat", "build.sh"} {
		path := filepath.Join(root, "scripts", name)
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		content := string(raw)
		if !strings.Contains(content, "npm ci") {
			t.Fatalf("%s should use npm ci for reproducible frontend install", name)
		}
		if strings.Contains(content, "npm install") {
			t.Fatalf("%s should not use npm install", name)
		}
		if strings.Contains(content, "2>nul") || strings.Contains(content, "2>/dev/null") {
			t.Fatalf("%s should not hide npm ci error output", name)
		}
	}
}

func TestDefaultDefinitionsIncludeBinaryBuild(t *testing.T) {
	def := findDefinition(DefaultDefinitions(), "binary-build")
	if def == nil {
		t.Fatal("binary-build definition missing")
	}
	if def.Kind != KindAction || !def.Required {
		t.Fatalf("binary-build should be a required action check: %+v", def)
	}
}

func TestDefaultDefinitionsIncludeReleasePackageSmoke(t *testing.T) {
	def := findDefinition(DefaultDefinitions(), "release-package-smoke")
	if def == nil {
		t.Fatal("release-package-smoke definition missing")
	}
	if def.Kind != KindAction || !def.Required {
		t.Fatalf("release-package-smoke should be a required action check: %+v", def)
	}
	if def.Command != "" {
		t.Fatalf("release-package-smoke should not expose a shell command: %+v", def)
	}
}

func TestDefaultDefinitionsIncludeProjectOnboardingSmoke(t *testing.T) {
	def := findDefinition(DefaultDefinitions(), "project-onboarding-smoke")
	if def == nil {
		t.Fatal("project-onboarding-smoke definition missing")
	}
	if def.Kind != KindAction || !def.Required {
		t.Fatalf("project-onboarding-smoke should be a required action check: %+v", def)
	}
	if def.Command != "" {
		t.Fatalf("project-onboarding-smoke should not expose a shell command: %+v", def)
	}
}

func TestDefaultDefinitionsIncludeLocalRunnerPreflight(t *testing.T) {
	def := findDefinition(DefaultDefinitions(), "local-runner-preflight")
	if def == nil {
		t.Fatal("local-runner-preflight definition missing")
	}
	if def.Kind != KindAction || def.Required {
		t.Fatalf("local-runner-preflight should be an optional action check: %+v", def)
	}
	if def.Command != "" {
		t.Fatalf("local-runner-preflight should not expose a shell command: %+v", def)
	}
}

func TestDefaultDefinitionsIncludeLocalRunnerSmoke(t *testing.T) {
	def := findDefinition(DefaultDefinitions(), "local-runner-smoke")
	if def == nil {
		t.Fatal("local-runner-smoke definition missing")
	}
	if def.Kind != KindAction || def.Required {
		t.Fatalf("local-runner-smoke should be an optional action check: %+v", def)
	}
	if def.Command != "" {
		t.Fatalf("local-runner-smoke should not expose a shell command: %+v", def)
	}
}

func TestDefaultDefinitionsIncludeFrontendUISmoke(t *testing.T) {
	def := findDefinition(DefaultDefinitions(), "frontend-ui-smoke")
	if def == nil {
		t.Fatal("frontend-ui-smoke definition missing")
	}
	if def.Kind != KindAction || def.Required {
		t.Fatalf("frontend-ui-smoke should be an optional action check: %+v", def)
	}
	if def.Command != "" {
		t.Fatalf("frontend-ui-smoke should not expose a shell command: %+v", def)
	}
}

func TestDefaultDefinitionsIncludeRegressionPreflight(t *testing.T) {
	def := findDefinition(DefaultDefinitions(), "regression-preflight")
	if def == nil {
		t.Fatal("regression-preflight definition missing")
	}
	if def.Kind != KindShell || def.Required {
		t.Fatalf("regression-preflight should be an optional shell check: %+v", def)
	}
	if !strings.Contains(def.Command, "regression-preflight.ps1") {
		t.Fatalf("regression-preflight command should use repository script: %+v", def)
	}
}

func TestDefaultDefinitionsCoverCurrentReleasePreflight(t *testing.T) {
	defs := DefaultDefinitions()
	for _, id := range currentReleasePreflightCheckIDs() {
		if findDefinition(defs, id) == nil {
			t.Fatalf("current release preflight check %q missing from default definitions", id)
		}
	}
	if def := findDefinition(defs, "local-runner-preflight"); def == nil || def.Required {
		t.Fatalf("local-runner-preflight should stay optional for current preflight: %+v", def)
	}
	if def := findDefinition(defs, "local-runner-smoke"); def == nil || def.Required {
		t.Fatalf("local-runner-smoke should stay optional for current preflight: %+v", def)
	}
	if def := findDefinition(defs, "web-vision-smoke"); def == nil || def.Required {
		t.Fatalf("web-vision-smoke should stay optional for current preflight: %+v", def)
	}
	if def := findDefinition(defs, "frontend-ui-smoke"); def == nil || def.Required {
		t.Fatalf("frontend-ui-smoke should stay optional for current preflight: %+v", def)
	}
}

func TestDefaultChecklistStartsPending(t *testing.T) {
	checklist := DefaultChecklist()
	if len(checklist.Runs) != len(DefaultDefinitions()) {
		t.Fatalf("unexpected run count: %d", len(checklist.Runs))
	}
	for _, run := range checklist.Runs {
		if run.Status != StatusPending {
			t.Fatalf("expected pending status, got %s for %s", run.Status, run.Definition.ID)
		}
	}
}

func findDefinition(defs []Definition, id string) *Definition {
	for i := range defs {
		if defs[i].ID == id {
			return &defs[i]
		}
	}
	return nil
}

func currentReleasePreflightCheckIDs() []string {
	return []string{
		"go-test-short",
		"go-vet",
		"go-build",
		"binary-build",
		"frontend-build",
		"frontend-lint",
		"git-diff-check",
		"secret-scan",
		"web-http-smoke",
		"local-runner-preflight",
		"local-runner-smoke",
		"web-vision-smoke",
		"frontend-ui-smoke",
	}
}

func TestSetResultBoundsSummary(t *testing.T) {
	checklist := DefaultChecklist()
	summary := strings.Repeat("line\n", 20) + strings.Repeat("x", 2000)
	ok := checklist.SetResult("go-test-full", StatusFailed, summary, 42*time.Second, time.Unix(10, 0), time.Unix(20, 0))
	if !ok {
		t.Fatal("expected result update to succeed")
	}

	run := checklist.Find("go-test-full")
	if run == nil {
		t.Fatal("expected run to exist")
	}
	if run.Status != StatusFailed {
		t.Fatalf("unexpected status: %s", run.Status)
	}
	if len(run.Summary) > 1300 {
		t.Fatalf("summary should be bounded, got %d chars", len(run.Summary))
	}
	if !strings.Contains(run.Summary, "line") {
		t.Fatalf("bounded summary lost content: %q", run.Summary)
	}
}

func TestBoundExcerptInvalidLimits(t *testing.T) {
	if got := BoundExcerpt("content", 0, 10); got != "" {
		t.Fatalf("expected empty excerpt for zero line limit, got %q", got)
	}
	if got := BoundExcerpt("content", 10, 0); got != "" {
		t.Fatalf("expected empty excerpt for zero char limit, got %q", got)
	}
}

func TestCounts(t *testing.T) {
	checklist := DefaultChecklist()
	checklist.SetResult("go-test-short", StatusPassed, "ok", time.Second, time.Unix(1, 0), time.Unix(2, 0))
	checklist.SetResult("secret-scan", StatusSkipped, "not run", 0, time.Time{}, time.Time{})

	counts := checklist.Counts()
	if counts[StatusPassed] != 1 || counts[StatusSkipped] != 1 {
		t.Fatalf("unexpected counts: %#v", counts)
	}
}
