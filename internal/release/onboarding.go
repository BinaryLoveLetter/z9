package release

import (
	"context"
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

	isGitRepo := false
	if ok, err := r.isGitWorkTree(ctx); err != nil {
		warnings = append(warnings, "git status unavailable: "+vault.ScrubSecrets(err.Error()))
	} else if ok {
		isGitRepo = true
		lines = append(lines, "pass git: repository detected")
		if out, err := r.runGitForOnboarding(ctx, "status", "--porcelain"); err != nil {
			warnings = append(warnings, "git status unavailable: "+vault.ScrubSecrets(err.Error()))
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

	secretIgnorePaths := onboardingSecretIgnorePaths()
	localCredentialPaths := onboardingLocalCredentialPathspecs()
	if isGitRepo {
		if ignored, err := r.gitIgnoresAllInGitWorkTree(ctx, secretIgnorePaths...); err != nil {
			warnings = append(warnings, "secret ignore check unavailable: "+vault.ScrubSecrets(err.Error()))
		} else if missing := missingPaths(secretIgnorePaths, ignored); len(missing) == 0 && len(ignored) > 0 {
			lines = append(lines, "pass ignored_paths: "+strings.Join(ignored, ", "))
		} else if len(ignored) > 0 {
			warnings = append(warnings, "some common local credential paths are not ignored: "+strings.Join(missing, ", "))
		} else {
			warnings = append(warnings, "no common local credential paths are ignored")
		}

		trackedPathspecs := append(append([]string{}, localCredentialPaths...), ".alaric/")
		tracked, err := r.trackedGitFilesInGitWorkTree(ctx, trackedPathspecs...)
		if err != nil {
			warnings = append(warnings, "tracked secret file check unavailable: "+vault.ScrubSecrets(err.Error()))
		} else {
			trackedCredentials, trackedRuntimeArtifacts := splitTrackedOnboardingPaths(tracked)
			if len(trackedCredentials) > 0 {
				lines = append(lines, "fail sensitive_files: tracked local credential path(s): "+strings.Join(trackedCredentials, ", "))
			} else {
				lines = append(lines, "pass sensitive_files: no common local credential paths are tracked")
			}
			if len(trackedRuntimeArtifacts) > 0 {
				warnings = append(warnings, "runtime artifact paths are tracked: "+strings.Join(trackedRuntimeArtifacts, ", "))
			}
		}
	}

	envProviders := detectedProviderEnvNames()
	if len(envProviders) > 0 {
		lines = append(lines, "pass provider_env: "+strings.Join(envProviders, ", "))
	} else {
		warnings = append(warnings, "no provider environment variables detected")
	}

	profile := InferEnvironmentProfile(workingDir)
	commands := profile.CommandStrings()
	if len(commands) > 0 {
		lines = append(lines, "pass commands: "+strings.Join(commands, "; "))
	} else {
		warnings = append(warnings, "no common build or test commands detected")
	}
	if len(profile.MissingCategories) > 0 && len(commands) > 0 {
		warnings = append(warnings, "missing inferred command categories: "+strings.Join(profile.MissingCategories, ", "))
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
	cmd := exec.CommandContext(gitCtx, "git", args...) // #nosec G204 -- fixed git executable; onboarding args are built by release checks and passed without a shell.
	cmd.Dir = r.WorkingDir
	out, err := cmd.CombinedOutput()
	if gitCtx.Err() != nil {
		return string(out), gitCtx.Err()
	}
	return string(out), err
}

func (r Runner) runGitForOnboardingInput(ctx context.Context, input string, args ...string) (string, error) {
	gitCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(gitCtx, "git", args...) // #nosec G204 -- fixed git executable; onboarding args are built by release checks and passed without a shell.
	cmd.Dir = r.WorkingDir
	cmd.Stdin = strings.NewReader(input)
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
	return r.gitIgnoresAllInGitWorkTree(ctx, paths...)
}

func (r Runner) gitIgnoresAllInGitWorkTree(ctx context.Context, paths ...string) ([]string, error) {
	if len(paths) == 0 {
		return nil, nil
	}
	out, err := r.runGitForOnboardingInput(ctx, strings.Join(paths, "\n")+"\n", "check-ignore", "--stdin")
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok && exit.ExitCode() == 1 {
			return nil, nil
		}
		return nil, err
	}
	return nonEmptyLines(out), nil
}

func (r Runner) trackedGitFiles(ctx context.Context, paths ...string) ([]string, error) {
	if ok, err := r.isGitWorkTree(ctx); err != nil {
		return nil, err
	} else if !ok {
		return nil, nil
	}
	return r.trackedGitFilesInGitWorkTree(ctx, paths...)
}

func (r Runner) trackedGitFilesInGitWorkTree(ctx context.Context, paths ...string) ([]string, error) {
	args := append([]string{"ls-files", "--"}, paths...)
	out, err := r.runGitForOnboarding(ctx, args...)
	if err != nil {
		return nil, err
	}
	return nonEmptyLines(out), nil
}

func splitTrackedOnboardingPaths(paths []string) ([]string, []string) {
	var credentials []string
	var runtimeArtifacts []string
	for _, path := range paths {
		normalized := filepath.ToSlash(strings.TrimSpace(path))
		if strings.HasPrefix(strings.ToLower(normalized), ".alaric/") {
			runtimeArtifacts = append(runtimeArtifacts, path)
			continue
		}
		credentials = append(credentials, path)
	}
	return credentials, runtimeArtifacts
}

func onboardingSecretIgnorePaths() []string {
	return []string{
		".env", ".env.local", ".env.production",
		".alaric.toml", ".z9.toml", ".z9.local.toml", ".alaric/probe.md",
		"credentials", "credentials.json", "credentials.yml", "credentials.yaml", "credentials-test.json",
		"service-account-test.json",
		"secrets.yml", "secrets.yaml",
		"id_rsa", "id_ed25519", "id_ecdsa",
		"sample.pem", "sample.key", "sample.pkcs12", "sample.pfx",
	}
}

func onboardingLocalCredentialPathspecs() []string {
	return []string{
		".env", ".env.local", ".env.production",
		".alaric.toml", ".z9.toml", ".z9.local.toml",
		"credentials", "credentials*.json", "credentials.yml", "credentials.yaml",
		"service-account*.json",
		"secrets.yml", "secrets.yaml",
		"id_rsa", "id_ed25519", "id_ecdsa",
		"*.pem", "*.key", "*.pkcs12", "*.pfx",
	}
}

func missingPaths(want, got []string) []string {
	seen := make(map[string]struct{}, len(got))
	for _, path := range got {
		seen[path] = struct{}{}
	}
	var missing []string
	for _, path := range want {
		if _, ok := seen[path]; !ok {
			missing = append(missing, path)
		}
	}
	return missing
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

func nonEmptyLines(text string) []string {
	var lines []string
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines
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
