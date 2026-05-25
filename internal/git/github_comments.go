package git

import (
	"encoding/json"
	"fmt"
	"strings"
)

// GitHubReviewComment is a normalized read-only PR comment item.
type GitHubReviewComment struct {
	ID        string `json:"id,omitempty"`
	URL       string `json:"url,omitempty"`
	Author    string `json:"author,omitempty"`
	Body      string `json:"body,omitempty"`
	Path      string `json:"path,omitempty"`
	Line      int    `json:"line,omitempty"`
	Side      string `json:"side,omitempty"`
	State     string `json:"state,omitempty"`
	CreatedAt string `json:"created_at,omitempty"`
	UpdatedAt string `json:"updated_at,omitempty"`
	Source    string `json:"source"`
}

// GitHubReviewTaskCandidate is a local todo candidate derived from a PR comment.
type GitHubReviewTaskCandidate struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Prompt  string `json:"prompt"`
	Path    string `json:"path,omitempty"`
	Line    int    `json:"line,omitempty"`
	Comment string `json:"comment"`
	Author  string `json:"author,omitempty"`
	URL     string `json:"url,omitempty"`
	Source  string `json:"source"`
}

// GitHubReviewComments summarizes current branch PR review comments without writing remotely.
type GitHubReviewComments struct {
	State     string                      `json:"state"`
	Message   string                      `json:"message"`
	OwnerRepo string                      `json:"owner_repo,omitempty"`
	Branch    string                      `json:"branch,omitempty"`
	PRNumber  int                         `json:"pr_number,omitempty"`
	PRURL     string                      `json:"pr_url,omitempty"`
	Base      string                      `json:"base,omitempty"`
	Head      string                      `json:"head,omitempty"`
	Total     int                         `json:"total"`
	FileCount int                         `json:"file_count"`
	Comments  []GitHubReviewComment       `json:"comments"`
	Tasks     []GitHubReviewTaskCandidate `json:"tasks"`
	Status    GitHubStatus                `json:"status"`
}

type githubPRCommentsResponse struct {
	Number      int              `json:"number"`
	URL         string           `json:"url"`
	HeadRefName string           `json:"headRefName"`
	BaseRefName string           `json:"baseRefName"`
	Comments    []map[string]any `json:"comments"`
	Reviews     []map[string]any `json:"reviews"`
	Files       []map[string]any `json:"files"`
}

const maxGitHubReviewCommentBody = 4000

// CheckGitHubReviewComments reads PR comments and turns them into local task candidates.
func CheckGitHubReviewComments(workingDir string) GitHubReviewComments {
	status := CheckGitHubStatus(workingDir)
	comments := GitHubReviewComments{
		State:     "unavailable",
		Message:   status.Message,
		OwnerRepo: status.OwnerRepo,
		Branch:    status.Branch,
		Comments:  []GitHubReviewComment{},
		Tasks:     []GitHubReviewTaskCandidate{},
		Status:    status,
	}
	if status.State != "available" {
		return comments
	}

	ghPath, err := lookupExecutable("gh")
	if err != nil {
		comments.State = "unavailable"
		comments.Message = "GitHub CLI is not installed."
		return comments
	}
	out, err := runGHCommand(workingDir, ghPath, "pr", "view", "--json", "number,url,headRefName,baseRefName,comments,reviews,files")
	if err != nil {
		comments.State, comments.Message = classifyGHPRViewError(err, out)
		return comments
	}

	var view githubPRCommentsResponse
	if err := json.Unmarshal([]byte(out), &view); err != nil {
		comments.State = "unknown_error"
		comments.Message = "GitHub CLI returned an unreadable review comments response."
		return comments
	}
	reviewCommentItems, err := readGitHubReviewCommentItems(workingDir, ghPath, status.OwnerRepo, view.Number)
	if err != nil {
		comments.State, comments.Message = classifyGHPRViewError(err, "")
		return comments
	}
	comments.PRNumber = view.Number
	comments.PRURL = view.URL
	comments.Base = view.BaseRefName
	comments.Head = view.HeadRefName
	comments.FileCount = len(view.Files)
	comments.Comments = normalizeGitHubReviewComments(view, reviewCommentItems)
	comments.Total = len(comments.Comments)
	comments.Tasks = buildGitHubReviewTaskCandidates(comments.Comments)
	comments.State, comments.Message = summarizeGitHubReviewComments(comments)
	return comments
}

func readGitHubReviewCommentItems(workingDir, ghPath, ownerRepo string, prNumber int) ([]map[string]any, error) {
	if ownerRepo == "" || prNumber == 0 {
		return nil, fmt.Errorf("no pull requests found")
	}
	apiPath := fmt.Sprintf("repos/%s/pulls/%d/comments", ownerRepo, prNumber)
	out, err := runGHCommand(workingDir, ghPath, "api", apiPath, "--paginate", "--slurp")
	if err != nil {
		return nil, fmt.Errorf("%w: %s", err, strings.TrimSpace(out))
	}
	return parseGitHubReviewCommentItems(out)
}

func parseGitHubReviewCommentItems(out string) ([]map[string]any, error) {
	var pages [][]map[string]any
	if err := json.Unmarshal([]byte(out), &pages); err == nil {
		var flattened []map[string]any
		for _, page := range pages {
			flattened = append(flattened, page...)
		}
		if flattened == nil {
			flattened = []map[string]any{}
		}
		return flattened, nil
	}
	var items []map[string]any
	if err := json.Unmarshal([]byte(out), &items); err != nil {
		return nil, fmt.Errorf("unreadable review comments response")
	}
	return items, nil
}

