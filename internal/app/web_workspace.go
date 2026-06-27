package app

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/alaric-ai/alaric/internal/vault"
)

func (s *webServer) handleWorkspaceTree(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		webJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	root := s.webWorkingDir()
	out := webWorkspaceTree{Root: root, Entries: []webWorkspaceEntry{}}
	if strings.TrimSpace(root) == "" {
		out.Error = "working directory unavailable"
		webJSON(w, http.StatusOK, out)
		return
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		out.Error = webFriendlyError(err)
		webJSON(w, http.StatusOK, out)
		return
	}
	rel := strings.Trim(strings.ReplaceAll(r.URL.Query().Get("path"), "\\", "/"), "/")
	if rel != "" {
		abs, cleanRel, pathErr := safeWorkspaceRelPath(root, rel)
		if pathErr != nil {
			out.Error = webFriendlyError(pathErr)
			webJSON(w, http.StatusBadRequest, out)
			return
		}
		info, statErr := os.Stat(abs)
		if statErr != nil {
			out.Error = webFriendlyError(statErr)
			webJSON(w, http.StatusNotFound, out)
			return
		}
		if !info.IsDir() {
			out.Error = "path must be a directory"
			webJSON(w, http.StatusBadRequest, out)
			return
		}
		rel = cleanRel
	}
	maxDepth := webWorkspaceTreeDepth(r, rel)
	if cached, ok := s.cachedWorkspaceTree(absRoot, rel, maxDepth); ok {
		webJSON(w, http.StatusOK, cached)
		return
	}
	count := 0
	entries, truncated := webWorkspaceEntries(absRoot, rel, 0, maxDepth, &count)
	out.OK = true
	out.Root = absRoot
	out.Path = rel
	out.Depth = maxDepth
	out.Entries = entries
	out.EntryCount = count
	out.Truncated = truncated || count >= webWorkspaceEntryLimit
	s.storeWorkspaceTree(absRoot, rel, maxDepth, out)
	webJSON(w, http.StatusOK, out)
}

func (s *webServer) handleWorkspaceFile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		webJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	root := s.webWorkingDir()
	abs, rel, err := safeWorkspaceRelPath(root, r.URL.Query().Get("path"))
	out := webWorkspaceFile{Path: rel, Lines: []string{}}
	if err != nil {
		out.Error = webFriendlyError(err)
		webJSON(w, http.StatusBadRequest, out)
		return
	}
	info, err := os.Stat(abs)
	if err != nil {
		out.Error = webFriendlyError(err)
		webJSON(w, http.StatusNotFound, out)
		return
	}
	out.Name = info.Name()
	out.Size = info.Size()
	if info.IsDir() {
		out.Error = "directories cannot be previewed"
		webJSON(w, http.StatusBadRequest, out)
		return
	}
	if webWorkspaceSkipRel(rel) || webWorkspaceSkipName(info.Name()) || info.Size() > webWorkspaceFileSizeLimit {
		out.Error = "file is blocked from Web preview"
		webJSON(w, http.StatusForbidden, out)
		return
	}
	if cached, ok := s.cachedWorkspaceFile(abs, rel, info); ok {
		webJSON(w, http.StatusOK, cached)
		return
	}
	data, err := os.ReadFile(abs) // #nosec G304 -- abs is resolved and constrained by resolveWorkspacePath.
	if err != nil {
		out.Error = webFriendlyError(err)
		webJSON(w, http.StatusInternalServerError, out)
		return
	}
	if webWorkspaceIsBinary(data) {
		out.Error = "binary files cannot be previewed"
		webJSON(w, http.StatusForbidden, out)
		return
	}
	text, redacted := webSafeContent(string(data))
	lines, truncated := webPreviewLines(text, webWorkspaceFileLineLimit)
	canEdit := !redacted && !truncated
	out.OK = true
	out.Path = rel
	out.Name = info.Name()
	out.Hash = webWorkspaceContentHash(data)
	out.Lines = lines
	out.LineCount = len(lines)
	out.Truncated = truncated
	out.Redacted = redacted
	out.CanEdit = canEdit
	if canEdit {
		out.Content = string(data)
	} else if redacted {
		out.EditBlockedReason = "预览已脱敏，请用本地编辑器修改"
	} else if truncated {
		out.EditBlockedReason = "文件过长或行过长，请用本地编辑器修改"
	}
	s.storeWorkspaceFile(abs, rel, info, out)
	webJSON(w, http.StatusOK, out)
}

const webWorkspaceFileCacheTTL = 2 * time.Second

func (s *webServer) cachedWorkspaceFile(root, rel string, info os.FileInfo) (webWorkspaceFile, bool) {
	if s == nil || info == nil {
		return webWorkspaceFile{}, false
	}
	now := time.Now().UnixNano()
	s.workspaceFileMu.Lock()
	defer s.workspaceFileMu.Unlock()
	cached := s.workspaceFileCache
	if cached.Root != root || cached.Path != rel || cached.Size != info.Size() || cached.Modified != info.ModTime().UnixNano() || cached.ExpiresAt <= now {
		return webWorkspaceFile{}, false
	}
	return cloneWorkspaceFile(cached.Response), true
}

