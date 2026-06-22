package app

type webWorkspaceTree struct {
	OK         bool                `json:"ok"`
	Root       string              `json:"root"`
	Path       string              `json:"path,omitempty"`
	Depth      int                 `json:"depth,omitempty"`
	Entries    []webWorkspaceEntry `json:"entries"`
	EntryCount int                 `json:"entry_count"`
	Truncated  bool                `json:"truncated,omitempty"`
	Error      string              `json:"error,omitempty"`
}

type webWorkspaceEntry struct {
	Name       string              `json:"name"`
	Path       string              `json:"path"`
	Type       string              `json:"type"`
	Size       int64               `json:"size,omitempty"`
	ModifiedAt int64               `json:"modified_at,omitempty"`
	Children   []webWorkspaceEntry `json:"children,omitempty"`
	Truncated  bool                `json:"truncated,omitempty"`
}

type webWorkspaceFile struct {
	OK                bool     `json:"ok"`
	Path              string   `json:"path"`
	Name              string   `json:"name"`
	Size              int64    `json:"size"`
	Hash              string   `json:"hash,omitempty"`
	Lines             []string `json:"lines"`
	LineCount         int      `json:"line_count"`
	Content           string   `json:"content,omitempty"`
	CanEdit           bool     `json:"can_edit,omitempty"`
	EditBlockedReason string   `json:"edit_blocked_reason,omitempty"`
	Truncated         bool     `json:"truncated,omitempty"`
	Redacted          bool     `json:"redacted,omitempty"`
	Error             string   `json:"error,omitempty"`
}

type webWorkspaceFileCacheEntry struct {
	Root      string
	Path      string
	Size      int64
	Modified  int64
	ExpiresAt int64
	Response  webWorkspaceFile
}

type webWorkspaceTreeCacheEntry struct {
	Root      string
	Path      string
	Depth     int
	ExpiresAt int64
	Response  webWorkspaceTree
}

type webWorkspaceSearch struct {
	OK        bool                       `json:"ok"`
	Query     string                     `json:"query"`
	Results   []webWorkspaceSearchResult `json:"results"`
	Count     int                        `json:"count"`
	Scanned   int                        `json:"scanned"`
	Truncated bool                       `json:"truncated,omitempty"`
	Error     string                     `json:"error,omitempty"`
}

type webWorkspaceSearchResult struct {
	Path       string `json:"path"`
	Name       string `json:"name"`
	Line       int    `json:"line"`
	Preview    string `json:"preview"`
	Redacted   bool   `json:"redacted,omitempty"`
	ModifiedAt int64  `json:"modified_at,omitempty"`
}

type webWorkspaceSearchCacheEntry struct {
	Root      string
	Query     string
	ExpiresAt int64
	Response  webWorkspaceSearch
}

type webWorkspaceOpenResponse struct {
	OK      bool   `json:"ok"`
	Path    string `json:"path"`
	Editor  string `json:"editor,omitempty"`
	Message string `json:"message,omitempty"`
	Error   string `json:"error,omitempty"`
}

type webWorkspaceSaveRequest struct {
	Path     string `json:"path"`
	Content  string `json:"content"`
	BaseHash string `json:"base_hash"`
}

type webWorkspaceSaveResponse struct {
	OK      bool   `json:"ok"`
	Path    string `json:"path"`
	Hash    string `json:"hash,omitempty"`
	Size    int64  `json:"size,omitempty"`
	Message string `json:"message,omitempty"`
	Error   string `json:"error,omitempty"`
}
