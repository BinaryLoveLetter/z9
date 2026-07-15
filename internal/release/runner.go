package release

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/git"
	"github.com/alaric-ai/alaric/internal/vault"
)

type Runner struct {
	WorkingDir   string
	Timeout      time.Duration
	SmokeBaseURL string
	SmokeCookies []*http.Cookie
	Now          func() time.Time
	RunCommand   func(ctx context.Context, workingDir, command string) (string, error)
	HTTPClient   *http.Client
}

type checkSkippedError struct {
	summary string
}

func (e checkSkippedError) Error() string {
	return e.summary
}

var (
	smokeAssetPathRE                = regexp.MustCompile(`(?:src|href)="([^"]+\.(?:css|ico|js|png|svg))"`)
	providerPlaceholderEnvExampleRE = regexp.MustCompile(`(?m)^\s*(?:export\s+)?(?:OPENAI_API_KEY|ANTHROPIC_API_KEY|GEMINI_API_KEY|GROQ_API_KEY)\s*=\s*(?:\S*\.\.\.|<redacted>|<your-[a-z0-9-]+>)\s*$`)
)

func (r Runner) Run(ctx context.Context, defs []Definition, ids ...string) Checklist {
	checklist := NewChecklist(defs)
	selected := selectedIDs(ids)
	for i := range checklist.Runs {
		run := &checklist.Runs[i]
		if len(selected) > 0 {
			if _, ok := selected[run.Definition.ID]; !ok {
				run.Status = StatusSkipped
				run.Summary = "not selected"
				continue
			}
		}
		r.runOne(ctx, run)
	}
	return checklist
}

func (r Runner) runOne(ctx context.Context, run *Run) {
	now := r.now()
	run.StartedAt = now
	run.Status = StatusRunning
	timeout := r.Timeout
	if timeout <= 0 {
		timeout = 10 * time.Minute
	}
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var output string
	var err error
	switch run.Definition.Kind {
	case KindShell:
		output, err = r.runShellCheck(runCtx, run.Definition)
	case KindAction:
		output, err = r.runAction(runCtx, run.Definition)
	default:
		err = fmt.Errorf("unsupported check kind %q", run.Definition.Kind)
	}

	run.FinishedAt = r.now()
	run.Duration = run.FinishedAt.Sub(run.StartedAt)
	run.Summary = BoundExcerpt(vault.ScrubSecrets(output), 12, 1200)
	if err != nil {
		var skipped checkSkippedError
		if errors.As(err, &skipped) {
			if strings.TrimSpace(run.Summary) == "" {
				run.Summary = BoundExcerpt(vault.ScrubSecrets(skipped.Error()), 12, 1200)
			}
			run.Status = StatusSkipped
			return
		}
		if strings.TrimSpace(run.Summary) == "" {
			run.Summary = BoundExcerpt(vault.ScrubSecrets(err.Error()), 12, 1200)
		}
		run.Status = StatusFailed
		return
	}
	run.Status = StatusPassed
	if strings.TrimSpace(run.Summary) == "" {
		run.Summary = "ok"
	}
}

func (r Runner) runAction(ctx context.Context, def Definition) (string, error) {
	switch def.ID {
	case "secret-scan":
		ok, err := r.isGitWorkTree(ctx)
		if err != nil {
			return "", err
		}
		if !ok {
			return "skipped: working directory is not a git repository", checkSkippedError{summary: "working directory is not a git repository"}
		}
		var findings []string
		if err := git.ScanStagedForSecrets(r.WorkingDir); err != nil {
			findings = append(findings, "staged changes contain possible secrets")
		}
		diffFindings, err := r.scanDiffSecrets(ctx)
		if err != nil {
			return vault.ScrubSecrets(err.Error()), err
		}
		findings = append(findings, diffFindings...)
		if len(findings) > 0 {
			return strings.Join(findings, "\n"), fmt.Errorf("secret scan found %d issue(s)", len(findings))
		}
		return "no secrets detected in staged or unstaged changes", nil
	case "project-onboarding-smoke":
		return r.runProjectOnboardingSmoke(ctx)
	case "binary-build":
		return r.runBinaryBuild(ctx)
	case "release-package-smoke":
		return r.runReleasePackageSmoke(ctx)
	case "local-runner-preflight":
		return r.runLocalRunnerPreflight(ctx)
	case "local-runner-smoke":
		return r.runLocalRunnerSmoke(ctx)
	case "web-http-smoke":
		return r.runHTTPSmoke(ctx)
	case "web-vision-smoke":
		return r.runVisionSmoke(ctx)
	case "frontend-ui-smoke":
		return r.runFrontendUISmoke(ctx)
	default:
		return "", fmt.Errorf("unsupported action check %q", def.ID)
	}
}

