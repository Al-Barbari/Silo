package cli

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"strings"
	"text/tabwriter"

	"github.com/Al-Barbari/silo/internal/runtime"
	"github.com/Al-Barbari/silo/internal/runtime/namespace"
	"github.com/Al-Barbari/silo/internal/runtime/network"
	"github.com/Al-Barbari/silo/internal/store"
	"github.com/Al-Barbari/silo/internal/templates"
	"github.com/google/uuid"
	"github.com/spf13/cobra"
)

func newRunCmd(deps *Deps) *cobra.Command {
	var dir, name, cpu, ram, netMode string
	var pids int

	cmd := &cobra.Command{
		Use:   "run <template-or-file>",
		Short: "Create and launch an agent environment from a template",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			tmpl, err := loadTemplateArg(args[0])
			if err != nil {
				return err
			}
			eng, cleanup, err := deps.ensureEngine()
			if err != nil {
				return err
			}
			defer cleanup()

			absDir, err := filepath.Abs(dir)
			if err != nil {
				return fmt.Errorf("resolve workspace dir: %w", err)
			}

			envName := name
			if envName == "" {
				envName = fmt.Sprintf("%s-%s", tmpl.Name, uuid.NewString()[:6])
			}
			if cpu == "" {
				cpu = tmpl.Resources.CPULimit
			}
			if ram == "" {
				ram = tmpl.Resources.MemoryLimit
			}
			if pids == 0 {
				pids = tmpl.Resources.PIDsLimit
			}
			if netMode == "" {
				netMode = tmpl.Network.Mode
			}

			var binds []namespace.BindMount
			for _, bm := range tmpl.Filesystem.BindMounts {
				binds = append(binds, namespace.BindMount{
					Host:     bm.Host,
					Sandbox:  bm.Sandbox,
					ReadOnly: bm.Mode == "ro",
				})
			}

			cfg := &runtime.EnvironmentConfig{
				Name:        envName,
				Workspace:   absDir,
				CPULimit:    cpu,
				RAMLimit:    ram,
				PIDsLimit:   pids,
				NetworkMode: netMode,
				Egress: network.EgressPolicy{
					AllowList: tmpl.Network.Egress.Allow,
					BlockList: tmpl.Network.Egress.Block,
				},
				Ephemeral:  tmpl.Filesystem.Ephemeral,
				Writable:   tmpl.Filesystem.WritableWorkspace,
				BindMounts: binds,
				Command:    append(append([]string{}, tmpl.Entrypoint.Command...), tmpl.Entrypoint.Args...),
				EnvVars:    tmpl.Entrypoint.Env,
			}

			if err := eng.Create(cmd.Context(), cfg); err != nil {
				return err
			}
			return eng.Exec(cmd.Context(), cfg.ID, cfg.Command)
		},
	}

	cmd.Flags().StringVar(&dir, "dir", ".", "Workspace directory to mount")
	cmd.Flags().StringVar(&name, "name", "", "Environment name (defaults to template name)")
	cmd.Flags().StringVar(&cpu, "cpu", "", "Override CPU core limit")
	cmd.Flags().StringVar(&ram, "ram", "", "Override RAM limit (e.g. 2G)")
	cmd.Flags().IntVar(&pids, "pids", 0, "Override max PIDs limit")
	cmd.Flags().StringVar(&netMode, "network", "", "Override network mode (isolated, restricted, host)")
	return cmd
}

func newCreateCmd(deps *Deps) *cobra.Command {
	var name, cpu, ram, netMode, dir string
	var pids int
	var ephemeral bool

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create an isolated workspace without running an entrypoint",
		RunE: func(cmd *cobra.Command, args []string) error {
			eng, cleanup, err := deps.ensureEngine()
			if err != nil {
				return err
			}
			defer cleanup()

			absDir, err := filepath.Abs(dir)
			if err != nil {
				return fmt.Errorf("resolve workspace dir: %w", err)
			}

			cfg := &runtime.EnvironmentConfig{
				Name:        name,
				Workspace:   absDir,
				CPULimit:    cpu,
				RAMLimit:    ram,
				PIDsLimit:   pids,
				NetworkMode: netMode,
				Ephemeral:   ephemeral,
				Writable:    true,
			}
			if err := eng.Create(cmd.Context(), cfg); err != nil {
				return err
			}
			if deps.JSONOut {
				return writeJSON(deps.Out, cfg)
			}
			fmt.Fprintf(deps.Out, "Created environment %s (%s)\n", cfg.Name, cfg.ID)
			return nil
		},
	}

	cmd.Flags().StringVar(&name, "name", "", "Environment name (required)")
	_ = cmd.MarkFlagRequired("name")
	cmd.Flags().StringVar(&cpu, "cpu", "2", "CPU core limit")
	cmd.Flags().StringVar(&ram, "ram", "1G", "RAM limit (e.g. 1G, 512M)")
	cmd.Flags().IntVar(&pids, "pids", 256, "Maximum process count")
	cmd.Flags().StringVar(&netMode, "network", network.ModeIsolated, "Network mode (isolated, restricted, host)")
	cmd.Flags().StringVar(&dir, "dir", ".", "Workspace directory")
	cmd.Flags().BoolVar(&ephemeral, "ephemeral", true, "Use ephemeral OverlayFS workspace")
	return cmd
}