func (s *webServer) storeWorkspaceFile(root, rel string, info os.FileInfo, response webWorkspaceFile) {
	if s == nil || info == nil {
		return
	}
	s.workspaceFileMu.Lock()
	defer s.workspaceFileMu.Unlock()
	s.workspaceFileCache = webWorkspaceFileCacheEntry{
		Root:      root,
		Path:      rel,
		Size:      info.Size(),
		Modified:  info.ModTime().UnixNano(),
		ExpiresAt: time.Now().Add(webWorkspaceFileCacheTTL).UnixNano(),
		Response:  cloneWorkspaceFile(response),
	}
}

func (s *webServer) clearWorkspaceFileCache() {
	if s == nil {
		return
	}
	s.workspaceFileMu.Lock()
	defer s.workspaceFileMu.Unlock()
	s.workspaceFileCache = webWorkspaceFileCacheEntry{}
}

func cloneWorkspaceFile(response webWorkspaceFile) webWorkspaceFile {
	if response.Lines != nil {
		lines := make([]string, len(response.Lines))
		copy(lines, response.Lines)
		response.Lines = lines
	}
	return response
}

const webWorkspaceTreeCacheTTL = 2 * time.Second

func (s *webServer) cachedWorkspaceTree(root, rel string, depth int) (webWorkspaceTree, bool) {
	if s == nil {
		return webWorkspaceTree{}, false
	}
	now := time.Now().UnixNano()
	s.workspaceTreeCacheMu.Lock()
	defer s.workspaceTreeCacheMu.Unlock()
	cached := s.workspaceTreeCache
	if cached.Root != root || cached.Path != rel || cached.Depth != depth || cached.ExpiresAt <= now {
		return webWorkspaceTree{}, false
	}
	return cloneWorkspaceTree(cached.Response), true
}

func (s *webServer) storeWorkspaceTree(root, rel string, depth int, response webWorkspaceTree) {
	if s == nil {
		return
	}
	s.workspaceTreeCacheMu.Lock()
	defer s.workspaceTreeCacheMu.Unlock()
	s.workspaceTreeCache = webWorkspaceTreeCacheEntry{
		Root:      root,
		Path:      rel,
		Depth:     depth,
		ExpiresAt: time.Now().Add(webWorkspaceTreeCacheTTL).UnixNano(),
		Response:  cloneWorkspaceTree(response),
	}
}

func (s *webServer) clearWorkspaceTreeCache() {
	if s == nil {
		return
	}
	s.workspaceTreeCacheMu.Lock()
	defer s.workspaceTreeCacheMu.Unlock()
	s.workspaceTreeCache = webWorkspaceTreeCacheEntry{}
}

func cloneWorkspaceTree(response webWorkspaceTree) webWorkspaceTree {
	if response.Entries != nil {
		entries := make([]webWorkspaceEntry, len(response.Entries))
		copy(entries, response.Entries)
		response.Entries = entries
	}
	return response
}

func (s *webServer) handleWorkspaceSearch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		webJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	root := s.webWorkingDir()
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	out := webWorkspaceSearch{Query: query, Results: []webWorkspaceSearchResult{}}
	if query == "" {
		out.Error = "query is required"
		webJSON(w, http.StatusBadRequest, out)
		return
	}
	if len([]rune(query)) < 2 {
		out.Error = "query must be at least 2 characters"
		webJSON(w, http.StatusBadRequest, out)
		return
	}
	absRoot, err := filepath.Abs(root)
	if err != nil || strings.TrimSpace(root) == "" {
		if err != nil {
			out.Error = webFriendlyError(err)
		} else {
			out.Error = "working directory unavailable"
		}
		webJSON(w, http.StatusBadRequest, out)
		return
	}
	if cached, ok := s.cachedWorkspaceSearch(absRoot, query); ok {
		webJSON(w, http.StatusOK, cached)
		return
	}
	out.Results, out.Scanned, out.Truncated = webWorkspaceSearchFiles(absRoot, query)
	out.OK = true
	out.Count = len(out.Results)
	s.storeWorkspaceSearch(absRoot, query, out)
	webJSON(w, http.StatusOK, out)
}

const webWorkspaceSearchCacheTTL = 2 * time.Second

func (s *webServer) cachedWorkspaceSearch(root, query string) (webWorkspaceSearch, bool) {
	if s == nil {
		return webWorkspaceSearch{}, false
	}
	now := time.Now().UnixNano()
	s.workspaceSearchMu.Lock()
	defer s.workspaceSearchMu.Unlock()
	cached := s.workspaceSearchCache
	if cached.Root != root || cached.Query != query || cached.ExpiresAt <= now {
		return webWorkspaceSearch{}, false
	}
	return cloneWorkspaceSearch(cached.Response), true
}

func (s *webServer) storeWorkspaceSearch(root, query string, response webWorkspaceSearch) {
	if s == nil {
		return
	}
	s.workspaceSearchMu.Lock()
	defer s.workspaceSearchMu.Unlock()
	s.workspaceSearchCache = webWorkspaceSearchCacheEntry{
		Root:      root,
		Query:     query,
		ExpiresAt: time.Now().Add(webWorkspaceSearchCacheTTL).UnixNano(),
		Response:  cloneWorkspaceSearch(response),
	}
}

func (s *webServer) clearWorkspaceSearchCache() {
	if s == nil {
		return
	}
	s.workspaceSearchMu.Lock()
	defer s.workspaceSearchMu.Unlock()
	s.workspaceSearchCache = webWorkspaceSearchCacheEntry{}
}

func cloneWorkspaceSearch(response webWorkspaceSearch) webWorkspaceSearch {
	if response.Results != nil {
		results := make([]webWorkspaceSearchResult, len(response.Results))
		copy(results, response.Results)
		response.Results = results
	}
	return response
}

