//go:build linux

package isolation_test

import (
	"os"
	"runtime"
	"slices"
	"testing"

	"github.com/Al-Barbari/silo/internal/runtime/namespace"
	"github.com/Al-Barbari/silo/internal/runtime/seccomp"
)

func TestIsolationPrerequisites(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Isolation tests require Linux kernel")
	}

	// Verify cgroups v2 mount or availability
	if _, err := os.Stat("/sys/fs/cgroup/cgroup.controllers"); os.IsNotExist(err) {
		t.Log("Note: cgroups v2 controller hierarchy not detected at standard path")
	}
}

func TestStrictSeccompBlocksDangerousSyscalls(t *testing.T) {
	loader := seccomp.NewProfileLoader()
	pol, err := loader.GetPolicy(seccomp.ProfileStandard)
	if err != nil {
		t.Fatalf("GetPolicy failed: %v", err)
	}
	if len(pol.Syscalls) == 0 {
		t.Fatal("expected blocked syscalls in standard profile")
	}
	blocked := pol.Syscalls[0].Names
	for _, syscallName := range []string{"ptrace", "kexec_load", "init_module", "reboot", "bpf"} {
		if !slices.Contains(blocked, syscallName) {
			t.Errorf("expected dangerous syscall %q to be blocked", syscallName)
		}
	}
}

func TestDefaultNamespaceHermeticity(t *testing.T) {
	args, err := namespace.BuildBwrapArgs(namespace.DefaultConfig(), namespace.MountOptions{
		WorkspaceHost: "/tmp/proj",
		ClearEnv:      true,
	}, []string{"sh"})
	if err != nil {
		t.Fatalf("BuildBwrapArgs failed: %v", err)
	}
	for _, required := range []string{"--unshare-user", "--unshare-pid", "--unshare-net", "--unshare-ipc", "--unshare-uts", "--clearenv", "--die-with-parent"} {
		if !slices.Contains(args, required) {
			t.Errorf("missing required isolation flag %q", required)
		}
	}
}
