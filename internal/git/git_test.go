package git

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const testGitTimeout = 15 * time.Second

func initGitRepo(t *testing.T, dir string) {
	t.Helper()
	runGit(t, dir, "init")
	runGit(t, dir, "config", "user.email", "test@test.com")
	runGit(t, dir, "config", "user.name", "Test")
}

func skipShortGitIntegration(t *testing.T) {
	t.Helper()
	if testing.Short() {
		t.Skip("skipping git integration test in short mode")
	}
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), testGitTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, string(out))
	}
}

// ============================================================================
// Branch
// ============================================================================

func TestCreateBranch(t *testing.T) {
	skipShortGitIntegration(t)
	dir := t.TempDir()
	initGitRepo(t, dir)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0644)
	runGit(t, dir, "add", "a.txt")
	runGit(t, dir, "commit", "-m", "init")

	if err := CreateBranch(dir, "feature/test"); err != nil {
		t.Fatalf("CreateBranch: %v", err)
	}
	branch, err := CurrentBranch(dir)
	if err != nil {
		t.Fatalf("CurrentBranch: %v", err)
	}
	if branch != "feature/test" {
		t.Errorf("expected branch 'feature/test', got %q", branch)
	}
}

func TestCreateBranch_AlreadyExists(t *testing.T) {
	skipShortGitIntegration(t)
	dir := t.TempDir()
	initGitRepo(t, dir)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0644)
	runGit(t, dir, "add", "a.txt")
	runGit(t, dir, "commit", "-m", "init")
	_ = CreateBranch(dir, "feature/test")

	if err := CreateBranch(dir, "feature/test"); err == nil {
		t.Error("expected error for existing branch")
	}
}

func TestCreateBranch_EmptyName(t *testing.T) {
	if err := CreateBranch("/tmp", ""); err == nil {
		t.Error("expected error for empty name")
	}
}

// ============================================================================
// Stage & Commit
// ============================================================================

func TestStageAllAndCommit(t *testing.T) {
	skipShortGitIntegration(t)
	dir := t.TempDir()
	initGitRepo(t, dir)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0644)
	runGit(t, dir, "add", "a.txt")
	runGit(t, dir, "commit", "-m", "init")

	// Make a change
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("modified"), 0644)

	if err := StageAll(dir); err != nil {
		t.Fatalf("StageAll: %v", err)
	}

	has, err := HasStagedChanges(dir)
	if err != nil {
		t.Fatalf("HasStagedChanges: %v", err)
	}
	if !has {
		t.Error("expected staged changes")
	}

	// Commit should pass (no secrets in this content)
	if err := Commit(dir, "test: modify a.txt"); err != nil {
		t.Fatalf("Commit: %v", err)
	}

	// After commit, no staged changes
	has, _ = HasStagedChanges(dir)
	if has {
		t.Error("expected no staged changes after commit")
	}
}

func TestCommit_NoStagedChanges(t *testing.T) {
	skipShortGitIntegration(t)
	dir := t.TempDir()
	initGitRepo(t, dir)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0644)
	runGit(t, dir, "add", "a.txt")
	runGit(t, dir, "commit", "-m", "init")

	if err := Commit(dir, "empty commit"); err == nil {
		t.Error("expected error for no staged changes")
	}
}

func TestHasUnstagedChanges(t *testing.T) {
	skipShortGitIntegration(t)
	dir := t.TempDir()
	initGitRepo(t, dir)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0644)
	runGit(t, dir, "add", "a.txt")
	runGit(t, dir, "commit", "-m", "init")

	// No changes initially
	has, err := HasUnstagedChanges(dir)
	if err != nil {
		t.Fatalf("HasUnstagedChanges: %v", err)
	}
	if has {
		t.Error("expected no unstaged changes")
	}

	// Make a change
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("modified"), 0644)
	has, _ = HasUnstagedChanges(dir)
	if !has {
		t.Error("expected unstaged changes")
	}
}

