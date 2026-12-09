package templates

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"

	templatesfs "github.com/Al-Barbari/silo/templates"
	"gopkg.in/yaml.v3"
)

// ErrTemplateNotFound is returned when a requested built-in template does not exist.
var ErrTemplateNotFound = errors.New("template not found")

// Parse decodes and validates a YAML template manifest.
func Parse(data []byte) (*Template, error) {
	var tmpl Template
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&tmpl); err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("decode template yaml: %w", err)
	}
	if err := tmpl.Validate(); err != nil {
		return nil, err
	}
	return &tmpl, nil
}

// LoadFile reads, parses, and validates a template YAML file from disk.
func LoadFile(path string) (*Template, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read template file %q: %w", path, err)
	}
	return Parse(data)
}

// LoadBuiltin loads a named built-in template embedded in the binary.
func LoadBuiltin(name string) (*Template, error) {
	if strings.ContainsAny(name, "/\\") {
		return nil, fmt.Errorf("%w: %s", ErrTemplateNotFound, name)
	}
	clean := strings.TrimSuffix(name, ".yaml")
	if clean == "" || clean == "." || clean == ".." {
		return nil, ErrTemplateNotFound
	}
	data, err := templatesfs.BuiltinFS.ReadFile(clean + ".yaml")
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("%w: %s", ErrTemplateNotFound, name)
		}
		return nil, fmt.Errorf("read builtin template %q: %w", name, err)
	}
	return Parse(data)
}

// ListBuiltin returns all built-in templates sorted by name.
func ListBuiltin() ([]*Template, error) {
	entries, err := fs.ReadDir(templatesfs.BuiltinFS, ".")
	if err != nil {
		return nil, fmt.Errorf("list builtin templates: %w", err)
	}
	var list []*Template
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".yaml") {
			continue
		}
		data, err := templatesfs.BuiltinFS.ReadFile(entry.Name())
		if err != nil {
			return nil, fmt.Errorf("read builtin template %q: %w", entry.Name(), err)
		}
		tmpl, err := Parse(data)
		if err != nil {
			return nil, fmt.Errorf("parse builtin template %q: %w", entry.Name(), err)
		}
		list = append(list, tmpl)
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].Name < list[j].Name
	})
	return list, nil
}

// Validate checks that a Template conforms to the Silo v1 template schema.
func (t *Template) Validate() error {
	if t == nil {
		return errors.New("template cannot be nil")
	}
	if t.Version != "1" {
		return fmt.Errorf("unsupported template version %q (expected \"1\")", t.Version)
	}
	if strings.TrimSpace(t.Name) == "" {
		return errors.New("template name cannot be empty")
	}
	if len(t.Entrypoint.Command) == 0 || strings.TrimSpace(t.Entrypoint.Command[0]) == "" {
		return errors.New("template entrypoint.command must contain at least one element")
	}
	if t.Resources.PIDsLimit < 0 {
		return fmt.Errorf("resources.pids_limit cannot be negative (%d)", t.Resources.PIDsLimit)
	}
	if _, err := ParseCPUMax(t.Resources.CPULimit); err != nil {
		return fmt.Errorf("invalid resources.cpu_limit: %w", err)
	}
	if _, err := ParseMemoryBytes(t.Resources.MemoryLimit); err != nil {
		return fmt.Errorf("invalid resources.memory_limit: %w", err)
	}
	switch t.Network.Mode {
	case "", "isolated", "restricted", "host":
	default:
		return fmt.Errorf("invalid network.mode %q (expected isolated, restricted, or host)", t.Network.Mode)
	}
	for i, bm := range t.Filesystem.BindMounts {
		if bm.Host == "" || bm.Sandbox == "" {
			return fmt.Errorf("filesystem.bind_mounts[%d] requires both host and sandbox paths", i)
		}
		switch bm.Mode {
		case "", "ro", "rw":
		default:
			return fmt.Errorf("filesystem.bind_mounts[%d] has invalid mode %q (expected ro or rw)", i, bm.Mode)
		}
	}
	return nil
}

// ParseMemoryBytes converts human-readable memory strings (e.g. "2GB", "512M", "4096") into bytes.
func ParseMemoryBytes(s string) (int64, error) {
	s = strings.TrimSpace(strings.ToUpper(s))
	if s == "" {
		return 0, nil
	}

	suffixes := []struct {
		suffix string
		mult   int64
	}{
		{"GB", 1024 * 1024 * 1024},
		{"G", 1024 * 1024 * 1024},
		{"MB", 1024 * 1024},
		{"M", 1024 * 1024},
		{"KB", 1024},
		{"K", 1024},
		{"B", 1},
	}

	for _, item := range suffixes {
		if strings.HasSuffix(s, item.suffix) {
			numStr := strings.TrimSpace(strings.TrimSuffix(s, item.suffix))
			val, err := strconv.ParseInt(numStr, 10, 64)
			if err != nil || val <= 0 || val > math.MaxInt64/item.mult {
				return 0, fmt.Errorf("invalid memory value %q", s)
			}
			return val * item.mult, nil
		}
	}

	val, err := strconv.ParseInt(s, 10, 64)
	if err != nil || val <= 0 {
		return 0, fmt.Errorf("invalid memory value %q", s)
	}
	return val, nil
}

// ParseCPUMax converts a CPU core limit (e.g. "2", "0.5") into cgroups v2 cpu.max format ("quota period").
func ParseCPUMax(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", nil
	}
	cores, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(cores) || math.IsInf(cores, 0) || cores <= 0 {
		return "", fmt.Errorf("invalid cpu limit %q", s)
	}
	const period = 100000
	quota := int64(cores * period)
	if quota < 1000 {
		quota = 1000
	}
	return fmt.Sprintf("%d %d", quota, period), nil
}
