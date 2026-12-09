package cgroups_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Al-Barbari/silo/internal/runtime/cgroups"
)

func TestFSController_Lifecycle(t *testing.T) {
	root := filepath.Join(t.TempDir(), "cgroup", "silo")
	ctrl := cgroups.NewFSController(root)

	limits := cgroups.ResourceLimits{
		CPUMax:    "200000 100000",
		MemoryMax: 1024 * 1024 * 1024,
		PIDsMax:   256,
	}

	if err := ctrl.Create("env-123", limits); err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	envDir := filepath.Join(root, "env-123")
	assertFileContent(t, filepath.Join(envDir, "cpu.max"), "200000 100000")
	assertFileContent(t, filepath.Join(envDir, "memory.max"), "1073741824")
	assertFileContent(t, filepath.Join(envDir, "memory.swap.max"), "0")
	assertFileContent(t, filepath.Join(envDir, "pids.max"), "256")

	if err := ctrl.AddProcess("env-123", 4321); err != nil {
		t.Fatalf("AddProcess failed: %v", err)
	}
	assertFileContent(t, filepath.Join(envDir, "cgroup.procs"), "4321")

	// Update limits
	if err := ctrl.Update("env-123", cgroups.ResourceLimits{
		CPUMax:    "50000 100000",
		MemoryMax: 512 * 1024 * 1024,
		PIDsMax:   128,
	}); err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	assertFileContent(t, filepath.Join(envDir, "cpu.max"), "50000 100000")
	assertFileContent(t, filepath.Join(envDir, "memory.max"), "536870912")
	assertFileContent(t, filepath.Join(envDir, "pids.max"), "128")

	// Freeze / Unfreeze
	if err := ctrl.Freeze("env-123"); err != nil {
		t.Fatalf("Freeze failed: %v", err)
	}
	assertFileContent(t, filepath.Join(envDir, "cgroup.freeze"), "1")

	if err := ctrl.Unfreeze("env-123"); err != nil {
		t.Fatalf("Unfreeze failed: %v", err)
	}
	assertFileContent(t, filepath.Join(envDir, "cgroup.freeze"), "0")

	// Stats
	_ = os.WriteFile(filepath.Join(envDir, "memory.current"), []byte("1048576\n"), 0o644)
	_ = os.WriteFile(filepath.Join(envDir, "pids.current"), []byte("4\n"), 0o644)
	_ = os.WriteFile(filepath.Join(envDir, "cpu.stat"), []byte("usage_usec 12345\nuser_usec 10000\n"), 0o644)

	stats, err := ctrl.Stats("env-123")
	if err != nil {
		t.Fatalf("Stats failed: %v", err)
	}
	if stats.MemoryBytes != 1048576 || stats.PIDsCurrent != 4 || stats.CPUUsageUsec != 12345 {
		t.Fatalf("unexpected stats: %+v", stats)
	}

	if err := ctrl.Delete("env-123"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	if _, err := os.Stat(envDir); !os.IsNotExist(err) {
		t.Fatalf("expected cgroup dir %q to be deleted", envDir)
	}
}

func TestFSController_Validation(t *testing.T) {
	ctrl := cgroups.NewFSController(t.TempDir())
	if err := ctrl.Create("", cgroups.ResourceLimits{}); err == nil {
		t.Fatal("expected error for empty envID")
	}
	if err := ctrl.Create("../escape", cgroups.ResourceLimits{}); err == nil {
		t.Fatal("expected error for path traversal envID")
	}
	if err := ctrl.AddProcess("env-1", 0); err == nil {
		t.Fatal("expected error for invalid pid 0")
	}
}

func assertFileContent(t *testing.T, path, want string) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	if got := strings.TrimSpace(string(b)); got != want {
		t.Fatalf("%s: got %q, want %q", path, got, want)
	}
}
