package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/config"
)

func TestWebHistorySummaryRetainsSanitizedRunsAndDiagnostics(t *testing.T) {
	srv := &webServer{}
	srv.recordTestHistory(&webTestSummary{
		Command: "go test ./internal/app",
		Status:  "failed",
		Packages: []webTestPackageInfo{{
			Package:  "github.com/alaric-ai/alaric/internal/app",
			Status:   "failed",
			Duration: "0.12s",
		}},
		Failures: []string{"provider failed: api" + "_key=local-example-value"},
	})
	srv.recordDiagnosticsHistory([]commands.LSPDiagnostic{{
		File:     "internal/app/web.go",
		Line:     12,
		Column:   3,
		Severity: "error",
		Message:  "token" + "=local-example-value",
	}})
	srv.recordDiagnosticsHistory([]commands.LSPDiagnostic{{
		File:     "internal/app/web.go",
		Line:     12,
		Column:   3,
		Severity: "error",
		Message:  "token" + "=local-example-value",
	}})

	got := srv.historySummary()
	if len(got.TestRuns) != 1 || len(got.Diagnostics) != 1 {
		t.Fatalf("unexpected history: %#v", got)
	}
	if strings.Contains(strings.Join(got.TestRuns[0].Failures, "\n"), "local-example-value") {
		t.Fatalf("test history should be sanitized: %#v", got.TestRuns[0])
	}
	if strings.Contains(got.Diagnostics[0].Message, "local-example-value") {
		t.Fatalf("diagnostic history should be sanitized: %#v", got.Diagnostics[0])
	}
	if got.TestRuns[0].At == 0 || got.Diagnostics[0].At == 0 || got.UpdatedAt == 0 {
		t.Fatalf("history timestamps should be set: %#v", got)
	}
}

func TestWebHistoryPersistsByProject(t *testing.T) {
	dataDir := t.TempDir()
	workingDir := t.TempDir()
	srv := &webServer{cfg: &config.Config{DataDir: dataDir, WorkingDir: workingDir}}
	srv.recordTestHistory(&webTestSummary{
		Command:  "go test ./internal/app",
		Status:   "failed",
		Failures: []string{"bear" + "er local-sensitive-value"},
	})
	srv.recordDiagnosticsHistory([]commands.LSPDiagnostic{{
		File:     "internal/app/web.go",
		Line:     42,
		Column:   7,
		Severity: "error",
		Message:  "api" + "_key=local-sensitive-value",
	}})

	path := srv.historyStorePath()
	if path == "" {
		t.Fatal("expected history store path")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read history store: %v", err)
	}
	if strings.Contains(string(data), "local-sensitive-value") {
		t.Fatalf("history store should be sanitized: %s", string(data))
	}

	restarted := &webServer{cfg: &config.Config{DataDir: dataDir, WorkingDir: workingDir}}
	got := restarted.historySummary()
	if len(got.TestRuns) != 1 || got.TestRuns[0].Command != "go test ./internal/app" {
		t.Fatalf("expected persisted test run: %#v", got)
	}
	if len(got.Diagnostics) != 1 || got.Diagnostics[0].File != "internal/app/web.go" {
		t.Fatalf("expected persisted diagnostic: %#v", got)
	}
	if strings.Contains(strings.Join(got.TestRuns[0].Failures, "\n"), "local-sensitive-value") || strings.Contains(got.Diagnostics[0].Message, "local-sensitive-value") {
		t.Fatalf("restored history should be sanitized: %#v", got)
	}

	other := &webServer{cfg: &config.Config{DataDir: dataDir, WorkingDir: t.TempDir()}}
	if other.historyStorePath() == path {
		t.Fatalf("history store should be project-scoped")
	}
	if otherGot := other.historySummary(); len(otherGot.TestRuns) != 0 || len(otherGot.Diagnostics) != 0 {
		t.Fatalf("other project should not load history: %#v", otherGot)
	}
}

func TestWebWorkingDirUsesAppConfigWhenServerConfigMissing(t *testing.T) {
	dataDir := t.TempDir()
	workingDir := t.TempDir()
	srv := &webServer{app: &App{Config: &config.Config{
		DataDir:    dataDir,
		WorkingDir: workingDir,
	}}}

	if got := srv.webWorkingDir(); got != workingDir {
		t.Fatalf("webWorkingDir() = %q, want app config working dir %q", got, workingDir)
	}
	path := srv.historyStorePath()
	if path == "" {
		t.Fatal("expected history store path from app config")
	}
	if !strings.HasPrefix(filepath.Clean(path), filepath.Clean(filepath.Join(dataDir, "web-history"))) {
		t.Fatalf("history store path should use app config data dir, got %q", path)
	}
}

