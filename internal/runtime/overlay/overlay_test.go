package overlay_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/Al-Barbari/silo/internal/runtime/overlay"
)

func TestOverlayManager_Lifecycle(t *testing.T) {
	baseRoot := filepath.Join(t.TempDir(), "overlays")
	hostProj := t.TempDir()

	mgr := overlay.NewManager(baseRoot)
	ws, err := mgr.Prepare("env-1", hostProj)
	if err != nil {
		t.Fatalf("Prepare failed: %v", err)
	}

	for _, d := range []string{ws.UpperDir, ws.WorkDir} {
		if _, err := os.Stat(d); err != nil {
			t.Fatalf("expected dir %q to exist: %v", d, err)
		}
	}

	// Simulate agent writing a file in upperdir
	if err := os.WriteFile(filepath.Join(ws.UpperDir, "agent-output.txt"), []byte("hello"), 0o644); err != nil {
		t.Fatalf("write upperdir file: %v", err)
	}
	diff, err := ws.Diff()
	if err != nil {
		t.Fatalf("Diff failed: %v", err)
	}
	if !slices.Contains(diff, "agent-output.txt") {
		t.Fatalf("expected agent-output.txt in diff, got %v", diff)
	}

	if err := mgr.Cleanup("env-1"); err != nil {
		t.Fatalf("Cleanup failed: %v", err)
	}
	if _, err := os.Stat(ws.BaseDir); !os.IsNotExist(err) {
		t.Fatalf("expected %q to be removed", ws.BaseDir)
	}
}

func TestOverlayManager_Validation(t *testing.T) {
	mgr := overlay.NewManager(t.TempDir())
	if _, err := mgr.Prepare("../bad", t.TempDir()); err == nil {
		t.Fatal("expected error for traversal envID")
	}
	if _, err := mgr.Prepare("env-1", "/nonexistent/path/xyz"); err == nil {
		t.Fatal("expected error for nonexistent lowerDir")
	}
}
