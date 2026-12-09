// Package store provides SQLite-backed local persistence for environments and audit logs.
package store

import (
	"context"
	"errors"
	"time"
)

// Environment lifecycle status constants.
const (
	StatusRunning = "running"
	StatusPaused  = "paused"
	StatusStopped = "stopped"
)

// ErrNotFound is returned when a requested environment record does not exist.
var ErrNotFound = errors.New("environment not found")

// EnvironmentRecord represents a persisted environment entry.
type EnvironmentRecord struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Status    string    `json:"status"` // "running", "paused", "stopped"
	Config    string    `json:"config"` // JSON serialized configuration
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// AuditLogEntry records events occurring across environments.
type AuditLogEntry struct {
	ID        int64     `json:"id"`
	EnvID     string    `json:"env_id"`
	EventType string    `json:"event_type"`
	Details   string    `json:"details"`
	Timestamp time.Time `json:"timestamp"`
}

// Store defines persistence operations.
type Store interface {
	SaveEnvironment(ctx context.Context, env *EnvironmentRecord) error
	GetEnvironment(ctx context.Context, id string) (*EnvironmentRecord, error)
	GetEnvironmentByName(ctx context.Context, name string) (*EnvironmentRecord, error)
	ListEnvironments(ctx context.Context) ([]*EnvironmentRecord, error)
	UpdateEnvironmentStatus(ctx context.Context, id string, status string) error
	DeleteEnvironment(ctx context.Context, id string) error
	RecordAuditLog(ctx context.Context, entry *AuditLogEntry) error
	ListAuditLogs(ctx context.Context, envID string, limit int) ([]*AuditLogEntry, error)
	Close() error
}
