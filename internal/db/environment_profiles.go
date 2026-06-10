package db

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/alaric-ai/alaric/internal/types"

	_ "modernc.org/sqlite"
)

// ============================================================================
// Environment Profile CRUD
// ============================================================================

// SaveEnvironmentProfile 创建或更新环境配置
func (db *DB) SaveEnvironmentProfile(p *types.EnvironmentProfile) error {
	if db == nil || db.conn == nil {
		return fmt.Errorf("database is not connected")
	}
	if p.ID == "" {
		p.ID = NewUUID()
	}
	now := time.Now().Unix()
	p.UpdatedAt = time.Unix(now, 0)
	if p.CreatedAt.IsZero() {
		p.CreatedAt = time.Unix(now, 0)
	}

	readableJSON, _ := json.Marshal(p.ReadablePaths)
	writableJSON, _ := json.Marshal(p.WritablePaths)
	deniedJSON, _ := json.Marshal(p.DeniedPaths)
	allowedCmdJSON, _ := json.Marshal(p.AllowedCommands)
	deniedCmdJSON, _ := json.Marshal(p.DeniedCommands)
	pkgMgrJSON, _ := json.Marshal(p.PackageManagers)
	commandsJSON, _ := json.Marshal(p.Commands)

	activeInt := int64(0)
	if p.IsActive {
		activeInt = 1
	}

	_, err := db.conn.Exec(
		`INSERT INTO environment_profiles (
			id, name, description, working_dir, sandbox_level, network_allowed,
			readable_paths, writable_paths, denied_paths, allowed_commands,
			denied_commands, max_file_size, timeout, package_managers,
			commands, is_active, created_at, updated_at
		 ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT(id) DO UPDATE SET
		   name=excluded.name, description=excluded.description,
		   working_dir=excluded.working_dir, sandbox_level=excluded.sandbox_level,
		   network_allowed=excluded.network_allowed,
		   readable_paths=excluded.readable_paths, writable_paths=excluded.writable_paths,
		   denied_paths=excluded.denied_paths, allowed_commands=excluded.allowed_commands,
		   denied_commands=excluded.denied_commands, max_file_size=excluded.max_file_size,
		   timeout=excluded.timeout, package_managers=excluded.package_managers,
		   commands=excluded.commands,
		   is_active=excluded.is_active, updated_at=excluded.updated_at`,
		p.ID, p.Name, nullableString(p.Description), p.WorkingDir,
		string(p.SandboxLevel), boolToInt(p.NetworkAllowed),
		string(readableJSON), string(writableJSON), string(deniedJSON),
		string(allowedCmdJSON), string(deniedCmdJSON),
		p.MaxFileSize, p.Timeout, string(pkgMgrJSON), string(commandsJSON),
		activeInt, now, now,
	)
	if err != nil {
		return fmt.Errorf("save environment profile failed: %w", err)
	}
	return nil
}

// GetEnvironmentProfile 按 ID 获取环境配置
func (db *DB) GetEnvironmentProfile(id string) (*types.EnvironmentProfile, error) {
	row := db.conn.QueryRow(
		`SELECT id, name, description, working_dir, sandbox_level, network_allowed,
		        readable_paths, writable_paths, denied_paths, allowed_commands,
		        denied_commands, max_file_size, timeout, package_managers, commands,
		        is_active, created_at, updated_at
		 FROM environment_profiles WHERE id = ?`, id)
	return scanEnvironmentProfile(row)
}