func (s *webServer) handleWorkspaceOpen(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		webJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	type request struct {
		Path string `json:"path"`
	}
	var req request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err != io.EOF {
		webJSONError(w, http.StatusBadRequest, "invalid request")
		return
	}
	root := s.webWorkingDir()
	abs, rel, err := safeWorkspaceRelPath(root, req.Path)
	out := webWorkspaceOpenResponse{Path: rel}
	if err != nil {
		out.Error = webFriendlyError(err)
		webJSON(w, http.StatusBadRequest, out)
		return
	}
	if err := webWorkspaceOpenAllowed(abs, rel); err != nil {
		out.Error = webFriendlyError(err)
		webJSON(w, http.StatusForbidden, out)
		return
	}
	editor, err := s.openWorkspacePath(abs)
	if err != nil {
		out.Error = webFriendlyError(err)
		webJSON(w, http.StatusBadRequest, out)
		return
	}
	out.OK = true
	out.Path = rel
	out.Editor = editor
	out.Message = "Opened " + rel
	webJSON(w, http.StatusOK, out)
}

func (s *webServer) handleWorkspaceSave(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		webJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req webWorkspaceSaveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err != io.EOF {
		webJSONError(w, http.StatusBadRequest, "invalid request")
		return
	}
	root := s.webWorkingDir()
	abs, rel, err := safeWorkspaceRelPath(root, req.Path)
	out := webWorkspaceSaveResponse{Path: rel}
	if err != nil {
		out.Error = webFriendlyError(err)
		webJSON(w, http.StatusBadRequest, out)
		return
	}
	info, err := os.Stat(abs)
	if err != nil {
		out.Error = webFriendlyError(err)
		webJSON(w, http.StatusNotFound, out)
		return
	}
	out.Size = info.Size()
	if info.IsDir() {
		out.Error = "directories cannot be edited from Web"
		webJSON(w, http.StatusBadRequest, out)
		return
	}
	if webWorkspaceSkipRel(rel) || webWorkspaceSkipName(info.Name()) || info.Size() > webWorkspaceFileSizeLimit {
		out.Error = "file is blocked from Web editing"
		webJSON(w, http.StatusForbidden, out)
		return
	}
	s.workspaceMu.Lock()
	defer s.workspaceMu.Unlock()
	current, err := os.ReadFile(abs) // #nosec G304 -- abs is resolved and constrained by resolveWorkspacePath.
	if err != nil {
		out.Error = webFriendlyError(err)
		webJSON(w, http.StatusInternalServerError, out)
		return
	}
	if webWorkspaceIsBinary(current) {
		out.Error = "binary files cannot be edited from Web"
		webJSON(w, http.StatusForbidden, out)
		return
	}
	currentHash := webWorkspaceContentHash(current)
	out.Hash = currentHash
	if req.BaseHash != "" && !strings.EqualFold(strings.TrimSpace(req.BaseHash), currentHash) {
		out.Error = "file changed outside Web; reload before saving"
		webJSON(w, http.StatusConflict, out)
		return
	}
	if _, redacted := webSafeContent(string(current)); redacted {
		out.Error = "files with redacted preview cannot be edited from Web"
		webJSON(w, http.StatusForbidden, out)
		return
	}
	next := []byte(req.Content)
	if len(next) > webWorkspaceFileSizeLimit {
		out.Error = "content is too large for Web editing"
		webJSON(w, http.StatusRequestEntityTooLarge, out)
		return
	}
	if webWorkspaceIsBinary(next) {
		out.Error = "binary content cannot be saved from Web"
		webJSON(w, http.StatusForbidden, out)
		return
	}
	if _, redacted := webSafeContent(req.Content); redacted {
		out.Error = "content looks like it contains a secret; use a local editor instead"
		webJSON(w, http.StatusForbidden, out)
		return
	}
	if err := os.WriteFile(abs, next, info.Mode().Perm()); err != nil {
		out.Error = webFriendlyError(err)
		webJSON(w, http.StatusInternalServerError, out)
		return
	}
	s.clearWorkspaceSearchCache()
	s.clearWorkspaceFileCache()
	s.clearWorkspaceTreeCache()
	out.OK = true
	out.Path = rel
	out.Hash = webWorkspaceContentHash(next)
	out.Size = int64(len(next))
	out.Message = "Saved " + rel
	webJSON(w, http.StatusOK, out)
}

func webWorkspaceTreeDepth(r *http.Request, rel string) int {
	defaultDepth := webWorkspaceMaxDepth
	if strings.TrimSpace(rel) != "" {
		defaultDepth = 1
	}
	raw := strings.TrimSpace(r.URL.Query().Get("depth"))
	if raw == "" {
		return defaultDepth
	}
	depth, err := strconv.Atoi(raw)
	if err != nil {
		return defaultDepth
	}
	if depth < 0 {
		return 0
	}
	if depth > webWorkspaceMaxDepth {
		return webWorkspaceMaxDepth
	}
	return depth
}