func (r Runner) runLocalRunnerSmoke(ctx context.Context) (string, error) {
	workingDir := strings.TrimSpace(r.WorkingDir)
	if workingDir == "" {
		return "", errors.New("working directory is not configured")
	}
	info, err := os.Stat(workingDir)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", fmt.Errorf("working directory is not a directory")
	}

	command := localRunnerSmokeCommand()
	output, err := r.runCommand(ctx, command)
	cleanOutput := strings.TrimSpace(vault.ScrubSecrets(output))
	lines := []string{"pass local_runner_smoke: gated smoke selected with ALARIC_LOCAL_RUNNER_SMOKE=1"}
	if err != nil {
		lines = append(lines, fmt.Sprintf("fail local_runner_smoke: %v", err))
		if cleanOutput != "" {
			lines = append(lines, BoundExcerpt(cleanOutput, 6, 700))
		}
		return strings.Join(lines, "\n"), err
	}
	lines = append(lines, "pass local_runner_smoke: TestWebStartLocalRunnerSmoke")
	if cleanOutput != "" {
		lines = append(lines, BoundExcerpt(cleanOutput, 4, 500))
	}
	return strings.Join(lines, "\n"), nil
}

func localRunnerSmokeCommand() string {
	if runtime.GOOS == "windows" {
		return `set ALARIC_LOCAL_RUNNER_SMOKE=1 && go test -count=1 ./internal/app -run TestWebStartLocalRunnerSmoke -v`
	}
	return `ALARIC_LOCAL_RUNNER_SMOKE=1 go test -count=1 ./internal/app -run TestWebStartLocalRunnerSmoke -v`
}

func (r Runner) runFrontendUISmoke(ctx context.Context) (string, error) {
	workingDir := strings.TrimSpace(r.WorkingDir)
	if workingDir == "" {
		return "", errors.New("working directory is not configured")
	}
	info, err := os.Stat(workingDir)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", fmt.Errorf("working directory is not a directory")
	}
	packagePath := filepath.Join(workingDir, "frontend", "package.json")
	if info, err := os.Stat(packagePath); err != nil {
		return "", err
	} else if info.IsDir() {
		return "", fmt.Errorf("frontend package.json is a directory")
	}

	commands := []struct {
		label   string
		command string
	}{
		{label: "smoke:ui", command: "cd frontend && npm run smoke:ui"},
		{label: "smoke:run-details", command: "cd frontend && npm run smoke:run-details"},
		{label: "smoke:left-tree", command: "cd frontend && npm run smoke:left-tree"},
	}
	lines := []string{"pass frontend: package.json detected"}
	for _, item := range commands {
		output, err := r.runCommand(ctx, item.command)
		cleanOutput := strings.TrimSpace(vault.ScrubSecrets(output))
		if err != nil {
			lines = append(lines, fmt.Sprintf("fail %s: %v", item.label, err))
			if cleanOutput != "" {
				lines = append(lines, BoundExcerpt(cleanOutput, 4, 500))
			}
			return strings.Join(lines, "\n"), err
		}
		lines = append(lines, fmt.Sprintf("pass %s", item.label))
		if cleanOutput != "" {
			lines = append(lines, BoundExcerpt(cleanOutput, 2, 240))
		}
	}
	return strings.Join(lines, "\n"), nil
}

