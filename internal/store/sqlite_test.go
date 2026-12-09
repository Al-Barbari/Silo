package store_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/Al-Barbari/silo/internal/store"
)

func newTestStore(t *testing.T) *store.SQLiteStore {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "silo-test.db")
	s, err := store.NewSQLiteStore(dbPath)
	if err != nil {
		t.Fatalf("NewSQLiteStore failed: %v", err)
	}
	t.Cleanup(func() {
		_ = s.Close()
	})
	return s
}

func TestSQLiteStore_EnvironmentCRUD(t *testing.T) {
	ctx := context.Background()
	s := newTestStore(t)

	now := time.Now().UTC().Truncate(time.Second)
	env := &store.EnvironmentRecord{
		ID:        "env-001",
		Name:      "task-worker",
		Status:    store.StatusRunning,
		Config:    `{"cpu_limit":"2","ram_limit":"1G"}`,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.SaveEnvironment(ctx, env); err != nil {
		t.Fatalf("SaveEnvironment failed: %v", err)
	}

	got, err := s.GetEnvironment(ctx, "env-001")
	if err != nil {
		t.Fatalf("GetEnvironment failed: %v", err)
	}
	if got.ID != env.ID || got.Name != env.Name || got.Status != store.StatusRunning || got.Config != env.Config {
		t.Fatalf("unexpected environment record: %+v", got)
	}

	byName, err := s.GetEnvironmentByName(ctx, "task-worker")
	if err != nil {
		t.Fatalf("GetEnvironmentByName failed: %v", err)
	}
	if byName.ID != env.ID {
		t.Fatalf("expected ID %q, got %q", env.ID, byName.ID)
	}

	// Update status
	if err := s.UpdateEnvironmentStatus(ctx, "env-001", store.StatusPaused); err != nil {
		t.Fatalf("UpdateEnvironmentStatus failed: %v", err)
	}
	updated, err := s.GetEnvironment(ctx, "env-001")
	if err != nil {
		t.Fatalf("GetEnvironment after update failed: %v", err)
	}
	if updated.Status != store.StatusPaused {
		t.Fatalf("expected status %q, got %q", store.StatusPaused, updated.Status)
	}

	// List
	env2 := &store.EnvironmentRecord{
		ID:        "env-002",
		Name:      "claude-worker",
		Status:    store.StatusStopped,
		Config:    `{}`,
		CreatedAt: now.Add(time.Second),
		UpdatedAt: now.Add(time.Second),
	}
	if err := s.SaveEnvironment(ctx, env2); err != nil {
		t.Fatalf("SaveEnvironment env2 failed: %v", err)
	}

	list, err := s.ListEnvironments(ctx)
	if err != nil {
		t.Fatalf("ListEnvironments failed: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("expected 2 environments, got %d", len(list))
	}

	// Delete
	if err := s.DeleteEnvironment(ctx, "env-001"); err != nil {
		t.Fatalf("DeleteEnvironment failed: %v", err)
	}
	_, err = s.GetEnvironment(ctx, "env-001")
	if !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
}

func TestSQLiteStore_NotFoundErrors(t *testing.T) {
	ctx := context.Background()
	s := newTestStore(t)

	if _, err := s.GetEnvironment(ctx, "missing"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
	if _, err := s.GetEnvironmentByName(ctx, "missing"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
	if err := s.UpdateEnvironmentStatus(ctx, "missing", store.StatusStopped); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
	if err := s.DeleteEnvironment(ctx, "missing"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestSQLiteStore_AuditLogs(t *testing.T) {
	ctx := context.Background()
	s := newTestStore(t)

	now := time.Now().UTC().Truncate(time.Second)
	entries := []*store.AuditLogEntry{
		{EnvID: "env-001", EventType: "created", Details: "created workspace", Timestamp: now},
		{EnvID: "env-001", EventType: "exec", Details: "npm test (exit 0)", Timestamp: now.Add(time.Second)},
		{EnvID: "env-002", EventType: "created", Details: "other env", Timestamp: now.Add(2 * time.Second)},
	}
	for _, e := range entries {
		if err := s.RecordAuditLog(ctx, e); err != nil {
			t.Fatalf("RecordAuditLog failed: %v", err)
		}
		if e.ID == 0 {
			t.Fatal("expected RecordAuditLog to populate entry ID")
		}
	}

	logs, err := s.ListAuditLogs(ctx, "env-001", 10)
	if err != nil {
		t.Fatalf("ListAuditLogs failed: %v", err)
	}
	if len(logs) != 2 {
		t.Fatalf("expected 2 logs for env-001, got %d", len(logs))
	}
	if logs[0].EventType != "exec" {
		t.Fatalf("expected newest log first ('exec'), got %q", logs[0].EventType)
	}

	limited, err := s.ListAuditLogs(ctx, "", 2)
	if err != nil {
		t.Fatalf("ListAuditLogs all failed: %v", err)
	}
	if len(limited) != 2 {
		t.Fatalf("expected 2 logs with limit 2, got %d", len(limited))
	}
}

func TestSQLiteStore_Validation(t *testing.T) {
	ctx := context.Background()
	if _, err := store.NewSQLiteStore(""); err == nil {
		t.Fatal("expected error for empty dbPath")
	}

	s := newTestStore(t)
	if err := s.SaveEnvironment(ctx, &store.EnvironmentRecord{ID: "", Name: "a"}); err == nil {
		t.Fatal("expected error for empty environment ID")
	}
	if err := s.SaveEnvironment(ctx, &store.EnvironmentRecord{ID: "1", Name: ""}); err == nil {
		t.Fatal("expected error for empty environment Name")
	}
	if err := s.RecordAuditLog(ctx, &store.AuditLogEntry{EnvID: "1", EventType: ""}); err == nil {
		t.Fatal("expected error for empty audit log EventType")
	}
}
