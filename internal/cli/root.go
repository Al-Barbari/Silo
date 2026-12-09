// Package cli defines the command-line interface commands and flags for Silo.
package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/Al-Barbari/silo/internal/runtime"
	"github.com/Al-Barbari/silo/internal/store"
	"github.com/spf13/cobra"
)

// Version info for Silo CLI.
const (
	Version = "1.0.0-dev"
	AppName = "silo"
)

// Deps holds injectable dependencies for CLI commands (useful for testing).
type Deps struct {
	Store   store.Store
	Engine  *runtime.SiloEngine
	Out     io.Writer
	ErrOut  io.Writer
	JSONOut bool
	DBPath  string
	DataDir string
}

// Execute initializes and runs the root Silo command.
func Execute() error {
	cmd := NewRootCmd(nil)
	return cmd.Execute()
}

// NewRootCmd builds the root Cobra command with all subcommands attached.
func NewRootCmd(deps *Deps) *cobra.Command {
	if deps == nil {
		deps = &Deps{
			Out:    os.Stdout,
			ErrOut: os.Stderr,
		}
	}
	if deps.Out == nil {
		deps.Out = os.Stdout
	}
	if deps.ErrOut == nil {
		deps.ErrOut = os.Stderr
	}

	root := &cobra.Command{
		Use:           AppName,
		Short:         "Lightweight, daemonless sandbox and isolation hypervisor for AI coding agents",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.SetOut(deps.Out)
	root.SetErr(deps.ErrOut)

	root.PersistentFlags().BoolVar(&deps.JSONOut, "json", false, "Output results in JSON format")
	root.PersistentFlags().StringVar(&deps.DBPath, "db", deps.DBPath, "Path to SQLite state database")
	root.PersistentFlags().StringVar(&deps.DataDir, "data-dir", deps.DataDir, "Path to Silo data directory")

	root.AddCommand(
		newRunCmd(deps),
		newCreateCmd(deps),
		newListCmd(deps),
		newInspectCmd(deps),
		newAttachCmd(deps),
		newExecCmd(deps),
		newLogsCmd(deps),
		newPauseCmd(deps),
		newResumeCmd(deps),
		newDestroyCmd(deps),
		newQuotaCmd(deps),
		newTemplateCmd(deps),
		newDoctorCmd(deps),
		newVersionCmd(deps),
		newCompletionCmd(root),
	)
	return root
}

func (d *Deps) ensureEngine() (*runtime.SiloEngine, func(), error) {
	if d.Engine != nil {
		return d.Engine, func() {}, nil
	}
	dbPath := d.DBPath
	if dbPath == "" {
		if d.DataDir != "" {
			dbPath = filepath.Join(d.DataDir, "silo.db")
		} else {
			p, err := store.DefaultDBPath()
			if err != nil {
				return nil, nil, err
			}
			dbPath = p
		}
	}
	st := d.Store
	var closeFn func()
	if st == nil {
		s, err := store.NewSQLiteStore(dbPath)
		if err != nil {
			return nil, nil, err
		}
		st = s
		closeFn = func() { _ = s.Close() }
	} else {
		closeFn = func() {}
	}

	dataDir := d.DataDir
	if dataDir == "" {
		dataDir = filepath.Dir(dbPath)
	}
	eng := runtime.NewSiloEngine(st, dataDir)
	eng.Stdout = d.Out
	eng.Stderr = d.ErrOut
	return eng, closeFn, nil
}

func writeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return fmt.Errorf("encode json: %w", err)
	}
	return nil
}
