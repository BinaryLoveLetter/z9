package db

import (
	"database/sql"
	"fmt"
	"sync/atomic"
	"time"

	_ "modernc.org/sqlite"
)

// executeWrite wraps a write query with retry + jitter + WAL checkpoint.
var writeCount atomic.Int64

func (db *DB) executeWrite(query string, args ...any) (sql.Result, error) {
	if db == nil || db.conn == nil {
		return nil, fmt.Errorf("database not connected")
	}
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Duration(20+attempt*30) * time.Millisecond)
		}
		result, err := db.conn.Exec(query, args...)
		if err == nil {
			count := writeCount.Add(1)
			if count%50 == 0 {
				_, _ = db.conn.Exec("PRAGMA wal_checkpoint(PASSIVE)")
			}
			return result, nil
		}
		lastErr = err
	}
	return nil, lastErr
}