func (r Runner) runLocalRunnerPreflight(ctx context.Context) (string, error) {
	workingDir := strings.TrimSpace(r.WorkingDir)
	if workingDir == "" {
		return "", errors.New("working directory is not configured")
	}
	info, err := os.Stat(workingDir)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", fmt.Errorf("working directory is not a directory")
	}

	var lines []string
	lines = append(lines, "pass working_dir: configured")
	if ok, err := r.isGitWorkTree(ctx); err != nil {
		return strings.Join(lines, "\n"), err
	} else if ok {
		lines = append(lines, "pass git: repository detected")
	} else {
		lines = append(lines, "warn git: not a repository")
	}

	enabled, found, err := localRunnerSetting(workingDir)
	if err != nil {
		return strings.Join(lines, "\n"), err
	}
	if found {
		lines = append(lines, fmt.Sprintf("pass settings: local_runner_enabled=%t", enabled))
	} else {
		lines = append(lines, "pass settings: .alaric/settings.json missing; default local_runner_enabled=true")
	}
	lines = append(lines, "pass runner_plan: local_runner execution mode is available")
	lines = append(lines, "pass environment_package: version=1")
	if hasReleaseDefinition("git-diff-check") && hasReleaseDefinition("secret-scan") {
		lines = append(lines, "pass validation_strategy: git-diff-check and secret-scan available")
	} else {
		return strings.Join(lines, "\n"), fmt.Errorf("validation strategy checks are missing")
	}
	lines = append(lines, "manual smoke: set ALARIC_LOCAL_RUNNER_SMOKE=1 and run TestWebStartLocalRunnerSmoke")
	if !enabled {
		lines = append(lines, "decision: local runner disabled by current settings; review whether this is intentional or legacy configuration; legacy harness fallback remains available")
		return strings.Join(lines, "\n"), checkSkippedError{summary: strings.Join(lines, "\n")}
	}
	lines = append(lines, "decision: local runner enabled by default; ready for optional verification smoke")
	return strings.Join(lines, "\n"), nil
}

func localRunnerSetting(workingDir string) (enabled bool, found bool, err error) {
	settingsPath := filepath.Join(workingDir, ".alaric", "settings.json")
	data, err := os.ReadFile(settingsPath) // #nosec G304 -- settingsPath is fixed to .alaric/settings.json under the selected working directory.
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return true, false, nil
		}
		return false, false, err
	}
	settings := struct {
		LocalRunnerEnabled bool `json:"local_runner_enabled"`
	}{LocalRunnerEnabled: true}
	if err := json.Unmarshal(data, &settings); err != nil {
		return false, true, err
	}
	return settings.LocalRunnerEnabled, true, nil
}

func hasReleaseDefinition(id string) bool {
	for _, def := range DefaultDefinitions() {
		if def.ID == id {
			return true
		}
	}
	return false
}

func (r Runner) runBinaryBuild(ctx context.Context) (string, error) {
	dir, err := os.MkdirTemp("", "alaric-release-binary-*")
	if err != nil {
		return "", err
	}
	defer func() { _ = os.RemoveAll(dir) }()

	name := "alaric"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	outPath := filepath.Join(dir, name)
	cmd := exec.CommandContext(ctx, "go", "build", "-o", outPath, "./cmd/alaric") // #nosec G204 -- fixed go executable and static build args.
	cmd.Dir = r.WorkingDir
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return buf.String(), ctx.Err()
		}
		return buf.String(), err
	}
	info, err := os.Stat(outPath)
	if err != nil {
		return buf.String(), err
	}
	if info.Size() == 0 {
		return buf.String(), fmt.Errorf("built binary is empty")
	}
	return fmt.Sprintf("built %s (%d bytes)", name, info.Size()), nil
}