func TestWebGitSummaryIncludesDiffFiles(t *testing.T) {
	skipRealGitIntegrationInShort(t)
	dir := t.TempDir()
	runWebGitTestCommand(t, dir, "init")
	runWebGitTestCommand(t, dir, "config", "user.email", "test@example.invalid")
	runWebGitTestCommand(t, dir, "config", "user.name", "Test User")
	path := filepath.Join(dir, "tracked.txt")
	if err := os.WriteFile(path, []byte("old\n"), 0600); err != nil {
		t.Fatalf("write tracked: %v", err)
	}
	runWebGitTestCommand(t, dir, "add", "tracked.txt")
	runWebGitTestCommand(t, dir, "commit", "-m", "base")
	if err := os.WriteFile(path, []byte("old\nnew\n"), 0600); err != nil {
		t.Fatalf("modify tracked: %v", err)
	}
	runWebGitTestCommand(t, dir, "add", "tracked.txt")
	if err := os.WriteFile(path, []byte("old\nnew\nagain\n"), 0600); err != nil {
		t.Fatalf("modify tracked again: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "new.txt"), []byte("fresh\n"), 0600); err != nil {
		t.Fatalf("write untracked: %v", err)
	}

	summary := webGitSummaryFor(dir)
	if summary.StagedFiles == 0 || summary.DirtyFiles == 0 {
		t.Fatalf("unexpected git counts: %#v", summary)
	}
	var tracked webGitFileSummary
	for _, file := range summary.Files {
		if file.Path == "tracked.txt" {
			tracked = file
			break
		}
	}
	if tracked.Path == "" || tracked.Staged == "" || tracked.Unstaged == "" {
		t.Fatalf("tracked file missing staged/unstaged status: %#v", summary.Files)
	}
	if tracked.Group != "mixed" {
		t.Fatalf("expected mixed group for tracked file: %#v", tracked)
	}
	if summary.Groups.Mixed != 1 || summary.MixedFiles != 1 || summary.UntrackedFiles != 1 {
		t.Fatalf("unexpected git groups: %#v", summary)
	}
	if summary.AddedLines == 0 || tracked.Added == 0 {
		t.Fatalf("expected added line stats: %#v", summary)
	}
	if len(tracked.Lines) == 0 {
		t.Fatalf("expected diff lines for tracked file: %#v", tracked)
	}
}

func TestWebGitSummaryForContextHonorsCanceledContext(t *testing.T) {
	dir := t.TempDir()
	runWebGitTestCommand(t, dir, "init")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	summary := webGitSummaryForContext(ctx, dir)
	if summary.Error == "" {
		t.Fatalf("expected canceled context error")
	}
}

func TestWebGitSummarySkipsNonGitDirectory(t *testing.T) {
	summary := webGitSummaryFor(t.TempDir())
	if summary.Branch != "unknown" {
		t.Fatalf("branch = %q, want unknown", summary.Branch)
	}
	if summary.Error != "working directory is not a git repository" {
		t.Fatalf("error = %q", summary.Error)
	}
	if len(summary.Files) != 0 {
		t.Fatalf("expected no files for non-git directory, got %#v", summary.Files)
	}
}

func TestWebGitSummaryGroupsChangedFiles(t *testing.T) {
	skipRealGitIntegrationInShort(t)
	dir := t.TempDir()
	runWebGitTestCommand(t, dir, "init")
	runWebGitTestCommand(t, dir, "config", "user.email", "test@example.invalid")
	runWebGitTestCommand(t, dir, "config", "user.name", "Test User")
	files := map[string]string{
		"staged.txt":   "base\n",
		"unstaged.txt": "base\n",
		"mixed.txt":    "base\n",
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	runWebGitTestCommand(t, dir, "add", "staged.txt", "unstaged.txt", "mixed.txt")
	runWebGitTestCommand(t, dir, "commit", "-m", "base")

	if err := os.WriteFile(filepath.Join(dir, "staged.txt"), []byte("base\nstaged\n"), 0600); err != nil {
		t.Fatalf("modify staged: %v", err)
	}
	runWebGitTestCommand(t, dir, "add", "staged.txt")
	if err := os.WriteFile(filepath.Join(dir, "unstaged.txt"), []byte("base\nunstaged\n"), 0600); err != nil {
		t.Fatalf("modify unstaged: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "mixed.txt"), []byte("base\nfirst\n"), 0600); err != nil {
		t.Fatalf("modify mixed staged part: %v", err)
	}
	runWebGitTestCommand(t, dir, "add", "mixed.txt")
	if err := os.WriteFile(filepath.Join(dir, "mixed.txt"), []byte("base\nfirst\nsecond\n"), 0600); err != nil {
		t.Fatalf("modify mixed unstaged part: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "untracked.txt"), []byte("fresh\n"), 0600); err != nil {
		t.Fatalf("write untracked: %v", err)
	}

	summary := webGitSummaryFor(dir)
	gotGroups := map[string]string{}
	for _, file := range summary.Files {
		gotGroups[file.Path] = file.Group
	}
	want := map[string]string{
		"staged.txt":    "staged",
		"unstaged.txt":  "unstaged",
		"mixed.txt":     "mixed",
		"untracked.txt": "untracked",
	}
	for path, group := range want {
		if gotGroups[path] != group {
			t.Fatalf("group for %s = %q, want %q; summary=%#v", path, gotGroups[path], group, summary)
		}
	}
	if summary.Groups.Staged != 1 || summary.Groups.Unstaged != 1 || summary.Groups.Mixed != 1 || summary.Groups.Untracked != 1 {
		t.Fatalf("unexpected group counts: %#v", summary.Groups)
	}
	if summary.StagedFiles != 2 || summary.UnstagedFiles != 3 || summary.DirtyFiles != 4 {
		t.Fatalf("unexpected file counts: %#v", summary)
	}
	if summary.AddedLines < 3 || summary.RemovedLines != 0 {
		t.Fatalf("unexpected line stats: %#v", summary)
	}
}

func TestHandleWorkspaceTreeSkipsSensitiveFiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("readme\n"), 0600); err != nil {
		t.Fatalf("write readme: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("API_"+"KEY=local-example-value\n"), 0600); err != nil {
		t.Fatalf("write env: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".alaric.toml"), []byte("provider_config\n"), 0600); err != nil {
		t.Fatalf("write alaric config: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "secret-token.txt"), []byte("secret\n"), 0600); err != nil {
		t.Fatalf("write blocked file: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "credentials.json"), []byte("{}\n"), 0600); err != nil {
		t.Fatalf("write credentials file: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "private.key"), []byte("local key placeholder\n"), 0600); err != nil {
		t.Fatalf("write key placeholder: %v", err)
	}
	if err := os.Mkdir(filepath.Join(dir, ".git"), 0700); err != nil {
		t.Fatalf("mkdir git: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".git", "config"), []byte("private\n"), 0600); err != nil {
		t.Fatalf("write git config: %v", err)
	}
	if err := os.Mkdir(filepath.Join(dir, "opencode"), 0700); err != nil {
		t.Fatalf("mkdir external reference: %v", err)
	}
	for _, generated := range []string{"node_modules", "dist", "coverage", ".alaric", ".claude"} {
		generatedDir := filepath.Join(dir, generated)
		if err := os.Mkdir(generatedDir, 0700); err != nil {
			t.Fatalf("mkdir %s: %v", generated, err)
		}
		if err := os.WriteFile(filepath.Join(generatedDir, "ignored.txt"), []byte("private generated content\n"), 0600); err != nil {
			t.Fatalf("write %s ignored file: %v", generated, err)
		}
	}

	srv := &webServer{app: &App{CommandServices: &commands.ServiceContext{WorkingDir: dir}}}
	req := httptest.NewRequest(http.MethodGet, "/api/workspace/tree", nil)
	rr := httptest.NewRecorder()
	srv.handleWorkspaceTree(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
	var got webWorkspaceTree
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode tree: %v", err)
	}
	if !got.OK || !workspaceEntryExists(got.Entries, "README.md") {
		t.Fatalf("expected README in tree: %#v", got)
	}
	for _, blocked := range []string{".env", ".alaric.toml", "secret-token.txt", "credentials.json", "private.key", ".git", ".git/config", "opencode", "node_modules", "dist", "coverage", ".alaric", ".claude"} {
		if workspaceEntryExists(got.Entries, blocked) {
			t.Fatalf("sensitive path %q should not be exposed: %#v", blocked, got.Entries)
		}
	}
}

func TestSafeWorkspaceRelPathRejectsSymlinkEscape(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	outsideFile := filepath.Join(outside, "target.txt")
	if err := os.WriteFile(outsideFile, []byte("outside\n"), 0600); err != nil {
		t.Fatalf("write outside file: %v", err)
	}

	dirLink := filepath.Join(root, "outside-dir")
	if err := os.Symlink(outside, dirLink); err != nil {
		t.Skipf("symlink not available in this environment: %v", err)
	}
	if _, _, err := safeWorkspaceRelPath(root, "outside-dir/target.txt"); err == nil {
		t.Fatal("expected symlinked directory escape to be rejected")
	}

	fileLink := filepath.Join(root, "outside-file.txt")
	if err := os.Symlink(outsideFile, fileLink); err != nil {
		t.Skipf("file symlink not available in this environment: %v", err)
	}
	if _, _, err := safeWorkspaceRelPath(root, "outside-file.txt"); err == nil {
		t.Fatal("expected symlinked file escape to be rejected")
	}
}

func TestHandleWorkspaceTreeKeepsRootFilesWhenPriorityDirsAreLarge(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("readme\n"), 0600); err != nil {
		t.Fatalf("write readme: %v", err)
	}
	for _, rootDir := range []string{"cmd", "docs", "internal"} {
		subdir := filepath.Join(dir, rootDir)
		if err := os.Mkdir(subdir, 0700); err != nil {
			t.Fatalf("mkdir %s: %v", rootDir, err)
		}
		for i := 0; i < webWorkspaceDirEntryLimit; i++ {
			name := fmt.Sprintf("file-%03d.txt", i)
			if err := os.WriteFile(filepath.Join(subdir, name), []byte("nested\n"), 0600); err != nil {
				t.Fatalf("write %s/%s: %v", rootDir, name, err)
			}
		}
	}

	srv := &webServer{app: &App{CommandServices: &commands.ServiceContext{WorkingDir: dir}}}
	req := httptest.NewRequest(http.MethodGet, "/api/workspace/tree", nil)
	rr := httptest.NewRecorder()
	srv.handleWorkspaceTree(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
	var got webWorkspaceTree
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode tree: %v", err)
	}
	if !workspaceEntryExists(got.Entries, "README.md") {
		t.Fatalf("root README should remain visible even when priority directories are large: %#v", got.Entries)
	}
}

func TestWorkspaceEntriesBoundedCandidatesPreserveSortOrder(t *testing.T) {
	dir := t.TempDir()
	names := []string{"zeta.go", "README.md", "alpha.go", "internal", "cmd", "Beta.go"}
	for _, name := range names {
		path := filepath.Join(dir, name)
		if name == "internal" || name == "cmd" {
			if err := os.Mkdir(path, 0700); err != nil {
				t.Fatalf("mkdir %s: %v", name, err)
			}
			continue
		}
		if err := os.WriteFile(path, []byte("x\n"), 0600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}

	count := 0
	entries, truncated := webWorkspaceEntries(dir, "", 0, 0, &count)
	if !truncated {
		t.Fatal("depth 0 should mark child directories truncated")
	}
	var got []string
	for _, entry := range entries {
		got = append(got, entry.Name)
	}
	want := []string{"cmd", "internal", "README.md", "alpha.go", "Beta.go", "zeta.go"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("entry order = %#v, want %#v", got, want)
	}
}

func TestHandleWorkspaceTreeSupportsLazyDirectoryLoading(t *testing.T) {
	dir := t.TempDir()
	internalDir := filepath.Join(dir, "internal")
	nestedDir := filepath.Join(internalDir, "deep")
	if err := os.MkdirAll(nestedDir, 0700); err != nil {
		t.Fatalf("mkdir nested: %v", err)
	}
	if err := os.WriteFile(filepath.Join(internalDir, "app.go"), []byte("package app\n"), 0600); err != nil {
		t.Fatalf("write app: %v", err)
	}
	if err := os.WriteFile(filepath.Join(nestedDir, "nested.go"), []byte("package deep\n"), 0600); err != nil {
		t.Fatalf("write nested: %v", err)
	}
	srv := &webServer{app: &App{CommandServices: &commands.ServiceContext{WorkingDir: dir}}}

	req := httptest.NewRequest(http.MethodGet, "/api/workspace/tree?path=internal&depth=0", nil)
	rr := httptest.NewRecorder()
	srv.handleWorkspaceTree(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var got webWorkspaceTree
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode lazy tree: %v", err)
	}
	if !got.OK || got.Path != "internal" || got.Depth != 0 {
		t.Fatalf("unexpected lazy metadata: %#v", got)
	}
	if !workspaceEntryExists(got.Entries, "internal/app.go") || !workspaceEntryExists(got.Entries, "internal/deep") {
		t.Fatalf("expected direct children for internal: %#v", got.Entries)
	}
	for _, entry := range got.Entries {
		if entry.Path == "internal/deep" && (!entry.Truncated || len(entry.Children) != 0) {
			t.Fatalf("depth=0 should mark child directory truncated without loading children: %#v", entry)
		}
	}

	badReq := httptest.NewRequest(http.MethodGet, "/api/workspace/tree?path=internal/app.go", nil)
	badRR := httptest.NewRecorder()
	srv.handleWorkspaceTree(badRR, badReq)
	if badRR.Code != http.StatusBadRequest {
		t.Fatalf("expected file path to be rejected, got %d", badRR.Code)
	}
}

func TestHandleWorkspaceFileRedactsAndBlocksSensitiveFiles(t *testing.T) {
	dir := t.TempDir()
	credentialLine := "api_" + "key=local-example-value"
	if err := os.WriteFile(filepath.Join(dir, "safe.txt"), []byte("hello\n"+credentialLine+"\n"), 0600); err != nil {
		t.Fatalf("write safe: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("API_"+"KEY=local-example-value\n"), 0600); err != nil {
		t.Fatalf("write env: %v", err)
	}
	srv := &webServer{app: &App{CommandServices: &commands.ServiceContext{WorkingDir: dir}}}

	req := httptest.NewRequest(http.MethodGet, "/api/workspace/file?path=safe.txt", nil)
	rr := httptest.NewRecorder()
	srv.handleWorkspaceFile(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
	var got webWorkspaceFile
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode file: %v", err)
	}
	joined := strings.Join(got.Lines, "\n")
	if !got.OK || !got.Redacted || strings.Contains(joined, "local-example-value") || !strings.Contains(joined, "<redacted>") {
		t.Fatalf("expected redacted preview, got %#v text %q", got, joined)
	}

	blockedReq := httptest.NewRequest(http.MethodGet, "/api/workspace/file?path=.env", nil)
	blockedRR := httptest.NewRecorder()
	srv.handleWorkspaceFile(blockedRR, blockedReq)
	if blockedRR.Code != http.StatusForbidden {
		t.Fatalf("expected .env to be blocked, got %d", blockedRR.Code)
	}

	escapeReq := httptest.NewRequest(http.MethodGet, "/api/workspace/file?path=../outside.txt", nil)
	escapeRR := httptest.NewRecorder()
	srv.handleWorkspaceFile(escapeRR, escapeReq)
	if escapeRR.Code != http.StatusBadRequest {
		t.Fatalf("expected path escape to be rejected, got %d", escapeRR.Code)
	}
}

func TestHandleWorkspaceFileCachesUnchangedPreview(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "safe.txt")
	if err := os.WriteFile(path, []byte("first\n"), 0600); err != nil {
		t.Fatalf("write safe: %v", err)
	}
	srv := &webServer{app: &App{CommandServices: &commands.ServiceContext{WorkingDir: dir}}}

	preview := func() webWorkspaceFile {
		req := httptest.NewRequest(http.MethodGet, "/api/workspace/file?path=safe.txt", nil)
		rr := httptest.NewRecorder()
		srv.handleWorkspaceFile(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
		}
		var got webWorkspaceFile
		if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
			t.Fatalf("decode file: %v", err)
		}
		return got
	}

	first := preview()
	if first.Content != "first\n" {
		t.Fatalf("first preview = %#v", first)
	}
	if err := os.WriteFile(path, []byte("second\n"), 0600); err != nil {
		t.Fatalf("rewrite safe: %v", err)
	}
	cached := preview()
	if cached.Content != "second\n" {
		t.Fatalf("changed file should miss preview cache, got %#v", cached)
	}

	srv.storeWorkspaceFile(path, "safe.txt", fileInfoForTest(t, path), webWorkspaceFile{OK: true, Path: "safe.txt", Content: "stale\n", Lines: []string{"stale"}})
	saveBody, _ := json.Marshal(webWorkspaceSaveRequest{Path: "safe.txt", Content: "saved\n", BaseHash: cached.Hash})
	saveReq := httptest.NewRequest(http.MethodPost, "/api/workspace/save", bytes.NewReader(saveBody))
	saveRR := httptest.NewRecorder()
	srv.handleWorkspaceSave(saveRR, saveReq)
	if saveRR.Code != http.StatusOK {
		t.Fatalf("unexpected save status: %d body=%s", saveRR.Code, saveRR.Body.String())
	}
	afterSave := preview()
	if afterSave.Content != "saved\n" {
		t.Fatalf("save should clear preview cache, got %#v", afterSave)
	}
}

func fileInfoForTest(t *testing.T, path string) os.FileInfo {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat %s: %v", path, err)
	}
	return info
}

func TestHandleWorkspaceSearchReturnsSafeMatches(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("hello needle\nsecond line\n"), 0600); err != nil {
		t.Fatalf("write readme: %v", err)
	}
	if err := os.Mkdir(filepath.Join(dir, "internal"), 0700); err != nil {
		t.Fatalf("mkdir internal: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "internal", "app.go"), []byte("package app\n// needle inside code\n"), 0600); err != nil {
		t.Fatalf("write app: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("needle API_"+"KEY=local-example-value\n"), 0600); err != nil {
		t.Fatalf("write env: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "safe.txt"), []byte("needle api_"+"key=local-example-value\n"), 0600); err != nil {
		t.Fatalf("write safe: %v", err)
	}
	for _, generated := range []string{"node_modules", "dist", "coverage", ".alaric", ".claude"} {
		generatedDir := filepath.Join(dir, generated)
		if err := os.Mkdir(generatedDir, 0700); err != nil {
			t.Fatalf("mkdir %s: %v", generated, err)
		}
		if err := os.WriteFile(filepath.Join(generatedDir, "ignored.txt"), []byte("needle generated\n"), 0600); err != nil {
			t.Fatalf("write %s ignored file: %v", generated, err)
		}
	}
	srv := &webServer{app: &App{CommandServices: &commands.ServiceContext{WorkingDir: dir}}}

	req := httptest.NewRequest(http.MethodGet, "/api/workspace/search?q=needle", nil)
	rr := httptest.NewRecorder()
	srv.handleWorkspaceSearch(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var got webWorkspaceSearch
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode search: %v", err)
	}
	if !got.OK || got.Count < 2 {
		t.Fatalf("expected safe search results, got %#v", got)
	}
	var sawReadme, sawInternal, sawRedacted bool
	for _, result := range got.Results {
		if strings.Contains(result.Path, ".env") {
			t.Fatalf("sensitive path should not be searched: %#v", got.Results)
		}
		for _, generated := range []string{"node_modules", "dist", "coverage", ".alaric", ".claude"} {
			if result.Path == generated+"/ignored.txt" || strings.HasPrefix(result.Path, generated+"/") {
				t.Fatalf("generated path %q should not be searched: %#v", generated, got.Results)
			}
		}
		if strings.Contains(result.Preview, "local-example-value") {
			t.Fatalf("secret-like value should be redacted in preview: %#v", result)
		}
		if result.Path == "README.md" && result.Line == 1 {
			sawReadme = true
		}
		if result.Path == "internal/app.go" && result.Line == 2 {
			sawInternal = true
		}
		if result.Path == "safe.txt" && result.Redacted && strings.Contains(result.Preview, "<redacted>") {
			sawRedacted = true
		}
	}
	if !sawReadme || !sawInternal || !sawRedacted {
		t.Fatalf("missing expected results: readme=%v internal=%v redacted=%v %#v", sawReadme, sawInternal, sawRedacted, got.Results)
	}

	shortReq := httptest.NewRequest(http.MethodGet, "/api/workspace/search?q=n", nil)
	shortRR := httptest.NewRecorder()
	srv.handleWorkspaceSearch(shortRR, shortReq)
	if shortRR.Code != http.StatusBadRequest {
		t.Fatalf("expected short query to be rejected, got %d", shortRR.Code)
	}
}

func TestWorkspaceSearchSmallFileSupportsASCIIAndUnicodeQueries(t *testing.T) {
	dir := t.TempDir()
	asciiPath := filepath.Join(dir, "ascii.txt")
	if err := os.WriteFile(asciiPath, []byte("MixedCase Needle\n"), 0600); err != nil {
		t.Fatalf("write ascii: %v", err)
	}
	unicodePath := filepath.Join(dir, "unicode.txt")
	if err := os.WriteFile(unicodePath, []byte("中文 线索\n"), 0600); err != nil {
		t.Fatalf("write unicode: %v", err)
	}

	asciiResults, _, err := webWorkspaceSearchFile(asciiPath, "needle", "ascii.txt", "ascii.txt")
	if err != nil {
		t.Fatalf("search ascii: %v", err)
	}
	if len(asciiResults) != 1 || asciiResults[0].Line != 1 || !strings.Contains(asciiResults[0].Preview, "Needle") {
		t.Fatalf("ascii search results = %#v", asciiResults)
	}

	unicodeResults, _, err := webWorkspaceSearchFile(unicodePath, "线索", "unicode.txt", "unicode.txt")
	if err != nil {
		t.Fatalf("search unicode: %v", err)
	}
	if len(unicodeResults) != 1 || unicodeResults[0].Line != 1 || !strings.Contains(unicodeResults[0].Preview, "线索") {
		t.Fatalf("unicode search results = %#v", unicodeResults)
	}
}

func TestHandleWorkspaceSearchCachesShortRepeatedQueries(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "target.txt")
	if err := os.WriteFile(path, []byte("needle first\n"), 0600); err != nil {
		t.Fatalf("write target: %v", err)
	}
	srv := &webServer{app: &App{CommandServices: &commands.ServiceContext{WorkingDir: dir}}}

	search := func() webWorkspaceSearch {
		req := httptest.NewRequest(http.MethodGet, "/api/workspace/search?q=needle", nil)
		rr := httptest.NewRecorder()
		srv.handleWorkspaceSearch(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
		}
		var got webWorkspaceSearch
		if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
			t.Fatalf("decode search: %v", err)
		}
		return got
	}

	first := search()
	if first.Count != 1 || !strings.Contains(first.Results[0].Preview, "first") {
		t.Fatalf("first search = %#v", first)
	}
	if err := os.WriteFile(path, []byte("needle second\n"), 0600); err != nil {
		t.Fatalf("rewrite target: %v", err)
	}
	cached := search()
	if cached.Count != 1 || !strings.Contains(cached.Results[0].Preview, "first") {
		t.Fatalf("expected cached search to return first result, got %#v", cached)
	}

	srv.workspaceSearchMu.Lock()
	srv.workspaceSearchCache.ExpiresAt = 0
	srv.workspaceSearchMu.Unlock()
	refreshed := search()
	if refreshed.Count != 1 || !strings.Contains(refreshed.Results[0].Preview, "second") {
		t.Fatalf("expected expired cache to refresh, got %#v", refreshed)
	}
}

func TestHandleWorkspaceSearchLargeWorkspaceStopsAtScanLimit(t *testing.T) {
	dir := t.TempDir()
	for i := 0; i < webWorkspaceSearchFileLimit+40; i++ {
		name := fmt.Sprintf("file-%04d.txt", i)
		if err := os.WriteFile(filepath.Join(dir, name), []byte("plain content\n"), 0600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "zz-target.txt"), []byte("late needle\n"), 0600); err != nil {
		t.Fatalf("write target: %v", err)
	}
	srv := &webServer{app: &App{CommandServices: &commands.ServiceContext{WorkingDir: dir}}}

	req := httptest.NewRequest(http.MethodGet, "/api/workspace/search?q=needle", nil)
	rr := httptest.NewRecorder()
	srv.handleWorkspaceSearch(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var got webWorkspaceSearch
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode search: %v", err)
	}
	if !got.OK || !got.Truncated || got.Scanned != webWorkspaceSearchFileLimit || got.Count != 0 {
		t.Fatalf("expected search to stop at scan limit before late target: %#v", got)
	}
}

func TestHandleWorkspaceOpenUsesSafeEditorLaunch(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "safe.txt"), []byte("hello\n"), 0600); err != nil {
		t.Fatalf("write safe: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("API_"+"KEY=local-example-value\n"), 0600); err != nil {
		t.Fatalf("write env: %v", err)
	}
	srv := &webServer{app: &App{CommandServices: &commands.ServiceContext{WorkingDir: dir}}}

	t.Setenv("Z9_EDITOR", "test-editor --reuse-window")
	var gotName string
	var gotArgs []string
	srv.startEditorCommand = func(name string, args ...string) error {
		gotName = name
		gotArgs = append([]string(nil), args...)
		return nil
	}

	req := httptest.NewRequest(http.MethodPost, "/api/workspace/open", strings.NewReader(`{"path":"safe.txt"}`))
	rr := httptest.NewRecorder()
	srv.handleWorkspaceOpen(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var got webWorkspaceOpenResponse
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode open response: %v", err)
	}
	if !got.OK || got.Path != "safe.txt" || got.Editor != "test-editor" {
		t.Fatalf("unexpected open response: %#v", got)
	}
	if gotName != "test-editor" || len(gotArgs) != 2 || gotArgs[0] != "--reuse-window" || gotArgs[1] != filepath.Join(dir, "safe.txt") {
		t.Fatalf("unexpected editor command: name=%q args=%#v", gotName, gotArgs)
	}

	blockedReq := httptest.NewRequest(http.MethodPost, "/api/workspace/open", strings.NewReader(`{"path":".env"}`))
	blockedRR := httptest.NewRecorder()
	srv.handleWorkspaceOpen(blockedRR, blockedReq)
	if blockedRR.Code != http.StatusForbidden {
		t.Fatalf("expected .env open to be blocked, got %d", blockedRR.Code)
	}

	escapeReq := httptest.NewRequest(http.MethodPost, "/api/workspace/open", strings.NewReader(`{"path":"../outside.txt"}`))
	escapeRR := httptest.NewRecorder()
	srv.handleWorkspaceOpen(escapeRR, escapeReq)
	if escapeRR.Code != http.StatusBadRequest {
		t.Fatalf("expected path escape to be rejected, got %d", escapeRR.Code)
	}
}

func BenchmarkHandleWorkspaceTreeLargeDirectory(b *testing.B) {
	dir := b.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("readme\n"), 0600); err != nil {
		b.Fatalf("write readme: %v", err)
	}
	for i := 0; i < 2000; i++ {
		name := fmt.Sprintf("file-%04d.go", i)
		if err := os.WriteFile(filepath.Join(dir, name), []byte("package main\n"), 0600); err != nil {
			b.Fatalf("write %s: %v", name, err)
		}
	}
	for _, name := range []string{"cmd", "docs", "internal"} {
		subdir := filepath.Join(dir, name)
		if err := os.Mkdir(subdir, 0700); err != nil {
			b.Fatalf("mkdir %s: %v", name, err)
		}
		for i := 0; i < 120; i++ {
			child := fmt.Sprintf("child-%04d.go", i)
			if err := os.WriteFile(filepath.Join(subdir, child), []byte("package main\n"), 0600); err != nil {
				b.Fatalf("write %s/%s: %v", name, child, err)
			}
		}
	}
	srv := &webServer{app: &App{CommandServices: &commands.ServiceContext{WorkingDir: dir}}}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodGet, "/api/workspace/tree", nil)
		rr := httptest.NewRecorder()
		srv.handleWorkspaceTree(rr, req)
		if rr.Code != http.StatusOK {
			b.Fatalf("unexpected status: %d", rr.Code)
		}
	}
}

func BenchmarkHandleWorkspaceTreeLargeDirectoryCached(b *testing.B) {
	dir := b.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("readme\n"), 0600); err != nil {
		b.Fatalf("write readme: %v", err)
	}
	for i := 0; i < 2000; i++ {
		name := fmt.Sprintf("file-%04d.go", i)
		if err := os.WriteFile(filepath.Join(dir, name), []byte("package main\n"), 0600); err != nil {
			b.Fatalf("write %s: %v", name, err)
		}
	}
	for _, name := range []string{"cmd", "docs", "internal"} {
		subdir := filepath.Join(dir, name)
		if err := os.Mkdir(subdir, 0700); err != nil {
			b.Fatalf("mkdir %s: %v", name, err)
		}
		for i := 0; i < 120; i++ {
			child := fmt.Sprintf("child-%04d.go", i)
			if err := os.WriteFile(filepath.Join(subdir, child), []byte("package main\n"), 0600); err != nil {
				b.Fatalf("write %s/%s: %v", name, child, err)
			}
		}
	}
	srv := &webServer{app: &App{CommandServices: &commands.ServiceContext{WorkingDir: dir}}}

	// 预热缓存
	warmReq := httptest.NewRequest(http.MethodGet, "/api/workspace/tree", nil)
	warmRR := httptest.NewRecorder()
	srv.handleWorkspaceTree(warmRR, warmReq)
	if warmRR.Code != http.StatusOK {
		b.Fatalf("warmup status: %d", warmRR.Code)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodGet, "/api/workspace/tree", nil)
		rr := httptest.NewRecorder()
		srv.handleWorkspaceTree(rr, req)
		if rr.Code != http.StatusOK {
			b.Fatalf("unexpected status: %d", rr.Code)
		}
	}
}

