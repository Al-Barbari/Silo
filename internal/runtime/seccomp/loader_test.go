package seccomp_test

import (
	"encoding/json"
	"testing"

	"github.com/Al-Barbari/silo/internal/runtime/seccomp"
)

func TestProfileLoader(t *testing.T) {
	loader := seccomp.NewProfileLoader()

	for _, p := range []seccomp.Profile{seccomp.ProfileStandard, seccomp.ProfileStrict} {
		if err := loader.LoadProfile(p); err != nil {
			t.Fatalf("LoadProfile(%q) failed: %v", p, err)
		}
		raw, err := loader.ExportJSON(p)
		if err != nil {
			t.Fatalf("ExportJSON(%q) failed: %v", p, err)
		}
		var parsed seccomp.Policy
		if err := json.Unmarshal(raw, &parsed); err != nil {
			t.Fatalf("unmarshal exported policy %q: %v", p, err)
		}
		if len(parsed.Syscalls) == 0 {
			t.Fatalf("expected syscall rules for profile %q", p)
		}
	}

	if err := loader.LoadProfile("nonexistent"); err == nil {
		t.Fatal("expected error for unknown seccomp profile")
	}
}