func webWorkspaceEntries(root, rel string, depth int, maxDepth int, count *int) ([]webWorkspaceEntry, bool) {
	if count == nil || *count >= webWorkspaceEntryLimit || depth > maxDepth {
		return []webWorkspaceEntry{}, true
	}
	abs := filepath.Join(root, filepath.FromSlash(rel))
	dirEntries, err := os.ReadDir(abs)
	if err != nil {
		return []webWorkspaceEntry{}, false
	}
	candidates := make([]webWorkspaceDirEntry, 0, min(len(dirEntries), webWorkspaceDirEntryLimit))
	candidateCount := 0
	for _, de := range dirEntries {
		name := de.Name()
		childRel := strings.Trim(strings.ReplaceAll(filepath.ToSlash(filepath.Join(rel, name)), "\\", "/"), "/")
		if webWorkspaceSkipName(name) || webWorkspaceSkipRel(childRel) {
			continue
		}
		candidateCount++
		insertWorkspaceCandidate(&candidates, webWorkspaceDirEntry{
			name:     name,
			lower:    strings.ToLower(name),
			path:     childRel,
			dirEntry: de,
			isDir:    de.IsDir(),
			priority: webWorkspacePriority(name),
		})
	}
	outCap := len(candidates)
	remaining := webWorkspaceEntryLimit - *count
	if outCap > webWorkspaceDirEntryLimit {
		outCap = webWorkspaceDirEntryLimit
	}
	if outCap > remaining {
		outCap = remaining
	}
	if outCap < 0 {
		outCap = 0
	}
	out := make([]webWorkspaceEntry, 0, outCap)
	truncated := candidateCount > len(candidates)
	seen := 0
	for _, candidate := range candidates {
		if *count >= webWorkspaceEntryLimit {
			truncated = true
			break
		}
		if seen >= webWorkspaceDirEntryLimit {
			truncated = true
			break
		}
		seen++
		*count++
		item := webWorkspaceEntry{
			Name: candidate.name,
			Path: candidate.path,
			Type: "file",
		}
		if candidate.isDir {
			item.Type = "dir"
			if depth >= maxDepth {
				item.Truncated = true
				truncated = true
			}
		}
		out = append(out, item)
	}
	for i := range out {
		if out[i].Type != "dir" || out[i].Truncated {
			continue
		}
		if *count >= webWorkspaceEntryLimit {
			out[i].Truncated = true
			truncated = true
			continue
		}
		children, childTruncated := webWorkspaceEntries(root, out[i].Path, depth+1, maxDepth, count)
		out[i].Children = children
		out[i].Truncated = childTruncated
		truncated = truncated || childTruncated
	}
	return out, truncated
}

type webWorkspaceDirEntry struct {
	name     string
	lower    string
	path     string
	dirEntry os.DirEntry
	isDir    bool
	priority int
}

func insertWorkspaceCandidate(candidates *[]webWorkspaceDirEntry, candidate webWorkspaceDirEntry) {
	items := *candidates
	if len(items) == webWorkspaceDirEntryLimit && !webWorkspaceCandidateLess(candidate, items[len(items)-1]) {
		return
	}
	if len(items) < webWorkspaceDirEntryLimit {
		items = append(items, candidate)
	} else {
		items[len(items)-1] = candidate
	}
	for i := len(items) - 1; i > 0 && webWorkspaceCandidateLess(items[i], items[i-1]); i-- {
		items[i], items[i-1] = items[i-1], items[i]
	}
	*candidates = items
}

func webWorkspaceCandidateLess(a, b webWorkspaceDirEntry) bool {
	if a.priority != b.priority {
		return a.priority < b.priority
	}
	if a.isDir != b.isDir {
		return a.isDir
	}
	return a.lower < b.lower
}