func BenchmarkHandleWorkspaceTreeHugeDirectory(b *testing.B) {
	srv := newHugeWorkspaceTreeBenchmarkServer(b, 10000)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		srv.clearWorkspaceTreeCache()
		req := httptest.NewRequest(http.MethodGet, "/api/workspace/tree", nil)
		rr := httptest.NewRecorder()
		srv.handleWorkspaceTree(rr, req)
		if rr.Code != http.StatusOK {
			b.Fatalf("unexpected status: %d", rr.Code)
		}
	}
}

func BenchmarkHandleWorkspaceTreeHugeDirectoryCached(b *testing.B) {
	srv := newHugeWorkspaceTreeBenchmarkServer(b, 10000)
	warmReq := httptest.NewRequest(http.MethodGet, "/api/workspace/tree", nil)
	warmRR := httptest.NewRecorder()
	srv.handleWorkspaceTree(warmRR, warmReq)
	if warmRR.Code != http.StatusOK {
		b.Fatalf("warmup status: %d", warmRR.Code)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodGet, "/api/workspace/tree", nil)
		rr := httptest.NewRecorder()
		srv.handleWorkspaceTree(rr, req)
		if rr.Code != http.StatusOK {
			b.Fatalf("unexpected status: %d", rr.Code)
		}
	}
}