func newListCmd(deps *Deps) *cobra.Command {
	return &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List all environments",
		RunE: func(cmd *cobra.Command, args []string) error {
			eng, cleanup, err := deps.ensureEngine()
			if err != nil {
				return err
			}
			defer cleanup()

			envs, err := eng.Store.ListEnvironments(cmd.Context())
			if err != nil {
				return err
			}
			if deps.JSONOut {
				if envs == nil {
					envs = []*store.EnvironmentRecord{}
				}
				return writeJSON(deps.Out, envs)
			}
			tw := tabwriter.NewWriter(deps.Out, 0, 4, 2, ' ', 0)
			fmt.Fprintln(tw, "ID\tNAME\tSTATUS\tCREATED")
			for _, env := range envs {
				fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", env.ID, env.Name, env.Status, env.CreatedAt.Format("2006-01-02 15:04:05"))
			}
			return tw.Flush()
		},
	}
}

func newInspectCmd(deps *Deps) *cobra.Command {
	return &cobra.Command{
		Use:   "inspect <env>",
		Short: "Inspect environment metadata, config, and resource usage",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			eng, cleanup, err := deps.ensureEngine()
			if err != nil {
				return err
			}
			defer cleanup()

			res, err := eng.Inspect(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			return writeJSON(deps.Out, res)
		},
	}
}

func newAttachCmd(deps *Deps) *cobra.Command {
	return &cobra.Command{
		Use:   "attach <env>",
		Short: "Attach an interactive shell to an environment",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			eng, cleanup, err := deps.ensureEngine()
			if err != nil {
				return err
			}
			defer cleanup()
			return eng.Attach(cmd.Context(), args[0])
		},
	}
}

func newExecCmd(deps *Deps) *cobra.Command {
	return &cobra.Command{
		Use:   "exec <env> -- <command...>",
		Short: "Run a command inside an environment",
		Args:  cobra.MinimumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			eng, cleanup, err := deps.ensureEngine()
			if err != nil {
				return err
			}
			defer cleanup()
			return eng.Exec(cmd.Context(), args[0], args[1:])
		},
	}
}

func newLogsCmd(deps *Deps) *cobra.Command {
	var tail int
	cmd := &cobra.Command{
		Use:   "logs <env>",
		Short: "Show logs from an environment",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			eng, cleanup, err := deps.ensureEngine()
			if err != nil {
				return err
			}
			defer cleanup()

			out, err := eng.Logs(cmd.Context(), args[0], tail)
			if err != nil {
				return err
			}
			if deps.JSONOut {
				return writeJSON(deps.Out, map[string]string{"env": args[0], "logs": out})
			}
			fmt.Fprint(deps.Out, out)
			return nil
		},
	}
	cmd.Flags().IntVar(&tail, "tail", 100, "Number of lines to show from the end")
	return cmd
}

func newPauseCmd(deps *Deps) *cobra.Command {
	return &cobra.Command{
		Use:   "pause <env>",
		Short: "Pause (freeze) an environment",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			eng, cleanup, err := deps.ensureEngine()
			if err != nil {
				return err
			}
			defer cleanup()
			if err := eng.Pause(cmd.Context(), args[0]); err != nil {
				return err
			}
			fmt.Fprintf(deps.Out, "Paused %s\n", args[0])
			return nil
		},
	}
}

func newResumeCmd(deps *Deps) *cobra.Command {
	return &cobra.Command{
		Use:   "resume <env>",
		Short: "Resume (unfreeze) a paused environment",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			eng, cleanup, err := deps.ensureEngine()
			if err != nil {
				return err
			}
			defer cleanup()
			if err := eng.Resume(cmd.Context(), args[0]); err != nil {
				return err
			}
			fmt.Fprintf(deps.Out, "Resumed %s\n", args[0])
			return nil
		},
	}
}

func newDestroyCmd(deps *Deps) *cobra.Command {
	return &cobra.Command{
		Use:     "destroy <env>",
		Aliases: []string{"rm"},
		Short:   "Destroy and wipe an environment",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			eng, cleanup, err := deps.ensureEngine()
			if err != nil {
				return err
			}
			defer cleanup()
			if err := eng.Destroy(cmd.Context(), args[0]); err != nil {
				return err
			}
			fmt.Fprintf(deps.Out, "Destroyed %s\n", args[0])
			return nil
		},
	}
}