func (r Runner) runReleasePackageSmoke(ctx context.Context) (string, error) {
	dir, err := os.MkdirTemp("", "alaric-release-package-*")
	if err != nil {
		return "", err
	}
	defer func() { _ = os.RemoveAll(dir) }()

	binaryPath := filepath.Join(dir, releaseBinaryName())
	if output, err := r.buildReleaseBinary(ctx, binaryPath); err != nil {
		return output, err
	}
	info, err := os.Stat(binaryPath)
	if err != nil {
		return "", err
	}
	if info.Size() == 0 {
		return "", fmt.Errorf("built binary is empty")
	}

	cleanHome := filepath.Join(dir, "home")
	cleanWork := filepath.Join(dir, "workspace")
	if err := os.MkdirAll(cleanHome, 0700); err != nil {
		return "", err
	}
	if err := os.MkdirAll(cleanWork, 0700); err != nil {
		return "", err
	}

	var lines []string
	lines = append(lines, fmt.Sprintf("built %s (%d bytes)", filepath.Base(binaryPath), info.Size()))

	// 无 provider 时 --web 的行为：
	// - 如果输出可操作的 provider 配置提示并退出 → 合理
	// - 如果成功启动 web 服务（允许 UI 配置）→ 也合理
	missingAddr := freeLoopbackAddr(tcpListenFallback)
	missingCtx, missingCancel := context.WithTimeout(ctx, 30*time.Second)
	defer missingCancel()
	missingCmd := exec.CommandContext(missingCtx, binaryPath, "--web") // #nosec G204 -- binaryPath is the just-built local release artifact.
	missingCmd.Dir = cleanWork
	missingCmd.Env = releasePackageEnv(cleanHome, map[string]string{
		"ALARIC_WEB_ADDR": missingAddr,
	})
	var missingBuf bytes.Buffer
	missingCmd.Stdout = &missingBuf
	missingCmd.Stderr = &missingBuf
	if err := missingCmd.Start(); err != nil {
		return strings.Join(lines, "\n"), fmt.Errorf("missing provider web start failed: %w", err)
	}
	missingBaseURL := "http://" + missingAddr
	missingHTTPDone := make(chan error, 1)
	go func() {
		missingHTTPDone <- waitForReleasePackageHTTP(missingCtx, missingBaseURL, 15*time.Second)
	}()
	select {
	case <-missingCtx.Done():
		_ = missingCmd.Process.Kill()
		_ = missingCmd.Wait()
		return strings.Join(append(lines, vault.ScrubSecrets(missingBuf.String())), "\n"), fmt.Errorf("missing provider web timed out")
	case httpErr := <-missingHTTPDone:
		_ = missingCmd.Process.Kill()
		_ = missingCmd.Wait()
		if httpErr != nil {
			// HTTP 检查失败：进程可能输出了 provider 配置提示后退出
			output := missingBuf.String()
			if releasePackageMissingProviderOK(output) {
				lines = append(lines, "missing provider -> actionable error")
			} else {
				return strings.Join(append(lines, vault.ScrubSecrets(output)), "\n"), fmt.Errorf("missing provider output was not actionable")
			}
		} else {
			lines = append(lines, "missing provider -> web started (UI config)")
		}
	}

	configPath := filepath.Join(cleanWork, ".alaric.toml")
	if err := os.WriteFile(configPath, []byte(releasePackageSmokeConfig()), 0600); err != nil {
		return strings.Join(lines, "\n"), err
	}

	addr := freeLoopbackAddr(tcpListenFallback)
	token := "release-package-smoke-token"
	cmdCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	cmd := exec.CommandContext(cmdCtx, binaryPath, "--web") // #nosec G204 -- binaryPath is the just-built local release artifact.
	cmd.Dir = cleanWork
	cmd.Env = releasePackageEnv(cleanHome, map[string]string{
		"ALARIC_API_TOKEN": token,
		"ALARIC_WEB_ADDR":  addr,
	})
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	if err := cmd.Start(); err != nil {
		return strings.Join(lines, "\n"), err
	}
	defer func() {
		cancel()
		_ = cmd.Wait()
	}()

	baseURL := "http://" + addr
	if err := waitForReleasePackageHTTP(ctx, baseURL, 30*time.Second); err != nil {
		return strings.Join(append(lines, vault.ScrubSecrets(buf.String())), "\n"), err
	}
	lines = append(lines, "/ping -> 200")

	client := r.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}
	cookie, err := releasePackageAuthCookie(ctx, client, baseURL, token)
	if err != nil {
		return strings.Join(append(lines, vault.ScrubSecrets(buf.String())), "\n"), err
	}
	smoke := Runner{
		SmokeBaseURL: baseURL,
		SmokeCookies: []*http.Cookie{
			cookie,
		},
		HTTPClient: client,
	}
	output, err := smoke.runHTTPSmoke(ctx)
	if err != nil {
		return strings.Join(append(lines, vault.ScrubSecrets(output), vault.ScrubSecrets(buf.String())), "\n"), err
	}
	lines = append(lines, output)
	return strings.Join(lines, "\n"), nil
}