func newHugeWorkspaceTreeBenchmarkServer(b *testing.B, rootFileCount int) *webServer {
	b.Helper()
	dir := b.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("readme\n"), 0600); err != nil {
		b.Fatalf("write readme: %v", err)
	}
	for i := 0; i < rootFileCount; i++ {
		name := fmt.Sprintf("file-%05d.go", i)
		if err := os.WriteFile(filepath.Join(dir, name), []byte("package main\n"), 0600); err != nil {
			b.Fatalf("write %s: %v", name, err)
		}
	}
	for _, name := range []string{"cmd", "docs", "internal"} {
		subdir := filepath.Join(dir, name)
		if err := os.Mkdir(subdir, 0700); err != nil {
			b.Fatalf("mkdir %s: %v", name, err)
		}
		for i := 0; i < 120; i++ {
			child := fmt.Sprintf("child-%04d.go", i)
			if err := os.WriteFile(filepath.Join(subdir, child), []byte("package main\n"), 0600); err != nil {
				b.Fatalf("write %s/%s: %v", name, child, err)
			}
		}
	}
	return &webServer{app: &App{CommandServices: &commands.ServiceContext{WorkingDir: dir}}}
}

func BenchmarkHandleWorkspaceSearchLargeWorkspace(b *testing.B) {
	dir := b.TempDir()
	for i := 0; i < 360; i++ {
		body := "plain content\n"
		if i%40 == 0 {
			body = "needle in file\nplain content\n"
		}
		name := fmt.Sprintf("file-%04d.txt", i)
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); err != nil {
			b.Fatalf("write %s: %v", name, err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "node_modules"), 0700); err != nil {
		b.Fatalf("mkdir node_modules: %v", err)
	}
	for i := 0; i < 100; i++ {
		name := fmt.Sprintf("ignored-%04d.txt", i)
		if err := os.WriteFile(filepath.Join(dir, "node_modules", name), []byte("needle ignored\n"), 0600); err != nil {
			b.Fatalf("write ignored %s: %v", name, err)
		}
	}
	srv := &webServer{app: &App{CommandServices: &commands.ServiceContext{WorkingDir: dir}}}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		srv.workspaceSearchMu.Lock()
		srv.workspaceSearchCache.ExpiresAt = 0
		srv.workspaceSearchMu.Unlock()
		req := httptest.NewRequest(http.MethodGet, "/api/workspace/search?q=needle", nil)
		rr := httptest.NewRecorder()
		srv.handleWorkspaceSearch(rr, req)
		if rr.Code != http.StatusOK {
			b.Fatalf("unexpected status: %d", rr.Code)
		}
	}
}