// ============================================================================
// Secret scanning
// ============================================================================

func TestScanStagedForSecrets_CleanContent(t *testing.T) {
	skipShortGitIntegration(t)
	dir := t.TempDir()
	initGitRepo(t, dir)
	os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n\nfunc main() {}"), 0644)
	runGit(t, dir, "add", "main.go")
	runGit(t, dir, "commit", "-m", "init")

	// Modify with clean content
	os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n\nfunc main() { println(\"hello\") }"), 0644)
	runGit(t, dir, "add", "main.go")

	if err := ScanStagedForSecrets(dir); err != nil {
		t.Errorf("expected no secrets, got: %v", err)
	}
}

func TestScanStagedForSecrets_APIKey(t *testing.T) {
	skipShortGitIntegration(t)
	dir := t.TempDir()
	initGitRepo(t, dir)
	os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main"), 0644)
	runGit(t, dir, "add", "main.go")
	runGit(t, dir, "commit", "-m", "init")

	// Add an API key
	os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n\nconst key = \""+gitTestSecretValue("proj-deadbeef1234567890abcdef")+"\"\n"), 0644)
	runGit(t, dir, "add", "main.go")

	if err := ScanStagedForSecrets(dir); err == nil {
		t.Error("expected secrets detected for API key")
	}
}

func TestScanStagedForSecrets_SensitiveFile(t *testing.T) {
	skipShortGitIntegration(t)
	dir := t.TempDir()
	initGitRepo(t, dir)
	os.WriteFile(filepath.Join(dir, "app.go"), []byte("package main"), 0644)
	runGit(t, dir, "add", "app.go")
	runGit(t, dir, "commit", "-m", "init")

	// Try to stage a .env file
	os.WriteFile(filepath.Join(dir, ".env"), []byte("PORT=3000"), 0644)
	runGit(t, dir, "add", ".env")

	if err := ScanStagedForSecrets(dir); err == nil {
		t.Error("expected secrets detected for .env file")
	}
}

func TestScanStagedForSecrets_AllowsDeletingSensitiveFile(t *testing.T) {
	skipShortGitIntegration(t)
	dir := t.TempDir()
	initGitRepo(t, dir)
	os.WriteFile(filepath.Join(dir, ".env"), []byte("PORT=3000"), 0644)
	runGit(t, dir, "add", "-f", ".env")
	runGit(t, dir, "commit", "-m", "init")

	os.Remove(filepath.Join(dir, ".env"))
	runGit(t, dir, "add", ".env")

	if err := ScanStagedForSecrets(dir); err != nil {
		t.Errorf("expected deleting sensitive file to pass, got: %v", err)
	}
}

func TestFindSecrets_InCode(t *testing.T) {
	tests := []struct {
		content   string
		hasSecret bool
	}{
		{"func main() {}", false},
		{"const key = \"" + gitTestSecretValue("abc123def456ghi789jkl") + "\"", true},
		{"ghp_" + "abcdefghijklmnopqrstuvwxyz1234567890", true},
		{"api_key: 'normal config'", false},
		{"api_key: '" + gitTestSecretValue("proj-longsecretkeyhere") + "'", true},
	}
	for _, tt := range tests {
		found := findSecrets(tt.content)
		if tt.hasSecret && len(found) == 0 {
			t.Errorf("expected secrets in: %s", tt.content)
		}
		if !tt.hasSecret && len(found) > 0 {
			t.Errorf("unexpected secrets in: %s", tt.content)
		}
	}
}

func gitTestSecretValue(body string) string {
	return "sk" + "-" + body
}

