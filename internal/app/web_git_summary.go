package app

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/vault"
)

func webGitSummaryFor(workingDir string) webGitSummary {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return webGitSummaryForContext(ctx, workingDir)
}

func webGitSummaryQuickFor(workingDir string) webGitSummary {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return webGitSummaryQuickForContext(ctx, workingDir)
}

func webGitSummaryForContext(ctx context.Context, workingDir string) webGitSummary {
	return webGitSummaryForContextOptions(ctx, workingDir, webGitSummaryOptions{
		IncludeDiff:       true,
		IncludeLastCommit: true,
	})
}

func webGitSummaryQuickForContext(ctx context.Context, workingDir string) webGitSummary {
	return webGitSummaryForContextOptions(ctx, workingDir, webGitSummaryOptions{})
}

type webGitSummaryOptions struct {
	IncludeDiff       bool
	IncludeLastCommit bool
}

func webGitSummaryForContextOptions(ctx context.Context, workingDir string, opts webGitSummaryOptions) webGitSummary {
	out := webGitSummary{Branch: "unknown", Files: []webGitFileSummary{}}
	if strings.TrimSpace(workingDir) == "" {
		out.Error = "working directory unavailable"
		return out
	}
	if !webGitMetadataExists(workingDir) {
		out.Error = "working directory is not a git repository"
		return out
	}
	status, err := runGitSummaryCommandContext(ctx, workingDir, "status", "--porcelain=v1", "-b")
	if err != nil {
		out.Error = vault.ScrubSecrets(err.Error())
		return out
	}
	branch, statusBody := parseWebGitStatusBranch(status)
	out.Branch = strings.TrimSpace(branch)
	if out.Branch == "" {
		out.Branch = "unknown"
	}
	out.Files = parseWebGitStatus(statusBody)
	populateWebGitSummaryDetails(ctx, workingDir, &out, opts)
	return out
}

func populateWebGitSummaryDetails(ctx context.Context, workingDir string, out *webGitSummary, opts webGitSummaryOptions) {
	if out == nil {
		return
	}
	if opts.IncludeDiff && len(out.Files) > 0 {
		if paths := webGitSummaryDiffPaths(out.Files, false); len(paths) > 0 {
			args := append([]string{"diff", "--no-ext-diff", "--unified=3", "--"}, paths...)
			if diff, err := runGitSummaryCommandContext(ctx, workingDir, args...); err == nil {
				safeDiff, _ := webSafeContent(diff)
				attachWebGitDiff(out.Files, safeDiff)
			}
		}
		if paths := webGitSummaryDiffPaths(out.Files, true); len(paths) > 0 {
			args := append([]string{"diff", "--cached", "--no-ext-diff", "--unified=3", "--"}, paths...)
			if stagedDiff, err := runGitSummaryCommandContext(ctx, workingDir, args...); err == nil {
				safeDiff, _ := webSafeContent(stagedDiff)
				attachWebGitDiff(out.Files, safeDiff)
			}
		}
	}
	finalizeWebGitSummary(out)
	if opts.IncludeLastCommit {
		commit, err := runGitSummaryCommandContext(ctx, workingDir, "log", "-1", "--pretty=format:%h%x00%s")
		if err != nil {
			return
		}
		parts := strings.SplitN(commit, "\x00", 2)
		out.LastCommit = strings.TrimSpace(parts[0])
		if len(parts) > 1 {
			out.LastCommitMsg = strings.TrimSpace(parts[1])
		}
	}
}

func parseWebGitStatusBranch(status string) (string, string) {
	status = strings.TrimRight(status, "\r\n")
	lines := strings.Split(status, "\n")
	if len(lines) == 0 {
		return "", status
	}
	first := strings.TrimSpace(lines[0])
	if !strings.HasPrefix(first, "## ") {
		return "", status
	}
	branch := strings.TrimSpace(strings.TrimPrefix(first, "## "))
	if idx := strings.Index(branch, "..."); idx >= 0 {
		branch = strings.TrimSpace(branch[:idx])
	}
	if branch == "HEAD (no branch)" {
		branch = "HEAD"
	}
	return branch, strings.Join(lines[1:], "\n")
}

func webGitSummaryDiffPaths(files []webGitFileSummary, staged bool) []string {
	paths := make([]string, 0, len(files))
	seen := make(map[string]struct{}, len(files))
	for _, file := range files {
		path := strings.TrimSpace(file.Path)
		if path == "" {
			continue
		}
		if staged {
			if file.Staged == "" {
				continue
			}
		} else if file.Unstaged == "" || file.Unstaged == "untracked" {
			continue
		}
		if _, ok := seen[path]; ok {
			continue
		}
		seen[path] = struct{}{}
		paths = append(paths, path)
	}
	return paths
}