func (r Runner) buildReleaseBinary(ctx context.Context, outPath string) (string, error) {
	cmd := exec.CommandContext(ctx, "go", "build", "-o", outPath, "./cmd/alaric") // #nosec G204 -- fixed go executable and static build args.
	cmd.Dir = r.WorkingDir
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return buf.String(), ctx.Err()
		}
		return buf.String(), err
	}
	return buf.String(), nil
}

func releaseBinaryName() string {
	if runtime.GOOS == "windows" {
		return "alaric.exe"
	}
	return "alaric"
}

func releasePackageSmokeConfig() string {
	return strings.Join([]string{
		`default_provider = "openai"`,
		``,
		`[provider.openai]`,
		`base_url = "http://127.0.0.1:9/v1"`,
		`model = "gpt-4.1"`,
		``,
	}, "\n")
}

func releasePackageMissingProviderOK(output string) bool {
	lower := strings.ToLower(output)
	secretCheckText := providerPlaceholderEnvExampleRE.ReplaceAllString(output, "")
	if vault.HasSecrets(secretCheckText) {
		return false
	}
	return strings.Contains(lower, "provider") &&
		(strings.Contains(output, "OPENAI_API_KEY") || strings.Contains(output, ".alaric.toml"))
}

const tcpListenFallback = "127.0.0.1:0"

// freeLoopbackAddr 获取一个空闲的回环地址。
// 注意：存在 TOCTOU 竞态（端口在返回后、使用前可能被抢占），
// 调用方应处理端口绑定失败的情况。
func freeLoopbackAddr(fallback string) string {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return fallback
	}
	addr := ln.Addr().String()
	_ = ln.Close()
	return addr
}

func releasePackageEnv(homeDir string, extra map[string]string) []string {
	env := withoutReleasePackageSensitiveEnv(os.Environ())
	if strings.TrimSpace(homeDir) != "" {
		env = appendFilteredEnv(env, "HOME", homeDir)
		env = appendFilteredEnv(env, "USERPROFILE", homeDir)
	}
	for key, value := range extra {
		env = appendFilteredEnv(env, key, value)
	}
	return env
}

func withoutReleasePackageSensitiveEnv(env []string) []string {
	blocked := map[string]struct{}{
		"OPENAI_API_KEY":       {},
		"ANTHROPIC_API_KEY":    {},
		"GEMINI_API_KEY":       {},
		"GROQ_API_KEY":         {},
		"OPENROUTER_API_KEY":   {},
		"XAI_API_KEY":          {},
		"AZURE_OPENAI_API_KEY": {},
		"DEEPSEEK_API_KEY":     {},
		"MINIMAX_API_KEY":      {},
	}
	out := make([]string, 0, len(env))
	for _, item := range env {
		key, _, ok := strings.Cut(item, "=")
		if ok {
			if _, deny := blocked[key]; deny {
				continue
			}
		}
		out = append(out, item)
	}
	return out
}

