package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

// SQLiteStore implements Store using an embedded SQLite database.
type SQLiteStore struct {
	db *sql.DB
}

var _ Store = (*SQLiteStore)(nil)

// DefaultDBPath returns the standard SQLite database path per ADR 0006.
func DefaultDBPath() (string, error) {
	if os.Geteuid() == 0 {
		return "/var/lib/silo/silo.db", nil
	}
	if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
		return filepath.Join(xdg, "silo", "silo.db"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}
	return filepath.Join(home, ".local", "share", "silo", "silo.db"), nil
}

// NewSQLiteStore opens or creates a SQLite database at dbPath and applies migrations.
func NewSQLiteStore(dbPath string) (*SQLiteStore, error) {
	if dbPath == "" {
		return nil, errors.New("dbPath cannot be empty")
	}
	if dbPath != ":memory:" {
		if err := os.MkdirAll(filepath.Dir(dbPath), 0o750); err != nil {
			return nil, fmt.Errorf("create db directory: %w", err)
		}
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite db: %w", err)
	}
	db.SetMaxOpenConns(1)

	if err := configurePragmas(db); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := migrate(db); err != nil {
		_ = db.Close()
		return nil, err
	}

	return &SQLiteStore{db: db}, nil
}

func configurePragmas(db *sql.DB) error {
	pragmas := []string{
		"PRAGMA journal_mode=WAL;",
		"PRAGMA foreign_keys=ON;",
		"PRAGMA busy_timeout=5000;",
	}
	for _, p := range pragmas {
		if _, err := db.Exec(p); err != nil {
			return fmt.Errorf("apply pragma %q: %w", p, err)
		}
	}
	return nil
}

func migrate(db *sql.DB) error {
	schema := `
CREATE TABLE IF NOT EXISTS environments (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL UNIQUE,
	status TEXT NOT NULL,
	config TEXT NOT NULL,
	created_at DATETIME NOT NULL,
	updated_at DATETIME NOT NULL
);

CREATE TABLE IF NOT EXISTS audit_logs (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	env_id TEXT NOT NULL,
	event_type TEXT NOT NULL,
	details TEXT NOT NULL,
	timestamp DATETIME NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_audit_logs_env_id_ts ON audit_logs (env_id, timestamp DESC, id DESC);
`
	if _, err := db.Exec(schema); err != nil {
		return fmt.Errorf("migrate sqlite schema: %w", err)
	}
	return nil
}

// SaveEnvironment inserts or updates an environment record.
func (s *SQLiteStore) SaveEnvironment(ctx context.Context, env *EnvironmentRecord) error {
	if env == nil {
		return errors.New("environment record cannot be nil")
	}
	if env.ID == "" || env.Name == "" {
		return errors.New("environment ID and name cannot be empty")
	}
	now := time.Now().UTC()
	if env.CreatedAt.IsZero() {
		env.CreatedAt = now
	}
	if env.UpdatedAt.IsZero() {
		env.UpdatedAt = now
	}

	const q = `
INSERT INTO environments (id, name, status, config, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?)
ON CONFLICT(id) DO UPDATE SET
	name = excluded.name,
	status = excluded.status,
	config = excluded.config,
	updated_at = excluded.updated_at;
`
	_, err := s.db.ExecContext(ctx, q, env.ID, env.Name, env.Status, env.Config, env.CreatedAt.UTC(), env.UpdatedAt.UTC())
	if err != nil {
		return fmt.Errorf("save environment %q: %w", env.ID, err)
	}
	return nil
}

// GetEnvironment retrieves an environment by ID.
func (s *SQLiteStore) GetEnvironment(ctx context.Context, id string) (*EnvironmentRecord, error) {
	return s.queryOneEnvironment(ctx, "SELECT id, name, status, config, created_at, updated_at FROM environments WHERE id = ?", id)
}

// GetEnvironmentByName retrieves an environment by its unique name.
func (s *SQLiteStore) GetEnvironmentByName(ctx context.Context, name string) (*EnvironmentRecord, error) {
	return s.queryOneEnvironment(ctx, "SELECT id, name, status, config, created_at, updated_at FROM environments WHERE name = ?", name)
}

