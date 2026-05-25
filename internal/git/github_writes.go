package git

import (
	"encoding/json"
	"fmt"
	"strings"
)

const maxGitHubWriteBodyRunes = 12000

// GitHubPRWritePreview describes an approved write operation before it is executed.
type GitHubPRWritePreview struct {
	Kind        string       `json:"kind"`
	OwnerRepo   string       `json:"owner_repo,omitempty"`
	PRNumber    int          `json:"pr_number,omitempty"`
	PRURL       string       `json:"pr_url,omitempty"`
	Title       string       `json:"title,omitempty"`
	Body        string       `json:"body"`
	CommentID   string       `json:"comment_id,omitempty"`
	Source      string       `json:"source,omitempty"`
	Target      string       `json:"target,omitempty"`
	ConfirmHint string       `json:"confirm_hint"`
	Status      GitHubStatus `json:"status"`
}

// GitHubPRWriteResult describes a remote GitHub write result.
type GitHubPRWriteResult struct {
	OK      bool                 `json:"ok"`
	Kind    string               `json:"kind"`
	URL     string               `json:"url,omitempty"`
	Preview GitHubPRWritePreview `json:"preview"`
}

// UpdatePROpts holds options for updating an existing pull request.
type UpdatePROpts struct {
	Title string
	Body  string
}

// PRCommentOpts holds options for posting a PR issue comment.
type PRCommentOpts struct {
	Body      string
	CommentID string
	Source    string
}

// DryRunUpdatePR previews a PR title/body update without writing remotely.
func DryRunUpdatePR(workingDir string, opts UpdatePROpts) (*GitHubPRWritePreview, error) {
	status := CheckGitHubStatus(workingDir)
	if status.State != "available" {
		return nil, fmt.Errorf("%s", status.Message)
	}
	view, err := currentGitHubPRForWrite(workingDir)
	if err != nil {
		return nil, err
	}
	body, err := normalizeGitHubWriteBody(opts.Body)
	if err != nil {
		return nil, err
	}
	title := strings.TrimSpace(opts.Title)
	if title == "" {
		title = view.Title
	}
	if title == "" {
		return nil, fmt.Errorf("title required")
	}
	return &GitHubPRWritePreview{
		Kind:        "pr_update",
		OwnerRepo:   status.OwnerRepo,
		PRNumber:    view.Number,
		PRURL:       view.URL,
		Title:       title,
		Body:        body,
		Target:      fmt.Sprintf("PR #%d", view.Number),
		ConfirmHint: "Set confirm=true to update the PR title/body remotely.",
		Status:      status,
	}, nil
}

// UpdatePR updates a PR title/body through gh. Callers must enforce user approval.
func UpdatePR(workingDir string, opts UpdatePROpts) (*GitHubPRWriteResult, error) {
	preview, err := DryRunUpdatePR(workingDir, opts)
	if err != nil {
		return nil, err
	}
	ghPath, err := lookupExecutable("gh")
	if err != nil {
		return nil, fmt.Errorf("GitHub CLI is not installed")
	}
	args := []string{"pr", "edit", fmt.Sprintf("%d", preview.PRNumber), "--title", preview.Title, "--body-file", "-"}
	out, err := runGHCommandWithInput(workingDir, ghPath, preview.Body, args...)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", err, strings.TrimSpace(out))
	}
	return &GitHubPRWriteResult{OK: true, Kind: preview.Kind, URL: preview.PRURL, Preview: *preview}, nil
}