func webGitMetadataExists(workingDir string) bool {
	dir, err := filepath.Abs(strings.TrimSpace(workingDir))
	if err != nil {
		dir = filepath.Clean(strings.TrimSpace(workingDir))
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			return true
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return false
		}
		dir = parent
	}
}

func parseWebGitStatus(status string) []webGitFileSummary {
	files := []webGitFileSummary{}
	for _, line := range strings.Split(status, "\n") {
		if len(line) < 3 {
			continue
		}
		path := strings.TrimSpace(line[3:])
		if idx := strings.LastIndex(path, " -> "); idx >= 0 {
			path = strings.TrimSpace(path[idx+4:])
		}
		if path == "" {
			continue
		}
		if webWorkspaceSkipRel(path) {
			continue
		}
		item := webGitFileSummary{Path: path}
		if line[0] != ' ' && line[0] != '?' {
			item.Staged = gitStatusName(line[0])
		}
		if line[1] != ' ' || line[0] == '?' {
			if line[0] == '?' {
				item.Unstaged = "untracked"
			} else {
				item.Unstaged = gitStatusName(line[1])
			}
		}
		item.Group = webGitFileGroup(item)
		files = append(files, item)
		if len(files) >= webGitFileLimit {
			break
		}
	}
	return files
}

func webGitFileGroup(file webGitFileSummary) string {
	switch {
	case file.Unstaged == "untracked":
		return "untracked"
	case file.Staged != "" && file.Unstaged != "":
		return "mixed"
	case file.Staged != "":
		return "staged"
	case file.Unstaged != "":
		return "unstaged"
	default:
		return "changed"
	}
}

func finalizeWebGitSummary(out *webGitSummary) {
	if out == nil {
		return
	}
	out.DirtyFiles = len(out.Files)
	out.StagedFiles = 0
	out.UnstagedFiles = 0
	out.UntrackedFiles = 0
	out.MixedFiles = 0
	out.AddedLines = 0
	out.RemovedLines = 0
	out.Groups = webGitGroupSummary{}
	for i := range out.Files {
		file := &out.Files[i]
		if file.Group == "" {
			file.Group = webGitFileGroup(*file)
		}
		if file.Staged != "" {
			out.StagedFiles++
		}
		if file.Unstaged != "" {
			out.UnstagedFiles++
		}
		switch file.Group {
		case "staged":
			out.Groups.Staged++
		case "unstaged":
			out.Groups.Unstaged++
		case "untracked":
			out.Groups.Untracked++
			out.UntrackedFiles++
		case "mixed":
			out.Groups.Mixed++
			out.MixedFiles++
		}
		out.AddedLines += file.Added
		out.RemovedLines += file.Removed
	}
}

func gitStatusName(b byte) string {
	switch b {
	case 'M':
		return "modified"
	case 'A':
		return "added"
	case 'D':
		return "deleted"
	case 'R':
		return "renamed"
	case 'C':
		return "copied"
	case 'U':
		return "unmerged"
	case '?':
		return "untracked"
	}
	if b == 0 || b == ' ' {
		return ""
	}
	return string(b)
}

func attachWebGitDiff(files []webGitFileSummary, diff string) {
	if len(files) == 0 || strings.TrimSpace(diff) == "" {
		return
	}
	index := make(map[string]int, len(files))
	for i, file := range files {
		index[file.Path] = i
	}
	var current string
	for _, raw := range strings.Split(diff, "\n") {
		line := strings.TrimRight(raw, "\r")
		if strings.HasPrefix(line, "diff --git ") {
			current = ""
			parts := strings.Fields(line)
			if len(parts) >= 4 {
				current = strings.TrimPrefix(parts[3], "b/")
			}
			continue
		}
		if strings.HasPrefix(line, "+++ b/") {
			current = strings.TrimPrefix(line, "+++ b/")
			continue
		}
		if strings.HasPrefix(line, "--- a/") && current == "" {
			current = strings.TrimPrefix(line, "--- a/")
			continue
		}
		if current == "" || strings.HasPrefix(line, "index ") || strings.HasPrefix(line, "+++") || strings.HasPrefix(line, "---") {
			continue
		}
		pos, ok := index[current]
		if !ok {
			continue
		}
		kind := "context"
		text := line
		switch {
		case strings.HasPrefix(line, "+"):
			kind = "add"
			text = strings.TrimPrefix(line, "+")
			files[pos].Added++
		case strings.HasPrefix(line, "-"):
			kind = "remove"
			text = strings.TrimPrefix(line, "-")
			files[pos].Removed++
		case strings.HasPrefix(line, "@@"):
			text = line
		case strings.HasPrefix(line, " "):
			text = strings.TrimPrefix(line, " ")
		}
		if len(files[pos].Lines) >= webGitDiffLineLimit {
			files[pos].Truncated = true
			continue
		}
		files[pos].Lines = append(files[pos].Lines, webPermissionDiffLine{Type: kind, Text: text})
	}
}