// ListEnvironmentProfiles 列出所有环境配置
func (db *DB) ListEnvironmentProfiles() ([]types.EnvironmentProfile, error) {
	rows, err := db.conn.Query(
		`SELECT id, name, description, working_dir, sandbox_level, network_allowed,
		        readable_paths, writable_paths, denied_paths, allowed_commands,
		        denied_commands, max_file_size, timeout, package_managers, commands,
		        is_active, created_at, updated_at
		 FROM environment_profiles ORDER BY created_at ASC`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var profiles []types.EnvironmentProfile
	for rows.Next() {
		p, err := scanEnvironmentProfile(rows)
		if err != nil {
			return nil, err
		}
		profiles = append(profiles, *p)
	}
	return profiles, rows.Err()
}

// GetActiveEnvironmentProfile 获取当前激活的环境配置
func (db *DB) GetActiveEnvironmentProfile() (*types.EnvironmentProfile, error) {
	row := db.conn.QueryRow(
		`SELECT id, name, description, working_dir, sandbox_level, network_allowed,
		        readable_paths, writable_paths, denied_paths, allowed_commands,
		        denied_commands, max_file_size, timeout, package_managers, commands,
		        is_active, created_at, updated_at
		 FROM environment_profiles WHERE is_active = 1 LIMIT 1`)
	return scanEnvironmentProfile(row)
}

// ActivateEnvironmentProfile 激活指定 profile（取消其他激活）
func (db *DB) ActivateEnvironmentProfile(id string) error {
	tx, err := db.conn.Begin()
	if err != nil {
		return err
	}
	now := time.Now().Unix()
	if _, err := tx.Exec(`UPDATE environment_profiles SET is_active = 0, updated_at = ?`, now); err != nil {
		_ = tx.Rollback()
		return err
	}
	if _, err := tx.Exec(`UPDATE environment_profiles SET is_active = 1, updated_at = ? WHERE id = ?`, now, id); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

// DeleteEnvironmentProfile 删除环境配置
func (db *DB) DeleteEnvironmentProfile(id string) error {
	_, err := db.conn.Exec(`DELETE FROM environment_profiles WHERE id = ?`, id)
	return err
}

func scanEnvironmentProfile(scanner goalScanner) (*types.EnvironmentProfile, error) {
	var p types.EnvironmentProfile
	var sandboxLevel string
	var networkAllowed int64
	var description sql.NullString
	var readableJSON, writableJSON, deniedJSON string
	var allowedCmdJSON, deniedCmdJSON string
	var pkgMgrJSON string
	var commandsJSON string
	var isActive int64
	var createdAt, updatedAt int64

	if err := scanner.Scan(
		&p.ID, &p.Name, &description, &p.WorkingDir,
		&sandboxLevel, &networkAllowed,
		&readableJSON, &writableJSON, &deniedJSON,
		&allowedCmdJSON, &deniedCmdJSON,
		&p.MaxFileSize, &p.Timeout, &pkgMgrJSON, &commandsJSON,
		&isActive, &createdAt, &updatedAt,
	); err != nil {
		return nil, err
	}

	if description.Valid {
		p.Description = description.String
	}
	p.SandboxLevel = types.SandboxLevel(sandboxLevel)
	p.NetworkAllowed = networkAllowed == 1
	p.IsActive = isActive == 1
	p.CreatedAt = time.Unix(createdAt, 0)
	p.UpdatedAt = time.Unix(updatedAt, 0)

	if err := json.Unmarshal([]byte(readableJSON), &p.ReadablePaths); err != nil {
		return nil, fmt.Errorf("parse readable paths: %w", err)
	}
	if err := json.Unmarshal([]byte(writableJSON), &p.WritablePaths); err != nil {
		return nil, fmt.Errorf("parse writable paths: %w", err)
	}
	if err := json.Unmarshal([]byte(deniedJSON), &p.DeniedPaths); err != nil {
		return nil, fmt.Errorf("parse denied paths: %w", err)
	}
	if err := json.Unmarshal([]byte(allowedCmdJSON), &p.AllowedCommands); err != nil {
		return nil, fmt.Errorf("parse allowed commands: %w", err)
	}
	if err := json.Unmarshal([]byte(deniedCmdJSON), &p.DeniedCommands); err != nil {
		return nil, fmt.Errorf("parse denied commands: %w", err)
	}
	if err := json.Unmarshal([]byte(pkgMgrJSON), &p.PackageManagers); err != nil {
		return nil, fmt.Errorf("parse package managers: %w", err)
	}
	if err := json.Unmarshal([]byte(commandsJSON), &p.Commands); err != nil {
		return nil, fmt.Errorf("parse environment commands: %w", err)
	}

	return &p, nil
}

func boolToInt(b bool) int64 {
	if b {
		return 1
	}
	return 0
}
