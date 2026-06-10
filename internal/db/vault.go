package db

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/alaric-ai/alaric/internal/vault"

	_ "modernc.org/sqlite"
)

// ============================================================================
// Vault Entry CRUD
// ============================================================================

func (db *DB) SaveVaultEntry(e *vault.CredentialEntry) error {
	if db == nil || db.conn == nil {
		return fmt.Errorf("database is not connected")
	}
	if e.ID == "" {
		e.ID = NewUUID()
	}
	now := time.Now().Unix()
	e.UpdatedAt = time.Unix(now, 0)
	if e.CreatedAt.IsZero() {
		e.CreatedAt = time.Unix(now, 0)
	}

	_, err := db.conn.Exec(
		`INSERT INTO vault_entries (
			id, provider, env_var_name, scope, source, status,
			description, created_at, updated_at
		 ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT(id) DO UPDATE SET
		   provider=excluded.provider, env_var_name=excluded.env_var_name,
		   scope=excluded.scope, source=excluded.source, status=excluded.status,
		   description=excluded.description, updated_at=excluded.updated_at`,
		e.ID, e.Provider, nullableString(e.EnvVarName),
		string(e.Scope), string(e.Source), string(e.Status),
		nullableString(e.Description), now, now,
	)
	if err != nil {
		return fmt.Errorf("save vault entry failed: %w", err)
	}
	return nil
}

func (db *DB) GetVaultEntry(id string) (*vault.CredentialEntry, error) {
	if db == nil || db.conn == nil {
		return nil, fmt.Errorf("database is not connected")
	}
	row := db.conn.QueryRow(
		`SELECT id, provider, env_var_name, scope, source, status,
		        description, created_at, updated_at
		 FROM vault_entries WHERE id = ?`, id)
	return scanVaultEntry(row)
}

func (db *DB) ListVaultEntries() ([]vault.CredentialEntry, error) {
	if db == nil || db.conn == nil {
		return nil, fmt.Errorf("database is not connected")
	}
	rows, err := db.conn.Query(
		`SELECT id, provider, env_var_name, scope, source, status,
		        description, created_at, updated_at
		 FROM vault_entries ORDER BY provider ASC`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var entries []vault.CredentialEntry
	for rows.Next() {
		e, err := scanVaultEntry(rows)
		if err != nil {
			return nil, err
		}
		entries = append(entries, *e)
	}
	return entries, rows.Err()
}

func (db *DB) ListVaultEntriesByScope(scope vault.CredentialScope) ([]vault.CredentialEntry, error) {
	if db == nil || db.conn == nil {
		return nil, fmt.Errorf("database is not connected")
	}
	rows, err := db.conn.Query(
		`SELECT id, provider, env_var_name, scope, source, status,
		        description, created_at, updated_at
		 FROM vault_entries WHERE scope = ? ORDER BY provider ASC`, string(scope))
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var entries []vault.CredentialEntry
	for rows.Next() {
		e, err := scanVaultEntry(rows)
		if err != nil {
			return nil, err
		}
		entries = append(entries, *e)
	}
	return entries, rows.Err()
}

func (db *DB) DeleteVaultEntry(id string) error {
	if db == nil || db.conn == nil {
		return fmt.Errorf("database is not connected")
	}
	_, err := db.conn.Exec(`DELETE FROM vault_entries WHERE id = ?`, id)
	return err
}

func scanVaultEntry(scanner goalScanner) (*vault.CredentialEntry, error) {
	var e vault.CredentialEntry
	var scope, source, status string
	var envVarName, description sql.NullString
	var createdAt, updatedAt int64

	if err := scanner.Scan(
		&e.ID, &e.Provider, &envVarName,
		&scope, &source, &status,
		&description, &createdAt, &updatedAt,
	); err != nil {
		return nil, err
	}

	if envVarName.Valid {
		e.EnvVarName = envVarName.String
	}
	if description.Valid {
		e.Description = description.String
	}
	e.Scope = vault.CredentialScope(scope)
	e.Source = vault.CredentialSource(source)
	e.Status = vault.CredentialStatus(status)
	e.CreatedAt = time.Unix(createdAt, 0)
	e.UpdatedAt = time.Unix(updatedAt, 0)

	return &e, nil
}