func TestIsSensitiveFile(t *testing.T) {
	tests := []struct {
		name      string
		sensitive bool
	}{
		{"main.go", false},
		{".env", true},
		{"app.env.local", true},
		{".env.production", true},
		{".z9.toml", true},
		{".z9.local.toml", true},
		{".alaric", true},
		{".alaric/settings.json", true},
		{".Alaric/settings.json", true},
		{"nested/.alaric/settings.json", true},
		{"nested/.ALARIC/state.json", true},
		{"id_rsa", true},
		{"id_ed25519", true},
		{"id_ecdsa", true},
		{"server.key", true},
		{"bundle.pkcs12", true},
		{"bundle.pfx", true},
		{"credentials", true},
		{"credentials.json", true},
		{"credentials-prod.json", true},
		{"credentials.yaml", true},
		{"secrets.yml", true},
		{"secrets.yaml", true},
		{"service-account-dev.json", true},
		{"config.yml", false},
	}
	for _, tt := range tests {
		if got := isSensitiveFile(tt.name); got != tt.sensitive {
			t.Errorf("isSensitiveFile(%q) = %v, want %v", tt.name, got, tt.sensitive)
		}
	}
}

// ============================================================================
// PR / URL parsing
// ============================================================================

func TestParseOwnerRepo(t *testing.T) {
	tests := []struct {
		url  string
		want string
	}{
		{"git@github.com:owner/repo.git", "owner/repo"},
		{"https://github.com/owner/repo.git", "owner/repo"},
		{"https://github.com/owner/repo", "owner/repo"},
		{"git@gitlab.com:other/repo.git", ""},
	}
	for _, tt := range tests {
		got := parseOwnerRepo(tt.url)
		if got != tt.want {
			t.Errorf("parseOwnerRepo(%q) = %q, want %q", tt.url, got, tt.want)
		}
	}
}

func TestCheckGitHubStatusNonGit(t *testing.T) {
	dir := t.TempDir()

	got := CheckGitHubStatus(dir)

	if got.State != "not_git" {
		t.Fatalf("expected not_git, got %#v", got)
	}
	if !got.GitInstalled {
		t.Fatalf("expected git to be available in test environment")
	}
}

func TestCheckGitHubStatusGitHubRemoteWithoutGHRequirement(t *testing.T) {
	skipShortGitIntegration(t)
	dir := t.TempDir()
	initGitRepo(t, dir)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0644)
	runGit(t, dir, "add", "a.txt")
	runGit(t, dir, "commit", "-m", "init")
	runGit(t, dir, "remote", "add", "origin", "https://github.com/owner/repo.git")

	got := CheckGitHubStatus(dir)

	if got.OwnerRepo != "owner/repo" {
		t.Fatalf("expected owner/repo, got %#v", got)
	}
	if got.RemoteURL != "https://github.com/owner/repo.git" {
		t.Fatalf("expected sanitized remote URL, got %#v", got)
	}
	switch got.State {
	case "gh_missing", "auth_missing", "insufficient_permission", "network_failure", "available":
	default:
		t.Fatalf("unexpected state for GitHub remote: %#v", got)
	}
}

func TestCheckGitHubStatusSanitizesRemoteURL(t *testing.T) {
	skipShortGitIntegration(t)
	dir := t.TempDir()
	initGitRepo(t, dir)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0644)
	runGit(t, dir, "add", "a.txt")
	runGit(t, dir, "commit", "-m", "init")
	runGit(t, dir, "remote", "add", "origin", "https://user:credential@example.com/owner/repo.git")

	got := CheckGitHubStatus(dir)

	if strings.Contains(got.RemoteURL, "user") || strings.Contains(got.RemoteURL, "credential") {
		t.Fatalf("remote URL should be scrubbed, got %#v", got)
	}
}

