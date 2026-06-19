package git

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/alaric-ai/alaric/internal/vault"
)

// ============================================================================
// Pre-commit safety scanning
// ============================================================================

// sensitiveFilePatterns are files that should NEVER be committed.
var sensitiveFilePatterns = []string{
	".env", ".env.local", ".env.production",
	".z9.toml", ".z9.local.toml",
	"credentials", "credentials*.json", "credentials.yml", "credentials.yaml",
	"*.pem", "*.key", "*.pkcs12", "*.pfx",
	"id_rsa", "id_ed25519", "id_ecdsa",
	"secrets.yml", "secrets.yaml",
	"service-account*.json",
	".alaric.toml", // may contain API keys
}

// secretPatterns match common API key / token formats in file content.
var secretPatterns = []struct {
	pattern *regexp.Regexp
	label   string
}{
	{regexp.MustCompile(`sk-[a-zA-Z0-9_-]{20,}`), "OpenAI/Anthropic API key (sk-...)"},
	{regexp.MustCompile(`(?:api_key|apikey|api-key)\s*[:=]\s*['\x60]?\s*[a-zA-Z0-9_-]{20,}`), "API key assignment"},
	{regexp.MustCompile(`ghp_[a-zA-Z0-9]{36}`), "GitHub personal access token"},
	{regexp.MustCompile(`github_pat_[a-zA-Z0-9_]{22,}`), "GitHub fine-grained token"},
	{regexp.MustCompile(`(?:password|passwd)\s*[:=]\s*["\x60]?[^\s"]{8,}["\x60]?`), "Hardcoded password"},
	{regexp.MustCompile(`(?:secret|token)\s*[:=]\s*["\x60]?[a-zA-Z0-9_-]{16,}["\x60]?`), "Hardcoded secret/token"},
	{regexp.MustCompile(`AKIA[0-9A-Z]{16}`), "AWS access key"},
	{regexp.MustCompile(`ya29\.[0-9A-Za-z\-_]+`), "Google OAuth token"},
	{regexp.MustCompile(`(?:xox[baprs]-)[0-9A-Za-z-]+`), "Slack token"},
}

// ScanStagedForSecrets scans all staged files for sensitive content.
// Returns an error if any secrets or sensitive files are detected.
func ScanStagedForSecrets(workingDir string) error {
	// Get list of staged files
	cmd := exec.Command("git", "diff", "--cached", "--name-only", "--diff-filter=ACMR")
	cmd.Dir = workingDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("list staged files: %w", err)
	}
	files := strings.Split(strings.TrimSpace(string(out)), "\n")

	var violations []string

	for _, file := range files {
		file = strings.TrimSpace(file)
		if file == "" {
			continue
		}

		// Check 1: sensitive file name
		if isSensitiveFile(file) {
			violations = append(violations, fmt.Sprintf("⚠ 敏感文件: %s (禁止提交)", file))
			continue
		}

		// Check 2: file content
		content, err := getStagedContent(workingDir, file)
		if err != nil {
			continue // skip unreadable files
		}
		if secrets := findSecrets(content); len(secrets) > 0 {
			for _, s := range secrets {
				violations = append(violations, fmt.Sprintf("⚠ %s: %s", file, s))
			}
		} else if vault.HasSecrets(content) {
			// vault.HasSecrets 覆盖了更广泛的模式，补充 git 包 secretPatterns 未覆盖的检测
			violations = append(violations, fmt.Sprintf("⚠ %s: 检测到疑似机密信息（API Key / Token / Password）", file))
		}
	}

	if len(violations) > 0 {
		return fmt.Errorf("安全检查发现 %d 个问题:\n%s\n\n提交已阻止。请移除敏感信息后重试。",
			len(violations), strings.Join(violations, "\n"))
	}

	return nil
}

// isSensitiveFile checks whether a file path matches sensitive file patterns.
func isSensitiveFile(path string) bool {
	normalized := filepath.ToSlash(strings.TrimSpace(path))
	lowerPath := strings.ToLower(normalized)
	if lowerPath == ".alaric" || strings.HasPrefix(lowerPath, ".alaric/") || strings.Contains(lowerPath, "/.alaric/") {
		return true
	}

	name := filepath.Base(path)
	lower := strings.ToLower(name)
	for _, pattern := range sensitiveFilePatterns {
		// Try glob matching first (handles *.key, *.pem)
		if matched, _ := filepath.Match(pattern, name); matched {
			return true
		}
		if matched, _ := filepath.Match(pattern, lower); matched {
			return true
		}
		// For exact patterns without wildcards (like ".env"), also match suffix
		if !strings.ContainsRune(pattern, '*') && strings.HasSuffix(lower, strings.ToLower(pattern)) {
			return true
		}
	}
	// Built-in suffix checks
	ext := strings.ToLower(filepath.Ext(name))
	if ext == ".pem" || ext == ".key" || ext == ".pfx" || ext == ".pkcs12" {
		return true
	}
	return false
}

// getStagedContent reads the staged version of a file.
func getStagedContent(workingDir, file string) (string, error) {
	cmd := exec.Command("git", "show", ":"+file) // #nosec G204 -- fixed git executable; file path is passed as an argument, not through a shell.
	cmd.Dir = workingDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// findSecrets scans content for API keys, tokens, and passwords.
func findSecrets(content string) []string {
	var found []string
	for _, sp := range secretPatterns {
		match := sp.pattern.FindString(content)
		if match != "" {
			found = append(found, fmt.Sprintf("检测到疑似 %s", sp.label))
		}
	}
	return found
}

// ============================================================================
// Unstaged content scan (for review, not commit blocking)
// ============================================================================

// ScanFileForSecrets checks a single file for secret patterns.
// Returns a list of human-readable warnings.
func ScanFileForSecrets(path string) ([]string, error) {
	data, err := os.ReadFile(path) // #nosec G304 -- caller supplies explicit local file path for secret scanning.
	if err != nil {
		return nil, err
	}
	return findSecrets(string(data)), nil
}
