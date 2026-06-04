package app

type webGitFileSummary struct {
	Path      string                  `json:"path"`
	Staged    string                  `json:"staged,omitempty"`
	Unstaged  string                  `json:"unstaged,omitempty"`
	Group     string                  `json:"group,omitempty"`
	Added     int                     `json:"added,omitempty"`
	Removed   int                     `json:"removed,omitempty"`
	Lines     []webPermissionDiffLine `json:"lines,omitempty"`
	Truncated bool                    `json:"truncated,omitempty"`
}

type webGitGroupSummary struct {
	Staged    int `json:"staged"`
	Unstaged  int `json:"unstaged"`
	Untracked int `json:"untracked"`
	Mixed     int `json:"mixed"`
}

type webGitSummary struct {
	Branch         string              `json:"branch"`
	DirtyFiles     int                 `json:"dirty_files"`
	StagedFiles    int                 `json:"staged_files"`
	UnstagedFiles  int                 `json:"unstaged_files"`
	UntrackedFiles int                 `json:"untracked_files"`
	MixedFiles     int                 `json:"mixed_files,omitempty"`
	AddedLines     int                 `json:"added_lines,omitempty"`
	RemovedLines   int                 `json:"removed_lines,omitempty"`
	Groups         webGitGroupSummary  `json:"groups"`
	LastCommit     string              `json:"last_commit,omitempty"`
	LastCommitMsg  string              `json:"last_commit_message,omitempty"`
	Error          string              `json:"error,omitempty"`
	Files          []webGitFileSummary `json:"files"`
}

type webGitDiffResponse struct {
	OK        bool                    `json:"ok"`
	Path      string                  `json:"path"`
	Source    string                  `json:"source"`
	Diff      string                  `json:"diff,omitempty"`
	Lines     []webPermissionDiffLine `json:"lines"`
	Added     int                     `json:"added,omitempty"`
	Removed   int                     `json:"removed,omitempty"`
	Truncated bool                    `json:"truncated,omitempty"`
	Redacted  bool                    `json:"redacted,omitempty"`
	Error     string                  `json:"error,omitempty"`
	Sources   []webGitDiffSource      `json:"sources,omitempty"`
	Compare   webGitDiffCompare       `json:"compare,omitempty"`
}

type webGitDiffSource struct {
	Source    string `json:"source"`
	Available bool   `json:"available"`
	Added     int    `json:"added,omitempty"`
	Removed   int    `json:"removed,omitempty"`
	Lines     int    `json:"lines,omitempty"`
	Truncated bool   `json:"truncated,omitempty"`
	Redacted  bool   `json:"redacted,omitempty"`
	Error     string `json:"error,omitempty"`
}

type webGitDiffCompare struct {
	Available []webGitDiffSource `json:"available"`
	Summary   string             `json:"summary,omitempty"`
}
