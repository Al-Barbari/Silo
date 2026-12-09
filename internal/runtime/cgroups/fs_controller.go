package cgroups

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// DefaultCgroupRoot is the default cgroups v2 hierarchy path for Silo environments.
const DefaultCgroupRoot = "/sys/fs/cgroup/silo"

// Stats holds live resource usage metrics read from a cgroup v2 directory.
type Stats struct {
	MemoryBytes  int64 `json:"memory_bytes"`
	PIDsCurrent  int64 `json:"pids_current"`
	CPUUsageUsec int64 `json:"cpu_usage_usec"`
}

// FSController implements Controller directly against the cgroups v2 filesystem.
type FSController struct {
	root string
}

var _ Controller = (*FSController)(nil)

// NewFSController creates a cgroups v2 controller rooted at rootPath (defaults to DefaultCgroupRoot).
func NewFSController(rootPath string) *FSController {
	if rootPath == "" {
		rootPath = DefaultCgroupRoot
	}
	return &FSController{root: rootPath}
}

func (c *FSController) envDir(envID string) (string, error) {
	if envID == "" || envID == "." || envID == ".." || strings.ContainsAny(envID, "/\\") {
		return "", fmt.Errorf("invalid cgroup environment ID %q", envID)
	}
	return filepath.Join(c.root, envID), nil
}

// Create provisions a cgroup directory and applies resource limits.
func (c *FSController) Create(envID string, limits ResourceLimits) error {
	dir, err := c.envDir(envID)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(c.root, 0o755); err != nil {
		return fmt.Errorf("create cgroup root %q: %w", c.root, err)
	}
	c.enableSubtreeControllers()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create cgroup directory %q: %w", dir, err)
	}
	return c.applyLimits(dir, limits)
}

func (c *FSController) enableSubtreeControllers() {
	subtreeFile := filepath.Join(c.root, "cgroup.subtree_control")
	if _, err := os.Stat(subtreeFile); err == nil {
		// Best-effort delegation of cpu, memory, and pids controllers to child cgroups.
		_ = os.WriteFile(subtreeFile, []byte("+cpu +memory +pids"), 0o644)
	}
}

// AddProcess moves a process PID into the environment's cgroup.
func (c *FSController) AddProcess(envID string, pid int) error {
	if pid <= 0 {
		return fmt.Errorf("invalid pid %d", pid)
	}
	dir, err := c.envDir(envID)
	if err != nil {
		return err
	}
	return writeCgroupFile(filepath.Join(dir, "cgroup.procs"), strconv.Itoa(pid))
}

// Update modifies resource limits on an existing environment cgroup.
func (c *FSController) Update(envID string, limits ResourceLimits) error {
	dir, err := c.envDir(envID)
	if err != nil {
		return err
	}
	if _, err := os.Stat(dir); err != nil {
		return fmt.Errorf("cgroup %q not found: %w", envID, err)
	}
	return c.applyLimits(dir, limits)
}

// Freeze pauses all processes in the environment cgroup.
func (c *FSController) Freeze(envID string) error {
	dir, err := c.envDir(envID)
	if err != nil {
		return err
	}
	return writeCgroupFile(filepath.Join(dir, "cgroup.freeze"), "1")
}

// Unfreeze resumes all processes in the environment cgroup.
func (c *FSController) Unfreeze(envID string) error {
	dir, err := c.envDir(envID)
	if err != nil {
		return err
	}
	return writeCgroupFile(filepath.Join(dir, "cgroup.freeze"), "0")
}

// Stats reads current memory, PID count, and CPU usage from the cgroup.
func (c *FSController) Stats(envID string) (*Stats, error) {
	dir, err := c.envDir(envID)
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(dir); err != nil {
		return nil, fmt.Errorf("cgroup %q not found: %w", envID, err)
	}

	st := &Stats{}
	if v, err := readInt64File(filepath.Join(dir, "memory.current")); err == nil {
		st.MemoryBytes = v
	}
	if v, err := readInt64File(filepath.Join(dir, "pids.current")); err == nil {
		st.PIDsCurrent = v
	}
	if data, err := os.ReadFile(filepath.Join(dir, "cpu.stat")); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			fields := strings.Fields(line)
			if len(fields) == 2 && fields[0] == "usage_usec" {
				if v, err := strconv.ParseInt(fields[1], 10, 64); err == nil {
					st.CPUUsageUsec = v
				}
			}
		}
	}
	return st, nil
}

// Delete removes the environment cgroup directory.
// On cgroup2 filesystems, directories are removed via rmdir (os.Remove) rather
// than unlinking kernel virtual files; os.RemoveAll is used only as a fallback
// for non-cgroupfs mock directories.
func (c *FSController) Delete(envID string) error {
	dir, err := c.envDir(envID)
	if err != nil {
		return err
	}
	err = os.Remove(dir)
	if err == nil || errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if rmErr := os.RemoveAll(dir); rmErr != nil && !errors.Is(rmErr, os.ErrNotExist) {
		return fmt.Errorf("remove cgroup directory %q: %w", dir, rmErr)
	}
	return nil
}

func (c *FSController) applyLimits(dir string, limits ResourceLimits) error {
	if limits.CPUMax != "" {
		if err := writeCgroupFile(filepath.Join(dir, "cpu.max"), limits.CPUMax); err != nil {
			return err
		}
	}
	if limits.MemoryMax > 0 {
		if err := writeCgroupFile(filepath.Join(dir, "memory.max"), strconv.FormatInt(limits.MemoryMax, 10)); err != nil {
			return err
		}
		if err := writeCgroupFile(filepath.Join(dir, "memory.swap.max"), "0"); err != nil {
			return err
		}
	}
	if limits.PIDsMax > 0 {
		if err := writeCgroupFile(filepath.Join(dir, "pids.max"), strconv.FormatInt(limits.PIDsMax, 10)); err != nil {
			return err
		}
	}
	return nil
}

func writeCgroupFile(path, value string) error {
	if err := os.WriteFile(path, []byte(value), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

func readInt64File(path string) (int64, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	return strconv.ParseInt(strings.TrimSpace(string(b)), 10, 64)
}
