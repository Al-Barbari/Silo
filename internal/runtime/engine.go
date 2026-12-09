package runtime

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/Al-Barbari/silo/internal/runtime/cgroups"
	"github.com/Al-Barbari/silo/internal/runtime/namespace"
	"github.com/Al-Barbari/silo/internal/runtime/network"
	"github.com/Al-Barbari/silo/internal/runtime/overlay"
	"github.com/Al-Barbari/silo/internal/runtime/seccomp"
	"github.com/Al-Barbari/silo/internal/store"
	"github.com/Al-Barbari/silo/internal/templates"
	"github.com/google/uuid"
)

// CommandRunner executes a prepared sandbox command (abstracted for testing).
type CommandRunner interface {
	Run(ctx context.Context, name string, args []string, stdin io.Reader, stdout, stderr io.Writer) error
}

// ExecRunner runs commands using os/exec.
type ExecRunner struct{}

// Run executes the command via exec.CommandContext.
func (ExecRunner) Run(ctx context.Context, name string, args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdin = stdin
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	return cmd.Run()
}

// InspectResult combines persisted metadata, decoded config, and live cgroup stats.
type InspectResult struct {
	Record *store.EnvironmentRecord `json:"record"`
	Config *EnvironmentConfig       `json:"config"`
	Stats  *cgroups.Stats           `json:"stats,omitempty"`
}

// SiloEngine orchestrates cgroups, namespaces, OverlayFS, seccomp, network, and SQLite state.
type SiloEngine struct {
	Store    store.Store
	Cgroups  *cgroups.FSController
	Overlay  *overlay.Manager
	Network  network.Manager
	Seccomp  seccomp.Loader
	Runner   CommandRunner
	DataDir  string
	Stdin    io.Reader
	Stdout   io.Writer
	Stderr   io.Writer
	BwrapBin string
}

var _ Engine = (*SiloEngine)(nil)

// NewSiloEngine constructs a SiloEngine with standard local defaults.
func NewSiloEngine(st store.Store, dataDir string) *SiloEngine {
	if dataDir == "" {
		home, err := os.UserHomeDir()
		if err == nil {
			dataDir = filepath.Join(home, ".local", "share", "silo")
		} else {
			dataDir = "/tmp/silo"
		}
	}
	return &SiloEngine{
		Store:    st,
		Cgroups:  cgroups.NewFSController(filepath.Join(dataDir, "cgroups")),
		Overlay:  overlay.NewManager(filepath.Join(dataDir, "overlays")),
		Network:  network.NewPolicyManager(),
		Seccomp:  seccomp.NewProfileLoader(),
		Runner:   ExecRunner{},
		DataDir:  dataDir,
		Stdin:    os.Stdin,
		Stdout:   os.Stdout,
		Stderr:   os.Stderr,
		BwrapBin: "bwrap",
	}
}

// Create provisions isolation resources and persists the environment in SQLite.
func (e *SiloEngine) Create(ctx context.Context, cfg *EnvironmentConfig) error {
	if cfg == nil {
		return errors.New("environment config cannot be nil")
	}
	if strings.TrimSpace(cfg.Name) == "" {
		return errors.New("environment name cannot be empty")
	}
	if cfg.ID == "" {
		cfg.ID = "silo-" + uuid.NewString()[:8]
	}
	if cfg.CreatedAt.IsZero() {
		cfg.CreatedAt = time.Now().UTC()
	}

	prof := seccomp.Profile(cfg.SeccompProfile)
	if prof == "" {
		prof = seccomp.ProfileStandard
	}
	if err := e.Seccomp.LoadProfile(prof); err != nil {
		return fmt.Errorf("load seccomp profile: %w", err)
	}

	if err := e.Network.SetupNetNS(cfg.ID, cfg.Egress); err != nil {
		return fmt.Errorf("setup network: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			_ = e.Cgroups.Delete(cfg.ID)
			_ = e.Overlay.Cleanup(cfg.ID)
			_ = e.Network.TeardownNetNS(cfg.ID)
		}
	}()

	if cfg.Ephemeral && cfg.Workspace != "" {
		if _, err := e.Overlay.Prepare(cfg.ID, cfg.Workspace); err != nil {
			return fmt.Errorf("prepare overlay workspace: %w", err)
		}
	}

	limits, err := buildResourceLimits(cfg.CPULimit, cfg.RAMLimit, cfg.PIDsLimit)
	if err != nil {
		return err
	}
	if err := e.Cgroups.Create(cfg.ID, limits); err != nil {
		return fmt.Errorf("create cgroup: %w", err)
	}

	rawCfg, err := json.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("marshal environment config: %w", err)
	}
	rec := &store.EnvironmentRecord{
		ID:        cfg.ID,
		Name:      cfg.Name,
		Status:    store.StatusRunning,
		Config:    string(rawCfg),
		CreatedAt: cfg.CreatedAt,
		UpdatedAt: cfg.CreatedAt,
	}
	if err := e.Store.SaveEnvironment(ctx, rec); err != nil {
		return fmt.Errorf("save environment: %w", err)
	}
	committed = true

	_ = e.Store.RecordAuditLog(ctx, &store.AuditLogEntry{
		EnvID:     cfg.ID,
		EventType: "created",
		Details:   fmt.Sprintf("name=%s workspace=%s", cfg.Name, cfg.Workspace),
		Timestamp: time.Now().UTC(),
	})
	return nil
}