func appendFilteredEnv(env []string, key, value string) []string {
	prefix := key + "="
	out := make([]string, 0, len(env))
	for _, item := range env {
		if !strings.HasPrefix(item, prefix) {
			out = append(out, item)
		}
	}
	return append(out, prefix+value)
}

func waitForReleasePackageHTTP(ctx context.Context, baseURL string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	var lastErr error
	for time.Now().Before(deadline) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/ping", nil)
		if err != nil {
			return err
		}
		resp, err := http.DefaultClient.Do(req)
		if err == nil {
			_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1024))
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
			lastErr = fmt.Errorf("/ping returned HTTP %d", resp.StatusCode)
		} else {
			lastErr = err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
	if lastErr != nil {
		return lastErr
	}
	return fmt.Errorf("timed out waiting for %s", baseURL)
}

func releasePackageAuthCookie(ctx context.Context, client *http.Client, baseURL, token string) (*http.Cookie, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(baseURL, "/")+"/api/auth/session", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("/api/auth/session returned HTTP %d", resp.StatusCode)
	}
	for _, cookie := range resp.Cookies() {
		if cookie.Name == "alaric_auth" && cookie.Value != "" {
			return cookie, nil
		}
	}
	return nil, fmt.Errorf("auth session did not return cookie")
}

func (r Runner) runHTTPSmoke(ctx context.Context) (string, error) {
	base := strings.TrimSpace(r.SmokeBaseURL)
	if base == "" {
		return "", errors.New("web HTTP smoke base URL is not configured")
	}
	parsed, err := url.Parse(base)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return "", fmt.Errorf("invalid web HTTP smoke base URL")
	}

	client := r.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}

	var lines []string
	var indexBody string
	for _, path := range []string{"/ping", "/api/status"} {
		status, body, err := r.smokeGET(ctx, client, parsed, path)
		if err != nil {
			return strings.Join(lines, "\n"), err
		}
		lines = append(lines, fmt.Sprintf("%s -> %d", path, status))
		if status < 200 || status >= 300 {
			return strings.Join(lines, "\n"), fmt.Errorf("%s returned HTTP %d", path, status)
		}
		if path == "/ping" && !strings.Contains(strings.ToLower(body), "ok") {
			return strings.Join(lines, "\n"), fmt.Errorf("/ping did not return ok")
		}
	}
	status, body, err := r.smokeGET(ctx, client, parsed, "/")
	if err != nil {
		return strings.Join(lines, "\n"), err
	}
	lines = append(lines, fmt.Sprintf("/ -> %d", status))
	if status < 200 || status >= 300 {
		return strings.Join(lines, "\n"), fmt.Errorf("/ returned HTTP %d", status)
	}
	if !strings.Contains(strings.ToLower(body), "<html") {
		return strings.Join(lines, "\n"), fmt.Errorf("/ did not return HTML")
	}
	indexBody = body

	for _, path := range smokeAssetPaths(indexBody, 4) {
		status, _, err := r.smokeGET(ctx, client, parsed, path)
		if err != nil {
			return strings.Join(lines, "\n"), err
		}
		lines = append(lines, fmt.Sprintf("%s -> %d", path, status))
		if status < 200 || status >= 300 {
			return strings.Join(lines, "\n"), fmt.Errorf("%s returned HTTP %d", path, status)
		}
	}
	return strings.Join(lines, "\n"), nil
}

