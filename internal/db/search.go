package db

import (
	"strings"

	"github.com/alaric-ai/alaric/internal/types"

	_ "modernc.org/sqlite"
)

// SearchResult holds a full-text search result.
type SearchResult struct {
	SessionID string `json:"session_id"`
	MessageID string `json:"message_id"`
	Role      string `json:"role"`
	Content   string `json:"content"`
	Snippet   string `json:"snippet"`
	Source    string `json:"source"`
	Reason    string `json:"reason"`
}

// SearchMessages performs FTS5 full-text search across all messages.
func (db *DB) SearchMessages(query string, limit int) ([]SearchResult, error) {
	if db == nil || db.conn == nil {
		return nil, nil
	}
	if limit <= 0 {
		limit = 10
	}
	// Sanitize query: remove FTS5 special characters
	sanitized := strings.Map(func(r rune) rune {
		if r == '*' || r == '"' || r == '-' || r == '(' || r == ')' || r == ':' {
			return ' '
		}
		return r
	}, query)
	sanitized = strings.TrimSpace(sanitized)
	if sanitized == "" {
		return nil, nil
	}

	rows, err := db.conn.Query(
		`SELECT session_id, message_id, role, content, snippet, source FROM (
			SELECT session_id, message_id, role, content,
				snippet(messages_fts, 1, '<mark>', '</mark>', '...', 40) as snippet,
				'unicode' as source,
				rank
			 FROM messages_fts WHERE messages_fts MATCH ?1
			 UNION ALL
			 SELECT session_id, message_id, role, content,
				snippet(messages_fts_trigram, 1, '<mark>', '</mark>', '...', 40) as snippet,
				'trigram' as source,
				rank
			 FROM messages_fts_trigram WHERE messages_fts_trigram MATCH ?1
		) ORDER BY rank LIMIT ?2`,
		sanitized, limit,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var results []SearchResult
	for rows.Next() {
		var r SearchResult
		if err := rows.Scan(&r.SessionID, &r.MessageID, &r.Role, &r.Content, &r.Snippet, &r.Source); err != nil {
			continue
		}
		r.Reason = searchResultReason(r.Source)
		results = append(results, r)
	}
	return results, nil
}

func searchResultReason(source string) string {
	switch source {
	case "trigram":
		return "CJK trigram content match"
	case "unicode":
		return "unicode full-text content match"
	default:
		return "full-text content match"
	}
}

func extractMessageText(msg *types.Message) string {
	var sb strings.Builder
	for _, p := range msg.Parts {
		if tc, ok := p.(types.TextContent); ok {
			sb.WriteString(tc.Text)
			sb.WriteByte(' ')
		}
		if tc, ok := p.(types.ReasoningContent); ok {
			sb.WriteString(tc.Content)
			sb.WriteByte(' ')
		}
	}
	return sb.String()
}

// SyncToFTS inserts a message into the FTS5 index.
func (db *DB) SyncToFTS(messageID, sessionID, role, content string) {
	if db == nil || db.conn == nil {
		return
	}
	if _, err := db.conn.Exec(
		`INSERT OR REPLACE INTO messages_fts_trigram(rowid, content, session_id, role, message_id)
		 VALUES((SELECT rowid FROM messages_fts_trigram WHERE message_id = ?), ?, ?, ?, ?)`,
		messageID, content, sessionID, role, messageID,
	); err != nil {
		return
	}
	_, _ = db.conn.Exec(
		`INSERT OR REPLACE INTO messages_fts(rowid, content, session_id, role, message_id)
		 VALUES((SELECT rowid FROM messages_fts WHERE message_id = ?), ?, ?, ?, ?)`,
		messageID, content, sessionID, role, messageID,
	)
}