func TestDryRunPRGeneratesManualPreview(t *testing.T) {
	skipShortGitIntegration(t)
	dir := t.TempDir()
	initGitRepo(t, dir)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0644)
	runGit(t, dir, "add", "a.txt")
	runGit(t, dir, "commit", "-m", "init")
	runGit(t, dir, "checkout", "-b", "feature/test")
	runGit(t, dir, "remote", "add", "origin", "https://github.com/owner/repo.git")

	got, err := DryRunPR(dir, CreatePROpts{Title: "Add thing", Body: "Body text", Draft: true})
	if err != nil {
		t.Fatalf("DryRunPR: %v", err)
	}

	if got.Automated {
		t.Fatalf("dry-run must not be automated: %#v", got)
	}
	if got.Base != "main" || got.Head != "feature/test" || !got.Draft {
		t.Fatalf("unexpected preview metadata: %#v", got)
	}
	if !strings.Contains(got.URL, "https://github.com/owner/repo/compare/main...feature/test") {
		t.Fatalf("unexpected preview URL: %s", got.URL)
	}
}

func TestCheckGitHubChecksUnavailableWithoutRemote(t *testing.T) {
	skipShortGitIntegration(t)
	dir := t.TempDir()
	initGitRepo(t, dir)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0644)
	runGit(t, dir, "add", "a.txt")
	runGit(t, dir, "commit", "-m", "init")

	got := CheckGitHubChecks(dir)

	if got.State != "unavailable" || got.Status.State != "no_remote" {
		t.Fatalf("expected unavailable/no_remote, got %#v", got)
	}
}

func TestCheckGitHubChecksSummarizesRollup(t *testing.T) {
	skipShortGitIntegration(t)
	dir := t.TempDir()
	initGitRepo(t, dir)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0644)
	runGit(t, dir, "add", "a.txt")
	runGit(t, dir, "commit", "-m", "init")
	runGit(t, dir, "checkout", "-b", "feature/test")
	runGit(t, dir, "remote", "add", "origin", "https://github.com/owner/repo.git")
	withFakeGH(t, `{
		"number": 12,
		"url": "https://github.com/owner/repo/pull/12",
		"headRefName": "feature/test",
		"baseRefName": "main",
		"statusCheckRollup": [
			{"name":"unit","status":"COMPLETED","conclusion":"SUCCESS","detailsUrl":"https://github.com/owner/repo/actions/runs/1"},
			{"name":"lint","status":"IN_PROGRESS","conclusion":""},
			{"name":"security","status":"COMPLETED","conclusion":"FAILURE"}
		]
	}`, nil)

	got := CheckGitHubChecks(dir)

	if got.State != "failed" {
		t.Fatalf("expected failed state, got %#v", got)
	}
	if got.PRNumber != 12 || got.PRURL == "" || got.Base != "main" || got.Head != "feature/test" {
		t.Fatalf("unexpected PR metadata: %#v", got)
	}
	if got.Total != 3 || got.Successful != 1 || got.Pending != 1 || got.Failed != 1 || got.Skipped != 0 {
		t.Fatalf("unexpected check counts: %#v", got)
	}
	if got.Status.State != "available" || !got.Status.AuthConfigured {
		t.Fatalf("expected available GitHub status, got %#v", got.Status)
	}
}

func TestCheckGitHubChecksNoPullRequest(t *testing.T) {
	skipShortGitIntegration(t)
	dir := t.TempDir()
	initGitRepo(t, dir)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0644)
	runGit(t, dir, "add", "a.txt")
	runGit(t, dir, "commit", "-m", "init")
	runGit(t, dir, "remote", "add", "origin", "https://github.com/owner/repo.git")
	withFakeGH(t, "no pull requests found for branch", fmt.Errorf("exit status 1"))

	got := CheckGitHubChecks(dir)

	if got.State != "no_pr" {
		t.Fatalf("expected no_pr, got %#v", got)
	}
}