func runGitSummaryCommand(workingDir string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return runGitSummaryCommandContext(ctx, workingDir, args...)
}

func runGitSummaryCommandContext(ctx context.Context, workingDir string, args ...string) (string, error) {
	cmdCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	// #nosec G204 -- fixed git executable; args come from git summary helpers and are passed without a shell.
	cmd := exec.CommandContext(cmdCtx, "git", args...)
	cmd.Dir = workingDir
	cmd.Env = append(os.Environ(),
		"GIT_TERMINAL_PROMPT=0",
		"GIT_OPTIONAL_LOCKS=0",
		"GIT_PAGER=cat",
	)
	cmd.WaitDelay = 2 * time.Second
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

const webGitSummaryCacheTTL = 5 * time.Second

type webGitSummaryCacheEntry struct {
	WorkingDir  string
	IncludeDiff bool
	Summary     webGitSummary
	ExpiresAt   int64
}

// gitSummaryFor 返回 git 摘要，带 5 秒缓存。
// git 状态在短时间内通常稳定，缓存可避免重复启动 git 子进程。
func (s *webServer) gitSummaryFor(workingDir string) webGitSummary {
	return s.gitSummaryForOptions(workingDir, true)
}

// gitSummaryQuickFor 返回不含 diff 行详情的 git 摘要，用于 /api/status 默认冷路径。
func (s *webServer) gitSummaryQuickFor(workingDir string) webGitSummary {
	return s.gitSummaryForOptions(workingDir, false)
}

func (s *webServer) gitSummaryForOptions(workingDir string, includeDiff bool) webGitSummary {
	if s == nil {
		if !includeDiff {
			return webGitSummaryQuickFor(workingDir)
		}
		return webGitSummaryFor(workingDir)
	}
	now := time.Now().UnixNano()
	s.gitSummaryMu.Lock()
	cached := s.gitSummaryCache
	s.gitSummaryMu.Unlock()
	if cached.WorkingDir == workingDir && cached.IncludeDiff == includeDiff && cached.ExpiresAt > now {
		return cached.Summary
	}
	if cached.WorkingDir == workingDir && includeDiff && !cached.IncludeDiff && cached.ExpiresAt > now && cached.Summary.Error == "" {
		summary := cloneWebGitSummary(cached.Summary)
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		populateWebGitSummaryDetails(ctx, workingDir, &summary, webGitSummaryOptions{IncludeDiff: true, IncludeLastCommit: true})
		s.gitSummaryMu.Lock()
		s.gitSummaryCache = webGitSummaryCacheEntry{
			WorkingDir:  workingDir,
			IncludeDiff: true,
			Summary:     summary,
			ExpiresAt:   time.Now().Add(webGitSummaryCacheTTL).UnixNano(),
		}
		s.gitSummaryMu.Unlock()
		return summary
	}
	var summary webGitSummary
	if includeDiff {
		summary = webGitSummaryFor(workingDir)
	} else {
		summary = webGitSummaryQuickFor(workingDir)
	}
	s.gitSummaryMu.Lock()
	s.gitSummaryCache = webGitSummaryCacheEntry{
		WorkingDir:  workingDir,
		IncludeDiff: includeDiff,
		Summary:     summary,
		ExpiresAt:   time.Now().Add(webGitSummaryCacheTTL).UnixNano(),
	}
	s.gitSummaryMu.Unlock()
	return summary
}

func cloneWebGitSummary(in webGitSummary) webGitSummary {
	out := in
	if in.Files != nil {
		out.Files = make([]webGitFileSummary, len(in.Files))
		copy(out.Files, in.Files)
		for i := range out.Files {
			if in.Files[i].Lines != nil {
				out.Files[i].Lines = append([]webPermissionDiffLine(nil), in.Files[i].Lines...)
			}
		}
	}
	return out
}