func normalizeGitHubReviewComments(view githubPRCommentsResponse, reviewCommentItems []map[string]any) []GitHubReviewComment {
	out := make([]GitHubReviewComment, 0, len(reviewCommentItems)+len(view.Comments)+len(view.Reviews))
	for _, item := range reviewCommentItems {
		body := trimGitHubCommentBody(firstStringField(item, "body"))
		if strings.TrimSpace(body) == "" {
			continue
		}
		out = append(out, GitHubReviewComment{
			ID:        firstIDField(item, "id", "node_id"),
			URL:       firstStringField(item, "html_url", "url"),
			Author:    nestedLogin(item["user"]),
			Body:      body,
			Path:      firstStringField(item, "path"),
			Line:      firstIntField(item, "line", "original_line"),
			Side:      strings.ToUpper(firstStringField(item, "side")),
			CreatedAt: firstStringField(item, "created_at"),
			UpdatedAt: firstStringField(item, "updated_at"),
			Source:    "review_comment",
		})
	}
	for _, item := range view.Comments {
		body := trimGitHubCommentBody(firstStringField(item, "body"))
		if strings.TrimSpace(body) == "" {
			continue
		}
		out = append(out, GitHubReviewComment{
			ID:        firstIDField(item, "id", "databaseId"),
			URL:       firstStringField(item, "url"),
			Author:    nestedLogin(item["author"]),
			Body:      body,
			Path:      firstStringField(item, "path"),
			Line:      firstIntField(item, "line", "originalLine"),
			Side:      strings.ToUpper(firstStringField(item, "side")),
			CreatedAt: firstStringField(item, "createdAt"),
			UpdatedAt: firstStringField(item, "updatedAt"),
			Source:    "comment",
		})
	}
	for _, item := range view.Reviews {
		body := trimGitHubCommentBody(firstStringField(item, "body"))
		if strings.TrimSpace(body) == "" {
			continue
		}
		out = append(out, GitHubReviewComment{
			ID:        firstIDField(item, "id", "databaseId"),
			URL:       firstStringField(item, "url"),
			Author:    nestedLogin(item["author"]),
			Body:      body,
			State:     strings.ToUpper(firstStringField(item, "state")),
			CreatedAt: firstStringField(item, "submittedAt", "createdAt"),
			UpdatedAt: firstStringField(item, "updatedAt"),
			Source:    "review",
		})
	}
	return out
}

func trimGitHubCommentBody(body string) string {
	body = strings.TrimSpace(body)
	runes := []rune(body)
	if len(runes) <= maxGitHubReviewCommentBody {
		return body
	}
	return string(runes[:maxGitHubReviewCommentBody]) + "\n...[truncated]"
}

func buildGitHubReviewTaskCandidates(comments []GitHubReviewComment) []GitHubReviewTaskCandidate {
	if len(comments) == 0 {
		return []GitHubReviewTaskCandidate{}
	}
	tasks := make([]GitHubReviewTaskCandidate, 0, len(comments))
	for i, comment := range comments {
		id := strings.TrimSpace(comment.ID)
		if id == "" {
			id = fmt.Sprintf("%s-%d", comment.Source, i+1)
		}
		title := buildReviewTaskTitle(comment)
		tasks = append(tasks, GitHubReviewTaskCandidate{
			ID:      id,
			Title:   title,
			Prompt:  buildReviewTaskPrompt(comment),
			Path:    comment.Path,
			Line:    comment.Line,
			Comment: comment.Body,
			Author:  comment.Author,
			URL:     comment.URL,
			Source:  comment.Source,
		})
	}
	return tasks
}

func buildReviewTaskTitle(comment GitHubReviewComment) string {
	location := comment.Path
	if location == "" {
		location = "PR review"
	} else if comment.Line > 0 {
		location = fmt.Sprintf("%s:%d", location, comment.Line)
	}
	return fmt.Sprintf("处理 PR 评论：%s", location)
}

func buildReviewTaskPrompt(comment GitHubReviewComment) string {
	var b strings.Builder
	b.WriteString("请处理这条 GitHub PR review comment。")
	if comment.Path != "" {
		b.WriteString("\n文件：")
		b.WriteString(comment.Path)
		if comment.Line > 0 {
			b.WriteString(fmt.Sprintf(":%d", comment.Line))
		}
	}
	if comment.Author != "" {
		b.WriteString("\n评论者：")
		b.WriteString(comment.Author)
	}
	b.WriteString("\n评论内容：\n")
	b.WriteString(comment.Body)
	b.WriteString("\n\n请读取相关上下文，做最小必要修改，运行相关验证，并在最终报告里说明如何响应该评论。")
	return b.String()
}

func summarizeGitHubReviewComments(comments GitHubReviewComments) (string, string) {
	switch {
	case comments.Total == 0:
		return "no_comments", "No PR review comments were found."
	default:
		return "available", "PR review comments are available as local task candidates."
	}
}

func nestedLogin(value any) string {
	switch v := value.(type) {
	case map[string]any:
		return firstStringField(v, "login", "name")
	default:
		return ""
	}
}

func firstIntField(item map[string]any, names ...string) int {
	for _, name := range names {
		if value, ok := item[name]; ok {
			switch v := value.(type) {
			case int:
				return v
			case int64:
				return int(v)
			case float64:
				return int(v)
			case json.Number:
				i, _ := v.Int64()
				return int(i)
			}
		}
	}
	return 0
}

func firstIDField(item map[string]any, names ...string) string {
	for _, name := range names {
		if value, ok := item[name]; ok {
			switch v := value.(type) {
			case string:
				return strings.TrimSpace(v)
			case int:
				return fmt.Sprintf("%d", v)
			case int64:
				return fmt.Sprintf("%d", v)
			case float64:
				return fmt.Sprintf("%.0f", v)
			case json.Number:
				return v.String()
			}
		}
	}
	return ""
}
