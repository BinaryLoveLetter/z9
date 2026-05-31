package app

const (
	webRuntimeLogLimit               = 50
	webRuntimeLogMaxLen              = 240
	webTestFailureLimit              = 8
	webGitFileLimit                  = 40
	webGitDiffLineLimit              = 80
	webWorkspaceMaxDepth             = 3
	webWorkspaceEntryLimit           = 180
	webWorkspaceDirEntryLimit        = 80
	webWorkspaceFileSizeLimit        = 160 * 1024
	webReviewFileSizeLimit           = 500 * 1024
	webWorkspaceFileLineLimit        = 260
	webWorkspaceDiffLineLimit        = 220
	webWorkspaceSearchSmallFileLimit = 32 * 1024
	webWorkspaceSearchFileLimit      = 320
	webWorkspaceSearchResultLimit    = 48
	webWorkspaceSearchLineLimit      = 260
	webHistoryTestLimit              = 12
	webHistoryDiagnosticLimit        = 24
	webProcessHealthHistoryLimit     = 24
	webProcessHealthSampleIntervalMs = 10 * 60 * 1000
)
