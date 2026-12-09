package templates_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Al-Barbari/silo/internal/templates"
)

func TestBuiltinTemplates(t *testing.T) {
	list, err := templates.ListBuiltin()
	if err != nil {
		t.Fatalf("ListBuiltin failed: %v", err)
	}
	if len(list) < 4 {
		t.Fatalf("expected at least 4 built-in templates, got %d", len(list))
	}

	expected := []string{"claude-code", "codex", "agy", "aider"}
	for _, name := range expected {
		tmpl, err := templates.LoadBuiltin(name)
		if err != nil {
			t.Fatalf("LoadBuiltin(%q) failed: %v", name, err)
		}
		if tmpl.Name != name {
			t.Fatalf("expected template name %q, got %q", name, tmpl.Name)
		}
		if err := tmpl.Validate(); err != nil {
			t.Fatalf("template %q failed validation: %v", name, err)
		}
	}
}

func TestLoadFileAndValidation(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "custom.yaml")
	content := `version: "1"
name: custom-agent
description: "Custom test agent"
resources:
  cpu_limit: "1.5"
  memory_limit: "512MB"
  pids_limit: 256
network:
  mode: restricted
  egress:
    allow:
      - "github.com:443"
filesystem:
  writable_workspace: true
  ephemeral: true
  bind_mounts:
    - host: "/tmp"
      sandbox: "/tmp"
      mode: rw
entrypoint:
  command: ["python3", "-m", "agent"]
`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write temp yaml: %v", err)
	}

	tmpl, err := templates.LoadFile(path)
	if err != nil {
		t.Fatalf("LoadFile failed: %v", err)
	}
	if tmpl.Name != "custom-agent" {
		t.Fatalf("expected name custom-agent, got %q", tmpl.Name)
	}

	badYAML := `version: "2"
name: ""
entrypoint:
  command: []
`
	if _, err := templates.Parse([]byte(badYAML)); err == nil {
		t.Fatal("expected validation error for invalid template")
	}
}

func TestResourceParsers(t *testing.T) {
	memCases := []struct {
		in      string
		want    int64
		wantErr bool
	}{
		{"", 0, false},
		{"512M", 512 * 1024 * 1024, false},
		{"512MB", 512 * 1024 * 1024, false},
		{"2G", 2 * 1024 * 1024 * 1024, false},
		{"2GB", 2 * 1024 * 1024 * 1024, false},
		{"1024K", 1024 * 1024, false},
		{"4096", 4096, false},
		{"-1G", 0, true},
		{"99999999999GB", 0, true},
		{"invalid", 0, true},
	}
	for _, tc := range memCases {
		got, err := templates.ParseMemoryBytes(tc.in)
		if (err != nil) != tc.wantErr {
			t.Errorf("ParseMemoryBytes(%q) err=%v wantErr=%v", tc.in, err, tc.wantErr)
			continue
		}
		if got != tc.want {
			t.Errorf("ParseMemoryBytes(%q)=%d want=%d", tc.in, got, tc.want)
		}
	}

	cpuCases := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{"", "", false},
		{"2", "200000 100000", false},
		{"0.5", "50000 100000", false},
		{"1.5", "150000 100000", false},
		{"0", "", true},
		{"NaN", "", true},
		{"+Inf", "", true},
		{"abc", "", true},
	}
	for _, tc := range cpuCases {
		got, err := templates.ParseCPUMax(tc.in)
		if (err != nil) != tc.wantErr {
			t.Errorf("ParseCPUMax(%q) err=%v wantErr=%v", tc.in, err, tc.wantErr)
			continue
		}
		if got != tc.want {
			t.Errorf("ParseCPUMax(%q)=%q want=%q", tc.in, got, tc.want)
		}
	}
}
