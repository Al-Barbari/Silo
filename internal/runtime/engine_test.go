package runtime_test

import (
	"bytes"
	"context"
	"io"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Al-Barbari/silo/internal/runtime"
	"github.com/Al-Barbari/silo/internal/store"
)

type mockRunner struct {
	lastBin  string
	lastArgs []string
	output   string
}

func (m *mockRunner) Run(_ context.Context, name string, args []string, _ io.Reader, stdout, _ io.Writer) error {
	m.lastBin = name
	m.lastArgs = append([]string{}, args...)
	_, _ = io.WriteString(stdout, m.output)
	return nil
}

func TestSiloEngine_Lifecycle(t *testing.T) {
	ctx := context.Background()
	dataDir := t.TempDir()
	st, err := store.NewSQLiteStore(filepath.Join(dataDir, "silo.db"))
	if err != nil {
		t.Fatalf("NewSQLiteStore: %v", err)
	}
	defer st.Close()

	var stdout, stderr bytes.Buffer
	runner := &mockRunner{output: "hello from sandbox\n"}
	eng := runtime.NewSiloEngine(st, dataDir)
	eng.Runner = runner
	eng.Stdout = &stdout
	eng.Stderr = &stderr

	wsDir := t.TempDir()
	cfg := &runtime.EnvironmentConfig{
		Name:      "test-agent",
		Workspace: wsDir,
		CPULimit:  "2",
		RAMLimit:  "1G",
		PIDsLimit: 256,
		Ephemeral: true,
		Writable:  true,
		EnvVars:   map[string]string{"FOO": "bar"},
	}

	if err := eng.Create(ctx, cfg); err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if cfg.ID == "" {
		t.Fatal("expected Create to generate environment ID")
	}

	if err := eng.Exec(ctx, "test-agent", []string{"echo", "hi"}); err != nil {
		t.Fatalf("Exec failed: %v", err)
	}
	if runner.lastBin != "bwrap" {
		t.Fatalf("expected bwrap binary, got %q", runner.lastBin)
	}
	if !strings.Contains(stdout.String(), "hello from sandbox") {
		t.Fatalf("expected stdout output, got %q", stdout.String())
	}

	logs, err := eng.Logs(ctx, "test-agent", 10)
	if err != nil {
		t.Fatalf("Logs failed: %v", err)
	}
	if !strings.Contains(logs, "hello from sandbox") {
		t.Fatalf("expected captured logs, got %q", logs)
	}

	if err := eng.Pause(ctx, "test-agent"); err != nil {
		t.Fatalf("Pause failed: %v", err)
	}
	if err := eng.Exec(ctx, "test-agent", []string{"echo"}); err == nil {
		t.Fatal("expected Exec to fail when environment is paused")
	}
	if err := eng.Resume(ctx, "test-agent"); err != nil {
		t.Fatalf("Resume failed: %v", err)
	}

	if err := eng.UpdateQuota(ctx, "test-agent", "4", "2G", 512); err != nil {
		t.Fatalf("UpdateQuota failed: %v", err)
	}
	insp, err := eng.Inspect(ctx, "test-agent")
	if err != nil {
		t.Fatalf("Inspect failed: %v", err)
	}
	if insp.Config.CPULimit != "4" || insp.Config.RAMLimit != "2G" || insp.Config.PIDsLimit != 512 {
		t.Fatalf("unexpected updated config: %+v", insp.Config)
	}

	if err := eng.Destroy(ctx, "test-agent"); err != nil {
		t.Fatalf("Destroy failed: %v", err)
	}
}
