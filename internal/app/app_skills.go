package app

import (
	"path/filepath"
	"strings"
)

func projectSkillRoots(workingDir string, extraRoots []string) []string {
	if workingDir == "" {
		return uniqueSkillRoots(extraRoots)
	}
	roots := []string{filepath.Join(workingDir, ".alaric", "skills")}
	roots = append(roots, extraRoots...)
	return uniqueSkillRoots(roots)
}

func uniqueSkillRoots(roots []string) []string {
	seen := make(map[string]struct{}, len(roots))
	out := make([]string, 0, len(roots))
	for _, root := range roots {
		root = strings.TrimSpace(root)
		if root == "" {
			continue
		}
		root = filepath.Clean(root)
		key := root
		if vol := filepath.VolumeName(key); vol != "" {
			key = strings.ToLower(vol) + key[len(vol):]
		}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, root)
	}
	return out
}

func (a *App) skillPrompt() string {
	if a == nil || a.SkillManager == nil {
		return ""
	}
	return strings.TrimSpace(a.SkillManager.GetPrompt())
}
