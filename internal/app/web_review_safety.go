package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type webReviewSkippedFile struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
}

type webReviewFileSnapshot struct {
	Content     string
	Exists      bool
	BlockReason string
}

type webReviewFilePair struct {
	Rel            string
	Original       webReviewFileSnapshot
	Modified       webReviewFileSnapshot
	PreviewBlocked string
}

const webReviewPathBlockReason = "敏感或受保护路径不能在 Agent Review 中预览或应用"

func webReviewLoadFilePair(workingDir, worktree, requestedPath string) (webReviewFilePair, error) {
	originalAbs, rel, err := safeWorkspaceRelPath(workingDir, requestedPath)
	if err != nil {
		return webReviewFilePair{}, err
	}
	if webReviewBlockedRel(rel) {
		return webReviewFilePair{
			Rel:            rel,
			PreviewBlocked: webReviewPathBlockReason,
		}, nil
	}
	modifiedAbs, modifiedRel, err := safeWorkspaceRelPath(worktree, rel)
	if err != nil {
		return webReviewFilePair{}, err
	}
	if modifiedRel != rel {
		return webReviewFilePair{}, fmt.Errorf("invalid file path")
	}
	original, err := webReviewReadTextFile(originalAbs)
	if err != nil {
		return webReviewFilePair{}, err
	}
	modified, err := webReviewReadTextFile(modifiedAbs)
	if err != nil {
		return webReviewFilePair{}, err
	}
	if !original.Exists && !modified.Exists {
		return webReviewFilePair{}, fmt.Errorf("file not found in workspace or worktree")
	}
	blocked := original.BlockReason
	if blocked == "" {
		blocked = modified.BlockReason
	}
	return webReviewFilePair{
		Rel:            rel,
		Original:       original,
		Modified:       modified,
		PreviewBlocked: blocked,
	}, nil
}

func webReviewReadTextFile(abs string) (webReviewFileSnapshot, error) {
	info, err := os.Stat(abs)
	if os.IsNotExist(err) {
		return webReviewFileSnapshot{}, nil
	}
	if err != nil {
		return webReviewFileSnapshot{}, err
	}
	if info.IsDir() {
		return webReviewFileSnapshot{Exists: true, BlockReason: "目录不能在 Agent Review 中预览或应用"}, nil
	}
	if info.Size() > webReviewFileSizeLimit {
		return webReviewFileSnapshot{
			Exists:      true,
			BlockReason: fmt.Sprintf("文件超过 Agent Review 文本限制（最大 %d KB）", webReviewFileSizeLimit/1024),
		}, nil
	}
	data, err := os.ReadFile(abs) // #nosec G304 -- abs is resolved by the Agent Review workspace path checks before this helper is called.
	if err != nil {
		return webReviewFileSnapshot{}, err
	}
	if webWorkspaceIsBinary(data) {
		return webReviewFileSnapshot{Exists: true, BlockReason: "二进制文件不能在 Agent Review 中预览或应用"}, nil
	}
	if _, redacted := webSafeContent(string(data)); redacted {
		return webReviewFileSnapshot{Exists: true, BlockReason: "文件包含疑似敏感内容，不能在 Agent Review 中预览或应用"}, nil
	}
	return webReviewFileSnapshot{Exists: true, Content: string(data)}, nil
}

func webReviewBlockedRel(rel string) bool {
	rel = strings.Trim(strings.ReplaceAll(rel, "\\", "/"), "/")
	if rel == "" {
		return false
	}
	for _, part := range strings.Split(rel, "/") {
		lower := strings.ToLower(strings.TrimSpace(part))
		if webWorkspaceSensitiveLowerName(lower) || webReviewProtectedLowerName(lower) {
			return true
		}
	}
	return false
}

func webReviewProtectedLowerName(lower string) bool {
	if lower == "" {
		return true
	}
	switch lower {
	case ".git", ".idea", ".vscode", ".trae", ".alaric", ".claude", "node_modules", "vendor", "dist", "build", "coverage":
		return true
	case "claude-code-rebuilt", "codex", "opencode", ".alaric.toml":
		return true
	}
	if strings.HasPrefix(lower, ".alaric.local") {
		return true
	}
	switch filepath.Ext(lower) {
	case ".key", ".pem", ".p12", ".pfx", ".pkcs12", ".crt", ".cer":
		return true
	default:
		return false
	}
}

func webReviewSafeFilesForApply(workingDir, worktree string, requestedFiles []string) ([]string, []webReviewSkippedFile, error) {
	seen := map[string]bool{}
	var safeFiles []string
	var skipped []webReviewSkippedFile
	for _, file := range requestedFiles {
		pair, err := webReviewLoadFilePair(workingDir, worktree, file)
		if err != nil {
			return nil, nil, err
		}
		if seen[pair.Rel] {
			continue
		}
		seen[pair.Rel] = true
		if pair.PreviewBlocked != "" {
			skipped = append(skipped, webReviewSkippedFile{Path: pair.Rel, Reason: pair.PreviewBlocked})
			continue
		}
		safeFiles = append(safeFiles, pair.Rel)
	}
	return safeFiles, skipped, nil
}

func webReviewDiffForFiles(workingDir, worktree string, files []string) (string, error) {
	var tracked []string
	var newFiles strings.Builder
	for _, file := range files {
		pair, err := webReviewLoadFilePair(workingDir, worktree, file)
		if err != nil {
			return "", err
		}
		if pair.PreviewBlocked != "" {
			return "", fmt.Errorf("%s cannot be applied from Agent Review: %s", pair.Rel, pair.PreviewBlocked)
		}
		if !pair.Original.Exists && pair.Modified.Exists {
			webReviewAppendNewFilePatch(&newFiles, pair.Rel, pair.Modified.Content)
			continue
		}
		tracked = append(tracked, pair.Rel)
	}
	var diff strings.Builder
	if len(tracked) > 0 {
		args := append([]string{"diff", "HEAD", "--"}, tracked...)
		out, err := runWebReviewGitCommand(worktree, nil, args...)
		if err != nil {
			return "", fmt.Errorf("diff failed: %w - %s", err, strings.TrimSpace(string(out)))
		}
		diff.Write(out)
	}
	diff.WriteString(newFiles.String())
	return diff.String(), nil
}

func webReviewAppendNewFilePatch(sb *strings.Builder, rel, content string) {
	text := strings.ReplaceAll(content, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	hasTrailingNewline := strings.HasSuffix(text, "\n")
	if text == "" {
		sb.WriteString("\ndiff --git a/")
		sb.WriteString(rel)
		sb.WriteString(" b/")
		sb.WriteString(rel)
		sb.WriteString("\nnew file mode 100644\nindex 0000000..e69de29\n--- /dev/null\n+++ b/")
		sb.WriteString(rel)
		sb.WriteString("\n")
		return
	}
	lines := strings.Split(text, "\n")
	if hasTrailingNewline {
		lines = lines[:len(lines)-1]
	}
	sb.WriteString("\ndiff --git a/")
	sb.WriteString(rel)
	sb.WriteString(" b/")
	sb.WriteString(rel)
	sb.WriteString("\nnew file mode 100644\n--- /dev/null\n+++ b/")
	sb.WriteString(rel)
	sb.WriteString("\n@@ -0,0 +1,")
	fmt.Fprint(sb, len(lines))
	sb.WriteString(" @@\n")
	for i, line := range lines {
		sb.WriteString("+")
		sb.WriteString(line)
		sb.WriteString("\n")
		if i == len(lines)-1 && !hasTrailingNewline {
			sb.WriteString("\\ No newline at end of file\n")
		}
	}
}