func webWorkspaceSearchFiles(root, query string) ([]webWorkspaceSearchResult, int, bool) {
	query = strings.ToLower(strings.TrimSpace(query))
	results := []webWorkspaceSearchResult{}
	scanned := 0
	truncated := false
	if query == "" {
		return results, scanned, false
	}
	rootPrefix := webWorkspaceRootPrefix(root)
	_ = filepath.WalkDir(root, func(abs string, de os.DirEntry, err error) error {
		if err != nil {
			slog.Warn("web.search_workspace_files: walk error", "path", abs, "error", err)
			return nil
		}
		if abs == root {
			return nil
		}
		name := de.Name()
		if webWorkspaceSkipName(name) {
			if de.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		rel, relErr := webWorkspaceRelFromWalkPath(root, rootPrefix, abs)
		if relErr != nil {
			return nil
		}
		if de.IsDir() {
			if webWorkspaceSkipRel(rel) {
				return filepath.SkipDir
			}
			return nil
		}
		if scanned >= webWorkspaceSearchFileLimit || len(results) >= webWorkspaceSearchResultLimit {
			truncated = true
			return filepath.SkipAll
		}
		if webWorkspaceSkipRel(rel) {
			return nil
		}
		matches, fileRedacted, searchErr := webWorkspaceSearchFile(abs, query, rel, name)
		if searchErr != nil {
			return nil
		}
		scanned++
		for _, match := range matches {
			match.Redacted = match.Redacted || fileRedacted
			results = append(results, match)
			if len(results) >= webWorkspaceSearchResultLimit {
				truncated = true
				return filepath.SkipAll
			}
		}
		return nil
	})
	return results, scanned, truncated
}

func webWorkspaceRootPrefix(root string) string {
	if strings.HasSuffix(root, string(os.PathSeparator)) || strings.HasSuffix(root, "/") {
		return root
	}
	return root + string(os.PathSeparator)
}

func webWorkspaceRelFromWalkPath(root, rootPrefix, abs string) (string, error) {
	if strings.HasPrefix(abs, rootPrefix) {
		return filepath.ToSlash(abs[len(rootPrefix):]), nil
	}
	rel, err := filepath.Rel(root, abs)
	if err != nil {
		return "", err
	}
	return filepath.ToSlash(rel), nil
}

func webWorkspaceSearchFile(abs, query string, rel string, name string) ([]webWorkspaceSearchResult, bool, error) {
	file, err := os.Open(abs) // #nosec G304 -- abs is resolved and constrained by workspace path checks.
	if err != nil {
		return nil, false, err
	}
	defer func() { _ = file.Close() }()
	info, err := file.Stat()
	if err != nil || info.Size() > webWorkspaceFileSizeLimit {
		return nil, false, err
	}
	size := info.Size()
	modifiedAt := info.ModTime().Unix()
	if size <= webWorkspaceSearchSmallFileLimit {
		return webWorkspaceSearchSmallFile(file, query, modifiedAt, rel, name)
	}
	return webWorkspaceSearchLargeFile(file, query, modifiedAt, rel, name)
}

func webWorkspaceSearchSmallFile(file *os.File, query string, modifiedAt int64, rel string, name string) ([]webWorkspaceSearchResult, bool, error) {
	data, err := io.ReadAll(file)
	if err != nil {
		return nil, false, err
	}
	if webWorkspaceIsBinary(data) {
		return nil, false, fmt.Errorf("binary file")
	}
	text := string(data)
	lowerText := strings.ToLower(text)
	if !strings.Contains(lowerText, query) {
		return nil, false, nil
	}
	text, redactedFile := webSafeContent(text)
	if redactedFile {
		lowerText = strings.ToLower(text)
	}
	lines := strings.Split(text, "\n")
	lowerLines := strings.Split(lowerText, "\n")
	if len(lines) > webWorkspaceFileLineLimit {
		lines = lines[:webWorkspaceFileLineLimit]
		lowerLines = lowerLines[:webWorkspaceFileLineLimit]
	}
	results := make([]webWorkspaceSearchResult, 0, 1)
	for i, line := range lines {
		if !strings.Contains(lowerLines[i], query) {
			continue
		}
		results = append(results, webWorkspaceSearchResult{
			Path:       rel,
			Name:       name,
			Line:       i + 1,
			Preview:    webWorkspaceSearchPreview(line, webWorkspaceSearchLineLimit),
			Redacted:   redactedFile,
			ModifiedAt: modifiedAt,
		})
		if len(results) >= webWorkspaceSearchResultLimit {
			break
		}
	}
	return results, redactedFile, nil
}

func webWorkspaceSearchLargeFile(file *os.File, query string, modifiedAt int64, rel string, name string) ([]webWorkspaceSearchResult, bool, error) {
	sample := make([]byte, 4096)
	n, err := file.Read(sample)
	if err != nil && err != io.EOF {
		return nil, false, err
	}
	if webWorkspaceIsBinary(sample[:n]) {
		return nil, false, fmt.Errorf("binary file")
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return nil, false, err
	}
	reader := bufio.NewReaderSize(file, 1024)
	results := []webWorkspaceSearchResult{}
	redactedFile := false
	lineNo := 0
	for {
		line, readErr := reader.ReadString('\n')
		if readErr != nil && readErr != io.EOF {
			return results, redactedFile, readErr
		}
		if readErr == io.EOF && line == "" {
			break
		}
		lineNo++
		if lineNo > webWorkspaceFileLineLimit {
			break
		}
		line = strings.TrimRight(line, "\r\n")
		if !strings.Contains(strings.ToLower(line), query) {
			if readErr == io.EOF {
				break
			}
			continue
		}
		safeLine, redacted := webSafeContent(line)
		redactedFile = redactedFile || redacted
		if !strings.Contains(strings.ToLower(safeLine), query) {
			if readErr == io.EOF {
				break
			}
			continue
		}
		results = append(results, webWorkspaceSearchResult{
			Path:       rel,
			Name:       name,
			Line:       lineNo,
			Preview:    webWorkspaceSearchPreview(safeLine, webWorkspaceSearchLineLimit),
			Redacted:   redacted,
			ModifiedAt: modifiedAt,
		})
		if len(results) >= webWorkspaceSearchResultLimit {
			break
		}
		if readErr == io.EOF {
			break
		}
	}
	return results, redactedFile, nil
}

func webWorkspaceSearchPreview(line string, limit int) string {
	line = strings.TrimSpace(line)
	if limit <= 0 || len([]rune(line)) <= limit {
		return line
	}
	runes := []rune(line)
	return string(runes[:limit]) + "..."
}

func safeWorkspaceRelPath(root, rel string) (string, string, error) {
	if strings.TrimSpace(root) == "" {
		return "", "", fmt.Errorf("working directory unavailable")
	}
	// 防止 null byte 注入
	if strings.ContainsRune(rel, 0) {
		return "", "", fmt.Errorf("path contains null byte")
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return "", "", err
	}
	rel = strings.TrimSpace(strings.ReplaceAll(rel, "\\", "/"))
	rel = strings.TrimPrefix(rel, "/")
	if rel == "" || rel == "." {
		return "", "", fmt.Errorf("path is required")
	}
	clean := filepath.Clean(filepath.FromSlash(rel))
	if clean == "." || strings.HasPrefix(clean, "..") || filepath.IsAbs(clean) {
		return "", "", fmt.Errorf("path escapes workspace")
	}
	abs := filepath.Join(absRoot, clean)
	abs, err = filepath.Abs(abs)
	if err != nil {
		return "", "", err
	}
	relToRoot, err := filepath.Rel(absRoot, abs)
	if err != nil || strings.HasPrefix(relToRoot, "..") || relToRoot == ".." || filepath.IsAbs(relToRoot) {
		return "", "", fmt.Errorf("path escapes workspace")
	}
	if err := ensureWorkspacePathInsideRoot(absRoot, abs); err != nil {
		return "", "", err
	}
	return abs, filepath.ToSlash(relToRoot), nil
}

func ensureWorkspacePathInsideRoot(root, target string) error {
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return fmt.Errorf("workspace root unavailable: %w", err)
	}
	realRoot, err = filepath.Abs(realRoot)
	if err != nil {
		return err
	}
	rel, err := filepath.Rel(root, target)
	if err != nil || rel == "." {
		return err
	}
	current := root
	for _, part := range strings.Split(rel, string(os.PathSeparator)) {
		if part == "" || part == "." {
			continue
		}
		current = filepath.Join(current, part)
		info, statErr := os.Lstat(current)
		if statErr != nil {
			if os.IsNotExist(statErr) {
				break
			}
			return statErr
		}
		if info.Mode()&os.ModeSymlink == 0 {
			continue
		}
		resolved, resolveErr := filepath.EvalSymlinks(current)
		if resolveErr != nil {
			return resolveErr
		}
		if !workspacePathInsideBase(realRoot, resolved) {
			return fmt.Errorf("path escapes workspace through symlink")
		}
	}
	if resolvedTarget, resolveErr := filepath.EvalSymlinks(target); resolveErr == nil {
		if !workspacePathInsideBase(realRoot, resolvedTarget) {
			return fmt.Errorf("path escapes workspace through symlink")
		}
	}
	return nil
}

