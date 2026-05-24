package app

type webPermissionDiff struct {
	File      string                  `json:"file,omitempty"`
	Kind      string                  `json:"kind"`
	Summary   string                  `json:"summary"`
	Lines     []webPermissionDiffLine `json:"lines"`
	Truncated bool                    `json:"truncated,omitempty"`
}

type webPermissionDiffLine struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

const webPermissionDiffLineLimit = 120
