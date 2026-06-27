package db

import (
	"context"
	"database/sql"
	"os"
	"testing"
)

func TestConnectAndCreateSession(t *testing.T) {
	tmpDir := t.TempDir()
	db, err := Connect(tmpDir)
	if err != nil {
		t.Fatalf("连接失败: %v", err)
	}
	defer db.Close()

	s, err := db.CreateSession(nil, "测试会话", "")
	if err != nil {
		t.Fatalf("创建会话失败: %v", err)
	}
	if s.ID == "" {
		t.Error("ID 不应为空")
	}
	if s.Title != "测试会话" {
		t.Errorf("标题不匹配: %s", s.Title)
	}
}

func TestEnsureColumnRejectsUnsafeMigrationInput(t *testing.T) {
	database, err := Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	if err := database.ensureColumn("goals; DROP TABLE sessions", "safe_column", "TEXT"); err == nil {
		t.Fatalf("expected unsafe table name to be rejected")
	}
	if err := database.ensureColumn("goals", "bad_column; DROP TABLE sessions", "TEXT"); err == nil {
		t.Fatalf("expected unsafe column name to be rejected")
	}
	if err := database.ensureColumn("goals", "safe_column", "TEXT; DROP TABLE sessions"); err == nil {
		t.Fatalf("expected unsafe definition to be rejected")
	}
}

func TestDataDirCreation(t *testing.T) {
	baseDir := t.TempDir()
	dataDir := baseDir + "/.alaric/data"

	db, err := Connect(dataDir)
	if err != nil {
		t.Fatalf("应自动创建数据目录: %v", err)
	}
	defer db.Close()

	// 检查目录存在
	if _, err := os.Stat(dataDir); os.IsNotExist(err) {
		t.Error("数据目录未创建")
	}
}

func TestDBClose(t *testing.T) {
	tmpDir := t.TempDir()
	db, _ := Connect(tmpDir)

	err := db.Close()
	if err != nil {
		t.Errorf("关闭失败: %v", err)
	}
}

func TestConnectConfiguresSQLiteConnectionPragmas(t *testing.T) {
	database, err := Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	database.Conn().SetMaxOpenConns(2)
	ctx := context.Background()
	conn1, err := database.Conn().Conn(ctx)
	if err != nil {
		t.Fatalf("open first pooled connection: %v", err)
	}
	defer conn1.Close()
	conn2, err := database.Conn().Conn(ctx)
	if err != nil {
		t.Fatalf("open second pooled connection: %v", err)
	}
	defer conn2.Close()

	for i, conn := range []*sql.Conn{conn1, conn2} {
		var timeoutMs int
		if err := conn.QueryRowContext(ctx, "PRAGMA busy_timeout").Scan(&timeoutMs); err != nil {
			t.Fatalf("read busy_timeout on pooled connection %d: %v", i+1, err)
		}
		if timeoutMs < 5000 {
			t.Fatalf("busy_timeout on pooled connection %d = %d, want at least 5000", i+1, timeoutMs)
		}

		var foreignKeys int
		if err := conn.QueryRowContext(ctx, "PRAGMA foreign_keys").Scan(&foreignKeys); err != nil {
			t.Fatalf("read foreign_keys on pooled connection %d: %v", i+1, err)
		}
		if foreignKeys != 1 {
			t.Fatalf("foreign_keys on pooled connection %d = %d, want 1", i+1, foreignKeys)
		}
	}
}