func workspacePathInsideBase(base, target string) bool {
	base, err := filepath.Abs(base)
	if err != nil {
		return false
	}
	target, err = filepath.Abs(target)
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(base, target)
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator)) && !filepath.IsAbs(rel))
}

func webWorkspaceSkipName(name string) bool {
	lower := strings.ToLower(strings.TrimSpace(name))
	return webWorkspaceSkipLowerName(lower)
}

func webWorkspaceSkipLowerName(lower string) bool {
	if lower == "" {
		return true
	}
	if lower == ".git" || lower == ".idea" || lower == ".vscode" || lower == ".trae" || lower == ".alaric" || lower == ".claude" || lower == "node_modules" || lower == "vendor" || lower == "dist" || lower == "build" || lower == "coverage" {
		return true
	}
	if lower == "claude-code-rebuilt" || lower == "codex" || lower == "opencode" {
		return true
	}
	if lower == ".alaric.toml" || strings.HasPrefix(lower, ".alaric.local") || lower == ".alaric.toml" {
		return true
	}
	if lower == ".env" || strings.HasPrefix(lower, ".env.") || strings.HasSuffix(lower, ".env") {
		return true
	}
	blockedExt := map[string]struct{}{
		".exe": {}, ".dll": {}, ".so": {}, ".dylib": {}, ".bin": {}, ".db": {}, ".sqlite": {}, ".sqlite3": {},
		".log": {}, ".key": {}, ".pem": {}, ".p12": {}, ".pfx": {}, ".crt": {}, ".cer": {},
		".zip": {}, ".tar": {}, ".gz": {}, ".tgz": {}, ".rar": {}, ".7z": {},
		".png": {}, ".jpg": {}, ".jpeg": {}, ".gif": {}, ".webp": {}, ".ico": {}, ".pdf": {},
	}
	_, blocked := blockedExt[filepath.Ext(lower)]
	return blocked
}

func webWorkspacePriority(name string) int {
	lower := strings.ToLower(strings.TrimSpace(name))
	switch lower {
	case "internal", "cmd", "docs":
		return 0
	case "go.mod", "go.sum", "readme.md":
		return 1
	}
	if strings.HasPrefix(lower, ".") {
		return 8
	}
	return 5
}

func webWorkspaceSkipRel(rel string) bool {
	rel = strings.Trim(strings.ReplaceAll(rel, "\\", "/"), "/")
	if rel == "" {
		return false
	}
	for _, part := range strings.Split(rel, "/") {
		lower := strings.ToLower(strings.TrimSpace(part))
		if webWorkspaceSkipLowerName(lower) {
			return true
		}
		if webWorkspaceSensitiveLowerName(lower) {
			return true
		}
	}
	return false
}

func webWorkspaceSensitiveRel(rel string) bool {
	rel = strings.Trim(strings.ReplaceAll(rel, "\\", "/"), "/")
	if rel == "" {
		return false
	}
	for _, part := range strings.Split(rel, "/") {
		if webWorkspaceSensitiveLowerName(strings.ToLower(strings.TrimSpace(part))) {
			return true
		}
	}
	return false
}

func webWorkspaceSensitiveLowerName(lower string) bool {
	return lower == ".env" ||
		strings.HasPrefix(lower, ".env.") ||
		strings.HasSuffix(lower, ".env") ||
		strings.Contains(lower, "apikey") ||
		strings.Contains(lower, "api_key") ||
		strings.Contains(lower, "credential") ||
		strings.Contains(lower, "service-account") ||
		strings.Contains(lower, "service_account") ||
		strings.Contains(lower, "secret") ||
		strings.Contains(lower, "token") ||
		strings.Contains(lower, "password") ||
		strings.HasSuffix(lower, ".key") ||
		strings.HasSuffix(lower, ".pem") ||
		strings.HasSuffix(lower, ".pkcs12") ||
		strings.HasSuffix(lower, ".pfx") ||
		strings.HasSuffix(lower, ".p12")
}