func TestCheckGitHubReviewCommentsBuildsTaskCandidates(t *testing.T) {
	skipShortGitIntegration(t)
	dir := t.TempDir()
	initGitRepo(t, dir)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0644)
	runGit(t, dir, "add", "a.txt")
	runGit(t, dir, "commit", "-m", "init")
	runGit(t, dir, "checkout", "-b", "feature/test")
	runGit(t, dir, "remote", "add", "origin", "https://github.com/owner/repo.git")
	withFakeGHResponses(t, map[string]fakeGHResult{
		"pr view --json number,url,headRefName,baseRefName,comments,reviews,files": {
			out: `{
				"number": 34,
				"url": "https://github.com/owner/repo/pull/34",
				"headRefName": "feature/test",
				"baseRefName": "main",
				"comments": [
					{"id":"issue-comment-1","body":"Please update the docs.","author":{"login":"reviewer"},"url":"https://github.com/owner/repo/pull/34#issuecomment-1"}
				],
				"reviews": [
					{"id":"review-1","body":"Overall this needs one small cleanup.","author":{"login":"lead"},"state":"CHANGES_REQUESTED","submittedAt":"2026-05-26T01:00:00Z"}
				],
				"files": [{"path":"a.txt"}]
			}`,
		},
		"api repos/owner/repo/pulls/34/comments --paginate --slurp": {
			out: `[[
				{
					"id": 101,
					"html_url": "https://github.com/owner/repo/pull/34#discussion_r101",
					"user": {"login": "reviewer"},
					"body": "This branch should handle nil input.",
					"path": "internal/app/app.go",
					"line": 42,
					"side": "RIGHT",
					"created_at": "2026-05-26T00:00:00Z"
				}
			]]`,
		},
	})

	got := CheckGitHubReviewComments(dir)

	if got.State != "available" {
		t.Fatalf("expected available, got %#v", got)
	}
	if got.PRNumber != 34 || got.PRURL == "" || got.Base != "main" || got.Head != "feature/test" || got.FileCount != 1 {
		t.Fatalf("unexpected PR metadata: %#v", got)
	}
	if got.Total != 3 || len(got.Tasks) != 3 {
		t.Fatalf("expected three comments and tasks, got %#v", got)
	}
	first := got.Comments[0]
	if first.Source != "review_comment" || first.Path != "internal/app/app.go" || first.Line != 42 || first.Author != "reviewer" {
		t.Fatalf("unexpected review comment normalization: %#v", first)
	}
	task := got.Tasks[0]
	if task.Path != "internal/app/app.go" || task.Line != 42 || !strings.Contains(task.Title, "internal/app/app.go:42") {
		t.Fatalf("unexpected task candidate: %#v", task)
	}
	if !strings.Contains(task.Prompt, "This branch should handle nil input.") || !strings.Contains(task.Prompt, "运行相关验证") {
		t.Fatalf("unexpected task prompt: %q", task.Prompt)
	}
}

func TestCheckGitHubReviewCommentsNoComments(t *testing.T) {
	skipShortGitIntegration(t)
	dir := t.TempDir()
	initGitRepo(t, dir)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0644)
	runGit(t, dir, "add", "a.txt")
	runGit(t, dir, "commit", "-m", "init")
	runGit(t, dir, "remote", "add", "origin", "https://github.com/owner/repo.git")
	withFakeGHResponses(t, map[string]fakeGHResult{
		"pr view --json number,url,headRefName,baseRefName,comments,reviews,files": {
			out: `{"number":35,"url":"https://github.com/owner/repo/pull/35","headRefName":"main","baseRefName":"main","comments":[],"reviews":[],"files":[]}`,
		},
		"api repos/owner/repo/pulls/35/comments --paginate --slurp": {
			out: `[[]]`,
		},
	})

	got := CheckGitHubReviewComments(dir)

	if got.State != "no_comments" || got.Total != 0 || len(got.Tasks) != 0 {
		t.Fatalf("expected no comments, got %#v", got)
	}
}