// Attach starts an interactive shell inside the environment.
func (e *SiloEngine) Attach(ctx context.Context, idOrName string) error {
	return e.Exec(ctx, idOrName, []string{"/bin/sh"})
}

// Exec runs a command inside the isolated environment via bwrap.
func (e *SiloEngine) Exec(ctx context.Context, idOrName string, cmd []string) error {
	if len(cmd) == 0 {
		return errors.New("command cannot be empty")
	}
	rec, cfg, err := e.resolveEnv(ctx, idOrName)
	if err != nil {
		return err
	}
	if rec.Status == store.StatusPaused {
		return fmt.Errorf("environment %q is paused; resume it first", rec.Name)
	}

	nsCfg := namespace.DefaultConfig()
	if cfg.NetworkMode == network.ModeHost {
		nsCfg.NetworkNamespace = false
	}

	opts := namespace.MountOptions{
		WorkspaceHost:    cfg.Workspace,
		WorkspaceSandbox: "/workspace",
		Writable:         cfg.Writable,
		BindMounts:       cfg.BindMounts,
		EnvVars:          cfg.EnvVars,
		Hostname:         cfg.Name,
		ClearEnv:         true,
	}
	if cfg.Ephemeral && cfg.Workspace != "" {
		ws, err := e.Overlay.Prepare(cfg.ID, cfg.Workspace)
		if err != nil {
			return fmt.Errorf("prepare overlay: %w", err)
		}
		opts.OverlayUpper = ws.UpperDir
		opts.OverlayWork = ws.WorkDir
	}

	bwrapArgs, err := namespace.BuildBwrapArgs(nsCfg, opts, cmd)
	if err != nil {
		return err
	}

	logFile, err := e.openLogFile(cfg.ID)
	if err != nil {
		return err
	}
	defer logFile.Close()

	stdout := io.MultiWriter(e.Stdout, logFile)
	stderr := io.MultiWriter(e.Stderr, logFile)

	runErr := e.Runner.Run(ctx, e.BwrapBin, bwrapArgs, e.Stdin, stdout, stderr)
	details := fmt.Sprintf("cmd=%q", strings.Join(cmd, " "))
	if runErr != nil {
		details += fmt.Sprintf(" err=%v", runErr)
	}
	_ = e.Store.RecordAuditLog(ctx, &store.AuditLogEntry{
		EnvID:     cfg.ID,
		EventType: "exec",
		Details:   details,
		Timestamp: time.Now().UTC(),
	})
	return runErr
}

// Pause freezes the environment's cgroup and updates status to paused.
func (e *SiloEngine) Pause(ctx context.Context, idOrName string) error {
	rec, _, err := e.resolveEnv(ctx, idOrName)
	if err != nil {
		return err
	}
	if err := e.Cgroups.Freeze(rec.ID); err != nil {
		return err
	}
	if err := e.Store.UpdateEnvironmentStatus(ctx, rec.ID, store.StatusPaused); err != nil {
		return err
	}
	_ = e.Store.RecordAuditLog(ctx, &store.AuditLogEntry{
		EnvID:     rec.ID,
		EventType: "paused",
		Details:   "cgroup frozen",
		Timestamp: time.Now().UTC(),
	})
	return nil
}

// Resume unfreezes the environment's cgroup and updates status to running.
func (e *SiloEngine) Resume(ctx context.Context, idOrName string) error {
	rec, _, err := e.resolveEnv(ctx, idOrName)
	if err != nil {
		return err
	}
	if err := e.Cgroups.Unfreeze(rec.ID); err != nil {
		return err
	}
	if err := e.Store.UpdateEnvironmentStatus(ctx, rec.ID, store.StatusRunning); err != nil {
		return err
	}
	_ = e.Store.RecordAuditLog(ctx, &store.AuditLogEntry{
		EnvID:     rec.ID,
		EventType: "resumed",
		Details:   "cgroup unfrozen",
		Timestamp: time.Now().UTC(),
	})
	return nil
}