func webWorkspaceIsBinary(data []byte) bool {
	if len(data) == 0 {
		return false
	}
	limit := len(data)
	if limit > 4096 {
		limit = 4096
	}
	for _, b := range data[:limit] {
		if b == 0 {
			return true
		}
	}
	return !utf8.Valid(data[:limit])
}

func webWorkspaceContentHash(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func webWorkspaceOpenAllowed(abs, rel string) error {
	info, err := os.Stat(abs)
	if err != nil {
		return err
	}
	if info.IsDir() {
		return fmt.Errorf("directories cannot be opened from Web")
	}
	if webWorkspaceSkipRel(rel) || webWorkspaceSkipName(info.Name()) || info.Size() > webWorkspaceFileSizeLimit {
		return fmt.Errorf("file is blocked from Web open")
	}
	data, err := os.ReadFile(abs) // #nosec G304 -- abs is resolved and constrained by workspace path checks.
	if err != nil {
		return err
	}
	if webWorkspaceIsBinary(data) {
		return fmt.Errorf("binary files cannot be opened from Web")
	}
	return nil
}

func (s *webServer) openWorkspacePath(abs string) (string, error) {
	startEditorCommand := defaultStartEditorCommand
	if s != nil && s.startEditorCommand != nil {
		startEditorCommand = s.startEditorCommand
	}
	editor := strings.TrimSpace(os.Getenv("Z9_EDITOR"))
	if editor != "" {
		parts := strings.Fields(editor)
		if len(parts) == 0 {
			return "", fmt.Errorf("Z9_EDITOR is empty")
		}
		args := append([]string{}, parts[1:]...)
		args = append(args, abs)
		if err := startEditorCommand(parts[0], args...); err != nil {
			return parts[0], err
		}
		return parts[0], nil
	}
	switch runtime.GOOS {
	case "windows":
		if err := startEditorCommand("rundll32.exe", "url.dll,FileProtocolHandler", abs); err != nil {
			return "default", err
		}
		return "default", nil
	case "darwin":
		if err := startEditorCommand("open", abs); err != nil {
			return "open", err
		}
		return "open", nil
	default:
		if err := startEditorCommand("xdg-open", abs); err != nil {
			return "xdg-open", err
		}
		return "xdg-open", nil
	}
}

func webSafeContent(text string) (string, bool) {
	original := text
	text = vault.ScrubSecrets(text)
	return text, text != original
}

func webPreviewLines(text string, limit int) ([]string, bool) {
	if limit <= 0 {
		return []string{}, strings.TrimSpace(text) != ""
	}
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	parts := strings.Split(text, "\n")
	truncated := len(parts) > limit
	if truncated {
		parts = parts[:limit]
	}
	for i := range parts {
		if len([]rune(parts[i])) > 260 {
			parts[i] = truncateForWebEvent(parts[i], 260)
			truncated = true
		}
	}
	return parts, truncated
}

func webGitDiffFor(workingDir, rel, requestedSource string) (string, string, error) {
	if strings.TrimSpace(workingDir) == "" {
		return "", "", fmt.Errorf("working directory unavailable")
	}
	if strings.TrimSpace(rel) == "" {
		return "", "", fmt.Errorf("path is required")
	}
	source := strings.ToLower(strings.TrimSpace(requestedSource))
	if source == "" {
		source = "auto"
	}
	switch source {
	case "auto":
		if diff, _, err := webGitDiffFor(workingDir, rel, "worktree"); err == nil {
			return diff, "worktree", nil
		}
		if diff, _, err := webGitDiffFor(workingDir, rel, "staged"); err == nil {
			return diff, "staged", nil
		}
		if diff, _, err := webGitDiffFor(workingDir, rel, "untracked"); err == nil {
			return diff, "untracked", nil
		}
		return "", "", fmt.Errorf("no diff available")
	case "worktree":
		if diff, err := runGitSummaryCommand(workingDir, "diff", "--no-ext-diff", "--unified=4", "--", rel); err == nil && strings.TrimSpace(diff) != "" {
			return diff, "worktree", nil
		}
		return "", "", fmt.Errorf("no worktree diff available")
	case "staged":
		if diff, err := runGitSummaryCommand(workingDir, "diff", "--cached", "--no-ext-diff", "--unified=4", "--", rel); err == nil && strings.TrimSpace(diff) != "" {
			return diff, "staged", nil
		}
		return "", "", fmt.Errorf("no staged diff available")
	case "untracked":
		status, err := runGitSummaryCommand(workingDir, "status", "--porcelain", "--", rel)
		if err != nil || !strings.HasPrefix(strings.TrimSpace(status), "??") {
			return "", "", fmt.Errorf("no untracked diff available")
		}
		abs := filepath.Join(workingDir, filepath.FromSlash(rel))
		data, readErr := os.ReadFile(abs) // #nosec G304 -- abs is constrained to the requested git untracked file under workingDir.
		if readErr != nil {
			return "", "", readErr
		}
		if int64(len(data)) > webWorkspaceFileSizeLimit || webWorkspaceIsBinary(data) {
			return "", "", fmt.Errorf("untracked file is too large or binary")
		}
		text := strings.ReplaceAll(string(data), "\r\n", "\n")
		var sb strings.Builder
		sb.WriteString("diff --git a/")
		sb.WriteString(rel)
		sb.WriteString(" b/")
		sb.WriteString(rel)
		sb.WriteString("\n--- /dev/null\n+++ b/")
		sb.WriteString(rel)
		sb.WriteString("\n")
		for _, line := range strings.Split(text, "\n") {
			sb.WriteString("+")
			sb.WriteString(line)
			sb.WriteString("\n")
		}
		return sb.String(), "untracked", nil
	default:
		return "", "", fmt.Errorf("invalid diff source")
	}
}

func parseWebGitDiffLines(diff string, limit int) ([]webPermissionDiffLine, bool) {
	lines := []webPermissionDiffLine{}
	truncated := false
	for _, raw := range strings.Split(diff, "\n") {
		line := strings.TrimRight(raw, "\r")
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "diff --git ") || strings.HasPrefix(line, "index ") || strings.HasPrefix(line, "new file mode ") {
			continue
		}
		kind := "context"
		text := line
		switch {
		case strings.HasPrefix(line, "+") && !strings.HasPrefix(line, "+++"):
			kind = "add"
			text = strings.TrimPrefix(line, "+")
		case strings.HasPrefix(line, "-") && !strings.HasPrefix(line, "---"):
			kind = "remove"
			text = strings.TrimPrefix(line, "-")
		case strings.HasPrefix(line, "@@"):
			text = line
		case strings.HasPrefix(line, " "):
			text = strings.TrimPrefix(line, " ")
		}
		if strings.HasPrefix(line, "---") || strings.HasPrefix(line, "+++") {
			text = line
		}
		if len([]rune(text)) > 260 {
			text = truncateForWebEvent(text, 260)
			truncated = true
		}
		if len(lines) >= limit {
			truncated = true
			continue
		}
		lines = append(lines, webPermissionDiffLine{Type: kind, Text: text})
	}
	return lines, truncated
}