// DryRunPostPRComment previews a PR issue comment without writing remotely.
func DryRunPostPRComment(workingDir string, opts PRCommentOpts) (*GitHubPRWritePreview, error) {
	status := CheckGitHubStatus(workingDir)
	if status.State != "available" {
		return nil, fmt.Errorf("%s", status.Message)
	}
	view, err := currentGitHubPRForWrite(workingDir)
	if err != nil {
		return nil, err
	}
	body, err := normalizeGitHubWriteBody(opts.Body)
	if err != nil {
		return nil, err
	}
	source := strings.TrimSpace(opts.Source)
	commentID := strings.TrimSpace(opts.CommentID)
	kind := "pr_comment"
	target := fmt.Sprintf("PR #%d issue comment", view.Number)
	confirmHint := "Set confirm=true to post this PR comment remotely."
	if commentID != "" && strings.EqualFold(source, "review_comment") {
		if !isGitHubNumericID(commentID) {
			return nil, fmt.Errorf("review comment id must be numeric")
		}
		kind = "review_comment_reply"
		target = fmt.Sprintf("PR #%d review comment %s", view.Number, commentID)
		confirmHint = "Set confirm=true to reply to this review comment remotely."
	}
	return &GitHubPRWritePreview{
		Kind:        kind,
		OwnerRepo:   status.OwnerRepo,
		PRNumber:    view.Number,
		PRURL:       view.URL,
		Body:        body,
		CommentID:   commentID,
		Source:      source,
		Target:      target,
		ConfirmHint: confirmHint,
		Status:      status,
	}, nil
}

// PostPRComment posts a PR issue comment through gh. Callers must enforce user approval.
func PostPRComment(workingDir string, opts PRCommentOpts) (*GitHubPRWriteResult, error) {
	preview, err := DryRunPostPRComment(workingDir, opts)
	if err != nil {
		return nil, err
	}
	ghPath, err := lookupExecutable("gh")
	if err != nil {
		return nil, fmt.Errorf("GitHub CLI is not installed")
	}
	payload, err := json.Marshal(map[string]string{"body": preview.Body})
	if err != nil {
		return nil, err
	}
	apiPath := fmt.Sprintf("repos/%s/issues/%d/comments", preview.OwnerRepo, preview.PRNumber)
	if preview.Kind == "review_comment_reply" {
		apiPath = fmt.Sprintf("repos/%s/pulls/comments/%s/replies", preview.OwnerRepo, preview.CommentID)
	}
	out, err := runGHCommandWithInput(workingDir, ghPath, string(payload), "api", apiPath, "--method", "POST", "--input", "-")
	if err != nil {
		return nil, fmt.Errorf("%w: %s", err, strings.TrimSpace(out))
	}
	url := firstResponseURL(out)
	if url == "" {
		url = preview.PRURL
	}
	return &GitHubPRWriteResult{OK: true, Kind: preview.Kind, URL: url, Preview: *preview}, nil
}

type githubPRWriteView struct {
	Number int    `json:"number"`
	URL    string `json:"url"`
	Title  string `json:"title"`
}

func currentGitHubPRForWrite(workingDir string) (githubPRWriteView, error) {
	ghPath, err := lookupExecutable("gh")
	if err != nil {
		return githubPRWriteView{}, fmt.Errorf("GitHub CLI is not installed")
	}
	out, err := runGHCommand(workingDir, ghPath, "pr", "view", "--json", "number,url,title")
	if err != nil {
		state, msg := classifyGHPRViewError(err, out)
		return githubPRWriteView{}, fmt.Errorf("%s: %s", state, msg)
	}
	var view githubPRWriteView
	if err := json.Unmarshal([]byte(out), &view); err != nil {
		return githubPRWriteView{}, fmt.Errorf("GitHub CLI returned an unreadable PR response")
	}
	if view.Number <= 0 {
		return githubPRWriteView{}, fmt.Errorf("No pull request was found for the current branch.")
	}
	return view, nil
}

func normalizeGitHubWriteBody(body string) (string, error) {
	body = strings.TrimSpace(body)
	if body == "" {
		return "", fmt.Errorf("body required")
	}
	runes := []rune(body)
	if len(runes) > maxGitHubWriteBodyRunes {
		return "", fmt.Errorf("body too large")
	}
	return body, nil
}

func isGitHubNumericID(id string) bool {
	if id == "" {
		return false
	}
	for _, r := range id {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func firstResponseURL(out string) string {
	var item map[string]any
	if err := json.Unmarshal([]byte(out), &item); err != nil {
		return ""
	}
	return firstStringField(item, "html_url", "url")
}
