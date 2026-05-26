package release

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/provider"
	"github.com/alaric-ai/alaric/internal/vault"
)

func (r Runner) runProjectOnboardingSmoke(ctx context.Context) (string, error) {
	workingDir := strings.TrimSpace(r.WorkingDir)
	if workingDir == "" {
		return "", fmt.Errorf("working directory is not configured")
	}
	info, err := os.Stat(workingDir)
	if err != nil {
		return "", fmt.Errorf("working directory is not accessible: %w", err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("working directory is not a directory")
	}

	var lines []string
	var warnings []string
	lines = append(lines, fmt.Sprintf("pass working_dir: accessible (name: %s)", filepath.Base(filepath.Clean(workingDir))))

	if ok, err := r.isGitWorkTree(ctx); err != nil {
		warnings = append(warnings, "git status unavailable: "+err.Error())
	} else if ok {
		lines = append(lines, "pass git: repository detected")
		if out, err := r.runGitForOnboarding(ctx, "status", "--porcelain"); err != nil {
			warnings = append(warnings, "git status unavailable: "+err.Error())
		} else {
			changed := countNonEmptyLines(out)
			if changed > 0 {
				lines = append(lines, fmt.Sprintf("warn git_status: %d changed file(s)", changed))
			} else {
				lines = append(lines, "pass git_status: clean")
			}
		}
	} else {
		lines = append(lines, "skip git: not a repository; git-only checks are skipped")
	}

	instructionFiles := existingProjectFiles(workingDir, []string{"AGENTS.md", "ALARIC.md", "README.md"})
	if len(instructionFiles) > 0 {
		lines = append(lines, "pass project_instructions: "+strings.Join(instructionFiles, ", "))
	} else {
		warnings = append(warnings, "no AGENTS.md, ALARIC.md, or README.md found")
	}

	if hasFile(workingDir, ".alaric.toml") {
		lines = append(lines, "pass config: .alaric.toml present")
	} else if hasFile(workingDir, ".z9.toml") {
		lines = append(lines, "pass config: .z9.toml present")
	} else if hasFile(workingDir, ".z9.example.toml") {
		lines = append(lines, "pass config: example config present")
	} else {
		lines = append(lines, "skip config: no project config file")
	}

	secretIgnorePaths := []string{".env", ".env.local", ".alaric.toml", ".z9.toml", ".z9.local.toml", ".alaric/"}
	localCredentialPaths := []string{".env", ".env.local", ".alaric.toml", ".z9.toml", ".z9.local.toml"}
	if ignored, err := r.gitIgnoresAll(ctx, secretIgnorePaths...); err != nil {
		warnings = append(warnings, "secret ignore check unavailable: "+err.Error())
	} else if len(ignored) > 0 {
		lines = append(lines, "pass ignored_paths: "+strings.Join(ignored, ", "))
	} else {
		warnings = append(warnings, "no common local credential paths are ignored")
	}
	if tracked, err := r.trackedGitFiles(ctx, localCredentialPaths...); err != nil {
		warnings = append(warnings, "tracked secret file check unavailable: "+err.Error())
	} else if len(tracked) > 0 {
		lines = append(lines, "fail sensitive_files: tracked local credential path(s): "+strings.Join(tracked, ", "))
	} else {
		lines = append(lines, "pass sensitive_files: no common local credential paths are tracked")
	}
	if tracked, err := r.trackedGitFiles(ctx, ".alaric/"); err != nil {
		warnings = append(warnings, "tracked runtime artifact check unavailable: "+err.Error())
	} else if len(tracked) > 0 {
		warnings = append(warnings, "runtime artifact paths are tracked: "+strings.Join(tracked, ", "))
	}

	envProviders := detectedProviderEnvNames()
	if len(envProviders) > 0 {
		lines = append(lines, "pass provider_env: "+strings.Join(envProviders, ", "))
	} else {
		warnings = append(warnings, "no provider environment variables detected")
	}

	commands := detectedProjectCommands(workingDir)
	if len(commands) > 0 {
		lines = append(lines, "pass commands: "+strings.Join(commands, "; "))
	} else {
		warnings = append(warnings, "no common build or test commands detected")
	}

	lines = append(lines, onboardingPermissionSummary(workingDir))
	if len(warnings) > 0 {
		sort.Strings(warnings)
		for _, warning := range warnings {
			lines = append(lines, "warn "+vault.ScrubSecrets(warning))
		}
	}
	summary := fmt.Sprintf(
		"summary: pass=%d warn=%d skip=%d fail=%d",
		countStatusLines(lines, "pass"),
		countStatusLines(lines, "warn"),
		countStatusLines(lines, "skip"),
		countStatusLines(lines, "fail"),
	)
	lines = append([]string{summary}, lines...)
	if countStatusLines(lines, "fail") > 0 {
		return strings.Join(lines, "\n"), fmt.Errorf("project onboarding smoke found failing item(s)")
	}
	return strings.Join(lines, "\n"), nil
}

func (r Runner) runGitForOnboarding(ctx context.Context, args ...string) (string, error) {
	gitCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(gitCtx, "git", args...)
	cmd.Dir = r.WorkingDir
	out, err := cmd.CombinedOutput()
	if gitCtx.Err() != nil {
		return string(out), gitCtx.Err()
	}
	return string(out), err
}

func (r Runner) gitIgnoresAll(ctx context.Context, paths ...string) ([]string, error) {
	if ok, err := r.isGitWorkTree(ctx); err != nil {
		return nil, err
	} else if !ok {
		return nil, nil
	}
	var ignored []string
	for _, path := range paths {
		_, err := r.runGitForOnboarding(ctx, "check-ignore", "-q", "--", path)
		if err == nil {
			ignored = append(ignored, path)
			continue
		}
		if exit, ok := err.(*exec.ExitError); ok && exit.ExitCode() == 1 {
			continue
		}
		return ignored, err
	}
	return ignored, nil
}

func (r Runner) trackedGitFiles(ctx context.Context, paths ...string) ([]string, error) {
	if ok, err := r.isGitWorkTree(ctx); err != nil {
		return nil, err
	} else if !ok {
		return nil, nil
	}
	args := append([]string{"ls-files", "--"}, paths...)
	out, err := r.runGitForOnboarding(ctx, args...)
	if err != nil {
		return nil, err
	}
	var tracked []string
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			tracked = append(tracked, line)
		}
	}
	return tracked, nil
}