func BenchmarkHandleWorkspaceSearchLargeWorkspaceCached(b *testing.B) {
	dir := b.TempDir()
	for i := 0; i < 360; i++ {
		body := "plain content\n"
		if i%40 == 0 {
			body = "needle in file\nplain content\n"
		}
		name := fmt.Sprintf("file-%04d.txt", i)
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); err != nil {
			b.Fatalf("write %s: %v", name, err)
		}
	}
	srv := &webServer{app: &App{CommandServices: &commands.ServiceContext{WorkingDir: dir}}}
	warmReq := httptest.NewRequest(http.MethodGet, "/api/workspace/search?q=needle", nil)
	warmRR := httptest.NewRecorder()
	srv.handleWorkspaceSearch(warmRR, warmReq)
	if warmRR.Code != http.StatusOK {
		b.Fatalf("warm search status: %d", warmRR.Code)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodGet, "/api/workspace/search?q=needle", nil)
		rr := httptest.NewRecorder()
		srv.handleWorkspaceSearch(rr, req)
		if rr.Code != http.StatusOK {
			b.Fatalf("unexpected status: %d", rr.Code)
		}
	}
}

func BenchmarkHandleWorkspaceSearchHugeWorkspace(b *testing.B) {
	srv := newHugeWorkspaceSearchBenchmarkServer(b, 10000)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		srv.clearWorkspaceSearchCache()
		req := httptest.NewRequest(http.MethodGet, "/api/workspace/search?q=needle", nil)
		rr := httptest.NewRecorder()
		srv.handleWorkspaceSearch(rr, req)
		if rr.Code != http.StatusOK {
			b.Fatalf("unexpected status: %d", rr.Code)
		}
	}
}

