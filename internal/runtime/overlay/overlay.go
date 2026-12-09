// Package overlay manages ephemeral OverlayFS workspace layers per ADR 0005.
package overlay

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Workspace represents an isolated OverlayFS layer set for an environment.
type Workspace struct {
	EnvID    string `json:"env_id"`
	LowerDir string `json:"lower_dir"`
	UpperDir string `json:"upper_dir"`
	WorkDir  string `json:"work_dir"`
	BaseDir  string `json:"base_dir"`
}

// Manager provisions, inspects, and cleans up ephemeral OverlayFS workspaces.
type Manager struct {
	baseRoot string
}

// NewManager creates an OverlayFS manager storing layers under baseRoot.
func NewManager(baseRoot string) *Manager {
	if baseRoot == "" {
		baseRoot = "/tmp/silo-overlays"
	}
	return &Manager{baseRoot: baseRoot}
}

func validateEnvID(envID string) error {
	if envID == "" || envID == "." || envID == ".." || strings.ContainsAny(envID, "/\\") {
		return fmt.Errorf("invalid environment ID %q", envID)
	}
	return nil
}

// Prepare creates upperdir and workdir for the given environment and host lowerDir.
func (m *Manager) Prepare(envID, lowerDir string) (*Workspace, error) {
	if err := validateEnvID(envID); err != nil {
		return nil, err
	}
	if lowerDir == "" {
		return nil, errors.New("lowerDir cannot be empty")
	}
	info, err := os.Stat(lowerDir)
	if err != nil {
		return nil, fmt.Errorf("stat lowerDir %q: %w", lowerDir, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("lowerDir %q is not a directory", lowerDir)
	}

	envRoot := filepath.Join(m.baseRoot, envID)
	upper := filepath.Join(envRoot, "upper")
	work := filepath.Join(envRoot, "work")

	for _, dir := range []string{upper, work} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("create overlay dir %q: %w", dir, err)
		}
	}

	return &Workspace{
		EnvID:    envID,
		LowerDir: lowerDir,
		UpperDir: upper,
		WorkDir:  work,
		BaseDir:  envRoot,
	}, nil
}

// Diff returns relative paths of files modified or created in the ephemeral upperdir.
func (w *Workspace) Diff() ([]string, error) {
	if w == nil || w.UpperDir == "" {
		return nil, errors.New("workspace is not initialized")
	}
	var changed []string
	err := filepath.WalkDir(w.UpperDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == w.UpperDir {
			return nil
		}
		rel, err := filepath.Rel(w.UpperDir, path)
		if err != nil {
			return err
		}
		changed = append(changed, rel)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walk upperdir: %w", err)
	}
	return changed, nil
}

// Cleanup removes the ephemeral overlay directories for an environment.
func (m *Manager) Cleanup(envID string) error {
	if err := validateEnvID(envID); err != nil {
		return err
	}
	envRoot := filepath.Join(m.baseRoot, envID)
	if err := os.RemoveAll(envRoot); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("cleanup overlay %q: %w", envRoot, err)
	}
	return nil
}
