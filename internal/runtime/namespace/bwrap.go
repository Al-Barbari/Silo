package namespace

import (
	"fmt"
	"sort"
)

// BindMount describes a host-to-sandbox bind mount.
type BindMount struct {
	Host     string
	Sandbox  string
	ReadOnly bool
}

// MountOptions configures the filesystem and environment inside the bwrap sandbox.
type MountOptions struct {
	WorkspaceHost    string
	WorkspaceSandbox string
	Writable         bool
	OverlayUpper     string
	OverlayWork      string
	BindMounts       []BindMount
	EnvVars          map[string]string
	ClearEnv         bool
	Hostname         string
	SeccompFD        int
}

// BuildBwrapArgs constructs the bubblewrap (bwrap) CLI arguments for the given config and options.
func BuildBwrapArgs(cfg Config, opts MountOptions, cmd []string) ([]string, error) {
	if len(cmd) == 0 {
		return nil, fmt.Errorf("command cannot be empty")
	}

	var args []string
	args = append(args, "--die-with-parent", "--new-session")

	if cfg.UserNamespace {
		args = append(args, "--unshare-user")
	}
	if cfg.PIDNamespace {
		args = append(args, "--unshare-pid")
	}
	if cfg.NetworkNamespace {
		args = append(args, "--unshare-net")
	}
	if cfg.IPCNamespace {
		args = append(args, "--unshare-ipc")
	}
	if cfg.UTSNamespace {
		args = append(args, "--unshare-uts")
		if opts.Hostname != "" {
			args = append(args, "--hostname", opts.Hostname)
		}
	}

	// Standard read-only host runtime paths
	args = append(args,
		"--ro-bind", "/usr", "/usr",
		"--ro-bind-try", "/bin", "/bin",
		"--ro-bind-try", "/lib", "/lib",
		"--ro-bind-try", "/lib64", "/lib64",
		"--ro-bind-try", "/etc/resolv.conf", "/etc/resolv.conf",
		"--ro-bind-try", "/etc/ssl", "/etc/ssl",
		"--proc", "/proc",
		"--dev", "/dev",
		"--tmpfs", "/tmp",
	)

	// Workspace mount (OverlayFS or direct bind)
	wsTarget := opts.WorkspaceSandbox
	if wsTarget == "" {
		wsTarget = "/workspace"
	}
	if opts.WorkspaceHost != "" {
		if opts.OverlayUpper != "" && opts.OverlayWork != "" {
			args = append(args,
				"--overlay-src", opts.WorkspaceHost,
				"--overlay", opts.OverlayUpper, opts.OverlayWork, wsTarget,
			)
		} else if opts.Writable {
			args = append(args, "--bind", opts.WorkspaceHost, wsTarget)
		} else {
			args = append(args, "--ro-bind", opts.WorkspaceHost, wsTarget)
		}
		args = append(args, "--chdir", wsTarget)
	}

	// Custom bind mounts
	for _, bm := range opts.BindMounts {
		if bm.ReadOnly {
			args = append(args, "--ro-bind", bm.Host, bm.Sandbox)
		} else {
			args = append(args, "--bind", bm.Host, bm.Sandbox)
		}
	}

	if opts.ClearEnv {
		args = append(args, "--clearenv")
		if _, ok := opts.EnvVars["PATH"]; !ok {
			args = append(args, "--setenv", "PATH", "/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin")
		}
	}

	// Deterministic env var ordering
	if len(opts.EnvVars) > 0 {
		keys := make([]string, 0, len(opts.EnvVars))
		for k := range opts.EnvVars {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			args = append(args, "--setenv", k, opts.EnvVars[k])
		}
	}

	if opts.SeccompFD > 0 {
		args = append(args, "--seccomp", fmt.Sprintf("%d", opts.SeccompFD))
	}

	args = append(args, "--")
	args = append(args, cmd...)
	return args, nil
}