func existingProjectFiles(workingDir string, names []string) []string {
	var out []string
	for _, name := range names {
		if hasFile(workingDir, name) {
			out = append(out, name)
		}
	}
	return out
}

func hasFile(workingDir, name string) bool {
	info, err := os.Stat(filepath.Join(workingDir, name))
	return err == nil && !info.IsDir()
}

func hasDir(workingDir, name string) bool {
	info, err := os.Stat(filepath.Join(workingDir, name))
	return err == nil && info.IsDir()
}

func countNonEmptyLines(text string) int {
	count := 0
	for _, line := range strings.Split(text, "\n") {
		if strings.TrimSpace(line) != "" {
			count++
		}
	}
	return count
}

func countStatusLines(lines []string, status string) int {
	prefix := status + " "
	count := 0
	for _, line := range lines {
		if strings.HasPrefix(line, prefix) {
			count++
		}
	}
	return count
}

func detectedProviderEnvNames() []string {
	var names []string
	for _, d := range provider.DetectableProviders {
		if d.EnvAPIKey == "" {
			continue
		}
		if os.Getenv(d.EnvAPIKey) != "" {
			names = append(names, d.EnvAPIKey)
		}
	}
	sort.Strings(names)
	return names
}

func detectedProjectCommands(workingDir string) []string {
	var commands []string
	if hasFile(workingDir, "go.mod") {
		commands = append(commands, "go test -count=1 ./...", "go build ./...")
	}
	if hasFile(workingDir, "package.json") {
		commands = append(commands, npmInstallCommand(workingDir))
		for _, script := range preferredNPMScripts(workingDir) {
			commands = append(commands, "npm run "+script)
		}
	}
	if hasDir(workingDir, "frontend") {
		frontendDir := filepath.Join(workingDir, "frontend")
		if hasFile(frontendDir, "package.json") {
			commands = append(commands, "cd frontend && "+npmInstallCommand(frontendDir))
			for _, script := range preferredNPMScripts(frontendDir) {
				commands = append(commands, "cd frontend && npm run "+script)
			}
		}
	}
	if hasFile(workingDir, "Makefile") || hasFile(workingDir, "makefile") {
		commands = append(commands, "make test")
	}
	if hasFile(workingDir, "pyproject.toml") {
		commands = append(commands, "python -m pytest")
	}
	if hasFile(workingDir, "Cargo.toml") {
		commands = append(commands, "cargo test")
	}
	return commands
}

func npmInstallCommand(dir string) string {
	if hasFile(dir, "package-lock.json") || hasFile(dir, "npm-shrinkwrap.json") {
		return "npm ci"
	}
	return "npm install"
}

func preferredNPMScripts(dir string) []string {
	scripts := readPackageScripts(filepath.Join(dir, "package.json"))
	if len(scripts) == 0 {
		return nil
	}
	var out []string
	for _, name := range []string{"lint", "test"} {
		if _, ok := scripts[name]; ok {
			out = append(out, name)
		}
	}
	if _, ok := scripts["build:embed"]; ok {
		out = append(out, "build:embed")
	} else if _, ok := scripts["build"]; ok {
		out = append(out, "build")
	}
	return out
}

func readPackageScripts(path string) map[string]string {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var pkg struct {
		Scripts map[string]string `json:"scripts"`
	}
	if err := json.Unmarshal(data, &pkg); err != nil {
		return nil
	}
	return pkg.Scripts
}

func onboardingPermissionSummary(workingDir string) string {
	var parts []string
	if hasFile(workingDir, ".alaric.toml") {
		parts = append(parts, "project config can override permission_mode")
	} else {
		parts = append(parts, "default permission_mode applies")
	}
	if hasFile(workingDir, ".alaric.toml") {
		parts = append(parts, "sandbox setting can be read from project config")
	} else {
		parts = append(parts, "default sandbox setting applies")
	}
	return "pass permission_sandbox: " + strings.Join(parts, "; ")
}