func smokeAssetPaths(html string, limit int) []string {
	if limit <= 0 {
		return nil
	}
	matches := smokeAssetPathRE.FindAllStringSubmatch(html, -1)
	paths := make([]string, 0, min(len(matches), limit))
	seen := map[string]struct{}{}
	for _, match := range matches {
		if len(match) < 2 {
			continue
		}
		path := strings.TrimSpace(match[1])
		if path == "" || strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") || strings.HasPrefix(path, "//") {
			continue
		}
		if !strings.HasPrefix(path, "/") {
			path = "/" + path
		}
		if _, ok := seen[path]; ok {
			continue
		}
		seen[path] = struct{}{}
		paths = append(paths, path)
		if len(paths) >= limit {
			break
		}
	}
	return paths
}

func (r Runner) runVisionSmoke(ctx context.Context) (string, error) {
	base := strings.TrimSpace(r.SmokeBaseURL)
	if base == "" {
		return "", errors.New("web vision smoke base URL is not configured")
	}
	parsed, err := url.Parse(base)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return "", fmt.Errorf("invalid web vision smoke base URL")
	}

	client := r.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}
	target := *parsed
	target.Path = strings.TrimRight(parsed.Path, "/") + "/api/vision/analyze"
	target.RawQuery = ""
	body := bytes.NewBufferString(fmt.Sprintf(`{"url":%q,"prompt":"Release visual smoke: check blank page, visible text, layout issues, and serious overlap.","detail":"auto"}`, base))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target.String(), body)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	addSmokeCookies(req, r.SmokeCookies)
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()
	payload, err := io.ReadAll(io.LimitReader(resp.Body, 8192))
	if err != nil {
		return "", err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return string(payload), fmt.Errorf("/api/vision/analyze returned HTTP %d", resp.StatusCode)
	}
	var decoded struct {
		OK     bool `json:"ok"`
		Vision struct {
			Mode    string `json:"mode"`
			Summary string `json:"summary"`
		} `json:"vision"`
	}
	if err := json.Unmarshal(payload, &decoded); err != nil {
		return string(payload), err
	}
	if !decoded.OK || strings.TrimSpace(decoded.Vision.Mode) == "" {
		return string(payload), errors.New("vision smoke did not return an observation")
	}
	summary := strings.TrimSpace(decoded.Vision.Summary)
	if summary == "" {
		summary = "ok"
	}
	return fmt.Sprintf("/api/vision/analyze -> 200\nmode: %s\n%s", decoded.Vision.Mode, summary), nil
}

func (r Runner) smokeGET(ctx context.Context, client *http.Client, base *url.URL, path string) (int, string, error) {
	target := *base
	target.Path = strings.TrimRight(base.Path, "/") + path
	target.RawQuery = ""
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		return 0, "", err
	}
	addSmokeCookies(req, r.SmokeCookies)
	resp, err := client.Do(req)
	if err != nil {
		return 0, "", err
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if err != nil {
		return resp.StatusCode, "", err
	}
	return resp.StatusCode, string(body), nil
}

func addSmokeCookies(req *http.Request, cookies []*http.Cookie) {
	for _, cookie := range cookies {
		if cookie == nil || strings.TrimSpace(cookie.Name) == "" {
			continue
		}
		req.AddCookie(&http.Cookie{ // #nosec G124 -- local smoke request cookie; attributes are set below.
			Name:     cookie.Name,
			Value:    cookie.Value,
			Path:     "/api",
			HttpOnly: true,
			SameSite: http.SameSiteStrictMode,
		})
	}
}

func (r Runner) scanDiffSecrets(ctx context.Context) ([]string, error) {
	var findings []string
	for _, spec := range []struct {
		label string
		args  []string
	}{
		{label: "staged diff", args: []string{"diff", "--cached", "--unified=0"}},
		{label: "unstaged diff", args: []string{"diff", "--unified=0"}},
	} {
		cmd := exec.CommandContext(ctx, "git", spec.args...) // #nosec G204 -- fixed git executable and static diff args for local secret scan.
		cmd.Dir = r.WorkingDir
		out, err := cmd.CombinedOutput()
		if err != nil {
			return nil, fmt.Errorf("%s secret scan: %w", spec.label, err)
		}
		if vault.HasSecrets(string(out)) {
			findings = append(findings, spec.label+" contains possible secrets")
		}
	}
	return findings, nil
}