func BenchmarkHandleWorkspaceSearchHugeWorkspaceCached(b *testing.B) {
	srv := newHugeWorkspaceSearchBenchmarkServer(b, 10000)
	warmReq := httptest.NewRequest(http.MethodGet, "/api/workspace/search?q=needle", nil)
	warmRR := httptest.NewRecorder()
	srv.handleWorkspaceSearch(warmRR, warmReq)
	if warmRR.Code != http.StatusOK {
		b.Fatalf("warm search status: %d", warmRR.Code)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodGet, "/api/workspace/search?q=needle", nil)
		rr := httptest.NewRecorder()
		srv.handleWorkspaceSearch(rr, req)
		if rr.Code != http.StatusOK {
			b.Fatalf("unexpected status: %d", rr.Code)
		}
	}
}

func newHugeWorkspaceSearchBenchmarkServer(b *testing.B, fileCount int) *webServer {
	b.Helper()
	dir := b.TempDir()
	for i := 0; i < fileCount; i++ {
		body := "plain content\n"
		if i%80 == 0 {
			body = "needle in file\nplain content\n"
		}
		name := fmt.Sprintf("file-%05d.txt", i)
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); err != nil {
			b.Fatalf("write %s: %v", name, err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "node_modules"), 0700); err != nil {
		b.Fatalf("mkdir node_modules: %v", err)
	}
	for i := 0; i < 100; i++ {
		name := fmt.Sprintf("ignored-%04d.txt", i)
		if err := os.WriteFile(filepath.Join(dir, "node_modules", name), []byte("needle ignored\n"), 0600); err != nil {
			b.Fatalf("write ignored %s: %v", name, err)
		}
	}
	return &webServer{app: &App{CommandServices: &commands.ServiceContext{WorkingDir: dir}}}
}

func BenchmarkHandleWorkspaceFilePreview(b *testing.B) {
	dir := b.TempDir()
	var builder strings.Builder
	for i := 0; i < 500; i++ {
		builder.WriteString("line ")
		fmt.Fprint(&builder, i)
		builder.WriteString(" plain content\n")
	}
	if err := os.WriteFile(filepath.Join(dir, "large.txt"), []byte(builder.String()), 0600); err != nil {
		b.Fatalf("write large file: %v", err)
	}
	srv := &webServer{app: &App{CommandServices: &commands.ServiceContext{WorkingDir: dir}}}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		srv.clearWorkspaceFileCache()
		req := httptest.NewRequest(http.MethodGet, "/api/workspace/file?path=large.txt", nil)
		rr := httptest.NewRecorder()
		srv.handleWorkspaceFile(rr, req)
		if rr.Code != http.StatusOK {
			b.Fatalf("unexpected status: %d", rr.Code)
		}
	}
}

func BenchmarkHandleWorkspaceFilePreviewCached(b *testing.B) {
	dir := b.TempDir()
	var builder strings.Builder
	for i := 0; i < 500; i++ {
		builder.WriteString("line ")
		fmt.Fprint(&builder, i)
		builder.WriteString(" plain content\n")
	}
	if err := os.WriteFile(filepath.Join(dir, "large.txt"), []byte(builder.String()), 0600); err != nil {
		b.Fatalf("write large file: %v", err)
	}
	srv := &webServer{app: &App{CommandServices: &commands.ServiceContext{WorkingDir: dir}}}
	warmReq := httptest.NewRequest(http.MethodGet, "/api/workspace/file?path=large.txt", nil)
	warmRR := httptest.NewRecorder()
	srv.handleWorkspaceFile(warmRR, warmReq)
	if warmRR.Code != http.StatusOK {
		b.Fatalf("warm preview status: %d", warmRR.Code)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodGet, "/api/workspace/file?path=large.txt", nil)
		rr := httptest.NewRecorder()
		srv.handleWorkspaceFile(rr, req)
		if rr.Code != http.StatusOK {
			b.Fatalf("unexpected status: %d", rr.Code)
		}
	}
}