func (s *SQLiteStore) queryOneEnvironment(ctx context.Context, query, arg string) (*EnvironmentRecord, error) {
	var rec EnvironmentRecord
	row := s.db.QueryRowContext(ctx, query, arg)
	if err := row.Scan(&rec.ID, &rec.Name, &rec.Status, &rec.Config, &rec.CreatedAt, &rec.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("query environment: %w", err)
	}
	return &rec, nil
}

// ListEnvironments returns all persisted environments ordered by creation time descending.
func (s *SQLiteStore) ListEnvironments(ctx context.Context) ([]*EnvironmentRecord, error) {
	const q = `SELECT id, name, status, config, created_at, updated_at FROM environments ORDER BY created_at DESC`
	rows, err := s.db.QueryContext(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("list environments: %w", err)
	}
	defer rows.Close()

	var result []*EnvironmentRecord
	for rows.Next() {
		var rec EnvironmentRecord
		if err := rows.Scan(&rec.ID, &rec.Name, &rec.Status, &rec.Config, &rec.CreatedAt, &rec.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan environment: %w", err)
		}
		result = append(result, &rec)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate environments: %w", err)
	}
	return result, nil
}

// UpdateEnvironmentStatus updates the status and updated_at timestamp of an environment.
func (s *SQLiteStore) UpdateEnvironmentStatus(ctx context.Context, id string, status string) error {
	const q = `UPDATE environments SET status = ?, updated_at = ? WHERE id = ?`
	res, err := s.db.ExecContext(ctx, q, status, time.Now().UTC(), id)
	if err != nil {
		return fmt.Errorf("update environment status %q: %w", id, err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("check rows affected: %w", err)
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteEnvironment removes an environment record by ID.
func (s *SQLiteStore) DeleteEnvironment(ctx context.Context, id string) error {
	const q = `DELETE FROM environments WHERE id = ?`
	res, err := s.db.ExecContext(ctx, q, id)
	if err != nil {
		return fmt.Errorf("delete environment %q: %w", id, err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("check rows affected: %w", err)
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// RecordAuditLog appends an audit log entry and populates its generated ID.
func (s *SQLiteStore) RecordAuditLog(ctx context.Context, entry *AuditLogEntry) error {
	if entry == nil {
		return errors.New("audit log entry cannot be nil")
	}
	if entry.EventType == "" {
		return errors.New("audit log event_type cannot be empty")
	}
	if entry.Timestamp.IsZero() {
		entry.Timestamp = time.Now().UTC()
	}

	const q = `INSERT INTO audit_logs (env_id, event_type, details, timestamp) VALUES (?, ?, ?, ?)`
	res, err := s.db.ExecContext(ctx, q, entry.EnvID, entry.EventType, entry.Details, entry.Timestamp.UTC())
	if err != nil {
		return fmt.Errorf("record audit log: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("retrieve audit log id: %w", err)
	}
	entry.ID = id
	return nil
}

// ListAuditLogs returns recent audit log entries, optionally filtered by envID.
func (s *SQLiteStore) ListAuditLogs(ctx context.Context, envID string, limit int) ([]*AuditLogEntry, error) {
	if limit <= 0 {
		limit = 50
	}

	var rows *sql.Rows
	var err error
	if envID != "" {
		rows, err = s.db.QueryContext(ctx,
			`SELECT id, env_id, event_type, details, timestamp FROM audit_logs WHERE env_id = ? ORDER BY timestamp DESC, id DESC LIMIT ?`,
			envID, limit)
	} else {
		rows, err = s.db.QueryContext(ctx,
			`SELECT id, env_id, event_type, details, timestamp FROM audit_logs ORDER BY timestamp DESC, id DESC LIMIT ?`,
			limit)
	}
	if err != nil {
		return nil, fmt.Errorf("list audit logs: %w", err)
	}
	defer rows.Close()

	var logs []*AuditLogEntry
	for rows.Next() {
		var entry AuditLogEntry
		if err := rows.Scan(&entry.ID, &entry.EnvID, &entry.EventType, &entry.Details, &entry.Timestamp); err != nil {
			return nil, fmt.Errorf("scan audit log: %w", err)
		}
		logs = append(logs, &entry)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate audit logs: %w", err)
	}
	return logs, nil
}

// Close closes the underlying SQLite database connection.
func (s *SQLiteStore) Close() error {
	if s.db == nil {
		return nil
	}
	return s.db.Close()
}
