package namespace_test

import (
	"testing"

	"github.com/Al-Barbari/silo/internal/runtime/namespace"
)

func BenchmarkBuildBwrapArgs(b *testing.B) {
	cfg := namespace.DefaultConfig()
	opts := namespace.MountOptions{
		WorkspaceHost:    "/home/user/project",
		WorkspaceSandbox: "/workspace",
		OverlayUpper:     "/tmp/upper",
		OverlayWork:      "/tmp/work",
		Hostname:         "silo-bench",
		ClearEnv:         true,
		EnvVars:          map[string]string{"NODE_ENV": "production"},
	}
	cmd := []string{"claude", "--version"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := namespace.BuildBwrapArgs(cfg, opts, cmd); err != nil {
			b.Fatal(err)
		}
	}
}
