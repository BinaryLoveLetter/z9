package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	_ "modernc.org/sqlite"
)

// ============================================================================
// SQLite 数据库层 — 会话 + 消息持久化
// 参考: OpenCode internal/db/ (connect.go + sql/)
// ============================================================================

// DB 数据库封装
type DB struct {
	conn    *sql.DB
	eventMu sync.Mutex
}

// Connect 连接数据库并初始化表
func Connect(dataDir string) (*DB, error) {
	if err := os.MkdirAll(dataDir, 0700); err != nil {
		return nil, fmt.Errorf("创建数据目录失败: %w", err)
	}

	dbPath := filepath.Join(dataDir, "alaric.db")
	conn, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("打开数据库失败: %w", err)
	}
	// 性能设置
	conn.Exec("PRAGMA busy_timeout = 5000")
	conn.Exec("PRAGMA journal_mode = WAL")
	conn.Exec("PRAGMA foreign_keys = ON")
	conn.Exec("PRAGMA synchronous = NORMAL")
	conn.Exec("PRAGMA page_size = 4096")
	conn.Exec("PRAGMA cache_size = -8000") // 约 8MB 缓存

	db := &DB{conn: conn}
	if err := db.migrate(); err != nil {
		return nil, fmt.Errorf("数据库迁移失败: %w", err)
	}

	return db, nil
}

// Close 关闭数据库连接
func (db *DB) Close() error {
	return db.conn.Close()
}

// Conn 返回原始连接（供高级操作使用）
func (db *DB) Conn() *sql.DB {
	return db.conn
}
