package db

import (
	"database/sql"
	"fmt"
	"net/url"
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
	conn, err := sql.Open("sqlite", sqliteDSN(dbPath))
	if err != nil {
		return nil, fmt.Errorf("打开数据库失败: %w", err)
	}
	// 数据库级设置。连接级 PRAGMA 通过 DSN _pragma 配置，确保连接池新连接也会继承。
	pragmas := []string{
		"PRAGMA journal_mode = WAL",
		"PRAGMA page_size = 4096",
	}
	for _, pragma := range pragmas {
		if _, err := conn.Exec(pragma); err != nil {
			_ = conn.Close()
			return nil, fmt.Errorf("apply sqlite pragma %q: %w", pragma, err)
		}
	}

	db := &DB{conn: conn}
	if err := db.migrate(); err != nil {
		return nil, fmt.Errorf("数据库迁移失败: %w", err)
	}

	return db, nil
}

func sqliteDSN(dbPath string) string {
	values := url.Values{}
	for _, pragma := range sqliteConnectionPragmas() {
		values.Add("_pragma", pragma)
	}
	return dbPath + "?" + values.Encode()
}

func sqliteConnectionPragmas() []string {
	return []string{
		"busy_timeout=5000",
		"foreign_keys=ON",
		"synchronous=NORMAL",
		"cache_size=-8000", // 约 8MB 缓存
	}
}

// Close 关闭数据库连接
func (db *DB) Close() error {
	return db.conn.Close()
}

// Conn 返回原始连接（供高级操作使用）
func (db *DB) Conn() *sql.DB {
	return db.conn
}
