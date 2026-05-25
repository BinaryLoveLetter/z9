package git

import (
	"encoding/json"
	"fmt"
	"strings"
)

// GitHubCheckRun is a normalized read-only view of one GitHub status/check item.
type GitHubCheckRun struct {
	Name       string `json:"name"`
	Status     string `json:"status,omitempty"`
	Conclusion string `json:"conclusion,omitempty"`
	DetailsURL string `json:"details_url,omitempty"`
}

// GitHubChecks summarizes the current branch PR's GitHub checks.
type GitHubChecks struct {
	State      string           `json:"state"`
	Message    string           `json:"message"`
	OwnerRepo  string           `json:"owner_repo,omitempty"`
	Branch     string           `json:"branch,omitempty"`
	PRNumber   int              `json:"pr_number,omitempty"`
	PRURL      string           `json:"pr_url,omitempty"`
	Base       string           `json:"base,omitempty"`
	Head       string           `json:"head,omitempty"`
	Total      int              `json:"total"`
	Successful int              `json:"successful"`
	Pending    int              `json:"pending"`
	Failed     int              `json:"failed"`
	Skipped    int              `json:"skipped"`
	Checks     []GitHubCheckRun `json:"checks"`
	Status     GitHubStatus     `json:"status"`
}

type githubPRViewResponse struct {
	Number            int              `json:"number"`
	URL               string           `json:"url"`
	HeadRefName       string           `json:"headRefName"`
	BaseRefName       string           `json:"baseRefName"`
	StatusCheckRollup []map[string]any `json:"statusCheckRollup"`
}

// CheckGitHubChecks reads the current branch PR's CI checks through gh without writing remotely.
func CheckGitHubChecks(workingDir string) GitHubChecks {
	status := CheckGitHubStatus(workingDir)
	checks := GitHubChecks{
		State:     "unavailable",
		Message:   status.Message,
		OwnerRepo: status.OwnerRepo,
		Branch:    status.Branch,
		Checks:    []GitHubCheckRun{},
		Status:    status,
	}
	if status.State != "available" {
		return checks
	}

	ghPath, err := lookupExecutable("gh")
	if err != nil {
		checks.State = "unavailable"
		checks.Message = "GitHub CLI is not installed."
		return checks
	}
	out, err := runGHCommand(workingDir, ghPath, "pr", "view", "--json", "number,url,headRefName,baseRefName,statusCheckRollup")
	if err != nil {
		checks.State, checks.Message = classifyGHPRViewError(err, out)
		return checks
	}

	var view githubPRViewResponse
	if err := json.Unmarshal([]byte(out), &view); err != nil {
		checks.State = "unknown_error"
		checks.Message = "GitHub CLI returned an unreadable checks response."
		return checks
	}
	checks.PRNumber = view.Number
	checks.PRURL = view.URL
	checks.Base = view.BaseRefName
	checks.Head = view.HeadRefName
	checks.Checks = normalizeGitHubChecks(view.StatusCheckRollup)
	checks.Total = len(checks.Checks)
	checks.Successful, checks.Pending, checks.Failed, checks.Skipped = countGitHubChecks(checks.Checks)
	checks.State, checks.Message = summarizeGitHubChecks(checks)
	return checks
}

func classifyGHPRViewError(err error, output string) (string, string) {
	msg := strings.ToLower(fmt.Sprintf("%v %s", err, output))
	switch {
	case strings.Contains(msg, "no pull requests found"), strings.Contains(msg, "could not find any pull requests"):
		return "no_pr", "No pull request was found for the current branch."
	case strings.Contains(msg, "not logged"), strings.Contains(msg, "authentication required"), strings.Contains(msg, "not authenticated"):
		return "auth_missing", "GitHub CLI is not authenticated."
	case strings.Contains(msg, "forbidden"), strings.Contains(msg, "insufficient"), strings.Contains(msg, "permission"), strings.Contains(msg, "scope"):
		return "insufficient_permission", "GitHub CLI authentication does not have sufficient permission."
	case strings.Contains(msg, "timeout"), strings.Contains(msg, "timed out"), strings.Contains(msg, "network"), strings.Contains(msg, "connection"):
		return "network_failure", "GitHub checks lookup failed due to a network problem."
	default:
		return "unknown_error", "GitHub checks lookup failed."
	}
}

func normalizeGitHubChecks(items []map[string]any) []GitHubCheckRun {
	if len(items) == 0 {
		return []GitHubCheckRun{}
	}
	out := make([]GitHubCheckRun, 0, len(items))
	for _, item := range items {
		name := firstStringField(item, "name", "context", "workflowName")
		if name == "" {
			name = "unnamed"
		}
		out = append(out, GitHubCheckRun{
			Name:       name,
			Status:     strings.ToUpper(firstStringField(item, "status", "state")),
			Conclusion: strings.ToUpper(firstStringField(item, "conclusion")),
			DetailsURL: firstStringField(item, "detailsUrl", "detailsURL", "targetUrl", "url"),
		})
	}
	return out
}

func countGitHubChecks(checks []GitHubCheckRun) (successful, pending, failed, skipped int) {
	for _, check := range checks {
		switch strings.ToUpper(check.Conclusion) {
		case "FAILURE", "FAILED", "CANCELLED", "TIMED_OUT", "ACTION_REQUIRED":
			failed++
		case "SUCCESS":
			successful++
		case "SKIPPED", "NEUTRAL":
			skipped++
		default:
			if strings.ToUpper(check.Status) == "COMPLETED" {
				pending++
			} else {
				pending++
			}
		}
	}
	return successful, pending, failed, skipped
}

func summarizeGitHubChecks(checks GitHubChecks) (string, string) {
	switch {
	case checks.Total == 0:
		return "no_checks", "No GitHub checks were found for this pull request."
	case checks.Failed > 0:
		return "failed", "One or more GitHub checks failed."
	case checks.Pending > 0:
		return "pending", "GitHub checks are still running."
	default:
		return "passed", "All GitHub checks passed or were skipped."
	}
}

func firstStringField(item map[string]any, names ...string) string {
	for _, name := range names {
		if value, ok := item[name]; ok {
			switch v := value.(type) {
			case string:
				return strings.TrimSpace(v)
			case fmt.Stringer:
				return strings.TrimSpace(v.String())
			}
		}
	}
	return ""
}