func TestDryRunUpdatePRBuildsPreviewWithoutRemoteWrite(t *testing.T) {
	skipShortGitIntegration(t)
	dir := t.TempDir()
	initGitRepo(t, dir)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0644)
	runGit(t, dir, "add", "a.txt")
	runGit(t, dir, "commit", "-m", "init")
	runGit(t, dir, "remote", "add", "origin", "https://github.com/owner/repo.git")
	rec := withFakeGHResponses(t, map[string]fakeGHResult{
		"pr view --json number,url,title": {
			out: `{"number":12,"url":"https://github.com/owner/repo/pull/12","title":"Old title"}`,
		},
	})

	got, err := DryRunUpdatePR(dir, UpdatePROpts{Title: "New title", Body: "Updated body"})
	if err != nil {
		t.Fatalf("DryRunUpdatePR: %v", err)
	}

	if got.Kind != "pr_update" || got.PRNumber != 12 || got.Title != "New title" || got.Body != "Updated body" || got.OwnerRepo != "owner/repo" {
		t.Fatalf("unexpected preview: %#v", got)
	}
	if len(rec.inputCommands) != 0 {
		t.Fatalf("dry-run should not call gh with stdin, got %#v", rec.inputCommands)
	}
}

func TestUpdatePRUsesBodyFileStdin(t *testing.T) {
	skipShortGitIntegration(t)
	dir := t.TempDir()
	initGitRepo(t, dir)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0644)
	runGit(t, dir, "add", "a.txt")
	runGit(t, dir, "commit", "-m", "init")
	runGit(t, dir, "remote", "add", "origin", "https://github.com/owner/repo.git")
	rec := withFakeGHResponses(t, map[string]fakeGHResult{
		"pr view --json number,url,title": {
			out: `{"number":12,"url":"https://github.com/owner/repo/pull/12","title":"Old title"}`,
		},
		"pr edit 12 --title New title --body-file -": {
			out:       "",
			wantInput: "Updated body",
		},
	})

	got, err := UpdatePR(dir, UpdatePROpts{Title: "New title", Body: "Updated body"})
	if err != nil {
		t.Fatalf("UpdatePR: %v", err)
	}

	if !got.OK || got.Kind != "pr_update" || got.URL != "https://github.com/owner/repo/pull/12" {
		t.Fatalf("unexpected result: %#v", got)
	}
	if len(rec.inputCommands) != 1 || rec.inputCommands[0].args != "pr edit 12 --title New title --body-file -" || rec.inputCommands[0].input != "Updated body" {
		t.Fatalf("unexpected gh stdin calls: %#v", rec.inputCommands)
	}
}

func TestPostPRCommentUsesIssueCommentEndpoint(t *testing.T) {
	skipShortGitIntegration(t)
	dir := t.TempDir()
	initGitRepo(t, dir)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0644)
	runGit(t, dir, "add", "a.txt")
	runGit(t, dir, "commit", "-m", "init")
	runGit(t, dir, "remote", "add", "origin", "https://github.com/owner/repo.git")
	rec := withFakeGHResponses(t, map[string]fakeGHResult{
		"pr view --json number,url,title": {
			out: `{"number":12,"url":"https://github.com/owner/repo/pull/12","title":"PR title"}`,
		},
		"api repos/owner/repo/issues/12/comments --method POST --input -": {
			out:       `{"html_url":"https://github.com/owner/repo/pull/12#issuecomment-9"}`,
			wantInput: `{"body":"Looks good"}`,
		},
	})

	got, err := PostPRComment(dir, PRCommentOpts{Body: "Looks good"})
	if err != nil {
		t.Fatalf("PostPRComment: %v", err)
	}

	if !got.OK || got.Kind != "pr_comment" || got.URL != "https://github.com/owner/repo/pull/12#issuecomment-9" {
		t.Fatalf("unexpected result: %#v", got)
	}
	if len(rec.inputCommands) != 1 || rec.inputCommands[0].args != "api repos/owner/repo/issues/12/comments --method POST --input -" {
		t.Fatalf("unexpected gh stdin calls: %#v", rec.inputCommands)
	}
}

