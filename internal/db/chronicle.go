package db

import (
	"encoding/json"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

// encodeField serializes complex fields for SQLite storage.
func encodeField(v any) string {
	switch val := v.(type) {
	case string:
		return val
	case []byte:
		return string(val)
	default:
		data, _ := json.Marshal(v)
		return "\x00json:" + string(data)
	}
}

// decodeField deserializes a field from SQLite storage.
func decodeField(s string) any {
	if strings.HasPrefix(s, "\x00json:") {
		var v any
		if err := json.Unmarshal([]byte(s[6:]), &v); err == nil {
			return v
		}
	}
	return s
}

// WriteChronicle stores a structured memory entry.
func (db *DB) WriteChronicle(content, category, sourceSession string, importance int) error {
	if db == nil || db.conn == nil {
		return nil
	}
	_, err := db.conn.Exec(
		`INSERT INTO chronicle (content, category, source_session, importance, created_at) VALUES (?,?,?,?,?)`,
		content, category, sourceSession, importance, time.Now().Unix(),
	)
	return err
}

// GetChronicle returns chronicle entries.
func (db *DB) GetChronicle(category string, limit int) ([]map[string]any, error) {
	if db == nil || db.conn == nil {
		return nil, nil
	}
	if limit <= 0 {
		limit = 20
	}
	rows, err := db.conn.Query(
		`SELECT id, content, category, source_session, importance, verified, created_at
		 FROM chronicle WHERE (? = '' OR category = ?) ORDER BY importance DESC, created_at DESC LIMIT ?`,
		category, category, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var results []map[string]any
	for rows.Next() {
		var id int64
		var c, cat, ss string
		var imp int
		var v bool
		var ca int64
		rows.Scan(&id, &c, &cat, &ss, &imp, &v, &ca)
		results = append(results, map[string]any{"id": id, "content": c, "category": cat, "source_session": ss, "importance": imp, "verified": v, "created_at": ca})
	}
	return results, nil
}
