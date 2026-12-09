package integration_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Al-Barbari/silo/internal/cli"
	"github.com/Al-Barbari/silo/internal/runtime"
	"github.com/Al-Barbari/silo/internal/store"
)

type fakeRunner struct{}

func (fakeRunner) Run(_ context.Context, _ string, _ []string, _ io.Reader, stdout, _ io.Writer) error {
	_, _ = io.WriteString(stdout, "executed ok\n")
	return nil
}

func runCLI(t *testing.T, deps *cli.Deps, args ...string) (string, error) {
	t.Helper()
	var out, errOut bytes.Buffer
	deps.Out = &out
	deps.ErrOut = &errOut
	if deps.Engine != nil {
		deps.Engine.Stdout = &out
		deps.Engine.Stderr = &errOut
	}
	cmd := cli.NewRootCmd(deps)
	cmd.SetArgs(args)
	err := cmd.Execute()
	return out.String(), err
}

func TestCLIVersion(t *testing.T) {
	if cli.Version == "" {
		t.Fatal("Expected CLI Version to be defined, got empty string")
	}
	if cli.AppName != "silo" {
		t.Fatalf("Expected AppName to be 'silo', got %q", cli.AppName)
	}

	out, err := runCLI(t, &cli.Deps{}, "version", "--json")
	if err != nil {
		t.Fatalf("version --json failed: %v", err)
	}
	var res map[string]string
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("unmarshal version json: %v", err)
	}
	if res["app"] != "silo" {
		t.Fatalf("unexpected app in version json: %+v", res)
	}
}

func TestCLI_TemplateAndLifecycle(t *testing.T) {
	dataDir := t.TempDir()
	st, err := store.NewSQLiteStore(filepath.Join(dataDir, "silo.db"))
	if err != nil {
		t.Fatalf("NewSQLiteStore: %v", err)
	}
	defer st.Close()

	eng := runtime.NewSiloEngine(st, dataDir)
	eng.Runner = fakeRunner{}
	deps := &cli.Deps{Store: st, Engine: eng, DataDir: dataDir}

	// Template list
	out, err := runCLI(t, deps, "template", "list")
	if err != nil || !strings.Contains(out, "claude-code") {
		t.Fatalf("template list failed: err=%v out=%s", err, out)
	}

	// Empty list --json returns [] not null
	out, err = runCLI(t, deps, "list", "--json")
	if err != nil || strings.TrimSpace(out) != "[]" {
		t.Fatalf("expected [] for empty list --json, got err=%v out=%q", err, out)
	}

	// Run template twice without --name should succeed with generated unique names
	wsRun := t.TempDir()
	if _, err := runCLI(t, deps, "run", "claude-code", "--dir", wsRun); err != nil {
		t.Fatalf("first silo run failed: %v", err)
	}
	if _, err := runCLI(t, deps, "run", "claude-code", "--dir", wsRun); err != nil {
		t.Fatalf("second silo run failed: %v", err)
	}

	// Create
	ws := t.TempDir()
	out, err = runCLI(t, deps, "create", "--name", "worker-1", "--dir", ws, "--cpu", "2", "--ram", "1G")
	if err != nil || !strings.Contains(out, "Created environment worker-1") {
		t.Fatalf("create failed: err=%v out=%s", err, out)
	}

	// List --json
	out, err = runCLI(t, deps, "list", "--json")
	if err != nil || !strings.Contains(out, "worker-1") {
		t.Fatalf("list --json failed: err=%v out=%s", err, out)
	}

	// Exec
	out, err = runCLI(t, deps, "exec", "worker-1", "--", "echo", "hi")
	if err != nil || !strings.Contains(out, "executed ok") {
		t.Fatalf("exec failed: err=%v out=%s", err, out)
	}

	// Logs
	out, err = runCLI(t, deps, "logs", "worker-1")
	if err != nil || !strings.Contains(out, "executed ok") {
		t.Fatalf("logs failed: err=%v out=%s", err, out)
	}

	// Pause / Resume / Quota / Destroy
	if _, err := runCLI(t, deps, "pause", "worker-1"); err != nil {
		t.Fatalf("pause failed: %v", err)
	}
	if _, err := runCLI(t, deps, "resume", "worker-1"); err != nil {
		t.Fatalf("resume failed: %v", err)
	}
	if _, err := runCLI(t, deps, "quota", "set", "worker-1"); err == nil {
		t.Fatal("expected quota set with no flags to fail")
	}
	if _, err := runCLI(t, deps, "quota", "set", "worker-1", "--cpu", "4"); err != nil {
		t.Fatalf("quota set failed: %v", err)
	}
	if _, err := runCLI(t, deps, "destroy", "worker-1"); err != nil {
		t.Fatalf("destroy failed: %v", err)
	}

	// Completion
	out, err = runCLI(t, deps, "completion", "bash")
	if err != nil || !strings.Contains(out, "silo") {
		t.Fatalf("completion bash failed: err=%v", err)
	}
}