func webGitDiffStats(diff string) (int, int) {
	added := 0
	removed := 0
	for _, raw := range strings.Split(diff, "\n") {
		line := strings.TrimRight(raw, "\r")
		switch {
		case strings.HasPrefix(line, "+") && !strings.HasPrefix(line, "+++"):
			added++
		case strings.HasPrefix(line, "-") && !strings.HasPrefix(line, "---"):
			removed++
		}
	}
	return added, removed
}

type webGitDiffSourceResult struct {
	Source webGitDiffSource
	Diff   string
	Err    error
}

func webGitDiffSourcesFor(workingDir, rel string) []webGitDiffSource {
	sources, _ := webGitDiffSourcesForWithResults(workingDir, rel)
	return sources
}

func webGitDiffSourcesForWithResults(workingDir, rel string) ([]webGitDiffSource, map[string]webGitDiffSourceResult) {
	sources := []string{"worktree", "staged", "untracked"}
	out := make([]webGitDiffSource, 0, len(sources))
	results := make(map[string]webGitDiffSourceResult, len(sources))
	for _, source := range sources {
		item := webGitDiffSource{Source: source}
		diff, _, err := webGitDiffFor(workingDir, rel, source)
		if err != nil {
			item.Error = webFriendlyError(err)
			results[source] = webGitDiffSourceResult{Source: item, Err: err}
			out = append(out, item)
			continue
		}
		text, redacted := webSafeContent(diff)
		lines, truncated := parseWebGitDiffLines(text, webWorkspaceDiffLineLimit)
		added, removed := webGitDiffStats(text)
		item.Available = true
		item.Added = added
		item.Removed = removed
		item.Lines = len(lines)
		item.Truncated = truncated
		item.Redacted = redacted
		results[source] = webGitDiffSourceResult{Source: item, Diff: diff}
		out = append(out, item)
	}
	return out, results
}

func webGitDiffForSourceResults(results map[string]webGitDiffSourceResult, requestedSource string) (string, string, error) {
	source := strings.ToLower(strings.TrimSpace(requestedSource))
	if source == "" {
		source = "auto"
	}
	switch source {
	case "auto":
		for _, candidate := range []string{"worktree", "staged", "untracked"} {
			result := results[candidate]
			if result.Err == nil && strings.TrimSpace(result.Diff) != "" {
				return result.Diff, candidate, nil
			}
		}
		return "", "", fmt.Errorf("no diff available")
	case "worktree", "staged", "untracked":
		result, ok := results[source]
		if ok && result.Err == nil && strings.TrimSpace(result.Diff) != "" {
			return result.Diff, source, nil
		}
		if ok && result.Err != nil {
			return "", "", result.Err
		}
		return "", "", fmt.Errorf("no %s diff available", source)
	default:
		return "", "", fmt.Errorf("invalid diff source")
	}
}

func webGitDiffCompareFor(sources []webGitDiffSource) webGitDiffCompare {
	out := webGitDiffCompare{Available: []webGitDiffSource{}}
	parts := []string{}
	for _, source := range sources {
		if !source.Available {
			continue
		}
		out.Available = append(out.Available, source)
		parts = append(parts, fmt.Sprintf("%s +%d/-%d", source.Source, source.Added, source.Removed))
	}
	if len(parts) > 0 {
		out.Summary = strings.Join(parts, " / ")
	}
	return out
}