func TestHandleWorkspaceSaveUsesHashAndSafetyGuards(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "safe.txt")
	if err := os.WriteFile(path, []byte("hello\n"), 0600); err != nil {
		t.Fatalf("write safe: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("API_"+"KEY=local-example-value\n"), 0600); err != nil {
		t.Fatalf("write env: %v", err)
	}
	srv := &webServer{app: &App{CommandServices: &commands.ServiceContext{WorkingDir: dir}}}

	fileReq := httptest.NewRequest(http.MethodGet, "/api/workspace/file?path=safe.txt", nil)
	fileRR := httptest.NewRecorder()
	srv.handleWorkspaceFile(fileRR, fileReq)
	if fileRR.Code != http.StatusOK {
		t.Fatalf("unexpected file status: %d body=%s", fileRR.Code, fileRR.Body.String())
	}
	var file webWorkspaceFile
	if err := json.NewDecoder(fileRR.Body).Decode(&file); err != nil {
		t.Fatalf("decode file: %v", err)
	}
	if !file.OK || !file.CanEdit || file.Hash == "" || file.Content != "hello\n" {
		t.Fatalf("expected editable file with hash and content, got %#v", file)
	}

	saveBody, _ := json.Marshal(webWorkspaceSaveRequest{Path: "safe.txt", Content: "hello\nsaved\n", BaseHash: file.Hash})
	saveReq := httptest.NewRequest(http.MethodPost, "/api/workspace/save", bytes.NewReader(saveBody))
	saveRR := httptest.NewRecorder()
	srv.handleWorkspaceSave(saveRR, saveReq)
	if saveRR.Code != http.StatusOK {
		t.Fatalf("unexpected save status: %d body=%s", saveRR.Code, saveRR.Body.String())
	}
	var saved webWorkspaceSaveResponse
	if err := json.NewDecoder(saveRR.Body).Decode(&saved); err != nil {
		t.Fatalf("decode save: %v", err)
	}
	if !saved.OK || saved.Path != "safe.txt" || saved.Hash == "" || saved.Hash == file.Hash || saved.Size == 0 {
		t.Fatalf("unexpected save response: %#v", saved)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read saved file: %v", err)
	}
	if string(raw) != "hello\nsaved\n" {
		t.Fatalf("unexpected saved content: %q", string(raw))
	}

	staleBody, _ := json.Marshal(webWorkspaceSaveRequest{Path: "safe.txt", Content: "stale\n", BaseHash: file.Hash})
	staleReq := httptest.NewRequest(http.MethodPost, "/api/workspace/save", bytes.NewReader(staleBody))
	staleRR := httptest.NewRecorder()
	srv.handleWorkspaceSave(staleRR, staleReq)
	if staleRR.Code != http.StatusConflict {
		t.Fatalf("expected stale hash conflict, got %d body=%s", staleRR.Code, staleRR.Body.String())
	}

	blockedReq := httptest.NewRequest(http.MethodPost, "/api/workspace/save", strings.NewReader(`{"path":".env","content":"x","base_hash":"abc"}`))
	blockedRR := httptest.NewRecorder()
	srv.handleWorkspaceSave(blockedRR, blockedReq)
	if blockedRR.Code != http.StatusForbidden {
		t.Fatalf("expected .env save to be blocked, got %d", blockedRR.Code)
	}

	escapeReq := httptest.NewRequest(http.MethodPost, "/api/workspace/save", strings.NewReader(`{"path":"../outside.txt","content":"x","base_hash":"abc"}`))
	escapeRR := httptest.NewRecorder()
	srv.handleWorkspaceSave(escapeRR, escapeReq)
	if escapeRR.Code != http.StatusBadRequest {
		t.Fatalf("expected path escape to be rejected, got %d", escapeRR.Code)
	}

	secretBody, _ := json.Marshal(webWorkspaceSaveRequest{Path: "safe.txt", Content: "api_" + "key=local-example-value\n", BaseHash: saved.Hash})
	secretReq := httptest.NewRequest(http.MethodPost, "/api/workspace/save", bytes.NewReader(secretBody))
	secretRR := httptest.NewRecorder()
	srv.handleWorkspaceSave(secretRR, secretReq)
	if secretRR.Code != http.StatusForbidden {
		t.Fatalf("expected secret-like content to be blocked, got %d", secretRR.Code)
	}
}

func TestHandleGitDiffEndpoint(t *testing.T) {
	dir := t.TempDir()
	runWebGitTestCommand(t, dir, "init")
	path := filepath.Join(dir, "tracked.txt")
	if err := os.WriteFile(path, []byte("old\n"), 0600); err != nil {
		t.Fatalf("write tracked: %v", err)
	}
	runWebGitTestCommand(t, dir, "add", "tracked.txt")
	credentialLine := "api_" + "key=local-example-value"
	if err := os.WriteFile(path, []byte("old\nnew\n"+credentialLine+"\n"), 0600); err != nil {
		t.Fatalf("modify tracked: %v", err)
	}

	srv := &webServer{app: &App{CommandServices: &commands.ServiceContext{WorkingDir: dir}}}
	req := httptest.NewRequest(http.MethodGet, "/api/git/diff?path=tracked.txt", nil)
	rr := httptest.NewRecorder()
	srv.handleGitDiff(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var got webGitDiffResponse
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode diff: %v", err)
	}
	var addedNew bool
	for _, line := range got.Lines {
		if line.Type == "add" && line.Text == "new" {
			addedNew = true
		}
		if strings.Contains(line.Text, "local-example-value") {
			t.Fatalf("diff line leaked sensitive value: %#v", line)
		}
	}
	if !got.OK || got.Source != "worktree" || !got.Redacted || !addedNew {
		t.Fatalf("unexpected diff response: %#v", got)
	}
	if got.Added == 0 || got.Removed != 0 {
		t.Fatalf("unexpected diff stats: %#v", got)
	}

	escapeReq := httptest.NewRequest(http.MethodGet, "/api/git/diff?file=../outside.txt", nil)
	escapeRR := httptest.NewRecorder()
	srv.handleGitDiff(escapeRR, escapeReq)
	if escapeRR.Code != http.StatusBadRequest {
		t.Fatalf("expected file path escape to be rejected, got %d body=%s", escapeRR.Code, escapeRR.Body.String())
	}
}

func TestHandleGitDiffEndpointSupportsSourceSelection(t *testing.T) {
	skipRealGitIntegrationInShort(t)

	dir := t.TempDir()
	runWebGitTestCommand(t, dir, "init")
	runWebGitTestCommand(t, dir, "config", "user.email", "test@example.invalid")
	runWebGitTestCommand(t, dir, "config", "user.name", "Test User")
	path := filepath.Join(dir, "mixed.txt")
	if err := os.WriteFile(path, []byte("base\n"), 0600); err != nil {
		t.Fatalf("write base: %v", err)
	}
	runWebGitTestCommand(t, dir, "add", "mixed.txt")
	runWebGitTestCommand(t, dir, "commit", "-m", "base")
	if err := os.WriteFile(path, []byte("base\nstaged\n"), 0600); err != nil {
		t.Fatalf("write staged: %v", err)
	}
	runWebGitTestCommand(t, dir, "add", "mixed.txt")
	if err := os.WriteFile(path, []byte("base\nstaged\nworktree\n"), 0600); err != nil {
		t.Fatalf("write worktree: %v", err)
	}

	srv := &webServer{app: &App{CommandServices: &commands.ServiceContext{WorkingDir: dir}}}
	for _, tc := range []struct {
		source string
		want   string
		text   string
	}{
		{source: "worktree", want: "worktree", text: "worktree"},
		{source: "staged", want: "staged", text: "staged"},
	} {
		req := httptest.NewRequest(http.MethodGet, "/api/git/diff?path=mixed.txt&source="+tc.source, nil)
		rr := httptest.NewRecorder()
		srv.handleGitDiff(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("%s unexpected status: %d body=%s", tc.source, rr.Code, rr.Body.String())
		}
		var got webGitDiffResponse
		if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
			t.Fatalf("decode %s diff: %v", tc.source, err)
		}
		joined := ""
		for _, line := range got.Lines {
			joined += line.Text + "\n"
		}
		if got.Source != tc.want || !strings.Contains(joined, tc.text) {
			t.Fatalf("unexpected %s diff: %#v joined=%q", tc.source, got, joined)
		}
		if len(got.Sources) != 3 || len(got.Compare.Available) != 2 {
			t.Fatalf("expected compare metadata for mixed file: %#v", got)
		}
	}

	badReq := httptest.NewRequest(http.MethodGet, "/api/git/diff?path=mixed.txt&source=invalid", nil)
	badRR := httptest.NewRecorder()
	srv.handleGitDiff(badRR, badReq)
	if badRR.Code != http.StatusBadRequest {
		t.Fatalf("expected invalid source to be rejected, got %d", badRR.Code)
	}
}