func newQuotaCmd(deps *Deps) *cobra.Command {
	quotaCmd := &cobra.Command{
		Use:   "quota",
		Short: "Manage environment resource quotas",
	}
	var cpu, ram string
	var pids int
	setCmd := &cobra.Command{
		Use:   "set <env>",
		Short: "Dynamically update CPU, RAM, or PIDs limits",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if cpu == "" && ram == "" && pids <= 0 {
				return fmt.Errorf("at least one of --cpu, --ram, or --pids must be specified")
			}
			eng, cleanup, err := deps.ensureEngine()
			if err != nil {
				return err
			}
			defer cleanup()
			if err := eng.UpdateQuota(cmd.Context(), args[0], cpu, ram, pids); err != nil {
				return err
			}
			fmt.Fprintf(deps.Out, "Updated quota for %s\n", args[0])
			return nil
		},
	}
	setCmd.Flags().StringVar(&cpu, "cpu", "", "New CPU core limit")
	setCmd.Flags().StringVar(&ram, "ram", "", "New RAM limit")
	setCmd.Flags().IntVar(&pids, "pids", 0, "New PIDs limit")
	quotaCmd.AddCommand(setCmd)
	return quotaCmd
}

func newTemplateCmd(deps *Deps) *cobra.Command {
	tmplCmd := &cobra.Command{
		Use:   "template",
		Short: "Manage and inspect agent templates",
	}

	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List built-in agent templates",
		RunE: func(cmd *cobra.Command, args []string) error {
			list, err := templates.ListBuiltin()
			if err != nil {
				return err
			}
			if deps.JSONOut {
				return writeJSON(deps.Out, list)
			}
			tw := tabwriter.NewWriter(deps.Out, 0, 4, 2, ' ', 0)
			fmt.Fprintln(tw, "NAME\tCPU\tRAM\tPIDS\tDESCRIPTION")
			for _, t := range list {
				fmt.Fprintf(tw, "%s\t%s\t%s\t%d\t%s\n", t.Name, t.Resources.CPULimit, t.Resources.MemoryLimit, t.Resources.PIDsLimit, t.Description)
			}
			return tw.Flush()
		},
	}

	showCmd := &cobra.Command{
		Use:   "show <name>",
		Short: "Show details of a built-in template",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			t, err := templates.LoadBuiltin(args[0])
			if err != nil {
				return err
			}
			return writeJSON(deps.Out, t)
		},
	}

	validateCmd := &cobra.Command{
		Use:   "validate <file>",
		Short: "Validate a custom template YAML file",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			t, err := templates.LoadFile(args[0])
			if err != nil {
				return err
			}
			fmt.Fprintf(deps.Out, "Template %q is valid\n", t.Name)
			return nil
		},
	}

	tmplCmd.AddCommand(listCmd, showCmd, validateCmd)
	return tmplCmd
}

func newDoctorCmd(deps *Deps) *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "Check host prerequisites (Linux, cgroups v2, bubblewrap)",
		RunE: func(cmd *cobra.Command, args []string) error {
			_, cgroupErr := os.Stat("/sys/fs/cgroup/cgroup.controllers")
			_, bwrapErr := exec.LookPath("bwrap")
			report := map[string]any{
				"os":         goruntime.GOOS,
				"arch":       goruntime.GOARCH,
				"cgroups_v2": cgroupErr == nil,
				"bwrap":      bwrapErr == nil,
			}
			if deps.JSONOut {
				return writeJSON(deps.Out, report)
			}
			fmt.Fprintf(deps.Out, "OS:         %s/%s\n", goruntime.GOOS, goruntime.GOARCH)
			fmt.Fprintf(deps.Out, "Cgroups v2: %v\n", cgroupErr == nil)
			fmt.Fprintf(deps.Out, "Bubblewrap: %v\n", bwrapErr == nil)
			return nil
		},
	}
}

func newVersionCmd(deps *Deps) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print Silo CLI version",
		RunE: func(cmd *cobra.Command, args []string) error {
			if deps.JSONOut {
				return writeJSON(deps.Out, map[string]string{"app": AppName, "version": Version})
			}
			fmt.Fprintf(deps.Out, "%s v%s — secure environment isolation\n", AppName, Version)
			return nil
		},
	}
}

func newCompletionCmd(root *cobra.Command) *cobra.Command {
	return &cobra.Command{
		Use:       "completion [bash|zsh|fish]",
		Short:     "Generate shell completion script",
		Args:      cobra.ExactArgs(1),
		ValidArgs: []string{"bash", "zsh", "fish"},
		RunE: func(cmd *cobra.Command, args []string) error {
			switch args[0] {
			case "bash":
				return root.GenBashCompletionV2(cmd.OutOrStdout(), true)
			case "zsh":
				return root.GenZshCompletion(cmd.OutOrStdout())
			case "fish":
				return root.GenFishCompletion(cmd.OutOrStdout(), true)
			default:
				return fmt.Errorf("unsupported shell %q (expected bash, zsh, or fish)", args[0])
			}
		},
	}
}

func loadTemplateArg(arg string) (*templates.Template, error) {
	if strings.HasSuffix(arg, ".yaml") || strings.HasSuffix(arg, ".yml") || strings.Contains(arg, string(os.PathSeparator)) {
		return templates.LoadFile(arg)
	}
	return templates.LoadBuiltin(arg)
}