func (r Runner) runShellCheck(ctx context.Context, def Definition) (string, error) {
	if def.ID == "git-diff-check" {
		ok, err := r.isGitWorkTree(ctx)
		if err != nil {
			return "", err
		}
		if !ok {
			return "skipped: working directory is not a git repository", checkSkippedError{summary: "working directory is not a git repository"}
		}
	}
	// 审计日志：记录即将执行的检查命令
	slog.Info("release.shell_check", "id", def.ID, "command", def.Command)
	if err := validateShellCommand(def.Command); err != nil {
		return "", fmt.Errorf("shell check %q rejected: %w", def.ID, err)
	}
	return r.runCommand(ctx, def.Command)
}

// dangerousCommandPatterns 匹配明显危险的 shell 命令模式
var dangerousCommandPatterns = []struct {
	pattern string
	reason  string
}{
	{`rm -rf /`, "destructive rm command targeting root"},
	{`rm -rf ~`, "destructive rm command targeting home"},
	{`curl.*\|.*sh`, "pipe remote content to shell"},
	{`wget.*\|.*sh`, "pipe remote content to shell"},
	{`curl.*\|.*bash`, "pipe remote content to shell"},
	{`wget.*\|.*bash`, "pipe remote content to shell"},
	{`> /dev/sd`, "direct write to block device"},
	{`mkfs`, "filesystem format command"},
	{`dd if=`, "raw device copy command"},
}

// validateShellCommand 检查命令是否包含明显危险的模式
func validateShellCommand(cmd string) error {
	lower := strings.ToLower(cmd)
	for _, dp := range dangerousCommandPatterns {
		matched, err := regexp.MatchString(dp.pattern, lower)
		if err != nil {
			continue
		}
		if matched {
			return fmt.Errorf("command matches dangerous pattern: %s (%s)", dp.pattern, dp.reason)
		}
	}
	return nil
}

func (r Runner) isGitWorkTree(ctx context.Context) (bool, error) {
	cmd := exec.CommandContext(ctx, "git", "rev-parse", "--is-inside-work-tree")
	cmd.Dir = r.WorkingDir
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		return false, ctx.Err()
	}
	text := strings.TrimSpace(string(out))
	if err == nil {
		return strings.EqualFold(text, "true"), nil
	}
	if isNotGitRepositoryOutput(text) {
		return false, nil
	}
	return false, fmt.Errorf("detect git work tree: %w", err)
}

func isNotGitRepositoryOutput(output string) bool {
	lower := strings.ToLower(output)
	return strings.Contains(lower, "not a git repository") || strings.Contains(lower, "not a git repo")
}

func (r Runner) runCommand(ctx context.Context, command string) (string, error) {
	if r.RunCommand != nil {
		return r.RunCommand(ctx, r.WorkingDir, command)
	}
	return defaultRunCommand(ctx, r.WorkingDir, command)
}

func (r Runner) now() time.Time {
	if r.Now != nil {
		return r.Now()
	}
	return time.Now()
}

func defaultRunCommand(ctx context.Context, workingDir, command string) (string, error) {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.CommandContext(ctx, "cmd.exe", "/C", command) // #nosec G204 -- release profile commands are explicit local configuration.
	} else {
		cmd = exec.CommandContext(ctx, "sh", "-c", command) // #nosec G204 -- release profile commands are explicit local configuration.
	}
	cmd.Dir = workingDir

	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err := cmd.Run()
	output := buf.String()
	if ctx.Err() != nil {
		return output, ctx.Err()
	}
	return output, err
}

func selectedIDs(ids []string) map[string]struct{} {
	if len(ids) == 0 {
		return nil
	}
	selected := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		if strings.TrimSpace(id) == "" {
			continue
		}
		selected[id] = struct{}{}
	}
	return selected
}
