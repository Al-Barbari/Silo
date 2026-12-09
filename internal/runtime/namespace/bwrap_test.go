package namespace_test

import (
	"slices"
	"testing"

	"github.com/Al-Barbari/silo/internal/runtime/namespace"
)

func TestBuildBwrapArgs_StrictDefaults(t *testing.T) {
	cfg := namespace.DefaultConfig()
	opts := namespace.MountOptions{
		WorkspaceHost:    "/home/user/proj",
		WorkspaceSandbox: "/workspace",
		OverlayUpper:     "/tmp/upper",
		OverlayWork:      "/tmp/work",
		Hostname:         "silo-agent",
		ClearEnv:         true,
		EnvVars: map[string]string{
			"NODE_ENV": "production",
			"HOME":     "/workspace",
		},
	}

	args, err := namespace.BuildBwrapArgs(cfg, opts, []string{"claude", "--help"})
	if err != nil {
		t.Fatalf("BuildBwrapArgs failed: %v", err)
	}

	for _, flag := range []string{
		"--unshare-user", "--unshare-pid", "--unshare-net",
		"--unshare-ipc", "--unshare-uts", "--die-with-parent",
		"--overlay-src", "--overlay", "--clearenv", "--chdir",
	} {
		if !slices.Contains(args, flag) {
			t.Errorf("expected flag %q in bwrap args: %v", flag, args)
		}
	}

	if !slices.Contains(args, "PATH") {
		t.Errorf("expected default PATH to be injected when ClearEnv is true: %v", args)
	}

	// Ensure command is placed after "--"
	sepIdx := slices.Index(args, "--")
	if sepIdx == -1 || sepIdx+2 >= len(args) {
		t.Fatalf("expected '--' followed by command in %v", args)
	}
	if args[sepIdx+1] != "claude" || args[sepIdx+2] != "--help" {
		t.Fatalf("unexpected command tail: %v", args[sepIdx+1:])
	}
}

func TestBuildBwrapArgs_EmptyCmd(t *testing.T) {
	_, err := namespace.BuildBwrapArgs(namespace.DefaultConfig(), namespace.MountOptions{}, nil)
	if err == nil {
		t.Fatal("expected error for empty command")
	}
}
