// Package agent provides diff merging for parallel task execution.
//
// DiffMerger combines unified diffs from multiple tasks into a single diff.
// It handles:
// - Non-overlapping diffs (auto-merge)
// - Overlapping diffs (conflict detection)
// - File ordering
package agent

import (
	"fmt"
	"strings"
)

// DiffSection represents a section of a unified diff.
type DiffSection struct {
	File    string
	Content string
	Start   int
	End     int
}

// DiffMergeResult represents the result of merging diffs.
type DiffMergeResult struct {
	Success    bool     `json:"success"`
	MergedDiff string   `json:"merged_diff"`
	Conflicts  []string `json:"conflicts,omitempty"` // Files with conflicts
	FileCount  int      `json:"file_count"`
}

// DiffMerger merges unified diffs from multiple tasks.
type DiffMerger struct{}

// NewDiffMerger creates a new diff merger.
func NewDiffMerger() *DiffMerger {
	return &DiffMerger{}
}

// Merge combines multiple unified diffs into a single diff.
func (m *DiffMerger) Merge(diffs []string) (*DiffMergeResult, error) {
	if len(diffs) == 0 {
		return nil, fmt.Errorf("no diffs to merge")
	}

	// Parse diffs into file sections
	fileSections := make(map[string][]string)
	for _, diff := range diffs {
		sections := m.parseDiffSections(diff)
		for file, content := range sections {
			fileSections[file] = append(fileSections[file], content)
		}
	}

	result := &DiffMergeResult{
		FileCount: len(fileSections),
	}

	// Check for conflicts (multiple diffs for the same file)
	var conflicts []string
	for file, sections := range fileSections {
		if len(sections) > 1 {
			conflicts = append(conflicts, file)
		}
	}

	if len(conflicts) > 0 {
		result.Conflicts = conflicts
		result.Success = false
		return result, nil
	}

	// Merge diffs
	var merged strings.Builder
	for _, sections := range fileSections {
		if merged.Len() > 0 {
			merged.WriteString("\n")
		}
		merged.WriteString(sections[0])
	}

	result.MergedDiff = merged.String()
	result.Success = true
	return result, nil
}

// parseDiffSections parses a unified diff into file sections.
func (m *DiffMerger) parseDiffSections(diff string) map[string]string {
	sections := make(map[string]string)
	lines := strings.Split(diff, "\n")

	var currentFile string
	var currentContent strings.Builder

	for _, line := range lines {
		// Detect file header
		if strings.HasPrefix(line, "diff --git") {
			// Save previous section
			if currentFile != "" {
				sections[currentFile] = currentContent.String()
			}

			// Parse new file name
			parts := strings.Fields(line)
			if len(parts) >= 4 {
				// Extract file name from "a/path" or "b/path"
				file := strings.TrimPrefix(parts[3], "b/")
				currentFile = file
			}

			currentContent.Reset()
			currentContent.WriteString(line)
			currentContent.WriteString("\n")
		} else if currentFile != "" {
			currentContent.WriteString(line)
			currentContent.WriteString("\n")
		}
	}

	// Save last section
	if currentFile != "" {
		sections[currentFile] = currentContent.String()
	}

	return sections
}

// GetConflicts returns the list of files with conflicts.
func (m *DiffMerger) GetConflicts(result *DiffMergeResult) []string {
	return result.Conflicts
}

// HasConflicts checks if the merge result has conflicts.
func (m *DiffMerger) HasConflicts(result *DiffMergeResult) bool {
	return len(result.Conflicts) > 0
}

// String returns a human-readable representation of the merge result.
func (m *DiffMerger) String(result *DiffMergeResult) string {
	if result == nil {
		return "No merge result"
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Diff Merge Result: %s\n\n", map[bool]string{true: "Success", false: "Failed"}[result.Success]))
	sb.WriteString(fmt.Sprintf("Files: %d\n", result.FileCount))

	if len(result.Conflicts) > 0 {
		sb.WriteString(fmt.Sprintf("Conflicts: %d\n", len(result.Conflicts)))
		for _, file := range result.Conflicts {
			sb.WriteString(fmt.Sprintf("  - %s\n", file))
		}
	}

	return sb.String()
}
