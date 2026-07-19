package app

import (
	"fmt"
	"strings"

	"github.com/alaric-ai/alaric/internal/config"
)

func (s *webServer) openProjectFolder(path string) (string, bool, error) {
	selected := strings.TrimSpace(path)
	if selected == "" {
		picked, err := nativeFolderPicker()
		if err != nil {
			return "", false, err
		}
		selected = strings.TrimSpace(picked)
		if selected == "" {
			return "", true, nil
		}
	}

	if s == nil || s.app == nil {
		return "", false, fmt.Errorf("app unavailable")
	}
	resolved, err := s.app.SwitchWorkingDir(selected)
	if err != nil {
		return "", false, err
	}
	if s.cfg == nil {
		s.cfg = s.app.Config
	} else {
		s.cfg.WorkingDir = resolved
	}
	config.SetGlobal(s.app.Config)
	s.settings = loadSettings(resolved)
	s.clearWorkspaceFileCache()
	s.clearWorkspaceSearchCache()
	s.clearWorkspaceTreeCache()
	s.clearStatusCache()
	s.clearGitSummaryCache()
	return resolved, false, nil
}

func (s *webServer) clearGitSummaryCache() {
	if s == nil {
		return
	}
	s.gitSummaryMu.Lock()
	defer s.gitSummaryMu.Unlock()
	s.gitSummaryCache = webGitSummaryCacheEntry{}
}