func TestHandleGitDiffEndpointListStatsRespectSourceSelection(t *testing.T) {
	skipRealGitIntegrationInShort(t)

	dir := t.TempDir()
	runWebGitTestCommand(t, dir, "init")
	runWebGitTestCommand(t, dir, "config", "user.email", "test@example.invalid")
	runWebGitTestCommand(t, dir, "config", "user.name", "Test User")
	path := filepath.Join(dir, "mixed.txt")
	if err := os.WriteFile(path, []byte("base\n"), 0600); err != nil {
		t.Fatalf("write base: %v", err)
	}
	runWebGitTestCommand(t, dir, "add", "mixed.txt")
	runWebGitTestCommand(t, dir, "commit", "-m", "base")
	if err := os.WriteFile(path, []byte("base\nstaged\n"), 0600); err != nil {
		t.Fatalf("write staged: %v", err)
	}
	runWebGitTestCommand(t, dir, "add", "mixed.txt")
	if err := os.WriteFile(path, []byte("base\nstaged\nworktree\n"), 0600); err != nil {
		t.Fatalf("write worktree: %v", err)
	}

	srv := &webServer{app: &App{CommandServices: &commands.ServiceContext{WorkingDir: dir}}}
	readFile := func(source string) map[string]any {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/api/git/diff?source="+source, nil)
		rr := httptest.NewRecorder()
		srv.handleGitDiff(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("%s unexpected status: %d body=%s", source, rr.Code, rr.Body.String())
		}
		var got struct {
			OK    bool             `json:"ok"`
			Files []map[string]any `json:"files"`
		}
		if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
			t.Fatalf("decode %s files: %v", source, err)
		}
		if !got.OK {
			t.Fatalf("expected ok %s response: %#v", source, got)
		}
		for _, item := range got.Files {
			if name, _ := item["file"].(string); name == "mixed.txt" {
				return item
			}
		}
		t.Fatalf("%s changed files missing mixed.txt: %#v", source, got.Files)
		return nil
	}

	for _, source := range []string{"worktree", "staged"} {
		item := readFile(source)
		if item["additions"] != float64(1) || item["deletions"] != float64(0) {
			t.Fatalf("%s stats should describe only that source, got %#v", source, item)
		}
	}
}

func TestHandleGitDiffEndpointListsRealChangedFilesOnly(t *testing.T) {
	skipRealGitIntegrationInShort(t)

	dir := t.TempDir()
	runWebGitTestCommand(t, dir, "init")
	runWebGitTestCommand(t, dir, "config", "user.email", "test@example.invalid")
	runWebGitTestCommand(t, dir, "config", "user.name", "Test User")
	if err := os.WriteFile(filepath.Join(dir, "tracked.txt"), []byte("base\n"), 0600); err != nil {
		t.Fatalf("write tracked: %v", err)
	}
	runWebGitTestCommand(t, dir, "add", "tracked.txt")
	runWebGitTestCommand(t, dir, "commit", "-m", "base")
	if err := os.WriteFile(filepath.Join(dir, "tracked.txt"), []byte("base\nchanged\n"), 0600); err != nil {
		t.Fatalf("modify tracked: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "untracked.txt"), []byte("fresh\n"), 0600); err != nil {
		t.Fatalf("write untracked: %v", err)
	}

	srv := &webServer{app: &App{CommandServices: &commands.ServiceContext{WorkingDir: dir}}}
	req := httptest.NewRequest(http.MethodGet, "/api/git/diff?source=all", nil)
	rr := httptest.NewRecorder()
	srv.handleGitDiff(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		OK    bool             `json:"ok"`
		Files []map[string]any `json:"files"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode files: %v", err)
	}
	if !got.OK {
		t.Fatalf("expected ok response: %#v", got)
	}
	if len(got.Files) != 2 {
		t.Fatalf("expected only real changed files, got %#v", got.Files)
	}
	names := map[string]bool{}
	for _, item := range got.Files {
		name, _ := item["file"].(string)
		names[name] = true
	}
	if !names["tracked.txt"] || !names["untracked.txt"] {
		t.Fatalf("expected tracked and untracked files, got %#v", got.Files)
	}
	for _, item := range got.Files {
		if file, _ := item["file"].(string); strings.Contains(file, "warning:") {
			t.Fatalf("warning text leaked into files payload: %#v", got.Files)
		}
	}
}

func TestHandleGitDiffEndpointSkipsSensitiveChangedFiles(t *testing.T) {
	skipRealGitIntegrationInShort(t)

	dir := t.TempDir()
	runWebGitTestCommand(t, dir, "init")
	runWebGitTestCommand(t, dir, "config", "user.email", "test@example.invalid")
	runWebGitTestCommand(t, dir, "config", "user.name", "Test User")
	if err := os.WriteFile(filepath.Join(dir, "safe.txt"), []byte("base\n"), 0600); err != nil {
		t.Fatalf("write safe: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("placeholder\n"), 0600); err != nil {
		t.Fatalf("write env: %v", err)
	}
	runWebGitTestCommand(t, dir, "add", "safe.txt", ".env")
	runWebGitTestCommand(t, dir, "commit", "-m", "base")
	if err := os.WriteFile(filepath.Join(dir, "safe.txt"), []byte("base\nchanged\n"), 0600); err != nil {
		t.Fatalf("modify safe: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("changed\n"), 0600); err != nil {
		t.Fatalf("modify env: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "secret-token.txt"), []byte("placeholder\n"), 0600); err != nil {
		t.Fatalf("write sensitive untracked: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "credentials.json"), []byte("{}\n"), 0600); err != nil {
		t.Fatalf("write sensitive credentials: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "private.key"), []byte("local key placeholder\n"), 0600); err != nil {
		t.Fatalf("write sensitive key placeholder: %v", err)
	}

	srv := &webServer{app: &App{CommandServices: &commands.ServiceContext{WorkingDir: dir}}}
	req := httptest.NewRequest(http.MethodGet, "/api/git/diff?source=all", nil)
	rr := httptest.NewRecorder()
	srv.handleGitDiff(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		OK    bool             `json:"ok"`
		Files []map[string]any `json:"files"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode files: %v", err)
	}
	if !got.OK {
		t.Fatalf("expected ok response: %#v", got)
	}
	names := map[string]bool{}
	for _, item := range got.Files {
		name, _ := item["file"].(string)
		names[name] = true
	}
	if !names["safe.txt"] {
		t.Fatalf("expected safe file in changed files, got %#v", got.Files)
	}
	for _, blocked := range []string{".env", "secret-token.txt", "credentials.json", "private.key"} {
		if names[blocked] {
			t.Fatalf("sensitive changed file %q should not be listed: %#v", blocked, got.Files)
		}
	}
}