func TestPostPRCommentRepliesToReviewComment(t *testing.T) {
	skipShortGitIntegration(t)
	dir := t.TempDir()
	initGitRepo(t, dir)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0644)
	runGit(t, dir, "add", "a.txt")
	runGit(t, dir, "commit", "-m", "init")
	runGit(t, dir, "remote", "add", "origin", "https://github.com/owner/repo.git")
	rec := withFakeGHResponses(t, map[string]fakeGHResult{
		"pr view --json number,url,title": {
			out: `{"number":12,"url":"https://github.com/owner/repo/pull/12","title":"PR title"}`,
		},
		"api repos/owner/repo/pulls/comments/101/replies --method POST --input -": {
			out:       `{"html_url":"https://github.com/owner/repo/pull/12#discussion_r101"}`,
			wantInput: `{"body":"Fixed in latest commit"}`,
		},
	})

	got, err := PostPRComment(dir, PRCommentOpts{Body: "Fixed in latest commit", CommentID: "101", Source: "review_comment"})
	if err != nil {
		t.Fatalf("PostPRComment review reply: %v", err)
	}

	if !got.OK || got.Kind != "review_comment_reply" || got.URL != "https://github.com/owner/repo/pull/12#discussion_r101" {
		t.Fatalf("unexpected result: %#v", got)
	}
	if len(rec.inputCommands) != 1 || rec.inputCommands[0].args != "api repos/owner/repo/pulls/comments/101/replies --method POST --input -" {
		t.Fatalf("unexpected gh stdin calls: %#v", rec.inputCommands)
	}
}

func TestDryRunPostPRCommentRejectsNonNumericReviewCommentID(t *testing.T) {
	skipShortGitIntegration(t)
	dir := t.TempDir()
	initGitRepo(t, dir)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0644)
	runGit(t, dir, "add", "a.txt")
	runGit(t, dir, "commit", "-m", "init")
	runGit(t, dir, "remote", "add", "origin", "https://github.com/owner/repo.git")
	rec := withFakeGHResponses(t, map[string]fakeGHResult{
		"pr view --json number,url,title": {
			out: `{"number":12,"url":"https://github.com/owner/repo/pull/12","title":"PR title"}`,
		},
	})

	_, err := DryRunPostPRComment(dir, PRCommentOpts{Body: "Reply", CommentID: "discussion_r101", Source: "review_comment"})
	if err == nil || !strings.Contains(err.Error(), "numeric") {
		t.Fatalf("expected numeric id error, got %v", err)
	}
	if len(rec.inputCommands) != 0 {
		t.Fatalf("rejected dry-run should not call gh with stdin, got %#v", rec.inputCommands)
	}
}

func TestParseGitHubReviewCommentItemsSupportsSlurpedPages(t *testing.T) {
	got, err := parseGitHubReviewCommentItems(`[
		[{"id": 1, "body": "first"}],
		[{"id": 2, "body": "second"}]
	]`)
	if err != nil {
		t.Fatalf("parse slurped pages: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected two flattened comments, got %#v", got)
	}
}

func withFakeGH(t *testing.T, prViewOut string, prViewErr error) {
	t.Helper()
	withFakeGHResponses(t, map[string]fakeGHResult{
		"pr view --json number,url,headRefName,baseRefName,statusCheckRollup": {
			out: prViewOut,
			err: prViewErr,
		},
	})
}

type fakeGHResult struct {
	out       string
	err       error
	wantInput string
}

type fakeGHInputCommand struct {
	args  string
	input string
}

type fakeGHRecorder struct {
	inputCommands []fakeGHInputCommand
}