// UpdateQuota dynamically updates CPU, RAM, and PIDs limits for an environment.
func (e *SiloEngine) UpdateQuota(ctx context.Context, idOrName, cpuLimit, ramLimit string, pidsLimit int) error {
	rec, cfg, err := e.resolveEnv(ctx, idOrName)
	if err != nil {
		return err
	}
	if cpuLimit != "" {
		cfg.CPULimit = cpuLimit
	}
	if ramLimit != "" {
		cfg.RAMLimit = ramLimit
	}
	if pidsLimit > 0 {
		cfg.PIDsLimit = pidsLimit
	}

	limits, err := buildResourceLimits(cfg.CPULimit, cfg.RAMLimit, cfg.PIDsLimit)
	if err != nil {
		return err
	}
	if err := e.Cgroups.Update(rec.ID, limits); err != nil {
		return err
	}

	rawCfg, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	rec.Config = string(rawCfg)
	rec.UpdatedAt = time.Now().UTC()
	if err := e.Store.SaveEnvironment(ctx, rec); err != nil {
		return err
	}
	_ = e.Store.RecordAuditLog(ctx, &store.AuditLogEntry{
		EnvID:     rec.ID,
		EventType: "quota_updated",
		Details:   fmt.Sprintf("cpu=%s ram=%s pids=%d", cfg.CPULimit, cfg.RAMLimit, cfg.PIDsLimit),
		Timestamp: time.Now().UTC(),
	})
	return nil
}

// Inspect returns metadata, config, and live cgroup stats for an environment.
func (e *SiloEngine) Inspect(ctx context.Context, idOrName string) (*InspectResult, error) {
	rec, cfg, err := e.resolveEnv(ctx, idOrName)
	if err != nil {
		return nil, err
	}
	stats, _ := e.Cgroups.Stats(rec.ID)
	return &InspectResult{
		Record: rec,
		Config: cfg,
		Stats:  stats,
	}, nil
}

// Logs returns the captured log output for an environment.
func (e *SiloEngine) Logs(ctx context.Context, idOrName string, tail int) (string, error) {
	rec, _, err := e.resolveEnv(ctx, idOrName)
	if err != nil {
		return "", err
	}
	logPath := filepath.Join(e.DataDir, "logs", rec.ID+".log")
	data, err := os.ReadFile(logPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", nil
		}
		return "", fmt.Errorf("read logs: %w", err)
	}
	content := string(data)
	if tail > 0 {
		lines := strings.Split(strings.TrimRight(content, "\n"), "\n")
		if len(lines) > tail {
			lines = lines[len(lines)-tail:]
		}
		content = strings.Join(lines, "\n") + "\n"
	}
	return content, nil
}

// Destroy tears down cgroups, overlays, network, logs, and SQLite state.
func (e *SiloEngine) Destroy(ctx context.Context, idOrName string) error {
	rec, _, err := e.resolveEnv(ctx, idOrName)
	if err != nil {
		return err
	}
	if err := e.Cgroups.Delete(rec.ID); err != nil {
		return err
	}
	if err := e.Overlay.Cleanup(rec.ID); err != nil {
		return err
	}
	if err := e.Network.TeardownNetNS(rec.ID); err != nil {
		return err
	}
	_ = os.Remove(filepath.Join(e.DataDir, "logs", rec.ID+".log"))

	if err := e.Store.DeleteEnvironment(ctx, rec.ID); err != nil {
		return err
	}
	_ = e.Store.RecordAuditLog(ctx, &store.AuditLogEntry{
		EnvID:     rec.ID,
		EventType: "destroyed",
		Details:   fmt.Sprintf("name=%s", rec.Name),
		Timestamp: time.Now().UTC(),
	})
	return nil
}

func (e *SiloEngine) resolveEnv(ctx context.Context, idOrName string) (*store.EnvironmentRecord, *EnvironmentConfig, error) {
	rec, err := e.Store.GetEnvironment(ctx, idOrName)
	if errors.Is(err, store.ErrNotFound) {
		rec, err = e.Store.GetEnvironmentByName(ctx, idOrName)
	}
	if err != nil {
		return nil, nil, err
	}
	var cfg EnvironmentConfig
	if rec.Config != "" {
		if err := json.Unmarshal([]byte(rec.Config), &cfg); err != nil {
			return nil, nil, fmt.Errorf("decode environment config: %w", err)
		}
	}
	return rec, &cfg, nil
}

func (e *SiloEngine) openLogFile(envID string) (*os.File, error) {
	logDir := filepath.Join(e.DataDir, "logs")
	if err := os.MkdirAll(logDir, 0o750); err != nil {
		return nil, fmt.Errorf("create log dir: %w", err)
	}
	return os.OpenFile(filepath.Join(logDir, envID+".log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o640)
}

func buildResourceLimits(cpuLimit, ramLimit string, pidsLimit int) (cgroups.ResourceLimits, error) {
	cpuMax, err := templates.ParseCPUMax(cpuLimit)
	if err != nil {
		return cgroups.ResourceLimits{}, err
	}
	memMax, err := templates.ParseMemoryBytes(ramLimit)
	if err != nil {
		return cgroups.ResourceLimits{}, err
	}
	return cgroups.ResourceLimits{
		CPUMax:    cpuMax,
		MemoryMax: memMax,
		PIDsMax:   int64(pidsLimit),
	}, nil
}