func withFakeGHResponses(t *testing.T, responses map[string]fakeGHResult) *fakeGHRecorder {
	t.Helper()
	oldLookup := lookupExecutable
	oldRunGH := runGHCommand
	oldRunGHWithInput := runGHCommandWithInput
	rec := &fakeGHRecorder{}
	lookupExecutable = func(file string) (string, error) {
		if file == "gh" {
			return "fake-gh", nil
		}
		return exec.LookPath(file)
	}
	runGHCommand = func(workingDir, ghPath string, args ...string) (string, error) {
		switch strings.Join(args, " ") {
		case "auth status -h github.com":
			return "", nil
		default:
			key := strings.Join(args, " ")
			if result, ok := responses[key]; ok {
				return result.out, result.err
			}
			return "", fmt.Errorf("unexpected gh command: %s", key)
		}
	}
	runGHCommandWithInput = func(workingDir, ghPath, input string, args ...string) (string, error) {
		key := strings.Join(args, " ")
		result, ok := responses[key]
		if !ok {
			return "", fmt.Errorf("unexpected gh command with input: %s", key)
		}
		if result.wantInput != "" && result.wantInput != input {
			return "", fmt.Errorf("unexpected stdin for %s: got %q want %q", key, input, result.wantInput)
		}
		rec.inputCommands = append(rec.inputCommands, fakeGHInputCommand{args: key, input: input})
		return result.out, result.err
	}
	t.Cleanup(func() {
		lookupExecutable = oldLookup
		runGHCommand = oldRunGH
		runGHCommandWithInput = oldRunGHWithInput
	})
	return rec
}

// ============================================================================
// classifyGHPRViewError 测试
// ============================================================================

func TestClassifyGHPRViewError_NoPR(t *testing.T) {
	code, msg := classifyGHPRViewError(fmt.Errorf("error"), "no pull requests found")
	if code != "no_pr" {
		t.Errorf("期望 no_pr，得到 %q", code)
	}
	if msg == "" {
		t.Error("消息不应为空")
	}
}

func TestClassifyGHPRViewError_AuthMissing(t *testing.T) {
	code, _ := classifyGHPRViewError(fmt.Errorf("error"), "not logged in")
	if code != "auth_missing" {
		t.Errorf("期望 auth_missing，得到 %q", code)
	}
}

func TestClassifyGHPRViewError_Permission(t *testing.T) {
	code, _ := classifyGHPRViewError(fmt.Errorf("error"), "forbidden access")
	if code != "insufficient_permission" {
		t.Errorf("期望 insufficient_permission，得到 %q", code)
	}
}

func TestClassifyGHPRViewError_Network(t *testing.T) {
	code, _ := classifyGHPRViewError(fmt.Errorf("timeout"), "")
	if code != "network_failure" {
		t.Errorf("期望 network_failure，得到 %q", code)
	}
}

func TestClassifyGHPRViewError_Unknown(t *testing.T) {
	code, _ := classifyGHPRViewError(fmt.Errorf("something"), "weird output")
	if code != "unknown_error" {
		t.Errorf("期望 unknown_error，得到 %q", code)
	}
}

// ============================================================================
// firstStringField 测试
// ============================================================================

func TestFirstStringField_Found(t *testing.T) {
	item := map[string]any{"name": "test", "value": 42}
	result := firstStringField(item, "name", "title")
	if result != "test" {
		t.Errorf("期望 'test'，得到 %q", result)
	}
}

func TestFirstStringField_SecondName(t *testing.T) {
	item := map[string]any{"title": "hello"}
	result := firstStringField(item, "name", "title")
	if result != "hello" {
		t.Errorf("期望 'hello'，得到 %q", result)
	}
}

func TestFirstStringField_NotFound(t *testing.T) {
	item := map[string]any{"value": 42}
	result := firstStringField(item, "name", "title")
	if result != "" {
		t.Errorf("期望空字符串，得到 %q", result)
	}
}

func TestFirstStringField_WithSpaces(t *testing.T) {
	item := map[string]any{"name": "  trimmed  "}
	result := firstStringField(item, "name")
	if result != "trimmed" {
		t.Errorf("期望 'trimmed'，得到 %q", result)
	}
}
